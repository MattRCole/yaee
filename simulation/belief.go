// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee/simulation/internal/cerrs"
)

// ErrInvalidBelief means a belief has an empty proposition or a bad numeric field.
const ErrInvalidBelief = cerrs.Error("simulation: invalid belief")

// Propositions used by the built-in mechanisms. A proposition is an open string:
// any entity may hold a belief about anything.
const (
	// PropositionPopulation is an entity's belief about the population of its holder.
	PropositionPopulation = "population"
	// PropositionFamineCause is a settlement's belief about what caused its last famine.
	PropositionFamineCause = "famine_cause"
	// PropositionFamineNearby is a settlement's belief, from a telling, that a
	// famine happened elsewhere. Its label is "famine".
	PropositionFamineNearby = "famine_nearby"
)

// Belief sources used by the built-in mechanisms and commands.
const (
	// BeliefSourceFounding is the first population figure at founding.
	BeliefSourceFounding = "founding"
	// BeliefSourceCensus is a periodic census.
	BeliefSourceCensus = "census"
	// BeliefSourceObservation is what the holder directly experienced, such as a famine.
	BeliefSourceObservation = "observation"
	// BeliefSourceMyth is a mythic explanation.
	BeliefSourceMyth = "myth"
	// BeliefSourceGM is a belief set by a GM command.
	BeliefSourceGM = "gm"
	// BeliefSourceTelling is a belief that arrived from another settlement as
	// a telling.
	BeliefSourceTelling = "telling"
)

// Belief is one proposition held by one entity. Beliefs are authoritative state:
// they are kept separately from truth, snapshotted with the state at each time,
// and never promoted to truth. A belief can be stale, false, or mythic.
//
// One holder has at most one belief per proposition. Updating it keeps its ID.
type Belief struct {
	// ID is unique in the branch, "belief-%04d".
	ID string `json:"id"`
	// Holder is the entity ID that holds the belief.
	Holder string `json:"holder"`
	// Proposition is what the belief is about, such as "population" or "famine_cause".
	Proposition string `json:"proposition"`
	// Numeric is the numeric content of the belief, such as a population estimate.
	// 0 when the belief is categorical.
	Numeric float64 `json:"numeric,omitempty"`
	// Label is the categorical content of the belief, such as "poor_harvest" or "divine_wrath".
	Label string `json:"label,omitempty"`
	// Confidence is from 0 to 1: how sure the holder is.
	Confidence float64 `json:"confidence"`
	// Source says where the belief came from: "founding", "census", "observation",
	// "myth", "gm", or a future telling source.
	Source string `json:"source"`
	// AsOf is when the belief was last updated, in simulation days.
	AsOf Time `json:"as_of_days"`
	// Provenance are the events the belief derives from, if any.
	Provenance []EventID `json:"provenance,omitempty"`
}

func (b Belief) clone() Belief {
	c := b
	if b.Provenance != nil {
		c.Provenance = append([]EventID(nil), b.Provenance...)
	}
	return c
}

// Beliefs returns a deep copy of every current belief, in creation order.
func (e *Engine) Beliefs() []Belief {
	out := make([]Belief, len(e.beliefs))
	for i, b := range e.beliefs {
		out[i] = b.clone()
	}
	return out
}

// Belief returns the current belief of holder about proposition, if any.
func (e *Engine) Belief(holder, proposition string) (Belief, bool) {
	for _, b := range e.beliefs {
		if b.Holder == holder && b.Proposition == proposition {
			return b.clone(), true
		}
	}
	return Belief{}, false
}

// BeliefQuery filters beliefs.
type BeliefQuery struct {
	// Holder, if not empty, matches the entity holding the belief.
	Holder string `json:"holder,omitempty"`
	// Proposition, if not empty, matches what the belief is about.
	Proposition string `json:"proposition,omitempty"`
	// AsOf selects the beliefs as they were at the latest snapshot at or before
	// this time. 0 means the engine's current time.
	AsOf Time `json:"as_of_days,omitempty"`
}

