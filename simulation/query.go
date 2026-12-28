// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import "fmt"

// View selects which kind of knowledge a query reads.
type View string

const (
	// ViewTruth is what happened in the simulation.
	ViewTruth View = "truth"
	// ViewRecord is what was written down.
	ViewRecord View = "record"
	// ViewBelief is what an inhabitant holds to be true, possibly wrong.
	ViewBelief View = "belief"
)

// Properties a FactQuery can ask about.
const (
	// PropertyPopulation is the number of people of a settlement.
	PropertyPopulation = "population"
	// PropertyFamineCause is the cause of the settlement's last famine.
	PropertyFamineCause = "famine_cause"
)

// FactQuery asks for one property of one settlement, or of every settlement
// when Subject is empty, in one view.
//
// AsOf selects the latest state at or before that day. 0 means the engine's
// current time.
type FactQuery struct {
	Subject  string `json:"subject,omitempty"`
	Property string `json:"property"`
	View     View   `json:"view"`
	AsOf     Time   `json:"as_of_days,omitempty"`
}

// Fact is one answer. Exactly one of a value or a gap is meaningful: when Gap
// is non-empty the view has nothing to say and Value is zero.
type Fact struct {
	Subject     string    `json:"subject"`
	Property    string    `json:"property"`
	View        View      `json:"view"`
	Value       float64   `json:"value,omitempty"`
	Label       string    `json:"label,omitempty"`
	Confidence  float64   `json:"confidence"`
	AsOf        Time      `json:"as_of_days"`
	Evidence    Evidence  `json:"evidence"`
	Provenance  []EventID `json:"provenance,omitempty"`
	Explanation string    `json:"explanation,omitempty"`
	Gap         string    `json:"gap,omitempty"`
	Uncertainty float64   `json:"uncertainty,omitempty"`
	Reports     int       `json:"reports,omitempty"`
}

// FactResult is a FactQuery's answer: one fact per subject and the list of
// gaps.
type FactResult struct {
	Query FactQuery `json:"query"`
	Facts []Fact    `json:"facts"`
	Gaps  []string  `json:"gaps"`
}

// Settlement returns a deep copy of a settlement's current state.
func (e *Engine) Settlement(id string) (Settlement, bool) {
	for _, s := range e.settlements {
		if s.ID == id {
			return s.clone(), true
		}
	}
	return Settlement{}, false
}

// Query answers a fact query as a pure projection of the engine's state and
// journal. It changes nothing.
//
// It returns an error wrapping ErrInvalidQuery for an unknown view or
// property; an unknown subject or an unavailable record is reported as a gap
// in the answer instead.
func (e *Engine) Query(q FactQuery) (FactResult, error) {
	if q.View != ViewTruth && q.View != ViewRecord && q.View != ViewBelief {
		return FactResult{}, fmt.Errorf("%w: unknown view %q", ErrInvalidQuery, q.View)
	}
	if q.Property != PropertyPopulation && q.Property != PropertyFamineCause {
		return FactResult{}, fmt.Errorf("%w: unknown property %q", ErrInvalidQuery, q.Property)
	}
	asOf := q.AsOf
	if asOf <= 0 {
		asOf = e.now
	}
	snap, ok := e.snapshotAt(asOf)
	if !ok {
		return FactResult{}, fmt.Errorf("%w: no state at or before day %d", ErrInvalidQuery, asOf)
	}
	res := FactResult{
		Query: q,
		Facts: []Fact{},
		Gaps:  []string{},
	}
	subjects := []string{q.Subject}
	if q.Subject == "" {
		subjects = make([]string, 0, len(snap.Settlements))
		for _, s := range snap.Settlements {
			subjects = append(subjects, s.ID)
		}
	}
	for _, id := range subjects {
		s, found := settlementIn(snap, id)
		if !found {
			f := Fact{
				Subject:  id,
				Property: q.Property,
				View:     q.View,
				AsOf:     snap.Time,
				Evidence: Uncertain,
				Gap:      fmt.Sprintf("unknown settlement: %s", id),
			}
			res.Facts = append(res.Facts, f)
			res.Gaps = append(res.Gaps, f.Gap)
			continue
		}
		f := e.factAt(q.View, q.Property, &s, snap)
		res.Facts = append(res.Facts, f)
		if f.Gap != "" {
			res.Gaps = append(res.Gaps, f.Gap)
		}
	}
	return res, nil
}

