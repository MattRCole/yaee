// SPDX-License-Identifier: AGPL-3.0-or-later

package climate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mattrcole/yaee/internal/core/sphere"
)

func uniformGrid(tas, pr, ua, va float64) *Grid {
	const nlat, nlon = 3, 4
	g := &Grid{
		Lat:             []float64{60, 0, -60},
		Lon:             []float64{0, 90, 180, 270},
		TasMonthly:      make([]float64, nlat*nlon*Months),
		PrMonthly:       make([]float64, nlat*nlon*Months),
		UaLowestMonthly: make([]float64, nlat*nlon*Months),
		VaLowestMonthly: make([]float64, nlat*nlon*Months),
	}
	for i := range g.TasMonthly {
		g.TasMonthly[i] = tas
		g.PrMonthly[i] = pr
		g.UaLowestMonthly[i] = ua
		g.VaLowestMonthly[i] = va
	}
	return g
}

func surfaceFromPoints(t *testing.T, pts []sphere.Vec, elevation func([3]float64) float64) DownscaleSurface {
	t.Helper()
	mesh, err := sphere.Triangulate(pts)
	if err != nil {
		t.Fatalf("triangulate: %v", err)
	}
	n := len(pts)
	positions := make([][3]float64, n)
	elev := make([]float64, n)
	for i, p := range pts {
		positions[i] = [3]float64{p.X, p.Y, p.Z}
		elev[i] = elevation(positions[i])
	}
	tris := make([][3]int32, mesh.NumTriangles())
	for ti := range tris {
		tris[ti] = [3]int32{mesh.Tri[3*ti], mesh.Tri[3*ti+1], mesh.Tri[3*ti+2]}
	}
	return DownscaleSurface{
		Positions:       positions,
		Triangles:       tris,
		Elevation:       elev,
		RadiusKm:        6370,
		SpacingKm:       1000,
		HeightAttribute: "elevation",
	}
}

func fibonacciSurface(t *testing.T, n int, elevation func([3]float64) float64) DownscaleSurface {
	t.Helper()
	return surfaceFromPoints(t, sphere.FibonacciPoints(n), elevation)
}

func nodeAreas(t *testing.T, s DownscaleSurface) []float64 {
	t.Helper()
	areas, _, _, err := meshGeometry(s)
	if err != nil {
		t.Fatalf("meshGeometry: %v", err)
	}
	return areas
}

func coarseElevationField(g *Grid, s DownscaleSurface, areas []float64) []float64 {
	cells := len(g.Lat) * len(g.Lon)
	sum := make([]float64, cells)
	area := make([]float64, cells)
	for i := range s.Positions {
		c := cellIndex(g, s.Positions[i])
		if s.Elevation[i] > 0 {
			sum[c] += areas[i] * s.Elevation[i]
		}
		area[c] += areas[i]
	}
	out := make([]float64, cells)
	for c := range out {
		if area[c] > 0 {
			out[c] = sum[c] / area[c]
		}
	}
	return out
}

