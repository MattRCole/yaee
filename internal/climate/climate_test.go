// SPDX-License-Identifier: AGPL-3.0-or-later

package climate

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/internal/worlddir"
)

func almostEqual(a, b, tol float64) bool {
	if math.IsNaN(a) || math.IsNaN(b) {
		return false
	}
	return math.Abs(a-b) <= tol*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

func unitVec(latDeg, lonDeg float64) [3]float64 {
	lat := latDeg * math.Pi / 180
	lon := lonDeg * math.Pi / 180
	cl := math.Cos(lat)
	return [3]float64{cl * math.Cos(lon), cl * math.Sin(lon), math.Sin(lat)}
}

func syntheticSampleGrid() *Grid {
	const nlat, nlon = 3, 4
	g := &Grid{
		Lat:             []float64{60, 0, -60},
		Lon:             []float64{0, 90, 180, 270},
		TasMonthly:      make([]float64, nlat*nlon*Months),
		PrMonthly:       make([]float64, nlat*nlon*Months),
		UaLowestMonthly: make([]float64, nlat*nlon*Months),
		VaLowestMonthly: make([]float64, nlat*nlon*Months),
	}
	for j := 0; j < nlat; j++ {
		for i := 0; i < nlon; i++ {
			base := (j*nlon + i) * Months
			for m := 0; m < Months; m++ {
				g.TasMonthly[base+m] = 250 + 100*float64(j) + 10*float64(i) + float64(m)
				g.PrMonthly[base+m] = 1e-5 * (1 + 100*float64(j) + 10*float64(i) + float64(m))
				g.UaLowestMonthly[base+m] = 1 + 0.1*float64(j) + 0.01*float64(i) + 0.001*float64(m)
				g.VaLowestMonthly[base+m] = -2 + 0.2*float64(j) + 0.02*float64(i) + 0.002*float64(m)
			}
		}
	}
	return g
}

func checkDescriptor(t *testing.T, dir string, desc arrayDescriptor, wantPath string, wantComponents, wantCount int, wantUnit string) {
	t.Helper()
	if desc.Path != wantPath {
		t.Errorf("path = %q, want %q", desc.Path, wantPath)
	}
	if desc.Type != "float64" {
		t.Errorf("type = %q, want float64", desc.Type)
	}
	if desc.Components != wantComponents {
		t.Errorf("components = %d, want %d", desc.Components, wantComponents)
	}
	if desc.Count != wantCount {
		t.Errorf("count = %d, want %d", desc.Count, wantCount)
	}
	if desc.Unit != wantUnit {
		t.Errorf("unit = %q, want %q", desc.Unit, wantUnit)
	}
	sha, size, err := worlddir.HashFile(filepath.Join(dir, wantPath))
	if err != nil {
		t.Fatalf("hash %s: %v", wantPath, err)
	}
	if desc.SHA256 != sha {
		t.Errorf("sha256 = %q, want %q", desc.SHA256, sha)
	}
	if desc.Bytes != size {
		t.Errorf("bytes = %d, want %d", desc.Bytes, size)
	}
}

func TestWriteReadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	g := syntheticSampleGrid()
	if err := Write(dir, g); err != nil {
		t.Fatalf("Write: %v", err)
	}
	got, err := Read(dir)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !reflect.DeepEqual(got, g) {
		t.Fatalf("Read returned a different grid than Write was given")
	}

	raw, err := os.ReadFile(filepath.Join(dir, fileJSON))
	if err != nil {
		t.Fatalf("read %s: %v", fileJSON, err)
	}
	text := string(raw)
	if !strings.HasSuffix(text, "}\n") {
		t.Fatalf("climate.json does not end with a newline")
	}
	if !strings.Contains(text, "\n  \"magic\": \"CLIMGRID\",") {
		t.Fatalf("climate.json is not indented by two spaces")
	}
	order := []string{
		`"magic"`, `"format_version"`, `"nlat"`, `"nlon"`, `"months"`,
		`"lat"`, `"lon"`, `"fields"`,
	}
	last := -1
	for _, key := range order {
		idx := strings.Index(text, key)
		if idx < 0 {
			t.Fatalf("climate.json is missing %s", key)
		}
		if idx <= last {
			t.Fatalf("climate.json member %s is out of order", key)
		}
		last = idx
	}

	var doc climateJSON
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal climate.json: %v", err)
	}
	if doc.Magic != Magic || doc.FormatVersion != FormatVersion {
		t.Fatalf("header = %q/%d, want %q/%d", doc.Magic, doc.FormatVersion, Magic, FormatVersion)
	}
	if doc.NLat != 3 || doc.NLon != 4 || doc.Months != Months {
		t.Fatalf("shape = %dx%dx%d, want 3x4x12", doc.NLat, doc.NLon, doc.Months)
	}
	checkDescriptor(t, dir, doc.Lat, "lat.f64", 1, 3, "degrees_north")
	checkDescriptor(t, dir, doc.Lon, "lon.f64", 1, 4, "degrees_east")
	if len(doc.Fields) != 4 {
		t.Fatalf("fields has %d entries, want 4", len(doc.Fields))
	}
	wantNames := []string{"tas_monthly", "pr_monthly", "ua_lowest_monthly", "va_lowest_monthly"}
	for i, want := range wantNames {
		if doc.Fields[i].Name != want {
			t.Fatalf("fields[%d] name = %q, want %q", i, doc.Fields[i].Name, want)
		}
	}
	checkDescriptor(t, dir, doc.Fields[0], "tas_monthly.f64", Months, 12, "K")
	checkDescriptor(t, dir, doc.Fields[1], "pr_monthly.f64", Months, 12, "kg m-2 s-1")
	checkDescriptor(t, dir, doc.Fields[2], "ua_lowest_monthly.f64", Months, 12, "m s-1")
	checkDescriptor(t, dir, doc.Fields[3], "va_lowest_monthly.f64", Months, 12, "m s-1")

	for _, name := range []string{"lat.f64", "lon.f64", "tas_monthly.f64", "pr_monthly.f64", "ua_lowest_monthly.f64", "va_lowest_monthly.f64"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("stat %s: %v", name, err)
		}
	}
}

