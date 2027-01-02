package dispatch

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/evcorehq/ocpp201/chargingstation"
	"github.com/evcorehq/ocpp201/store"
	"github.com/evcorehq/ocpp201/transaction"
	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/getbasereport"
	"github.com/evcorehq/ocpp201messages/getreport"
	"github.com/evcorehq/ocpp201messages/transactionevent"
	"github.com/evcorehq/ocpp201messages/triggermessage"
	types "github.com/evcorehq/ocpp201types"
)

// Answered notes the answer of the Charging Station to a CALL of the CSMS.
// While the registration status is Pending, the station may send the message
// that a TriggerMessage, a GetBaseReport or a GetReport asked for only after it
// accepted that CALL (B02.FR.09): it "SHALL first send the TriggerMessage
// response, before sending the requested message" (F06.FR.04).
//
// action is the Action of the CALL, signed or not. It is empty for an answer
// that came after the CALL timed out, when the caller does not know the CALL
// any more: the message ID of the answer names it. An answer to any other CALL
// changes nothing.
//
// Call it while no other message of the same Charging Station is handled.
func (d *Dispatcher) Answered(
	ctx context.Context,
	identity ocpp201j.ChargingStationIdentity,
	action ocpp201j.Action,
	answer ocpp201j.Message,
) error {
	if action != "" && !instructs(unsigned(action)) {
		return nil
	}

	return d.end(ctx, identity, func(
		station chargingstation.ChargingStation,
	) (chargingstation.ChargingStation, bool) {
		if isAccepted(answer) {
			return station.Accept(answer.MessageId().String())
		}

		return station.Refuse(answer.MessageId().String())
	})
}

// Discard ends the instruction of a CALL that never went out. No answer can
// belong to such a CALL, so none may let the Charging Station send a message
// (B02.FR.09). For any other CALL, and for one that the Charging Station
// answered, it changes nothing.
//
// Call it while no message of the same Charging Station is handled, and never
// for a CALL that went out: its answer can still come.
func (d *Dispatcher) Discard(
	ctx context.Context,
	identity ocpp201j.ChargingStationIdentity,
	messageId string,
) error {
	return d.end(ctx, identity, func(
		station chargingstation.ChargingStation,
	) (chargingstation.ChargingStation, bool) {
		return station.Refuse(messageId)
	})
}

// end changes an instruction of the Charging Station, and saves the station
// when change reports true.
func (d *Dispatcher) end(
	ctx context.Context,
	identity ocpp201j.ChargingStationIdentity,
	change func(chargingstation.ChargingStation) (
		chargingstation.ChargingStation, bool,
	),
) error {
	station, err := d.station(ctx, identity)
	if err != nil {
		return err
	}

	changed, ok := change(station)
	if !ok {
		return nil
	}

	return d.save(ctx, changed)
}

// save saves the Charging Station without an event.
func (d *Dispatcher) save(
	ctx context.Context,
	station chargingstation.ChargingStation,
) error {
	err := d.store.SaveChargingStation(ctx, station)
	if err != nil {
		return fmt.Errorf("dispatch: save: %w", err)
	}

	return nil
}

// run calls the handler of a CALL. A CALL that completes an instruction ends it
// first: when the store cannot save that, nothing is handled, so the Charging
// Station can send the message again without a second record of it. After the
// handler, a fault of the store could let the Charging Station send the message
// of one trigger twice (B02.FR.09). When the handler refuses the message or
// fails, the instruction opens again. When the store cannot save that either,
// it stays closed, and the CSMS has to ask again: it never lets in a message
// that it did not ask for.
func (d *Dispatcher) run(
	ctx context.Context,
	handle handler,
	station chargingstation.ChargingStation,
	call ocpp201j.Call,
	sent sent,
) (json.RawMessage, error) {
	ask := func(station chargingstation.ChargingStation) (
		json.RawMessage, error,
	) {
		payload, err := handle(ctx, d, station, call)
		if err != nil {
			err = fmt.Errorf(wrapAction, call.Action(), err)
		}

		return payload, err
	}

	ended, completes := completed(station, sent)
	if !completes {
		return ask(station)
	}

	err := d.save(ctx, ended)
	if err != nil {
		return nil, err
	}

	payload, fault := ask(ended)
	if payload != nil {
		return payload, fault
	}

	err = d.reopen(ctx, station)
	if err != nil {
		return nil, err
	}

	return nil, fault
}

// notAccepted is the Since of an instruction that the Charging Station has
// not accepted yet.
const notAccepted = 0

// reopenTimeout is how long the Dispatcher waits for the store to open an
// instruction again.
const reopenTimeout = 5 * time.Second

// reopen saves the station with its instruction again. It does so also when
// ctx is over, which can be why the handler failed.
func (d *Dispatcher) reopen(
	ctx context.Context,
	station chargingstation.ChargingStation,
) error {
	ctx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx), reopenTimeout,
	)
	defer cancel()

	return d.save(ctx, station)
}

