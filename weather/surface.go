// SPDX-License-Identifier: AGPL-3.0-or-later

package weather

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/mattrcole/yaee"
)

// Resolution describes one of PlaSiC's supported spectral truncations.
type Resolution struct {
	Name       string
	Truncation int
	NLAT       int
	NLON       int
}

var resolutions = []Resolution{
	{Name: "T21", Truncation: 21, NLAT: 32, NLON: 64},
	{Name: "T31", Truncation: 31, NLAT: 48, NLON: 96},
	{Name: "T42", Truncation: 42, NLAT: 64, NLON: 128},
	{Name: "T85", Truncation: 85, NLAT: 128, NLON: 256},
	{Name: "T170", Truncation: 170, NLAT: 256, NLON: 512},
}

// LookupResolution returns the PlaSiC resolution named T21, T31, T42, T85, or
// T170.
func LookupResolution(name string) (Resolution, error) {
	want := strings.ToUpper(strings.TrimSpace(name))
	for _, r := range resolutions {
		if r.Name == want {
			return r, nil
		}
	}
	return Resolution{}, fmt.Errorf("unsupported resolution %q (supported: T21, T31, T42, T85, T170)", name)
}

// GaussianLatitudes returns n Gaussian quadrature latitudes in degrees,
// ordered north to south. It matches PlaSiC's gaussmod_kernels.c convention.
func GaussianLatitudes(n int) ([]float64, error) {
	if n <= 0 || n%2 != 0 {
		return nil, fmt.Errorf("Gaussian latitude count must be a positive even number, got %d", n)
	}
	lat := make([]float64, n)
	pi := math.Pi
	half := n / 2
	for i := 0; i < half; i++ {
		// Numerical Recipes initial guess for the (i+1)-th positive zero.
		x := math.Cos(pi * (float64(i) + 0.75) / (float64(n) + 0.5))
		var p1, p2, p3 float64
		pp := 1.0
		for iter := 0; iter < 100; iter++ {
			p1 = 1.0
			p2 = 0.0
			for j := 1; j <= n; j++ {
				p3 = p2
				p2 = p1
				p1 = ((2.0*float64(j)-1.0)*x*p2 - (float64(j)-1.0)*p3) / float64(j)
			}
			pp = float64(n) * (x*p1 - p2) / (x*x - 1.0)
			dx := p1 / pp
			x -= dx
			if math.Abs(dx) < 1e-15 {
				break
			}
		}
		deg := math.Asin(x) * 180.0 / pi
		lat[i] = deg
		lat[n-1-i] = -deg
	}
	return lat, nil
}

// SurfaceOptions configures WriteSurface.
type SurfaceOptions struct {
	// HeightAttribute is the per-sample float64 attribute in km to use as
	// surface elevation. The default is "eroded_elevation".
	HeightAttribute string
	// Resolution is one of T21, T31, T42, T85, T170. The default is T21.
	Resolution string
	// OutputDir is PlaSiC's --data-dir root. Files are written to
	// OutputDir/<Resolution>/N<NLAT>_surf_<field>.nc.
	OutputDir string
	// Neighbours is the number of nearest yaee samples averaged into each
	// Gaussian grid cell. The default is 256.
	Neighbours int
	// SigmaKm is the Gaussian smoothing scale for the nearest-sample average.
	// The default is 180 km.
	SigmaKm float64
	// SourceSHA256 is written to each file's source_sha256 global attribute.
	// If empty, a hash of the input positions and elevation is used.
	SourceSHA256 string
}

// SurfaceSummary reports what WriteSurface produced.
type SurfaceSummary struct {
	Resolution         Resolution
	OutputDir          string
	SourceLandFraction float64
	GridLandMean       float64
	GridLandCells      int
	MaxOrographyKm     float64
	SourceSHA256       string
}

