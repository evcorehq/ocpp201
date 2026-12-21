//go:build !functional && !integration

package memstore_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp201/chargingstation"
	"github.com/evcorehq/ocpp201/memstore"
	"github.com/evcorehq/ocpp201j"
)

// Save a Charging Station and load it again. Identities are
// case-insensitive, so "cs001" finds "CS001".
func ExampleStore() {
	ctx := context.Background()
	memory := memstore.New()

	identity, err := ocpp201j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	err = memory.SaveChargingStation(ctx, chargingstation.New(identity))
	if err != nil {
		fmt.Println(err)

		return
	}

	other, err := ocpp201j.NewChargingStationIdentity("cs001")
	if err != nil {
		fmt.Println(err)

		return
	}

	station, err := memory.ChargingStation(ctx, other)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(station.Identity())
	// Output: CS001
}
