//go:build !functional && !integration

package chargingstation_test

import (
	"testing"

	"github.com/evcorehq/ocpp201/chargingstation"
	"github.com/evcorehq/ocpp201j"
	types "github.com/evcorehq/ocpp201types"
)

// An event that needed no instruction holds the trigger of an EVSE only as
// long as its transaction can be on that EVSE. An event that came in between
// can be the answer to that trigger. So when the transaction names another
// EVSE, both events that the triggers asked for have a place (B02.FR.02), and
// a third one has none (B02.FR.09).
func TestChargingStation_Sent_eventBetweenLeavesOtherEVSE(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse = 1, 2
		seqNo, nextSeqNo      = 1, 2
		sameTx, otherTx       = "T2", "T1"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	third := numbered("T3", seqNo, nil)

	station := asksForEvents(t, sentBeforePending(t, one, sameTx),
		[]*int32{two})
	station = sendsAll(t, station,
		[]chargingstation.Message{numbered(otherTx, seqNo, nil)})

	if station.MaySend(third) {
		t.Errorf("a third event may go: %+v", station.Triggered())
	}

	station = sendsAll(t, station,
		[]chargingstation.Message{numbered(sameTx, nextSeqNo, two)})

	if station.MaySend(third) {
		t.Errorf("a third event may go after both: %+v", station.Triggered())
	}
}

// onConnector returns the message with the connector.
func onConnector(
	message chargingstation.Message, connectorId int32,
) chargingstation.Message {
	message.ConnectorId = &connectorId

	return message
}

// A trigger for one connector gets free when the event that held it needed
// no instruction and its transaction names another EVSE. An earlier event of
// another connector of its EVSE was not its answer, so that event keeps its
// place in the trigger for every EVSE (B02.FR.09). The connector of the
// trigger can still send (B02.FR.02).
func TestChargingStation_Sent_eventLeavesConnector(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse   = 1, 2
		asked, otherConnector   = 1, 2
		seqNo, nextSeqNo        = 1, 2
		sameTx, otherTx, lastTx = "T1", "T2", "T3"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))

	station := accepted(t, boot(t,
		chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), chargingstation.Instruction{
		Message: onConnector(event("", one), asked), MessageId: "connector",
		Once: true, Accepted: false, Done: nil, Events: nil,
	})
	station = sendsAll(t, station,
		[]chargingstation.Message{numbered(sameTx, seqNo, nil)})
	station = asksForEvents(t,
		boot(t, station, types.RegistrationStatusEnumTypePending),
		[]*int32{nil, two})
	station = sendsAll(t, station, []chargingstation.Message{
		onConnector(numbered(otherTx, seqNo, one), otherConnector),
		numbered(sameTx, nextSeqNo, two),
	})

	again := onConnector(numbered(lastTx, seqNo, one), otherConnector)
	if station.MaySend(again) {
		t.Errorf("the other connector may send again: %+v",
			station.Triggered())
	}

	if !station.MaySend(onConnector(numbered(lastTx, seqNo, one), asked)) {
		t.Errorf("the connector of the trigger may not send: %+v",
			station.Triggered())
	}
}

// A trigger that gets free takes only the events that came after the event
// that held it. An event that came before that one, and before the trigger,
// was not its answer. So it keeps its place in an older trigger, which stays
// over (B02.FR.09).
func TestChargingStation_Sent_eventLeavesNewerTrigger(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse, thirdEvse = 1, 2, 3
		seqNo, nextSeqNo                 = 1, 2
		olderTx, sameTx, lastTx          = "T1", "T2", "T3"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))

	station := sendsAll(t, asksForEvents(t, boot(t,
		chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), []*int32{nil}),
		[]chargingstation.Message{numbered(olderTx, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t, station, []*int32{one}),
		[]chargingstation.Message{numbered(sameTx, seqNo, nil)})
	station = asksForEvents(t,
		boot(t, station, types.RegistrationStatusEnumTypePending),
		[]*int32{two})
	station = sendsAll(t, station,
		[]chargingstation.Message{numbered(sameTx, nextSeqNo, two)})

	if station.MaySend(numbered(lastTx, seqNo, new(int32(thirdEvse)))) {
		t.Errorf("the third EVSE may send: %+v", station.Triggered())
	}

	if !station.MaySend(numbered(lastTx, seqNo, one)) {
		t.Errorf("the first EVSE may not send: %+v", station.Triggered())
	}
}
