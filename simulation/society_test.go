// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"testing"
)

func TestFoundingSocietyChains(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.LiteracyRate = 0.5
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}

	entities := map[string]Entity{}
	for _, en := range eng.Entities() {
		entities[en.ID] = en
	}
	relations := eng.Relations()

	founded := map[string]Event{}
	for _, ev := range eng.Events() {
		if ev.Type == EventSettlementFounded {
			founded[ev.Subjects[0]] = ev
		}
	}

	literateCount := 0
	nonLiterateCount := 0
	for k, s := range eng.Settlements() {
		wantLiterate := newStream(cfg.Seed, streamFounding, uint64(k), 0).Float64() < cfg.LiteracyRate
		if eng.isLiterate(s.ID) != wantLiterate {
			t.Fatalf("settlement %s isLiterate = %v, want seeded draw %v", s.ID, eng.isLiterate(s.ID), wantLiterate)
		}
		if wantLiterate {
			literateCount++
		} else {
			nonLiterateCount++
		}

		// Council chain.
		council, speakerOffice, speaker, ok := eng.speakerAt(s.ID)
		if !ok {
			t.Fatalf("settlement %s has no speaker chain", s.ID)
		}
		if entities[council].Kind != EntityInstitution || entities[council].Name != "Council of "+s.Name || entities[council].Attributes["role"] != "council" {
			t.Fatalf("council entity = %+v", entities[council])
		}
		if entities[speakerOffice].Kind != EntityOffice || entities[speakerOffice].Name != "Speaker of "+s.Name || entities[speakerOffice].Attributes["role"] != "speaker" {
			t.Fatalf("speaker office = %+v", entities[speakerOffice])
		}
		if entities[speaker].Kind != EntityPerson || entities[speaker].Attributes["role"] != "speaker" {
			t.Fatalf("speaker person = %+v", entities[speaker])
		}
		if entities[speaker].Name == "" {
			t.Fatalf("speaker person %s has no name", speaker)
		}
		for _, e := range []Entity{entities[council], entities[speakerOffice], entities[speaker]} {
			if e.Created != 0 {
				t.Fatalf("society entity %+v created at %d, want 0", e, e.Created)
			}
		}
		checkSocietyRelation := func(kind, from, to string) {
			t.Helper()
			found := false
			for _, r := range relations {
				if r.Kind == kind && r.From == from && r.To == to {
					found = true
					if r.Since != 0 || r.Until != 0 || r.Strength != 1 {
						t.Fatalf("relation %s %s->%s = %+v, want Since 0 Until 0 Strength 1", kind, from, to, r)
					}
				}
			}
			if !found {
				t.Fatalf("missing relation %s %s->%s", kind, from, to)
			}
		}
		checkSocietyRelation(RelationHoldsOffice, speaker, speakerOffice)
		checkSocietyRelation(RelationOfficeOf, speakerOffice, council)
		checkSocietyRelation(RelationLocatedAt, council, s.ID)

		// Chronicle chain.
		chronicle, keeperOffice, keeper, ok := eng.chronicleAt(s.ID)
		if ok != wantLiterate {
			t.Fatalf("settlement %s chronicleAt ok = %v, want %v", s.ID, ok, wantLiterate)
		}
		if wantLiterate {
			if entities[chronicle].Kind != EntityInstitution || entities[chronicle].Name != "Chronicle of "+s.Name || entities[chronicle].Attributes["role"] != "chronicle" {
				t.Fatalf("chronicle entity = %+v", entities[chronicle])
			}
			if entities[keeperOffice].Kind != EntityOffice || entities[keeperOffice].Name != "Keeper of the "+s.Name+" Chronicle" || entities[keeperOffice].Attributes["role"] != "keeper" {
				t.Fatalf("keeper office = %+v", entities[keeperOffice])
			}
			if entities[keeper].Kind != EntityPerson || entities[keeper].Attributes["role"] != "keeper" || entities[keeper].Name == "" {
				t.Fatalf("keeper person = %+v", entities[keeper])
			}
			checkSocietyRelation(RelationHoldsOffice, keeper, keeperOffice)
			checkSocietyRelation(RelationOfficeOf, keeperOffice, chronicle)
			checkSocietyRelation(RelationLocatedAt, chronicle, s.ID)
		}

		// The founding event carries the institution IDs and the literacy flag.
		ev, ok := founded[s.ID]
		if !ok {
			t.Fatalf("no settlement_founded event for %s", s.ID)
		}
		if ev.Detail["literate"] != fmt.Sprintf("%t", wantLiterate) {
			t.Fatalf("founding detail literate = %q, want %q", ev.Detail["literate"], fmt.Sprintf("%t", wantLiterate))
		}
		if ev.Detail["council"] != council {
			t.Fatalf("founding detail council = %q, want %q", ev.Detail["council"], council)
		}
		gotChronicle, hasChronicle := ev.Detail["chronicle"]
		if wantLiterate {
			if !hasChronicle || gotChronicle != chronicle {
				t.Fatalf("founding detail chronicle = %q (present %v), want %q", gotChronicle, hasChronicle, chronicle)
			}
		} else if hasChronicle {
			t.Fatalf("non-literate founding detail has chronicle %q", gotChronicle)
		}
		if ev.Recorded != wantLiterate {
			t.Fatalf("founding %s recorded = %v, want %v", s.ID, ev.Recorded, wantLiterate)
		}
		if ev.Recorded && ev.Author != chronicle {
			t.Fatalf("founding %s author = %q, want chronicle %q", s.ID, ev.Author, chronicle)
		}
	}

	if cfg.MaxSettlements >= 2 && (literateCount == 0 || nonLiterateCount == 0) {
		t.Fatalf("seeded draw gave %d literate and %d non-literate settlements; want both for this test", literateCount, nonLiterateCount)
	}

	// Entity and relation IDs are deterministic across two constructions.
	eng2, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i, en := range eng.Entities() {
		if en2 := eng2.Entities()[i]; en.ID != en2.ID || en.Kind != en2.Kind || en.Name != en2.Name {
			t.Fatalf("entity %d differs: %+v vs %+v", i, en, en2)
		}
	}
	for i, r := range eng.Relations() {
		if r2 := eng2.Relations()[i]; r.ID != r2.ID || r.Kind != r2.Kind || r.From != r2.From || r.To != r2.To {
			t.Fatalf("relation %d differs: %+v vs %+v", i, r, r2)
		}
	}
}

