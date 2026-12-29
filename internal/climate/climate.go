// SPDX-License-Identifier: AGPL-3.0-or-later

// Package climate reads, writes, and samples the native climate grid
// (climate-grid) described in docs/world-directory.md section 8.
package climate

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/internal/worlddir"
)

// Climate grid format constants from docs/world-directory.md section 8.
const (
	// Magic is the value of climate.json's magic member.
	Magic = "CLIMGRID"
	// FormatVersion is the climate.json format version written and accepted
	// by this package. Version 2 adds the lowest-level wind fields
	// ua_lowest_monthly and va_lowest_monthly.
	FormatVersion = 2
	// Months is the number of monthly components in each field.
	Months = 12
)

const (
	arrayTypeFloat64 = "float64"

	fileLat  = "lat.f64"
	fileLon  = "lon.f64"
	fileTas  = "tas_monthly.f64"
	filePr   = "pr_monthly.f64"
	fileUa   = "ua_lowest_monthly.f64"
	fileVa   = "va_lowest_monthly.f64"
	fileJSON = "climate.json"

	unitDegreesNorth = "degrees_north"
	unitDegreesEast  = "degrees_east"
	unitTas          = "K"
	unitPr           = "kg m-2 s-1"
	unitUa           = "m s-1"
	unitVa           = "m s-1"
)

// Grid is a native climate grid: latitude and longitude coordinates and the
// monthly surface air temperature, precipitation, and lowest-level wind
// fields.
type Grid struct {
	// Lat holds latitudes in degrees north, in stored PlaSiC order
	// (typically descending from north to south).
	Lat []float64
	// Lon holds longitudes in degrees east, in stored PlaSiC order
	// (typically ascending in 0..360).
	Lon []float64
	// TasMonthly holds monthly near-surface air temperature in K, length
	// len(Lat)*len(Lon)*12, laid out as [(j*nlon+i)*12 + month] where j
	// indexes Lat, i indexes Lon, and month 0 is January.
	TasMonthly []float64
	// PrMonthly holds monthly precipitation rate in kg m-2 s-1, length
	// len(Lat)*len(Lon)*12, laid out as [(j*nlon+i)*12 + month] where j
	// indexes Lat, i indexes Lon, and month 0 is January.
	PrMonthly []float64
	// UaLowestMonthly holds the lowest-level atmospheric eastward wind in
	// m s-1, length len(Lat)*len(Lon)*12, laid out as [(j*nlon+i)*12 + month]
	// where j indexes Lat, i indexes Lon, and month 0 is January.
	UaLowestMonthly []float64
	// VaLowestMonthly holds the lowest-level atmospheric northward wind in
	// m s-1, length len(Lat)*len(Lon)*12, laid out as [(j*nlon+i)*12 + month]
	// where j indexes Lat, i indexes Lon, and month 0 is January.
	VaLowestMonthly []float64

	// mu guards the lazily computed global mean precipitation. A Grid is
	// read-only after Read or Write; these fields only memoize a pure
	// function of Lat, Lon, and PrMonthly.
	mu              sync.Mutex
	globalMeanPr    float64
	globalMeanReady bool
}

// Sample holds the climate interpolated at one direction on the sphere.
type Sample struct {
	// TasMonthlyK holds the 12 monthly temperatures in K, January to
	// December.
	TasMonthlyK [12]float64
	// PrMonthlyRate holds the 12 monthly precipitation rates in kg m-2 s-1,
	// January to December.
	PrMonthlyRate [12]float64
	// UaLowestMonthly holds the 12 monthly lowest-level eastward wind
	// components in m s-1, January to December.
	UaLowestMonthly [12]float64
	// VaLowestMonthly holds the 12 monthly lowest-level northward wind
	// components in m s-1, January to December.
	VaLowestMonthly [12]float64
	// TemperatureC is the annual mean temperature in °C.
	TemperatureC float64
	// PrecipitationMMPerYear is annual precipitation in mm/year.
	PrecipitationMMPerYear float64
	// Precipitation is annual precipitation relative to the global mean.
	Precipitation float64
	// PrAnnual is annual mean precipitation in kg m-2 s-1.
	PrAnnual float64
}

// arrayDescriptor is one array descriptor in climate.json. Name and Unit are
// omitted for descriptors that do not have them.
type arrayDescriptor struct {
	Name       string `json:"name,omitempty"`
	Path       string `json:"path"`
	Type       string `json:"type"`
	Components int    `json:"components"`
	Count      int    `json:"count"`
	SHA256     string `json:"sha256"`
	Bytes      int64  `json:"bytes"`
	Unit       string `json:"unit,omitempty"`
}

