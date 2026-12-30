//go:build !functional && !integration

package chargingstation_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp201/chargingstation"
	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	types "github.com/evcorehq/ocpp201types"
)

// A Charging Station boots, and the CSMS answers Pending. The CSMS takes a
// NotifyReportRequest only after it asked for the report.
func ExampleChargingStation() {
	identity, err := ocpp201j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := ocpp201j.DecodeRequest[bootnotification.Request](
		json.RawMessage(`{"reason":"PowerUp","chargingStation":
			{"model":"SingleSocketCharger","vendorName":"VendorX"}}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	station, err := chargingstation.New(identity).Boot(
		request, types.RegistrationStatusEnumTypePending,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(station.MaySend(ocpp201j.ActionNotifyReport))

	// The CSMS sends a GetBaseReportRequest, and the station accepts it.
	station = station.Trigger(chargingstation.Instruction{
		MessageId: "19223201", Action: ocpp201j.ActionNotifyReport,
		RequestId: 1,
	})
	station, _ = station.Accept("19223201")
	fmt.Println(station.MaySend(ocpp201j.ActionNotifyReport))

	fmt.Println(station.MayReceive(ocpp201j.ActionRequestStartTransaction))
	// Output:
	// false
	// true
	// false
}