func TestSocietyChainEndingHoldsOffice(t *testing.T) {
	w := smallWorld(t)
	cfg := needConfig()
	cfg.LiteracyRate = 1
	cfg.MigrationRate = 0
	cfg.SatelliteRadiusKm = 0
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	id := eng.Settlements()[0].ID
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	now := eng.Now()
	if now == 0 {
		t.Fatal("clock did not advance")
	}

	chronicle, keeperOffice, keeper, ok := eng.chronicleAt(id)
	if !ok {
		t.Fatal("literate settlement has no chronicle chain")
	}
	if chronicle == "" || keeperOffice == "" || keeper == "" {
		t.Fatalf("incomplete chronicle chain: %q %q %q", chronicle, keeperOffice, keeper)
	}
	council, speakerOffice, speaker, ok := eng.speakerAt(id)
	if !ok || council == "" || speakerOffice == "" || speaker == "" {
		t.Fatalf("incomplete council chain: %q %q %q (ok %v)", council, speakerOffice, speaker, ok)
	}

	// Ending the keeper's holds_office relation breaks the chronicle chain but
	// not the council chain.
	ended, err := endSocietyHoldsOffice(eng, id, "chronicle", "keeper")
	if err != nil {
		t.Fatal(err)
	}
	if ended.Until != now {
		t.Fatalf("ended keeper relation Until = %d, want %d", ended.Until, now)
	}
	if _, _, _, ok := eng.chronicleAt(id); ok {
		t.Fatal("chronicleAt still succeeds after the keeper's holds_office ended")
	}
	if eng.isLiterate(id) {
		t.Fatal("isLiterate is true after the keeper's holds_office ended")
	}
	if _, _, _, ok := eng.speakerAt(id); !ok {
		t.Fatal("ending the keeper relation broke the speaker chain")
	}

	// Ending the speaker's holds_office relation breaks the council chain.
	endedSpeaker, err := endSocietyHoldsOffice(eng, id, "council", "speaker")
	if err != nil {
		t.Fatal(err)
	}
	if endedSpeaker.Until != now {
		t.Fatalf("ended speaker relation Until = %d, want %d", endedSpeaker.Until, now)
	}
	if _, _, _, ok := eng.speakerAt(id); ok {
		t.Fatal("speakerAt still succeeds after the speaker's holds_office ended")
	}
}

func TestCensusUsesChronicleChainAndAuthor(t *testing.T) {
	w := wetWorld(t)
	cfg := needConfig()
	cfg.LiteracyRate = 1
	cfg.CensusYears = 5
	cfg.MigrationRate = 0
	cfg.SatelliteRadiusKm = 0
	cfg.RaidChance = 0
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 10); err != nil {
		t.Fatal(err)
	}

	censuses := eng.QueryEvents(EventQuery{Type: EventCensus})
	if len(censuses) == 0 {
		t.Fatal("no census events")
	}
	recordsByEvent := map[EventID]Record{}
	for _, rec := range eng.Records() {
		recordsByEvent[rec.EventID] = rec
	}
	for _, ev := range censuses {
		subject := ev.Subjects[0]
		inst, office, holder, ok := eng.chronicleAt(subject)
		if !ok {
			t.Fatalf("census for %s but no active chronicle chain", subject)
		}
		if !ev.Recorded {
			t.Fatalf("census %s recorded = false", ev.ID)
		}
		if ev.Author != inst {
			t.Fatalf("census %s author = %q, want chronicle %q", ev.ID, ev.Author, inst)
		}
		if ev.Detail["settlement"] != subject || ev.Detail["institution"] != inst || ev.Detail["office"] != office || ev.Detail["holder"] != holder {
			t.Fatalf("census %s detail = %+v, want settlement/institution/office/holder", ev.ID, ev.Detail)
		}
		rec, ok := recordsByEvent[ev.ID]
		if !ok {
			t.Fatalf("census %s has no automatic record", ev.ID)
		}
		if rec.Author != inst || rec.Medium != "chronicle" {
			t.Fatalf("census record = %+v, want author %q medium chronicle", rec, inst)
		}
	}
	// Each initial settlement has two censuses in ten years with CensusYears 5.
	if got, want := len(censuses), 2*len(eng.Settlements()); got != want {
		t.Fatalf("census events = %d, want %d", got, want)
	}
}

