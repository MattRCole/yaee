// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"errors"
	"math"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mattrcole/yaee"
)

// addEcology appends single-component float64 flora and fauna attributes to a
// world. A nil slice skips that attribute.
func addEcology(w *yaee.World, flora, fauna []float64) {
	if flora != nil {
		w.Attributes = append(w.Attributes, yaee.Attribute{
			Name: AttrFlora, Unit: "", Type: yaee.Float64, Components: 1, Float64s: flora,
		})
	}
	if fauna != nil {
		w.Attributes = append(w.Attributes, yaee.Attribute{
			Name: AttrFauna, Unit: "", Type: yaee.Float64, Components: 1, Float64s: fauna,
		})
	}
}

// addClimate appends constant temperature_c and precipitation attributes.
func addClimate(w *yaee.World, temperatureC, precipitation float64) {
	n := w.NumSamples()
	temp := make([]float64, n)
	precip := make([]float64, n)
	for i := 0; i < n; i++ {
		temp[i] = temperatureC
		precip[i] = precipitation
	}
	w.Attributes = append(w.Attributes,
		yaee.Attribute{Name: attrTemperature, Unit: "°C", Type: yaee.Float64, Components: 1, Float64s: temp},
		yaee.Attribute{Name: attrPrecipitation, Unit: "relative", Type: yaee.Float64, Components: 1, Float64s: precip},
	)
}

// fillAttr returns n copies of v.
func fillAttr(n int, v float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func TestClassifyBiome(t *testing.T) {
	cases := []struct {
		name   string
		tempC  float64
		precip float64
		elevKm float64
		land   float64
		want   string
	}{
		{"ocean", 20, 0.8, 0, 0, BiomeOcean},
		{"cold dry", -20, 0.05, 0, 1, BiomeIce},
		{"cold wet", -5, 0.9, 0, 1, BiomeTundra},
		{"a little warmer wet", 5, 0.8, 0, 1, BiomeBorealForest},
		{"warm dry", 25, 0.05, 0, 1, BiomeDesert},
		{"warm wet", 25, 0.8, 0, 1, BiomeTropicalForest},
		{"temperate desert", 15, 0.1, 0, 1, BiomeDesert},
		{"shrubland", 15, 0.2, 0, 1, BiomeShrubland},
		{"temperate grassland", 15, 0.45, 0, 1, BiomeTemperateGrassland},
		{"savanna", 25, 0.45, 0, 1, BiomeSavanna},
		{"temperate forest", 15, 0.7, 0, 1, BiomeTemperateForest},
		{"alpine", 5, 0.5, 3.5, 1, BiomeAlpine},
		{"ice boundary is cold", -10, 0.5, 0, 1, BiomeTundra},
		{"just below freezing is tundra", -0.01, 0.5, 0, 1, BiomeTundra},
		{"freezing is not tundra", 0, 0.05, 0, 1, BiomeDesert},
		{"alpine needs 3 km", 5, 0.5, 2.99, 1, BiomeTemperateGrassland},
		{"desert boundary", 15, 0.1499, 0, 1, BiomeDesert},
		{"shrubland boundary", 15, 0.15, 0, 1, BiomeShrubland},
		{"grassland boundary", 15, 0.35, 0, 1, BiomeTemperateGrassland},
		{"forest boundary", 15, 0.55, 0, 1, BiomeTemperateForest},
		{"boreal boundary is below 10", 9.99, 0.55, 0, 1, BiomeBorealForest},
		{"temperate boundary starts at 10", 10, 0.55, 0, 1, BiomeTemperateForest},
		{"tropical boundary starts at 20", 20, 0.55, 0, 1, BiomeTropicalForest},
		{"savanna boundary starts at 20", 20, 0.35, 0, 1, BiomeSavanna},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := classifyBiome(tc.tempC, tc.precip, tc.elevKm, tc.land)
			if got != tc.want {
				t.Fatalf("classifyBiome(%v, %v, %v, %v) = %q, want %q",
					tc.tempC, tc.precip, tc.elevKm, tc.land, got, tc.want)
			}
			// Determinism: the same inputs always give the same name.
			if again := classifyBiome(tc.tempC, tc.precip, tc.elevKm, tc.land); again != got {
				t.Fatalf("classifyBiome is not deterministic: %q then %q", got, again)
			}
		})
	}

	// Every documented biome name is recognized, and unknown names are not.
	for _, name := range []string{
		BiomeOcean, BiomeIce, BiomeTundra, BiomeAlpine, BiomeBorealForest,
		BiomeTemperateForest, BiomeTemperateGrassland, BiomeShrubland,
		BiomeDesert, BiomeSavanna, BiomeTropicalForest,
	} {
		if !isKnownBiome(name) {
			t.Errorf("isKnownBiome(%q) = false, want true", name)
		}
	}
	if isKnownBiome("") || isKnownBiome("swamp") {
		t.Error("isKnownBiome accepted an unknown biome name")
	}
}

