// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"context"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// The continuity probe is a measurement, not a pass/fail test, and it is slow
// on purpose: it walks great circles at 1 km steps through every layer's active
// region and through the assembled default stack. Run it with
//
//	FENGINE_PROBE=1 PROBE_SPACING=100 go test ./layers -run TestContinuityProbe -count=1 -v
//
// PROBE_SPACING is the test world's sample spacing in km (default 100). The
// query spacing is 1 km so every layer is in band.

func probeWorld(t *testing.T, spacing float64) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = spacing
	cfg.Plates = 4
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func probeDefaultStack(w *yaee.World) []fengine.Layer {
	seed := w.Config.Seed
	return []fengine.Layer{
		{Type: "broad_uplift", Enabled: true, Weight: 1, Seed: seed + 17},
		{Type: "andean_belt", Enabled: true, Weight: 1, Seed: seed},
		{Type: "himalayan_belt", Enabled: true, Weight: 1, Seed: seed + 1},
		{Type: "ocean_ridge", Enabled: true, Weight: 1, Seed: seed + 2},
		{Type: "collision_belt", Enabled: true, Weight: 1, Seed: seed + 3},
		{Type: "rift_relief", Enabled: true, Weight: 1, Seed: seed + 4},
		{Type: "fissure_volcanism", Enabled: true, Weight: 1, Seed: seed + 18},
		{Type: "arc_volcanoes", Enabled: true, Weight: 1, Seed: seed + 5},
		{Type: "flood_basalt", Enabled: true, Weight: 1, Seed: seed + 6},
		{Type: "shield_volcano", Enabled: true, Weight: 1, Seed: seed + 19},
		{Type: "caldera", Enabled: true, Weight: 1, Seed: seed + 20},
		{Type: "transform_fabric", Enabled: true, Weight: 1, Seed: seed + 7},
		{Type: "intracratonic_basin", Enabled: true, Weight: 1, Seed: seed + 8},
		{Type: "trench", Enabled: true, Weight: 1, Seed: seed + 9},
		{Type: "accretionary_prism", Enabled: true, Weight: 1, Seed: seed + 13},
		{Type: "forearc", Enabled: true, Weight: 1, Seed: seed + 10},
		{Type: "arc_ridge", Enabled: true, Weight: 1, Seed: seed + 12},
		{Type: "backarc_basin", Enabled: true, Weight: 1, Seed: seed + 14},
		{Type: "hotspot_chain", Enabled: true, Weight: 1, Seed: seed + 15},
		{Type: "foreland_basin", Enabled: true, Weight: 1, Seed: seed + 16},
		{Type: "fold_belt", Enabled: true, Weight: 1, Seed: seed + 11},
		{Type: "normal_fault", Enabled: true, Weight: 1, Seed: seed + 21},
		{Type: "reverse_fault", Enabled: true, Weight: 1, Seed: seed + 22},
		{Type: "ore_system", Enabled: true, Weight: 1, Seed: seed + 23},
		{Type: "cave_system", Enabled: true, Weight: 1, Seed: seed + 24},
	}
}

func getenvFloat(name string, def float64) float64 {
	v, err := strconv.ParseFloat(os.Getenv(name), 64)
	if err != nil {
		return def
	}
	return v
}

func greatCirclePoint(origin, dir [3]float64, angle float64) [3]float64 {
	sin, cos := math.Sincos(angle)
	return normalizeVec([3]float64{
		origin[0]*cos + dir[0]*sin,
		origin[1]*cos + dir[1]*sin,
		origin[2]*cos + dir[2]*sin,
	})
}