// factAt builds one fact from a snapshot settlement.
func (e *Engine) factAt(view View, property string, s *Settlement, snap Snapshot) Fact {
	f := Fact{
		Subject:  s.ID,
		Property: property,
		View:     view,
		AsOf:     snap.Time,
	}
	switch view {
	case ViewTruth:
		switch property {
		case PropertyPopulation:
			f.Value = s.Population
			f.Confidence = 1
			f.Evidence = Observed
			f.Explanation = fmt.Sprintf("simulation state at day %d", snap.Time)
		case PropertyFamineCause:
			ev, ok := e.lastEvent(func(ev Event) bool {
				return ev.Type == EventFamine && hasSubject(ev, s.ID) && ev.Time <= snap.Time
			})
			if !ok {
				f.Label = "none"
				f.Confidence = 1
				f.Evidence = Derived
				f.Explanation = fmt.Sprintf("no famine in truth at or before day %d", snap.Time)
				break
			}
			label, causeID := e.causeLabel(ev)
			f.Label = label
			f.Provenance = append([]EventID{ev.ID}, causeID...)
			f.Evidence = Derived
			f.Confidence = 0.5
			if len(causeID) > 0 {
				f.Confidence = 1
			}
			f.Explanation = fmt.Sprintf("last famine at day %d (%s)", ev.Time, ev.ID)
		}
	case ViewRecord:
		switch property {
		case PropertyPopulation:
			ev, ok := e.lastEvent(func(ev Event) bool {
				return ev.Type == EventCensus && ev.Recorded && hasSubject(ev, s.ID) && ev.Time <= snap.Time
			})
			if !ok {
				f.Gap = fmt.Sprintf("no recorded census for %s at or before day %d", s.ID, snap.Time)
				f.Evidence = Uncertain
				break
			}
			v, _ := fieldValue(ev.After, "population")
			f.Value = v
			f.AsOf = ev.Time
			f.Confidence = 0.95
			f.Evidence = Observed
			f.Provenance = []EventID{ev.ID}
			f.Explanation = fmt.Sprintf("last recorded census at day %d", ev.Time)
		case PropertyFamineCause:
			ev, ok := e.lastEvent(func(ev Event) bool {
				return ev.Type == EventFamine && ev.Recorded && hasSubject(ev, s.ID) && ev.Time <= snap.Time
			})
			if !ok {
				f.Gap = fmt.Sprintf("no recorded famine for %s at or before day %d", s.ID, snap.Time)
				f.Evidence = Uncertain
				break
			}
			label, causeID := e.causeLabel(ev)
			f.Label = label
			f.AsOf = ev.Time
			f.Confidence = 0.3
			if len(causeID) > 0 {
				f.Confidence = 0.7
			}
			f.Evidence = Derived
			f.Provenance = append([]EventID{ev.ID}, causeID...)
			f.Explanation = fmt.Sprintf("last recorded famine at day %d (%s)", ev.Time, ev.ID)
		}
	case ViewBelief:
		switch property {
		case PropertyPopulation:
			b, ok := beliefIn(snap.Beliefs, s.ID, PropositionPopulation)
			if !ok || b.Numeric <= 0 {
				f.Gap = fmt.Sprintf("no population belief for %s at or before day %d", s.ID, snap.Time)
				f.Evidence = Uncertain
				break
			}
			f.Value = b.Numeric
			f.AsOf = b.AsOf
			f.Confidence = b.Confidence
			f.Uncertainty = b.Uncertainty
			f.Reports = len(b.Accounts)
			f.Evidence = Uncertain
			f.Provenance = b.Provenance
			f.Explanation = fmt.Sprintf("the settlement's own last figure, held since day %d", b.AsOf)
		case PropertyFamineCause:
			b, ok := beliefIn(snap.Beliefs, s.ID, PropositionFamineCause)
			if !ok || b.Label == "" {
				f.Gap = fmt.Sprintf("no famine belief for %s at or before day %d", s.ID, snap.Time)
				f.Evidence = Uncertain
				break
			}
			f.Label = b.Label
			f.AsOf = b.AsOf
			f.Confidence = b.Confidence
			f.Uncertainty = b.Uncertainty
			f.Reports = len(b.Accounts)
			f.Evidence = Uncertain
			f.Explanation = "what the settlement believes caused its last famine; it may be wrong"
		}
	}
	return f
}

// causeLabel returns the cause of a famine event as a stable label and the
// cause event ID, if there is one.
func (e *Engine) causeLabel(famine Event) (string, []EventID) {
	if famine.Cause == "" {
		return "unknown", nil
	}
	for _, ev := range e.events {
		if ev.ID == famine.Cause {
			if ev.Type == EventPoorHarvest {
				return "poor_harvest", []EventID{ev.ID}
			}
			return string(ev.Type), []EventID{ev.ID}
		}
	}
	return "unknown", nil
}