func TestFloraFaunaRangesAndDifferAcrossBiomes(t *testing.T) {
	// One representative cell per biome, chosen so the climate is consistent
	// with the classification.
	reps := []struct {
		biome  string
		tempC  float64
		precip float64
		elevKm float64
		land   float64
	}{
		{BiomeOcean, 20, 0.8, 0, 0},
		{BiomeIce, -20, 0.2, 0, 1},
		{BiomeTundra, -5, 0.5, 0, 1},
		{BiomeAlpine, 5, 0.5, 3.5, 1},
		{BiomeBorealForest, 5, 0.8, 0, 1},
		{BiomeTemperateForest, 15, 0.8, 0, 1},
		{BiomeTemperateGrassland, 15, 0.45, 0, 1},
		{BiomeShrubland, 15, 0.2, 0, 1},
		{BiomeDesert, 25, 0.05, 0, 1},
		{BiomeSavanna, 25, 0.45, 0, 1},
		{BiomeTropicalForest, 25, 0.8, 0, 1},
	}

	floraByBiome := make(map[string]float64, len(reps))
	faunaByBiome := make(map[string]float64, len(reps))
	for _, r := range reps {
		c := Cell{
			LandFraction:  r.land,
			ElevationKm:   r.elevKm,
			TemperatureC:  r.tempC,
			Precipitation: r.precip,
			Freshwater:    clamp01(r.precip),
		}
		c.Biome = classifyBiome(c.TemperatureC, c.Precipitation, c.ElevationKm, c.LandFraction)
		if c.Biome != r.biome {
			t.Fatalf("representative climate %+v classified as %q, want %q", r, c.Biome, r.biome)
		}
		c.Flora = cellFlora(c)
		c.Fauna = cellFauna(c)
		if c.Flora < 0 || c.Flora > 1 || math.IsNaN(c.Flora) {
			t.Fatalf("%s flora = %v, want [0, 1]", r.biome, c.Flora)
		}
		if c.Fauna < 0 || c.Fauna > 1 || math.IsNaN(c.Fauna) {
			t.Fatalf("%s fauna = %v, want [0, 1]", r.biome, c.Fauna)
		}
		if r.biome == BiomeOcean && (c.Flora != 0 || c.Fauna != 0) {
			t.Fatalf("ocean flora/fauna = %v/%v, want 0/0", c.Flora, c.Fauna)
		}
		if r.biome != BiomeOcean && (c.Flora <= 0 || c.Fauna <= 0) {
			t.Fatalf("%s flora/fauna = %v/%v, want positive", r.biome, c.Flora, c.Fauna)
		}
		floraByBiome[r.biome] = c.Flora
		faunaByBiome[r.biome] = c.Fauna
	}

	// Distinct biomes give distinct productivity values, and the expected
	// ordering holds: tropical forest is more productive than desert.
	seenFlora := map[float64]string{}
	for biome, f := range floraByBiome {
		if other, ok := seenFlora[f]; ok {
			t.Fatalf("%s and %s have the same flora %v", biome, other, f)
		}
		seenFlora[f] = biome
	}
	if floraByBiome[BiomeTropicalForest] <= floraByBiome[BiomeDesert] {
		t.Fatalf("tropical forest flora %v is not greater than desert %v",
			floraByBiome[BiomeTropicalForest], floraByBiome[BiomeDesert])
	}
	if faunaByBiome[BiomeSavanna] <= faunaByBiome[BiomeIce] {
		t.Fatalf("savanna fauna %v is not greater than ice %v",
			faunaByBiome[BiomeSavanna], faunaByBiome[BiomeIce])
	}

	// Freshwater raises both on the same climate and biome.
	dry := Cell{LandFraction: 1, TemperatureC: 15, Precipitation: 0.45, Freshwater: 0.2, Biome: BiomeTemperateGrassland}
	wet := dry
	wet.Freshwater = 1
	dry.Flora = cellFlora(dry)
	wet.Flora = cellFlora(wet)
	dry.Fauna = cellFauna(dry)
	wet.Fauna = cellFauna(wet)
	if wet.Flora <= dry.Flora {
		t.Fatalf("freshwater did not raise flora: %v vs %v", wet.Flora, dry.Flora)
	}
	if wet.Fauna <= dry.Fauna {
		t.Fatalf("freshwater did not raise fauna: %v vs %v", wet.Fauna, dry.Fauna)
	}
}

