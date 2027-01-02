//go:build !functional && !integration

package chargingstation_test

import (
	"strconv"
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

// The transactions of [newerTrigger], and what the tests say.
const (
	olderTx      = "T1"
	heldTx       = "T2"
	firstMayNot  = "the first EVSE may not send: %+v"
	secondMayNot = "the second EVSE may not send: %+v"
	notAgain     = "the event may not go again: %+v"
	thirdMay     = "the third EVSE may send: %+v"
)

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
		Once: true, Accepted: false, Since: notAccepted,
		Done: nil, Events: nil,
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

// newerTrigger returns a pending Charging Station with three triggers. It
// sent an event for the one for every EVSE. Then it accepted the one for the
// first EVSE and sent an event that needed no instruction, and that names no
// EVSE. The last one is for the second EVSE.
func newerTrigger(t *testing.T) chargingstation.ChargingStation {
	t.Helper()

	const (
		firstEvse, secondEvse = 1, 2
		seqNo                 = 1
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))

	station := sendsAll(t, asksForEvents(t, boot(t,
		chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), []*int32{nil}),
		[]chargingstation.Message{numbered(olderTx, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t, station, []*int32{one}),
		[]chargingstation.Message{numbered(heldTx, seqNo, nil)})

	return asksForEvents(t,
		boot(t, station, types.RegistrationStatusEnumTypePending),
		[]*int32{two})
}

// keepsOlderEvent checks that the older event of [newerTrigger] keeps its
// place when the other transaction names the second EVSE: the trigger for
// every EVSE stays over for the third EVSE (B02.FR.09), and the trigger for
// the first EVSE is free (B02.FR.02).
func keepsOlderEvent(t *testing.T, station chargingstation.ChargingStation) {
	t.Helper()

	const (
		firstEvse, secondEvse, thirdEvse = 1, 2, 3
		seqNo, nextSeqNo                 = 1, 2
		lastTx                           = "T3"
	)

	station = sendsAll(t, station, []chargingstation.Message{
		numbered(heldTx, nextSeqNo, new(int32(secondEvse))),
	})

	if station.MaySend(numbered(lastTx, seqNo, new(int32(thirdEvse)))) {
		t.Errorf(thirdMay, station.Triggered())
	}

	if !station.MaySend(numbered(lastTx, seqNo, new(int32(firstEvse)))) {
		t.Errorf(firstMayNot, station.Triggered())
	}
}

// A trigger that gets free takes only the events that came after the
// Charging Station accepted it. An event that came before was not its
// answer. So that event keeps its place in an older trigger, which stays
// over (B02.FR.09).
func TestChargingStation_Sent_eventLeavesNewerTrigger(t *testing.T) {
	t.Parallel()

	keepsOlderEvent(t, newerTrigger(t))
}

// An instruction that an older version stored does not say since when it
// counts. Then a trigger that gets free takes only the events that came
// after the event that held it, so an older event keeps its place too
// (B02.FR.09).
func TestChargingStation_Sent_eventLeavesStoredTrigger(t *testing.T) {
	t.Parallel()

	stored := boot(t, boot(t,
		chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), types.RegistrationStatusEnumTypePending)

	for _, kept := range newerTrigger(t).Triggered() {
		kept.Since = notAccepted
		stored = stored.Trigger(kept)
	}

	keepsOlderEvent(t, stored)
}

// A trigger that gets free takes every event that came after the Charging
// Station accepted it, also one that it lost when it seemed to be over. So
// another event that a trigger asked for in between does not change the
// answer (B02.FR.02).
func TestChargingStation_MaySend_freeAgainAfterOtherEvent(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse, thirdEvse, fourthEvse = 1, 2, 3, 4
		seqNo, nextSeqNo                             = 1, 2
		firstTx, secondTx, thirdTx, fourthTx         = "T1", "T2", "T3", "T4"
	)

	two, three := new(int32(secondEvse)), new(int32(thirdEvse))
	four := new(int32(fourthEvse))

	station := boot(t, chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted)
	for _, sent := range []struct {
		evseId        int32
		transactionId string
	}{{firstEvse, firstTx}, {secondEvse, thirdTx}, {thirdEvse, secondTx}} {
		station = sendsAll(t,
			asksForEvents(t, station, []*int32{new(sent.evseId)}),
			[]chargingstation.Message{numbered(sent.transactionId, seqNo, nil)})
	}

	station = sendsAll(t,
		boot(t, station, types.RegistrationStatusEnumTypePending),
		[]chargingstation.Message{numbered(firstTx, nextSeqNo, three)})
	last := numbered(secondTx, nextSeqNo, two)

	if !station.MaySend(last) {
		t.Errorf(secondMayNot, station.Triggered())
	}

	station = sendsAll(t, asksForEvents(t, station, []*int32{four}),
		[]chargingstation.Message{numbered(fourthTx, seqNo, four)})

	if !station.MaySend(last) {
		t.Errorf("the second EVSE may not send after another event: %+v",
			station.Triggered())
	}
}