func TestReadPreservesNaN(t *testing.T) {
	dir := t.TempDir()
	g := syntheticSampleGrid()
	g.TasMonthly[0] = math.NaN()
	g.PrMonthly[1] = math.NaN()
	if err := Write(dir, g); err != nil {
		t.Fatalf("Write: %v", err)
	}
	got, err := Read(dir)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !math.IsNaN(got.TasMonthly[0]) {
		t.Errorf("TasMonthly[0] = %v, want NaN", got.TasMonthly[0])
	}
	if !math.IsNaN(got.PrMonthly[1]) {
		t.Errorf("PrMonthly[1] = %v, want NaN", got.PrMonthly[1])
	}
}

func TestSample(t *testing.T) {
	g := syntheticSampleGrid()
	const nlon = 4
	globalMean := g.GlobalMeanPr()

	t.Run("at grid point", func(t *testing.T) {
		const j, i = 1, 2
		pos := unitVec(g.Lat[j], g.Lon[i])
		s := g.Sample(pos)
		base := (j*nlon + i) * Months
		tasSum, prSum := 0.0, 0.0
		for m := 0; m < Months; m++ {
			if !almostEqual(s.TasMonthlyK[m], g.TasMonthly[base+m], 1e-9) {
				t.Errorf("TasMonthlyK[%d] = %v, want %v", m, s.TasMonthlyK[m], g.TasMonthly[base+m])
			}
			if !almostEqual(s.PrMonthlyRate[m], g.PrMonthly[base+m], 1e-9) {
				t.Errorf("PrMonthlyRate[%d] = %v, want %v", m, s.PrMonthlyRate[m], g.PrMonthly[base+m])
			}
			if !almostEqual(s.UaLowestMonthly[m], g.UaLowestMonthly[base+m], 1e-9) {
				t.Errorf("UaLowestMonthly[%d] = %v, want %v", m, s.UaLowestMonthly[m], g.UaLowestMonthly[base+m])
			}
			if !almostEqual(s.VaLowestMonthly[m], g.VaLowestMonthly[base+m], 1e-9) {
				t.Errorf("VaLowestMonthly[%d] = %v, want %v", m, s.VaLowestMonthly[m], g.VaLowestMonthly[base+m])
			}
			tasSum += g.TasMonthly[base+m]
			prSum += g.PrMonthly[base+m]
		}
		tasAnnual := tasSum / Months
		prAnnual := prSum / Months
		if !almostEqual(s.TemperatureC, tasAnnual-273.15, 1e-9) {
			t.Errorf("TemperatureC = %v, want %v", s.TemperatureC, tasAnnual-273.15)
		}
		if !almostEqual(s.PrAnnual, prAnnual, 1e-9) {
			t.Errorf("PrAnnual = %v, want %v", s.PrAnnual, prAnnual)
		}
		if !almostEqual(s.PrecipitationMMPerYear, prAnnual*86400*360, 1e-9) {
			t.Errorf("PrecipitationMMPerYear = %v, want %v", s.PrecipitationMMPerYear, prAnnual*86400*360)
		}
		if !almostEqual(s.Precipitation, prAnnual/globalMean, 1e-9) {
			t.Errorf("Precipitation = %v, want %v", s.Precipitation, prAnnual/globalMean)
		}
	})

	t.Run("midpoint", func(t *testing.T) {
		pos := unitVec(30, 45)
		s := g.Sample(pos)
		corners := []int{
			(0*nlon + 0) * Months,
			(0*nlon + 1) * Months,
			(1*nlon + 0) * Months,
			(1*nlon + 1) * Months,
		}
		for m := 0; m < Months; m++ {
			tasWant := (g.TasMonthly[corners[0]+m] + g.TasMonthly[corners[1]+m] +
				g.TasMonthly[corners[2]+m] + g.TasMonthly[corners[3]+m]) / 4
			prWant := (g.PrMonthly[corners[0]+m] + g.PrMonthly[corners[1]+m] +
				g.PrMonthly[corners[2]+m] + g.PrMonthly[corners[3]+m]) / 4
			if !almostEqual(s.TasMonthlyK[m], tasWant, 1e-9) {
				t.Errorf("TasMonthlyK[%d] = %v, want %v", m, s.TasMonthlyK[m], tasWant)
			}
			if !almostEqual(s.PrMonthlyRate[m], prWant, 1e-9) {
				t.Errorf("PrMonthlyRate[%d] = %v, want %v", m, s.PrMonthlyRate[m], prWant)
			}
		}
	})

	t.Run("longitude wrap", func(t *testing.T) {
		pos := unitVec(0, 315)
		s := g.Sample(pos)
		a := (1*nlon + 3) * Months
		b := (1*nlon + 0) * Months
		for m := 0; m < Months; m++ {
			tasWant := (g.TasMonthly[a+m] + g.TasMonthly[b+m]) / 2
			prWant := (g.PrMonthly[a+m] + g.PrMonthly[b+m]) / 2
			if !almostEqual(s.TasMonthlyK[m], tasWant, 1e-9) {
				t.Errorf("TasMonthlyK[%d] = %v, want %v", m, s.TasMonthlyK[m], tasWant)
			}
			if !almostEqual(s.PrMonthlyRate[m], prWant, 1e-9) {
				t.Errorf("PrMonthlyRate[%d] = %v, want %v", m, s.PrMonthlyRate[m], prWant)
			}
		}
	})

	t.Run("latitude clamping", func(t *testing.T) {
		for _, tc := range []struct {
			lat  float64
			want int
		}{{80, 0}, {-80, 2}} {
			s := g.Sample(unitVec(tc.lat, 90))
			base := (tc.want*nlon + 1) * Months
			for m := 0; m < Months; m++ {
				if !almostEqual(s.TasMonthlyK[m], g.TasMonthly[base+m], 1e-9) {
					t.Errorf("lat %v TasMonthlyK[%d] = %v, want %v", tc.lat, m, s.TasMonthlyK[m], g.TasMonthly[base+m])
				}
			}
		}
	})

	t.Run("NaN propagation", func(t *testing.T) {
		g2 := syntheticSampleGrid()
		cell11 := (1*nlon + 1) * Months
		g2.TasMonthly[cell11+3] = math.NaN()
		g2.PrMonthly[cell11+5] = math.NaN()
		s := g2.Sample(unitVec(30, 45))
		if !math.IsNaN(s.TasMonthlyK[3]) {
			t.Errorf("TasMonthlyK[3] = %v, want NaN", s.TasMonthlyK[3])
		}
		if math.IsNaN(s.TasMonthlyK[0]) {
			t.Errorf("TasMonthlyK[0] = NaN, want finite")
		}
		if !math.IsNaN(s.PrMonthlyRate[5]) {
			t.Errorf("PrMonthlyRate[5] = %v, want NaN", s.PrMonthlyRate[5])
		}
		if math.IsNaN(s.PrMonthlyRate[0]) {
			t.Errorf("PrMonthlyRate[0] = NaN, want finite")
		}
		if !math.IsNaN(s.TemperatureC) {
			t.Errorf("TemperatureC = %v, want NaN", s.TemperatureC)
		}
		if !math.IsNaN(s.PrAnnual) || !math.IsNaN(s.PrecipitationMMPerYear) || !math.IsNaN(s.Precipitation) {
			t.Errorf("derived fields = %v %v %v, want NaN", s.PrAnnual, s.PrecipitationMMPerYear, s.Precipitation)
		}
	})
}

