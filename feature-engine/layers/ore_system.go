// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// OreSystem reports ore-bearing deposit system potentials as oracle
// information. It never changes the surface: its Eval is zero.
//
// The classes are commodity-neutral systems, not metals: a client maps them
// to commodities. Each potential combines independent evidence - setting,
// structure, host - with a noisy OR over a documented floor, so a host rock
// alone cannot make a class. Depth envelopes taper to exactly zero at their
// edges. Secondary (weathering, detrital, groundwater) classes are marked
// downstream and stop there: the simulation module refines them after climate and erosion.
//
// It is a regional favourability envelope from cues, not a deposit: YAEE
// records no intrusion, fluid, metal, or grade.
//
// Parameters: floor (0.1), arc_band_km (300), boundary_reach_km (250),
// shelf_band_km (400), interior_km (1500), and one <class>_scale (1) per class.
const OreSystem = "ore_system"

// speeds in km/My that classify a plate boundary's motion for ore context.
const (
	oreConvergentSpeed = 1.0
	oreDivergentSpeed  = 1.0
	oreLateralRatio    = 0.5
)

// oreEvidenceCutoff is the least weighted evidence that is named in a record.
const oreEvidenceCutoff = 0.02

// evidenceWeight is one evidence term of a class.
type evidenceWeight struct {
	evidence string
	weight   float64
}

// oreClass is one deposit system: a depth envelope and the evidence that
// supports it.
type oreClass struct {
	name    string
	lo, hi  float64 // depth envelope, km
	weights []evidenceWeight
	// downstream classes are secondary: they need climate, water, erosion, or
	// transport, so feature-engine reports only their pre-erosion part.
	downstream bool
}

// oreClasses are the reported systems, in output order. Weights express how
// much each evidence supports the class, not a probability.
var oreClasses = []oreClass{
	{name: "porphyry", lo: 1, hi: 6, weights: []evidenceWeight{{"arc", 0.6}, {"convergent", 0.4}, {"igneous", 0.3}, {"orogenic", 0.2}}},
	{name: "epithermal_vein", lo: 0, hi: 2, weights: []evidenceWeight{{"arc", 0.5}, {"lateral", 0.3}, {"igneous", 0.3}, {"folded", 0.2}}},
	{name: "volcanic_massive_sulphide", lo: 0, hi: 3, weights: []evidenceWeight{{"divergent", 0.6}, {"oceanic", 0.4}, {"young_ocean", 0.2}, {"igneous", 0.2}}},
	{name: "sediment_exhalative", lo: 0.5, hi: 4, weights: []evidenceWeight{{"interior", 0.4}, {"sedimentary", 0.4}, {"convergent", 0.2}}},
	{name: "magmatic_sulphide", lo: 1, hi: 10, weights: []evidenceWeight{{"divergent", 0.4}, {"igneous", 0.4}, {"interior", 0.2}}},
	{name: "chromite", lo: 1, hi: 10, weights: []evidenceWeight{{"collision", 0.4}, {"metamorphic", 0.4}, {"orogenic", 0.2}}},
	{name: "skarn", lo: 1, hi: 5, weights: []evidenceWeight{{"arc", 0.4}, {"metamorphic", 0.3}, {"sedimentary", 0.3}, {"convergent", 0.2}}},
	{name: "banded_iron", lo: 0, hi: 5, weights: []evidenceWeight{{"interior", 0.5}, {"sedimentary", 0.4}}},
	{name: "phosphorite", lo: 0, hi: 1, weights: []evidenceWeight{{"shelf", 0.5}, {"sedimentary", 0.3}}},
	{name: "evaporite", lo: 0, hi: 5, weights: []evidenceWeight{{"interior", 0.4}, {"sedimentary", 0.4}, {"shelf", 0.2}}},
	{name: "laterite", lo: 0, hi: 0.05, downstream: true, weights: []evidenceWeight{{"shelf", 0.3}, {"igneous", 0.2}}},
	{name: "placer", lo: 0, hi: 0.05, downstream: true, weights: []evidenceWeight{{"shelf", 0.3}, {"sedimentary", 0.3}}},
	{name: "supergene", lo: 0.01, hi: 0.5, downstream: true, weights: []evidenceWeight{{"lateral", 0.3}, {"folded", 0.2}}},
}

