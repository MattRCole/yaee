// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

// AmplitudeKm declares each layer's characteristic amplitude in km, so a
// stack entry's amplitude_km can scale it without rebuilding the feature.
// The value is the layer's own scale, not a maximum: the composer divides it
// out and multiplies the entry's amplitude back in, so an unset entry changes
// nothing (see feature-engine's AmplitudeFeature).
//
// Setting amplitude_km on a layer with no declaration is an error rather than
// a silent no-op. The informational layers declare 0: they have no surface
// output.

func (a *orogenyBelt) AmplitudeKm() float64        { return a.amplitude }
func (o *oceanRidge) AmplitudeKm() float64         { return o.amplitude }
func (c *collisionBelt) AmplitudeKm() float64      { return c.amplitude }
func (r *riftRelief) AmplitudeKm() float64         { return max(r.valleyDepth, r.shoulderHeight) }
func (b *foldBelt) AmplitudeKm() float64           { return b.amplitude }
func (t *trench) AmplitudeKm() float64             { return t.depth }
func (f *forearc) AmplitudeKm() float64            { return max(f.highHeight, f.basinDepth) }
func (b *backarcBasin) AmplitudeKm() float64       { return max(b.basinDepth, b.ridgeHeight) }
func (a *arcRidge) AmplitudeKm() float64           { return a.height + a.peakHeight }
func (f *accretionaryPrism) AmplitudeKm() float64  { return f.amplitude }
func (b *broadUplift) AmplitudeKm() float64        { return b.amplitude + b.tilt }
func (a *arcVolcanoes) AmplitudeKm() float64       { return maxOf(a.rise) }
func (f *floodBasalt) AmplitudeKm() float64        { return maxOf(f.heights) }
func (t *transformFabric) AmplitudeKm() float64    { return max(t.amplitude, t.trenchDepth) }
func (i *intracratonicBasin) AmplitudeKm() float64 { return max(maxOf(i.depths), maxOf(i.rims)) }
func (f *faultScarp) AmplitudeKm() float64         { return f.amplitude }
func (f *forelandBasin) AmplitudeKm() float64      { return f.depth }
func (f *fissureVolcanism) AmplitudeKm() float64   { return f.ridgeHeight + f.riseHeight }
func (o *oreSystem) AmplitudeKm() float64          { return 0 }
func (c *caveSystem) AmplitudeKm() float64         { return 0 }

func (h *hotspotChain) AmplitudeKm() float64 {
	best := 0.0
	for _, station := range h.stations {
		best = max(best, station.height)
	}
	return best
}

func (s *shieldVolcano) AmplitudeKm() float64 {
	best := 0.0
	for _, shield := range s.shields {
		best = max(best, shield.height)
	}
	return best
}

func (c *caldera) AmplitudeKm() float64 {
	best := 0.0
	for _, vent := range c.vents {
		best = max(best, vent.depth+vent.rise, vent.dome)
	}
	return best
}

// maxOf is the greatest value of a slice, or 0 when it is empty or all
// negative.
func maxOf(values []float64) float64 {
	best := 0.0
	for _, value := range values {
		best = max(best, value)
	}
	return best
}
