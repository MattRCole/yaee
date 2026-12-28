// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/simulation/internal/cerrs"
)

// ErrNoWorld means the substrate was asked about a nil or empty world.
const ErrNoWorld = cerrs.Error("simulation: no world")

const (
	attrTemperature   = "temperature_c"
	attrPrecipitation = "precipitation"
	attrErodedHeight  = "eroded_elevation"

	// kmPerDegree is one degree of great-circle arc on a sphere of radius
	// 6370 km, in km.
	kmPerDegree = 6370 * math.Pi / 180

	// substrateSamplesPerSide is the number of samples queried along each
	// side of a coarse cell to estimate its land fraction and means.
	substrateSamplesPerSide = 3
)

// Substrate is the static world the simulation reads: coarse cells of equal
// latitude/longitude size, each with the terrain, climate, hydrology, and
// habitability derived from one yaee world. It is read-only after NewSubstrate
// returns.
//
// It reads elevation and, when present, the temperature_c, precipitation,
// drainage_area, receiver, filled_elevation, lake_depth, flora, and fauna
// attributes written by the weather, erosion, and ecology stages. When
// temperature or precipitation is absent it uses a documented
// latitude/elevation fallback so a bare yaee world still runs. River samples
// come from every world sample whose elevation is above sea level and whose
// drainage area is at least Config.RiverMinDrainageKm2; lake samples come from
// land samples whose lake depth is at least Config.LakeMinDepthKm. Without
// those attributes no sample is a river or lake sample and the water factor
// falls back to precipitation.
//
// Each cell also gets a biome derived from its climate, and flora (vegetation
// productivity) and fauna (wild animal resource density), both in [0, 1]. When
// the world has no flora or fauna attribute they are derived from the biome,
// freshwater, temperature, and precipitation; when it does, the per-sample
// attribute's cell mean is used instead and named in FloraAttribute or
// FaunaAttribute. Carrying capacity is driven by both flora and fauna; see
// docs/ecology-contract.md.
type Substrate struct {
	// RadiusKm is the world's radius, in km.
	RadiusKm float64 `json:"radius_km"`
	// CellDegrees is the nominal side of a cell, in degrees.
	CellDegrees float64 `json:"cell_degrees"`
	// Rows and Cols are the cell grid dimensions.
	Rows int `json:"rows"`
	Cols int `json:"cols"`
	// Cells are the grid cells, row-major from the south pole, west to east.
	// Cell index is Row*Cols + Col.
	Cells []Cell `json:"cells"`
	// HeightAttribute is the attribute read as elevation.
	HeightAttribute string `json:"height_attribute"`
	// TemperatureAttribute is the attribute read as temperature, or empty
	// when the fallback was used.
	TemperatureAttribute string `json:"temperature_attribute,omitempty"`
	// PrecipitationAttribute is the attribute read as precipitation, or
	// empty when the fallback was used.
	PrecipitationAttribute string `json:"precipitation_attribute,omitempty"`
	// DrainageAttribute is the attribute read as drainage area ("drainage_area"),
	// or empty when the world has none.
	DrainageAttribute string `json:"drainage_attribute,omitempty"`
	// ReceiverAttribute is the attribute read as the downstream sample
	// ("receiver"), or empty when the world has none.
	ReceiverAttribute string `json:"receiver_attribute,omitempty"`
	// RiverMinDrainageKm2 is the drainage-area threshold, in km², that made a
	// land sample a river sample.
	RiverMinDrainageKm2 float64 `json:"river_min_drainage_km2"`
	// FilledElevationAttribute is the attribute read as the spill surface
	// ("filled_elevation"), or empty when the world has none.
	FilledElevationAttribute string `json:"filled_elevation_attribute,omitempty"`
	// LakeDepthAttribute is the attribute read as lake depth ("lake_depth"),
	// or empty when the world has none.
	LakeDepthAttribute string `json:"lake_depth_attribute,omitempty"`
	// LakeMinDepthKm is the depth threshold, in km, that made a land sample a
	// lake sample.
	LakeMinDepthKm float64 `json:"lake_min_depth_km"`
	// FloraAttribute is the attribute read as per-cell flora ("flora"), or
	// empty when flora was derived from the biome and climate.
	FloraAttribute string `json:"flora_attribute,omitempty"`
	// FaunaAttribute is the attribute read as per-cell fauna ("fauna"), or
	// empty when fauna was derived from the biome and climate.
	FaunaAttribute string `json:"fauna_attribute,omitempty"`
	// Hash is the SHA-256 of the substrate's cell table and radius, as hex.
	Hash string `json:"hash"`
}

