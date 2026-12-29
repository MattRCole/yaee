// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Phase orders mechanisms within a step: lower phases run first.
type Phase int

const (
	// PhaseEcology is where wild game and forest stocks regenerate and are
	// harvested, and depletion is journaled.
	PhaseEcology Phase = 5
	// PhaseSubsistence is where production, consumption, food, water, and
	// fuel stocks, famine, scarcity, and population growth run.
	PhaseSubsistence Phase = 10
	// PhaseBelief is where unreinforced telling-derived beliefs decay and
	// are forgotten.
	PhaseBelief Phase = 12
	// PhaseInformation is where tellings are delivered and sent.
	PhaseInformation Phase = 15
	// PhaseSociety is where censuses, records, beliefs, and institutions
	// run.
	PhaseSociety Phase = 20
	// PhaseMigration is where people move from scarce settlements to
	// neighbours with room and satellites are founded under population
	// pressure.
	PhaseMigration Phase = 25
	// PhaseConflict is where scarce settlements may raid richer neighbours
	// for food.
	PhaseConflict Phase = 27
	// PhaseSettlement is where settlement-level outcomes such as
	// abandonment run.
	PhaseSettlement Phase = 30
)

// String returns the phase's stable name.
func (p Phase) String() string {
	switch p {
	case PhaseEcology:
		return "ecology"
	case PhaseSubsistence:
		return "subsistence"
	case PhaseBelief:
		return "belief"
	case PhaseInformation:
		return "information"
	case PhaseSociety:
		return "society"
	case PhaseMigration:
		return "migration"
	case PhaseConflict:
		return "conflict"
	case PhaseSettlement:
		return "settlement"
	default:
		return fmt.Sprintf("phase-%d", int(p))
	}
}

// MechanismInfo describes one registered mechanism.
type MechanismInfo struct {
	// Name is the unique mechanism name.
	Name string `json:"name"`
	// Phase is the phase number it runs in; lower phases run first.
	Phase Phase `json:"phase"`
	// PhaseName is Phase.String().
	PhaseName string `json:"phase_name"`
	// Stream is the RNG stream number the mechanism draws from, or 0 when it
	// draws none.
	Stream uint64 `json:"stream,omitempty"`
	// Description says what the mechanism does.
	Description string `json:"description,omitempty"`
}

// mechanism is one registered system that runs during every step.
//
// A mechanism must be deterministic, must draw randomness only from
// Engine streams keyed by its own stream number and the settlement and step,
// and must journal every state change with an Event.
type mechanism interface {
	info() MechanismInfo
	step(e *Engine, stepIndex uint64, target Time)
}

// mechanismRegistry is the ordered list of mechanisms built into the package.
var mechanismRegistry []mechanism

// registerMechanism adds one mechanism to the registry. It panics on a nil
// mechanism, an empty name, or a duplicate name, because those are
// programming errors, not conditions a world can cause.
func registerMechanism(m mechanism) {
	if m == nil {
		panic("simulation: registerMechanism called with nil")
	}
	info := m.info()
	if info.Name == "" {
		panic("simulation: registerMechanism needs a name")
	}
	for _, existing := range mechanismRegistry {
		if existing.info().Name == info.Name {
			panic("simulation: mechanism already registered: " + info.Name)
		}
	}
	mechanismRegistry = append(mechanismRegistry, m)
}

// orderedMechanisms returns a copy of reg sorted by phase, keeping
// registration order within a phase. It does not change reg.
func orderedMechanisms(reg []mechanism) []mechanism {
	out := append([]mechanism(nil), reg...)
	slices.SortStableFunc(out, func(a, b mechanism) int {
		return cmp.Compare(a.info().Phase, b.info().Phase)
	})
	return out
}

// Mechanisms returns the registered mechanisms in the order they run in a
// step.
func Mechanisms() []MechanismInfo {
	ordered := orderedMechanisms(mechanismRegistry)
	out := make([]MechanismInfo, len(ordered))
	for i, m := range ordered {
		out[i] = m.info()
		out[i].PhaseName = out[i].Phase.String()
	}
	return out
}

