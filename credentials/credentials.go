package credentials

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/setnetworkprofile"
	"github.com/evcorehq/ocpp201messages/setvariables"
	types "github.com/evcorehq/ocpp201types"
	"github.com/evcorehq/ocppsecurity"
)

// The Variable of the password (Part 2, Appendix 3). An identifierString is
// case-insensitive.
const (
	securityCtrlr     = "SecurityCtrlr"
	basicAuthPassword = "BasicAuthPassword"
)

// noPassword and onePassword count the passwords of a SetVariablesRequest, and
// onlyPassword is the index of the only one.
const (
	noPassword   = 0
	onePassword  = 1
	onlyPassword = 0
)

// ErrInvalidValue reports a password or a security profile that the spec does
// not allow. The CALL is not sent.
var ErrInvalidValue = errors.New("credentials: invalid value")

// Store keeps the password hash and the security profile of each Charging
// Station, with the changes that are still open. The core implements it.
//
// messageId is the message ID of the CALL that makes the change. A Charging
// Station can have more than one open change, because an answer can be lost.
// Accept and Discard do nothing for a messageId that has no open change: the
// CALL changed no credentials, or the answer came twice.
type Store interface {
	// ProposeBasicAuthPassword opens a change of the password. Until it
	// ends, the station can connect with the old password and with the new
	// one.
	ProposeBasicAuthPassword(
		ctx context.Context,
		identity ocpp201j.ChargingStationIdentity,
		messageId string,
		hash ocppsecurity.KeyHash,
	) error
	// ProposeSecurityProfile opens a change of the security profile. The
	// profile can be the one that the station has. Then there is nothing to
	// change. The store refuses a lower one, because the CSMS may not let the
	// station connect with it (A05.FR.07).
	ProposeSecurityProfile(
		ctx context.Context,
		identity ocpp201j.ChargingStationIdentity,
		messageId string,
		profile ocppsecurity.Profile,
	) error
	// Accept ends a change that the station accepted. The old password is no
	// longer right (A01.FR.03). A change of the profile stays open until the
	// station connects with the new profile (A05.FR.06).
	Accept(
		ctx context.Context,
		identity ocpp201j.ChargingStationIdentity,
		messageId string,
	) error
	// Discard ends a change that the station refused. The old password
	// (A01.FR.04) and the old profile stay.
	Discard(
		ctx context.Context,
		identity ocpp201j.ChargingStationIdentity,
		messageId string,
	) error
}

// Sending returns the function that opens each change in store. Call it with
// each CALL of the CSMS, before the CALL goes out. For a signed CALL, call it
// with the normal message in it, from ocpp201j.ExtractSigned. It returns
// [ErrInvalidValue], so that the CALL is not sent, for a password that is not
// a passwordString of 16 to 64 characters (A00.FR.205), for a request that sets
// the password twice (B05.FR.13), and for a security profile that is not 0 to
// 3.
//
// The password is the Variable BasicAuthPassword of the Component
// SecurityCtrlr, each without an instance. A Variable of that name in another
// Component, or with an instance, changes no credentials.
func Sending(store Store) func(
	ctx context.Context,
	identity ocpp201j.ChargingStationIdentity,
	call ocpp201j.Call,
) error {
	return func(
		ctx context.Context,
		identity ocpp201j.ChargingStationIdentity,
		call ocpp201j.Call,
	) error {
		//nolint:exhaustive // the other CALLs change no credentials.
		switch call.Action() {
		case ocpp201j.ActionSetVariables:
			return proposePassword(ctx, store, identity, call)
		case ocpp201j.ActionSetNetworkProfile:
			return proposeProfile(ctx, store, identity, call)
		default:
			return nil
		}
	}
}

func proposePassword(
	ctx context.Context,
	store Store,
	identity ocpp201j.ChargingStationIdentity,
	call ocpp201j.Call,
) error {
	request, err := ocpp201j.DecodeRequest[setvariables.Request](
		call.Payload(),
	)
	if err != nil {
		return fmt.Errorf("credentials: SetVariablesRequest: %w", err)
	}

	data := slices.DeleteFunc(
		slices.Clone(request.SetVariableData()),
		func(one types.SetVariableDataType) bool {
			return !isPassword(
				one.Component(), one.Variable(), one.AttributeType(),
			)
		},
	)

	switch len(data) {
	case noPassword:
		return nil
	case onePassword:
	default:
		return fmt.Errorf(
			"%w: BasicAuthPassword: must be there once (B05.FR.13)",
			ErrInvalidValue,
		)
	}

	hash, err := ocppsecurity.HashBasicAuthPassword(
		data[onlyPassword].AttributeValue().Value(),
	)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidValue, err)
	}

	err = store.ProposeBasicAuthPassword(
		ctx, identity, call.MessageId().String(), hash,
	)
	if err != nil {
		return fmt.Errorf("credentials: propose the password: %w", err)
	}

	return nil
}

