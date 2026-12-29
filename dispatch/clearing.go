package dispatch

import (
	"fmt"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/clearchargingprofile"
	types "github.com/evcorehq/ocpp201types"
)

// checkClearChargingProfile returns [ErrInvalidCall] for a
// ClearChargingProfileRequest that does not say which profiles to clear
// (K10.FR.02).
func checkClearChargingProfile(call ocpp201j.Call) error {
	if call.Action() != ocpp201j.ActionClearChargingProfile {
		return nil
	}

	request, err := ocpp201j.DecodeRequest[clearchargingprofile.Request](
		call.Payload(),
	)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCall, err)
	}

	hasID := request.ChargingProfileId() != nil
	criteria := request.ChargingProfileCriteria()

	if hasID == (criteria != nil) || (!hasID && isEmpty(*criteria)) {
		return fmt.Errorf("%w: must have either chargingProfileId, or "+
			"chargingProfileCriteria with evseId, chargingProfilePurpose or "+
			"stackLevel (K10.FR.02)", ErrInvalidCall)
	}

	return nil
}

// isEmpty reports whether the criteria have none of the fields that K10.FR.02
// names.
func isEmpty(criteria types.ClearChargingProfileType) bool {
	return criteria.EvseId() == nil &&
		criteria.ChargingProfilePurpose() == nil &&
		criteria.StackLevel() == nil
}