// mechanismInfos returns the info of a mechanism slice, in order.
func mechanismInfos(ms []mechanism) []MechanismInfo {
	out := make([]MechanismInfo, len(ms))
	for i, m := range ms {
		out[i] = m.info()
		out[i].PhaseName = out[i].Phase.String()
	}
	return out
}

func init() {
	registerMechanism(ecologyMechanism{})
	registerMechanism(subsistenceMechanism{})
	registerMechanism(beliefDecayMechanism{})
	registerMechanism(informationMechanism{})
	registerMechanism(censusMechanism{})
	registerMechanism(migrationMechanism{})
	registerMechanism(conflictMechanism{})
	registerMechanism(settlementFateMechanism{})
}

// ecologyMechanism regenerates each active settlement's wild game and forest
// stocks toward the cell's fauna and flora densities, harvests them by
// population pressure, and journals depletion transitions.
type ecologyMechanism struct{}

func (ecologyMechanism) info() MechanismInfo {
	return MechanismInfo{
		Name:        "ecology",
		Phase:       PhaseEcology,
		Description: "Regenerates and harvests each settlement's wild game and forest stocks and journals depletion.",
	}
}

func (ecologyMechanism) step(e *Engine, stepIndex uint64, target Time) {
	cfg := e.cfg
	for i := range e.settlements {
		s := &e.settlements[i]
		if s.Abandoned || s.Population <= 0 {
			continue
		}
		cell := e.sub.Cells[s.Cell]
		carryGame := clamp01(cell.Fauna)
		carryForest := clamp01(cell.Flora)
		prevGame := s.Game
		prevForest := s.Forest

		// Regenerate toward carrying density first.
		s.Game = clamp01(s.Game + cfg.GameRegeneration*(carryGame-s.Game))
		s.Forest = clamp01(s.Forest + cfg.ForestRegeneration*(carryForest-s.Forest))

		// Then harvest by population pressure.
		pressure := clamp01(s.Population / math.Max(1, s.Capacity))
		gameHarvestShare := clamp01(pressure * cfg.GameHarvestAtCapacity)
		forestHarvestShare := clamp01(pressure * cfg.ForestHarvestAtCapacity)
		s.Game = clamp01(s.Game * (1 - gameHarvestShare))
		s.Forest = clamp01(s.Forest * (1 - forestHarvestShare))

		gameThreshold := carryGame * cfg.DepletionThreshold
		if carryGame > 0 && s.Game < gameThreshold && prevGame >= gameThreshold {
			e.emit(Event{
				Time:       target,
				Type:       EventOverhunting,
				Subjects:   []string{s.ID},
				After:      []Field{{Name: "game", Value: s.Game}, {Name: "carry_game", Value: carryGame}, {Name: "harvest_share", Value: gameHarvestShare}},
				Reason:     "game stock fell below DepletionThreshold of its carrying density",
				Importance: 0.5,
				Recorded:   e.isLiterate(s.ID) && 0.5 >= recordImportance,
				Evidence:   Derived,
				Detail: map[string]string{
					"settlement":    s.ID,
					"game":          fmt.Sprintf("%.6f", s.Game),
					"carry_game":    fmt.Sprintf("%.6f", carryGame),
					"harvest_share": fmt.Sprintf("%.6f", gameHarvestShare),
				},
			})
		}
		forestThreshold := carryForest * cfg.DepletionThreshold
		if carryForest > 0 && s.Forest < forestThreshold && prevForest >= forestThreshold {
			e.emit(Event{
				Time:       target,
				Type:       EventDeforestation,
				Subjects:   []string{s.ID},
				After:      []Field{{Name: "forest", Value: s.Forest}, {Name: "carry_forest", Value: carryForest}, {Name: "harvest_share", Value: forestHarvestShare}},
				Reason:     "forest stock fell below DepletionThreshold of its carrying density",
				Importance: 0.5,
				Recorded:   e.isLiterate(s.ID) && 0.5 >= recordImportance,
				Evidence:   Derived,
				Detail: map[string]string{
					"settlement":    s.ID,
					"forest":        fmt.Sprintf("%.6f", s.Forest),
					"carry_forest":  fmt.Sprintf("%.6f", carryForest),
					"harvest_share": fmt.Sprintf("%.6f", forestHarvestShare),
				},
			})
		}
	}
}

