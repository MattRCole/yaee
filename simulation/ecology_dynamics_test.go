// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"testing"

	"github.com/mattrcole/yaee"
)

// ecologyWorld is a small world where every land cell has flora and fauna 1,
// so a settlement's cell carrying densities are exactly 1.
func ecologyWorld(t *testing.T) *yaee.World {
	t.Helper()
	w := smallWorld(t)
	n := w.NumSamples()
	addEcology(w, fillAttr(n, 1), fillAttr(n, 1))
	return w
}

func TestFoundingEcologyStocks(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	settlements := eng.Settlements()
	if len(settlements) == 0 {
		t.Fatal("no settlements founded")
	}
	for _, s := range settlements {
		cell := eng.Substrate().Cells[s.Cell]
		if got, want := s.Game, clamp01(cell.Fauna); got != want {
			t.Fatalf("settlement %s game = %v, want clamp01(fauna) = %v", s.ID, got, want)
		}
		if got, want := s.Forest, clamp01(cell.Flora); got != want {
			t.Fatalf("settlement %s forest = %v, want clamp01(flora) = %v", s.ID, got, want)
		}
		if s.Game < 0 || s.Game > 1 || s.Forest < 0 || s.Forest > 1 {
			t.Fatalf("settlement %s game/forest = %v/%v, want both in [0, 1]", s.ID, s.Game, s.Forest)
		}
	}

	// game and forest are always written as numbers, never null.
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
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
	check := func(where string, m map[string]json.RawMessage) {
		for _, key := range []string{"game", "forest"} {
			v, ok := m[key]
			if !ok || string(v) == "null" {
				t.Fatalf("%s: member %q = %s (present %v), want a number", where, key, v, ok)
			}
		}
	}
	for _, s := range raw.Settlements {
		check("settlement", s)
	}
	for _, snap := range raw.Snapshots {
		for _, s := range snap.Settlements {
			check("snapshot settlement", s)
		}
	}
}

func TestMechanismsListEcologyFirst(t *testing.T) {
	got := Mechanisms()
	wantNames := []string{"ecology", "subsistence", "belief-decay", "information", "census", "migration", "conflict", "settlement-fate"}
	if len(got) != len(wantNames) {
		t.Fatalf("got %d mechanisms, want %d", len(got), len(wantNames))
	}
	for i, m := range got {
		if m.Name != wantNames[i] {
			t.Fatalf("mechanism %d is %q, want %q", i, m.Name, wantNames[i])
		}
	}
	if got[0].Phase != PhaseEcology {
		t.Fatalf("ecology mechanism = %+v, want PhaseEcology", got[0])
	}
	if int(got[0].Phase) != 5 {
		t.Fatalf("ecology phase number = %d, want 5", got[0].Phase)
	}
	if got[0].PhaseName != "ecology" || got[0].Stream != 0 {
		t.Fatalf("ecology mechanism = %+v, want phase name ecology and stream 0", got[0])
	}
	if got[0].Description == "" {
		t.Fatal("ecology mechanism has no description")
	}
	if got[1].Phase != PhaseSubsistence {
		t.Fatalf("subsistence phase = %d, want %d", got[1].Phase, PhaseSubsistence)
	}
	if int(got[1].Phase) != 10 {
		t.Fatalf("subsistence phase number = %d, want 10", got[1].Phase)
	}
	if PhaseEcology.String() != "ecology" {
		t.Fatalf("PhaseEcology.String() = %q, want ecology", PhaseEcology.String())
	}
}

