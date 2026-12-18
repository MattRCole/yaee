// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"
	"sort"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// ForelandBasin sinks a broad, asymmetric depression on the continental side
// of a collision belt, with a flexural profile: deepest near the belt, then a
// gentle forebulge and a shallow back-bulge farther out, fading to zero at two
// flexural wavelengths.
//
// It is a stylized shape from world context, not a reconstruction of a basin:
// YAEE records no orogenic load, elastic thickness, subsidence history,
// sediment supply, or stratigraphy, and this layer records none either - it
// emits only a height modifier. A lake or sea in the depression belongs to the
// client's water model, not to this layer.
//
// The belt of a collision event is its centroid and convergence direction; the
// basin lies on the side away from the surviving footprint, or away from the
// orogeny mask, or on the side parameter when those cannot decide. The profile
// is the continuous-plate deflection from a line load, truncated at
// 2*pi*flexural_parameter_km. A seeded wobble warps the profile's width, its
// along-strike ends, and its depth, so the edge is not a perfect circle.
//
// Parameters: depth_km (3), flexural_parameter_km (85), half_length_factor
// (1.5), taper (0.25), events (4), max_age_my (200), side (-1), coast_fade_km
// (100), roughness (0.2), feature_size_km (300).
const ForelandBasin = "foreland_basin"

func init() {
	fengine.Register(ForelandBasin, newForelandBasin)
	fengine.Describe(ForelandBasin, fengine.FeatureInfo{
		Summary: "Sinks a broad asymmetric depression beside collision belts on the continental side, with a flexural foredeep, a gentle forebulge, and a shallow back-bulge. It is a stylized profile from collision records, not a reconstruction of a basin.",
		LookFor: "A wide one-sided low just outside a collision belt, deepest near the belt and shallowing outward through a faint low ridge before fading; irregular edges and along-strike ends rather than a circle or a symmetric crater. It should sit on continental crust, not inside the orogen, and not on oceanic crust.",
		Term:    "Foreland basin",
		Link:    "https://en.wikipedia.org/wiki/Foreland_basin",
		Params: []fengine.ParamSpec{
			{Name: "depth_km", Default: 3, Min: 0, Max: 8, Doc: "km; greatest flexural depth of the foredeep near the belt"},
			{Name: "flexural_parameter_km", Default: 85, Min: 20, Max: 300, Doc: "km; flexural parameter alpha: foredeep width and outward decay length"},
			{Name: "half_length_factor", Default: 1.5, Min: 0.5, Max: 5, Doc: "x event radius; along-strike half length, clamped to 100-2500 km"},
			{Name: "taper", Default: 0.25, Min: 0.05, Max: 0.5, Doc: "fraction of the half length over which the basin fades at its ends"},
			{Name: "events", Default: 4, Min: 0, Max: 16, Doc: "count; greatest number of collision events used, oldest first"},
			{Name: "max_age_my", Default: 200, Min: 0, Max: 500, Doc: "My; event age at which its basin has faded to nothing, 0 to never fade"},
			{Name: "side", Default: -1, Min: -1, Max: 1, Doc: "side when no footprint or orogeny mask decides: -1 or +1 along the convergence direction"},
			{Name: "coast_fade_km", Default: 100, Min: 0, Max: 500, Doc: "km; fade of the basin near a coastline, 0 to disable the smooth fade"},
			{Name: "roughness", Default: 0.2, Min: 0, Max: 1, Doc: "share of the flexural width, along-strike length, and depth the seeded wobble may change"},
			{Name: "feature_size_km", Default: 300, Min: 50, Max: 2000, Doc: "km; approximate size of the wobble features"},
		},
	})
}

// forelandBasin sinks a flexural trough beside collision belts.
type forelandBasin struct {
	extent
	events      []forelandEvent
	belt        []float64 // per sample: surviving collision influence, the orogen mask
	crust       []uint8   // per sample crust type, for the continental gate
	interior    []float64 // per sample: 0 at a coast, rising to 1 inland
	depth       float64   // km
	alpha       float64   // km, flexural parameter
	taper       float64   // along-strike fade, fraction of the half length
	roughness   float64   // share of the warp, along-strike length, and depth the noise may change
	featureSize float64   // km
	noise       valueNoise
}

