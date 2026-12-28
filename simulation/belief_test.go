// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestFoundingCreatesPopulationBeliefs(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range eng.Settlements() {
		b, ok := eng.Belief(s.ID, PropositionPopulation)
		if !ok {
			t.Fatalf("settlement %s has no population belief", s.ID)
		}
		if b.Holder != s.ID || b.Proposition != PropositionPopulation {
			t.Fatalf("belief = %+v, want holder %s proposition population", b, s.ID)
		}
		if b.Numeric <= 0 {
			t.Fatalf("belief numeric = %v, want positive", b.Numeric)
		}
		if b.Source != BeliefSourceFounding || b.Confidence != 0.9 || b.AsOf != 0 {
			t.Fatalf("founding belief = %+v, want source founding, confidence 0.9, as-of 0", b)
		}
	}
	beliefs := eng.Beliefs()
	if len(beliefs) != len(eng.Settlements()) {
		t.Fatalf("%d beliefs for %d settlements", len(beliefs), len(eng.Settlements()))
	}
	if beliefs[0].ID != "belief-0001" {
		t.Fatalf("first belief ID = %q, want belief-0001", beliefs[0].ID)
	}
}

func TestArtifactRejectsBadBeliefs(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	mutate := func(f func(m map[string]any)) []byte {
		var m map[string]any
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		f(m)
		out, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	cases := []struct {
		name   string
		mutate func(m map[string]any)
	}{
		{"unknown holder", func(m map[string]any) {
			m["beliefs"].([]any)[0].(map[string]any)["holder"] = "settlement-9999"
		}},
		{"confidence above one", func(m map[string]any) {
			m["beliefs"].([]any)[0].(map[string]any)["confidence"] = 1.5
		}},
		{"empty proposition", func(m map[string]any) {
			m["beliefs"].([]any)[0].(map[string]any)["proposition"] = ""
		}},
		{"duplicate id", func(m map[string]any) {
			bs := m["beliefs"].([]any)
			bs[1].(map[string]any)["id"] = bs[0].(map[string]any)["id"]
		}},
		{"snapshot belief bad confidence", func(m map[string]any) {
			snaps := m["snapshots"].([]any)
			bs := snaps[len(snaps)-1].(map[string]any)["beliefs"].([]any)
			bs[0].(map[string]any)["confidence"] = -1
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Read(bytes.NewReader(mutate(tc.mutate))); !errors.Is(err, ErrCorrupt) {
				t.Fatalf("err = %v, want ErrCorrupt", err)
			}
		})
	}
}

func TestCensusUpdatesFirstClassBelief(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.LiteracyRate = 1
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), cfg.CensusYears+1); err != nil {
		t.Fatal(err)
	}
	id := eng.Settlements()[0].ID
	b, ok := eng.Belief(id, PropositionPopulation)
	if !ok {
		t.Fatalf("settlement %s has no population belief", id)
	}
	if b.Source != BeliefSourceCensus || b.Confidence != 0.95 {
		t.Fatalf("belief after census = %+v, want source census and confidence 0.95", b)
	}
	if b.AsOf == 0 || b.AsOf%(Time(cfg.CensusYears)*Year) != 0 {
		t.Fatalf("belief as-of = %d, want a census year", b.AsOf)
	}
	if len(b.Provenance) == 0 {
		t.Fatal("census belief has no provenance event")
	}
	census, err := eng.Explain(b.Provenance[0])
	if err != nil {
		t.Fatal(err)
	}
	if census.Event.Type != EventCensus {
		t.Fatalf("belief provenance is %s, want census", census.Event.Type)
	}
	// The belief is in the snapshots too, so as-of queries see it.
	q := eng.QueryBeliefs(BeliefQuery{Holder: id, Proposition: PropositionPopulation, AsOf: b.AsOf})
	if len(q) != 1 || q[0].Source != BeliefSourceCensus {
		t.Fatalf("QueryBeliefs at census time = %+v", q)
	}
	early := eng.QueryBeliefs(BeliefQuery{Holder: id, Proposition: PropositionPopulation, AsOf: 1})
	if len(early) != 1 || early[0].Source != BeliefSourceFounding {
		t.Fatalf("QueryBeliefs at day 1 = %+v, want founding belief", early)
	}
}