func TestEndingKeeperStopsCensusAndRecords(t *testing.T) {
	w := wetWorld(t)
	cfg := needConfig()
	cfg.LiteracyRate = 1
	cfg.CensusYears = 5
	cfg.MigrationRate = 0
	cfg.SatelliteRadiusKm = 0
	cfg.RaidChance = 0
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	now := eng.Now()
	targetID := eng.Settlements()[0].ID
	if _, err := endSocietyHoldsOffice(eng, targetID, "chronicle", "keeper"); err != nil {
		t.Fatal(err)
	}
	// Snapshot the population belief of the now non-literate settlement.
	frozen, ok := eng.Belief(targetID, PropositionPopulation)
	if !ok {
		t.Fatalf("no population belief for %s", targetID)
	}

	// Force a subsistence event for the ended settlement: lower its food
	// stock and the harvest yield for one step, then restore the yield so the
	// other settlements stay healthy and keep holding censuses.
	targetIdx := eng.settlementIndex(targetID)
	setStock(eng, targetIdx, ResourceFood, 0)
	eng.cfg.YieldPerCapita = 0.5
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	eng.cfg.YieldPerCapita = 1.5
	if err := eng.Advance(context.Background(), 29); err != nil {
		t.Fatal(err)
	}

	// No census for the ended settlement after the end; other settlements
	// still hold censuses.
	targetCensusesAfter := 0
	otherCensusesAfter := 0
	targetEventsAfter := 0
	for _, ev := range eng.Events() {
		if ev.Time <= now {
			continue
		}
		if ev.Type == EventCensus && ev.Subjects[0] == targetID {
			targetCensusesAfter++
		}
		if ev.Type == EventCensus && ev.Subjects[0] != targetID {
			otherCensusesAfter++
		}
		if hasSubject(ev, targetID) && ev.Type != EventRelationEnded {
			targetEventsAfter++
			if ev.Recorded {
				t.Fatalf("event %s (%s) for %s after its chronicle ended is recorded", ev.ID, ev.Type, targetID)
			}
			if ev.Author != "" {
				t.Fatalf("event %s (%s) for %s after its chronicle ended has author %q", ev.ID, ev.Type, targetID, ev.Author)
			}
		}
	}
	if targetCensusesAfter != 0 {
		t.Fatalf("ended settlement had %d censuses after the end, want 0", targetCensusesAfter)
	}
	if otherCensusesAfter == 0 {
		t.Fatal("other literate settlements stopped holding censuses")
	}
	if targetEventsAfter == 0 {
		t.Fatal("test run produced no events for the ended settlement after the end")
	}

	// The population belief stayed frozen and is queryable as stale / record
	// gap. (If the settlement was abandoned, the belief is still the old one.)
	after, ok := eng.Belief(targetID, PropositionPopulation)
	if !ok {
		t.Fatalf("population belief for %s vanished", targetID)
	}
	if after.AsOf != frozen.AsOf || after.Numeric != frozen.Numeric {
		t.Fatalf("population belief changed from %+v to %+v after chronicle ended", frozen, after)
	}
	beliefFact, err := eng.Query(FactQuery{Subject: targetID, Property: PropertyPopulation, View: ViewBelief})
	if err != nil {
		t.Fatal(err)
	}
	if beliefFact.Facts[0].Value != frozen.Numeric || beliefFact.Facts[0].AsOf != frozen.AsOf {
		t.Fatalf("belief fact = %+v, want frozen numeric %v as of %d", beliefFact.Facts[0], frozen.Numeric, frozen.AsOf)
	}
	recordFact, err := eng.Query(FactQuery{Subject: targetID, Property: PropertyPopulation, View: ViewRecord})
	if err != nil {
		t.Fatal(err)
	}
	if recordFact.Facts[0].Gap == "" {
		t.Fatalf("record fact = %+v, want a gap for the ended chronicle", recordFact.Facts[0])
	}

	// A branch's ending does not leak to its parent (and vice versa).
	parent, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := parent.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	parentID := parent.Settlements()[0].ID
	branch, err := parent.Branch("ended")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := endSocietyHoldsOffice(branch, parentID, "chronicle", "keeper"); err != nil {
		t.Fatal(err)
	}
	if branch.isLiterate(parentID) {
		t.Fatal("branch did not end the keeper relation")
	}
	if !parent.isLiterate(parentID) {
		t.Fatal("ending the keeper relation on a branch leaked to the parent")
	}
}

