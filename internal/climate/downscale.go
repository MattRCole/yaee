// SPDX-License-Identifier: AGPL-3.0-or-later

package climate

import (
	"container/heap"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"

	"github.com/mattrcole/yaee/internal/worlddir"
)

// Downscaled climate artifact constants from docs/world-directory.md section 9.
const (
	// DownscaledMagic is the value of a downscaled climate.json magic member.
	DownscaledMagic = "CLIMDOWN"
	// DownscaledFormatVersion is the downscaled climate format version written
	// and accepted by this package.
	DownscaledFormatVersion = 1
)

const (
	dsFileTas    = "tas_monthly.f64"
	dsFilePr     = "pr_monthly.f64"
	dsFileRunoff = "runoff.f64"

	dsUnitTas    = "K"
	dsUnitPr     = "kg m-2 s-1"
	dsUnitRunoff = "1"

	dsFieldTas    = "tas_monthly"
	dsFieldPr     = "pr_monthly"
	dsFieldRunoff = "runoff"
)

// Default downscaling parameters.
const (
	// DefaultLapseRateKPerKm is the temperature fall with height, in K/km.
	DefaultLapseRateKPerKm = 6.5
	// DefaultBlendKm is the width of the smooth land-to-ocean blend band,
	// measured from the shoreline inland, in km.
	DefaultBlendKm = 50.0
	// DefaultOrographicGain multiplies the terrain slope along the wind to
	// give the logarithm of the precipitation factor.
	DefaultOrographicGain = 5.0
)

// Downscaled is climate evaluated on the nodes of an erosion domain: monthly
// near-surface temperature and precipitation, and annual runoff. Arrays are
// indexed by domain node, with months laid out as [node*12 + month], January
// to December.
type Downscaled struct {
	// NodeCount is the number of erosion-domain nodes.
	NodeCount int
	// DomainPositionsSHA256 is the lowercase hex SHA-256 of the domain's
	// positions encoded as little-endian float64 triples in node order.
	DomainPositionsSHA256 string
	// DomainSpacingKm is the domain's nominal node spacing in km.
	DomainSpacingKm float64
	// DomainRadiusKm is the domain sphere radius in km.
	DomainRadiusKm float64
	// HeightAttribute is the domain field name used as the fine surface
	// height ("elevation" or "initial_elevation").
	HeightAttribute string
	// LapseRateKPerKm is the temperature lapse rate applied, in K/km.
	LapseRateKPerKm float64
	// BlendKm is the width of the smooth land-to-ocean blend band in km.
	BlendKm float64
	// OrographicGain is the slope-along-wind multiplier used for precipitation.
	OrographicGain float64
	// GlobalMeanPr is the area-weighted global annual mean precipitation of the
	// source climate grid, in kg m-2 s-1.
	GlobalMeanPr float64
	// LandMeanPr is the area-weighted annual mean precipitation over land nodes
	// (height > 0), in kg m-2 s-1.
	LandMeanPr float64
	// TasMonthly holds monthly near-surface air temperature in K, length
	// NodeCount*12.
	TasMonthly []float64
	// PrMonthly holds monthly precipitation rate in kg m-2 s-1, length
	// NodeCount*12.
	PrMonthly []float64
	// Runoff holds annual precipitation divided by LandMeanPr, one value per
	// node, so its area-weighted land mean is 1.
	Runoff []float64
}

// DownscaleSurface is the high-resolution surface a climate grid is
// downscaled onto: a triangulated sphere with a height per node.
type DownscaleSurface struct {
	// Positions is the unit-vector position of each node.
	Positions [][3]float64
	// Triangles indexes Positions: each entry gives three node indices.
	Triangles [][3]int32
	// Elevation is the surface height at each node, in km.
	Elevation []float64
	// RadiusKm is the sphere radius in km.
	RadiusKm float64
	// SpacingKm is the nominal node spacing in km.
	SpacingKm float64
	// HeightAttribute names the domain field the elevation came from
	// ("elevation" or "initial_elevation"). Empty means "elevation".
	HeightAttribute string
}

// DownscaleOptions configures Downscale.
type DownscaleOptions struct {
	// LapseRateKPerKm is the temperature fall with height, in K/km.
	LapseRateKPerKm float64
	// BlendKm is the width of the smooth land-to-ocean blend band, measured
	// from the shoreline inland, in km. 0 gives a sharp land mask.
	BlendKm float64
	// OrographicGain multiplies the terrain slope along the wind to give the
	// natural logarithm of the precipitation factor.
	OrographicGain float64
}

// DefaultDownscaleOptions returns the Earth-like downscaling parameters.
func DefaultDownscaleOptions() DownscaleOptions {
	return DownscaleOptions{
		LapseRateKPerKm: DefaultLapseRateKPerKm,
		BlendKm:         DefaultBlendKm,
		OrographicGain:  DefaultOrographicGain,
	}
}

