package chargingstation

import (
	"cmp"
	"iter"
	"maps"
	"slices"
	"strconv"
	"strings"

	types "github.com/evcorehq/ocpp201types"
)

// Event is a TransactionEventRequest that the Charging Station sent while it
// had an instruction for it.
type Event struct {
	// Number tells the events of a Charging Station apart.
	Number int `json:"number"`
	// TransactionId is the transaction of the event.
	TransactionId string `json:"transactionId"`
	// EvseId is the EVSE of the transaction. It is nil as long as no event of
	// the transaction named it, which only one of them does (E01.FR.16).
	EvseId *int32 `json:"evseId,omitempty"`
	// SeqNo is the seqNo of the event, or nil when it has none.
	SeqNo *int32 `json:"seqNo,omitempty"`
	// Free is true when the Charging Station needed no instruction to send
	// the event: its registration status was not Pending. Such an event can
	// be the answer to an instruction or not. So it takes the place of an
	// answer, and it does not bind its transaction to the EVSE of an
	// instruction. It leaves an instruction for another EVSE than the one
	// that its transaction names later: see [ChargingStation.Sent].
	Free bool `json:"free,omitempty"`
}

// isOf reports whether the event is of the transaction. The case of a
// transactionId does not count (Part 2, 2.1.4).
func (e Event) isOf(transactionId string) bool {
	return strings.EqualFold(e.TransactionId, transactionId)
}

// Repeats reports whether the message is a TransactionEventRequest that the
// Charging Station sent before for an instruction that it still has. A repeat
// names no other EVSE than the one of the transaction, and fits the
// instruction as the first one did. [ChargingStation.MaySend] allows it, and
// [ChargingStation.Sent] changes nothing for it.
func (c ChargingStation) Repeats(message Message) bool {
	return message.isEvent() && message.SeqNo != nil &&
		slices.ContainsFunc(c.triggered, func(kept Instruction) bool {
			return kept.covers(message) &&
				slices.ContainsFunc(kept.Events, message.repeats)
		})
}

// repeats reports whether m is the event again: it has the same transaction
// and seqNo, and it names no EVSE or the one of the transaction.
func (m Message) repeats(event Event) bool {
	return event.isOf(*m.TransactionId) &&
		event.SeqNo != nil && *event.SeqNo == *m.SeqNo &&
		(m.EvseId == nil || event.EvseId != nil && *event.EvseId == *m.EvseId)
}

// sentEvent returns c after an event of a transaction, and whether an
// instruction asked for it.
//
// The event can leave out its EVSE, so more than one instruction can ask for
// it, and nobody can tell which one it completes. So each of them keeps the
// event, but one whose place for it never gets free: see [ownedOf]. An
// instruction is over when the other ones are not enough for all the events
// that they keep. One that is over stays with its event, so that the Charging
// Station can send the event again: see [ChargingStation.Sent].
//
// A transaction is on one EVSE. So the instructions do not ask for the event
// when the events of its transaction need instructions for more than one
// EVSE: see [onOneEVSE].
func (c ChargingStation) sentEvent(message Message) (ChargingStation, bool) {
	event := c.eventOf(c.triggered, message)
	settled := settle(released(c.triggered, event), event)
	triggered := withEVSE(settled.near(), event)
	owned := ownedOf(triggered)

	for index := range triggered {
		kept := &triggered[index]
		if kept.allows(message) && fits(kept.EvseId, event.EvseId) &&
			!owned[kept.placeOf(event, index)] {
			// The instruction shares its events with c.
			kept.Events = append(slices.Clip(kept.Events), event)
		}
	}

	asked := slices.ContainsFunc(triggered, func(kept Instruction) bool {
		return kept.holds(event)
	})
	// The EVSE that the event names is also the one of the earlier events
	// that completed an instruction.
	over := withEVSE(settled.over(), event)
	if !asked || !onOneEVSE(slices.Concat(over, triggered)) {
		return c, false
	}

	c.triggered = slices.Concat(over, settled.whole(triggered))

	return c, true
}

// eventOf returns the event of a TransactionEventRequest, with the EVSE that
// an earlier event of its transaction in the instructions named.
func (c ChargingStation) eventOf(
	triggered []Instruction, message Message,
) Event {
	return Event{
		Number:        nextNumber(triggered),
		TransactionId: *message.TransactionId,
		EvseId: cloned(cmp.Or(
			message.EvseId, evseOf(triggered, *message.TransactionId),
		)),
		SeqNo: cloned(message.SeqNo),
		Free:  c.registration != types.RegistrationStatusEnumTypePending,
	}
}

