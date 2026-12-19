// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

// Coverage declares, for every registered layer, the share of the sphere its
// influence is expected to cover: the least and greatest share where
// Influence is above the review cutoff. The bounds are intent, not measured
// values, with headroom for other worlds. A layer that swallows the sphere
// (the continental_margin failure) or silently stops acting fails the
// coverage test instead of passing review as fuzz.
//
// A bound of [0, 0] means the layer never affects the surface: the
// informational layers.
//
// A minimum stays 0 where the standard world may simply not trigger the layer
// (no collision, no hotspot landing on a sample). Where it does reliably act,
// the minimum is about half the measured share, so a layer that silently
// stops acting fails instead of passing.

func (a *orogenyBelt) Coverage() (min, max float64)        { return 0, 0.2 }
func (o *oceanRidge) Coverage() (min, max float64)         { return 0.1, 0.8 }
func (c *collisionBelt) Coverage() (min, max float64)      { return 0, 0.2 }
func (r *riftRelief) Coverage() (min, max float64)         { return 0.1, 0.8 }
func (a *arcVolcanoes) Coverage() (min, max float64)       { return 0, 0.1 }
func (f *floodBasalt) Coverage() (min, max float64)        { return 0, 0.1 }
func (t *transformFabric) Coverage() (min, max float64)    { return 0.1, 0.8 }
func (i *intracratonicBasin) Coverage() (min, max float64) { return 0, 0.2 }
func (t *trench) Coverage() (min, max float64)             { return 0, 0.15 }
func (f *forearc) Coverage() (min, max float64)            { return 0.005, 0.2 }
func (b *foldBelt) Coverage() (min, max float64)           { return 0.005, 0.4 }
func (a *arcRidge) Coverage() (min, max float64)           { return 0.005, 0.2 }
func (f *accretionaryPrism) Coverage() (min, max float64)  { return 0.005, 0.2 }
func (b *backarcBasin) Coverage() (min, max float64)       { return 0.005, 0.3 }
func (h *hotspotChain) Coverage() (min, max float64)       { return 0, 0.1 }
func (f *forelandBasin) Coverage() (min, max float64)      { return 0, 0.2 }
func (b *broadUplift) Coverage() (min, max float64)        { return 0.3, 1 }
func (f *fissureVolcanism) Coverage() (min, max float64)   { return 0.005, 0.3 }
func (s *shieldVolcano) Coverage() (min, max float64)      { return 0, 0.05 }
func (c *caldera) Coverage() (min, max float64)            { return 0, 0.05 }
func (f *faultScarp) Coverage() (min, max float64)         { return 0, 0.1 }
func (o *oreSystem) Coverage() (min, max float64)          { return 0, 0 }
func (c *caveSystem) Coverage() (min, max float64)         { return 0, 0 }