// climateJSON is the top-level climate.json document.
type climateJSON struct {
	Magic         string            `json:"magic"`
	FormatVersion int               `json:"format_version"`
	NLat          int               `json:"nlat"`
	NLon          int               `json:"nlon"`
	Months        int               `json:"months"`
	Lat           arrayDescriptor   `json:"lat"`
	Lon           arrayDescriptor   `json:"lon"`
	Fields        []arrayDescriptor `json:"fields"`
}

// Read reads and validates the climate grid in dir.
func Read(dir string) (*Grid, error) {
	if dir == "" {
		return nil, fmt.Errorf("climate: directory is empty")
	}
	path := filepath.Join(dir, fileJSON)
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("climate: read %s: %w", path, err)
	}
	var doc climateJSON
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("climate: parse %s: %w", path, err)
	}
	if doc.Magic != Magic {
		return nil, fmt.Errorf("climate: %s magic is %q, want %q", path, doc.Magic, Magic)
	}
	if doc.FormatVersion != FormatVersion {
		return nil, fmt.Errorf("climate: %s format_version is %d, want %d", path, doc.FormatVersion, FormatVersion)
	}
	if doc.NLat < 2 {
		return nil, fmt.Errorf("climate: %s nlat is %d, need at least 2", path, doc.NLat)
	}
	if doc.NLon < 2 {
		return nil, fmt.Errorf("climate: %s nlon is %d, need at least 2", path, doc.NLon)
	}
	if doc.Months != Months {
		return nil, fmt.Errorf("climate: %s months is %d, want %d", path, doc.Months, Months)
	}
	if doc.NLat > math.MaxInt/doc.NLon {
		return nil, fmt.Errorf("climate: %s grid %dx%d is too large", path, doc.NLat, doc.NLon)
	}
	cells := doc.NLat * doc.NLon
	if cells > math.MaxInt/Months {
		return nil, fmt.Errorf("climate: %s grid %dx%d is too large", path, doc.NLat, doc.NLon)
	}
	if len(doc.Fields) != 4 {
		return nil, fmt.Errorf("climate: %s fields has %d entries, want 4 (tas_monthly, pr_monthly, ua_lowest_monthly, va_lowest_monthly)", path, len(doc.Fields))
	}
	wantNames := []string{"tas_monthly", "pr_monthly", "ua_lowest_monthly", "va_lowest_monthly"}
	wantUnits := []string{unitTas, unitPr, unitUa, unitVa}
	for i, want := range wantNames {
		if doc.Fields[i].Name != want {
			return nil, fmt.Errorf("climate: %s fields[%d] name is %q, want %q", path, i, doc.Fields[i].Name, want)
		}
	}

	if err := validateDescriptor("lat", doc.Lat, arrayTypeFloat64, 1, doc.NLat, unitDegreesNorth); err != nil {
		return nil, err
	}
	if err := validateDescriptor("lon", doc.Lon, arrayTypeFloat64, 1, doc.NLon, unitDegreesEast); err != nil {
		return nil, err
	}
	for i, want := range wantNames {
		if err := validateDescriptor(want, doc.Fields[i], arrayTypeFloat64, Months, cells, wantUnits[i]); err != nil {
			return nil, err
		}
	}

	readArray := func(name string, desc arrayDescriptor) ([]byte, error) {
		full := filepath.Join(dir, filepath.FromSlash(desc.Path))
		data, err := os.ReadFile(full)
		if err != nil {
			return nil, fmt.Errorf("climate: read %s (%s): %w", name, desc.Path, err)
		}
		if int64(len(data)) != desc.Bytes {
			return nil, fmt.Errorf("climate: %s (%s) has %d bytes, descriptor says %d", name, desc.Path, len(data), desc.Bytes)
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != desc.SHA256 {
			return nil, fmt.Errorf("climate: %s (%s) sha256 is %s, descriptor says %s", name, desc.Path, got, desc.SHA256)
		}
		return data, nil
	}

	latData, err := readArray("lat", doc.Lat)
	if err != nil {
		return nil, err
	}
	lonData, err := readArray("lon", doc.Lon)
	if err != nil {
		return nil, err
	}
	tasData, err := readArray("tas_monthly", doc.Fields[0])
	if err != nil {
		return nil, err
	}
	prData, err := readArray("pr_monthly", doc.Fields[1])
	if err != nil {
		return nil, err
	}
	uaData, err := readArray("ua_lowest_monthly", doc.Fields[2])
	if err != nil {
		return nil, err
	}
	vaData, err := readArray("va_lowest_monthly", doc.Fields[3])
	if err != nil {
		return nil, err
	}

	lat := decodeFloat64(latData)
	lon := decodeFloat64(lonData)
	tas := decodeFloat64(tasData)
	pr := decodeFloat64(prData)
	ua := decodeFloat64(uaData)
	va := decodeFloat64(vaData)
	if len(lat) != doc.NLat {
		return nil, fmt.Errorf("climate: lat has %d values, want %d", len(lat), doc.NLat)
	}
	if len(lon) != doc.NLon {
		return nil, fmt.Errorf("climate: lon has %d values, want %d", len(lon), doc.NLon)
	}
	if len(tas) != cells*Months {
		return nil, fmt.Errorf("climate: tas_monthly has %d values, want %d", len(tas), cells*Months)
	}
	if len(pr) != cells*Months {
		return nil, fmt.Errorf("climate: pr_monthly has %d values, want %d", len(pr), cells*Months)
	}
	if len(ua) != cells*Months {
		return nil, fmt.Errorf("climate: ua_lowest_monthly has %d values, want %d", len(ua), cells*Months)
	}
	if len(va) != cells*Months {
		return nil, fmt.Errorf("climate: va_lowest_monthly has %d values, want %d", len(va), cells*Months)
	}
	if err := validateCoordinateOrder("lat", lat); err != nil {
		return nil, err
	}
	if err := validateCoordinateOrder("lon", lon); err != nil {
		return nil, err
	}
	return &Grid{
		Lat:             lat,
		Lon:             lon,
		TasMonthly:      tas,
		PrMonthly:       pr,
		UaLowestMonthly: ua,
		VaLowestMonthly: va,
	}, nil
}