// forelandEvent is one collision belt's local frame.
type forelandEvent struct {
	centre [3]float64 // unit centroid
	axis   [3]float64 // unit along-strike tangent at the centroid
	facing [3]float64 // unit tangent pointing to the basin side
	half   float64    // km, along-strike half length
	weight float64    // age weight, 0 to 1
}

func newForelandBasin(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	alpha := param(params, "flexural_parameter_km", 85)
	if !(alpha > 0) {
		return nil, fmt.Errorf("flexural_parameter_km must be greater than 0")
	}
	f := &forelandBasin{
		depth:       param(params, "depth_km", 3),
		alpha:       alpha,
		taper:       min(1, max(0.01, param(params, "taper", 0.25))),
		roughness:   min(1, max(0, param(params, "roughness", 0.2))),
		featureSize: max(1, param(params, "feature_size_km", 300)),
		noise:       newValueNoise(seed),
	}
	if crust := world.Attribute(yaee.AttrCrustType); crust != nil && crust.Type == yaee.Uint8 && crust.Components == 1 {
		f.crust = crust.Uint8s
	}
	// The orogen mask is the surviving collision footprint, as collision_belt
	// reads it: it keeps the trough off the mountain.
	f.belt = make([]float64, world.NumSamples())
	for _, event := range world.CollisionHistory {
		for _, s := range event.Samples {
			if s.Sample >= 0 && int(s.Sample) < len(f.belt) {
				f.belt[s.Sample] = max(f.belt[s.Sample], s.Influence)
			}
		}
	}
	maxAge := param(params, "max_age_my", 200)
	orogeny := orogenMask(world, maxAge)
	side := -1.0
	if param(params, "side", -1) > 0 {
		side = 1
	}
	halfFactor := param(params, "half_length_factor", 1.5)
	count := int(math.Round(param(params, "events", 4)))
	count = min(max(0, count), len(world.CollisionHistory))
	// Events are ordered by occurrence in the world, but sort explicitly so a
	// hand-built world with another order gives the same result: oldest first,
	// then largest.
	events := append([]yaee.CollisionEvent(nil), world.CollisionHistory...)
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].Time != events[j].Time {
			return events[i].Time < events[j].Time
		}
		return events[i].Area > events[j].Area
	})
	radius := world.Config.Radius
	for _, event := range events {
		if len(f.events) >= count {
			break
		}
		centre := event.Centroid
		if !(lengthVec(centre) > 0.5) {
			continue // a terrane that circles the sphere has no centre
		}
		centre = normalizeVec(centre)
		converge := tangentAt(event.ConvergenceDirection, centre)
		if lengthVec(converge) == 0 {
			// No convergence direction: the footprint's fold vectors say
			// which way the belt faces.
			var sum [3]float64
			for _, s := range event.Samples {
				sum = [3]float64{
					sum[0] + s.FoldDirection[0],
					sum[1] + s.FoldDirection[1],
					sum[2] + s.FoldDirection[2],
				}
			}
			converge = tangentAt(sum, centre)
		}
		if lengthVec(converge) == 0 {
			continue
		}
		eventRadius := event.InfluenceRadius
		if !(eventRadius > 0) {
			eventRadius = math.Sqrt(max(0, event.Area) / math.Pi)
		}
		if !(eventRadius > 0) {
			continue
		}
		weight := 1.0
		if maxAge > 0 {
			age := world.Config.Duration - event.Time
			weight = min(1, max(0, 1-age/maxAge))
		}
		if !(weight > 0) {
			continue
		}
		axis := normalizeVec(crossVec(centre, converge))
		if lengthVec(axis) == 0 {
			continue
		}
		f.events = append(f.events, forelandEvent{
			centre: centre,
			axis:   axis,
			facing: scaleVec(converge, basinSide(env, event, centre, converge, orogeny, side, eventRadius)),
			half:   min(2500, max(100, halfFactor*eventRadius)),
			weight: weight,
		})
	}
	reach := 0.0
	centres := make([][3]float64, len(f.events))
	for k, e := range f.events {
		centres[k] = e.centre
		// The flexure is truncated at 2*pi*alpha, the wobble moves it by up to
		// roughness*alpha, and the along-strike warp moves the ends by up to
		// roughness*half.
		reach = max(reach, e.half*(1+f.roughness)+2*math.Pi*alpha+f.roughness*alpha)
	}
	bounds := fengine.Cap{}
	if len(f.events) > 0 {
		bounds = capOfCentres(centres, reach/radius, marginRadians(world))
	}
	if f.crust != nil {
		coastFade := param(params, "coast_fade_km", 100)
		continent, err := continentalContext(env)
		if err != nil {
			return nil, err
		}
		coast := make([]float64, world.NumSamples())
		for i, p := range world.Positions {
			coast[i] = max(0, continent.distance(p))
		}
		f.interior = interiorWeights(coast, coastFade)
	}
	f.extent = extent{
		// The forebulge is finer and is banded inside Eval; the trough's
		// shortest significant wavelength is the flexural one.
		scaleKm: 2 * math.Pi * alpha,
		bounds:  bounds,
	}
	return f, nil
}