func rowConstantPrGrid(rowPr []float64) *Grid {
	const nlon = 4
	g := &Grid{
		Lat:       []float64{60, 0, -60},
		Lon:       []float64{0, 90, 180, 270},
		PrMonthly: make([]float64, len(rowPr)*nlon*Months),
	}
	for j := range rowPr {
		for i := 0; i < nlon; i++ {
			base := (j*nlon + i) * Months
			for m := 0; m < Months; m++ {
				g.PrMonthly[base+m] = rowPr[j]
			}
		}
	}
	return g
}

func TestGlobalMeanPr(t *testing.T) {
	g := rowConstantPrGrid([]float64{2, 4, 1})
	// cos(60)=0.5, cos(0)=1, cos(-60)=0.5; four cells per latitude row.
	wantGlobal := (0.5*4*2 + 1*4*4 + 0.5*4*1) / (0.5*4 + 1*4 + 0.5*4)
	gotGlobal := g.GlobalMeanPr()
	if !almostEqual(gotGlobal, wantGlobal, 1e-12) {
		t.Fatalf("GlobalMeanPr = %v, want %v", gotGlobal, wantGlobal)
	}
	if !almostEqual(gotGlobal, 2.75, 1e-12) {
		t.Fatalf("GlobalMeanPr = %v, want 2.75", gotGlobal)
	}

	land := func(pos [3]float64) bool { return pos[2] >= 0 }
	wantLand := (0.5*4*2 + 1*4*4) / (0.5*4 + 1*4)
	gotLand := g.LandMeanPr(land)
	if !almostEqual(gotLand, wantLand, 1e-12) {
		t.Fatalf("LandMeanPr = %v, want %v", gotLand, wantLand)
	}

	if got := g.LandMeanPr(nil); !almostEqual(got, gotGlobal, 1e-12) {
		t.Errorf("LandMeanPr(nil) = %v, want %v", got, gotGlobal)
	}
	if got := g.LandMeanPr(func([3]float64) bool { return false }); !almostEqual(got, gotGlobal, 1e-12) {
		t.Errorf("LandMeanPr(no land) = %v, want %v", got, gotGlobal)
	}

	// A NaN cell is ignored entirely: its value and its weight drop out.
	g2 := rowConstantPrGrid([]float64{2, 4, 1})
	for m := 0; m < Months; m++ {
		g2.PrMonthly[m] = math.NaN()
	}
	wantGlobal2 := (0.5*3*2 + 1*4*4 + 0.5*4*1) / (0.5*3 + 1*4 + 0.5*4)
	if got := g2.GlobalMeanPr(); !almostEqual(got, wantGlobal2, 1e-12) {
		t.Errorf("GlobalMeanPr with NaN = %v, want %v", got, wantGlobal2)
	}
	wantLand2 := (0.5*3*2 + 1*4*4) / (0.5*3 + 1*4)
	if got := g2.LandMeanPr(land); !almostEqual(got, wantLand2, 1e-12) {
		t.Errorf("LandMeanPr with NaN = %v, want %v", got, wantLand2)
	}

	g3 := rowConstantPrGrid([]float64{2, 4, 1})
	for i := range g3.PrMonthly {
		g3.PrMonthly[i] = math.NaN()
	}
	if got := g3.GlobalMeanPr(); got != 0 {
		t.Errorf("GlobalMeanPr all NaN = %v, want 0", got)
	}
	if got := g3.LandMeanPr(land); got != 0 {
		t.Errorf("LandMeanPr all NaN = %v, want 0", got)
	}
}

