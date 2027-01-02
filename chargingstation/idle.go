package chargingstation

import (
	"cmp"
	"slices"
)

// split returns the instructions with the events that need a search for their
// place, and the other events of each instruction. Those have a place of their
// own in an instruction for every EVSE, which no event of the search can want:
//
//   - The place of an EVSE that no instruction for one message and no event in
//     sent names.
//   - The places of a transaction that named no EVSE, when each of its events
//     fits in another instruction for every EVSE.
//
// The events of the transactions in sent always need the search.
func split(triggered []Instruction, sent []Event) ([]Instruction, [][]Event) {
	idle := idleOf(triggered, sent)
	near := slices.Clone(triggered)
	far := make([][]Event, len(triggered))

	for index, kept := range triggered {
		isIdle := func(event Event) bool { return idle.has(kept, event) }
		if !slices.ContainsFunc(kept.Events, isIdle) {
			continue
		}

		near[index].Events = slices.DeleteFunc(
			slices.Clone(kept.Events), isIdle,
		)
		far[index] = slices.DeleteFunc(
			slices.Clone(kept.Events), func(event Event) bool {
				return !isIdle(event)
			},
		)
	}

	return near, far
}

// idle says which events need no search for their place: see [split].
type idle struct {
	// sent holds the events that are about to get a place.
	sent []Event
	// evses holds the EVSEs whose events need the search.
	evses map[int32]bool
	// free holds the transactions without an EVSE whose events need none, by
	// their key.
	free map[string]bool
}

// idleOf finds the events that need no search for their place.
func idleOf(triggered []Instruction, sent []Event) idle {
	idle := idle{
		sent: sent, evses: make(map[int32]bool), free: freeOf(triggered),
	}

	for _, event := range sent {
		delete(idle.free, event.ofTransaction())
		idle.searches(event.EvseId)
	}

	for _, kept := range triggered {
		if !kept.Once {
			continue
		}

		idle.searches(kept.EvseId)

		for _, event := range kept.Events {
			idle.searches(event.EvseId)
		}
	}

	return idle
}

// searches notes that the events of the EVSE need the search.
func (i idle) searches(evseId *int32) {
	if evseId != nil {
		i.evses[*evseId] = true
	}
}

// has reports whether the event that the instruction keeps needs no search.
func (i idle) has(kept Instruction, event Event) bool {
	if event.EvseId == nil {
		return i.free[event.key()]
	}

	return !kept.Once && !i.evses[*event.EvseId] &&
		!slices.ContainsFunc(i.sent, func(sent Event) bool {
			return event.isOf(sent.TransactionId)
		})
}

// freeOf returns the transactions whose events name no EVSE and all fit in
// the instructions for every EVSE, each event in another one. Their keys are
// those of [Event.key].
func freeOf(triggered []Instruction) map[string]bool {
	var (
		// oldest holds the number of the first event of each transaction.
		oldest = make(map[string]int)
		free   = make(map[string]bool)
		// many holds the transactions with more than one event.
		many = make(map[string]bool)
	)

	for index, event := range keptIn(triggered) {
		if event.EvseId != nil {
			continue
		}

		key := event.key()
		// The number of an event is never 0.
		oldest[key] = cmp.Or(oldest[key], event.Number)
		many[key] = many[key] || oldest[key] != event.Number
		free[key] = free[key] || !triggered[index].Once
	}

	for _, key := range crowded(triggered, many) {
		delete(free, key)
	}

	return free
}

// crowded returns the keys of the transactions in many whose events do not
// all fit in the instructions for every EVSE.
func crowded(triggered []Instruction, many map[string]bool) []string {
	if len(many) == none {
		return nil
	}

	picked := slices.Clone(triggered)
	for index, kept := range picked {
		picked[index].Events = slices.DeleteFunc(
			slices.Clone(kept.Events), func(event Event) bool {
				return event.EvseId != nil || !many[event.key()]
			},
		)
	}

	every := newOwners(slices.DeleteFunc(
		slices.Clone(picked), func(kept Instruction) bool {
			return kept.Once
		},
	))

	var full []string

	for _, event := range eventsOf(picked) {
		if !every.give(event) {
			full = append(full, event.key())
		}
	}

	return full
}
