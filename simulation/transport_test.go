// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestTravelGraphDeterministic(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.TravelNeighbors = 3
	cfg.TravelSpeedKmPerDay = 20
	a, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	edges := a.TravelEdges()
	if len(edges) == 0 {
		t.Fatal("the test world has no transport edges")
	}
	if !reflect.DeepEqual(edges, b.TravelEdges()) {
		t.Fatal("two engines with the same seed built different travel graphs")
	}

	type key struct{ from, to string }
	byPair := map[key]TravelEdge{}
	for i, edge := range edges {
		if i > 0 {
			prev := edges[i-1]
			if prev.From > edge.From || (prev.From == edge.From && prev.To > edge.To) {
				t.Fatalf("edges are not sorted: %+v before %+v", prev, edge)
			}
		}
		if _, ok := a.Settlement(edge.From); !ok {
			t.Fatalf("edge from unknown settlement %q", edge.From)
		}
		if _, ok := a.Settlement(edge.To); !ok {
			t.Fatalf("edge to unknown settlement %q", edge.To)
		}
		if edge.DistanceKm <= 0 {
			t.Fatalf("edge %+v has non-positive distance", edge)
		}
		wantDays := int(math.Ceil(edge.DistanceKm / cfg.TravelSpeedKmPerDay))
		if wantDays < 1 {
			wantDays = 1
		}
		if edge.TravelDays != wantDays {
			t.Fatalf("edge %+v travel days %d, want %d", edge, edge.TravelDays, wantDays)
		}
		byPair[key{edge.From, edge.To}] = edge
	}
	for _, edge := range edges {
		rev, ok := byPair[key{edge.To, edge.From}]
		if !ok {
			t.Fatalf("edge %s -> %s has no reverse", edge.From, edge.To)
		}
		if rev.DistanceKm != edge.DistanceKm || rev.TravelDays != edge.TravelDays {
			t.Fatalf("reverse edge %+v differs from %+v", rev, edge)
		}
	}
	// Every settlement has at least min(neighbors, n-1) neighbours.
	n := len(a.Settlements())
	wantAtLeast := min(cfg.TravelNeighbors, n-1)
	for _, s := range a.Settlements() {
		if got := len(a.neighborsOf(s.ID)); got < wantAtLeast {
			t.Fatalf("settlement %s has %d neighbours, want at least %d", s.ID, got, wantAtLeast)
		}
	}

	// TravelNeighbors 0 disables the graph and all tellings.
	cfg.TravelNeighbors = 0
	off, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(off.TravelEdges()) != 0 {
		t.Fatalf("TravelNeighbors 0 built %d edges", len(off.TravelEdges()))
	}
	if err := off.Advance(context.Background(), 20); err != nil {
		t.Fatal(err)
	}
	if len(off.Tellings()) != 0 || len(off.QueryEvents(EventQuery{Type: EventTellingSent})) != 0 {
		t.Fatal("a world with no transport edges sent tellings")
	}
}

