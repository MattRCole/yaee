// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import "testing"

func TestSmoothingPassesScaleWithKm(t *testing.T) {
	if got := smoothingPasses(100, 25); got != 15 {
		t.Errorf("smoothingPasses(100, 25) = %d, want 15 to keep the old behavior", got)
	}
	if got := smoothingPasses(100, 300); got != 1 {
		t.Errorf("smoothingPasses(100, 300) = %d, want 1: a 100 km width is a third of one spacing", got)
	}
	if coarse, fine := smoothingPasses(100, 100), smoothingPasses(100, 25); !(fine > coarse) {
		t.Errorf("passes %d at 25 km and %d at 100 km: finer spacing must need more passes", fine, coarse)
	}
	if got := smoothingPasses(0, 25); got != 1 {
		t.Errorf("smoothingPasses(0, 25) = %d, want 1", got)
	}
}
