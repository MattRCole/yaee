// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"reflect"
	"testing"
)

// infoLayer is a feature that also reports fixed records, to test the oracle
// channel alone. When calls is set, Info counts its invocations through it.
type infoLayer struct {
	fakeFeature
	infos []Record
	calls *int
}

func (f infoLayer) Info(q Query, _ *Env) []Record {
	if f.calls != nil {
		*f.calls = *f.calls + 1
	}
	out := make([]Record, len(f.infos))
	copy(out, f.infos)
	for i := range out {
		out[i].DepthKm = q.Depth
	}
	return out
}

func TestKindText(t *testing.T) {
	for _, kind := range []Kind{Fact, Potential} {
		text, err := kind.MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		var back Kind
		if err := back.UnmarshalText(text); err != nil || back != kind {
			t.Errorf("%v round-tripped to %v, %v", kind, back, err)
		}
	}
	var bad Kind
	if err := bad.UnmarshalText([]byte("guess")); err == nil {
		t.Error("UnmarshalText accepted an unknown kind")
	}
}

func TestWorldInfoReportsBaseFacts(t *testing.T) {
	env, err := NewEnv(exampleWorld(t))
	if err != nil {
		t.Fatal(err)
	}
	const depth = 2.0
	report := New().Info(Query{Point: Point{P: env.World.Positions[0], Depth: depth}}, env)
	classes := make(map[string]Record)
	for _, info := range report.Infos {
		classes[info.Class] = info
	}
	for _, want := range []string{"crust_type", "plate", "elevation"} {
		info, ok := classes[want]
		if !ok {
			t.Fatalf("no %s record in %+v", want, report.Infos)
		}
		if info.Source != "world" || info.Kind != Fact || info.DepthKm != depth {
			t.Errorf("%s = %+v, want a world fact at depth %v", want, info, depth)
		}
		if len(info.Evidence) == 0 || info.Evidence[0] != "surface" {
			t.Errorf("%s evidence = %v, want surface", want, info.Evidence)
		}
	}
	if label := classes["crust_type"].Label; label != "oceanic" && label != "continental" {
		t.Errorf("crust label = %q", label)
	}
}

func TestInfoCollectsLayersInStackOrder(t *testing.T) {
	a := infoLayer{
		fakeFeature: fakeFeature{name: "a"},
		infos:       []Record{{Class: "ore", Kind: Potential, Value: 2}},
	}
	b := infoLayer{
		fakeFeature: fakeFeature{name: "b"},
		infos:       []Record{{Class: "cave", Kind: Potential, Value: -1, Source: "b-named"}},
	}
	c := New(
		Entry{Feature: a, Weight: 0, Mode: ModeAttenuate},
		Entry{Feature: b, Weight: 3},
	)
	report := c.Info(Query{}, nil)
	if len(report.Infos) != 2 {
		t.Fatalf("got %d records, want 2: %+v", len(report.Infos), report.Infos)
	}
	if got := report.Infos[0]; got.Source != "a" || got.Value != 1 {
		t.Errorf("first record = %+v, want source a and the potential clamped to 1", got)
	}
	if got := report.Infos[1]; got.Source != "b-named" || got.Value != 0 {
		t.Errorf("second record = %+v, want the given source and the potential clamped to 0", got)
	}
}

func TestInfoRespectsBandAndBounds(t *testing.T) {
	calls := 0
	feature := infoLayer{
		fakeFeature: fakeFeature{
			name: "local", scaleKm: 100,
			bounds: Cap{Center: [3]float64{1, 0, 0}, Radius: 0.5},
		},
		infos: []Record{{Class: "x"}},
		calls: &calls,
	}
	c := New(Entry{Feature: feature, Weight: 1})
	c.Info(Query{SpacingKm: 100}, nil)                       // out of band: 100 < 2 × 100
	c.Info(Query{Point: Point{P: [3]float64{0, 1, 0}}}, nil) // out of bounds
	if calls != 0 {
		t.Fatalf("an excluded feature was evaluated %d times", calls)
	}
	c.Info(Query{Point: Point{P: [3]float64{1, 0, 0}}}, nil) // in band and bounds
	if calls != 1 {
		t.Fatalf("an included feature was evaluated %d times, want 1", calls)
	}
}

func TestInfoIsDeterministic(t *testing.T) {
	env, err := NewEnv(exampleWorld(t))
	if err != nil {
		t.Fatal(err)
	}
	layer := infoLayer{
		fakeFeature: fakeFeature{name: "a"},
		infos:       []Record{{Class: "ore", Kind: Potential, Value: 0.5}},
	}
	c := New(Entry{Feature: layer, Weight: 1})
	q := Query{Point: Point{P: env.World.Positions[3], Depth: 1}}
	first, second := c.Info(q, env), c.Info(q, env)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("two runs differ: %+v then %+v", first, second)
	}
}
