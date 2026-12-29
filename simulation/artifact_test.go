// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"errors"
	"math"
	"strings"
	"testing"
)

func TestArtifactRoundTripAndContinue(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 12); err != nil {
		t.Fatal(err)
	}
	id := eng.Settlements()[0].ID
	if _, err := eng.Materialize(id); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Override(Override{Kind: OverridePopulation, Settlement: id, Population: 5000}); err != nil {
		t.Fatal(err)
	}
	branch, err := eng.Branch("what-if")
	if err != nil {
		t.Fatal(err)
	}
	if err := branch.Advance(context.Background(), 3); err != nil {
		t.Fatal(err)
	}

	before, err := branch.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Read(bytes.NewReader(before))
	if err != nil {
		t.Fatal(err)
	}
	after, err := loaded.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("artifact did not round-trip byte for byte")
	}
	if loaded.BranchName() != "what-if" || loaded.Now() != branch.Now() {
		t.Fatalf("loaded branch %q at %d, want %q at %d", loaded.BranchName(), loaded.Now(), branch.BranchName(), branch.Now())
	}
	if loaded.PatchCount() != 1 {
		t.Fatalf("loaded %d patches, want 1", loaded.PatchCount())
	}
	gotPatch, ok := loaded.Patch(id)
	if !ok || gotPatch.Population() != int(math.Round(branch.Settlements()[0].Population)) {
		t.Fatalf("loaded patch does not match the settlement population")
	}

	// Continuing the loaded engine and the live one gives the same bytes.
	if err := loaded.Advance(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
	if err := branch.Advance(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
	lb, _ := loaded.Marshal()
	bb, _ := branch.Marshal()
	if !bytes.Equal(lb, bb) {
		t.Fatal("continuing from an artifact diverged from the live engine")
	}
}

func TestArtifactErrors(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(strings.NewReader(strings.Replace(string(data), `"magic":"SIMU"`, `"magic":"XXXX"`, 1))); !errors.Is(err, ErrNotArtifact) {
		t.Fatalf("bad magic: err = %v, want ErrNotArtifact", err)
	}
	if _, err := Read(strings.NewReader(strings.Replace(string(data), `"format_version":13`, `"format_version":99`, 1))); !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("bad version: err = %v, want ErrUnsupportedVersion", err)
	}
	if _, err := Read(strings.NewReader(strings.Replace(string(data), `"name":"census"`, `"name":"census_renamed"`, 1))); !errors.Is(err, ErrMechanismMismatch) {
		t.Fatalf("mechanism mismatch: err = %v, want ErrMechanismMismatch", err)
	}
	if _, err := Read(bytes.NewReader(data[:len(data)/2])); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("truncated: err = %v, want ErrCorrupt", err)
	}
	if _, err := Read(strings.NewReader("{}")); !errors.Is(err, ErrNotArtifact) {
		t.Fatalf("empty object: err = %v, want ErrNotArtifact", err)
	}
}

func TestOverrideJournalsAndIsQueryable(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	id := eng.Settlements()[0].ID
	before := eng.Settlements()[0].Population
	ev, err := eng.Override(Override{Kind: OverridePopulation, Settlement: id, Population: 12345})
	if err != nil {
		t.Fatal(err)
	}
	if ev.Type != EventOverrideApplied || !ev.Recorded {
		t.Fatalf("override event = %+v", ev)
	}
	b, _ := fieldValue(ev.Before, "population")
	a, _ := fieldValue(ev.After, "population")
	if b != before || a != 12345 {
		t.Fatalf("override before/after = %v/%v, want %v/12345", b, a, before)
	}
	if ev.Detail["footprint"] != "state_only" {
		t.Fatalf("override footprint = %q, want state_only", ev.Detail["footprint"])
	}
	res, err := eng.Query(FactQuery{Subject: id, Property: PropertyPopulation, View: ViewTruth})
	if err != nil {
		t.Fatal(err)
	}
	if res.Facts[0].Value != 12345 {
		t.Fatalf("population after override = %v, want 12345", res.Facts[0].Value)
	}

	if _, err := eng.Override(Override{Kind: OverridePopulation, Settlement: "settlement-9999", Population: 1}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown settlement: err = %v, want ErrNotFound", err)
	}
	if _, err := eng.Override(Override{Kind: "magic", Settlement: id, Population: 1}); !errors.Is(err, ErrInvalidOverride) {
		t.Fatalf("unknown kind: err = %v, want ErrInvalidOverride", err)
	}
	if _, err := eng.Override(Override{Kind: OverridePopulation, Settlement: id, Population: -1}); !errors.Is(err, ErrInvalidOverride) {
		t.Fatalf("negative population: err = %v, want ErrInvalidOverride", err)
	}
}

