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
	fix.trigger(t, `"TransactionEvent","evse":{"id":3}`)
	fix.expect(t, event, next, securityError)
	fix.expect(t, event, strings.Replace(
		fmt.Sprintf(eventOf, onThird), "t1", "t2", oneTime,
	), empty)
	fix.trigger(t, `"TransactionEvent","evse":{"id":4}`)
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
	fix.expect(t, event, strings.Replace(
		fmt.Sprintf(eventOf, onFourth), "t1", "t2", oneTime,
	), securityError)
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
	fix.trigger(t, `"TransactionEvent","evse":{"id":4}`)
	fix.expect(t, event, next, empty)
	fix = fix.boots(t, bootPending)
	fix.expect(t, event, next, empty)
	fix.expect(t, event, strings.Replace(
		next, `"seqNo":2`, `"seqNo":3`, oneTime,
	), securityError)
}
