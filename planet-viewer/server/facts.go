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

	"github.com/maloquacious/yaee/feature-engine"
)

// factInfluenceCutoff is the least influence a sample needs to belong to a
// fact region.
const factInfluenceCutoff = 0.05

// minFactSamples is the fewest samples a region needs to be recorded.
const minFactSamples = 3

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

// extractFacts finds the connected regions of every enabled layer's influence
// over the world's samples, and keeps a sample-to-fact map per layer. A
// region's ID is its layer type and its lowest sample index, so it depends
// only on the artifact's content.
func (s *server) extractFacts() error {
	offsets, neighbours := s.env.Neighbours()
	positions := s.env.World.Positions
	n := len(positions)
	areaPerSample := 4 * math.Pi * s.radius * s.radius / float64(n)
	margin := 2 * s.env.MeanSpacingKm() / s.radius
	influence := make([]float64, n)
	dz := make([]float64, n)

	for _, layer := range s.stack {
		if !layer.Enabled {
			continue
		}
		one, err := fengine.Build(s.env, []fengine.Layer{layer})
		if err != nil {
			return err
		}
		for i, p := range positions {
			r := one.Evaluate(fengine.Query{Point: fengine.Point{P: p}}, s.env)
			dz[i] = r.Z
			influence[i] = 0
			if len(r.Contributions) > 0 {
				influence[i] = r.Contributions[0].Influence
			}
		}
		quantized := make([]uint8, n)
		for i, v := range influence {
			quantized[i] = uint8(math.Round(min(1, max(0, v)) * 255))
		}
		s.influences = append(s.influences, quantized)
		region := make([]int32, n)
		for i := range region {
			region[i] = -1
		}
		for i := range n {
			if region[i] >= 0 || influence[i] < factInfluenceCutoff {
				continue
			}
			// Flood fill one region over the sample adjacency, marking it 0
			// until it is known to be large enough.
			members := []int32{int32(i)}
			region[i] = 0
			for head := 0; head < len(members); head++ {
				j := members[head]
				for k := offsets[j]; k < offsets[j+1]; k++ {
					m := neighbours[k]
					if region[m] < 0 && influence[m] >= factInfluenceCutoff {
						region[m] = 0
						members = append(members, m)
					}
				}
			}
			if len(members) < minFactSamples {
				continue
			}
			var sum [3]float64
			lowest := members[0]
			minDZ, maxDZ, sumDZ, maxInfluence := math.Inf(1), math.Inf(-1), 0.0, 0.0
			for _, j := range members {
				p := positions[j]
				sum[0] += p[0]
				sum[1] += p[1]
				sum[2] += p[2]
				minDZ = min(minDZ, dz[j])
				maxDZ = max(maxDZ, dz[j])
				sumDZ += dz[j]
				maxInfluence = min(1, max(maxInfluence, influence[j]))
				lowest = min(lowest, j)
			}
			centre := unit(sum)
			radius := 0.0
			for _, j := range members {
				radius = max(radius, angleBetween(centre, positions[j]))
			}
			radius = min(math.Pi, radius+margin)
			count := float64(len(members))
			id := int32(len(s.facts))
			s.facts = append(s.facts, fact{
				ID:           fmt.Sprintf("%s#%d", layer.Type, lowest),
				Feature:      layer.Type,
				Lat:          math.Asin(min(1, max(-1, centre[2]))) * 180 / math.Pi,
				Lon:          math.Atan2(centre[1], centre[0]) * 180 / math.Pi,
				RadiusKm:     radius * s.radius,
				AreaKm2:      count * areaPerSample,
				DZMinKm:      minDZ,
				DZMaxKm:      maxDZ,
				DZMeanKm:     sumDZ / count,
				InfluenceMax: maxInfluence,
				cap:          fengine.Cap{Center: centre, Radius: radius},
			})
			for _, j := range members {
				region[j] = id
			}
		}
		s.regionMaps = append(s.regionMaps, region)
	}
	return nil
}

// handleFacts serves GET /facts?lat=..&lon=..: the facts whose region covers
// the point, nearest centre first.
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
	sample := s.env.NearestSample(p)
	type hit struct {
		fact  fact
		here  float64
		angle float64
	}
	hits := make([]hit, 0, 8)
	seen := make(map[int32]bool)
	for layer, regions := range s.regionMaps {
		id := regions[sample]
		if id < 0 || seen[id] {
			continue
		}
		seen[id] = true
		f := s.facts[id]
		here := 0.0
		if layer < len(s.influences) {
			here = float64(s.influences[layer][sample]) / 255
		}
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
