// SPDX-License-Identifier: AGPL-3.0-or-later

// Command server serves mesh tiles of a yaee world over HTTP.
//
// It reads a packed feature-engine artifact (a yaee datafile and a layer
// stack), a plain yaee datafile, or a world directory (world from climate-world,
// erosion-world, or base in that order; stack from feature-stack when present;
// optional native erosion-domain, climate-downscaled, and climate-grid data),
// builds the world
// context once, and answers the tile and metadata endpoints of PROTOCOL.md.
// Every other path is served from the front-end directory.
//
// Usage:
//
//	server -in artifact.yaee|WORLD_DIR [-height elevation|eroded_elevation] [-addr :8080] [-web ../web] [-max-level 9] [-n 64]
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/erosion"
	"github.com/mattrcole/yaee/feature-engine"
	"github.com/mattrcole/yaee/feature-engine/layers"
	"github.com/mattrcole/yaee/internal/climate"
	"github.com/mattrcole/yaee/internal/worlddir"
)

// maxCells is the most cells a tile may have per side. PROTOCOL.md fixes it at
// 256, and the response grows with its square.
const maxCells = 256

// maxLevelLimit is the highest level a tile header can name: at level z the
// rows are 2^z and the columns 2^(z+1), and the header stores both coordinates
// as uint32.
const maxLevelLimit = 31

