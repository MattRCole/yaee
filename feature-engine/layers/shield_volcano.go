// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// ShieldVolcano raises a field of broad, low-profile shield volcanoes: gentle
// convex domes with a summit pit crater, gathered in clusters where they
// overlap. It is the volcanic shield, not the craton shield - the exposed
// ancient basement of a stable continental interior - and the two are
// unrelated despite the name.
//
// It is a scenario assumption, not an inference: YAEE records no magma, melt,
// vent, or eruption, and nothing in a world evidences a volcano. Centres are
// invented from the seed and placed on oceanic crust, or on any crust when
// continental is 1. The mask is the smoothed oceanic share, so a shield fades
// to zero across a coastline over about crustFadeKm unless continental shields
// are allowed. A consumer that wants volcanic edifices must accept that assumption. It
// shapes terrain only: it does not erode, move sediment, or emit anything but a
// height modifier.
//
// Each dome is (1 - x^2)^1.5 out to its radius, x being the angular distance
// from the summit as a share of the radius. A pit crater is cut into the
// summit, its bowl (1 - u^2)^2 out to the crater radius. Overlapping shields
// take the greatest profile, never the sum, so a cluster reads as one broad
// massif of believable height instead of a stack of impossible peaks. Radii,
// heights, and crater sizes vary per centre from the seed. Nothing walks the
// sample mesh: the centres are analytic directions and the profile is
// evaluated per query.
//
// Parameters: shields (12), the number of edifices; fields (3), the clusters
// they gather in; field_radius_km (450), the radius of one cluster;
// radius_km (200), the greatest base radius; height_km (2.5), the greatest
// edifice height; crater_share (0.15), the crater radius as a share of the
// edifice radius; crater_depth_share (0.35), the crater depth as a share of
// the edifice height; continental (0), 1 to let shields also sit and build on
// continental crust; roughness (0.2), the share of the height the noise may
// add or remove; feature_size_km (200), the size of the noise features.
const ShieldVolcano = "shield_volcano"

