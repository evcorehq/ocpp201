//go:build !functional && !integration

package chargingstation_test

import (
	"strconv"
	"testing"

	"github.com/evcorehq/ocpp201/chargingstation"
	"github.com/evcorehq/ocpp201j"
)

// transactionPrefix starts the transactionId of a transaction with a number.
const transactionPrefix = "T"

// numbered returns an event of the transaction with the seqNo. It names the
// EVSE only when evseId is not nil.
func numbered(
	transactionId string,
	seqNo int32,
	evseId *int32,
) chargingstation.Message {
	message := event(transactionId, evseId)
	message.SeqNo = &seqNo

	return message
}

// A transaction is on one EVSE. Two triggers for two EVSEs ask for an event of
// each of them, so they do not ask for two events of one transaction, also when
// those leave out the EVSE (E01.FR.16). The other EVSE can still send its
// event (B02.FR.02, B02.FR.09).
func TestChargingStation_MaySend_secondEventOfTransaction(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse = 1, 2
		seqNo, nextSeqNo      = 1, 2
		sameTx, otherTx       = "T1", "T2"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))

	station := sendsAll(t, askedForEvents(t, []*int32{one, two}),
		[]chargingstation.Message{numbered(sameTx, seqNo, nil)})

	if station.MaySend(numbered(sameTx, nextSeqNo, nil)) {
		t.Errorf("a second event of the transaction may go: %+v",
			station.Triggered())
	}

	if !station.MaySend(numbered(otherTx, seqNo, two)) {
		t.Errorf("the event of the other EVSE may not go: %+v",
			station.Triggered())
	}
}

// An event without an EVSE that completed the only trigger tells the EVSE of
// its transaction. A later trigger for another EVSE does not ask for an event
// of that transaction.
func TestChargingStation_MaySend_eventAfterCompletedTrigger(t *testing.T) {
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

	if station.MaySend(numbered(sameTx, nextSeqNo, nil)) {
		t.Errorf("an event of the first EVSE may go: %+v",
			station.Triggered())
	}

	if !station.MaySend(numbered(otherTx, seqNo, two)) {
		t.Errorf("the event of the second EVSE may not go: %+v",
			station.Triggered())
	}
}

// The EVSE that a completed trigger tells also counts for a trigger for every
// EVSE: that one asks for one event of the EVSE.
func TestChargingStation_MaySend_everyEVSEAfterCompletedTrigger(t *testing.T) {
	t.Parallel()

	const (
		evse           = 3
		seqNo          = 1
		first, second  = "T1", "T2"
		laterSeqNo     = 2
		afterThatSeqNo = 3
	)

	three := new(int32(evse))

	station := sendsAll(t, askedForEvents(t, []*int32{three}),
		[]chargingstation.Message{numbered(first, seqNo, nil)})
	station = sendsAll(t, asksForEvents(t, station, []*int32{nil}),
		[]chargingstation.Message{numbered(second, seqNo, three)})

	if station.MaySend(numbered(first, laterSeqNo, nil)) ||
		station.MaySend(numbered(second, afterThatSeqNo, nil)) {
		t.Errorf("a second event of the EVSE may go: %+v",
			station.Triggered())
	}
}

// A transaction can send one event for a trigger for its EVSE and one for each
// trigger for every EVSE, and no more. Its EVSE is then one of those that a
// trigger names, so another transaction cannot have both places of each EVSE.
func TestChargingStation_MaySend_transactionChoosesEVSE(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse   = 1, 2
		firstSeqNo, secondSeqNo = 0, 1
		own, other, third       = "T1", "T2", "T3"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))

	sent := []chargingstation.Message{
		numbered(own, firstSeqNo, nil), numbered(own, secondSeqNo, nil),
	}

	station := sendsAll(t, askedForEvents(t, []*int32{one, two, nil}), sent)

	if station.MaySend(numbered(own, secondEvse, nil)) {
		t.Errorf("a third event may go: %+v", station.Triggered())
	}

	// The other transaction is on the second EVSE, so the first one has
	// the first EVSE.
	station = sendsAll(t, station, []chargingstation.Message{
		numbered(other, firstSeqNo, two), numbered(other, secondSeqNo, two),
	})

	if station.MaySend(numbered(third, firstEvse, one)) {
		t.Errorf("an event of the first EVSE may go: %+v",
			station.Triggered())
	}
}

