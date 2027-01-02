//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpp201/dispatch"
	"github.com/evcorehq/ocpp201/memstore"
	"github.com/evcorehq/ocpp201/transaction"
	"github.com/evcorehq/ocpp201j"
	types "github.com/evcorehq/ocpp201types"
)

const (
	// forThird and forFourth ask for the TransactionEventRequest of one EVSE.
	forThird  = `"TransactionEvent","evse":{"id":3}`
	forFourth = `"TransactionEvent","evse":{"id":4}`
)

// ofOther returns the first event of another transaction than eventOf has,
// with the EVSE.
func ofOther(evse string) string {
	return strings.Replace(fmt.Sprintf(eventOf, evse), "t1", "t2", oneTime)
}

// The CSMS knows the EVSE of a transaction from an event that came before
// the status Pending. A trigger for another EVSE does not ask for an event of
// that transaction, also when the event leaves out the EVSE (B02.FR.09). A
// trigger for its own EVSE does (B02.FR.02).
func TestDispatcher_trigger_knownEVSE(t *testing.T) {
	t.Parallel()

	const (
		event    = ocpp201j.ActionTransactionEvent
		onThird  = `,"evse":{"id":3}`
		onFourth = `,"evse":{"id":4}`
	)

	next := later(fmt.Sprintf(eventOf, ""))

	fix := bootedStation(t, bootAccepted)
	fix.expect(t, event, fmt.Sprintf(eventOf, onFourth), empty)
	fix = fix.boots(t, bootPending)
	fix.trigger(t, forThird)
	fix.expect(t, event, next, securityError)
	fix.expect(t, event, ofOther(onThird), empty)
	fix.trigger(t, forFourth)
	fix.expect(t, event, next, empty)
}

// A trigger for every EVSE asks for one event of each EVSE. The event of a
// transaction that the CSMS knows counts for its EVSE, also when it leaves out
// the EVSE: another transaction of that EVSE gets no second place
// (B02.FR.09). The case of a transactionId does not count (Part 2, 2.1.4).
func TestDispatcher_trigger_knownEVSEForEveryEVSE(t *testing.T) {
	t.Parallel()

	const (
		event    = ocpp201j.ActionTransactionEvent
		onFourth = `,"evse":{"id":4}`
	)

	fix := bootedStation(t, bootAccepted)
	fix.expect(t, event, fmt.Sprintf(eventOf, onFourth), empty)
	fix = fix.boots(t, bootPending)
	fix.trigger(t, eventTrigger)
	fix.expect(t, event, later(strings.Replace(
		fmt.Sprintf(eventOf, ""), `"t1"`, `"T1"`, oneTime,
	)), empty)
	fix.expect(t, event, ofOther(onFourth), securityError)
}

// A transaction stays on its EVSE. An event that names another EVSE than the
// one that the CSMS knows for its transaction is not the event that a trigger
// asked for, whatever the trigger names (B02.FR.09). The transaction that
// the trigger did ask still gets its answer (B02.FR.02).
func TestDispatcher_trigger_namesOtherThanKnownEVSE(t *testing.T) {
	t.Parallel()

	const (
		event    = ocpp201j.ActionTransactionEvent
		onThird  = `,"evse":{"id":3}`
		onFourth = `,"evse":{"id":4}`
	)

	moved := later(fmt.Sprintf(eventOf, onThird))

	fix := bootedStation(t, bootAccepted)
	fix.expect(t, event, fmt.Sprintf(eventOf, onFourth), empty)
	fix = fix.boots(t, bootPending)
	fix.trigger(t, forThird)
	fix.expect(t, event, moved, securityError)
	fix.trigger(t, forFourth)
	fix.expect(t, event, moved, securityError)
	fix.trigger(t, eventTrigger)
	fix.expect(t, event, moved, securityError)
	fix.expect(t, event, ofOther(onThird), empty)
	fix.expect(t, event, later(fmt.Sprintf(eventOf, onFourth)), empty)
}

// lostTransactions is a store that cannot read a transaction.
type lostTransactions struct {
	*memstore.Store
}

func (lostTransactions) Transaction(
	context.Context, ocpp201j.ChargingStationIdentity,
	types.IdentifierString36,
) (transaction.Transaction, error) {
	return transaction.Transaction{}, errBroken
}

// The CSMS cannot tell whether it asked for the event when it cannot read the
// transaction. It then answers InternalError, and the trigger stays. An
// accepted Charging Station needs no trigger, so nothing is read for it.
func TestDispatcher_trigger_transactionNotRead(t *testing.T) {
	t.Parallel()

	const event = ocpp201j.ActionTransactionEvent

	payload := fmt.Sprintf(eventOf, "")

	fix := bootedStation(t, bootAccepted)
	broken := fix
	broken.dispatcher = dispatch.New(dispatch.Config{
		Store:   lostTransactions{Store: fix.store},
		Decider: csms{event: empty}, Now: nil, ReceivedAt: time.Time{},
	})
	broken.expect(t, event, payload, empty)

	fix = fix.boots(t, bootPending)
	fix.trigger(t, eventTrigger)

	broken.expectFault(t, event, later(payload))
	fix.expect(t, event, later(payload), empty)
}

// A Charging Station sends an event again when it got no answer (E13.FR.02).
// The repeat of an event that a trigger asked for gets its answer. That holds
// too for an event from before the status Pending that left out its EVSE,
// when the CSMS knows the EVSE of its transaction: the repeat is the same
// message, so the CSMS adds nothing to it. Another event of the transaction
// is not a repeat (B02.FR.09).
func TestDispatcher_trigger_repeatOfKnownEVSE(t *testing.T) {
	t.Parallel()

	const (
		event    = ocpp201j.ActionTransactionEvent
		onFourth = `,"evse":{"id":4}`
	)

	next := later(fmt.Sprintf(eventOf, ""))

	fix := bootedStation(t, bootAccepted)
	fix.expect(t, event, fmt.Sprintf(eventOf, onFourth), empty)
	fix.trigger(t, forFourth)
	fix.expect(t, event, next, empty)
	fix = fix.boots(t, bootPending)
	fix.expect(t, event, next, empty)
	fix.expect(t, event, strings.Replace(
		next, `"seqNo":2`, `"seqNo":3`, oneTime,
	), securityError)
}