func TestEcologyStocksRegenerateWithNoPressure(t *testing.T) {
	w := ecologyWorld(t)
	cfg := needConfig()
	cfg.MaxSettlements = 1
	cfg.GameHarvestAtCapacity = 0
	cfg.ForestHarvestAtCapacity = 0
	cfg.GameRegeneration = 0.25
	cfg.ForestRegeneration = 0.25
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(eng.settlements) != 1 {
		t.Fatalf("founded %d settlements, want 1", len(eng.settlements))
	}
	cell := eng.sub.Cells[eng.settlements[0].Cell]
	carryGame := clamp01(cell.Fauna)
	carryForest := clamp01(cell.Flora)
	if carryGame <= 0 || carryForest <= 0 {
		t.Fatalf("carrying densities game/forest = %v/%v, want both positive", carryGame, carryForest)
	}
	startGame := 0.2 * carryGame
	startForest := 0.2 * carryForest
	eng.settlements[0].Game = startGame
	eng.settlements[0].Forest = startForest

	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	s := eng.Settlements()[0]
	wantGame := clamp01(startGame + cfg.GameRegeneration*(carryGame-startGame))
	wantForest := clamp01(startForest + cfg.ForestRegeneration*(carryForest-startForest))
	if math.Abs(s.Game-wantGame) > 1e-12 {
		t.Fatalf("game = %v, want %v", s.Game, wantGame)
	}
	if math.Abs(s.Forest-wantForest) > 1e-12 {
		t.Fatalf("forest = %v, want %v", s.Forest, wantForest)
	}
	if !(s.Game > startGame) || !(s.Forest > startForest) {
		t.Fatalf("stocks did not regenerate: game %v -> %v, forest %v -> %v", startGame, s.Game, startForest, s.Forest)
	}
}

func TestEcologyHarvestUnderPressure(t *testing.T) {
	w := ecologyWorld(t)
	cfg := needConfig()
	cfg.MaxSettlements = 1
	cfg.GameRegeneration = 0.2
	cfg.ForestRegeneration = 0.2
	cfg.GameHarvestAtCapacity = 0.8
	cfg.ForestHarvestAtCapacity = 0.8
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(eng.settlements) != 1 {
		t.Fatalf("founded %d settlements, want 1", len(eng.settlements))
	}
	cell := eng.sub.Cells[eng.settlements[0].Cell]
	carryGame := clamp01(cell.Fauna)
	carryForest := clamp01(cell.Flora)

	for step := 0; step < 5; step++ {
		eng.settlements[0].Population = eng.settlements[0].Capacity
		if err := eng.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
		s := eng.Settlements()[0]
		if s.Game < 0 || s.Game > carryGame {
			t.Fatalf("step %d: game %v outside [0, %v]", step, s.Game, carryGame)
		}
		if s.Forest < 0 || s.Forest > carryForest {
			t.Fatalf("step %d: forest %v outside [0, %v]", step, s.Forest, carryForest)
		}
		if s.Game >= carryGame || s.Forest >= carryForest {
			t.Fatalf("step %d: game/forest %v/%v did not fall below carrying %v/%v", step, s.Game, s.Forest, carryGame, carryForest)
		}
	}
}

