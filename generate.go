// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package yaee

import (
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/mattrcole/yaee/internal/core/model"
	"github.com/mattrcole/yaee/internal/core/sphere"
	"github.com/mattrcole/yaee/internal/core/world"
	"github.com/mattrcole/yaee/internal/rocks"
	"github.com/mattrcole/yaee/internal/tectonics"
)

// Generate builds the world that cfg describes.
//
// It returns an error wrapping ErrInvalidConfig, and no world, if
// cfg.Validate fails. It returns ctx.Err(), and no world, if ctx is
// cancelled before it finishes; cancellation is noticed within about a
// second at the default scale.
//
// Equal Config values give equal worlds on the same CPU architecture,
// whatever the number of processors. Worlds generated on different
// architectures may differ.
//
// At the default scale Generate takes about 40 seconds on ten processors
// and uses about 800 MB of memory. It may run goroutines, all of which
// have ended when it returns.
func Generate(ctx context.Context, cfg Config) (*World, error) {
	return generate(ctx, cfg, nil, nil)
}

// GenerateWithCheckpoints builds the world that cfg describes, calling
// onCheckpoint once for each requested time in chronological order.
//
// Checkpoints are output requests, not resumable simulation states. Each
// callback receives a complete final World with Config.Duration set to
// the checkpoint time. Its values are the same as Generate with that
// duration, including final elevation noise, rock type, plate motion,
// collision history, and paths. The callback runs synchronously during
// generation; the world is independent of the continuing simulation.
//
// Times must be unique, greater than 0, and no greater than cfg.Duration.
// Each must be an exact multiple of cfg.TimeStep, except cfg.Duration
// itself, which may be a shorter final step. A non-final boundary must
// also be representable so its final step is exactly cfg.TimeStep. Values
// within a few floating-point units of a boundary are treated as that
// boundary; the callback's Config.Duration is the boundary value. Times
// are sorted before callbacks run.
//
// A nil callback is valid only when times is empty. A callback error
// stops generation and is returned. The returned World is the final
// world for cfg; requesting checkpoints does not change it.
func GenerateWithCheckpoints(ctx context.Context, cfg Config, times []float64, onCheckpoint func(*World) error) (*World, error) {
	return generate(ctx, cfg, times, onCheckpoint)
}

func generate(ctx context.Context, cfg Config, times []float64, onCheckpoint func(*World) error) (*World, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	checkpoints, err := validateCheckpoints(cfg, times, onCheckpoint)
	if err != nil {
		return nil, err
	}
	mw, err := newModelWorld(cfg)
	if err != nil {
		return nil, err
	}
	if err := model.Run(ctx, mw, cfg.Seed, stagesWithCheckpoints(cfg, checkpoints, onCheckpoint)); err != nil {
		return nil, err
	}
	return export(ctx, cfg, mw)
}

type checkpoint struct {
	time  float64
	steps int
}

func validateCheckpoints(cfg Config, times []float64, onCheckpoint func(*World) error) ([]checkpoint, error) {
	if len(times) == 0 {
		return nil, nil
	}
	if onCheckpoint == nil {
		return nil, fmt.Errorf("yaee: checkpoint callback is nil")
	}
	out := make([]checkpoint, 0, len(times))
	for _, requested := range times {
		if !(requested > 0) || math.IsNaN(requested) || math.IsInf(requested, 0) {
			return nil, fmt.Errorf("yaee: checkpoint time must be finite and greater than 0, got %v", requested)
		}
		if requested > cfg.Duration {
			return nil, fmt.Errorf("yaee: checkpoint time %g My exceeds Duration %g My", requested, cfg.Duration)
		}
		if requested == cfg.Duration {
			out = append(out, checkpoint{time: requested, steps: tectonics.Steps(requested, cfg.TimeStep)})
			continue
		}
		q := requested / cfg.TimeStep
		n := math.Round(q)
		if !(n >= 1) || n > float64(cfg.Duration/cfg.TimeStep)+1 {
			return nil, fmt.Errorf("yaee: checkpoint time %g My is not on a TimeStep boundary; choose a compatible TimeStep", requested)
		}
		boundary := n * cfg.TimeStep
		tolerance := 4 * math.Max(math.Abs(math.Nextafter(boundary, math.Inf(1))-boundary), math.Abs(math.Nextafter(requested, math.Inf(1))-requested))
		finalStep := boundary - float64(n-1)*cfg.TimeStep
		if math.Abs(requested-boundary) > tolerance || boundary > cfg.Duration || finalStep != cfg.TimeStep {
			return nil, fmt.Errorf("yaee: checkpoint time %g My is not on a TimeStep boundary; choose a compatible TimeStep", requested)
		}
		out = append(out, checkpoint{time: boundary, steps: int(n)})
	}
	slices.SortFunc(out, func(a, b checkpoint) int {
		if a.time < b.time {
			return -1
		}
		if a.time > b.time {
			return 1
		}
		return 0
	})
	for i := 1; i < len(out); i++ {
		if out[i-1].time == out[i].time {
			return nil, fmt.Errorf("yaee: duplicate checkpoint time %g My", out[i].time)
		}
	}
	return out, nil
}