// validateDescriptor checks a descriptor's path, type, shape, byte length, and
// unit when a unit is present.
func validateDescriptor(name string, desc arrayDescriptor, wantType string, wantComponents, wantCount int, wantUnit string) error {
	if err := validateArrayPath(desc.Path); err != nil {
		return fmt.Errorf("climate: %s descriptor path %q: %w", name, desc.Path, err)
	}
	if desc.Type != wantType {
		return fmt.Errorf("climate: %s descriptor type is %q, want %q", name, desc.Type, wantType)
	}
	if desc.Components != wantComponents {
		return fmt.Errorf("climate: %s descriptor components is %d, want %d", name, desc.Components, wantComponents)
	}
	if desc.Count != wantCount {
		return fmt.Errorf("climate: %s descriptor count is %d, want %d", name, desc.Count, wantCount)
	}
	expectedBytes := int64(wantCount) * int64(wantComponents) * 8
	if desc.Bytes != expectedBytes {
		return fmt.Errorf("climate: %s descriptor bytes is %d, want %d", name, desc.Bytes, expectedBytes)
	}
	if desc.Unit != "" && desc.Unit != wantUnit {
		return fmt.Errorf("climate: %s descriptor unit is %q, want %q", name, desc.Unit, wantUnit)
	}
	return nil
}

// validateArrayPath checks that p is a safe relative slash-separated path that
// cannot escape the grid directory.
func validateArrayPath(p string) error {
	if p == "" {
		return fmt.Errorf("path is empty")
	}
	if strings.ContainsRune(p, '\x00') {
		return fmt.Errorf("path contains a NUL byte")
	}
	if strings.Contains(p, "\\") {
		return fmt.Errorf("path is not slash-separated")
	}
	if strings.HasPrefix(p, "/") || filepath.IsAbs(p) {
		return fmt.Errorf("path is absolute")
	}
	if p == fileJSON {
		return fmt.Errorf("path is %s", fileJSON)
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." {
			return fmt.Errorf("path has an empty, '.' or '..' element")
		}
	}
	return nil
}

// validateCoordinateOrder checks that values are finite and strictly monotonic
// in either direction.
func validateCoordinateOrder(name string, values []float64) error {
	if len(values) < 2 {
		return fmt.Errorf("climate: %s has %d values, need at least 2", name, len(values))
	}
	for i, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("climate: %s[%d] is not finite: %v", name, i, v)
		}
	}
	increasing := true
	decreasing := true
	for i := 1; i < len(values); i++ {
		if !(values[i] > values[i-1]) {
			increasing = false
		}
		if !(values[i] < values[i-1]) {
			decreasing = false
		}
	}
	if !increasing && !decreasing {
		return fmt.Errorf("climate: %s is not strictly monotonic", name)
	}
	return nil
}

