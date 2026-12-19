// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"fmt"
	"math"
)

// Raster is a latitude/longitude grid over the sphere, about one cell per a
// requested spacing. It is the mesh-free domain for derived region queries.
type Raster struct {
	// Rows and Cols are the grid's dimensions: Rows spans -90 to 90 degrees,
	// Cols spans -180 to 180 and wraps.
	Rows, Cols int

	// LatStep and LonStep are the cell sizes in degrees.
	LatStep, LonStep float64
}

// NewRaster sizes a raster from a spacing in km and the sphere's radius.
func NewRaster(spacingKm, radius float64) Raster {
	if !(spacingKm > 0) {
		spacingKm = 25
	}
	if !(radius > 0) {
		radius = 6370
	}
	cellDeg := spacingKm / radius * 180 / math.Pi
	rows := max(1, int(math.Round(180/cellDeg)))
	cols := max(1, int(math.Round(360/cellDeg)))
	return Raster{
		Rows: rows, Cols: cols,
		LatStep: 180 / float64(rows),
		LonStep: 360 / float64(cols),
	}
}

// Cells returns the number of cells.
func (r Raster) Cells() int { return r.Rows * r.Cols }

// Cell returns the index of the cell that contains a latitude and longitude.
func (r Raster) Cell(lat, lon float64) int {
	row := min(r.Rows-1, max(0, int(math.Floor((lat+90)/r.LatStep))))
	col := int(math.Floor((lon + 180) / r.LonStep))
	col = ((col % r.Cols) + r.Cols) % r.Cols
	return row*r.Cols + col
}

// Centre returns the latitude and longitude of a cell's centre.
func (r Raster) Centre(cell int) (lat, lon float64) {
	row, col := cell/r.Cols, cell%r.Cols
	return -90 + (float64(row)+0.5)*r.LatStep, -180 + (float64(col)+0.5)*r.LonStep
}

// Area returns a cell's area in km².
func (r Raster) Area(cell int, radius float64) float64 {
	row := cell / r.Cols
	lat0 := (-90 + float64(row)*r.LatStep) * math.Pi / 180
	lat1 := lat0 + r.LatStep*math.Pi/180
	return radius * radius * r.LonStep * math.Pi / 180 * (math.Sin(lat1) - math.Sin(lat0))
}

// directionAt returns the unit direction at a latitude and longitude in
// degrees: +z is north, longitude 0 is +x, and east is +y.
func directionAt(lat, lon float64) [3]float64 {
	phi, lambda := lat*math.Pi/180, lon*math.Pi/180
	c := math.Cos(phi)
	return [3]float64{c * math.Cos(lambda), c * math.Sin(lambda), math.Sin(phi)}
}

// unitVec returns v scaled to length 1, or v when it is zero.
func unitVec(v [3]float64) [3]float64 {
	length := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	if length == 0 {
		return v
	}
	return [3]float64{v[0] / length, v[1] / length, v[2] / length}
}

// angleOf returns the angle in radians between two unit vectors.
func angleOf(a, b [3]float64) float64 {
	dot := a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
	return math.Acos(min(1, max(-1, dot)))
}

// Region is one connected region of a field above a threshold.
type Region struct {
	// Class is the queried class name.
	Class string `json:"class"`
	// ID is the class and the region's lowest cell index, such as "karst#15234".
	ID string `json:"id"`
	// Lat is the region centre's latitude in degrees.
	Lat float64 `json:"lat"`
	// Lon is the region centre's longitude in degrees.
	Lon float64 `json:"lon"`
	// RadiusKm is the greatest angular span from the centre to a member cell,
	// times the sphere radius, in km.
	RadiusKm float64 `json:"radius_km"`
	// AreaKm2 is the sum of the member cells' spherical areas, in km².
	AreaKm2 float64 `json:"area_km2"`
	// Cells is the number of member cells.
	Cells int `json:"cells"`
	// Peak is the greatest field value in the region.
	Peak float64 `json:"peak"`
	// Mean is the mean field value over the member cells, not area-weighted.
	Mean float64 `json:"mean"`
}

// Regions finds the 4-connected regions of field above threshold on the
// raster, in cell-index order: the lowest cell of a region comes first.
// Longitude wraps; latitude does not. field is evaluated once per cell. A
// region's ID is the class and its lowest cell index, so it depends only on
// the input.
func Regions(r Raster, radius float64, class string, threshold float64, field func(p [3]float64) float64) []Region {
	values := make([]float64, r.Cells())
	for cell := range values {
		lat, lon := r.Centre(cell)
		values[cell] = field(directionAt(lat, lon))
	}
	return RegionsOf(r, radius, class, threshold, values)
}

// RegionsOf finds the 4-connected regions of values above threshold, like
// Regions but on a field already evaluated. values is indexed by cell; a
// short slice gives no regions.
func RegionsOf(r Raster, radius float64, class string, threshold float64, values []float64) []Region {
	n := r.Cells()
	if len(values) < n {
		return nil
	}
	region := make([]int32, n)
	for i := range region {
		region[i] = -1
	}
	regions := make([]Region, 0)
	for i := range n {
		if region[i] >= 0 || values[i] < threshold {
			continue
		}
		// Flood fill one region, marking it 0 until it is recorded.
		members := []int32{int32(i)}
		region[i] = 0
		visit := func(m int) {
			if region[m] < 0 && values[m] >= threshold {
				region[m] = 0
				members = append(members, int32(m))
			}
		}
		for head := 0; head < len(members); head++ {
			j := int(members[head])
			row, col := j/r.Cols, j%r.Cols
			if row > 0 {
				visit(j - r.Cols)
			}
			if row+1 < r.Rows {
				visit(j + r.Cols)
			}
			visit(row*r.Cols + (col+1)%r.Cols)
			if r.Cols > 1 {
				visit(row*r.Cols + (col-1+r.Cols)%r.Cols)
			}
		}
		var sum [3]float64
		lowest := members[0]
		peak, total, area := math.Inf(-1), 0.0, 0.0
		for _, j := range members {
			lat, lon := r.Centre(int(j))
			at := directionAt(lat, lon)
			sum[0] += at[0]
			sum[1] += at[1]
			sum[2] += at[2]
			peak = max(peak, values[j])
			total += values[j]
			area += r.Area(int(j), radius)
			lowest = min(lowest, j)
		}
		centre := unitVec(sum)
		if magnitude := math.Sqrt(sum[0]*sum[0] + sum[1]*sum[1] + sum[2]*sum[2]); magnitude < 0.1*float64(len(members)) {
			// A ring-like region has no meaningful centroid: use its lowest
			// member, deterministically.
			lat, lon := r.Centre(int(lowest))
			centre = directionAt(lat, lon)
		}
		span := 0.0
		for _, j := range members {
			lat, lon := r.Centre(int(j))
			span = max(span, angleOf(centre, directionAt(lat, lon)))
		}
		id := int32(len(regions))
		regions = append(regions, Region{
			Class:    class,
			ID:       fmt.Sprintf("%s#%d", class, lowest),
			Lat:      math.Asin(min(1, max(-1, centre[2]))) * 180 / math.Pi,
			Lon:      math.Atan2(centre[1], centre[0]) * 180 / math.Pi,
			RadiusKm: span * radius,
			AreaKm2:  area,
			Cells:    len(members),
			Peak:     peak,
			Mean:     total / float64(len(members)),
		})
		for _, j := range members {
			region[j] = id
		}
	}
	return regions
}