// A Charging Station can send an event of each transaction for an instruction
// for every EVSE, and the CSMS does not know how many it has. The instruction
// keeps each of them: a Charging Station that sends one of them again with a
// new seqNo gets no second place (B02.FR.09).
func TestChargingStation_Sent_keepsEveryEvent(t *testing.T) {
	t.Parallel()

	const (
		seqNo, nextSeqNo = 1, 2
		// sent is more than the number of EVSEs of a large Charging Station.
		sent           = 300
		oldest, newest = 0, sent - 1
	)

	messages := make([]chargingstation.Message, sent)
	for index := range messages {
		messages[index] = numbered("T"+strconv.Itoa(index), seqNo, nil)
	}

	station := sendsAll(t, askedForEvents(t, []*int32{nil}), messages)

	for _, kept := range station.Triggered() {
		if len(kept.Events) != sent {
			t.Errorf("kept %d events, want %d", len(kept.Events), sent)
		}
	}

	if !station.MaySend(messages[oldest]) ||
		!station.MaySend(messages[newest]) {
		t.Errorf("an event may not go again: %+v", station.Triggered())
	}

	*messages[oldest].SeqNo = nextSeqNo

	if station.MaySend(messages[oldest]) {
		t.Error("a second event of the first transaction may go")
	}
}

// When there are too many instructions, the oldest one that is over goes. The
// other ones keep all their events: a transaction that sent its event for an
// instruction for every EVSE gets no second place (B02.FR.09).
func TestChargingStation_Trigger_fullKeepsEvents(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse = 1, 2
		seqNo, nextSeqNo      = 1, 2
		// beats fills the list next to the two instructions for events.
		beats = 63
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))

	station := sendsAll(t, askedForEvents(t, []*int32{nil}),
		[]chargingstation.Message{
			numbered("A", seqNo, two), numbered("C", seqNo, one),
		})
	station = sendsAll(t, asksForEvents(t, station, []*int32{one}),
		[]chargingstation.Message{numbered("B", seqNo, one)})

	for call := range beats {
		station = station.Trigger(told(
			"beat"+strconv.Itoa(call), ocpp201j.ActionHeartbeat, true,
		))
	}

	if station.MaySend(numbered("A", nextSeqNo, nil)) {
		t.Errorf("a second event may go: %+v", station.Triggered())
	}
}

// When the search for the EVSE of each transaction runs out of steps, a
// second one starts with the transaction that has the most events: it has
// the fewest EVSEs to be on. So a transaction with three events finds the
// only EVSE with three triggers, also after five transactions with two
// events each (B02.FR.02).
func TestChargingStation_MaySend_mostEventsFirst(t *testing.T) {
	t.Parallel()

	const (
		evses, widest       = 6, 1
		seqNo, nextSeqNo    = 1, 2
		lastSeqNo, lastTx   = 3, "T6"
		triggersOfEachOther = 2
	)

	asked := []*int32{new(int32(widest))}
	for evseId := int32(widest); evseId <= evses; evseId++ {
		for range triggersOfEachOther {
			asked = append(asked, new(evseId))
		}
	}

	station := askedForEvents(t, asked)

	for transaction := range evses {
		transactionId := transactionPrefix + strconv.Itoa(transaction+widest)
		station = sendsAll(t, station, []chargingstation.Message{
			numbered(transactionId, seqNo, nil),
			numbered(transactionId, nextSeqNo, nil),
		})
	}

	if !station.MaySend(numbered(lastTx, lastSeqNo, nil)) {
		t.Error("the transaction with three events may not send the third")
	}
}

// The first search takes the transactions in the order in which they joined
// it. So the transactions of the Charging Station can fill every EVSE to its
// last trigger when they come in an order that fits: each pair of EVSEs
// takes transactions with 6, 2 and 2 events and with 5, 3 and 2 events. The
// Charging Station may send each of those events (B02.FR.02). A search that
// starts with the transaction that has the most events runs out of steps
// here.
func TestChargingStation_MaySend_inOrderOfArrival(t *testing.T) {
	t.Parallel()

	const (
		evses, triggersOfEach  = 6, 10
		most, more, some, few  = 6, 5, 3, 2
		rounds, transactionsOf = 3, 6
	)

	station := askedForEvents(t, timesEach(evses, triggersOfEach))

	for round := range rounds {
		station = sendsTransactions(
			t, station, round*transactionsOf,
			[]int32{most, few, few, more, some, few},
		)
	}
}

// timesEach returns each EVSE from 1 to evses, each of them times times.
func timesEach(evses int32, times int) []*int32 {
	const firstEvse, empty = 1, 0

	asked := make([]*int32, empty, int(evses)*times)

	for evseId := int32(firstEvse); evseId <= evses; evseId++ {
		for range times {
			asked = append(asked, new(evseId))
		}
	}

	return asked
}

// sendsTransactions returns the Charging Station after it sent the events of
// one new transaction for each count, with as many events as the count says
// and without an EVSE. after is the number of transactions before them. The
// test fails when the Charging Station may not send one of the events.
func sendsTransactions(
	t *testing.T,
	station chargingstation.ChargingStation,
	after int,
	counts []int32,
) chargingstation.ChargingStation {
	t.Helper()

	const firstSeqNo = 1

	for index, events := range counts {
		transactionId := transactionPrefix + strconv.Itoa(after+index)

		for seqNo := int32(firstSeqNo); seqNo <= events; seqNo++ {
			station = sendsAll(t, station, []chargingstation.Message{
				numbered(transactionId, seqNo, nil),
			})
		}
	}

	return station
}
