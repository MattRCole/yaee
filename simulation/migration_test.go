// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"testing"
)

// setSettlementState sets a settlement's migration-relevant state directly.
func setSettlementState(e *Engine, id string, pop, capacity, need float64) {
	idx := e.settlementIndex(id)
	if idx < 0 {
		panic("unknown settlement " + id)
	}
	s := &e.settlements[idx]
	s.Population = pop
	s.Capacity = capacity
	s.NeedSatisfaction = need
}

// setTravel replaces the engine's transport graph with directed edges from one
// settlement to the given destinations.
func setTravel(e *Engine, from string, tos ...string) {
	e.travel = nil
	for i, to := range tos {
		e.travel = append(e.travel, TravelEdge{
			From:       from,
			To:         to,
			DistanceKm: float64(100 * (i + 1)),
			TravelDays: i + 1,
		})
	}
}

// migrationEvents returns every migration event in journal order.
func migrationEvents(e *Engine) []Event {
	var out []Event
	for _, ev := range e.Events() {
		if ev.Type == EventMigration {
			out = append(out, ev)
		}
	}
	return out
}

func TestMigrationMovesPeopleBetweenSettlements(t *testing.T) {
	w := smallWorld(t)
	cfg := needConfig()
	cfg.SatelliteRadiusKm = 0
	cfg.MigrationRate = 0.05
	cfg.LiteracyRate = 1

	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(eng.settlements) < 2 {
		t.Fatalf("founded %d settlements, need at least 2", len(eng.settlements))
	}
	for i := range eng.settlements {
		eng.settlements[i].Population = 100
		eng.settlements[i].NeedSatisfaction = 1
	}
	srcID := eng.settlements[0].ID
	dstID := eng.settlements[1].ID
	setSettlementState(eng, srcID, 1000, 2000, 0.5)
	setSettlementState(eng, dstID, 100, 1000, 1)
	cause := eng.emit(Event{Time: 0, Type: EventScarcity, Subjects: []string{srcID}})
	eng.settlements[0].LastScarcity = cause
	setTravel(eng, srcID, dstID)

	migrationMechanism{}.step(eng, 0, Time(365))

	wantMigrants := math.Floor(1000 * cfg.MigrationRate * (1 - 0.5))
	src := eng.settlements[0]
	dst := eng.settlements[1]
	if src.Population != 1000-wantMigrants {
		t.Fatalf("source population = %v, want %v", src.Population, 1000-wantMigrants)
	}
	if dst.Population != 100+wantMigrants {
		t.Fatalf("destination population = %v, want %v", dst.Population, 100+wantMigrants)
	}
	if src.Population+dst.Population != 1100 {
		t.Fatalf("migration did not conserve population: %v + %v != 1100", src.Population, dst.Population)
	}

	evs := migrationEvents(eng)
	if len(evs) != 1 {
		t.Fatalf("migration events = %d, want 1", len(evs))
	}
	ev := evs[0]
	if len(ev.Subjects) != 2 || ev.Subjects[0] != srcID || ev.Subjects[1] != dstID {
		t.Fatalf("migration subjects = %v, want [%s %s]", ev.Subjects, srcID, dstID)
	}
	wantBefore := []Field{
		{Name: "from_population", Value: 1000},
		{Name: "to_population", Value: 100},
	}
	wantAfter := []Field{
		{Name: "from_population", Value: 975},
		{Name: "to_population", Value: 125},
		{Name: "migrants", Value: wantMigrants},
	}
	if len(ev.Before) != len(wantBefore) || len(ev.After) != len(wantAfter) {
		t.Fatalf("migration before/after = %+v/%+v", ev.Before, ev.After)
	}
	for i := range wantBefore {
		if ev.Before[i] != wantBefore[i] {
			t.Fatalf("migration before[%d] = %+v, want %+v", i, ev.Before[i], wantBefore[i])
		}
	}
	for i := range wantAfter {
		if ev.After[i] != wantAfter[i] {
			t.Fatalf("migration after[%d] = %+v, want %+v", i, ev.After[i], wantAfter[i])
		}
	}
	if ev.Cause != cause {
		t.Fatalf("migration cause = %q, want LastScarcity %q", ev.Cause, cause)
	}
	if ev.Reason != "population left a scarce settlement for one with more room" {
		t.Fatalf("migration reason = %q", ev.Reason)
	}
	if ev.Importance != 0.4 || !ev.Recorded || ev.Evidence != Derived {
		t.Fatalf("migration importance=%v recorded=%v evidence=%v, want 0.4, true, derived", ev.Importance, ev.Recorded, ev.Evidence)
	}
	wantDetail := map[string]string{
		"from":                   srcID,
		"to":                     dstID,
		"migrants":               fmt.Sprintf("%.6f", wantMigrants),
		"from_need_satisfaction": "0.500000",
		"to_need_satisfaction":   "1.000000",
	}
	for key, want := range wantDetail {
		if got := ev.Detail[key]; got != want {
			t.Fatalf("migration detail %q = %q, want %q", key, got, want)
		}
	}
	for _, key := range []string{"from", "to", "migrants", "from_need_satisfaction", "to_need_satisfaction"} {
		if _, ok := ev.Detail[key]; !ok {
			t.Fatalf("migration detail missing %q: %+v", key, ev.Detail)
		}
	}

	t.Run("capped by spare capacity and no cause or record", func(t *testing.T) {
		cfg2 := cfg
		cfg2.LiteracyRate = 0
		eng2, err := New(w, cfg2)
		if err != nil {
			t.Fatal(err)
		}
		for i := range eng2.settlements {
			eng2.settlements[i].Population = 100
			eng2.settlements[i].NeedSatisfaction = 1
		}
		src := eng2.settlements[0].ID
		dst := eng2.settlements[1].ID
		setSettlementState(eng2, src, 1000, 2000, 0.5)
		setSettlementState(eng2, dst, 995, 1000, 1) // 5 spare
		eng2.settlements[0].LastScarcity = ""
		setTravel(eng2, src, dst)

		migrationMechanism{}.step(eng2, 0, Time(365))
		if eng2.settlements[0].Population != 995 || eng2.settlements[1].Population != 1000 {
			t.Fatalf("populations = %v/%v, want 995/1000", eng2.settlements[0].Population, eng2.settlements[1].Population)
		}
		evs := migrationEvents(eng2)
		if len(evs) != 1 {
			t.Fatalf("migration events = %d, want 1", len(evs))
		}
		if evs[0].Cause != "" {
			t.Fatalf("migration cause = %q, want empty", evs[0].Cause)
		}
		if evs[0].Recorded {
			t.Fatal("non-literate migration was recorded")
		}
		migrants, _ := fieldValue(evs[0].After, "migrants")
		if migrants != 5 {
			t.Fatalf("migrants = %v, want 5 (capped by spare)", migrants)
		}
	})

	t.Run("recorded when only the destination is literate", func(t *testing.T) {
		eng3, err := New(w, cfg)
		if err != nil {
			t.Fatal(err)
		}
		for i := range eng3.settlements {
			eng3.settlements[i].Population = 100
			eng3.settlements[i].NeedSatisfaction = 1
		}
		if err := eng3.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
		src := eng3.settlements[0].ID
		dst := eng3.settlements[1].ID
		if _, err := endSocietyHoldsOffice(eng3, src, "chronicle", "keeper"); err != nil {
			t.Fatalf("ending source chronicle: %v", err)
		}
		if eng3.isLiterate(src) {
			t.Fatal("source is still literate after ending its keeper relation")
		}
		setSettlementState(eng3, src, 1000, 2000, 0.5)
		setSettlementState(eng3, dst, 100, 1000, 1)
		setTravel(eng3, src, dst)

		migrationMechanism{}.step(eng3, 0, Time(365))
		evs := migrationEvents(eng3)
		if len(evs) != 1 {
			t.Fatalf("migration events = %d, want 1", len(evs))
		}
		if !evs[0].Recorded {
			t.Fatal("migration into a literate destination was not recorded")
		}
	})
}

