// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine_test

import (
	"bytes"
	"errors"
	"math"
	"sync"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
	_ "github.com/maloquacious/yaee/feature-engine/layers"
)

// packedEngine packs a small world with a cave and ore stack and opens it.
func packedEngine(t *testing.T) *fengine.Engine {
	t.Helper()
	world, err := smallWorld()
	if err != nil {
		t.Fatal(err)
	}
	var worldBytes bytes.Buffer
	if err := yaee.Write(&worldBytes, world); err != nil {
		t.Fatal(err)
	}
	packed, err := fengine.Artifact{
		World: worldBytes.Bytes(),
		Stack: []fengine.Layer{
			{Type: "ore_system", Enabled: true, Weight: 1, Seed: 43},
			{Type: "cave_system", Enabled: true, Weight: 1, Seed: 44},
		},
	}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	engine, err := fengine.Open(packed)
	if err != nil {
		t.Fatal(err)
	}
	return engine
}

func TestEngineQueries(t *testing.T) {
	engine := packedEngine(t)
	q := fengine.Query{Point: fengine.Point{P: [3]float64{0, 0, 1}}}

	height := engine.Height(q)
	if math.IsNaN(height) || math.IsInf(height, 0) {
		t.Errorf("height is %v, want finite", height)
	}
	report := engine.Info(q)
	if len(report.Infos) == 0 {
		t.Error("no oracle records")
	}
	classes := engine.Classes()
	if len(classes) == 0 {
		t.Error("no classes")
	}
	seen := make(map[string]bool, len(classes))
	for _, name := range classes {
		if seen[name] {
			t.Errorf("class %q repeats", name)
		}
		seen[name] = true
	}
	regions := engine.Regions("karst", 0, 2000, 0)
	if regions == nil {
		t.Error("regions is nil, want an empty or non-empty slice")
	}
	for i, region := range regions {
		if region.Cells <= 0 {
			t.Errorf("region %d has %d cells", i, region.Cells)
		}
		if i > 0 && region.ID < regions[i-1].ID {
			t.Errorf("region %d (%s) is out of order", i, region.ID)
		}
	}
}

// TestEngineConcurrentQueries checks that one Engine answers the same from many
// goroutines.
func TestEngineConcurrentQueries(t *testing.T) {
	engine := packedEngine(t)
	q := fengine.Query{Point: fengine.Point{P: [3]float64{0.5, 0.5, 0.7071}}, SpacingKm: 500}
	want := engine.Info(q)

	const workers = 8
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got := engine.Info(q)
			if len(got.Infos) != len(want.Infos) {
				errs <- errors.New("concurrent query returned a different record count")
				return
			}
			for i := range got.Infos {
				if got.Infos[i].Class != want.Infos[i].Class || got.Infos[i].Value != want.Infos[i].Value {
					errs <- errors.New("concurrent query returned different records")
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestOpenRejectsGarbage(t *testing.T) {
	_, err := fengine.Open([]byte("not an artifact"))
	if !errors.Is(err, fengine.ErrNotArtifact) {
		t.Errorf("error %v does not wrap ErrNotArtifact", err)
	}
}