// newModelWorld returns the working data for a valid cfg, before any
// stage has run.
func newModelWorld(cfg Config) (*model.World, error) {
	// The samples and their triangulation are computed once and never
	// change (§6).
	mesh, err := sphere.Triangulate(sphere.FibonacciPoints(sphere.SampleCount(cfg.Radius, cfg.SampleSpacing)))
	if err != nil {
		return nil, fmt.Errorf("yaee: triangulating %d samples: %w", sphere.SampleCount(cfg.Radius, cfg.SampleSpacing), err)
	}

	return model.NewWorld(mesh, model.Params{
		Radius:               cfg.Radius,
		Duration:             cfg.Duration,
		TimeStep:             cfg.TimeStep,
		Plates:               cfg.Plates,
		PlateWarpAmplitude:   cfg.PlateWarpAmplitude,
		PlateWarpFeatureSize: cfg.PlateWarpFeatureSize,

		LandCoverage:            cfg.LandCoverage,
		RidgeElevation:          cfg.RidgeElevation,
		AbyssalElevation:        cfg.AbyssalElevation,
		TrenchElevation:         cfg.TrenchElevation,
		MaxContinentalElevation: cfg.MaxContinentalElevation,

		MaxPlateSpeed: cfg.MaxPlateSpeed,

		OceanicDampening: cfg.OceanicDampening,

		SubductionDistance: cfg.SubductionDistance,
		SubductionUplift:   cfg.SubductionUplift,
		ContinentalErosion: cfg.ContinentalErosion,
		SedimentAccretion:  cfg.SedimentAccretion,

		CollisionPenetration: cfg.CollisionPenetration,
		CollisionDistance:    cfg.CollisionDistance,
		CollisionCoefficient: cfg.CollisionCoefficient,

		RiftingRate: cfg.RiftingRate,

		ElevationNoiseAmplitude:   cfg.ElevationNoiseAmplitude,
		ElevationNoiseFeatureSize: cfg.ElevationNoiseFeatureSize,

		RockNoiseAmplitude:   cfg.RockNoiseAmplitude,
		RockNoiseFeatureSize: cfg.RockNoiseFeatureSize,
		RockReach:            cfg.RockReach,
		RockOrogenyMaxAge:    cfg.RockOrogenyMaxAge,
		RockArcUplift:        cfg.RockArcUplift,
	}), nil
}

// stages returns the stages of generation, in the order they run.
func stages() []model.Stage {
	return stagesWithCheckpoints(Config{}, nil, nil)
}

