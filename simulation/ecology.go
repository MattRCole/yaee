// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import "math"

// Names of the optional per-sample attributes read as ecology inputs.
const (
	// AttrFlora is the optional per-sample flora attribute (single-component
	// float64, 0 to 1). When present it overrides the biome-derived flora of
	// each cell.
	AttrFlora = "flora"
	// AttrFauna is the optional per-sample fauna attribute (single-component
	// float64, 0 to 1). When present it overrides the biome-derived fauna of
	// each cell.
	AttrFauna = "fauna"
)

// Stable biome names carried by Cell.Biome.
const (
	// BiomeOcean is a cell with no land samples at all (LandFraction == 0).
	BiomeOcean = "ocean"
	// BiomeIce is a cell colder than -10 °C.
	BiomeIce = "ice"
	// BiomeTundra is a cell from -10 °C up to 0 °C.
	BiomeTundra = "tundra"
	// BiomeAlpine is a cell at 0 °C or warmer and at least 3 km elevation.
	BiomeAlpine = "alpine"
	// BiomeBorealForest is a cell with relative precipitation at least 0.55
	// and temperature below 10 °C.
	BiomeBorealForest = "boreal_forest"
	// BiomeTemperateForest is a cell with relative precipitation at least
	// 0.55 and temperature from 10 °C up to 20 °C.
	BiomeTemperateForest = "temperate_forest"
	// BiomeTropicalForest is a cell with relative precipitation at least 0.55
	// and temperature at least 20 °C.
	BiomeTropicalForest = "tropical_forest"
	// BiomeTemperateGrassland is a cell with relative precipitation from 0.35
	// up to 0.55 and temperature below 20 °C.
	BiomeTemperateGrassland = "temperate_grassland"
	// BiomeSavanna is a cell with relative precipitation from 0.35 up to 0.55
	// and temperature at least 20 °C.
	BiomeSavanna = "savanna"
	// BiomeShrubland is a cell with relative precipitation from 0.15 up to
	// 0.35.
	BiomeShrubland = "shrubland"
	// BiomeDesert is a cell with relative precipitation below 0.15.
	BiomeDesert = "desert"
)

// Carrying-capacity ecology weights. The ecological factor of a cell is
// FloraCapacityWeight*Flora + FaunaCapacityWeight*Fauna. Both weights are
// greater than zero, so raising either value raises capacity when the
// cell's other factors are positive.
const (
	// FloraCapacityWeight is the share of flora in the ecological factor of
	// carrying capacity. Value 0.7.
	FloraCapacityWeight = 0.7
	// FaunaCapacityWeight is the share of fauna in the ecological factor of
	// carrying capacity. Value 0.3.
	FaunaCapacityWeight = 0.3

	// alpineElevationKm is the elevation, in km, at or above which a cell
	// that is 0 °C or warmer is classified alpine.
	alpineElevationKm = 3.0
)

// biomeFloraBase is the base vegetation productivity, 0 to 1, of each biome
// before the freshwater, temperature, and precipitation modifiers.
var biomeFloraBase = map[string]float64{
	BiomeOcean:              0,
	BiomeIce:                0.05,
	BiomeTundra:             0.20,
	BiomeAlpine:             0.20,
	BiomeDesert:             0.10,
	BiomeShrubland:          0.35,
	BiomeSavanna:            0.55,
	BiomeBorealForest:       0.65,
	BiomeTemperateGrassland: 0.70,
	BiomeTemperateForest:    0.85,
	BiomeTropicalForest:     1.00,
}

// biomeFaunaBase is the base wild animal resource density, 0 to 1, of each
// biome before the freshwater, temperature, and precipitation modifiers.
var biomeFaunaBase = map[string]float64{
	BiomeOcean:              0,
	BiomeIce:                0.05,
	BiomeTundra:             0.20,
	BiomeAlpine:             0.15,
	BiomeDesert:             0.12,
	BiomeShrubland:          0.40,
	BiomeSavanna:            0.80,
	BiomeBorealForest:       0.55,
	BiomeTemperateGrassland: 0.65,
	BiomeTemperateForest:    0.70,
	BiomeTropicalForest:     0.90,
}

// isKnownBiome reports whether name is one of the documented biome names.
func isKnownBiome(name string) bool {
	_, ok := biomeFloraBase[name]
	return ok
}