func TestTellingArrivesAfterTravelTime(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.TravelSpeedKmPerDay = 20
	cfg.TravelNeighbors = 3
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}

	// Advance until the first telling exists.
	for i := 0; i < 60 && len(eng.Tellings()) == 0; i++ {
		if err := eng.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
	}
	if len(eng.Tellings()) == 0 {
		t.Fatal("no telling was sent in 60 years")
	}
	first := eng.Tellings()[0]
	if first.Sent != eng.Now() {
		t.Fatalf("first telling sent at %d, engine now %d", first.Sent, eng.Now())
	}
	if first.Arrives <= first.Sent {
		t.Fatalf("telling arrives at %d, not after it was sent at %d", first.Arrives, first.Sent)
	}
	if first.Channel != TransportChannelOverland {
		t.Fatalf("telling channel = %q, want %q", first.Channel, TransportChannelOverland)
	}
	if first.Proposition != PropositionFamineNearby || first.Label != "famine" {
		t.Fatalf("telling proposition/label = %q/%q", first.Proposition, first.Label)
	}
	if first.Confidence != tellingOriginConfidence {
		t.Fatalf("first telling confidence = %v, want %v", first.Confidence, tellingOriginConfidence)
	}
	if first.Delivered {
		t.Fatal("a telling was delivered before its travel time")
	}
	if len(eng.QueryEvents(EventQuery{Type: EventTellingArrived})) != 0 {
		t.Fatal("a telling arrived before its travel time")
	}
	for _, b := range eng.Beliefs() {
		if b.Source == BeliefSourceTelling {
			t.Fatalf("a telling belief exists before any telling arrived: %+v", b)
		}
	}
	if got := eng.QueryTellings(TellingQuery{To: first.To, SentBy: first.Sent - 1}); len(got) != 0 {
		t.Fatalf("QueryTellings sent before the telling's own day returned %d", len(got))
	}
	if got := eng.QueryTellings(TellingQuery{To: first.To, SentBy: first.Sent}); len(got) == 0 {
		t.Fatal("QueryTellings on the sending day did not return the telling")
	}

	// Advance step by step: no arrival event for any telling before its
	// Arrives day, and the first arrival updates the belief exactly then.
	firstArrival := Event{}
	foundArrival := false
	for step := 0; step < 60 && !foundArrival; step++ {
		if err := eng.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
		for _, ev := range eng.QueryEvents(EventQuery{Type: EventTellingArrived}) {
			tellingID := ev.Detail["telling"]
			var tl Telling
			for _, candidate := range eng.Tellings() {
				if candidate.ID == tellingID {
					tl = candidate
					break
				}
			}
			if tl.ID == "" {
				t.Fatalf("arrival event names unknown telling %q", tellingID)
			}
			if ev.Time < tl.Arrives {
				t.Fatalf("telling %s arrived at day %d before its travel time %d", tl.ID, ev.Time, tl.Arrives)
			}
			if !foundArrival {
				firstArrival = ev
				foundArrival = true
			}
		}
	}
	if !foundArrival {
		t.Fatal("no telling arrived in 60 years after the first was sent")
	}
	tellingID := firstArrival.Detail["telling"]
	var arrived Telling
	for _, candidate := range eng.Tellings() {
		if candidate.ID == tellingID {
			arrived = candidate
			break
		}
	}
	if !arrived.Delivered || arrived.ArrivedEvent != firstArrival.ID {
		t.Fatalf("arrived telling = %+v, arrival event = %s", arrived, firstArrival.ID)
	}
	if firstArrival.Time < arrived.Arrives {
		t.Fatalf("arrival event at day %d is before Arrives %d", firstArrival.Time, arrived.Arrives)
	}
	if got := len(eng.QueryTellings(TellingQuery{To: arrived.To, ArrivedBy: arrived.Arrives})); got == 0 {
		t.Fatal("QueryTellings with ArrivedBy did not find the arrived telling")
	}
	b, ok := eng.Belief(arrived.To, arrived.Proposition)
	if !ok {
		t.Fatalf("receiver %s has no %s belief after arrival", arrived.To, arrived.Proposition)
	}
	if b.Source != BeliefSourceTelling || b.Label != arrived.Label || b.Confidence != arrived.Confidence || b.AsOf != firstArrival.Time {
		t.Fatalf("receiver belief = %+v, want source telling, label %q, confidence %v, as-of %d", b, arrived.Label, arrived.Confidence, firstArrival.Time)
	}
	if len(b.Provenance) == 0 || b.Provenance[0] != firstArrival.ID {
		t.Fatalf("receiver belief provenance = %v, want [%s]", b.Provenance, firstArrival.ID)
	}
	recv, _ := eng.Settlement(arrived.To)
	if firstArrival.Recorded != recv.Literate {
		t.Fatalf("telling_arrived recorded = %v, receiver literate = %v", firstArrival.Recorded, recv.Literate)
	}
}

func TestTellingRelayDecaysAndStopsAtMaxHops(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.TravelSpeedKmPerDay = 100000 // one-day edges
	cfg.TravelNeighbors = 3
	cfg.TellingMaxHops = 2
	cfg.TellingDecay = 0.5
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 40); err != nil {
		t.Fatal(err)
	}
	tellings := eng.Tellings()
	if len(tellings) == 0 {
		t.Fatal("no tellings were sent")
	}
	hasHop2 := false
	for _, tl := range tellings {
		if tl.Hops < 1 || tl.Hops > cfg.TellingMaxHops {
			t.Fatalf("telling %s has %d hops, want 1 to %d", tl.ID, tl.Hops, cfg.TellingMaxHops)
		}
		switch tl.Hops {
		case 1:
			if tl.Confidence != tellingOriginConfidence {
				t.Fatalf("hop-1 telling %s confidence = %v, want %v", tl.ID, tl.Confidence, tellingOriginConfidence)
			}
		case 2:
			hasHop2 = true
			if math.Abs(tl.Confidence-tellingOriginConfidence*cfg.TellingDecay) > 1e-12 {
				t.Fatalf("hop-2 telling %s confidence = %v, want %v", tl.ID, tl.Confidence, tellingOriginConfidence*cfg.TellingDecay)
			}
			foundParent := false
			for _, p := range tellings {
				if p.Hops == 1 && p.Origin == tl.Origin && p.To == tl.From {
					foundParent = true
					break
				}
			}
			if !foundParent {
				t.Fatalf("hop-2 telling %s has no hop-1 telling into %s for origin %s", tl.ID, tl.From, tl.Origin)
			}
		}
	}
	if !hasHop2 {
		t.Fatal("no hop-2 telling was relayed on the connected 4-settlement test world")
	}

	// TellingMaxHops 0 forbids telling travel altogether.
	cfg.TellingMaxHops = 0
	off, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := off.Advance(context.Background(), 20); err != nil {
		t.Fatal(err)
	}
	if len(off.Tellings()) != 0 {
		t.Fatalf("TellingMaxHops 0 still sent %d tellings", len(off.Tellings()))
	}
}