func proposeProfile(
	ctx context.Context,
	store Store,
	identity ocpp201j.ChargingStationIdentity,
	call ocpp201j.Call,
) error {
	request, err := ocpp201j.DecodeRequest[setnetworkprofile.Request](
		call.Payload(),
	)
	if err != nil {
		return fmt.Errorf("credentials: SetNetworkProfileRequest: %w", err)
	}

	data := request.ConnectionData()

	profile := ocppsecurity.Profile(data.SecurityProfile().Value())
	if !profile.IsValid() {
		return fmt.Errorf(
			"%w: securityProfile: must be 0, 1, 2 or 3", ErrInvalidValue,
		)
	}

	err = store.ProposeSecurityProfile(
		ctx, identity, call.MessageId().String(), profile,
	)
	if err != nil {
		return fmt.Errorf("credentials: propose the profile: %w", err)
	}

	return nil
}

// Answered returns the function that ends each change in store with the answer
// of the Charging Station. Call it with the Action and the message ID of the
// CALL that answer ends. For a signed CALL, that is the Action of the normal
// message in it, as for [Sending]:
//
//   - Accepted: Store.Accept.
//   - Another status, or a CALLERROR: Store.Discard.
//   - RebootRequired, or a response that breaks the spec: the change stays
//     open.
func Answered(store Store) func(
	ctx context.Context,
	identity ocpp201j.ChargingStationIdentity,
	action ocpp201j.Action,
	messageId string,
	answer ocpp201j.Message,
) error {
	return func(
		ctx context.Context,
		identity ocpp201j.ChargingStationIdentity,
		action ocpp201j.Action,
		messageId string,
		answer ocpp201j.Message,
	) error {
		end := endOf(store, action, answer)
		if end == nil {
			return nil
		}

		err := end(ctx, identity, messageId)
		if err != nil {
			return fmt.Errorf("credentials: end the change: %w", err)
		}

		return nil
	}
}

// endFunc is Store.Accept or Store.Discard.
type endFunc func(
	ctx context.Context,
	identity ocpp201j.ChargingStationIdentity,
	messageId string,
) error

// endOf returns the method of store that ends the change with this answer, or
// nil when there is no change or it stays open.
func endOf(
	store Store,
	action ocpp201j.Action,
	answer ocpp201j.Message,
) endFunc {
	if action != ocpp201j.ActionSetVariables &&
		action != ocpp201j.ActionSetNetworkProfile {
		return nil
	}

	result, ok := answer.(ocpp201j.CallResult)

	switch {
	case !ok:
		return store.Discard
	case action == ocpp201j.ActionSetVariables:
		return endOfPassword(store, result)
	default:
		return endOfProfile(store, result)
	}
}

// endOfPassword reads the result of the password. A response that breaks the
// spec ends nothing: the caller of the CALL reports it.
func endOfPassword(store Store, result ocpp201j.CallResult) endFunc {
	response, err := ocpp201j.DecodeResponse[setvariables.Response](
		result.Payload(),
	)
	if err != nil {
		return nil
	}

	for _, one := range response.SetVariableResult() {
		if isPassword(one.Component(), one.Variable(), one.AttributeType()) {
			return endOfStatus(store, one.AttributeStatus())
		}
	}

	return nil
}

func endOfStatus(
	store Store,
	status types.SetVariableStatusEnumType,
) endFunc {
	//nolint:exhaustive // every other status refuses the value.
	switch status {
	case types.SetVariableStatusEnumTypeAccepted:
		return store.Accept
	case types.SetVariableStatusEnumTypeRebootRequired:
		return nil
	default:
		return store.Discard
	}
}

func endOfProfile(store Store, result ocpp201j.CallResult) endFunc {
	response, err := ocpp201j.DecodeResponse[setnetworkprofile.Response](
		result.Payload(),
	)

	switch {
	case err != nil:
		return nil
	case response.Status() == types.SetNetworkProfileStatusEnumTypeAccepted:
		return store.Accept
	default:
		return store.Discard
	}
}

// isPassword reports whether the value is the password that the station uses:
// the Variable BasicAuthPassword of the Component SecurityCtrlr, each without
// an instance, and not of an EVSE. attributeType is Actual when it is absent.
func isPassword(
	component types.ComponentType,
	variable types.VariableType,
	attribute *types.AttributeEnumType,
) bool {
	return strings.EqualFold(component.Name().Value(), securityCtrlr) &&
		component.Evse() == nil && isAbsent(component.Instance()) &&
		strings.EqualFold(variable.Name().Value(), basicAuthPassword) &&
		isAbsent(variable.Instance()) &&
		(attribute == nil || *attribute == types.AttributeEnumTypeActual)
}

// isAbsent reports whether a Component or a Variable has no instance. An empty
// string is none (B06.FR.15).
func isAbsent(instance *types.IdentifierString50) bool {
	return instance == nil || instance.Value() == ""
}
