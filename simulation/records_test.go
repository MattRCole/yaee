// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"testing"
)

// expectedAggregate is an independent implementation of the documented
// belief-aggregation formulas, used to check aggregateBelief.
func expectedAggregate(accounts []BeliefAccount) (numeric, uncertainty float64, label string, confidence float64) {
	if len(accounts) == 0 {
		return 0, 0, "", 0
	}
	totalW := 0.0
	for _, a := range accounts {
		totalW += a.Confidence
	}
	if totalW <= 0 {
		return 0, 0, accounts[0].Label, 0
	}
	sum := 0.0
	for _, a := range accounts {
		sum += a.Confidence * a.Numeric
	}
	numeric = sum / totalW
	varSq := 0.0
	for _, a := range accounts {
		d := a.Numeric - numeric
		varSq += a.Confidence * d * d
	}
	uncertainty = math.Sqrt(varSq / totalW)

	order := []string{}
	weights := map[string]float64{}
	for _, a := range accounts {
		if _, ok := weights[a.Label]; !ok {
			order = append(order, a.Label)
		}
		weights[a.Label] += a.Confidence
	}
	label = order[0]
	best := weights[label]
	for _, l := range order[1:] {
		if weights[l] > best {
			best = weights[l]
			label = l
		}
	}
	allEmpty := true
	for _, a := range accounts {
		if a.Label != "" {
			allEmpty = false
			break
		}
	}
	agreement := 1.0
	if !allEmpty {
		agreement = best / totalW
	} else {
		label = ""
	}
	confidence = (totalW / float64(len(accounts))) * agreement
	return numeric, uncertainty, label, confidence
}

func TestAggregateBeliefAccounts(t *testing.T) {
	// Five reports: one correct, two close, two far off (the user's example).
	accounts := []BeliefAccount{
		{Label: "famine", Numeric: 100, Confidence: 1.0},
		{Label: "famine", Numeric: 90, Confidence: 0.8},
		{Label: "famine", Numeric: 110, Confidence: 0.8},
		{Label: "famine", Numeric: 500, Confidence: 0.5},
		{Label: "famine", Numeric: 1000, Confidence: 0.5},
	}
	gotN, gotU, gotL, gotC := aggregateBelief(accounts)
	wantN, wantU, wantL, wantC := expectedAggregate(accounts)
	if math.Abs(gotN-wantN) > 1e-12 || math.Abs(gotU-wantU) > 1e-12 || gotL != wantL || math.Abs(gotC-wantC) > 1e-12 {
		t.Fatalf("aggregate = (%v, %v, %q, %v), want (%v, %v, %q, %v)",
			gotN, gotU, gotL, gotC, wantN, wantU, wantL, wantC)
	}
	if gotU <= 0 {
		t.Fatalf("disagreeing reports gave zero uncertainty: %v", gotU)
	}
	if gotN < 100 || gotN > 1000 {
		t.Fatalf("weighted mean %v is outside the report range", gotN)
	}

	// The winning label is by confidence weight; ties go to first appearance;
	// confidence includes label agreement.
	mixed := []BeliefAccount{
		{Label: "poor_harvest", Numeric: 10, Confidence: 0.6},
		{Label: "divine_wrath", Numeric: 20, Confidence: 0.6},
		{Label: "poor_harvest", Numeric: 30, Confidence: 0.4},
	}
	_, _, lab, conf := aggregateBelief(mixed)
	if lab != "poor_harvest" {
		t.Fatalf("tied label = %q, want first appearance poor_harvest", lab)
	}
	wantConf := (1.6 / 3.0) * (1.0 / 1.6)
	if math.Abs(conf-wantConf) > 1e-12 {
		t.Fatalf("mixed confidence = %v, want %v", conf, wantConf)
	}

	// All-empty labels agree.
	_, _, lab, conf = aggregateBelief([]BeliefAccount{
		{Numeric: 1, Confidence: 0.5},
		{Numeric: 3, Confidence: 0.5},
	})
	if lab != "" || conf != 0.5 {
		t.Fatalf("numeric-only aggregate = label %q confidence %v, want empty/0.5", lab, conf)
	}

	// Zero total weight is guarded.
	n, u, l, c := aggregateBelief([]BeliefAccount{{Label: "x", Numeric: 5, Confidence: 0}})
	if n != 0 || u != 0 || l != "x" || c != 0 {
		t.Fatalf("zero-weight aggregate = (%v, %v, %q, %v), want (0, 0, x, 0)", n, u, l, c)
	}
}

