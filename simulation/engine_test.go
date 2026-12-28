// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"errors"
	"math"
	"testing"
)

func TestNewFoundsSettlements(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	settlements := eng.Settlements()
	if len(settlements) == 0 {
		t.Fatal("no settlements were founded")
	}
	if len(settlements) > cfg.MaxSettlements {
		t.Fatalf("%d settlements, want at most %d", len(settlements), cfg.MaxSettlements)
	}
	events := eng.Events()
	if len(events) != len(settlements) {
		t.Fatalf("%d events at founding, want %d", len(events), len(settlements))
	}
	for i, s := range settlements {
		if s.ID == "" || s.Name == "" {
			t.Fatalf("settlement %d has no id or name", i)
		}
		if s.Population <= 0 || s.Capacity <= 0 {
			t.Fatalf("settlement %s has population %v capacity %v", s.ID, s.Population, s.Capacity)
		}
		if events[i].Type != EventSettlementFounded || events[i].Time != 0 {
			t.Fatalf("event %d = %+v, want a founding at time 0", i, events[i])
		}
		if events[i].ID != events[i].ID {
			t.Fatal("unreachable")
		}
	}
	if eng.Now() != 0 {
		t.Fatalf("Now = %d, want 0", eng.Now())
	}
	if eng.BranchName() != BranchMain {
		t.Fatalf("branch = %q, want %q", eng.BranchName(), BranchMain)
	}
	if eng.Substrate() == nil || eng.Substrate().Hash == "" {
		t.Fatal("engine has no substrate hash")
	}
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.StepDays = 0
	if _, err := New(w, cfg); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("err = %v, want ErrInvalidConfig", err)
	}
}

func TestAdvanceIsDeterministic(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	a, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Advance(context.Background(), 25); err != nil {
		t.Fatal(err)
	}
	if err := b.Advance(context.Background(), 25); err != nil {
		t.Fatal(err)
	}
	ab, err := a.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	bb, err := b.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ab, bb) {
		t.Fatalf("two runs with the same seed differ (%d vs %d bytes)", len(ab), len(bb))
	}
	if a.Now() != Time(25*DaysPerYear) {
		t.Fatalf("Now = %d, want %d", a.Now(), 25*DaysPerYear)
	}
}

func TestAdvanceInvariants(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 30); err != nil {
		t.Fatal(err)
	}
	for i, s := range eng.Settlements() {
		if s.Population < 0 {
			t.Fatalf("settlement %d has negative population %v", i, s.Population)
		}
		for _, r := range s.Resources {
			if math.IsNaN(r.Stock) || math.IsInf(r.Stock, 0) || r.Stock < 0 {
				t.Fatalf("settlement %d has invalid %s stock %v", i, r.Kind, r.Stock)
			}
		}
		if s.Capacity <= 0 {
			t.Fatalf("settlement %d has non-positive capacity %v", i, s.Capacity)
		}
		if s.Abandoned && s.Population != 0 {
			t.Fatalf("abandoned settlement %d still has population %v", i, s.Population)
		}
		if s.Population > s.Capacity+1e-9 {
			t.Fatalf("settlement %d population %v exceeds capacity %v", i, s.Population, s.Capacity)
		}
	}
	events := eng.Events()
	for i, ev := range events {
		if ev.Seq != uint64(i+1) {
			t.Fatalf("event %d has sequence %d, want %d", i, ev.Seq, i+1)
		}
		if ev.Branch != BranchMain {
			t.Fatalf("event %d is on branch %q", i, ev.Branch)
		}
		if ev.Importance < 0 || ev.Importance > 1 {
			t.Fatalf("event %s importance %v out of range", ev.ID, ev.Importance)
		}
		if len(ev.Subjects) == 0 {
			t.Fatalf("event %s has no subjects", ev.ID)
		}
		for _, id := range ev.Subjects {
			if _, ok := eng.Settlement(id); !ok {
				t.Fatalf("event %s names unknown settlement %q", ev.ID, id)
			}
		}
		if ev.Cause != "" {
			found := false
			for _, other := range events[:i] {
				if other.ID == ev.Cause {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("event %s has cause %q that does not precede it", ev.ID, ev.Cause)
			}
		}
	}
}

