// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/mattrcole/yaee"
)

// wetWorld is a warm, wet small world: freshwater 1 and high flora.
func wetWorld(t *testing.T) *yaee.World {
	t.Helper()
	w := smallWorld(t)
	addClimate(w, 20, 1)
	return w
}

// dryWorld is a temperate, very dry small world with flora overridden to 0
// (and fauna 1 so capacity stays positive). Precipitation 0.1 leaves some
// habitability but gives water and fuel supply factors well below 1.
func dryWorld(t *testing.T) *yaee.World {
	t.Helper()
	w := smallWorld(t)
	n := w.NumSamples()
	addClimate(w, 10, 0.1)
	addEcology(w, fillAttr(n, 0), fillAttr(n, 1))
	return w
}

// needConfig is a test configuration with a fixed, adequate food harvest and
// no travel, so only the water and fuel needs differ.
func needConfig() Config {
	cfg := testConfig()
	cfg.HarvestMean = 1
	cfg.HarvestStdDev = 0
	cfg.YieldPerCapita = 1.5
	cfg.TravelNeighbors = 0
	return cfg
}

// stockOf returns the stock of kind in s.Resources.
func stockOf(t *testing.T, s Settlement, kind ResourceKind) float64 {
	t.Helper()
	for _, r := range s.Resources {
		if r.Kind == kind {
			return r.Stock
		}
	}
	t.Fatalf("settlement %s has no %s stock: %+v", s.ID, kind, s.Resources)
	return 0
}

// zeroStocks empties every settlement's resource stocks directly, so a single
// step's production determines satisfaction.
func zeroStocks(e *Engine) {
	for i := range e.settlements {
		for j := range e.settlements[i].Resources {
			e.settlements[i].Resources[j].Stock = 0
		}
	}
}

// setStock sets one settlement's stock directly.
func setStock(e *Engine, settlementIndex int, kind ResourceKind, v float64) {
	for j := range e.settlements[settlementIndex].Resources {
		if e.settlements[settlementIndex].Resources[j].Kind == kind {
			e.settlements[settlementIndex].Resources[j].Stock = v
		}
	}
}

