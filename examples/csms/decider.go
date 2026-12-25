package main

import (
	"context"
	"time"

	"github.com/evcorehq/ocpp201/decider"
	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/authorize"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	"github.com/evcorehq/ocpp201messages/datatransfer"
	"github.com/evcorehq/ocpp201messages/signcertificate"
	"github.com/evcorehq/ocpp201messages/transactionevent"
	types "github.com/evcorehq/ocpp201types"
)

// heartbeatInterval is the time between two Heartbeats, in seconds.
const heartbeatInterval = 300

// business gives the business answers of the CSMS. This one accepts each
// Charging Station and each IdToken. Put your own rules here.
type business struct{}

var _ decider.Decider = business{}

// BootNotification accepts the Charging Station (use case B01).
func (business) BootNotification(
	context.Context, ocpp201j.ChargingStationIdentity, bootnotification.Request,
) (bootnotification.Response, error) {
	now, err := types.NewDateTime(time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return bootnotification.Response{}, err
	}

	interval, err := types.NewInteger(heartbeatInterval)
	if err != nil {
		return bootnotification.Response{}, err
	}

	//nolint:exhaustruct_v5 // The other fields are optional.
	return bootnotification.NewResponse(bootnotification.ResponseFields{
		CurrentTime: now,
		Interval:    interval,
		Status:      types.RegistrationStatusEnumTypeAccepted,
	})
}

// Authorize accepts the IdToken (functional block C).
func (business) Authorize(
	context.Context, ocpp201j.ChargingStationIdentity, authorize.Request,
) (authorize.Response, error) {
	info, err := accepted()
	if err != nil {
		return authorize.Response{}, err
	}

	//nolint:exhaustruct_v5 // The other fields are optional.
	return authorize.NewResponse(authorize.ResponseFields{IdTokenInfo: info})
}

// TransactionEvent accepts the idToken of the message, if it has one
// (functional block E). A real CSMS starts its billing on the event Ended.
func (business) TransactionEvent(
	_ context.Context,
	_ ocpp201j.ChargingStationIdentity,
	request transactionevent.Request,
) (transactionevent.Response, error) {
	if request.IdToken() == nil {
		//nolint:exhaustruct_v5 // Every field is optional.
		return transactionevent.NewResponse(transactionevent.ResponseFields{})
	}

	info, err := accepted()
	if err != nil {
		return transactionevent.Response{}, err
	}

	//nolint:exhaustruct_v5 // The other fields are optional.
	return transactionevent.NewResponse(
		transactionevent.ResponseFields{IdTokenInfo: &info},
	)
}

// DataTransfer knows no vendor (use case P02).
func (business) DataTransfer(
	context.Context, ocpp201j.ChargingStationIdentity, datatransfer.Request,
) (datatransfer.Response, error) {
	//nolint:exhaustruct_v5 // The other fields are optional.
	return datatransfer.NewResponse(datatransfer.ResponseFields{
		Status: types.DataTransferStatusEnumTypeUnknownVendorId,
	})
}

// SignCertificate signs no certificate (use cases A02 and A03).
func (business) SignCertificate(
	context.Context, ocpp201j.ChargingStationIdentity, signcertificate.Request,
) (signcertificate.Response, error) {
	//nolint:exhaustruct_v5 // The other fields are optional.
	return signcertificate.NewResponse(signcertificate.ResponseFields{
		Status: types.GenericStatusEnumTypeRejected,
	})
}

func accepted() (types.IdTokenInfoType, error) {
	//nolint:exhaustruct_v5 // The other fields are optional.
	return types.NewIdTokenInfoType(types.IdTokenInfoTypeFields{
		Status: types.AuthorizationStatusEnumTypeAccepted,
	})
}