// Write validates g and writes the climate grid into dir: lat.f64, lon.f64,
// tas_monthly.f64, pr_monthly.f64, and finally climate.json, each atomically.
func Write(dir string, g *Grid) error {
	if dir == "" {
		return fmt.Errorf("climate: directory is empty")
	}
	if err := validateGrid(g); err != nil {
		return err
	}
	nlat := len(g.Lat)
	nlon := len(g.Lon)
	cells := nlat * nlon

	writeArray := func(rel string, data []byte) (string, int64, error) {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		sha, size, err := worlddir.WriteAtomic(full, func(w io.Writer) error {
			_, err := w.Write(data)
			return err
		})
		if err != nil {
			return "", 0, fmt.Errorf("climate: write %s: %w", rel, err)
		}
		return sha, size, nil
	}

	latSHA, latBytes, err := writeArray(fileLat, encodeFloat64(g.Lat))
	if err != nil {
		return err
	}
	lonSHA, lonBytes, err := writeArray(fileLon, encodeFloat64(g.Lon))
	if err != nil {
		return err
	}
	tasSHA, tasBytes, err := writeArray(fileTas, encodeFloat64(g.TasMonthly))
	if err != nil {
		return err
	}
	prSHA, prBytes, err := writeArray(filePr, encodeFloat64(g.PrMonthly))
	if err != nil {
		return err
	}
	uaSHA, uaBytes, err := writeArray(fileUa, encodeFloat64(g.UaLowestMonthly))
	if err != nil {
		return err
	}
	vaSHA, vaBytes, err := writeArray(fileVa, encodeFloat64(g.VaLowestMonthly))
	if err != nil {
		return err
	}

	doc := climateJSON{
		Magic:         Magic,
		FormatVersion: FormatVersion,
		NLat:          nlat,
		NLon:          nlon,
		Months:        Months,
		Lat: arrayDescriptor{
			Path:       fileLat,
			Type:       arrayTypeFloat64,
			Components: 1,
			Count:      nlat,
			SHA256:     latSHA,
			Bytes:      latBytes,
			Unit:       unitDegreesNorth,
		},
		Lon: arrayDescriptor{
			Path:       fileLon,
			Type:       arrayTypeFloat64,
			Components: 1,
			Count:      nlon,
			SHA256:     lonSHA,
			Bytes:      lonBytes,
			Unit:       unitDegreesEast,
		},
		Fields: []arrayDescriptor{
			{
				Name:       "tas_monthly",
				Path:       fileTas,
				Type:       arrayTypeFloat64,
				Components: Months,
				Count:      cells,
				SHA256:     tasSHA,
				Bytes:      tasBytes,
				Unit:       unitTas,
			},
			{
				Name:       "pr_monthly",
				Path:       filePr,
				Type:       arrayTypeFloat64,
				Components: Months,
				Count:      cells,
				SHA256:     prSHA,
				Bytes:      prBytes,
				Unit:       unitPr,
			},
			{
				Name:       "ua_lowest_monthly",
				Path:       fileUa,
				Type:       arrayTypeFloat64,
				Components: Months,
				Count:      cells,
				SHA256:     uaSHA,
				Bytes:      uaBytes,
				Unit:       unitUa,
			},
			{
				Name:       "va_lowest_monthly",
				Path:       fileVa,
				Type:       arrayTypeFloat64,
				Components: Months,
				Count:      cells,
				SHA256:     vaSHA,
				Bytes:      vaBytes,
				Unit:       unitVa,
			},
		},
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("climate: encode %s: %w", fileJSON, err)
	}
	raw = append(raw, '\n')
	if _, _, err := writeArray(fileJSON, raw); err != nil {
		return err
	}
	return nil
}

// validateGrid checks that g is non-nil, has valid coordinate arrays, and has
// monthly fields of the expected length.
func validateGrid(g *Grid) error {
	if g == nil {
		return fmt.Errorf("climate: grid is nil")
	}
	if len(g.Lat) < 2 {
		return fmt.Errorf("climate: grid has %d latitudes, need at least 2", len(g.Lat))
	}
	if len(g.Lon) < 2 {
		return fmt.Errorf("climate: grid has %d longitudes, need at least 2", len(g.Lon))
	}
	if err := validateCoordinateOrder("lat", g.Lat); err != nil {
		return err
	}
	if err := validateCoordinateOrder("lon", g.Lon); err != nil {
		return err
	}
	if len(g.Lat) > math.MaxInt/len(g.Lon) {
		return fmt.Errorf("climate: grid %dx%d is too large", len(g.Lat), len(g.Lon))
	}
	cells := len(g.Lat) * len(g.Lon)
	if cells > math.MaxInt/Months {
		return fmt.Errorf("climate: grid %dx%d is too large", len(g.Lat), len(g.Lon))
	}
	want := cells * Months
	if len(g.TasMonthly) != want {
		return fmt.Errorf("climate: tas_monthly has %d values, want %d", len(g.TasMonthly), want)
	}
	if len(g.PrMonthly) != want {
		return fmt.Errorf("climate: pr_monthly has %d values, want %d", len(g.PrMonthly), want)
	}
	if len(g.UaLowestMonthly) != want {
		return fmt.Errorf("climate: ua_lowest_monthly has %d values, want %d", len(g.UaLowestMonthly), want)
	}
	if len(g.VaLowestMonthly) != want {
		return fmt.Errorf("climate: va_lowest_monthly has %d values, want %d", len(g.VaLowestMonthly), want)
	}
	return nil
}

