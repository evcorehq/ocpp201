// Package dispatch answers the CALLs of OCPP 2.0.1 Charging Stations on the
// CSMS side.
//
// [Dispatcher.HandleCall] takes a CALL and returns the CALLRESULT or the
// CALLERROR that answers it. It checks the request against the spec, asks the
// Decider of the CSMS for a business answer where the message needs one, saves
// what the Charging Station reported together with its event, and only then
// answers. So an answered message is never lost.
//
// A Charging Station whose last BootNotificationResponse was not Accepted gets
// CALLERROR SecurityError for the messages that it may not send yet (B01.FR.10,
// B02.FR.09, B03.FR.07). Such a message leaves no event. [Dispatcher.Sending]
// notes the messages that the CSMS asks for, and [Dispatcher.Answered] that the
// station accepted to send them. The station may then send them in status
// Pending, and no more often than the CSMS asked for. A TransactionEventRequest
// names its EVSE only once (E01.FR.16). So the Dispatcher reads the transaction
// of an event from the [store.Store]. It checks an event without an EVSE with
// the EVSE that an earlier event named, and refuses an event that names
// another EVSE than that one. [Dispatcher.Discard] ends the note of a
// CALL that never went out. Sending refuses the CALLs that the
// CSMS may not send before it accepted the station (B02.FR.05, B03.FR.03), and
// the CALLs that break a rule of the next section.
//
// [CheckAnswer] finds an answer of the station that belongs to other variables
// or monitors than the request of the CSMS.
//
// Any other CALL whose payload breaks a rule, or whose Action has no handler,
// gets a CALLERROR and leaves an [events.CallRefused] with its payload. The
// Charging Station can discard the message, and the CSMS can still find what
// it reported.
//
// # Rules for the CALLs of the CSMS
//
// The JSON schemas and the field rules are the work of
// github.com/evcorehq/ocpp201j and github.com/evcorehq/ocpp201messages.
// [Dispatcher.Sending] applies them, also to the normal message in a signed
// one, and refuses a message that the CSMS does not send. It adds the rules
// that the use cases of Part 2 give to the CSMS, where the request alone shows
// that it breaks them.
// It then returns [ErrInvalidCall] with the field and the ID of the rule:
//
//   - CertificateSigned and InstallCertificate: A00.FR.507. The certificate
//     must be PEM encoded. The Charging Station verifies its content.
//   - ClearChargingProfile: K10.FR.02.
//   - CustomerInformation: N09.FR.04, N09.FR.09 and N10.FR.08.
//   - GetChargingProfiles: K09.FR.03.
//   - GetLog: a remoteLocation that is a URL.
//   - PublishFirmware: a location that is a URI, and an MD5 checksum of
//     32 hexadecimal digits.
//   - RequestStartTransaction: F01.FR.11 and F02.FR.19, and the rules of
//     SetChargingProfile for its charging profile.
//   - SendLocalList: D01.FR.18, and C01.FR.17 for the languages and the
//     personal message of an idTokenInfo.
//   - SetChargingProfile: K01.FR.03, 16, 22, 31, 35, 38, 40, 41 and 60, and
//     K04.FR.03. Only a TxProfile has a transactionId (Datatypes, section
//     2.10).
//   - SetDisplayMessage: O01.FR.17 and O02.FR.12. The language is a tag of RFC
//     5646, such as "en-US". A message with format URI has a URI as content.
//   - SetNetworkProfile: an ocppCsmsUrl that is a URL of RFC 3986 with a host
//     and the scheme ws or wss (Part 4, section 3.1.1). It has no user and no
//     fragment (RFC 6455, section 3). A preferred network has five or six
//     digits (Datatypes, section 2.3).
//   - SetVariables: B05.FR.13. An Identity is one that a station can connect
//     with (Part 4, section 3.1.1).
//   - TriggerMessage: F06.FR.13.
//   - UnpublishFirmware: an MD5 checksum of 32 hexadecimal digits.
//   - UpdateFirmware: L01.FR.09 and L01.FR.11, when only one of signature and
//     signingCertificate is set, and A00.FR.507. Its location is a URI, and
//     its signature is base64 encoded.
//
// A rule that depends on the state of the station, such as the number of
// phases or the values of its variables, is the work of the CSMS. Sending lets
// a CALL through that breaks one, for example:
//
//   - K01.FR.34: no more than one schedule in a TxProfile before the station
//     sent a NotifyEVChargingNeedsRequest for the transaction.
//   - B05.FR.11, B06.FR.05, B08.FR.06 and N06.FR.04: no more items in one
//     request than the variable ItemsPerMessage of that request allows.
//
// # Rules for the answers of the Decider
//
// An answer that breaks a rule of the spec counts as no answer:
//
//   - Authorize: for a request with a contract certificate, certificateStatus
//     and idTokenInfo.status must go together (C07.FR.13 to C07.FR.17). Status
//     NotAtThisLocation has no evseId (C01.FR.22). The languages and the
//     personal message obey the rules of SendLocalList.
//   - Get15118EVCertificate: the exiResponse is base64 encoded.
//   - GetCertificateStatus: the ocspResult is an OCSPResponse (M06.FR.08 and
//     M06.FR.09). Status Accepted needs one with a certificate status
//     (M06.FR.04). The Dispatcher does not verify its content.
//   - TransactionEvent: a request with an idToken needs an idTokenInfo
//     (E01.FR.12), with status Accepted for type NoAuthorization (C02.FR.02).
//     Its texts obey the rules of Authorize.
//
// # No answer of the Decider
//
// When the Decider gives no answer, the Dispatcher sends the fallback of [ADR
// 0017] in evcorehq/ocpp. [Dispatcher.HandleCall] also returns the error of the
// Decider, unless no Decider is set:
//
//   - BootNotification: status Pending, with [BootRetryInterval].
//   - SignCertificate: status Rejected (A02.FR.12).
//   - TransactionEvent without an idToken: an empty TransactionEventResponse,
//     because every field of it is optional.
//   - TransactionEvent with an idToken of type NoAuthorization, for example a
//     start by button: idTokenInfo with status Accepted (C02.FR.02), and the
//     other fields of the answer.
//   - Get15118EVCertificate: status Failed, with an empty exiResponse.
//   - GetCertificateStatus: status Failed (M06.FR.04).
//   - NotifyEVChargingNeeds: status Rejected (K15.FR.04).
//   - DataTransfer when no Decider is set: status UnknownVendorId (P02.FR.06),
//     because the CSMS then implements no vendorId.
//   - Every other message: CALLERROR InternalError. The Charging Station sends
//     a TransactionEvent again (E13).
//
// # Other messages
//
// The CSMS gets the charging profiles and the charging limits that a Charging
// Station reports (use cases K09 and K12 to K14) as events. The engine does not
// keep them: a charging profile belongs to the CSMS that set it.
//
// The Dispatcher answers every message that the spec lets a Charging Station
// send. A CALL whose Action only the CSMS sends gets CALLERROR NotSupported.
//
// [ADR 0017]: https://github.com/evcorehq/ocpp/blob/main/docs/adr/0017-decider-fallback-per-message.md
package dispatch
