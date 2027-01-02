//go:build !unit && !integration

package credentials_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/evcorehq/ocpp201/credentials"
	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocppsecurity"
)

const (
	station   = "CS001"
	messageID = "change-1"
	password  = "DEADBEEFDEADBEEF"
	isOK      = "accept CS001 change-1"
	isRefused = "discard CS001 change-1"

	dataOpen      = `{"setVariableData":[`
	resultOpen    = `{"setVariableResult":[`
	listClose     = `]}`
	next          = ","
	accepted      = "Accepted"
	empty         = `{}`
	commCtrlr     = "OCPPCommCtrlr"
	securityCtrlr = "SecurityCtrlr"
	didWant       = "did %q, %v; want %q"
	interval      = "HeartbeatInterval"
	passwordName  = "BasicAuthPassword"

	ofInstance = "instance"
	ofEVSE     = "evse"
	ofVariable = "variable"

	profileTLS     = 2
	profileUnknown = 4

	setVariables      = ocpp201j.ActionSetVariables
	setNetworkProfile = ocpp201j.ActionSetNetworkProfile
)

var errBroken = errors.New("broken")

// journal is a Store that writes down what it is asked, in order.
type journal struct {
	failure error
	hash    ocppsecurity.KeyHash
	lines   []string
}

func (j *journal) ProposeBasicAuthPassword(
	_ context.Context,
	identity ocpp201j.ChargingStationIdentity,
	id string,
	hash ocppsecurity.KeyHash,
) error {
	j.hash = hash

	return j.add("password %s %s", identity, id)
}

func (j *journal) ProposeSecurityProfile(
	_ context.Context,
	identity ocpp201j.ChargingStationIdentity,
	id string,
	profile ocppsecurity.Profile,
) error {
	return j.add("profile %s %s %d", identity, id, profile)
}

func (j *journal) Accept(
	_ context.Context,
	identity ocpp201j.ChargingStationIdentity,
	id string,
) error {
	return j.add("accept %s %s", identity, id)
}

func (j *journal) Discard(
	_ context.Context,
	identity ocpp201j.ChargingStationIdentity,
	id string,
) error {
	return j.add("discard %s %s", identity, id)
}

func (j *journal) add(format string, args ...any) error {
	j.lines = append(j.lines, fmt.Sprintf(format, args...))

	return j.failure
}

func identity(t *testing.T) ocpp201j.ChargingStationIdentity {
	t.Helper()

	return must(ocpp201j.NewChargingStationIdentity(station))(t)
}

// must returns the value, or fails the test when there is an error.
func must[T any](value T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		return value
	}
}

func newCall(
	t *testing.T, action ocpp201j.Action, payload string,
) ocpp201j.Call {
	t.Helper()

	id := must(ocpp201j.NewMessageId(messageID))(t)

	return must(ocpp201j.NewCall(id, action, json.RawMessage(payload)))(t)
}

// variable returns one SetVariableData or SetVariableResult.
func variable(component, name, rest string) string {
	return fmt.Sprintf(
		`{"component":{"name":%q},"variable":{"name":%q},%s}`,
		component, name, rest,
	)
}

// other returns a BasicAuthPassword that is not the password of the station:
// where names another Component or Variable of that name.
func other(where, rest string) string {
	component := `{"name":"SecurityCtrlr"}`
	name := `{"name":"BasicAuthPassword"}`

	switch where {
	case ofInstance:
		component = `{"name":"SecurityCtrlr","instance":"x"}`
	case ofEVSE:
		component = `{"name":"SecurityCtrlr","evse":{"id":1}}`
	default:
		name = `{"name":"BasicAuthPassword","instance":"x"}`
	}

	return fmt.Sprintf(
		`{"component":%s,"variable":%s,%s}`, component, name, rest,
	)
}

// value returns the field attributeValue of a SetVariableData.
func value(text string) string {
	return fmt.Sprintf(`"attributeValue":%q`, text)
}

// status returns the field attributeStatus of a SetVariableResult.
func status(text string) string {
	return fmt.Sprintf(`"attributeStatus":%q`, text)
}

func setPassword(value string) string {
	return dataOpen +
		variable(commCtrlr, interval,
			`"attributeValue":"60"`) + next +
		variable("securityctrlr", "BASICAUTHPASSWORD",
			fmt.Sprintf(`"attributeValue":%q`, value)) + listClose
}