func testWorld(attrs ...yaee.Attribute) *yaee.World {
	verts := [][3]float64{
		{1, 1, 1},
		{1, -1, -1},
		{-1, 1, -1},
		{-1, -1, 1},
	}
	for i := range verts {
		n := math.Sqrt(verts[i][0]*verts[i][0] + verts[i][1]*verts[i][1] + verts[i][2]*verts[i][2])
		verts[i] = [3]float64{verts[i][0] / n, verts[i][1] / n, verts[i][2] / n}
	}
	sub := func(a, b [3]float64) [3]float64 {
		return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
	}
	cross := func(a, b [3]float64) [3]float64 {
		return [3]float64{
			a[1]*b[2] - a[2]*b[1],
			a[2]*b[0] - a[0]*b[2],
			a[0]*b[1] - a[1]*b[0],
		}
	}
	dot := func(a, b [3]float64) float64 {
		return a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
	}
	faces := [][3]int32{
		{0, 1, 2},
		{0, 3, 1},
		{0, 2, 3},
		{1, 3, 2},
	}
	tris := make([][3]int32, 0, len(faces))
	for _, f := range faces {
		a, b, c := verts[f[0]], verts[f[1]], verts[f[2]]
		normal := cross(sub(b, a), sub(c, a))
		centroid := [3]float64{a[0] + b[0] + c[0], a[1] + b[1] + c[1], a[2] + b[2] + c[2]}
		if dot(normal, centroid) < 0 {
			f[1], f[2] = f[2], f[1]
		}
		tris = append(tris, f)
	}
	return &yaee.World{
		Positions:  verts,
		Triangles:  tris,
		Attributes: attrs,
	}
}