func TestDownscaleLapseRate(t *testing.T) {
	const (
		tas0  = 280.0
		pr0   = 1e-5
		lapse = 6.5
	)
	g := uniformGrid(tas0, pr0, 0, 0)
	s := fibonacciSurface(t, 128, func(p [3]float64) float64 {
		return 1.0 + 0.5*p[2]
	})
	opts := DefaultDownscaleOptions()
	opts.LapseRateKPerKm = lapse
	ds, err := Downscale(g, s, opts)
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	if ds.NodeCount != len(s.Positions) {
		t.Fatalf("NodeCount = %d, want %d", ds.NodeCount, len(s.Positions))
	}
	if ds.DomainPositionsSHA256 != HashPositions(s.Positions) {
		t.Errorf("positions hash = %s, want %s", ds.DomainPositionsSHA256, HashPositions(s.Positions))
	}
	if ds.DomainSpacingKm != 1000 || ds.DomainRadiusKm != 6370 {
		t.Errorf("domain geometry = %g/%g, want 1000/6370", ds.DomainSpacingKm, ds.DomainRadiusKm)
	}
	if ds.HeightAttribute != "elevation" {
		t.Errorf("HeightAttribute = %q, want elevation", ds.HeightAttribute)
	}

	// Every node gets the lapse correction relative to the bilinearly
	// interpolated coarse elevation of its GCM cell field.
	areas := nodeAreas(t, s)
	coarseField := coarseElevationField(g, s, areas)
	for i, p := range s.Positions {
		coarse := sampleCellField(g, coarseField, p)
		want := tas0 + lapse*(coarse-s.Elevation[i])
		for m := 0; m < Months; m++ {
			if !almostEqual(ds.TasMonthly[i*Months+m], want, 1e-9) {
				t.Fatalf("node %d month %d tas = %v, want %v", i, m, ds.TasMonthly[i*Months+m], want)
			}
		}
	}

	// With constant precipitation the orographic factor is 1, so precipitation
	// is unchanged and runoff's area-weighted land mean is 1.
	for i, v := range ds.PrMonthly {
		if !almostEqual(v, pr0, 1e-12) {
			t.Fatalf("PrMonthly[%d] = %v, want %v", i, v, pr0)
		}
	}
	num, den := 0.0, 0.0
	for i, r := range ds.Runoff {
		if s.Elevation[i] > 0 {
			num += areas[i] * r
			den += areas[i]
		}
	}
	if !almostEqual(num/den, 1, 1e-12) {
		t.Errorf("area-weighted land mean runoff = %v, want 1", num/den)
	}
	if !almostEqual(ds.LandMeanPr, pr0, 1e-12) {
		t.Errorf("LandMeanPr = %v, want %v", ds.LandMeanPr, pr0)
	}
	if !almostEqual(ds.GlobalMeanPr, pr0, 1e-12) {
		t.Errorf("GlobalMeanPr = %v, want %v", ds.GlobalMeanPr, pr0)
	}
}

func TestDownscaleOrographicPrecipitation(t *testing.T) {
	const (
		pr0 = 1e-5
		z0  = 2.0
	)
	// A ridge at the equator: the surface rises toward the equator from both
	// sides, so northward wind crosses ascending terrain in the north and
	// descending terrain in the south.
	s := fibonacciSurface(t, 128, func(p [3]float64) float64 {
		return z0 + 2.0*p[2]*p[2]
	})

	for _, tc := range []struct {
		name string
		va   float64
	}{
		{name: "northward wind wets the north", va: 5},
		{name: "southward wind wets the south", va: -5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := uniformGrid(280, pr0, 0, tc.va)
			opts := DefaultDownscaleOptions()
			opts.OrographicGain = 1000
			ds, err := Downscale(g, s, opts)
			if err != nil {
				t.Fatalf("Downscale: %v", err)
			}
			// GlobalMeanPr is the area-weighted mean of the downscaled field.
			areas := nodeAreas(t, s)
			globalNum, globalDen := 0.0, 0.0
			for i := range s.Positions {
				annualPr := 0.0
				for m := 0; m < Months; m++ {
					annualPr += ds.PrMonthly[i*Months+m]
				}
				annualPr /= Months
				globalNum += areas[i] * annualPr
				globalDen += areas[i]
			}
			if !almostEqual(globalNum/globalDen, ds.GlobalMeanPr, 1e-12) {
				t.Errorf("GlobalMeanPr = %v, area-weighted mean = %v", ds.GlobalMeanPr, globalNum/globalDen)
			}
			landNum, landDen := 0.0, 0.0
			for i := range s.Positions {
				annualPr := 0.0
				for m := 0; m < Months; m++ {
					annualPr += ds.PrMonthly[i*Months+m]
				}
				annualPr /= Months
				if s.Elevation[i] > 0 {
					landNum += areas[i] * annualPr
					landDen += areas[i]
				}
			}
			if !almostEqual(landNum/landDen, ds.LandMeanPr, 1e-12) {
				t.Errorf("LandMeanPr = %v, area-weighted land mean = %v", ds.LandMeanPr, landNum/landDen)
			}
			runoffNum, runoffDen := 0.0, 0.0
			for i, r := range ds.Runoff {
				if s.Elevation[i] > 0 {
					runoffNum += areas[i] * r
					runoffDen += areas[i]
				}
			}
			if !almostEqual(runoffNum/runoffDen, 1, 1e-9) {
				t.Errorf("area-weighted land mean runoff = %v, want 1", runoffNum/runoffDen)
			}
			// Within a cell, compare a northern node with a southern node.
			pairs := 0
			for i := range s.Positions {
				if s.Positions[i][2] <= 0.1 {
					continue
				}
				for j := range s.Positions {
					if s.Positions[j][2] >= -0.1 {
						continue
					}
					if cellIndex(g, s.Positions[i]) != cellIndex(g, s.Positions[j]) {
						continue
					}
					got := ds.PrMonthly[i*Months] - ds.PrMonthly[j*Months]
					if got == 0 {
						t.Fatalf("no precipitation difference between northern node %d and southern node %d", i, j)
					}
					if tc.va > 0 && got <= 0 {
						t.Fatalf("northward wind: northern node %d is not wetter than southern node %d (%v)", i, j, got)
					}
					if tc.va < 0 && got >= 0 {
						t.Fatalf("southward wind: southern node %d is not wetter than northern node %d (%v)", j, i, got)
					}
					pairs++
				}
			}
			if pairs == 0 {
				t.Fatal("no comparable node pair")
			}
		})
	}
}