func TestBeliefChangesDecision(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.TravelNeighbors = 0 // no tellings: only the belief differs
	cfg.HarvestStdDev = 0
	cfg.HarvestMean = 1
	cfg.YieldPerCapita = 1.05
	cfg.FamineFearGrowthPenalty = 0.5

	plain, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	believing, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	target := plain.Settlements()[0].ID
	other := plain.Settlements()[1].ID
	if _, err := believing.SetBelief(target, PropositionFamineNearby, "famine", 1, 1); err != nil {
		t.Fatal(err)
	}
	if err := plain.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if err := believing.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if len(plain.QueryEvents(EventQuery{Type: EventFamine})) != 0 {
		t.Fatal("a famine happened even with a constant harvest of 1")
	}
	p0, _ := plain.Settlement(target)
	b0, _ := believing.Settlement(target)
	if !(b0.Population < p0.Population) {
		t.Fatalf("believing settlement population %v is not below plain %v", b0.Population, p0.Population)
	}
	pOther, _ := plain.Settlement(other)
	bOther, _ := believing.Settlement(other)
	if pOther.Population != bOther.Population {
		t.Fatalf("belief about one settlement changed another: %v vs %v", pOther.Population, bOther.Population)
	}

	// With no penalty, the belief changes no decision.
	cfg.FamineFearGrowthPenalty = 0
	noPenaltyA, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	noPenaltyB, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := noPenaltyB.SetBelief(target, PropositionFamineNearby, "famine", 1, 1); err != nil {
		t.Fatal(err)
	}
	if err := noPenaltyA.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if err := noPenaltyB.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	a, _ := noPenaltyA.Settlement(target)
	b, _ := noPenaltyB.Settlement(target)
	if a.Population != b.Population {
		t.Fatalf("belief changed population with FamineFearGrowthPenalty 0: %v vs %v", a.Population, b.Population)
	}
}

func TestArtifactRoundTripInTransitTellings(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.TravelSpeedKmPerDay = 5 // slow enough that tellings stay in transit
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 60 && len(eng.Tellings()) == 0; i++ {
		if err := eng.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
	}
	if len(eng.Tellings()) == 0 || eng.Tellings()[0].Delivered {
		t.Fatal("expected at least one undelivered telling to save")
	}
	before := eng.Tellings()
	edgesBefore := eng.TravelEdges()

	branch, err := eng.Branch("in-transit")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(branch.Tellings(), before) || !reflect.DeepEqual(branch.TravelEdges(), edgesBefore) {
		t.Fatal("Branch did not keep tellings and the travel graph")
	}

	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.Tellings(), before) {
		t.Fatal("tellings did not survive the artifact round trip")
	}
	if !reflect.DeepEqual(loaded.TravelEdges(), edgesBefore) {
		t.Fatal("the travel graph was not rebuilt identically on read")
	}
	// Continuing both engines yields the same bytes.
	for i := 0; i < 40; i++ {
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
		t.Fatal("continuing from an artifact diverged from the live engine")
	}
}

func TestArtifactRejectsBadTellings(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 30); err != nil {
		t.Fatal(err)
	}
	if len(eng.Tellings()) == 0 {
		t.Fatal("no tellings to corrupt")
	}
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	mutate := func(f func(tl map[string]any)) []byte {
		var m map[string]any
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		f(m["tellings"].([]any)[0].(map[string]any))
		out, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	cases := []struct {
		name   string
		mutate func(tl map[string]any)
	}{
		{"unknown from", func(tl map[string]any) { tl["from"] = "settlement-9999" }},
		{"unknown to", func(tl map[string]any) { tl["to"] = "settlement-9999" }},
		{"confidence above one", func(tl map[string]any) { tl["confidence"] = 2 }},
		{"zero hops", func(tl map[string]any) { tl["hops"] = 0 }},
		{"arrives before sent", func(tl map[string]any) { tl["arrives_days"] = 0 }},
		{"empty proposition", func(tl map[string]any) { tl["proposition"] = "" }},
		{"empty channel", func(tl map[string]any) { tl["channel"] = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Read(bytes.NewReader(mutate(tc.mutate))); !errors.Is(err, ErrCorrupt) {
				t.Fatalf("err = %v, want ErrCorrupt", err)
			}
		})
	}
}
