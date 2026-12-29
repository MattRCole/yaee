// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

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

	"github.com/mattrcole/yaee/internal/worlddir"
)

// Domain artifact constants from docs/world-directory.md section 7.
const (
	// DomainArtifactMagic is the magic string of a domain.json file.
	DomainArtifactMagic = "ERODOMAIN"
	// DomainArtifactFormatVersion is the domain artifact format version written
	// and accepted by this package.
	DomainArtifactFormatVersion = 1
)

// DomainArtifact is a decoded off-grid erosion domain artifact: the domain,
// the result of eroding it, and the parameters used.
type DomainArtifact struct {
	Domain *Domain
	Result *Result
	Params Params
}

// Array element type names used in a domain.json array descriptor.
const (
	domainArrayFloat64 = "float64"
	domainArrayInt32   = "int32"
	domainArrayUint8   = "uint8"
)

// domainParamsJSON is the params object of domain.json. Member order follows
// docs/world-directory.md section 7.
type domainParamsJSON struct {
	K               float64   `json:"k"`
	M               float64   `json:"m"`
	Uplift          float64   `json:"uplift"`
	Dt              float64   `json:"dt"`
	Steps           int       `json:"steps"`
	Diffusion       float64   `json:"diffusion"`
	RockFactors     []float64 `json:"rock_factors,omitempty"`
	SoilDiffusion   float64   `json:"soil_diffusion"`
	SoilDecayDepth  float64   `json:"soil_decay_depth"`
	SoilProduction  float64   `json:"soil_production"`
	RunoffAttribute string    `json:"runoff_attribute,omitempty"`
	HeightAttribute string    `json:"height_attribute,omitempty"`
	UpliftAttribute string    `json:"uplift_attribute,omitempty"`
	UpliftScale     float64   `json:"uplift_scale"`
	TransportLength float64   `json:"transport_length"`
}

// domainArrayDescriptorJSON is the descriptor of positions or triangles.
type domainArrayDescriptorJSON struct {
	Path       string `json:"path"`
	Type       string `json:"type"`
	Components int    `json:"components"`
	Count      int    `json:"count"`
	SHA256     string `json:"sha256"`
	Bytes      int64  `json:"bytes"`
}

// domainFieldDescriptorJSON is the descriptor of one named field. It carries
// the extra name and unit members that top-level descriptors do not.
type domainFieldDescriptorJSON struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Type       string `json:"type"`
	Components int    `json:"components"`
	Count      int    `json:"count"`
	SHA256     string `json:"sha256"`
	Bytes      int64  `json:"bytes"`
	Unit       string `json:"unit"`
}

// domainJSON is the top-level domain.json document. Member order follows
// docs/world-directory.md section 7.
type domainJSON struct {
	Magic           string                      `json:"magic"`
	FormatVersion   int                         `json:"format_version"`
	SpacingKm       float64                     `json:"spacing_km"`
	RadiusKm        float64                     `json:"radius_km"`
	HeightAttribute string                      `json:"height_attribute"`
	NodeCount       int                         `json:"node_count"`
	TriangleCount   int                         `json:"triangle_count"`
	LandNodes       int                         `json:"land_nodes"`
	OutletNodes     int                         `json:"outlet_nodes"`
	CoastBufferKm   float64                     `json:"coast_buffer_km"`
	JitterFraction  float64                     `json:"jitter_fraction"`
	JitterSeed      uint64                      `json:"jitter_seed"`
	ExportedKm3     float64                     `json:"exported_km3"`
	Params          domainParamsJSON            `json:"params"`
	Positions       domainArrayDescriptorJSON   `json:"positions"`
	Triangles       domainArrayDescriptorJSON   `json:"triangles"`
	Fields          []domainFieldDescriptorJSON `json:"fields"`
}

// fieldSpec describes one named array in the fields list.
type fieldSpec struct {
	name       string
	typ        string
	components int
	unit       string
	required   bool
}