func TestBeliefAccumulatesTellingAccounts(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.TravelSpeedKmPerDay = 1e6 // one-day edges
	cfg.TravelNeighbors = 3
	cfg.TellingMaxHops = 2
	cfg.TellingDrift = 0.5
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}

	var agg Belief
	found := false
	for step := 0; step < 60 && !found; step++ {
		for _, b := range eng.Beliefs() {
			if b.Proposition == PropositionFamineNearby && len(b.Accounts) >= 2 {
				agg = b
				found = true
				break
			}
		}
		if !found {
			if err := eng.Advance(context.Background(), 1); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !found {
		t.Fatal("no famine_nearby belief accumulated two accounts in 60 years")
	}
	if agg.Source != BeliefSourceTelling {
		t.Fatalf("aggregated belief source = %q, want telling", agg.Source)
	}
	for i, a := range agg.Accounts {
		if a.Telling == "" || a.Origin == "" || a.Event == "" {
			t.Fatalf("account %d is missing telling/origin/event: %+v", i, a)
		}
		if a.Confidence < 0 || a.Confidence > 1 {
			t.Fatalf("account %d confidence = %v", i, a.Confidence)
		}
		if a.Received <= 0 {
			t.Fatalf("account %d received at %d, want > 0", i, a.Received)
		}
	}
	wantN, wantU, wantL, wantC := expectedAggregate(agg.Accounts)
	if math.Abs(agg.Numeric-wantN) > 1e-12 || math.Abs(agg.Uncertainty-wantU) > 1e-12 ||
		agg.Label != wantL || math.Abs(agg.Confidence-wantC) > 1e-12 {
		t.Fatalf("belief aggregate = (%v, %v, %q, %v), want (%v, %v, %q, %v)",
			agg.Numeric, agg.Uncertainty, agg.Label, agg.Confidence, wantN, wantU, wantL, wantC)
	}
	if len(agg.Provenance) < len(agg.Accounts) {
		t.Fatalf("belief has %d provenance events for %d accounts", len(agg.Provenance), len(agg.Accounts))
	}
	// QueryBeliefs at the delivery time sees the same aggregate.
	qs := eng.QueryBeliefs(BeliefQuery{Holder: agg.Holder, Proposition: agg.Proposition, AsOf: agg.AsOf})
	if len(qs) != 1 || len(qs[0].Accounts) != len(agg.Accounts) || math.Abs(qs[0].Uncertainty-agg.Uncertainty) > 1e-12 {
		t.Fatalf("QueryBeliefs = %+v, want the current aggregate", qs)
	}
}

func TestFactBeliefReportsAndUncertainty(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.TravelSpeedKmPerDay = 1e6
	cfg.TravelNeighbors = 3
	cfg.TellingMaxHops = 0
	cfg.LiteracyRate = 1
	cfg.CensusYears = 5
	cfg.HarvestStdDev = 0
	cfg.HarvestMean = 1
	cfg.YieldPerCapita = 1.05
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
	from := eng.Settlements()[0].ID
	tellings, err := eng.Tell(from, PropositionPopulation, "refugees", 1_000_000, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if len(tellings) == 0 {
		t.Fatal("Tell created no tellings")
	}
	target := tellings[0].To
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	held, ok := eng.Belief(target, PropositionPopulation)
	if !ok || len(held.Accounts) < 2 {
		t.Fatalf("target belief after arrival = %+v (ok %v), want at least two accounts", held, ok)
	}
	res, err := eng.Query(FactQuery{Subject: target, Property: PropertyPopulation, View: ViewBelief})
	if err != nil {
		t.Fatal(err)
	}
	f := res.Facts[0]
	if f.Reports != len(held.Accounts) {
		t.Fatalf("fact reports = %d, want %d", f.Reports, len(held.Accounts))
	}
	if math.Abs(f.Uncertainty-held.Uncertainty) > 1e-12 {
		t.Fatalf("fact uncertainty = %v, want %v", f.Uncertainty, held.Uncertainty)
	}
	if f.Uncertainty <= 0 {
		t.Fatalf("a census plus a wild telling gave uncertainty %v, want > 0", f.Uncertainty)
	}
}

func TestTellingNumericDriftOnRelay(t *testing.T) {
	run := func(drift float64) []Telling {
		w := smallWorld(t)
		cfg := testConfig()
		cfg.TravelSpeedKmPerDay = 1e6
		cfg.TravelNeighbors = 3
		cfg.TellingMaxHops = 2
		cfg.TellingDrift = drift
		eng, err := New(w, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := eng.Advance(context.Background(), 30); err != nil {
			t.Fatal(err)
		}
		return eng.Tellings()
	}

	noDrift := run(0)
	withDrift := run(1)

	checkParents := func(name string, tellings []Telling, wantDifferent bool) {
		hop2 := 0
		different := false
		for _, tl := range tellings {
			if tl.Hops < 1 || tl.Hops > 2 {
				t.Fatalf("%s: telling %s has %d hops, want 1 or 2", name, tl.ID, tl.Hops)
			}
			if tl.Hops != 2 {
				continue
			}
			hop2++
			var parent *Telling
			for i := range tellings {
				p := &tellings[i]
				if p.Hops == 1 && p.Origin == tl.Origin && p.To == tl.From {
					parent = p
					break
				}
			}
			if parent == nil {
				t.Fatalf("%s: hop-2 telling %s has no hop-1 parent", name, tl.ID)
			}
			if math.Abs(tl.Confidence-parent.Confidence*0.85) > 1e-12 {
				t.Fatalf("%s: hop-2 confidence %v, want parent %v * 0.85", name, tl.Confidence, parent.Confidence)
			}
			if tl.Numeric != parent.Numeric {
				different = true
			}
		}
		if hop2 == 0 {
			t.Fatalf("%s: no hop-2 telling was relayed", name)
		}
		if wantDifferent != different {
			t.Fatalf("%s: numeric differs from parent = %v, want %v", name, different, wantDifferent)
		}
	}
	checkParents("drift=0", noDrift, false)
	checkParents("drift=1", withDrift, true)

	// telling_sent detail records the numeric value and proposition.
	ws := smallWorld(t)
	eng, err := New(ws, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 30); err != nil {
		t.Fatal(err)
	}
	sent := eng.QueryEvents(EventQuery{Type: EventTellingSent})
	if len(sent) == 0 {
		t.Fatal("no telling_sent events")
	}
	if _, ok := sent[0].Detail["numeric"]; !ok {
		t.Fatalf("telling_sent detail has no numeric: %+v", sent[0].Detail)
	}
	if sent[0].Detail["proposition"] != PropositionFamineNearby {
		t.Fatalf("telling_sent proposition = %q, want %q", sent[0].Detail["proposition"], PropositionFamineNearby)
	}
}

func TestTellGM(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.TravelSpeedKmPerDay = 1e6
	cfg.TravelNeighbors = 3
	cfg.TellingMaxHops = 2
	cfg.TellingDrift = 0
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	from := eng.Settlements()[0].ID
	ts, err := eng.Tell(from, "sacred_mountain", "dead_god", 7.5, 0.9)
	if err != nil {
		t.Fatal(err)
	}
	if len(ts) == 0 {
		t.Fatal("Tell created no tellings on a connected settlement")
	}
	for _, tl := range ts {
		if tl.From != from || tl.Proposition != "sacred_mountain" || tl.Label != "dead_god" ||
			tl.Numeric != 7.5 || tl.Confidence != 0.9 || tl.Hops != 1 || tl.Origin != "" {
			t.Fatalf("GM telling = %+v", tl)
		}
		if tl.Arrives <= tl.Sent {
			t.Fatalf("GM telling arrives at %d, not after sent %d", tl.Arrives, tl.Sent)
		}
	}

	if err := eng.Advance(context.Background(), 2); err != nil {
		t.Fatal(err)
	}
	receiver := ts[0].To
	b, ok := eng.Belief(receiver, "sacred_mountain")
	if !ok {
		t.Fatalf("receiver %s has no sacred_mountain belief", receiver)
	}
	if b.Label != "dead_god" || b.Source != BeliefSourceTelling {
		t.Fatalf("receiver belief = %+v, want label dead_god source telling", b)
	}
	if len(b.Accounts) == 0 || b.Accounts[0].Telling == "" {
		t.Fatalf("receiver belief has no account naming the telling: %+v", b)
	}
	// Relays keep the custom proposition.
	relayed := false
	for _, tl := range eng.Tellings() {
		if tl.Hops == 2 {
			if tl.Proposition != "sacred_mountain" {
				t.Fatalf("relayed telling has proposition %q, want sacred_mountain", tl.Proposition)
			}
			relayed = true
		}
	}
	if !relayed {
		t.Fatal("the GM telling was not relayed to a second hop")
	}

	// Validation.
	if _, err := eng.Tell("settlement-9999", "p", "l", 0, 0.5); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown settlement: err = %v, want ErrNotFound", err)
	}
	if _, err := eng.Tell(from, "", "l", 0, 0.5); !errors.Is(err, ErrInvalidTelling) {
		t.Fatalf("empty proposition: err = %v, want ErrInvalidTelling", err)
	}
	if _, err := eng.Tell(from, "p", "l", 0, 1.5); !errors.Is(err, ErrInvalidTelling) {
		t.Fatalf("bad confidence: err = %v, want ErrInvalidTelling", err)
	}
	if _, err := eng.Tell(from, "p", "l", math.NaN(), 0.5); !errors.Is(err, ErrInvalidTelling) {
		t.Fatalf("NaN numeric: err = %v, want ErrInvalidTelling", err)
	}

	// No neighbours: an empty slice, no error.
	cfg.TravelNeighbors = 0
	isolated, err := New(smallWorld(t), cfg)
	if err != nil {
		t.Fatal(err)
	}
	none, err := isolated.Tell(isolated.Settlements()[0].ID, "p", "l", 0, 0.5)
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("Tell with no neighbours = %v, err %v; want empty non-nil slice", none, err)
	}
}

func TestTellInTransitArtifactRoundTrip(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.TravelSpeedKmPerDay = 5 // slow, so the GM telling stays in transit
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 2); err != nil {
		t.Fatal(err)
	}
	ts, err := eng.Tell(eng.Settlements()[0].ID, "sacred_mountain", "dead_god", 42, 0.8)
	if err != nil {
		t.Fatal(err)
	}
	if len(ts) == 0 || ts[0].Delivered {
		t.Fatal("expected an undelivered GM telling")
	}
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Tellings()) != len(eng.Tellings()) {
		t.Fatalf("loaded %d tellings, want %d", len(loaded.Tellings()), len(eng.Tellings()))
	}
	for i := 0; i < 30; i++ {
		if err := eng.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
		if err := loaded.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
	}
	a, _ := eng.Marshal()
	b, _ := loaded.Marshal()
	if !bytes.Equal(a, b) {
		t.Fatal("continuing from an artifact with an in-transit GM telling diverged")
	}
}