func TestSubstrateEcologyFromClimate(t *testing.T) {
	warmWet := smallWorld(t)
	addClimate(warmWet, 25, 0.8)
	coldDry := smallWorld(t)
	addClimate(coldDry, -20, 0.05)

	cfg := testConfig()
	cfg.CellDegrees = 30

	warmSub, err := NewSubstrate(warmWet, cfg)
	if err != nil {
		t.Fatal(err)
	}
	coldSub, err := NewSubstrate(coldDry, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if warmSub.FloraAttribute != "" || warmSub.FaunaAttribute != "" {
		t.Fatalf("derived ecology reports attributes %q/%q, want empty", warmSub.FloraAttribute, warmSub.FaunaAttribute)
	}
	for _, c := range warmSub.Cells {
		if c.Biome != BiomeOcean && c.Biome != BiomeTropicalForest {
			t.Fatalf("warm wet cell %d has biome %q, want %q or %q", c.Index, c.Biome, BiomeTropicalForest, BiomeOcean)
		}
		if c.Flora < 0 || c.Flora > 1 || c.Fauna < 0 || c.Fauna > 1 {
			t.Fatalf("warm wet cell %d flora/fauna = %v/%v", c.Index, c.Flora, c.Fauna)
		}
		if c.Capacity < 0 {
			t.Fatalf("warm wet cell %d has negative capacity %v", c.Index, c.Capacity)
		}
	}
	for _, c := range coldSub.Cells {
		if c.Biome != BiomeOcean && c.Biome != BiomeIce {
			t.Fatalf("cold dry cell %d has biome %q, want %q or %q", c.Index, c.Biome, BiomeIce, BiomeOcean)
		}
	}
	if warmSub.Hash == coldSub.Hash {
		t.Fatal("changing the climate did not change the substrate hash")
	}

	// A climate change changes capacity on at least one land cell.
	changed := false
	for i := range warmSub.Cells {
		if warmSub.Cells[i].Capacity != coldSub.Cells[i].Capacity {
			changed = true
			break
		}
	}
	if !changed {
		t.Fatal("changing the climate did not change any cell's capacity")
	}

	// Same inputs, same result.
	again, err := NewSubstrate(warmWet, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if again.Hash != warmSub.Hash || !bytes.Equal(mustJSON(t, warmSub), mustJSON(t, again)) {
		t.Fatal("two substrates of the same warm world differ")
	}
}

func TestCapacityRespondsToFloraAndFauna(t *testing.T) {
	// The weights are positive and sum to 1.
	if FloraCapacityWeight <= 0 || FaunaCapacityWeight <= 0 {
		t.Fatalf("ecology weights must be positive, got %v/%v", FloraCapacityWeight, FaunaCapacityWeight)
	}
	if math.Abs(FloraCapacityWeight+FaunaCapacityWeight-1) > 1e-12 {
		t.Fatalf("ecology weights sum to %v, want 1", FloraCapacityWeight+FaunaCapacityWeight)
	}
	if ecologyFactor(0.8, 0.2) <= ecologyFactor(0.7, 0.2) {
		t.Fatal("raising flora did not raise the ecological factor")
	}
	if ecologyFactor(0.8, 0.3) <= ecologyFactor(0.8, 0.2) {
		t.Fatal("raising fauna did not raise the ecological factor")
	}

	cfg := testConfig()
	cfg.CellDegrees = 30
	cfg.MaxSettlements = 0
	cfg.MinimumCapacity = 0

	baseWorld := smallWorld(t)
	n := baseWorld.NumSamples()
	base, err := NewSubstrate(baseWorld, cfg)
	if err != nil {
		t.Fatal(err)
	}

	floraWorld := smallWorld(t)
	addEcology(floraWorld, fillAttr(n, 1), nil)
	floraSub, err := NewSubstrate(floraWorld, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if floraSub.FloraAttribute != AttrFlora || floraSub.FaunaAttribute != "" {
		t.Fatalf("flora world attributes = %q/%q, want %q/empty", floraSub.FloraAttribute, floraSub.FaunaAttribute, AttrFlora)
	}

	faunaWorld := smallWorld(t)
	addEcology(faunaWorld, nil, fillAttr(n, 1))
	faunaSub, err := NewSubstrate(faunaWorld, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if faunaSub.FloraAttribute != "" || faunaSub.FaunaAttribute != AttrFauna {
		t.Fatalf("fauna world attributes = %q/%q, want empty/%q", faunaSub.FloraAttribute, faunaSub.FaunaAttribute, AttrFauna)
	}

	bothWorld := smallWorld(t)
	addEcology(bothWorld, fillAttr(n, 1), fillAttr(n, 1))
	bothSub, err := NewSubstrate(bothWorld, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if bothSub.FloraAttribute != AttrFlora || bothSub.FaunaAttribute != AttrFauna {
		t.Fatalf("both world attributes = %q/%q", bothSub.FloraAttribute, bothSub.FaunaAttribute)
	}

	floraHigher, faunaHigher, bothHigher := false, false, false
	for i, c := range base.Cells {
		if c.LandFraction <= 0 {
			continue
		}
		fl := floraSub.Cells[i]
		fa := faunaSub.Cells[i]
		bo := bothSub.Cells[i]
		if fl.Flora != 1 || fl.Fauna != c.Fauna {
			t.Fatalf("flora cell %d = %v/%v, want 1/%v", i, fl.Flora, fl.Fauna, c.Fauna)
		}
		if fa.Flora != c.Flora || fa.Fauna != 1 {
			t.Fatalf("fauna cell %d = %v/%v, want %v/1", i, fa.Flora, fa.Fauna, c.Flora)
		}
		if bo.Flora != 1 || bo.Fauna != 1 {
			t.Fatalf("both cell %d = %v/%v, want 1/1", i, bo.Flora, bo.Fauna)
		}
		if fl.Capacity < c.Capacity || fa.Capacity < c.Capacity || bo.Capacity < c.Capacity {
			t.Fatalf("cell %d capacity fell: base %v, flora %v, fauna %v, both %v",
				i, c.Capacity, fl.Capacity, fa.Capacity, bo.Capacity)
		}
		if c.Capacity > 0 && fl.Capacity > c.Capacity {
			floraHigher = true
		}
		if c.Capacity > 0 && fa.Capacity > c.Capacity {
			faunaHigher = true
		}
		if c.Capacity > 0 && bo.Capacity > c.Capacity {
			bothHigher = true
		}
		if c.Suitability > 0 && bo.Capacity < fl.Capacity-1e-12 {
			t.Fatalf("cell %d both capacity %v is below flora-only %v", i, bo.Capacity, fl.Capacity)
		}
	}
	if !floraHigher || !faunaHigher || !bothHigher {
		t.Fatalf("adding attributes did not raise capacity (flora=%v fauna=%v both=%v)", floraHigher, faunaHigher, bothHigher)
	}
	if floraSub.Hash == base.Hash || faunaSub.Hash == base.Hash || bothSub.Hash == base.Hash {
		t.Fatal("adding ecology attributes did not change the substrate hash")
	}
	if bothSub.Hash == floraSub.Hash || bothSub.Hash == faunaSub.Hash {
		t.Fatal("flora-only, fauna-only, and both hashes collide")
	}

	// Values outside [0, 1] are clamped, and fresh water still only raises
	// capacity.
	outWorld := smallWorld(t)
	addEcology(outWorld, fillAttr(n, 2), fillAttr(n, -1))
	outSub, err := NewSubstrate(outWorld, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range outSub.Cells {
		if c.Flora < 0 || c.Flora > 1 || c.Fauna < 0 || c.Fauna > 1 {
			t.Fatalf("cell %d clamped flora/fauna = %v/%v", i, c.Flora, c.Fauna)
		}
		if c.LandFraction <= 0 && (c.Flora != 0 || c.Fauna != 0) {
			t.Fatalf("water cell %d has flora/fauna %v/%v", i, c.Flora, c.Fauna)
		}
		if c.Capacity < 0 {
			t.Fatalf("cell %d has negative capacity %v", i, c.Capacity)
		}
	}
}

func TestEcologyFallbackWithoutClimateOrHydrology(t *testing.T) {
	cfg := testConfig()
	cfg.CellDegrees = 30
	w := smallWorld(t)

	sub, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if sub.TemperatureAttribute != "" || sub.PrecipitationAttribute != "" {
		t.Fatalf("bare world reports climate attributes %q/%q", sub.TemperatureAttribute, sub.PrecipitationAttribute)
	}
	if sub.FloraAttribute != "" || sub.FaunaAttribute != "" {
		t.Fatalf("bare world reports ecology attributes %q/%q", sub.FloraAttribute, sub.FaunaAttribute)
	}
	if sub.DrainageAttribute != "" || sub.LakeDepthAttribute != "" || sub.FilledElevationAttribute != "" {
		t.Fatalf("bare world reports hydrology attributes %q/%q/%q",
			sub.DrainageAttribute, sub.LakeDepthAttribute, sub.FilledElevationAttribute)
	}
	habitable, positiveCapacity := 0, 0
	for _, c := range sub.Cells {
		if !isKnownBiome(c.Biome) || c.Biome == "" {
			t.Fatalf("cell %d has unknown biome %q", c.Index, c.Biome)
		}
		if c.Flora < 0 || c.Flora > 1 || c.Fauna < 0 || c.Fauna > 1 {
			t.Fatalf("cell %d flora/fauna = %v/%v, want [0, 1]", c.Index, c.Flora, c.Fauna)
		}
		if c.RiverSamples != 0 || c.RiverShare != 0 || c.MaxDrainageAreaKm2 != 0 {
			t.Fatalf("bare world cell %d has river fields: %+v", c.Index, c)
		}
		if c.LakeSamples != 0 || c.LakeShare != 0 || c.MaxLakeDepthKm != 0 {
			t.Fatalf("bare world cell %d has lake fields: %+v", c.Index, c)
		}
		if c.Capacity < 0 {
			t.Fatalf("cell %d has negative capacity %v", c.Index, c.Capacity)
		}
		if c.Suitability > 0 {
			habitable++
		}
		if c.Capacity > 0 {
			positiveCapacity++
		}
	}
	if habitable == 0 {
		t.Fatal("the small test world has no habitable cell")
	}
	if positiveCapacity == 0 {
		t.Fatal("the fallback produced no positive capacity on habitable land")
	}

	// Deterministic: two builds give the same hash and bytes, and two engines
	// over 100 years give the same artifact bytes.
	engA, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	engB, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if engA.Substrate().Hash != engB.Substrate().Hash {
		t.Fatal("two fallback substrates have different hashes")
	}
	start := time.Now()
	if err := engA.Advance(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)
	if err := engB.Advance(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	if len(engA.Settlements()) == 0 {
		t.Fatal("no settlements were founded")
	}
	a, err := engA.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	b, err := engB.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("two 100-year runs with the same seed differ")
	}
	t.Logf("100-year fallback run: %d bytes, %d settlements, %v", len(a), len(engA.Settlements()), elapsed)
	if elapsed > 5*time.Second {
		t.Fatalf("100-year run took %v, want under 5s", elapsed)
	}
}

func TestEcologyArtifactRoundTrip(t *testing.T) {
	w := smallWorld(t)
	n := w.NumSamples()
	addClimate(w, 18, 0.7)
	addEcology(w, fillAttr(n, 0.6), fillAttr(n, 0.4))
	cfg := testConfig()
	cfg.CellDegrees = 30

	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
	before, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Read(bytes.NewReader(before))
	if err != nil {
		t.Fatal(err)
	}
	after, err := loaded.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("artifact with ecology did not round-trip byte for byte")
	}
	got := loaded.Substrate()
	if got.Hash != eng.Substrate().Hash {
		t.Fatalf("hash %q after round trip, want %q", got.Hash, eng.Substrate().Hash)
	}
	if got.FloraAttribute != AttrFlora || got.FaunaAttribute != AttrFauna {
		t.Fatalf("attributes after round trip = %q/%q, want %q/%q",
			got.FloraAttribute, got.FaunaAttribute, AttrFlora, AttrFauna)
	}
	for i := range got.Cells {
		want := eng.Substrate().Cells[i]
		have := got.Cells[i]
		if have.Biome != want.Biome || have.Flora != want.Flora || have.Fauna != want.Fauna || have.Capacity != want.Capacity {
			t.Fatalf("cell %d after round trip = biome %q flora %v fauna %v capacity %v, want %q %v %v %v",
				i, have.Biome, have.Flora, have.Fauna, have.Capacity,
				want.Biome, want.Flora, want.Fauna, want.Capacity)
		}
	}

	// The same climate without ecology attributes has the same biome but a
	// different flora, fauna, and hash.
	plain := smallWorld(t)
	addClimate(plain, 18, 0.7)
	plainSub, err := NewSubstrate(plain, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if plainSub.Hash == got.Hash {
		t.Fatal("ecology attributes did not change the substrate hash")
	}
	sameBiome := true
	for i := range plainSub.Cells {
		if plainSub.Cells[i].Biome != got.Cells[i].Biome {
			sameBiome = false
			break
		}
	}
	if !sameBiome {
		t.Fatal("adding ecology attributes changed the biome")
	}
}

func TestEcologyRejectsWrongLengthAttribute(t *testing.T) {
	cfg := testConfig()
	for _, attr := range []string{AttrFlora, AttrFauna} {
		w := smallWorld(t)
		n := w.NumSamples()
		if attr == AttrFlora {
			addEcology(w, fillAttr(n-1, 0.5), nil)
		} else {
			addEcology(w, nil, fillAttr(n-1, 0.5))
		}
		_, err := NewSubstrate(w, cfg)
		if err == nil || !strings.Contains(err.Error(), attr) {
			t.Fatalf("wrong-length %s: err = %v, want an error naming %q", attr, err, attr)
		}
	}
}

func TestEcologyArtifactValidation(t *testing.T) {
	w := smallWorld(t)
	n := w.NumSamples()
	addEcology(w, fillAttr(n, 0.5), fillAttr(n, 0.5))
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)

	biomeRE := regexp.MustCompile(`"biome":"[^"]*"`)
	floraRE := regexp.MustCompile(`"flora":[-0-9.eE+]+`)
	faunaRE := regexp.MustCompile(`"fauna":[-0-9.eE+]+`)
	capacityRE := regexp.MustCompile(`"capacity":[-0-9.eE+]+`)
	cases := []struct {
		name string
		re   *regexp.Regexp
		repl string
	}{
		{"unknown biome", biomeRE, `"biome":"bogus"`},
		{"flora above one", floraRE, `"flora":1.5`},
		{"flora below zero", floraRE, `"flora":-0.1`},
		{"fauna above one", faunaRE, `"fauna":2`},
		{"negative capacity", capacityRE, `"capacity":-1`},
		{"bad flora attribute name", regexp.MustCompile(`"flora_attribute":"[^"]*"`), `"flora_attribute":"other"`},
		{"bad fauna attribute name", regexp.MustCompile(`"fauna_attribute":"[^"]*"`), `"fauna_attribute":"other"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.re.MatchString(text) {
				t.Fatalf("pattern %q is not in the artifact", tc.re.String())
			}
			corrupt := tc.re.ReplaceAllString(text, tc.repl)
			if corrupt == text {
				t.Fatal("corruption changed nothing")
			}
			if _, err := Read(strings.NewReader(corrupt)); !errors.Is(err, ErrCorrupt) {
				t.Fatalf("err = %v, want ErrCorrupt", err)
			}
		})
	}
}

func TestEcologyWithRiverAndLakeWorlds(t *testing.T) {
	cfg := testConfig()
	cfg.CellDegrees = 30
	cfg.MaxSettlements = 0
	cfg.MinimumCapacity = 0

	w := smallWorld(t)
	n := w.NumSamples()
	height := elevationValues(w)
	land := landSampleIndices(w)
	if len(land) < 4 {
		t.Fatalf("the small world has only %d land samples", len(land))
	}

	drainage := make([]float64, n)
	receiver := make([]int32, n)
	filled := make([]float64, n)
	depth := make([]float64, n)
	for i := range receiver {
		receiver[i] = -1
		filled[i] = height[i]
	}
	// Give the first few land samples river-sized drainage and lake depth.
	for k, idx := range land {
		if k < 3 {
			drainage[idx] = 20000
			depth[idx] = 0.3
			filled[idx] = height[idx] + 0.3
		}
	}
	addHydrology(w, drainage, receiver)
	addLakes(w, filled, depth)

	sub, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if sub.DrainageAttribute != AttrDrainageArea || sub.ReceiverAttribute != AttrReceiver {
		t.Fatalf("river attributes = %q/%q", sub.DrainageAttribute, sub.ReceiverAttribute)
	}
	if sub.LakeDepthAttribute != AttrLakeDepth || sub.FilledElevationAttribute != AttrFilledElevation {
		t.Fatalf("lake attributes = %q/%q", sub.LakeDepthAttribute, sub.FilledElevationAttribute)
	}
	riverCells, lakeCells := 0, 0
	for _, c := range sub.Cells {
		if !isKnownBiome(c.Biome) {
			t.Fatalf("cell %d has unknown biome %q", c.Index, c.Biome)
		}
		if c.Flora < 0 || c.Flora > 1 || c.Fauna < 0 || c.Fauna > 1 {
			t.Fatalf("cell %d flora/fauna = %v/%v", c.Index, c.Flora, c.Fauna)
		}
		if c.Capacity < 0 {
			t.Fatalf("cell %d has negative capacity %v", c.Index, c.Capacity)
		}
		if c.RiverSamples > 0 {
			riverCells++
		}
		if c.LakeSamples > 0 {
			lakeCells++
			if c.Freshwater != 1 {
				t.Fatalf("lake cell %d freshwater = %v, want 1", c.Index, c.Freshwater)
			}
		}
	}
	if riverCells == 0 || lakeCells == 0 {
		t.Fatalf("river cells = %d, lake cells = %d, want both > 0", riverCells, lakeCells)
	}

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
	loaded, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	got := loaded.Substrate()
	if got.Hash != sub.Hash {
		t.Fatal("river/lake + ecology substrate hash changed on round trip")
	}
	for i := range got.Cells {
		if got.Cells[i].RiverSamples != sub.Cells[i].RiverSamples ||
			got.Cells[i].LakeSamples != sub.Cells[i].LakeSamples ||
			got.Cells[i].Biome != sub.Cells[i].Biome ||
			got.Cells[i].Flora != sub.Cells[i].Flora ||
			got.Cells[i].Fauna != sub.Cells[i].Fauna ||
			got.Cells[i].Capacity != sub.Cells[i].Capacity {
			t.Fatalf("cell %d did not survive the round trip", i)
		}
	}
	if err := loaded.Advance(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
}
