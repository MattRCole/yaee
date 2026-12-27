// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// CaveSystem reports cave system potentials as oracle information. It never
// changes the surface: its Eval is zero.
//
// A cave needs a host, structure, and water. feature-engine knows the first
// two and only guesses at the third, so each class is a hard-ish gate (host,
// volcanic setting, coast and sea-level datum, fracture fabric) times a noisy
// OR of the supporting evidence, and the record says what is still missing
// downstream. It is an inference, not a cave, and not an entrance: the
// simulation module supplies climate, groundwater, erosion, and entrances.
//
// Parameters: sedimentary_host (0.6), metamorphic_host (0.3),
// boundary_reach_km (250), arc_band_km (300), shelf_band_km (300), and one
// <class>_scale (1) per class.
const CaveSystem = "cave_system"

// caveSEALevelKm is the half-thickness of the sea-level zone, km.
const caveSeaLevelKm = 0.1

// caveClass is one cave system: a depth envelope, the gate it needs, and the
// evidence that supports it.
type caveClass struct {
	name    string
	lo, hi  float64
	gate    string
	weights []evidenceWeight
	needs   []string // what downstream must still supply
}

// caveClasses are the reported systems, in output order.
var caveClasses = []caveClass{
	{
		name: "karst", lo: 0, hi: 1.5, gate: "host",
		weights: []evidenceWeight{{"folded", 0.4}, {"boundary", 0.3}, {"shelf", 0.2}, {"orogenic", 0.2}},
		needs:   []string{"needs_water", "needs_climate", "needs_groundwater", "needs_erosion"},
	},
	{
		name: "hypogene", lo: 0.2, hi: 3, gate: "host",
		weights: []evidenceWeight{{"folded", 0.3}, {"boundary", 0.4}, {"arc", 0.4}, {"collision", 0.2}},
		needs:   []string{"needs_water", "needs_groundwater", "needs_erosion"},
	},
	{
		name: "lava_tube", lo: 0, hi: 0.2, gate: "lava",
		weights: []evidenceWeight{{"arc", 0.5}, {"divergent", 0.3}, {"young_ocean", 0.3}},
		needs:   []string{"needs_erosion"},
	},
	{
		name: "sea_cave", lo: 0, hi: 0.2, gate: "sea",
		weights: []evidenceWeight{{"folded", 0.3}, {"boundary", 0.2}},
		needs:   []string{"needs_water", "needs_erosion"},
	},
	{
		name: "tectonic_fissure", lo: 0, hi: 5, gate: "fracture",
		weights: []evidenceWeight{{"convergent", 0.3}, {"divergent", 0.3}, {"collision", 0.3}},
		needs:   []string{"needs_erosion"},
	},
}

func init() {
	fengine.Register(CaveSystem, newCaveSystem)
	params := []fengine.ParamSpec{
		{Name: "sedimentary_host", Default: 0.6, Min: 0, Max: 1, Doc: "host prior for a sedimentary surface rock (a carbonate is assumed)"},
		{Name: "metamorphic_host", Default: 0.3, Min: 0, Max: 1, Doc: "host prior for a metamorphic surface rock (marble is assumed)"},
		{Name: "boundary_reach_km", Default: 250, Min: 20, Max: 2000, Doc: "km; proximity scale to a plate boundary"},
		{Name: "arc_band_km", Default: 300, Min: 50, Max: 1500, Doc: "km; half-width of the arc band behind a front"},
		{Name: "shelf_band_km", Default: 300, Min: 50, Max: 3000, Doc: "km; half-width of the coastal band"},
	}
	for _, class := range caveClasses {
		params = append(params, fengine.ParamSpec{
			Name: class.name + "_scale", Default: 1, Min: 0, Max: 4,
			Doc: "scale of the " + class.name + " potential",
		})
	}
	fengine.Describe(CaveSystem, fengine.FeatureInfo{
		Group:   fengine.GroupSubsurface,
		Summary: "Reports cave system potentials as oracle information from host, structural, and volcanic cues. It is an inference, not a cave or an entrance: climate, groundwater, erosion, and entrances come from the simulation module.",
		LookFor: "In the oracle output, not the map: this layer never changes the surface. Each class should respect its host or setting gate, and its record should name what downstream still has to supply.",
		Term:    "Cave",
		Link:    "https://en.wikipedia.org/wiki/Cave",
		Params:  params,
	})
}