// subsistenceMechanism runs the annual subsistence cycle of every active
// settlement: harvest, food/water/fuel stocks, famine, scarcity, growth, and
// patch reconciliation.
type subsistenceMechanism struct{}

func (subsistenceMechanism) info() MechanismInfo {
	return MechanismInfo{
		Name:        "subsistence",
		Phase:       PhaseSubsistence,
		Stream:      streamHarvest,
		Description: "Draws each settlement's harvest, updates food, water, and fuel stocks and population, journals poor harvests, famines, and scarcity, and keeps patches consistent.",
	}
}

func (subsistenceMechanism) step(e *Engine, stepIndex uint64, target Time) {
	for i := range e.settlements {
		s := &e.settlements[i]
		if s.Abandoned || s.Population <= 0 {
			continue
		}
		e.stepSubsistence(i, s, stepIndex, target)
	}
}

// beliefDecayMechanism decays beliefs that arrived as tellings and forgets
// them below the belief confidence floor.
type beliefDecayMechanism struct{}

func (beliefDecayMechanism) info() MechanismInfo {
	return MechanismInfo{
		Name:        "belief-decay",
		Phase:       PhaseBelief,
		Description: "Decays the confidence of beliefs learned from tellings that have not been refreshed, and forgets them below the belief floor.",
	}
}

func (beliefDecayMechanism) step(e *Engine, stepIndex uint64, target Time) {
	e.decayBeliefs(target)
}

// informationMechanism delivers due tellings, updates receivers' beliefs,
// relays within TellingMaxHops, and sends news of famines that happened in the
// current step over the transport graph.
type informationMechanism struct{}

func (informationMechanism) info() MechanismInfo {
	return MechanismInfo{
		Name:        "information",
		Phase:       PhaseInformation,
		Description: "Delivers arrived tellings, updates receivers' famine_nearby beliefs, relays within TellingMaxHops, and sends news of new famines over the transport graph.",
	}
}

func (informationMechanism) step(e *Engine, stepIndex uint64, target Time) {
	// Deliver tellings that have had time to arrive. Tellings appended during
	// delivery are relays and have Arrives > target, so the bound is safe.
	n := len(e.tellings)
	for i := 0; i < n; i++ {
		if e.tellings[i].Delivered || e.tellings[i].Arrives > target {
			continue
		}
		e.deliverTelling(i, target)
	}

	// Send news of the famines that subsistence produced this step. A hop
	// limit of 0 means no telling may travel at all.
	if e.cfg.TellingMaxHops < 1 {
		return
	}
	for _, ev := range e.events {
		if ev.Type != EventFamine || ev.Time != target || len(ev.Subjects) == 0 {
			continue
		}
		origin := ev.Subjects[0]
		if _, ok := e.Settlement(origin); !ok {
			continue
		}
		deaths, _ := fieldValue(ev.After, "deaths")
		for _, neighbour := range e.neighborsOf(origin) {
			e.sendTelling(origin, neighbour, ev.ID, ev.ID, PropositionFamineNearby, "famine", deaths, tellingOriginConfidence, 1, target)
		}
	}
}