func TestAdvanceCanceled(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := eng.Advance(ctx, 5); err != context.Canceled {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if eng.Now() != 0 {
		t.Fatalf("a cancelled Advance advanced to %d", eng.Now())
	}
	if err := eng.Advance(context.Background(), -1); err == nil {
		t.Fatal("a negative step count was accepted")
	}
}

func TestFamineAndCausalChain(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 40); err != nil {
		t.Fatal(err)
	}
	var famine Event
	famineFound := false
	var abandoned Event
	abandonedFound := false
	for _, ev := range eng.Events() {
		if ev.Type == EventFamine && !famineFound {
			famine = ev
			famineFound = true
		}
		if ev.Type == EventSettlementAbandoned && !abandonedFound {
			abandoned = ev
			abandonedFound = true
		}
	}
	if !famineFound {
		t.Fatal("no famine happened in 40 years of the famine-prone test config")
	}
	if !abandonedFound {
		t.Fatal("no settlement was abandoned in 40 years of the famine-prone test config")
	}
	if famine.Cause == "" {
		t.Fatal("the famine has no cause")
	}
	deaths, ok := fieldValue(famine.After, "deaths")
	if !ok || deaths <= 0 {
		t.Fatalf("famine deaths = %v (present %v), want positive", deaths, ok)
	}

	// The abandonment's cause chain is poor harvest -> famine -> abandonment.
	chain, err := eng.Explain(abandoned.ID)
	if err != nil {
		t.Fatal(err)
	}
	if chain.Event.ID != abandoned.ID {
		t.Fatalf("chain explains %s, want %s", chain.Event.ID, abandoned.ID)
	}
	if len(chain.Causes) < 2 {
		t.Fatalf("abandonment has %d causes, want at least poor harvest and famine: %+v", len(chain.Causes), chain.Causes)
	}
	root := chain.Causes[0]
	fam := chain.Causes[len(chain.Causes)-1]
	if root.Type != EventPoorHarvest {
		t.Fatalf("root cause = %s (%s), want poor_harvest", root.ID, root.Type)
	}
	if fam.Type != EventFamine || fam.Cause != root.ID {
		t.Fatalf("famine cause = %s (%s), want famine caused by %s", fam.ID, fam.Type, root.ID)
	}
	if abandoned.Cause != fam.ID {
		t.Fatalf("abandonment cause = %q, want the famine %q", abandoned.Cause, fam.ID)
	}

	// The famine that emptied the settlement has the abandonment as its
	// consequence.
	famChain, err := eng.Explain(fam.ID)
	if err != nil {
		t.Fatal(err)
	}
	foundAbandoned := false
	for _, ev := range famChain.Consequences {
		if ev.ID == abandoned.ID {
			foundAbandoned = true
		}
	}
	if !foundAbandoned {
		t.Fatalf("famine %s does not list abandonment %s as a consequence", fam.ID, abandoned.ID)
	}

	// The first famine's consequences are its transitive descendants: each
	// has a cause in the chain up to it.
	famineChain, err := eng.Explain(famine.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(famineChain.Consequences) == 0 {
		t.Fatal("the first famine has no consequences; expected tellings")
	}
	causes := map[EventID]bool{famine.ID: true}
	for _, ev := range famineChain.Consequences {
		if ev.ID == famine.ID {
			t.Fatal("the famine is in its own consequences")
		}
		linked := causes[ev.Cause]
		for _, c := range ev.Contributors {
			if causes[c] {
				linked = true
			}
		}
		if !linked {
			t.Fatalf("consequence %s has cause %q, not an earlier event in the chain", ev.ID, ev.Cause)
		}
		causes[ev.ID] = true
	}
	if lastCause := famineChain.Causes[len(famineChain.Causes)-1]; lastCause.ID != famine.Cause || lastCause.Type != EventPoorHarvest {
		t.Fatalf("innermost cause = %s (%s), want the poor harvest %s", lastCause.ID, lastCause.Type, famine.Cause)
	}
}

func TestExplainUnknownEvent(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Explain("evt-999999"); !errors.Is(err, ErrEventNotFound) {
		t.Fatalf("err = %v, want ErrEventNotFound", err)
	}
}
