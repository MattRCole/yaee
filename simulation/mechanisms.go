// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Phase orders mechanisms within a step: lower phases run first.
type Phase int

const (
	// PhaseSubsistence is where production, consumption, food stocks,
	// famine, and population growth run.
	PhaseSubsistence Phase = 10
	// PhaseSociety is where censuses, records, beliefs, and institutions
	// run.
	PhaseSociety Phase = 20
	// PhaseSettlement is where settlement-level outcomes such as
	// abandonment run.
	PhaseSettlement Phase = 30
)

// String returns the phase's stable name.
func (p Phase) String() string {
	switch p {
	case PhaseSubsistence:
		return "subsistence"
	case PhaseSociety:
		return "society"
	case PhaseSettlement:
		return "settlement"
	default:
		return fmt.Sprintf("phase-%d", int(p))
	}
}

// MechanismInfo describes one registered mechanism.
type MechanismInfo struct {
	// Name is the unique mechanism name.
	Name string `json:"name"`
	// Phase is the phase number it runs in; lower phases run first.
	Phase Phase `json:"phase"`
	// PhaseName is Phase.String().
	PhaseName string `json:"phase_name"`
	// Stream is the RNG stream number the mechanism draws from, or 0 when it
	// draws none.
	Stream uint64 `json:"stream,omitempty"`
	// Description says what the mechanism does.
	Description string `json:"description,omitempty"`
}

// mechanism is one registered system that runs during every step.
//
// A mechanism must be deterministic, must draw randomness only from
// Engine streams keyed by its own stream number and the settlement and step,
// and must journal every state change with an Event.
type mechanism interface {
	info() MechanismInfo
	step(e *Engine, stepIndex uint64, target Time)
}

// mechanismRegistry is the ordered list of mechanisms built into the package.
var mechanismRegistry []mechanism

// registerMechanism adds one mechanism to the registry. It panics on a nil
// mechanism, an empty name, or a duplicate name, because those are
// programming errors, not conditions a world can cause.
func registerMechanism(m mechanism) {
	if m == nil {
		panic("simulation: registerMechanism called with nil")
	}
	info := m.info()
	if info.Name == "" {
		panic("simulation: registerMechanism needs a name")
	}
	for _, existing := range mechanismRegistry {
		if existing.info().Name == info.Name {
			panic("simulation: mechanism already registered: " + info.Name)
		}
	}
	mechanismRegistry = append(mechanismRegistry, m)
}

// orderedMechanisms returns a copy of reg sorted by phase, keeping
// registration order within a phase. It does not change reg.
func orderedMechanisms(reg []mechanism) []mechanism {
	out := append([]mechanism(nil), reg...)
	slices.SortStableFunc(out, func(a, b mechanism) int {
		return cmp.Compare(a.info().Phase, b.info().Phase)
	})
	return out
}

// Mechanisms returns the registered mechanisms in the order they run in a
// step.
func Mechanisms() []MechanismInfo {
	ordered := orderedMechanisms(mechanismRegistry)
	out := make([]MechanismInfo, len(ordered))
	for i, m := range ordered {
		out[i] = m.info()
		out[i].PhaseName = out[i].Phase.String()
	}
	return out
}

// mechanismInfos returns the info of a mechanism slice, in order.
func mechanismInfos(ms []mechanism) []MechanismInfo {
	out := make([]MechanismInfo, len(ms))
	for i, m := range ms {
		out[i] = m.info()
		out[i].PhaseName = out[i].Phase.String()
	}
	return out
}

func init() {
	registerMechanism(subsistenceMechanism{})
	registerMechanism(censusMechanism{})
	registerMechanism(settlementFateMechanism{})
}

// subsistenceMechanism runs the annual subsistence cycle of every active
// settlement: harvest, food, famine, growth, and patch reconciliation.
type subsistenceMechanism struct{}

func (subsistenceMechanism) info() MechanismInfo {
	return MechanismInfo{
		Name:        "subsistence",
		Phase:       PhaseSubsistence,
		Stream:      streamHarvest,
		Description: "Draws each settlement's harvest, updates food and population, journals poor harvests and famines, and keeps patches consistent.",
	}
}

func (subsistenceMechanism) step(e *Engine, stepIndex uint64, target Time) {
	for i := range e.settlements {
		s := &e.settlements[i]
		if s.Abandoned || s.Population <= 0 {
			continue
		}
		e.stepSubsistence(i, s, stepIndex, target)
	}
}

// censusMechanism journals a census for literate settlements whose census is
// due, and updates their population belief.
type censusMechanism struct{}

func (censusMechanism) info() MechanismInfo {
	return MechanismInfo{
		Name:        "census",
		Phase:       PhaseSociety,
		Description: "Records a census for literate settlements every CensusYears and updates their population belief.",
	}
}

func (censusMechanism) step(e *Engine, stepIndex uint64, target Time) {
	for i := range e.settlements {
		s := &e.settlements[i]
		if s.Abandoned || s.Population <= 0 || !s.Literate {
			continue
		}
		lastCensus := Time(0)
		if b, ok := e.Belief(s.ID, PropositionPopulation); ok {
			lastCensus = b.AsOf
		}
		if target-lastCensus < Time(e.cfg.CensusYears)*Year {
			continue
		}
		belief := math.Round(s.Population)
		censusID := e.emit(Event{
			Time:       target,
			Type:       EventCensus,
			Subjects:   []string{s.ID},
			After:      []Field{{Name: "population", Value: belief}},
			Reason:     "periodic census",
			Importance: 0.2,
			Recorded:   s.Literate && 0.2 >= recordImportance,
			Evidence:   Observed,
			Detail:     map[string]string{"settlement": s.ID},
		})
		e.setBelief(s.ID, PropositionPopulation, "", belief, 0.95, BeliefSourceCensus, target, []EventID{censusID})
	}
}

// settlementFateMechanism abandons settlements whose population has fallen
// below one person.
type settlementFateMechanism struct{}

func (settlementFateMechanism) info() MechanismInfo {
	return MechanismInfo{
		Name:        "settlement-fate",
		Phase:       PhaseSettlement,
		Description: "Abandons settlements whose population falls below one person and journals the event.",
	}
}

func (settlementFateMechanism) step(e *Engine, stepIndex uint64, target Time) {
	for i := range e.settlements {
		s := &e.settlements[i]
		if s.Abandoned || s.Population >= abandonPopulation {
			continue
		}
		cause := EventID("")
		if s.LastFamine != "" {
			for j := len(e.events) - 1; j >= 0; j-- {
				ev := e.events[j]
				if ev.Time < target {
					break
				}
				if ev.ID == s.LastFamine && ev.Time == target {
					cause = ev.ID
					break
				}
			}
		}
		e.abandon(s, target, cause)
	}
}
