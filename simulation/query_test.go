// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
)

func TestQueryTruthAsOf(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
	// Truth at day 365 is snapshot 1.
	res, err := eng.Query(FactQuery{Property: PropertyPopulation, View: ViewTruth, AsOf: 365})
	if err != nil {
		t.Fatal(err)
	}
	want := 0.0
	for _, s := range eng.snapshots[1].Settlements {
		want += s.Population
	}
	got := 0.0
	for _, f := range res.Facts {
		if f.Gap != "" {
			t.Fatalf("unexpected gap: %s", f.Gap)
		}
		if f.Evidence != Observed || f.Confidence != 1 {
			t.Fatalf("truth fact %+v is not observed with confidence 1", f)
		}
		if f.AsOf != 365 {
			t.Fatalf("fact as-of %d, want 365", f.AsOf)
		}
		got += f.Value
	}
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("truth total at day 365 = %v, want %v", got, want)
	}

	// A single subject at the current time matches the engine's state.
	id := eng.Settlements()[0].ID
	cur, err := eng.Query(FactQuery{Subject: id, Property: PropertyPopulation, View: ViewTruth})
	if err != nil {
		t.Fatal(err)
	}
	if len(cur.Facts) != 1 || cur.Facts[0].Value != eng.Settlements()[0].Population {
		t.Fatalf("current truth = %+v, settlement = %+v", cur.Facts, eng.Settlements()[0])
	}
}

func TestQueryUnknownSettlementIsAGap(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	res, err := eng.Query(FactQuery{Subject: "settlement-9999", Property: PropertyPopulation, View: ViewTruth})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Facts) != 1 || res.Facts[0].Gap == "" || len(res.Gaps) != 1 {
		t.Fatalf("unknown settlement gave %+v", res)
	}
	if !strings.Contains(res.Facts[0].Gap, "settlement-9999") {
		t.Fatalf("gap %q does not name the settlement", res.Facts[0].Gap)
	}
}

func TestQueryInvalid(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Query(FactQuery{Property: "nope", View: ViewTruth}); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("unknown property: err = %v, want ErrInvalidQuery", err)
	}
	if _, err := eng.Query(FactQuery{Property: PropertyPopulation, View: "rumour"}); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("unknown view: err = %v, want ErrInvalidQuery", err)
	}
}

func TestQueryNonLiterateHasNoRecordAndStaleBelief(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.LiteracyRate = 0
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	id := eng.Settlements()[0].ID
	fb, ok := eng.Belief(id, PropositionPopulation)
	if !ok {
		t.Fatalf("settlement %s has no population belief at founding", id)
	}
	foundingBelief := fb.Numeric
	if err := eng.Advance(context.Background(), 25); err != nil {
		t.Fatal(err)
	}

	// No records at all.
	rec, err := eng.Query(FactQuery{Subject: id, Property: PropertyPopulation, View: ViewRecord})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Facts[0].Gap == "" || !strings.Contains(rec.Facts[0].Gap, "no recorded census") {
		t.Fatalf("non-literate record = %+v, want a gap", rec.Facts[0])
	}
	if len(eng.QueryEvents(EventQuery{RecordedOnly: true})) != 0 {
		t.Fatal("a world with no literate settlements recorded events")
	}

	// Truth moved; belief did not.
	truth, err := eng.Query(FactQuery{Subject: id, Property: PropertyPopulation, View: ViewTruth})
	if err != nil {
		t.Fatal(err)
	}
	belief, err := eng.Query(FactQuery{Subject: id, Property: PropertyPopulation, View: ViewBelief})
	if err != nil {
		t.Fatal(err)
	}
	if belief.Facts[0].Value != foundingBelief || belief.Facts[0].AsOf != 0 {
		t.Fatalf("belief = %+v, want founding belief %v at day 0", belief.Facts[0], foundingBelief)
	}
	if truth.Facts[0].Value == belief.Facts[0].Value {
		t.Logf("truth and belief happen to agree at %v", truth.Facts[0].Value)
	}

	// A famine, if it happened, is not recorded and has a mythic belief.
	famines := eng.QueryEvents(EventQuery{Type: EventFamine})
	if len(famines) == 0 {
		t.Fatal("no famine in the famine-prone test config")
	}
	fam := famines[0]
	if fam.Recorded {
		t.Fatalf("a famine was recorded in a world with no literate settlements: %+v", fam)
	}
	sub := fam.Subjects[0]
	recFamine, err := eng.Query(FactQuery{Subject: sub, Property: PropertyFamineCause, View: ViewRecord})
	if err != nil {
		t.Fatal(err)
	}
	if recFamine.Facts[0].Gap == "" {
		t.Fatalf("record of a non-literate famine = %+v, want a gap", recFamine.Facts[0])
	}
	belFamine, err := eng.Query(FactQuery{Subject: sub, Property: PropertyFamineCause, View: ViewBelief})
	if err != nil {
		t.Fatal(err)
	}
	if belFamine.Facts[0].Label == "" || belFamine.Facts[0].Confidence != 0.4 {
		t.Fatalf("non-literate famine belief = %+v, want a myth at confidence 0.4", belFamine.Facts[0])
	}
	knownMyth := false
	for _, m := range mythCauses {
		if belFamine.Facts[0].Label == m {
			knownMyth = true
		}
	}
	if !knownMyth {
		t.Fatalf("belief %q is not one of the myth causes", belFamine.Facts[0].Label)
	}
}