func stagesWithCheckpoints(cfg Config, checkpoints []checkpoint, onCheckpoint func(*World) error) []model.Stage {
	var simulation tectonics.Simulation
	if len(checkpoints) > 0 {
		simulation.Checkpoints = make([]int, len(checkpoints))
		for i, cp := range checkpoints {
			simulation.Checkpoints[i] = cp.steps
		}
		simulation.OnCheckpoint = func(ctx context.Context, mw *model.World, step int, elapsed float64, needsResample bool) error {
			for _, cp := range checkpoints {
				if cp.steps != step {
					continue
				}
				snapshot := cloneModelWorld(mw)
				snapshot.Duration = cp.time
				if err := tectonics.FinalizeCheckpoint(ctx, snapshot, elapsed, needsResample); err != nil {
					return err
				}
				snapshotConfig := cfg
				snapshotConfig.Duration = cp.time
				if err := model.Run(ctx, snapshot, cfg.Seed, []model.Stage{tectonics.ElevationNoise{}, rocks.RockType{}}); err != nil {
					return err
				}
				world, err := export(ctx, snapshotConfig, snapshot)
				if err != nil {
					return err
				}
				if err := onCheckpoint(world); err != nil {
					return fmt.Errorf("yaee: checkpoint at %g My: %w", cp.time, err)
				}
			}
			return nil
		}
	}
	return []model.Stage{tectonics.Plates{}, tectonics.Crust{}, tectonics.Motion{}, simulation, tectonics.ElevationNoise{}, rocks.RockType{}}
}

// cloneModelWorld makes checkpoint-only stages and finalization independent
// of the simulation that continues after the callback.
func cloneModelWorld(w *model.World) *model.World {
	c := *w
	c.Plate = slices.Clone(w.Plate)
	c.PlateIdentity = slices.Clone(w.PlateIdentity)
	c.PlateLineage = clonePlateLineage(w.PlateLineage)
	c.PlateMotionHistory = slices.Clone(w.PlateMotionHistory)
	c.SubductionFrontHistory = cloneSubductionFrontHistory(w.SubductionFrontHistory)
	c.TectonicEventHistory = cloneTectonicEventHistory(w.TectonicEventHistory)
	c.DomainIDs = slices.Clone(w.DomainIDs)
	c.CrustDomains = slices.Clone(w.CrustDomains)
	c.CrustDomainEvents = slices.Clone(w.CrustDomainEvents)
	c.DomainResamplings = w.DomainResamplings
	c.NextDomainID = w.NextDomainID
	c.DomainsInitialized = w.DomainsInitialized
	c.NextPlateIdentity = w.NextPlateIdentity
	c.PlateAxis = slices.Clone(w.PlateAxis)
	c.PlateSpeed = slices.Clone(w.PlateSpeed)
	c.PlateRotation = slices.Clone(w.PlateRotation)
	c.PlateOceanAge = slices.Clone(w.PlateOceanAge)
	c.CrustType = slices.Clone(w.CrustType)
	c.Thickness = slices.Clone(w.Thickness)
	c.Elevation = slices.Clone(w.Elevation)
	c.OceanicAge = slices.Clone(w.OceanicAge)
	c.RidgeDirection = slices.Clone(w.RidgeDirection)
	c.OrogenyAge = slices.Clone(w.OrogenyAge)
	c.OrogenyType = slices.Clone(w.OrogenyType)
	c.FoldDirection = slices.Clone(w.FoldDirection)
	c.Subducted = slices.Clone(w.Subducted)
	c.Uplift = slices.Clone(w.Uplift)
	c.SubductionUpliftBudget = slices.Clone(w.SubductionUpliftBudget)
	c.CollisionUpliftBudget = slices.Clone(w.CollisionUpliftBudget)
	c.ErosionBudget = slices.Clone(w.ErosionBudget)
	c.OceanDampeningBudget = slices.Clone(w.OceanDampeningBudget)
	c.TrenchFormationBudget = slices.Clone(w.TrenchFormationBudget)
	c.SedimentAccretionBudget = slices.Clone(w.SedimentAccretionBudget)
	c.SubductionShorteningProxy = slices.Clone(w.SubductionShorteningProxy)
	c.SubductionLateralProxy = slices.Clone(w.SubductionLateralProxy)
	c.SubductionProxyAvailability = slices.Clone(w.SubductionProxyAvailability)
	c.Trench = slices.Clone(w.Trench)
	c.RockType = slices.Clone(w.RockType)
	c.CollisionEvents = slices.Clone(w.CollisionEvents)
	c.CollisionShorteningProxies = make([]model.CollisionShorteningProxy, len(w.CollisionShorteningProxies))
	for i, proxy := range w.CollisionShorteningProxies {
		c.CollisionShorteningProxies[i] = proxy
		c.CollisionShorteningProxies[i].CollisionEvents = slices.Clone(proxy.CollisionEvents)
		c.CollisionShorteningProxies[i].LineageEvents = slices.Clone(proxy.LineageEvents)
	}
	c.CollisionTrace = make([][]model.CollisionTrace, len(w.CollisionTrace))
	for i := range w.CollisionTrace {
		c.CollisionTrace[i] = slices.Clone(w.CollisionTrace[i])
	}
	return &c
}

