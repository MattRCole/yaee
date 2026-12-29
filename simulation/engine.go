// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/simulation/internal/cerrs"
)

// Sentinel errors.
const (
	// ErrNotFound means a named entity or patch does not exist.
	ErrNotFound = cerrs.Error("simulation: not found")
	// ErrInvalidQuery means a query has an unknown view or property.
	ErrInvalidQuery = cerrs.Error("simulation: invalid query")
	// ErrInvalidOverride means an override has an unknown kind or bad value.
	ErrInvalidOverride = cerrs.Error("simulation: invalid override")
	// ErrNotArtifact means the input does not begin with the artifact magic.
	ErrNotArtifact = cerrs.Error("simulation: not an artifact")
	// ErrUnsupportedVersion means the artifact format version is not known.
	ErrUnsupportedVersion = cerrs.Error("simulation: unsupported artifact version")
	// ErrCorrupt means an artifact is truncated or breaks a rule.
	ErrCorrupt = cerrs.Error("simulation: corrupt artifact")
)

// Names and constants of the slice.
const (
	// BranchMain is the branch a new Engine starts on.
	BranchMain = "main"

	// initialPopulationShare is the share of a cell's carrying capacity that
	// founds a settlement.
	initialPopulationShare = 0.02
	// initialFoodYears is the food stock at founding, in years of
	// consumption.
	initialFoodYears = 1
	// assumedWorkerShare is the worker share the coarse level assumes when
	// it estimates carrying capacity.
	assumedWorkerShare = 0.40
	// abandonPopulation is the population below which a settlement is
	// abandoned.
	abandonPopulation = 1.0
	// maxHarvest caps the annual harvest index.
	maxHarvest = 2.5
	// minHarvest is the lowest annual harvest index.
	minHarvest = 0.05
	// recordImportance is the least importance an event must have to enter a
	// literate settlement's record.
	recordImportance = 0.2
)

// RNG streams. Each stream, entity, and step gets its own generator, so
// adding a draw in one place never changes another.
const (
	streamFounding     uint64 = 1
	streamHarvest      uint64 = 2
	streamNaming       uint64 = 3
	streamMyth         uint64 = 4
	streamPatch        uint64 = 5
	streamTellingDrift uint64 = 6
	streamPerson       uint64 = 7
	streamConflict     uint64 = 8
)

// Settlement is one inhabited place: an agent at the coarse level.
type Settlement struct {
	// ID is the stable identifier, "settlement-0001" and so on, in founding
	// order.
	ID string `json:"id"`
	// Name is a cosmetic generated name.
	Name string `json:"name"`
	// Cell is the substrate cell index it sits in.
	Cell int `json:"cell"`
	// Lat and Lon are the cell centre in degrees.
	Lat float64 `json:"lat_deg"`
	Lon float64 `json:"lon_deg"`
	// Population is the number of people.
	Population float64 `json:"population"`
	// Resources are the consumable stocks in person-years, always three
	// entries in the fixed order food, water, fuel.
	Resources []ResourceStock `json:"resources"`
	// Game is the wild animal density of the settlement's cell, 0 to 1.
	// It regenerates toward the cell's fauna density and is reduced by
	// harvesting each step; see docs/ecology-dynamics-contract.md.
	Game float64 `json:"game"`
	// Forest is the forest/wood density of the settlement's cell, 0 to 1.
	// It regenerates toward the cell's flora density and is reduced by
	// harvesting each step; see docs/ecology-dynamics-contract.md.
	Forest float64 `json:"forest"`
	// NeedSatisfaction is the least resource satisfaction of the last step,
	// 0 to 1; 1 at founding.
	NeedSatisfaction float64 `json:"need_satisfaction"`
	// Scarcity lists the resources whose available supply was below demand in
	// the last step, in the fixed order food, water, fuel; omitted when none.
	Scarcity []ResourceKind `json:"scarcity,omitempty"`
	// Capacity is the carrying capacity in persons; a materialization may
	// revise it downward within Config.SurpriseBudget.
	Capacity float64 `json:"capacity_persons"`
	// Founded is the day it was founded.
	Founded Time `json:"founded_days"`
	// Abandoned says whether it has been emptied.
	Abandoned bool `json:"abandoned"`
	// LastPoorHarvest is the most recent poor-harvest event affecting it.
	LastPoorHarvest EventID `json:"last_poor_harvest_event,omitempty"`
	// LastFamine is the most recent famine event affecting it.
	LastFamine EventID `json:"last_famine_event,omitempty"`
	// LastScarcity is the most recent scarcity event affecting it.
	LastScarcity EventID `json:"last_scarcity_event,omitempty"`
}

