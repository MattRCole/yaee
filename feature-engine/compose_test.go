// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import "testing"

// fakeFeature returns fixed values, to test the composer alone.
type fakeFeature struct {
	name          string
	dz, influence float64
}

func (f fakeFeature) Name() string { return f.name }

func (f fakeFeature) Eval(Point, *Env) Modifier {
	return Modifier{DZ: f.dz, Influence: f.influence}
}

func TestComposerSumsWeightedModifiers(t *testing.T) {
	a := fakeFeature{name: "a", dz: 2, influence: 1}
	b := fakeFeature{name: "b", dz: -0.5, influence: 0.5}
	c := New(Entry{Feature: a, Weight: 1}, Entry{Feature: b, Weight: 2})

	if got, want := c.Z(Point{}, nil), 1.0; got != want {
		t.Fatalf("Z = %v, want %v", got, want)
	}
	r := c.Evaluate(Point{}, nil)
	if r.Z != 1 {
		t.Fatalf("result Z = %v, want 1", r.Z)
	}
	if len(r.Contributions) != 2 {
		t.Fatalf("got %d contributions, want 2: %+v", len(r.Contributions), r.Contributions)
	}
	if c := r.Contributions[0]; c.Feature != "a" || c.Weight != 1 || c.DZ != 2 || c.Influence != 1 {
		t.Errorf("contribution 0 = %+v", c)
	}
	if c := r.Contributions[1]; c.Feature != "b" || c.Weight != 2 || c.DZ != -1 || c.Influence != 0.5 {
		t.Errorf("contribution 1 = %+v", c)
	}
}

func TestComposerOmitsInactiveContributions(t *testing.T) {
	quiet := fakeEntry{name: "quiet"}
	c := New(Entry{Feature: quiet, Weight: 1})
	if r := c.Evaluate(Point{}, nil); r.Z != 0 || len(r.Contributions) != 0 {
		t.Fatalf("quiet feature gave %+v, want no contributions", r)
	}
}

// fakeEntry is a feature with no effect.
type fakeEntry struct{ name string }

func (f fakeEntry) Name() string              { return f.name }
func (f fakeEntry) Eval(Point, *Env) Modifier { return Modifier{} }

func TestBuildRejectsUnknownType(t *testing.T) {
	if _, err := Build(nil, []Layer{{Type: "no_such_feature", Enabled: true}}); err == nil {
		t.Fatal("Build accepted an unknown feature type")
	}
}

func TestBuildSkipsDisabledLayers(t *testing.T) {
	c, err := Build(nil, []Layer{{Type: "no_such_feature", Enabled: false}})
	if err != nil {
		t.Fatalf("disabled unknown layer was checked: %v", err)
	}
	if c.Len() != 0 {
		t.Fatalf("disabled layer was added: %d entries", c.Len())
	}
}
