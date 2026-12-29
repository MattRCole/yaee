// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"fmt"
	"math"
	"strings"

	"github.com/mattrcole/yaee/simulation/internal/cerrs"
)

// ErrInvalidConfig is wrapped by every error that Config.Validate returns.
const ErrInvalidConfig = cerrs.Error("simulation: invalid config")

// Config is the configuration of a simulation. It is plain data and
// round-trips through its JSON encoding. Start from DefaultConfig and change
// fields; the zero value is not valid.
type Config struct {
	// Seed is the master random seed. Every random draw is derived from it
	// and from the entity and step it belongs to; nothing reads the clock.
	// Default 1.
	Seed uint64 `json:"seed"`

	// StepDays is the length of one simulation step in days. Default 365.
	StepDays int `json:"step_days"`

	// CellDegrees is the side of one coarse substrate cell in degrees of
	// latitude and longitude. Smaller cells mean finer habitat detail and
	// more settlements. Default 5.
	CellDegrees float64 `json:"cell_degrees"`

	// CarryingCapacityPerKm2 is the number of people supported per km² of
	// fully suitable land. Default 2.
	CarryingCapacityPerKm2 float64 `json:"carrying_capacity_per_km2"`

	// MinimumCapacity is the smallest carrying capacity, in persons, at
	// which a settlement is founded. Default 5000.
	MinimumCapacity float64 `json:"minimum_capacity"`

	// GrowthRatePerYear is the logistic growth rate, per year, at
	// populations far below carrying capacity. Default 0.02.
	GrowthRatePerYear float64 `json:"growth_rate_per_year"`

	// ConsumptionPerCapita is the food one person eats in a year, in
	// person-years. Default 1.
	ConsumptionPerCapita float64 `json:"consumption_per_capita"`

	// YieldPerCapita is the food one person produces in a year at a harvest
	// index of 1, in person-years. Default 1.05.
	YieldPerCapita float64 `json:"yield_per_capita"`

	// WaterConsumptionPerCapita is the water one person consumes in a year,
	// in person-years. It must be greater than 0. Default 1.
	WaterConsumptionPerCapita float64 `json:"water_consumption_per_capita"`

	// WaterYieldPerCapita is the water one person produces in a year at
	// supply factor 1, in person-years. It must be greater than 0. Default
	// 1.5.
	WaterYieldPerCapita float64 `json:"water_yield_per_capita"`

	// FuelConsumptionPerCapita is the fuel one person consumes in a year, in
	// person-years. It must be greater than 0. Default 1.
	FuelConsumptionPerCapita float64 `json:"fuel_consumption_per_capita"`

	// FuelYieldPerCapita is the fuel one person produces in a year at supply
	// factor 1, in person-years. It must be greater than 0. Default 1.5.
	FuelYieldPerCapita float64 `json:"fuel_yield_per_capita"`

	// HarvestMean is the mean annual harvest index. Default 1.
	HarvestMean float64 `json:"harvest_mean"`

	// HarvestStdDev is the standard deviation of the annual harvest index.
	// Default 0.25.
	HarvestStdDev float64 `json:"harvest_std_dev"`

	// PoorHarvestThreshold is the harvest index below which a poor harvest
	// is journaled. Default 0.75.
	PoorHarvestThreshold float64 `json:"poor_harvest_threshold"`

	// StorageYears is the number of years of consumption a settlement can
	// store, applied to each of food, water, and fuel. Default 3.
	StorageYears float64 `json:"storage_years"`

	// ScarcityMortality is the share of population that dies in one step at
	// total absence of water or fuel. It must be finite and in [0, 1].
	// Default 0.1.
	ScarcityMortality float64 `json:"scarcity_mortality"`

	// LiteracyRate is the share of settlements, drawn at founding, that keep
	// a chronicle and a census. Default 0.5.
	LiteracyRate float64 `json:"literacy_rate"`

	// CensusYears is the number of years between recorded censuses of a
	// literate settlement. Default 10.
	CensusYears int `json:"census_years"`

	// MaxSettlements caps the number of settlements founded at the start.
	// 0 means no cap. Default 0.
	MaxSettlements int `json:"max_settlements"`

	// SurpriseBudget is the largest share of a settlement's carrying
	// capacity that one materialization may revise, downward, when fine
	// detail contradicts the coarse estimate. Default 0.05.
	SurpriseBudget float64 `json:"surprise_budget"`

	// HeightAttribute names the per-sample float64 attribute read as
	// elevation. Empty tries "eroded_elevation" and then "elevation".
	HeightAttribute string `json:"height_attribute,omitempty"`

	// TravelSpeedKmPerDay is the overland speed of a telling, in km per day.
	// It must be greater than 0. Default 30.
	TravelSpeedKmPerDay float64 `json:"travel_speed_km_per_day"`

	// TravelNeighbors is the number of nearest settlements each settlement is
	// connected to in the transport graph. 0 makes a graph with no edges and
	// so no tellings. Default 3.
	TravelNeighbors int `json:"travel_neighbors"`

	// TellingMaxHops is the maximum number of graph edges a telling may
	// travel. A telling that has arrived after this many hops is not relayed.
	// Default 2.
	TellingMaxHops int `json:"telling_max_hops"`

	// TellingDecay multiplies a telling's confidence at each relay hop. It
	// must be greater than 0 and at most 1. Default 0.85.
	TellingDecay float64 `json:"telling_decay"`

	// TellingDrift is the relative standard deviation of numeric drift per
	// relay hop. 0 disables drift. Default 0.25.
	TellingDrift float64 `json:"telling_drift"`

	// FamineFearGrowthPenalty is the share of logistic growth removed at full
	// confidence when a settlement believes a famine is happening elsewhere
	// ("famine_nearby"). 0 removes nothing. Default 0.5.
	FamineFearGrowthPenalty float64 `json:"famine_fear_growth_penalty"`

	// RiverMinDrainageKm2 is the least drainage area, in km², for a land
	// sample to count as a river sample. It is read from the world's
	// drainage_area attribute (written by the erosion module) when present.
	// Default 10000.
	RiverMinDrainageKm2 float64 `json:"river_min_drainage_km2"`

	// LakeMinDepthKm is the least lake depth, in km, for a land sample to
	// count as a lake sample. It is read from the world's lake_depth attribute
	// (written by the erosion module) when present. Default 0.01.
	LakeMinDepthKm float64 `json:"lake_min_depth_km"`

	// GameRegeneration is the share of the gap between a settlement's game
	// stock and its cell's fauna carrying density that regenerates per step.
	// Must be finite and in [0, 1]. Default 0.1.
	GameRegeneration float64 `json:"game_regeneration"`

	// ForestRegeneration is the share of the gap between a settlement's
	// forest stock and its cell's flora carrying density that regenerates per
	// step. Must be finite and in [0, 1]. Default 0.1.
	ForestRegeneration float64 `json:"forest_regeneration"`

	// GameHarvestAtCapacity is the share of the game stock harvested per step
	// when population equals capacity. Must be finite and in [0, 1]. Default
	// 0.5.
	GameHarvestAtCapacity float64 `json:"game_harvest_at_capacity"`

	// ForestHarvestAtCapacity is the share of the forest stock harvested per
	// step when population equals capacity. Must be finite and in [0, 1].
	// Default 0.3.
	ForestHarvestAtCapacity float64 `json:"forest_harvest_at_capacity"`

	// GameYieldPerCapita is the wild food one person produces in a year at
	// game density 1, in person-years. Must be finite and >= 0. Default 0.1.
	GameYieldPerCapita float64 `json:"game_yield_per_capita"`

	// DepletionThreshold is the share of carrying density below which a game
	// or forest stock is depleted (and journals an overhunting or
	// deforestation event on the transition). Must be finite, > 0, and <= 1.
	// Default 0.5.
	DepletionThreshold float64 `json:"depletion_threshold"`

	// MigrationRate is the share of a completely unsatisfied settlement's
	// population that may leave per step, scaled by (1 - NeedSatisfaction)
	// and capped by a destination's spare capacity. Must be finite and in
	// [0, 1]. Default 0.05.
	MigrationRate float64 `json:"migration_rate"`

	// SatelliteRadiusKm is the maximum great-circle distance, in km, from a
	// parent settlement's cell centre to a satellite target cell. Must be
	// finite and >= 0; 0 disables satellite founding. Default 1500.
	SatelliteRadiusKm float64 `json:"satellite_radius_km"`

	// SatellitePressure is the share of a satisfied settlement's effective
	// carrying capacity at which it may found a satellite settlement. Must be
	// finite, > 0, and <= 1. Default 0.8.
	SatellitePressure float64 `json:"satellite_pressure"`

	// RaidChance is the probability, per step, that a scarce settlement with a
	// richer neighbour raids it. Must be finite and in [0, 1]; 0 disables
	// raids. Default 0.25.
	RaidChance float64 `json:"raid_chance"`

	// RaidShare is the share of the population that goes on a raid and the
	// share of a defender's food stock the raiders try to take. Must be finite
	// and in (0, 1]. Default 0.1.
	RaidShare float64 `json:"raid_share"`

	// RaidMortality is the share of the raiding party that dies on each side
	// of a raid. Must be finite and in [0, 1]. Default 0.1.
	RaidMortality float64 `json:"raid_mortality"`

	// BeliefDecayPerStep is the share of confidence lost per step by a belief
	// learned from a telling that has not been refreshed. Must be finite and
	// in [0, 1]; 0 disables decay. Default 0.1.
	BeliefDecayPerStep float64 `json:"belief_decay_per_step"`
}