// clone returns a deep copy of s: its resource stocks and scarcity list do not
// share backing arrays with the original.
func (s Settlement) clone() Settlement {
	c := s
	if s.Resources != nil {
		c.Resources = append([]ResourceStock(nil), s.Resources...)
	}
	if s.Scarcity != nil {
		c.Scarcity = append([]ResourceKind(nil), s.Scarcity...)
	}
	return c
}

// Household is one household of a materialized patch.
type Household struct {
	ID int `json:"id"`
	// Members is the number of people in it.
	Members int `json:"members"`
	// Workers is the number of working members.
	Workers int `json:"workers"`
}

// Patch is materialized fine detail for one settlement. It persists once
// created and stays consistent with the settlement's population.
type Patch struct {
	SettlementID string      `json:"settlement"`
	CreatedAt    Time        `json:"created_at_days"`
	Households   []Household `json:"households"`
}

func (p *Patch) clone() *Patch {
	c := *p
	c.Households = append([]Household(nil), p.Households...)
	return &c
}

// Population returns the total number of household members.
func (p *Patch) Population() int {
	total := 0
	for _, h := range p.Households {
		total += h.Members
	}
	return total
}

// Workers returns the total number of working household members.
func (p *Patch) Workers() int {
	total := 0
	for _, h := range p.Households {
		total += h.Workers
	}
	return total
}

// Snapshot is the authoritative state at one time.
type Snapshot struct {
	Time            Time         `json:"time_days"`
	Sequence        uint64       `json:"sequence"`
	Settlements     []Settlement `json:"settlements"`
	Beliefs         []Belief     `json:"beliefs"`
	TotalPopulation float64      `json:"total_population"`
}

func (s Snapshot) clone() Snapshot {
	c := s
	c.Settlements = make([]Settlement, len(s.Settlements))
	for i, st := range s.Settlements {
		c.Settlements[i] = st.clone()
	}
	c.Beliefs = make([]Belief, len(s.Beliefs))
	for i, b := range s.Beliefs {
		c.Beliefs[i] = b.clone()
	}
	return c
}

// Engine is a running simulation of one branch. It holds the mechanism
// schedule, the journal, the coarse settlement state, the entity and relation
// store, yearly snapshots, and any materialized patches.
//
// Queries are read-only. Advance, Override, Materialize, Branch, AddEntity,
// and AddRelation are the commands that change state; each journals what it
// did.
type Engine struct {
	cfg            Config
	sub            *Substrate
	mechanisms     []mechanism
	branch         string
	now            Time
	seq            uint64
	nextSettlement int
	nextEntity     int
	nextRelation   int
	nextBelief     int
	events         []Event
	changes        []Change
	settlements    []Settlement
	snapshots      []Snapshot
	patches        map[string]*Patch
	entities       []Entity
	relations      []Relation
	beliefs        []Belief
	travel         []TravelEdge
	tellings       []Telling
	nextTelling    int
	records        []Record
	nextRecord     int
}

// Config returns the configuration of the engine.
func (e *Engine) Config() Config { return e.cfg }

// BranchName returns the branch's name.
func (e *Engine) BranchName() string { return e.branch }

// Now returns the current time in days.
func (e *Engine) Now() Time { return e.now }

// Substrate returns the static substrate read from the world.
func (e *Engine) Substrate() *Substrate { return e.sub }

// Settlements returns a deep copy of the settlements, in founding order.
func (e *Engine) Settlements() []Settlement {
	out := make([]Settlement, len(e.settlements))
	for i, s := range e.settlements {
		out[i] = s.clone()
	}
	return out
}

// Events returns a copy of the journal, in sequence order.
func (e *Engine) Events() []Event {
	out := make([]Event, len(e.events))
	for i, ev := range e.events {
		out[i] = cloneEvent(ev)
	}
	return out
}