// sent is what a CALL of the Charging Station is about.
type sent struct {
	message chargingstation.Message
	// last is false when the CALL is a NotifyReportRequest and more parts of
	// its report follow.
	last bool
	// moved is true when the CALL is a TransactionEventRequest of a pending
	// Charging Station that names another EVSE than the one that the CSMS
	// knows for its transaction. No trigger asked for it (B02.FR.09).
	moved bool
}

// completed returns the station without the instruction that the message
// completes, and false when it completes none.
func completed(
	station chargingstation.ChargingStation,
	sent sent,
) (chargingstation.ChargingStation, bool) {
	if !sent.last {
		return station, false
	}

	return station.Sent(sent.message)
}

// about returns what a CALL of the Charging Station is about, as messageOf
// does. A TransactionEventRequest names the EVSE of its transaction only once
// (E01.FR.16). When a pending Charging Station leaves it out, about adds the
// EVSE that an earlier event of the transaction named. The CSMS knows it, so
// a trigger for another EVSE did not ask for the event (B02.FR.09). A
// transaction stays on its EVSE, so an event that names another EVSE than
// that one is marked as moved. A repeat of an event stays as the Charging
// Station sent it: it is the same message as before (E13.FR.02).
func (d *Dispatcher) about(
	ctx context.Context,
	station chargingstation.ChargingStation,
	call ocpp201j.Call,
) (sent, error) {
	message, last := messageOf(call)
	about := sent{message: message, last: last, moved: false}

	pending := station.RegistrationStatus() ==
		types.RegistrationStatusEnumTypePending
	if !pending || call.Action() != ocpp201j.ActionTransactionEvent ||
		message.TransactionId == nil || station.Repeats(message) {
		return about, nil
	}

	stored, err := d.stored(ctx, station.Identity(), *message.TransactionId)
	if err != nil {
		return about, err
	}

	known := evseOf(stored)
	if message.EvseId == nil {
		about.message.EvseId = known

		return about, nil
	}

	about.moved = known != nil && *known != *message.EvseId

	return about, nil
}

// stored returns the transaction as the store has it, or an empty one when
// the store has no transaction with that transactionId.
func (d *Dispatcher) stored(
	ctx context.Context,
	identity ocpp201j.ChargingStationIdentity,
	text string,
) (transaction.Transaction, error) {
	// The handler refuses a transactionId that is not valid.
	transactionId, valid := identifier(text)
	if !valid {
		return transaction.Transaction{}, nil
	}

	known, err := d.store.Transaction(ctx, identity, transactionId)
	if errors.Is(err, store.ErrNotFound) {
		return transaction.Transaction{}, nil
	}

	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("dispatch: load: %w", err)
	}

	return known, nil
}

// identifier returns the text as an identifierString of at most 36
// characters, and false when it is not one.
func identifier(text string) (types.IdentifierString36, bool) {
	value, err := types.NewIdentifierString36(text)

	return value, err == nil
}

// evseOf returns the EVSE that the first event of the transaction with an
// EVSE names, or nil.
func evseOf(known transaction.Transaction) *int32 {
	reported := known.Updated()

	started, isStarted := known.Started()
	if isStarted {
		reported = slices.Concat(
			[]transactionevent.Request{started}, reported,
		)
	}

	ended, isEnded := known.Ended()
	if isEnded {
		reported = append(reported, ended)
	}

	for _, event := range reported {
		if event.Evse() != nil {
			return new(event.Evse().Id().Value())
		}
	}

	return nil
}

// messageOf returns what a CALL of the Charging Station is about, and false
// when it is a NotifyReportRequest and more parts of its report follow. It
// leaves out what it cannot read: the handler refuses a payload that breaks a
// rule.
func messageOf(call ocpp201j.Call) (chargingstation.Message, bool) {
	type evse struct {
		Id          *number `json:"id"`
		ConnectorId *number `json:"connectorId"`
	}

	type info struct {
		Id *string `json:"transactionId"`
	}

	var fields struct {
		RequestId   *number `json:"requestId"`
		SeqNo       *number `json:"seqNo"`
		EvseId      *number `json:"evseId"`
		ConnectorId *number `json:"connectorId"`
		Evse        evse    `json:"evse"`
		Tbc         bool    `json:"tbc"`

		CertificateType certificateType `json:"certificateType"`
		TransactionInfo info            `json:"transactionInfo"`
	}

	_ = json.Unmarshal(call.Payload(), &fields)

	return chargingstation.Message{
		Action:    call.Action(),
		RequestId: (*int32)(fields.RequestId),
		EvseId:    (*int32)(cmp.Or(fields.EvseId, fields.Evse.Id)),
		ConnectorId: (*int32)(
			cmp.Or(fields.ConnectorId, fields.Evse.ConnectorId),
		),

		CertificateType: fields.CertificateType,
		TransactionId:   fields.TransactionInfo.Id,
		SeqNo:           (*int32)(fields.SeqNo),
	}, !fields.Tbc
}