// DefaultConfig returns the Earth-like configuration for a default 25 km yaee
// world.
func DefaultConfig() Config {
	return Config{
		Seed:                      1,
		StepDays:                  DaysPerYear,
		CellDegrees:               5,
		CarryingCapacityPerKm2:    2,
		MinimumCapacity:           5000,
		GrowthRatePerYear:         0.02,
		ConsumptionPerCapita:      1,
		YieldPerCapita:            1.05,
		WaterConsumptionPerCapita: 1,
		WaterYieldPerCapita:       1.5,
		FuelConsumptionPerCapita:  1,
		FuelYieldPerCapita:        1.5,
		HarvestMean:               1,
		HarvestStdDev:             0.25,
		PoorHarvestThreshold:      0.75,
		StorageYears:              3,
		ScarcityMortality:         0.1,
		LiteracyRate:              0.5,
		CensusYears:               10,
		MaxSettlements:            0,
		SurpriseBudget:            0.05,
		TravelSpeedKmPerDay:       30,
		TravelNeighbors:           3,
		TellingMaxHops:            2,
		TellingDecay:              0.85,
		TellingDrift:              0.25,
		FamineFearGrowthPenalty:   0.5,
		RiverMinDrainageKm2:       10000,
		LakeMinDepthKm:            0.01,
		GameRegeneration:          0.1,
		ForestRegeneration:        0.1,
		GameHarvestAtCapacity:     0.5,
		ForestHarvestAtCapacity:   0.3,
		GameYieldPerCapita:        0.1,
		DepletionThreshold:        0.5,
		MigrationRate:             0.05,
		SatelliteRadiusKm:         1500,
		SatellitePressure:         0.8,
		RaidChance:                0.25,
		RaidShare:                 0.1,
		RaidMortality:             0.1,
		BeliefDecayPerStep:        0.1,
	}
}