// New builds a simulation of w with cfg, founds its initial settlements, and
// takes the time-0 snapshot.
//
// Settlements are founded in cells whose capacity is at least
// Config.MinimumCapacity, largest capacity first and lowest cell index on a
// tie, at most Config.MaxSettlements of them if that is greater than 0.
func New(w *yaee.World, cfg Config) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	sub, err := NewSubstrate(w, cfg)
	if err != nil {
		return nil, err
	}
	e := &Engine{
		cfg:        cfg,
		sub:        sub,
		mechanisms: orderedMechanisms(mechanismRegistry),
		branch:     BranchMain,
		patches:    make(map[string]*Patch),
	}

	type candidate struct {
		index    int
		capacity float64
	}
	var candidates []candidate
	for _, c := range sub.Cells {
		if c.Capacity >= cfg.MinimumCapacity && c.Capacity > 0 {
			candidates = append(candidates, candidate{index: c.Index, capacity: c.Capacity})
		}
	}
	slices.SortFunc(candidates, func(a, b candidate) int {
		if d := cmp.Compare(b.capacity, a.capacity); d != 0 {
			return d
		}
		return cmp.Compare(a.index, b.index)
	})
	if cfg.MaxSettlements > 0 && len(candidates) > cfg.MaxSettlements {
		candidates = candidates[:cfg.MaxSettlements]
	}

	for k, cand := range candidates {
		c := sub.Cells[cand.index]
		id := fmt.Sprintf("settlement-%04d", k+1)
		pop := math.Max(1, math.Floor(c.Capacity*initialPopulationShare))
		literate := newStream(cfg.Seed, streamFounding, uint64(k), 0).Float64() < cfg.LiteracyRate
		name := settlementName(cfg.Seed, uint64(k))
		s := Settlement{
			ID:         id,
			Name:       name,
			Cell:       c.Index,
			Lat:        c.Lat,
			Lon:        c.Lon,
			Population: pop,
			Resources: newResourceStocks(func(kind ResourceKind) float64 {
				switch kind {
				case ResourceFood:
					return pop * initialFoodYears
				case ResourceWater:
					return pop * cfg.WaterConsumptionPerCapita
				case ResourceFuel:
					return pop * cfg.FuelConsumptionPerCapita
				}
				return 0
			}),
			Game:             clamp01(c.Fauna),
			Forest:           clamp01(c.Flora),
			NeedSatisfaction: 1,
			Capacity:         c.Capacity,
			Founded:          0,
		}
		e.settlements = append(e.settlements, s)
		e.entities = append(e.entities, Entity{
			ID:      id,
			Kind:    EntitySettlement,
			Name:    name,
			Created: 0,
		})
		e.nextSettlement++
		councilID, chronicleID := e.foundSociety(&e.settlements[len(e.settlements)-1], literate, 0)
		e.setBelief(id, PropositionPopulation, "", math.Round(pop), 0.9, BeliefSourceFounding, 0, nil)
		detail := map[string]string{
			"name":     name,
			"cell":     fmt.Sprintf("%d", c.Index),
			"literate": fmt.Sprintf("%t", literate),
			"council":  councilID,
			"lat_deg":  fmt.Sprintf("%.6f", c.Lat),
			"lon_deg":  fmt.Sprintf("%.6f", c.Lon),
		}
		if chronicleID != "" {
			detail["chronicle"] = chronicleID
		}
		e.emit(Event{
			Time:       0,
			Type:       EventSettlementFounded,
			Subjects:   []string{id},
			After:      []Field{{Name: "population", Value: pop}, {Name: "capacity", Value: c.Capacity}},
			Reason:     "habitable cell above the minimum carrying capacity",
			Importance: 0.3,
			Recorded:   literate && 0.3 >= recordImportance,
			Evidence:   Derived,
			Detail:     detail,
		})
	}
	e.travel = buildTravelGraph(e.settlements, sub.RadiusKm, cfg)
	e.snapshots = append(e.snapshots, e.snapshot())
	return e, nil
}

// addSocietyEntity appends a generated entity with an attribute role and
// returns its ID. It journals nothing: society entities created at founding
// are covered by the settlement's settlement_founded event.
func (e *Engine) addSocietyEntity(kind, name string, created Time, role string) string {
	e.nextEntity++
	id := fmt.Sprintf("entity-%04d", e.nextEntity)
	e.entities = append(e.entities, Entity{
		ID:         id,
		Kind:       kind,
		Name:       name,
		Created:    created,
		Attributes: map[string]string{"role": role},
	})
	return id
}

// addSocietyPerson appends a generated person entity whose name comes from
// the person naming stream keyed by its entity number, and returns its ID.
func (e *Engine) addSocietyPerson(created Time, role string) string {
	e.nextEntity++
	id := fmt.Sprintf("entity-%04d", e.nextEntity)
	e.entities = append(e.entities, Entity{
		ID:         id,
		Kind:       EntityPerson,
		Name:       personName(e.cfg.Seed, uint64(e.nextEntity)),
		Created:    created,
		Attributes: map[string]string{"role": role},
	})
	return id
}

// addSocietyRelation appends an active generated relation of strength 1 and
// returns its ID. It journals nothing.
func (e *Engine) addSocietyRelation(kind, from, to string, since Time) string {
	e.nextRelation++
	id := fmt.Sprintf("relation-%04d", e.nextRelation)
	e.relations = append(e.relations, Relation{
		ID:       id,
		Kind:     kind,
		From:     from,
		To:       to,
		Since:    since,
		Strength: 1,
	})
	return id
}

