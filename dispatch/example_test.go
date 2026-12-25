//go:build !functional && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp201/dispatch"
	"github.com/evcorehq/ocpp201/memstore"
	"github.com/evcorehq/ocpp201j"
)

// The Charging Station reports a connector, and the store keeps the report.
func ExampleDispatcher_HandleCall() {
	ctx := context.Background()
	memory := memstore.New()
	dispatcher := dispatch.New(dispatch.Config{
		Store: memory, Decider: nil, Now: nil,
	})

	identity, err := ocpp201j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	messageId, err := ocpp201j.NewMessageId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	call, err := ocpp201j.NewCall(
		messageId, ocpp201j.ActionStatusNotification,
		json.RawMessage(`{"timestamp":"2026-12-25T10:00:00Z",
			"connectorStatus":"Available","evseId":1,"connectorId":1}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	answer, err := dispatcher.HandleCall(ctx, identity, call)
	if err != nil {
		fmt.Println(err)

		return
	}

	frame, err := answer.MarshalJSON()
	if err != nil {
		fmt.Println(err)

		return
	}

	station, err := memory.ChargingStation(ctx, identity)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(frame))

	for _, report := range station.Statuses() {
		fmt.Println(report.Request.EvseId(), report.Request.ConnectorStatus())
	}
	// Output:
	// [3,"19223201",{}]
	// 1 Available
}
