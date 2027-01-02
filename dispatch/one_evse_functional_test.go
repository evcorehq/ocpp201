//go:build !unit && !integration

package dispatch_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// The triggers for the TransactionEventRequest of one EVSE.
const (
	eventOfFirst  = `"TransactionEvent","evse":{"id":1}`
	eventOfSecond = `"TransactionEvent","evse":{"id":2}`
	// onSecond is the field evse of an event of the second EVSE.
	onSecond = `,"evse":{"id":2}`
)

// otherEvent returns the first event of another transaction, which names the
// second EVSE.
func otherEvent() string {
	return strings.Replace(
		fmt.Sprintf(eventOf, onSecond), "t1", "t2", oneTime,
	)
}

// A transaction is on one EVSE, and its events can leave out the EVSE
// (E01.FR.16). Triggers for two EVSEs ask for one event of each of them, so
// the second event of the same transaction gets SecurityError (B02.FR.09).
// The event of the other EVSE still gets its answer (B02.FR.02).
func TestDispatcher_trigger_secondEventOfTransaction(t *testing.T) {
	t.Parallel()

	const event = ocpp201j.ActionTransactionEvent

	payload := fmt.Sprintf(eventOf, "")

	fix := bootedStation(t, bootPending)
	fix.trigger(t, eventOfFirst)
	fix.trigger(t, eventOfSecond)
	fix.expect(t, event, payload, empty)
	fix.expect(t, event, later(payload), securityError)
	fix.expect(t, event, otherEvent(), empty)
}

// The event that answered the only trigger tells the EVSE of its transaction.
// A later trigger for another EVSE does not ask for an event of that
// transaction (B02.FR.09), also when the event names that other EVSE.
func TestDispatcher_trigger_eventAfterCompletedTrigger(t *testing.T) {
	t.Parallel()

	const event = ocpp201j.ActionTransactionEvent

	payload := fmt.Sprintf(eventOf, "")

	fix := bootedStation(t, bootPending)
	fix.trigger(t, eventOfFirst)
	fix.expect(t, event, payload, empty)
	fix.trigger(t, eventOfSecond)
	fix.expect(t, event, later(payload), securityError)
	fix.expect(t, event,
		later(fmt.Sprintf(eventOf, onSecond)), securityError)
	// The answer to the first trigger can come again (E13.FR.02).
	fix.expect(t, event, payload, empty)
	fix.expect(t, event, otherEvent(), empty)
}

// An accepted station needs no trigger for an event. Such an event does not
// tell the EVSE of its transaction, and it was not the answer to a trigger for
// another EVSE than the one that the transaction names later. So that trigger
// still gets its answer after a reboot (B02.FR.02).
func TestDispatcher_trigger_eventBeforePending(t *testing.T) {
	t.Parallel()

	const event = ocpp201j.ActionTransactionEvent

	fix := bootedStation(t, bootAccepted)
	fix.trigger(t, eventOfFirst)
	fix.expect(t, event, fmt.Sprintf(eventOf, ""), empty)
	fix = fix.boots(t, bootPending)
	fix.trigger(t, eventOfSecond)
	fix.expect(t, event,
		later(fmt.Sprintf(eventOf, onSecond)), empty)
	fix.expect(t, event, strings.Replace(
		fmt.Sprintf(eventOf, `,"evse":{"id":1}`), "t1", "t3", oneTime,
	), empty)
}