var domainFieldSpecs = []fieldSpec{
	{name: "initial_elevation", typ: domainArrayFloat64, components: 1, unit: "km", required: true},
	{name: "outlets", typ: domainArrayUint8, components: 1, unit: "", required: true},
	{name: "coast_buffer", typ: domainArrayUint8, components: 1, unit: ""},
	{name: "rock_factor", typ: domainArrayFloat64, components: 1, unit: ""},
	{name: "runoff", typ: domainArrayFloat64, components: 1, unit: ""},
	{name: "uplift", typ: domainArrayFloat64, components: 1, unit: "km/My"},
	{name: "soil_initial", typ: domainArrayFloat64, components: 1, unit: "km"},
	{name: "elevation", typ: domainArrayFloat64, components: 1, unit: "km", required: true},
	{name: "filled_elevation", typ: domainArrayFloat64, components: 1, unit: "km", required: true},
	{name: "lake_depth", typ: domainArrayFloat64, components: 1, unit: "km", required: true},
	{name: "drainage_area", typ: domainArrayFloat64, components: 1, unit: "km²", required: true},
	{name: "receiver", typ: domainArrayInt32, components: 1, unit: "", required: true},
	{name: "fluvial_erosion_km", typ: domainArrayFloat64, components: 1, unit: "km", required: true},
	{name: "hillslope_change_km", typ: domainArrayFloat64, components: 1, unit: "km", required: true},
	{name: "soil_change_km", typ: domainArrayFloat64, components: 1, unit: "km", required: true},
	{name: "erosion_power", typ: domainArrayFloat64, components: 1, unit: "km^(2m)·My", required: true},
	{name: "soil_depth", typ: domainArrayFloat64, components: 1, unit: "km"},
	{name: "sediment_depth", typ: domainArrayFloat64, components: 1, unit: "km"},
}

func domainFieldSpecByName(name string) (fieldSpec, bool) {
	for _, s := range domainFieldSpecs {
		if s.name == name {
			return s, true
		}
	}
	return fieldSpec{}, false
}

func domainElementSize(typ string) int {
	switch typ {
	case domainArrayFloat64:
		return 8
	case domainArrayInt32:
		return 4
	case domainArrayUint8:
		return 1
	default:
		return 0
	}
}

