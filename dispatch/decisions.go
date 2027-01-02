package dispatch

import (
	"context"
	"errors"

	"github.com/evcorehq/ocpp201/decider"
	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/get15118evcertificate"
	"github.com/evcorehq/ocpp201messages/getcertificatestatus"
	"github.com/evcorehq/ocpp201messages/notifyevchargingneeds"
	types "github.com/evcorehq/ocpp201types"
)

// askFunc is a method of the Decider.
type askFunc[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload] func(
	csms decider.Decider,
	ctx context.Context,
	identity ocpp201j.ChargingStationIdentity,
	request Q,
) (R, error)

// fallbackFunc returns the answer that the spec has for a CSMS that cannot
// process the request.
type fallbackFunc[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload] func(
	request Q,
) (R, error)

// decisions returns the handler of each message whose answer comes from the
// Decider without a change. A message that only asks something gives no event.
func decisions() map[ocpp201j.Action]handler {
	return map[ocpp201j.Action]handler{
		ocpp201j.ActionGet15118EVCertificate: handle(
			askOr(fitting(
				decider.Decider.Get15118EVCertificate, contractRules()...,
			), noContract),
			saveNothing,
		),
		ocpp201j.ActionGetCertificateStatus: handle(
			askOr(fitting(
				decider.Decider.GetCertificateStatus, ocspRules()...,
			), noCertificateStatus),
			saveNothing,
		),
		ocpp201j.ActionNotifyEVChargingNeeds: handle(
			askOr(decider.Decider.NotifyEVChargingNeeds, noChargingProfile),
			saveEvent,
		),
		ocpp201j.ActionNotifyEVChargingSchedule: handle(
			ask(decider.Decider.NotifyEVChargingSchedule), saveEvent,
		),
	}
}

// ask answers with the answer of the Decider. Without one the Charging Station
// gets a CALLERROR, because the spec has no answer for it.
func ask[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload](
	asked askFunc[Q, R],
) answerFunc[Q, R] {
	return func(
		ctx context.Context,
		dispatcher *Dispatcher,
		identity ocpp201j.ChargingStationIdentity,
		request Q,
	) (R, error) {
		return decide(ctx, dispatcher, func(
			ctx context.Context, csms decider.Decider,
		) (R, error) {
			return asked(csms, ctx, identity, request)
		})
	}
}

// askOr answers with the answer of the Decider, or with the fallback.
func askOr[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload](
	asked askFunc[Q, R],
	fallback fallbackFunc[Q, R],
) answerFunc[Q, R] {
	answer := ask(asked)

	return func(
		ctx context.Context,
		dispatcher *Dispatcher,
		identity ocpp201j.ChargingStationIdentity,
		request Q,
	) (R, error) {
		response, err := answer(ctx, dispatcher, identity, request)
		if err != nil {
			return fallBack(fallback, request, err)
		}

		return response, nil
	}
}

// fallbackError is the fault of the CSMS next to a fallback, which the
// Charging Station gets as its answer.
type fallbackError struct{ fault error }

// Error returns the text of the fault.
func (f fallbackError) Error() string {
	return f.fault.Error()
}

// Unwrap returns the fault.
func (f fallbackError) Unwrap() error {
	return f.fault
}

// fallBack returns the fallback for an answer that failed with err. It also
// returns a [fallbackError], unless there is no Decider that could answer.
//
//nolint:ireturn // R is the response type of one Action.
func fallBack[V any, R ocpp201j.ResponsePayload](
	fallback func(value V) (R, error), value V, err error,
) (R, error) {
	response, failed := fallback(value)

	switch {
	case failed != nil:
		return response, failed
	case errors.Is(err, errNoDecider):
		return response, nil
	default:
		return response, fallbackError{fault: err}
	}
}

// noContract answers that the CSMS has no contract certificate for the EV:
// status Failed, with an empty exiResponse, because the CSMS has no
// CertificateInstallationRes to send (ADR 0017 in evcorehq/ocpp).
func noContract(
	get15118evcertificate.Request,
) (get15118evcertificate.Response, error) {
	var nothing types.String5600

	return get15118evcertificate.NewResponse(
		get15118evcertificate.ResponseFields{
			Status:      types.Iso15118EVCertificateStatusEnumTypeFailed,
			ExiResponse: nothing,
			StatusInfo:  nil,
			CustomData:  nil,
		},
	)
}

// noCertificateStatus answers that the CSMS could not get the OCSP status
// (M06.FR.04).
func noCertificateStatus(
	getcertificatestatus.Request,
) (getcertificatestatus.Response, error) {
	return getcertificatestatus.NewResponse(getcertificatestatus.ResponseFields{
		Status:     types.GetCertificateStatusEnumTypeFailed,
		OcspResult: nil,
		StatusInfo: nil,
		CustomData: nil,
	})
}

// noChargingProfile answers that the CSMS will not send a charging schedule
// (K15.FR.04).
func noChargingProfile(
	notifyevchargingneeds.Request,
) (notifyevchargingneeds.Response, error) {
	return notifyevchargingneeds.NewResponse(
		notifyevchargingneeds.ResponseFields{
			Status:     types.NotifyEVChargingNeedsStatusEnumTypeRejected,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
}