// caveSystem holds the shared evidence fields.
type caveSystem struct {
	extent
	sedimentaryHost float64
	metamorphicHost float64
	boundaryReach   float64
	arcBand         float64
	shelfBand       float64
	scales          []float64
	collision       []float64
	foldMagnitude   []float64
}

func newCaveSystem(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	c := &caveSystem{
		sedimentaryHost: param(params, "sedimentary_host", 0.6),
		metamorphicHost: param(params, "metamorphic_host", 0.3),
		boundaryReach:   param(params, "boundary_reach_km", 250),
		arcBand:         param(params, "arc_band_km", 300),
		shelfBand:       param(params, "shelf_band_km", 300),
	}
	if !(c.boundaryReach > 0) || !(c.arcBand > 0) || !(c.shelfBand > 0) {
		return nil, fmt.Errorf("the reaches must be greater than 0")
	}
	c.scales = make([]float64, len(caveClasses))
	for i, class := range caveClasses {
		c.scales[i] = param(params, class.name+"_scale", 1)
	}
	n := world.NumSamples()
	c.collision = make([]float64, n)
	for _, event := range world.CollisionHistory {
		for _, sample := range event.Samples {
			if sample.Sample >= 0 && int(sample.Sample) < n {
				c.collision[sample.Sample] = max(c.collision[sample.Sample], sample.Influence)
			}
		}
	}
	c.foldMagnitude = make([]float64, n)
	if fold := world.Attribute(yaee.AttrFoldDirection); fold != nil && fold.Type == yaee.Float64 && fold.Components == 3 {
		for i := range n {
			c.foldMagnitude[i] = math.Sqrt(
				fold.Float64s[3*i]*fold.Float64s[3*i] +
					fold.Float64s[3*i+1]*fold.Float64s[3*i+1] +
					fold.Float64s[3*i+2]*fold.Float64s[3*i+2])
		}
	}
	c.extent = extent{scaleKm: 0, bounds: fengine.WholeSphere()}
	return c, nil
}

// Name returns the registered type name.
func (c *caveSystem) Name() string { return CaveSystem }

// Eval returns nothing: caves are oracle information, never shape.
func (c *caveSystem) Eval(fengine.Query, *fengine.Env) fengine.Modifier {
	return fengine.Modifier{}
}

// Classes returns the reported cave systems, in output order.
func (c *caveSystem) Classes() []string {
	names := make([]string, len(caveClasses))
	for i, class := range caveClasses {
		names[i] = class.name
	}
	return names
}

// evidenceAt evaluates the shared evidence at p.
func (c *caveSystem) evidenceAt(p fengine.Query, env *fengine.Env) map[string]float64 {
	ev := make(map[string]float64, 12)
	radius := env.Radius()
	if boundaries, err := plateBoundaryContext(env); err == nil && boundaries != nil {
		proximity := func(keep func(int) bool) float64 {
			_, km := boundaries.nearest(p.P, radius, keep)
			if math.IsInf(km, 1) {
				return 0
			}
			x := km / c.boundaryReach
			return math.Exp(-x * x)
		}
		ev["boundary"] = proximity(nil)
		ev["convergent"] = proximity(func(k int) bool { return boundaries.segments[k].normalSpeed < -oreConvergentSpeed })
		ev["divergent"] = proximity(func(k int) bool { return boundaries.segments[k].normalSpeed > oreDivergentSpeed })
	}
	if d := frontDistanceAt(env, p.P, frontOverriding); d >= 0 {
		x := (d - 0.5*c.arcBand) / (0.5 * c.arcBand)
		ev["arc"] = math.Exp(-0.5 * x * x)
	}
	if continent, err := continentalContext(env); err == nil {
		if d := continent.distance(p.P); !math.IsInf(d, 1) {
			s := max(0, 1-math.Abs(d)/c.shelfBand)
			ev["shelf"] = s * s * (3 - 2*s)
		}
	}
	if rock, ok := env.Categorical(p.P, yaee.AttrRockType); ok {
		switch rock {
		case yaee.RockIgneous:
			ev["igneous"] = 1
		case yaee.RockMetamorphic:
			ev["metamorphic"] = 1
		case yaee.RockSedimentary:
			ev["sedimentary"] = 1
		}
	}
	if orogeny := env.World.Attribute(yaee.AttrOrogenyType); orogeny != nil && orogeny.Type == yaee.Uint8 && orogeny.Components == 1 {
		if orogeny.Uint8s[env.NearestSample(p.P)] != yaee.OrogenyNone {
			ev["orogenic"] = 1
		}
	}
	if age := env.World.Attribute(yaee.AttrOceanicAge); age != nil && age.Type == yaee.Float64 && age.Components == 1 {
		ev["young_ocean"] = math.Exp(-max(0, SmoothField(env, p.P, age.Float64s)) / 60)
	}
	ev["folded"] = min(1, max(0, SmoothField(env, p.P, c.foldMagnitude))/5)
	ev["collision"] = min(1, max(0, SmoothField(env, p.P, c.collision)))
	return ev
}