func TestQueryLiterateKeepsCensusAndEmpiricalBelief(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.LiteracyRate = 1
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 25); err != nil {
		t.Fatal(err)
	}
	id := eng.Settlements()[0].ID
	held, ok := eng.Belief(id, PropositionPopulation)
	if !ok {
		t.Fatalf("settlement %s has no population belief", id)
	}

	rec, err := eng.Query(FactQuery{Subject: id, Property: PropertyPopulation, View: ViewRecord})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Facts[0].Gap != "" || len(rec.Facts[0].Provenance) == 0 {
		t.Fatalf("literate record = %+v, want a recorded census with provenance", rec.Facts[0])
	}
	if rec.Facts[0].AsOf%Time(cfg.CensusYears*DaysPerYear) != 0 {
		t.Fatalf("census as-of %d is not a census year", rec.Facts[0].AsOf)
	}

	belief, err := eng.Query(FactQuery{Subject: id, Property: PropertyPopulation, View: ViewBelief})
	if err != nil {
		t.Fatal(err)
	}
	if belief.Facts[0].Value != held.Numeric || belief.Facts[0].AsOf != held.AsOf {
		t.Fatalf("belief = %+v, store says %v as of %d", belief.Facts[0], held.Numeric, held.AsOf)
	}

	// Find a famine in this literate world and check the record and belief
	// agree that the cause was the poor harvest.
	famines := eng.QueryEvents(EventQuery{Type: EventFamine})
	if len(famines) == 0 {
		t.Fatal("no famine in the famine-prone test config")
	}
	fam := famines[0]
	if !fam.Recorded {
		t.Fatalf("a famine in a literate world was not recorded: %+v", fam)
	}
	sub := fam.Subjects[0]
	recFamine, err := eng.Query(FactQuery{Subject: sub, Property: PropertyFamineCause, View: ViewRecord})
	if err != nil {
		t.Fatal(err)
	}
	if recFamine.Facts[0].Label != "poor_harvest" {
		t.Fatalf("recorded famine cause = %q, want poor_harvest", recFamine.Facts[0].Label)
	}
	belFamine, err := eng.Query(FactQuery{Subject: sub, Property: PropertyFamineCause, View: ViewBelief})
	if err != nil {
		t.Fatal(err)
	}
	if belFamine.Facts[0].Label != "poor_harvest" || belFamine.Facts[0].Confidence != 0.7 {
		t.Fatalf("literate famine belief = %+v, want poor_harvest at 0.7", belFamine.Facts[0])
	}
}

func TestQueryEventsFilters(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 20); err != nil {
		t.Fatal(err)
	}
	all := eng.QueryEvents(EventQuery{})
	if len(all) != len(eng.Events()) {
		t.Fatalf("QueryEvents all = %d, journal = %d", len(all), len(eng.Events()))
	}
	famines := eng.QueryEvents(EventQuery{Type: EventFamine, MinImportance: 0.8})
	if len(famines) == 0 {
		t.Fatal("no famines matched")
	}
	for _, ev := range famines {
		if ev.Type != EventFamine || ev.Importance < 0.8 {
			t.Fatalf("filter let through %+v", ev)
		}
	}
	// Events before day 365 are only the founding events at day 0.
	early := eng.QueryEvents(EventQuery{To: 1})
	for _, ev := range early {
		if ev.Time != 0 || ev.Type != EventSettlementFounded {
			t.Fatalf("early event = %+v, want only foundings at day 0", ev)
		}
	}
}
