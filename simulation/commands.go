// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"fmt"
	"math"
)

// OverridePopulation is the override kind that sets a settlement's
// population.
const OverridePopulation = "population"

// Override is a GM command that changes state directly. The footprint of
// every override in slice 1 is state-only: it is journaled with before and
// after values, and applying it after some consequence has been observed
// should be done on a Branch instead.
type Override struct {
	// Kind is the override kind; today only "population".
	Kind string `json:"kind"`
	// Settlement is the settlement affected.
	Settlement string `json:"settlement"`
	// Population is the new population, for kind "population".
	Population float64 `json:"population"`
}

// Patch returns a copy of the materialized patch for a settlement, and
// whether one exists.
func (e *Engine) Patch(settlementID string) (*Patch, bool) {
	p, ok := e.patches[settlementID]
	if !ok {
		return nil, false
	}
	return p.clone(), true
}

// PatchCount returns the number of materialized patches.
func (e *Engine) PatchCount() int { return len(e.patches) }

// Materialize builds fine detail for one settlement and journals it. The
// patch splits the settlement's rounded population into households, checks
// that their worker share meets the coarse level's assumption, and revises
// the settlement's carrying capacity downward by at most Config.SurpriseBudget
// when it does not.
//
// Calling Materialize again returns the existing patch without a new event.
// It returns an error wrapping ErrNotFound for an unknown settlement, and an
// error when the settlement is abandoned or has no people.
func (e *Engine) Materialize(settlementID string) (*Patch, error) {
	idx := e.settlementIndex(settlementID)
	if idx < 0 {
		return nil, fmt.Errorf("%w: settlement %q", ErrNotFound, settlementID)
	}
	s := &e.settlements[idx]
	if existing, ok := e.patches[s.ID]; ok {
		return existing.clone(), nil
	}
	total := int(math.Round(s.Population))
	if s.Abandoned || total <= 0 {
		return nil, fmt.Errorf("simulation: settlement %q has no population to materialize", settlementID)
	}

	rng := newStream(e.cfg.Seed, streamPatch, uint64(idx), uint64(e.now))
	patch := &Patch{SettlementID: s.ID, CreatedAt: e.now}
	remaining := total
	for id := 1; remaining > 0; id++ {
		size := 2 + rng.IntN(5) // 2 to 6
		if size > remaining {
			size = remaining
		}
		patch.Households = append(patch.Households, Household{
			ID:      id,
			Members: size,
			Workers: workersFor(size),
		})
		remaining -= size
	}
	e.patches[s.ID] = patch

	patchEvent := e.emit(Event{
		Time:       e.now,
		Type:       EventPatchMaterialized,
		Subjects:   []string{s.ID},
		After:      []Field{{Name: "population", Value: float64(total)}, {Name: "households", Value: float64(len(patch.Households))}},
		Reason:     "GM requested fine detail",
		Importance: 0.2,
		Recorded:   true,
		Evidence:   Derived,
		Detail:     map[string]string{"settlement": s.ID},
	})

	workers := patch.Workers()
	workerShare := float64(workers) / float64(total)
	if workerShare < assumedWorkerShare {
		proposed := s.Capacity * (workerShare / assumedWorkerShare)
		floor := s.Capacity * (1 - e.cfg.SurpriseBudget)
		if proposed < floor {
			proposed = floor
		}
		if proposed < s.Capacity {
			before := s.Capacity
			s.Capacity = proposed
			e.emit(Event{
				Time:       e.now,
				Type:       EventEstimateRevised,
				Subjects:   []string{s.ID},
				Before:     []Field{{Name: "capacity", Value: before}},
				After:      []Field{{Name: "capacity", Value: s.Capacity}},
				Cause:      patchEvent,
				Reason:     "materialized household composition has fewer workers than the coarse estimate assumed",
				Importance: 0.4,
				Recorded:   true,
				Evidence:   Derived,
				Detail: map[string]string{
					"settlement":   s.ID,
					"worker_share": fmt.Sprintf("%.6f", workerShare),
					"assumed":      fmt.Sprintf("%.6f", assumedWorkerShare),
				},
			})
		}
	}
	e.refreshCurrentSnapshot()
	return patch.clone(), nil
}

