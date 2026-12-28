//go:build !unit && !integration

package credentials_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp201/credentials"
	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocppsecurity"
)

// profileStore prints each change of a security profile that it opens.
type profileStore struct {
	credentials.Store
}

func (profileStore) ProposeSecurityProfile(
	_ context.Context,
	_ ocpp201j.ChargingStationIdentity,
	messageId string,
	profile ocppsecurity.Profile,
) error {
	fmt.Println("propose profile", profile, "in", messageId)

	return nil
}

// Open a change before its CALL goes out.
func ExampleSending() {
	identity, err := ocpp201j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	message, err := ocpp201j.Parse([]byte(
		`[2,"19223201","SetNetworkProfile",{"configurationSlot":1,` +
			`"connectionData":{"ocppVersion":"OCPP20",` +
			`"ocppTransport":"JSON","ocppCsmsUrl":"wss://csms.example",` +
			`"messageTimeout":30,"securityProfile":2,` +
			`"ocppInterface":"Wired0"}}]`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	call, ok := message.(ocpp201j.Call)
	if !ok {
		return
	}

	sending := credentials.Sending(profileStore{Store: nil})

	err = sending(context.Background(), identity, call)
	fmt.Println(err)
	// Output:
	// propose profile 2 in 19223201
	// <nil>
}
