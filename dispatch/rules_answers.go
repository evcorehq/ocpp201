package dispatch

import (
	"context"
	"errors"
	"slices"

	"github.com/evcorehq/ocpp201/decider"
	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/authorize"
	"github.com/evcorehq/ocpp201messages/get15118evcertificate"
	"github.com/evcorehq/ocpp201messages/getcertificatestatus"
	"github.com/evcorehq/ocpp201messages/transactionevent"
	types "github.com/evcorehq/ocpp201types"
)

// errInvalidAnswer is the fault of an answer of the Decider that breaks a rule
// that the spec gives to the CSMS. Such an answer counts as no answer.
var errInvalidAnswer = errors.New("the answer breaks the spec")

// answered is a request with the answer of the Decider.
type answered[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload] struct {
	request  Q
	response R
}

// fitting returns asked with an error for an answer that breaks a rule.
func fitting[Q ocpp201j.RequestPayload, R ocpp201j.ResponsePayload](
	asked askFunc[Q, R],
	rules ...rule[answered[Q, R]],
) askFunc[Q, R] {
	return func(
		csms decider.Decider,
		ctx context.Context,
		identity ocpp201j.ChargingStationIdentity,
		request Q,
	) (R, error) {
		response, err := asked(csms, ctx, identity, request)
		if err != nil {
			return response, err
		}

		return response, faultsAs(errInvalidAnswer, answered[Q, R]{
			request: request, response: response,
		}, rules)
	}
}

// authorization is an AuthorizeRequest with its answer.
type authorization = answered[authorize.Request, authorize.Response]

// authorizeRules are the rules for the answer to an AuthorizeRequest.
func authorizeRules() []rule[authorization] {
	return append(slices.Concat(certificateRules(), shownRules()),
		rule[authorization]{
			func(done authorization) bool {
				info := done.response.IdTokenInfo()

				return info.Status() ==
					types.AuthorizationStatusEnumTypeNotAtThisLocation &&
					len(info.EvseId()) != none
			},
			"idTokenInfo.evseId: must be absent with status " +
				"NotAtThisLocation (C01.FR.22)",
		},
	)
}

// shownRules are the rules for the texts of the answer, which the Charging
// Station shows.
func shownRules() []rule[authorization] {
	return infoRules(func(done authorization) []types.IdTokenInfoType {
		return []types.IdTokenInfoType{done.response.IdTokenInfo()}
	})
}

// certificateRules are the rules for the certificateStatus of an answer.
func certificateRules() []rule[authorization] {
	return []rule[authorization]{
		{
			func(done authorization) bool {
				return hasCertificate(done.request) &&
					!isCertificateResult(done.response.CertificateStatus())
			},
			"certificateStatus: must give the result for the certificate " +
				"of the request (C07.FR.13 to C07.FR.17)",
		},
		statusRule(
			types.AuthorizeCertificateStatusEnumTypeContractCancelled,
			isRefused,
			"must be Blocked, Expired, Invalid or Unknown with "+
				"certificateStatus ContractCancelled (C07.FR.13)",
		),
		statusRule(
			types.AuthorizeCertificateStatusEnumTypeAccepted,
			func(status types.AuthorizationStatusEnumType) bool {
				return !isRefused(status)
			},
			"must not be Blocked, Expired, Invalid or Unknown with "+
				"certificateStatus Accepted (C07.FR.14)",
		),
		statusRule(
			types.AuthorizeCertificateStatusEnumTypeCertificateExpired,
			isStatus(types.AuthorizationStatusEnumTypeExpired),
			"must be Expired with certificateStatus CertificateExpired "+
				"(C07.FR.15)",
		),
		statusRule(
			types.AuthorizeCertificateStatusEnumTypeCertificateRevoked,
			isStatus(types.AuthorizationStatusEnumTypeInvalid),
			"must be Invalid with certificateStatus CertificateRevoked "+
				"(C07.FR.16)",
		),
		statusRule(
			types.AuthorizeCertificateStatusEnumTypeCertChainError,
			isStatus(types.AuthorizationStatusEnumTypeInvalid),
			"must be Invalid with certificateStatus CertChainError "+
				"(C07.FR.17)",
		),
	}
}

// statusRule returns the rule for the idTokenInfo.status that goes with the
// result for the certificate of the request.
func statusRule(
	result types.AuthorizeCertificateStatusEnumType,
	fits func(status types.AuthorizationStatusEnumType) bool,
	text string,
) rule[authorization] {
	return rule[authorization]{
		func(done authorization) bool {
			given := done.response.CertificateStatus()

			return hasCertificate(done.request) &&
				given != nil && *given == result &&
				!fits(done.response.IdTokenInfo().Status())
		},
		"idTokenInfo.status: " + text,
	}
}

