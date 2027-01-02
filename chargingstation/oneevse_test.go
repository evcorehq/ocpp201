//go:build !functional && !integration

package chargingstation_test

import (
	"strconv"
	"testing"

	"github.com/evcorehq/ocpp201/chargingstation"
	"github.com/evcorehq/ocpp201j"
)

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

// The search for the EVSE of each transaction starts with the transaction
// that has the most events: it has the fewest EVSEs to be on. So a
// transaction with three events finds the only EVSE with three triggers,
// also after five transactions with two events each (B02.FR.02).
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
		transactionId := "T" + strconv.Itoa(transaction+widest)
		station = sendsAll(t, station, []chargingstation.Message{
			numbered(transactionId, seqNo, nil),
			numbered(transactionId, nextSeqNo, nil),
		})
	}

	if !station.MaySend(numbered(lastTx, lastSeqNo, nil)) {
		t.Error("the transaction with three events may not send the third")
	}
}