func clonePlateLineage(events []model.PlateLineageEvent) []model.PlateLineageEvent {
	cloned := slices.Clone(events)
	for i := range cloned {
		cloned[i].Children = slices.Clone(events[i].Children)
	}
	return cloned
}

func cloneSubductionFrontHistory(history []model.SubductionFrontSnapshot) []model.SubductionFrontSnapshot {
	cloned := slices.Clone(history)
	for i := range cloned {
		cloned[i].Vertices = slices.Clone(history[i].Vertices)
	}
	return cloned
}

func cloneTectonicEventHistory(history []model.TectonicEventSnapshot) []model.TectonicEventSnapshot {
	cloned := slices.Clone(history)
	for i := range cloned {
		cloned[i].Children = slices.Clone(history[i].Children)
		cloned[i].Anchors = slices.Clone(history[i].Anchors)
		cloned[i].Components = slices.Clone(history[i].Components)
		for j := range cloned[i].Components {
			cloned[i].Components[j].Vertices = slices.Clone(history[i].Components[j].Vertices)
		}
	}
	return cloned
}

// export copies the working data into a World.
func export(ctx context.Context, cfg Config, mw *model.World) (*World, error) {
	w := &World{
		Config:    cfg,
		Version:   version.String(),
		Positions: make([][3]float64, len(mw.Mesh.Points)),
		Triangles: make([][3]int32, mw.Mesh.NumTriangles()),
	}
	for i, p := range mw.Mesh.Points {
		w.Positions[i] = [3]float64{p.X, p.Y, p.Z}
	}
	for t := range w.Triangles {
		w.Triangles[t] = [3]int32(mw.Mesh.Tri[3*t : 3*t+3])
	}
	w.Attributes = []Attribute{
		{Name: AttrPlate, Unit: "", Type: Int32, Components: 1, Int32s: mw.Plate},
		{Name: AttrCrustType, Unit: "", Type: Uint8, Components: 1, Uint8s: mw.CrustType},
		{Name: AttrThickness, Unit: "km", Type: Float64, Components: 1, Float64s: mw.Thickness},
		{Name: AttrElevation, Unit: "km", Type: Float64, Components: 1, Float64s: mw.Elevation},
		{Name: AttrOceanicAge, Unit: "My", Type: Float64, Components: 1, Float64s: mw.OceanicAge},
		{Name: AttrRidgeDirection, Unit: "", Type: Float64, Components: 3, Float64s: flatten(mw.RidgeDirection)},
		{Name: AttrOrogenyAge, Unit: "My", Type: Float64, Components: 1, Float64s: mw.OrogenyAge},
		{Name: AttrOrogenyType, Unit: "", Type: Uint8, Components: 1, Uint8s: mw.OrogenyType},
		{Name: AttrFoldDirection, Unit: "", Type: Float64, Components: 3, Float64s: flatten(mw.FoldDirection)},
		{Name: AttrUplift, Unit: "km/My", Type: Float64, Components: 1, Float64s: mw.Uplift},
		{Name: AttrRockType, Unit: "", Type: Uint8, Components: 1, Uint8s: mw.RockType},
		{Name: AttrSubductionUpliftBudget, Unit: "km", Type: Float64, Components: 1, Float64s: mw.SubductionUpliftBudget},
		{Name: AttrCollisionUpliftBudget, Unit: "km", Type: Float64, Components: 1, Float64s: mw.CollisionUpliftBudget},
		{Name: AttrErosionBudget, Unit: "km", Type: Float64, Components: 1, Float64s: mw.ErosionBudget},
		{Name: AttrOceanDampeningBudget, Unit: "km", Type: Float64, Components: 1, Float64s: mw.OceanDampeningBudget},
		{Name: AttrTrenchFormationBudget, Unit: "km", Type: Float64, Components: 1, Float64s: mw.TrenchFormationBudget},
		{Name: AttrSedimentAccretionBudget, Unit: "km", Type: Float64, Components: 1, Float64s: mw.SedimentAccretionBudget},
		{Name: AttrSubductionShorteningProxy, Unit: "km", Type: Float64, Components: 3, Float64s: flatten(mw.SubductionShorteningProxy)},
		{Name: AttrSubductionLateralProxy, Unit: "km", Type: Float64, Components: 3, Float64s: flatten(mw.SubductionLateralProxy)},
		{Name: AttrSubductionProxyAvailability, Unit: "", Type: Uint8, Components: 1, Uint8s: mw.SubductionProxyAvailability},
	}
	w.PlateMotions = make([]PlateMotion, mw.NumPlates)
	for k := range w.PlateMotions {
		w.PlateMotions[k] = PlateMotion{
			Axis:         [3]float64{mw.PlateAxis[k].X, mw.PlateAxis[k].Y, mw.PlateAxis[k].Z},
			AngularSpeed: mw.PlateSpeed[k],
		}
	}
	if len(mw.CollisionEvents) > 0 {
		w.CollisionHistory = make([]CollisionEvent, len(mw.CollisionEvents))
		for i, event := range mw.CollisionEvents {
			w.CollisionHistory[i] = CollisionEvent{
				Time:                 event.Time,
				Area:                 event.Area,
				PeakSurge:            event.PeakSurge,
				InfluenceRadius:      event.InfluenceRadius,
				Centroid:             [3]float64{event.Centroid.X, event.Centroid.Y, event.Centroid.Z},
				ConvergenceDirection: [3]float64{event.ConvergenceDirection.X, event.ConvergenceDirection.Y, event.ConvergenceDirection.Z},
				ConvergenceSpeed:     event.ConvergenceSpeed,
			}
		}
		for sample, traces := range mw.CollisionTrace {
			for _, trace := range traces {
				event := &w.CollisionHistory[trace.Event]
				event.Samples = append(event.Samples, CollisionSample{
					Sample:    int32(sample),
					Influence: trace.Influence,
					FoldDirection: [3]float64{
						trace.FoldDirection.X,
						trace.FoldDirection.Y,
						trace.FoldDirection.Z,
					},
				})
			}
		}
	}
	if len(mw.PlateIdentity) > 0 {
		w.PlateLineage = &PlateLineage{
			FinalPlates: make([]uint64, len(mw.PlateIdentity)),
			Events:      make([]PlateLineageEvent, len(mw.PlateLineage)),
		}
		copy(w.PlateLineage.FinalPlates, mw.PlateIdentity)
		for i, event := range mw.PlateLineage {
			w.PlateLineage.Events[i] = PlateLineageEvent{
				Type:              PlateLineageEventType(event.Type),
				Time:              event.Time,
				PlateIdentity:     event.PlateIdentity,
				Children:          slices.Clone(event.Children),
				DonorIdentity:     event.DonorIdentity,
				RecipientIdentity: event.RecipientIdentity,
				CollisionEvent:    event.CollisionEvent,
			}
		}
	}
	w.PlateMotionHistory = make([]PlateMotionInterval, len(mw.PlateMotionHistory))
	for i, interval := range mw.PlateMotionHistory {
		w.PlateMotionHistory[i] = PlateMotionInterval{
			PlateIdentity: interval.PlateIdentity,
			StartTime:     interval.StartTime,
			EndTime:       interval.EndTime,
			Frame:         interval.Frame,
			Rotation:      interval.Rotation,
		}
	}
	w.SubductionFrontHistory = make([]SubductionFrontSnapshot, len(mw.SubductionFrontHistory))
	for i, snapshot := range mw.SubductionFrontHistory {
		vertices := make([]SubductionFrontVertex, len(snapshot.Vertices))
		for j, vertex := range snapshot.Vertices {
			vertices[j] = SubductionFrontVertex{
				Position:        [3]float64{vertex.Position.X, vertex.Position.Y, vertex.Position.Z},
				Normal:          [3]float64{vertex.Normal.X, vertex.Normal.Y, vertex.Normal.Z},
				Tangent:         [3]float64{vertex.Tangent.X, vertex.Tangent.Y, vertex.Tangent.Z},
				NormalSpeed:     vertex.NormalSpeed,
				TangentialSpeed: vertex.TangentialSpeed,
				Flags:           vertex.Flags,
			}
		}
		w.SubductionFrontHistory[i] = SubductionFrontSnapshot{
			ID:                 snapshot.ID,
			Type:               SubductionFrontType(snapshot.Type),
			StartTime:          snapshot.StartTime,
			EndTime:            snapshot.EndTime,
			OverridingIdentity: snapshot.OverridingIdentity,
			DowngoingIdentity:  snapshot.DowngoingIdentity,
			Closed:             snapshot.Closed,
			Vertices:           vertices,
		}
	}
	w.TectonicEventHistory = make([]TectonicEventSnapshot, len(mw.TectonicEventHistory))
	for i, snapshot := range mw.TectonicEventHistory {
		var components []TectonicEventComponent
		if len(snapshot.Components) > 0 {
			components = make([]TectonicEventComponent, len(snapshot.Components))
		}
		for j, component := range snapshot.Components {
			vertices := make([]TectonicEventVertex, len(component.Vertices))
			for k, vertex := range component.Vertices {
				vertices[k] = TectonicEventVertex{
					Position:        [3]float64{vertex.Position.X, vertex.Position.Y, vertex.Position.Z},
					Normal:          [3]float64{vertex.Normal.X, vertex.Normal.Y, vertex.Normal.Z},
					Tangent:         [3]float64{vertex.Tangent.X, vertex.Tangent.Y, vertex.Tangent.Z},
					NormalSpeed:     vertex.NormalSpeed,
					TangentialSpeed: vertex.TangentialSpeed,
					Flags:           vertex.Flags,
				}
			}
			components[j] = TectonicEventComponent{
				Type:          TectonicEventGeometryType(component.Type),
				SideAIdentity: component.SideAIdentity,
				SideBIdentity: component.SideBIdentity,
				Closed:        component.Closed,
				Vertices:      vertices,
			}
		}
		var anchors []TectonicEventAnchor
		if len(snapshot.Anchors) > 0 {
			anchors = make([]TectonicEventAnchor, len(snapshot.Anchors))
		}
		for j, anchor := range snapshot.Anchors {
			anchors[j] = TectonicEventAnchor{
				ChildIdentity: anchor.ChildIdentity,
				Position:      [3]float64{anchor.Position.X, anchor.Position.Y, anchor.Position.Z},
			}
		}
		w.TectonicEventHistory[i] = TectonicEventSnapshot{
			ID:                snapshot.ID,
			Type:              TectonicEventType(snapshot.Type),
			Time:              snapshot.Time,
			CollisionEvent:    snapshot.CollisionEvent,
			DonorIdentity:     snapshot.DonorIdentity,
			RecipientIdentity: snapshot.RecipientIdentity,
			ParentIdentity:    snapshot.ParentIdentity,
			Children:          slices.Clone(snapshot.Children),
			Anchors:           anchors,
			Components:        components,
		}
	}
	w.DeformationHistory = exportDeformationHistory(cfg, mw)
	w.CrustDomainHistory = &CrustDomainHistory{
		FinalSampleIDs:  slices.Clone(mw.DomainIDs),
		Domains:         make([]CrustDomain, len(mw.CrustDomains)),
		Events:          make([]CrustDomainEvent, len(mw.CrustDomainEvents)),
		ResamplingCount: mw.DomainResamplings,
	}
	for i, domain := range mw.CrustDomains {
		w.CrustDomainHistory.Domains[i] = CrustDomain{
			ID:               domain.ID,
			CrustType:        domain.CrustType,
			Origin:           CrustDomainOrigin(domain.Origin),
			CreatedAt:        domain.CreatedAt,
			CreationResample: domain.CreationResample,
			CreationSample:   domain.CreationSample,
			DisappearedAt:    domain.DisappearedAt,
			Disappeared:      domain.HasDisappeared,
		}
	}
	for i, event := range mw.CrustDomainEvents {
		w.CrustDomainHistory.Events[i] = CrustDomainEvent{
			Type:           CrustDomainEventType(event.Type),
			Time:           event.Time,
			DomainID:       event.DomainID,
			Resampling:     event.Resampling,
			CollisionEvent: event.CollisionEvent,
			PlateEvent:     event.PlateEvent,
		}
	}
	var err error
	var meshNormals [][][3]float64
	w.Junctions, w.Paths, meshNormals, err = world.DerivePathsWithNormals(ctx, w.Positions, w.Triangles, mw.Plate, mw.Elevation)
	if err != nil {
		return nil, err
	}
	w.BoundaryKinematics = world.DeriveBoundaryKinematics(w.Paths, meshNormals, w.PlateMotions, cfg.Radius)
	return w, nil
}

