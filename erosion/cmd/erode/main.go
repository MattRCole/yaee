// SPDX-License-Identifier: AGPL-3.0-or-later

// Command erode reads a yaee datafile, erodes its land, and writes a new
// datafile with the erosion attributes added.
//
// With -domain-spacing above 0 it builds a continental erosion domain mesh at
// that spacing, runs erosion there, and resamples the results back onto the
// world's samples; with 0 it erodes on the world's sample mesh.
//
// With -world it reads the world directory's base role by default and writes
// the eroded world into the directory as the erosion-world role, plus the
// erosion-domain artifact when -domain-spacing is above 0.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/erosion"
	fengine "github.com/mattrcole/yaee/feature-engine"
	_ "github.com/mattrcole/yaee/feature-engine/layers"
	"github.com/mattrcole/yaee/internal/worlddir"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	in := flag.String("in", "", "input yaee datafile or world directory; defaults to the base role when -world is given")
	out := flag.String("out", "", "output yaee datafile; required unless -world is given")
	world := flag.String("world", "", "world directory to read from and write into; -in defaults to its base role and outputs go under the directory")
	k := flag.Float64("k", 0.001, "stream-power erodibility")
	m := flag.Float64("m", 0.5, "drainage-area exponent")
	uplift := flag.Float64("uplift", 0, "rock uplift rate, km/My")
	dt := flag.Float64("dt", 2, "time step, My")
	steps := flag.Int("steps", 100, "number of erosion steps")
	diffusion := flag.Float64("diffusion", 0, "hillslope diffusivity, km²/My; 0 disables it")
	soilDiffusion := flag.Float64("soil-diffusion", 0, "saturated soil diffusivity, km²/My; 0 disables soil transport")
	soilDecayDepth := flag.Float64("soil-decay-depth", 0.5, "soil depth at which transport is 63% saturated, km")
	soilProduction := flag.Float64("soil-production", 0, "bare-bedrock soil production, km/My; 0 disables it")
	transportLength := flag.Float64("transport-length", 0, "distance over which a sediment pulse settles, km; 0 disables deposition")
	runoffAttr := flag.String("runoff-attribute", "", "per-sample float64 attribute that multiplies drainage area to give discharge")
	heightAttr := flag.String("height-attribute", "", "per-sample float64 attribute to erode; default elevation")
	upliftAttr := flag.String("uplift-attribute", "", "per-sample float64 uplift attribute, km/My, used instead of -uplift")
	upliftScale := flag.Float64("uplift-scale", 1, "multiplier on -uplift-attribute")
	climate := flag.Bool("climate", false, "compute the analytic climate, write its attributes, and use its runoff instead of -runoff-attribute")
	orographicGain := flag.Float64("orographic-gain", erosion.DefaultClimateParams().OrographicGain, "rain added per km of upslope, relative to carried moisture")
	moistureScale := flag.Float64("moisture-scale", erosion.DefaultClimateParams().MoistureScale, "distance over which coastal moisture is lost inland, km")
	rockIgneous := flag.Float64("rock-igneous", 1, "erodibility factor for igneous rock")
	rockMetamorphic := flag.Float64("rock-metamorphic", 1, "erodibility factor for metamorphic rock")
	rockSedimentary := flag.Float64("rock-sedimentary", 1, "erodibility factor for sedimentary rock")
	domainSpacing := flag.Float64("domain-spacing", 0, "km spacing of a continental erosion domain mesh independent of the world's sample mesh; 0 uses the world's sample mesh")
	domainBuffer := flag.Float64("domain-buffer", 50, "km beyond the shoreline to include as dense ocean buffer nodes in the domain mesh; 0 disables the buffer")
	domainJitter := flag.Float64("domain-jitter", erosion.DefaultDomainJitterFraction, "maximum tangent-plane jitter of domain nodes as a fraction of -domain-spacing; 0 keeps the exact Fibonacci lattice")
	domainSeed := flag.Uint64("domain-seed", 0, "seed salt for -domain-jitter; 0 uses the world's Config.Seed")
	flag.Parse()
	if *out != "" && *world != "" {
		return fmt.Errorf("erode: -out and -world are mutually exclusive")
	}
	if *world == "" && (*in == "" || *out == "") {
		flag.Usage()
		return fmt.Errorf("erode: -in and -out are required")
	}

	inputPath := *in
	sourceRole := ""
	if inputPath == "" {
		p, err := worlddir.Resolve(*world, worlddir.RoleBase)
		if err != nil {
			return err
		}
		inputPath = p
		sourceRole = worlddir.RoleBase
	} else if worlddir.IsWorldDir(inputPath) {
		p, err := worlddir.Resolve(inputPath, worlddir.RoleBase)
		if err != nil {
			return err
		}
		inputPath = p
		sourceRole = worlddir.RoleBase
	}

	f, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer f.Close()
	w, err := yaee.Read(f)
	if err != nil {
		return err
	}

	runoffAttribute := *runoffAttr
	if *climate {
		params := erosion.DefaultClimateParams()
		params.OrographicGain = *orographicGain
		params.MoistureScale = *moistureScale
		c, err := erosion.AnalyticClimate(w, params)
		if err != nil {
			return err
		}
		c.AddTo(w)
		runoffAttribute = erosion.AttrRunoff
	}

	params := erosion.Params{
		K: *k, M: *m, Uplift: *uplift, Dt: *dt, Steps: *steps,
		Diffusion:   *diffusion,
		RockFactors: []float64{1, *rockIgneous, *rockMetamorphic, *rockSedimentary},

		SoilDiffusion:  *soilDiffusion,
		SoilDecayDepth: *soilDecayDepth,
		SoilProduction: *soilProduction,

		RunoffAttribute: runoffAttribute,
		TransportLength: *transportLength,

		HeightAttribute: *heightAttr,
		UpliftAttribute: *upliftAttr,
		UpliftScale:     *upliftScale,
	}
	var res *erosion.Result
	var domain *erosion.Domain
	var domainRes *erosion.Result
	var extraDomainInputs []string
	if *domainSpacing > 0 {
		opts := erosion.DomainOptions{
			SpacingKm:       *domainSpacing,
			CoastBufferKm:   *domainBuffer,
			JitterFraction:  *domainJitter,
			Seed:            *domainSeed,
			HeightAttribute: *heightAttr,
		}
		if *world != "" {
			var manifest *worlddir.Manifest
			if worlddir.IsWorldDir(*world) {
				var err error
				manifest, err = worlddir.Load(*world)
				if err != nil {
					return err
				}
			}
			if *heightAttr == "" && manifest != nil {
				if _, ok := manifest.Find(worlddir.RoleFeatureStack); ok {
					stackPath, err := manifest.Path(*world, worlddir.RoleFeatureStack)
					if err != nil {
						return err
					}
					data, err := os.ReadFile(stackPath)
					if err != nil {
						return err
					}
					var layers []fengine.Layer
					if err := json.Unmarshal(data, &layers); err != nil {
						return fmt.Errorf("erode: read feature stack %s: %w", stackPath, err)
					}
					env, err := fengine.NewEnv(w)
					if err != nil {
						return fmt.Errorf("erode: feature environment: %w", err)
					}
					composer, err := fengine.Build(env, layers)
					if err != nil {
						return fmt.Errorf("erode: build feature stack: %w", err)
					}
					baseName := params.HeightAttribute
					if baseName == "" {
						baseName = yaee.AttrElevation
					}
					baseAttr := w.Attribute(baseName)
					if baseAttr == nil || baseAttr.Type != yaee.Float64 || baseAttr.Components != 1 || len(baseAttr.Float64s) != w.NumSamples() {
						return fmt.Errorf("erosion: world has no usable %q attribute", baseName)
					}
					baseLoc, err := yaee.NewLocator(w)
					if err != nil {
						return fmt.Errorf("erosion: locate world: %w", err)
					}
					opts.HeightAttribute = baseName
					opts.HeightAt = func(pos [3]float64) (float64, bool) {
						tri, wt := baseLoc.Locate(pos[0], pos[1], pos[2])
						if tri < 0 || tri >= len(w.Triangles) {
							return 0, false
						}
						c := w.Triangles[tri]
						base := wt[0]*baseAttr.Float64s[c[0]] + wt[1]*baseAttr.Float64s[c[1]] + wt[2]*baseAttr.Float64s[c[2]]
						return base + composer.Z(fengine.Query{Point: fengine.Point{P: pos}, SpacingKm: *domainSpacing}, env), true
					}
					extraDomainInputs = appendInputRole(extraDomainInputs, worlddir.RoleFeatureStack)
				}
			}
			if runoffAttribute == "" && manifest != nil {
				if _, ok := manifest.Find(worlddir.RoleClimateDownscaled); ok {
					downscaledPath, err := worlddir.Resolve(*world, worlddir.RoleClimateDownscaled)
					if err != nil {
						return err
					}
					opts.DownscaledClimateDir = filepath.Dir(downscaledPath)
					extraDomainInputs = appendInputRole(extraDomainInputs, worlddir.RoleClimateDownscaled)
				}
				if _, ok := manifest.Find(worlddir.RoleClimateGrid); ok {
					gridPath, err := worlddir.Resolve(*world, worlddir.RoleClimateGrid)
					if err != nil {
						return err
					}
					opts.ClimateDir = filepath.Dir(gridPath)
					extraDomainInputs = appendInputRole(extraDomainInputs, worlddir.RoleClimateGrid)
				}
			}
		}
		domain, err = erosion.BuildContinentDomainWithOptions(w, params, opts)
		if err != nil {
			return err
		}
		domainRes, err = domain.Run(context.Background(), params)
		if err != nil {
			return err
		}
		res, err = domain.ResampleToWorld(w, domainRes)
		if err != nil {
			return err
		}
	} else {
		res, err = erosion.Run(context.Background(), w, params)
		if err != nil {
			return err
		}
	}
	res.AddTo(w)

	if *world != "" {
		inputRoles := make([]string, 0, 1+len(extraDomainInputs))
		if sourceRole != "" {
			inputRoles = appendInputRole(inputRoles, sourceRole)
		}
		for _, role := range extraDomainInputs {
			inputRoles = appendInputRole(inputRoles, role)
		}
		worldPath := filepath.Join(*world, "erosion", "world.yaee")
		if _, _, err := worlddir.WriteAtomic(worldPath, func(dst io.Writer) error {
			return yaee.Write(dst, w)
		}); err != nil {
			return err
		}
		entry := worlddir.File{
			Role:    worlddir.RoleErosionWorld,
			Kind:    worlddir.KindFile,
			Stage:   "erosion",
			Format:  worlddir.FormatYAEEDATA,
			Path:    "erosion/world.yaee",
			Command: "erode",
		}
		if len(inputRoles) > 0 {
			entry.Inputs = append([]string(nil), inputRoles...)
		}
		if _, err := worlddir.Register(*world, entry); err != nil {
			return err
		}
		if *domainSpacing > 0 {
			domainDir := filepath.Join(*world, "erosion", "domain")
			if err := erosion.WriteDomainArtifact(domainDir, domain, domainRes, params); err != nil {
				return err
			}
			domainEntry := worlddir.File{
				Role:    worlddir.RoleErosionDomain,
				Kind:    worlddir.KindFile,
				Stage:   "erosion",
				Format:  worlddir.FormatErosionDomain,
				Path:    "erosion/domain/domain.json",
				Command: "erode",
			}
			if len(inputRoles) > 0 {
				domainEntry.Inputs = append([]string(nil), inputRoles...)
			}
			if _, err := worlddir.Register(*world, domainEntry); err != nil {
				return err
			}
		}
		return nil
	}

	g, err := os.Create(*out)
	if err != nil {
		return err
	}
	if err := yaee.Write(g, w); err != nil {
		g.Close()
		return err
	}
	return g.Close()
}

// appendInputRole appends role to inputs unless it is already present.
func appendInputRole(inputs []string, role string) []string {
	for _, existing := range inputs {
		if existing == role {
			return inputs
		}
	}
	return append(inputs, role)
}