// Cell is one coarse substrate cell.
type Cell struct {
	Index int `json:"index"`
	Row   int `json:"row"`
	Col   int `json:"col"`
	// Lat and Lon are the cell centre, in degrees, with longitude in
	// [-180, 180) and latitude in [-90, 90].
	Lat float64 `json:"lat_deg"`
	Lon float64 `json:"lon_deg"`
	// AreaKm2 is the cell's spherical area, in km².
	AreaKm2 float64 `json:"area_km2"`
	// LandFraction is the share of the cell's samples above sea level.
	LandFraction float64 `json:"land_fraction"`
	// ElevationKm is the mean elevation over the cell's samples, in km.
	ElevationKm float64 `json:"elevation_km"`
	// TemperatureC is the mean temperature, in °C.
	TemperatureC float64 `json:"temperature_c"`
	// Precipitation is the mean relative annual precipitation.
	Precipitation float64 `json:"precipitation"`
	// CoastDistanceKm is the great-circle distance to the centre of the
	// nearest mostly-water cell, in km; 0 for a water cell.
	CoastDistanceKm float64 `json:"coast_distance_km"`
	// LandSamples is the number of world samples above sea level in the cell.
	LandSamples int `json:"land_samples"`
	// RiverSamples is the number of river samples in the cell: land samples
	// whose drainage area is at least Config.RiverMinDrainageKm2.
	RiverSamples int `json:"river_samples"`
	// RiverShare is RiverSamples / LandSamples, or 0 when there are no land
	// samples.
	RiverShare float64 `json:"river_share"`
	// MaxDrainageAreaKm2 is the greatest drainage area among the cell's land
	// samples, in km²; 0 when the world has no drainage_area attribute or the
	// cell has no land.
	MaxDrainageAreaKm2 float64 `json:"max_drainage_area_km2"`
	// LakeSamples is the number of lake samples in the cell: land samples
	// whose lake depth is at least Config.LakeMinDepthKm.
	LakeSamples int `json:"lake_samples"`
	// LakeShare is LakeSamples / LandSamples, or 0 when there are no land
	// samples.
	LakeShare float64 `json:"lake_share"`
	// MaxLakeDepthKm is the greatest lake depth among the cell's land samples,
	// in km; 0 when the world has no lake_depth attribute or the cell has no
	// land.
	MaxLakeDepthKm float64 `json:"max_lake_depth_km"`
	// Freshwater is the water-availability factor from 0 to 1 used for
	// suitability: 1 when the cell contains at least one river or lake sample,
	// else precipitation clamped to [0, 1].
	Freshwater float64 `json:"freshwater"`
	// Biome is the stable biome name derived from the cell's temperature,
	// precipitation, elevation, and land fraction: one of "ocean", "ice",
	// "tundra", "alpine", "boreal_forest", "temperate_forest",
	// "temperate_grassland", "shrubland", "desert", "savanna", or
	// "tropical_forest".
	Biome string `json:"biome"`
	// Flora is the vegetation productivity factor from 0 to 1: the mean of the
	// world's flora attribute when present, otherwise derived from the biome,
	// freshwater, temperature, and precipitation.
	Flora float64 `json:"flora"`
	// Fauna is the wild animal resource density from 0 to 1: the mean of the
	// world's fauna attribute when present, otherwise derived from the biome,
	// freshwater, temperature, and precipitation.
	Fauna float64 `json:"fauna"`
	// Suitability is the share of land that is habitable, 0 to 1.
	Suitability float64 `json:"suitability"`
	// HabitableAreaKm2 is AreaKm2 * LandFraction * Suitability.
	HabitableAreaKm2 float64 `json:"habitable_area_km2"`
	// Capacity is the carrying capacity in persons.
	Capacity float64 `json:"capacity"`
}

// IsWater reports whether the cell is mostly water.
func (c Cell) IsWater() bool { return c.LandFraction < 0.5 }