func init() {
	fengine.Register(ShieldVolcano, newShieldVolcano)
	fengine.Describe(ShieldVolcano, fengine.FeatureInfo{
		Group:   fengine.GroupVolcanism,
		Summary: "Raises clusters of broad, low shield volcanoes with summit pit craters, on oceanic crust or, on request, any crust. This is a scenario assumption: YAEE models no magma, so the shields are plausible fiction. They are volcanic shields, not craton shields.",
		LookFor: "Very wide, very low domes - far wider than they are tall - with a small pit at each summit, gathered in overlapping clusters rather than as steep cones. By default they sit on ocean crust and fade out at a coastline; with continental on, some sit inland. Compared with arc_volcanoes they should be flatter and broader, and their clusters should merge into one massif.",
		Term:    "Shield volcano",
		Link:    "https://en.wikipedia.org/wiki/Shield_volcano",
		Params: []fengine.ParamSpec{
			{Name: "shields", Default: 12, Min: 0, Max: 64, Doc: "count; number of shield edifices"},
			{Name: "fields", Default: 3, Min: 1, Max: 16, Doc: "count; clusters the edifices gather in"},
			{Name: "field_radius_km", Default: 450, Min: 0, Max: 3000, Doc: "km; radius of one cluster"},
			{Name: "radius_km", Default: 200, Min: 20, Max: 1000, Doc: "km; greatest base radius"},
			{Name: "height_km", Default: 2.5, Min: 0, Max: 8, Doc: "km; greatest edifice height"},
			{Name: "crater_share", Default: 0.15, Min: 0, Max: 0.5, Doc: "share; crater radius as a share of the edifice radius"},
			{Name: "crater_depth_share", Default: 0.35, Min: 0, Max: 0.9, Doc: "share; crater depth as a share of the edifice height"},
			{Name: "continental", Default: 0, Min: 0, Max: 1, Doc: "0 or 1; 1 lets shields also sit and build on continental crust"},
			{Name: "roughness", Default: 0.2, Min: 0, Max: 1, Doc: "share of the height the noise may add or remove"},
			{Name: "feature_size_km", Default: 200, Min: 20, Max: 2000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// shieldCentre is one shield volcano's analytic profile.
type shieldCentre struct {
	centre [3]float64 // unit direction of the summit
	radius float64    // km, base radius
	height float64    // km, summit rise before the crater
	crater float64    // km, crater radius; 0 for none
	depth  float64    // km, crater depth
}

// shieldVolcano raises overlapping shield domes.
type shieldVolcano struct {
	extent
	shields     []shieldCentre
	continental bool      // whether shields may sit and build on continental crust
	oceanic     []float64 // per sample: smoothed oceanic share, for the coastal fade
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newShieldVolcano(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	crust := world.Attribute(yaee.AttrCrustType)
	if crust == nil || crust.Type != yaee.Uint8 || crust.Components != 1 {
		return nil, fmt.Errorf("needs the uint8 %s attribute", yaee.AttrCrustType)
	}
	count := int(math.Round(param(params, "shields", 12)))
	if count < 0 {
		return nil, fmt.Errorf("shields must be at least 0")
	}
	maxRadius := param(params, "radius_km", 200)
	if !(maxRadius > 0) {
		return nil, fmt.Errorf("radius_km must be greater than 0")
	}
	fields := int(math.Round(param(params, "fields", 3)))
	if fields < 1 {
		fields = 1
	}
	layer := &shieldVolcano{
		continental: param(params, "continental", 0) > 0.5,
		roughness:   min(1, max(0, param(params, "roughness", 0.2))),
		featureSize: max(1, param(params, "feature_size_km", 200)),
		noise:       newValueNoise(seed),
	}
	if !layer.continental {
		oceanic, err := crustShare(env, yaee.CrustOceanic)
		if err != nil {
			return nil, err
		}
		layer.oceanic = oceanic
	}
	layer.place(env, seed, count, fields,
		max(0, param(params, "field_radius_km", 450)),
		maxRadius,
		max(0, param(params, "height_km", 2.5)),
		min(0.5, max(0, param(params, "crater_share", 0.15))),
		min(0.9, max(0, param(params, "crater_depth_share", 0.35))),
		crust.Uint8s)

	// The smallest shield sets the shortest wavelength; the crater is finer
	// and is banded inside Eval.
	smallest, largest := maxRadius, 0.0
	centres := make([][3]float64, len(layer.shields))
	for i, shield := range layer.shields {
		smallest = min(smallest, shield.radius)
		largest = max(largest, shield.radius)
		centres[i] = shield.centre
	}
	layer.extent = extent{
		scaleKm: 2 * smallest,
		bounds:  capOfCentres(centres, largest/world.Config.Radius, marginRadians(world)),
	}
	return layer, nil
}

// maxPlacementAttempts bounds the tries per shield or field, so a world with
// little of the wanted crust still ends its search.
const maxPlacementAttempts = 64

// place fills the shield list: field centres on allowed crust, then shields
// scattered around each field. A shield is kept only when it lies on allowed
// crust and is not heaped on one already kept: two centres closer than half
// their combined radius would read as one dome.
func (s *shieldVolcano) place(env *fengine.Env, seed uint64, count, fields int, fieldRadius, maxRadius, maxHeight, craterShare, depthShare float64, crust []uint8) {
	world := env.World
	radius := world.Config.Radius
	if count <= 0 {
		return
	}
	fields = min(fields, count)
	minFieldAngle := fieldRadius / radius
	fieldCentres := make([][3]float64, 0, fields)
	for attempt := 0; len(fieldCentres) < fields && attempt < maxPlacementAttempts*fields; attempt++ {
		sample := env.NearestSample(uniformPoint(seed, attempt))
		if sample < 0 || sample >= len(crust) || !s.allows(crust[sample]) {
			continue
		}
		centre := world.Positions[sample]
		far := true
		for _, other := range fieldCentres {
			if angleBetween(centre, other) < minFieldAngle {
				far = false
				break
			}
		}
		if far {
			fieldCentres = append(fieldCentres, centre)
		}
	}
	if len(fieldCentres) == 0 {
		return
	}
	for i := 0; i < count; i++ {
		field := fieldCentres[i%len(fieldCentres)]
		e1, e2 := tangentBasis(field)
		for try := 0; try < maxPlacementAttempts; try++ {
			distance := fieldRadius * hash01(seed, int64(i), int64(try), 1)
			azimuth := 2 * math.Pi * hash01(seed, int64(i), int64(try), 2)
			sin, cos := math.Sincos(azimuth)
			offset := [3]float64{
				cos*e1[0] + sin*e2[0],
				cos*e1[1] + sin*e2[1],
				cos*e1[2] + sin*e2[2],
			}
			sample := env.NearestSample(rotateToward(field, offset, distance/radius))
			if sample < 0 || sample >= len(crust) || !s.allows(crust[sample]) {
				continue
			}
			centre := world.Positions[sample]
			r := maxRadius * (0.6 + 0.4*hash01(seed, int64(sample), 1, 0))
			h := maxHeight * (0.5 + 0.5*hash01(seed, int64(sample), 2, 0))
			tooClose := false
			for _, other := range s.shields {
				if angleBetween(centre, other.centre)*radius < 0.5*(r+other.radius) {
					tooClose = true
					break
				}
			}
			if tooClose {
				continue
			}
			s.shields = append(s.shields, shieldCentre{
				centre: centre,
				radius: r,
				height: h,
				crater: craterShare * r,
				depth:  depthShare * h,
			})
			break
		}
	}
}

// allows reports whether a shield may sit on and build over a crust class.
func (s *shieldVolcano) allows(crust uint8) bool {
	switch crust {
	case yaee.CrustOceanic:
		return true
	case yaee.CrustContinental:
		return s.continental
	}
	return false
}

// Name returns the registered type name.
func (s *shieldVolcano) Name() string { return ShieldVolcano }

// Eval returns the strongest shield profile at p, with its summit crater and a
// band-limited roughness. The crater is dropped when it is finer than the
// query spacing, so the summit reads as a plain dome instead of an aliased
// pit. It is a surface feature and ignores p.Depth.
func (s *shieldVolcano) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	if len(s.shields) == 0 {
		return fengine.Modifier{}
	}
	gate := 1.0
	if !s.continental {
		// The smoothed oceanic share fades the shield out across a coastline
		// instead of stepping at the nearest sample.
		if s.oceanic == nil {
			return fengine.Modifier{}
		}
		gate = min(1, max(0, SmoothField(env, p.P, s.oceanic)))
		if !(gate > negligible) {
			return fengine.Modifier{}
		}
	}
	radius := env.Radius()
	rise, mask := 0.0, 0.0
	for _, shield := range s.shields {
		angle := angleBetween(p.P, shield.centre)
		r := shield.radius / radius
		if !(angle < r) {
			continue
		}
		x := angle / r
		u := 1 - x*x
		profile := u * math.Sqrt(u) // (1 - x^2)^1.5: a shield's gentle flank
		h := shield.height * profile
		// The crater is the finest component: at a coarse spacing the
		// summit keeps the dome without the pit.
		if shield.crater > 0 && (p.SpacingKm <= 0 || shield.crater >= p.SpacingKm) {
			if v := angle * radius / shield.crater; v < 1 {
				bowl := 1 - v*v
				h -= shield.depth * bowl * bowl
			}
		}
		rise = max(rise, h)
		mask = max(mask, profile)
	}
	if !(mask > 0) {
		return fengine.Modifier{}
	}
	roughness := 1 + s.roughness*s.noise.at(p.P, radius, s.featureSize, p.SpacingKm)
	return fengine.Modifier{DZ: max(0, rise*roughness*gate), Influence: min(1, mask*gate)}
}