// deliverTelling delivers one due telling: it journals telling_arrived, updates
// the receiver's belief if it is new or stronger, and relays it within
// TellingMaxHops.
func (e *Engine) deliverTelling(i int, target Time) {
	t := e.tellings[i]
	e.tellings[i].Delivered = true
	_, ok := e.Settlement(t.To)
	recorded := ok && e.isLiterate(t.To)

	existing, had := e.Belief(t.To, t.Proposition)
	var before []Field
	if had {
		before = []Field{{Name: "confidence", Value: existing.Confidence}}
	}
	arrivedEvent := e.emit(Event{
		Time:       target,
		Type:       EventTellingArrived,
		Subjects:   []string{t.To},
		Before:     before,
		After:      []Field{{Name: "confidence", Value: t.Confidence}},
		Cause:      t.SentEvent,
		Reason:     "a telling arrived from " + t.From,
		Importance: tellingArrivedImportance,
		Recorded:   recorded,
		Evidence:   Derived,
		Detail: map[string]string{
			"telling":      t.ID,
			"from":         t.From,
			"to":           t.To,
			"origin_event": string(t.Origin),
			"proposition":  t.Proposition,
			"label":        t.Label,
			"confidence":   fmt.Sprintf("%.6f", t.Confidence),
			"hops":         fmt.Sprintf("%d", t.Hops),
			"channel":      t.Channel,
			"sent_days":    fmt.Sprintf("%d", t.Sent),
			"arrives_days": fmt.Sprintf("%d", t.Arrives),
		},
	})
	e.tellings[i].ArrivedEvent = arrivedEvent

	// Append an account for this telling and recompute the aggregate. Every
	// delivered telling is recorded, even a weaker one.
	account := BeliefAccount{
		Telling:    t.ID,
		Origin:     t.Origin,
		Event:      arrivedEvent,
		Label:      t.Label,
		Numeric:    t.Numeric,
		Confidence: t.Confidence,
		Received:   target,
	}
	accounts := []BeliefAccount{}
	if had {
		accounts = append(accounts, existing.Accounts...)
	}
	accounts = append(accounts, account)
	numeric, uncertainty, label, confidence := aggregateBelief(accounts)

	provenance := []EventID{}
	if had {
		provenance = append(provenance, existing.Provenance...)
	}
	provenance = append(provenance, arrivedEvent)

	if had {
		for idx := range e.beliefs {
			if e.beliefs[idx].Holder == t.To && e.beliefs[idx].Proposition == t.Proposition {
				b := &e.beliefs[idx]
				b.Label = label
				b.Numeric = numeric
				b.Uncertainty = uncertainty
				b.Confidence = confidence
				b.Source = BeliefSourceTelling
				b.AsOf = target
				b.Provenance = provenance
				b.Accounts = accounts
				break
			}
		}
	} else {
		e.nextBelief++
		b := Belief{
			ID:          fmt.Sprintf("belief-%04d", e.nextBelief),
			Holder:      t.To,
			Proposition: t.Proposition,
			Numeric:     numeric,
			Label:       label,
			Confidence:  confidence,
			Uncertainty: uncertainty,
			Source:      BeliefSourceTelling,
			AsOf:        target,
			Provenance:  provenance,
			Accounts:    accounts,
		}
		e.beliefs = append(e.beliefs, b)
	}

	// Relay within the hop limit and confidence floor.
	if t.Hops >= e.cfg.TellingMaxHops {
		return
	}
	nextConfidence := t.Confidence * e.cfg.TellingDecay
	if nextConfidence < minRelayConfidence {
		return
	}
	for _, neighbour := range e.neighborsOf(t.To) {
		if neighbour == t.From {
			continue
		}
		e.sendTelling(t.To, neighbour, t.Origin, arrivedEvent, t.Proposition, t.Label, t.Numeric, nextConfidence, t.Hops+1, target)
	}
}

// censusMechanism journals a census for settlements with an active chronicle
// chain whose census is due, and updates their population belief.
type censusMechanism struct{}

func (censusMechanism) info() MechanismInfo {
	return MechanismInfo{
		Name:        "census",
		Phase:       PhaseSociety,
		Description: "Records a census for literate settlements every CensusYears and updates their population belief.",
	}
}

func (censusMechanism) step(e *Engine, stepIndex uint64, target Time) {
	for i := range e.settlements {
		s := &e.settlements[i]
		if s.Abandoned || s.Population <= 0 {
			continue
		}
		institution, office, holder, ok := e.chronicleAt(s.ID)
		if !ok {
			continue
		}
		lastCensus := Time(0)
		if b, ok := e.Belief(s.ID, PropositionPopulation); ok {
			lastCensus = b.AsOf
		}
		if target-lastCensus < Time(e.cfg.CensusYears)*Year {
			continue
		}
		belief := math.Round(s.Population)
		censusID := e.emit(Event{
			Time:       target,
			Type:       EventCensus,
			Subjects:   []string{s.ID},
			Author:     institution,
			After:      []Field{{Name: "population", Value: belief}},
			Reason:     "periodic census",
			Importance: 0.2,
			Recorded:   true,
			Evidence:   Observed,
			Detail: map[string]string{
				"settlement":  s.ID,
				"institution": institution,
				"office":      office,
				"holder":      holder,
			},
		})
		e.setBelief(s.ID, PropositionPopulation, "", belief, 0.95, BeliefSourceCensus, target, []EventID{censusID})
	}
}

