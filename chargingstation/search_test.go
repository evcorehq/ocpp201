//go:build !functional && !integration

package chargingstation

import (
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// twoEvents returns two instructions for one event of the EVSE each, which
// both keep the two events of one transaction that named no EVSE.
func twoEvents(evseId int32) []Instruction {
	const transactionId = "T1"

	events := []Event{
		{
			Number: one, TransactionId: transactionId,
			EvseId: nil, SeqNo: nil, Free: false,
		},
		{
			Number: one + one, TransactionId: transactionId,
			EvseId: nil, SeqNo: nil, Free: false,
		},
	}

	kept := Instruction{
		Message: Message{
			Action: ocpp201j.ActionTransactionEvent, RequestId: nil,
			EvseId: &evseId, ConnectorId: nil, CertificateType: "",
			TransactionId: nil, SeqNo: nil,
		},
		MessageId: "1", Once: true, Accepted: true,
		Done: nil, Events: events, Since: none,
	}

	return []Instruction{kept, kept}
}

// The Charging Station decides how long the search for the EVSE of each
// transaction is. When the search has no step left, the event counts as not
// asked for: the CSMS refuses what it cannot check (B02.FR.09).
func TestSearch_finds_noStepLeft(t *testing.T) {
	t.Parallel()

	const evse = 1

	triggered := twoEvents(evse)

	inOrder, _ := bound(triggered)

	transactions := transactionsOf(inOrder)
	if len(transactions) != one {
		t.Fatalf("bound = %v, want one transaction", transactions)
	}

	enough := search{left: one}
	if !enough.finds(triggered, transactions, noEVSE) {
		t.Error("the search with one step finds no EVSE")
	}

	short := search{left: none}
	if short.finds(triggered, transactions, noEVSE) {
		t.Error("the search without a step finds an EVSE")
	}

	if !onOneEVSE(triggered) {
		t.Error("the events are not on one EVSE")
	}
}