func attributeNames(w *yaee.World) []string {
	names := make([]string, len(w.Attributes))
	for i, a := range w.Attributes {
		names[i] = a.Name
	}
	return names
}

func TestApplyToWorld(t *testing.T) {
	g := syntheticSampleGrid()
	heightValues := []float64{1, -1, -1, -1}
	w := testWorld(
		yaee.Attribute{Name: "keep_a", Type: yaee.Uint8, Components: 1, Uint8s: []uint8{1, 2, 3, 4}},
		yaee.Attribute{Name: "precipitation", Unit: "old", Type: yaee.Float64, Components: 1, Float64s: []float64{99, 99, 99, 99}},
		yaee.Attribute{Name: "eroded_elevation", Unit: "km", Type: yaee.Float64, Components: 1, Float64s: heightValues},
		yaee.Attribute{Name: "keep_b", Type: yaee.Uint8, Components: 1, Uint8s: []uint8{5, 6, 7, 8}},
	)

	loc, err := yaee.NewLocator(w)
	if err != nil {
		t.Fatalf("NewLocator: %v", err)
	}
	land := func(pos [3]float64) bool {
		tri, wt := loc.Locate(pos[0], pos[1], pos[2])
		if tri < 0 {
			return false
		}
		c := w.Triangles[tri]
		h := wt[0]*heightValues[c[0]] + wt[1]*heightValues[c[1]] + wt[2]*heightValues[c[2]]
		return h > 0
	}
	landMean := g.LandMeanPr(land)

	names, err := g.ApplyToWorld(w, "", false)
	if err != nil {
		t.Fatalf("ApplyToWorld: %v", err)
	}
	wantNames := []string{"temperature_c", "precipitation", "precipitation_mm_per_year", "runoff"}
	if !reflect.DeepEqual(names, wantNames) {
		t.Fatalf("names = %v, want %v", names, wantNames)
	}
	wantAttrs := []string{
		"keep_a", "eroded_elevation", "keep_b",
		"temperature_c", "precipitation", "precipitation_mm_per_year", "runoff",
	}
	if got := attributeNames(w); !reflect.DeepEqual(got, wantAttrs) {
		t.Fatalf("attribute order = %v, want %v", got, wantAttrs)
	}
	counts := map[string]int{}
	for _, a := range w.Attributes {
		counts[a.Name]++
	}
	for _, name := range wantAttrs {
		if counts[name] != 1 {
			t.Errorf("attribute %q appears %d times, want 1", name, counts[name])
		}
	}

	checkAttr := func(name, unit string, components int) *yaee.Attribute {
		t.Helper()
		a := w.Attribute(name)
		if a == nil {
			t.Fatalf("attribute %q is missing", name)
		}
		if a.Type != yaee.Float64 || a.Components != components || a.Unit != unit {
			t.Errorf("attribute %q = type %v components %d unit %q, want float64/%d/%q",
				name, a.Type, a.Components, a.Unit, components, unit)
		}
		if len(a.Float64s) != w.NumSamples()*components {
			t.Errorf("attribute %q has %d values, want %d", name, len(a.Float64s), w.NumSamples()*components)
		}
		return a
	}
	tempC := checkAttr("temperature_c", "°C", 1)
	precip := checkAttr("precipitation", "", 1)
	prMM := checkAttr("precipitation_mm_per_year", "mm/year", 1)
	runoff := checkAttr("runoff", "", 1)

	for i, pos := range w.Positions {
		s := g.Sample(pos)
		if !almostEqual(tempC.Float64s[i], s.TemperatureC, 1e-9) {
			t.Errorf("temperature_c[%d] = %v, want %v", i, tempC.Float64s[i], s.TemperatureC)
		}
		if !almostEqual(precip.Float64s[i], s.Precipitation, 1e-9) {
			t.Errorf("precipitation[%d] = %v, want %v", i, precip.Float64s[i], s.Precipitation)
		}
		if !almostEqual(prMM.Float64s[i], s.PrecipitationMMPerYear, 1e-9) {
			t.Errorf("precipitation_mm_per_year[%d] = %v, want %v", i, prMM.Float64s[i], s.PrecipitationMMPerYear)
		}
		wantRunoff := s.PrAnnual / landMean
		if landMean <= 0 || math.IsNaN(landMean) {
			wantRunoff = s.PrAnnual
		}
		if !almostEqual(runoff.Float64s[i], wantRunoff, 1e-9) {
			t.Errorf("runoff[%d] = %v, want %v", i, runoff.Float64s[i], wantRunoff)
		}
	}

	// Calling again with monthly=true replaces the four and appends the pair.
	names, err = g.ApplyToWorld(w, "", true)
	if err != nil {
		t.Fatalf("ApplyToWorld monthly: %v", err)
	}
	wantMonthlyNames := append(append([]string{}, wantNames...), "tas_monthly", "pr_monthly", "ua_lowest_monthly", "va_lowest_monthly")
	if !reflect.DeepEqual(names, wantMonthlyNames) {
		t.Fatalf("monthly names = %v, want %v", names, wantMonthlyNames)
	}
	wantAttrs = append(wantAttrs, "tas_monthly", "pr_monthly", "ua_lowest_monthly", "va_lowest_monthly")
	if got := attributeNames(w); !reflect.DeepEqual(got, wantAttrs) {
		t.Fatalf("monthly attribute order = %v, want %v", got, wantAttrs)
	}
	counts = map[string]int{}
	for _, a := range w.Attributes {
		counts[a.Name]++
	}
	for _, name := range wantAttrs {
		if counts[name] != 1 {
			t.Errorf("after monthly, attribute %q appears %d times, want 1", name, counts[name])
		}
	}
	tas := checkAttr("tas_monthly", "K", Months)
	pr := checkAttr("pr_monthly", "kg m-2 s-1", Months)
	for i, pos := range w.Positions {
		s := g.Sample(pos)
		for m := 0; m < Months; m++ {
			if !almostEqual(tas.Float64s[i*Months+m], s.TasMonthlyK[m], 1e-9) {
				t.Errorf("tas_monthly[%d*12+%d] = %v, want %v", i, m, tas.Float64s[i*Months+m], s.TasMonthlyK[m])
			}
			if !almostEqual(pr.Float64s[i*Months+m], s.PrMonthlyRate[m], 1e-9) {
				t.Errorf("pr_monthly[%d*12+%d] = %v, want %v", i, m, pr.Float64s[i*Months+m], s.PrMonthlyRate[m])
			}
		}
	}
}

