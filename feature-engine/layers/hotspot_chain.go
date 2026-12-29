// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// HotspotChain raises a line of seamount cones from one seeded hotspot as the
// plate moves over it. It is a scenario assumption, not an inference: YAEE
// records no plume, hotspot, melt, or volcanic edifice, and nothing in a world
// evidences one. A consumer that wants such a chain must accept that the
// hotspot is invented.
//
// The source is a seeded direction snapped to an oceanic sample. The final
// plate motion at the source (PLAT, World.PlateMotions) sets the chain's
// direction and speed: stations lie every station_spacing_km along the great
// circle the plate travels, and a station's age is its distance from the
// source divided by the plate speed. Cone height and radius shrink with age,
// so the young end is the largest edifice and the old end is a line of low,
// drowned knobs. It is not a replay of the PMOT history: a plate that changed
// direction leaves a straight chain, not a bent one. It is also not erosion:
// it shapes terrain and never moves sediment.
//
// Cones are evaluated analytically from an ordered list of stations; nothing
// walks the sample mesh. Edifices are masked to the smoothed oceanic share,
// fading to zero across a coastline over about crustFadeKm, and the profile
// is (1 − x²)² up to each cone's radius, so it reaches zero with zero slope.
// The chain is not clipped where it crosses a plate boundary or a trench, and
// it does not follow a plate through a split: it is one line from one final
// plate rotation.
//
// Parameters: max_age_my (80), the age of the oldest edifice; chain_length_km
// (5000), a cap on the chain length; station_spacing_km (120), the along-track
// distance between edifices; base_radius_km (70) and base_height_km (3.5), the
// youngest edifice's size; age_scale_my (40), the age at which a cone shrinks
// to 1/e; min_scale (0.12), the floor of that shrink; roughness (0.25) and
// feature_size_km (100), the noise on the edifices.
const HotspotChain = "hotspot_chain"