func TestRecordsAutomaticAndGM(t *testing.T) {
	// Literacy 0: no automatic records.
	cfg := testConfig()
	cfg.LiteracyRate = 0
	eng, err := New(smallWorld(t), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(eng.Records()) != 0 {
		t.Fatalf("a world with no literate settlements has %d records", len(eng.Records()))
	}

	// Literacy 1: every recorded event has an automatic chronicle record and
	// vice versa.
	cfg.LiteracyRate = 1
	eng, err = New(smallWorld(t), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 15); err != nil {
		t.Fatal(err)
	}
	eventsByID := map[EventID]Event{}
	recordedEvents := 0
	for _, ev := range eng.Events() {
		eventsByID[ev.ID] = ev
		if ev.Recorded {
			recordedEvents++
		}
	}
	records := eng.Records()
	if len(records) != recordedEvents {
		t.Fatalf("%d records for %d recorded events", len(records), recordedEvents)
	}
	for i, rec := range records {
		if rec.ID == "" || rec.Medium != "chronicle" {
			t.Fatalf("record %d = %+v, want a non-empty id and medium chronicle", i, rec)
		}
		ev, ok := eventsByID[rec.EventID]
		if !ok {
			t.Fatalf("record %s references unknown event %s", rec.ID, rec.EventID)
		}
		if !ev.Recorded || rec.EventType != ev.Type || rec.AsOf != ev.Time {
			t.Fatalf("record %+v does not match event %+v", rec, ev)
		}
		wantAuthor := ev.Author
		if wantAuthor == "" && len(ev.Subjects) > 0 {
			wantAuthor = ev.Subjects[0]
		}
		if rec.Author != wantAuthor {
			t.Fatalf("record %s author = %q, want %q", rec.ID, rec.Author, wantAuthor)
		}
	}

	// A GM record with a forged claim is journaled but changes no truth.
	var famine Event
	foundFamine := false
	for _, ev := range eng.Events() {
		if ev.Type == EventFamine {
			famine = ev
			foundFamine = true
			break
		}
	}
	if !foundFamine {
		t.Fatal("no famine in the famine-prone test config")
	}
	author := eng.Settlements()[0].ID
	beforeTruth, err := eng.Query(FactQuery{Subject: famine.Subjects[0], Property: PropertyFamineCause, View: ViewTruth})
	if err != nil {
		t.Fatal(err)
	}
	forged, err := eng.AddRecord(Record{
		EventID: famine.ID,
		Author:  author,
		Medium:  "forged_chronicle",
		Claim:   "the river dried up",
		Numeric: 123,
		Label:   "drought",
	})
	if err != nil {
		t.Fatal(err)
	}
	if forged.ID == "" || forged.EventType != EventFamine || forged.AsOf != eng.Now() {
		t.Fatalf("GM record = %+v", forged)
	}
	if forged.Claim != "the river dried up" || forged.Numeric != 123 || forged.Label != "drought" {
		t.Fatalf("GM record lost its claim: %+v", forged)
	}
	lastEvent := eng.Events()[len(eng.Events())-1]
	if lastEvent.Type != EventRecordAdded || lastEvent.Recorded || lastEvent.Importance != 0.2 {
		t.Fatalf("record_added event = %+v", lastEvent)
	}
	if lastEvent.Detail["event"] != string(famine.ID) || lastEvent.Detail["author"] != author || lastEvent.Detail["medium"] != "forged_chronicle" {
		t.Fatalf("record_added detail = %+v", lastEvent.Detail)
	}
	afterTruth, err := eng.Query(FactQuery{Subject: famine.Subjects[0], Property: PropertyFamineCause, View: ViewTruth})
	if err != nil {
		t.Fatal(err)
	}
	if beforeTruth.Facts[0].Label != afterTruth.Facts[0].Label || beforeTruth.Facts[0].Provenance[0] != afterTruth.Facts[0].Provenance[0] {
		t.Fatalf("a forged record changed truth: before %+v after %+v", beforeTruth.Facts[0], afterTruth.Facts[0])
	}

	// QueryRecords filters.
	if got := eng.QueryRecords(RecordQuery{EventID: famine.ID, Medium: "forged_chronicle", Author: author}); len(got) != 1 || got[0].ID != forged.ID {
		t.Fatalf("QueryRecords by event/medium/author = %+v, want the forged record", got)
	}
	if got := eng.QueryRecords(RecordQuery{EventType: EventFamine}); len(got) < 2 {
		t.Fatalf("QueryRecords by famine type = %d, want the automatic famine records plus the forged one", len(got))
	}
	earlyRecords := eng.QueryRecords(RecordQuery{AsOf: 1})
	if len(earlyRecords) != len(eng.Settlements()) {
		t.Fatalf("QueryRecords at day 1 = %d, want the %d founding records", len(earlyRecords), len(eng.Settlements()))
	}
	for _, rec := range earlyRecords {
		if rec.AsOf != 0 || rec.Medium != "chronicle" {
			t.Fatalf("QueryRecords at day 1 returned a later record: %+v", rec)
		}
	}

	// Validation.
	if _, err := eng.AddRecord(Record{EventID: "evt-999999", Medium: "m"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown event: err = %v, want ErrNotFound", err)
	}
	if _, err := eng.AddRecord(Record{EventID: famine.ID, Medium: "m", Author: "entity-9999"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown author: err = %v, want ErrNotFound", err)
	}
	if _, err := eng.AddRecord(Record{EventID: famine.ID}); !errors.Is(err, ErrInvalidRecord) {
		t.Fatalf("empty medium: err = %v, want ErrInvalidRecord", err)
	}
	if _, err := eng.AddRecord(Record{EventID: famine.ID, Medium: "m", Numeric: math.NaN()}); !errors.Is(err, ErrInvalidRecord) {
		t.Fatalf("NaN numeric: err = %v, want ErrInvalidRecord", err)
	}

	// Records survive an artifact round trip, and branch additions are isolated.
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Records()) != len(eng.Records()) {
		t.Fatalf("loaded %d records, want %d", len(loaded.Records()), len(eng.Records()))
	}
	branch, err := eng.Branch("records-branch")
	if err != nil {
		t.Fatal(err)
	}
	extra, err := branch.AddRecord(Record{EventID: famine.ID, Medium: "branch_register", Claim: "only on the branch"})
	if err != nil {
		t.Fatal(err)
	}
	if got := eng.QueryRecords(RecordQuery{Medium: "branch_register"}); len(got) != 0 {
		t.Fatalf("branch record %s appeared in the parent", extra.ID)
	}
	if got := branch.QueryRecords(RecordQuery{Medium: "branch_register"}); len(got) != 1 {
		t.Fatalf("QueryRecords on the branch = %d, want 1", len(got))
	}
}

func TestArtifactRejectsBadBeliefAccountsAndRecords(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
	famine := eng.QueryEvents(EventQuery{Type: EventFamine})
	if len(famine) == 0 {
		t.Fatal("no famine")
	}
	if _, err := eng.AddRecord(Record{EventID: famine[0].ID, Medium: "register", Claim: "x"}); err != nil {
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
		{"empty accounts", func(m map[string]any) {
			m["beliefs"].([]any)[0].(map[string]any)["accounts"] = []any{}
		}},
		{"account confidence above one", func(m map[string]any) {
			b := m["beliefs"].([]any)[0].(map[string]any)
			b["accounts"].([]any)[0].(map[string]any)["confidence"] = 1.5
		}},
		{"negative uncertainty", func(m map[string]any) {
			m["beliefs"].([]any)[0].(map[string]any)["uncertainty"] = -1
		}},
		{"snapshot belief no accounts", func(m map[string]any) {
			snaps := m["snapshots"].([]any)
			bs := snaps[0].(map[string]any)["beliefs"].([]any)
			bs[0].(map[string]any)["accounts"] = []any{}
		}},
		{"record unknown event", func(m map[string]any) {
			m["records"].([]any)[len(m["records"].([]any))-1].(map[string]any)["event_id"] = "evt-999999"
		}},
		{"record empty medium", func(m map[string]any) {
			m["records"].([]any)[len(m["records"].([]any))-1].(map[string]any)["medium"] = ""
		}},
		{"record unknown author", func(m map[string]any) {
			m["records"].([]any)[len(m["records"].([]any))-1].(map[string]any)["author"] = "entity-9999"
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

// TestBeliefAggregationDeterministic checks that two identical engines with
// aggregation produce the same artifact bytes and that a belief's accounts are
// kept through the artifact.
func TestBeliefAggregationDeterministic(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.TravelSpeedKmPerDay = 1e6
	a, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Advance(context.Background(), 20); err != nil {
		t.Fatal(err)
	}
	if err := b.Advance(context.Background(), 20); err != nil {
		t.Fatal(err)
	}
	ab, _ := a.Marshal()
	bb, _ := b.Marshal()
	if !bytes.Equal(ab, bb) {
		t.Fatal("two identical runs with belief aggregation differ")
	}
	loaded, err := Read(bytes.NewReader(ab))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := loaded.Marshal()
	if !bytes.Equal(ab, raw) {
		t.Fatal("artifact with belief accounts did not round-trip byte for byte")
	}
	// At least one belief in the artifact has multiple accounts.
	multi := false
	for _, bel := range loaded.Beliefs() {
		if len(bel.Accounts) >= 2 {
			multi = true
			break
		}
	}
	if !multi {
		t.Fatal("no loaded belief has multiple accounts")
	}
}
