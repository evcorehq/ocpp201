package dispatch

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/triggermessage"
	types "github.com/evcorehq/ocpp201types"
)

// Sending notes the message that a CALL of the CSMS asks the Charging Station
// for, with TriggerMessage, GetBaseReport or GetReport. The station may send
// that message while its registration status is Pending (B02.FR.02).
//
// It is a session.SendingFunc. Call it before the CALL is sent, while no CALL
// of the same Charging Station is handled.
func (d *Dispatcher) Sending(
	ctx context.Context,
	identity ocpp201j.ChargingStationIdentity,
	call ocpp201j.Call,
) error {
	action, asked := askedFor(call)
	if !asked {
		return nil
	}

	station, err := d.station(ctx, identity)
	if err != nil {
		return err
	}

	if station.MaySend(action) {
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
