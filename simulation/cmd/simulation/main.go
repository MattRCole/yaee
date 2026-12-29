// SPDX-License-Identifier: AGPL-3.0-or-later

// Command simulation is the development command of the simulation module: it
// runs a simulation over a yaee datafile, writes an artifact, and queries or
// changes that artifact. Run "simulation help" for its commands, flags, and
// exit statuses.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/erosion"
	"github.com/mattrcole/yaee/internal/climate"
	"github.com/mattrcole/yaee/internal/worlddir"
	"github.com/mattrcole/yaee/simulation"
)

const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:]))
}

const mainHelp = `simulation runs the history and society layer over a yaee world.

Usage:
  simulation <command> [flags]

Commands:
  run         Read a yaee datafile, run the simulation, and write an artifact.
  query       Answer a fact query from an artifact as JSON.
  events      List journal events from an artifact as JSON.
  changes     List audit change receipts from an artifact as JSON.
  log         Print journal events from an artifact as a plain-text timeline.
  explain     Show an event's cause chain and consequences as JSON.
  mechanisms  List the registered mechanisms in run order as JSON.
  entities    List an artifact's entities and relations as JSON.
  add-entity  Add an entity to an artifact.
  add-relation Add a relation between two entities in an artifact.
  end-relation End an active relation in an artifact.
  beliefs     List beliefs held at a time as JSON.
  set-belief  Set an entity's belief in an artifact.
  travel      List the overland transport graph as JSON.
  tellings    List tellings, sent or arrived, as JSON.
  tell        Send a GM telling from a settlement to its neighbours.
  records     List records from an artifact as JSON.
  add-record  Add a GM record to an artifact.
  advance     Run an artifact forward a number of steps and save it.
  rivers      Derive the sample-level river map from a yaee datafile as JSON.
  lakes       Derive the sample-level lake map from a yaee datafile as JSON.
  substrate   Show an artifact's substrate cells, optionally only river or lake cells, as JSON.
  materialize Materialize a settlement's fine detail in an artifact.
  override    Apply a GM override to an artifact.
  branch      Fork an artifact onto a new branch.
  version     Print the simulation module version.
  help        Print this text. "simulation <command> -help" prints a command's flags.

Commands never prompt and never read standard input. Errors go to standard
error.

Exit status:
  0  Success.
  1  The command failed: a file, world, flag value, or artifact error.
  2  Usage error: an unknown command, a missing required flag, or an
     unexpected argument.
`

// usageError is a mistake in how a command was invoked. It exits with status
// 2; every other error exits with status 1.
type usageError struct{ msg string }

func (e usageError) Error() string { return "simulation: " + e.msg }

// errHelp means the command's -help flag was given.
var errHelp = errors.New("help requested")

func run(ctx context.Context, args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, "simulation: no command given\n\n", mainHelp)
		return exitUsage
	}
	var err error
	switch args[0] {
	case "run":
		err = runCommand(ctx, args[1:])
	case "query":
		err = queryCommand(args[1:])
	case "events":
		err = eventsCommand(args[1:])
	case "changes":
		err = changesCommand(args[1:])
	case "log":
		err = logCommand(args[1:])
	case "explain":
		err = explainCommand(args[1:])
	case "mechanisms":
		err = mechanismsCommand(args[1:])
	case "entities":
		err = entitiesCommand(args[1:])
	case "add-entity":
		err = addEntityCommand(args[1:])
	case "add-relation":
		err = addRelationCommand(args[1:])
	case "end-relation":
		err = endRelationCommand(args[1:])
	case "beliefs":
		err = beliefsCommand(args[1:])
	case "set-belief":
		err = setBeliefCommand(args[1:])
	case "travel":
		err = travelCommand(args[1:])
	case "tellings":
		err = tellingsCommand(args[1:])
	case "tell":
		err = tellCommand(args[1:])
	case "records":
		err = recordsCommand(args[1:])
	case "add-record":
		err = addRecordCommand(args[1:])
	case "advance":
		err = advanceCommand(ctx, args[1:])
	case "rivers":
		err = riversCommand(args[1:])
	case "lakes":
		err = lakesCommand(args[1:])
	case "substrate":
		err = substrateCommand(args[1:])
	case "materialize":
		err = materializeCommand(args[1:])
	case "override":
		err = overrideCommand(args[1:])
	case "branch":
		err = branchCommand(args[1:])
	case "version":
		fmt.Println(simulation.Version)
	case "help", "-h", "--help":
		fmt.Print(mainHelp)
	default:
		fmt.Fprintf(os.Stderr, "simulation: unknown command %q\n\n", args[0])
		fmt.Fprint(os.Stderr, mainHelp)
		return exitUsage
	}
	if err != nil {
		if errors.Is(err, errHelp) {
			return exitOK
		}
		fmt.Fprintln(os.Stderr, err)
		var ue usageError
		if errors.As(err, &ue) {
			return exitUsage
		}
		return exitFailed
	}
	return exitOK
}

// fail prints err and exits with status 1. It is used by helpers that cannot
// return an error.
func fail(err error) {
	fmt.Fprintln(os.Stderr, "simulation:", err)
	os.Exit(exitFailed)
}

// parseFlags parses args, turning flag errors into usage errors.
func parseFlags(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return errHelp
		}
		return usageError{msg: err.Error()}
	}
	if fs.NArg() != 0 {
		return usageError{msg: fmt.Sprintf("unexpected arguments: %v", fs.Args())}
	}
	return nil
}

// writeJSON prints v as indented JSON on standard output.
func writeJSON(v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fail(err)
	}
	data = append(data, '\n')
	_, _ = os.Stdout.Write(data)
}

// isDir reports whether path exists and is a directory.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// resolveWorldInput resolves a world input path. When path is a world
// directory it selects the first present of climate-world, erosion-world, and
// base and returns the resolved file path and the selected role. Any other
// path is returned unchanged with an empty role.
func resolveWorldInput(path string) (string, string, error) {
	if !worlddir.IsWorldDir(path) && !isDir(path) {
		return path, "", nil
	}
	f, resolved, err := worlddir.Select(path,
		worlddir.RoleClimateWorld,
		worlddir.RoleErosionWorld,
		worlddir.RoleBase)
	if err != nil {
		return "", "", err
	}
	return resolved, f.Role, nil
}

