// SPDX-License-Identifier: AGPL-3.0-or-later

package weather

import (
	"fmt"
	"math"
	"path/filepath"

	"github.com/mattrcole/yaee"
)

var twoDVariables = []string{
	"ps", "ts", "tas", "tos", "siconc", "sithick", "snd", "mrso",
	"pr", "evspsbl", "hfss", "hfls", "rsdt", "rsut", "rlut", "rsds",
	"rsus", "rlds", "rlus", "albedo", "mlotst", "co2",
}

var threeDLowVariables = []string{"ua", "va", "ta", "hus", "cl"}

var variableUnits = map[string]string{
	"ps": "Pa", "ts": "K", "tas": "K", "tos": "K", "siconc": "1",
	"sithick": "m", "snd": "m", "mrso": "m",
	"pr": "kg m-2 s-1", "evspsbl": "kg m-2 s-1",
	"hfss": "W m-2", "hfls": "W m-2",
	"rsdt": "W m-2", "rsut": "W m-2", "rlut": "W m-2",
	"rsds": "W m-2", "rsus": "W m-2", "rlds": "W m-2",
	"rlus": "W m-2", "albedo": "1", "mlotst": "m", "co2": "1e-6",
	"ua": "m s-1", "va": "m s-1", "ta": "K",
	"hus": "kg kg-1", "cl": "1",
}

const fillThreshold = 1e19

type bilinearWeights struct {
	j0, j1, i0, i1     []int32
	w00, w01, w10, w11 []float64
	nlat, nlon         int
}

func makeBilinearWeights(pos [][3]float64, lat, lon []float64) *bilinearWeights {
	nlat := len(lat)
	nlon := len(lon)
	b := &bilinearWeights{
		j0: make([]int32, len(pos)), j1: make([]int32, len(pos)),
		i0: make([]int32, len(pos)), i1: make([]int32, len(pos)),
		w00: make([]float64, len(pos)), w01: make([]float64, len(pos)),
		w10: make([]float64, len(pos)), w11: make([]float64, len(pos)),
		nlat: nlat, nlon: nlon,
	}
	latAsc := make([]float64, nlat)
	for i := range lat {
		latAsc[i] = lat[nlat-1-i]
	}
	dlon := 360.0 / float64(nlon)
	for s, p := range pos {
		z := p[2]
		if z > 1 {
			z = 1
		}
		if z < -1 {
			z = -1
		}
		latDeg := math.Asin(z) * 180.0 / math.Pi
		lonDeg := math.Atan2(p[1], p[0]) * 180.0 / math.Pi
		if lonDeg < 0 {
			lonDeg += 360
		}
		posLat := interpDescendingToAscending(latAsc, latDeg)
		fj := int(math.Floor(posLat))
		if fj < 0 {
			fj = 0
		}
		if fj > nlat-2 {
			fj = nlat - 2
		}
		fy := posLat - float64(fj)
		if fy < 0 {
			fy = 0
		}
		if fy > 1 {
			fy = 1
		}
		j0 := fj
		j1 := fj + 1

		xlon := lonDeg / dlon
		flon := math.Floor(xlon)
		fx := xlon - flon
		i0 := int(flon) % nlon
		if i0 < 0 {
			i0 += nlon
		}
		i1 := (i0 + 1) % nlon
		b.j0[s], b.j1[s] = int32(j0), int32(j1)
		b.i0[s], b.i1[s] = int32(i0), int32(i1)
		b.w00[s] = (1 - fy) * (1 - fx)
		b.w01[s] = (1 - fy) * fx
		b.w10[s] = fy * (1 - fx)
		b.w11[s] = fy * fx
	}
	return b
}

func interpDescendingToAscending(asc []float64, x float64) float64 {
	n := len(asc)
	if n == 1 || x <= asc[0] {
		return 0
	}
	if x >= asc[n-1] {
		return float64(n - 1)
	}
	lo, hi := 0, n-1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if asc[mid] <= x {
			lo = mid
		} else {
			hi = mid
		}
	}
	if asc[hi] == asc[lo] {
		return float64(lo)
	}
	return float64(lo) + (x-asc[lo])/(asc[hi]-asc[lo])
}

func (b *bilinearWeights) sample(slab []float64, month int, out []float64) {
	plane := month * b.nlat * b.nlon
	nlon := b.nlon
	for s := range out {
		base := plane
		j0 := int(b.j0[s])
		j1 := int(b.j1[s])
		i0 := int(b.i0[s])
		i1 := int(b.i1[s])
		v := b.w00[s]*slab[base+j0*nlon+i0] +
			b.w01[s]*slab[base+j0*nlon+i1] +
			b.w10[s]*slab[base+j1*nlon+i0] +
			b.w11[s]*slab[base+j1*nlon+i1]
		out[s] = v
	}
}

