// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"fmt"
	"slices"
)

// FieldChange is one numeric field changed by a mechanism step.
type FieldChange struct {
	// Name is the field name: population, capacity, food, water, fuel, game,
	// forest, need_satisfaction, or belief.<proposition>.confidence.
	Name string `json:"name"`
	// Before is the value before the mechanism ran.
	Before float64 `json:"before"`
	// After is the value after the mechanism ran.
	After float64 `json:"after"`
}

// Change is one attributable change to shared simulation state during a step.
// It is the audit receipt for continuous state updates that are not one
// journal Event per settlement per step: which mechanism ran, on which
// subject, which fields changed and from what to what, and which events it
// emitted for that subject along the way. See docs/audit-contract.md.
type Change struct {
	// Time is the end of the step in which the change happened, in days.
	Time Time `json:"time_days"`
	// Mechanism is the registered name of the mechanism that made the change.
	Mechanism string `json:"mechanism"`
	// Subject is the entity ID whose state changed.
	Subject string `json:"subject"`
	// Changes are the fields that changed, in fixed order: population,
	// capacity, food, water, fuel, game, forest, need_satisfaction. It may be
	// empty when only Scarcity changed.
	Changes []FieldChange `json:"changes"`
	// BeforeScarcity is the subject's Scarcity list before the mechanism ran,
	// omitted when the list did not change.
	BeforeScarcity []ResourceKind `json:"before_scarcity,omitempty"`
	// AfterScarcity is the subject's Scarcity list after the mechanism ran,
	// omitted when the list did not change.
	AfterScarcity []ResourceKind `json:"after_scarcity,omitempty"`
	// Events are the journal events emitted by this mechanism for this
	// subject in this step, in journal order, omitted when none.
	Events []EventID `json:"events,omitempty"`
	// Reason says why the mechanism changed the state.
	Reason string `json:"reason,omitempty"`
}

func (c Change) clone() Change {
	out := c
	if c.Changes != nil {
		out.Changes = append([]FieldChange(nil), c.Changes...)
	}
	if c.BeforeScarcity != nil {
		out.BeforeScarcity = append([]ResourceKind(nil), c.BeforeScarcity...)
	}
	if c.AfterScarcity != nil {
		out.AfterScarcity = append([]ResourceKind(nil), c.AfterScarcity...)
	}
	if c.Events != nil {
		out.Events = append([]EventID(nil), c.Events...)
	}
	return out
}

// ChangeQuery filters Change records.
type ChangeQuery struct {
	// Subject, if not empty, matches the entity whose state changed.
	Subject string `json:"subject,omitempty"`
	// Mechanism, if not empty, matches the mechanism name.
	Mechanism string `json:"mechanism,omitempty"`
	// Field, if not empty, matches changes whose Changes include this field
	// name.
	Field string `json:"field,omitempty"`
	// From and To bound the change time, inclusive. To 0 means the engine's
	// current time.
	From Time `json:"from_days,omitempty"`
	To   Time `json:"to_days,omitempty"`
}

// Changes returns a deep copy of every audit change, in recording order.
func (e *Engine) Changes() []Change {
	out := make([]Change, len(e.changes))
	for i, c := range e.changes {
		out[i] = c.clone()
	}
	return out
}

// QueryChanges returns copies of the audit changes matching q, in recording
// order. It is a pure read.
func (e *Engine) QueryChanges(q ChangeQuery) []Change {
	to := q.To
	if to <= 0 {
		to = e.now
	}
	out := []Change{}
	for _, c := range e.changes {
		if c.Time < q.From || c.Time > to {
			continue
		}
		if q.Subject != "" && c.Subject != q.Subject {
			continue
		}
		if q.Mechanism != "" && c.Mechanism != q.Mechanism {
			continue
		}
		if q.Field != "" && !hasFieldChange(c.Changes, q.Field) {
			continue
		}
		out = append(out, c.clone())
	}
	return out
}