// probeLayer measures the largest 1 km jump of DZ and Influence along great
// circles through active samples and along the bounds boundary, and the
// largest 10 m sub-step inside the worst 1 km jump (a true discontinuity keeps
// its size at the finer step; a steep continuous slope shrinks).
func probeLayer(t *testing.T, env *fengine.Env, layer fengine.Layer) (maxDZ, maxInf float64, maxDZAt, maxInfAt string) {
	t.Helper()
	composer, err := fengine.Build(env, []fengine.Layer{layer})
	if err != nil {
		t.Logf("%s build: %v", layer.Type, err)
		return
	}
	w := env.World
	radius := env.Radius()
	query := func(p [3]float64) fengine.Modifier {
		return composer.Entries()[0].Feature.Eval(fengine.Query{Point: fengine.Point{P: p}, SpacingKm: 1}, env)
	}
	var active []int
	for i, p := range w.Positions {
		if query(p).Influence > 0.05 {
			active = append(active, i)
		}
	}
	if len(active) == 0 {
		return
	}
	step := max(1, len(active)/12)
	var origins [][3]float64
	for k := 0; k < len(active) && len(origins) < 12; k += step {
		origins = append(origins, w.Positions[active[k]])
	}
	bounds := composer.Entries()[0].Feature.Bounds()
	if bounds.Radius < math.Pi && bounds.Radius > 0 {
		origins = append(origins, bounds.Center)
	}
	axes := [][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	const stepKm = 1.0
	dAngle := stepKm / radius
	refine := func(p, q [3]float64, useInf bool) float64 {
		best := 0.0
		prev := query(p)
		for s := 1; s <= 100; s++ {
			cur := query(slerp(p, q, float64(s)/100))
			var d float64
			if useInf {
				d = math.Abs(cur.Influence - prev.Influence)
			} else {
				d = math.Abs(cur.DZ - prev.DZ)
			}
			best = max(best, d)
			prev = cur
		}
		return best
	}
	var maxDZPair, maxInfPair [2][3]float64
	check := func(p, q [3]float64) {
		a, b := query(p), query(q)
		dz := math.Abs(a.DZ - b.DZ)
		inf := math.Abs(a.Influence - b.Influence)
		lat := math.Asin(max(-1, min(1, q[2]))) * 180 / math.Pi
		lon := math.Atan2(q[1], q[0]) * 180 / math.Pi
		if dz > maxDZ {
			maxDZ = dz
			maxDZPair = [2][3]float64{p, q}
			maxDZAt = fmt.Sprintf("lat=%.2f lon=%.2f prev=%.6g cur=%.6g inf=%.4g->%.4g", lat, lon, a.DZ, b.DZ, a.Influence, b.Influence)
		}
		if inf > maxInf {
			maxInf = inf
			maxInfPair = [2][3]float64{p, q}
			maxInfAt = fmt.Sprintf("lat=%.2f lon=%.2f inf=%.6g->%.6g dz=%.4g->%.4g", lat, lon, a.Influence, b.Influence, a.DZ, b.DZ)
		}
	}
	for _, origin := range origins {
		for _, axis := range axes {
			dir := normalizeVec(crossVec(origin, axis))
			if lengthVec(dir) == 0 {
				continue
			}
			for _, sign := range []float64{1, -1} {
				signed := scaleVec(dir, sign)
				prev := origin
				for k := 1; k <= int(2500/stepKm); k++ {
					p := greatCirclePoint(origin, signed, float64(k)*dAngle)
					check(prev, p)
					prev = p
				}
			}
		}
	}
	if maxDZ > 0 {
		maxDZAt += fmt.Sprintf(" refined=%.6g", refine(maxDZPair[0], maxDZPair[1], false))
	}
	if maxInf > 0 {
		maxInfAt += fmt.Sprintf(" refined=%.6g", refine(maxInfPair[0], maxInfPair[1], true))
	}
	return
}

func TestContinuityProbe(t *testing.T) {
	if os.Getenv("FENGINE_PROBE") == "" {
		t.Skip("set FENGINE_PROBE=1 to run the continuity probe")
	}
	spacing := getenvFloat("PROBE_SPACING", 100)
	w := probeWorld(t, spacing)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("world: samples=%d spacing=%.0f km", w.NumSamples(), spacing)

	type row struct {
		name          string
		maxDZ, maxInf float64
		dzAt, infAt   string
	}
	var rows []row
	for _, layer := range probeDefaultStack(w) {
		dz, inf, dzAt, infAt := probeLayer(t, env, layer)
		rows = append(rows, row{layer.Type, dz, inf, dzAt, infAt})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].maxDZ > rows[j].maxDZ })
	for _, r := range rows {
		t.Logf("%-22s maxDZ=%.6f km  maxInf=%.4f  dzAt: %s | infAt: %s", r.name, r.maxDZ, r.maxInf, r.dzAt, r.infAt)
	}

	// Assembled default stack: maximum adjacent jump in total Z over 1 km.
	composer, err := fengine.Build(env, probeDefaultStack(w))
	if err != nil {
		t.Fatal(err)
	}
	radius := env.Radius()
	evaluate := func(p [3]float64) fengine.Result {
		return composer.Evaluate(fengine.Query{Point: fengine.Point{P: p}, SpacingKm: 1}, env)
	}
	var active []int
	for i, p := range w.Positions {
		if math.Abs(evaluate(p).Z) > 0.05 {
			active = append(active, i)
		}
	}
	step := max(1, len(active)/12)
	var origins [][3]float64
	for k := 0; k < len(active) && len(origins) < 12; k += step {
		origins = append(origins, w.Positions[active[k]])
	}
	axes := [][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	maxJump := 0.0
	var maxP, maxQ [3]float64
	for _, origin := range origins {
		for _, axis := range axes {
			dir := normalizeVec(crossVec(origin, axis))
			if lengthVec(dir) == 0 {
				continue
			}
			for _, sign := range []float64{1, -1} {
				signed := scaleVec(dir, sign)
				prev := origin
				for k := 1; k <= 1500; k++ {
					p := greatCirclePoint(origin, signed, float64(k)/radius)
					a, b := evaluate(prev), evaluate(p)
					if j := math.Abs(b.Z - a.Z); j > maxJump {
						maxJump, maxP, maxQ = j, prev, p
					}
					prev = p
				}
			}
		}
	}
	refined := 0.0
	prev := evaluate(maxP)
	for s := 1; s <= 100; s++ {
		cur := evaluate(slerp(maxP, maxQ, float64(s)/100))
		refined = max(refined, math.Abs(cur.Z-prev.Z))
		prev = cur
	}
	a, b := evaluate(maxP), evaluate(maxQ)
	lat := math.Asin(max(-1, min(1, maxQ[2]))) * 180 / math.Pi
	lon := math.Atan2(maxQ[1], maxQ[0]) * 180 / math.Pi
	t.Logf("TOTAL max |dZ| over 1 km = %.6f km at lat=%.2f lon=%.2f (Z %.6f -> %.6f), refined 0.01 km = %.6f",
		maxJump, lat, lon, a.Z, b.Z, refined)
	am, bm := map[string]fengine.Contribution{}, map[string]fengine.Contribution{}
	for _, c := range a.Contributions {
		am[c.Feature] = c
	}
	for _, c := range b.Contributions {
		bm[c.Feature] = c
	}
	seen := map[string]bool{}
	for _, c := range append(append([]fengine.Contribution(nil), a.Contributions...), b.Contributions...) {
		if seen[c.Feature] {
			continue
		}
		seen[c.Feature] = true
		x, y := am[c.Feature], bm[c.Feature]
		if d := y.DZ - x.DZ; math.Abs(d) > 1e-6 {
			t.Logf("  %-22s dDZ=%+.6f", c.Feature, d)
		}
	}
}