// NewSubstrate builds the coarse substrate of w with cfg's cell size, capacity
// rate, and height attribute choice.
//
// It returns an error wrapping ErrNoWorld for a nil or empty world, an error
// naming the attribute when Config.HeightAttribute names one the world does
// not have, and an error naming "flora" or "fauna" when that optional
// attribute is present with the wrong number of values.
func NewSubstrate(w *yaee.World, cfg Config) (*Substrate, error) {
	if w == nil || w.NumSamples() == 0 {
		return nil, fmt.Errorf("%w: the world is nil or has no samples", ErrNoWorld)
	}
	if !(cfg.CellDegrees > 0) || cfg.CellDegrees > 90 {
		return nil, fmt.Errorf("%w: CellDegrees must be greater than 0 and at most 90", ErrInvalidConfig)
	}

	height, heightName, err := findAttribute(w, cfg.HeightAttribute, []string{attrErodedHeight, yaee.AttrElevation})
	if err != nil {
		return nil, fmt.Errorf("simulation: height attribute: %w", err)
	}
	temperature, temperatureName := findOptionalAttribute(w, attrTemperature)
	precipitation, precipitationName := findOptionalAttribute(w, attrPrecipitation)
	drainage, drainageName := findOptionalAttribute(w, AttrDrainageArea)
	receiverName := ""
	if a := w.Attribute(AttrReceiver); a != nil && a.Type == yaee.Int32 && a.Components == 1 && len(a.Int32s) == w.NumSamples() {
		receiverName = AttrReceiver
	}
	_, filledName := findOptionalAttribute(w, AttrFilledElevation)
	lakeDepth, lakeDepthName := findOptionalAttribute(w, AttrLakeDepth)
	flora, floraName := findOptionalAttribute(w, AttrFlora)
	if flora != nil && len(flora) != w.NumSamples() {
		return nil, fmt.Errorf("simulation: flora attribute: %q has %d values, want %d", AttrFlora, len(flora), w.NumSamples())
	}
	fauna, faunaName := findOptionalAttribute(w, AttrFauna)
	if fauna != nil && len(fauna) != w.NumSamples() {
		return nil, fmt.Errorf("simulation: fauna attribute: %q has %d values, want %d", AttrFauna, len(fauna), w.NumSamples())
	}

	loc, err := yaee.NewLocator(w)
	if err != nil {
		return nil, err
	}

	rows := int(math.Round(180 / cfg.CellDegrees))
	if rows < 1 {
		rows = 1
	}
	cols := int(math.Round(360 / cfg.CellDegrees))
	if cols < 1 {
		cols = 1
	}
	stepLat := 180 / float64(rows)
	stepLon := 360 / float64(cols)

	radius := w.Config.Radius
	sub := &Substrate{
		RadiusKm:                 radius,
		CellDegrees:              cfg.CellDegrees,
		Rows:                     rows,
		Cols:                     cols,
		Cells:                    make([]Cell, rows*cols),
		HeightAttribute:          heightName,
		TemperatureAttribute:     temperatureName,
		PrecipitationAttribute:   precipitationName,
		DrainageAttribute:        drainageName,
		ReceiverAttribute:        receiverName,
		RiverMinDrainageKm2:      cfg.RiverMinDrainageKm2,
		FilledElevationAttribute: filledName,
		LakeDepthAttribute:       lakeDepthName,
		LakeMinDepthKm:           cfg.LakeMinDepthKm,
		FloraAttribute:           floraName,
		FaunaAttribute:           faunaName,
	}

	for row := 0; row < rows; row++ {
		latLo := -90 + float64(row)*stepLat
		latHi := latLo + stepLat
		sinLo := math.Sin(latLo * math.Pi / 180)
		sinHi := math.Sin(latHi * math.Pi / 180)
		lat := (latLo + latHi) / 2
		for col := 0; col < cols; col++ {
			lonLo := -180 + float64(col)*stepLon
			lonHi := lonLo + stepLon
			lon := (lonLo + lonHi) / 2
			area := radius * radius * (lonHi - lonLo) * math.Pi / 180 * (sinHi - sinLo)

			cell := Cell{
				Index:   row*cols + col,
				Row:     row,
				Col:     col,
				Lat:     lat,
				Lon:     lon,
				AreaKm2: area,
			}

			landCount := 0
			var elevSum, tempSum, precipSum, floraSum, faunaSum float64
			const n = substrateSamplesPerSide
			for sy := 0; sy < n; sy++ {
				plat := latLo + (float64(sy)+0.5)/float64(n)*(latHi-latLo)
				for sx := 0; sx < n; sx++ {
					plon := lonLo + (float64(sx)+0.5)/float64(n)*(lonHi-lonLo)
					x, y, z := latLonToVec(plat, plon)
					idx := loc.Nearest(x, y, z)
					if idx < 0 {
						continue
					}
					elev := height[idx]
					elevSum += elev
					if elev > 0 {
						landCount++
					}
					if temperature != nil {
						tempSum += temperature[idx]
					} else {
						tempSum += fallbackTemperatureC(plat, elev)
					}
					if precipitation != nil {
						precipSum += precipitation[idx]
					} else {
						precipSum += fallbackPrecipitation(plat)
					}
					if flora != nil {
						floraSum += flora[idx]
					}
					if fauna != nil {
						faunaSum += fauna[idx]
					}
				}
			}
			total := float64(n * n)
			cell.LandFraction = float64(landCount) / total
			cell.ElevationKm = elevSum / total
			cell.TemperatureC = tempSum / total
			cell.Precipitation = precipSum / total
			if flora != nil {
				cell.Flora = floraSum / total
			}
			if fauna != nil {
				cell.Fauna = faunaSum / total
			}
			sub.Cells[cell.Index] = cell
		}
	}

	// Bin every world sample into its coarse cell to count land and river
	// samples. This reads every sample, not just the 3x3 used for the mean
	// fields, so a thin river line is not missed between sampled points.
	landSamples := make([]int, rows*cols)
	riverSamples := make([]int, rows*cols)
	maxDrainage := make([]float64, rows*cols)
	lakeSamples := make([]int, rows*cols)
	maxLakeDepth := make([]float64, rows*cols)
	for i, p := range w.Positions {
		if height[i] <= 0 {
			continue
		}
		lat, lon := latLonOf(p)
		row := int(math.Floor((lat + 90) / stepLat))
		if row < 0 {
			row = 0
		} else if row >= rows {
			row = rows - 1
		}
		col := int(math.Floor((lon + 180) / stepLon))
		if col < 0 {
			col = 0
		} else if col >= cols {
			col = cols - 1
		}
		idx := row*cols + col
		landSamples[idx]++
		if drainage != nil {
			d := drainage[i]
			if d > maxDrainage[idx] {
				maxDrainage[idx] = d
			}
			if d >= cfg.RiverMinDrainageKm2 {
				riverSamples[idx]++
			}
		}
		if lakeDepth != nil {
			d := lakeDepth[i]
			if d > maxLakeDepth[idx] {
				maxLakeDepth[idx] = d
			}
			if d >= cfg.LakeMinDepthKm {
				lakeSamples[idx]++
			}
		}
	}

	sub.computeCoastDistance()
	for i := range sub.Cells {
		c := &sub.Cells[i]
		c.LandSamples = landSamples[i]
		c.RiverSamples = riverSamples[i]
		c.LakeSamples = lakeSamples[i]
		if c.LandSamples > 0 {
			c.RiverShare = float64(c.RiverSamples) / float64(c.LandSamples)
			c.LakeShare = float64(c.LakeSamples) / float64(c.LandSamples)
		}
		c.MaxDrainageAreaKm2 = maxDrainage[i]
		c.MaxLakeDepthKm = maxLakeDepth[i]
		c.Freshwater = clamp01(c.Precipitation)
		if c.RiverSamples > 0 || c.LakeSamples > 0 {
			c.Freshwater = 1
		}
		c.Biome = classifyBiome(c.TemperatureC, c.Precipitation, c.ElevationKm, c.LandFraction)
		switch {
		case c.LandFraction <= 0:
			c.Flora = 0
			c.Fauna = 0
		case flora != nil:
			c.Flora = clamp01Finite(c.Flora)
		default:
			c.Flora = cellFlora(*c)
		}
		switch {
		case c.LandFraction <= 0:
			c.Fauna = 0
		case fauna != nil:
			c.Fauna = clamp01Finite(c.Fauna)
		default:
			c.Fauna = cellFauna(*c)
		}
		c.Suitability = cellSuitability(*c)
		c.HabitableAreaKm2 = c.AreaKm2 * c.LandFraction * c.Suitability
		c.Capacity = cfg.CarryingCapacityPerKm2 * c.HabitableAreaKm2 * ecologyFactor(c.Flora, c.Fauna)
		if c.Capacity < 0 {
			c.Capacity = 0
		}
	}
	sub.Hash = sub.hash()
	return sub, nil
}