func TestMigrationSelection(t *testing.T) {
	w := smallWorld(t)
	cfg := needConfig()
	cfg.SatelliteRadiusKm = 0
	cfg.MigrationRate = 0.1

	t.Run("skips equal need and full destinations", func(t *testing.T) {
		eng, err := New(w, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if len(eng.settlements) < 4 {
			t.Fatalf("founded %d settlements, need 4", len(eng.settlements))
		}
		for i := range eng.settlements {
			eng.settlements[i].Population = 100
			eng.settlements[i].NeedSatisfaction = 1
		}
		src := eng.settlements[0].ID
		equalNeed := eng.settlements[1].ID
		full := eng.settlements[2].ID
		valid := eng.settlements[3].ID
		setSettlementState(eng, src, 1000, 2000, 0.4)
		setSettlementState(eng, equalNeed, 100, 5000, 0.4) // not better off
		setSettlementState(eng, full, 1000, 1000, 1)       // no spare
		setSettlementState(eng, valid, 700, 1000, 1)       // spare 300
		setTravel(eng, src, equalNeed, full, valid)

		migrationMechanism{}.step(eng, 0, Time(365))

		wantMigrants := math.Floor(1000 * cfg.MigrationRate * (1 - 0.4))
		if eng.settlements[1].Population != 100 {
			t.Fatalf("equal-need destination population = %v, want 100", eng.settlements[1].Population)
		}
		if eng.settlements[2].Population != 1000 {
			t.Fatalf("full destination population = %v, want 1000", eng.settlements[2].Population)
		}
		if eng.settlements[3].Population != 700+wantMigrants {
			t.Fatalf("valid destination population = %v, want %v", eng.settlements[3].Population, 700+wantMigrants)
		}
		evs := migrationEvents(eng)
		if len(evs) != 1 {
			t.Fatalf("migration events = %d, want 1", len(evs))
		}
		if evs[0].Subjects[1] != valid {
			t.Fatalf("migration destination = %q, want %q", evs[0].Subjects[1], valid)
		}
	})

	t.Run("chooses most spare and breaks ties by lower index", func(t *testing.T) {
		eng, err := New(w, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if len(eng.settlements) < 4 {
			t.Fatalf("founded %d settlements, need 4", len(eng.settlements))
		}
		for i := range eng.settlements {
			eng.settlements[i].Population = 100
			eng.settlements[i].NeedSatisfaction = 1
		}
		src := eng.settlements[0].ID
		spare500 := eng.settlements[1].ID
		spare800a := eng.settlements[2].ID
		spare800b := eng.settlements[3].ID
		setSettlementState(eng, src, 1000, 2000, 0.4)
		setSettlementState(eng, spare500, 500, 1000, 1)
		setSettlementState(eng, spare800a, 200, 1000, 1)
		setSettlementState(eng, spare800b, 200, 1000, 1)
		setTravel(eng, src, spare500, spare800a, spare800b)

		migrationMechanism{}.step(eng, 0, Time(365))

		wantMigrants := math.Floor(1000 * cfg.MigrationRate * (1 - 0.4))
		if eng.settlements[1].Population != 500 {
			t.Fatalf("spare-500 destination population = %v, want 500", eng.settlements[1].Population)
		}
		if eng.settlements[2].Population != 200+wantMigrants {
			t.Fatalf("first spare-800 destination population = %v, want %v", eng.settlements[2].Population, 200+wantMigrants)
		}
		if eng.settlements[3].Population != 200 {
			t.Fatalf("second spare-800 destination population = %v, want 200", eng.settlements[3].Population)
		}
		evs := migrationEvents(eng)
		if len(evs) != 1 {
			t.Fatalf("migration events = %d, want 1", len(evs))
		}
		if evs[0].Subjects[1] != spare800a {
			t.Fatalf("migration destination = %q, want %q", evs[0].Subjects[1], spare800a)
		}
	})
}

func TestMigrationDoesNotMoveWhenSatisfied(t *testing.T) {
	w := smallWorld(t)
	cfg := needConfig()
	cfg.SatelliteRadiusKm = 0
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := range eng.settlements {
		eng.settlements[i].Population = 500
		eng.settlements[i].Capacity = 1000
		eng.settlements[i].NeedSatisfaction = 1
	}
	if len(eng.settlements) > 1 {
		setTravel(eng, eng.settlements[0].ID, eng.settlements[1].ID)
	}
	before := append([]Settlement(nil), eng.Settlements()...)
	migrationMechanism{}.step(eng, 0, Time(365))
	if evs := migrationEvents(eng); len(evs) != 0 {
		t.Fatalf("emitted %d migration events when every settlement was satisfied, want 0", len(evs))
	}
	after := eng.Settlements()
	for i := range before {
		if before[i].Population != after[i].Population {
			t.Fatalf("settlement %s population changed %v -> %v with all needs satisfied", before[i].ID, before[i].Population, after[i].Population)
		}
	}
}

func TestMigrationSatelliteFounding(t *testing.T) {
	w := smallWorld(t)
	cfg := needConfig()
	cfg.MaxSettlements = 1
	cfg.SatelliteRadiusKm = 20000
	cfg.SatellitePressure = 0.8
	cfg.MigrationRate = 0.05
	cfg.LiteracyRate = 0.5
	cfg.TravelNeighbors = 3

	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(eng.settlements) != 1 {
		t.Fatalf("founded %d settlements, want 1", len(eng.settlements))
	}
	parentID := eng.settlements[0].ID
	srcCell := eng.settlements[0].Cell
	eng.settlements[0].Population = 5000
	eng.settlements[0].NeedSatisfaction = 1

	parentVec := latLonVec(eng.sub.Cells[srcCell].Lat, eng.sub.Cells[srcCell].Lon)
	wantCellIdx := -1
	bestDist := math.Inf(1)
	for ci := range eng.sub.Cells {
		c := &eng.sub.Cells[ci]
		if c.LandFraction <= 0 || c.Capacity <= 0 || c.Capacity < cfg.MinimumCapacity {
			continue
		}
		if c.Index == srcCell {
			continue
		}
		d := greatCircleKm(parentVec, latLonVec(c.Lat, c.Lon), eng.sub.RadiusKm)
		if d > cfg.SatelliteRadiusKm {
			continue
		}
		if wantCellIdx < 0 || d < bestDist {
			wantCellIdx = ci
			bestDist = d
		}
	}
	if wantCellIdx < 0 {
		t.Fatal("test setup has no unoccupied suitable cell within SatelliteRadiusKm")
	}
	targetCell := eng.sub.Cells[wantCellIdx]
	wantSatPop := math.Max(1, math.Floor(targetCell.Capacity*initialPopulationShare))
	parentPopBefore := eng.settlements[0].Population

	migrationMechanism{}.step(eng, 0, Time(365))

	if len(eng.settlements) != 2 {
		t.Fatalf("settlements after founding = %d, want 2", len(eng.settlements))
	}
	if eng.nextSettlement != 2 {
		t.Fatalf("nextSettlement = %d, want 2", eng.nextSettlement)
	}
	if eng.settlements[0].Population != parentPopBefore-wantSatPop {
		t.Fatalf("parent population = %v, want %v", eng.settlements[0].Population, parentPopBefore-wantSatPop)
	}

	sat := eng.settlements[1]
	if sat.ID != "settlement-0002" {
		t.Fatalf("satellite ID = %q, want settlement-0002", sat.ID)
	}
	if sat.Name != settlementName(cfg.Seed, 1) {
		t.Fatalf("satellite name = %q, want %q", sat.Name, settlementName(cfg.Seed, 1))
	}
	if sat.Cell != targetCell.Index || sat.Lat != targetCell.Lat || sat.Lon != targetCell.Lon {
		t.Fatalf("satellite cell = %d (%.6f, %.6f), want %d (%.6f, %.6f)", sat.Cell, sat.Lat, sat.Lon, targetCell.Index, targetCell.Lat, targetCell.Lon)
	}
	if sat.Population != wantSatPop {
		t.Fatalf("satellite population = %v, want %v", sat.Population, wantSatPop)
	}
	if sat.Capacity != targetCell.Capacity {
		t.Fatalf("satellite capacity = %v, want %v", sat.Capacity, targetCell.Capacity)
	}
	if sat.Game != clamp01(targetCell.Fauna) || sat.Forest != clamp01(targetCell.Flora) {
		t.Fatalf("satellite game/forest = %v/%v, want %v/%v", sat.Game, sat.Forest, clamp01(targetCell.Fauna), clamp01(targetCell.Flora))
	}
	if sat.NeedSatisfaction != 1 || sat.Scarcity != nil {
		t.Fatalf("satellite need satisfaction/scarcity = %v/%v, want 1/nil", sat.NeedSatisfaction, sat.Scarcity)
	}
	if sat.Founded != 365 {
		t.Fatalf("satellite founded = %d, want 365", sat.Founded)
	}
	if sat.LastPoorHarvest != "" || sat.LastFamine != "" || sat.LastScarcity != "" {
		t.Fatalf("satellite has Last* fields: %+v", sat)
	}
	wantLiterate := newStream(cfg.Seed, streamFounding, 1, 1).Float64() < cfg.LiteracyRate
	hasChronicle := eng.societyInstitution(sat.ID, "chronicle") != ""
	if hasChronicle != wantLiterate {
		t.Fatalf("satellite has chronicle = %v, want %v (founding stream keyed by index 1, step+1 1)", hasChronicle, wantLiterate)
	}
	if eng.societyInstitution(sat.ID, "council") == "" {
		t.Fatal("satellite has no council institution")
	}
	if got, want := stockOf(t, sat, ResourceFood), wantSatPop*initialFoodYears; got != want {
		t.Fatalf("satellite food = %v, want %v", got, want)
	}
	if got, want := stockOf(t, sat, ResourceWater), wantSatPop*cfg.WaterConsumptionPerCapita; got != want {
		t.Fatalf("satellite water = %v, want %v", got, want)
	}
	if got, want := stockOf(t, sat, ResourceFuel), wantSatPop*cfg.FuelConsumptionPerCapita; got != want {
		t.Fatalf("satellite fuel = %v, want %v", got, want)
	}

	// Entity.
	entityFound := false
	for _, en := range eng.Entities() {
		if en.ID == sat.ID {
			entityFound = true
			if en.Kind != EntitySettlement || en.Name != sat.Name || en.Created != 365 {
				t.Fatalf("satellite entity = %+v", en)
			}
		}
	}
	if !entityFound {
		t.Fatal("no entity for the satellite settlement")
	}

	// Founding belief.
	b, ok := eng.Belief(sat.ID, PropositionPopulation)
	if !ok {
		t.Fatal("no population belief for the satellite")
	}
	if b.Numeric != math.Round(wantSatPop) || b.Confidence != 0.9 || b.Source != BeliefSourceFounding || b.AsOf != 365 {
		t.Fatalf("satellite belief = %+v, want numeric %v confidence 0.9 source founding as_of 365", b, math.Round(wantSatPop))
	}

	// Event.
	var foundEvent *Event
	foundEvents := 0
	for _, ev := range eng.Events() {
		if ev.Type == EventSettlementFounded && ev.Time == 365 {
			foundEvents++
			e := ev
			foundEvent = &e
		}
	}
	if foundEvents != 1 || foundEvent == nil {
		t.Fatalf("settlement_founded events at day 365 = %d, want 1", foundEvents)
	}
	ev := *foundEvent
	if len(ev.Subjects) != 1 || ev.Subjects[0] != sat.ID {
		t.Fatalf("satellite founding subjects = %v, want [%s]", ev.Subjects, sat.ID)
	}
	if len(ev.After) != 2 || ev.After[0] != (Field{Name: "population", Value: wantSatPop}) || ev.After[1] != (Field{Name: "capacity", Value: targetCell.Capacity}) {
		t.Fatalf("satellite founding after = %+v", ev.After)
	}
	if ev.Cause != "" || ev.Reason != "population pressure founds a satellite settlement" || ev.Importance != 0.3 || ev.Evidence != Derived {
		t.Fatalf("satellite founding event = %+v", ev)
	}
	if ev.Recorded != (wantLiterate && 0.3 >= recordImportance) {
		t.Fatalf("satellite founding recorded = %v, want %v", ev.Recorded, wantLiterate && 0.3 >= recordImportance)
	}
	wantEventDetail := map[string]string{
		"name":     sat.Name,
		"cell":     fmt.Sprintf("%d", targetCell.Index),
		"literate": fmt.Sprintf("%t", wantLiterate),
		"council":  eng.societyInstitution(sat.ID, "council"),
		"lat_deg":  fmt.Sprintf("%.6f", targetCell.Lat),
		"lon_deg":  fmt.Sprintf("%.6f", targetCell.Lon),
		"source":   "satellite",
		"parent":   parentID,
	}
	if wantLiterate {
		wantEventDetail["chronicle"] = eng.societyInstitution(sat.ID, "chronicle")
	}
	for key, want := range wantEventDetail {
		if got := ev.Detail[key]; got != want {
			t.Fatalf("satellite founding detail %q = %q, want %q", key, got, want)
		}
	}

	// The transport graph includes the new settlement.
	edges := eng.TravelEdges()
	wantEdges := buildTravelGraph(eng.settlements, eng.sub.RadiusKm, cfg)
	if len(edges) != len(wantEdges) {
		t.Fatalf("travel edges = %d, want %d", len(edges), len(wantEdges))
	}
	sawEdge := false
	for _, edge := range edges {
		if edge.From == sat.ID || edge.To == sat.ID {
			sawEdge = true
		}
	}
	if !sawEdge {
		t.Fatalf("travel edges do not include the satellite %s: %+v", sat.ID, edges)
	}
}

func TestSatelliteFoundingGuards(t *testing.T) {
	w := smallWorld(t)

	newParent := func(t *testing.T) *Engine {
		t.Helper()
		cfg := needConfig()
		cfg.MaxSettlements = 1
		cfg.SatelliteRadiusKm = 20000
		cfg.SatellitePressure = 0.8
		eng, err := New(w, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if len(eng.settlements) != 1 {
			t.Fatalf("founded %d settlements, want 1", len(eng.settlements))
		}
		eng.settlements[0].Population = 5000
		eng.settlements[0].NeedSatisfaction = 1
		return eng
	}

	cases := []struct {
		name   string
		mutate func(e *Engine)
	}{
		{"radius zero", func(e *Engine) { e.cfg.SatelliteRadiusKm = 0 }},
		{"parent unsatisfied", func(e *Engine) { e.settlements[0].NeedSatisfaction = 0.5 }},
		{"below pressure", func(e *Engine) { e.settlements[0].Population = 1 }},
		{"too few people", func(e *Engine) {
			e.settlements[0].Capacity = 1
			e.settlements[0].Population = 1
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			eng := newParent(t)
			tc.mutate(eng)
			before := len(eng.settlements)
			migrationMechanism{}.step(eng, 0, Time(365))
			if len(eng.settlements) != before {
				t.Fatalf("settlements = %d, want %d", len(eng.settlements), before)
			}
			for _, ev := range eng.Events() {
				if ev.Type == EventSettlementFounded && ev.Time == 365 {
					t.Fatalf("unexpected satellite founding event: %+v", ev)
				}
			}
		})
	}

	t.Run("all suitable cells occupied", func(t *testing.T) {
		cfg := needConfig()
		cfg.MaxSettlements = 0
		cfg.SatelliteRadiusKm = 20000
		cfg.SatellitePressure = 0.8
		eng, err := New(w, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if len(eng.settlements) < 2 {
			t.Fatalf("founded %d settlements, want the world's suitable cells occupied", len(eng.settlements))
		}
		for i := range eng.settlements {
			eng.settlements[i].NeedSatisfaction = 1
		}
		eng.settlements[0].Population = eng.settlements[0].Capacity * 2
		before := len(eng.settlements)
		migrationMechanism{}.step(eng, 0, Time(365))
		if len(eng.settlements) != before {
			t.Fatalf("settlements = %d, want %d when every suitable cell is occupied", len(eng.settlements), before)
		}
		for _, ev := range eng.Events() {
			if ev.Type == EventSettlementFounded && ev.Time == 365 {
				t.Fatalf("unexpected satellite founding event with every suitable cell occupied: %+v", ev)
			}
		}
	})
}

// satelliteRunConfig makes a satisfied parent with population at capacity found
// satellites on successive steps of the tiny test world.
func satelliteRunConfig() Config {
	cfg := needConfig()
	cfg.MaxSettlements = 1
	cfg.SatelliteRadiusKm = 20000
	cfg.SatellitePressure = 0.1
	cfg.MigrationRate = 0.05
	cfg.TravelNeighbors = 3
	cfg.LiteracyRate = 0.5
	return cfg
}

func TestMigrationDeterminismRoundTripAndSnapshots(t *testing.T) {
	w := wetWorld(t)
	cfg := satelliteRunConfig()

	a, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.settlements) != 1 || len(b.settlements) != 1 {
		t.Fatalf("initial settlements = %d/%d, want 1/1", len(a.settlements), len(b.settlements))
	}
	a.settlements[0].Population = a.settlements[0].Capacity
	b.settlements[0].Population = b.settlements[0].Capacity

	if err := a.Advance(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
	if err := b.Advance(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
	if len(a.settlements) < 2 {
		t.Fatalf("no satellite was founded in 3 steps (%d settlements)", len(a.settlements))
	}
	if len(a.snapshots) != 4 {
		t.Fatalf("snapshots = %d, want 4", len(a.snapshots))
	}
	if len(a.snapshots[0].Settlements) != 1 {
		t.Fatalf("time-0 snapshot has %d settlements, want 1", len(a.snapshots[0].Settlements))
	}
	lastSnap := a.snapshots[len(a.snapshots)-1]
	if len(lastSnap.Settlements) != len(a.settlements) {
		t.Fatalf("last snapshot has %d settlements, want %d", len(lastSnap.Settlements), len(a.settlements))
	}
	for i, s := range a.Settlements() {
		if want := fmt.Sprintf("settlement-%04d", i+1); s.ID != want {
			t.Fatalf("settlement %d is %q, want %q", i, s.ID, want)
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
		t.Fatal("two identical satellite-founding runs produced different artifact bytes")
	}

	// next_settlement in the artifact matches the settlement list.
	var raw struct {
		NextSettlement int `json:"next_settlement"`
	}
	if err := json.Unmarshal(ab, &raw); err != nil {
		t.Fatal(err)
	}
	if raw.NextSettlement != len(a.settlements) {
		t.Fatalf("next_settlement = %d, want %d", raw.NextSettlement, len(a.settlements))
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
		t.Fatal("artifact did not round-trip byte for byte after satellite founding")
	}
	if len(loaded.settlements) != len(a.settlements) {
		t.Fatalf("loaded %d settlements, want %d", len(loaded.settlements), len(a.settlements))
	}
	newID := a.settlements[len(a.settlements)-1].ID
	foundEntity := false
	for _, en := range loaded.Entities() {
		if en.ID == newID {
			foundEntity = true
		}
	}
	if !foundEntity {
		t.Fatalf("satellite entity %s missing after round trip", newID)
	}
	if _, ok := loaded.Belief(newID, PropositionPopulation); !ok {
		t.Fatalf("satellite belief for %s missing after round trip", newID)
	}
	edges := loaded.TravelEdges()
	if len(edges) != len(a.TravelEdges()) {
		t.Fatalf("travel edges after round trip = %d, want %d", len(edges), len(a.TravelEdges()))
	}
	foundEdge := false
	for _, edge := range edges {
		if edge.From == newID || edge.To == newID {
			foundEdge = true
		}
	}
	if !foundEdge {
		t.Fatalf("travel edges after round trip do not include satellite %s", newID)
	}
}

func TestLastScarcityTracksScarcityEvents(t *testing.T) {
	w := dryWorld(t)
	cfg := needConfig()
	cfg.SatelliteRadiusKm = 0
	cfg.ScarcityMortality = 0
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(eng.settlements) == 0 {
		t.Fatal("no settlements founded")
	}
	zeroStocks(eng)
	// Before any step, the field is empty and omitted from JSON.
	data0, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	var raw0 struct {
		Settlements []map[string]json.RawMessage `json:"settlements"`
	}
	if err := json.Unmarshal(data0, &raw0); err != nil {
		t.Fatal(err)
	}
	for i, m := range raw0.Settlements {
		if _, ok := m["last_scarcity_event"]; ok {
			t.Fatalf("settlement %d has last_scarcity_event before any scarcity", i)
		}
	}

	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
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
	for i, s := range eng.Settlements() {
		last := EventID("")
		for _, ev := range eng.QueryEvents(EventQuery{Type: EventScarcity, Subject: s.ID}) {
			last = ev.ID
		}
		if last == "" {
			t.Fatalf("settlement %s emitted no scarcity event in the dry world", s.ID)
		}
		if s.LastScarcity != last {
			t.Fatalf("settlement %s LastScarcity = %q, want the last scarcity event %q", s.ID, s.LastScarcity, last)
		}
		var got string
		if err := json.Unmarshal(raw.Settlements[i]["last_scarcity_event"], &got); err != nil {
			t.Fatalf("settlement %s JSON last_scarcity_event: %v", s.ID, err)
		}
		if EventID(got) != last {
			t.Fatalf("settlement %s JSON last_scarcity_event = %q, want %q", s.ID, got, last)
		}
		// The snapshot at day 365 carries the field too.
		snapSettlements := raw.Snapshots[len(raw.Snapshots)-1].Settlements
		if err := json.Unmarshal(snapSettlements[i]["last_scarcity_event"], &got); err != nil {
			t.Fatalf("snapshot settlement %s JSON last_scarcity_event: %v", s.ID, err)
		}
		if EventID(got) != last {
			t.Fatalf("snapshot settlement %s JSON last_scarcity_event = %q, want %q", s.ID, got, last)
		}
	}
}