// WriteSurface writes the eight NetCDF cold-start surface files PlaSiC reads
// from <--data-dir>/<T21|T42|...>/Nsomething_surf_<field>.nc.
//
// Orography is max(elevation, 0) in km converted to geopotential
// (m² s⁻² = elevation_m * 9.80665). Land is elevation > 0. The remaining
// fields are the documented initial guesses used for the first yaee weather
// artifact: zonal surface temperature 300 - 45*sin²(lat) K, zero sea ice and
// glacier fraction, roughness 0.2 m, background albedo 0.2, and soil water
// capacity 0.25 m.
func WriteSurface(w *yaee.World, opts SurfaceOptions) (*SurfaceSummary, error) {
	if w == nil {
		return nil, fmt.Errorf("weather: nil world")
	}
	if opts.HeightAttribute == "" {
		opts.HeightAttribute = "eroded_elevation"
	}
	if opts.Resolution == "" {
		opts.Resolution = "T21"
	}
	if opts.Neighbours == 0 {
		opts.Neighbours = 256
	}
	if opts.SigmaKm == 0 {
		opts.SigmaKm = 180
	}
	if opts.OutputDir == "" {
		return nil, fmt.Errorf("weather: OutputDir is required")
	}
	if opts.Neighbours < 1 {
		return nil, fmt.Errorf("weather: Neighbours must be positive, got %d", opts.Neighbours)
	}
	if !(opts.SigmaKm > 0) || math.IsNaN(opts.SigmaKm) || math.IsInf(opts.SigmaKm, 0) {
		return nil, fmt.Errorf("weather: SigmaKm must be finite and positive, got %g", opts.SigmaKm)
	}
	res, err := LookupResolution(opts.Resolution)
	if err != nil {
		return nil, fmt.Errorf("weather: %w", err)
	}
	attr := w.Attribute(opts.HeightAttribute)
	if attr == nil {
		names := make([]string, 0, len(w.Attributes))
		for _, a := range w.Attributes {
			names = append(names, a.Name)
		}
		return nil, fmt.Errorf("weather: attribute %q not found (available: %s)", opts.HeightAttribute, strings.Join(names, ", "))
	}
	n := w.NumSamples()
	if attr.Type != yaee.Float64 || attr.Components != 1 || len(attr.Float64s) != n {
		return nil, fmt.Errorf("weather: attribute %q must be a per-sample float64 scalar", opts.HeightAttribute)
	}

	lat, err := GaussianLatitudes(res.NLAT)
	if err != nil {
		return nil, err
	}
	lon := make([]float64, res.NLON)
	for i := range lon {
		lon[i] = 360.0 * float64(i) / float64(res.NLON)
	}
	gridPos := make([][3]float64, len(lat)*len(lon))
	for i, la := range lat {
		phi := la * math.Pi / 180.0
		for j, lo := range lon {
			lam := lo * math.Pi / 180.0
			gridPos[i*len(lon)+j] = [3]float64{
				math.Cos(phi) * math.Cos(lam),
				math.Cos(phi) * math.Sin(lam),
				math.Sin(phi),
			}
		}
	}

	k := opts.Neighbours
	if k > n {
		k = n
	}
	sourceHash := opts.SourceSHA256
	if sourceHash == "" {
		sourceHash = hashWorldData(w.Positions, attr.Float64s)
	}
	radiusKm := w.Config.Radius
	if !(radiusKm > 0) || math.IsNaN(radiusKm) || math.IsInf(radiusKm, 0) {
		radiusKm = 6370
	}
	sigmaRad := opts.SigmaKm / radiusKm
	// Collect within enough radius to contain the k nearest samples for an
	// Earth-like 25 km mesh. A coarse test world falls back to all samples.
	collectRad := 4.0 * sigmaRad
	if collectRad > math.Pi {
		collectRad = math.Pi
	}
	cosCollect := math.Cos(collectRad)

	landGrid := make([]float64, len(gridPos))
	orogGrid := make([]float64, len(gridPos))

	type candidate struct {
		dot float64
		idx int
	}
	var wg sync.WaitGroup
	workers := runtime.GOMAXPROCS(0)
	if workers > len(gridPos) {
		workers = len(gridPos)
	}
	jobs := make(chan int)
	errCh := make(chan error, workers)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cand := make([]candidate, 0, 1024)
			for gi := range jobs {
				gp := gridPos[gi]
				cand = cand[:0]
				for si, sp := range w.Positions {
					dot := gp[0]*sp[0] + gp[1]*sp[1] + gp[2]*sp[2]
					if dot >= cosCollect {
						cand = append(cand, candidate{dot: dot, idx: si})
					}
				}
				if len(cand) < k {
					// Coarse or unusual world: fall back to all samples.
					cand = cand[:0]
					for si, sp := range w.Positions {
						dot := gp[0]*sp[0] + gp[1]*sp[1] + gp[2]*sp[2]
						cand = append(cand, candidate{dot: dot, idx: si})
					}
				}
				sort.Slice(cand, func(a, b int) bool {
					if cand[a].dot == cand[b].dot {
						return cand[a].idx < cand[b].idx
					}
					return cand[a].dot > cand[b].dot
				})
				if len(cand) > k {
					cand = cand[:k]
				}
				var wsum, lsum, osum float64
				for _, c := range cand {
					dot := c.dot
					if dot > 1 {
						dot = 1
					}
					if dot < -1 {
						dot = -1
					}
					chord := math.Sqrt(math.Max(0, 2.0-2.0*dot))
					d := chord / sigmaRad
					wt := math.Exp(-0.5 * d * d)
					e := attr.Float64s[c.idx]
					if e > 0 {
						lsum += wt
						osum += wt * e
					}
					wsum += wt
				}
				if wsum <= 0 {
					errCh <- fmt.Errorf("weather: no weighted samples for grid point %d", gi)
					return
				}
				landGrid[gi] = lsum / wsum
				orogGrid[gi] = osum / wsum
			}
		}()
	}
	for i := range gridPos {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	close(errCh)
	if err := <-errCh; err != nil {
		return nil, err
	}

	sourceLand := 0
	for _, e := range attr.Float64s {
		if e > 0 {
			sourceLand++
		}
	}
	gridLandMean := 0.0
	gridLandCells := 0
	maxOrog := 0.0
	for i, v := range landGrid {
		gridLandMean += v
		if v > 0.5 {
			gridLandCells++
		}
		if orogGrid[i] > maxOrog {
			maxOrog = orogGrid[i]
		}
	}
	gridLandMean /= float64(len(landGrid))

	outDir := filepath.Join(opts.OutputDir, res.Name)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("weather: create %s: %w", outDir, err)
	}
	T := make([]float64, len(lat)*len(lon))
	for i, la := range lat {
		sinLat := math.Sin(la * math.Pi / 180.0)
		val := 300.0 - 45.0*sinLat*sinLat
		for j := range lon {
			T[i*len(lon)+j] = val
		}
	}
	orog := make([]float64, len(orogGrid))
	for i, v := range orogGrid {
		orog[i] = v * 1000.0 * 9.80665
	}
	zeros := make([]float64, len(orogGrid))
	for i := range zeros {
		zeros[i] = 0
	}
	roughness := make([]float64, len(orogGrid))
	albedo := make([]float64, len(orogGrid))
	soil := make([]float64, len(orogGrid))
	for i := range orogGrid {
		roughness[i] = 0.2
		albedo[i] = 0.2
		soil[i] = 0.25
	}

	files := []struct {
		field    string
		longName string
		data     []float64
	}{
		{"orography", "surface geopotential orography", orog},
		{"land_sea_mask", "land sea mask fraction", landGrid},
		{"surface_temperature", "surface temperature", T},
		{"sea_ice_cover", "sea ice cover", zeros},
		{"roughness_length", "surface roughness length", roughness},
		{"background_albedo", "background albedo", albedo},
		{"glacier_fraction", "glacier fraction", zeros},
		{"soil_water_capacity", "soil water capacity", soil},
	}
	for _, f := range files {
		path := filepath.Join(outDir, fmt.Sprintf("N%03d_surf_%s.nc", res.NLAT, f.field))
		if err := writeSurfaceFile(path, f.field, f.longName, res, lat, lon, f.data, sourceHash, opts.SigmaKm, opts.Neighbours); err != nil {
			return nil, err
		}
	}
	return &SurfaceSummary{
		Resolution:         res,
		OutputDir:          outDir,
		SourceLandFraction: float64(sourceLand) / float64(n),
		GridLandMean:       gridLandMean,
		GridLandCells:      gridLandCells,
		MaxOrographyKm:     maxOrog,
		SourceSHA256:       sourceHash,
	}, nil
}

