// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/maloquacious/yaee/feature-engine"
)

// factInfluenceCutoff is the least influence a raster cell needs to belong to
// a fact region.
const factInfluenceCutoff = 0.05

// minFactCells is the fewest cells a region needs to be recorded.
const minFactCells = 3

// maxFactHits is the most facts one query returns.
const maxFactHits = 20

// fact is one connected region of one layer's influence. cap is the region's
// centre and bound; it is not part of the JSON.
type fact struct {
	ID           string  `json:"id"`
	Feature      string  `json:"feature"`
	Lat          float64 `json:"lat"`
	Lon          float64 `json:"lon"`
	RadiusKm     float64 `json:"radius_km"`
	AreaKm2      float64 `json:"area_km2"`
	DZMinKm      float64 `json:"dz_min_km"`
	DZMaxKm      float64 `json:"dz_max_km"`
	DZMeanKm     float64 `json:"dz_mean_km"`
	InfluenceMax float64 `json:"influence_max"`
	// InfluenceHere is the layer's mask at the queried point, filled per
	// request; it is 0 in the stored record.
	InfluenceHere float64 `json:"influence_here"`

	cap fengine.Cap
}

// factRaster is the latitude/longitude grid that facts are extracted on: about
// one cell per mean sample spacing, so a region is resolved as finely as the
// base world without reading the sample mesh.
type factRaster struct {
	rows, cols       int
	latStep, lonStep float64 // degrees
}

// newFactRaster sizes the grid from the mean sample spacing.
func newFactRaster(env *fengine.Env, radius float64) factRaster {
	spacing := env.MeanSpacingKm()
	if !(spacing > 0) {
		spacing = 25
	}
	cellDeg := spacing / radius * 180 / math.Pi
	rows := max(1, int(math.Round(180/cellDeg)))
	cols := max(1, int(math.Round(360/cellDeg)))
	return factRaster{
		rows: rows, cols: cols,
		latStep: 180 / float64(rows),
		lonStep: 360 / float64(cols),
	}
}

// cells returns the number of cells.
func (r factRaster) cells() int { return r.rows * r.cols }

// cell returns the index of the cell that contains a direction.
func (r factRaster) cell(lat, lon float64) int {
	row := min(r.rows-1, max(0, int(math.Floor((lat+90)/r.latStep))))
	col := int(math.Floor((lon + 180) / r.lonStep))
	col = ((col % r.cols) + r.cols) % r.cols
	return row*r.cols + col
}

// centre returns the latitude and longitude of a cell's centre.
func (r factRaster) centre(cell int) (lat, lon float64) {
	row, col := cell/r.cols, cell%r.cols
	return -90 + (float64(row)+0.5)*r.latStep, -180 + (float64(col)+0.5)*r.lonStep
}

// area returns a cell's area in km².
func (r factRaster) area(cell int, radius float64) float64 {
	row := cell / r.cols
	lat0 := (-90 + float64(row)*r.latStep) * math.Pi / 180
	lat1 := lat0 + r.latStep*math.Pi/180
	return radius * radius * r.lonStep * math.Pi / 180 * (math.Sin(lat1) - math.Sin(lat0))
}

// ensureLayerFacts extracts one enabled layer's fact regions the first time
// something needs them, and keeps them. Extraction is per layer so startup is
// instant: a layer pays only when a query touches it. A region's ID is its
// layer type and its lowest cell index, so it depends only on the artifact's
// content. No sample-mesh adjacency is read.
func (s *server) ensureLayerFacts(at int) error {
	s.factsMu.Lock()
	defer s.factsMu.Unlock()
	if s.extracted[at] {
		return nil
	}
	start := time.Now()
	one := s.one[at]
	if one == nil {
		built, err := fengine.Build(s.env, []fengine.Layer{s.stack[s.enabled[at]]})
		if err != nil {
			return err
		}
		s.one[at] = built
		one = built
	}
	raster := s.raster
	n := raster.cells()
	margin := 2 * s.env.MeanSpacingKm() / s.radius
	influence := make([]float64, n)
	dz := make([]float64, n)
	for cell := range n {
		lat, lon := raster.centre(cell)
		r := one.Evaluate(fengine.Query{Point: fengine.Point{P: direction(lat, lon)}}, s.env)
		dz[cell] = r.Z
		if len(r.Contributions) > 0 {
			influence[cell] = r.Contributions[0].Influence
		}
	}
	quantized := make([]uint8, n)
	for i, v := range influence {
		quantized[i] = uint8(math.Round(min(1, max(0, v)) * 255))
	}
	region := make([]int32, n)
	regions := 0
	for i := range region {
		region[i] = -1
	}
	for i := range n {
		if region[i] >= 0 || influence[i] < factInfluenceCutoff {
			continue
		}
		// Flood fill one region over the raster, marking it 0 until it is
		// known to be large enough.
		members := []int32{int32(i)}
		region[i] = 0
		visit := func(m int) {
			if region[m] < 0 && influence[m] >= factInfluenceCutoff {
				region[m] = 0
				members = append(members, int32(m))
			}
		}
		for head := 0; head < len(members); head++ {
			j := int(members[head])
			row, col := j/raster.cols, j%raster.cols
			if row > 0 {
				visit(j - raster.cols)
			}
			if row+1 < raster.rows {
				visit(j + raster.cols)
			}
			visit(row*raster.cols + (col+1)%raster.cols)
			if raster.cols > 1 {
				visit(row*raster.cols + (col-1+raster.cols)%raster.cols)
			}
		}
		if len(members) < minFactCells {
			// A dropped region must not keep the placeholder id: a later
			// lookup in one of its cells would read another region's fact.
			for _, j := range members {
				region[j] = -1
			}
			continue
		}
		var sum [3]float64
		lowest := members[0]
		minDZ, maxDZ, sumDZ, maxInfluence, area := math.Inf(1), math.Inf(-1), 0.0, 0.0, 0.0
		for _, j := range members {
			lat, lon := raster.centre(int(j))
			p := direction(lat, lon)
			sum[0] += p[0]
			sum[1] += p[1]
			sum[2] += p[2]
			minDZ = min(minDZ, dz[j])
			maxDZ = max(maxDZ, dz[j])
			sumDZ += dz[j]
			maxInfluence = min(1, max(maxInfluence, influence[j]))
			area += raster.area(int(j), s.radius)
			lowest = min(lowest, j)
		}
		centre := unit(sum)
		radius := 0.0
		for _, j := range members {
			lat, lon := raster.centre(int(j))
			radius = max(radius, angleBetween(centre, direction(lat, lon)))
		}
		radius = min(math.Pi, radius+margin)
		count := float64(len(members))
		id := int32(len(s.facts))
		featureType := s.stack[s.enabled[at]].Type
		s.facts = append(s.facts, fact{
			ID:           fmt.Sprintf("%s#%d", featureType, lowest),
			Feature:      featureType,
			Lat:          math.Asin(min(1, max(-1, centre[2]))) * 180 / math.Pi,
			Lon:          math.Atan2(centre[1], centre[0]) * 180 / math.Pi,
			RadiusKm:     radius * s.radius,
			AreaKm2:      area,
			DZMinKm:      minDZ,
			DZMaxKm:      maxDZ,
			DZMeanKm:     sumDZ / count,
			InfluenceMax: maxInfluence,
			cap:          fengine.Cap{Center: centre, Radius: radius},
		})
		for _, j := range members {
			region[j] = id
		}
		regions++
	}
	s.influences[at] = quantized
	s.regionMaps[at] = region
	s.extracted[at] = true
	log.Printf("facts: %s: %d regions in %s", s.stack[s.enabled[at]].Type, regions, time.Since(start).Round(time.Millisecond))
	return nil
}