// GlobalMeanPr returns the cos(lat)-weighted mean of annual precipitation over
// all grid cells, ignoring NaN cells. It returns 0 when no cell is finite.
// The value is computed once and memoized.
func (g *Grid) GlobalMeanPr() float64 {
	if g == nil {
		return 0
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.globalMeanReady {
		mean, ok := g.meanPr(nil)
		if !ok {
			mean = 0
		}
		g.globalMeanPr = mean
		g.globalMeanReady = true
	}
	return g.globalMeanPr
}

// LandMeanPr returns the cos(lat)-weighted mean of annual precipitation over
// grid cells whose centre direction passes land, ignoring NaN cells. When
// land is nil or no land cell is finite it falls back to GlobalMeanPr.
func (g *Grid) LandMeanPr(land func(pos [3]float64) bool) float64 {
	if g == nil {
		return 0
	}
	if land == nil {
		return g.GlobalMeanPr()
	}
	mean, ok := g.meanPr(land)
	if !ok {
		return g.GlobalMeanPr()
	}
	return mean
}

// meanPr computes the cos(lat)-weighted mean of annual precipitation over all
// cells (when land is nil) or over cells whose centre passes land. It reports
// whether any finite weighted cell contributed.
func (g *Grid) meanPr(land func(pos [3]float64) bool) (float64, bool) {
	nlat, nlon := len(g.Lat), len(g.Lon)
	if nlat < 2 || nlon < 2 {
		return 0, false
	}
	if len(g.Lat) > math.MaxInt/len(g.Lon) {
		return 0, false
	}
	cells := nlat * nlon
	if cells > math.MaxInt/Months || len(g.PrMonthly) < cells*Months {
		return 0, false
	}
	var num, den float64
	for j := 0; j < nlat; j++ {
		latRad := g.Lat[j] * math.Pi / 180
		cosLat := math.Cos(latRad)
		if math.IsNaN(cosLat) || math.IsInf(cosLat, 0) {
			continue
		}
		for i := 0; i < nlon; i++ {
			if land != nil {
				lonRad := g.Lon[i] * math.Pi / 180
				pos := [3]float64{
					cosLat * math.Cos(lonRad),
					cosLat * math.Sin(lonRad),
					math.Sin(latRad),
				}
				if !land(pos) {
					continue
				}
			}
			base := (j*nlon + i) * Months
			sum := 0.0
			for m := 0; m < Months; m++ {
				sum += g.PrMonthly[base+m]
			}
			prAnnual := sum / float64(Months)
			if math.IsNaN(prAnnual) || math.IsInf(prAnnual, 0) {
				continue
			}
			num += cosLat * prAnnual
			den += cosLat
		}
	}
	if den == 0 || math.IsNaN(den) {
		return 0, false
	}
	return num / den, true
}

// Sample bilinearly interpolates the grid at the unit-sphere direction pos.
// Latitudes clamp to the first and last stored latitude; longitudes wrap
// between the last and first stored longitude. If any of the four surrounding
// grid values for a month is NaN, that month is NaN.
func (g *Grid) Sample(pos [3]float64) Sample {
	if g == nil {
		return nanSample()
	}
	if err := g.checkSampleable(); err != nil {
		return nanSample()
	}
	return g.sampleAt(pos, g.GlobalMeanPr())
}

// checkSampleable checks that g has coordinate arrays and monthly fields long
// enough for indexing.
func (g *Grid) checkSampleable() error {
	if len(g.Lat) < 2 {
		return fmt.Errorf("climate: grid has %d latitudes, need at least 2", len(g.Lat))
	}
	if len(g.Lon) < 2 {
		return fmt.Errorf("climate: grid has %d longitudes, need at least 2", len(g.Lon))
	}
	if len(g.Lat) > math.MaxInt/len(g.Lon) {
		return fmt.Errorf("climate: grid %dx%d is too large", len(g.Lat), len(g.Lon))
	}
	cells := len(g.Lat) * len(g.Lon)
	if cells > math.MaxInt/Months {
		return fmt.Errorf("climate: grid %dx%d is too large", len(g.Lat), len(g.Lon))
	}
	want := cells * Months
	if len(g.TasMonthly) < want {
		return fmt.Errorf("climate: tas_monthly has %d values, want %d", len(g.TasMonthly), want)
	}
	if len(g.PrMonthly) < want {
		return fmt.Errorf("climate: pr_monthly has %d values, want %d", len(g.PrMonthly), want)
	}
	if len(g.UaLowestMonthly) < want {
		return fmt.Errorf("climate: ua_lowest_monthly has %d values, want %d", len(g.UaLowestMonthly), want)
	}
	if len(g.VaLowestMonthly) < want {
		return fmt.Errorf("climate: va_lowest_monthly has %d values, want %d", len(g.VaLowestMonthly), want)
	}
	return nil
}

// nanSample returns a Sample whose fields are all NaN.
func nanSample() Sample {
	nan := math.NaN()
	var s Sample
	for m := 0; m < Months; m++ {
		s.TasMonthlyK[m] = nan
		s.PrMonthlyRate[m] = nan
		s.UaLowestMonthly[m] = nan
		s.VaLowestMonthly[m] = nan
	}
	s.TemperatureC = nan
	s.PrecipitationMMPerYear = nan
	s.Precipitation = nan
	s.PrAnnual = nan
	return s
}

// sampleAt interpolates at pos using the supplied precomputed global mean
// precipitation.
func (g *Grid) sampleAt(pos [3]float64, globalMeanPr float64) Sample {
	var out Sample
	z := pos[2]
	if z > 1 {
		z = 1
	} else if z < -1 {
		z = -1
	}
	latDeg := math.Asin(z) * 180 / math.Pi
	lonDeg := math.Atan2(pos[1], pos[0]) * 180 / math.Pi

	j0, j1, fy := g.latBracket(latDeg)
	i0, i1, fx := g.lonBracket(lonDeg)
	w00 := (1 - fy) * (1 - fx)
	w01 := (1 - fy) * fx
	w10 := fy * (1 - fx)
	w11 := fy * fx
	nlon := len(g.Lon)
	c00 := (j0*nlon + i0) * Months
	c01 := (j0*nlon + i1) * Months
	c10 := (j1*nlon + i0) * Months
	c11 := (j1*nlon + i1) * Months

	for m := 0; m < Months; m++ {
		out.TasMonthlyK[m] = bilinear(
			g.TasMonthly[c00+m], g.TasMonthly[c01+m],
			g.TasMonthly[c10+m], g.TasMonthly[c11+m],
			w00, w01, w10, w11,
		)
		out.PrMonthlyRate[m] = bilinear(
			g.PrMonthly[c00+m], g.PrMonthly[c01+m],
			g.PrMonthly[c10+m], g.PrMonthly[c11+m],
			w00, w01, w10, w11,
		)
		out.UaLowestMonthly[m] = bilinear(
			g.UaLowestMonthly[c00+m], g.UaLowestMonthly[c01+m],
			g.UaLowestMonthly[c10+m], g.UaLowestMonthly[c11+m],
			w00, w01, w10, w11,
		)
		out.VaLowestMonthly[m] = bilinear(
			g.VaLowestMonthly[c00+m], g.VaLowestMonthly[c01+m],
			g.VaLowestMonthly[c10+m], g.VaLowestMonthly[c11+m],
			w00, w01, w10, w11,
		)
	}
	tasSum := 0.0
	prSum := 0.0
	for m := 0; m < Months; m++ {
		tasSum += out.TasMonthlyK[m]
		prSum += out.PrMonthlyRate[m]
	}
	annualTas := tasSum / float64(Months)
	annualPr := prSum / float64(Months)
	out.PrAnnual = annualPr
	out.TemperatureC = annualTas - 273.15
	out.PrecipitationMMPerYear = annualPr * 86400 * 360
	if globalMeanPr == 0 || math.IsNaN(globalMeanPr) {
		out.Precipitation = 1
	} else {
		out.Precipitation = annualPr / globalMeanPr
	}
	return out
}

// bilinear combines four corner values, propagating NaN from any corner.
func bilinear(v00, v01, v10, v11, w00, w01, w10, w11 float64) float64 {
	if math.IsNaN(v00) || math.IsNaN(v01) || math.IsNaN(v10) || math.IsNaN(v11) {
		return math.NaN()
	}
	return w00*v00 + w01*v01 + w10*v10 + w11*v11
}

// latBracket returns the two stored latitude indices surrounding latDeg and
// the fraction from the first to the second. Latitude clamps to the stored
// range.
func (g *Grid) latBracket(latDeg float64) (j0, j1 int, fy float64) {
	n := len(g.Lat)
	first, last := g.Lat[0], g.Lat[n-1]
	if first > last { // descending
		if latDeg >= first {
			return 0, 1, 0
		}
		if latDeg <= last {
			return n - 2, n - 1, 1
		}
		lo, hi := 0, n-1
		for hi-lo > 1 {
			mid := (lo + hi) / 2
			if g.Lat[mid] >= latDeg {
				lo = mid
			} else {
				hi = mid
			}
		}
		if g.Lat[lo] == latDeg {
			return lo, lo + 1, 0
		}
		return lo, lo + 1, (g.Lat[lo] - latDeg) / (g.Lat[lo] - g.Lat[lo+1])
	}
	// ascending
	if latDeg <= first {
		return 0, 1, 0
	}
	if latDeg >= last {
		return n - 2, n - 1, 1
	}
	lo, hi := 0, n-1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if g.Lat[mid] <= latDeg {
			lo = mid
		} else {
			hi = mid
		}
	}
	if g.Lat[lo] == latDeg {
		return lo, lo + 1, 0
	}
	return lo, lo + 1, (latDeg - g.Lat[lo]) / (g.Lat[lo+1] - g.Lat[lo])
}