// migrationMechanism moves people from scarce settlements to neighbouring
// settlements with spare capacity and a higher need satisfaction, and founds
// satellite settlements on suitable unoccupied cells when a satisfied
// settlement comes under population pressure. It draws no random numbers of
// its own; a satellite's literacy uses the founding stream keyed by the new
// settlement's index and the next step.
type migrationMechanism struct{}

func (migrationMechanism) info() MechanismInfo {
	return MechanismInfo{
		Name:        "migration",
		Phase:       PhaseMigration,
		Description: "Moves people from scarce settlements to neighbours with room and founds satellite settlements under population pressure.",
	}
}

func (migrationMechanism) step(e *Engine, stepIndex uint64, target Time) {
	cfg := e.cfg
	n := len(e.settlements)

	// 1. Migration between existing settlements, in founding order.
	for i := 0; i < n; i++ {
		src := &e.settlements[i]
		if src.Abandoned || src.Population <= 0 || src.NeedSatisfaction >= 1 {
			continue
		}

		// Pick the one-hop neighbour with the most spare capacity that is
		// better off than the source. Ties go to the lower settlement index.
		bestIdx := -1
		bestSpare := 0.0
		for _, neighbourID := range e.neighborsOf(src.ID) {
			j := e.settlementIndex(neighbourID)
			if j < 0 || j == i {
				continue
			}
			dst := &e.settlements[j]
			if dst.Abandoned || dst.Population <= 0 || dst.Population >= dst.Capacity {
				continue
			}
			if dst.NeedSatisfaction <= src.NeedSatisfaction {
				continue
			}
			spare := dst.Capacity - dst.Population
			if spare <= 0 {
				continue
			}
			if bestIdx < 0 || spare > bestSpare || (spare == bestSpare && j < bestIdx) {
				bestIdx = j
				bestSpare = spare
			}
		}
		if bestIdx < 0 {
			continue
		}

		dst := &e.settlements[bestIdx]
		srcPopBefore := src.Population
		dstPopBefore := dst.Population
		srcNeed := src.NeedSatisfaction
		dstNeed := dst.NeedSatisfaction
		srcID := src.ID
		dstID := dst.ID
		cause := src.LastScarcity

		wanted := math.Floor(src.Population * cfg.MigrationRate * (1 - src.NeedSatisfaction))
		migrants := math.Min(wanted, math.Floor(dst.Capacity-dst.Population))
		if migrants < 1 {
			continue
		}

		src.Population -= migrants
		if src.Population < 0 {
			src.Population = 0
		}
		dst.Population += migrants
		if dst.Population < 0 {
			dst.Population = 0
		}
		if p, ok := e.patches[srcID]; ok {
			reconcilePatch(p, src.Population)
		}
		if p, ok := e.patches[dstID]; ok {
			reconcilePatch(p, dst.Population)
		}

		ev := Event{
			Time:     target,
			Type:     EventMigration,
			Subjects: []string{srcID, dstID},
			Before: []Field{
				{Name: "from_population", Value: srcPopBefore},
				{Name: "to_population", Value: dstPopBefore},
			},
			After: []Field{
				{Name: "from_population", Value: src.Population},
				{Name: "to_population", Value: dst.Population},
				{Name: "migrants", Value: migrants},
			},
			Cause:      cause,
			Reason:     "population left a scarce settlement for one with more room",
			Importance: 0.4,
			Recorded:   e.isLiterate(srcID) || e.isLiterate(dstID),
			Evidence:   Derived,
			Detail: map[string]string{
				"from":                   srcID,
				"to":                     dstID,
				"migrants":               fmt.Sprintf("%.6f", migrants),
				"from_need_satisfaction": fmt.Sprintf("%.6f", srcNeed),
				"to_need_satisfaction":   fmt.Sprintf("%.6f", dstNeed),
			},
		}
		e.attachContributors(&ev, srcID, EventScarcity)
		e.emit(ev)
	}

	// 2. Satellite founding. Only settlements that existed at the start of the
	// mechanism are considered, in founding order; each may found at most one
	// satellite per step.
	occupied := make(map[int]bool, len(e.settlements))
	for i := range e.settlements {
		occupied[e.settlements[i].Cell] = true
	}
	foundedAny := false
	for i := 0; i < n; i++ {
		if cfg.SatelliteRadiusKm <= 0 {
			break
		}
		src := &e.settlements[i]
		if src.Abandoned || src.Population <= 0 || src.NeedSatisfaction < 1 {
			continue
		}
		effCap := e.effectiveCapacity(src)
		if effCap <= 0 || src.Population < cfg.SatellitePressure*effCap {
			continue
		}

		parentCell := e.sub.Cells[src.Cell]
		origin := latLonVec(parentCell.Lat, parentCell.Lon)
		targetIdx := -1
		bestDist := math.Inf(1)
		for ci := range e.sub.Cells {
			c := &e.sub.Cells[ci]
			if c.LandFraction <= 0 || c.Capacity <= 0 || c.Capacity < cfg.MinimumCapacity {
				continue
			}
			if occupied[c.Index] {
				continue
			}
			d := greatCircleKm(origin, latLonVec(c.Lat, c.Lon), e.sub.RadiusKm)
			if d > cfg.SatelliteRadiusKm {
				continue
			}
			if targetIdx < 0 || d < bestDist {
				targetIdx = ci
				bestDist = d
			}
		}
		if targetIdx < 0 {
			continue
		}

		targetCell := e.sub.Cells[targetIdx]
		satPop := math.Max(1, math.Floor(targetCell.Capacity*initialPopulationShare))
		if src.Population <= satPop {
			continue
		}

		parentID := src.ID
		src.Population -= satPop
		if src.Population < 0 {
			src.Population = 0
		}
		if p, ok := e.patches[parentID]; ok {
			reconcilePatch(p, src.Population)
		}

		e.nextSettlement++
		newID := fmt.Sprintf("settlement-%04d", e.nextSettlement)
		name := settlementName(cfg.Seed, uint64(e.nextSettlement-1))
		literate := newStream(cfg.Seed, streamFounding, uint64(e.nextSettlement-1), uint64(stepIndex+1)).Float64() < cfg.LiteracyRate
		settlement := Settlement{
			ID:         newID,
			Name:       name,
			Cell:       targetCell.Index,
			Lat:        targetCell.Lat,
			Lon:        targetCell.Lon,
			Population: satPop,
			Resources: newResourceStocks(func(kind ResourceKind) float64 {
				switch kind {
				case ResourceFood:
					return satPop * initialFoodYears
				case ResourceWater:
					return satPop * cfg.WaterConsumptionPerCapita
				case ResourceFuel:
					return satPop * cfg.FuelConsumptionPerCapita
				}
				return 0
			}),
			Game:             clamp01(targetCell.Fauna),
			Forest:           clamp01(targetCell.Flora),
			NeedSatisfaction: 1,
			Capacity:         targetCell.Capacity,
			Founded:          target,
		}
		e.entities = append(e.entities, Entity{
			ID:      newID,
			Kind:    EntitySettlement,
			Name:    name,
			Created: target,
		})
		councilID, chronicleID := e.foundSociety(&settlement, literate, target)
		e.setBelief(newID, PropositionPopulation, "", math.Round(satPop), 0.9, BeliefSourceFounding, target, nil)
		e.settlements = append(e.settlements, settlement)
		occupied[targetCell.Index] = true
		foundedAny = true
		detail := map[string]string{
			"name":     name,
			"cell":     fmt.Sprintf("%d", targetCell.Index),
			"literate": fmt.Sprintf("%t", literate),
			"council":  councilID,
			"lat_deg":  fmt.Sprintf("%.6f", targetCell.Lat),
			"lon_deg":  fmt.Sprintf("%.6f", targetCell.Lon),
			"source":   "satellite",
			"parent":   parentID,
		}
		if chronicleID != "" {
			detail["chronicle"] = chronicleID
		}
		e.emit(Event{
			Time:       target,
			Type:       EventSettlementFounded,
			Subjects:   []string{newID},
			Author:     chronicleID,
			After:      []Field{{Name: "population", Value: satPop}, {Name: "capacity", Value: targetCell.Capacity}},
			Reason:     "population pressure founds a satellite settlement",
			Importance: 0.3,
			Recorded:   literate && 0.3 >= recordImportance,
			Evidence:   Derived,
			Detail:     detail,
		})
	}
	if foundedAny {
		e.travel = buildTravelGraph(e.settlements, e.sub.RadiusKm, e.cfg)
	}
}