// foundSociety creates the institution/office/person chain of a settlement,
// silently (no journal events beyond the settlement's settlement_founded).
//
// Every settlement gets a council institution, a speaker office, and a
// speaker person holding it. A literate settlement also gets a chronicle
// institution, a keeper office, and a keeper person holding it. All relations
// start at target with Until 0 and strength 1:
//
//	person --holds_office--> office
//	office --office_of--> institution
//	institution --located_at--> settlement
//
// It returns the council institution ID and, when literate, the chronicle
// institution ID (empty otherwise).
func (e *Engine) foundSociety(s *Settlement, literate bool, target Time) (councilID, chronicleID string) {
	council := e.addSocietyEntity(EntityInstitution, "Council of "+s.Name, target, "council")
	speakerOffice := e.addSocietyEntity(EntityOffice, "Speaker of "+s.Name, target, "speaker")
	speaker := e.addSocietyPerson(target, "speaker")
	e.addSocietyRelation(RelationHoldsOffice, speaker, speakerOffice, target)
	e.addSocietyRelation(RelationOfficeOf, speakerOffice, council, target)
	e.addSocietyRelation(RelationLocatedAt, council, s.ID, target)

	if !literate {
		return council, ""
	}
	chronicle := e.addSocietyEntity(EntityInstitution, "Chronicle of "+s.Name, target, "chronicle")
	keeperOffice := e.addSocietyEntity(EntityOffice, "Keeper of the "+s.Name+" Chronicle", target, "keeper")
	keeper := e.addSocietyPerson(target, "keeper")
	e.addSocietyRelation(RelationHoldsOffice, keeper, keeperOffice, target)
	e.addSocietyRelation(RelationOfficeOf, keeperOffice, chronicle, target)
	e.addSocietyRelation(RelationLocatedAt, chronicle, s.ID, target)
	return council, chronicle
}

// societyInstitution returns the first institution entity with the given role
// that has a located_at relation (active or ended) to settlementID, or "".
func (e *Engine) societyInstitution(settlementID, role string) string {
	for _, inst := range e.entities {
		if inst.Kind != EntityInstitution || inst.Attributes["role"] != role {
			continue
		}
		for _, r := range e.relations {
			if r.Kind == RelationLocatedAt && r.From == inst.ID && r.To == settlementID {
				return inst.ID
			}
		}
	}
	return ""
}

// societyChain resolves institution -> office -> holder for one society role
// as of e.now. Relations must be active at e.now (ActiveAt).
//
// It walks the relation list directly rather than nesting entity and relation
// scans, so each lookup is linear in the number of relations.
func (e *Engine) societyChain(settlementID, institutionRole, officeRole string) (institutionID, officeID, holderID string, ok bool) {
	institutionID = ""
	for _, r := range e.relations {
		if r.Kind != RelationLocatedAt || r.To != settlementID || !r.ActiveAt(e.now) {
			continue
		}
		en, found := e.entityByID(r.From)
		if found && en.Kind == EntityInstitution && en.Attributes["role"] == institutionRole {
			institutionID = en.ID
			break
		}
	}
	if institutionID == "" {
		return "", "", "", false
	}
	officeID = ""
	for _, r := range e.relations {
		if r.Kind != RelationOfficeOf || r.To != institutionID || !r.ActiveAt(e.now) {
			continue
		}
		en, found := e.entityByID(r.From)
		if found && en.Kind == EntityOffice && en.Attributes["role"] == officeRole {
			officeID = en.ID
			break
		}
	}
	if officeID == "" {
		return "", "", "", false
	}
	for _, r := range e.relations {
		if r.Kind != RelationHoldsOffice || r.To != officeID || !r.ActiveAt(e.now) {
			continue
		}
		en, found := e.entityByID(r.From)
		if found && en.Kind == EntityPerson {
			return institutionID, officeID, en.ID, true
		}
	}
	return "", "", "", false
}

// chronicleAt returns the active chronicle chain (institution, office,
// holder) of a settlement as of e.now.
func (e *Engine) chronicleAt(settlementID string) (institutionID, officeID, holderID string, ok bool) {
	return e.societyChain(settlementID, "chronicle", "keeper")
}

// isLiterate reports whether settlementID has an active chronicle chain at
// e.now.
func (e *Engine) isLiterate(settlementID string) bool {
	_, _, _, ok := e.chronicleAt(settlementID)
	return ok
}

// speakerAt returns the active council chain (institution, office, holder) of
// a settlement as of e.now.
func (e *Engine) speakerAt(settlementID string) (institutionID, officeID, holderID string, ok bool) {
	return e.societyChain(settlementID, "council", "speaker")
}

// Advance runs the simulation for the given number of steps. It returns
// ctx.Err() if ctx is cancelled before a step starts, and an error for a
// negative step count.
func (e *Engine) Advance(ctx context.Context, steps int) error {
	if steps < 0 {
		return fmt.Errorf("simulation: steps must not be negative: %d", steps)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	for i := 0; i < steps; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		e.step()
	}
	return nil
}