// Validate returns an error wrapping ErrInvalidConfig, naming the first
// invalid field, or nil when c is valid.
func (c Config) Validate() error {
	var problems []string
	if c.StepDays <= 0 {
		problems = append(problems, "StepDays must be greater than 0")
	}
	if c.StepDays > 36500 {
		problems = append(problems, "StepDays must be at most 36500")
	}
	if !(c.CellDegrees > 0) || c.CellDegrees > 90 {
		problems = append(problems, "CellDegrees must be greater than 0 and at most 90")
	}
	if !(c.CarryingCapacityPerKm2 > 0) {
		problems = append(problems, "CarryingCapacityPerKm2 must be greater than 0")
	}
	if c.MinimumCapacity < 0 {
		problems = append(problems, "MinimumCapacity must not be negative")
	}
	if c.GrowthRatePerYear < 0 {
		problems = append(problems, "GrowthRatePerYear must not be negative")
	}
	if !(c.ConsumptionPerCapita > 0) {
		problems = append(problems, "ConsumptionPerCapita must be greater than 0")
	}
	if c.YieldPerCapita < 0 {
		problems = append(problems, "YieldPerCapita must not be negative")
	}
	if !(c.WaterConsumptionPerCapita > 0) {
		problems = append(problems, "WaterConsumptionPerCapita must be greater than 0")
	}
	if !(c.WaterYieldPerCapita > 0) {
		problems = append(problems, "WaterYieldPerCapita must be greater than 0")
	}
	if !(c.FuelConsumptionPerCapita > 0) {
		problems = append(problems, "FuelConsumptionPerCapita must be greater than 0")
	}
	if !(c.FuelYieldPerCapita > 0) {
		problems = append(problems, "FuelYieldPerCapita must be greater than 0")
	}
	if !(c.HarvestMean > 0) {
		problems = append(problems, "HarvestMean must be greater than 0")
	}
	if c.HarvestStdDev < 0 {
		problems = append(problems, "HarvestStdDev must not be negative")
	}
	if c.PoorHarvestThreshold < 0 || c.PoorHarvestThreshold > 1 {
		problems = append(problems, "PoorHarvestThreshold must be between 0 and 1")
	}
	if c.StorageYears <= 0 {
		problems = append(problems, "StorageYears must be greater than 0")
	}
	if math.IsNaN(c.ScarcityMortality) || math.IsInf(c.ScarcityMortality, 0) || c.ScarcityMortality < 0 || c.ScarcityMortality > 1 {
		problems = append(problems, "ScarcityMortality must be finite and between 0 and 1")
	}
	if c.LiteracyRate < 0 || c.LiteracyRate > 1 {
		problems = append(problems, "LiteracyRate must be between 0 and 1")
	}
	if c.CensusYears <= 0 {
		problems = append(problems, "CensusYears must be greater than 0")
	}
	if c.MaxSettlements < 0 {
		problems = append(problems, "MaxSettlements must not be negative")
	}
	if c.SurpriseBudget < 0 || c.SurpriseBudget > 1 {
		problems = append(problems, "SurpriseBudget must be between 0 and 1")
	}
	if !(c.TravelSpeedKmPerDay > 0) {
		problems = append(problems, "TravelSpeedKmPerDay must be greater than 0")
	}
	if c.TravelNeighbors < 0 {
		problems = append(problems, "TravelNeighbors must not be negative")
	}
	if c.TellingMaxHops < 0 {
		problems = append(problems, "TellingMaxHops must not be negative")
	}
	if !(c.TellingDecay > 0) || c.TellingDecay > 1 {
		problems = append(problems, "TellingDecay must be greater than 0 and at most 1")
	}
	if math.IsNaN(c.TellingDrift) || math.IsInf(c.TellingDrift, 0) || c.TellingDrift < 0 {
		problems = append(problems, "TellingDrift must be finite and not negative")
	}
	if c.FamineFearGrowthPenalty < 0 || c.FamineFearGrowthPenalty > 1 {
		problems = append(problems, "FamineFearGrowthPenalty must be between 0 and 1")
	}
	if !(c.RiverMinDrainageKm2 > 0) {
		problems = append(problems, "RiverMinDrainageKm2 must be greater than 0")
	}
	if !(c.LakeMinDepthKm > 0) {
		problems = append(problems, "LakeMinDepthKm must be greater than 0")
	}
	if math.IsNaN(c.GameRegeneration) || math.IsInf(c.GameRegeneration, 0) || c.GameRegeneration < 0 || c.GameRegeneration > 1 {
		problems = append(problems, "GameRegeneration must be finite and between 0 and 1")
	}
	if math.IsNaN(c.ForestRegeneration) || math.IsInf(c.ForestRegeneration, 0) || c.ForestRegeneration < 0 || c.ForestRegeneration > 1 {
		problems = append(problems, "ForestRegeneration must be finite and between 0 and 1")
	}
	if math.IsNaN(c.GameHarvestAtCapacity) || math.IsInf(c.GameHarvestAtCapacity, 0) || c.GameHarvestAtCapacity < 0 || c.GameHarvestAtCapacity > 1 {
		problems = append(problems, "GameHarvestAtCapacity must be finite and between 0 and 1")
	}
	if math.IsNaN(c.ForestHarvestAtCapacity) || math.IsInf(c.ForestHarvestAtCapacity, 0) || c.ForestHarvestAtCapacity < 0 || c.ForestHarvestAtCapacity > 1 {
		problems = append(problems, "ForestHarvestAtCapacity must be finite and between 0 and 1")
	}
	if math.IsNaN(c.GameYieldPerCapita) || math.IsInf(c.GameYieldPerCapita, 0) || c.GameYieldPerCapita < 0 {
		problems = append(problems, "GameYieldPerCapita must be finite and not negative")
	}
	if math.IsNaN(c.DepletionThreshold) || math.IsInf(c.DepletionThreshold, 0) || !(c.DepletionThreshold > 0) || c.DepletionThreshold > 1 {
		problems = append(problems, "DepletionThreshold must be finite, greater than 0, and at most 1")
	}
	if math.IsNaN(c.MigrationRate) || math.IsInf(c.MigrationRate, 0) || c.MigrationRate < 0 || c.MigrationRate > 1 {
		problems = append(problems, "MigrationRate must be finite and between 0 and 1")
	}
	if math.IsNaN(c.SatelliteRadiusKm) || math.IsInf(c.SatelliteRadiusKm, 0) || c.SatelliteRadiusKm < 0 {
		problems = append(problems, "SatelliteRadiusKm must be finite and not negative")
	}
	if math.IsNaN(c.SatellitePressure) || math.IsInf(c.SatellitePressure, 0) || !(c.SatellitePressure > 0) || c.SatellitePressure > 1 {
		problems = append(problems, "SatellitePressure must be finite, greater than 0, and at most 1")
	}
	if math.IsNaN(c.RaidChance) || math.IsInf(c.RaidChance, 0) || c.RaidChance < 0 || c.RaidChance > 1 {
		problems = append(problems, "RaidChance must be finite and between 0 and 1")
	}
	if math.IsNaN(c.RaidShare) || math.IsInf(c.RaidShare, 0) || !(c.RaidShare > 0) || c.RaidShare > 1 {
		problems = append(problems, "RaidShare must be finite, greater than 0, and at most 1")
	}
	if math.IsNaN(c.RaidMortality) || math.IsInf(c.RaidMortality, 0) || c.RaidMortality < 0 || c.RaidMortality > 1 {
		problems = append(problems, "RaidMortality must be finite and between 0 and 1")
	}
	if math.IsNaN(c.BeliefDecayPerStep) || math.IsInf(c.BeliefDecayPerStep, 0) || c.BeliefDecayPerStep < 0 || c.BeliefDecayPerStep > 1 {
		problems = append(problems, "BeliefDecayPerStep must be finite and between 0 and 1")
	}
	if len(problems) > 0 {
		return fmt.Errorf("%w: %s", ErrInvalidConfig, strings.Join(problems, "; "))
	}
	return nil
}