// Name returns the registered type name.
func (f *forelandBasin) Name() string { return ForelandBasin }

// Eval sums the flexural profiles of the belt events at p: the foredeep and
// back-bulge by their deepest value, the forebulge by its highest. It is a
// surface feature and ignores p.Depth.
func (f *forelandBasin) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	if len(f.events) == 0 {
		return fengine.Modifier{}
	}
	if f.crust != nil {
		// The nearest sample decides, so a point in the ocean is exactly
		// outside, matching the crust map the reviewer compares against.
		if crust, ok := env.Categorical(p.P, yaee.AttrCrustType); ok && crust != yaee.CrustContinental {
			return fengine.Modifier{}
		}
	}
	corners, weights := env.SampleWeights(p.P)
	land := 1.0
	if f.interior != nil {
		land = weights[0]*f.interior[corners[0]] +
			weights[1]*f.interior[corners[1]] +
			weights[2]*f.interior[corners[2]]
	}
	if !(land > 0) {
		return fengine.Modifier{}
	}
	orogen := weights[0]*f.belt[corners[0]] +
		weights[1]*f.belt[corners[1]] +
		weights[2]*f.belt[corners[2]]
	orogen = min(1, max(0, orogen))

	radius := env.Radius()
	n := f.noise.at(p.P, radius, f.featureSize, p.SpacingKm)
	warp := f.roughness * f.alpha * n
	// The forebulge is the finest part of the profile: drop it before the
	// trough at coarse levels of detail.
	dropBulge := p.SpacingKm > 0 && math.Pi*f.alpha < 2*p.SpacingKm
	var trough, bulge, influence float64
	for _, e := range f.events {
		// Signed distance from the belt's great circle, positive toward the
		// basin side, as an angle: sin(d/R) is the dot product.
		d := radius * math.Asin(min(1, max(0, dotVec(p.P, e.facing))))
		along := radius*math.Atan2(dotVec(p.P, e.axis), dotVec(p.P, e.centre)) +
			f.roughness*e.half*n
		window := smoothstep(0, 1, (e.half-math.Abs(along))/(f.taper*e.half))
		if !(window > 0) {
			continue
		}
		x := max(0, d+warp)
		w := flexureProfile(x, f.alpha)
		if dropBulge {
			w = max(0, w)
		}
		// The profile starts at the belt line, where the orogen is; a hinge
		// gives the steep proximal flank of a real foredeep.
		gate := smoothstep(0, 0.35*f.alpha, x)
		amplitude := e.weight * (1 - orogen) * land * (1 + f.roughness*n)
		z := -f.depth * w * gate * window * amplitude
		if z < 0 {
			trough = min(trough, z)
		} else {
			bulge = max(bulge, z)
		}
		influence = max(influence, gate*window*min(1, math.Abs(w))*amplitude)
	}
	dz := trough + bulge
	if dz == 0 && influence == 0 {
		return fengine.Modifier{}
	}
	return fengine.Modifier{DZ: dz, Influence: min(1, influence)}
}