// step advances one StepDays period by running the registered mechanisms in
// phase order, then advancing the clock and taking a snapshot.
func (e *Engine) step() {
	target := e.now + Time(e.cfg.StepDays)
	stepIndex := uint64(e.now / Time(e.cfg.StepDays))
	for _, m := range e.mechanisms {
		before := e.captureAuditState()
		eventsBefore := len(e.events)
		m.step(e, stepIndex, target)
		e.recordMechanismChanges(m.info().Name, before, e.events[eventsBefore:], target)
	}
	e.now = target
	e.snapshots = append(e.snapshots, e.snapshot())
}

// resourceStep is the per-resource calculation of one settlement's step.
type resourceStep struct {
	kind         ResourceKind
	stockBefore  float64
	production   float64
	demand       float64
	satisfaction float64
	shortfall    float64
	stockAfter   float64
	deaths       float64
}

// effectiveCapacity returns the carrying capacity implied by the settlement's
// dynamic game and forest stocks relative to its cell's carrying densities:
// s.Capacity * ratio, where
//
//	ratio = clamp01((FloraCapacityWeight*clamp01(s.Forest) +
//	                  FaunaCapacityWeight*clamp01(s.Game)) /
//	                 (FloraCapacityWeight*clamp01(cell.Flora) +
//	                  FaunaCapacityWeight*clamp01(cell.Fauna)))
//
// and ratio is 1 when the denominator is 0. It never changes s.Capacity.
func (e *Engine) effectiveCapacity(s *Settlement) float64 {
	cell := e.sub.Cells[s.Cell]
	carryForest := clamp01(cell.Flora)
	carryGame := clamp01(cell.Fauna)
	denom := FloraCapacityWeight*carryForest + FaunaCapacityWeight*carryGame
	ratio := 1.0
	if denom > 0 {
		ratio = clamp01((FloraCapacityWeight*clamp01(s.Forest) + FaunaCapacityWeight*clamp01(s.Game)) / denom)
	}
	return s.Capacity * ratio
}