func main() {
	log.SetFlags(0)
	log.SetPrefix("server: ")
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

// run parses the flags, loads the artifact, and serves until the listener
// fails.
func run(args []string) error {
	fs := flag.NewFlagSet("server", flag.ExitOnError)
	in := fs.String("in", "", "packed feature-engine artifact, yaee datafile, or world directory to read (required)")
	addr := fs.String("addr", ":8080", "address to listen on")
	web := fs.String("web", "../web", "front-end directory to serve")
	maxLevel := fs.Int("max-level", 9, fmt.Sprintf("highest tile level to serve, 0 to %d", maxLevelLimit))
	cells := fs.Int("n", 64, fmt.Sprintf("default cells per side of a tile; values above %d are capped at %d", maxCells, maxCells))
	height := fs.String("height", yaee.AttrElevation, "per-sample float64 attribute to draw as height (default elevation, or eroded_elevation for a world directory with an erosion-domain role)")
	fs.Parse(args)
	heightSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "height" {
			heightSet = true
		}
	})
	if *in == "" {
		return errors.New("-in is required")
	}
	if *maxLevel < 0 || *maxLevel > maxLevelLimit {
		return fmt.Errorf("-max-level must be from 0 to %d, got %d", maxLevelLimit, *maxLevel)
	}
	if *cells < 1 {
		return fmt.Errorf("-n must be at least 1, got %d", *cells)
	}
	artifact, domain, err := loadArtifactInput(*in)
	if err != nil {
		return err
	}
	if domain != nil && !heightSet {
		*height = "eroded_elevation"
	}
	s, err := newServerWithDomain(artifact, *height, *maxLevel, min(*cells, maxCells), domain)
	if err != nil {
		return fmt.Errorf("%s: %w", *in, err)
	}
	srv := &http.Server{Addr: *addr, Handler: s.routes(*web)}
	log.Printf("serving %s on %s", *in, *addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// loadedDomain is the optional native erosion-domain data of a world
// directory: the decoded artifact, its sampler, and the per-node fields the
// server can evaluate directly on the domain.
type loadedDomain struct {
	artifact *erosion.DomainArtifact
	sampler  *erosion.DomainSampler
	fields   map[string][]float64
	// denseMask is 1 on land, shoreline, and coast-buffer nodes and 0 on the
	// sparse far-ocean cover. It blends the domain surface into the
	// pre-erosion world at the outer edge of the buffer.
	denseMask []float64
	// includesFeatures is true when the erosion domain was built with the
	// feature stack as its height input, so its surface already contains the
	// composed feature modifier.
	includesFeatures bool
	// downscaled is the climate-downscaled artifact when the role is present
	// and its node count and positions hash match the erosion domain.
	downscaled *climate.Downscaled
}

// newLoadedDomain builds the sampler and field map for a decoded domain
// artifact.
func newLoadedDomain(da *erosion.DomainArtifact) (*loadedDomain, error) {
	if da == nil || da.Domain == nil || da.Result == nil {
		return nil, errors.New("erosion domain artifact is incomplete")
	}
	sampler, err := erosion.NewDomainSampler(da.Domain)
	if err != nil {
		return nil, fmt.Errorf("build domain sampler: %w", err)
	}
	fields := map[string][]float64{
		"eroded_elevation":    da.Result.Elevation,
		"filled_elevation":    da.Result.FilledElevation,
		"lake_depth":          da.Result.LakeDepth,
		"drainage_area":       da.Result.DrainageArea,
		"fluvial_erosion_km":  da.Result.FluvialErosion,
		"hillslope_change_km": da.Result.HillslopeChange,
		"soil_change_km":      da.Result.SoilChange,
		"erosion_power":       da.Result.ErosionPower,
		"initial_elevation":   da.Domain.Elevation,
	}
	if da.Result.Soil != nil {
		fields["soil_depth"] = da.Result.Soil
	}
	if da.Result.Sediment != nil {
		fields["sediment_depth"] = da.Result.Sediment
	}
	denseMask := make([]float64, len(da.Domain.Positions))
	for i := range denseMask {
		dense := da.Domain.Elevation[i] >= 0
		if i < len(da.Domain.CoastBuffer) && da.Domain.CoastBuffer[i] {
			dense = true
		}
		if dense {
			denseMask[i] = 1
		}
	}
	return &loadedDomain{artifact: da, sampler: sampler, fields: fields, denseMask: denseMask}, nil
}

// loadArtifactInput reads the world input at path: a world directory, a packed
// FENG artifact, or a plain yaee datafile. A world directory may also supply a
// native erosion domain, which is returned as the second value; it is nil for
// every other input and for a world directory without an erosion-domain role.
func loadArtifactInput(path string) (fengine.Artifact, *loadedDomain, error) {
	if worlddir.IsWorldDir(path) {
		return loadWorldDirArtifact(path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fengine.Artifact{}, nil, err
	}
	if bytes.HasPrefix(data, []byte("FENG")) {
		artifact, err := fengine.Decode(data)
		if err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: %w", path, err)
		}
		log.Printf("artifact %s: %d layers, %d world bytes", path, len(artifact.Stack), len(artifact.World))
		return artifact, nil, nil
	}
	log.Printf("world %s: plain yaee datafile", path)
	return fengine.Artifact{World: data}, nil, nil
}

// loadWorldDirArtifact reads an artifact and optional native erosion domain
// from a world directory. The world is the climate-world, erosion-world, or
// base role in that order; the stack is the feature-stack role when present,
// otherwise empty. An erosion-domain role supplies domain fields evaluated
// directly on the domain. A climate-downscaled role is returned on the domain
// for direct Surface sampling and is also applied to the world in memory;
// otherwise a climate-grid role is applied, so the Surface view works without
// a climate-world datafile.
func loadWorldDirArtifact(path string) (fengine.Artifact, *loadedDomain, error) {
	worldFile, worldPath, err := worlddir.Select(path,
		worlddir.RoleClimateWorld, worlddir.RoleErosionWorld, worlddir.RoleBase)
	if err != nil {
		return fengine.Artifact{}, nil, fmt.Errorf("%s: %w", path, err)
	}
	worldData, err := os.ReadFile(worldPath)
	if err != nil {
		return fengine.Artifact{}, nil, err
	}
	m, err := worlddir.Load(path)
	if err != nil {
		return fengine.Artifact{}, nil, fmt.Errorf("%s: %w", path, err)
	}
	layers := []fengine.Layer{}
	stackRole := "none"
	if _, ok := m.Find(worlddir.RoleFeatureStack); ok {
		stackPath, err := m.Path(path, worlddir.RoleFeatureStack)
		if err != nil {
			return fengine.Artifact{}, nil, err
		}
		stackData, err := os.ReadFile(stackPath)
		if err != nil {
			return fengine.Artifact{}, nil, err
		}
		if err := json.Unmarshal(stackData, &layers); err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: %w", stackPath, err)
		}
		if layers == nil {
			layers = []fengine.Layer{}
		}
		stackRole = worlddir.RoleFeatureStack
	}
	var domain *loadedDomain
	domainRole := "none"
	if entry, ok := m.Find(worlddir.RoleErosionDomain); ok {
		domainPath, err := m.Path(path, worlddir.RoleErosionDomain)
		if err != nil {
			return fengine.Artifact{}, nil, err
		}
		da, err := erosion.ReadDomainArtifact(filepath.Dir(domainPath))
		if err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: %w", domainPath, err)
		}
		domain, err = newLoadedDomain(da)
		if err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: %w", domainPath, err)
		}
		for _, input := range entry.Inputs {
			if input == worlddir.RoleFeatureStack {
				domain.includesFeatures = true
			}
		}
		domainRole = worlddir.RoleErosionDomain
	}
	climateRole := "none"
	if _, ok := m.Find(worlddir.RoleClimateDownscaled); ok {
		if domain == nil || domain.artifact == nil || domain.artifact.Domain == nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: climate-downscaled requires an erosion-domain role", path)
		}
		dsPath, err := m.Path(path, worlddir.RoleClimateDownscaled)
		if err != nil {
			return fengine.Artifact{}, nil, err
		}
		ds, err := climate.ReadDownscaled(filepath.Dir(dsPath))
		if err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: %w", dsPath, err)
		}
		if ds.NodeCount != len(domain.artifact.Domain.Positions) || ds.DomainPositionsSHA256 != climate.HashPositions(domain.artifact.Domain.Positions) {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: climate-downscaled does not match the erosion domain", dsPath)
		}
		domain.downscaled = ds
		world, err := yaee.Read(bytes.NewReader(worldData))
		if err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: read world: %w", worldPath, err)
		}
		if _, err := climate.ApplyDownscaledToWorld(world, ds, func(values []float64, components int) ([]float64, error) {
			return domain.artifact.Domain.ResampleFieldToWorld(world, values, components)
		}, true); err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: apply climate downscaled: %w", dsPath, err)
		}
		var buf bytes.Buffer
		if err := yaee.Write(&buf, world); err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: encode climate world: %w", dsPath, err)
		}
		worldData = buf.Bytes()
		climateRole = worlddir.RoleClimateDownscaled
	} else if _, ok := m.Find(worlddir.RoleClimateGrid); ok {
		gridPath, err := m.Path(path, worlddir.RoleClimateGrid)
		if err != nil {
			return fengine.Artifact{}, nil, err
		}
		grid, err := climate.Read(filepath.Dir(gridPath))
		if err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: %w", gridPath, err)
		}
		world, err := yaee.Read(bytes.NewReader(worldData))
		if err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: read world: %w", worldPath, err)
		}
		if _, err := grid.ApplyToWorld(world, "", true); err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: apply climate grid: %w", gridPath, err)
		}
		var buf bytes.Buffer
		if err := yaee.Write(&buf, world); err != nil {
			return fengine.Artifact{}, nil, fmt.Errorf("%s: encode climate world: %w", gridPath, err)
		}
		worldData = buf.Bytes()
		climateRole = worlddir.RoleClimateGrid
	}
	log.Printf("world directory %s: world role %s, stack role %s, %d layers, domain role %s, climate role %s, %d world bytes",
		path, worldFile.Role, stackRole, len(layers), domainRole, climateRole, len(worldData))
	return fengine.Artifact{World: worldData, Stack: layers}, domain, nil
}

