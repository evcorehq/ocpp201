//go:build !functional && !integration

package dispatch

import (
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// OCPP 2.0.1 has 64 messages. The CSMS takes each one of a Charging Station,
// and checks the request of each one that it sends. DataTransfer goes both
// ways.
func TestDispatcher_everyMessage(t *testing.T) {
	t.Parallel()

	const messages = 64

	found := make(map[ocpp201j.Action]bool)

	for action := range handlers() {
		found[action] = true
	}

	for action := range callChecks() {
		if found[action] && action != ocpp201j.ActionDataTransfer {
			t.Errorf("%s: goes one way only", action)
		}

		found[action] = true
	}

	if len(found) != messages {
		t.Errorf("%d messages, want %d", len(found), messages)
	}
}