// lastEvent returns the last event matching pred, in journal order.
func (e *Engine) lastEvent(pred func(Event) bool) (Event, bool) {
	for i := len(e.events) - 1; i >= 0; i-- {
		if pred(e.events[i]) {
			return e.events[i], true
		}
	}
	return Event{}, false
}

func hasSubject(ev Event, subject string) bool {
	for _, s := range ev.Subjects {
		if s == subject {
			return true
		}
	}
	return false
}

// snapshotAt returns the latest snapshot at or before asOf.
func (e *Engine) snapshotAt(asOf Time) (Snapshot, bool) {
	best := -1
	for i := range e.snapshots {
		if e.snapshots[i].Time <= asOf {
			best = i
		} else {
			break
		}
	}
	if best < 0 {
		return Snapshot{}, false
	}
	return e.snapshots[best], true
}

func settlementIn(snap Snapshot, id string) (Settlement, bool) {
	for _, s := range snap.Settlements {
		if s.ID == id {
			return s, true
		}
	}
	return Settlement{}, false
}

// EventQuery filters the journal.
type EventQuery struct {
	// Subject, if not empty, matches events that have this settlement ID.
	Subject string `json:"subject,omitempty"`
	// Type, if not empty, matches this event type.
	Type EventType `json:"type,omitempty"`
	// MinImportance is the least importance an event must have.
	MinImportance float64 `json:"min_importance,omitempty"`
	// RecordedOnly keeps only events that entered a durable record.
	RecordedOnly bool `json:"recorded_only,omitempty"`
	// From and To bound the event time, inclusive. To 0 means the current
	// time.
	From Time `json:"from_days,omitempty"`
	To   Time `json:"to_days,omitempty"`
}

// QueryEvents returns copies of the events matching q, in journal order.
func (e *Engine) QueryEvents(q EventQuery) []Event {
	to := q.To
	if to <= 0 {
		to = e.now
	}
	out := []Event{}
	for _, ev := range e.events {
		if ev.Time < q.From || ev.Time > to {
			continue
		}
		if q.Subject != "" && !hasSubject(ev, q.Subject) {
			continue
		}
		if q.Type != "" && ev.Type != q.Type {
			continue
		}
		if ev.Importance < q.MinImportance {
			continue
		}
		if q.RecordedOnly && !ev.Recorded {
			continue
		}
		out = append(out, cloneEvent(ev))
	}
	return out
}

// CausalChain is an event with the events that caused it and the events it
// caused.
type CausalChain struct {
	Event        Event   `json:"event"`
	Causes       []Event `json:"causes"`
	Consequences []Event `json:"consequences"`
}

// Explain returns the event with its cause chain, root first, and every event
// that eventually descends from it, in journal order.
//
// It returns an error wrapping ErrEventNotFound when the ID is not in the
// journal.
func (e *Engine) Explain(id EventID) (CausalChain, error) {
	var found *Event
	for i := range e.events {
		if e.events[i].ID == id {
			found = &e.events[i]
			break
		}
	}
	if found == nil {
		return CausalChain{}, fmt.Errorf("%w: %s", ErrEventNotFound, id)
	}
	chain := CausalChain{Event: cloneEvent(*found)}

	// Causes, immediate parent first, then reversed to root first.
	seen := map[EventID]bool{id: true}
	for cursor := found.Cause; cursor != "" && !seen[cursor]; {
		seen[cursor] = true
		var parent *Event
		for i := range e.events {
			if e.events[i].ID == cursor {
				parent = &e.events[i]
				break
			}
		}
		if parent == nil {
			break
		}
		chain.Causes = append(chain.Causes, cloneEvent(*parent))
		cursor = parent.Cause
	}
	for i, j := 0, len(chain.Causes)-1; i < j; i, j = i+1, j-1 {
		chain.Causes[i], chain.Causes[j] = chain.Causes[j], chain.Causes[i]
	}

	// Descendants: events whose Cause or Contributors is in the set, scanned
	// in journal order so causes are known before their effects.
	affected := map[EventID]bool{id: true}
	for _, ev := range e.events {
		descends := affected[ev.Cause]
		if !descends {
			for _, c := range ev.Contributors {
				if affected[c] {
					descends = true
					break
				}
			}
		}
		if descends {
			affected[ev.ID] = true
			chain.Consequences = append(chain.Consequences, cloneEvent(ev))
		}
	}
	if chain.Consequences == nil {
		chain.Consequences = []Event{}
	}
	if chain.Causes == nil {
		chain.Causes = []Event{}
	}
	return chain, nil
}