func TestEcologyDepletionEventsOnTransitionOnly(t *testing.T) {
	cfg := needConfig()
	cfg.MaxSettlements = 1
	cfg.LiteracyRate = 1
	cfg.GameRegeneration = 0
	cfg.ForestRegeneration = 0
	cfg.GameHarvestAtCapacity = 0.8
	cfg.ForestHarvestAtCapacity = 0.8
	cfg.DepletionThreshold = 0.5

	eng, err := New(ecologyWorld(t), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(eng.settlements) != 1 {
		t.Fatalf("founded %d settlements, want 1", len(eng.settlements))
	}
	eng.settlements[0].Population = eng.settlements[0].Capacity

	// Step 1: both stocks cross below threshold * carry from above.
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	gameEvents := eng.QueryEvents(EventQuery{Type: EventOverhunting})
	forestEvents := eng.QueryEvents(EventQuery{Type: EventDeforestation})
	if len(gameEvents) != 1 || len(forestEvents) != 1 {
		t.Fatalf("after first fall: overhunting %d, deforestation %d, want 1 and 1", len(gameEvents), len(forestEvents))
	}
	s := eng.Settlements()[0]
	cell := eng.sub.Cells[s.Cell]
	carryGame := clamp01(cell.Fauna)
	carryForest := clamp01(cell.Flora)
	wantGame := carryGame * (1 - 0.8)
	wantForest := carryForest * (1 - 0.8)

	checkDepletion := func(ev Event, typ EventType, stockName, carryName string, stock, carry, share float64) {
		t.Helper()
		if ev.Type != typ {
			t.Fatalf("event type = %q, want %q", ev.Type, typ)
		}
		if len(ev.Subjects) != 1 || ev.Subjects[0] != s.ID {
			t.Fatalf("%s subjects = %v, want [%s]", typ, ev.Subjects, s.ID)
		}
		if ev.Importance != 0.5 || ev.Evidence != Derived || !ev.Recorded {
			t.Fatalf("%s importance=%v evidence=%v recorded=%v, want 0.5, derived, true", typ, ev.Importance, ev.Evidence, ev.Recorded)
		}
		if ev.Before != nil {
			t.Fatalf("%s has before fields %+v, want none", typ, ev.Before)
		}
		wantFields := []string{stockName, carryName, "harvest_share"}
		if len(ev.After) != len(wantFields) {
			t.Fatalf("%s after = %+v, want %v", typ, ev.After, wantFields)
		}
		for i, name := range wantFields {
			if ev.After[i].Name != name {
				t.Fatalf("%s after field %d = %q, want %q", typ, i, ev.After[i].Name, name)
			}
		}
		if math.Abs(ev.After[0].Value-stock) > 1e-12 {
			t.Fatalf("%s %s = %v, want %v", typ, stockName, ev.After[0].Value, stock)
		}
		if math.Abs(ev.After[1].Value-carry) > 1e-12 {
			t.Fatalf("%s %s = %v, want %v", typ, carryName, ev.After[1].Value, carry)
		}
		if math.Abs(ev.After[2].Value-share) > 1e-12 {
			t.Fatalf("%s harvest_share = %v, want %v", typ, ev.After[2].Value, share)
		}
		for _, key := range []string{"settlement", stockName, carryName, "harvest_share"} {
			if _, ok := ev.Detail[key]; !ok {
				t.Fatalf("%s detail missing %q: %+v", typ, key, ev.Detail)
			}
		}
		if ev.Detail["settlement"] != s.ID {
			t.Fatalf("%s detail settlement = %q, want %q", typ, ev.Detail["settlement"], s.ID)
		}
	}
	checkDepletion(gameEvents[0], EventOverhunting, "game", "carry_game", wantGame, carryGame, 0.8)
	checkDepletion(forestEvents[0], EventDeforestation, "forest", "carry_forest", wantForest, carryForest, 0.8)
	if gameEvents[0].Reason != "game stock fell below DepletionThreshold of its carrying density" {
		t.Fatalf("overhunting reason = %q", gameEvents[0].Reason)
	}
	if forestEvents[0].Reason != "forest stock fell below DepletionThreshold of its carrying density" {
		t.Fatalf("deforestation reason = %q", forestEvents[0].Reason)
	}

	// The ecology phase runs before subsistence, so its events precede the
	// settlement's subsistence events in the same step.
	stepEvents := eng.QueryEvents(EventQuery{From: eng.Now(), To: eng.Now()})
	if len(stepEvents) < 2 || stepEvents[0].Type != EventOverhunting || stepEvents[1].Type != EventDeforestation {
		t.Fatalf("step %d events start with %+v, want overhunting then deforestation", eng.Now(), stepEvents)
	}

	// Consecutive depleted steps must not repeat the events.
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if n := len(eng.QueryEvents(EventQuery{Type: EventOverhunting})); n != 1 {
		t.Fatalf("overhunting events after consecutive depleted step = %d, want 1", n)
	}
	if n := len(eng.QueryEvents(EventQuery{Type: EventDeforestation})); n != 1 {
		t.Fatalf("deforestation events after consecutive depleted step = %d, want 1", n)
	}

	// Recover above the threshold through the mechanism (no harvest, full
	// regeneration), then fall again: both events repeat.
	eng.cfg.GameHarvestAtCapacity = 0
	eng.cfg.ForestHarvestAtCapacity = 0
	eng.cfg.GameRegeneration = 1
	eng.cfg.ForestRegeneration = 1
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	s = eng.Settlements()[0]
	if !(s.Game >= carryGame*cfg.DepletionThreshold) || !(s.Forest >= carryForest*cfg.DepletionThreshold) {
		t.Fatalf("stocks did not recover above threshold: game=%v forest=%v", s.Game, s.Forest)
	}
	eng.cfg.GameHarvestAtCapacity = cfg.GameHarvestAtCapacity
	eng.cfg.ForestHarvestAtCapacity = cfg.ForestHarvestAtCapacity
	eng.cfg.GameRegeneration = 0
	eng.cfg.ForestRegeneration = 0
	eng.settlements[0].Population = eng.settlements[0].Capacity
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if n := len(eng.QueryEvents(EventQuery{Type: EventOverhunting})); n != 2 {
		t.Fatalf("overhunting events after recovery and second fall = %d, want 2", n)
	}
	if n := len(eng.QueryEvents(EventQuery{Type: EventDeforestation})); n != 2 {
		t.Fatalf("deforestation events after recovery and second fall = %d, want 2", n)
	}

	// Non-literate settlements do not record the events.
	nonLitCfg := cfg
	nonLitCfg.LiteracyRate = 0
	nonLit, err := New(ecologyWorld(t), nonLitCfg)
	if err != nil {
		t.Fatal(err)
	}
	nonLit.settlements[0].Population = nonLit.settlements[0].Capacity
	if err := nonLit.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	evs := nonLit.QueryEvents(EventQuery{Type: EventOverhunting})
	if len(evs) != 1 {
		t.Fatalf("non-literate overhunting events = %d, want 1", len(evs))
	}
	if evs[0].Recorded {
		t.Fatal("a non-literate settlement recorded an overhunting event")
	}
}

func TestGameYieldFeedsFoodProductionAndPopulation(t *testing.T) {
	w := ecologyWorld(t)
	base := needConfig()
	base.MaxSettlements = 1
	base.HarvestMean = 1
	base.HarvestStdDev = 0
	base.YieldPerCapita = 0.8
	base.StorageYears = 10
	base.ScarcityMortality = 0
	base.GameHarvestAtCapacity = 0
	base.ForestHarvestAtCapacity = 0

	lowCfg := base
	lowCfg.GameYieldPerCapita = 0
	highCfg := base
	highCfg.GameYieldPerCapita = 0.8

	low, err := New(w, lowCfg)
	if err != nil {
		t.Fatal(err)
	}
	high, err := New(w, highCfg)
	if err != nil {
		t.Fatal(err)
	}
	if low.settlements[0].Population != high.settlements[0].Population {
		t.Fatalf("initial populations differ: %v vs %v", low.settlements[0].Population, high.settlements[0].Population)
	}
	pop0 := low.settlements[0].Population
	zeroStocks(low)
	zeroStocks(high)
	if err := low.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if err := high.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}

	lowS := low.Settlements()[0]
	highS := high.Settlements()[0]
	if lowS.Population >= pop0 {
		t.Fatalf("low game yield population %v did not fall below initial %v", lowS.Population, pop0)
	}
	if !(highS.Population > lowS.Population) {
		t.Fatalf("high game yield population %v is not above low yield %v", highS.Population, lowS.Population)
	}
	lowFood := stockOf(t, lowS, ResourceFood)
	highFood := stockOf(t, highS, ResourceFood)
	if lowFood != 0 {
		t.Fatalf("low game yield food stock = %v, want 0 after shortfall", lowFood)
	}
	if !(highFood > 0) {
		t.Fatalf("high game yield food stock = %v, want > 0", highFood)
	}
	// Low production is visible on its food scarcity event; high production
	// is the stock left plus the demand consumed.
	lowScarcity := low.QueryEvents(EventQuery{Type: EventScarcity})
	lowProd := math.NaN()
	for _, ev := range lowScarcity {
		if ev.Detail["resource"] == string(ResourceFood) {
			lowProd, _ = fieldValue(ev.After, "production")
		}
	}
	if math.IsNaN(lowProd) {
		t.Fatal("low game yield run has no food scarcity event with production")
	}
	highProd := highFood + highS.Population*highCfg.ConsumptionPerCapita
	if math.Abs(lowProd-pop0*highCfg.YieldPerCapita) > 1e-9 {
		t.Fatalf("low food production = %v, want %v", lowProd, pop0*highCfg.YieldPerCapita)
	}
	if !(highProd > lowProd) {
		t.Fatalf("high food production %v is not above low %v", highProd, lowProd)
	}
}