// lonBracket returns the two stored longitude indices surrounding lonDeg and
// the fraction from the first to the second. Longitude wraps across the last
// and first stored longitude.
func (g *Grid) lonBracket(lonDeg float64) (i0, i1 int, fx float64) {
	n := len(g.Lon)
	first, last := g.Lon[0], g.Lon[n-1]
	if first < last { // ascending
		base := first
		q := base + math.Mod(lonDeg-base, 360)
		if q < base {
			q += 360
		}
		if q <= first {
			return 0, 1, 0
		}
		if q >= last {
			if q == last {
				return n - 2, n - 1, 1
			}
			span := first + 360 - last
			if span <= 0 {
				return n - 1, 0, 0
			}
			return n - 1, 0, (q - last) / span
		}
		lo, hi := 0, n-1
		for hi-lo > 1 {
			mid := (lo + hi) / 2
			if g.Lon[mid] <= q {
				lo = mid
			} else {
				hi = mid
			}
		}
		if g.Lon[lo] == q {
			return lo, lo + 1, 0
		}
		return lo, lo + 1, (q - g.Lon[lo]) / (g.Lon[lo+1] - g.Lon[lo])
	}
	// descending
	base := first
	q := base - math.Mod(base-lonDeg, 360)
	if q > base {
		q -= 360
	}
	if q >= first {
		return 0, 1, 0
	}
	if q <= last {
		if q == last {
			return n - 2, n - 1, 1
		}
		span := last - (first - 360)
		if span <= 0 {
			return n - 1, 0, 0
		}
		return n - 1, 0, (last - q) / span
	}
	lo, hi := 0, n-1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if g.Lon[mid] >= q {
			lo = mid
		} else {
			hi = mid
		}
	}
	if g.Lon[lo] == q {
		return lo, lo + 1, 0
	}
	return lo, lo + 1, (g.Lon[lo] - q) / (g.Lon[lo] - g.Lon[lo+1])
}

