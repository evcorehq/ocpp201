//go:build !unit && !integration

package dispatch_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201/dispatch"
	"github.com/evcorehq/ocpp201/internal/testutil"
	"github.com/evcorehq/ocpp201j"
)

// signedSuffix ends the Action of a signed message.
const signedSuffix = "-Signed"

// signed returns the signed message for message (Part 4, section 7.1).
func signed(t *testing.T, call ocpp201j.Call) ocpp201j.Call {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	testutil.NoError(t, err)

	message, err := ocpp201j.Sign(
		call, ocpp201j.SignatureAlgorithmES256, key, nil,
	)
	testutil.NoError(t, err)

	return message
}

// receive passes a CALL of the station to the Dispatcher, and returns the
// payload of the CALLRESULT or the code of the CALLERROR.
func (f fixture) receive(t *testing.T, call ocpp201j.Call) string {
	t.Helper()

	answer, err := f.dispatcher.HandleCall(
		t.Context(), testutil.Identity(t, stationId), call,
	)
	testutil.NoError(t, err)

	switch answer := answer.(type) {
	case ocpp201j.CallResult:
		return string(answer.Payload())
	case ocpp201j.CallError:
		return answer.ErrorCode().String()
	default:
		return ""
	}
}

// "When a Charging Station or CSMS receives a signed message, it SHALL extract
// the encapsulated normal message. It SHALL process it normally" (Part 4,
// section 7.2).
func TestDispatcher_HandleCall_signed(t *testing.T) {
	t.Parallel()

	const (
		boot   = ocpp201j.ActionBootNotification
		status = ocpp201j.ActionStatusNotification
	)

	fix := newFixture(accepting())

	got := fix.receive(t, signed(t, newCall(t, boot, bootRequest)))
	if !strings.Contains(got, `"status":"Accepted"`) {
		t.Errorf("BootNotification: got %s", got)
	}

	got = fix.receive(t, signed(t, newCall(t, status, statusRequest)))
	if got != empty {
		t.Errorf("StatusNotification: got %s, want %s", got, empty)
	}

	// The payload holds no message.
	got = fix.receive(t, newCall(t, status+signedSuffix, empty))
	if got != "FormatViolation" {
		t.Errorf("no signed message: got %s, want FormatViolation", got)
	}

	pending := pendingStation(t)

	got = pending.receive(t, newCall(t, boot+signedSuffix, empty))
	if got != "FormatViolation" {
		t.Errorf("Pending: got %s, want FormatViolation", got)
	}

	for _, call := range []ocpp201j.Call{
		signed(t, newCall(t, status, statusRequest)),
		newCall(t, status+signedSuffix, empty),
	} {
		got = pending.receive(t, call)
		if got != "SecurityError" {
			t.Errorf("Pending: got %s, want SecurityError", got)
		}
	}
}

// The rules of the CSMS hold for a signed CALL too.
func TestDispatcher_Sending_signed(t *testing.T) {
	t.Parallel()

	fix := pendingStation(t)

	for name, test := range map[string]struct {
		call ocpp201j.Call
		want error
	}{
		"start": {
			signed(t, newCall(t, ocpp201j.ActionRequestStartTransaction,
				`{"remoteStartId":1,"idToken":`+
					`{"idToken":"A1","type":"Central"}}`)),
			dispatch.ErrNotAccepted,
		},
		"message of a station": {
			signed(t, newCall(t, ocpp201j.ActionHeartbeat, empty)),
			dispatch.ErrInvalidCall,
		},
		"no message": {
			newCall(t, ocpp201j.ActionReset+signedSuffix, empty),
			dispatch.ErrInvalidCall,
		},
		"trigger": {
			signed(t, newCall(
				t, ocpp201j.ActionTriggerMessage, triggerStatus,
			)),
			nil,
		},
	} {
		err := fix.dispatcher.Sending(
			t.Context(), testutil.Identity(t, stationId), test.call,
		)
		if !errors.Is(err, test.want) {
			t.Errorf("%s: got %v, want %v", name, err, test.want)
		}
	}

	fix.answered(t, ocpp201j.ActionTriggerMessage+signedSuffix, statusAccepted)
	fix.expect(t, ocpp201j.ActionStatusNotification, statusRequest, empty)
}