// server holds one loaded world and the read-only state every tile request
// shares. Env and Composer are safe for concurrent use once built.
type server struct {
	env *fengine.Env
	// snapshot is the live layer stack and its composed program. The tuner
	// replaces it whole, and each request reads it once.
	snapshot atomic.Pointer[stackSnapshot]
	stack    []fengine.Layer // the packed stack, which the facts came from
	facts    []fact
	// raster is the latitude/longitude grid the facts were extracted on.
	raster factRaster
	// enabled lists the enabled stack entries, and one holds each one's
	// single-layer program.
	enabled []int
	one     []*fengine.Composer
	// factsMu guards the lazy extraction. regionMaps holds, per enabled
	// layer, the fact of each raster cell or -1; influences holds the same
	// layer's mask at each cell, quantized to 255 levels. Both are nil until
	// the layer is first needed.
	factsMu    sync.Mutex
	extracted  []bool
	regionMaps [][]int32
	influences [][]uint8
	// features keeps every constructed feature by geometry, so a stack change
	// never rebuilds one that has been built.
	features featureCache
	radius   float64 // sphere radius at sea level, in km
	// heightAttr is the per-sample float64 attribute drawn as height.
	heightAttr string
	// domainSampler, domainFields, and domainMask hold optional native
	// erosion-domain data. When heightAttr is in domainFields, heights are
	// sampled on the domain and blended into the pre-erosion world over the
	// coast buffer.
	domainSampler          *erosion.DomainSampler
	domainFields           map[string][]float64
	domainMask             []float64
	domainIncludesFeatures bool
	// attributes lists the per-sample float64 attributes a client may draw
	// in the mask channel.
	attributes []attributeInfo
	// surface holds the climate and hydrology attributes read from the world
	// for the /surface endpoint and /meta's surface member.
	surface  surfaceState
	maxLevel int
	defaultN int
}

