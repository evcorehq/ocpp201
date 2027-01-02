package chargingstation

import (
	"slices"
)

// tried returns the events of the instruction when the search tries the EVSE
// of the event for its transaction. The events that needed no instruction
// stay as they are: see [Event.Free].
func (i Instruction) tried(event Event) []Event {
	events := slices.Clone(i.Events)

	for index, earlier := range events {
		if !earlier.Free && earlier.isOf(event.TransactionId) {
			events[index].EvseId = cloned(event.EvseId)
		}
	}

	return events
}

// onOneEVSE reports whether each event can have a place of its own, while all
// the events of a transaction are on one EVSE.
//
// A transaction whose events all name no EVSE can be on an EVSE that no
// instruction names. Its events then count only for the instructions for
// every EVSE, each of them for one. Those places are for that transaction
// alone. When its events do not all fit there, the transaction is on the EVSE
// of an instruction that keeps one of them, and its events count for that EVSE
// alone. The search tries each such EVSE for each such transaction.
//
// An event that needed no instruction takes a place, but its transaction can
// be on any EVSE: the search is about the other events only. See [Event.Free].
//
// The Charging Station decides how long the search is, so it has at most
// maxSearch steps. It takes the transactions in the order in which they
// joined the search: see [bound]. When the steps run out, it starts once
// more, with the transaction that has the most events first: see
// [mostFirst]. After those steps too, the event counts as not asked for.
func onOneEVSE(triggered []Instruction) bool {
	inOrder, count := bound(triggered)

	first := search{left: maxSearch}
	if first.finds(triggered, transactionsOf(inOrder), noEVSE) {
		return true
	}

	// A search with a step left tried every EVSE: there is no way.
	second := search{left: maxSearch}

	return first.left == none &&
		second.finds(triggered, mostFirst(inOrder, count), noEVSE)
}

// search looks for the EVSE of each transaction that is on the EVSE of an
// instruction.
type search struct {
	// left is the number of steps that the search can still take.
	left int
}

// finds reports whether each event has a place of its own when each of the
// transactions is on one EVSE. other stands for an EVSE that no instruction
// names and that no earlier transaction of the search has.
func (s *search) finds(
	triggered []Instruction, transactions []string, other int32,
) bool {
	_, enough := ownersOf(triggered, eventsOf(triggered))
	if !enough || len(transactions) == none {
		return enough
	}

	transactionId, rest := transactions[first], transactions[one:]

	return slices.ContainsFunc(
		evsesOf(triggered, transactionId, other), func(evseId int32) bool {
			if s.left == none {
				return false
			}

			s.left--

			return s.finds(moved(triggered, Event{
				Number: none, TransactionId: transactionId,
				EvseId: &evseId, SeqNo: nil, Free: false,
			}, Instruction.tried), rest, other-one)
		},
	)
}

// evsesOf returns the EVSEs that the transaction can be on: those of the
// instructions for one EVSE that keep one of its events. When an instruction
// for one message of any EVSE keeps one of them, it can also be on another
// EVSE: the list then has other too.
func evsesOf(
	triggered []Instruction, transactionId string, other int32,
) []int32 {
	var evses []int32

	for _, kept := range triggered {
		evseId := other
		if kept.EvseId != nil {
			evseId = *kept.EvseId
		}

		if kept.Once && !slices.Contains(evses, evseId) &&
			slices.ContainsFunc(kept.Events, func(event Event) bool {
				return event.isOf(transactionId)
			}) {
			evses = append(evses, evseId)
		}
	}

	return evses
}

// bound returns one event of each transaction that must be on the EVSE of an
// instruction for one EVSE: it has more than one event, none of them names an
// EVSE, and they do not all fit in the instructions for every EVSE. The
// transactions are in the order in which they joined the search: each one
// joins with its first event that makes all of this true. It also returns
// the number of events of each transaction, by the key of its events.
func bound(triggered []Instruction) ([]Event, map[string]int) {
	every := newOwners(slices.DeleteFunc(
		slices.Clone(triggered), func(kept Instruction) bool {
			return kept.Once
		},
	))

	var (
		found  []Event
		count  = make(map[string]int)
		full   = make(map[string]bool)
		listed = make(map[string]bool)
	)

	for _, event := range unnamed(triggered) {
		key := event.key()
		count[key]++
		full[key] = full[key] || !every.give(event)

		if full[key] && count[key] > one && !listed[key] {
			listed[key] = true

			found = append(found, event)
		}
	}

	return found, count
}

// mostFirst returns the transactions of the events, the one with the most
// events first. count has the number of events of each transaction, by the
// key of its events. A transaction with more events has fewer EVSEs to be
// on, so this order often needs fewer steps when the EVSEs differ.
func mostFirst(events []Event, count map[string]int) []string {
	sorted := slices.Clone(events)
	slices.SortStableFunc(sorted, func(event, other Event) int {
		return count[other.key()] - count[event.key()]
	})

	return transactionsOf(sorted)
}

// transactionsOf returns the transaction of each event.
func transactionsOf(events []Event) []string {
	transactions := make([]string, len(events))
	for index, event := range events {
		transactions[index] = event.TransactionId
	}

	return transactions
}

// unnamed returns the events that needed an instruction and whose transaction
// named no EVSE, in the order of their numbers.
func unnamed(triggered []Instruction) []Event {
	return slices.DeleteFunc(eventsOf(triggered), func(event Event) bool {
		return event.EvseId != nil || event.Free
	})
}