// endedBy returns c after an event that ends the instruction for every EVSE at
// index, of those that are open. The instruction stays once for that event and
// for each one that it kept, as instructions that are over, so that the
// Charging Station can send those events again. When there are too many
// instructions, the oldest ones that are over go. An earlier event of the
// transaction that needed no instruction leaves the instruction of another
// EVSE than the one that the event names: see [released].
func (c ChargingStation) endedBy(index int, message Message) ChargingStation {
	settled := settle(c.triggered)
	over, open := settled.over(), settled.open()
	ended, rest := open[index], withoutIndex(open, index)

	event := c.eventOf(slices.Concat(over, open), message)
	events := slices.Concat(ended.Events, []Event{event})
	ended.Once = true
	ended.Done = nil
	ended.Events = nil

	// No more than maxInstructions stay.
	for _, event := range events[max(len(events)-maxInstructions, first):] {
		kept := ended.clone()
		kept.Events = []Event{event}
		over = append(over, kept)
	}

	// The event can name the EVSE of its transaction, as in sentEvent.
	c.triggered = withEVSE(released(slices.Concat(
		newest(over, maxInstructions-len(rest)), rest,
	), event), event)

	return c
}

// newest returns the last instructions of kept, at most limit of them. The
// oldest ones are first.
func newest(kept []Instruction, limit int) []Instruction {
	return kept[max(len(kept)-max(limit, first), first):]
}

// evseOf returns the EVSE that the oldest event of the transaction with an
// EVSE has, or nil.
func evseOf(triggered []Instruction, transactionId string) *int32 {
	var oldest *Event

	for _, event := range keptIn(triggered) {
		if event.EvseId != nil && event.isOf(transactionId) &&
			(oldest == nil || event.Number < oldest.Number) {
			oldest = &event
		}
	}

	if oldest == nil {
		return nil
	}

	return oldest.EvseId
}

// nextNumber returns a number that is higher than the one of every event, and
// not lower than the Since of an instruction. The events can go with their
// instructions while another instruction stays. An event that comes after
// that must still count for the one that stays: see [Instruction.Since].
func nextNumber(triggered []Instruction) int {
	number := one

	for _, kept := range triggered {
		number = max(number, kept.Since)
	}

	for _, event := range keptIn(triggered) {
		number = max(number, event.Number+one)
	}

	return number
}

// keptIn returns each event that the instructions keep, with the index of its
// instruction. An event comes once for each instruction that keeps it.
func keptIn(triggered []Instruction) iter.Seq2[int, Event] {
	return func(yield func(int, Event) bool) {
		for index, kept := range triggered {
			stopped := slices.ContainsFunc(
				kept.Events, func(event Event) bool {
					return !yield(index, event)
				},
			)
			if stopped {
				return
			}
		}
	}
}

// eventsOf returns the events that the instructions keep, each of them once,
// in the order of their numbers.
func eventsOf(triggered []Instruction) []Event {
	var events []Event

	seen := make(map[int]bool)

	for _, event := range keptIn(triggered) {
		if !seen[event.Number] {
			seen[event.Number] = true
			events = append(events, event)
		}
	}

	slices.SortFunc(events, func(one, other Event) int {
		return one.Number - other.Number
	})

	return events
}

// withEVSE returns a copy of the instructions in which the earlier events of
// the same transaction have the EVSE that the event names. The copy shares
// the events that stay as they are. An earlier event that needed no
// instruction leaves an instruction for another EVSE: it was not the answer
// to that one.
func withEVSE(triggered []Instruction, event Event) []Instruction {
	return moved(triggered, event, Instruction.named)
}

// released returns the instructions after the event named the EVSE of its
// transaction, for the earlier events of that transaction that needed no
// instruction. Such an event held the place of an answer in each instruction
// that kept it. It leaves an instruction for another EVSE: it was not the
// answer to that one. So that instruction was free all the time, and each
// event that came after the Charging Station accepted it, and that fits it,
// can be its answer: the instruction gets those, also the ones that it lost
// when it seemed to be over. It gets no event that ended an instruction for
// every EVSE: see [notEnding]. The event that left it goes when it has no
// other place: see [withoutLost]. The copy shares the events of the
// instructions that stay as they are.
func released(triggered []Instruction, event Event) []Instruction {
	leaves := func(kept Instruction) bool { return kept.left(event) != none }
	if event.EvseId == nil || !slices.ContainsFunc(triggered, leaves) {
		return triggered
	}

	events := notEnding(triggered)
	copied := slices.Clone(triggered)

	for index, kept := range copied {
		if leaves(kept) {
			copied[index].Events = kept.freed(event, events)
		}
	}

	return withoutLost(copied, event)
}