// resolveEngineInput returns the artifact path for a SIMU input. A world
// directory resolves its simulation role.
func resolveEngineInput(path string) (string, error) {
	if worlddir.IsWorldDir(path) || isDir(path) {
		return worlddir.Resolve(path, worlddir.RoleSimulation)
	}
	return path, nil
}

// relativeToWorld returns path relative to worldDir with forward slashes,
// rejecting paths that escape worldDir or equal it.
func relativeToWorld(worldDir, path string) (string, error) {
	absWorld, err := filepath.Abs(worldDir)
	if err != nil {
		return "", fmt.Errorf("simulation: resolve world directory %s: %w", worldDir, err)
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("simulation: resolve path %s: %w", path, err)
	}
	rel, err := filepath.Rel(absWorld, absPath)
	if err != nil {
		return "", fmt.Errorf("simulation: relative path of %s under %s: %w", path, worldDir, err)
	}
	rel = filepath.ToSlash(rel)
	if rel == "." || rel == ".." || strings.HasPrefix(rel, "../") || filepath.IsAbs(rel) {
		return "", fmt.Errorf("simulation: %s is outside world directory %s", path, worldDir)
	}
	return rel, nil
}

// readWorldFile reads a yaee world from a datafile.
func readWorldFile(path string) (*yaee.World, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return yaee.Read(f)
}

// loadWorldFromDir builds a world from a world directory and returns it along
// with the roles used, in order. When the manifest has both base and
// erosion-domain, the domain artifact is resampled onto the base world and
// added to it; otherwise the first present of climate-world, erosion-world,
// and base is read. A climate-downscaled role is then applied in memory with
// monthly = false, or a climate-grid role when no downscaled role is present,
// replacing any attached climate attributes. The world is never written back
// to disk.
func loadWorldFromDir(dir string) (*yaee.World, []string, error) {
	m, err := worlddir.Load(dir)
	if err != nil {
		return nil, nil, err
	}
	var roles []string
	var w *yaee.World
	var da *erosion.DomainArtifact
	_, hasBase := m.Find(worlddir.RoleBase)
	_, hasDomain := m.Find(worlddir.RoleErosionDomain)
	if hasBase && hasDomain {
		basePath, err := m.Path(dir, worlddir.RoleBase)
		if err != nil {
			return nil, nil, err
		}
		w, err = readWorldFile(basePath)
		if err != nil {
			return nil, nil, err
		}
		domainPath, err := m.Path(dir, worlddir.RoleErosionDomain)
		if err != nil {
			return nil, nil, err
		}
		da, err = erosion.ReadDomainArtifact(filepath.Dir(domainPath))
		if err != nil {
			return nil, nil, err
		}
		res, err := da.Domain.ResampleToWorld(w, da.Result)
		if err != nil {
			return nil, nil, err
		}
		res.AddTo(w)
		roles = []string{worlddir.RoleBase, worlddir.RoleErosionDomain}
	} else {
		f, resolved, err := worlddir.Select(dir,
			worlddir.RoleClimateWorld,
			worlddir.RoleErosionWorld,
			worlddir.RoleBase)
		if err != nil {
			return nil, nil, err
		}
		w, err = readWorldFile(resolved)
		if err != nil {
			return nil, nil, err
		}
		roles = []string{f.Role}
	}
	if _, ok := m.Find(worlddir.RoleClimateDownscaled); ok {
		if da == nil {
			return nil, nil, fmt.Errorf("simulation: climate-downscaled requires an erosion-domain role")
		}
		downscaledPath, err := m.Path(dir, worlddir.RoleClimateDownscaled)
		if err != nil {
			return nil, nil, err
		}
		ds, err := climate.ReadDownscaled(filepath.Dir(downscaledPath))
		if err != nil {
			return nil, nil, err
		}
		if ds.NodeCount != len(da.Domain.Positions) || ds.DomainPositionsSHA256 != climate.HashPositions(da.Domain.Positions) {
			return nil, nil, fmt.Errorf("simulation: climate-downscaled %s does not match the erosion domain", downscaledPath)
		}
		if _, err := climate.ApplyDownscaledToWorld(w, ds, func(values []float64, components int) ([]float64, error) {
			return da.Domain.ResampleFieldToWorld(w, values, components)
		}, false); err != nil {
			return nil, nil, err
		}
		roles = append(roles, worlddir.RoleClimateDownscaled)
	} else if _, ok := m.Find(worlddir.RoleClimateGrid); ok {
		gridPath, err := m.Path(dir, worlddir.RoleClimateGrid)
		if err != nil {
			return nil, nil, err
		}
		grid, err := climate.Read(filepath.Join(filepath.Dir(gridPath)))
		if err != nil {
			return nil, nil, err
		}
		if _, err := grid.ApplyToWorld(w, "", false); err != nil {
			return nil, nil, err
		}
		roles = append(roles, worlddir.RoleClimateGrid)
	}
	return w, roles, nil
}

func loadWorld(path string) *yaee.World {
	if worlddir.IsWorldDir(path) || isDir(path) {
		w, _, err := loadWorldFromDir(path)
		if err != nil {
			fail(err)
		}
		return w
	}
	resolved, _, err := resolveWorldInput(path)
	if err != nil {
		fail(err)
	}
	w, err := readWorldFile(resolved)
	if err != nil {
		fail(err)
	}
	return w
}

func loadEngine(path string) *simulation.Engine {
	resolved, err := resolveEngineInput(path)
	if err != nil {
		fail(err)
	}
	f, err := os.Open(resolved)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	eng, err := simulation.Read(f)
	if err != nil {
		fail(err)
	}
	return eng
}