func networkProfile(profile int) string {
	return fmt.Sprintf(`{"configurationSlot":1,"connectionData":{`+
		`"ocppVersion":"OCPP20","ocppTransport":"JSON",`+
		`"ocppCsmsUrl":"wss://csms.example.com","messageTimeout":30,`+
		`"securityProfile":%d,"ocppInterface":"Wired0"}}`, profile)
}

// Each change is stored before its CALL goes out, so the new credentials work
// also when the answer is lost (use cases A01 and A05).
func TestSending(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		action  ocpp201j.Action
		payload string
		want    []string
	}{
		"password": {
			setVariables, setPassword(password),
			[]string{"password CS001 change-1"},
		},
		"target of the password": {
			setVariables,
			dataOpen + variable(
				securityCtrlr, passwordName,
				`"attributeType":"Target","attributeValue":"x"`,
			) + listClose,
			nil,
		},
		"another Component": {
			setVariables,
			dataOpen + variable(
				"Vendor", passwordName, `"attributeValue":"x"`,
			) + listClose,
			nil,
		},
		"profile": {
			setNetworkProfile, networkProfile(profileTLS),
			[]string{"profile CS001 change-1 2"},
		},
		"another Action": {
			ocpp201j.ActionReset, `{"type":"OnIdle"}`, nil,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var log journal

			err := credentials.Sending(&log)(
				t.Context(), identity(t),
				newCall(t, test.action, test.payload),
			)
			if err != nil || !slices.Equal(log.lines, test.want) {
				t.Errorf(didWant, log.lines, err, test.want)
			}
		})
	}
}

// Only SecurityCtrlr.BasicAuthPassword without an instance is the password. A
// Variable of that name elsewhere changes no credentials, whatever the station
// answers.
func TestSending_otherVariable(t *testing.T) {
	t.Parallel()

	for _, where := range []string{ofInstance, ofEVSE, ofVariable} {
		var log journal

		err := credentials.Sending(&log)(
			t.Context(), identity(t), newCall(t, setVariables,
				dataOpen+other(where, value(password))+listClose),
		)
		if err != nil || log.lines != nil {
			t.Errorf("%s: Sending did %q, %v", where, log.lines, err)
		}

		result := resultOpen + other(where, status(accepted)) + listClose
		answer := must(ocpp201j.NewCallResult(
			must(ocpp201j.NewMessageId(messageID))(t), json.RawMessage(result),
		))(t)

		err = credentials.Answered(&log)(
			t.Context(), identity(t), setVariables, messageID, answer,
		)
		if err != nil || log.lines != nil {
			t.Errorf("%s: Answered did %q, %v", where, log.lines, err)
		}
	}
}

// The store gets a hash of the text that the station sends as its password
// (A00.FR.205 and A01.FR.08).
func TestSending_hashesThePassword(t *testing.T) {
	t.Parallel()

	var log journal

	// A Variable of the same name in another Component is not the password.
	payload := dataOpen + other(ofInstance, value("FEEDFEEDFEEDFEED")) + next +
		variable(securityCtrlr, passwordName, value(password)) + listClose

	err := credentials.Sending(&log)(
		t.Context(), identity(t), newCall(t, setVariables, payload),
	)
	if err != nil {
		t.Fatalf("Sending: %v", err)
	}

	// CS001:DEADBEEFDEADBEEF
	err = log.hash.CheckBasic(
		"Basic Q1MwMDE6REVBREJFRUZERUFEQkVFRg==", station,
	)
	if err != nil {
		t.Errorf("CheckBasic: %v", err)
	}
}

// A CALL with a value that the spec does not allow is not sent, and neither is
// one that cannot be read.
func TestSending_refuses(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		action  ocpp201j.Action
		payload string
		invalid bool
	}{
		"short password": {setVariables, setPassword("short"), true},
		"unknown profile": {
			setNetworkProfile, networkProfile(profileUnknown), true,
		},
		"password twice": {
			setVariables,
			dataOpen +
				variable(securityCtrlr, passwordName, value(password)) +
				next + variable(
				"securityctrlr", passwordName,
				`"attributeType":"Actual",`+value(password),
			) + listClose,
			true,
		},
		"no variables": {setVariables, empty, false},
		"no profile":   {setNetworkProfile, empty, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var log journal

			err := credentials.Sending(&log)(
				t.Context(), identity(t),
				newCall(t, test.action, test.payload),
			)
			if err == nil || log.lines != nil ||
				errors.Is(err, credentials.ErrInvalidValue) != test.invalid {
				t.Errorf("Sending: %v, did %q", err, log.lines)
			}
		})
	}
}