// findAttribute returns the named float64 attribute, or if name is empty the
// first of the fallbacks the world has.
func findAttribute(w *yaee.World, name string, fallbacks []string) ([]float64, string, error) {
	if name != "" {
		a := w.Attribute(name)
		if a == nil || a.Type != yaee.Float64 || a.Components != 1 {
			return nil, "", fmt.Errorf("%q is missing or is not a single-component float64 attribute", name)
		}
		return a.Float64s, name, nil
	}
	for _, f := range fallbacks {
		if a := w.Attribute(f); a != nil && a.Type == yaee.Float64 && a.Components == 1 {
			return a.Float64s, f, nil
		}
	}
	return nil, "", fmt.Errorf("none of %v is a single-component float64 attribute", fallbacks)
}

// findOptionalAttribute returns the named float64 attribute or nil when it is
// absent.
func findOptionalAttribute(w *yaee.World, name string) ([]float64, string) {
	a := w.Attribute(name)
	if a == nil || a.Type != yaee.Float64 || a.Components != 1 {
		return nil, ""
	}
	return a.Float64s, name
}

// computeCoastDistance fills CoastDistanceKm for every cell. A cell that is
// mostly water is 0; a land cell gets the great-circle distance to the centre
// of the nearest mostly-water cell. A world with no mostly-water cell gets 0
// everywhere.
//
// The search is a ring search over the grid and stops once the next ring
// cannot be closer than the best found.
func (s *Substrate) computeCoastDistance() {
	for i := range s.Cells {
		c := &s.Cells[i]
		if c.IsWater() {
			c.CoastDistanceKm = 0
			continue
		}
		best := math.Inf(1)
		maxRing := max(s.Rows, s.Cols)
		target := latLonVec(c.Lat, c.Lon)
		stepLat := 180 / float64(s.Rows)
		stepLon := 360 / float64(s.Cols)
		for r := 0; r <= maxRing; r++ {
			if r > 0 {
				// Any cell in ring r or farther is at least r rows away, or at
				// least r columns away. The row bound is r*stepLat. The column
				// bound uses the largest latitude reachable within r rows,
				// where a degree of longitude is shortest, so it never
				// overestimates.
				rowLB := float64(r) * stepLat * kmPerDegree
				maxLat := math.Min(90, math.Abs(c.Lat)+float64(r)*stepLat)
				lonLB := float64(r) * stepLon * kmPerDegree * math.Cos(maxLat*math.Pi/180)
				if best <= math.Min(rowLB, lonLB) {
					break
				}
			}
			// Walk the ring at Chebyshev distance r.
			rowLo := c.Row - r
			rowHi := c.Row + r
			for row := max(0, rowLo); row <= min(s.Rows-1, rowHi); row++ {
				onRowEdge := row == rowLo || row == rowHi
				for col := c.Col - r; col <= c.Col+r; col++ {
					if r > 0 && !onRowEdge && col != c.Col-r && col != c.Col+r {
						continue
					}
					cc := s.Cells[row*s.Cols+wrapCol(col, s.Cols)]
					if !cc.IsWater() {
						continue
					}
					d := greatCircleKm(target, latLonVec(cc.Lat, cc.Lon), s.RadiusKm)
					if d < best {
						best = d
					}
				}
			}
		}
		if math.IsInf(best, 1) {
			c.CoastDistanceKm = 0
		} else {
			c.CoastDistanceKm = best
		}
	}
}

