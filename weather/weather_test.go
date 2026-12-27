// SPDX-License-Identifier: AGPL-3.0-or-later

package weather

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/mattrcole/yaee"
)

func TestGaussianLatitudes(t *testing.T) {
	lat, err := GaussianLatitudes(32)
	if err != nil {
		t.Fatal(err)
	}
	want := []float64{85.76058712, 80.26877907, 74.74454037, 69.21297617}
	for i, w := range want {
		if math.Abs(lat[i]-w) > 1e-5 {
			t.Errorf("lat[%d] = %.8f, want %.8f", i, lat[i], w)
		}
	}
	for i := range lat {
		if math.Abs(lat[i]+lat[len(lat)-1-i]) > 1e-12 {
			t.Errorf("lat not symmetric at %d: %g and %g", i, lat[i], lat[len(lat)-1-i])
		}
	}
}

func makeTestWorld() *yaee.World {
	pos := [][3]float64{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
		{-1, 0, 0},
		{0, -1, 0},
		{0, 0, -1},
	}
	elev := []float64{0.5, -1.0, 2.0, -2.0, 1.5, -0.5}
	baseElev := []float64{-0.5, 1.0, -1.0, 2.0, -2.0, 0.3}
	return &yaee.World{
		Config:    yaee.DefaultConfig(),
		Positions: pos,
		Attributes: []yaee.Attribute{
			{Name: "eroded_elevation", Unit: "km", Type: yaee.Float64, Components: 1, Float64s: elev},
			{Name: "elevation", Unit: "km", Type: yaee.Float64, Components: 1, Float64s: baseElev},
		},
	}
}

func TestWriteSurface(t *testing.T) {
	dir := t.TempDir()
	w := makeTestWorld()
	sum, err := WriteSurface(w, SurfaceOptions{OutputDir: dir, Resolution: "T21", Neighbours: 3, SigmaKm: 500})
	if err != nil {
		t.Fatal(err)
	}
	if sum.Resolution.NLAT != 32 || sum.Resolution.NLON != 64 {
		t.Fatalf("unexpected resolution %+v", sum.Resolution)
	}
	if sum.MaxOrographyKm < 0 {
		t.Fatalf("negative max orography %g", sum.MaxOrographyKm)
	}
	files := []string{"orography", "land_sea_mask", "surface_temperature", "sea_ice_cover", "roughness_length", "background_albedo", "glacier_fraction", "soil_water_capacity"}
	for _, field := range files {
		path := filepath.Join(dir, "T21", "N032_surf_"+field+".nc")
		f, err := ncOpen(path)
		if err != nil {
			t.Fatalf("open %s: %v", path, err)
		}
		vals, dims, err := f.readVarDouble("surface")
		f.close()
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if len(dims) != 3 || dims[0] != 1 || dims[1] != 32 || dims[2] != 64 {
			t.Errorf("%s surface dims = %v, want [1 32 64]", field, dims)
		}
		if len(vals) != 1*32*64 {
			t.Errorf("%s has %d values", field, len(vals))
		}
		for _, v := range vals {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Errorf("%s has non-finite value", field)
				break
			}
		}
	}
}