// fullOfBeats returns the Charging Station with 63 instructions: it got
// triggers for a Heartbeat until the instructions that are over went, and
// then it sent one Heartbeat.
func fullOfBeats(
	t *testing.T,
	station chargingstation.ChargingStation,
) chargingstation.ChargingStation {
	t.Helper()

	const (
		beats = 63
		last  = beats - 1
	)

	for call := range beats {
		station = station.Trigger(told(
			strconv.Itoa(call), ocpp201j.ActionHeartbeat, true,
		))
	}

	station, changed := station.Accept(strconv.Itoa(last))
	if !changed {
		t.Fatal("the last Heartbeat is not accepted")
	}

	return sendsAll(t, station, []chargingstation.Message{
		about(ocpp201j.ActionHeartbeat, reportId),
	})
}

// The number of an event is never lower than the Since of an instruction
// that the Charging Station still has, also when the events with higher
// numbers went with their instructions. So a trigger that gets free still
// takes the event that came in between (B02.FR.02).
func TestChargingStation_MaySend_freeAfterEventsWent(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse, goneEvse = 1, 2, 3
		seqNo, nextSeqNo                = 1, 2
		// gone is the number of events that go with their instructions.
		gone = 3
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))

	station := boot(t, chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted)

	for index := range int32(gone) {
		evseId := new(goneEvse + index)
		station = sendsAll(t, asksForEvents(t, station, []*int32{evseId}),
			[]chargingstation.Message{
				numbered("gone"+strconv.Itoa(int(index)), seqNo, evseId),
			})
	}

	station = sendsAll(t,
		fullOfBeats(t, asksForEvents(t, station, []*int32{one})),
		[]chargingstation.Message{numbered(heldTx, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t,
		boot(t, station, types.RegistrationStatusEnumTypePending),
		[]*int32{two}), []chargingstation.Message{numbered("T3", seqNo, nil)})

	if !station.MaySend(numbered(heldTx, nextSeqNo, two)) {
		t.Errorf(secondMayNot, station.Triggered())
	}
}