func TestLiterateEventsAuthorIsChronicle(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.LiteracyRate = 1
	cfg.MigrationRate = 0
	cfg.SatelliteRadiusKm = 0
	cfg.RaidChance = 0
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 30); err != nil {
		t.Fatal(err)
	}
	recordsByEvent := map[EventID]Record{}
	for _, rec := range eng.Records() {
		recordsByEvent[rec.EventID] = rec
	}

	for _, typ := range []EventType{EventPoorHarvest, EventFamine} {
		evs := eng.QueryEvents(EventQuery{Type: typ})
		if len(evs) == 0 {
			t.Fatalf("no %s events in the famine-prone run", typ)
		}
		checked := 0
		for _, ev := range evs {
			subject := ev.Subjects[0]
			inst := eng.societyInstitution(subject, "chronicle")
			if inst == "" {
				t.Fatalf("%s event %s subject %s has no chronicle", typ, ev.ID, subject)
			}
			if !ev.Recorded {
				t.Fatalf("%s event %s recorded = false", typ, ev.ID)
			}
			if ev.Author != inst {
				t.Fatalf("%s event %s author = %q, want chronicle %q", typ, ev.ID, ev.Author, inst)
			}
			if ev.Author == subject {
				t.Fatalf("%s event %s author is the settlement ID, not the chronicle", typ, ev.ID)
			}
			rec, ok := recordsByEvent[ev.ID]
			if !ok {
				t.Fatalf("%s event %s has no automatic record", typ, ev.ID)
			}
			if rec.Author != inst {
				t.Fatalf("%s automatic record %s author = %q, want chronicle %q", typ, rec.ID, rec.Author, inst)
			}
			checked++
		}
		if checked == 0 {
			t.Fatalf("no %s events were checked", typ)
		}
	}
}

func TestSatelliteSocietyChainAndCensus(t *testing.T) {
	for _, literate := range []bool{true, false} {
		name := "non-literate"
		if literate {
			name = "literate"
		}
		t.Run(name, func(t *testing.T) {
			w := wetWorld(t)
			cfg := satelliteRunConfig()
			cfg.CensusYears = 5
			cfg.RaidChance = 0
			cfg.TravelNeighbors = 0
			if literate {
				cfg.LiteracyRate = 1
			} else {
				cfg.LiteracyRate = 0
			}
			eng, err := New(w, cfg)
			if err != nil {
				t.Fatal(err)
			}
			if len(eng.settlements) != 1 {
				t.Fatalf("founded %d settlements, want 1", len(eng.settlements))
			}
			eng.settlements[0].Population = eng.settlements[0].Capacity
			// Step 1 founds the satellite at day 365; its first census is due
			// at 365 + 5*365 = 2190 (step 6).
			if err := eng.Advance(context.Background(), 7); err != nil {
				t.Fatal(err)
			}
			if len(eng.settlements) < 2 {
				t.Fatalf("settlements = %d, want a satellite", len(eng.settlements))
			}
			sat := eng.settlements[1]
			if sat.Founded != Time(365) {
				t.Fatalf("satellite founded at %d, want 365", sat.Founded)
			}
			council, _, _, ok := eng.speakerAt(sat.ID)
			if !ok || council == "" {
				t.Fatalf("satellite %s has no active council chain (ok %v)", sat.ID, ok)
			}
			chronicle, _, _, ok := eng.chronicleAt(sat.ID)
			if ok != literate {
				t.Fatalf("satellite chronicleAt ok = %v, want %v", ok, literate)
			}
			if literate && chronicle == "" {
				t.Fatal("literate satellite has no chronicle institution")
			}
			var founding Event
			found := false
			for _, ev := range eng.Events() {
				if ev.Type == EventSettlementFounded && ev.Time == 365 && ev.Subjects[0] == sat.ID {
					founding = ev
					found = true
				}
			}
			if !found {
				t.Fatal("no satellite settlement_founded event at day 365")
			}
			if founding.Detail["council"] != council {
				t.Fatalf("satellite founding council = %q, want %q", founding.Detail["council"], council)
			}
			if literate {
				if founding.Detail["chronicle"] != chronicle {
					t.Fatalf("satellite founding chronicle = %q, want %q", founding.Detail["chronicle"], chronicle)
				}
			} else if _, has := founding.Detail["chronicle"]; has {
				t.Fatalf("non-literate satellite founding has chronicle %q", founding.Detail["chronicle"])
			}

			censusBySat := 0
			for _, ev := range eng.QueryEvents(EventQuery{Type: EventCensus}) {
				if ev.Subjects[0] == sat.ID {
					censusBySat++
					if !literate {
						t.Fatalf("non-literate satellite had census event %s", ev.ID)
					}
					if ev.Time < sat.Founded {
						t.Fatalf("satellite census at %d before founding %d", ev.Time, sat.Founded)
					}
					if ev.Author != chronicle {
						t.Fatalf("satellite census author = %q, want chronicle %q", ev.Author, chronicle)
					}
				}
			}
			if literate && censusBySat == 0 {
				t.Fatal("literate satellite had no census after its founding")
			}
			if !literate && censusBySat != 0 {
				t.Fatalf("non-literate satellite had %d censuses", censusBySat)
			}
		})
	}
}

// raidEvents returns every raid event in journal order, regardless of the
// engine's current time (direct mechanism tests do not advance the clock).
func raidEvents(e *Engine) []Event {
	var out []Event
	for _, ev := range e.Events() {
		if ev.Type == EventRaid {
			out = append(out, ev)
		}
	}
	return out
}