// WriteDomainArtifact writes an off-grid erosion domain artifact into dir:
// positions.f64, triangles.i32, the named arrays under fields/, and finally
// domain.json, each written atomically. It validates that the domain, result
// and inputs agree in length and does not change d, res or p.
func WriteDomainArtifact(dir string, d *Domain, res *Result, p Params) error {
	if dir == "" {
		return fmt.Errorf("erosion: domain artifact directory is empty")
	}
	if d == nil {
		return fmt.Errorf("erosion: domain is nil")
	}
	if d.Mesh == nil {
		return fmt.Errorf("erosion: domain mesh is nil")
	}
	n := len(d.Positions)
	if n == 0 {
		return fmt.Errorf("erosion: domain has no positions")
	}
	if d.Mesh.Samples() != n {
		return fmt.Errorf("erosion: domain mesh has %d samples, want %d", d.Mesh.Samples(), n)
	}
	if len(d.Triangles) == 0 {
		return fmt.Errorf("erosion: domain has no triangles")
	}
	if len(d.Elevation) != n {
		return fmt.Errorf("erosion: domain Elevation has %d values, want %d", len(d.Elevation), n)
	}
	if len(d.Outlets) != n {
		return fmt.Errorf("erosion: domain Outlets has %d values, want %d", len(d.Outlets), n)
	}
	if len(d.CoastBuffer) != 0 && len(d.CoastBuffer) != n {
		return fmt.Errorf("erosion: domain CoastBuffer has %d values, want %d", len(d.CoastBuffer), n)
	}
	if math.IsNaN(d.CoastBufferKm) || math.IsInf(d.CoastBufferKm, 0) || d.CoastBufferKm < 0 {
		return fmt.Errorf("erosion: domain CoastBufferKm is not finite and non-negative: %v", d.CoastBufferKm)
	}
	if math.IsNaN(d.JitterFraction) || math.IsInf(d.JitterFraction, 0) || d.JitterFraction < 0 {
		return fmt.Errorf("erosion: domain JitterFraction is not finite and non-negative: %v", d.JitterFraction)
	}
	for ti, t := range d.Triangles {
		for k := 0; k < 3; k++ {
			if t[k] < 0 || int(t[k]) >= n {
				return fmt.Errorf("erosion: domain triangle %d has corner %d out of range [0, %d)", ti, t[k], n)
			}
		}
	}
	for name, values := range map[string][]float64{
		"RockFactor": d.Inputs.RockFactor,
		"Runoff":     d.Inputs.Runoff,
		"Uplift":     d.Inputs.Uplift,
		"Soil":       d.Inputs.Soil,
	} {
		if values != nil && len(values) != n {
			return fmt.Errorf("erosion: domain Inputs.%s has %d values, want %d", name, len(values), n)
		}
	}
	if res == nil {
		return fmt.Errorf("erosion: result is nil")
	}
	for name, values := range map[string][]float64{
		"Elevation":       res.Elevation,
		"FilledElevation": res.FilledElevation,
		"LakeDepth":       res.LakeDepth,
		"DrainageArea":    res.DrainageArea,
		"FluvialErosion":  res.FluvialErosion,
		"HillslopeChange": res.HillslopeChange,
		"SoilChange":      res.SoilChange,
		"ErosionPower":    res.ErosionPower,
	} {
		if len(values) != n {
			return fmt.Errorf("erosion: result %s has %d values, want %d", name, len(values), n)
		}
	}
	if len(res.Receiver) != n {
		return fmt.Errorf("erosion: result Receiver has %d values, want %d", len(res.Receiver), n)
	}
	if res.Soil != nil && len(res.Soil) != n {
		return fmt.Errorf("erosion: result Soil has %d values, want %d", len(res.Soil), n)
	}
	if res.Sediment != nil && len(res.Sediment) != n {
		return fmt.Errorf("erosion: result Sediment has %d values, want %d", len(res.Sediment), n)
	}

	landNodes := 0
	for _, z := range d.Elevation {
		if z > 0 {
			landNodes++
		}
	}
	outletNodes := 0
	for _, o := range d.Outlets {
		if o {
			outletNodes++
		}
	}

	writeArray := func(relPath string, data []byte) (string, int64, error) {
		fullPath := filepath.Join(dir, filepath.FromSlash(relPath))
		sha, size, err := worlddir.WriteAtomic(fullPath, func(w io.Writer) error {
			_, err := w.Write(data)
			return err
		})
		if err != nil {
			return "", 0, fmt.Errorf("erosion: write %s: %w", relPath, err)
		}
		return sha, size, nil
	}

	// positions.f64
	positionsFlat := make([]float64, 0, n*3)
	for _, pos := range d.Positions {
		positionsFlat = append(positionsFlat, pos[0], pos[1], pos[2])
	}
	positionsData := encodeFloat64(positionsFlat)
	posSHA, posBytes, err := writeArray("positions.f64", positionsData)
	if err != nil {
		return err
	}
	posDesc := domainArrayDescriptorJSON{
		Path:       "positions.f64",
		Type:       domainArrayFloat64,
		Components: 3,
		Count:      n,
		SHA256:     posSHA,
		Bytes:      posBytes,
	}

	// triangles.i32
	trianglesFlat := make([]int32, 0, len(d.Triangles)*3)
	for _, tri := range d.Triangles {
		trianglesFlat = append(trianglesFlat, tri[0], tri[1], tri[2])
	}
	trianglesData := encodeInt32(trianglesFlat)
	triSHA, triBytes, err := writeArray("triangles.i32", trianglesData)
	if err != nil {
		return err
	}
	triDesc := domainArrayDescriptorJSON{
		Path:       "triangles.i32",
		Type:       domainArrayInt32,
		Components: 3,
		Count:      len(d.Triangles),
		SHA256:     triSHA,
		Bytes:      triBytes,
	}

	outletsData := make([]byte, n)
	for i, o := range d.Outlets {
		if o {
			outletsData[i] = 1
		}
	}
	var coastBufferData []byte
	if d.CoastBuffer != nil {
		coastBufferData = make([]byte, n)
		for i, b := range d.CoastBuffer {
			if b {
				coastBufferData[i] = 1
			}
		}
	}

	fields := make([]domainFieldDescriptorJSON, 0, len(domainFieldSpecs))
	writeField := func(name, typ string, data []byte) error {
		spec, ok := domainFieldSpecByName(name)
		if !ok {
			return fmt.Errorf("erosion: unknown field %q", name)
		}
		ext := ".f64"
		switch typ {
		case domainArrayInt32:
			ext = ".i32"
		case domainArrayUint8:
			ext = ".u8"
		}
		relPath := "fields/" + name + ext
		sha, size, err := writeArray(relPath, data)
		if err != nil {
			return err
		}
		fields = append(fields, domainFieldDescriptorJSON{
			Name:       name,
			Path:       relPath,
			Type:       typ,
			Components: spec.components,
			Count:      n,
			SHA256:     sha,
			Bytes:      size,
			Unit:       spec.unit,
		})
		return nil
	}

	if err := writeField("initial_elevation", domainArrayFloat64, encodeFloat64(d.Elevation)); err != nil {
		return err
	}
	if err := writeField("outlets", domainArrayUint8, outletsData); err != nil {
		return err
	}
	if coastBufferData != nil {
		if err := writeField("coast_buffer", domainArrayUint8, coastBufferData); err != nil {
			return err
		}
	}
	if d.Inputs.RockFactor != nil {
		if err := writeField("rock_factor", domainArrayFloat64, encodeFloat64(d.Inputs.RockFactor)); err != nil {
			return err
		}
	}
	if d.Inputs.Runoff != nil {
		if err := writeField("runoff", domainArrayFloat64, encodeFloat64(d.Inputs.Runoff)); err != nil {
			return err
		}
	}
	if d.Inputs.Uplift != nil {
		if err := writeField("uplift", domainArrayFloat64, encodeFloat64(d.Inputs.Uplift)); err != nil {
			return err
		}
	}
	if d.Inputs.Soil != nil {
		if err := writeField("soil_initial", domainArrayFloat64, encodeFloat64(d.Inputs.Soil)); err != nil {
			return err
		}
	}
	if err := writeField("elevation", domainArrayFloat64, encodeFloat64(res.Elevation)); err != nil {
		return err
	}
	if err := writeField("filled_elevation", domainArrayFloat64, encodeFloat64(res.FilledElevation)); err != nil {
		return err
	}
	if err := writeField("lake_depth", domainArrayFloat64, encodeFloat64(res.LakeDepth)); err != nil {
		return err
	}
	if err := writeField("drainage_area", domainArrayFloat64, encodeFloat64(res.DrainageArea)); err != nil {
		return err
	}
	if err := writeField("receiver", domainArrayInt32, encodeInt32(res.Receiver)); err != nil {
		return err
	}
	if err := writeField("fluvial_erosion_km", domainArrayFloat64, encodeFloat64(res.FluvialErosion)); err != nil {
		return err
	}
	if err := writeField("hillslope_change_km", domainArrayFloat64, encodeFloat64(res.HillslopeChange)); err != nil {
		return err
	}
	if err := writeField("soil_change_km", domainArrayFloat64, encodeFloat64(res.SoilChange)); err != nil {
		return err
	}
	if err := writeField("erosion_power", domainArrayFloat64, encodeFloat64(res.ErosionPower)); err != nil {
		return err
	}
	if res.Soil != nil {
		if err := writeField("soil_depth", domainArrayFloat64, encodeFloat64(res.Soil)); err != nil {
			return err
		}
	}
	if res.Sediment != nil {
		if err := writeField("sediment_depth", domainArrayFloat64, encodeFloat64(res.Sediment)); err != nil {
			return err
		}
	}

	doc := domainJSON{
		Magic:           DomainArtifactMagic,
		FormatVersion:   DomainArtifactFormatVersion,
		SpacingKm:       d.SpacingKm,
		RadiusKm:        d.RadiusKm,
		HeightAttribute: d.HeightAttribute,
		NodeCount:       n,
		TriangleCount:   len(d.Triangles),
		LandNodes:       landNodes,
		OutletNodes:     outletNodes,
		CoastBufferKm:   d.CoastBufferKm,
		JitterFraction:  d.JitterFraction,
		JitterSeed:      d.JitterSeed,
		ExportedKm3:     res.Exported,
		Params: domainParamsJSON{
			K:               p.K,
			M:               p.M,
			Uplift:          p.Uplift,
			Dt:              p.Dt,
			Steps:           p.Steps,
			Diffusion:       p.Diffusion,
			RockFactors:     p.RockFactors,
			SoilDiffusion:   p.SoilDiffusion,
			SoilDecayDepth:  p.SoilDecayDepth,
			SoilProduction:  p.SoilProduction,
			RunoffAttribute: p.RunoffAttribute,
			HeightAttribute: p.HeightAttribute,
			UpliftAttribute: p.UpliftAttribute,
			UpliftScale:     p.UpliftScale,
			TransportLength: p.TransportLength,
		},
		Positions: posDesc,
		Triangles: triDesc,
		Fields:    fields,
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("erosion: encode domain.json: %w", err)
	}
	raw = append(raw, '\n')
	if _, _, err := writeArray("domain.json", raw); err != nil {
		return err
	}
	return nil
}

