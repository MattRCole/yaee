// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"os"
	"testing"

	"github.com/maloquacious/yaee"
)

// exampleWorld reads the small example world of the parent module.
func exampleWorld(t *testing.T) *yaee.World {
	t.Helper()
	f, err := os.Open("../testdata/example.yaee")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w, err := yaee.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestEnvCachesSharedContext(t *testing.T) {
	env, err := NewEnv(exampleWorld(t))
	if err != nil {
		t.Fatal(err)
	}

	offsets, neighbours := env.Neighbours()
	againOffsets, againNeighbours := env.Neighbours()
	if &offsets[0] != &againOffsets[0] || &neighbours[0] != &againNeighbours[0] {
		t.Error("Neighbours was recomputed instead of cached")
	}
	for _, tri := range env.World.Triangles {
		for e := range 3 {
			a, b := tri[e], tri[(e+1)%3]
			found := false
			for k := offsets[a]; k < offsets[a+1]; k++ {
				if neighbours[k] == b {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("edge %d-%d is missing from the adjacency", a, b)
			}
		}
	}

	spacing := env.MeanSpacingKm()
	if !(spacing > 0) || spacing != env.MeanSpacingKm() {
		t.Errorf("MeanSpacingKm = %v, then %v", spacing, env.MeanSpacingKm())
	}

	ocean := env.OceanDistances()
	againOcean := env.OceanDistances()
	if len(ocean) != len(againOcean) {
		t.Fatalf("OceanDistances gave %d then %d samples", len(ocean), len(againOcean))
	}
	if len(ocean) > 0 && &ocean[0] != &againOcean[0] {
		t.Error("OceanDistances was recomputed instead of cached")
	}
}
