// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"context"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// coverageCutoff is the least influence a sample needs to count as covered.
const coverageCutoff = 0.05

// TestCoverageDeclarations checks that every registered layer declares its
// expected coverage and that its measured share on a standard small world is
// inside the declaration. A new layer without a Coverage method fails here.
func TestCoverageDeclarations(t *testing.T) {
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = 300
	cfg.Plates = 4
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range fengine.Types() {
		composer, err := fengine.Build(env, []fengine.Layer{{Type: name, Enabled: true, Weight: 1, Seed: 5}})
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		entries := composer.Entries()
		if len(entries) != 1 {
			t.Errorf("%s built %d entries", name, len(entries))
			continue
		}
		declared, ok := entries[0].Feature.(fengine.CoverageFeature)
		if !ok {
			t.Errorf("%s does not declare its coverage", name)
			continue
		}
		least, greatest := declared.Coverage()
		if least < 0 || greatest > 1 || least > greatest {
			t.Errorf("%s declares [%v, %v], want 0 <= min <= max <= 1", name, least, greatest)
		}
		covered := 0
		for _, p := range w.Positions {
			r := composer.Evaluate(query(p), env)
			if len(r.Contributions) > 0 && r.Contributions[0].Influence >= coverageCutoff {
				covered++
			}
		}
		share := float64(covered) / float64(len(w.Positions))
		if share < least || share > greatest {
			t.Errorf("%s covers %.3f of the sphere, outside its declared [%v, %v]", name, share, least, greatest)
		}
	}
}