func saveEngine(eng *simulation.Engine, path string) {
	if isDir(path) {
		saveEngineToWorldDir(eng, path)
		return
	}
	f, err := os.Create(path)
	if err != nil {
		fail(err)
	}
	if err := eng.Write(f); err != nil {
		f.Close()
		fail(err)
	}
	if err := f.Close(); err != nil {
		fail(err)
	}
}

// saveEngineToWorldDir writes eng at the existing simulation entry's path in
// the world directory, or simulation/sim.json when there is none, then
// registers the entry.
func saveEngineToWorldDir(eng *simulation.Engine, dir string) {
	target := filepath.Join(dir, "simulation", "sim.json")
	var existing worlddir.File
	hasExisting := false
	if worlddir.IsWorldDir(dir) {
		m, err := worlddir.Load(dir)
		if err != nil {
			fail(err)
		}
		if f, ok := m.Find(worlddir.RoleSimulation); ok {
			existing = f
			hasExisting = true
			target = filepath.Join(dir, filepath.FromSlash(f.Path))
		}
	}
	if _, _, err := worlddir.WriteAtomic(target, eng.Write); err != nil {
		fail(err)
	}
	rel, err := relativeToWorld(dir, target)
	if err != nil {
		fail(err)
	}
	entry := worlddir.File{
		Role:    worlddir.RoleSimulation,
		Kind:    worlddir.KindFile,
		Stage:   "simulation",
		Format:  worlddir.FormatSimulation,
		Path:    rel,
		Command: "simulation",
		Version: simulation.Version,
	}
	if hasExisting {
		entry.Inputs = existing.Inputs
		entry.Command = existing.Command
		entry.Version = existing.Version
	}
	if _, err := worlddir.Register(dir, entry); err != nil {
		fail(err)
	}
}