// QueryBeliefs returns the beliefs matching q as they were at q.AsOf (or now
// when AsOf is 0), in creation order. It is a pure read over the snapshot.
func (e *Engine) QueryBeliefs(q BeliefQuery) []Belief {
	asOf := q.AsOf
	if asOf <= 0 {
		asOf = e.now
	}
	snap, ok := e.snapshotAt(asOf)
	if !ok {
		return []Belief{}
	}
	out := []Belief{}
	for _, b := range snap.Beliefs {
		if q.Holder != "" && b.Holder != q.Holder {
			continue
		}
		if q.Proposition != "" && b.Proposition != q.Proposition {
			continue
		}
		out = append(out, b.clone())
	}
	return out
}

// SetBelief sets or updates an entity's belief about a proposition, journals it,
// and returns the belief.
//
// It returns an error wrapping ErrInvalidBelief for an empty proposition, a
// non-finite numeric value, or a confidence outside [0, 1], and one wrapping
// ErrNotFound when the holder is not an entity.
func (e *Engine) SetBelief(holder, proposition, label string, numeric, confidence float64) (Belief, error) {
	if proposition == "" {
		return Belief{}, fmt.Errorf("%w: proposition must not be empty", ErrInvalidBelief)
	}
	if math.IsNaN(numeric) || math.IsInf(numeric, 0) {
		return Belief{}, fmt.Errorf("%w: numeric must be finite: %v", ErrInvalidBelief, numeric)
	}
	if math.IsNaN(confidence) || math.IsInf(confidence, 0) || confidence < 0 || confidence > 1 {
		return Belief{}, fmt.Errorf("%w: confidence must be between 0 and 1: %v", ErrInvalidBelief, confidence)
	}
	if _, ok := e.Entity(holder); !ok {
		return Belief{}, fmt.Errorf("%w: holder entity %q", ErrNotFound, holder)
	}
	old, had := e.Belief(holder, proposition)
	updated := e.setBelief(holder, proposition, label, numeric, confidence, BeliefSourceGM, e.now, nil)

	ev := Event{
		Time:       e.now,
		Type:       EventBeliefSet,
		Subjects:   []string{holder},
		After:      []Field{{Name: "numeric", Value: numeric}, {Name: "confidence", Value: confidence}},
		Reason:     "GM set a belief",
		Importance: 0.1,
		Recorded:   false,
		Evidence:   Observed,
		Detail: map[string]string{
			"holder":      holder,
			"proposition": proposition,
			"label":       label,
		},
	}
	if had {
		ev.Before = []Field{{Name: "numeric", Value: old.Numeric}, {Name: "confidence", Value: old.Confidence}}
	}
	e.emit(ev)
	e.refreshCurrentSnapshot()
	return updated, nil
}

// setBelief is the internal, non-journaling store update used by mechanisms and
// commands. The caller is responsible for journaling an event.
func (e *Engine) setBelief(holder, proposition, label string, numeric, confidence float64, source string, asOf Time, provenance []EventID) Belief {
	for i := range e.beliefs {
		b := &e.beliefs[i]
		if b.Holder == holder && b.Proposition == proposition {
			b.Label = label
			b.Numeric = numeric
			b.Confidence = confidence
			b.Source = source
			b.AsOf = asOf
			b.Provenance = append([]EventID(nil), provenance...)
			return b.clone()
		}
	}
	e.nextBelief++
	b := Belief{
		ID:          fmt.Sprintf("belief-%04d", e.nextBelief),
		Holder:      holder,
		Proposition: proposition,
		Numeric:     numeric,
		Label:       label,
		Confidence:  confidence,
		Source:      source,
		AsOf:        asOf,
		Provenance:  append([]EventID(nil), provenance...),
	}
	e.beliefs = append(e.beliefs, b)
	return b.clone()
}

// beliefIn finds a belief in a snapshot's belief list.
func beliefIn(beliefs []Belief, holder, proposition string) (Belief, bool) {
	for _, b := range beliefs {
		if b.Holder == holder && b.Proposition == proposition {
			return b, true
		}
	}
	return Belief{}, false
}