func setFloat64Attribute(w *yaee.World, name, unit string, components int, values []float64) {
	kept := w.Attributes[:0]
	for _, a := range w.Attributes {
		if a.Name != name {
			kept = append(kept, a)
		}
	}
	w.Attributes = kept
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name:       name,
		Unit:       unit,
		Type:       yaee.Float64,
		Components: components,
		Float64s:   values,
	})
}

// AttachOptions configures AttachClimateWithOptions.
type AttachOptions struct {
	// LandAttribute is the per-sample float64 elevation attribute (in km)
	// whose positive values define land for the land-mean runoff
	// normalization. The default is "eroded_elevation".
	LandAttribute string
}

// AttachClimate reads PlaSiC's monthly NetCDF output directory and attaches
// the final year's monthly means (12 components per field, January to
// December), annual means, and the erosion compatibility fields to w, using
// "eroded_elevation" as the land mask.
func AttachClimate(w *yaee.World, monthlyDir string) ([]string, error) {
	return AttachClimateWithOptions(w, monthlyDir, AttachOptions{})
}

// AttachClimateWithOptions reads PlaSiC's monthly NetCDF output directory and
// attaches the final complete calendar year's monthly means (12 components per
// field, January to December; trailing partial months are ignored), annual
// means, and the erosion compatibility fields to w.
//
// The 27 PlaSiC fields read are all 22 single-level fields plus the lowest
// atmospheric level (sigma=0.9833) of ua, va, ta, hus, and cl. Masked values
// are NaN. The compatibility fields are:
//   - temperature_c: tas annual mean - 273.15, °C
//   - precipitation_mm_per_year: pr annual mean * 86400 * 360, mm/year
//   - precipitation: pr annual mean / global mean, dimensionless (global mean 1)
//   - runoff: pr annual mean / mean over the land attribute > 0, dimensionless
//     (land mean 1)
//
// Every existing attribute with one of the new names is replaced; all other
// attributes are unchanged.
func AttachClimateWithOptions(w *yaee.World, monthlyDir string, opts AttachOptions) ([]string, error) {
	if w == nil {
		return nil, fmt.Errorf("weather: nil world")
	}
	if monthlyDir == "" {
		return nil, fmt.Errorf("weather: monthly output directory is required")
	}
	landAttrName := opts.LandAttribute
	if landAttrName == "" {
		landAttrName = "eroded_elevation"
	}
	n := w.NumSamples()

	tasFile, err := ncOpen(filepath.Join(monthlyDir, "tas.nc"))
	if err != nil {
		return nil, fmt.Errorf("weather: %w", err)
	}
	lat, _, err := tasFile.readVarDouble("lat")
	if err != nil {
		tasFile.close()
		return nil, fmt.Errorf("weather: read lat: %w", err)
	}
	lon, _, err := tasFile.readVarDouble("lon")
	if err != nil {
		tasFile.close()
		return nil, fmt.Errorf("weather: read lon: %w", err)
	}
	tasFile.close()
	nlat, nlon := len(lat), len(lon)
	if nlat < 2 || nlon < 2 {
		return nil, fmt.Errorf("weather: invalid monthly grid %dx%d", nlat, nlon)
	}
	bil := makeBilinearWeights(w.Positions, lat, lon)

	added := make([]string, 0, 2*(len(twoDVariables)+len(threeDLowVariables))+4)
	annual := make(map[string][]float64, len(twoDVariables)+len(threeDLowVariables))

	readField := func(name string, want3D bool) ([]float64, []float64, error) {
		slab, err := readPlaSiCMonthly(monthlyDir, name, nlat, nlon, want3D)
		if err != nil {
			return nil, nil, err
		}
		mapped := make([]float64, n*12)
		monthBuf := make([]float64, n)
		for m := 0; m < 12; m++ {
			bil.sample(slab, m, monthBuf)
			for s := 0; s < n; s++ {
				mapped[s*12+m] = monthBuf[s]
			}
		}
		ann := make([]float64, n)
		for s := 0; s < n; s++ {
			sum := 0.0
			for m := 0; m < 12; m++ {
				sum += mapped[s*12+m]
			}
			ann[s] = sum / 12.0
		}
		return mapped, ann, nil
	}

	for _, name := range twoDVariables {
		mapped, ann, err := readField(name, false)
		if err != nil {
			return nil, err
		}
		annual[name] = ann
		unit := variableUnits[name]
		attrName := name + "_monthly"
		setFloat64Attribute(w, attrName, unit, 12, mapped)
		added = append(added, attrName)
	}
	for _, name := range threeDLowVariables {
		mapped, ann, err := readField(name, true)
		if err != nil {
			return nil, err
		}
		annual[name] = ann
		unit := variableUnits[name]
		attrName := name + "_lowest_monthly"
		setFloat64Attribute(w, attrName, unit, 12, mapped)
		added = append(added, attrName)
	}

	for _, name := range twoDVariables {
		attrName := name + "_annual"
		setFloat64Attribute(w, attrName, variableUnits[name], 1, annual[name])
		added = append(added, attrName)
	}
	for _, name := range threeDLowVariables {
		attrName := name + "_lowest_annual"
		setFloat64Attribute(w, attrName, variableUnits[name], 1, annual[name])
		added = append(added, attrName)
	}

	landAttr := w.Attribute(landAttrName)
	if landAttr == nil || landAttr.Type != yaee.Float64 || landAttr.Components != 1 || len(landAttr.Float64s) != n {
		return nil, fmt.Errorf("weather: world has no usable per-sample float64 scalar %q attribute for land-mean runoff normalization", landAttrName)
	}
	land := landAttr.Float64s
	tasAnn := annual["tas"]
	prAnn := annual["pr"]
	tempC := make([]float64, n)
	prMM := make([]float64, n)
	precipRel := make([]float64, n)
	runoff := make([]float64, n)
	globalSum := 0.0
	landSum := 0.0
	landCount := 0
	for s := 0; s < n; s++ {
		tempC[s] = tasAnn[s] - 273.15
		prMM[s] = prAnn[s] * 86400.0 * 360.0
		globalSum += prAnn[s]
		if land[s] > 0 {
			landSum += prAnn[s]
			landCount++
		}
	}
	globalMean := globalSum / float64(n)
	landMean := 0.0
	if landCount > 0 {
		landMean = landSum / float64(landCount)
	}
	if !(globalMean > 0) {
		globalMean = 1
	}
	if !(landMean > 0) {
		landMean = 1
	}
	for s := 0; s < n; s++ {
		precipRel[s] = prAnn[s] / globalMean
		runoff[s] = prAnn[s] / landMean
	}
	setFloat64Attribute(w, "temperature_c", "°C", 1, tempC)
	added = append(added, "temperature_c")
	setFloat64Attribute(w, "precipitation_mm_per_year", "mm/year", 1, prMM)
	added = append(added, "precipitation_mm_per_year")
	setFloat64Attribute(w, "precipitation", "", 1, precipRel)
	added = append(added, "precipitation")
	setFloat64Attribute(w, "runoff", "", 1, runoff)
	added = append(added, "runoff")
	return added, nil
}

