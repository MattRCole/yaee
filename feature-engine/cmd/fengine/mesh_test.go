// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"reflect"
	"testing"
)

func TestMeshBoxGrid(t *testing.T) {
	box := meshBox{Lat0: -10, Lon0: 170, Lat1: 10, Lon1: -170}
	lats, lons := box.grid(5)
	if want := []float64{-10, -5, 0, 5, 10}; !reflect.DeepEqual(lats, want) {
		t.Errorf("lats = %v, want %v", lats, want)
	}
	// The longitude range wraps the antimeridian rather than going backwards.
	if want := []float64{170, 175, 180, 185, 190}; !reflect.DeepEqual(lons, want) {
		t.Errorf("lons = %v, want %v", lons, want)
	}

	// A step that does not divide the span ends exactly on the far edge.
	lats, _ = meshBox{Lat0: 0, Lat1: 10}.grid(3)
	if want := []float64{0, 3, 6, 9, 10}; !reflect.DeepEqual(lats, want) {
		t.Errorf("lats = %v, want %v", lats, want)
	}

	// A zero-span box is one row and one column.
	lats, lons = meshBox{Lat0: 5, Lon0: 5, Lat1: 5, Lon1: 5}.grid(1)
	if !reflect.DeepEqual(lats, []float64{5}) || !reflect.DeepEqual(lons, []float64{5}) {
		t.Errorf("point box gave %v, %v", lats, lons)
	}
}
