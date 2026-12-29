// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"context"
	"reflect"
	"testing"
)

type probeMechanism struct {
	name   string
	phase  Phase
	stream uint64
	calls  *[]string
}

func (p probeMechanism) info() MechanismInfo {
	return MechanismInfo{Name: p.name, Phase: p.phase, Stream: p.stream}
}

func (p probeMechanism) step(e *Engine, stepIndex uint64, target Time) {
	*p.calls = append(*p.calls, p.name)
}

func TestMechanismsList(t *testing.T) {
	got := Mechanisms()
	wantNames := []string{"ecology", "subsistence", "belief-decay", "information", "census", "migration", "conflict", "settlement-fate"}
	if len(got) != len(wantNames) {
		t.Fatalf("got %d mechanisms, want %d", len(got), len(wantNames))
	}
	for i, m := range got {
		if m.Name != wantNames[i] {
			t.Fatalf("mechanism %d is %q, want %q", i, m.Name, wantNames[i])
		}
		if m.PhaseName != m.Phase.String() {
			t.Fatalf("mechanism %q has phase name %q, want %q", m.Name, m.PhaseName, m.Phase.String())
		}
		if i > 0 && m.Phase < got[i-1].Phase {
			t.Fatalf("mechanisms are not in phase order: %+v", got)
		}
		if m.Description == "" {
			t.Fatalf("mechanism %q has no description", m.Name)
		}
	}
	if got[0].Phase != PhaseEcology || got[0].Stream != 0 {
		t.Fatalf("ecology phase/stream = %d/%d, want %d/0", got[0].Phase, got[0].Stream, PhaseEcology)
	}
	if got[1].Stream != streamHarvest {
		t.Fatalf("subsistence stream = %d, want %d", got[1].Stream, streamHarvest)
	}
	if got[2].Name != "belief-decay" || got[2].Phase != PhaseBelief || int(got[2].Phase) != 12 || got[2].PhaseName != "belief" || got[2].Stream != 0 {
		t.Fatalf("belief-decay mechanism = %+v, want phase 12 named belief and stream 0", got[2])
	}
	if PhaseBelief.String() != "belief" {
		t.Fatalf("PhaseBelief.String() = %q, want belief", PhaseBelief.String())
	}
	mig := got[5]
	if mig.Name != "migration" || mig.Phase != PhaseMigration || int(mig.Phase) != 25 || mig.PhaseName != "migration" || mig.Stream != 0 {
		t.Fatalf("migration mechanism = %+v, want phase 25 named migration and stream 0", mig)
	}
	if PhaseMigration.String() != "migration" {
		t.Fatalf("PhaseMigration.String() = %q, want migration", PhaseMigration.String())
	}
	conflict := got[6]
	if conflict.Name != "conflict" || conflict.Phase != PhaseConflict || int(conflict.Phase) != 27 || conflict.PhaseName != "conflict" || conflict.Stream != streamConflict {
		t.Fatalf("conflict mechanism = %+v, want phase 27 named conflict and stream %d", conflict, streamConflict)
	}
	if PhaseConflict.String() != "conflict" {
		t.Fatalf("PhaseConflict.String() = %q, want conflict", PhaseConflict.String())
	}
}

func TestOrderedMechanisms(t *testing.T) {
	var calls []string
	reg := []mechanism{
		probeMechanism{name: "society", phase: PhaseSociety, calls: &calls},
		probeMechanism{name: "subsistence-a", phase: PhaseSubsistence, calls: &calls},
		probeMechanism{name: "subsistence-b", phase: PhaseSubsistence, calls: &calls},
		probeMechanism{name: "settlement", phase: PhaseSettlement, calls: &calls},
	}
	ordered := orderedMechanisms(reg)
	var names []string
	for _, m := range ordered {
		names = append(names, m.info().Name)
	}
	want := []string{"subsistence-a", "subsistence-b", "society", "settlement"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("ordered = %v, want %v", names, want)
	}
	if reg[0].info().Name != "society" {
		t.Fatal("orderedMechanisms changed the input slice")
	}
}

func TestStepRunsMechanismsInPhaseOrder(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	eventsBefore := len(eng.Events())
	var calls []string
	eng.mechanisms = []mechanism{
		probeMechanism{name: "late", phase: PhaseSettlement, calls: &calls},
		probeMechanism{name: "early", phase: PhaseSubsistence, calls: &calls},
		probeMechanism{name: "mid", phase: PhaseSociety, calls: &calls},
	}
	eng.mechanisms = orderedMechanisms(eng.mechanisms)
	if err := eng.Advance(context.Background(), 2); err != nil {
		t.Fatal(err)
	}
	want := []string{"early", "mid", "late", "early", "mid", "late"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("mechanism calls = %v, want %v", calls, want)
	}
	if eng.Now() != Time(2*testConfig().StepDays) {
		t.Fatalf("Now = %d, want %d", eng.Now(), 2*testConfig().StepDays)
	}
	if len(eng.Events()) != eventsBefore {
		t.Fatalf("probe mechanisms emitted %d events", len(eng.Events())-eventsBefore)
	}
}

func TestNoopMechanismDoesNotChangeOutput(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	plain, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	withProbe, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	var calls []string
	ms := append([]mechanism(nil), withProbe.mechanisms...)
	ms = append(ms, probeMechanism{name: "noop", phase: 15, calls: &calls})
	withProbe.mechanisms = orderedMechanisms(ms)

	if err := plain.Advance(context.Background(), 15); err != nil {
		t.Fatal(err)
	}
	if err := withProbe.Advance(context.Background(), 15); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 15 {
		t.Fatalf("no-op mechanism ran %d times, want 15", len(calls))
	}
	if !reflect.DeepEqual(plain.Events(), withProbe.Events()) {
		t.Fatal("adding a no-op mechanism changed the journal")
	}
	if !reflect.DeepEqual(plain.Settlements(), withProbe.Settlements()) {
		t.Fatal("adding a no-op mechanism changed the settlements")
	}
	if !reflect.DeepEqual(plain.snapshots, withProbe.snapshots) {
		t.Fatal("adding a no-op mechanism changed the snapshots")
	}
}