// An event that needed no instruction holds a place only as long as it can
// be the answer. When its transaction names its EVSE, its only place left
// can be one that an event took that did need an instruction. Then it was
// no answer, and it goes. The other event keeps its place, so the Charging
// Station can send it again (E13.FR.02), and no other event of that EVSE
// gets a place (B02.FR.09).
func TestChargingStation_Sent_freeEventGivesWay(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse = 1, 2
		seqNo, nextSeqNo      = 1, 2
		lastTx                = "T3"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	taken := numbered(olderTx, seqNo, two)

	station := sendsAll(t, asksForEvents(t, boot(t,
		chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), []*int32{one, two}),
		[]chargingstation.Message{numbered(heldTx, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t,
		boot(t, station, types.RegistrationStatusEnumTypePending),
		[]*int32{one}),
		[]chargingstation.Message{numbered(lastTx, seqNo, one), taken})
	station = sendsAll(t, asksForEvents(t, station, []*int32{two}),
		[]chargingstation.Message{numbered(heldTx, nextSeqNo, two)})

	if !station.MaySend(taken) {
		t.Errorf(notAgain, station.Triggered())
	}

	if station.MaySend(numbered("T4", seqNo, two)) {
		t.Errorf("a third event of the EVSE may go: %+v",
			station.Triggered())
	}
}

// The event that takes the place can be of the same transaction: it left
// out the EVSE, and it needed an instruction. When the transaction names its
// EVSE, that event is on it too. So the event that needed no instruction
// goes, the other one can go again (E13.FR.02), and the trigger of the
// other EVSE is free (B02.FR.02).
func TestChargingStation_Sent_freeEventGivesWayToOwnTransaction(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse   = 1, 2
		seqNo, nextSeqNo, third = 1, 2, 3
		lastTx                  = "T3"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	taken := numbered(heldTx, nextSeqNo, nil)

	station := sendsAll(t, asksForEvents(t, boot(t,
		chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), []*int32{one, two}),
		[]chargingstation.Message{numbered(heldTx, seqNo, nil)})
	station = sendsAll(t,
		boot(t, station, types.RegistrationStatusEnumTypePending),
		[]chargingstation.Message{taken})
	station = sendsAll(t, asksForEvents(t, station, []*int32{two}),
		[]chargingstation.Message{numbered(heldTx, third, two)})

	if !station.MaySend(taken) {
		t.Errorf(notAgain, station.Triggered())
	}

	if station.MaySend(numbered(lastTx, seqNo, two)) {
		t.Errorf("a third event of the EVSE may go: %+v",
			station.Triggered())
	}

	if !station.MaySend(numbered(lastTx, seqNo, one)) {
		t.Errorf(firstMayNot, station.Triggered())
	}
}

// The event that names the EVSE of its transaction can also be one that
// ends an instruction for every EVSE, which the first message of an accepted
// Charging Station does. An earlier event of that transaction that needed
// no instruction then leaves the trigger of another EVSE too (B02.FR.02).
// The event that ended the instruction can come again (E13.FR.02), and no
// other event of its EVSE gets a place (B02.FR.09).
func TestChargingStation_Sent_endingEventLeavesOtherEVSE(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse = 1, 2
		seqNo, nextSeqNo      = 1, 2
		lastTx                = "T3"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	ending := numbered(heldTx, nextSeqNo, two)

	station := sendsAll(t, asksForEvents(t, boot(t,
		chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), []*int32{one}),
		[]chargingstation.Message{numbered(heldTx, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t, station, []*int32{nil}),
		[]chargingstation.Message{ending})
	station = boot(t, station, types.RegistrationStatusEnumTypePending)

	if !station.MaySend(numbered(lastTx, seqNo, one)) {
		t.Errorf(firstMayNot, station.Triggered())
	}

	if !station.MaySend(ending) {
		t.Errorf(notAgain, station.Triggered())
	}

	if station.MaySend(numbered(lastTx, seqNo, two)) {
		t.Errorf("the second EVSE may send: %+v", station.Triggered())
	}
}

// The trigger that gets free by an event that ends an instruction for every
// EVSE is also free for an event that came in between. So the trigger that
// kept that event can ask for another one (B02.FR.02).
func TestChargingStation_Sent_endingEventFreesForEventBetween(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse = 1, 2
		seqNo, nextSeqNo      = 1, 2
		lastTx                = "T3"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))

	station := sendsAll(t, asksForEvents(t, boot(t,
		chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), []*int32{one}),
		[]chargingstation.Message{numbered(heldTx, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t, station, []*int32{two}),
		[]chargingstation.Message{numbered(olderTx, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t, station, []*int32{nil}),
		[]chargingstation.Message{numbered(heldTx, nextSeqNo, two)})
	station = boot(t, station, types.RegistrationStatusEnumTypePending)

	if !station.MaySend(numbered(lastTx, seqNo, two)) {
		t.Errorf(secondMayNot, station.Triggered())
	}

	station = sendsAll(t, station,
		[]chargingstation.Message{numbered(lastTx, seqNo, two)})

	if station.MaySend(numbered("T4", seqNo, one)) {
		t.Errorf("a third event may go: %+v", station.Triggered())
	}
}

// An instruction for every EVSE that the Charging Station ended stays over
// when another trigger gets free. The trigger that gets free does not take
// the event that ended the instruction: that event stays with what is left
// of the instruction, which only matches its repeat. So the ended
// instruction asks for no new event: an EVSE that no open trigger names
// gets SecurityError (B02.FR.09).
func TestChargingStation_Sent_endedInstructionStaysOver(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse, thirdEvse = 1, 2, 3
		seqNo, nextSeqNo                 = 1, 2
		between, lastTx                  = "T3", "T4"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))

	station := sendsAll(t, asksForEvents(t, boot(t,
		chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), []*int32{one}),
		[]chargingstation.Message{numbered(heldTx, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t, station, []*int32{nil}),
		[]chargingstation.Message{numbered(between, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t, station, []*int32{nil}),
		[]chargingstation.Message{numbered(heldTx, nextSeqNo, two)})
	station = boot(t, station, types.RegistrationStatusEnumTypePending)

	if station.MaySend(numbered(lastTx, seqNo, new(int32(thirdEvse)))) {
		t.Errorf(thirdMay, station.Triggered())
	}

	if !station.MaySend(numbered(lastTx, seqNo, one)) {
		t.Errorf(firstMayNot, station.Triggered())
	}

	if !station.MaySend(numbered(between, seqNo, nil)) {
		t.Errorf(notAgain, station.Triggered())
	}
}

// The same holds when the trigger gets free while the status is Pending: the
// event that names the EVSE of the transaction then answers a trigger for
// that EVSE (B02.FR.09).
func TestChargingStation_Sent_endedInstructionStaysOverWhilePending(
	t *testing.T,
) {
	t.Parallel()

	const (
		firstEvse, secondEvse, thirdEvse = 1, 2, 3
		seqNo, nextSeqNo                 = 1, 2
		between, lastTx                  = "T3", "T4"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))

	station := sendsAll(t, asksForEvents(t, boot(t,
		chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), []*int32{one}),
		[]chargingstation.Message{numbered(heldTx, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t, station, []*int32{nil}),
		[]chargingstation.Message{numbered(between, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t,
		boot(t, station, types.RegistrationStatusEnumTypePending),
		[]*int32{two},
	), []chargingstation.Message{numbered(heldTx, nextSeqNo, two)})

	if station.MaySend(numbered(lastTx, seqNo, new(int32(thirdEvse)))) {
		t.Errorf(thirdMay, station.Triggered())
	}

	if !station.MaySend(numbered(lastTx, seqNo, one)) {
		t.Errorf(firstMayNot, station.Triggered())
	}
}