func runCommand(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	in := fs.String("in", "", "input yaee datafile or world directory (required unless -world is set)")
	out := fs.String("out", "", "output simulation artifact or world directory (required unless -world is set)")
	world := fs.String("world", "", "world directory to read the input world from and write simulation/sim.json into")
	seed := fs.Uint64("seed", 1, "master seed")
	years := fs.Int("years", 100, "number of simulated years (steps)")
	cellDegrees := fs.Float64("cell-degrees", 5, "side of one coarse substrate cell, degrees")
	maxSettlements := fs.Int("max-settlements", 0, "cap on initial settlements; 0 means no cap")
	literacy := fs.Float64("literacy-rate", 0.5, "share of literate settlements")
	travelSpeed := fs.Float64("travel-speed", simulation.DefaultConfig().TravelSpeedKmPerDay, "overland telling speed, km/day")
	travelNeighbors := fs.Int("travel-neighbors", simulation.DefaultConfig().TravelNeighbors, "nearest settlements joined per settlement; 0 disables transport")
	tellingMaxHops := fs.Int("telling-max-hops", simulation.DefaultConfig().TellingMaxHops, "maximum hops a telling may travel")
	tellingDecay := fs.Float64("telling-decay", simulation.DefaultConfig().TellingDecay, "confidence multiplier per relay hop")
	tellingDrift := fs.Float64("telling-drift", simulation.DefaultConfig().TellingDrift, "relative standard deviation of numeric drift per relay hop")
	famineFear := fs.Float64("famine-fear-penalty", simulation.DefaultConfig().FamineFearGrowthPenalty, "share of growth removed at full famine_nearby confidence")
	lakeMinDepth := fs.Float64("lake-min-depth", simulation.DefaultConfig().LakeMinDepthKm, "least lake depth for a lake sample, km")
	waterConsumption := fs.Float64("water-consumption", simulation.DefaultConfig().WaterConsumptionPerCapita, "water consumed per person per year, person-years")
	waterYield := fs.Float64("water-yield", simulation.DefaultConfig().WaterYieldPerCapita, "water produced per person per year at supply factor 1, person-years")
	fuelConsumption := fs.Float64("fuel-consumption", simulation.DefaultConfig().FuelConsumptionPerCapita, "fuel consumed per person per year, person-years")
	fuelYield := fs.Float64("fuel-yield", simulation.DefaultConfig().FuelYieldPerCapita, "fuel produced per person per year at supply factor 1, person-years")
	scarcityMortality := fs.Float64("scarcity-mortality", simulation.DefaultConfig().ScarcityMortality, "share of population dying in one step at total absence of water or fuel")
	gameRegeneration := fs.Float64("game-regeneration", simulation.DefaultConfig().GameRegeneration, "share of the game gap regenerated per step, 0 to 1")
	forestRegeneration := fs.Float64("forest-regeneration", simulation.DefaultConfig().ForestRegeneration, "share of the forest gap regenerated per step, 0 to 1")
	gameHarvestAtCapacity := fs.Float64("game-harvest-at-capacity", simulation.DefaultConfig().GameHarvestAtCapacity, "share of game harvested per step at full population pressure, 0 to 1")
	forestHarvestAtCapacity := fs.Float64("forest-harvest-at-capacity", simulation.DefaultConfig().ForestHarvestAtCapacity, "share of forest harvested per step at full population pressure, 0 to 1")
	gameYield := fs.Float64("game-yield", simulation.DefaultConfig().GameYieldPerCapita, "wild food produced per person per year at game density 1, person-years")
	depletionThreshold := fs.Float64("depletion-threshold", simulation.DefaultConfig().DepletionThreshold, "share of carrying density below which a stock is depleted, > 0 and <= 1")
	migrationRate := fs.Float64("migration-rate", simulation.DefaultConfig().MigrationRate, "share of a completely unsatisfied settlement's population that may leave per step, 0 to 1")
	satelliteRadiusKm := fs.Float64("satellite-radius-km", simulation.DefaultConfig().SatelliteRadiusKm, "maximum distance from a parent settlement to a satellite target cell, km; 0 disables")
	satellitePressure := fs.Float64("satellite-pressure", simulation.DefaultConfig().SatellitePressure, "share of effective carrying capacity at which a satisfied settlement may found a satellite, > 0 and <= 1")
	raidChance := fs.Float64("raid-chance", simulation.DefaultConfig().RaidChance, "probability per step that a scarce settlement raids a richer neighbour, 0 to 1; 0 disables raids")
	raidShare := fs.Float64("raid-share", simulation.DefaultConfig().RaidShare, "share of population raiding and share of defender food sought, > 0 and <= 1")
	raidMortality := fs.Float64("raid-mortality", simulation.DefaultConfig().RaidMortality, "share of the raiding party that dies on each side of a raid, 0 to 1")
	beliefDecay := fs.Float64("belief-decay", simulation.DefaultConfig().BeliefDecayPerStep, "share of confidence a telling-derived belief loses per step without new evidence, 0 to 1")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *world != "" && *out != "" {
		return usageError{msg: "run: -out and -world are mutually exclusive"}
	}
	inPath := *in
	if inPath == "" && *world != "" {
		inPath = *world
	}
	outPath := *out
	if outPath == "" && *world != "" {
		outPath = filepath.Join(*world, "simulation", "sim.json")
	}
	if inPath == "" || outPath == "" {
		return usageError{msg: "run needs -in and -out"}
	}
	if *years < 0 {
		return fmt.Errorf("-years must not be negative")
	}
	var w *yaee.World
	var usedRoles []string
	if worlddir.IsWorldDir(inPath) || isDir(inPath) {
		var err error
		w, usedRoles, err = loadWorldFromDir(inPath)
		if err != nil {
			return err
		}
	} else {
		resolved, role, err := resolveWorldInput(inPath)
		if err != nil {
			return err
		}
		w, err = readWorldFile(resolved)
		if err != nil {
			return err
		}
		if role != "" {
			usedRoles = []string{role}
		}
	}
	cfg := simulation.DefaultConfig()
	cfg.Seed = *seed
	cfg.CellDegrees = *cellDegrees
	cfg.MaxSettlements = *maxSettlements
	cfg.LiteracyRate = *literacy
	cfg.TravelSpeedKmPerDay = *travelSpeed
	cfg.TravelNeighbors = *travelNeighbors
	cfg.TellingMaxHops = *tellingMaxHops
	cfg.TellingDecay = *tellingDecay
	cfg.TellingDrift = *tellingDrift
	cfg.FamineFearGrowthPenalty = *famineFear
	cfg.LakeMinDepthKm = *lakeMinDepth
	cfg.WaterConsumptionPerCapita = *waterConsumption
	cfg.WaterYieldPerCapita = *waterYield
	cfg.FuelConsumptionPerCapita = *fuelConsumption
	cfg.FuelYieldPerCapita = *fuelYield
	cfg.ScarcityMortality = *scarcityMortality
	cfg.GameRegeneration = *gameRegeneration
	cfg.ForestRegeneration = *forestRegeneration
	cfg.GameHarvestAtCapacity = *gameHarvestAtCapacity
	cfg.ForestHarvestAtCapacity = *forestHarvestAtCapacity
	cfg.GameYieldPerCapita = *gameYield
	cfg.DepletionThreshold = *depletionThreshold
	cfg.MigrationRate = *migrationRate
	cfg.SatelliteRadiusKm = *satelliteRadiusKm
	cfg.SatellitePressure = *satellitePressure
	cfg.RaidChance = *raidChance
	cfg.RaidShare = *raidShare
	cfg.RaidMortality = *raidMortality
	cfg.BeliefDecayPerStep = *beliefDecay
	eng, err := simulation.New(w, cfg)
	if err != nil {
		return err
	}
	if err := eng.Advance(ctx, *years); err != nil {
		return err
	}
	if *world != "" {
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
	}
	saveEngine(eng, outPath)
	if *world != "" {
		rel, err := relativeToWorld(*world, outPath)
		if err != nil {
			return err
		}
		entry := worlddir.File{
			Role:    worlddir.RoleSimulation,
			Kind:    worlddir.KindFile,
			Stage:   "simulation",
			Format:  worlddir.FormatSimulation,
			Path:    rel,
			Command: "simulation run",
			Version: simulation.Version,
		}
		if len(usedRoles) > 0 {
			entry.Inputs = usedRoles
		}
		if _, err := worlddir.Register(*world, entry); err != nil {
			return err
		}
	} else if isDir(outPath) {
		m, err := worlddir.Load(outPath)
		if err != nil {
			return err
		}
		if existing, ok := m.Find(worlddir.RoleSimulation); ok {
			var inputs []string
			for _, role := range usedRoles {
				if _, has := m.Find(role); has {
					inputs = append(inputs, role)
				}
			}
			existing.Inputs = nil
			if len(inputs) > 0 {
				existing.Inputs = inputs
			}
			existing.Command = "simulation run"
			existing.Version = simulation.Version
			if _, err := worlddir.Register(outPath, existing); err != nil {
				return err
			}
		}
	}
	writeJSON(map[string]any{
		"branch":           eng.BranchName(),
		"time_days":        eng.Now(),
		"settlements":      len(eng.Settlements()),
		"events":           len(eng.Events()),
		"substrate_hash":   eng.Substrate().Hash,
		"substrate_cells":  len(eng.Substrate().Cells),
		"substrate_height": eng.Substrate().HeightAttribute,
	})
	return nil
}

func queryCommand(args []string) error {
	fs := flag.NewFlagSet("query", flag.ContinueOnError)
	in := fs.String("in", "", "simulation artifact (required)")
	view := fs.String("view", "truth", "truth, record, or belief")
	property := fs.String("property", "population", "population or famine_cause")
	subject := fs.String("settlement", "", "settlement id; empty means every settlement")
	asOf := fs.Int64("as-of-days", 0, "latest state at or before this day; 0 means current time")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "query needs -in"}
	}
	eng := loadEngine(*in)
	res, err := eng.Query(simulation.FactQuery{
		Subject:  *subject,
		Property: *property,
		View:     simulation.View(*view),
		AsOf:     simulation.Time(*asOf),
	})
	if err != nil {
		return err
	}
	writeJSON(res)
	return nil
}

