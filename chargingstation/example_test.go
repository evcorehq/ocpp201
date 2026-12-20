//go:build !functional && !integration

package chargingstation_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201/chargingstation"
	"github.com/evcorehq/ocpp201j"
	types "github.com/evcorehq/ocpp201types"
)

// A Charging Station boots, and the CSMS accepts it (use case B01).
func ExampleChargingStation_Boot() {
	identity, err := ocpp201j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	model, err := types.NewString20("SingleSocketCharger")
	if err != nil {
		fmt.Println(err)

		return
	}

	vendor, err := types.NewString50("VendorX")
	if err != nil {
		fmt.Println(err)

		return
	}

	station := chargingstation.New(identity)

	station, err = station.Boot(
		types.NewChargingStationType(types.ChargingStationTypeFields{
			SerialNumber:    nil,
			Model:           model,
			VendorName:      vendor,
			FirmwareVersion: nil,
			Modem:           nil,
			CustomData:      nil,
		}),
		types.RegistrationStatusEnumTypeAccepted,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(station.Identity(), station.RegistrationStatus())
	// Output: CS001 Accepted
}