// classifyBiome returns the stable biome name of a cell from its mean
// temperature (°C), relative precipitation, mean elevation (km), and land
// fraction.
//
// The rules are checked in this order:
//
//  1. landFraction <= 0: "ocean".
//  2. temperatureC < -10: "ice".
//  3. temperatureC < 0: "tundra".
//  4. elevKm >= 3.0: "alpine".
//  5. precipitation < 0.15: "desert".
//  6. precipitation < 0.35: "shrubland".
//  7. precipitation < 0.55: "savanna" when temperatureC >= 20, otherwise
//     "temperate_grassland".
//  8. precipitation >= 0.55: "boreal_forest" when temperatureC < 10,
//     "temperate_forest" when temperatureC < 20, otherwise "tropical_forest".
//
// It is a pure deterministic function of its arguments.
func classifyBiome(temperatureC, precipitation, elevKm, landFraction float64) string {
	switch {
	case landFraction <= 0:
		return BiomeOcean
	case temperatureC < -10:
		return BiomeIce
	case temperatureC < 0:
		return BiomeTundra
	case elevKm >= alpineElevationKm:
		return BiomeAlpine
	case precipitation < 0.15:
		return BiomeDesert
	case precipitation < 0.35:
		return BiomeShrubland
	case precipitation < 0.55:
		if temperatureC >= 20 {
			return BiomeSavanna
		}
		return BiomeTemperateGrassland
	case temperatureC < 10:
		return BiomeBorealForest
	case temperatureC < 20:
		return BiomeTemperateForest
	default:
		return BiomeTropicalForest
	}
}

// ecologyTemperatureFactor is the temperature response used by flora and
// fauna, 0 to 1: smoothstep from -15 °C to 5 °C, falling back to 0 from
// 30 °C to 45 °C.
func ecologyTemperatureFactor(temperatureC float64) float64 {
	return smoothRamp(temperatureC, -15, 5) * (1 - smoothRamp(temperatureC, 30, 45))
}

// cellFlora returns the vegetation productivity of a cell, 0 to 1:
//
//	flora = clamp01(biomeFloraBase[biome]
//	    * (0.5 + 0.5*clamp01(freshwater))
//	    * (0.5 + 0.5*ecologyTemperatureFactor(temperature_c))
//	    * (0.5 + 0.5*clamp01(precipitation)))
//
// A cell with no land samples has flora 0.
func cellFlora(c Cell) float64 {
	if c.LandFraction <= 0 {
		return 0
	}
	base := biomeFloraBase[c.Biome]
	water := 0.5 + 0.5*clamp01Finite(c.Freshwater)
	temp := 0.5 + 0.5*ecologyTemperatureFactor(c.TemperatureC)
	precip := 0.5 + 0.5*clamp01Finite(c.Precipitation)
	return clamp01Finite(base * water * temp * precip)
}

// cellFauna returns the wild animal resource density of a cell, 0 to 1:
//
//	fauna = clamp01(biomeFaunaBase[biome]
//	    * (0.5 + 0.5*clamp01(freshwater))
//	    * (0.5 + 0.5*ecologyTemperatureFactor(temperature_c))
//	    * (0.5 + 0.5*clamp01(precipitation)))
//
// A cell with no land samples has fauna 0.
func cellFauna(c Cell) float64 {
	if c.LandFraction <= 0 {
		return 0
	}
	base := biomeFaunaBase[c.Biome]
	water := 0.5 + 0.5*clamp01Finite(c.Freshwater)
	temp := 0.5 + 0.5*ecologyTemperatureFactor(c.TemperatureC)
	precip := 0.5 + 0.5*clamp01Finite(c.Precipitation)
	return clamp01Finite(base * water * temp * precip)
}

// ecologyFactor combines a cell's flora and fauna into the 0 to 1 factor
// that scales carrying capacity: FloraCapacityWeight*flora +
// FaunaCapacityWeight*fauna.
func ecologyFactor(flora, fauna float64) float64 {
	return clamp01Finite(FloraCapacityWeight*clamp01Finite(flora) + FaunaCapacityWeight*clamp01Finite(fauna))
}

// clamp01Finite is clamp01 for a finite input; NaN and ±Inf become 0.
func clamp01Finite(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	return clamp01(x)
}
