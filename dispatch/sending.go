package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/triggermessage"
	types "github.com/evcorehq/ocpp201types"
)

// ErrNotAccepted reports a CALL that the CSMS may not send, because it has not
// accepted the Charging Station (B02.FR.05 and B03.FR.03).
var ErrNotAccepted = errors.New(
	"dispatch: the CSMS has not accepted the Charging Station",
)

// ErrInvalidCall reports a CALL that the CSMS must not send: its request has a
// missing or wrong field, it breaks a rule that the spec gives to the CSMS, or
// only a Charging Station sends its message.
var ErrInvalidCall = errors.New("dispatch: invalid CALL")

// Sending refuses a CALL of the CSMS that the registration status of the
// Charging Station does not allow, with [ErrNotAccepted]: every CALL in status
// Rejected (B03.FR.03), and RequestStartTransaction and RequestStopTransaction
// in status Pending (B02.FR.05).
//
// It refuses a CALL that breaks a rule that the spec gives to the CSMS, with
// [ErrInvalidCall]. The text of the error names the field and the ID of the
// rule, such as K01.FR.03. The package documentation lists the rules.
// It refuses a request with a missing or wrong field, and a message that the
// CSMS does not send, in the same way. It does not look into a signed message:
// check its request before you sign it.
//
// It checks the CALL before the registration status, so an invalid CALL to a
// station in status Rejected returns [ErrInvalidCall].
//
// It also notes the message that a CALL asks the Charging Station for, with
// TriggerMessage, GetBaseReport or GetReport. The station may send that message
// while its registration status is Pending (B02.FR.02).
//
// Call it before the CALL is sent, while no CALL of the same Charging Station
// is handled.
func (d *Dispatcher) Sending(
	ctx context.Context,
	identity ocpp201j.ChargingStationIdentity,
	call ocpp201j.Call,
) error {
	err := checkCall(call)
	if err != nil {
		return err
	}

	station, err := d.station(ctx, identity)
	if err != nil {
		return err
	}

	if !station.MayReceive(call.Action()) {
		return fmt.Errorf("%w: %s", ErrNotAccepted, call.Action())
	}

	action, asked := askedFor(call)
	if !asked || station.MaySend(action) {
		return nil
	}

	err = d.store.SaveChargingStation(ctx, station.Trigger(action))
	if err != nil {
		return fmt.Errorf("dispatch: save: %w", err)
	}

	return nil
}

// askedFor returns the Action of the message that call asks for, and false
// when it asks for none.
func askedFor(call ocpp201j.Call) (ocpp201j.Action, bool) {
	//nolint:exhaustive // Every other Action asks for no message.
	switch call.Action() {
	case ocpp201j.ActionGetBaseReport, ocpp201j.ActionGetReport:
		return ocpp201j.ActionNotifyReport, true
	case ocpp201j.ActionTriggerMessage:
		request, err := ocpp201j.DecodeRequest[triggermessage.Request](
			call.Payload(),
		)

		return requested(request.RequestedMessage()), err == nil
	default:
		return "", false
	}
}

// requested returns the Action of a MessageTriggerEnumType. The three
// certificate triggers ask for a SignCertificateRequest. Every other value is
// the name of its Action.
func requested(message types.MessageTriggerEnumType) ocpp201j.Action {
	//nolint:exhaustive // Every other value is an Action.
	switch message {
	case types.MessageTriggerEnumTypeSignChargingStationCertificate,
		types.MessageTriggerEnumTypeSignV2GCertificate,
		types.MessageTriggerEnumTypeSignCombinedCertificate:
		return ocpp201j.ActionSignCertificate
	default:
		return ocpp201j.Action(message)
	}
}