// stepSubsistence runs one subsistence year for one settlement: harvest,
// resource stocks (food, water, fuel), famine, scarcity, growth, and patch
// reconciliation. Census and abandonment are later mechanisms.
func (e *Engine) stepSubsistence(index int, s *Settlement, stepIndex uint64, target Time) {
	cfg := e.cfg

	// Harvest: a seeded draw per settlement and step.
	rng := newStream(cfg.Seed, streamHarvest, uint64(index), stepIndex)
	harvest := rng.NormFloat64()*cfg.HarvestStdDev + cfg.HarvestMean
	harvest = math.Max(minHarvest, math.Min(maxHarvest, harvest))

	poorHarvestID := EventID("")
	if harvest < cfg.PoorHarvestThreshold {
		poorHarvestID = e.emit(Event{
			Time:       target,
			Type:       EventPoorHarvest,
			Subjects:   []string{s.ID},
			After:      []Field{{Name: "harvest", Value: harvest}},
			Reason:     "annual harvest index below PoorHarvestThreshold",
			Importance: 0.35,
			Recorded:   e.isLiterate(s.ID) && 0.35 >= recordImportance,
			Evidence:   Derived,
			Detail:     map[string]string{"settlement": s.ID, "harvest": fmt.Sprintf("%.6f", harvest)},
		})
		s.LastPoorHarvest = poorHarvestID
	}

	beforePopulation := s.Population
	beforeFood := resourceStock(s.Resources, ResourceFood)
	cell := e.sub.Cells[s.Cell]
	pop := s.Population

	// Per-resource demand, production, satisfaction, shortfall, and stock.
	// Demand uses the population at the start of the step, before deaths.
	steps := make([]resourceStep, len(resourceKinds))
	for i, kind := range resourceKinds {
		stockBefore := resourceStock(s.Resources, kind)
		var production, demand float64
		switch kind {
		case ResourceFood:
			production = pop*cfg.YieldPerCapita*harvest + pop*cfg.GameYieldPerCapita*clamp01(s.Game)
			demand = pop * cfg.ConsumptionPerCapita
		case ResourceWater:
			production = pop * cfg.WaterYieldPerCapita * (0.5 + 0.5*clamp01(cell.Freshwater))
			demand = pop * cfg.WaterConsumptionPerCapita
		case ResourceFuel:
			production = pop * cfg.FuelYieldPerCapita * (0.5 + 0.5*clamp01(s.Forest))
			demand = pop * cfg.FuelConsumptionPerCapita
		}
		available := stockBefore + production
		satisfaction := 1.0
		if demand > 0 {
			satisfaction = clamp01(available / demand)
		}
		shortfall := math.Max(0, demand-available)
		stockAfter := available - demand
		if stockAfter < 0 {
			stockAfter = 0
		}
		if storageCap := cfg.StorageYears * demand; stockAfter > storageCap {
			stockAfter = storageCap
		}
		steps[i] = resourceStep{
			kind:         kind,
			stockBefore:  stockBefore,
			production:   production,
			demand:       demand,
			satisfaction: satisfaction,
			shortfall:    shortfall,
			stockAfter:   stockAfter,
		}
	}

	// Food shortfall: famine, with the same event and belief semantics as
	// before.
	famineID := EventID("")
	food := &steps[0]
	if food.shortfall > 0 {
		deaths := food.shortfall / cfg.ConsumptionPerCapita
		if deaths > s.Population {
			deaths = s.Population
		}
		if deaths < 0 {
			deaths = 0
		}
		s.Population -= deaths
		food.deaths = deaths
		food.stockAfter = 0

		cause := s.LastPoorHarvest
		reason := "food stock exhausted"
		if cause == "" {
			reason = "food stock exhausted with no recorded poor harvest"
		}
		famineEvent := Event{
			Time:       target,
			Type:       EventFamine,
			Subjects:   []string{s.ID},
			Before:     []Field{{Name: "population", Value: beforePopulation}, {Name: "food", Value: beforeFood}},
			After:      []Field{{Name: "population", Value: s.Population}, {Name: "food", Value: 0}, {Name: "deaths", Value: deaths}},
			Cause:      cause,
			Reason:     reason,
			Importance: 0.85,
			Recorded:   e.isLiterate(s.ID) && 0.85 >= recordImportance,
			Evidence:   Derived,
			Detail: map[string]string{
				"settlement": s.ID,
				"deaths":     fmt.Sprintf("%.6f", deaths),
				"harvest":    fmt.Sprintf("%.6f", harvest),
			},
		}
		e.attachContributors(&famineEvent, s.ID, EventOverhunting)
		famineID = e.emit(famineEvent)
		s.LastFamine = famineID
		provenance := []EventID{famineID}
		if cause != "" {
			provenance = append(provenance, cause)
		}
		if e.isLiterate(s.ID) {
			if cause != "" {
				e.setBelief(s.ID, PropositionFamineCause, "poor_harvest", 0, 0.7, BeliefSourceObservation, target, provenance)
			} else {
				e.setBelief(s.ID, PropositionFamineCause, "unknown", 0, 0.3, BeliefSourceObservation, target, provenance)
			}
		} else {
			myth := newStream(cfg.Seed, streamMyth, uint64(index), stepIndex).IntN(len(mythCauses))
			e.setBelief(s.ID, PropositionFamineCause, mythCauses[myth], 0, 0.4, BeliefSourceMyth, target, provenance)
		}
	}

	// Loss of life from missing water and fuel, in that order. Food's deaths
	// are already in the famine above.
	for i := 1; i < len(steps); i++ {
		rs := &steps[i]
		if rs.satisfaction >= 1 || s.Population <= 0 {
			continue
		}
		extra := s.Population * cfg.ScarcityMortality * (1 - rs.satisfaction)
		if extra > s.Population {
			extra = s.Population
		}
		if extra < 0 {
			extra = 0
		}
		s.Population -= extra
		if s.Population < 0 {
			s.Population = 0
		}
		rs.deaths = extra
	}

	// The step's least resource satisfaction.
	needSatisfaction := 1.0
	for i := range steps {
		if steps[i].satisfaction < needSatisfaction {
			needSatisfaction = steps[i].satisfaction
		}
	}
	s.NeedSatisfaction = needSatisfaction

	// Write the new stocks in fixed order.
	s.Resources = newResourceStocks(func(kind ResourceKind) float64 {
		for i := range steps {
			if steps[i].kind == kind {
				return steps[i].stockAfter
			}
		}
		return 0
	})

	// This step's scarcity set, and a scarcity event on each transition into
	// scarcity (not on consecutive scarce steps).
	var scarcity []ResourceKind
	for i := range steps {
		rs := &steps[i]
		if rs.satisfaction >= 1 {
			continue
		}
		scarcity = append(scarcity, rs.kind)
		if resourceSet(s.Scarcity, rs.kind) {
			continue
		}
		cause := EventID("")
		if rs.kind == ResourceFood {
			cause = famineID
		}
		scarcityEvent := Event{
			Time:     target,
			Type:     EventScarcity,
			Subjects: []string{s.ID},
			After: []Field{
				{Name: "stock", Value: rs.stockAfter},
				{Name: "production", Value: rs.production},
				{Name: "demand", Value: rs.demand},
				{Name: "satisfaction", Value: rs.satisfaction},
				{Name: "deaths", Value: rs.deaths},
			},
			Cause:      cause,
			Reason:     "available supply below demand",
			Importance: 0.5,
			Recorded:   e.isLiterate(s.ID) && 0.5 >= recordImportance,
			Evidence:   Derived,
			Detail: map[string]string{
				"settlement":   s.ID,
				"resource":     string(rs.kind),
				"stock_before": fmt.Sprintf("%.6f", rs.stockBefore),
				"stock_after":  fmt.Sprintf("%.6f", rs.stockAfter),
				"production":   fmt.Sprintf("%.6f", rs.production),
				"demand":       fmt.Sprintf("%.6f", rs.demand),
				"satisfaction": fmt.Sprintf("%.6f", rs.satisfaction),
				"deaths":       fmt.Sprintf("%.6f", rs.deaths),
			},
		}
		e.attachContributors(&scarcityEvent, s.ID, EventOverhunting, EventDeforestation)
		s.LastScarcity = e.emit(scarcityEvent)
	}
	if len(scarcity) == 0 {
		scarcity = nil
	}
	s.Scarcity = scarcity

	// Logistic growth toward the effective capacity implied by the dynamic
	// game and forest stocks, scaled by the least resource satisfaction of
	// the step and slowed by a famine_nearby belief. The substrate's base
	// capacity is never overwritten.
	effectiveCapacity := e.effectiveCapacity(s)
	if s.Population > 0 && effectiveCapacity > 0 {
		growth := cfg.GrowthRatePerYear * s.Population * (1 - s.Population/effectiveCapacity)
		if growth < 0 {
			growth = 0
		}
		growth *= clamp01(s.NeedSatisfaction)
		// A settlement that believes a famine is happening elsewhere grows more
		// cautiously. This reads the belief, not the truth.
		if b, ok := e.Belief(s.ID, PropositionFamineNearby); ok && b.Label == "famine" && cfg.FamineFearGrowthPenalty > 0 {
			growth *= 1 - cfg.FamineFearGrowthPenalty*clamp01(b.Confidence)
		}
		s.Population += growth
		if s.Population > s.Capacity {
			s.Population = s.Capacity
		}
	}

	// Keep a materialized patch consistent with the aggregate.
	if p, ok := e.patches[s.ID]; ok {
		reconcilePatch(p, s.Population)
	}
}