// readPlaSiCMonthly reads the final complete calendar year (12 monthly records,
// January to December) of one PlaSiC monthly NetCDF variable; trailing partial
// months are ignored. For 3-D variables it returns the lowest atmospheric level
// (sigma=0.9833 in the standard T21 build).
func readPlaSiCMonthly(dir, name string, nlat, nlon int, want3D bool) ([]float64, error) {
	path := filepath.Join(dir, name+".nc")
	f, err := ncOpen(path)
	if err != nil {
		return nil, fmt.Errorf("weather: %s: %w", path, err)
	}
	defer f.close()
	values, dims, err := f.readVarDouble(name)
	if err != nil {
		return nil, fmt.Errorf("weather: %s: %w", path, err)
	}
	if want3D {
		if len(dims) != 4 {
			return nil, fmt.Errorf("weather: %s: expected 4 dimensions, got %v", path, dims)
		}
		if dims[2] != nlat || dims[3] != nlon {
			return nil, fmt.Errorf("weather: %s: grid %dx%d, want %dx%d", path, dims[2], dims[3], nlat, nlon)
		}
	} else {
		if len(dims) != 3 {
			return nil, fmt.Errorf("weather: %s: expected 3 dimensions, got %v", path, dims)
		}
		if dims[1] != nlat || dims[2] != nlon {
			return nil, fmt.Errorf("weather: %s: grid %dx%d, want %dx%d", path, dims[1], dims[2], nlat, nlon)
		}
	}
	ntime := dims[0]
	completeMonths := ntime - ntime%12
	if completeMonths < 12 {
		return nil, fmt.Errorf("weather: %s: only %d monthly records, need at least 12 complete months", path, ntime)
	}
	first := completeMonths - 12
	slab := make([]float64, 12*nlat*nlon)
	nlev := 1
	if want3D {
		nlev = dims[1]
	}
	for m := 0; m < 12; m++ {
		t := first + m
		for i := 0; i < nlat; i++ {
			for j := 0; j < nlon; j++ {
				var src int
				if want3D {
					lev := nlev - 1
					src = ((t*nlev+lev)*nlat+i)*nlon + j
				} else {
					src = (t*nlat+i)*nlon + j
				}
				v := values[src]
				if math.IsNaN(v) || math.Abs(v) > fillThreshold {
					v = math.NaN()
				}
				slab[(m*nlat+i)*nlon+j] = v
			}
		}
	}
	return slab, nil
}