func TestFamineBeliefFirstClass(t *testing.T) {
	w := smallWorld(t)
	// Literate settlement: observation of the poor harvest.
	cfg := testConfig()
	cfg.LiteracyRate = 1
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 30); err != nil {
		t.Fatal(err)
	}
	famines := eng.QueryEvents(EventQuery{Type: EventFamine})
	if len(famines) == 0 {
		t.Fatal("no famine in the famine-prone test config")
	}
	fam := famines[0]
	b, ok := eng.Belief(fam.Subjects[0], PropositionFamineCause)
	if !ok {
		t.Fatal("famine did not create a famine_cause belief")
	}
	if b.Label != "poor_harvest" || b.Confidence != 0.7 || b.Source != BeliefSourceObservation {
		t.Fatalf("literate famine belief = %+v, want poor_harvest 0.7 observation", b)
	}
	if len(b.Provenance) < 2 {
		t.Fatalf("famine belief provenance = %v, want famine and cause events", b.Provenance)
	}

	// Non-literate settlement: mythic attribution.
	cfg.LiteracyRate = 0
	eng2, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng2.Advance(context.Background(), 30); err != nil {
		t.Fatal(err)
	}
	famines2 := eng2.QueryEvents(EventQuery{Type: EventFamine})
	if len(famines2) == 0 {
		t.Fatal("no famine in the non-literate run")
	}
	b2, ok := eng2.Belief(famines2[0].Subjects[0], PropositionFamineCause)
	if !ok {
		t.Fatal("non-literate famine did not create a famine_cause belief")
	}
	if b2.Source != BeliefSourceMyth || b2.Confidence != 0.4 {
		t.Fatalf("non-literate famine belief = %+v, want source myth and confidence 0.4", b2)
	}
	foundMyth := false
	for _, m := range mythCauses {
		if b2.Label == m {
			foundMyth = true
		}
	}
	if !foundMyth {
		t.Fatalf("myth belief label %q is not one of %v", b2.Label, mythCauses)
	}
}

func TestSetBeliefJournalsAndSnapshots(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	group, err := eng.AddEntity(EntityPeople, "Wanderers")
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 2); err != nil {
		t.Fatal(err)
	}
	now := eng.Now()

	eventsBefore := len(eng.Events())
	b, err := eng.SetBelief(group.ID, "sacred_mountain", "dead_god", 0, 0.6)
	if err != nil {
		t.Fatal(err)
	}
	if b.Holder != group.ID || b.Proposition != "sacred_mountain" || b.Label != "dead_god" || b.Confidence != 0.6 {
		t.Fatalf("SetBelief returned %+v", b)
	}
	if b.Source != BeliefSourceGM || b.AsOf != now || b.ID == "" {
		t.Fatalf("SetBelief belief = %+v, want source gm at %d", b, now)
	}
	evs := eng.Events()
	if len(evs) != eventsBefore+1 || evs[len(evs)-1].Type != EventBeliefSet {
		t.Fatalf("SetBelief journaled %+v, want one belief_set event", evs[len(evs)-1])
	}
	ev := evs[len(evs)-1]
	if ev.Recorded || ev.Importance != 0.1 {
		t.Fatalf("belief_set event = %+v, want unrecorded importance 0.1", ev)
	}
	if len(ev.After) == 0 {
		t.Fatal("belief_set event has no after fields")
	}

	// It is in the current store, at now, and not at a past time.
	if got, ok := eng.Belief(group.ID, "sacred_mountain"); !ok || got.Label != "dead_god" {
		t.Fatalf("current belief = %+v (ok %v)", got, ok)
	}
	if got := eng.QueryBeliefs(BeliefQuery{Holder: group.ID, Proposition: "sacred_mountain"}); len(got) != 1 {
		t.Fatalf("QueryBeliefs now = %+v, want one", got)
	}
	if got := eng.QueryBeliefs(BeliefQuery{Holder: group.ID, Proposition: "sacred_mountain", AsOf: 1}); len(got) != 0 {
		t.Fatalf("QueryBeliefs at day 1 = %+v, want none", got)
	}

	// Updating keeps the ID and records before/after.
	updated, err := eng.SetBelief(group.ID, "sacred_mountain", "sleeping_giant", 0, 0.8)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != b.ID {
		t.Fatalf("updating a belief changed its ID from %q to %q", b.ID, updated.ID)
	}
	last := eng.Events()[len(eng.Events())-1]
	if len(last.Before) == 0 || len(last.After) == 0 {
		t.Fatalf("updating a belief did not journal before/after: %+v", last)
	}
	beforeConf, _ := fieldValue(last.Before, "confidence")
	afterConf, _ := fieldValue(last.After, "confidence")
	if beforeConf != 0.6 || afterConf != 0.8 {
		t.Fatalf("belief update confidence %v -> %v, want 0.6 -> 0.8", beforeConf, afterConf)
	}

	// Validation errors.
	if _, err := eng.SetBelief(group.ID, "", "x", 0, 0.5); !errors.Is(err, ErrInvalidBelief) {
		t.Fatalf("empty proposition: err = %v, want ErrInvalidBelief", err)
	}
	if _, err := eng.SetBelief(group.ID, "p", "x", 0, 1.5); !errors.Is(err, ErrInvalidBelief) {
		t.Fatalf("bad confidence: err = %v, want ErrInvalidBelief", err)
	}
	if _, err := eng.SetBelief("entity-9999", "p", "x", 0, 0.5); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown holder: err = %v, want ErrNotFound", err)
	}

	// Round trip and branch keep beliefs.
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.QueryBeliefs(BeliefQuery{Holder: group.ID, Proposition: "sacred_mountain"}); len(got) != 1 || got[0].Label != "sleeping_giant" {
		t.Fatalf("loaded belief = %+v, want sleeping_giant", got)
	}
	branch, err := eng.Branch("what-if")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := branch.SetBelief(group.ID, "sacred_mountain", "forgotten", 0, 0.2); err != nil {
		t.Fatal(err)
	}
	if got, _ := eng.Belief(group.ID, "sacred_mountain"); got.Label != "sleeping_giant" {
		t.Fatalf("a belief set on a branch changed the parent: %+v", got)
	}
}
