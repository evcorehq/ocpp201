//go:build !functional && !integration

package events_test

import (
	"testing"

	"github.com/evcorehq/ocpp201/events"
	"github.com/evcorehq/ocpp201j"
)

// normal is the close code of a connection that did its job.
const normal = 1000

func TestEvent_EventName(t *testing.T) {
	t.Parallel()

	for want, event := range map[string]events.Event{
		"Connected":    events.Connected{Subprotocol: "ocpp2.0.1"},
		"Disconnected": events.Disconnected{Code: normal, Reason: ""},
		"NotifyEvent": events.MessageReceived{
			Action: ocpp201j.ActionNotifyEvent, Request: nil, Response: nil,
		},
		"CallRefused": events.CallRefused{
			Action: ocpp201j.ActionHeartbeat, MessageId: ocpp201j.MessageId{},
			ErrorCode:        ocpp201j.ErrorCodeProtocolError,
			ErrorDescription: "", Payload: nil,
		},
	} {
		if got := event.EventName(); got != want {
			t.Errorf("EventName() = %q, want %q", got, want)
		}
	}
}