// ReadDomainArtifact reads and validates the domain artifact in dir and
// reconstructs its domain, result and params.
func ReadDomainArtifact(dir string) (*DomainArtifact, error) {
	if dir == "" {
		return nil, fmt.Errorf("erosion: domain artifact directory is empty")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "domain.json"))
	if err != nil {
		return nil, fmt.Errorf("erosion: read domain.json: %w", err)
	}
	var doc domainJSON
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("erosion: parse domain.json: %w", err)
	}
	if doc.Magic != DomainArtifactMagic {
		return nil, fmt.Errorf("erosion: domain.json magic is %q, want %q", doc.Magic, DomainArtifactMagic)
	}
	if doc.FormatVersion != DomainArtifactFormatVersion {
		return nil, fmt.Errorf("erosion: domain.json format_version is %d, want %d", doc.FormatVersion, DomainArtifactFormatVersion)
	}
	n := doc.NodeCount
	tCount := doc.TriangleCount
	if n <= 0 {
		return nil, fmt.Errorf("erosion: domain.json node_count must be positive, got %d", n)
	}
	if tCount <= 0 {
		return nil, fmt.Errorf("erosion: domain.json triangle_count must be positive, got %d", tCount)
	}
	if math.IsNaN(doc.CoastBufferKm) || math.IsInf(doc.CoastBufferKm, 0) || doc.CoastBufferKm < 0 {
		return nil, fmt.Errorf("erosion: domain.json coast_buffer_km is not finite and non-negative: %v", doc.CoastBufferKm)
	}
	if math.IsNaN(doc.JitterFraction) || math.IsInf(doc.JitterFraction, 0) || doc.JitterFraction < 0 {
		return nil, fmt.Errorf("erosion: domain.json jitter_fraction is not finite and non-negative: %v", doc.JitterFraction)
	}

	if err := validateDomainArrayDescriptor("positions", doc.Positions.Path, doc.Positions.Type, doc.Positions.Components, doc.Positions.Count, doc.Positions.Bytes, domainArrayFloat64, 3, n); err != nil {
		return nil, err
	}
	if err := validateDomainArrayDescriptor("triangles", doc.Triangles.Path, doc.Triangles.Type, doc.Triangles.Components, doc.Triangles.Count, doc.Triangles.Bytes, domainArrayInt32, 3, tCount); err != nil {
		return nil, err
	}

	readArray := func(name string, desc domainFieldDescriptorJSON) ([]byte, error) {
		if err := validateArrayPath(desc.Path); err != nil {
			return nil, fmt.Errorf("erosion: field %s path %q: %w", name, desc.Path, err)
		}
		fullPath := filepath.Join(dir, filepath.FromSlash(desc.Path))
		data, err := os.ReadFile(fullPath)
		if err != nil {
			return nil, fmt.Errorf("erosion: read %s (%s): %w", name, desc.Path, err)
		}
		if int64(len(data)) != desc.Bytes {
			return nil, fmt.Errorf("erosion: %s (%s) has %d bytes, domain.json says %d", name, desc.Path, len(data), desc.Bytes)
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != desc.SHA256 {
			return nil, fmt.Errorf("erosion: %s (%s) sha256 is %s, domain.json says %s", name, desc.Path, got, desc.SHA256)
		}
		return data, nil
	}

	if err := validateArrayPath(doc.Positions.Path); err != nil {
		return nil, fmt.Errorf("erosion: positions path %q: %w", doc.Positions.Path, err)
	}
	positionsData, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(doc.Positions.Path)))
	if err != nil {
		return nil, fmt.Errorf("erosion: read positions (%s): %w", doc.Positions.Path, err)
	}
	if int64(len(positionsData)) != doc.Positions.Bytes {
		return nil, fmt.Errorf("erosion: positions (%s) has %d bytes, domain.json says %d", doc.Positions.Path, len(positionsData), doc.Positions.Bytes)
	}
	if got := sha256Hex(positionsData); got != doc.Positions.SHA256 {
		return nil, fmt.Errorf("erosion: positions (%s) sha256 is %s, domain.json says %s", doc.Positions.Path, got, doc.Positions.SHA256)
	}
	positionsFlat := decodeFloat64(positionsData)
	if len(positionsFlat) != n*3 {
		return nil, fmt.Errorf("erosion: positions has %d values, want %d", len(positionsFlat), n*3)
	}
	positions := make([][3]float64, n)
	for i := range positions {
		positions[i] = [3]float64{positionsFlat[3*i], positionsFlat[3*i+1], positionsFlat[3*i+2]}
	}

	if err := validateArrayPath(doc.Triangles.Path); err != nil {
		return nil, fmt.Errorf("erosion: triangles path %q: %w", doc.Triangles.Path, err)
	}
	trianglesData, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(doc.Triangles.Path)))
	if err != nil {
		return nil, fmt.Errorf("erosion: read triangles (%s): %w", doc.Triangles.Path, err)
	}
	if int64(len(trianglesData)) != doc.Triangles.Bytes {
		return nil, fmt.Errorf("erosion: triangles (%s) has %d bytes, domain.json says %d", doc.Triangles.Path, len(trianglesData), doc.Triangles.Bytes)
	}
	if got := sha256Hex(trianglesData); got != doc.Triangles.SHA256 {
		return nil, fmt.Errorf("erosion: triangles (%s) sha256 is %s, domain.json says %s", doc.Triangles.Path, got, doc.Triangles.SHA256)
	}
	trianglesFlat := decodeInt32(trianglesData)
	if len(trianglesFlat) != tCount*3 {
		return nil, fmt.Errorf("erosion: triangles has %d values, want %d", len(trianglesFlat), tCount*3)
	}
	triangles := make([][3]int32, tCount)
	for i := range triangles {
		triangles[i] = [3]int32{trianglesFlat[3*i], trianglesFlat[3*i+1], trianglesFlat[3*i+2]}
	}

	seen := make(map[string]bool, len(doc.Fields))
	rawFields := make(map[string][]byte, len(doc.Fields))
	for _, fd := range doc.Fields {
		if fd.Name == "" {
			return nil, fmt.Errorf("erosion: domain.json has a field with an empty name")
		}
		spec, ok := domainFieldSpecByName(fd.Name)
		if !ok {
			return nil, fmt.Errorf("erosion: domain.json has unknown field %q", fd.Name)
		}
		if seen[fd.Name] {
			return nil, fmt.Errorf("erosion: domain.json has duplicate field %q", fd.Name)
		}
		seen[fd.Name] = true
		if err := validateDomainArrayDescriptor(fd.Name, fd.Path, fd.Type, fd.Components, fd.Count, fd.Bytes, spec.typ, spec.components, n); err != nil {
			return nil, err
		}
		data, err := readArray(fd.Name, fd)
		if err != nil {
			return nil, err
		}
		rawFields[fd.Name] = data
	}
	for _, spec := range domainFieldSpecs {
		if spec.required && !seen[spec.name] {
			return nil, fmt.Errorf("erosion: domain.json is missing required field %q", spec.name)
		}
	}

	decodeF64 := func(name string) ([]float64, bool, error) {
		data, ok := rawFields[name]
		if !ok {
			return nil, false, nil
		}
		values := decodeFloat64(data)
		if len(values) != n {
			return nil, true, fmt.Errorf("erosion: field %s has %d values, want %d", name, len(values), n)
		}
		return values, true, nil
	}

	initialElevation, _, err := decodeF64("initial_elevation")
	if err != nil {
		return nil, err
	}
	outletValues, ok := rawFields["outlets"]
	if !ok {
		return nil, fmt.Errorf("erosion: domain.json is missing required field %q", "outlets")
	}
	if len(outletValues) != n {
		return nil, fmt.Errorf("erosion: field outlets has %d values, want %d", len(outletValues), n)
	}
	outlets := make([]bool, n)
	for i, v := range outletValues {
		switch v {
		case 0:
			outlets[i] = false
		case 1:
			outlets[i] = true
		default:
			return nil, fmt.Errorf("erosion: field outlets[%d] is %d, want 0 or 1", i, v)
		}
	}
	var coastBuffer []bool
	if values, ok := rawFields["coast_buffer"]; ok {
		if len(values) != n {
			return nil, fmt.Errorf("erosion: field coast_buffer has %d values, want %d", len(values), n)
		}
		coastBuffer = make([]bool, n)
		for i, v := range values {
			switch v {
			case 0:
				coastBuffer[i] = false
			case 1:
				coastBuffer[i] = true
			default:
				return nil, fmt.Errorf("erosion: field coast_buffer[%d] is %d, want 0 or 1", i, v)
			}
		}
	}
	rockFactor, _, err := decodeF64("rock_factor")
	if err != nil {
		return nil, err
	}
	runoff, _, err := decodeF64("runoff")
	if err != nil {
		return nil, err
	}
	uplift, _, err := decodeF64("uplift")
	if err != nil {
		return nil, err
	}
	soilInitial, _, err := decodeF64("soil_initial")
	if err != nil {
		return nil, err
	}
	elevation, _, err := decodeF64("elevation")
	if err != nil {
		return nil, err
	}
	filledElevation, _, err := decodeF64("filled_elevation")
	if err != nil {
		return nil, err
	}
	lakeDepth, _, err := decodeF64("lake_depth")
	if err != nil {
		return nil, err
	}
	drainageArea, _, err := decodeF64("drainage_area")
	if err != nil {
		return nil, err
	}

	receiverData, ok := rawFields["receiver"]
	if !ok {
		return nil, fmt.Errorf("erosion: domain.json is missing required field %q", "receiver")
	}
	receiver := decodeInt32(receiverData)
	if len(receiver) != n {
		return nil, fmt.Errorf("erosion: field receiver has %d values, want %d", len(receiver), n)
	}
	for i, r := range receiver {
		if r < -1 || int(r) >= n {
			return nil, fmt.Errorf("erosion: field receiver[%d] is %d, want -1 or in [0, %d)", i, r, n)
		}
	}
	fluvialErosion, _, err := decodeF64("fluvial_erosion_km")
	if err != nil {
		return nil, err
	}
	hillslopeChange, _, err := decodeF64("hillslope_change_km")
	if err != nil {
		return nil, err
	}
	soilChange, _, err := decodeF64("soil_change_km")
	if err != nil {
		return nil, err
	}
	erosionPower, _, err := decodeF64("erosion_power")
	if err != nil {
		return nil, err
	}
	soilDepth, _, err := decodeF64("soil_depth")
	if err != nil {
		return nil, err
	}
	sedimentDepth, _, err := decodeF64("sediment_depth")
	if err != nil {
		return nil, err
	}

	mesh, err := NewMeshFromTriangles(positions, triangles, doc.RadiusKm)
	if err != nil {
		return nil, fmt.Errorf("erosion: rebuild domain mesh: %w", err)
	}

	landNodes := 0
	for _, z := range initialElevation {
		if z > 0 {
			landNodes++
		}
	}
	outletNodes := 0
	for _, o := range outlets {
		if o {
			outletNodes++
		}
	}
	bufferNodes := 0
	for _, b := range coastBuffer {
		if b {
			bufferNodes++
		}
	}

	domain := &Domain{
		Positions:      positions,
		Triangles:      triangles,
		Mesh:           mesh,
		Elevation:      initialElevation,
		Outlets:        outlets,
		CoastBuffer:    coastBuffer,
		CoastBufferKm:  doc.CoastBufferKm,
		BufferNodes:    bufferNodes,
		JitterFraction: doc.JitterFraction,
		JitterSeed:     doc.JitterSeed,
		Inputs: Inputs{
			RockFactor: rockFactor,
			Runoff:     runoff,
			Uplift:     uplift,
			Soil:       soilInitial,
		},
		SpacingKm:       doc.SpacingKm,
		RadiusKm:        doc.RadiusKm,
		HeightAttribute: doc.HeightAttribute,
		LandNodes:       landNodes,
		OutletNodes:     outletNodes,
	}
	result := &Result{
		Elevation:       elevation,
		Receiver:        receiver,
		DrainageArea:    drainageArea,
		Soil:            soilDepth,
		Sediment:        sedimentDepth,
		FluvialErosion:  fluvialErosion,
		HillslopeChange: hillslopeChange,
		SoilChange:      soilChange,
		ErosionPower:    erosionPower,
		FilledElevation: filledElevation,
		LakeDepth:       lakeDepth,
		Exported:        doc.ExportedKm3,
	}
	params := Params{
		K:               doc.Params.K,
		M:               doc.Params.M,
		Uplift:          doc.Params.Uplift,
		Dt:              doc.Params.Dt,
		Steps:           doc.Params.Steps,
		Diffusion:       doc.Params.Diffusion,
		RockFactors:     doc.Params.RockFactors,
		SoilDiffusion:   doc.Params.SoilDiffusion,
		SoilDecayDepth:  doc.Params.SoilDecayDepth,
		SoilProduction:  doc.Params.SoilProduction,
		RunoffAttribute: doc.Params.RunoffAttribute,
		HeightAttribute: doc.Params.HeightAttribute,
		UpliftAttribute: doc.Params.UpliftAttribute,
		UpliftScale:     doc.Params.UpliftScale,
		TransportLength: doc.Params.TransportLength,
	}
	return &DomainArtifact{Domain: domain, Result: result, Params: params}, nil
}