func TestDownscaleContinuousAcrossCellBoundary(t *testing.T) {
	// Two points 0.002 degrees apart straddle the longitude boundary at 135
	// degrees between the GCM cells centred at 90 and 180. The coarse cell
	// elevations differ, so a nearest-cell lookup would make temperature jump
	// there; bilinear interpolation must keep it continuous.
	pts := sphere.FibonacciPoints(128)
	for _, lonDeg := range []float64{134.999, 135.001} {
		lon := lonDeg * math.Pi / 180
		pts = append(pts, sphere.Vec{X: math.Cos(lon), Y: math.Sin(lon), Z: 0})
	}
	s := surfaceFromPoints(t, pts, func(p [3]float64) float64 {
		return 2.0 + 0.5*p[2] + 0.5*p[1]
	})
	const (
		tas0 = 280.0
		pr0  = 1e-5
	)
	g := uniformGrid(tas0, pr0, 0, 5)
	ds, err := Downscale(g, s, DefaultDownscaleOptions())
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	a, b := len(pts)-2, len(pts)-1
	if cellIndex(g, s.Positions[a]) == cellIndex(g, s.Positions[b]) {
		t.Fatal("the two boundary points are in the same GCM cell")
	}
	areas := nodeAreas(t, s)
	cf := coarseElevationField(g, s, areas)
	ca := cellIndex(g, s.Positions[a])
	cb := cellIndex(g, s.Positions[b])
	if math.Abs(cf[ca]-cf[cb]) < 1e-3 {
		t.Fatalf("coarse elevations are nearly equal (%v, %v); test is not meaningful", cf[ca], cf[cb])
	}
	for m := 0; m < Months; m++ {
		if math.Abs(ds.TasMonthly[a*Months+m]-ds.TasMonthly[b*Months+m]) > 1e-3 {
			t.Fatalf("month %d tas jumps across the cell boundary: %v vs %v",
				m, ds.TasMonthly[a*Months+m], ds.TasMonthly[b*Months+m])
		}
		if math.Abs(ds.PrMonthly[a*Months+m]-ds.PrMonthly[b*Months+m]) > 1e-3*ds.PrMonthly[a*Months+m] {
			t.Fatalf("month %d pr jumps across the cell boundary: %v vs %v",
				m, ds.PrMonthly[a*Months+m], ds.PrMonthly[b*Months+m])
		}
	}

	// With a large blend band, some land nodes are partially blended and the
	// ocean nodes still keep the raw GCM value.
	s = fibonacciSurface(t, 256, func(p [3]float64) float64 {
		if p[2] > 0.3 {
			return 1
		}
		return -1
	})
	opts := DefaultDownscaleOptions()
	opts.BlendKm = 4000
	opts.OrographicGain = 1000
	ds, err = Downscale(uniformGrid(tas0, pr0, 0, 10), s, opts)
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	weights := coastWeights(s, opts.BlendKm)
	partial := 0
	for i := range s.Positions {
		if weights[i] > 0 && weights[i] < 1 {
			partial++
		}
		if s.Elevation[i] <= 0 {
			for m := 0; m < Months; m++ {
				if !almostEqual(ds.TasMonthly[i*Months+m], tas0, 1e-12) ||
					!almostEqual(ds.PrMonthly[i*Months+m], pr0, 1e-12) {
					t.Fatalf("ocean node %d month %d changed", i, m)
				}
			}
		}
	}
	if partial == 0 {
		t.Fatal("test surface has no partially blended land node")
	}
}