// instructs reports whether a CALL with the Action can ask the Charging Station
// for a message (B02.FR.02).
func instructs(action ocpp201j.Action) bool {
	return action == ocpp201j.ActionTriggerMessage ||
		action == ocpp201j.ActionGetBaseReport ||
		action == ocpp201j.ActionGetReport
}

// isAccepted reports whether answer is a valid CALLRESULT with status Accepted.
// An answer that breaks the schema accepts nothing.
//
// The responses to a TriggerMessage, a GetBaseReport and a GetReport have the
// same fields, and the same status Accepted. So it reads each of them as a
// TriggerMessageResponse, also when nobody knows the Action any more.
func isAccepted(answer ocpp201j.Message) bool {
	result, ok := answer.(ocpp201j.CallResult)
	if !ok {
		return false
	}

	response, err := ocpp201j.DecodeResponse[triggermessage.Response](
		result.Payload(),
	)

	return err == nil &&
		response.Status() == types.TriggerMessageStatusEnumTypeAccepted
}

// askedFor returns the instruction in a CALL, and false when the CALL asks for
// no message.
func askedFor(call ocpp201j.Call) (chargingstation.Instruction, bool) {
	instruction := chargingstation.Instruction{
		MessageId: call.MessageId().String(),
		Message:   everyMessage(ocpp201j.ActionNotifyReport),
		Once:      false,
		Accepted:  false,
		Done:      nil, Events: nil, Since: notAccepted,
	}

	//nolint:exhaustive // Every other Action asks for no message.
	switch call.Action() {
	case ocpp201j.ActionGetBaseReport:
		request, err := ocpp201j.DecodeRequest[getbasereport.Request](
			call.Payload(),
		)
		instruction.RequestId = new(request.RequestId().Value())

		return instruction, err == nil
	case ocpp201j.ActionGetReport:
		request, err := ocpp201j.DecodeRequest[getreport.Request](
			call.Payload(),
		)
		instruction.RequestId = new(request.RequestId().Value())

		return instruction, err == nil
	case ocpp201j.ActionTriggerMessage:
		request, err := ocpp201j.DecodeRequest[triggermessage.Request](
			call.Payload(),
		)
		instruction.Message, instruction.Once = requested(request)

		return instruction, err == nil
	default:
		return instruction, false
	}
}

// requested returns the message that the request asks for, and whether it asks
// for one message. The three certificate triggers ask for a
// SignCertificateRequest. Every other value of requestedMessage is the name of
// its Action.
func requested(request triggermessage.Request) (
	chargingstation.Message, bool,
) {
	if purpose, ok := certificateOf(request.RequestedMessage()); ok {
		// The station may repeat the request (A02.FR.17).
		message := everyMessage(ocpp201j.ActionSignCertificate)
		message.CertificateType = purpose

		return message, false
	}

	action := ocpp201j.Action(request.RequestedMessage())

	//nolint:exhaustive // Every other message is sent once.
	switch action {
	case ocpp201j.ActionMeterValues, ocpp201j.ActionTransactionEvent,
		ocpp201j.ActionStatusNotification:
		// Without an evse, the request is for every one (F06.FR.11).
		return about(action, request.Evse())
	default:
		return everyMessage(action), true
	}
}

// certificateType is the purpose of a certificate.
type certificateType = types.CertificateSigningUseEnumType

// certificateOf returns the certificateType that a certificate trigger asks for
// (A02.FR.13), and whether the trigger is one. The type is empty for a combined
// certificate, which serves every purpose: the request need not name it.
func certificateOf(trigger types.MessageTriggerEnumType) (
	certificateType, bool,
) {
	//nolint:exhaustive // Every other value asks for no certificate.
	switch trigger {
	case types.MessageTriggerEnumTypeSignChargingStationCertificate:
		return types.CertificateSigningUseEnumTypeChargingStationCertificate,
			true
	case types.MessageTriggerEnumTypeSignV2GCertificate:
		return types.CertificateSigningUseEnumTypeV2GCertificate, true
	case types.MessageTriggerEnumTypeSignCombinedCertificate:
		return "", true
	default:
		return "", false
	}
}

// everyMessage returns the messages with the Action, for every EVSE and report.
func everyMessage(action ocpp201j.Action) chargingstation.Message {
	return chargingstation.Message{
		Action: action, RequestId: nil, EvseId: nil, ConnectorId: nil,
		CertificateType: "", TransactionId: nil, SeqNo: nil,
	}
}

// about returns the messages with the Action for evse, or for every one when it
// is nil, and whether that is one message.
func about(
	action ocpp201j.Action,
	evse *types.EVSEType,
) (chargingstation.Message, bool) {
	message := everyMessage(action)
	if evse == nil {
		return message, false
	}

	message.EvseId = new(evse.Id().Value())

	if connectorId := evse.ConnectorId(); connectorId != nil {
		message.ConnectorId = new(connectorId.Value())
	}

	return message, true
}