// conflictConfig returns a stable config for conflict tests.
func conflictConfig() Config {
	cfg := needConfig()
	cfg.MaxSettlements = 4
	cfg.MigrationRate = 0
	cfg.SatelliteRadiusKm = 0
	cfg.LiteracyRate = 1
	cfg.RaidChance = 1
	cfg.RaidShare = 0.1
	cfg.RaidMortality = 0.1
	return cfg
}

func TestConflictRaidProducesExactEvent(t *testing.T) {
	w := smallWorld(t)
	cfg := conflictConfig()
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(eng.settlements) < 2 {
		t.Fatalf("founded %d settlements, need 2", len(eng.settlements))
	}
	for i := range eng.settlements {
		eng.settlements[i].Population = 50
		eng.settlements[i].NeedSatisfaction = 1
		setStock(eng, i, ResourceFood, 10)
		setStock(eng, i, ResourceWater, 7)
		setStock(eng, i, ResourceFuel, 3)
	}
	attacker := eng.settlements[0].ID
	defender := eng.settlements[1].ID
	setSettlementState(eng, attacker, 1000, 5000, 0.5)
	setSettlementState(eng, defender, 500, 5000, 1)
	setStock(eng, 0, ResourceFood, 100)
	setStock(eng, 1, ResourceFood, 800)
	setStock(eng, 0, ResourceWater, 55)
	setStock(eng, 1, ResourceWater, 66)
	setStock(eng, 0, ResourceFuel, 44)
	setStock(eng, 1, ResourceFuel, 77)
	cause := eng.emit(Event{Time: 0, Type: EventScarcity, Subjects: []string{attacker}})
	eng.settlements[0].LastScarcity = cause
	setTravel(eng, attacker, defender)

	// Materialize both so patches are reconciled too.
	if _, err := eng.Materialize(attacker); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Materialize(defender); err != nil {
		t.Fatal(err)
	}

	conflictMechanism{}.step(eng, 0, Time(365))

	raids := raidEvents(eng)
	if len(raids) != 1 {
		t.Fatalf("raid events = %d, want 1", len(raids))
	}
	ev := raids[0]
	wantBefore := []Field{
		{Name: "attacker_population", Value: 1000},
		{Name: "defender_population", Value: 500},
		{Name: "attacker_food", Value: 100},
		{Name: "defender_food", Value: 800},
	}
	wantAfter := []Field{
		{Name: "attacker_population", Value: 990},
		{Name: "defender_population", Value: 490},
		{Name: "attacker_food", Value: 180},
		{Name: "defender_food", Value: 720},
		{Name: "attacker_deaths", Value: 10},
		{Name: "defender_deaths", Value: 10},
		{Name: "loot", Value: 80},
	}
	if len(ev.Before) != len(wantBefore) {
		t.Fatalf("raid before = %+v, want %+v", ev.Before, wantBefore)
	}
	for i := range wantBefore {
		if ev.Before[i] != wantBefore[i] {
			t.Fatalf("raid before[%d] = %+v, want %+v", i, ev.Before[i], wantBefore[i])
		}
	}
	if len(ev.After) != len(wantAfter) {
		t.Fatalf("raid after = %+v, want %+v", ev.After, wantAfter)
	}
	for i := range wantAfter {
		if ev.After[i] != wantAfter[i] {
			t.Fatalf("raid after[%d] = %+v, want %+v", i, ev.After[i], wantAfter[i])
		}
	}
	if len(ev.Subjects) != 2 || ev.Subjects[0] != attacker || ev.Subjects[1] != defender {
		t.Fatalf("raid subjects = %v, want [%s %s]", ev.Subjects, attacker, defender)
	}
	if ev.Cause != cause {
		t.Fatalf("raid cause = %q, want LastScarcity %q", ev.Cause, cause)
	}
	if ev.Reason != "a scarce settlement raided a neighbour for food" {
		t.Fatalf("raid reason = %q", ev.Reason)
	}
	if ev.Importance != 0.7 || !ev.Recorded || ev.Evidence != Derived {
		t.Fatalf("raid importance=%v recorded=%v evidence=%v, want 0.7 true derived", ev.Importance, ev.Recorded, ev.Evidence)
	}
	if ev.Author != eng.societyInstitution(attacker, "chronicle") {
		t.Fatalf("raid author = %q, want attacker chronicle %q", ev.Author, eng.societyInstitution(attacker, "chronicle"))
	}

	_, _, attackerLeader, ok := eng.speakerAt(attacker)
	if !ok || attackerLeader == "" {
		t.Fatalf("attacker leader = %q (ok %v), want non-empty", attackerLeader, ok)
	}
	_, _, defenderLeader, ok := eng.speakerAt(defender)
	if !ok || defenderLeader == "" {
		t.Fatalf("defender leader = %q (ok %v), want non-empty", defenderLeader, ok)
	}
	wantDetail := map[string]string{
		"attacker":              attacker,
		"defender":              defender,
		"raiders":               "100.000000",
		"attacker_deaths":       "10.000000",
		"defender_deaths":       "10.000000",
		"loot":                  "80.000000",
		"attacker_satisfaction": "0.500000",
		"defender_satisfaction": "1.000000",
		"attacker_leader":       attackerLeader,
		"defender_leader":       defenderLeader,
	}
	for key, want := range wantDetail {
		if got := ev.Detail[key]; got != want {
			t.Fatalf("raid detail %q = %q, want %q", key, got, want)
		}
	}

	// Population and stock updates, including preserved water and fuel and
	// reconciled patches.
	a, _ := eng.Settlement(attacker)
	d, _ := eng.Settlement(defender)
	if a.Population != 990 || d.Population != 490 {
		t.Fatalf("populations = %v/%v, want 990/490", a.Population, d.Population)
	}
	if stockOf(t, a, ResourceFood) != 180 || stockOf(t, a, ResourceWater) != 55 || stockOf(t, a, ResourceFuel) != 44 {
		t.Fatalf("attacker stocks = %+v", a.Resources)
	}
	if stockOf(t, d, ResourceFood) != 720 || stockOf(t, d, ResourceWater) != 66 || stockOf(t, d, ResourceFuel) != 77 {
		t.Fatalf("defender stocks = %+v", d.Resources)
	}
	for _, s := range []Settlement{a, d} {
		for _, r := range s.Resources {
			if math.IsNaN(r.Stock) || math.IsInf(r.Stock, 0) || r.Stock < 0 {
				t.Fatalf("settlement %s has invalid %s stock %v", s.ID, r.Kind, r.Stock)
			}
		}
		if p, ok := eng.Patch(s.ID); !ok || p.Population() != int(math.Round(s.Population)) {
			t.Fatalf("patch for %s = %+v (ok %v), want %d", s.ID, p, ok, int(math.Round(s.Population)))
		}
	}
}

