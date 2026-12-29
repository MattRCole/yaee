// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"errors"
	"math"
	"testing"
)

func TestDefaultConfigValid(t *testing.T) {
	cfg := DefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("DefaultConfig is invalid: %v", err)
	}
}

func TestValidateRejectsEachField(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Config)
	}{
		{"StepDays zero", func(c *Config) { c.StepDays = 0 }},
		{"StepDays too large", func(c *Config) { c.StepDays = 40000 }},
		{"CellDegrees zero", func(c *Config) { c.CellDegrees = 0 }},
		{"CellDegrees too large", func(c *Config) { c.CellDegrees = 91 }},
		{"CarryingCapacityPerKm2 zero", func(c *Config) { c.CarryingCapacityPerKm2 = 0 }},
		{"MinimumCapacity negative", func(c *Config) { c.MinimumCapacity = -1 }},
		{"GrowthRatePerYear negative", func(c *Config) { c.GrowthRatePerYear = -0.1 }},
		{"ConsumptionPerCapita zero", func(c *Config) { c.ConsumptionPerCapita = 0 }},
		{"YieldPerCapita negative", func(c *Config) { c.YieldPerCapita = -1 }},
		{"WaterConsumptionPerCapita zero", func(c *Config) { c.WaterConsumptionPerCapita = 0 }},
		{"WaterConsumptionPerCapita negative", func(c *Config) { c.WaterConsumptionPerCapita = -1 }},
		{"WaterYieldPerCapita zero", func(c *Config) { c.WaterYieldPerCapita = 0 }},
		{"WaterYieldPerCapita negative", func(c *Config) { c.WaterYieldPerCapita = -1 }},
		{"FuelConsumptionPerCapita zero", func(c *Config) { c.FuelConsumptionPerCapita = 0 }},
		{"FuelConsumptionPerCapita negative", func(c *Config) { c.FuelConsumptionPerCapita = -1 }},
		{"FuelYieldPerCapita zero", func(c *Config) { c.FuelYieldPerCapita = 0 }},
		{"FuelYieldPerCapita negative", func(c *Config) { c.FuelYieldPerCapita = -1 }},
		{"ScarcityMortality negative", func(c *Config) { c.ScarcityMortality = -0.1 }},
		{"ScarcityMortality above one", func(c *Config) { c.ScarcityMortality = 1.1 }},
		{"ScarcityMortality NaN", func(c *Config) { c.ScarcityMortality = math.NaN() }},
		{"ScarcityMortality Inf", func(c *Config) { c.ScarcityMortality = math.Inf(1) }},
		{"HarvestMean zero", func(c *Config) { c.HarvestMean = 0 }},
		{"HarvestStdDev negative", func(c *Config) { c.HarvestStdDev = -1 }},
		{"PoorHarvestThreshold negative", func(c *Config) { c.PoorHarvestThreshold = -0.1 }},
		{"PoorHarvestThreshold above one", func(c *Config) { c.PoorHarvestThreshold = 1.1 }},
		{"StorageYears zero", func(c *Config) { c.StorageYears = 0 }},
		{"LiteracyRate negative", func(c *Config) { c.LiteracyRate = -0.1 }},
		{"LiteracyRate above one", func(c *Config) { c.LiteracyRate = 1.1 }},
		{"CensusYears zero", func(c *Config) { c.CensusYears = 0 }},
		{"MaxSettlements negative", func(c *Config) { c.MaxSettlements = -1 }},
		{"SurpriseBudget negative", func(c *Config) { c.SurpriseBudget = -0.1 }},
		{"SurpriseBudget above one", func(c *Config) { c.SurpriseBudget = 1.1 }},
		{"TravelSpeedKmPerDay zero", func(c *Config) { c.TravelSpeedKmPerDay = 0 }},
		{"TravelNeighbors negative", func(c *Config) { c.TravelNeighbors = -1 }},
		{"TellingMaxHops negative", func(c *Config) { c.TellingMaxHops = -1 }},
		{"TellingDecay zero", func(c *Config) { c.TellingDecay = 0 }},
		{"TellingDecay above one", func(c *Config) { c.TellingDecay = 1.1 }},
		{"FamineFearGrowthPenalty negative", func(c *Config) { c.FamineFearGrowthPenalty = -0.1 }},
		{"FamineFearGrowthPenalty above one", func(c *Config) { c.FamineFearGrowthPenalty = 1.1 }},
		{"RiverMinDrainageKm2 zero", func(c *Config) { c.RiverMinDrainageKm2 = 0 }},
		{"RiverMinDrainageKm2 negative", func(c *Config) { c.RiverMinDrainageKm2 = -1 }},
		{"LakeMinDepthKm zero", func(c *Config) { c.LakeMinDepthKm = 0 }},
		{"LakeMinDepthKm negative", func(c *Config) { c.LakeMinDepthKm = -0.1 }},
		{"TellingDrift negative", func(c *Config) { c.TellingDrift = -0.1 }},
		{"TellingDrift NaN", func(c *Config) { c.TellingDrift = math.NaN() }},
		{"TellingDrift Inf", func(c *Config) { c.TellingDrift = math.Inf(1) }},
		{"GameRegeneration negative", func(c *Config) { c.GameRegeneration = -0.1 }},
		{"GameRegeneration above one", func(c *Config) { c.GameRegeneration = 1.1 }},
		{"GameRegeneration NaN", func(c *Config) { c.GameRegeneration = math.NaN() }},
		{"GameRegeneration Inf", func(c *Config) { c.GameRegeneration = math.Inf(1) }},
		{"ForestRegeneration negative", func(c *Config) { c.ForestRegeneration = -0.1 }},
		{"ForestRegeneration above one", func(c *Config) { c.ForestRegeneration = 1.1 }},
		{"ForestRegeneration NaN", func(c *Config) { c.ForestRegeneration = math.NaN() }},
		{"ForestRegeneration Inf", func(c *Config) { c.ForestRegeneration = math.Inf(1) }},
		{"GameHarvestAtCapacity negative", func(c *Config) { c.GameHarvestAtCapacity = -0.1 }},
		{"GameHarvestAtCapacity above one", func(c *Config) { c.GameHarvestAtCapacity = 1.1 }},
		{"GameHarvestAtCapacity NaN", func(c *Config) { c.GameHarvestAtCapacity = math.NaN() }},
		{"ForestHarvestAtCapacity negative", func(c *Config) { c.ForestHarvestAtCapacity = -0.1 }},
		{"ForestHarvestAtCapacity above one", func(c *Config) { c.ForestHarvestAtCapacity = 1.1 }},
		{"ForestHarvestAtCapacity Inf", func(c *Config) { c.ForestHarvestAtCapacity = math.Inf(1) }},
		{"GameYieldPerCapita negative", func(c *Config) { c.GameYieldPerCapita = -0.1 }},
		{"GameYieldPerCapita NaN", func(c *Config) { c.GameYieldPerCapita = math.NaN() }},
		{"GameYieldPerCapita Inf", func(c *Config) { c.GameYieldPerCapita = math.Inf(1) }},
		{"DepletionThreshold zero", func(c *Config) { c.DepletionThreshold = 0 }},
		{"DepletionThreshold negative", func(c *Config) { c.DepletionThreshold = -0.1 }},
		{"DepletionThreshold above one", func(c *Config) { c.DepletionThreshold = 1.1 }},
		{"DepletionThreshold NaN", func(c *Config) { c.DepletionThreshold = math.NaN() }},
		{"DepletionThreshold Inf", func(c *Config) { c.DepletionThreshold = math.Inf(1) }},
		{"MigrationRate negative", func(c *Config) { c.MigrationRate = -0.1 }},
		{"MigrationRate above one", func(c *Config) { c.MigrationRate = 1.1 }},
		{"MigrationRate NaN", func(c *Config) { c.MigrationRate = math.NaN() }},
		{"MigrationRate Inf", func(c *Config) { c.MigrationRate = math.Inf(1) }},
		{"SatelliteRadiusKm negative", func(c *Config) { c.SatelliteRadiusKm = -1 }},
		{"SatelliteRadiusKm NaN", func(c *Config) { c.SatelliteRadiusKm = math.NaN() }},
		{"SatelliteRadiusKm Inf", func(c *Config) { c.SatelliteRadiusKm = math.Inf(1) }},
		{"SatellitePressure zero", func(c *Config) { c.SatellitePressure = 0 }},
		{"SatellitePressure negative", func(c *Config) { c.SatellitePressure = -0.1 }},
		{"SatellitePressure above one", func(c *Config) { c.SatellitePressure = 1.1 }},
		{"SatellitePressure NaN", func(c *Config) { c.SatellitePressure = math.NaN() }},
		{"SatellitePressure Inf", func(c *Config) { c.SatellitePressure = math.Inf(1) }},
		{"RaidChance negative", func(c *Config) { c.RaidChance = -0.1 }},
		{"RaidChance above one", func(c *Config) { c.RaidChance = 1.1 }},
		{"RaidChance NaN", func(c *Config) { c.RaidChance = math.NaN() }},
		{"RaidChance Inf", func(c *Config) { c.RaidChance = math.Inf(1) }},
		{"RaidShare zero", func(c *Config) { c.RaidShare = 0 }},
		{"RaidShare negative", func(c *Config) { c.RaidShare = -0.1 }},
		{"RaidShare above one", func(c *Config) { c.RaidShare = 1.1 }},
		{"RaidShare NaN", func(c *Config) { c.RaidShare = math.NaN() }},
		{"RaidShare Inf", func(c *Config) { c.RaidShare = math.Inf(1) }},
		{"RaidMortality negative", func(c *Config) { c.RaidMortality = -0.1 }},
		{"RaidMortality above one", func(c *Config) { c.RaidMortality = 1.1 }},
		{"RaidMortality NaN", func(c *Config) { c.RaidMortality = math.NaN() }},
		{"RaidMortality Inf", func(c *Config) { c.RaidMortality = math.Inf(1) }},
		{"BeliefDecayPerStep negative", func(c *Config) { c.BeliefDecayPerStep = -0.1 }},
		{"BeliefDecayPerStep above one", func(c *Config) { c.BeliefDecayPerStep = 1.1 }},
		{"BeliefDecayPerStep NaN", func(c *Config) { c.BeliefDecayPerStep = math.NaN() }},
		{"BeliefDecayPerStep Inf", func(c *Config) { c.BeliefDecayPerStep = math.Inf(1) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := DefaultConfig()
			tc.change(&cfg)
			err := cfg.Validate()
			if err == nil {
				t.Fatal("Validate accepted an invalid config")
			}
			if !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("error %v does not wrap ErrInvalidConfig", err)
			}
		})
	}
}