// notEnding returns the events that the instructions keep, in the order of
// their numbers, without those that ended an instruction for every EVSE. Such
// an instruction is over because the Charging Station ended it, and it stays
// for the repeat of its event: see [ChargingStation.endedBy]. With a second
// place for that event, it would ask for a new event of any EVSE (B02.FR.09).
func notEnding(triggered []Instruction) []Event {
	ending := make(map[int]bool)

	for index, event := range keptIn(triggered) {
		if triggered[index].isEnded() {
			ending[event.Number] = true
		}
	}

	return slices.DeleteFunc(eventsOf(triggered), func(event Event) bool {
		return ending[event.Number]
	})
}

// isEnded reports whether an instruction that keeps an event is what stays
// of an instruction for every EVSE that an event ended: see
// [ChargingStation.endedBy]. It is for one TransactionEventRequest of any
// EVSE. No CALL asks for that: a TriggerMessageRequest without an evse is
// for every EVSE (F06.FR.11).
func (i Instruction) isEnded() bool {
	return i.Once && i.EvseId == nil
}

// withoutLost returns the instructions without the events of the transaction
// that needed no instruction and that have no place left, after the event
// named the EVSE of the transaction: see [released]. Such an event held a
// place as long as it could be the answer to one of several instructions. An
// event that needed an instruction took the last of those places in the
// meantime. So the first one was no answer, and it goes.
func withoutLost(triggered []Instruction, event Event) []Instruction {
	lost := lostOf(triggered, event)
	if len(lost) == none {
		return triggered
	}

	kept := slices.Clone(triggered)
	for index, instruction := range kept {
		kept[index].Events = slices.DeleteFunc(
			slices.Clone(instruction.Events),
			func(other Event) bool { return lost[other.Number] },
		)
	}

	return kept
}

// lostOf returns the numbers of the events that [withoutLost] leaves out.
func lostOf(triggered []Instruction, event Event) map[int]bool {
	isLoose := func(other Event) bool {
		return other.Free && other.isOf(event.TransactionId)
	}
	// The places are those with the EVSE of the transaction.
	owners := newOwners(withEVSE(triggered, event))
	events := eventsOf(owners.triggered)
	loose := slices.DeleteFunc(slices.Clone(events), func(other Event) bool {
		return !isLoose(other)
	})

	// The other events had a place before, and they keep one. So they go
	// first, and an event that needed no instruction gets what is left.
	for _, other := range slices.DeleteFunc(events, isLoose) {
		_ = owners.give(other)
	}

	lost := make(map[int]bool)

	for _, other := range loose {
		if !owners.give(other) {
			lost[other.Number] = true
		}
	}

	return lost
}

// left returns the number of the oldest event that leaves the instruction when
// the event names the EVSE of its transaction, or none: see [released]. The
// number of an event is never 0.
func (i Instruction) left(event Event) int {
	if fits(i.EvseId, event.EvseId) {
		return none
	}

	for _, earlier := range i.Events {
		if earlier.Free && earlier.isOf(event.TransactionId) {
			return earlier.Number
		}
	}

	return none
}

// from returns the number of the oldest event that the instruction can take
// when it gets free: see [released]. That is the first one since the
// Charging Station accepted the instruction. An instruction that an older
// version stored does not say since when, so it takes only the events after
// the one that leaves it.
func (i Instruction) from(event Event) int {
	if i.Since != none {
		return i.Since
	}

	return i.left(event) + one
}

// freed returns the events of the instruction after the event named another
// EVSE for its transaction: see [released]. events holds every event of the
// Charging Station that it can get, in the order of their numbers. An event
// keeps no connector, so an instruction that names one gets no other event.
func (i Instruction) freed(event Event, events []Event) []Event {
	from := i.from(event)

	return slices.DeleteFunc(slices.Clone(events), func(other Event) bool {
		if other.isOf(event.TransactionId) {
			return other.Free || !i.holds(other)
		}

		taken := i.ConnectorId == nil && other.Number >= from &&
			fits(i.EvseId, other.EvseId)

		return !taken && !i.holds(other)
	})
}

// moved returns a copy of the instructions in which those that keep an
// earlier event of the same transaction have the events that change returns.
func moved(
	triggered []Instruction,
	event Event,
	change func(Instruction, Event) []Event,
) []Instruction {
	copied := slices.Clone(triggered)
	if event.EvseId == nil {
		return copied
	}

	for index, kept := range copied {
		if slices.ContainsFunc(kept.Events, func(earlier Event) bool {
			return earlier.isOf(event.TransactionId)
		}) {
			copied[index].Events = change(kept, event)
		}
	}

	return copied
}