// ApplyToWorld writes the grid-derived climate attributes to w in memory and
// returns the names of the attributes written. It writes temperature_c,
// precipitation, precipitation_mm_per_year, and runoff; when monthly is true
// it also writes tas_monthly and pr_monthly. Existing attributes with the same
// names are replaced, not duplicated.
//
// When heightAttribute is empty, "eroded_elevation" is tried first and
// "elevation" second; the chosen attribute must be a float64 scalar of length
// w.NumSamples(). It does not write the world to disk.
func (g *Grid) ApplyToWorld(w *yaee.World, heightAttribute string, monthly bool) ([]string, error) {
	if w == nil {
		return nil, fmt.Errorf("climate: nil world")
	}
	if err := validateGrid(g); err != nil {
		return nil, err
	}

	name := heightAttribute
	var heightAttr *yaee.Attribute
	if name != "" {
		heightAttr = usableHeightAttribute(w, name)
	} else {
		for _, candidate := range []string{"eroded_elevation", "elevation"} {
			name = candidate
			if a := usableHeightAttribute(w, candidate); a != nil {
				heightAttr = a
				break
			}
		}
	}
	if heightAttr == nil {
		return nil, fmt.Errorf("climate: world has no usable %q attribute", name)
	}
	height := heightAttr.Float64s

	loc, err := yaee.NewLocator(w)
	if err != nil {
		return nil, fmt.Errorf("climate: build locator: %w", err)
	}
	land := func(pos [3]float64) bool {
		t, weights := loc.Locate(pos[0], pos[1], pos[2])
		if t < 0 || t >= len(w.Triangles) {
			return false
		}
		tri := w.Triangles[t]
		h := weights[0]*height[tri[0]] + weights[1]*height[tri[1]] + weights[2]*height[tri[2]]
		return h > 0
	}
	landMeanPr := g.LandMeanPr(land)
	runoffDenom := landMeanPr
	if runoffDenom <= 0 || math.IsNaN(runoffDenom) {
		runoffDenom = 1
	}
	globalMeanPr := g.GlobalMeanPr()

	n := w.NumSamples()
	tempC := make([]float64, n)
	precip := make([]float64, n)
	prMM := make([]float64, n)
	runoff := make([]float64, n)
	var tasMonthly, prMonthly, uaMonthly, vaMonthly []float64
	if monthly {
		tasMonthly = make([]float64, n*Months)
		prMonthly = make([]float64, n*Months)
		uaMonthly = make([]float64, n*Months)
		vaMonthly = make([]float64, n*Months)
	}
	for i := 0; i < n; i++ {
		s := g.sampleAt(w.Positions[i], globalMeanPr)
		tempC[i] = s.TemperatureC
		precip[i] = s.Precipitation
		prMM[i] = s.PrecipitationMMPerYear
		runoff[i] = s.PrAnnual / runoffDenom
		if monthly {
			for m := 0; m < Months; m++ {
				tasMonthly[i*Months+m] = s.TasMonthlyK[m]
				prMonthly[i*Months+m] = s.PrMonthlyRate[m]
				uaMonthly[i*Months+m] = s.UaLowestMonthly[m]
				vaMonthly[i*Months+m] = s.VaLowestMonthly[m]
			}
		}
	}

	names := make([]string, 0, 6)
	setFloat64Attribute(w, "temperature_c", "°C", 1, tempC)
	names = append(names, "temperature_c")
	setFloat64Attribute(w, "precipitation", "", 1, precip)
	names = append(names, "precipitation")
	setFloat64Attribute(w, "precipitation_mm_per_year", "mm/year", 1, prMM)
	names = append(names, "precipitation_mm_per_year")
	setFloat64Attribute(w, "runoff", "", 1, runoff)
	names = append(names, "runoff")
	if monthly {
		setFloat64Attribute(w, "tas_monthly", "K", Months, tasMonthly)
		names = append(names, "tas_monthly")
		setFloat64Attribute(w, "pr_monthly", "kg m-2 s-1", Months, prMonthly)
		names = append(names, "pr_monthly")
		setFloat64Attribute(w, "ua_lowest_monthly", "m s-1", Months, uaMonthly)
		names = append(names, "ua_lowest_monthly")
		setFloat64Attribute(w, "va_lowest_monthly", "m s-1", Months, vaMonthly)
		names = append(names, "va_lowest_monthly")
	}
	return names, nil
}

// usableHeightAttribute returns w's attribute name when it is a float64
// scalar of length w.NumSamples(), otherwise nil.
func usableHeightAttribute(w *yaee.World, name string) *yaee.Attribute {
	a := w.Attribute(name)
	if a == nil || a.Type != yaee.Float64 || a.Components != 1 || len(a.Float64s) != w.NumSamples() {
		return nil
	}
	return a
}

// setFloat64Attribute replaces name in w, or appends it, using the same
// remove-then-append pattern as the weather module.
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

// encodeFloat64 encodes values as little-endian IEEE 754 float64.
func encodeFloat64(values []float64) []byte {
	out := make([]byte, len(values)*8)
	for i, v := range values {
		binary.LittleEndian.PutUint64(out[i*8:], math.Float64bits(v))
	}
	return out
}

// decodeFloat64 decodes little-endian IEEE 754 float64 values.
func decodeFloat64(data []byte) []float64 {
	out := make([]float64, len(data)/8)
	for i := range out {
		out[i] = math.Float64frombits(binary.LittleEndian.Uint64(data[i*8:]))
	}
	return out
}