func TestApplyToWorldHeightAttributeSelection(t *testing.T) {
	g := syntheticSampleGrid()
	good := []float64{1, 1, -1, -1}

	w := testWorld(
		yaee.Attribute{Name: "eroded_elevation", Type: yaee.Float64, Components: 2, Float64s: []float64{0, 0, 0, 0, 0, 0, 0, 0}},
		yaee.Attribute{Name: "elevation", Type: yaee.Float64, Components: 1, Float64s: append([]float64(nil), good...)},
	)
	if _, err := g.ApplyToWorld(w, "", false); err != nil {
		t.Fatalf("ApplyToWorld should fall back to elevation: %v", err)
	}
	if _, err := g.ApplyToWorld(w, "eroded_elevation", false); err == nil {
		t.Fatal("ApplyToWorld accepted a non-scalar eroded_elevation")
	}

	w2 := testWorld(
		yaee.Attribute{Name: "eroded_elevation", Type: yaee.Float64, Components: 1, Float64s: append([]float64(nil), good...)},
		yaee.Attribute{Name: "elevation", Type: yaee.Float64, Components: 1, Float64s: []float64{-1, -1, -1, -1}},
	)
	if _, err := g.ApplyToWorld(w2, "", false); err != nil {
		t.Fatalf("ApplyToWorld with eroded_elevation: %v", err)
	}
	if _, err := g.ApplyToWorld(w2, "elevation", false); err != nil {
		t.Fatalf("ApplyToWorld explicit elevation: %v", err)
	}

	if _, err := g.ApplyToWorld(w2, "missing", false); err == nil ||
		err.Error() != `climate: world has no usable "missing" attribute` {
		t.Errorf("missing explicit attribute error = %v", err)
	}
	if _, err := g.ApplyToWorld(testWorld(), "", false); err == nil ||
		!strings.Contains(err.Error(), "climate: world has no usable") {
		t.Errorf("no height attribute error = %v", err)
	}
	if _, err := g.ApplyToWorld(nil, "", false); err == nil {
		t.Error("ApplyToWorld(nil world) succeeded")
	}
}