func TestDownscaleOceanUnchangedAndCoastBlend(t *testing.T) {
	const (
		tas0  = 280.0
		pr0   = 1e-5
		lapse = 6.5
		blend = 4000.0
	)
	g := uniformGrid(tas0, pr0, 0, 0)
	s := fibonacciSurface(t, 256, func(p [3]float64) float64 {
		if p[2] > 0.3 {
			return 1
		}
		return -1
	})
	opts := DefaultDownscaleOptions()
	opts.LapseRateKPerKm = lapse
	opts.BlendKm = blend
	ds, err := Downscale(g, s, opts)
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	weights := coastWeights(s, blend)
	areas := nodeAreas(t, s)
	coarseField := coarseElevationField(g, s, areas)
	ocean, partial, land := 0, 0, 0
	for i := range s.Positions {
		coarse := sampleCellField(g, coarseField, s.Positions[i])
		for m := 0; m < Months; m++ {
			if s.Elevation[i] <= 0 {
				if !almostEqual(ds.TasMonthly[i*Months+m], tas0, 1e-12) {
					t.Fatalf("ocean node %d month %d tas = %v, want %v", i, m, ds.TasMonthly[i*Months+m], tas0)
				}
				if !almostEqual(ds.PrMonthly[i*Months+m], pr0, 1e-12) {
					t.Fatalf("ocean node %d month %d pr = %v, want %v", i, m, ds.PrMonthly[i*Months+m], pr0)
				}
			} else {
				want := tas0 + weights[i]*lapse*(coarse-s.Elevation[i])
				if !almostEqual(ds.TasMonthly[i*Months+m], want, 1e-9) {
					t.Fatalf("land node %d month %d tas = %v, want %v (w=%v)", i, m, ds.TasMonthly[i*Months+m], want, weights[i])
				}
			}
		}
		if s.Elevation[i] <= 0 {
			ocean++
		} else if weights[i] < 1 {
			partial++
		} else {
			land++
		}
	}
	if ocean == 0 || partial == 0 || land == 0 {
		t.Fatalf("test surface got ocean=%d partial=%d land=%d, want all positive", ocean, partial, land)
	}
}

func TestCoastWeightsSharp(t *testing.T) {
	s := fibonacciSurface(t, 64, func(p [3]float64) float64 {
		if p[2] > 0 {
			return 1
		}
		return -1
	})
	w := coastWeights(s, 0)
	for i, z := range s.Elevation {
		if z > 0 && w[i] != 1 {
			t.Errorf("land node %d weight = %v, want 1 with BlendKm 0", i, w[i])
		}
		if z <= 0 && w[i] != 0 {
			t.Errorf("ocean node %d weight = %v, want 0 with BlendKm 0", i, w[i])
		}
	}
}

func TestDownscaleAllOcean(t *testing.T) {
	g := uniformGrid(280, 1e-5, 0, 0)
	s := fibonacciSurface(t, 64, func(p [3]float64) float64 { return -1 })
	ds, err := Downscale(g, s, DefaultDownscaleOptions())
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	for i := range s.Positions {
		for m := 0; m < Months; m++ {
			if !almostEqual(ds.TasMonthly[i*Months+m], 280, 1e-12) || !almostEqual(ds.PrMonthly[i*Months+m], 1e-5, 1e-12) {
				t.Fatalf("node %d month %d changed on an all-ocean surface", i, m)
			}
		}
	}
	if !almostEqual(ds.LandMeanPr, 1e-5, 1e-12) {
		t.Errorf("LandMeanPr = %v, want fallback to global mean 1e-5", ds.LandMeanPr)
	}
}