func init() {
	fengine.Register(HotspotChain, newHotspotChain)
	fengine.Describe(HotspotChain, fengine.FeatureInfo{
		Group:   fengine.GroupVolcanism,
		Summary: "Leaves a chain of seamount cones from one seeded hotspot as the plate moves over it, with the oldest and smallest edifices farthest from the active end. This is a scenario assumption: YAEE records no plumes or volcanism, so the chain is plausible fiction.",
		LookFor: "A line of separate round highs with a size gradient: the largest cone at one end and progressively smaller ones along the plate's motion. The line should follow the plate's final motion direction, not a plate boundary, and it should fade out at continental crust. Old members should read as low drowned knobs, not as a continuous ridge.",
		Term:    "Hotspot track",
		Link:    "https://en.wikipedia.org/wiki/Hotspot_track",
		Params: []fengine.ParamSpec{
			{Name: "max_age_my", Default: 80, Min: 0, Max: 250, Doc: "My; age of the oldest edifice, which sets the chain length at the plate speed"},
			{Name: "chain_length_km", Default: 5000, Min: 0, Max: 20000, Doc: "km; cap on the chain length, whatever the speed and age"},
			{Name: "station_spacing_km", Default: 120, Min: 20, Max: 500, Doc: "km; along-track distance between edifice centres"},
			{Name: "base_radius_km", Default: 70, Min: 5, Max: 300, Doc: "km; basal radius of the youngest edifice"},
			{Name: "base_height_km", Default: 3.5, Min: 0, Max: 8, Doc: "km; height of the youngest edifice"},
			{Name: "age_scale_my", Default: 40, Min: 1, Max: 200, Doc: "My; age at which a cone's size falls to 1/e"},
			{Name: "min_scale", Default: 0.12, Min: 0, Max: 1, Doc: "share; floor of the age size decay, so the oldest cones stay visible"},
			{Name: "roughness", Default: 0.25, Min: 0, Max: 1, Doc: "share of the edifice height the noise may add or remove"},
			{Name: "feature_size_km", Default: 100, Min: 20, Max: 1000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// hotspotStation is one seamount edifice on the chain, ordered from the active
// hotspot outward.
type hotspotStation struct {
	centre [3]float64
	radius float64 // km, basal radius
	height float64 // km, peak height
	age    float64 // My
}

// hotspotChain raises a chain of seamount cones.
type hotspotChain struct {
	extent
	source      [3]float64       // the seeded hotspot direction
	direction   [3]float64       // unit direction of plate motion at the source
	speed       float64          // plate speed at the source, km/My
	stations    []hotspotStation // youngest first
	oceanic     []float64        // per sample: smoothed oceanic share, for the coastal fade
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newHotspotChain(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	plate := world.Attribute(yaee.AttrPlate)
	if plate == nil || plate.Type != yaee.Int32 || plate.Components != 1 {
		return nil, fmt.Errorf("needs the %s int32 attribute", yaee.AttrPlate)
	}
	crust := world.Attribute(yaee.AttrCrustType)
	if crust == nil || crust.Type != yaee.Uint8 || crust.Components != 1 {
		return nil, fmt.Errorf("needs the uint8 %s attribute", yaee.AttrCrustType)
	}
	if len(world.PlateMotions) == 0 {
		return nil, fmt.Errorf("needs the final plate motions")
	}
	spacing := param(params, "station_spacing_km", 120)
	baseRadius := param(params, "base_radius_km", 70)
	ageScale := param(params, "age_scale_my", 40)
	if !(spacing > 0) || !(baseRadius > 0) || !(ageScale > 0) {
		return nil, fmt.Errorf("station_spacing_km, base_radius_km, and age_scale_my must be greater than 0")
	}
	oceanic, err := crustShare(env, yaee.CrustOceanic)
	if err != nil {
		return nil, err
	}
	layer := &hotspotChain{
		oceanic:     oceanic,
		roughness:   param(params, "roughness", 0.25),
		featureSize: param(params, "feature_size_km", 100),
		noise:       newValueNoise(seed),
	}
	// The principal shape is the youngest cone; the smaller old cones are
	// detail that Eval bands to the query spacing.
	layer.extent.scaleKm = 2 * baseRadius

	source, ok := hotspotSource(env, seed, crust.Uint8s)
	if !ok {
		layer.extent.bounds = fengine.WholeSphere()
		return layer, nil
	}
	layer.source = source
	label := plate.Int32s[env.NearestSample(source)]
	if label < 0 || int(label) >= len(world.PlateMotions) {
		layer.extent.bounds = fengine.WholeSphere()
		return layer, nil
	}

	// The plate's final motion at the source is the chain's direction and
	// speed. Older edifices sit downstream of the source: the plate carries
	// them along as it moves over the fixed hotspot.
	radius := world.Config.Radius
	velocity := plateVelocity(world.PlateMotions[label], source, radius)
	layer.speed = lengthVec(velocity)
	if !(layer.speed > 0) {
		layer.extent.bounds = fengine.WholeSphere()
		return layer, nil
	}
	layer.direction = scaleVec(velocity, 1/layer.speed)

	maxAge := max(0, param(params, "max_age_my", 80))
	chainLength := max(0, param(params, "chain_length_km", 5000))
	length := min(layer.speed*maxAge, chainLength, math.Pi*radius)
	count := int(math.Floor(length/spacing)) + 1
	baseHeight := max(0, param(params, "base_height_km", 3.5))
	minScale := min(1, max(0, param(params, "min_scale", 0.12)))

	layer.stations = make([]hotspotStation, count)
	maxRadius := 0.0
	for k := range count {
		s := float64(k) * spacing
		angle := s / radius
		sin, cos := math.Sincos(angle)
		centre := normalizeVec([3]float64{
			source[0]*cos + layer.direction[0]*sin,
			source[1]*cos + layer.direction[1]*sin,
			source[2]*cos + layer.direction[2]*sin,
		})
		scale := max(minScale, math.Exp(-(s/layer.speed)/ageScale))
		layer.stations[k] = hotspotStation{
			centre: centre,
			radius: baseRadius * scale,
			height: baseHeight * scale,
			age:    s / layer.speed,
		}
		maxRadius = max(maxRadius, layer.stations[k].radius)
	}
	centres := make([][3]float64, len(layer.stations))
	for k, st := range layer.stations {
		centres[k] = st.centre
	}
	layer.extent.bounds = capOfCentres(centres, maxRadius/radius, marginRadians(world))
	return layer, nil
}

// Name returns the registered type name.
func (h *hotspotChain) Name() string { return HotspotChain }

// Eval takes the strongest cone profile at p over the stations that the query
// spacing can show, masks it to oceanic crust, and roughens its height. A query
// outside every cone returns the zero modifier.
func (h *hotspotChain) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	if len(h.stations) == 0 {
		return fengine.Modifier{}
	}
	// The smoothed oceanic share fades the chain out across a coastline
	// instead of stepping at the nearest sample.
	gate := 1.0
	if h.oceanic != nil {
		gate = min(1, max(0, SmoothField(env, p.P, h.oceanic)))
	}
	if !(gate > negligible) {
		return fengine.Modifier{}
	}
	radius := env.Radius()
	best, rise := 0.0, 0.0
	for _, st := range h.stations {
		// Detail finer than the query spacing is left out: a cone whose
		// shortest wavelength is below it is an octave of the chain.
		if p.SpacingKm > 0 && st.radius < p.SpacingKm {
			continue
		}
		angle := angleBetween(p.P, st.centre)
		r := st.radius / radius
		if !(angle < r) {
			continue
		}
		x := angle / r
		profile := (1 - x*x) * (1 - x*x)
		if profile > best {
			best, rise = profile, st.height*profile
		}
	}
	if !(best > 0) {
		return fengine.Modifier{}
	}
	dz := rise * (1 + h.roughness*h.noise.at(p.P, radius, h.featureSize, p.SpacingKm)) * gate
	return fengine.Modifier{DZ: max(0, dz), Influence: min(1, best*gate)}
}

// hotspotSource returns a seeded direction on oceanic crust, or false when the
// world has none. Seeded points are snapped to the nearest sample; if none of
// them lands on ocean, a hashed oceanic sample is used, so the choice is
// deterministic either way.
func hotspotSource(env *fengine.Env, seed uint64, crust []uint8) ([3]float64, bool) {
	for attempt := 0; attempt < 32; attempt++ {
		p := uniformPoint(seed, attempt)
		s := env.NearestSample(p)
		if s >= 0 && s < len(crust) && crust[s] == yaee.CrustOceanic {
			return env.World.Positions[s], true
		}
	}
	count := 0
	for _, c := range crust {
		if c == yaee.CrustOceanic {
			count++
		}
	}
	if count == 0 {
		return [3]float64{}, false
	}
	pick := int(hash01(seed, 0, 1, 0) * float64(count))
	for i, c := range crust {
		if c != yaee.CrustOceanic {
			continue
		}
		if pick == 0 {
			return env.World.Positions[i], true
		}
		pick--
	}
	return [3]float64{}, false
}