// cellSuitability is the habitability heuristic, 0 to 1: a temperature
// window, water availability (Freshwater: 1 with a river or lake, else
// precipitation), a coastal bonus, and an elevation limit. It is a heuristic,
// not a measurement. Carrying capacity multiplies the habitable area by the
// ecological factor derived from Flora and Fauna; see docs/ecology-contract.md.
func cellSuitability(c Cell) float64 {
	if c.LandFraction <= 0 {
		return 0
	}
	tempFactor := smoothRamp(c.TemperatureC, -15, 5) * (1 - smoothRamp(c.TemperatureC, 30, 45))
	waterFactor := clamp01(c.Freshwater)
	coastFactor := 0.6 + 0.4*math.Exp(-c.CoastDistanceKm/500)
	var elevFactor float64
	switch {
	case c.ElevationKm <= 0:
		elevFactor = 0
	case c.ElevationKm <= 2.5:
		elevFactor = 1
	case c.ElevationKm >= 4.5:
		elevFactor = 0
	default:
		elevFactor = 1 - (c.ElevationKm-2.5)/2
	}
	return clamp01(tempFactor * waterFactor * coastFactor * elevFactor)
}

// fallbackTemperatureC is the temperature used when the world has no
// temperature_c attribute: 30 °C at the equator, -25 °C at the poles, minus a
// 6.5 °C/km lapse rate above sea level.
func fallbackTemperatureC(latDeg, elevKm float64) float64 {
	s := math.Sin(latDeg * math.Pi / 180)
	return 30 - 55*s*s - 6.5*math.Max(elevKm, 0)
}