func exportDeformationHistory(cfg Config, mw *model.World) *DeformationHistory {
	history := &DeformationHistory{
		CollisionShortening: make([]CollisionShorteningProxy, len(mw.CollisionShorteningProxies)),
		RiftOpening:         make([]RiftOpeningProxy, 0),
	}
	for i, proxy := range mw.CollisionShorteningProxies {
		history.CollisionShortening[i] = CollisionShorteningProxy{
			StartTime:         proxy.StartTime,
			EndTime:           proxy.EndTime,
			DonorIdentity:     proxy.DonorIdentity,
			RecipientIdentity: proxy.RecipientIdentity,
			ShorteningKm:      proxy.ShorteningKm,
			Centroid:          [3]float64{proxy.Centroid.X, proxy.Centroid.Y, proxy.Centroid.Z},
			Direction:         [3]float64{proxy.Direction.X, proxy.Direction.Y, proxy.Direction.Z},
			CollisionEvents:   slices.Clone(proxy.CollisionEvents),
			LineageEvents:     slices.Clone(proxy.LineageEvents),
		}
	}
	for _, event := range mw.TectonicEventHistory {
		if event.Type != model.TectonicEventRiftSplit {
			continue
		}
		proxy := RiftOpeningProxy{
			EventID:   event.ID,
			StartTime: event.Time,
			EndTime:   min(event.Time+cfg.TimeStep, cfg.Duration),
		}
		step := proxy.EndTime - proxy.StartTime
		for componentIndex, component := range event.Components {
			if component.Type != model.TectonicEventPolyline {
				continue
			}
			for vertexIndex, vertex := range component.Vertices {
				record := RiftOpeningVertex{
					Component: uint32(componentIndex),
					Vertex:    uint32(vertexIndex),
				}
				if step > 0 && vertex.Flags&model.TectonicEventNormalAvailable != 0 {
					record.Available = true
					record.OpeningKm = max(0, vertex.NormalSpeed) * step
				}
				proxy.Vertices = append(proxy.Vertices, record)
			}
		}
		history.RiftOpening = append(history.RiftOpening, proxy)
	}
	return history
}

// flatten returns the vectors' components: x, y, z of each in turn.
func flatten(vecs []sphere.Vec) []float64 {
	out := make([]float64, 0, 3*len(vecs))
	for _, v := range vecs {
		out = append(out, v.X, v.Y, v.Z)
	}
	return out
}