// setResourceStock sets the stock of kind in s.Resources to v, leaving the
// other stocks and the fixed resource order unchanged.
func setResourceStock(s *Settlement, kind ResourceKind, v float64) {
	for i := range s.Resources {
		if s.Resources[i].Kind == kind {
			s.Resources[i].Stock = v
			return
		}
	}
	s.Resources = append(s.Resources, ResourceStock{Kind: kind, Stock: v})
}

// conflictMechanism lets a scarce settlement raid one-hop transport
// neighbours that have more food, killing people on both sides and taking
// food.
type conflictMechanism struct{}

func (conflictMechanism) info() MechanismInfo {
	return MechanismInfo{
		Name:        "conflict",
		Phase:       PhaseConflict,
		Stream:      streamConflict,
		Description: "Scarce settlements may raid richer neighbours for food; both sides lose people and the raiders take food.",
	}
}

func (conflictMechanism) step(e *Engine, stepIndex uint64, target Time) {
	cfg := e.cfg
	n := len(e.settlements)
	for i := 0; i < n; i++ {
		s := &e.settlements[i]
		if s.Abandoned || s.Population <= 0 || s.NeedSatisfaction >= 1 {
			continue
		}
		if cfg.RaidChance <= 0 || cfg.RaidShare <= 0 {
			continue
		}
		attackerPopBefore := s.Population
		attackerFoodBefore := resourceStock(s.Resources, ResourceFood)

		// Pick the one-hop neighbour with the most food, if any has more food
		// than the attacker. Ties go to the lower settlement index.
		bestIdx := -1
		bestFood := 0.0
		for _, neighbourID := range e.neighborsOf(s.ID) {
			j := e.settlementIndex(neighbourID)
			if j < 0 || j == i {
				continue
			}
			candidate := &e.settlements[j]
			if candidate.Abandoned || candidate.Population <= 0 {
				continue
			}
			food := resourceStock(candidate.Resources, ResourceFood)
			if !(food > attackerFoodBefore) {
				continue
			}
			if bestIdx < 0 || food > bestFood || (food == bestFood && j < bestIdx) {
				bestIdx = j
				bestFood = food
			}
		}
		if bestIdx < 0 {
			continue
		}

		draw := newStream(cfg.Seed, streamConflict, uint64(i), uint64(stepIndex)+1).Float64()
		if draw >= cfg.RaidChance {
			continue
		}
		raiders := attackerPopBefore * cfg.RaidShare
		if raiders < 1 {
			continue
		}

		dst := &e.settlements[bestIdx]
		defenderPopBefore := dst.Population
		defenderFoodBefore := resourceStock(dst.Resources, ResourceFood)

		attackerDeaths := math.Min(attackerPopBefore, raiders*cfg.RaidMortality)
		defenderDeaths := math.Min(defenderPopBefore, raiders*cfg.RaidMortality)
		attackerPopAfter := attackerPopBefore - attackerDeaths
		if attackerPopAfter < 0 {
			attackerPopAfter = 0
		}
		defenderPopAfter := defenderPopBefore - defenderDeaths
		if defenderPopAfter < 0 {
			defenderPopAfter = 0
		}

		lootWanted := math.Min(defenderFoodBefore, defenderFoodBefore*cfg.RaidShare)
		attackerCap := cfg.StorageYears * attackerPopAfter * cfg.ConsumptionPerCapita
		room := math.Max(0, attackerCap-attackerFoodBefore)
		loot := math.Min(lootWanted, room)
		attackerFoodAfter := attackerFoodBefore + loot
		defenderFoodAfter := defenderFoodBefore - loot
		if defenderFoodAfter < 0 {
			defenderFoodAfter = 0
		}

		s.Population = attackerPopAfter
		dst.Population = defenderPopAfter
		setResourceStock(s, ResourceFood, attackerFoodAfter)
		setResourceStock(dst, ResourceFood, defenderFoodAfter)
		if p, ok := e.patches[s.ID]; ok {
			reconcilePatch(p, s.Population)
		}
		if p, ok := e.patches[dst.ID]; ok {
			reconcilePatch(p, dst.Population)
		}

		_, _, attackerLeader, _ := e.speakerAt(s.ID)
		_, _, defenderLeader, _ := e.speakerAt(dst.ID)
		ev := Event{
			Time:     target,
			Type:     EventRaid,
			Subjects: []string{s.ID, dst.ID},
			Before: []Field{
				{Name: "attacker_population", Value: attackerPopBefore},
				{Name: "defender_population", Value: defenderPopBefore},
				{Name: "attacker_food", Value: attackerFoodBefore},
				{Name: "defender_food", Value: defenderFoodBefore},
			},
			After: []Field{
				{Name: "attacker_population", Value: attackerPopAfter},
				{Name: "defender_population", Value: defenderPopAfter},
				{Name: "attacker_food", Value: attackerFoodAfter},
				{Name: "defender_food", Value: defenderFoodAfter},
				{Name: "attacker_deaths", Value: attackerDeaths},
				{Name: "defender_deaths", Value: defenderDeaths},
				{Name: "loot", Value: loot},
			},
			Cause:      s.LastScarcity,
			Reason:     "a scarce settlement raided a neighbour for food",
			Importance: 0.7,
			Recorded:   e.isLiterate(s.ID) || e.isLiterate(dst.ID),
			Evidence:   Derived,
			Detail: map[string]string{
				"attacker":              s.ID,
				"defender":              dst.ID,
				"raiders":               fmt.Sprintf("%.6f", raiders),
				"attacker_deaths":       fmt.Sprintf("%.6f", attackerDeaths),
				"defender_deaths":       fmt.Sprintf("%.6f", defenderDeaths),
				"loot":                  fmt.Sprintf("%.6f", loot),
				"attacker_satisfaction": fmt.Sprintf("%.6f", s.NeedSatisfaction),
				"defender_satisfaction": fmt.Sprintf("%.6f", dst.NeedSatisfaction),
				"attacker_leader":       attackerLeader,
				"defender_leader":       defenderLeader,
			},
		}
		e.attachContributors(&ev, s.ID, EventScarcity)
		e.emit(ev)
	}
}

// settlementFateMechanism abandons settlements whose population has fallen
// below one person.
type settlementFateMechanism struct{}

func (settlementFateMechanism) info() MechanismInfo {
	return MechanismInfo{
		Name:        "settlement-fate",
		Phase:       PhaseSettlement,
		Description: "Abandons settlements whose population falls below one person and journals the event.",
	}
}

func (settlementFateMechanism) step(e *Engine, stepIndex uint64, target Time) {
	for i := range e.settlements {
		s := &e.settlements[i]
		if s.Abandoned || s.Population >= abandonPopulation {
			continue
		}
		cause := EventID("")
		if s.LastFamine != "" {
			for j := len(e.events) - 1; j >= 0; j-- {
				ev := e.events[j]
				if ev.Time < target {
					break
				}
				if ev.ID == s.LastFamine && ev.Time == target {
					cause = ev.ID
					break
				}
			}
		}
		e.abandon(s, target, cause)
	}
}