func eventsCommand(args []string) error {
	fs := flag.NewFlagSet("events", flag.ContinueOnError)
	in := fs.String("in", "", "simulation artifact (required)")
	subject := fs.String("settlement", "", "settlement id")
	typ := fs.String("type", "", "event type")
	minImportance := fs.Float64("min-importance", 0, "least importance")
	recordedOnly := fs.Bool("recorded-only", false, "keep only recorded events")
	from := fs.Int64("from-days", 0, "first day, inclusive")
	to := fs.Int64("to-days", 0, "last day, inclusive; 0 means current time")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "events needs -in"}
	}
	eng := loadEngine(*in)
	evs := eng.QueryEvents(simulation.EventQuery{
		Subject:       *subject,
		Type:          simulation.EventType(*typ),
		MinImportance: *minImportance,
		RecordedOnly:  *recordedOnly,
		From:          simulation.Time(*from),
		To:            simulation.Time(*to),
	})
	writeJSON(evs)
	return nil
}

func changesCommand(args []string) error {
	fs := flag.NewFlagSet("changes", flag.ContinueOnError)
	in := fs.String("in", "", "simulation artifact (required)")
	subject := fs.String("subject", "", "only changes to this entity or settlement id")
	mechanism := fs.String("mechanism", "", "only changes made by this mechanism")
	field := fs.String("field", "", "only changes to this field, such as population or game")
	from := fs.Int64("from-days", 0, "first day, inclusive")
	to := fs.Int64("to-days", 0, "last day, inclusive; 0 means current time")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "changes needs -in"}
	}
	eng := loadEngine(*in)
	changes := eng.QueryChanges(simulation.ChangeQuery{
		Subject:   *subject,
		Mechanism: *mechanism,
		Field:     *field,
		From:      simulation.Time(*from),
		To:        simulation.Time(*to),
	})
	writeJSON(changes)
	return nil
}

func logCommand(args []string) error {
	fs := flag.NewFlagSet("log", flag.ContinueOnError)
	in := fs.String("in", "", "simulation artifact (required)")
	subject := fs.String("settlement", "", "settlement id")
	view := fs.String("view", "truth", "truth (every event) or record (recorded events only)")
	typ := fs.String("type", "", "event type")
	minImportance := fs.Float64("min-importance", 0, "least importance")
	from := fs.Int64("from-days", 0, "first day, inclusive")
	to := fs.Int64("to-days", 0, "last day, inclusive; 0 means current time")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "log needs -in"}
	}
	if *view != "truth" && *view != "record" {
		return usageError{msg: "-view must be truth or record"}
	}
	eng := loadEngine(*in)
	evs := eng.QueryEvents(simulation.EventQuery{
		Subject:       *subject,
		Type:          simulation.EventType(*typ),
		MinImportance: *minImportance,
		RecordedOnly:  *view == "record",
		From:          simulation.Time(*from),
		To:            simulation.Time(*to),
	})
	for _, ev := range evs {
		fmt.Println(formatEventLine(ev))
	}
	return nil
}

// formatEventLine renders one event as a single plain-text line.
func formatEventLine(ev simulation.Event) string {
	var b strings.Builder
	fmt.Fprintf(&b, "day %d (%.1fy) %s %s", ev.Time, float64(ev.Time)/float64(simulation.DaysPerYear), ev.ID, ev.Type)
	if len(ev.Subjects) > 0 {
		fmt.Fprintf(&b, " %s", strings.Join(ev.Subjects, ","))
	}
	b.WriteString(":")

	parts := make([]string, 0, len(ev.Before)+len(ev.After)+3)
	after := make(map[string]float64, len(ev.After))
	for _, f := range ev.After {
		after[f.Name] = f.Value
	}
	seen := make(map[string]bool, len(ev.Before))
	for _, f := range ev.Before {
		seen[f.Name] = true
		if v, ok := after[f.Name]; ok {
			parts = append(parts, fmt.Sprintf("%s %.2f -> %.2f", f.Name, f.Value, v))
		} else {
			parts = append(parts, fmt.Sprintf("%s %.2f -> (removed)", f.Name, f.Value))
		}
	}
	for _, f := range ev.After {
		if seen[f.Name] {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s=%.2f", f.Name, f.Value))
	}
	if ev.Cause != "" {
		parts = append(parts, "cause="+string(ev.Cause))
	}
	if ev.Detail["name"] != "" {
		parts = append(parts, fmt.Sprintf("name=%q", ev.Detail["name"]))
	}
	parts = append(parts, fmt.Sprintf("importance=%.2f", ev.Importance))
	if ev.Recorded {
		parts = append(parts, "recorded=true")
	}
	fmt.Fprintf(&b, " %s", strings.Join(parts, ", "))
	return b.String()
}

func mechanismsCommand(args []string) error {
	fs := flag.NewFlagSet("mechanisms", flag.ContinueOnError)
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	writeJSON(simulation.Mechanisms())
	return nil
}

func entitiesCommand(args []string) error {
	fs := flag.NewFlagSet("entities", flag.ContinueOnError)
	in := fs.String("in", "", "simulation artifact (required)")
	kind := fs.String("kind", "", "only entities of this kind")
	relation := fs.String("relation", "", "only relations of this kind")
	entityID := fs.String("entity", "", "only this entity and its relations")
	asOf := fs.Int64("as-of-days", 0, "show relations active at this day; 0 means current time")
	allRelations := fs.Bool("all-relations", false, "show ended relations too")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "entities needs -in"}
	}
	eng := loadEngine(*in)
	entities := []simulation.Entity{}
	for _, en := range eng.Entities() {
		if *kind != "" && en.Kind != *kind {
			continue
		}
		if *entityID != "" && en.ID != *entityID {
			continue
		}
		entities = append(entities, en)
	}
	var candidates []simulation.Relation
	if *allRelations {
		candidates = eng.Relations()
	} else {
		candidates = eng.QueryRelations(simulation.RelationQuery{AsOf: simulation.Time(*asOf)})
	}
	relations := []simulation.Relation{}
	for _, r := range candidates {
		if *relation != "" && r.Kind != *relation {
			continue
		}
		if *entityID != "" && r.From != *entityID && r.To != *entityID {
			continue
		}
		relations = append(relations, r)
	}
	writeJSON(struct {
		Entities  []simulation.Entity   `json:"entities"`
		Relations []simulation.Relation `json:"relations"`
	}{entities, relations})
	return nil
}

