package dispatch

import (
	"slices"
	"strings"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/setvariables"
	types "github.com/evcorehq/ocpp201types"
)

// setsForbiddenIdentity reports whether the request sets an identity that no
// Charging Station can connect with. An empty one is no identity: the
// connection URL then has none.
func setsForbiddenIdentity(request setvariables.Request) bool {
	return slices.ContainsFunc(request.SetVariableData(),
		func(data types.SetVariableDataType) bool {
			value := data.AttributeValue().Value()

			return setsIdentity(data) && (value == "" || !isIdentity(value))
		})
}

// setsIdentity reports whether an entry sets the identity that the Charging
// Station connects with. Other components have an Identity of another kind.
func setsIdentity(data types.SetVariableDataType) bool {
	component := data.Component().Name().Value()

	return strings.EqualFold(component, "SecurityCtrlr") &&
		strings.EqualFold(data.Variable().Name().Value(), "Identity")
}

// isIdentity reports whether text has the characters and the length of the
// identity of a Charging Station (Part 4, section 3.1.1).
func isIdentity(text string) bool {
	_, err := ocpp201j.NewChargingStationIdentity(text)

	return err == nil
}
