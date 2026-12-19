// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

// AmplitudeKm declares each layer's characteristic amplitude in km, so a
// stack entry's amplitude_km can scale it without rebuilding the feature.
// The value is the layer's own scale, not a maximum: the composer divides it
// out and multiplies the entry's amplitude back in, so an unset entry changes
// nothing (see feature-engine's AmplitudeFeature).
//
// A layer that is not listed here has no declared amplitude, and setting
// amplitude_km on it is an error rather than a silent no-op. The
// informational layers declare 0: they have no surface output.

func (a *orogenyBelt) AmplitudeKm() float64       { return a.amplitude }
func (o *oceanRidge) AmplitudeKm() float64        { return o.amplitude }
func (c *collisionBelt) AmplitudeKm() float64     { return c.amplitude }
func (r *riftRelief) AmplitudeKm() float64        { return max(r.valleyDepth, r.shoulderHeight) }
func (b *foldBelt) AmplitudeKm() float64          { return b.amplitude }
func (t *trench) AmplitudeKm() float64            { return t.depth }
func (f *forearc) AmplitudeKm() float64           { return max(f.highHeight, f.basinDepth) }
func (b *backarcBasin) AmplitudeKm() float64      { return max(b.basinDepth, b.ridgeHeight) }
func (a *arcRidge) AmplitudeKm() float64          { return a.height + a.peakHeight }
func (f *accretionaryPrism) AmplitudeKm() float64 { return f.amplitude }
func (b *broadUplift) AmplitudeKm() float64       { return b.amplitude + b.tilt }
func (o *oreSystem) AmplitudeKm() float64         { return 0 }
func (c *caveSystem) AmplitudeKm() float64        { return 0 }