func TestHashPositions(t *testing.T) {
	positions := [][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	flat := make([]float64, 0, 9)
	for _, p := range positions {
		flat = append(flat, p[0], p[1], p[2])
	}
	sum := sha256.Sum256(encodeFloat64(flat))
	want := hex.EncodeToString(sum[:])
	if got := HashPositions(positions); got != want {
		t.Fatalf("HashPositions = %s, want %s", got, want)
	}
}

func TestWriteReadDownscaled(t *testing.T) {
	dir := t.TempDir()
	g := uniformGrid(280, 1e-5, 0, 5)
	s := fibonacciSurface(t, 64, func(p [3]float64) float64 {
		return 0.5 + p[2]
	})
	ds, err := Downscale(g, s, DefaultDownscaleOptions())
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	if err := WriteDownscaled(dir, ds); err != nil {
		t.Fatalf("WriteDownscaled: %v", err)
	}
	got, err := ReadDownscaled(dir)
	if err != nil {
		t.Fatalf("ReadDownscaled: %v", err)
	}
	if !reflect.DeepEqual(got, ds) {
		t.Fatalf("ReadDownscaled returned a different artifact than WriteDownscaled was given")
	}
	raw, err := os.ReadFile(filepath.Join(dir, fileJSON))
	if err != nil {
		t.Fatalf("read climate.json: %v", err)
	}
	text := string(raw)
	if !strings.HasSuffix(text, "}\n") {
		t.Fatal("downscaled climate.json does not end with a newline")
	}
	if !strings.Contains(text, "\n  \"magic\": \"CLIMDOWN\",") {
		t.Fatal("downscaled climate.json is not indented by two spaces")
	}
	order := []string{
		`"magic"`, `"format_version"`, `"node_count"`, `"months"`,
		`"domain"`, `"params"`, `"fields"`,
	}
	last := -1
	for _, key := range order {
		idx := strings.Index(text, key)
		if idx < 0 {
			t.Fatalf("downscaled climate.json is missing %s", key)
		}
		if idx <= last {
			t.Fatalf("downscaled climate.json member %s is out of order", key)
		}
		last = idx
	}
	var doc downscaledJSON
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal climate.json: %v", err)
	}
	if doc.Magic != DownscaledMagic || doc.FormatVersion != DownscaledFormatVersion {
		t.Fatalf("header = %q/%d, want %q/%d", doc.Magic, doc.FormatVersion, DownscaledMagic, DownscaledFormatVersion)
	}
	if doc.NodeCount != len(s.Positions) || doc.Months != Months {
		t.Fatalf("shape = %d nodes/%d months, want %d/%d", doc.NodeCount, doc.Months, len(s.Positions), Months)
	}
	if len(doc.Fields) != 3 {
		t.Fatalf("fields has %d entries, want 3", len(doc.Fields))
	}
	wantFields := []string{"tas_monthly", "pr_monthly", "runoff"}
	for i, want := range wantFields {
		if doc.Fields[i].Name != want {
			t.Errorf("fields[%d].name = %q, want %q", i, doc.Fields[i].Name, want)
		}
	}
	for _, name := range []string{"tas_monthly.f64", "pr_monthly.f64", "runoff.f64"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("stat %s: %v", name, err)
		}
	}
}

func TestDownscaledReadErrors(t *testing.T) {
	makeArtifact := func(t *testing.T) (string, *Downscaled) {
		t.Helper()
		dir := t.TempDir()
		g := uniformGrid(280, 1e-5, 0, 0)
		s := fibonacciSurface(t, 32, func(p [3]float64) float64 { return 0.5 + p[2] })
		ds, err := Downscale(g, s, DefaultDownscaleOptions())
		if err != nil {
			t.Fatalf("Downscale: %v", err)
		}
		if err := WriteDownscaled(dir, ds); err != nil {
			t.Fatalf("WriteDownscaled: %v", err)
		}
		return dir, ds
	}
	mutate := func(t *testing.T, dir string, fn func(map[string]any)) {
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
	cases := []struct {
		name    string
		mutate  func(t *testing.T, dir string)
		wantSub string
	}{
		{"bad magic", func(t *testing.T, dir string) {
			mutate(t, dir, func(doc map[string]any) { doc["magic"] = "NOPE" })
		}, "magic"},
		{"bad version", func(t *testing.T, dir string) {
			mutate(t, dir, func(doc map[string]any) { doc["format_version"] = 2 })
		}, "format_version"},
		{"bad node count", func(t *testing.T, dir string) {
			mutate(t, dir, func(doc map[string]any) { doc["node_count"] = 2 })
		}, "node_count"},
		{"bad months", func(t *testing.T, dir string) {
			mutate(t, dir, func(doc map[string]any) { doc["months"] = 11 })
		}, "months"},
		{"wrong field name", func(t *testing.T, dir string) {
			mutate(t, dir, func(doc map[string]any) {
				doc["fields"].([]any)[1].(map[string]any)["name"] = "other"
			})
		}, "fields[1]"},
		{"missing array file", func(t *testing.T, dir string) {
			if err := os.Remove(filepath.Join(dir, "runoff.f64")); err != nil {
				t.Fatalf("remove runoff.f64: %v", err)
			}
		}, "runoff"},
		{"tampered array", func(t *testing.T, dir string) {
			path := filepath.Join(dir, "tas_monthly.f64")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read tas_monthly.f64: %v", err)
			}
			data[0] ^= 0xff
			if err := os.WriteFile(path, data, 0o644); err != nil {
				t.Fatalf("write tas_monthly.f64: %v", err)
			}
		}, "sha256"},
		{"corrupt json", func(t *testing.T, dir string) {
			if err := os.WriteFile(filepath.Join(dir, fileJSON), []byte("{broken"), 0o644); err != nil {
				t.Fatalf("write climate.json: %v", err)
			}
		}, "parse"},
		{"missing json", func(t *testing.T, dir string) {
			if err := os.Remove(filepath.Join(dir, fileJSON)); err != nil {
				t.Fatalf("remove climate.json: %v", err)
			}
		}, "read"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir, _ := makeArtifact(t)
			tc.mutate(t, dir)
			if _, err := ReadDownscaled(dir); err == nil {
				t.Fatalf("ReadDownscaled succeeded, want error containing %q", tc.wantSub)
			} else if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("ReadDownscaled error = %q, want it to contain %q", err, tc.wantSub)
			}
		})
	}
	if _, err := ReadDownscaled(""); err == nil {
		t.Error("ReadDownscaled(\"\") succeeded")
	}
}