// handleFacts serves GET /facts?lat=..&lon=..: the facts whose region covers
// the point, strongest where the query stands first, then nearest centre. A
// layer's regions are extracted on the first query that the layer can affect.
func (s *server) handleFacts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "only GET is supported", http.StatusBadRequest)
		return
	}
	lat, lon, err := coordinate(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p := direction(lat, lon)
	cell := s.raster.cell(lat, lon)
	type hit struct {
		fact  fact
		here  float64
		angle float64
	}
	hits := make([]hit, 0, 8)
	seen := make(map[int32]bool)
	// One evaluation of the whole stack says which layers act here; only those
	// pay for region extraction.
	result := s.snapshot.Load().composer.Evaluate(fengine.Query{Point: fengine.Point{P: p}}, s.env)
	byType := make(map[string][]int, len(s.enabled))
	for at, index := range s.enabled {
		byType[s.stack[index].Type] = append(byType[s.stack[index].Type], at)
	}
	for _, contribution := range result.Contributions {
		queue := byType[contribution.Feature]
		if len(queue) == 0 {
			continue
		}
		at := queue[0]
		byType[contribution.Feature] = queue[1:]
		if contribution.Influence < factInfluenceCutoff {
			continue
		}
		if err := s.ensureLayerFacts(at); err != nil {
			log.Printf("facts: %v", err)
			http.Error(w, "extracting facts failed", http.StatusInternalServerError)
			return
		}
		id := s.regionMaps[at][cell]
		if id < 0 || seen[id] {
			continue
		}
		seen[id] = true
		f := s.facts[id]
		here := float64(s.influences[at][cell]) / 255
		f.InfluenceHere = here
		hits = append(hits, hit{fact: f, here: here, angle: angleBetween(f.cap.Center, p)})
	}
	// Strongest where the query stands first; then nearest centre.
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].here != hits[j].here {
			return hits[i].here > hits[j].here
		}
		return hits[i].angle < hits[j].angle
	})
	if len(hits) > maxFactHits {
		hits = hits[:maxFactHits]
	}
	out := make([]fact, len(hits))
	for i := range hits {
		out[i] = hits[i].fact
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(out); err != nil {
		log.Printf("facts: %v", err)
	}
}

// coordinate reads the lat and lon query parameters in degrees, defaulting to 0.
func coordinate(r *http.Request) (lat, lon float64, err error) {
	query := r.URL.Query()
	for _, v := range []struct {
		name string
		to   *float64
	}{{"lat", &lat}, {"lon", &lon}} {
		values := query[v.name]
		if len(values) == 0 {
			continue
		}
		if len(values) > 1 {
			return 0, 0, fmt.Errorf("%s must be given once", v.name)
		}
		x, err := strconv.ParseFloat(values[0], 64)
		if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
			return 0, 0, fmt.Errorf("%s must be a number, got %q", v.name, values[0])
		}
		*v.to = x
	}
	return lat, lon, nil
}

// unit returns v scaled to length 1, or v unchanged when it is zero.
func unit(v [3]float64) [3]float64 {
	length := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	if length == 0 {
		return v
	}
	return [3]float64{v[0] / length, v[1] / length, v[2] / length}
}

// angleBetween returns the angle in radians between two unit vectors.
func angleBetween(a, b [3]float64) float64 {
	dot := a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
	return math.Acos(min(1, max(-1, dot)))
}