func TestConflictGuards(t *testing.T) {
	w := smallWorld(t)

	setup := func(t *testing.T, cfg Config) *Engine {
		t.Helper()
		eng, err := New(w, cfg)
		if err != nil {
			t.Fatal(err)
		}
		for i := range eng.settlements {
			eng.settlements[i].Population = 50
			eng.settlements[i].NeedSatisfaction = 1
			setStock(eng, i, ResourceFood, 10)
		}
		setSettlementState(eng, eng.settlements[0].ID, 1000, 5000, 0.5)
		setSettlementState(eng, eng.settlements[1].ID, 500, 5000, 1)
		setStock(eng, 0, ResourceFood, 100)
		setStock(eng, 1, ResourceFood, 800)
		setTravel(eng, eng.settlements[0].ID, eng.settlements[1].ID)
		return eng
	}

	t.Run("RaidChance zero", func(t *testing.T) {
		cfg := conflictConfig()
		cfg.RaidChance = 0
		eng := setup(t, cfg)
		before := eng.Settlements()
		conflictMechanism{}.step(eng, 0, Time(365))
		if n := len(raidEvents(eng)); n != 0 {
			t.Fatalf("raid events = %d, want 0", n)
		}
		after := eng.Settlements()
		for i := range before {
			if before[i].Population != after[i].Population {
				t.Fatalf("population changed with RaidChance 0: %v -> %v", before[i].Population, after[i].Population)
			}
			for _, r := range before[i].Resources {
				if stockOf(t, after[i], r.Kind) != r.Stock {
					t.Fatalf("stock %s changed with RaidChance 0", r.Kind)
				}
			}
		}
	})

	t.Run("attacker satisfied", func(t *testing.T) {
		eng := setup(t, conflictConfig())
		eng.settlements[0].NeedSatisfaction = 1
		conflictMechanism{}.step(eng, 0, Time(365))
		if n := len(raidEvents(eng)); n != 0 {
			t.Fatalf("raid events = %d, want 0", n)
		}
		if eng.settlements[0].Population != 1000 || eng.settlements[1].Population != 500 {
			t.Fatal("populations changed when attacker was satisfied")
		}
	})

	t.Run("no neighbour has more food", func(t *testing.T) {
		eng := setup(t, conflictConfig())
		setStock(eng, 0, ResourceFood, 900)
		setStock(eng, 1, ResourceFood, 800)
		conflictMechanism{}.step(eng, 0, Time(365))
		if n := len(raidEvents(eng)); n != 0 {
			t.Fatalf("raid events = %d, want 0", n)
		}
		if eng.settlements[0].Population != 1000 || eng.settlements[1].Population != 500 {
			t.Fatal("populations changed with no richer neighbour")
		}
	})

	t.Run("RaidShare zero", func(t *testing.T) {
		eng := setup(t, conflictConfig())
		// Validate rejects RaidShare 0; this exercises the mechanism guard.
		eng.cfg.RaidShare = 0
		conflictMechanism{}.step(eng, 0, Time(365))
		if n := len(raidEvents(eng)); n != 0 {
			t.Fatalf("raid events = %d, want 0", n)
		}
	})

	t.Run("independent raids do not corrupt other settlements", func(t *testing.T) {
		eng := setup(t, conflictConfig())
		if len(eng.settlements) < 4 {
			t.Fatalf("founded %d settlements, need 4", len(eng.settlements))
		}
		for i := range eng.settlements {
			eng.settlements[i].Population = 50
			eng.settlements[i].NeedSatisfaction = 1
			setStock(eng, i, ResourceFood, 10)
		}
		// Pair 0 -> 1 and pair 2 -> 3.
		setSettlementState(eng, eng.settlements[0].ID, 1000, 5000, 0.5)
		setSettlementState(eng, eng.settlements[1].ID, 500, 5000, 1)
		setStock(eng, 0, ResourceFood, 100)
		setStock(eng, 1, ResourceFood, 800)
		setSettlementState(eng, eng.settlements[2].ID, 200, 5000, 0.25)
		setSettlementState(eng, eng.settlements[3].ID, 400, 5000, 1)
		setStock(eng, 2, ResourceFood, 100)
		setStock(eng, 3, ResourceFood, 1000)
		setStock(eng, 2, ResourceWater, 11)
		setStock(eng, 3, ResourceWater, 22)
		setTravel(eng, eng.settlements[0].ID, eng.settlements[1].ID)
		for _, edge := range []TravelEdge{{From: eng.settlements[2].ID, To: eng.settlements[3].ID, DistanceKm: 100, TravelDays: 1}} {
			eng.travel = append(eng.travel, edge)
		}

		conflictMechanism{}.step(eng, 0, Time(365))
		raids := raidEvents(eng)
		if len(raids) != 2 {
			t.Fatalf("raid events = %d, want 2", len(raids))
		}
		// Pair 1: 1000/500, food 100/800 -> deaths 10/10, loot 80.
		if eng.settlements[0].Population != 990 || eng.settlements[1].Population != 490 {
			t.Fatalf("pair 1 populations = %v/%v, want 990/490", eng.settlements[0].Population, eng.settlements[1].Population)
		}
		if stockOf(t, eng.settlements[0], ResourceFood) != 180 || stockOf(t, eng.settlements[1], ResourceFood) != 720 {
			t.Fatalf("pair 1 food = %v/%v, want 180/720", stockOf(t, eng.settlements[0], ResourceFood), stockOf(t, eng.settlements[1], ResourceFood))
		}
		// Pair 2: 200/400, food 100/1000 -> raiders 20, deaths 2/2, lootWanted 100,
		// cap StorageYears(1)*198*1=198, attacker food 198, loot 98, defender 902.
		if eng.settlements[2].Population != 198 || eng.settlements[3].Population != 398 {
			t.Fatalf("pair 2 populations = %v/%v, want 198/398", eng.settlements[2].Population, eng.settlements[3].Population)
		}
		if stockOf(t, eng.settlements[2], ResourceFood) != 198 || stockOf(t, eng.settlements[3], ResourceFood) != 902 {
			t.Fatalf("pair 2 food = %v/%v, want 198/902", stockOf(t, eng.settlements[2], ResourceFood), stockOf(t, eng.settlements[3], ResourceFood))
		}
		if stockOf(t, eng.settlements[2], ResourceWater) != 11 || stockOf(t, eng.settlements[3], ResourceWater) != 22 {
			t.Fatal("pair 2 water stocks changed")
		}
	})
}

