//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp201/decider"
	"github.com/evcorehq/ocpp201/internal/testutil"
	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/authorize"
)

// noEvents is the count of saved events of a message that gives none.
const noEvents = 0

// noContract is the reply to Get15118EVCertificate without an answer of the
// CSMS.
const noContract = `{"status":"Failed","exiResponse":""}`

// decisions returns the messages whose answer comes from the CSMS as it is,
// and the reply when the CSMS gives none: the answer of the spec, or empty for
// CALLERROR InternalError.
func decisions() map[ocpp201j.Action]string {
	return map[ocpp201j.Action]string{
		ocpp201j.ActionGet15118EVCertificate:    noContract,
		ocpp201j.ActionGetCertificateStatus:     `{"status":"Failed"}`,
		ocpp201j.ActionNotifyEVChargingNeeds:    statusRejected,
		ocpp201j.ActionNotifyEVChargingSchedule: "",
	}
}

func TestDispatcher_decisions(t *testing.T) {
	t.Parallel()

	for action, fallback := range decisions() {
		t.Run(action.String(), func(t *testing.T) {
			t.Parallel()

			request := string(testutil.Payload(
				t, root, action.String()+"Request",
			).Minimal)

			newFixture(accepting()).expect(
				t, action, request, accepting()[action],
			)

			for _, silent := range []decider.Decider{nil, csms{}} {
				expectFallback(t, silent, action, request, fallback)
			}
		})
	}
}

// expectFallback fails the test unless the reply is the fallback.
func expectFallback(
	t *testing.T,
	csms decider.Decider,
	action ocpp201j.Action,
	request, fallback string,
) {
	t.Helper()

	fix := newFixture(csms)

	if fallback == "" {
		fix.expectFault(t, action, request)

		return
	}

	fix.expectFallback(t, csms, action, request, fallback)
}

// The messages that only ask the CSMS something give no event, as Authorize.
func TestDispatcher_questionsGiveNoEvent(t *testing.T) {
	t.Parallel()

	for _, action := range []ocpp201j.Action{
		ocpp201j.ActionGet15118EVCertificate,
		ocpp201j.ActionGetCertificateStatus,
	} {
		fix := newFixture(accepting())

		fix.expect(t, action, string(testutil.Payload(
			t, root, action.String()+"Request",
		).Full), accepting()[action])

		if saved := fix.store.Events(); len(saved) != noEvents {
			t.Errorf("%s: saved %v, want nothing", action, saved)
		}
	}
}

// forwarding is a CSMS that accepts everything, but gives the fault of another
// CALL with its answer to Authorize.
type forwarding struct {
	csms

	fault error
}

func (f forwarding) Authorize(
	ctx context.Context,
	identity ocpp201j.ChargingStationIdentity,
	request authorize.Request,
) (authorize.Response, error) {
	response, err := f.csms.Authorize(ctx, identity, request)

	return response, errors.Join(err, f.fault)
}

// The fault next to the fallback of one CALL does not make the answer of
// another CALL a fallback.
func TestDispatcher_faultOfAnotherCall(t *testing.T) {
	t.Parallel()

	_, fault := newFixture(csms{}).handle(
		t, ocpp201j.ActionSignCertificate, signRequest,
	)
	if fault == nil {
		t.Fatal("no fault")
	}

	newFixture(forwarding{csms: accepting(), fault: fault}).expectFault(
		t, ocpp201j.ActionAuthorize, authorizeRequest,
	)
}