func mutateJSON(t *testing.T, dir string, fn func(map[string]any)) {
	t.Helper()
	path := filepath.Join(dir, fileJSON)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	fn(doc)
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	out = append(out, '\n')
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestReadErrors(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(t *testing.T, dir string)
		wantSub string
	}{
		{
			name: "bad magic",
			mutate: func(t *testing.T, dir string) {
				mutateJSON(t, dir, func(doc map[string]any) { doc["magic"] = "NOPE" })
			},
			wantSub: "magic",
		},
		{
			name: "missing magic",
			mutate: func(t *testing.T, dir string) {
				mutateJSON(t, dir, func(doc map[string]any) { delete(doc, "magic") })
			},
			wantSub: "magic",
		},
		{
			name: "bad version",
			mutate: func(t *testing.T, dir string) {
				mutateJSON(t, dir, func(doc map[string]any) { doc["format_version"] = 1 })
			},
			wantSub: "format_version",
		},
		{
			name: "bad nlat",
			mutate: func(t *testing.T, dir string) {
				mutateJSON(t, dir, func(doc map[string]any) { doc["nlat"] = 1 })
			},
			wantSub: "nlat",
		},
		{
			name: "bad nlon",
			mutate: func(t *testing.T, dir string) {
				mutateJSON(t, dir, func(doc map[string]any) { doc["nlon"] = 1 })
			},
			wantSub: "nlon",
		},
		{
			name: "bad months",
			mutate: func(t *testing.T, dir string) {
				mutateJSON(t, dir, func(doc map[string]any) { doc["months"] = 11 })
			},
			wantSub: "months",
		},
		{
			name: "wrong type",
			mutate: func(t *testing.T, dir string) {
				mutateJSON(t, dir, func(doc map[string]any) {
					doc["lat"].(map[string]any)["type"] = "float32"
				})
			},
			wantSub: "type",
		},
		{
			name: "wrong components",
			mutate: func(t *testing.T, dir string) {
				mutateJSON(t, dir, func(doc map[string]any) {
					doc["fields"].([]any)[0].(map[string]any)["components"] = 1
				})
			},
			wantSub: "components",
		},
		{
			name: "wrong count",
			mutate: func(t *testing.T, dir string) {
				mutateJSON(t, dir, func(doc map[string]any) {
					doc["lon"].(map[string]any)["count"] = 5
				})
			},
			wantSub: "count",
		},
		{
			name: "wrong bytes",
			mutate: func(t *testing.T, dir string) {
				mutateJSON(t, dir, func(doc map[string]any) {
					doc["fields"].([]any)[1].(map[string]any)["bytes"] = 8
				})
			},
			wantSub: "bytes",
		},
		{
			name: "wrong field name",
			mutate: func(t *testing.T, dir string) {
				mutateJSON(t, dir, func(doc map[string]any) {
					doc["fields"].([]any)[0].(map[string]any)["name"] = "other"
				})
			},
			wantSub: "fields[0]",
		},
		{
			name: "missing array file",
			mutate: func(t *testing.T, dir string) {
				if err := os.Remove(filepath.Join(dir, "pr_monthly.f64")); err != nil {
					t.Fatalf("remove pr_monthly.f64: %v", err)
				}
			},
			wantSub: "pr_monthly",
		},
		{
			name: "tampered array byte",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "tas_monthly.f64")
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read tas_monthly.f64: %v", err)
				}
				data[0] ^= 0xff
				if err := os.WriteFile(path, data, 0o644); err != nil {
					t.Fatalf("write tas_monthly.f64: %v", err)
				}
			},
			wantSub: "sha256",
		},
		{
			name: "wrong array file size",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "lat.f64")
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read lat.f64: %v", err)
				}
				data = append(data, 0)
				if err := os.WriteFile(path, data, 0o644); err != nil {
					t.Fatalf("write lat.f64: %v", err)
				}
			},
			wantSub: "bytes",
		},
		{
			name: "non-monotonic lat",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "lat.f64")
				if err := os.WriteFile(path, encodeFloat64([]float64{60, 0, 60}), 0o644); err != nil {
					t.Fatalf("write lat.f64: %v", err)
				}
				sha, size, err := worlddir.HashFile(path)
				if err != nil {
					t.Fatalf("hash lat.f64: %v", err)
				}
				mutateJSON(t, dir, func(doc map[string]any) {
					lat := doc["lat"].(map[string]any)
					lat["sha256"] = sha
					lat["bytes"] = size
				})
			},
			wantSub: "monotonic",
		},
		{
			name: "non-monotonic lon",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "lon.f64")
				if err := os.WriteFile(path, encodeFloat64([]float64{0, 180, 90, 270}), 0o644); err != nil {
					t.Fatalf("write lon.f64: %v", err)
				}
				sha, size, err := worlddir.HashFile(path)
				if err != nil {
					t.Fatalf("hash lon.f64: %v", err)
				}
				mutateJSON(t, dir, func(doc map[string]any) {
					lon := doc["lon"].(map[string]any)
					lon["sha256"] = sha
					lon["bytes"] = size
				})
			},
			wantSub: "monotonic",
		},
		{
			name: "corrupt json",
			mutate: func(t *testing.T, dir string) {
				if err := os.WriteFile(filepath.Join(dir, fileJSON), []byte("{broken"), 0o644); err != nil {
					t.Fatalf("write climate.json: %v", err)
				}
			},
			wantSub: "parse",
		},
		{
			name: "missing json",
			mutate: func(t *testing.T, dir string) {
				if err := os.Remove(filepath.Join(dir, fileJSON)); err != nil {
					t.Fatalf("remove climate.json: %v", err)
				}
			},
			wantSub: "read",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := Write(dir, syntheticSampleGrid()); err != nil {
				t.Fatalf("Write: %v", err)
			}
			tc.mutate(t, dir)
			_, err := Read(dir)
			if err == nil {
				t.Fatalf("Read succeeded, want error containing %q", tc.wantSub)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("Read error = %q, want it to contain %q", err.Error(), tc.wantSub)
			}
		})
	}
}