func hasFieldChange(changes []FieldChange, name string) bool {
	for _, fc := range changes {
		if fc.Name == name {
			return true
		}
	}
	return false
}

// settlementAuditState is the subset of a settlement's state compared before
// and after a mechanism runs.
type settlementAuditState struct {
	id               string
	population       float64
	capacity         float64
	food             float64
	water            float64
	fuel             float64
	game             float64
	forest           float64
	needSatisfaction float64
	scarcity         []ResourceKind
}

func captureSettlementAuditState(s Settlement) settlementAuditState {
	return settlementAuditState{
		id:               s.ID,
		population:       s.Population,
		capacity:         s.Capacity,
		food:             resourceStock(s.Resources, ResourceFood),
		water:            resourceStock(s.Resources, ResourceWater),
		fuel:             resourceStock(s.Resources, ResourceFuel),
		game:             s.Game,
		forest:           s.Forest,
		needSatisfaction: s.NeedSatisfaction,
		scarcity:         append([]ResourceKind(nil), s.Scarcity...),
	}
}

func (e *Engine) captureAuditState() []settlementAuditState {
	out := make([]settlementAuditState, len(e.settlements))
	for i, s := range e.settlements {
		out[i] = captureSettlementAuditState(s)
	}
	return out
}

// recordMechanismChanges compares the settlements before a mechanism ran with
// their state after it and records one Change per settlement whose tracked
// state changed. newEvents are the events the mechanism emitted in this step;
// those naming the settlement are attached to its Change.
func (e *Engine) recordMechanismChanges(mechanism string, before []settlementAuditState, newEvents []Event, target Time) {
	for i, prev := range before {
		if i >= len(e.settlements) {
			break
		}
		s := &e.settlements[i]
		if s.ID != prev.id {
			continue
		}
		fields := []FieldChange{}
		add := func(name string, b, a float64) {
			if b != a {
				fields = append(fields, FieldChange{Name: name, Before: b, After: a})
			}
		}
		add("population", prev.population, s.Population)
		add("capacity", prev.capacity, s.Capacity)
		add("food", prev.food, resourceStock(s.Resources, ResourceFood))
		add("water", prev.water, resourceStock(s.Resources, ResourceWater))
		add("fuel", prev.fuel, resourceStock(s.Resources, ResourceFuel))
		add("game", prev.game, s.Game)
		add("forest", prev.forest, s.Forest)
		add("need_satisfaction", prev.needSatisfaction, s.NeedSatisfaction)

		scarcityChanged := !slices.Equal(prev.scarcity, s.Scarcity)
		if len(fields) == 0 && !scarcityChanged {
			continue
		}
		var events []EventID
		for _, ev := range newEvents {
			if hasSubject(ev, s.ID) {
				events = append(events, ev.ID)
			}
		}
		c := Change{
			Time:      target,
			Mechanism: mechanism,
			Subject:   s.ID,
			Changes:   fields,
			Events:    events,
			Reason:    mechanismReason(mechanism),
		}
		if scarcityChanged {
			c.BeforeScarcity = append([]ResourceKind(nil), prev.scarcity...)
			c.AfterScarcity = append([]ResourceKind(nil), s.Scarcity...)
		}
		e.changes = append(e.changes, c)
	}
}

func mechanismReason(name string) string {
	switch name {
	case "ecology":
		return "ecology regeneration and harvest"
	case "subsistence":
		return "subsistence production, consumption, deaths, and growth"
	case "information":
		return "telling delivery and relay"
	case "census":
		return "periodic census"
	case "migration":
		return "migration and satellite founding"
	case "conflict":
		return "scarcity-driven raid"
	case "settlement-fate":
		return "settlement abandonment"
	case "belief-decay":
		return "belief confidence decayed without new evidence"
	default:
		return "state changed by mechanism " + name
	}
}