// Override applies a GM override and journals it. It returns the event it
// wrote.
//
// It returns an error wrapping ErrInvalidOverride for an unknown kind, a
// negative or non-finite population, or an unknown or abandoned settlement.
func (e *Engine) Override(o Override) (Event, error) {
	if o.Kind != OverridePopulation {
		return Event{}, fmt.Errorf("%w: unknown kind %q", ErrInvalidOverride, o.Kind)
	}
	if math.IsNaN(o.Population) || math.IsInf(o.Population, 0) || o.Population < 0 {
		return Event{}, fmt.Errorf("%w: population must be finite and not negative: %v", ErrInvalidOverride, o.Population)
	}
	idx := e.settlementIndex(o.Settlement)
	if idx < 0 {
		return Event{}, fmt.Errorf("%w: settlement %q", ErrNotFound, o.Settlement)
	}
	s := &e.settlements[idx]
	if s.Abandoned {
		return Event{}, fmt.Errorf("%w: settlement %q is abandoned", ErrInvalidOverride, o.Settlement)
	}
	before := s.Population
	s.Population = o.Population
	if p, ok := e.patches[s.ID]; ok {
		reconcilePatch(p, s.Population)
	}
	e.emit(Event{
		Time:       e.now,
		Type:       EventOverrideApplied,
		Subjects:   []string{s.ID},
		Before:     []Field{{Name: "population", Value: before}},
		After:      []Field{{Name: "population", Value: s.Population}},
		Reason:     "GM override",
		Importance: 0.95,
		Recorded:   true,
		Evidence:   Observed,
		Detail:     map[string]string{"kind": o.Kind, "footprint": "state_only", "settlement": s.ID},
	})
	e.refreshCurrentSnapshot()
	return cloneEvent(e.events[len(e.events)-1]), nil
}

// Branch creates an independent copy of the engine on a new branch. The
// parent is unchanged. The new branch's journal is the parent's journal plus
// one branch_created event.
//
// It returns an error for an empty name or the parent's own name.
func (e *Engine) Branch(name string) (*Engine, error) {
	if name == "" {
		return nil, fmt.Errorf("simulation: branch name must not be empty")
	}
	if name == e.branch {
		return nil, fmt.Errorf("simulation: branch name must differ from the current branch %q", name)
	}
	b := &Engine{
		cfg:            e.cfg,
		sub:            e.sub,
		mechanisms:     append([]mechanism(nil), e.mechanisms...),
		branch:         name,
		now:            e.now,
		seq:            e.seq,
		nextSettlement: e.nextSettlement,
		nextEntity:     e.nextEntity,
		nextRelation:   e.nextRelation,
		nextBelief:     e.nextBelief,
		events:         append([]Event(nil), e.events...),
		settlements:    make([]Settlement, len(e.settlements)),
		snapshots:      make([]Snapshot, len(e.snapshots)),
		patches:        make(map[string]*Patch, len(e.patches)),
		entities:       make([]Entity, len(e.entities)),
		relations:      make([]Relation, len(e.relations)),
		beliefs:        make([]Belief, len(e.beliefs)),
		travel:         append([]TravelEdge(nil), e.travel...),
		tellings:       make([]Telling, len(e.tellings)),
		nextTelling:    e.nextTelling,
		records:        make([]Record, len(e.records)),
		nextRecord:     e.nextRecord,
		changes:        make([]Change, len(e.changes)),
	}
	for i, s := range e.settlements {
		b.settlements[i] = s.clone()
	}
	for i, snap := range e.snapshots {
		b.snapshots[i] = snap.clone()
	}
	for id, p := range e.patches {
		b.patches[id] = p.clone()
	}
	for i, en := range e.entities {
		b.entities[i] = en.clone()
	}
	for i, r := range e.relations {
		b.relations[i] = r.clone()
	}
	for i, bel := range e.beliefs {
		b.beliefs[i] = bel.clone()
	}
	for i, tl := range e.tellings {
		b.tellings[i] = tl.clone()
	}
	for i, rec := range e.records {
		b.records[i] = rec
	}
	for i, c := range e.changes {
		b.changes[i] = c.clone()
	}
	b.emit(Event{
		Time:       b.now,
		Type:       EventBranchCreated,
		Reason:     "GM forked history from branch " + e.branch,
		Importance: 0.1,
		Recorded:   false,
		Evidence:   Observed,
		Detail:     map[string]string{"parent": e.branch, "branch": name},
	})
	b.refreshCurrentSnapshot()
	return b, nil
}