// flexureProfile returns the continuous-plate deflection from a line load,
// normalised to 1 at the load: positive in the foredeep, negative under the
// forebulge, positive again under the back-bulge. It is truncated at two
// flexural wavelengths, fading the back-bulge from its second zero so the
// profile reaches zero with zero slope.
func flexureProfile(x, alpha float64) float64 {
	if !(alpha > 0) || x < 0 {
		return 0
	}
	t := x / alpha
	if t > 2*math.Pi {
		return 0
	}
	w := math.Exp(-t) * (math.Cos(t) + math.Sin(t))
	if t > 1.75*math.Pi {
		w *= 1 - smoothstep(1.75*math.Pi, 2*math.Pi, t)
	}
	return w
}

// basinSide returns +1 when the basin lies toward converge, -1 when it lies
// opposite. It is the side away from the collision footprint, then away from
// the orogeny mask, then fallback.
func basinSide(env *fengine.Env, event yaee.CollisionEvent, centre, converge [3]float64, orogeny []float64, fallback, radius float64) float64 {
	world := env.World
	var sum [3]float64
	var total float64
	for _, s := range event.Samples {
		if s.Sample < 0 || int(s.Sample) >= len(world.Positions) {
			continue
		}
		weight := max(0, s.Influence)
		for k := range 3 {
			sum[k] += weight * world.Positions[s.Sample][k]
		}
		total += weight
	}
	if total > 0 {
		// The footprint's centre of mass is on the orogen side; the basin goes
		// the other way.
		if off := dotVec(normalizeVec(sum), converge); math.Abs(off) > 0.05 {
			if off > 0 {
				return -1
			}
			return 1
		}
	}
	if orogeny != nil {
		offset := 0.5 * radius / world.Config.Radius
		plus := maskNear(env, orogeny, rotateToward(centre, converge, offset))
		minus := maskNear(env, orogeny, rotateToward(centre, converge, -offset))
		if plus != minus {
			if plus < minus {
				return 1
			}
			return -1
		}
	}
	return fallback
}

// orogenMask returns, per sample, the strength of the world's last orogeny,
// both kinds, faded by age: 1 at a fresh orogeny, 0 elsewhere. It is nil when
// the world has no orogeny attribute. A maxAge of 0 keeps full strength at any
// age.
func orogenMask(world *yaee.World, maxAge float64) []float64 {
	orogeny := world.Attribute(yaee.AttrOrogenyType)
	if orogeny == nil || orogeny.Type != yaee.Uint8 || orogeny.Components != 1 {
		return nil
	}
	age := world.Attribute(yaee.AttrOrogenyAge)
	mask := make([]float64, len(orogeny.Uint8s))
	for i, kind := range orogeny.Uint8s {
		if kind != yaee.OrogenyAndean && kind != yaee.OrogenyHimalayan {
			continue
		}
		m := 1.0
		if age != nil && age.Type == yaee.Float64 && age.Components == 1 && maxAge > 0 {
			m = max(0, 1-age.Float64s[i]/maxAge)
		}
		mask[i] = m
	}
	return mask
}

// maskNear returns the mask value at the sample nearest to p.
func maskNear(env *fengine.Env, mask []float64, p [3]float64) float64 {
	i := env.NearestSample(p)
	if i < 0 || i >= len(mask) {
		return 0
	}
	return mask[i]
}

// rotateToward returns the unit direction reached from c by moving angle
// radians along the great circle in the direction u, which is tangent at c.
func rotateToward(c, u [3]float64, angle float64) [3]float64 {
	sin, cos := math.Sincos(angle)
	return normalizeVec([3]float64{
		c[0]*cos + u[0]*sin,
		c[1]*cos + u[1]*sin,
		c[2]*cos + u[2]*sin,
	})
}

// tangentAt returns v projected onto the tangent plane at the unit direction c,
// with unit length, or zero when it has no tangential part.
func tangentAt(v, c [3]float64) [3]float64 {
	return normalizeVec(subVec(v, scaleVec(c, dotVec(v, c))))
}
