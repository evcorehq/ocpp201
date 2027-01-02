//go:build !functional && !integration

package chargingstation_test

import (
	"testing"

	"github.com/evcorehq/ocpp201/chargingstation"
	"github.com/evcorehq/ocpp201j"
	types "github.com/evcorehq/ocpp201types"
)

// sentBeforePending returns a Charging Station that accepted a trigger for a
// TransactionEventRequest of the EVSE, sent an event of the transaction that
// names no EVSE, and then got the status Pending. It needed no instruction for
// that event.
func sentBeforePending(
	t *testing.T,
	evseId *int32,
	transactionId string,
) chargingstation.ChargingStation {
	t.Helper()

	const seqNo = 1

	station := sendsAll(t, asksForEvents(t, boot(t,
		chargingstation.New(ocpp201j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), []*int32{evseId}),
		[]chargingstation.Message{numbered(transactionId, seqNo, nil)})

	return boot(t, station, types.RegistrationStatusEnumTypePending)
}

// An event that needed no instruction can be the answer to a trigger or not.
// So it takes the place of the answer, and it does not tell the EVSE of its
// transaction: a later trigger for another EVSE can ask for an event of that
// transaction (B02.FR.02).
func TestChargingStation_MaySend_eventBeforePendingBindsNoEVSE(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse = 1, 2
		nextSeqNo             = 2
		sameTx, otherTx       = "T1", "T2"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	station := sentBeforePending(t, one, sameTx)

	if station.MaySend(numbered(otherTx, nextSeqNo, one)) {
		t.Errorf("the first EVSE may send again: %+v", station.Triggered())
	}

	station = asksForEvents(t, station, []*int32{two})

	if !station.MaySend(numbered(sameTx, nextSeqNo, nil)) {
		t.Errorf("the transaction may not send for the second EVSE: %+v",
			station.Triggered())
	}
}

// An event that needed no instruction was not the answer to a trigger for
// another EVSE than the one that its transaction names later. That trigger
// then still asks for the event of its EVSE (B02.FR.02).
func TestChargingStation_Sent_eventBeforePendingLeavesOtherEVSE(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse = 1, 2
		nextSeqNo             = 2
		sameTx, otherTx       = "T1", "T2"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	station := asksForEvents(t, sentBeforePending(t, one, sameTx),
		[]*int32{two})

	station = sendsAll(t, station,
		[]chargingstation.Message{numbered(sameTx, nextSeqNo, two)})

	if !station.MaySend(numbered(otherTx, nextSeqNo, one)) {
		t.Errorf("the first EVSE may not send: %+v", station.Triggered())
	}

	if station.MaySend(numbered(otherTx, nextSeqNo, two)) {
		t.Errorf("the second EVSE may send again: %+v", station.Triggered())
	}
}

// A pending Charging Station answered the trigger for one EVSE with an event
// that names no EVSE. Its transaction is on that EVSE, so the event is not
// asked for when the transaction names another EVSE later (E01.FR.16,
// B02.FR.09). The transaction of the other EVSE can still send.
func TestChargingStation_MaySend_namesOtherEVSEAfterTrigger(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse = 1, 2
		seqNo, nextSeqNo      = 1, 2
		sameTx, otherTx       = "T1", "T2"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))

	station := sendsAll(t, askedForEvents(t, []*int32{one}),
		[]chargingstation.Message{numbered(sameTx, seqNo, nil)})
	station = asksForEvents(t, station, []*int32{two})

	if station.MaySend(numbered(sameTx, nextSeqNo, two)) {
		t.Errorf("the transaction may be on two EVSEs: %+v",
			station.Triggered())
	}

	if !station.MaySend(numbered(otherTx, seqNo, two)) {
		t.Errorf("the second EVSE may not send: %+v", station.Triggered())
	}
}

// freeEvents returns how many of the events that the instructions keep needed
// no instruction.
func freeEvents(station chargingstation.ChargingStation) int {
	var count int

	for _, kept := range station.Triggered() {
		for _, event := range kept.Events {
			if event.Free {
				count++
			}
		}
	}

	return count
}

// The field Free is part of the stored state: it says that the event needed
// no instruction.
func TestChargingStation_Sent_marksEventBeforePending(t *testing.T) {
	t.Parallel()

	const (
		evse      = 1
		seqNo     = 1
		oneEvent  = 1
		noEvent   = 0
		transacId = "T1"
	)

	station := sentBeforePending(t, new(int32(evse)), transacId)
	if got := freeEvents(station); got != oneEvent {
		t.Errorf("%d events are free, want %d", got, oneEvent)
	}

	station = sendsAll(t, askedForEvents(t, []*int32{nil}),
		[]chargingstation.Message{numbered(transacId, seqNo, nil)})
	if got := freeEvents(station); got != noEvent {
		t.Errorf("%d events are free, want %d", got, noEvent)
	}

	if len(station.Triggered()) != oneEvent {
		t.Errorf("triggered = %+v", station.Triggered())
	}
}
