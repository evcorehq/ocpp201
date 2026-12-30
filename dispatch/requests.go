package dispatch

import (
	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/cancelreservation"
	"github.com/evcorehq/ocpp201messages/certificatesigned"
	"github.com/evcorehq/ocpp201messages/changeavailability"
	"github.com/evcorehq/ocpp201messages/clearcache"
	"github.com/evcorehq/ocpp201messages/cleardisplaymessage"
	"github.com/evcorehq/ocpp201messages/clearvariablemonitoring"
	"github.com/evcorehq/ocpp201messages/costupdated"
	"github.com/evcorehq/ocpp201messages/datatransfer"
	"github.com/evcorehq/ocpp201messages/deletecertificate"
	"github.com/evcorehq/ocpp201messages/getbasereport"
	"github.com/evcorehq/ocpp201messages/getcompositeschedule"
	"github.com/evcorehq/ocpp201messages/getdisplaymessages"
	"github.com/evcorehq/ocpp201messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp201messages/getlocallistversion"
	"github.com/evcorehq/ocpp201messages/getlog"
	"github.com/evcorehq/ocpp201messages/getmonitoringreport"
	"github.com/evcorehq/ocpp201messages/getreport"
	"github.com/evcorehq/ocpp201messages/gettransactionstatus"
	"github.com/evcorehq/ocpp201messages/getvariables"
	"github.com/evcorehq/ocpp201messages/installcertificate"
	"github.com/evcorehq/ocpp201messages/publishfirmware"
	"github.com/evcorehq/ocpp201messages/requeststoptransaction"
	"github.com/evcorehq/ocpp201messages/reservenow"
	"github.com/evcorehq/ocpp201messages/reset"
	"github.com/evcorehq/ocpp201messages/setdisplaymessage"
	"github.com/evcorehq/ocpp201messages/setmonitoringbase"
	"github.com/evcorehq/ocpp201messages/setmonitoringlevel"
	"github.com/evcorehq/ocpp201messages/setnetworkprofile"
	"github.com/evcorehq/ocpp201messages/setvariablemonitoring"
	"github.com/evcorehq/ocpp201messages/unlockconnector"
	"github.com/evcorehq/ocpp201messages/unpublishfirmware"
	"github.com/evcorehq/ocpp201messages/updatefirmware"
)

// plainChecks returns the check of each Action of the CSMS that has no rule
// beyond the fields of its request.
func plainChecks() map[ocpp201j.Action]callCheck {
	return map[ocpp201j.Action]callCheck{
		ocpp201j.ActionCancelReservation:          obeys[cancelreservation.Request](),
		ocpp201j.ActionCertificateSigned:          obeys[certificatesigned.Request](),
		ocpp201j.ActionChangeAvailability:         obeys[changeavailability.Request](),
		ocpp201j.ActionClearCache:                 obeys[clearcache.Request](),
		ocpp201j.ActionClearDisplayMessage:        obeys[cleardisplaymessage.Request](),
		ocpp201j.ActionClearVariableMonitoring:    obeys[clearvariablemonitoring.Request](),
		ocpp201j.ActionCostUpdated:                obeys[costupdated.Request](),
		ocpp201j.ActionDataTransfer:               obeys[datatransfer.Request](),
		ocpp201j.ActionDeleteCertificate:          obeys[deletecertificate.Request](),
		ocpp201j.ActionGetBaseReport:              obeys[getbasereport.Request](),
		ocpp201j.ActionGetCompositeSchedule:       obeys[getcompositeschedule.Request](),
		ocpp201j.ActionGetDisplayMessages:         obeys[getdisplaymessages.Request](),
		ocpp201j.ActionGetInstalledCertificateIds: obeys[getinstalledcertificateids.Request](),
		ocpp201j.ActionGetLocalListVersion:        obeys[getlocallistversion.Request](),
		ocpp201j.ActionGetLog:                     obeys[getlog.Request](),
		ocpp201j.ActionGetMonitoringReport:        obeys[getmonitoringreport.Request](),
		ocpp201j.ActionGetReport:                  obeys[getreport.Request](),
		ocpp201j.ActionGetTransactionStatus:       obeys[gettransactionstatus.Request](),
		ocpp201j.ActionGetVariables:               obeys[getvariables.Request](),
		ocpp201j.ActionInstallCertificate:         obeys[installcertificate.Request](),
		ocpp201j.ActionPublishFirmware:            obeys[publishfirmware.Request](),
		ocpp201j.ActionRequestStopTransaction:     obeys[requeststoptransaction.Request](),
		ocpp201j.ActionReserveNow:                 obeys[reservenow.Request](),
		ocpp201j.ActionReset:                      obeys[reset.Request](),
		ocpp201j.ActionSetDisplayMessage:          obeys[setdisplaymessage.Request](),
		ocpp201j.ActionSetMonitoringBase:          obeys[setmonitoringbase.Request](),
		ocpp201j.ActionSetMonitoringLevel:         obeys[setmonitoringlevel.Request](),
		ocpp201j.ActionSetNetworkProfile:          obeys[setnetworkprofile.Request](),
		ocpp201j.ActionSetVariableMonitoring:      obeys[setvariablemonitoring.Request](),
		ocpp201j.ActionUnlockConnector:            obeys[unlockconnector.Request](),
		ocpp201j.ActionUnpublishFirmware:          obeys[unpublishfirmware.Request](),
		ocpp201j.ActionUpdateFirmware:             obeys[updatefirmware.Request](),
	}
}