func TestLowerForestFeedsFuelProductionAndScarcity(t *testing.T) {
	w := ecologyWorld(t)
	cfg := needConfig()
	cfg.MaxSettlements = 1
	cfg.YieldPerCapita = 2
	cfg.WaterYieldPerCapita = 3
	cfg.FuelYieldPerCapita = 1.5
	cfg.StorageYears = 10
	cfg.ScarcityMortality = 0.1
	cfg.GameHarvestAtCapacity = 0
	cfg.ForestHarvestAtCapacity = 0
	cfg.ForestRegeneration = 0

	full, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	low, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	low.settlements[0].Forest = 0
	zeroStocks(full)
	zeroStocks(low)
	pop0 := full.settlements[0].Population
	if err := full.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if err := low.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	fullS := full.Settlements()[0]
	lowS := low.Settlements()[0]
	if n := len(full.QueryEvents(EventQuery{Type: EventScarcity})); n != 0 {
		t.Fatalf("full forest run emitted %d scarcity events, want 0", n)
	}
	lowScarcity := low.QueryEvents(EventQuery{Type: EventScarcity})
	fuelProd := math.NaN()
	fuelEvents := 0
	for _, ev := range lowScarcity {
		if ev.Detail["resource"] != string(ResourceFuel) {
			continue
		}
		fuelEvents++
		fuelProd, _ = fieldValue(ev.After, "production")
	}
	if fuelEvents == 0 {
		t.Fatal("low forest run emitted no fuel scarcity event")
	}
	if stockOf(t, lowS, ResourceFuel) != 0 {
		t.Fatalf("low forest fuel stock = %v, want 0 after shortfall", stockOf(t, lowS, ResourceFuel))
	}
	fullFuel := stockOf(t, fullS, ResourceFuel)
	if !(fullFuel > 0) {
		t.Fatalf("full forest fuel stock = %v, want > 0", fullFuel)
	}
	if math.Abs(fuelProd-pop0*cfg.FuelYieldPerCapita*0.5) > 1e-9 {
		t.Fatalf("low forest fuel production = %v, want %v", fuelProd, pop0*cfg.FuelYieldPerCapita*0.5)
	}
	fullProd := fullFuel + fullS.Population*cfg.FuelConsumptionPerCapita
	if !(fullProd > fuelProd) {
		t.Fatalf("full forest fuel production %v is not above low forest %v", fullProd, fuelProd)
	}
}