// abandon empties a settlement, drops its patch, and journals the event.
func (e *Engine) abandon(s *Settlement, target Time, cause EventID) {
	before := s.Population
	s.Population = 0
	s.Abandoned = true
	delete(e.patches, s.ID)
	ev := Event{
		Time:       target,
		Type:       EventSettlementAbandoned,
		Subjects:   []string{s.ID},
		Before:     []Field{{Name: "population", Value: before}},
		After:      []Field{{Name: "population", Value: 0}},
		Cause:      cause,
		Reason:     "population fell below one person",
		Importance: 0.9,
		Recorded:   e.isLiterate(s.ID) && 0.9 >= recordImportance,
		Evidence:   Derived,
		Detail:     map[string]string{"settlement": s.ID},
	}
	e.attachContributors(&ev, s.ID, EventFamine, EventScarcity)
	e.emit(ev)
}

// emit assigns the next sequence number and ID, fills in the branch, resolves
// the chronicle author of a recorded event when one is not already set, and
// appends the event to the journal.
func (e *Engine) emit(ev Event) EventID {
	e.seq++
	ev.ID = EventID(fmt.Sprintf("evt-%06d", e.seq))
	ev.Branch = e.branch
	ev.Seq = e.seq
	if ev.Recorded && ev.Author == "" {
		for _, subject := range ev.Subjects {
			if inst, _, _, ok := e.chronicleAt(subject); ok {
				ev.Author = inst
				break
			}
		}
	}
	e.events = append(e.events, cloneEvent(ev))
	// Automatic record: a durable chronicle entry for any recorded event.
	if ev.Recorded {
		e.nextRecord++
		author := ev.Author
		if author == "" && len(ev.Subjects) > 0 {
			author = ev.Subjects[0]
		}
		e.records = append(e.records, Record{
			ID:        fmt.Sprintf("record-%04d", e.nextRecord),
			EventID:   ev.ID,
			EventType: ev.Type,
			Author:    author,
			Medium:    "chronicle",
			AsOf:      ev.Time,
		})
	}
	return ev.ID
}

// snapshot returns the current state as a Snapshot.
func (e *Engine) snapshot() Snapshot {
	snap := Snapshot{
		Time:        e.now,
		Sequence:    e.seq,
		Settlements: make([]Settlement, len(e.settlements)),
		Beliefs:     make([]Belief, len(e.beliefs)),
	}
	for i, s := range e.settlements {
		snap.Settlements[i] = s.clone()
	}
	for i, b := range e.beliefs {
		snap.Beliefs[i] = b.clone()
	}
	for _, s := range e.settlements {
		snap.TotalPopulation += s.Population
	}
	return snap
}