func TestBranchIsolation(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
	parentBytes, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	id := eng.Settlements()[0].ID
	parentPop := eng.Settlements()[0].Population

	branch, err := eng.Branch("what-if")
	if err != nil {
		t.Fatal(err)
	}
	// The parent is untouched by branching.
	afterBranch, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(parentBytes, afterBranch) {
		t.Fatal("Branch changed the parent engine")
	}
	if branch.BranchName() != "what-if" || branch.Now() != eng.Now() {
		t.Fatalf("branch = %q at %d, want what-if at %d", branch.BranchName(), branch.Now(), eng.Now())
	}
	branchEvents := branch.Events()
	parentEvents := eng.Events()
	if len(branchEvents) != len(parentEvents)+1 || branchEvents[len(branchEvents)-1].Type != EventBranchCreated {
		t.Fatalf("branch journal has %d events (parent %d); want parent plus branch_created", len(branchEvents), len(parentEvents))
	}
	for i := range parentEvents {
		if branchEvents[i].ID != parentEvents[i].ID || branchEvents[i].Seq != parentEvents[i].Seq {
			t.Fatalf("branch prefix differs at %d", i)
		}
	}

	if _, err := branch.Override(Override{Kind: OverridePopulation, Settlement: id, Population: 777}); err != nil {
		t.Fatal(err)
	}
	if eng.Settlements()[0].Population != parentPop {
		t.Fatal("an override on the branch changed the parent")
	}
	if err := branch.Advance(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
	if branch.Settlements()[0].Population == eng.Settlements()[0].Population {
		// Not impossible in principle, but with a 777-person difference it
		// would mean the branch override had no effect.
		t.Fatalf("branch and parent populations are equal after different histories: %v", branch.Settlements()[0].Population)
	}

	if _, err := eng.Branch(""); err == nil {
		t.Fatal("empty branch name accepted")
	}
	if _, err := eng.Branch(eng.BranchName()); err == nil {
		t.Fatal("branch named after its parent accepted")
	}
}

func TestMaterializeConservationAndRevision(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.SurpriseBudget = 0.05
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
	var target Settlement
	for _, s := range eng.Settlements() {
		if s.Population >= 5 && !s.Abandoned {
			target = s
			break
		}
	}
	if target.ID == "" {
		t.Fatal("no settlement with at least 5 people to materialize")
	}
	eventsBefore := len(eng.Events())
	patch, err := eng.Materialize(target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if patch.SettlementID != target.ID || patch.CreatedAt != eng.Now() {
		t.Fatalf("patch header = %+v", patch)
	}
	if patch.Population() != int(math.Round(target.Population)) {
		t.Fatalf("patch population = %d, want %d", patch.Population(), int(math.Round(target.Population)))
	}
	if len(patch.Households) == 0 {
		t.Fatal("patch has no households")
	}
	for _, h := range patch.Households {
		if h.Members <= 0 || h.Workers != workersFor(h.Members) || h.Workers > h.Members {
			t.Fatalf("household %+v is inconsistent", h)
		}
	}
	events := eng.Events()
	if len(events) <= eventsBefore || events[eventsBefore].Type != EventPatchMaterialized {
		t.Fatalf("materialization did not journal a patch_materialized event")
	}

	// If the fine worker share is below the coarse assumption, capacity was
	// revised down by no more than the surprise budget.
	s, _ := eng.Settlement(target.ID)
	workerShare := float64(patch.Workers()) / float64(patch.Population())
	if workerShare < assumedWorkerShare {
		if s.Capacity < target.Capacity*(1-cfg.SurpriseBudget)-1e-9 {
			t.Fatalf("capacity %v is below the %v floor from %v", s.Capacity, target.Capacity*(1-cfg.SurpriseBudget), target.Capacity)
		}
		foundRevision := false
		for _, ev := range eng.Events()[eventsBefore:] {
			if ev.Type == EventEstimateRevised {
				foundRevision = true
				if ev.Cause != events[eventsBefore].ID {
					t.Fatalf("revision cause = %q, want %q", ev.Cause, events[eventsBefore].ID)
				}
			}
		}
		if !foundRevision {
			t.Fatal("low worker share did not journal an estimate_revised event")
		}
	} else if s.Capacity != target.Capacity {
		t.Fatalf("capacity changed from %v to %v without a low worker share", target.Capacity, s.Capacity)
	}

	// Materialize is idempotent and journals nothing the second time.
	eventsAfter := len(eng.Events())
	again, err := eng.Materialize(target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Population() != patch.Population() || len(eng.Events()) != eventsAfter {
		t.Fatal("second Materialize changed the patch or journaled an event")
	}

	// The patch follows the aggregate through later steps.
	abandoned := false
	for i := 0; i < 10; i++ {
		if err := eng.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
		s, _ := eng.Settlement(target.ID)
		if s.Abandoned {
			abandoned = true
			break
		}
		p, ok := eng.Patch(target.ID)
		if !ok {
			t.Fatalf("patch vanished at step %d", i)
		}
		if p.Population() != int(math.Round(s.Population)) {
			t.Fatalf("step %d: patch population %d, settlement %v (round %d)", i, p.Population(), s.Population, int(math.Round(s.Population)))
		}
	}

	// An override reconciles the patch too.
	if !abandoned {
		if _, err := eng.Override(Override{Kind: OverridePopulation, Settlement: target.ID, Population: 1000}); err != nil {
			t.Fatal(err)
		}
		p, ok := eng.Patch(target.ID)
		if !ok || p.Population() != 1000 {
			t.Fatalf("patch after override = %+v, want 1000 members", p)
		}
	}

	if _, err := eng.Materialize("settlement-9999"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown settlement: err = %v, want ErrNotFound", err)
	}
}

func TestMaterializeRespectsZeroSurpriseBudget(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.SurpriseBudget = 0
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
	var target Settlement
	for _, s := range eng.Settlements() {
		if s.Population >= 5 && !s.Abandoned {
			target = s
			break
		}
	}
	if target.ID == "" {
		t.Skip("no settlement to materialize")
	}
	if _, err := eng.Materialize(target.ID); err != nil {
		t.Fatal(err)
	}
	s, _ := eng.Settlement(target.ID)
	if s.Capacity != target.Capacity {
		t.Fatalf("capacity changed from %v to %v with SurpriseBudget 0", target.Capacity, s.Capacity)
	}
	if len(eng.QueryEvents(EventQuery{Type: EventEstimateRevised})) != 0 {
		t.Fatal("estimate_revised was journaled with SurpriseBudget 0")
	}
}