func TestLowerEcologyStocksLowerGrowth(t *testing.T) {
	w := ecologyWorld(t)
	cfg := needConfig()
	cfg.MaxSettlements = 1
	cfg.YieldPerCapita = 2
	cfg.WaterYieldPerCapita = 3
	cfg.FuelYieldPerCapita = 3
	cfg.GameYieldPerCapita = 0
	cfg.ScarcityMortality = 0
	cfg.GameRegeneration = 0
	cfg.ForestRegeneration = 0
	cfg.GameHarvestAtCapacity = 0
	cfg.ForestHarvestAtCapacity = 0

	full, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	low, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if full.settlements[0].Population != low.settlements[0].Population {
		t.Fatalf("initial populations differ: %v vs %v", full.settlements[0].Population, low.settlements[0].Population)
	}
	pop0 := full.settlements[0].Population
	low.settlements[0].Game = 0.2
	low.settlements[0].Forest = 0.2
	if err := full.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if err := low.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	fullS := full.Settlements()[0]
	lowS := low.Settlements()[0]
	if fullS.NeedSatisfaction != 1 || lowS.NeedSatisfaction != 1 {
		t.Fatalf("need satisfaction full/low = %v/%v, want 1/1", fullS.NeedSatisfaction, lowS.NeedSatisfaction)
	}
	if !(lowS.Population > pop0) {
		t.Fatalf("low-stock population %v did not grow above initial %v", lowS.Population, pop0)
	}
	if !(lowS.Population < fullS.Population) {
		t.Fatalf("low-stock population %v is not below full-stock %v", lowS.Population, fullS.Population)
	}
	// The effective capacity ratio is 0.2; check growth matches the formula.
	wantLow := pop0 + cfg.GrowthRatePerYear*pop0*(1-pop0/(full.settlements[0].Capacity*0.2))
	if math.Abs(lowS.Population-wantLow) > 1e-9 {
		t.Fatalf("low-stock population = %v, want %v", lowS.Population, wantLow)
	}
}

