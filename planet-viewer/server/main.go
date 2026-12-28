// SPDX-License-Identifier: AGPL-3.0-or-later

// Command server serves mesh tiles of a yaee world over HTTP.
//
// It reads either a packed feature-engine artifact (a yaee datafile and a
// layer stack) or a plain yaee datafile, builds the world context once, and
// answers the tile and metadata endpoints of PROTOCOL.md. Every other path is
// served from the front-end directory.
//
// Usage:
//
//	server -in artifact.yaee [-height elevation] [-addr :8080] [-web ../web] [-max-level 9] [-n 64]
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
	"sync"
	"sync/atomic"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
	_ "github.com/mattrcole/yaee/feature-engine/layers"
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
	in := fs.String("in", "", "packed feature-engine artifact or yaee datafile to read (required)")
	addr := fs.String("addr", ":8080", "address to listen on")
	web := fs.String("web", "../web", "front-end directory to serve")
	maxLevel := fs.Int("max-level", 9, fmt.Sprintf("highest tile level to serve, 0 to %d", maxLevelLimit))
	cells := fs.Int("n", 64, fmt.Sprintf("default cells per side of a tile; values above %d are capped at %d", maxCells, maxCells))
	height := fs.String("height", yaee.AttrElevation, "per-sample float64 attribute to draw as height")
	fs.Parse(args)
	if *in == "" {
		return errors.New("-in is required")
	}
	if *maxLevel < 0 || *maxLevel > maxLevelLimit {
		return fmt.Errorf("-max-level must be from 0 to %d, got %d", maxLevelLimit, *maxLevel)
	}
	if *cells < 1 {
		return fmt.Errorf("-n must be at least 1, got %d", *cells)
	}
	data, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	var artifact fengine.Artifact
	if bytes.HasPrefix(data, []byte("FENG")) {
		artifact, err = fengine.Decode(data)
		if err != nil {
			return fmt.Errorf("%s: %w", *in, err)
		}
		log.Printf("artifact %s: %d layers, %d world bytes", *in, len(artifact.Stack), len(artifact.World))
	} else {
		artifact = fengine.Artifact{World: data}
		log.Printf("world %s: plain yaee datafile", *in)
	}
	s, err := newServer(artifact, *height, *maxLevel, min(*cells, maxCells))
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
// world context and feature composer. The artifact must hold a valid yaee
// datafile with a usable height attribute and a stack of registered layers.
func newServer(artifact fengine.Artifact, heightAttr string, maxLevel, defaultN int) (*server, error) {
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
	if a := world.Attribute(heightAttr); a == nil || a.Type != yaee.Float64 || a.Components != 1 || len(a.Float64s) != world.NumSamples() {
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