// dsFieldDescriptor is one field descriptor in a downscaled climate.json.
type dsFieldDescriptor struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Type       string `json:"type"`
	Components int    `json:"components"`
	Count      int    `json:"count"`
	SHA256     string `json:"sha256"`
	Bytes      int64  `json:"bytes"`
	Unit       string `json:"unit"`
}

// dsDomainJSON is the domain block of a downscaled climate.json.
type dsDomainJSON struct {
	PositionsSHA256 string  `json:"positions_sha256"`
	SpacingKm       float64 `json:"spacing_km"`
	RadiusKm        float64 `json:"radius_km"`
	HeightAttribute string  `json:"height_attribute"`
}

// dsParamsJSON is the params block of a downscaled climate.json.
type dsParamsJSON struct {
	LapseRateKPerKm float64 `json:"lapse_rate_k_per_km"`
	BlendKm         float64 `json:"blend_km"`
	OrographicGain  float64 `json:"orographic_gain"`
	GlobalMeanPr    float64 `json:"global_mean_pr"`
	LandMeanPr      float64 `json:"land_mean_pr"`
}

// downscaledJSON is the top-level downscaled climate.json document. Member
// order follows docs/world-directory.md section 9.
type downscaledJSON struct {
	Magic         string              `json:"magic"`
	FormatVersion int                 `json:"format_version"`
	NodeCount     int                 `json:"node_count"`
	Months        int                 `json:"months"`
	Domain        dsDomainJSON        `json:"domain"`
	Params        dsParamsJSON        `json:"params"`
	Fields        []dsFieldDescriptor `json:"fields"`
}