func addEntityCommand(args []string) error {
	fs := flag.NewFlagSet("add-entity", flag.ContinueOnError)
	in := fs.String("in", "", "input simulation artifact (required)")
	out := fs.String("out", "", "output simulation artifact (required)")
	kind := fs.String("kind", "", "entity kind, such as people, polity, institution, person (required)")
	name := fs.String("name", "", "display name")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" || *out == "" || *kind == "" {
		return usageError{msg: "add-entity needs -in, -out, and -kind"}
	}
	eng := loadEngine(*in)
	en, err := eng.AddEntity(*kind, *name)
	if err != nil {
		return err
	}
	saveEngine(eng, *out)
	writeJSON(en)
	return nil
}

func addRelationCommand(args []string) error {
	fs := flag.NewFlagSet("add-relation", flag.ContinueOnError)
	in := fs.String("in", "", "input simulation artifact (required)")
	out := fs.String("out", "", "output simulation artifact (required)")
	kind := fs.String("kind", "", "relation kind, such as controls, claims, member_of, subject_of, meets_at (required)")
	from := fs.String("from", "", "source entity id (required)")
	to := fs.String("to", "", "target entity id (required)")
	strength := fs.Float64("strength", 1, "relation strength, 0 to 1")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" || *out == "" || *kind == "" || *from == "" || *to == "" {
		return usageError{msg: "add-relation needs -in, -out, -kind, -from, and -to"}
	}
	eng := loadEngine(*in)
	r, err := eng.AddRelation(*kind, *from, *to, *strength)
	if err != nil {
		return err
	}
	saveEngine(eng, *out)
	writeJSON(r)
	return nil
}

func endRelationCommand(args []string) error {
	fs := flag.NewFlagSet("end-relation", flag.ContinueOnError)
	in := fs.String("in", "", "input simulation artifact (required)")
	out := fs.String("out", "", "output simulation artifact (required)")
	id := fs.String("relation", "", "relation id (required)")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" || *out == "" || *id == "" {
		return usageError{msg: "end-relation needs -in, -out, and -relation"}
	}
	eng := loadEngine(*in)
	r, err := eng.EndRelation(*id)
	if err != nil {
		return err
	}
	saveEngine(eng, *out)
	writeJSON(r)
	return nil
}

func beliefsCommand(args []string) error {
	fs := flag.NewFlagSet("beliefs", flag.ContinueOnError)
	in := fs.String("in", "", "simulation artifact (required)")
	holder := fs.String("holder", "", "entity id holding the belief")
	proposition := fs.String("proposition", "", "belief proposition, such as population or famine_cause")
	asOf := fs.Int64("as-of-days", 0, "beliefs as of this day; 0 means current time")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "beliefs needs -in"}
	}
	eng := loadEngine(*in)
	beliefs := eng.QueryBeliefs(simulation.BeliefQuery{
		Holder:      *holder,
		Proposition: *proposition,
		AsOf:        simulation.Time(*asOf),
	})
	writeJSON(beliefs)
	return nil
}

func setBeliefCommand(args []string) error {
	fs := flag.NewFlagSet("set-belief", flag.ContinueOnError)
	in := fs.String("in", "", "input simulation artifact (required)")
	out := fs.String("out", "", "output simulation artifact (required)")
	holder := fs.String("holder", "", "entity id holding the belief (required)")
	proposition := fs.String("proposition", "", "belief proposition (required)")
	label := fs.String("label", "", "categorical content of the belief")
	numeric := fs.Float64("numeric", 0, "numeric content of the belief")
	confidence := fs.Float64("confidence", 0.5, "confidence, 0 to 1")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" || *out == "" || *holder == "" || *proposition == "" {
		return usageError{msg: "set-belief needs -in, -out, -holder, and -proposition"}
	}
	eng := loadEngine(*in)
	b, err := eng.SetBelief(*holder, *proposition, *label, *numeric, *confidence)
	if err != nil {
		return err
	}
	saveEngine(eng, *out)
	writeJSON(b)
	return nil
}

func tellCommand(args []string) error {
	fs := flag.NewFlagSet("tell", flag.ContinueOnError)
	in := fs.String("in", "", "input simulation artifact (required)")
	out := fs.String("out", "", "output simulation artifact (required)")
	from := fs.String("from", "", "sending settlement id (required)")
	proposition := fs.String("proposition", "", "belief proposition (required)")
	label := fs.String("label", "", "categorical content of the telling")
	numeric := fs.Float64("numeric", 0, "numeric content of the telling")
	confidence := fs.Float64("confidence", 0.5, "confidence, 0 to 1")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" || *out == "" || *from == "" || *proposition == "" {
		return usageError{msg: "tell needs -in, -out, -from, and -proposition"}
	}
	eng := loadEngine(*in)
	ts, err := eng.Tell(*from, *proposition, *label, *numeric, *confidence)
	if err != nil {
		return err
	}
	saveEngine(eng, *out)
	writeJSON(ts)
	return nil
}

func recordsCommand(args []string) error {
	fs := flag.NewFlagSet("records", flag.ContinueOnError)
	in := fs.String("in", "", "simulation artifact (required)")
	event := fs.String("event", "", "event id")
	typ := fs.String("type", "", "event type")
	author := fs.String("author", "", "author entity id")
	medium := fs.String("medium", "", "medium")
	asOf := fs.Int64("as-of-days", 0, "records written at or before this day; 0 means now")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "records needs -in"}
	}
	eng := loadEngine(*in)
	recs := eng.QueryRecords(simulation.RecordQuery{
		EventID:   simulation.EventID(*event),
		EventType: simulation.EventType(*typ),
		Author:    *author,
		Medium:    *medium,
		AsOf:      simulation.Time(*asOf),
	})
	writeJSON(recs)
	return nil
}