// hasCertificate reports whether the request has the contract certificate of
// the EV, or its hash data.
func hasCertificate(request authorize.Request) bool {
	return request.Certificate() != nil ||
		len(request.Iso15118CertificateHashData()) != none
}

// isCertificateResult reports whether the status is one that C07.FR.13 to
// C07.FR.17 name. The spec marks the other ones as not used.
func isCertificateResult(
	status *types.AuthorizeCertificateStatusEnumType,
) bool {
	return status != nil && *status !=
		types.AuthorizeCertificateStatusEnumTypeSignatureError &&
		*status !=
			types.AuthorizeCertificateStatusEnumTypeNoCertificateAvailable
}

// isRefused reports whether the status is one of those of C07.FR.13.
func isRefused(status types.AuthorizationStatusEnumType) bool {
	return slices.Contains([]types.AuthorizationStatusEnumType{
		types.AuthorizationStatusEnumTypeBlocked,
		types.AuthorizationStatusEnumTypeExpired,
		types.AuthorizationStatusEnumTypeInvalid,
		types.AuthorizationStatusEnumTypeUnknown,
	}, status)
}

// isStatus returns the check for one status.
func isStatus(
	want types.AuthorizationStatusEnumType,
) func(status types.AuthorizationStatusEnumType) bool {
	return func(status types.AuthorizationStatusEnumType) bool {
		return status == want
	}
}

// transactionAnswer is a TransactionEventRequest with its answer.
type transactionAnswer = answered[
	transactionevent.Request, transactionevent.Response,
]

// transactionRules are the rules for the answer to a TransactionEventRequest.
func transactionRules() []rule[transactionAnswer] {
	return slices.Concat(tokenRules(), updatedRules())
}

// updatedRules are the rules for the texts of the answer.
func updatedRules() []rule[transactionAnswer] {
	return append(
		contentRules("updatedPersonalMessage", "Datatypes, section 2.30",
			func(done transactionAnswer) []types.MessageContentType {
				return oneOrNone(done.response.UpdatedPersonalMessage())
			},
		),
		infoRules(func(done transactionAnswer) []types.IdTokenInfoType {
			return oneOrNone(done.response.IdTokenInfo())
		})...,
	)
}

// tokenRules are the rules for the idTokenInfo of the answer.
func tokenRules() []rule[transactionAnswer] {
	return []rule[transactionAnswer]{
		{
			func(done transactionAnswer) bool {
				return done.request.IdToken() != nil &&
					done.response.IdTokenInfo() == nil
			},
			"idTokenInfo: must be present for a request with an idToken " +
				"(E01.FR.12, C02.FR.02)",
		},
		{
			func(done transactionAnswer) bool {
				info := done.response.IdTokenInfo()

				return needsNoAuthorization(done.request) && info != nil &&
					info.Status() != types.AuthorizationStatusEnumTypeAccepted
			},
			"idTokenInfo.status: must be Accepted for an idToken of type " +
				"NoAuthorization (C02.FR.02)",
		},
	}
}

// needsNoAuthorization reports whether the idToken of the request has type
// NoAuthorization, for example after a start by button.
func needsNoAuthorization(request transactionevent.Request) bool {
	return request.IdToken() != nil && request.IdToken().Type() ==
		types.IdTokenEnumTypeNoAuthorization
}

// contractAnswer is a Get15118EVCertificateRequest with its answer.
type contractAnswer = answered[
	get15118evcertificate.Request, get15118evcertificate.Response,
]

// contractRules are the rules for the answer to a Get15118EVCertificateRequest.
func contractRules() []rule[contractAnswer] {
	return []rule[contractAnswer]{{
		func(done contractAnswer) bool {
			return !isBase64(done.response.ExiResponse().Value())
		},
		"exiResponse: must be base64 encoded (Messages, section 1.16.2)",
	}}
}

// statusAnswer is a GetCertificateStatusRequest with its answer.
type statusAnswer = answered[
	getcertificatestatus.Request, getcertificatestatus.Response,
]

// ocspRules are the rules for the answer to a GetCertificateStatusRequest.
func ocspRules() []rule[statusAnswer] {
	return []rule[statusAnswer]{
		{
			func(done statusAnswer) bool {
				result := done.response.OcspResult()
				if result == nil {
					return false
				}

				_, isResponse := ocspStatus(result.Value())

				return !isResponse
			},
			"ocspResult: must be an OCSPResponse, DER and then base64 " +
				"encoded (M06.FR.08 and M06.FR.09)",
		},
		{
			func(done statusAnswer) bool {
				result := done.response.OcspResult()
				if result == nil || done.response.Status() !=
					types.GetCertificateStatusEnumTypeAccepted {
					return false
				}

				status, _ := ocspStatus(result.Value())

				return status != successful
			},
			"status: must be Failed when the OCSPResponse has no " +
				"certificate status (M06.FR.04)",
		},
	}
}
