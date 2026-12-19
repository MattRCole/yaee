// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine_test

import (
	"bytes"
	"context"
	"fmt"
	"math"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
	_ "github.com/maloquacious/yaee/feature-engine/layers"
)

// exampleFeature is a Feature with a fixed modifier, so the first example's
// output does not depend on the generated world.
type exampleFeature struct {
	name      string
	dz        float64
	influence float64
}

func (f exampleFeature) Name() string { return f.name }

func (f exampleFeature) Eval(fengine.Query, *fengine.Env) fengine.Modifier {
	return fengine.Modifier{DZ: f.dz, Influence: f.influence}
}

func (f exampleFeature) ScaleKm() float64 { return 0 }

func (f exampleFeature) Bounds() fengine.Cap { return fengine.WholeSphere() }

// smallWorld generates the coarse world the examples query.
func smallWorld() (*yaee.World, error) {
	cfg := yaee.DefaultConfig()
	cfg.Seed = 42
	cfg.SampleSpacing = 3000 // km: coarse, so the examples are quick
	return yaee.Generate(context.Background(), cfg)
}

// Example composes a two-layer stack at one point and reads its provenance.
func Example() {
	world, err := smallWorld()
	if err != nil {
		fmt.Println(err)
		return
	}
	env, err := fengine.NewEnv(world)
	if err != nil {
		fmt.Println(err)
		return
	}
	stack := fengine.New(
		fengine.Entry{Feature: exampleFeature{name: "uplift", dz: 2}, Weight: 1},
		fengine.Entry{Feature: exampleFeature{name: "fracture", influence: 1}, Weight: 0.5, Mode: fengine.ModeAttenuate},
	)
	q := fengine.Query{Point: fengine.Point{P: [3]float64{0, 0, 1}}}
	fmt.Printf("height: %.2f km\n", stack.Z(q, env))
	result := stack.Evaluate(q, env)
	fmt.Println("contributions:", len(result.Contributions))
	for _, c := range result.Contributions {
		fmt.Printf("  %s %.2f\n", c.Feature, c.DZ)
	}

	// Output:
	// height: 1.00 km
	// contributions: 2
	//   uplift 2.00
	//   fracture -1.00
}

// ExampleEngine packs a world and a stack into an artifact, opens it, and
// queries it through the Engine facade.
func ExampleEngine() {
	world, err := smallWorld()
	if err != nil {
		fmt.Println(err)
		return
	}
	var worldBytes bytes.Buffer
	if err := yaee.Write(&worldBytes, world); err != nil {
		fmt.Println(err)
		return
	}
	packed, err := fengine.Artifact{
		World: worldBytes.Bytes(),
		Stack: []fengine.Layer{{Type: "broad_uplift", Enabled: true, Weight: 1, Seed: 42}},
	}.Encode()
	if err != nil {
		fmt.Println(err)
		return
	}
	engine, err := fengine.Open(packed)
	if err != nil {
		fmt.Println(err)
		return
	}
	height := engine.Height(fengine.Query{Point: fengine.Point{P: [3]float64{0, 0, 1}}})
	fmt.Println("layers:", engine.Composer().Len())
	fmt.Println("height is finite:", !math.IsNaN(height) && !math.IsInf(height, 0))

	// Output:
	// layers: 1
	// height is finite: true
}