// validateDomainArrayDescriptor checks one descriptor's type, component count,
// element count and corresponding byte length.
func validateDomainArrayDescriptor(name, path, typ string, components, count int, gotBytes int64, wantType string, wantComponents, wantCount int) error {
	if path == "" {
		return fmt.Errorf("erosion: %s descriptor has an empty path", name)
	}
	if typ != wantType {
		return fmt.Errorf("erosion: %s type is %q, want %q", name, typ, wantType)
	}
	if components != wantComponents {
		return fmt.Errorf("erosion: %s components is %d, want %d", name, components, wantComponents)
	}
	if count != wantCount {
		return fmt.Errorf("erosion: %s count is %d, want %d", name, count, wantCount)
	}
	expectedBytes := int64(count) * int64(components) * int64(domainElementSize(typ))
	if gotBytes != expectedBytes {
		return fmt.Errorf("erosion: %s byte length is %d, want %d", name, gotBytes, expectedBytes)
	}
	return nil
}

// validateArrayPath checks that p is a safe relative slash-separated path:
// non-empty, not absolute, no backslash, no empty, "." or ".." elements, and
// not domain.json itself.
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
	if p == "domain.json" {
		return fmt.Errorf("path is domain.json")
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." {
			return fmt.Errorf("path has an empty, '.' or '..' element")
		}
	}
	return nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func encodeFloat64(values []float64) []byte {
	out := make([]byte, len(values)*8)
	for i, v := range values {
		binary.LittleEndian.PutUint64(out[i*8:], math.Float64bits(v))
	}
	return out
}

func decodeFloat64(data []byte) []float64 {
	out := make([]float64, len(data)/8)
	for i := range out {
		out[i] = math.Float64frombits(binary.LittleEndian.Uint64(data[i*8:]))
	}
	return out
}

func encodeInt32(values []int32) []byte {
	out := make([]byte, len(values)*4)
	for i, v := range values {
		binary.LittleEndian.PutUint32(out[i*4:], uint32(v))
	}
	return out
}

func decodeInt32(data []byte) []int32 {
	out := make([]int32, len(data)/4)
	for i := range out {
		out[i] = int32(binary.LittleEndian.Uint32(data[i*4:]))
	}
	return out
}
