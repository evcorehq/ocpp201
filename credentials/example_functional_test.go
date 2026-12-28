//go:build !unit && !integration

package credentials_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp201/credentials"
	"github.com/evcorehq/ocpp201j"
)

// printStore prints each change that it accepts. A real store keeps the
// changes in a database.
type printStore struct {
	credentials.Store
}

func (printStore) Accept(
	_ context.Context,
	_ ocpp201j.ChargingStationIdentity,
	messageId string,
) error {
	fmt.Println("accept", messageId)

	return nil
}

// End a change with the answer of the Charging Station.
func ExampleAnswered() {
	identity, err := ocpp201j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	answer, err := ocpp201j.Parse(
		[]byte(`[3,"19223201",{"status":"Accepted"}]`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	answered := credentials.Answered(printStore{Store: nil})

	err = answered(
		context.Background(), identity,
		ocpp201j.ActionSetNetworkProfile, "19223201", answer,
	)
	fmt.Println(err)
	// Output:
	// accept 19223201
	// <nil>
}