func init() {
	fengine.Register(OreSystem, newOreSystem)
	params := []fengine.ParamSpec{
		{Name: "floor", Default: 0.1, Min: 0, Max: 0.5, Doc: "least potential from the host context alone"},
		{Name: "arc_band_km", Default: 300, Min: 50, Max: 1500, Doc: "km; half-width of the arc band behind a front"},
		{Name: "boundary_reach_km", Default: 250, Min: 20, Max: 2000, Doc: "km; proximity scale to a plate boundary"},
		{Name: "shelf_band_km", Default: 400, Min: 50, Max: 3000, Doc: "km; half-width of the shelf band at a coast"},
		{Name: "interior_km", Default: 1500, Min: 100, Max: 8000, Doc: "km; distance from any boundary at which a region is interior"},
	}
	for _, class := range oreClasses {
		params = append(params, fengine.ParamSpec{
			Name: class.name + "_scale", Default: 1, Min: 0, Max: 4,
			Doc: "scale of the " + class.name + " potential",
		})
	}
	fengine.Describe(OreSystem, fengine.FeatureInfo{
		Group:   fengine.GroupSubsurface,
		Summary: "Reports ore-bearing deposit system potentials as oracle information, from setting, structural, and host-rock cues. It is a regional favourability envelope, not a deposit: YAEE records no intrusion, fluid, metal, or grade.",
		LookFor: "In the oracle output, not the map: this layer never changes the surface. Potentials should be strongest in coherent tectonic settings and should never exceed the documented floor from a host rock alone. Secondary classes say downstream and what they still need.",
		Term:    "Mineral deposit",
		Link:    "https://en.wikipedia.org/wiki/Ore_deposit",
		Params:  params,
	})
}

// oreSystem holds the shared evidence fields of the class table.
type oreSystem struct {
	extent
	floor         float64
	arcBand       float64
	boundaryReach float64
	shelfBand     float64
	interiorKm    float64
	scales        []float64 // per class, from <class>_scale
	collision     []float64 // per sample: surviving collision influence
	foldMagnitude []float64 // per sample: fold direction length, 100 km units
}

func newOreSystem(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	o := &oreSystem{
		floor:         param(params, "floor", 0.1),
		arcBand:       param(params, "arc_band_km", 300),
		boundaryReach: param(params, "boundary_reach_km", 250),
		shelfBand:     param(params, "shelf_band_km", 400),
		interiorKm:    param(params, "interior_km", 1500),
	}
	if !(o.boundaryReach > 0) || !(o.interiorKm > o.boundaryReach) || !(o.shelfBand > 0) || !(o.arcBand > 0) {
		return nil, fmt.Errorf("the reaches must be greater than 0, and interior_km above boundary_reach_km")
	}
	o.scales = make([]float64, len(oreClasses))
	for i, class := range oreClasses {
		o.scales[i] = param(params, class.name+"_scale", 1)
	}
	n := world.NumSamples()
	o.collision = make([]float64, n)
	for _, event := range world.CollisionHistory {
		for _, sample := range event.Samples {
			if sample.Sample >= 0 && int(sample.Sample) < n {
				o.collision[sample.Sample] = max(o.collision[sample.Sample], sample.Influence)
			}
		}
	}
	o.foldMagnitude = make([]float64, n)
	if fold := world.Attribute(yaee.AttrFoldDirection); fold != nil && fold.Type == yaee.Float64 && fold.Components == 3 {
		for i := range n {
			o.foldMagnitude[i] = math.Sqrt(
				fold.Float64s[3*i]*fold.Float64s[3*i] +
					fold.Float64s[3*i+1]*fold.Float64s[3*i+1] +
					fold.Float64s[3*i+2]*fold.Float64s[3*i+2])
		}
	}
	// Information has no shape: no band limit, and it may apply anywhere.
	o.extent = extent{scaleKm: 0, bounds: fengine.WholeSphere()}
	return o, nil
}

// Name returns the registered type name.
func (o *oreSystem) Name() string { return OreSystem }

// Eval returns nothing: ore is oracle information, never shape.
func (o *oreSystem) Eval(fengine.Query, *fengine.Env) fengine.Modifier {
	return fengine.Modifier{}
}

// Classes returns the reported deposit systems, in output order.
func (o *oreSystem) Classes() []string {
	names := make([]string, len(oreClasses))
	for i, class := range oreClasses {
		names[i] = class.name
	}
	return names
}