// gates evaluates the per-class hard-ish gates at p.
func (c *caveSystem) gates(ev map[string]float64, q fengine.Query, env *fengine.Env) map[string]float64 {
	host := 0.0
	switch {
	case ev["sedimentary"] > 0:
		host = c.sedimentaryHost
	case ev["metamorphic"] > 0:
		host = c.metamorphicHost
	}
	return map[string]float64{
		// A carbonate or evaporite host is assumed from the coarse rock type.
		"host": host,
		// Lava tubes need basaltic rock and a volcanic setting.
		"lava": ev["igneous"] * max(ev["arc"], ev["divergent"], ev["young_ocean"]),
		// Sea caves need a coast and the sea-level datum.
		"sea": max(0, ev["shelf"]) * seaLevelZone(env, q),
		// Fissures need structure, not a host.
		"fracture": max(ev["folded"], ev["boundary"]),
	}
}

// seaLevelZone is 1 at the depth of the sea-level datum and fades over
// caveSeaLevelKm. The datum below the surface point is the elevation if it is
// below sea level; a point above sea level has no datum underground.
func seaLevelZone(env *fengine.Env, q fengine.Query) float64 {
	elevation, ok := env.Scalar(q.P, yaee.AttrElevation)
	if !ok {
		return 0
	}
	datum := max(0, -elevation)
	x := (q.Depth - datum) / caveSeaLevelKm
	return math.Exp(-0.5 * x * x)
}

// Info reports the potential of every class whose depth envelope is open and
// whose gate is not closed, in table order.
func (c *caveSystem) Info(q fengine.Query, env *fengine.Env) []fengine.Record {
	ev := c.evidenceAt(q, env)
	gates := c.gates(ev, q, env)
	band := "shallow"
	if q.Depth >= 0.3 {
		band = "mid"
	}
	if q.Depth >= 1.5 {
		band = "deep"
	}
	records := make([]fengine.Record, 0, len(caveClasses))
	for i, class := range caveClasses {
		envelope := depthEnvelope(q.Depth, class.lo, class.hi)
		gate := gates[class.gate]
		if envelope == 0 || !(gate > negligible) {
			continue
		}
		value := 0.0
		for _, term := range class.weights {
			value += (1 - value) * term.weight * ev[term.evidence]
		}
		record := fengine.Record{
			Class: class.name, Kind: fengine.Potential,
			Value:   min(1, max(0, gate*value*c.scales[i]*envelope)),
			DepthKm: q.Depth,
		}
		for _, term := range class.weights {
			if term.weight*ev[term.evidence] >= oreEvidenceCutoff {
				record.Evidence = append(record.Evidence, caveEvidenceName(term.evidence))
			}
		}
		switch class.gate {
		case "host":
			record.Evidence = append(record.Evidence, "host_carbonate_prior")
		case "lava":
			record.Evidence = append(record.Evidence, "host_basalt_prior")
		case "sea":
			record.Evidence = append(record.Evidence, "continental_margin", "sea_level_zone")
		case "fracture":
			record.Evidence = append(record.Evidence, "fracture_fabric")
		}
		record.Evidence = append(record.Evidence, "depth_band="+band)
		record.Evidence = append(record.Evidence, class.needs...)
		records = append(records, record)
	}
	return records
}

// caveEvidenceName is the stable name of an evidence key.
func caveEvidenceName(key string) string {
	switch key {
	case "igneous", "metamorphic", "sedimentary":
		return "rock_type=" + key
	case "folded":
		return "fold_hinge_fabric"
	case "boundary":
		return "plate_boundary"
	case "convergent":
		return "plate_convergent"
	case "divergent":
		return "plate_divergent"
	case "arc":
		return "heat_source"
	case "collision":
		return "collision_footprint"
	case "shelf":
		return "continental_margin"
	case "young_ocean":
		return "young_ocean_crust"
	case "orogenic":
		return "orogeny_context"
	}
	return key
}