// newServer reads the world out of a packed artifact and builds the shared
// world context and feature composer. It is newServerWithDomain without a
// native erosion domain.
func newServer(artifact fengine.Artifact, heightAttr string, maxLevel, defaultN int) (*server, error) {
	return newServerWithDomain(artifact, heightAttr, maxLevel, defaultN, nil)
}

// newServerWithDomain reads the world out of a packed artifact and builds the
// shared world context and feature composer. The artifact must hold a valid
// yaee datafile with a usable height attribute (either in the world or in the
// optional domain's field map) and a stack of registered layers.
func newServerWithDomain(artifact fengine.Artifact, heightAttr string, maxLevel, defaultN int, domain *loadedDomain) (*server, error) {
	world, err := yaee.Read(bytes.NewReader(artifact.World))
	if err != nil {
		return nil, fmt.Errorf("read world: %w", err)
	}
	log.Printf("world: %d samples, %d triangles", world.NumSamples(), world.NumTriangles())
	env, err := fengine.NewEnv(world)
	if err != nil {
		return nil, fmt.Errorf("build world context: %w", err)
	}
	log.Printf("context: point location index ready")
	heightInWorld := false
	if a := world.Attribute(heightAttr); a != nil && a.Type == yaee.Float64 && a.Components == 1 && len(a.Float64s) == world.NumSamples() {
		heightInWorld = true
	}
	heightInDomain := false
	if domain != nil {
		_, heightInDomain = domain.fields[heightAttr]
	}
	if !heightInWorld && !heightInDomain {
		return nil, fmt.Errorf("world has no single-component float64 %q attribute", heightAttr)
	}
	composer, err := fengine.Build(env, artifact.Stack)
	if err != nil {
		return nil, fmt.Errorf("build layer stack: %w", err)
	}
	log.Printf("stack: %d layers built", len(artifact.Stack))
	s := &server{
		env:        env,
		stack:      artifact.Stack,
		radius:     world.Config.Radius,
		heightAttr: heightAttr,
		attributes: attributesOf(world),
		surface:    newSurfaceState(world),
		maxLevel:   maxLevel,
		defaultN:   defaultN,
	}

	if domain != nil {
		s.domainSampler = domain.sampler
		s.domainFields = domain.fields
		s.domainMask = domain.denseMask
		s.domainIncludesFeatures = domain.includesFeatures
		s.surface.domainSampler = domain.sampler
		if domain.artifact != nil && domain.artifact.Domain != nil {
			s.surface.domainTriangles = domain.artifact.Domain.Triangles
		}
		s.surface.domainLakeDepth = domain.fields["lake_depth"]
		s.surface.domainDrainageArea = domain.fields["drainage_area"]
		if domain.downscaled != nil {
			s.surface.useDownscaled(domain.downscaled)
		}
		if s.surface.available {
			if len(s.surface.domainLakeDepth) > 0 && !containsString(s.surface.inputs, attrLakeDepth) {
				s.surface.inputs = append(s.surface.inputs, attrLakeDepth)
			}
			if len(s.surface.domainDrainageArea) > 0 && !containsString(s.surface.inputs, attrDrainageArea) {
				s.surface.inputs = append(s.surface.inputs, attrDrainageArea)
			}
		}
	}
	s.snapshot.Store(&stackSnapshot{layers: artifact.Stack, composer: composer})
	s.raster = newFactRaster(env, world.Config.Radius)
	for i, layer := range artifact.Stack {
		if layer.Enabled {
			s.enabled = append(s.enabled, i)
		}
	}
	s.one = make([]*fengine.Composer, len(s.enabled))
	s.regionMaps = make([][]int32, len(s.enabled))
	s.influences = make([][]uint8, len(s.enabled))
	s.extracted = make([]bool, len(s.enabled))
	s.features.byKey = make(map[string]fengine.Feature)
	entries := composer.Entries()
	for k, index := range s.enabled {
		if k < len(entries) {
			s.features.byKey[geometryKey(artifact.Stack[index])] = entries[k].Feature
		}
	}
	log.Printf("%d layers: facts are extracted per layer on first use", len(s.enabled))
	return s, nil
}

