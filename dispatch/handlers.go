package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	"github.com/evcorehq/ocpp201/chargingstation"
	"github.com/evcorehq/ocpp201/events"
	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	"github.com/evcorehq/ocpp201messages/clearedcharginglimit"
	"github.com/evcorehq/ocpp201messages/datatransfer"
	"github.com/evcorehq/ocpp201messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp201messages/logstatusnotification"
	"github.com/evcorehq/ocpp201messages/metervalues"
	"github.com/evcorehq/ocpp201messages/notifycharginglimit"
	"github.com/evcorehq/ocpp201messages/notifycustomerinformation"
	"github.com/evcorehq/ocpp201messages/notifydisplaymessages"
	"github.com/evcorehq/ocpp201messages/notifyevent"
	"github.com/evcorehq/ocpp201messages/notifymonitoringreport"
	"github.com/evcorehq/ocpp201messages/notifyreport"
	"github.com/evcorehq/ocpp201messages/publishfirmwarestatusnotification"
	"github.com/evcorehq/ocpp201messages/reportchargingprofiles"
	"github.com/evcorehq/ocpp201messages/reservationstatusupdate"
	"github.com/evcorehq/ocpp201messages/securityeventnotification"
	"github.com/evcorehq/ocpp201messages/statusnotification"
	"github.com/evcorehq/ocpp201messages/transactionevent"
)

// errResponse marks a fault that the CSMS made, so that it is not taken for
// one of the request.
var errResponse = errors.New("encode")

// handler answers the CALL of one Action and returns the Payload of the
// CallResult. When the Payload is a fallback, the handler returns it together
// with the fault of the CSMS. Without a Payload, the CALL gets a CallError.
type handler func(
	ctx context.Context,
	dispatcher *Dispatcher,
	station chargingstation.ChargingStation,
	payload json.RawMessage,
) (json.RawMessage, error)

// answerFunc returns the response to a request of the Charging Station. With a
// [fallbackError], the response is valid and goes to the Charging Station.
type answerFunc[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload] func(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity ocpp201j.ChargingStationIdentity,
	request Q,
) (R, error)

// exchange is a request of a Charging Station with its response.
type exchange[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload] struct {
	station  chargingstation.ChargingStation
	request  Q
	response R
}

// saveFunc saves what an exchange reported, with its event.
type saveFunc[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload] func(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[Q, R],
	record events.Record,
) error

// handlers returns the handler of each Action that the Dispatcher answers.
func handlers() map[ocpp201j.Action]handler {
	all := map[ocpp201j.Action]handler{
		ocpp201j.ActionAuthorize: handle(
			ocpp201j.ActionAuthorize, answerAuthorize, saveNothing,
		),
		ocpp201j.ActionBootNotification: handle(
			ocpp201j.ActionBootNotification, answerBoot, saveBoot,
		),
		ocpp201j.ActionDataTransfer: handle(
			ocpp201j.ActionDataTransfer, answerDataTransfer,
			saveEvent[datatransfer.Request, datatransfer.Response],
		),
		ocpp201j.ActionHeartbeat: handle(
			ocpp201j.ActionHeartbeat, answerHeartbeat, saveNothing,
		),
		ocpp201j.ActionMeterValues: handle(
			ocpp201j.ActionMeterValues, acknowledge, saveMeterValues,
		),
		ocpp201j.ActionNotifyReport: handle(
			ocpp201j.ActionNotifyReport, acknowledge, saveReport,
		),
		ocpp201j.ActionSignCertificate: handle(
			ocpp201j.ActionSignCertificate, answerSignCertificate, saveNothing,
		),
		ocpp201j.ActionStatusNotification: handle(
			ocpp201j.ActionStatusNotification, acknowledge, saveStatus,
		),
		ocpp201j.ActionTransactionEvent: handle(
			ocpp201j.ActionTransactionEvent, answerTransactionEvent,
			saveTransactionEvent,
		),
	}

	maps.Copy(all, decisions())
	maps.Copy(all, reports())
	maps.Copy(all, chargingReports())

	return all
}

// reports returns the handler of each message that the engine keeps only as
// an event.
func reports() map[ocpp201j.Action]handler {
	return map[ocpp201j.Action]handler{
		ocpp201j.ActionFirmwareStatusNotification: report[
			firmwarestatusnotification.Request,
			firmwarestatusnotification.Response,
		](ocpp201j.ActionFirmwareStatusNotification),
		ocpp201j.ActionLogStatusNotification: report[
			logstatusnotification.Request,
			logstatusnotification.Response,
		](ocpp201j.ActionLogStatusNotification),
		ocpp201j.ActionNotifyCustomerInformation: report[
			notifycustomerinformation.Request,
			notifycustomerinformation.Response,
		](ocpp201j.ActionNotifyCustomerInformation),
		ocpp201j.ActionNotifyDisplayMessages: report[
			notifydisplaymessages.Request,
			notifydisplaymessages.Response,
		](ocpp201j.ActionNotifyDisplayMessages),
		ocpp201j.ActionNotifyEvent: report[
			notifyevent.Request,
			notifyevent.Response,
		](ocpp201j.ActionNotifyEvent),
		ocpp201j.ActionNotifyMonitoringReport: report[
			notifymonitoringreport.Request,
			notifymonitoringreport.Response,
		](ocpp201j.ActionNotifyMonitoringReport),
		ocpp201j.ActionPublishFirmwareStatusNotification: report[
			publishfirmwarestatusnotification.Request,
			publishfirmwarestatusnotification.Response,
		](ocpp201j.ActionPublishFirmwareStatusNotification),
		ocpp201j.ActionReservationStatusUpdate: report[
			reservationstatusupdate.Request,
			reservationstatusupdate.Response,
		](ocpp201j.ActionReservationStatusUpdate),
		ocpp201j.ActionSecurityEventNotification: report[
			securityeventnotification.Request,
			securityeventnotification.Response,
		](ocpp201j.ActionSecurityEventNotification),
	}
}