func hashWorldData(pos [][3]float64, values []float64) string {
	h := sha256.New()
	buf := make([]byte, 8)
	for _, p := range pos {
		for _, v := range p {
			binary.LittleEndian.PutUint64(buf, math.Float64bits(v))
			h.Write(buf)
		}
	}
	for _, v := range values {
		binary.LittleEndian.PutUint64(buf, math.Float64bits(v))
		h.Write(buf)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func writeSurfaceFile(path, fieldName, longName string, res Resolution, lat, lon, data []float64, sourceSHA256 string, sigmaKm float64, neighbours int) error {
	f, err := ncCreate(path)
	if err != nil {
		return fmt.Errorf("weather: %w", err)
	}
	defer f.close()
	if err := f.putGlobalText("Conventions", "CF-1.10"); err != nil {
		return err
	}
	if err := f.putGlobalText("title", "PlaSiC surface initialization field"); err != nil {
		return err
	}
	if err := f.putGlobalInt("spectral_truncation", res.Truncation); err != nil {
		return err
	}
	if err := f.putGlobalInt("latitude_count", res.NLAT); err != nil {
		return err
	}
	if err := f.putGlobalInt("longitude_count", res.NLON); err != nil {
		return err
	}
	if err := f.putGlobalInt("source_record_count", 1); err != nil {
		return err
	}
	if err := f.putGlobalText("source_sha256", sourceSHA256); err != nil {
		return err
	}
	if err := f.putGlobalText("source_format", fmt.Sprintf("yaee surface generated by yaee/weather: %d nearest samples, Gaussian sigma %g km; orography = max(eroded_elevation_km,0)*1000*9.80665", neighbours, sigmaKm)); err != nil {
		return err
	}
	if err := f.putGlobalText("source_numeric_storage", "IEEE-754 float64"); err != nil {
		return err
	}
	if err := f.putGlobalText("grid_order", "surface[time,lat,lon], north-to-south Gaussian latitude, longitude varies fastest"); err != nil {
		return err
	}
	if err := f.putGlobalText("field_name", fieldName); err != nil {
		return err
	}
	if err := f.putGlobalInt("surface_format_version", 2); err != nil {
		return err
	}
	timeDim, err := f.defDim("time", 1)
	if err != nil {
		return err
	}
	latDim, err := f.defDim("lat", len(lat))
	if err != nil {
		return err
	}
	lonDim, err := f.defDim("lon", len(lon))
	if err != nil {
		return err
	}
	timeVar, err := f.defVarInt("time", timeDim)
	if err != nil {
		return err
	}
	if err := f.putVarText(timeVar, "long_name", "monthly climatology offset"); err != nil {
		return err
	}
	if err := f.putVarText(timeVar, "units", "months since 2009-01-01 00:00:00"); err != nil {
		return err
	}
	if err := f.putVarText(timeVar, "calendar", "360_day"); err != nil {
		return err
	}
	latVar, err := f.defVarDouble("lat", latDim)
	if err != nil {
		return err
	}
	if err := f.putVarText(latVar, "standard_name", "latitude"); err != nil {
		return err
	}
	if err := f.putVarText(latVar, "long_name", "Gaussian latitude"); err != nil {
		return err
	}
	if err := f.putVarText(latVar, "units", "degrees_north"); err != nil {
		return err
	}
	if err := f.putVarText(latVar, "axis", "Y"); err != nil {
		return err
	}
	lonVar, err := f.defVarDouble("lon", lonDim)
	if err != nil {
		return err
	}
	if err := f.putVarText(lonVar, "standard_name", "longitude"); err != nil {
		return err
	}
	if err := f.putVarText(lonVar, "units", "degrees_east"); err != nil {
		return err
	}
	if err := f.putVarText(lonVar, "axis", "X"); err != nil {
		return err
	}
	surfVar, err := f.defVarDouble("surface", timeDim, latDim, lonDim)
	if err != nil {
		return err
	}
	if err := f.putVarText(surfVar, "long_name", longName); err != nil {
		return err
	}
	if err := f.putVarText(surfVar, "coordinates", "time lat lon"); err != nil {
		return err
	}
	if err := f.putVarText(surfVar, "field_name", fieldName); err != nil {
		return err
	}
	if err := f.putVarInt(timeVar, []int32{0}); err != nil {
		return err
	}
	if err := f.putVarDouble(latVar, lat); err != nil {
		return err
	}
	if err := f.putVarDouble(lonVar, lon); err != nil {
		return err
	}
	if err := f.putVarDouble(surfVar, data); err != nil {
		return err
	}
	if err := f.close(); err != nil {
		return err
	}
	return nil
}