func addRecordCommand(args []string) error {
	fs := flag.NewFlagSet("add-record", flag.ContinueOnError)
	in := fs.String("in", "", "input simulation artifact (required)")
	out := fs.String("out", "", "output simulation artifact (required)")
	event := fs.String("event", "", "event id (required)")
	medium := fs.String("medium", "", "medium (required)")
	author := fs.String("author", "", "author entity id")
	claim := fs.String("claim", "", "written claim")
	numeric := fs.Float64("numeric", 0, "numeric content")
	label := fs.String("label", "", "categorical content")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" || *out == "" || *event == "" || *medium == "" {
		return usageError{msg: "add-record needs -in, -out, -event, and -medium"}
	}
	eng := loadEngine(*in)
	rec, err := eng.AddRecord(simulation.Record{
		EventID: simulation.EventID(*event),
		Author:  *author,
		Medium:  *medium,
		Claim:   *claim,
		Numeric: *numeric,
		Label:   *label,
	})
	if err != nil {
		return err
	}
	saveEngine(eng, *out)
	writeJSON(rec)
	return nil
}

func travelCommand(args []string) error {
	fs := flag.NewFlagSet("travel", flag.ContinueOnError)
	in := fs.String("in", "", "simulation artifact (required)")
	from := fs.String("from", "", "only edges from this settlement")
	to := fs.String("to", "", "only edges to this settlement")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "travel needs -in"}
	}
	eng := loadEngine(*in)
	edges := []simulation.TravelEdge{}
	for _, edge := range eng.TravelEdges() {
		if *from != "" && edge.From != *from {
			continue
		}
		if *to != "" && edge.To != *to {
			continue
		}
		edges = append(edges, edge)
	}
	writeJSON(edges)
	return nil
}

func tellingsCommand(args []string) error {
	fs := flag.NewFlagSet("tellings", flag.ContinueOnError)
	in := fs.String("in", "", "simulation artifact (required)")
	from := fs.String("from", "", "sending settlement id")
	to := fs.String("to", "", "receiving settlement id")
	proposition := fs.String("proposition", "", "what the telling is about")
	sentBy := fs.Int64("sent-by-days", 0, "only tellings sent at or before this day; 0 means now")
	arrivedBy := fs.Int64("arrived-by-days", 0, "only tellings that arrived at or before this day")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "tellings needs -in"}
	}
	eng := loadEngine(*in)
	ts := eng.QueryTellings(simulation.TellingQuery{
		From:        *from,
		To:          *to,
		Proposition: *proposition,
		SentBy:      simulation.Time(*sentBy),
		ArrivedBy:   simulation.Time(*arrivedBy),
	})
	writeJSON(ts)
	return nil
}

// writeJSONFile writes v as indented JSON to path, or to standard output when
// path is empty.
func writeJSONFile(v any, path string) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if path == "" {
		_, err = os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func riversCommand(args []string) error {
	fs := flag.NewFlagSet("rivers", flag.ContinueOnError)
	in := fs.String("in", "", "input yaee datafile (required)")
	out := fs.String("out", "", "output JSON file; empty means standard output")
	minDrainage := fs.Float64("min-drainage-km2", simulation.DefaultConfig().RiverMinDrainageKm2, "least drainage area for a river sample, km²")
	summaryOnly := fs.Bool("summary-only", false, "omit the segments and print only the counts")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "rivers needs -in"}
	}
	w := loadWorld(*in)
	rm, err := simulation.NewRiverMap(w, *minDrainage)
	if err != nil {
		return err
	}
	if *summaryOnly {
		summary := struct {
			Samples        int     `json:"samples"`
			LandSamples    int     `json:"land_samples"`
			MinDrainageKm2 float64 `json:"min_drainage_km2"`
			RiverSamples   int     `json:"river_samples"`
		}{rm.Samples, rm.LandSamples, rm.MinDrainageKm2, rm.RiverSamples}
		return writeJSONFile(summary, *out)
	}
	return writeJSONFile(rm, *out)
}

func lakesCommand(args []string) error {
	fs := flag.NewFlagSet("lakes", flag.ContinueOnError)
	in := fs.String("in", "", "input yaee datafile (required)")
	out := fs.String("out", "", "output JSON file; empty means standard output")
	minDepth := fs.Float64("min-depth-km", simulation.DefaultConfig().LakeMinDepthKm, "least lake depth for a lake sample, km")
	summaryOnly := fs.Bool("summary-only", false, "omit the segments and print only the counts")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "lakes needs -in"}
	}
	w := loadWorld(*in)
	lm, err := simulation.NewLakeMap(w, *minDepth)
	if err != nil {
		return err
	}
	if *summaryOnly {
		summary := struct {
			Samples     int     `json:"samples"`
			LandSamples int     `json:"land_samples"`
			MinDepthKm  float64 `json:"min_depth_km"`
			LakeSamples int     `json:"lake_samples"`
			MaxDepthKm  float64 `json:"max_depth_km"`
		}{lm.Samples, lm.LandSamples, lm.MinDepthKm, lm.LakeSamples, lm.MaxDepthKm}
		return writeJSONFile(summary, *out)
	}
	return writeJSONFile(lm, *out)
}