func writeTestMonthly(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	lat := []float64{45, 15, -15, -45}
	lon := []float64{0, 45, 90, 135, 180, 225, 270, 315}
	write := func(name string, is3D bool, latLon bool) {
		f, err := ncCreate(filepath.Join(dir, name+".nc"))
		if err != nil {
			t.Fatal(err)
		}
		timeDim, err := f.defDim("time", 12)
		if err != nil {
			t.Fatal(err)
		}
		var levDim, latDim, lonDim int
		if latDim, err = f.defDim("lat", len(lat)); err != nil {
			t.Fatal(err)
		}
		if lonDim, err = f.defDim("lon", len(lon)); err != nil {
			t.Fatal(err)
		}
		if is3D {
			if levDim, err = f.defDim("lev", 2); err != nil {
				t.Fatal(err)
			}
		}
		var varid int
		if is3D {
			varid, err = f.defVarDouble(name, timeDim, levDim, latDim, lonDim)
		} else {
			varid, err = f.defVarDouble(name, timeDim, latDim, lonDim)
		}
		if err != nil {
			t.Fatal(err)
		}
		n := 12 * len(lat) * len(lon)
		if is3D {
			n *= 2
		}
		vals := make([]float64, n)
		idx := 0
		for m := 0; m < 12; m++ {
			if is3D {
				for lev := 0; lev < 2; lev++ {
					for i := range lat {
						for range lon {
							vals[idx] = float64(lev) + float64(m)*0.01 + float64(i)
							idx++
						}
					}
				}
			} else {
				for i := range lat {
					for range lon {
						switch name {
						case "tas":
							vals[idx] = 270.0 + 5.0*float64(i) + 0.1*float64(m)
						case "tos":
							vals[idx] = 280.0 + 4.0*float64(i) + 0.1*float64(m)
						case "siconc":
							vals[idx] = 0.1*float64(i) + 0.01*float64(m)
						case "pr":
							vals[idx] = 1e-5*(1.0+0.5*float64(i)) + 1e-7*float64(m)
						default:
							vals[idx] = 1.0 + float64(i) + 0.01*float64(m)
						}
						idx++
					}
				}
			}
		}
		if err := f.putVarDouble(varid, vals); err != nil {
			t.Fatal(err)
		}
		if latLon {
			latVar, err := f.defVarDouble("lat", latDim)
			if err != nil {
				t.Fatal(err)
			}
			lonVar, err := f.defVarDouble("lon", lonDim)
			if err != nil {
				t.Fatal(err)
			}
			if err := f.putVarDouble(latVar, lat); err != nil {
				t.Fatal(err)
			}
			if err := f.putVarDouble(lonVar, lon); err != nil {
				t.Fatal(err)
			}
		}
		if err := f.close(); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range twoDVariables {
		write(name, false, name == "tas")
	}
	for _, name := range threeDLowVariables {
		write(name, true, false)
	}
}

func TestWriteSurfaceSeededFromMonthly(t *testing.T) {
	dir := t.TempDir()
	monthlyDir := filepath.Join(dir, "monthly")
	writeTestMonthly(t, monthlyDir)
	w := makeTestWorld()
	sum, err := WriteSurface(w, SurfaceOptions{
		OutputDir:      filepath.Join(dir, "surface"),
		Resolution:     "T21",
		Neighbours:     3,
		SigmaKm:        500,
		SeedMonthlyDir: monthlyDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sum.SeededFrom != monthlyDir {
		t.Errorf("SeededFrom = %q, want %q", sum.SeededFrom, monthlyDir)
	}
	for _, field := range []string{"surface_temperature", "sea_ice_cover"} {
		path := filepath.Join(dir, "surface", "T21", "N032_surf_"+field+".nc")
		f, err := ncOpen(path)
		if err != nil {
			t.Fatal(err)
		}
		vals, dims, err := f.readVarDouble("surface")
		f.close()
		if err != nil {
			t.Fatal(err)
		}
		if len(dims) != 3 || dims[0] != 12 || dims[1] != 32 || dims[2] != 64 {
			t.Errorf("%s dims = %v, want [12 32 64]", field, dims)
		}
		minV, maxV := math.Inf(1), math.Inf(-1)
		for _, v := range vals {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Errorf("%s has non-finite value", field)
				break
			}
			if v < minV {
				minV = v
			}
			if v > maxV {
				maxV = v
			}
		}
		if field == "surface_temperature" && (minV < 270 || maxV > 300) {
			t.Errorf("seeded surface_temperature range %g .. %g K", minV, maxV)
		}
		if field == "sea_ice_cover" && (minV < 0 || maxV > 1) {
			t.Errorf("seeded sea_ice_cover range %g .. %g, want 0..1", minV, maxV)
		}
	}
}

func TestReadPlaSiCMonthlyAlignsCompleteYear(t *testing.T) {
	dir := t.TempDir()
	f, err := ncCreate(filepath.Join(dir, "tas.nc"))
	if err != nil {
		t.Fatal(err)
	}
	timeDim, err := f.defDim("time", 15)
	if err != nil {
		t.Fatal(err)
	}
	latDim, err := f.defDim("lat", 2)
	if err != nil {
		t.Fatal(err)
	}
	lonDim, err := f.defDim("lon", 2)
	if err != nil {
		t.Fatal(err)
	}
	varid, err := f.defVarDouble("tas", timeDim, latDim, lonDim)
	if err != nil {
		t.Fatal(err)
	}
	vals := make([]float64, 15*2*2)
	for ty := 0; ty < 15; ty++ {
		for i := 0; i < 4; i++ {
			vals[ty*4+i] = float64(ty)
		}
	}
	if err := f.putVarDouble(varid, vals); err != nil {
		t.Fatal(err)
	}
	if err := f.close(); err != nil {
		t.Fatal(err)
	}
	slab, err := readPlaSiCMonthly(dir, "tas", 2, 2, false)
	if err != nil {
		t.Fatal(err)
	}
	for m := 0; m < 12; m++ {
		if slab[m*4] != float64(m) {
			t.Fatalf("month %d = %g, want %d (trailing partial months should be ignored)", m, slab[m*4], m)
		}
	}
}

func TestAttachClimateWithLandAttribute(t *testing.T) {
	dir := t.TempDir()
	monthlyDir := filepath.Join(dir, "monthly")
	writeTestMonthly(t, monthlyDir)
	w := makeTestWorld()
	if _, err := AttachClimateWithOptions(w, monthlyDir, AttachOptions{LandAttribute: "elevation"}); err != nil {
		t.Fatal(err)
	}
	runoff := w.Attribute("runoff")
	elev := w.Attribute("elevation")
	sum, count := 0.0, 0
	for i, v := range elev.Float64s {
		if v > 0 {
			sum += runoff.Float64s[i]
			count++
		}
	}
	if count == 0 || math.Abs(sum/float64(count)-1.0) > 1e-12 {
		t.Errorf("elevation land runoff mean = %g, want 1", sum/float64(count))
	}
	if _, err := AttachClimateWithOptions(w, monthlyDir, AttachOptions{LandAttribute: "missing"}); err == nil {
		t.Error("missing land attribute was accepted")
	}
}

func TestAttachClimate(t *testing.T) {
	dir := t.TempDir()
	monthlyDir := filepath.Join(dir, "monthly")
	writeTestMonthly(t, monthlyDir)
	w := makeTestWorld()
	added, err := AttachClimate(w, monthlyDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 2*(len(twoDVariables)+len(threeDLowVariables))+4 {
		t.Fatalf("added %d attributes, want %d", len(added), 2*(len(twoDVariables)+len(threeDLowVariables))+4)
	}
	for _, name := range []string{"temperature_c", "precipitation", "precipitation_mm_per_year", "runoff", "tas_monthly", "pr_monthly", "ua_lowest_monthly", "tas_annual"} {
		if w.Attribute(name) == nil {
			t.Errorf("missing attribute %s", name)
		}
	}
	tasM := w.Attribute("tas_monthly")
	if tasM == nil || tasM.Components != 12 || len(tasM.Float64s) != w.NumSamples()*12 {
		t.Fatalf("tas_monthly = %+v", tasM)
	}
	if tasM.Float64s[1] == tasM.Float64s[0] {
		t.Errorf("tas_monthly should vary by month")
	}
	tempC := w.Attribute("temperature_c")
	tasAnn := w.Attribute("tas_annual")
	for i := 0; i < w.NumSamples(); i++ {
		if math.Abs(tempC.Float64s[i]-(tasAnn.Float64s[i]-273.15)) > 1e-12 {
			t.Errorf("sample %d temperature_c = %g, want %g", i, tempC.Float64s[i], tasAnn.Float64s[i]-273.15)
		}
	}
	runoff := w.Attribute("runoff")
	elev := w.Attribute("eroded_elevation")
	sum, count := 0.0, 0
	for i, v := range elev.Float64s {
		if v > 0 {
			sum += runoff.Float64s[i]
			count++
		}
	}
	if count == 0 || math.Abs(sum/float64(count)-1.0) > 1e-12 {
		t.Errorf("land runoff mean = %g, want 1", sum/float64(count))
	}
}
