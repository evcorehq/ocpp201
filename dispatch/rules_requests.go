package dispatch

import (
	"slices"
	"strconv"
	"strings"

	"github.com/evcorehq/ocpp201messages/clearchargingprofile"
	"github.com/evcorehq/ocpp201messages/customerinformation"
	"github.com/evcorehq/ocpp201messages/getchargingprofiles"
	"github.com/evcorehq/ocpp201messages/sendlocallist"
	"github.com/evcorehq/ocpp201messages/setvariables"
	"github.com/evcorehq/ocpp201messages/triggermessage"
	types "github.com/evcorehq/ocpp201types"
)

// clearingRules are the rules for which charging profiles the CSMS clears.
func clearingRules() []rule[clearchargingprofile.Request] {
	return []rule[clearchargingprofile.Request]{
		{
			func(request clearchargingprofile.Request) bool {
				hasId := request.ChargingProfileId() != nil
				criteria := request.ChargingProfileCriteria()

				return hasId == (criteria != nil) ||
					(!hasId && isEmpty(*criteria))
			},
			"must have either chargingProfileId, or chargingProfileCriteria " +
				"with evseId, chargingProfilePurpose or stackLevel (K10.FR.02)",
		},
	}
}

// isEmpty reports whether the criteria have none of the fields that K10.FR.02
// names.
func isEmpty(criteria types.ClearChargingProfileType) bool {
	return criteria.EvseId() == nil &&
		criteria.ChargingProfilePurpose() == nil &&
		criteria.StackLevel() == nil
}

// profileQueryRules are the rules for which charging profiles the CSMS gets.
func profileQueryRules() []rule[getchargingprofiles.Request] {
	return []rule[getchargingprofiles.Request]{{
		func(request getchargingprofiles.Request) bool {
			criterion := request.ChargingProfile()

			return len(criterion.ChargingProfileId()) == none &&
				len(criterion.ChargingLimitSource()) == none &&
				criterion.ChargingProfilePurpose() == nil &&
				criterion.StackLevel() == nil
		},
		"chargingProfile: must have chargingProfileId, or stackLevel, " +
			"chargingLimitSource or chargingProfilePurpose (K09.FR.03)",
	}}
}

// customerRules are the rules for how the CSMS names a customer.
func customerRules() []rule[customerinformation.Request] {
	return []rule[customerinformation.Request]{
		{
			func(request customerinformation.Request) bool {
				return references(request) == none
			},
			"must have idToken, customerCertificate or customerIdentifier " +
				"(N09.FR.04 and N10.FR.08)",
		},
		{
			func(request customerinformation.Request) bool {
				return references(request) > single
			},
			"must have only one of idToken, customerCertificate and " +
				"customerIdentifier (N09.FR.09)",
		},
	}
}

// references returns how many references to a customer the request has.
func references(request customerinformation.Request) int {
	return count(
		request.IdToken() != nil,
		request.CustomerCertificate() != nil,
		request.CustomerIdentifier() != nil,
	)
}

// count returns how many of the conditions hold.
func count(conditions ...bool) int {
	total := none

	for _, holds := range conditions {
		if holds {
			total++
		}
	}

	return total
}

// localListRules are the rules for the Local Authorization List.
func localListRules() []rule[sendlocallist.Request] {
	return []rule[sendlocallist.Request]{
		{
			func(request sendlocallist.Request) bool {
				return request.VersionNumber().Value() <= none
			},
			"versionNumber: must be greater than 0 (D01.FR.18)",
		},
	}
}

// triggerRules are the rules for the message that the CSMS asks for.
func triggerRules() []rule[triggermessage.Request] {
	return []rule[triggermessage.Request]{{
		func(request triggermessage.Request) bool {
			evse := request.Evse()

			return request.RequestedMessage() ==
				types.MessageTriggerEnumTypeStatusNotification &&
				(evse == nil || evse.ConnectorId() == nil)
		},
		"evse.connectorId: must be set for StatusNotification (F06.FR.13)",
	}}
}

// variableRules are the rules for the variables that the CSMS sets.
func variableRules() []rule[setvariables.Request] {
	return []rule[setvariables.Request]{{
		func(request setvariables.Request) bool {
			seen := make(map[string]bool)

			return slices.ContainsFunc(request.SetVariableData(),
				func(data types.SetVariableDataType) bool {
					key := keyOf(data)
					again := seen[key]
					seen[key] = true

					return again
				})
		},
		"setVariableData: must not have the same component, variable and " +
			"attributeType twice (B05.FR.13)",
	}}
}

// keyOf returns a text that is the same for two entries with the same
// component, variable and attributeType. An identifierString is
// case-insensitive (section 2.1.4), and an absent attributeType is Actual.
func keyOf(data types.SetVariableDataType) string {
	component, variable := data.Component(), data.Variable()

	attribute := types.AttributeEnumTypeActual
	if given := data.AttributeType(); given != nil {
		attribute = *given
	}

	key := strings.Join([]string{
		strconv.Quote(component.Name().Value()),
		quoted(component.Instance()),
		placeOf(component.Evse()),
		strconv.Quote(variable.Name().Value()),
		quoted(variable.Instance()),
		attribute.String(),
	}, " ")

	return strings.ToLower(key)
}

// quoted returns the text in quotes, or nothing when it is absent.
func quoted(text *types.IdentifierString50) string {
	if text == nil {
		return ""
	}

	return strconv.Quote(text.Value())
}

// placeOf returns the EVSE and the connector.
func placeOf(evse *types.EVSEType) string {
	if evse == nil {
		return ""
	}

	place := evse.Id().String()
	if connectorId := evse.ConnectorId(); connectorId != nil {
		place += "/" + connectorId.String()
	}

	return place
}