// named returns the events of the instruction after the event named the EVSE
// of its transaction: see [withEVSE].
func (i Instruction) named(event Event) []Event {
	events := make([]Event, first, len(i.Events))

	for _, earlier := range i.Events {
		if earlier.isOf(event.TransactionId) {
			earlier.EvseId = cloned(event.EvseId)
		}

		if !earlier.Free || fits(i.EvseId, earlier.EvseId) {
			events = append(events, earlier)
		}
	}

	return events
}

// place is a place for one event in an instruction.
type place struct {
	// index is the index of the instruction.
	index int
	// of is the EVSE or the transaction that the place is for, when the
	// instruction asks for one event of each. Otherwise, it is empty.
	of string
}

// owners says which event completed which instruction.
type owners struct {
	triggered []Instruction
	// holders has the indexes of the instructions that keep an event, by the
	// number of the event.
	holders map[int][]int
	events  map[place]Event
}

// newOwners returns the owners of the instructions, before any event has a
// place.
func newOwners(triggered []Instruction) owners {
	holders := make(map[int][]int)

	for index, kept := range triggered {
		for _, event := range kept.Events {
			holders[event.Number] = append(holders[event.Number], index)
		}
	}

	return owners{
		triggered: triggered, holders: holders, events: make(map[place]Event),
	}
}

// ownedOf returns the places that never get free: each one is the only place of
// an event. An instruction keeps that event until it ends, and no instruction
// gets an older event later.
func ownedOf(triggered []Instruction) map[place]bool {
	owners := newOwners(triggered)
	owned := make(map[place]bool)

	for _, event := range eventsOf(triggered) {
		places := owners.placesOf(event)
		if len(places) == one {
			owned[places[first]] = true
		}
	}

	return owned
}

// ownersOf gives each event a place of its own. It returns false when there are
// not enough places.
func ownersOf(triggered []Instruction, events []Event) (owners, bool) {
	owners := newOwners(triggered)

	return owners, !slices.ContainsFunc(events, func(event Event) bool {
		return !owners.give(event)
	})
}

// give gives the event a place, and reports whether there is one: a free
// place, or else the place of an event that can have another one.
func (o owners) give(event Event) bool {
	for _, free := range o.placesOf(event) {
		_, taken := o.events[free]
		if !taken {
			o.events[free] = event

			return true
		}
	}

	return o.assign(event, make(map[place]bool))
}

// assign gives the event a place, and reports whether there is one. An event
// that had the place gets another one. seen holds the places that were tried.
func (o owners) assign(event Event, seen map[place]bool) bool {
	return slices.ContainsFunc(o.placesOf(event), func(free place) bool {
		if seen[free] {
			return false
		}

		seen[free] = true

		other, taken := o.events[free]
		if taken && !o.assign(other, seen) {
			return false
		}

		o.events[free] = event

		return true
	})
}

// placesOf returns the places that the event can have.
func (o owners) placesOf(event Event) []place {
	holders := o.holders[event.Number]
	places := make([]place, first, len(holders))
	of := event.key()

	for _, index := range holders {
		kept := o.triggered[index]
		if fits(kept.EvseId, event.EvseId) {
			places = append(places, kept.placeAt(index, of))
		}
	}

	return places
}

// holds reports whether the instruction keeps the event.
func (i Instruction) holds(event Event) bool {
	return slices.ContainsFunc(i.Events, func(kept Event) bool {
		return kept.Number == event.Number
	})
}

// placeOf returns the place of the event in the instruction at index.
func (i Instruction) placeOf(event Event, index int) place {
	return i.placeAt(index, event.key())
}

// placeAt returns the place in the instruction at index for the event with the
// key. An instruction for one message has one place.
func (i Instruction) placeAt(index int, key string) place {
	if i.Once {
		key = ""
	}

	return place{index: index, of: key}
}

// key names the EVSE of the event, or its transaction as long as no event named
// the EVSE. An instruction for every EVSE has one place for each key.
func (e Event) key() string {
	if e.EvseId != nil {
		return strconv.Itoa(int(*e.EvseId))
	}

	return e.ofTransaction()
}

// ofTransaction names the transaction of the event. The case of a
// transactionId does not count (Part 2, 2.1.4).
func (e Event) ofTransaction() string {
	// A transactionId has no space, so it is never the number of an EVSE.
	return " " + strings.ToLower(e.TransactionId)
}