func substrateCommand(args []string) error {
	fs := flag.NewFlagSet("substrate", flag.ContinueOnError)
	in := fs.String("in", "", "simulation artifact (required)")
	out := fs.String("out", "", "output JSON file; empty means standard output")
	riversOnly := fs.Bool("rivers-only", false, "only cells with at least one river sample")
	lakesOnly := fs.Bool("lakes-only", false, "only cells with at least one lake sample")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" {
		return usageError{msg: "substrate needs -in"}
	}
	eng := loadEngine(*in)
	sub := eng.Substrate()
	cells := []simulation.Cell{}
	for _, c := range sub.Cells {
		if *riversOnly && c.RiverSamples == 0 {
			continue
		}
		if *lakesOnly && c.LakeSamples == 0 {
			continue
		}
		cells = append(cells, c)
	}
	view := struct {
		RadiusKm                 float64           `json:"radius_km"`
		CellDegrees              float64           `json:"cell_degrees"`
		Rows                     int               `json:"rows"`
		Cols                     int               `json:"cols"`
		HeightAttribute          string            `json:"height_attribute"`
		TemperatureAttribute     string            `json:"temperature_attribute,omitempty"`
		PrecipitationAttribute   string            `json:"precipitation_attribute,omitempty"`
		DrainageAttribute        string            `json:"drainage_attribute,omitempty"`
		ReceiverAttribute        string            `json:"receiver_attribute,omitempty"`
		RiverMinDrainageKm2      float64           `json:"river_min_drainage_km2"`
		FilledElevationAttribute string            `json:"filled_elevation_attribute,omitempty"`
		LakeDepthAttribute       string            `json:"lake_depth_attribute,omitempty"`
		LakeMinDepthKm           float64           `json:"lake_min_depth_km"`
		FloraAttribute           string            `json:"flora_attribute,omitempty"`
		FaunaAttribute           string            `json:"fauna_attribute,omitempty"`
		Hash                     string            `json:"hash"`
		Cells                    []simulation.Cell `json:"cells"`
	}{
		RadiusKm:                 sub.RadiusKm,
		CellDegrees:              sub.CellDegrees,
		Rows:                     sub.Rows,
		Cols:                     sub.Cols,
		HeightAttribute:          sub.HeightAttribute,
		TemperatureAttribute:     sub.TemperatureAttribute,
		PrecipitationAttribute:   sub.PrecipitationAttribute,
		DrainageAttribute:        sub.DrainageAttribute,
		ReceiverAttribute:        sub.ReceiverAttribute,
		RiverMinDrainageKm2:      sub.RiverMinDrainageKm2,
		FilledElevationAttribute: sub.FilledElevationAttribute,
		LakeDepthAttribute:       sub.LakeDepthAttribute,
		LakeMinDepthKm:           sub.LakeMinDepthKm,
		FloraAttribute:           sub.FloraAttribute,
		FaunaAttribute:           sub.FaunaAttribute,
		Hash:                     sub.Hash,
		Cells:                    cells,
	}
	return writeJSONFile(view, *out)
}

func advanceCommand(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("advance", flag.ContinueOnError)
	in := fs.String("in", "", "input simulation artifact (required)")
	out := fs.String("out", "", "output simulation artifact (required)")
	steps := fs.Int("steps", 1, "number of steps (each of Config.StepDays) to advance")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" || *out == "" {
		return usageError{msg: "advance needs -in and -out"}
	}
	if *steps < 0 {
		return fmt.Errorf("-steps must not be negative")
	}
	eng := loadEngine(*in)
	if err := eng.Advance(ctx, *steps); err != nil {
		return err
	}
	saveEngine(eng, *out)
	writeJSON(map[string]any{
		"branch":    eng.BranchName(),
		"time_days": eng.Now(),
		"events":    len(eng.Events()),
	})
	return nil
}

func explainCommand(args []string) error {
	fs := flag.NewFlagSet("explain", flag.ContinueOnError)
	in := fs.String("in", "", "simulation artifact (required)")
	event := fs.String("event", "", "event id (required)")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" || *event == "" {
		return usageError{msg: "explain needs -in and -event"}
	}
	eng := loadEngine(*in)
	chain, err := eng.Explain(simulation.EventID(*event))
	if err != nil {
		return err
	}
	writeJSON(chain)
	return nil
}

func materializeCommand(args []string) error {
	fs := flag.NewFlagSet("materialize", flag.ContinueOnError)
	in := fs.String("in", "", "input simulation artifact (required)")
	out := fs.String("out", "", "output simulation artifact (required)")
	settlement := fs.String("settlement", "", "settlement id (required)")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" || *out == "" || *settlement == "" {
		return usageError{msg: "materialize needs -in, -out, and -settlement"}
	}
	eng := loadEngine(*in)
	patch, err := eng.Materialize(*settlement)
	if err != nil {
		return err
	}
	saveEngine(eng, *out)
	writeJSON(patch)
	return nil
}

func overrideCommand(args []string) error {
	fs := flag.NewFlagSet("override", flag.ContinueOnError)
	in := fs.String("in", "", "input simulation artifact (required)")
	out := fs.String("out", "", "output simulation artifact (required)")
	settlement := fs.String("settlement", "", "settlement id (required)")
	population := fs.Float64("population", 0, "new population")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" || *out == "" || *settlement == "" {
		return usageError{msg: "override needs -in, -out, and -settlement"}
	}
	eng := loadEngine(*in)
	ev, err := eng.Override(simulation.Override{
		Kind:       simulation.OverridePopulation,
		Settlement: *settlement,
		Population: *population,
	})
	if err != nil {
		return err
	}
	saveEngine(eng, *out)
	writeJSON(ev)
	return nil
}

func branchCommand(args []string) error {
	fs := flag.NewFlagSet("branch", flag.ContinueOnError)
	in := fs.String("in", "", "input simulation artifact (required)")
	out := fs.String("out", "", "output simulation artifact (required)")
	name := fs.String("name", "", "new branch name (required)")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *in == "" || *out == "" || *name == "" {
		return usageError{msg: "branch needs -in, -out, and -name"}
	}
	eng := loadEngine(*in)
	branch, err := eng.Branch(*name)
	if err != nil {
		return err
	}
	saveEngine(branch, *out)
	writeJSON(map[string]any{
		"branch":    branch.BranchName(),
		"time_days": branch.Now(),
		"events":    len(branch.Events()),
	})
	return nil
}