// HashPositions returns the lowercase hex SHA-256 of positions encoded as
// little-endian float64 triples in node order. It is the hash the
// erosion-domain artifact records for positions.f64.
func HashPositions(positions [][3]float64) string {
	h := sha256.New()
	var buf [8]byte
	for _, p := range positions {
		for _, v := range p {
			binary.LittleEndian.PutUint64(buf[:], math.Float64bits(v))
			h.Write(buf[:])
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// enumerateFieldDescriptors returns the canonical field descriptors for a
// downscaled climate of n nodes.
func dsFieldDescriptors(n int) []dsFieldDescriptor {
	return []dsFieldDescriptor{
		{
			Name:       dsFieldTas,
			Path:       dsFileTas,
			Type:       arrayTypeFloat64,
			Components: Months,
			Count:      n,
			Unit:       dsUnitTas,
		},
		{
			Name:       dsFieldPr,
			Path:       dsFilePr,
			Type:       arrayTypeFloat64,
			Components: Months,
			Count:      n,
			Unit:       dsUnitPr,
		},
		{
			Name:       dsFieldRunoff,
			Path:       dsFileRunoff,
			Type:       arrayTypeFloat64,
			Components: 1,
			Count:      n,
			Unit:       dsUnitRunoff,
		},
	}
}

// Validate checks that d is internally consistent.
func (d *Downscaled) Validate() error {
	if d == nil {
		return fmt.Errorf("climate: downscaled climate is nil")
	}
	if d.NodeCount < 3 {
		return fmt.Errorf("climate: downscaled node_count is %d, need at least 3", d.NodeCount)
	}
	if err := validateHash(d.DomainPositionsSHA256); err != nil {
		return fmt.Errorf("climate: downscaled %s: %w", "domain.positions_sha256", err)
	}
	if math.IsNaN(d.DomainSpacingKm) || math.IsInf(d.DomainSpacingKm, 0) || d.DomainSpacingKm <= 0 {
		return fmt.Errorf("climate: downscaled spacing_km is not finite and positive: %v", d.DomainSpacingKm)
	}
	if math.IsNaN(d.DomainRadiusKm) || math.IsInf(d.DomainRadiusKm, 0) || d.DomainRadiusKm <= 0 {
		return fmt.Errorf("climate: downscaled radius_km is not finite and positive: %v", d.DomainRadiusKm)
	}
	if d.HeightAttribute == "" {
		return fmt.Errorf("climate: downscaled domain.height_attribute is empty")
	}
	if math.IsNaN(d.LapseRateKPerKm) || math.IsInf(d.LapseRateKPerKm, 0) {
		return fmt.Errorf("climate: downscaled lapse_rate_k_per_km is not finite: %v", d.LapseRateKPerKm)
	}
	if math.IsNaN(d.BlendKm) || math.IsInf(d.BlendKm, 0) || d.BlendKm < 0 {
		return fmt.Errorf("climate: downscaled blend_km is not finite and non-negative: %v", d.BlendKm)
	}
	if math.IsNaN(d.OrographicGain) || math.IsInf(d.OrographicGain, 0) {
		return fmt.Errorf("climate: downscaled orographic_gain is not finite: %v", d.OrographicGain)
	}
	if math.IsNaN(d.GlobalMeanPr) || math.IsInf(d.GlobalMeanPr, 0) || d.GlobalMeanPr < 0 {
		return fmt.Errorf("climate: downscaled global_mean_pr is not finite and non-negative: %v", d.GlobalMeanPr)
	}
	if math.IsNaN(d.LandMeanPr) || math.IsInf(d.LandMeanPr, 0) || d.LandMeanPr <= 0 {
		return fmt.Errorf("climate: downscaled land_mean_pr is not finite and positive: %v", d.LandMeanPr)
	}
	wantMonthly := d.NodeCount * Months
	if len(d.TasMonthly) != wantMonthly {
		return fmt.Errorf("climate: downscaled tas_monthly has %d values, want %d", len(d.TasMonthly), wantMonthly)
	}
	if len(d.PrMonthly) != wantMonthly {
		return fmt.Errorf("climate: downscaled pr_monthly has %d values, want %d", len(d.PrMonthly), wantMonthly)
	}
	if len(d.Runoff) != d.NodeCount {
		return fmt.Errorf("climate: downscaled runoff has %d values, want %d", len(d.Runoff), d.NodeCount)
	}
	return nil
}

// validateHash checks for 64 lowercase hexadecimal characters.
func validateHash(s string) error {
	if len(s) != sha256.Size*2 {
		return fmt.Errorf("%q is not %d characters", s, sha256.Size*2)
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return fmt.Errorf("%q is not lowercase hex", s)
		}
	}
	return nil
}

// WriteDownscaled validates d and writes it into dir: tas_monthly.f64,
// pr_monthly.f64, runoff.f64, and finally climate.json, each atomically.
func WriteDownscaled(dir string, d *Downscaled) error {
	if dir == "" {
		return fmt.Errorf("climate: directory is empty")
	}
	if err := d.Validate(); err != nil {
		return err
	}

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

	fields := dsFieldDescriptors(d.NodeCount)
	arrays := []struct {
		path   string
		values []float64
	}{
		{dsFileTas, d.TasMonthly},
		{dsFilePr, d.PrMonthly},
		{dsFileRunoff, d.Runoff},
	}
	for i, a := range arrays {
		sha, size, err := writeArray(a.path, encodeFloat64(a.values))
		if err != nil {
			return err
		}
		fields[i].SHA256 = sha
		fields[i].Bytes = size
	}

	doc := downscaledJSON{
		Magic:         DownscaledMagic,
		FormatVersion: DownscaledFormatVersion,
		NodeCount:     d.NodeCount,
		Months:        Months,
		Domain: dsDomainJSON{
			PositionsSHA256: d.DomainPositionsSHA256,
			SpacingKm:       d.DomainSpacingKm,
			RadiusKm:        d.DomainRadiusKm,
			HeightAttribute: d.HeightAttribute,
		},
		Params: dsParamsJSON{
			LapseRateKPerKm: d.LapseRateKPerKm,
			BlendKm:         d.BlendKm,
			OrographicGain:  d.OrographicGain,
			GlobalMeanPr:    d.GlobalMeanPr,
			LandMeanPr:      d.LandMeanPr,
		},
		Fields: fields,
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("climate: encode downscaled climate.json: %w", err)
	}
	raw = append(raw, '\n')
	if _, _, err := writeArray(fileJSON, raw); err != nil {
		return err
	}
	return nil
}

// ReadDownscaled reads and validates the downscaled climate artifact in dir.
func ReadDownscaled(dir string) (*Downscaled, error) {
	if dir == "" {
		return nil, fmt.Errorf("climate: downscaled directory is empty")
	}
	path := filepath.Join(dir, fileJSON)
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("climate: read %s: %w", path, err)
	}
	var doc downscaledJSON
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("climate: parse %s: %w", path, err)
	}
	if doc.Magic != DownscaledMagic {
		return nil, fmt.Errorf("climate: %s magic is %q, want %q", path, doc.Magic, DownscaledMagic)
	}
	if doc.FormatVersion != DownscaledFormatVersion {
		return nil, fmt.Errorf("climate: %s format_version is %d, want %d", path, doc.FormatVersion, DownscaledFormatVersion)
	}
	if doc.NodeCount < 3 {
		return nil, fmt.Errorf("climate: %s node_count is %d, need at least 3", path, doc.NodeCount)
	}
	if doc.Months != Months {
		return nil, fmt.Errorf("climate: %s months is %d, want %d", path, doc.Months, Months)
	}
	if len(doc.Fields) != 3 {
		return nil, fmt.Errorf("climate: %s fields has %d entries, want 3", path, len(doc.Fields))
	}
	want := dsFieldDescriptors(doc.NodeCount)
	for i, w := range want {
		f := doc.Fields[i]
		if f.Name != w.Name {
			return nil, fmt.Errorf("climate: %s fields[%d] name is %q, want %q", path, i, f.Name, w.Name)
		}
		if f.Path != w.Path {
			return nil, fmt.Errorf("climate: %s %s path is %q, want %q", path, f.Name, f.Path, w.Path)
		}
		if f.Type != arrayTypeFloat64 {
			return nil, fmt.Errorf("climate: %s %s type is %q, want %q", path, f.Name, f.Type, arrayTypeFloat64)
		}
		if f.Components != w.Components {
			return nil, fmt.Errorf("climate: %s %s components is %d, want %d", path, f.Name, f.Components, w.Components)
		}
		if f.Count != w.Count {
			return nil, fmt.Errorf("climate: %s %s count is %d, want %d", path, f.Name, f.Count, w.Count)
		}
		if f.Unit != w.Unit {
			return nil, fmt.Errorf("climate: %s %s unit is %q, want %q", path, f.Name, f.Unit, w.Unit)
		}
		expectedBytes := int64(w.Count) * int64(w.Components) * 8
		if f.Bytes != expectedBytes {
			return nil, fmt.Errorf("climate: %s %s bytes is %d, want %d", path, f.Name, f.Bytes, expectedBytes)
		}
		if err := validateHash(f.SHA256); err != nil {
			return nil, fmt.Errorf("climate: %s %s sha256: %w", path, f.Name, err)
		}
	}

	readArray := func(f dsFieldDescriptor) ([]float64, error) {
		full := filepath.Join(dir, filepath.FromSlash(f.Path))
		data, err := os.ReadFile(full)
		if err != nil {
			return nil, fmt.Errorf("climate: read %s (%s): %w", f.Name, f.Path, err)
		}
		if int64(len(data)) != f.Bytes {
			return nil, fmt.Errorf("climate: %s (%s) has %d bytes, descriptor says %d", f.Name, f.Path, len(data), f.Bytes)
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != f.SHA256 {
			return nil, fmt.Errorf("climate: %s (%s) sha256 is %s, descriptor says %s", f.Name, f.Path, got, f.SHA256)
		}
		return decodeFloat64(data), nil
	}
	tas, err := readArray(doc.Fields[0])
	if err != nil {
		return nil, err
	}
	pr, err := readArray(doc.Fields[1])
	if err != nil {
		return nil, err
	}
	runoff, err := readArray(doc.Fields[2])
	if err != nil {
		return nil, err
	}
	d := &Downscaled{
		NodeCount:             doc.NodeCount,
		DomainPositionsSHA256: doc.Domain.PositionsSHA256,
		DomainSpacingKm:       doc.Domain.SpacingKm,
		DomainRadiusKm:        doc.Domain.RadiusKm,
		HeightAttribute:       doc.Domain.HeightAttribute,
		LapseRateKPerKm:       doc.Params.LapseRateKPerKm,
		BlendKm:               doc.Params.BlendKm,
		OrographicGain:        doc.Params.OrographicGain,
		GlobalMeanPr:          doc.Params.GlobalMeanPr,
		LandMeanPr:            doc.Params.LandMeanPr,
		TasMonthly:            tas,
		PrMonthly:             pr,
		Runoff:                runoff,
	}
	if err := d.Validate(); err != nil {
		return nil, fmt.Errorf("climate: %s: %w", path, err)
	}
	return d, nil
}

// Downscale evaluates climate from g on the surface s. On land it applies a
// lapse-rate temperature correction relative to each GCM cell's area-weighted
// elevation and an orographic precipitation adjustment from the terrain slope
// along the lowest-level wind. The correction is blended smoothly to zero at
// the shoreline over opts.BlendKm. Per GCM cell and month, the blend-weighted
// mean of the precipitation anomaly over the cell's active land nodes is
// zero, so precipitation is redistributed within a cell without changing its
// land mean. Temperature is not renormalized per cell: in a mixed land/ocean
// cell the land is colder or warmer than the cell value by the elevation
// difference, which is the physically resolved signal.
//
// Ocean nodes (elevation <= 0) keep the bilinear GCM value. The returned
// Runoff is annual precipitation divided by the area-weighted land mean, so
// its land mean is 1.
func Downscale(g *Grid, s DownscaleSurface, opts DownscaleOptions) (*Downscaled, error) {
	if g == nil {
		return nil, fmt.Errorf("climate: nil grid")
	}
	if err := validateGrid(g); err != nil {
		return nil, err
	}
	n := len(s.Positions)
	if n < 3 {
		return nil, fmt.Errorf("climate: surface has %d positions, need at least 3", n)
	}
	if len(s.Elevation) != n {
		return nil, fmt.Errorf("climate: surface has %d elevations, want %d", len(s.Elevation), n)
	}
	if len(s.Triangles) == 0 {
		return nil, fmt.Errorf("climate: surface has no triangles")
	}
	if math.IsNaN(s.RadiusKm) || math.IsInf(s.RadiusKm, 0) || s.RadiusKm <= 0 {
		return nil, fmt.Errorf("climate: surface radius_km is not finite and positive: %v", s.RadiusKm)
	}
	if math.IsNaN(s.SpacingKm) || math.IsInf(s.SpacingKm, 0) || s.SpacingKm <= 0 {
		return nil, fmt.Errorf("climate: surface spacing_km is not finite and positive: %v", s.SpacingKm)
	}
	if math.IsNaN(opts.LapseRateKPerKm) || math.IsInf(opts.LapseRateKPerKm, 0) {
		return nil, fmt.Errorf("climate: lapse rate is not finite: %v", opts.LapseRateKPerKm)
	}
	if math.IsNaN(opts.BlendKm) || math.IsInf(opts.BlendKm, 0) || opts.BlendKm < 0 {
		return nil, fmt.Errorf("climate: blend_km is not finite and non-negative: %v", opts.BlendKm)
	}
	if math.IsNaN(opts.OrographicGain) || math.IsInf(opts.OrographicGain, 0) {
		return nil, fmt.Errorf("climate: orographic_gain is not finite: %v", opts.OrographicGain)
	}
	for i, p := range s.Positions {
		if math.IsNaN(p[0]) || math.IsNaN(p[1]) || math.IsNaN(p[2]) ||
			math.IsInf(p[0], 0) || math.IsInf(p[1], 0) || math.IsInf(p[2], 0) {
			return nil, fmt.Errorf("climate: position %d is not finite: %v", i, p)
		}
	}
	for i, z := range s.Elevation {
		if math.IsNaN(z) || math.IsInf(z, 0) {
			return nil, fmt.Errorf("climate: elevation %d is not finite: %v", i, z)
		}
	}
	for ti, t := range s.Triangles {
		for k := 0; k < 3; k++ {
			if t[k] < 0 || int(t[k]) >= n {
				return nil, fmt.Errorf("climate: triangle %d has corner %d out of range [0, %d)", ti, t[k], n)
			}
		}
	}

	nlat, nlon := len(g.Lat), len(g.Lon)
	cells := nlat * nlon
	globalMeanPr := g.GlobalMeanPr()

	// One pass over the triangles gives each node's area share and its terrain
	// gradient in km per km toward east and north.
	areas, gradE, gradN, err := meshGeometry(s)
	if err != nil {
		return nil, err
	}

	// Assign every node to the nearest GCM cell and compute the area-weighted
	// elevation of each GCM cell from the fine surface.
	cellOf := make([]int32, n)
	coarseElevSum := make([]float64, cells)
	coarseElevArea := make([]float64, cells)
	for i := 0; i < n; i++ {
		c := cellIndex(g, s.Positions[i])
		cellOf[i] = int32(c)
		z := s.Elevation[i]
		if z > 0 {
			coarseElevSum[c] += areas[i] * z
		}
		coarseElevArea[c] += areas[i]
	}
	coarseElev := make([]float64, cells)
	for c := 0; c < cells; c++ {
		if coarseElevArea[c] > 0 {
			coarseElev[c] = coarseElevSum[c] / coarseElevArea[c]
		}
	}

	weights := coastWeights(s, opts.BlendKm)

	// Pass 1: accumulate per-cell precipitation sums and collect coastal
	// nodes (0 < w < 1) whose precipitation needs the nonlinear conservation
	// solve.
	shiftLogPr := make([]float64, cells*Months)
	targetPr := make([]float64, cells*Months)
	interiorA := make([]float64, cells*Months)
	coastalCells := make([][]int32, cells)
	// Coastal nodes are stored compactly; coastalRaw and coastalLog use
	// [coastalIndex*Months + month].
	coastalIndex := make([]int32, n)
	for i := range coastalIndex {
		coastalIndex[i] = -1
	}
	var coastalRaw, coastalLog []float64

	for i := 0; i < n; i++ {
		w := weights[i]
		if w <= 0 {
			continue
		}
		pos := s.Positions[i]
		smp := g.sampleAt(pos, globalMeanPr)
		c := int(cellOf[i])
		ci := int32(-1)
		if w < 1 {
			ci = int32(len(coastalRaw) / Months)
			coastalIndex[i] = ci
			coastalRaw = append(coastalRaw, make([]float64, Months)...)
			coastalLog = append(coastalLog, make([]float64, Months)...)
			coastalCells[c] = append(coastalCells[c], int32(i))
		}
		for m := 0; m < Months; m++ {
			cellM := c*Months + m
			pr := smp.PrMonthlyRate[m]
			if math.IsNaN(pr) || math.IsInf(pr, 0) {
				continue
			}
			if pr < 0 {
				pr = 0
			}
			logF := orographicLogFactor(smp.UaLowestMonthly[m], smp.VaLowestMonthly[m], gradE[i], gradN[i], opts.OrographicGain)
			targetPr[cellM] += w * pr
			if ci >= 0 {
				coastalRaw[int(ci)*Months+m] = pr
				coastalLog[int(ci)*Months+m] = logF
			} else {
				interiorA[cellM] += pr * math.Exp(logF)
			}
		}
	}
	for c := 0; c < cells; c++ {
		if len(coastalCells[c]) == 0 {
			for m := 0; m < Months; m++ {
				cellM := c*Months + m
				if interiorA[cellM] > 0 && targetPr[cellM] > 0 {
					shiftLogPr[cellM] = math.Log(targetPr[cellM] / interiorA[cellM])
				}
			}
			continue
		}
		for m := 0; m < Months; m++ {
			cellM := c*Months + m
			shiftLogPr[cellM] = solveCoastalLogShift(
				coastalCells[c], m, weights, coastalIndex, coastalRaw, coastalLog,
				interiorA[cellM], targetPr[cellM],
			)
		}
	}

	// Pass 2: write the final fields and accumulate the land mean.
	tasOut := make([]float64, n*Months)
	prOut := make([]float64, n*Months)
	runoff := make([]float64, n)
	landNum := 0.0
	landDen := 0.0
	for i := 0; i < n; i++ {
		w := weights[i]
		pos := s.Positions[i]
		smp := g.sampleAt(pos, globalMeanPr)
		c := int(cellOf[i])
		delta := opts.LapseRateKPerKm * (coarseElev[c] - s.Elevation[i])
		annualPr := 0.0
		for m := 0; m < Months; m++ {
			idx := i*Months + m
			cellM := c*Months + m
			rawTas := smp.TasMonthlyK[m]
			rawPr := smp.PrMonthlyRate[m]
			if w > 0 && !math.IsNaN(rawTas) {
				tasOut[idx] = rawTas + w*delta
			} else {
				tasOut[idx] = rawTas
			}
			if w > 0 && !math.IsNaN(rawPr) && rawPr > 0 {
				logF := orographicLogFactor(smp.UaLowestMonthly[m], smp.VaLowestMonthly[m], gradE[i], gradN[i], opts.OrographicGain)
				v := rawPr * math.Exp(w*(logF+shiftLogPr[cellM]))
				if v < 0 {
					v = 0
				}
				prOut[idx] = v
			} else if rawPr < 0 && !math.IsNaN(rawPr) {
				prOut[idx] = 0
			} else {
				prOut[idx] = rawPr
			}
			annualPr += prOut[idx]
		}
		annualPr /= float64(Months)
		if s.Elevation[i] > 0 && !math.IsNaN(annualPr) {
			landNum += areas[i] * annualPr
			landDen += areas[i]
		}
	}
	landMean := 0.0
	if landDen > 0 {
		landMean = landNum / landDen
	}
	if math.IsNaN(landMean) || math.IsInf(landMean, 0) || landMean <= 0 {
		landMean = globalMeanPr
	}
	if math.IsNaN(landMean) || math.IsInf(landMean, 0) || landMean <= 0 {
		landMean = 1
	}
	for i := 0; i < n; i++ {
		annualPr := 0.0
		for m := 0; m < Months; m++ {
			annualPr += prOut[i*Months+m]
		}
		annualPr /= float64(Months)
		if math.IsNaN(annualPr) {
			runoff[i] = annualPr
		} else {
			runoff[i] = annualPr / landMean
		}
	}

	heightAttribute := s.HeightAttribute
	if heightAttribute == "" {
		heightAttribute = "elevation"
	}
	return &Downscaled{
		NodeCount:             n,
		DomainPositionsSHA256: HashPositions(s.Positions),
		DomainSpacingKm:       s.SpacingKm,
		DomainRadiusKm:        s.RadiusKm,
		HeightAttribute:       heightAttribute,
		LapseRateKPerKm:       opts.LapseRateKPerKm,
		BlendKm:               opts.BlendKm,
		OrographicGain:        opts.OrographicGain,
		GlobalMeanPr:          globalMeanPr,
		LandMeanPr:            landMean,
		TasMonthly:            tasOut,
		PrMonthly:             prOut,
		Runoff:                runoff,
	}, nil
}

// orographicLogFactor returns the natural logarithm of the precipitation
// factor from the wind direction and the terrain gradient. It is zero in calm
// wind (speed below 1e-9 m s-1) and clamped to [-2, 2] so a cliff cannot make
// the factor more than e^2 or less than e^-2 for a unit blend weight.
func orographicLogFactor(ua, va, gradE, gradN, gain float64) float64 {
	if math.IsNaN(ua) || math.IsNaN(va) || math.IsNaN(gradE) || math.IsNaN(gradN) {
		return 0
	}
	speed := math.Hypot(ua, va)
	if speed < 1e-9 {
		return 0
	}
	slope := (ua*gradE + va*gradN) / speed
	f := gain * slope
	if f > 2 {
		f = 2
	} else if f < -2 {
		f = -2
	}
	return f
}

// solveCoastalLogShift solves for the log shift c such that the blend-weighted
// mean of precipitation over the cell's land nodes matches its source mean:
//
//	interiorA*exp(c) + Σ_coastal w*rawPr*exp(w*(logF+c)) = targetPr
//
// where interiorA already includes the w=1 nodes' rawPr*exp(logF).
func solveCoastalLogShift(nodes []int32, month int, weights []float64, coastalIndex []int32, rawPr, logF []float64, interiorA, target float64) float64 {
	if target <= 0 {
		return 0
	}
	eval := func(c float64) float64 {
		sum := interiorA * math.Exp(c)
		for _, ni := range nodes {
			i := int(ni)
			ci := int(coastalIndex[i])
			if ci < 0 {
				continue
			}
			w := weights[i]
			r := rawPr[ci*Months+month]
			if r <= 0 || math.IsNaN(r) || math.IsInf(r, 0) {
				continue
			}
			sum += w * r * math.Exp(w*(logF[ci*Months+month]+c))
		}
		return sum - target
	}
	f0 := eval(0)
	if math.Abs(f0) <= 1e-12*math.Max(1, target) {
		return 0
	}
	lo, hi := 0.0, 0.0
	if f0 > 0 {
		lo = -1
		for lo > -64 && eval(lo) > 0 {
			lo *= 2
		}
	} else {
		hi = 1
		for hi < 64 && eval(hi) < 0 {
			hi *= 2
		}
	}
	for iter := 0; iter < 80; iter++ {
		mid := 0.5 * (lo + hi)
		if eval(mid) > 0 {
			hi = mid
		} else {
			lo = mid
		}
	}
	return 0.5 * (lo + hi)
}

// cellIndex returns the index of the GCM cell nearest pos.
func cellIndex(g *Grid, pos [3]float64) int {
	z := pos[2]
	if z > 1 {
		z = 1
	} else if z < -1 {
		z = -1
	}
	latDeg := math.Asin(z) * 180 / math.Pi
	lonDeg := math.Atan2(pos[1], pos[0]) * 180 / math.Pi
	j0, j1, fy := g.latBracket(latDeg)
	j := j0
	if fy >= 0.5 {
		j = j1
	}
	i0, i1, fx := g.lonBracket(lonDeg)
	i := i0
	if fx >= 0.5 {
		i = i1
	}
	return j*len(g.Lon) + i
}

// meshGeometry returns each node's spherical area share (one third of every
// incident triangle's area, in steradians) and its terrain gradient in km per
// km toward east and north.
func meshGeometry(s DownscaleSurface) (areas, gradE, gradN []float64, err error) {
	n := len(s.Positions)
	areas = make([]float64, n)
	accE := make([]float64, n)
	accN := make([]float64, n)
	accW := make([]float64, n)
	for _, t := range s.Triangles {
		p0, p1, p2 := s.Positions[t[0]], s.Positions[t[1]], s.Positions[t[2]]
		cx, cy, cz := p0[0]+p1[0]+p2[0], p0[1]+p1[1]+p2[1], p0[2]+p1[2]+p2[2]
		cl := math.Sqrt(cx*cx + cy*cy + cz*cz)
		if cl < 1e-12 {
			continue
		}
		c := [3]float64{cx / cl, cy / cl, cz / cl}
		east := [3]float64{-c[1], c[0], 0}
		el := math.Hypot(east[0], east[1])
		if el < 1e-12 {
			east = [3]float64{1, 0, 0}
		} else {
			east[0] /= el
			east[1] /= el
		}
		north := [3]float64{
			c[1]*east[2] - c[2]*east[1],
			c[2]*east[0] - c[0]*east[2],
			c[0]*east[1] - c[1]*east[0],
		}
		area := sphericalTriangleArea(p0, p1, p2)
		if area <= 0 {
			continue
		}
		areas[t[0]] += area / 3
		areas[t[1]] += area / 3
		areas[t[2]] += area / 3

		// Local tangent-plane coordinates in km at the centroid.
		x0 := s.RadiusKm * dot(p0, east)
		y0 := s.RadiusKm * dot(p0, north)
		x1 := s.RadiusKm * dot(p1, east)
		y1 := s.RadiusKm * dot(p1, north)
		x2 := s.RadiusKm * dot(p2, east)
		y2 := s.RadiusKm * dot(p2, north)
		z0, z1, z2 := s.Elevation[t[0]], s.Elevation[t[1]], s.Elevation[t[2]]
		dx1, dy1, dz1 := x1-x0, y1-y0, z1-z0
		dx2, dy2, dz2 := x2-x0, y2-y0, z2-z0
		det := dx1*dy2 - dx2*dy1
		if math.Abs(det) < 1e-18 {
			continue
		}
		gx := (dz1*dy2 - dz2*dy1) / det
		gy := (dx1*dz2 - dx2*dz1) / det
		planeArea := 0.5 * math.Abs(det)
		for _, v := range t {
			accE[v] += gx * planeArea
			accN[v] += gy * planeArea
			accW[v] += planeArea
		}
	}
	gradE = make([]float64, n)
	gradN = make([]float64, n)
	for i := 0; i < n; i++ {
		if accW[i] > 0 {
			gradE[i] = accE[i] / accW[i]
			gradN[i] = accN[i] / accW[i]
		}
	}
	return areas, gradE, gradN, nil
}

func sphericalTriangleArea(a, b, c [3]float64) float64 {
	num := math.Abs(dot(a, cross(b, c)))
	den := 1 + dot(a, b) + dot(b, c) + dot(c, a)
	return 2 * math.Atan2(num, den)
}

func dot(a, b [3]float64) float64 {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
}

func cross(a, b [3]float64) [3]float64 {
	return [3]float64{
		a[1]*b[2] - a[2]*b[1],
		a[2]*b[0] - a[0]*b[2],
		a[0]*b[1] - a[1]*b[0],
	}
}

// coastWeights returns a blend weight in [0, 1] per node: 0 for ocean nodes
// (elevation <= 0) and for the shoreline, rising smoothly to 1 at BlendKm
// inland. A BlendKm of 0 gives weight 1 to every land node.
func coastWeights(s DownscaleSurface, blendKm float64) []float64 {
	n := len(s.Positions)
	w := make([]float64, n)
	if blendKm <= 0 {
		for i := range s.Elevation {
			if s.Elevation[i] > 0 {
				w[i] = 1
			}
		}
		return w
	}
	hasOcean := false
	for _, z := range s.Elevation {
		if z <= 0 {
			hasOcean = true
			break
		}
	}
	if !hasOcean {
		for i := range w {
			w[i] = 1
		}
		return w
	}

	// Undirected adjacency from the triangles, with great-circle edge lengths.
	counts := make([]int32, n)
	for _, t := range s.Triangles {
		for k := 0; k < 3; k++ {
			a, b := t[k], t[(k+1)%3]
			if a != b {
				counts[a]++
				counts[b]++
			}
		}
	}
	offsets := make([]int32, n+1)
	for i := 0; i < n; i++ {
		offsets[i+1] = offsets[i] + counts[i]
	}
	raw := make([]int32, offsets[n])
	lengths := make([]float64, offsets[n])
	fill := make([]int32, n)
	for _, t := range s.Triangles {
		for k := 0; k < 3; k++ {
			a, b := t[k], t[(k+1)%3]
			if a == b {
				continue
			}
			setEdge := func(from, to int32) {
				idx := offsets[from] + fill[from]
				fill[from]++
				raw[idx] = to
				dotp := dot(s.Positions[from], s.Positions[to])
				if dotp > 1 {
					dotp = 1
				} else if dotp < -1 {
					dotp = -1
				}
				lengths[idx] = s.RadiusKm * math.Acos(dotp)
			}
			setEdge(a, b)
			setEdge(b, a)
		}
	}

	const inf = math.MaxFloat64
	dist := make([]float64, n)
	for i := range dist {
		dist[i] = inf
	}
	pq := nodeHeap{}
	for i, z := range s.Elevation {
		if z <= 0 {
			dist[i] = 0
			pq = append(pq, nodeDist{0, int32(i)})
		}
	}
	heap.Init(&pq)
	for pq.Len() > 0 {
		cur := heap.Pop(&pq).(nodeDist)
		if cur.dist > dist[cur.idx] {
			continue
		}
		if cur.dist >= blendKm {
			break
		}
		for e := offsets[cur.idx]; e < offsets[cur.idx+1]; e++ {
			nb := raw[e]
			nd := cur.dist + lengths[e]
			if nd < dist[nb] && nd < blendKm {
				dist[nb] = nd
				heap.Push(&pq, nodeDist{nd, nb})
			}
		}
	}
	for i, z := range s.Elevation {
		if z <= 0 {
			w[i] = 0
			continue
		}
		d := dist[i]
		if d >= blendKm || math.IsInf(d, 0) {
			w[i] = 1
			continue
		}
		t := d / blendKm
		w[i] = t * t * (3 - 2*t)
	}
	return w
}

type nodeDist struct {
	dist float64
	idx  int32
}

type nodeHeap []nodeDist

func (h nodeHeap) Len() int { return len(h) }
func (h nodeHeap) Less(i, j int) bool {
	if h[i].dist == h[j].dist {
		return h[i].idx < h[j].idx
	}
	return h[i].dist < h[j].dist
}
func (h nodeHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *nodeHeap) Push(x any)   { *h = append(*h, x.(nodeDist)) }
func (h *nodeHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}