func TestWriteValidation(t *testing.T) {
	base := syntheticSampleGrid()
	cases := []struct {
		name string
		g    *Grid
	}{
		{"nil grid", nil},
		{
			"one latitude",
			&Grid{Lat: []float64{0}, Lon: []float64{0, 90}, TasMonthly: make([]float64, 24), PrMonthly: make([]float64, 24),
				UaLowestMonthly: make([]float64, 24), VaLowestMonthly: make([]float64, 24)},
		},
		{
			"one longitude",
			&Grid{Lat: []float64{0, 60}, Lon: []float64{0}, TasMonthly: make([]float64, 24), PrMonthly: make([]float64, 24),
				UaLowestMonthly: make([]float64, 24), VaLowestMonthly: make([]float64, 24)},
		},
		{
			"short tas",
			&Grid{Lat: append([]float64(nil), base.Lat...), Lon: append([]float64(nil), base.Lon...),
				TasMonthly: make([]float64, 12), PrMonthly: append([]float64(nil), base.PrMonthly...),
				UaLowestMonthly: append([]float64(nil), base.UaLowestMonthly...), VaLowestMonthly: append([]float64(nil), base.VaLowestMonthly...)},
		},
		{
			"short pr",
			&Grid{Lat: append([]float64(nil), base.Lat...), Lon: append([]float64(nil), base.Lon...),
				TasMonthly: append([]float64(nil), base.TasMonthly...), PrMonthly: make([]float64, 12),
				UaLowestMonthly: append([]float64(nil), base.UaLowestMonthly...), VaLowestMonthly: append([]float64(nil), base.VaLowestMonthly...)},
		},
		{
			"short ua",
			&Grid{Lat: append([]float64(nil), base.Lat...), Lon: append([]float64(nil), base.Lon...),
				TasMonthly: append([]float64(nil), base.TasMonthly...), PrMonthly: append([]float64(nil), base.PrMonthly...),
				UaLowestMonthly: make([]float64, 12), VaLowestMonthly: append([]float64(nil), base.VaLowestMonthly...)},
		},
		{
			"short va",
			&Grid{Lat: append([]float64(nil), base.Lat...), Lon: append([]float64(nil), base.Lon...),
				TasMonthly: append([]float64(nil), base.TasMonthly...), PrMonthly: append([]float64(nil), base.PrMonthly...),
				UaLowestMonthly: append([]float64(nil), base.UaLowestMonthly...), VaLowestMonthly: make([]float64, 12)},
		},
		{
			"non-monotonic lat",
			&Grid{Lat: []float64{60, 0, 60}, Lon: append([]float64(nil), base.Lon...),
				TasMonthly: append([]float64(nil), base.TasMonthly...), PrMonthly: append([]float64(nil), base.PrMonthly...),
				UaLowestMonthly: append([]float64(nil), base.UaLowestMonthly...), VaLowestMonthly: append([]float64(nil), base.VaLowestMonthly...)},
		},
		{
			"non-monotonic lon",
			&Grid{Lat: append([]float64(nil), base.Lat...), Lon: []float64{0, 180, 90, 270},
				TasMonthly: append([]float64(nil), base.TasMonthly...), PrMonthly: append([]float64(nil), base.PrMonthly...),
				UaLowestMonthly: append([]float64(nil), base.UaLowestMonthly...), VaLowestMonthly: append([]float64(nil), base.VaLowestMonthly...)},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := Write(t.TempDir(), tc.g); err == nil {
				t.Fatal("Write succeeded, want an error")
			}
		})
	}
}