func TestWriteDownscaledValidation(t *testing.T) {
	dir := t.TempDir()
	if err := WriteDownscaled(dir, nil); err == nil {
		t.Error("WriteDownscaled(nil) succeeded")
	}
	base := &Downscaled{
		NodeCount:             3,
		DomainPositionsSHA256: HashPositions([][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}),
		DomainSpacingKm:       10,
		DomainRadiusKm:        6370,
		HeightAttribute:       "elevation",
		LapseRateKPerKm:       6.5,
		BlendKm:               50,
		OrographicGain:        5,
		GlobalMeanPr:          1e-5,
		LandMeanPr:            1e-5,
		TasMonthly:            make([]float64, 3*Months),
		PrMonthly:             make([]float64, 3*Months),
		Runoff:                make([]float64, 3),
	}
	cases := []struct {
		name string
		mod  func(*Downscaled)
	}{
		{"short tas", func(d *Downscaled) { d.TasMonthly = make([]float64, 12) }},
		{"short pr", func(d *Downscaled) { d.PrMonthly = make([]float64, 12) }},
		{"short runoff", func(d *Downscaled) { d.Runoff = make([]float64, 2) }},
		{"bad hash", func(d *Downscaled) { d.DomainPositionsSHA256 = "abc" }},
		{"bad spacing", func(d *Downscaled) { d.DomainSpacingKm = 0 }},
		{"bad radius", func(d *Downscaled) { d.DomainRadiusKm = 0 }},
		{"bad lapse", func(d *Downscaled) { d.LapseRateKPerKm = math.NaN() }},
		{"bad blend", func(d *Downscaled) { d.BlendKm = -1 }},
		{"bad gain", func(d *Downscaled) { d.OrographicGain = math.Inf(1) }},
		{"bad global mean", func(d *Downscaled) { d.GlobalMeanPr = -1 }},
		{"bad land mean", func(d *Downscaled) { d.LandMeanPr = 0 }},
		{"empty height attribute", func(d *Downscaled) { d.HeightAttribute = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := *base
			d.TasMonthly = append([]float64(nil), base.TasMonthly...)
			d.PrMonthly = append([]float64(nil), base.PrMonthly...)
			d.Runoff = append([]float64(nil), base.Runoff...)
			tc.mod(&d)
			if err := WriteDownscaled(dir, &d); err == nil {
				t.Errorf("WriteDownscaled succeeded for %s", tc.name)
			}
		})
	}
}

