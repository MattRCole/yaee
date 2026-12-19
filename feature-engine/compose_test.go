// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import "testing"

// fakeFeature returns fixed values, to test the composer alone. When evals is
// set, Eval counts its calls through it.
type fakeFeature struct {
	name          string
	dz, influence float64
	scaleKm       float64
	bounds        Cap
	evals         *int
}

func (f fakeFeature) Name() string { return f.name }

func (f fakeFeature) Eval(Query, *Env) Modifier {
	if f.evals != nil {
		*f.evals = *f.evals + 1
	}
	return Modifier{DZ: f.dz, Influence: f.influence}
}

func (f fakeFeature) ScaleKm() float64 { return f.scaleKm }

func (f fakeFeature) Bounds() Cap {
	if f.bounds == (Cap{}) {
		return WholeSphere()
	}
	return f.bounds
}

func TestComposerSumsWeightedModifiers(t *testing.T) {
	a := fakeFeature{name: "a", dz: 2, influence: 1}
	b := fakeFeature{name: "b", dz: -0.5, influence: 0.5}
	c := New(Entry{Feature: a, Weight: 1}, Entry{Feature: b, Weight: 2})

	if got, want := c.Z(Query{}, nil), 1.0; got != want {
		t.Fatalf("Z = %v, want %v", got, want)
	}
	r := c.Evaluate(Query{}, nil)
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
	if r := c.Evaluate(Query{}, nil); r.Z != 0 || len(r.Contributions) != 0 {
		t.Fatalf("quiet feature gave %+v, want no contributions", r)
	}
}

// fakeEntry is a feature with no effect.
type fakeEntry struct{ name string }

func (f fakeEntry) Name() string              { return f.name }
func (f fakeEntry) Eval(Query, *Env) Modifier { return Modifier{} }
func (f fakeEntry) ScaleKm() float64          { return 0 }
func (f fakeEntry) Bounds() Cap               { return WholeSphere() }

func TestComposerBandsOutFineFeatures(t *testing.T) {
	fine := fakeFeature{name: "fine", dz: 1, scaleKm: 100}
	c := New(Entry{Feature: fine, Weight: 1})
	if got := c.Z(Query{SpacingKm: 100}, nil); got != 0 {
		t.Fatalf("a 100 km feature at 100 km spacing gave %v, want 0", got)
	}
	if got := c.Z(Query{SpacingKm: 40}, nil); got != 1 {
		t.Fatalf("a 100 km feature at 40 km spacing gave %v, want 1", got)
	}
	if got := c.Z(Query{}, nil); got != 1 {
		t.Fatalf("a finest query gave %v, want 1", got)
	}
}

func TestComposerAttenuatesInOrder(t *testing.T) {
	up := fakeFeature{name: "up", dz: 2, influence: 1}
	cut := fakeFeature{name: "cut", influence: 1}
	c := New(
		Entry{Feature: up, Weight: 1},
		Entry{Feature: cut, Weight: 0.5, Mode: ModeAttenuate},
	)
	if got := c.Z(Query{}, nil); got != 1 {
		t.Fatalf("Z = %v, want 1", got)
	}
	r := c.Evaluate(Query{}, nil)
	if len(r.Contributions) != 2 {
		t.Fatalf("got %d contributions, want 2", len(r.Contributions))
	}
	if got := r.Contributions[1]; got.DZ != -1 || got.Mode != ModeAttenuate {
		t.Fatalf("attenuation contribution = %+v", got)
	}
	reversed := New(
		Entry{Feature: cut, Weight: 0.5, Mode: ModeAttenuate},
		Entry{Feature: up, Weight: 1},
	)
	if got := reversed.Z(Query{}, nil); got != 2 {
		t.Fatalf("reversed Z = %v, want 2", got)
	}
}

func TestComposerRespectsBounds(t *testing.T) {
	local := fakeFeature{name: "local", dz: 1, bounds: Cap{Center: [3]float64{1, 0, 0}, Radius: 0.5}}
	c := New(Entry{Feature: local, Weight: 1})
	if got := c.Z(Query{Point: Point{P: [3]float64{0, 1, 0}}}, nil); got != 0 {
		t.Fatalf("a point outside the cap gave %v, want 0", got)
	}
	if got := c.Z(Query{Point: Point{P: [3]float64{1, 0, 0}}}, nil); got != 1 {
		t.Fatalf("a point inside the cap gave %v, want 1", got)
	}
}

func TestComposerSkipsWithoutEvaluating(t *testing.T) {
	calls := 0
	feature := fakeFeature{
		name: "local", dz: 1, scaleKm: 100,
		bounds: Cap{Center: [3]float64{1, 0, 0}, Radius: 0.5},
		evals:  &calls,
	}
	c := New(Entry{Feature: feature, Weight: 1})
	c.Z(Query{SpacingKm: 100}, nil) // out of band: 100 < 2 × 100
	if calls != 0 {
		t.Fatalf("an out-of-band feature was evaluated %d times", calls)
	}
	c.Z(Query{Point: Point{P: [3]float64{0, 1, 0}}}, nil) // out of bounds
	if calls != 0 {
		t.Fatalf("an out-of-bounds feature was evaluated %d times", calls)
	}
	c.Z(Query{Point: Point{P: [3]float64{1, 0, 0}}}, nil) // in band and bounds
	if calls != 1 {
		t.Fatalf("an included feature was evaluated %d times, want 1", calls)
	}
}

func TestParseMode(t *testing.T) {
	for _, s := range []string{"", "add"} {
		if m, err := ParseMode(s); err != nil || m != ModeAdd {
			t.Errorf("ParseMode(%q) = %v, %v; want add", s, m, err)
		}
	}
	if m, err := ParseMode("attenuate"); err != nil || m != ModeAttenuate {
		t.Errorf("ParseMode(attenuate) = %v, %v", m, err)
	}
	if _, err := ParseMode("reset"); err == nil {
		t.Error("ParseMode accepted an unknown mode")
	}
}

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

// amplitudeFeature is a fakeFeature with a declared amplitude.
type amplitudeFeature struct {
	fakeFeature
	amplitude float64
}

func (f amplitudeFeature) AmplitudeKm() float64 { return f.amplitude }

func TestEntryForScalesTheAmplitude(t *testing.T) {
	feature := amplitudeFeature{fakeFeature: fakeFeature{name: "a", dz: 2}, amplitude: 2}
	plain, err := EntryFor(Layer{Type: "a", Weight: 1}, feature)
	if err != nil || plain.Scale != 1 {
		t.Fatalf("unset amplitude gave %+v, %v; want scale 1", plain, err)
	}
	scaled, err := EntryFor(Layer{Type: "a", Weight: 1, AmplitudeKm: 4}, feature)
	if err != nil || scaled.Scale != 2 {
		t.Fatalf("amplitude 4 of 2 gave %+v, %v; want scale 2", scaled, err)
	}
	if got := New(scaled).Z(Query{}, nil); got != 4 {
		t.Fatalf("Z = %v, want 4", got)
	}
	if _, err := EntryFor(Layer{Type: "b", AmplitudeKm: 4}, fakeEntry{name: "b"}); err == nil {
		t.Fatal("EntryFor accepted an amplitude on a feature that declares none")
	}
}