// attachContributors appends to ev.Contributors the same-step events for
// subject whose type is in types, in journal order. It never repeats ev.Cause.
// Call it before emitting ev.
func (e *Engine) attachContributors(ev *Event, subject string, types ...EventType) {
	if subject == "" || len(types) == 0 {
		return
	}
	var found []EventID
	for i := len(e.events) - 1; i >= 0; i-- {
		prior := e.events[i]
		if prior.Time != ev.Time {
			break
		}
		if !hasSubject(prior, subject) {
			continue
		}
		if !eventTypeIn(prior.Type, types) {
			continue
		}
		if prior.ID == ev.Cause {
			continue
		}
		found = append(found, prior.ID)
	}
	for i, j := 0, len(found)-1; i < j; i, j = i+1, j-1 {
		found[i], found[j] = found[j], found[i]
	}
	ev.Contributors = append(ev.Contributors, found...)
}

func eventTypeIn(typ EventType, types []EventType) bool {
	for _, t := range types {
		if typ == t {
			return true
		}
	}
	return false
}

// minBeliefConfidence is the confidence floor below which a telling-derived
// belief is forgotten by the belief-decay mechanism.
const minBeliefConfidence = 0.1

// decayBeliefs applies Config.BeliefDecayPerStep to every belief whose source
// is a telling. It multiplies each account's confidence by 1-decay, recomputes
// the aggregate, records a Change, and forgets the belief (journaling
// belief_forgotten) when its confidence falls below minBeliefConfidence.
// Local beliefs (founding, census, observation, myth, GM) are not decayed.
func (e *Engine) decayBeliefs(target Time) {
	decay := e.cfg.BeliefDecayPerStep
	if decay <= 0 {
		return
	}
	factor := 1 - decay
	kept := e.beliefs[:0]
	for i := range e.beliefs {
		b := e.beliefs[i]
		if b.Source != BeliefSourceTelling || b.Confidence <= 0 {
			kept = append(kept, b)
			continue
		}
		before := b.Confidence
		nb := b.clone()
		for j := range nb.Accounts {
			nb.Accounts[j].Confidence = clamp01(nb.Accounts[j].Confidence * factor)
		}
		numeric, uncertainty, label, confidence := aggregateBelief(nb.Accounts)
		nb.Numeric, nb.Uncertainty, nb.Label, nb.Confidence = numeric, uncertainty, label, confidence
		if nb.Confidence < minBeliefConfidence {
			evID := e.emit(Event{
				Time:       target,
				Type:       EventBeliefForgotten,
				Subjects:   []string{nb.Holder},
				Before:     []Field{{Name: "confidence", Value: before}},
				After:      []Field{{Name: "confidence", Value: 0}},
				Reason:     "belief confidence fell below the belief floor without new evidence",
				Importance: 0.1,
				Recorded:   false,
				Evidence:   Derived,
				Detail: map[string]string{
					"holder":            nb.Holder,
					"proposition":       nb.Proposition,
					"confidence_before": fmt.Sprintf("%.6f", before),
					"confidence_after":  "0.000000",
					"accounts":          fmt.Sprintf("%d", len(nb.Accounts)),
				},
			})
			e.changes = append(e.changes, Change{
				Time:      target,
				Mechanism: "belief-decay",
				Subject:   nb.Holder,
				Changes:   []FieldChange{{Name: "belief." + nb.Proposition + ".confidence", Before: before, After: 0}},
				Events:    []EventID{evID},
				Reason:    "belief confidence fell below the belief floor without new evidence",
			})
			continue
		}
		e.changes = append(e.changes, Change{
			Time:      target,
			Mechanism: "belief-decay",
			Subject:   nb.Holder,
			Changes:   []FieldChange{{Name: "belief." + nb.Proposition + ".confidence", Before: before, After: nb.Confidence}},
			Reason:    "belief confidence decayed without new evidence",
		})
		kept = append(kept, nb)
	}
	e.beliefs = kept
}