// refreshCurrentSnapshot replaces the snapshot at the current time after a
// command changed state without advancing time.
func (e *Engine) refreshCurrentSnapshot() {
	if n := len(e.snapshots); n > 0 && e.snapshots[n-1].Time == e.now {
		e.snapshots[n-1] = e.snapshot()
		return
	}
	e.snapshots = append(e.snapshots, e.snapshot())
}

// settlementIndex returns the index of a settlement by ID, or -1.
func (e *Engine) settlementIndex(id string) int {
	for i := range e.settlements {
		if e.settlements[i].ID == id {
			return i
		}
	}
	return -1
}

var mythCauses = []string{
	"divine_wrath",
	"bad_omens",
	"cursed_water",
	"ancestral_displeasure",
	"wandering_spirits",
}

var nameStarts = []string{
	"Ael", "Brin", "Cora", "Dun", "Eld", "Fen", "Gal", "Harrow",
	"Isen", "Jor", "Kal", "Lor", "Mor", "Nur", "Orin", "Pel",
	"Quen", "Rav", "Sil", "Taren", "Ul", "Vey", "Wren", "Yor", "Zel",
}

var nameEnds = []string{
	"", "ia", "ath", "holm", "mere", "wick", "gard", "fell", "stead", "reach",
}

// settlementName returns a cosmetic settlement name derived from the seed and
// founding order.
func settlementName(seed, index uint64) string {
	rng := newStream(seed, streamNaming, index, 0)
	return nameStarts[rng.IntN(len(nameStarts))] + nameEnds[rng.IntN(len(nameEnds))]
}

// personName returns a cosmetic person name derived from the seed and a
// unique index on the person stream (stream 7).
func personName(seed, index uint64) string {
	rng := newStream(seed, streamPerson, index, 0)
	return nameStarts[rng.IntN(len(nameStarts))] + nameEnds[rng.IntN(len(nameEnds))]
}

// workersFor returns the working members of a household: at least one and at
// least the floor of 40% of its members.
func workersFor(members int) int {
	if members <= 0 {
		return 0
	}
	w := int(math.Floor(float64(members) * assumedWorkerShare))
	if w < 1 {
		w = 1
	}
	if w > members {
		w = members
	}
	return w
}

// reconcilePatch makes a patch's household total match the settlement's
// rounded population, adding or removing members deterministically.
func reconcilePatch(p *Patch, population float64) {
	target := int(math.Round(population))
	if target < 0 {
		target = 0
	}
	if len(p.Households) == 0 {
		if target > 0 {
			p.Households = []Household{{ID: 1, Members: target, Workers: workersFor(target)}}
		}
		return
	}
	current := p.Population()
	switch {
	case target > current:
		add := target - current
		h := len(p.Households)
		base := add / h
		extra := add % h
		for i := range p.Households {
			p.Households[i].Members += base
			if i < extra {
				p.Households[i].Members++
			}
		}
	case target < current:
		remove := current - target
		// Remove the same share from every household, then mop up the
		// rounding remainder in order.
		share := float64(remove) / float64(current)
		left := remove
		for i := range p.Households {
			if left == 0 {
				break
			}
			h := &p.Households[i]
			take := int(math.Floor(float64(h.Members) * share))
			if take > left {
				take = left
			}
			h.Members -= take
			left -= take
		}
		for i := 0; i < len(p.Households) && left > 0; i++ {
			if p.Households[i].Members > 0 {
				p.Households[i].Members--
				left--
			}
		}
		// If the proportional pass could not remove enough (tiny shares),
		// keep going round-robin until the target is reached.
		for left > 0 && len(p.Households) > 0 {
			progress := false
			for i := range p.Households {
				if left == 0 {
					break
				}
				if p.Households[i].Members > 0 {
					p.Households[i].Members--
					left--
					progress = true
				}
			}
			if !progress {
				break
			}
		}
	}
	kept := p.Households[:0]
	for _, h := range p.Households {
		if h.Members <= 0 {
			continue
		}
		h.Workers = workersFor(h.Members)
		kept = append(kept, h)
	}
	p.Households = kept
}

// newStream returns a deterministic random stream derived from the master
// seed, a stream name, an entity index, and a step.
func newStream(seed, stream, entity, step uint64) *rand.Rand {
	a := mix64(seed ^ (stream << 48) ^ (entity * 0x9e3779b97f4a7c15) ^ mix64(step+1))
	b := mix64(a ^ 0xd1b54a32d192ed03)
	return rand.New(rand.NewPCG(a, b))
}

// mix64 is the SplitMix64 finalizer.
func mix64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}