func TestFoundingResourceStocks(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	settlements := eng.Settlements()
	if len(settlements) == 0 {
		t.Fatal("no settlements founded")
	}
	for _, s := range settlements {
		if len(s.Resources) != 3 {
			t.Fatalf("settlement %s has %d resources, want 3", s.ID, len(s.Resources))
		}
		wantKinds := []ResourceKind{ResourceFood, ResourceWater, ResourceFuel}
		for i, want := range wantKinds {
			if s.Resources[i].Kind != want {
				t.Fatalf("settlement %s resource %d = %q, want %q", s.ID, i, s.Resources[i].Kind, want)
			}
		}
		if got, want := stockOf(t, s, ResourceFood), s.Population*initialFoodYears; math.Abs(got-want) > 1e-12 {
			t.Fatalf("settlement %s food = %v, want %v", s.ID, got, want)
		}
		if got, want := stockOf(t, s, ResourceWater), s.Population*cfg.WaterConsumptionPerCapita; math.Abs(got-want) > 1e-12 {
			t.Fatalf("settlement %s water = %v, want %v", s.ID, got, want)
		}
		if got, want := stockOf(t, s, ResourceFuel), s.Population*cfg.FuelConsumptionPerCapita; math.Abs(got-want) > 1e-12 {
			t.Fatalf("settlement %s fuel = %v, want %v", s.ID, got, want)
		}
		if s.NeedSatisfaction != 1 {
			t.Fatalf("settlement %s need satisfaction = %v, want 1 at founding", s.ID, s.NeedSatisfaction)
		}
		if len(s.Scarcity) != 0 {
			t.Fatalf("settlement %s has scarcity %v at founding, want none", s.ID, s.Scarcity)
		}
	}

	// The JSON has resources and need_satisfaction, never food_person_years.
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "food_person_years") {
		t.Fatal("artifact still has a food_person_years member")
	}
	var raw struct {
		Settlements []map[string]json.RawMessage `json:"settlements"`
		Snapshots   []struct {
			Settlements []map[string]json.RawMessage `json:"settlements"`
		} `json:"snapshots"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	checkSettlementRaw := func(where string, m map[string]json.RawMessage) {
		for _, key := range []string{"resources", "need_satisfaction"} {
			v, ok := m[key]
			if !ok || string(v) == "null" {
				t.Fatalf("%s: member %q = %s (present %v), want a value", where, key, v, ok)
			}
		}
		if _, ok := m["food_person_years"]; ok {
			t.Fatalf("%s still has food_person_years", where)
		}
	}
	for i, s := range raw.Settlements {
		checkSettlementRaw("settlement", s)
		if i == 0 {
			var res []map[string]any
			if err := json.Unmarshal(s["resources"], &res); err != nil {
				t.Fatal(err)
			}
			if len(res) != 3 {
				t.Fatalf("JSON resources has %d entries, want 3", len(res))
			}
		}
	}
	for _, snap := range raw.Snapshots {
		for _, s := range snap.Settlements {
			checkSettlementRaw("snapshot settlement", s)
		}
	}
}

func TestWetWorldSatisfiedDryWorldScarce(t *testing.T) {
	cfg := needConfig()
	cfg.ScarcityMortality = 0.1

	wet, err := New(wetWorld(t), cfg)
	if err != nil {
		t.Fatal(err)
	}
	dry, err := New(dryWorld(t), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(wet.Settlements()) == 0 || len(dry.Settlements()) == 0 {
		t.Fatalf("settlements founded: wet %d, dry %d", len(wet.Settlements()), len(dry.Settlements()))
	}

	const steps = 10
	if err := wet.Advance(context.Background(), steps); err != nil {
		t.Fatal(err)
	}
	if err := dry.Advance(context.Background(), steps); err != nil {
		t.Fatal(err)
	}

	if evs := wet.QueryEvents(EventQuery{Type: EventScarcity}); len(evs) != 0 {
		t.Fatalf("wet world emitted %d scarcity events, want 0", len(evs))
	}
	for _, s := range wet.Settlements() {
		if s.NeedSatisfaction != 1 || len(s.Scarcity) != 0 {
			t.Fatalf("wet settlement %s need satisfaction %v scarcity %v, want 1 and none", s.ID, s.NeedSatisfaction, s.Scarcity)
		}
	}

	dryEvents := dry.QueryEvents(EventQuery{Type: EventScarcity})
	waterEvents, fuelEvents := 0, 0
	for _, ev := range dryEvents {
		switch ev.Detail["resource"] {
		case string(ResourceWater):
			waterEvents++
		case string(ResourceFuel):
			fuelEvents++
		}
	}
	if waterEvents == 0 || fuelEvents == 0 {
		t.Fatalf("dry world scarcity events: water %d, fuel %d, want both positive", waterEvents, fuelEvents)
	}
	sawLowSatisfaction := false
	for _, s := range dry.Settlements() {
		if s.NeedSatisfaction < 1 {
			sawLowSatisfaction = true
		}
		if len(s.Scarcity) == 0 {
			t.Fatalf("dry settlement %s has no scarcity list", s.ID)
		}
	}
	if !sawLowSatisfaction {
		t.Fatal("dry world need satisfaction never fell below 1")
	}

	wetPop, dryPop := 0.0, 0.0
	for _, s := range wet.Settlements() {
		wetPop += s.Population
	}
	for _, s := range dry.Settlements() {
		dryPop += s.Population
	}
	if !(dryPop < wetPop) {
		t.Fatalf("dry world population %v is not below wet world %v", dryPop, wetPop)
	}
}

func TestNeedSatisfactionScalesGrowth(t *testing.T) {
	// Same substrate and capacity; vary only one resource yield. With stocks
	// emptied before the step, the yield sets that resource's satisfaction,
	// which scales logistic growth in the same step.
	cases := []struct {
		name   string
		change func(*Config)
	}{
		{"water", func(c *Config) {
			c.WaterYieldPerCapita = 0.5 // factor 0.6 -> satisfaction 0.3
		}},
		{"fuel", func(c *Config) {
			c.FuelYieldPerCapita = 0.5 // factor 0.5 -> satisfaction 0.25
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := needConfig()
			base.ScarcityMortality = 0
			if tc.name == "water" {
				base.FuelYieldPerCapita = 2.5 // no fuel scarcity
			} else {
				base.WaterYieldPerCapita = 2.5 // no water scarcity
			}
			low := base
			tc.change(&low)
			high := base
			if tc.name == "water" {
				high.WaterYieldPerCapita = 2.0 // satisfaction 1
			} else {
				high.FuelYieldPerCapita = 2.0 // satisfaction 1
			}

			engLow, err := New(dryWorld(t), low)
			if err != nil {
				t.Fatal(err)
			}
			engHigh, err := New(dryWorld(t), high)
			if err != nil {
				t.Fatal(err)
			}
			if len(engLow.Settlements()) == 0 {
				t.Fatal("no settlements founded")
			}
			zeroStocks(engLow)
			zeroStocks(engHigh)
			if err := engLow.Advance(context.Background(), 1); err != nil {
				t.Fatal(err)
			}
			if err := engHigh.Advance(context.Background(), 1); err != nil {
				t.Fatal(err)
			}

			popLow, popHigh := 0.0, 0.0
			for _, s := range engLow.Settlements() {
				popLow += s.Population
				if s.NeedSatisfaction >= 1 {
					t.Fatalf("low %s yield: settlement %s need satisfaction = %v, want < 1", tc.name, s.ID, s.NeedSatisfaction)
				}
			}
			for _, s := range engHigh.Settlements() {
				popHigh += s.Population
				if s.NeedSatisfaction != 1 {
					t.Fatalf("high %s yield: settlement %s need satisfaction = %v, want 1", tc.name, s.ID, s.NeedSatisfaction)
				}
			}
			if len(engLow.Settlements()) != len(engHigh.Settlements()) {
				t.Fatal("settlement counts differ between the two runs")
			}
			if !(popLow < popHigh) {
				t.Fatalf("low %s yield population %v is not below high yield %v", tc.name, popLow, popHigh)
			}
		})
	}
}

func TestScarcityMortality(t *testing.T) {
	cfg := needConfig()
	cfg.WaterYieldPerCapita = 0.5 // satisfaction 0.3 after stocks are emptied
	cfg.FuelYieldPerCapita = 2.5

	noMortality := cfg
	noMortality.ScarcityMortality = 0
	withMortality := cfg
	withMortality.ScarcityMortality = 0.5

	engA, err := New(dryWorld(t), noMortality)
	if err != nil {
		t.Fatal(err)
	}
	engB, err := New(dryWorld(t), withMortality)
	if err != nil {
		t.Fatal(err)
	}
	startPop := map[string]float64{}
	for _, s := range engB.Settlements() {
		startPop[s.ID] = s.Population
	}
	zeroStocks(engA)
	zeroStocks(engB)
	if err := engA.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if err := engB.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}

	popA, popB := 0.0, 0.0
	for _, s := range engA.Settlements() {
		popA += s.Population
	}
	for _, s := range engB.Settlements() {
		popB += s.Population
	}
	if !(popB < popA) {
		t.Fatalf("population with ScarcityMortality 0.5 (%v) is not below 0 (%v)", popB, popA)
	}

	evA := engA.QueryEvents(EventQuery{Type: EventScarcity})
	evB := engB.QueryEvents(EventQuery{Type: EventScarcity})
	if len(evA) == 0 || len(evB) == 0 {
		t.Fatalf("scarcity events: no-mortality %d, mortality %d, want both > 0", len(evA), len(evB))
	}
	for _, ev := range evA {
		if ev.Detail["resource"] != string(ResourceWater) {
			t.Fatalf("unexpected scarce resource %q in the isolated water test", ev.Detail["resource"])
		}
		d, _ := fieldValue(ev.After, "deaths")
		if d != 0 {
			t.Fatalf("ScarcityMortality 0 event has deaths %v, want 0", d)
		}
	}
	sawExtraDeaths := false
	for _, ev := range evB {
		if ev.Detail["resource"] != string(ResourceWater) {
			continue
		}
		d, ok := fieldValue(ev.After, "deaths")
		if !ok || d <= 0 {
			t.Fatalf("ScarcityMortality 0.5 event deaths = %v (present %v), want > 0", d, ok)
		}
		// Deaths = starting population * 0.5 * (1 - satisfaction).
		sat, _ := fieldValue(ev.After, "satisfaction")
		want := startPop[ev.Subjects[0]] * 0.5 * (1 - sat)
		if math.Abs(d-want) > 1e-9 {
			t.Fatalf("event deaths %v, want %v", d, want)
		}
		if ev.Detail["deaths"] == "" {
			t.Fatal("scarcity event detail has no deaths")
		}
		sawExtraDeaths = true
	}
	if !sawExtraDeaths {
		t.Fatal("no water scarcity event recorded extra deaths")
	}

	// Population never goes below zero, even at total absence with full
	// mortality.
	cfgZero := needConfig()
	cfgZero.WaterYieldPerCapita = 1e-12
	cfgZero.FuelYieldPerCapita = 1e-12
	cfgZero.ScarcityMortality = 1
	engC, err := New(dryWorld(t), cfgZero)
	if err != nil {
		t.Fatal(err)
	}
	zeroStocks(engC)
	if err := engC.Advance(context.Background(), 2); err != nil {
		t.Fatal(err)
	}
	for _, s := range engC.Settlements() {
		if s.Population < 0 {
			t.Fatalf("settlement %s has negative population %v", s.ID, s.Population)
		}
		for _, r := range s.Resources {
			if math.IsNaN(r.Stock) || math.IsInf(r.Stock, 0) || r.Stock < 0 {
				t.Fatalf("settlement %s %s stock = %v, want finite and >= 0", s.ID, r.Kind, r.Stock)
			}
		}
	}
}

func TestScarcityEventsOnlyOnTransition(t *testing.T) {
	cfg := needConfig()
	cfg.WaterYieldPerCapita = 0.5
	cfg.FuelYieldPerCapita = 0.5
	cfg.ScarcityMortality = 0
	eng, err := New(dryWorld(t), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(eng.Settlements()) == 0 {
		t.Fatal("no settlements founded")
	}
	zeroStocks(eng)

	// Five steps of persistent scarcity: one event per (settlement, resource).
	const steps = 5
	for step := 0; step < steps; step++ {
		if err := eng.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
		for _, s := range eng.Settlements() {
			hasWater := false
			hasFuel := false
			for _, k := range s.Scarcity {
				if k == ResourceWater {
					hasWater = true
				}
				if k == ResourceFuel {
					hasFuel = true
				}
			}
			if !hasWater || !hasFuel {
				t.Fatalf("step %d: settlement %s scarcity = %v, want water and fuel", step, s.ID, s.Scarcity)
			}
		}
	}

	count := func() map[string]int {
		out := map[string]int{}
		for _, ev := range eng.QueryEvents(EventQuery{Type: EventScarcity}) {
			key := ev.Subjects[0] + "|" + ev.Detail["resource"]
			out[key]++
		}
		return out
	}
	counts := count()
	for _, s := range eng.Settlements() {
		for _, kind := range []ResourceKind{ResourceWater, ResourceFuel} {
			key := s.ID + "|" + string(kind)
			if counts[key] != 1 {
				t.Fatalf("%s %s scarcity events = %d after %d consecutive scarce steps, want 1", s.ID, kind, counts[key], steps)
			}
		}
	}

	// Refill to at least three years so the next step recovers.
	for i := range eng.settlements {
		pop := eng.settlements[i].Population
		for _, kind := range []ResourceKind{ResourceWater, ResourceFuel} {
			setStock(eng, i, kind, cfg.StorageYears*pop*2)
		}
	}
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	for _, s := range eng.Settlements() {
		if len(s.Scarcity) != 0 {
			t.Fatalf("settlement %s still scarce after a full step of supply: %v", s.ID, s.Scarcity)
		}
	}

	// A new scarcity after recovery emits a new event.
	zeroStocks(eng)
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	counts = count()
	for _, s := range eng.Settlements() {
		for _, kind := range []ResourceKind{ResourceWater, ResourceFuel} {
			key := s.ID + "|" + string(kind)
			if counts[key] != 2 {
				t.Fatalf("%s %s scarcity events = %d after a recovery and a second scarcity, want 2", s.ID, kind, counts[key])
			}
		}
	}
}

func TestFamineSemanticsAndResourcesNonNegative(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.LiteracyRate = 1
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 40); err != nil {
		t.Fatal(err)
	}
	famines := eng.QueryEvents(EventQuery{Type: EventFamine})
	if len(famines) == 0 {
		t.Fatal("no famine in the famine-prone test config")
	}
	fam := famines[0]
	for _, name := range []string{"population", "food"} {
		if _, ok := fieldValue(fam.Before, name); !ok {
			t.Fatalf("famine before has no %q: %+v", name, fam.Before)
		}
	}
	popAfter, ok := fieldValue(fam.After, "population")
	if !ok {
		t.Fatalf("famine after = %+v, want population", fam.After)
	}
	foodAfter, ok := fieldValue(fam.After, "food")
	if !ok || foodAfter != 0 {
		t.Fatalf("famine after food = %v (present %v), want 0", foodAfter, ok)
	}
	deaths, ok := fieldValue(fam.After, "deaths")
	if !ok || deaths <= 0 {
		t.Fatalf("famine after deaths = %v (present %v), want > 0", deaths, ok)
	}
	popBefore, _ := fieldValue(fam.Before, "population")
	if math.Abs((popBefore-deaths)-popAfter) > 1e-9 {
		t.Fatalf("famine before %v - deaths %v != after %v", popBefore, deaths, popAfter)
	}
	if fam.Cause == "" {
		t.Fatal("the first famine has no poor-harvest cause")
	}
	// The famine's cause events and recorded flag have the old rules.
	if !fam.Recorded {
		t.Fatal("a famine in a literate world was not recorded")
	}
	causeFound := false
	for _, ev := range eng.Events() {
		if ev.ID == fam.Cause && ev.Type == EventPoorHarvest {
			causeFound = true
		}
	}
	if !causeFound {
		t.Fatalf("famine cause %q is not a poor_harvest event", fam.Cause)
	}

	// The famine cause belief is updated.
	b, ok := eng.Belief(fam.Subjects[0], PropositionFamineCause)
	if !ok {
		t.Fatal("no famine_cause belief after a famine")
	}
	if b.Source != BeliefSourceObservation {
		t.Fatalf("famine belief source = %q, want observation", b.Source)
	}
	if b.Label == "poor_harvest" && b.Confidence != 0.7 {
		t.Fatalf("poor_harvest belief confidence = %v, want 0.7", b.Confidence)
	}
	if b.Label == "unknown" && b.Confidence != 0.3 {
		t.Fatalf("unknown famine belief confidence = %v, want 0.3", b.Confidence)
	}
	if b.Label != "poor_harvest" && b.Label != "unknown" {
		t.Fatalf("literate famine belief label = %q", b.Label)
	}

	// Food scarcity events, when emitted, point at the famine as their cause
	// and carry the documented fields.
	famineByID := map[EventID]Event{}
	for _, ev := range famines {
		famineByID[ev.ID] = ev
	}
	foodScarcities := 0
	for _, ev := range eng.QueryEvents(EventQuery{Type: EventScarcity}) {
		if ev.Detail["resource"] != string(ResourceFood) {
			continue
		}
		foodScarcities++
		if ev.Cause == "" {
			t.Fatalf("food scarcity %s has no famine cause", ev.ID)
		}
		famEv, ok := famineByID[ev.Cause]
		if !ok {
			// The scarcity may belong to a famine of an earlier step.
			for _, candidate := range eng.QueryEvents(EventQuery{Type: EventFamine}) {
				if candidate.ID == ev.Cause {
					famEv = candidate
					ok = true
					break
				}
			}
		}
		if !ok || famEv.Time != ev.Time || famEv.Subjects[0] != ev.Subjects[0] {
			t.Fatalf("food scarcity %s cause %q does not match a famine in the same step", ev.ID, ev.Cause)
		}
		if ev.Importance != 0.5 || ev.Evidence != Derived || !ev.Recorded {
			t.Fatalf("food scarcity %s importance=%v evidence=%v recorded=%v", ev.ID, ev.Importance, ev.Evidence, ev.Recorded)
		}
		if ev.Reason != "available supply below demand" {
			t.Fatalf("scarcity reason = %q", ev.Reason)
		}
		wantFields := []string{"stock", "production", "demand", "satisfaction", "deaths"}
		if len(ev.After) != len(wantFields) {
			t.Fatalf("scarcity after fields = %+v, want %v", ev.After, wantFields)
		}
		for i, name := range wantFields {
			if ev.After[i].Name != name {
				t.Fatalf("scarcity after field %d = %q, want %q", i, ev.After[i].Name, name)
			}
		}
		for _, key := range []string{"settlement", "resource", "stock_before", "stock_after", "production", "demand", "satisfaction", "deaths"} {
			if _, ok := ev.Detail[key]; !ok {
				t.Fatalf("scarcity detail missing %q: %+v", key, ev.Detail)
			}
		}
	}
	if foodScarcities == 0 {
		t.Fatal("no food scarcity event in the famine-prone run")
	}
	if evs := eng.QueryEvents(EventQuery{Type: EventScarcity}); len(evs) == 0 {
		t.Fatal("no scarcity events in the famine-prone run")
	}

	// Non-literate settlements still get a mythic explanation.
	cfg.LiteracyRate = 0
	engMyth, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := engMyth.Advance(context.Background(), 40); err != nil {
		t.Fatal(err)
	}
	faminesMyth := engMyth.QueryEvents(EventQuery{Type: EventFamine})
	if len(faminesMyth) == 0 {
		t.Fatal("no famine in the non-literate run")
	}
	mb, ok := engMyth.Belief(faminesMyth[0].Subjects[0], PropositionFamineCause)
	if !ok || mb.Source != BeliefSourceMyth || mb.Confidence != 0.4 {
		t.Fatalf("non-literate famine belief = %+v (ok %v), want myth at 0.4", mb, ok)
	}

	// Every stock of every settlement stays finite and non-negative.
	for _, s := range eng.Settlements() {
		if len(s.Resources) != 3 {
			t.Fatalf("settlement %s has %d resources after the run", s.ID, len(s.Resources))
		}
		for _, r := range s.Resources {
			if math.IsNaN(r.Stock) || math.IsInf(r.Stock, 0) || r.Stock < 0 {
				t.Fatalf("settlement %s %s stock = %v, want finite and >= 0", s.ID, r.Kind, r.Stock)
			}
		}
		if s.NeedSatisfaction < 0 || s.NeedSatisfaction > 1 {
			t.Fatalf("settlement %s need satisfaction = %v outside [0, 1]", s.ID, s.NeedSatisfaction)
		}
	}
}

func TestNeedsDeterminismRoundTripAndIsolation(t *testing.T) {
	cfg := needConfig()
	cfg.ScarcityMortality = 0.1
	w := dryWorld(t)
	a, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		if err := a.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
		if err := b.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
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
		t.Fatal("two identical runs produced different artifact bytes")
	}
	loaded, err := Read(bytes.NewReader(ab))
	if err != nil {
		t.Fatal(err)
	}
	lb, err := loaded.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ab, lb) {
		t.Fatal("artifact did not round-trip byte for byte")
	}
	for i, s := range loaded.Settlements() {
		want := a.Settlements()[i]
		if len(s.Resources) != len(want.Resources) || len(s.Scarcity) != len(want.Scarcity) {
			t.Fatalf("settlement %s resources/scarcity lost in round trip", s.ID)
		}
		for j := range s.Resources {
			if s.Resources[j] != want.Resources[j] {
				t.Fatalf("settlement %s resource %d = %+v, want %+v", s.ID, j, s.Resources[j], want.Resources[j])
			}
		}
		for j := range s.Scarcity {
			if s.Scarcity[j] != want.Scarcity[j] {
				t.Fatalf("settlement %s scarcity %d = %q, want %q", s.ID, j, s.Scarcity[j], want.Scarcity[j])
			}
		}
		if s.NeedSatisfaction != want.NeedSatisfaction {
			t.Fatalf("settlement %s need satisfaction %v, want %v", s.ID, s.NeedSatisfaction, want.NeedSatisfaction)
		}
	}

	// Copies returned to callers are deep copies.
	s, _ := a.Settlement(a.settlements[0].ID)
	orig := s.Resources[0].Stock
	s.Resources[0].Stock = orig + 5000
	if a.settlements[0].Resources[0].Stock == orig+5000 {
		t.Fatal("Settlement() shares its resource slice with the engine")
	}
	list := a.Settlements()
	list[0].Resources[0].Stock = orig + 7000
	if a.settlements[0].Resources[0].Stock == orig+7000 {
		t.Fatal("Settlements() shares its resource slice with the engine")
	}

	// Mutating a settlement's resources and scarcity does not change snapshots.
	snapStock := a.snapshots[0].Settlements[0].Resources[0].Stock
	a.settlements[0].Resources[0].Stock += 12345
	if a.snapshots[0].Settlements[0].Resources[0].Stock != snapStock {
		t.Fatal("mutating a settlement's resource changed a snapshot")
	}

	// Branch deep-copies the resource state and isolates later changes.
	branch, err := a.Branch("needs-branch")
	if err != nil {
		t.Fatal(err)
	}
	if len(a.settlements[0].Scarcity) == 0 {
		t.Fatal("expected scarcity in the parent at the branch point")
	}
	branch.settlements[0].Resources[0].Stock = 999999
	branch.settlements[0].Scarcity[0] = "food"
	if a.settlements[0].Resources[0].Stock == 999999 {
		t.Fatal("Branch shares resource slices with the parent")
	}
	if a.settlements[0].Scarcity[0] == "food" {
		t.Fatal("Branch shares scarcity slices with the parent")
	}
	parentBytes, err := a.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if err := branch.Advance(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
	afterParent, err := a.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(parentBytes, afterParent) {
		t.Fatal("advancing a branch changed the parent")
	}
}

func TestArtifactRejectsBadResources(t *testing.T) {
	cfg := needConfig()
	eng, err := New(dryWorld(t), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 8); err != nil {
		t.Fatal(err)
	}
	if len(eng.settlements[0].Scarcity) == 0 {
		t.Fatal("expected scarcity after 8 steps in the dry world")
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
	firstSettlement := func(m map[string]any) map[string]any {
		return m["settlements"].([]any)[0].(map[string]any)
	}
	resources := func(m map[string]any) []any {
		return firstSettlement(m)["resources"].([]any)
	}
	cases := []struct {
		name   string
		mutate func(m map[string]any)
	}{
		{"negative stock", func(m map[string]any) {
			resources(m)[0].(map[string]any)["stock_person_years"] = -1
		}},
		{"non-numeric stock", func(m map[string]any) {
			resources(m)[2].(map[string]any)["stock_person_years"] = "NaN"
		}},
		{"unknown kind", func(m map[string]any) {
			resources(m)[1].(map[string]any)["kind"] = "mana"
		}},
		{"wrong order", func(m map[string]any) {
			res := resources(m)
			res[0], res[1] = res[1], res[0]
		}},
		{"missing resource", func(m map[string]any) {
			firstSettlement(m)["resources"] = resources(m)[:2]
		}},
		{"null resources", func(m map[string]any) {
			firstSettlement(m)["resources"] = nil
		}},
		{"need satisfaction above one", func(m map[string]any) {
			firstSettlement(m)["need_satisfaction"] = 1.5
		}},
		{"need satisfaction below zero", func(m map[string]any) {
			firstSettlement(m)["need_satisfaction"] = -0.01
		}},
		{"unknown scarcity kind", func(m map[string]any) {
			firstSettlement(m)["scarcity"] = []any{"mana"}
		}},
		{"duplicate scarcity kind", func(m map[string]any) {
			firstSettlement(m)["scarcity"] = []any{"water", "water"}
		}},
		{"snapshot settlement negative stock", func(m map[string]any) {
			snaps := m["snapshots"].([]any)
			st := snaps[0].(map[string]any)["settlements"].([]any)[0].(map[string]any)
			st["resources"].([]any)[0].(map[string]any)["stock_person_years"] = -5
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