func TestSending_storeFails(t *testing.T) {
	t.Parallel()

	for action, payload := range map[ocpp201j.Action]string{
		setVariables:      setPassword(password),
		setNetworkProfile: networkProfile(profileTLS),
	} {
		var log journal

		log.failure = errBroken

		err := credentials.Sending(&log)(
			t.Context(), identity(t), newCall(t, action, payload),
		)
		if !errors.Is(err, errBroken) {
			t.Errorf("%s: %v, want errBroken", action, err)
		}
	}
}

// passwordResult is a SetVariablesResponse with the status of the password.
func passwordResult(status string) string {
	return resultOpen +
		variable(commCtrlr, interval,
			`"attributeStatus":"Rejected"`) + next +
		variable(securityCtrlr, passwordName,
			fmt.Sprintf(`"attributeStatus":%q`, status)) + listClose
}

// A01.FR.03: on Accepted the new password replaces the old one. A01.FR.04: on
// any refusal the old one stays. RebootRequired leaves the change open.
func TestAnswered(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		action  ocpp201j.Action
		payload string
		want    []string
	}{
		"password accepted": {
			setVariables, passwordResult(accepted), []string{isOK},
		},
		"password rejected": {
			setVariables, passwordResult("Rejected"), []string{isRefused},
		},
		"password not supported": {
			setVariables, passwordResult("NotSupportedAttributeType"),
			[]string{isRefused},
		},
		"password after a reboot": {
			setVariables, passwordResult("RebootRequired"), nil,
		},
		"no password": {
			setVariables, resultOpen + variable(
				commCtrlr, interval,
				`"attributeStatus":"Accepted"`,
			) + listClose, nil,
		},
		"unreadable result": {setVariables, passwordResult("Perhaps"), nil},
		"profile accepted": {
			setNetworkProfile, `{"status":"Accepted"}`, []string{isOK},
		},
		"profile failed": {
			setNetworkProfile, `{"status":"Failed"}`, []string{isRefused},
		},
		"unreadable status": {setNetworkProfile, empty, nil},
		"another Action": {
			ocpp201j.ActionReset, `{"status":"Accepted"}`, nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var log journal

			answer := must(ocpp201j.NewCallResult(
				must(ocpp201j.NewMessageId(messageID))(t),
				json.RawMessage(test.payload),
			))(t)

			err := credentials.Answered(&log)(
				t.Context(), identity(t), test.action, messageID, answer,
			)
			if err != nil || !slices.Equal(log.lines, test.want) {
				t.Errorf(didWant, log.lines, err, test.want)
			}
		})
	}
}

// A01.FR.03: the status of the password counts, not the one of another
// Variable of the same name that comes before it.
func TestAnswered_afterAnotherVariable(t *testing.T) {
	t.Parallel()

	var log journal

	answer := must(ocpp201j.NewCallResult(
		must(ocpp201j.NewMessageId(messageID))(t),
		json.RawMessage(resultOpen+
			other(ofInstance, status("UnknownComponent"))+next+
			variable(securityCtrlr, passwordName, status(accepted))+
			listClose),
	))(t)

	err := credentials.Answered(&log)(
		t.Context(), identity(t), setVariables, messageID, answer,
	)
	if err != nil || !slices.Equal(log.lines, []string{isOK}) {
		t.Errorf(didWant, log.lines, err, isOK)
	}
}

// A CALLERROR refuses the change. A store that fails leaves the answer
// untaken.
func TestAnswered_callError(t *testing.T) {
	t.Parallel()

	answer := must(ocpp201j.NewCallError(
		must(ocpp201j.NewMessageId(messageID))(t),
		ocpp201j.ErrorCodeNotSupported, "", json.RawMessage(empty),
	))(t)

	for _, failure := range []error{nil, errBroken} {
		var log journal

		log.failure = failure

		err := credentials.Answered(&log)(
			t.Context(), identity(t), setVariables, messageID, answer,
		)
		if !errors.Is(err, failure) ||
			!slices.Equal(log.lines, []string{isRefused}) {
			t.Errorf("did %q, %v; want %v", log.lines, err, failure)
		}
	}
}
