// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestRasterCellAndCentre(t *testing.T) {
	r := NewRaster(1000, 6370)
	for _, at := range [][2]float64{{0, 0}, {45, 90}, {-30, -170}, {89.9, 179.9}, {-89.9, -179.9}} {
		cell := r.Cell(at[0], at[1])
		lat, lon := r.Centre(cell)
		if again := r.Cell(lat, lon); again != cell {
			t.Errorf("cell %d at %v,%v came back as %d", cell, lat, lon, again)
		}
	}
	if r.Cells() != r.Rows*r.Cols {
		t.Errorf("Cells = %d, want %d", r.Cells(), r.Rows*r.Cols)
	}
}

func TestRegionsRingCentreStaysOnTheRing(t *testing.T) {
	r := NewRaster(2000, 6370)
	// A band around the equator: its members' centroid cancels, so the centre
	// must fall back to a member rather than snapping to the pole.
	field := func(p [3]float64) float64 {
		if math.Abs(p[2]) < 0.2 {
			return 1
		}
		return 0
	}
	regions := Regions(r, 6370, "ring", 0.5, field)
	if len(regions) != 1 {
		t.Fatalf("got %d regions, want 1", len(regions))
	}
	if lat := regions[0].Lat; math.Abs(lat) > 45 {
		t.Errorf("centre latitude %v, want on the band, not the pole", lat)
	}
	if again := Regions(r, 6370, "ring", 0.5, field); !reflect.DeepEqual(regions, again) {
		t.Errorf("two runs differ: %+v then %+v", regions, again)
	}
}

func TestRegionsFindsBlobsAndWraps(t *testing.T) {
	r := NewRaster(2000, 6370)
	blobs := [][2]float64{{0, 0}, {0, 180}} // the second straddles the antimeridian
	field := func(p [3]float64) float64 {
		best := 0.0
		for _, b := range blobs {
			d := angleOf(p, directionAt(b[0], b[1]))
			best = max(best, math.Exp(-0.5*(d/0.3)*(d/0.3)))
		}
		return best
	}
	regions := Regions(r, 6370, "test", 0.5, field)
	if len(regions) != 2 {
		t.Fatalf("got %d regions, want 2 (a wrapped blob must be one): %+v", len(regions), regions)
	}
	for _, region := range regions {
		if region.Cells == 0 || !(region.AreaKm2 > 0) || !(region.RadiusKm > 0) {
			t.Errorf("region = %+v, want positive cells, area, and radius", region)
		}
		if region.Peak < 0.5 || region.Mean < 0.5 {
			t.Errorf("region = %+v, want peak and mean at or above the threshold", region)
		}
		if !strings.HasPrefix(region.ID, "test#") {
			t.Errorf("region ID = %q, want a test prefix", region.ID)
		}
	}
	if again := Regions(r, 6370, "test", 0.5, field); !reflect.DeepEqual(regions, again) {
		t.Errorf("two runs differ: %+v then %+v", regions, again)
	}
	if none := Regions(r, 6370, "test", 1.1, field); len(none) != 0 {
		t.Errorf("a threshold above the peak gave %d regions", len(none))
	}
}
