// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"fmt"
	"math"
)

// Mode is how a stack entry combines its feature with the value so far.
type Mode uint8

const (
	// ModeAdd adds the weighted modifier: z += weight × DZ. It is the zero
	// value and the default.
	ModeAdd Mode = iota

	// ModeAttenuate scales the value so far by 1 − weight × Influence,
	// clamped to [0, 1]: z *= factor. It cuts down what earlier entries
	// built, such as a fracture splitting an uplifted border, without
	// knowing their amplitude.
	ModeAttenuate
)

// String returns the mode's name, "add" or "attenuate".
func (m Mode) String() string {
	if m == ModeAttenuate {
		return "attenuate"
	}
	return "add"
}

// MarshalText makes a Mode a JSON string.
func (m Mode) MarshalText() ([]byte, error) { return []byte(m.String()), nil }

// UnmarshalText reads a mode name; "" is add.
func (m *Mode) UnmarshalText(text []byte) error {
	mode, err := ParseMode(string(text))
	if err != nil {
		return err
	}
	*m = mode
	return nil
}

// ParseMode returns the mode named s: "" and "add" are ModeAdd, "attenuate"
// is ModeAttenuate. Any other name is an error wrapping ErrUnknownMode.
func ParseMode(s string) (Mode, error) {
	switch s {
	case "", "add":
		return ModeAdd, nil
	case "attenuate":
		return ModeAttenuate, nil
	default:
		return ModeAdd, fmt.Errorf("%w %q; modes are add and attenuate", ErrUnknownMode, s)
	}
}

// Entry is one feature in a stack, with the weight and mode the stack gives it.
type Entry struct {
	// Feature is the built feature.
	Feature Feature

	// Weight multiplies the feature's modifier: 0 contributes nothing and a
	// negative value subtracts under ModeAdd.
	Weight float64

	// Mode is how the entry combines with the value so far.
	Mode Mode

	// Scale maps the feature's own amplitude to the layer's amplitude_km: 1
	// keeps it. The composer applies it to add entries only.
	Scale float64
}

// Composer is an ordered stack of weighted features.
//
// Entries are applied in stack order. An Add entry contributes
// weight × scale × DZ to the running value, where scale maps the feature's own
// amplitude to the entry's; an Attenuate entry multiplies it by
// 1 − weight × Influence. Order therefore changes the result once a stack
// mixes the two modes.
type Composer struct {
	entries []Entry
}

// New returns a Composer of the given entries.
func New(entries ...Entry) *Composer {
	return &Composer{entries: append([]Entry(nil), entries...)}
}

// Add appends a feature that adds its weighted modifier.
func (c *Composer) Add(f Feature, weight float64) {
	c.AddEntry(Entry{Feature: f, Weight: weight})
}

// AddEntry appends one entry to the stack.
func (c *Composer) AddEntry(e Entry) {
	c.entries = append(c.entries, e)
}

// Len returns the number of features in the stack.
func (c *Composer) Len() int { return len(c.entries) }

// Entries returns the stack's entries in order, so a caller can rebuild a
// composer from the features it already has.
func (c *Composer) Entries() []Entry {
	return append([]Entry(nil), c.entries...)
}

// MaskOf returns a one-entry composer for the named feature type, sharing the
// stack's feature instance, or nil when the stack has no such layer. It is for
// evaluating one layer's mask without constructing the feature again.
func (c *Composer) MaskOf(name string) *Composer {
	for _, e := range c.entries {
		if e.Feature.Name() == name {
			return &Composer{entries: []Entry{{Feature: e.Feature, Weight: 1}}}
		}
	}
	return nil
}

// inBand reports whether a feature has detail at the spacing: its shortest
// wavelength is at least twice the spacing. A spacing of 0, or a ScaleKm of
// 0, includes everything.
func inBand(f Feature, spacingKm float64) bool {
	if !(spacingKm > 0) {
		return true
	}
	s := f.ScaleKm()
	return !(s > 0) || s >= 2*spacingKm
}

// apply combines one modifier with z as the mode says.
func apply(mode Mode, weight, scale float64, m Modifier, z float64) float64 {
	if mode == ModeAttenuate {
		factor := 1 - weight*m.Influence
		return z * min(1, max(0, factor))
	}
	if scale == 0 {
		scale = 1
	}
	return z + weight*scale*m.DZ
}

// evaluate reports whether entry e takes part in a query at q.
func (e Entry) evaluate(q Query) bool {
	return inBand(e.Feature, q.SpacingKm) && e.Feature.Bounds().Contains(q.P)
}

// Z returns the composed height modifier at q, in km.
func (c *Composer) Z(q Query, env *Env) float64 {
	var z float64
	for _, e := range c.entries {
		if !e.evaluate(q) {
			continue
		}
		z = apply(e.Mode, e.Weight, e.Scale, e.Feature.Eval(q, env), z)
	}
	return z
}

// Contribution is one feature's effect at a point.
type Contribution struct {
	// Index is the entry's place in the stack, even when other entries did
	// not act.
	Index int

	// Feature is the feature's registered type name.
	Feature string

	// Weight is the stack weight the feature was given.
	Weight float64

	// Mode is how the entry was combined.
	Mode Mode

	// Scale maps the feature's own amplitude to the entry's amplitude. It is
	// 1 when the entry sets no amplitude or the feature declares none.
	Scale float64

	// DZ is the change the entry made to Z, in km: Weight × the feature's DZ
	// for Add, or the scaled change for Attenuate. It is the applied delta,
	// not the feature's raw modifier.
	DZ float64

	// Influence is the feature's mask strength, from 0 to 1.
	Influence float64
}

// Result is the evaluation at one point.
type Result struct {
	// Z is the total height modifier in km, the sum of the contributions.
	Z float64

	// Contributions holds the non-zero contributions, in stack order. It
	// is the provenance of Z: each entry names the feature that caused it.
	Contributions []Contribution
}

// Evaluate returns the total height modifier at q and its breakdown by
// feature. Contributions whose change and influence are both zero are
// omitted.
func (c *Composer) Evaluate(q Query, env *Env) Result {
	var r Result
	for at, e := range c.entries {
		if !e.evaluate(q) {
			continue
		}
		m := e.Feature.Eval(q, env)
		before := r.Z
		r.Z = apply(e.Mode, e.Weight, e.Scale, m, r.Z)
		dz := r.Z - before
		if dz == 0 && m.Influence == 0 {
			continue
		}
		r.Contributions = append(r.Contributions, Contribution{
			Index:     at,
			Feature:   e.Feature.Name(),
			Weight:    e.Weight,
			Mode:      e.Mode,
			Scale:     e.Scale,
			DZ:        dz,
			Influence: m.Influence,
		})
	}
	return r
}

// angleBetween returns the angle between two unit vectors in radians.
func angleBetween(a, b [3]float64) float64 {
	dot := a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
	return math.Acos(min(1, max(-1, dot)))
}
