package dispatch

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	"github.com/evcorehq/ocpp201j"
)

const (
	// none and single are the numbers of items that the rules ask for.
	none   = 0
	single = 1
	// wholeStation is the EVSE ID of the whole Charging Station.
	wholeStation = 0
	// scheduleStart is the startPeriod of the first period of a schedule.
	scheduleStart = 0
)

// rule is a rule that the spec gives to the CSMS for a CALL that it sends, or
// for an answer to the Charging Station.
type rule[T any] struct {
	// broken reports whether the value breaks the rule.
	broken func(value T) bool
	// text names the field, says what the rule asks for, and gives its ID.
	text string
}

// faults returns an error that wraps [ErrInvalidCall] for each rule that value
// breaks.
func faults[T any](value T, rules []rule[T]) error {
	return faultsAs(ErrInvalidCall, value, rules)
}

// faultsAs returns the same as faults, with errors that wrap kind.
func faultsAs[T any](kind error, value T, rules []rule[T]) error {
	var errs []error

	for _, each := range rules {
		if each.broken(value) {
			errs = append(errs, fmt.Errorf("%w: %s", kind, each.text))
		}
	}

	return errors.Join(errs...)
}

// callCheck returns the faults of the payload of a CALL.
type callCheck func(payload json.RawMessage) error

// obeys returns the check of a request that must obey the rules.
func obeys[Q ocpp201j.RequestPayload](rules ...rule[Q]) callCheck {
	return checked(func(request Q) error {
		return faults(request, rules)
	})
}

// checked returns the check that decodes the payload and calls ask.
func checked[Q ocpp201j.RequestPayload](ask func(request Q) error) callCheck {
	return func(payload json.RawMessage) error {
		request, err := ocpp201j.DecodeRequest[Q](payload)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCall, err)
		}

		return ask(request)
	}
}

// checkCall returns [ErrInvalidCall] for a CALL that is no request of the CSMS,
// or that breaks a rule of the CSMS or of its fields.
func checkCall(call ocpp201j.Call) error {
	faultsOf, ok := callChecks()[call.Action()]
	if !ok {
		return fmt.Errorf("%w: the CSMS sends no %s", ErrInvalidCall,
			call.Action())
	}

	return faultsOf(call.Payload())
}

// callChecks returns the check of each Action that the CSMS sends.
func callChecks() map[ocpp201j.Action]callCheck {
	checks := map[ocpp201j.Action]callCheck{
		ocpp201j.ActionCertificateSigned:       obeys(signedRules()...),
		ocpp201j.ActionClearChargingProfile:    obeys(clearingRules()...),
		ocpp201j.ActionCustomerInformation:     obeys(customerRules()...),
		ocpp201j.ActionGetChargingProfiles:     obeys(profileQueryRules()...),
		ocpp201j.ActionGetLog:                  obeys(uploadRules()...),
		ocpp201j.ActionInstallCertificate:      obeys(installRules()...),
		ocpp201j.ActionPublishFirmware:         obeys(publishRules()...),
		ocpp201j.ActionRequestStartTransaction: checked(checkStart),
		ocpp201j.ActionSendLocalList:           obeys(localListRules()...),
		ocpp201j.ActionSetChargingProfile:      checked(checkSetProfile),
		ocpp201j.ActionSetDisplayMessage:       obeys(displayRules()...),
		ocpp201j.ActionSetNetworkProfile:       obeys(networkRules()...),
		ocpp201j.ActionSetVariables:            obeys(variableRules()...),
		ocpp201j.ActionTriggerMessage:          obeys(triggerRules()...),
		ocpp201j.ActionUnpublishFirmware:       obeys(unpublishRules()...),
		ocpp201j.ActionUpdateFirmware:          obeys(firmwareRules()...),
	}

	maps.Copy(checks, plainChecks())

	return checks
}
