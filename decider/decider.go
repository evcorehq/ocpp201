// Package decider holds the Decider port of OCPP 2.0.1 on the CSMS side.
//
// The engine never invents a business answer. When a message needs one, such as
// whether a Charging Station may register or whether an IdToken may charge, the
// engine asks the Decider of the CSMS. When the Decider does not answer in
// time, package dispatch sends the answer the spec defines for that message,
// and CALLERROR InternalError where the spec defines none ([ADR 0017] in
// evcorehq/ocpp).
//
// The port has one method per message that needs a business answer, named after
// the message, with the message types of ocpp201messages. The gRPC client of
// the Decider API is in package grpc201/decider of evcorehq/ocpp.
//
// [ADR 0017]: https://github.com/evcorehq/ocpp/blob/main/docs/adr/0017-decider-fallback-per-message.md
package decider

import (
	"context"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/authorize"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	"github.com/evcorehq/ocpp201messages/datatransfer"
	"github.com/evcorehq/ocpp201messages/get15118evcertificate"
	"github.com/evcorehq/ocpp201messages/getcertificatestatus"
	"github.com/evcorehq/ocpp201messages/notifyevchargingneeds"
	"github.com/evcorehq/ocpp201messages/notifyevchargingschedule"
	"github.com/evcorehq/ocpp201messages/signcertificate"
	"github.com/evcorehq/ocpp201messages/transactionevent"
)

// Decider is the port through which the CSMS gives its business answers.
// Each method returns an error when the CSMS gave no answer, for example
// because the context deadline passed; the engine then sends the spec
// fallback.
type Decider interface {
	// Authorize answers an AuthorizeRequest (functional block C).
	Authorize(
		ctx context.Context,
		station ocpp201j.ChargingStationIdentity,
		request authorize.Request,
	) (authorize.Response, error)
	// BootNotification answers a BootNotificationRequest (use cases B01 to
	// B03).
	BootNotification(
		ctx context.Context,
		station ocpp201j.ChargingStationIdentity,
		request bootnotification.Request,
	) (bootnotification.Response, error)
	// DataTransfer answers a DataTransferRequest (use case P02).
	DataTransfer(
		ctx context.Context,
		station ocpp201j.ChargingStationIdentity,
		request datatransfer.Request,
	) (datatransfer.Response, error)
	// Get15118EVCertificate answers a Get15118EVCertificateRequest
	// (use cases M01 and M02).
	Get15118EVCertificate(
		ctx context.Context,
		station ocpp201j.ChargingStationIdentity,
		request get15118evcertificate.Request,
	) (get15118evcertificate.Response, error)
	// GetCertificateStatus answers a GetCertificateStatusRequest
	// (use case M06).
	GetCertificateStatus(
		ctx context.Context,
		station ocpp201j.ChargingStationIdentity,
		request getcertificatestatus.Request,
	) (getcertificatestatus.Response, error)
	// NotifyEVChargingNeeds answers a NotifyEVChargingNeedsRequest
	// (use cases K15 and K17).
	NotifyEVChargingNeeds(
		ctx context.Context,
		station ocpp201j.ChargingStationIdentity,
		request notifyevchargingneeds.Request,
	) (notifyevchargingneeds.Response, error)
	// NotifyEVChargingSchedule answers a NotifyEVChargingScheduleRequest
	// (use cases K15 to K17).
	NotifyEVChargingSchedule(
		ctx context.Context,
		station ocpp201j.ChargingStationIdentity,
		request notifyevchargingschedule.Request,
	) (notifyevchargingschedule.Response, error)
	// SignCertificate answers whether the CSMS can process the Certificate
	// Signing Request (use cases A02 and A03).
	SignCertificate(
		ctx context.Context,
		station ocpp201j.ChargingStationIdentity,
		request signcertificate.Request,
	) (signcertificate.Response, error)
	// TransactionEvent answers a TransactionEventRequest (functional block
	// E): the status of its idToken, and the cost.
	TransactionEvent(
		ctx context.Context,
		station ocpp201j.ChargingStationIdentity,
		request transactionevent.Request,
	) (transactionevent.Response, error)
}