// baseHeight returns the height at p before the feature modifier: from the
// native erosion domain when the height attribute is a domain field, otherwise
// the smoothed world attribute. A domain surface-height field is used fully
// inside the dense domain (land, shoreline, and coast buffer) and blends
// smoothly into the pre-erosion elevation over the outer edge of the sparse
// ocean cover.
func (s *server) baseHeight(p [3]float64) (float64, bool) {
	if s.domainSampler != nil {
		if values, ok := s.domainFields[s.heightAttr]; ok {
			domainVal, ok := s.domainSampler.Value(values, p)
			if !ok {
				return 0, false
			}
			if !isDomainSurfaceField(s.heightAttr) {
				return domainVal, true
			}
			w := s.domainBlendWeight(p)
			if w >= 1 {
				return domainVal, true
			}
			pre, ok := layers.SmoothScalar(s.env, p, yaee.AttrElevation)
			if !ok {
				return domainVal, true
			}
			return pre + w*(domainVal-pre), true
		}
	}
	return layers.SmoothScalar(s.env, p, s.heightAttr)
}

// domainBlendWeight returns how much of the erosion domain surface applies at
// p: 1 inside the dense domain (land, shoreline, coast buffer), 0 in the
// sparse far-ocean cover, and a barycentric blend in between.
func (s *server) domainBlendWeight(p [3]float64) float64 {
	if s.domainSampler == nil || len(s.domainMask) == 0 {
		return 1
	}
	w, ok := s.domainSampler.Value(s.domainMask, p)
	if !ok {
		return 0
	}
	if w < 0 {
		return 0
	}
	if w > 1 {
		return 1
	}
	return w
}

// surfaceHeight returns the final height at p: baseHeight plus the composed
// feature modifier. When the domain's surface already includes the feature
// stack (erosion evaluated it as input), only the part of p that blends out to
// the pre-erosion world gets the composer again.
func (s *server) surfaceHeight(p [3]float64, query fengine.Query) (float64, bool) {
	base, ok := s.baseHeight(p)
	if !ok {
		return 0, false
	}
	scale := 1.0
	if s.domainIncludesFeatures {
		if _, ok := s.domainFields[s.heightAttr]; ok && isDomainSurfaceField(s.heightAttr) {
			scale = 1 - s.domainBlendWeight(p)
		}
	}
	if scale == 0 {
		return base, true
	}
	return base + scale*s.composer().Z(query, s.env), true
}

// isDomainSurfaceField reports whether name is a domain field that describes
// the land surface height (rather than a hydrology or erosion diagnostic).
func isDomainSurfaceField(name string) bool {
	switch name {
	case "eroded_elevation", "filled_elevation", "initial_elevation":
		return true
	}
	return false
}

// containsString reports whether items contains want.
func containsString(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

// routes returns the HTTP handler: the tile and metadata endpoints, and the
// front end for every other path.
func (s *server) routes(web string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/tile", s.handleTile)
	mux.HandleFunc("/tile/", s.handleTile)
	mux.HandleFunc("/mask", s.handleMask)
	mux.HandleFunc("/mask/", s.handleMask)
	mux.HandleFunc("/surface", s.handleSurface)
	mux.HandleFunc("/surface/", s.handleSurface)
	mux.HandleFunc("/meta", s.handleMeta)
	mux.HandleFunc("/facts", s.handleFacts)
	mux.HandleFunc("/classes", s.handleClasses)
	mux.HandleFunc("/layers", s.handleLayers)
	mux.HandleFunc("/stack", s.handleStack)
	mux.Handle("/", http.FileServer(http.Dir(web)))
	return mux
}

// meta is the JSON body of GET /meta: the constants a client needs to request
// tiles.
type meta struct {
	RadiusKm        float64         `json:"radius_km"`
	HeightAttribute string          `json:"height_attribute"`
	Attributes      []attributeInfo `json:"attributes"`
	MaxLevel        int             `json:"max_level"`
	DefaultN        int             `json:"default_n"`
	MaxN            int             `json:"max_n"`
	Surface         surfaceMeta     `json:"surface"`
}

// handleMeta serves GET /meta.
func (s *server) handleMeta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "only GET is supported", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	m := meta{
		RadiusKm:        s.radius,
		HeightAttribute: s.heightAttr,
		Attributes:      s.attributes,
		MaxLevel:        s.maxLevel,
		DefaultN:        s.defaultN,
		MaxN:            maxCells,
		Surface:         surfaceMetaFor(s.surface),
	}
	if err := json.NewEncoder(w).Encode(m); err != nil {
		log.Printf("meta: %v", err)
	}
}