// chargingReports returns the same as reports, for the messages about charging
// profiles and charging limits (use cases K09 and K12 to K14).
func chargingReports() map[ocpp201j.Action]handler {
	return map[ocpp201j.Action]handler{
		ocpp201j.ActionClearedChargingLimit: report[
			clearedcharginglimit.Request,
			clearedcharginglimit.Response,
		](ocpp201j.ActionClearedChargingLimit),
		ocpp201j.ActionNotifyChargingLimit: report[
			notifycharginglimit.Request,
			notifycharginglimit.Response,
		](ocpp201j.ActionNotifyChargingLimit),
		ocpp201j.ActionReportChargingProfiles: report[
			reportchargingprofiles.Request,
			reportchargingprofiles.Response,
		](ocpp201j.ActionReportChargingProfiles),
	}
}

// handle returns the handler of an Action: it decodes the request, gets the
// response from answer, saves both with save, and encodes the response.
func handle[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload](
	action ocpp201j.Action,
	answer answerFunc[Q, R],
	save saveFunc[Q, R],
) handler {
	return func(
		ctx context.Context,
		dispatcher *Dispatcher,
		station chargingstation.ChargingStation,
		payload json.RawMessage,
	) (json.RawMessage, error) {
		request, err := ocpp201j.DecodeRequest[Q](payload)
		if err != nil {
			return nil, err
		}

		response, fault := answer(ctx, dispatcher, station.Identity(), request)
		if !hasResponse(fault) {
			return nil, fault
		}

		done := exchange[Q, R]{
			station: station, request: request, response: response,
		}

		sent, err := finish(ctx, dispatcher, action, done, save)

		return sent, errors.Join(fault, err)
	}
}

// hasResponse reports whether an answer has a response, although the CSMS may
// have failed: then the response is a fallback. The fault that the CSMS gave
// can hold the fallbackError of another CALL, so only the outer error counts.
func hasResponse(fault error) bool {
	//nolint:errorlint // see above
	_, isFallback := fault.(fallbackError)

	return fault == nil || isFallback
}

// finish saves an exchange and its event, and returns the response as the
// JSON of the spec.
func finish[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload](
	ctx context.Context,
	dispatcher *Dispatcher,
	action ocpp201j.Action,
	done exchange[Q, R],
	save saveFunc[Q, R],
) (json.RawMessage, error) {
	received, err := ocpp201j.EncodeRequest(done.request)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errResponse, err)
	}

	sent, err := ocpp201j.EncodeResponse(done.response)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errResponse, err)
	}

	err = save(ctx, dispatcher, done, dispatcher.record(
		done.station.Identity(), action, received, sent,
	))
	if err != nil {
		return nil, fmt.Errorf("save: %w", err)
	}

	return sent, nil
}

// report returns the handler of a message that only reports something: the
// CSMS answers with an empty response and saves the event.
func report[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload](
	action ocpp201j.Action,
) handler {
	return handle(action, acknowledge[Q, R], saveEvent[Q, R])
}

// acknowledge answers with the response that has no fields.
//
//nolint:ireturn // R is a type parameter, not an interface.
func acknowledge[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload](
	context.Context, *Dispatcher, ocpp201j.ChargingStationIdentity, Q,
) (R, error) {
	var empty R

	return empty, nil
}

// saveNothing saves nothing: the CSMS already knows of a message that its
// Decider answered, and a heartbeat says nothing.
func saveNothing[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload](
	context.Context, *Dispatcher, exchange[Q, R], events.Record,
) error {
	return nil
}

// saveEvent saves only the event.
func saveEvent[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload](
	ctx context.Context,
	dispatcher *Dispatcher,
	_ exchange[Q, R],
	record events.Record,
) error {
	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveEvents(ctx, record)
}

func saveBoot(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[bootnotification.Request, bootnotification.Response],
	record events.Record,
) error {
	booted, err := done.station.Boot(done.request, done.response.Status())
	if err != nil {
		return err //nolint:wrapcheck // handle wraps the error.
	}

	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveChargingStation(ctx, booted, record)
}

func saveStatus(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[statusnotification.Request, statusnotification.Response],
	record events.Record,
) error {
	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveChargingStation(
		ctx, done.station.ReportStatus(done.request, record.ReceivedAt),
		record,
	)
}

func saveMeterValues(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[metervalues.Request, metervalues.Response],
	record events.Record,
) error {
	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveChargingStation(
		ctx, done.station.RecordMeterValues(done.request), record,
	)
}

func saveReport(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[notifyreport.Request, notifyreport.Response],
	record events.Record,
) error {
	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveReport(
		ctx, done.station.Identity(), done.request.ReportData(), record,
	)
}

func saveTransactionEvent(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[transactionevent.Request, transactionevent.Response],
	record events.Record,
) error {
	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveTransactionEvent(
		ctx, done.station.Identity(), done.request, record,
	)
}