// fallbackPrecipitation is the relative precipitation used when the world has
// no precipitation attribute: 1 at the equator, 0.5 at 45°, 0 at the poles,
// as 0.5 + 0.5*cos(2*lat).
func fallbackPrecipitation(latDeg float64) float64 {
	return 0.5 + 0.5*math.Cos(2*latDeg*math.Pi/180)
}

// smoothRamp is 0 at or below lo, 1 at or above hi, and a smoothstep between.
func smoothRamp(x, lo, hi float64) float64 {
	if x <= lo {
		return 0
	}
	if x >= hi {
		return 1
	}
	t := (x - lo) / (hi - lo)
	return t * t * (3 - 2*t)
}

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

// wrapCol returns a column index modulo cols, handling negative input.
func wrapCol(col, cols int) int {
	col %= cols
	if col < 0 {
		col += cols
	}
	return col
}

// latLonToVec converts latitude and longitude in degrees to a unit vector.
func latLonToVec(latDeg, lonDeg float64) (x, y, z float64) {
	lat := latDeg * math.Pi / 180
	lon := lonDeg * math.Pi / 180
	c := math.Cos(lat)
	return c * math.Cos(lon), c * math.Sin(lon), math.Sin(lat)
}

func latLonVec(latDeg, lonDeg float64) [3]float64 {
	x, y, z := latLonToVec(latDeg, lonDeg)
	return [3]float64{x, y, z}
}

// greatCircleKm returns the great-circle distance between two unit vectors in
// km.
func greatCircleKm(a, b [3]float64, radiusKm float64) float64 {
	d := a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
	d = math.Max(-1, math.Min(1, d))
	return radiusKm * math.Acos(d)
}

// hash returns the SHA-256 of the radius, grid size, and every cell's fields
// in the order documented in docs/artifact.md, in cell order. The biome string
// is hashed as its little-endian uint64 byte length followed by its UTF-8
// bytes.
func (s *Substrate) hash() string {
	h := sha256.New()
	var buf [8]byte
	put := func(v float64) {
		binary.LittleEndian.PutUint64(buf[:], math.Float64bits(v))
		h.Write(buf[:])
	}
	putString := func(v string) {
		binary.LittleEndian.PutUint64(buf[:], uint64(len(v)))
		h.Write(buf[:])
		h.Write([]byte(v))
	}
	put(s.RadiusKm)
	put(float64(s.Rows))
	put(float64(s.Cols))
	for _, c := range s.Cells {
		put(float64(c.Index))
		put(c.Lat)
		put(c.Lon)
		put(c.AreaKm2)
		put(c.LandFraction)
		put(c.ElevationKm)
		put(c.TemperatureC)
		put(c.Precipitation)
		put(c.CoastDistanceKm)
		put(float64(c.LandSamples))
		put(float64(c.RiverSamples))
		put(c.RiverShare)
		put(c.MaxDrainageAreaKm2)
		put(float64(c.LakeSamples))
		put(c.LakeShare)
		put(c.MaxLakeDepthKm)
		put(c.Freshwater)
		putString(c.Biome)
		put(c.Flora)
		put(c.Fauna)
		put(c.Suitability)
		put(c.HabitableAreaKm2)
		put(c.Capacity)
	}
	return hex.EncodeToString(h.Sum(nil))
}
