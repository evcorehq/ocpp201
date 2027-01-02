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

	report := chargingstation.Message{
		Action: ocpp201j.ActionNotifyReport, RequestId: new(int32(1)),
	}

	fmt.Println(station.MaySend(report))

	// The CSMS sends a GetBaseReportRequest, and the station accepts it.
	station = station.Trigger(chargingstation.Instruction{
		MessageId: "19223201", Message: report,
	})
	station, _ = station.Accept("19223201")
	fmt.Println(station.MaySend(report))

	fmt.Println(station.MayReceive(ocpp201j.ActionRequestStartTransaction))
	// Output:
	// false
	// true
	// false
}

// A pending Charging Station sends the event that a trigger asked for. It gets
// no answer, so it sends the same event again (E13.FR.02). The repeat needs no
// other trigger.
func ExampleChargingStation_Repeats() {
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

	// The CSMS triggers a TransactionEventRequest of EVSE 1, and the station
	// accepts it.
	station = station.Trigger(chargingstation.Instruction{
		MessageId: "19223202", Once: true,
		Message: chargingstation.Message{
			Action: ocpp201j.ActionTransactionEvent, EvseId: new(int32(1)),
		},
	})
	station, _ = station.Accept("19223202")

	event := chargingstation.Message{
		Action:        ocpp201j.ActionTransactionEvent,
		TransactionId: new("AB1234"), SeqNo: new(int32(7)),
	}

	fmt.Println(station.Repeats(event))

	station, _ = station.Sent(event)
	fmt.Println(station.Repeats(event), station.MaySend(event))

	event.SeqNo = new(int32(8))
	fmt.Println(station.Repeats(event), station.MaySend(event))
	// Output:
	// false
	// true true
	// false false
}