// open returns c without the instructions that are over. Those stayed for a
// repeat of their event, and ask for nothing more.
func (c ChargingStation) open() ChargingStation {
	c.triggered = openOf(c.triggered)

	return c
}

// openOf returns the instructions that are not over.
func openOf(triggered []Instruction) []Instruction {
	return settle(triggered).open()
}

// settled says which instructions are over.
type settled struct {
	// triggered holds the instructions with the events that the search was
	// about.
	triggered []Instruction
	// events holds the event that completed the instruction at each index.
	events map[int]Event
	// far holds the other events of the instruction at each index.
	far [][]Event
}

// settle finds the instructions that are over: see [settledOf]. The search
// leaves out the events that have a place of their own in every case: see
// [split]. The events in sent are about to get a place too, so the events that
// can want the same place stay in.
func settle(triggered []Instruction, sent ...Event) settled {
	near, far := split(triggered, sent)
	found := settledOf(near)
	found.far = far

	return found
}

// settledOf finds the instructions that are over: each event has a place, and
// the event of the only place of such an instruction can have no other one.
func settledOf(triggered []Instruction) settled {
	owners, _ := ownersOf(triggered, eventsOf(triggered))
	events := make(map[int]Event, len(triggered))

	for index, kept := range triggered {
		only := place{index: index, of: ""}

		_, taken := owners.events[only]
		if kept.Once && taken && owners.isFixed(only) {
			events[index] = owners.events[only]
		}
	}

	return settled{triggered: triggered, events: events, far: nil}
}

// isFixed reports whether the event of the place can have no other place, also
// when the other events change places. When it can, it has another one
// afterwards.
func (o owners) isFixed(taken place) bool {
	event := o.events[taken]
	delete(o.events, taken)

	moved := slices.ContainsFunc(o.placesOf(event), func(other place) bool {
		if other == taken {
			return false
		}

		holder, busy := o.events[other]
		if busy && !o.assign(holder, map[place]bool{other: true}) {
			return false
		}

		o.events[other] = event

		return true
	})
	if !moved {
		o.events[taken] = event
	}

	return !moved
}

// over returns the instructions that are over, each with the event that
// completed it.
func (s settled) over() []Instruction {
	var over []Instruction

	for index, kept := range s.triggered {
		event, ended := s.events[index]
		if ended {
			kept.Events = []Event{event}
			over = append(over, kept)
		}
	}

	return over
}

// open returns the instructions that are not over, without the events that
// completed the other ones.
func (s settled) open() []Instruction {
	return s.whole(s.near())
}

// whole returns the instructions of [settled.near], or a changed copy of them,
// with the events that the search left out.
func (s settled) whole(open []Instruction) []Instruction {
	whole := slices.Clone(open)
	position := first

	for index := range s.triggered {
		_, ended := s.events[index]
		if ended {
			continue
		}

		whole[position].Events = byNumber(
			open[position].Events, s.far[index],
		)
		position++
	}

	return whole
}

// byNumber returns the events of both lists in the order of their numbers. Each
// list is in that order.
func byNumber(events, others []Event) []Event {
	if len(others) == none {
		return events
	}

	all := make([]Event, first, len(events)+len(others))

	for _, event := range events {
		for len(others) > none && others[first].Number < event.Number {
			all, others = append(all, others[first]), others[one:]
		}

		all = append(all, event)
	}

	return append(all, others...)
}

// near returns the instructions that are not over, without the events that
// completed the other ones, and without those that the search left out: see
// [settled.whole].
func (s settled) near() []Instruction {
	open := make([]Instruction, first, len(s.triggered))

	for index, kept := range s.triggered {
		_, ended := s.events[index]
		if !ended {
			open = append(open, kept)
		}
	}

	return withoutEvents(open, slices.Collect(maps.Values(s.events)))
}

// withoutEvents returns a copy of the instructions that do not keep the events.
func withoutEvents(triggered []Instruction, gone []Event) []Instruction {
	isGone := func(event Event) bool {
		return slices.ContainsFunc(gone, func(other Event) bool {
			return event.Number == other.Number
		})
	}
	kept := slices.Clone(triggered)

	for index := range kept {
		kept[index].Events = slices.DeleteFunc(
			slices.Clone(kept[index].Events), isGone,
		)
	}

	return kept
}

// withoutIndex returns a copy of the instructions without the one at index. The
// events that it keeps count as its own.
func withoutIndex(triggered []Instruction, index int) []Instruction {
	return withoutEvents(
		slices.Delete(slices.Clone(triggered), index, index+one),
		triggered[index].Events,
	)
}