func TestEcologyDeterminismRoundTripBranchAndSnapshots(t *testing.T) {
	w := ecologyWorld(t)
	cfg := needConfig()
	cfg.GameHarvestAtCapacity = 0.9
	cfg.ForestHarvestAtCapacity = 0.9
	cfg.DepletionThreshold = 0.5

	a, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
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
		if s.Game != want.Game || s.Forest != want.Forest {
			t.Fatalf("settlement %s game/forest = %v/%v after round trip, want %v/%v", s.ID, s.Game, s.Forest, want.Game, want.Forest)
		}
	}

	// Snapshots carry the stock values.
	lastSnap := a.snapshots[len(a.snapshots)-1]
	for i, live := range a.settlements {
		snapS := lastSnap.Settlements[i]
		if snapS.Game != live.Game || snapS.Forest != live.Forest {
			t.Fatalf("snapshot %d game/forest = %v/%v, want live %v/%v", i, snapS.Game, snapS.Forest, live.Game, live.Forest)
		}
	}
	// The founding snapshot carries the initial stocks.
	founding := a.snapshots[0]
	for _, snapS := range founding.Settlements {
		cell := a.sub.Cells[snapS.Cell]
		if snapS.Game != clamp01(cell.Fauna) || snapS.Forest != clamp01(cell.Flora) {
			t.Fatalf("founding snapshot %s game/forest = %v/%v, want %v/%v", snapS.ID, snapS.Game, snapS.Forest, clamp01(cell.Fauna), clamp01(cell.Flora))
		}
	}

	// A branch isolates stock changes from the parent.
	parentBytes, err := a.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	parentGame := a.settlements[0].Game
	parentForest := a.settlements[0].Forest
	branch, err := a.Branch("ecology-branch")
	if err != nil {
		t.Fatal(err)
	}
	branch.settlements[0].Game = 0.123
	branch.settlements[0].Forest = 0.456
	if branch.settlements[0].Game != 0.123 || branch.settlements[0].Forest != 0.456 {
		t.Fatalf("branch stocks = %v/%v, want 0.123/0.456", branch.settlements[0].Game, branch.settlements[0].Forest)
	}
	if err := branch.Advance(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
	parentAfter, err := a.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(parentBytes, parentAfter) {
		t.Fatal("advancing a branch changed the parent")
	}
	if a.settlements[0].Game != parentGame || a.settlements[0].Forest != parentForest {
		t.Fatalf("parent stocks changed to %v/%v, want %v/%v", a.settlements[0].Game, a.settlements[0].Forest, parentGame, parentForest)
	}
	branchS := branch.Settlements()[0]
	if branchS.Game < 0 || branchS.Game > 1 || branchS.Forest < 0 || branchS.Forest > 1 {
		t.Fatalf("branch stocks %v/%v outside [0, 1]", branchS.Game, branchS.Forest)
	}
	branchLastSnap := branch.snapshots[len(branch.snapshots)-1].Settlements[0]
	if branchLastSnap.Game != branchS.Game || branchLastSnap.Forest != branchS.Forest {
		t.Fatalf("branch snapshot stocks = %v/%v, want %v/%v", branchLastSnap.Game, branchLastSnap.Forest, branchS.Game, branchS.Forest)
	}
}

func TestArtifactRejectsBadEcologyStocks(t *testing.T) {
	eng, err := New(ecologyWorld(t), needConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 3); err != nil {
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
	first := func(m map[string]any) map[string]any {
		return m["settlements"].([]any)[0].(map[string]any)
	}
	cases := []struct {
		name   string
		mutate func(m map[string]any)
	}{
		{"game below zero", func(m map[string]any) {
			first(m)["game"] = -0.01
		}},
		{"game above one", func(m map[string]any) {
			first(m)["game"] = 1.01
		}},
		{"forest below zero", func(m map[string]any) {
			first(m)["forest"] = -0.01
		}},
		{"forest above one", func(m map[string]any) {
			first(m)["forest"] = 1.01
		}},
		{"game non-numeric", func(m map[string]any) {
			first(m)["game"] = "NaN"
		}},
		{"snapshot game below zero", func(m map[string]any) {
			snaps := m["snapshots"].([]any)
			st := snaps[0].(map[string]any)["settlements"].([]any)[0].(map[string]any)
			st["game"] = -1
		}},
		{"snapshot forest above one", func(m map[string]any) {
			snaps := m["snapshots"].([]any)
			st := snaps[0].(map[string]any)["settlements"].([]any)[0].(map[string]any)
			st["forest"] = 2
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
