// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"fmt"

	"github.com/mattrcole/yaee"
)

// DomainSampler evaluates per-node values of a Domain at arbitrary unit
// directions. It is built once from a Domain's positions and triangles and is
// read-only afterwards, so it is safe for concurrent use.
type DomainSampler struct {
	locator   *yaee.Locator
	triangles [][3]int32
	nodeCount int
}

// NewDomainSampler builds a sampler over d's positions and triangles. It
// returns an error prefixed "erosion: " if d is nil, its Mesh is nil, its
// Positions or Triangles are empty, or a triangle corner is out of range.
func NewDomainSampler(d *Domain) (*DomainSampler, error) {
	if d == nil {
		return nil, fmt.Errorf("erosion: domain is nil")
	}
	if d.Mesh == nil {
		return nil, fmt.Errorf("erosion: domain mesh is nil")
	}
	if len(d.Positions) == 0 {
		return nil, fmt.Errorf("erosion: domain has no positions")
	}
	if len(d.Triangles) == 0 {
		return nil, fmt.Errorf("erosion: domain has no triangles")
	}
	triangles := make([][3]int32, len(d.Triangles))
	copy(triangles, d.Triangles)
	for ti, t := range triangles {
		for k := 0; k < 3; k++ {
			c := t[k]
			if c < 0 || int(c) >= len(d.Positions) {
				return nil, fmt.Errorf("erosion: domain triangle %d has corner %d out of range [0, %d)", ti, c, len(d.Positions))
			}
		}
	}
	source := &yaee.World{
		Config:    yaee.Config{Radius: d.RadiusKm},
		Positions: d.Positions,
		Triangles: triangles,
	}
	loc, err := yaee.NewLocator(source)
	if err != nil {
		return nil, fmt.Errorf("erosion: locate domain: %w", err)
	}
	return &DomainSampler{
		locator:   loc,
		triangles: triangles,
		nodeCount: len(d.Positions),
	}, nil
}

// Locate returns the domain triangle containing pos and the barycentric
// weights of its three corners. ok is false for an invalid direction or when
// the direction cannot be located.
func (s *DomainSampler) Locate(pos [3]float64) (triangle int, weights [3]float64, ok bool) {
	if s == nil || s.locator == nil {
		return -1, [3]float64{}, false
	}
	tri, wt := s.locator.Locate(pos[0], pos[1], pos[2])
	if tri < 0 || tri >= len(s.triangles) {
		return -1, [3]float64{}, false
	}
	return tri, wt, true
}

// Value returns the barycentric interpolation of values at pos. It reports
// false when len(values) is not the domain's node count, for an invalid
// direction, or when pos cannot be located.
func (s *DomainSampler) Value(values []float64, pos [3]float64) (float64, bool) {
	if s == nil || len(values) != s.nodeCount {
		return 0, false
	}
	tri, weights, ok := s.Locate(pos)
	if !ok {
		return 0, false
	}
	c := s.triangles[tri]
	return weights[0]*values[c[0]] + weights[1]*values[c[1]] + weights[2]*values[c[2]], true
}

// Nearest returns the index of the domain node nearest to pos, or -1 for an
// invalid direction.
func (s *DomainSampler) Nearest(pos [3]float64) int {
	if s == nil || s.locator == nil {
		return -1
	}
	return s.locator.Nearest(pos[0], pos[1], pos[2])
}
