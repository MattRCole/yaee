// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

// Entry is one feature in a stack, with the weight the stack gives it.
type Entry struct {
	Feature Feature
	Weight  float64
}

// Composer is an ordered stack of weighted features.
//
// The stack is a height field:
//
//	Z(p) = Σ weight_i × feature_i(p).DZ
//
// Order does not change Z, but it fixes the order of contributions in
// Evaluate. A weight of 0 contributes nothing; negative weights subtract.
type Composer struct {
	entries []Entry
}

// New returns a Composer of the given entries.
func New(entries ...Entry) *Composer {
	return &Composer{entries: append([]Entry(nil), entries...)}
}

// Add appends a weighted feature to the stack.
func (c *Composer) Add(f Feature, weight float64) {
	c.entries = append(c.entries, Entry{Feature: f, Weight: weight})
}

// Len returns the number of features in the stack.
func (c *Composer) Len() int { return len(c.entries) }

// Z returns the summed height modifier at p, in km.
func (c *Composer) Z(p Point, env *Env) float64 {
	var z float64
	for _, e := range c.entries {
		z += e.Weight * e.Feature.Eval(p, env).DZ
	}
	return z
}

// Contribution is one feature's effect at a point.
type Contribution struct {
	// Feature is the feature's registered type name.
	Feature string

	// Weight is the stack weight the feature was given.
	Weight float64

	// DZ is the weighted height change in km: Weight × the feature's DZ.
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

// Evaluate returns the total height modifier at p and its breakdown by
// feature. Contributions whose influence and weighted DZ are both zero are
// omitted.
func (c *Composer) Evaluate(p Point, env *Env) Result {
	var r Result
	for _, e := range c.entries {
		m := e.Feature.Eval(p, env)
		dz := e.Weight * m.DZ
		r.Z += dz
		if dz == 0 && m.Influence == 0 {
			continue
		}
		r.Contributions = append(r.Contributions, Contribution{
			Feature:   e.Feature.Name(),
			Weight:    e.Weight,
			DZ:        dz,
			Influence: m.Influence,
		})
	}
	return r
}