func TestApplyDownscaledToWorld(t *testing.T) {
	ds := &Downscaled{
		NodeCount:             3,
		DomainPositionsSHA256: HashPositions([][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}),
		DomainSpacingKm:       10,
		DomainRadiusKm:        6370,
		HeightAttribute:       "elevation",
		LapseRateKPerKm:       6.5,
		BlendKm:               50,
		OrographicGain:        5,
		GlobalMeanPr:          1e-5,
		LandMeanPr:            2e-5,
		TasMonthly:            make([]float64, 3*Months),
		PrMonthly:             make([]float64, 3*Months),
		Runoff:                []float64{0.5, 1.5, 1.0},
	}
	for m := 0; m < Months; m++ {
		ds.TasMonthly[0*Months+m] = 270 + float64(m)
		ds.TasMonthly[1*Months+m] = 280 + float64(m)
		ds.TasMonthly[2*Months+m] = 275 + float64(m)
		ds.PrMonthly[0*Months+m] = 1e-5
		ds.PrMonthly[1*Months+m] = 3e-5
		ds.PrMonthly[2*Months+m] = 2e-5
	}
	w := testWorld()
	n := w.NumSamples()
	// Resampler copies node 0 to the first half and node 1 to the second.
	resample := func(values []float64, components int) ([]float64, error) {
		out := make([]float64, n*components)
		for i := 0; i < n; i++ {
			node := 0
			if i >= n/2 {
				node = 1
			}
			for k := 0; k < components; k++ {
				out[i*components+k] = values[node*components+k]
			}
		}
		return out, nil
	}
	names, err := ApplyDownscaledToWorld(w, ds, resample, false)
	if err != nil {
		t.Fatalf("ApplyDownscaledToWorld: %v", err)
	}
	wantNames := []string{"temperature_c", "precipitation", "precipitation_mm_per_year", "runoff"}
	if !reflect.DeepEqual(names, wantNames) {
		t.Fatalf("names = %v, want %v", names, wantNames)
	}
	temp := w.Attribute("temperature_c")
	precip := w.Attribute("precipitation")
	prMM := w.Attribute("precipitation_mm_per_year")
	runoff := w.Attribute("runoff")
	if temp == nil || precip == nil || prMM == nil || runoff == nil {
		t.Fatal("missing derived attribute")
	}
	for i := 0; i < n; i++ {
		node := 0
		if i >= n/2 {
			node = 1
		}
		wantTas := 275.5
		wantPr := 1e-5
		if node == 1 {
			wantTas = 285.5
			wantPr = 3e-5
		}
		if !almostEqual(temp.Float64s[i], wantTas-273.15, 1e-12) {
			t.Errorf("temperature_c[%d] = %v, want %v", i, temp.Float64s[i], wantTas-273.15)
		}
		if !almostEqual(precip.Float64s[i], wantPr/1e-5, 1e-12) {
			t.Errorf("precipitation[%d] = %v, want %v", i, precip.Float64s[i], wantPr/1e-5)
		}
		if !almostEqual(prMM.Float64s[i], wantPr*86400*360, 1e-12) {
			t.Errorf("precipitation_mm_per_year[%d] = %v, want %v", i, prMM.Float64s[i], wantPr*86400*360)
		}
		if !almostEqual(runoff.Float64s[i], ds.Runoff[node], 1e-12) {
			t.Errorf("runoff[%d] = %v, want %v", i, runoff.Float64s[i], ds.Runoff[node])
		}
	}

	names, err = ApplyDownscaledToWorld(w, ds, resample, true)
	if err != nil {
		t.Fatalf("ApplyDownscaledToWorld monthly: %v", err)
	}
	wantNames = append(wantNames, "tas_monthly", "pr_monthly")
	if !reflect.DeepEqual(names, wantNames) {
		t.Fatalf("monthly names = %v, want %v", names, wantNames)
	}
	if w.Attribute("tas_monthly") == nil || w.Attribute("pr_monthly") == nil {
		t.Fatal("monthly attributes missing")
	}

	if _, err := ApplyDownscaledToWorld(nil, ds, resample, false); err == nil {
		t.Error("ApplyDownscaledToWorld(nil world) succeeded")
	}
	if _, err := ApplyDownscaledToWorld(w, ds, nil, false); err == nil {
		t.Error("ApplyDownscaledToWorld(nil resampler) succeeded")
	}
	if _, err := ApplyDownscaledToWorld(w, &Downscaled{}, resample, false); err == nil {
		t.Error("ApplyDownscaledToWorld(invalid downscaled) succeeded")
	}
}