func TestConflictRecordedFollowsEitherSidesLiteracy(t *testing.T) {
	w := smallWorld(t)
	resetRaidState := func(t *testing.T, eng *Engine) {
		t.Helper()
		for i := range eng.settlements {
			eng.settlements[i].Population = 50
			eng.settlements[i].NeedSatisfaction = 1
			setStock(eng, i, ResourceFood, 10)
		}
		setSettlementState(eng, eng.settlements[0].ID, 1000, 5000, 0.5)
		setSettlementState(eng, eng.settlements[1].ID, 500, 5000, 1)
		setStock(eng, 0, ResourceFood, 100)
		setStock(eng, 1, ResourceFood, 800)
		setTravel(eng, eng.settlements[0].ID, eng.settlements[1].ID)
	}

	t.Run("neither side literate", func(t *testing.T) {
		cfg := conflictConfig()
		cfg.LiteracyRate = 0
		eng, err := New(w, cfg)
		if err != nil {
			t.Fatal(err)
		}
		resetRaidState(t, eng)
		attacker := eng.settlements[0].ID
		defender := eng.settlements[1].ID
		if eng.isLiterate(attacker) || eng.isLiterate(defender) {
			t.Fatal("a LiteracyRate 0 world has a literate settlement")
		}
		cause := eng.emit(Event{Time: 0, Type: EventScarcity, Subjects: []string{attacker}})
		eng.settlements[0].LastScarcity = cause
		conflictMechanism{}.step(eng, 0, Time(365))
		raids := raidEvents(eng)
		if len(raids) != 1 {
			t.Fatalf("raid events = %d, want 1", len(raids))
		}
		if raids[0].Recorded || raids[0].Author != "" {
			t.Fatalf("non-literate raid recorded=%v author=%q, want false/empty", raids[0].Recorded, raids[0].Author)
		}
		for _, rec := range eng.Records() {
			if rec.EventID == raids[0].ID {
				t.Fatalf("non-literate raid created record %+v", rec)
			}
		}
	})

	t.Run("only defender literate", func(t *testing.T) {
		cfg := conflictConfig()
		cfg.LiteracyRate = 1
		eng, err := New(w, cfg)
		if err != nil {
			t.Fatal(err)
		}
		cfg.RaidChance = 0
		eng.cfg.RaidChance = 0
		if err := eng.Advance(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
		attacker := eng.settlements[0].ID
		defender := eng.settlements[1].ID
		if _, err := endSocietyHoldsOffice(eng, attacker, "chronicle", "keeper"); err != nil {
			t.Fatal(err)
		}
		if eng.isLiterate(attacker) || !eng.isLiterate(defender) {
			t.Fatal("expected only defender to be literate")
		}
		eng.cfg.RaidChance = 1
		resetRaidState(t, eng)
		cause := eng.emit(Event{Time: eng.now, Type: EventScarcity, Subjects: []string{attacker}})
		eng.settlements[0].LastScarcity = cause
		conflictMechanism{}.step(eng, 1, Time(2*DaysPerYear))
		raids := raidEvents(eng)
		if len(raids) != 1 {
			t.Fatalf("raid events = %d, want 1", len(raids))
		}
		if !raids[0].Recorded {
			t.Fatal("raid with a literate defender was not recorded")
		}
		defenderChronicle := eng.societyInstitution(defender, "chronicle")
		if raids[0].Author != defenderChronicle {
			t.Fatalf("raid author = %q, want the literate defender's chronicle %q", raids[0].Author, defenderChronicle)
		}
		var raidRecord *Record
		for i := range eng.records {
			if eng.records[i].EventID == raids[0].ID {
				raidRecord = &eng.records[i]
			}
		}
		if raidRecord == nil || raidRecord.Author != defenderChronicle {
			t.Fatalf("raid record = %+v, want author %q", raidRecord, defenderChronicle)
		}
	})
}

func TestSocietyDeterminismRoundTripAndBranchIsolation(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.LiteracyRate = 0.5
	cfg.CensusYears = 5
	cfg.RaidChance = 1
	cfg.RaidShare = 0.1
	cfg.RaidMortality = 0.1

	a, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Advance(context.Background(), 30); err != nil {
		t.Fatal(err)
	}
	if err := b.Advance(context.Background(), 30); err != nil {
		t.Fatal(err)
	}
	raids := a.QueryEvents(EventQuery{Type: EventRaid})
	if len(raids) == 0 {
		t.Fatal("no raids in 30 years of the famine-prone run with RaidChance 1")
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
		t.Fatal("two identical runs with institutions and raids produced different artifact bytes")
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
		t.Fatal("artifact with institutions and raids did not round-trip byte for byte")
	}
	if len(loaded.Entities()) != len(a.Entities()) || len(loaded.Relations()) != len(a.Relations()) {
		t.Fatalf("loaded %d entities/%d relations, want %d/%d",
			len(loaded.Entities()), len(loaded.Relations()), len(a.Entities()), len(a.Relations()))
	}
	if len(loaded.QueryEvents(EventQuery{Type: EventRaid})) != len(raids) {
		t.Fatal("raids did not survive the artifact round trip")
	}

	// Branch isolation: ending a society relation on the branch does not
	// change the parent, and both continue independently.
	branch, err := loaded.Branch("no-chronicle")
	if err != nil {
		t.Fatal(err)
	}
	// Find a settlement that is literate on the branch.
	literateID := ""
	for _, s := range branch.Settlements() {
		if branch.isLiterate(s.ID) {
			literateID = s.ID
			break
		}
	}
	if literateID == "" {
		t.Fatal("no literate settlement to end")
	}
	if _, err := endSocietyHoldsOffice(branch, literateID, "chronicle", "keeper"); err != nil {
		t.Fatal(err)
	}
	if branch.isLiterate(literateID) {
		t.Fatal("branch did not end the chronicle relation")
	}
	if !loaded.isLiterate(literateID) {
		t.Fatal("branch's ended chronicle relation leaked to the parent")
	}

	// Continuing both the live engine and its loaded copy gives the same bytes.
	if err := a.Advance(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
	if err := loaded.Advance(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
	a2, err := a.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	l2, err := loaded.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a2, l2) {
		t.Fatal("continuing from an artifact with institutions diverged from the live engine")
	}
}

func TestArtifactRejectsUnknownEventAuthor(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.LiteracyRate = 1
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"founding", "census"} {
		t.Run(target, func(t *testing.T) {
			var m map[string]any
			if err := json.Unmarshal(data, &m); err != nil {
				t.Fatal(err)
			}
			events := m["events"].([]any)
			found := false
			for _, raw := range events {
				ev := raw.(map[string]any)
				if target == "founding" && ev["type"] == string(EventSettlementFounded) {
					ev["author"] = "entity-9999"
					found = true
					break
				}
				if target == "census" && ev["type"] == string(EventCensus) {
					ev["author"] = "entity-9999"
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("no %s event to corrupt", target)
			}
			out, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Read(bytes.NewReader(out)); !errors.Is(err, ErrCorrupt) {
				t.Fatalf("err = %v, want ErrCorrupt", err)
			}
		})
	}

	// A census event without an author is not accepted either (Read only
	// rejects non-empty unknown authors; empty stays allowed). Check that an
	// unknown author on an event with no subjects is still rejected when set.
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	events := m["events"].([]any)
	events[0].(map[string]any)["author"] = "entity-9999"
	out, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(bytes.NewReader(out)); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("err = %v, want ErrCorrupt", err)
	}
}