// evidenceAt evaluates the shared evidence of every class at p.
func (o *oreSystem) evidenceAt(p fengine.Query, env *fengine.Env) map[string]float64 {
	ev := make(map[string]float64, 16)
	radius := env.Radius()
	if boundaries, err := plateBoundaryContext(env); err == nil && boundaries != nil {
		proximity := func(keep func(int) bool) float64 {
			_, km := boundaries.nearest(p.P, radius, keep)
			if math.IsInf(km, 1) {
				return 0
			}
			x := km / o.boundaryReach
			return math.Exp(-x * x)
		}
		ev["convergent"] = proximity(func(k int) bool { return boundaries.segments[k].normalSpeed < -oreConvergentSpeed })
		ev["divergent"] = proximity(func(k int) bool { return boundaries.segments[k].normalSpeed > oreDivergentSpeed })
		ev["lateral"] = proximity(func(k int) bool {
			s := boundaries.segments[k]
			return math.Abs(s.normalSpeed) <= oreLateralRatio*math.Abs(s.tangentialSpeed)
		})
		if _, km := boundaries.nearest(p.P, radius, nil); !math.IsInf(km, 1) {
			t := min(1, max(0, (km-o.boundaryReach)/(o.interiorKm-o.boundaryReach)))
			ev["interior"] = t * t * (3 - 2*t)
		}
	}
	if d := frontDistanceAt(env, p.P, frontOverriding); d >= 0 {
		x := (d - 0.5*o.arcBand) / (0.5 * o.arcBand)
		ev["arc"] = math.Exp(-0.5 * x * x)
	}
	if continent, err := continentalContext(env); err == nil {
		if d := continent.distance(p.P); !math.IsInf(d, 1) {
			s := max(0, 1-math.Abs(d)/o.shelfBand)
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
	if crust, ok := env.Categorical(p.P, yaee.AttrCrustType); ok && crust == yaee.CrustOceanic {
		ev["oceanic"] = 1
	}
	if age := env.World.Attribute(yaee.AttrOceanicAge); age != nil && age.Type == yaee.Float64 && age.Components == 1 {
		ev["young_ocean"] = math.Exp(-max(0, SmoothField(env, p.P, age.Float64s)) / 60)
	}
	if orogeny := env.World.Attribute(yaee.AttrOrogenyType); orogeny != nil && orogeny.Type == yaee.Uint8 && orogeny.Components == 1 {
		if orogeny.Uint8s[env.NearestSample(p.P)] != yaee.OrogenyNone {
			ev["orogenic"] = 1
		}
	}
	ev["folded"] = min(1, max(0, SmoothField(env, p.P, o.foldMagnitude))/5)
	ev["collision"] = min(1, max(0, SmoothField(env, p.P, o.collision)))
	return ev
}

// Info reports the potential of every class whose depth envelope is open at
// the queried depth, in table order.
func (o *oreSystem) Info(q fengine.Query, env *fengine.Env) []fengine.Record {
	ev := o.evidenceAt(q, env)
	envelopes := make([]float64, len(oreClasses))
	values := make([]float64, len(oreClasses))
	for i, class := range oreClasses {
		envelopes[i] = depthEnvelope(q.Depth, class.lo, class.hi)
		if envelopes[i] == 0 {
			continue
		}
		value := o.floor
		for _, term := range class.weights {
			value += (1 - value) * term.weight * ev[term.evidence]
		}
		values[i] = min(1, max(0, value*o.scales[i]*envelopes[i]))
	}
	// Supergene enrichment inherits a primary sulphide system.
	parent := ""
	parentValue := 0.0
	for i, class := range oreClasses {
		switch class.name {
		case "porphyry", "volcanic_massive_sulphide", "magmatic_sulphide":
			if values[i] > parentValue {
				parent, parentValue = class.name, values[i]
			}
		}
	}

	band := "shallow"
	if q.Depth >= 2 {
		band = "mid"
	}
	if q.Depth >= 6 {
		band = "deep"
	}
	records := make([]fengine.Record, 0, len(oreClasses))
	for i, class := range oreClasses {
		if envelopes[i] == 0 {
			continue
		}
		record := fengine.Record{
			Class: class.name, Kind: fengine.Potential,
			Value: values[i], DepthKm: q.Depth,
		}
		for _, term := range class.weights {
			if term.weight*ev[term.evidence] < oreEvidenceCutoff {
				continue
			}
			record.Evidence = append(record.Evidence, oreEvidenceName(term.evidence))
		}
		record.Evidence = append(record.Evidence, "depth_band="+band)
		if class.downstream {
			record.Evidence = append(record.Evidence, "downstream", "needs_climate", "needs_erosion")
			if class.name == "supergene" && parent != "" {
				record.Evidence = append(record.Evidence, "parent="+parent)
			}
		}
		records = append(records, record)
	}
	return records
}

// oreEvidenceName is the stable name of an evidence key.
func oreEvidenceName(key string) string {
	switch key {
	case "igneous", "metamorphic", "sedimentary":
		return "rock_type=" + key
	case "arc":
		return "arc_proximity"
	case "convergent":
		return "plate_convergent"
	case "divergent":
		return "ridge_axis_proximity"
	case "lateral":
		return "transform_context"
	case "collision":
		return "collision_footprint"
	case "interior":
		return "plate_interior"
	case "shelf":
		return "shelf_context"
	case "oceanic":
		return "crust_type=oceanic"
	case "young_ocean":
		return "young_ocean_crust"
	case "orogenic":
		return "orogeny_context"
	case "folded":
		return "shortening_fabric"
	}
	return key
}

// depthEnvelope is 1 inside a depth band, tapering to exactly 0 at its edges.
// The surface edge is not tapered when the band starts at 0, since the surface
// is inside it.
func depthEnvelope(depth, lo, hi float64) float64 {
	if depth < lo || depth > hi {
		return 0
	}
	taper := min(0.5, (hi-lo)/4)
	if !(taper > 0) {
		return 1
	}
	value := 1.0
	if lo > 0 {
		value *= smoothstep(lo, lo+taper, depth)
	}
	value *= 1 - smoothstep(hi-taper, hi, depth)
	return value
}
