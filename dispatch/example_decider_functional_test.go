//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp201/decider"
	"github.com/evcorehq/ocpp201/dispatch"
	"github.com/evcorehq/ocpp201/memstore"
	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/authorize"
)

// smallBusiness accepts one IdToken. A real CSMS implements every method of the
// Decider.
type smallBusiness struct {
	decider.Decider
}

func (smallBusiness) Authorize(
	_ context.Context,
	_ ocpp201j.ChargingStationIdentity,
	request authorize.Request,
) (authorize.Response, error) {
	answer := `{"idTokenInfo":{"status":"Unknown"}}`
	if request.IdToken().IdToken().Value() == "AA00BB11" {
		answer = `{"idTokenInfo":{"status":"Accepted"}}`
	}

	response, err := ocpp201j.DecodeResponse[authorize.Response](
		json.RawMessage(answer),
	)
	if err != nil {
		return authorize.Response{}, fmt.Errorf("authorize: %w", err)
	}

	return response, nil
}

// The business decides who may charge, and the Dispatcher does the rest.
func ExampleNew() {
	dispatcher := dispatch.New(dispatch.Config{
		Store: memstore.New(), Decider: smallBusiness{Decider: nil},
	})

	identity, err := ocpp201j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	message, err := ocpp201j.Parse([]byte(
		`[2,"19223201","Authorize",` +
			`{"idToken":{"idToken":"AA00BB11","type":"ISO14443"}}]`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	call, ok := message.(ocpp201j.Call)
	if !ok {
		return
	}

	answer, err := dispatcher.HandleCall(context.Background(), identity, call)
	if err != nil {
		fmt.Println(err)

		return
	}

	frame, err := answer.MarshalJSON()
	fmt.Println(string(frame), err)
	// Output:
	// [3,"19223201",{"idTokenInfo":{"status":"Accepted"}}] <nil>
}
