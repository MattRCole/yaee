// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package world

import (
	"fmt"

	"github.com/mattrcole/yaee/internal/core/config"
)

// World is a generated world: a set of samples spread evenly over a
// sphere, the triangulation that connects them, and data for each
// sample.
//
// Samples are numbered from 0. Sample i has position Positions[i] and,
// in each attribute, the Components values starting at index
// i*Components.
//
// Generate and Read return a World whose slices are consistent with one
// another. Treat it as read-only: a World changed by hand may be
// rejected by Write.
type World struct {
	// Config is the configuration that generated the world.
	Config config.Config

	// Version is the version of this library that generated the world,
	// as a semantic version string such as "1.0.0".
	Version string

	// Positions holds each sample's position as a unit vector (x, y, z)
	// from the centre of the sphere, without unit. Its length is the
	// number of samples.
	//
	// The +z axis passes through the north pole. Latitude is asin(z),
	// and longitude is atan2(y, x), east positive. The sample's point at
	// sea level, in km, is its position multiplied by Config.Radius.
	//
	// Sample 0 is the nearest to the north pole and the last sample the
	// nearest to the south pole; z decreases with the sample number.
	Positions [][3]float64

	// Triangles is the Delaunay triangulation of the samples on the
	// sphere. Each element is the sample numbers of one triangle's
	// corners, counter-clockwise as seen from outside the sphere. There
	// are 2N − 4 triangles for N samples, and they cover the sphere
	// without gaps or overlaps.
	//
	// Two samples are neighbours when some triangle has both as corners.
	// Every sample has at least three neighbours.
	Triangles [][3]int32

	// Attributes holds the per-sample data, in a fixed order. Names are
	// unique. Use Attribute to find one by name.
	Attributes []Attribute

	// PlateMotions holds the final motion of each tectonic plate, indexed
	// by the plate numbers in AttrPlate. It is nil when the file has no
	// plate-motion section, as in files written before library version
	// 1.2.0. Generate always provides it.
	PlateMotions []PlateMotion

	// CollisionHistory holds each accreted continental terrane's collision
	// record and its surviving material-following footprint. It is empty
	// when no continental terrane was accreted.
	CollisionHistory []CollisionEvent

	// PlateLineage contains stable plate identities, lifecycle events, and
	// the final-label-to-identity map. It is nil when the file has no PLIN
	// section; Generate always provides it.
	PlateLineage *PlateLineage

	// PlateMotionHistory holds exact per-step rotations joined to stable
	// plate identities. It is nil when the file has no PMOT section;
	// Generate supplies it, including an empty history for Duration 0.
	PlateMotionHistory []PlateMotionInterval

	// SubductionFrontHistory holds independent YAEE-model front snapshots,
	// in simulation-step order. It is nil when the file has no SFRN section;
	// Generate supplies it, including an empty history when no fronts were
	// detected.
	SubductionFrontHistory []SubductionFrontSnapshot

	// TectonicEventHistory holds event-time YAEE-model contact point sets
	// for successful terrane accretions, and one split-generator anchor per
	// child plus any resolvable boundary components for rifts. Event IDs
	// refer to PLIN lifecycle-event indexes. It is nil when TEVT is absent;
	// Generate supplies it, including an empty history.
	TectonicEventHistory []TectonicEventSnapshot

	// DeformationHistory contains model-specific horizontal displacement
	// proxies. It is nil when the optional DPRX section is absent;
	// Generate supplies it, including empty proxy lists.
	DeformationHistory *DeformationHistory

	// CrustDomainHistory contains final per-sample material-origin cohort
	// IDs and cohort lifecycle records. It is nil when the file predates
	// Y5; Generate always supplies it. Historical maps between resamplings
	// are not stored.
	CrustDomainHistory *CrustDomainHistory

	// Junctions holds shared endpoints for Paths, as unit vectors. It is
	// nil when the world has no PATH section, and non-nil (possibly empty)
	// when Paths is present.
	Junctions []PathJunction

	// Paths holds final plate boundaries and the final zero-elevation
	// shoreline. It is nil when the world has no PATH section; Generate
	// always provides path data, even when the list is empty.
	Paths []Path

	// BoundaryKinematics contains final relative-velocity samples for
	// boundary paths, in ascending PATH index order. It is nil when the
	// datafile has no BKIN section. Generate supplies a non-nil slice,
	// including an empty slice when there are no boundary paths.
	BoundaryKinematics []BoundaryPathKinematics
}

// DeformationHistory contains compact, process-attributed horizontal
// displacement proxies. None of its quantities is physical strain.
type DeformationHistory struct {
	// CollisionShortening contains one pair-level closure proxy for each
	// successful collision/accretion detector event.
	CollisionShortening []CollisionShorteningProxy
	// RiftOpening contains the one-step opening proxy after each rift split.
	RiftOpening []RiftOpeningProxy
}

// CrustDomainHistory maps final samples to YAEE-defined crust-material
// origin cohorts and records cohort metadata and supported lifecycle events.
// It does not identify geological provinces, terranes in the geological
// sense, cratons, or ancient provenance.
type CrustDomainHistory struct {
	// FinalSampleIDs contains one stable cohort ID per World.Positions
	// sample. IDs can occupy disconnected regions or cross plate boundaries.
	FinalSampleIDs []uint64
	// Domains contains every cohort created in the run, in ascending ID order.
	Domains []CrustDomain
	// Events records cohort disappearance and collision-transfer links in
	// simulation order. It does not contain historical spatial maps.
	Events []CrustDomainEvent
	// ResamplingCount is the number of resampling operations in the run.
	ResamplingCount uint32
}

// CrustDomainOrigin identifies the YAEE operation that created a cohort.
type CrustDomainOrigin uint8

const (
	// CrustDomainOriginInitial is a connected component of initial crust
	// with one crust type.
	CrustDomainOriginInitial CrustDomainOrigin = 1
	// CrustDomainOriginGapFill is a connected component of oceanic crust
	// created in the resampling gap-fill operation. Not every such component
	// has a geometrically resolvable ridge axis.
	CrustDomainOriginGapFill CrustDomainOrigin = 2
)

// CrustDomain is metadata for one never-reused material-origin cohort.
type CrustDomain struct {
	// ID is a run-local uint64, assigned in deterministic creation order.
	ID uint64
	// CrustType is CrustOceanic or CrustContinental.
	CrustType uint8
	// Origin is CrustDomainOriginInitial or CrustDomainOriginGapFill.
	Origin CrustDomainOrigin
	// CreatedAt is the cohort creation time in My since simulation start.
	CreatedAt float64
	// CreationResample is the zero-based resampling index for ridge cohorts.
	// Initial cohorts use CrustDomainInitialResample.
	CreationResample uint32
	// CreationSample is the lowest sample index of the connected component
	// that created this cohort. It is a deterministic sort key, not a
	// persistent geometric anchor.
	CreationSample uint32
	// DisappearedAt is the resampling time when no sample retained this
	// cohort. It is meaningful only when Disappeared is true.
	DisappearedAt float64
	// Disappeared distinguishes a disappearance at time 0 from no
	// disappearance. Disappearance means no represented samples remain.
	Disappeared bool
}

// CrustDomainInitialResample is the CreationResample value for cohorts
// assigned during initial crust setup.
const CrustDomainInitialResample uint32 = ^uint32(0)

// CrustDomainEventType identifies a recorded material-cohort lifecycle link.
type CrustDomainEventType uint8

const (
	// CrustDomainDisappearance records that no sample represented a cohort
	// after the referenced resampling. It does not identify the cause.
	CrustDomainDisappearance CrustDomainEventType = 1
	// CrustDomainCollisionTransfer links a cohort represented in transferred
	// terrane samples to one COLL and PLIN accretion event.
	CrustDomainCollisionTransfer CrustDomainEventType = 2
)

// CrustDomainEvent links a material cohort to one supported event.
type CrustDomainEvent struct {
	// Type is a CrustDomainEventType.
	Type CrustDomainEventType
	// Time is the event time in My since simulation start.
	Time float64
	// DomainID is the cohort involved.
	DomainID uint64
	// Resampling is the zero-based resampling index for disappearance.
	// Collision-transfer events use CrustDomainInitialResample.
	Resampling uint32
	// CollisionEvent is the zero-based World.CollisionHistory index for a
	// collision transfer. Disappearance uses CrustDomainNoEvent.
	CollisionEvent uint32
	// PlateEvent is the zero-based World.PlateLineage.Events index for a
	// collision transfer. Disappearance uses CrustDomainNoEvent.
	PlateEvent uint32
}

// CrustDomainNoEvent marks an event-reference field that does not apply.
const CrustDomainNoEvent uint32 = ^uint32(0)

// CollisionShorteningProxy is the collision detector's accumulated
// pair-level closing distance, linked to all successful terrane transfers
// recorded for that detected plate-pair event. It is not a local strain.
type CollisionShorteningProxy struct {
	// StartTime and EndTime bound the detector accumulation in My since
	// simulation start. EndTime is the detection/collision step end.
	StartTime, EndTime float64
	// DonorIdentity and RecipientIdentity are stable PLIN identities for
	// the transferred terrane(s), not mutable plate labels.
	DonorIdentity, RecipientIdentity uint64
	// ShorteningKm is the detector's sum of the greatest local continental
	// closing speed per plate pair per simulation step, times step length.
	// It is non-negative and may exceed Config.CollisionPenetration because
	// detection is performed at step ends.
	ShorteningKm float64
	// Centroid is the centroid of the first linked COLL record, or zero
	// if that terrane centroid is undefined.
	Centroid [3]float64
	// Direction is the convergence direction from the first linked COLL
	// event, tangent at its centroid; it is zero when undefined.
	Direction [3]float64
	// CollisionEvents are linked COLL record indexes, in occurrence order.
	CollisionEvents []uint32
	// LineageEvents are corresponding PLIN event indexes, in occurrence
	// order, paired by list position with CollisionEvents.
	LineageEvents []uint32
}

// RiftOpeningProxy is a first-step kinematic projection at one YAEE-model
// split. Its geometry is joined to TectonicEventHistory by EventID and the
// component/vertex indexes below; it is not accumulated extension or strain.
type RiftOpeningProxy struct {
	// EventID is the corresponding PLIN split event and TEVT event ID.
	EventID uint32
	// StartTime and EndTime are the one simulation step immediately after
	// the split, clipped to Config.Duration. At a split at the end of the
	// run they are equal and no opening interval is available.
	StartTime, EndTime float64
	// Vertices contains one record for each event-geometry vertex.
	Vertices []RiftOpeningVertex
}

// RiftOpeningVertex is the normal opening-speed projection for one TEVT
// polyline vertex over the following step.
type RiftOpeningVertex struct {
	// Component and Vertex index TectonicEventHistory[EventID]'s
	// component and vertex.
	Component, Vertex uint32
	// OpeningKm is max(0, TEVT normal speed) times the following-step
	// duration, in km. Zero is a valid available result.
	OpeningKm float64
	// Available is false when the TEVT normal frame is unavailable or the
	// split has no positive-duration following step. Unavailable values
	// have OpeningKm exactly zero.
	Available bool
}

// PlateLineage maps stable plate identities to final plate labels and
// records lifecycle events in deterministic simulation order.
type PlateLineage struct {
	// FinalPlates is indexed by the final plate label in AttrPlate. Each
	// entry is the stable identity of that plate.
	FinalPlates []uint64

	// Events records identity creation, splits, terrane accretions, and
	// disappearance. Times are My since simulation start.
	Events []PlateLineageEvent
}

// PlateLineageEventType identifies one plate identity lifecycle event.
type PlateLineageEventType uint8

const (
	// PlateLineageCreated records an initial plate identity at time zero.
	PlateLineageCreated PlateLineageEventType = iota + 1
	// PlateLineageSplit records a rift split. The parent's identity remains
	// with the first child; Children lists all resulting identities.
	PlateLineageSplit
	// PlateLineageAccreted records a terrane transferred from DonorIdentity
	// to RecipientIdentity, linked to CollisionEvent.
	PlateLineageAccreted
	// PlateLineageDisappeared records an identity that has no samples after
	// a resampling. The implementation does not attribute a cause.
	PlateLineageDisappeared
)

// PlateLineageEvent records an identity relationship using stable IDs,
// never mutable plate labels.
type PlateLineageEvent struct {
	// Type is the lifecycle operation recorded by this event.
	Type PlateLineageEventType

	// Time is the event time in My since simulation start.
	Time float64

	// PlateIdentity is the created or disappeared identity; for a split it
	// is the continuing parent's identity.
	PlateIdentity uint64

	// Children are all resulting split identities in fragment-centroid
	// order; the first is PlateIdentity.
	Children []uint64

	// DonorIdentity and RecipientIdentity are set for accretion events.
	DonorIdentity     uint64
	RecipientIdentity uint64

	// CollisionEvent is the zero-based index in World.CollisionHistory for
	// the accreted terrane, and is meaningful for accretion events only.
	CollisionEvent uint32
}

// PlateMotionInterval is the exact rigid rotation of one stable plate
// identity over one YAEE simulation interval.
//
// The rotation is an active unit quaternion (w, x, y, z) in the fixed
// global sphere axes used by Positions. It maps a unit-vector point at
// StartTime to its position at EndTime. Apply the quaternion to a point as
// q·(0,p)·conjugate(q). To replay successive intervals, apply them in
// increasing time order (the later transform acts on the result of the
// earlier transform). Frame identifies the mesh-resampling epoch at the
// interval start; it increments after each resampling, but does not change
// the fixed global coordinate axes or require a coordinate conversion.
//
// This is plate motion only. It does not assert that a hotspot, plume, or
// other persistent source exists; preserve crustal-domain trajectories
// through collision/accretion; or provide event-time boundary geometry.
// The history is piecewise at YAEE's actual simulation intervals, not a
// reconstruction from PLAT's endpoint rotation.
type PlateMotionInterval struct {
	// PlateIdentity is the stable identity defined by PlateLineage.
	PlateIdentity uint64

	// StartTime and EndTime are the interval bounds in My since simulation
	// start. EndTime is greater than StartTime.
	StartTime, EndTime float64

	// Frame is the resampling epoch at StartTime; the initial epoch is 0.
	Frame uint32

	// Rotation is an active global-frame unit quaternion (w, x, y, z).
	Rotation [4]float64
}

// SubductionFrontSnapshot is one ordered component of a YAEE-model
// subduction front at the end of one simulation step. Its time support is
// [StartTime, EndTime], but its geometry and local frame are sampled at
// EndTime. Records in different steps are independent: IDs are local to
// their step and do not identify an episode or track.
//
// The record is a tectonic cue only. It does not claim a trench, fault,
// suture, mountain belt, subduction episode, geological observation, or
// physical slab geometry.
type SubductionFrontSnapshot struct {
	// ID is the zero-based record order within this time interval.
	ID uint32

	// Type identifies the record as a YAEE-model subduction-front snapshot.
	Type SubductionFrontType

	// StartTime and EndTime are the time interval bounds in My since
	// simulation start. EndTime is greater than StartTime.
	StartTime, EndTime float64

	// OverridingIdentity and DowngoingIdentity are stable PLIN identities
	// with those explicit participant roles. They are not plate labels.
	OverridingIdentity uint64
	DowngoingIdentity  uint64

	// Closed is true when the final vertex connects back to the first;
	// the first vertex is not repeated at the end.
	Closed bool

	// Vertices are ordered spherical coordinates at EndTime, sampled at
	// YAEE's native sample scale. A single vertex represents an isolated
	// detected front sample, not a line. No sub-grid detail is added.
	Vertices []SubductionFrontVertex
}

// SubductionFrontType identifies the type of a SubductionFrontSnapshot.
type SubductionFrontType uint8

const (
	// SubductionFrontTypeSubductionFront is a step snapshot of a
	// subduction front detected by YAEE's tectonic model.
	SubductionFrontTypeSubductionFront SubductionFrontType = 1
)

// SubductionFrontVertex is a step-end position and optional local
// boundary frame and kinematics, in the fixed global sphere axes.
type SubductionFrontVertex struct {
	// Position is a unit vector on the sphere at EndTime.
	Position [3]float64

	// Normal points from the downgoing side into the overriding side.
	// It is zero when SubductionFrontNormalAvailable is not set.
	Normal [3]float64

	// Tangent is a unit vector in increasing vertex order. It is zero
	// when SubductionFrontTangentAvailable is not set.
	Tangent [3]float64

	// NormalSpeed is (downgoing velocity − overriding velocity) · Normal
	// in km/My, evaluated using step-start motion at Position. Positive
	// means convergence; it is zero when the normal component is
	// unavailable.
	NormalSpeed float64

	// TangentialSpeed is (downgoing velocity − overriding velocity) ·
	// Tangent in km/My, using step-start motion at Position. Positive
	// means relative motion in increasing vertex order. It is zero when
	// the tangential component is unavailable.
	TangentialSpeed float64

	// Flags distinguishes unavailable frame/kinematics from valid zero
	// speeds.
	Flags uint8
}

// Availability bits for SubductionFrontVertex.Flags.
const (
	SubductionFrontNormalAvailable  uint8 = 1 << 0
	SubductionFrontTangentAvailable uint8 = 1 << 1
)

// TectonicEventType identifies a YAEE event-time geometry snapshot.
type TectonicEventType uint8

const (
	// TectonicEventAccretionSnapshot is a successful terrane transfer in a
	// YAEE-model collision. Its geometry is a point set, not a connected
	// contact line or proven geological suture.
	TectonicEventAccretionSnapshot TectonicEventType = 1
	// TectonicEventRiftSplitSnapshot is a YAEE plate split. Its anchors are
	// split-generator seeds; its optional components are native-mesh child
	// boundaries, not faults or grabens.
	TectonicEventRiftSplitSnapshot TectonicEventType = 2
)

// TectonicEventGeometryType identifies how a geometry component's vertices
// are interpreted.
type TectonicEventGeometryType uint8

const (
	// TectonicEventPointSet is a deterministic set of points. Vertex order
	// is canonical only; no line continuity is implied.
	TectonicEventPointSet TectonicEventGeometryType = 1
	// TectonicEventPolyline is an ordered mesh-derived component. Only
	// consecutive vertices, and the final-to-first pair when Closed, join.
	TectonicEventPolyline TectonicEventGeometryType = 2
)

// NoCollisionEvent is the CollisionEvent value for a rift event, which
// has no COLL record.
const NoCollisionEvent uint32 = ^uint32(0)

// TectonicEventSnapshot records the instant and geometry of one successful
// YAEE terrane transfer or rift split. ID is the zero-based index of the
// linked PLIN event and is stable within the generated run.
type TectonicEventSnapshot struct {
	// ID is the index of the corresponding lifecycle record in PLIN.
	ID uint32
	// Type identifies a successful accretion or a rift split.
	Type TectonicEventType
	// Time is the event instant in My since simulation start.
	Time float64
	// CollisionEvent is the corresponding COLL index, or NoCollisionEvent
	// for a rift split.
	CollisionEvent uint32

	// DonorIdentity and RecipientIdentity are set for an accretion event.
	DonorIdentity     uint64
	RecipientIdentity uint64

	// ParentIdentity and Children are set for a split. The first child
	// retains the parent's identity; children use PLIN fragment order.
	ParentIdentity uint64
	Children       []uint64

	// Anchors has one split-generator seed position per child, in child
	// order. Anchors are placement cues, not boundary vertices or axes.
	// Accretion events have no anchors.
	Anchors []TectonicEventAnchor

	// Components are in stable participant-pair and path/component order.
	// A rift split may have none when its children share no native-mesh
	// boundary. Accretions always have one point-set component.
	Components []TectonicEventComponent
}

// TectonicEventAnchor is the actual sample used by YAEE to seed one rift
// fragment. Its position is a unit vector on the SMPL sphere axes. It is a
// split-generator placement cue, not a boundary vertex, rift axis, fault,
// or geological observation.
type TectonicEventAnchor struct {
	// ChildIdentity is the stable PLIN identity of the fragment seeded here.
	ChildIdentity uint64
	// Position is the seed sample's unit vector at the split instant.
	Position [3]float64
}

// TectonicEventComponent is one point set or polyline component.
type TectonicEventComponent struct {
	// Type is a point set or an ordered polyline.
	Type TectonicEventGeometryType

	// SideAIdentity and SideBIdentity are the stable child identities on
	// either side of a rift trace. SideA is lower than SideB; the fields
	// are zero for collision point sets.
	SideAIdentity uint64
	SideBIdentity uint64

	// Closed connects the final vertex to the first, without repeating
	// the first vertex. It is false for point sets.
	Closed bool

	// Vertices are standalone unit vectors in the SMPL sphere axes. For
	// point sets their order implies no connectivity. For polylines the
	// sequence defines component traversal at native sample scale.
	Vertices []TectonicEventVertex
}

// TectonicEventVertex contains a unit-vector position and optional local
// frame and relative motion at an event location.
type TectonicEventVertex struct {
	// Position is a unit vector on the SMPL sphere axes.
	Position [3]float64
	// Normal points from SideAIdentity toward SideBIdentity, or is zero
	// when TectonicEventNormalAvailable is not set.
	Normal [3]float64
	// Tangent points in increasing component vertex order, or is zero
	// when TectonicEventTangentAvailable is not set.
	Tangent [3]float64

	// NormalSpeed is (side B velocity − side A velocity) · Normal in km/My.
	// For rift traces, positive means opening. It is zero when unavailable.
	NormalSpeed float64
	// TangentialSpeed is (side B velocity − side A velocity) · Tangent in
	// km/My. Positive means side B moves in increasing vertex order. It is
	// zero when unavailable.
	TangentialSpeed float64
	// Flags distinguish unavailable frames from valid zero speeds.
	Flags uint8
}

const (
	// TectonicEventNormalAvailable marks Normal and NormalSpeed as valid.
	TectonicEventNormalAvailable uint8 = 1 << 0
	// TectonicEventTangentAvailable marks Tangent and TangentialSpeed valid.
	TectonicEventTangentAvailable uint8 = 1 << 1
)

// PathJunction is a shared endpoint where paths meet. Position is a unit
// vector on the sphere. A junction is topological: it does not assert
// that the represented feature has sub-sample geological detail.
type PathJunction struct {
	Position [3]float64
}

// Path is a spherical cubic-Hermite spline over a mesh-derived path.
type Path struct {
	// Kind is PathPlateBoundary or PathShoreline.
	Kind PathKind

	// PlateA and PlateB identify a plate boundary, in ascending order.
	// Both are -1 for a shoreline.
	PlateA, PlateB int32

	// Closed is true when the last control point connects back to the
	// first. Open paths refer to their endpoint junctions; closed paths
	// use -1 for both.
	Closed bool

	// StartJunction and EndJunction are endpoint indexes into World.Junctions,
	// or -1 for a closed path.
	StartJunction, EndJunction int32

	// Controls are ordered along the path. Each position is a unit vector.
	// Tangent is the derivative at that position for a unit parameter
	// interval, projected tangent to the unit sphere; its magnitude is in
	// radians per interval.
	Controls []SplineControl
}

// PathKind identifies the source geometry represented by a Path.
type PathKind uint8

const (
	// PathPlateBoundary is a boundary between two final plate labels.
	PathPlateBoundary PathKind = 1
	// PathShoreline is the final zero-elevation contour.
	PathShoreline PathKind = 2
)

// SplineControl is one position and tangent of a spherical cubic-Hermite
// spline. Tangent is a unit-sphere-space derivative, not a velocity.
type SplineControl struct {
	Position [3]float64
	Tangent  [3]float64
}

// BoundaryPathKinematics associates control-point kinematics directly
// with one boundary path in World.Paths.
type BoundaryPathKinematics struct {
	// PathIndex is the index in World.Paths. The referenced path is a
	// PathPlateBoundary, and its PlateA and PlateB identify the motion
	// records used to calculate the samples.
	PathIndex uint32

	// Samples contains one record per control in the referenced PATH, in
	// control order. Each location is the corresponding spline control
	// position, not a resampled point on the spline.
	Samples []BoundaryKinematicSample
}

// BoundaryKinematicSample is a final relative-velocity sample at a
// boundary spline control point.
type BoundaryKinematicSample struct {
	// Position is the unit-vector location on the sphere.
	Position [3]float64

	// Normal is a unit tangent vector pointing from PlateA toward PlateB,
	// or zero when BoundaryKinematicsNormalAvailable is not set.
	Normal [3]float64

	// Tangent is a unit tangent vector in increasing PATH control order,
	// or zero when BoundaryKinematicsTangentAvailable is not set.
	Tangent [3]float64

	// NormalSpeed is the relative velocity's component along Normal, in
	// km/My. Positive means divergence (B moving away from A); negative
	// means convergence. In generated worlds its magnitude is at most
	// 2 × World.Config.MaxPlateSpeed. It is zero when Normal is unavailable.
	NormalSpeed float64

	// TangentialSpeed is the relative velocity's component along Tangent,
	// in km/My. Positive means PlateB moves relative to PlateA in the
	// direction of increasing PATH control order. In generated worlds its
	// magnitude is at most 2 × World.Config.MaxPlateSpeed. It is zero when
	// Tangent is unavailable.
	TangentialSpeed float64

	// Flags states which local frame vectors and corresponding speed
	// components are available.
	Flags uint8
}

// Availability bits for BoundaryKinematicSample.Flags.
const (
	BoundaryKinematicsNormalAvailable  uint8 = 1 << 0
	BoundaryKinematicsTangentAvailable uint8 = 1 << 1
)

// CollisionEvent records one continental terrane accreted in a collision.
// Events are ordered by occurrence; they have no plate-number identity.
type CollisionEvent struct {
	// Time is the time of collision since simulation start, in My.
	// Range: 0 to Config.Duration.
	Time float64

	// Area is the terrane area at collision, in km². Range: greater than 0.
	Area float64

	// PeakSurge is CollisionCoefficient × Area before the elevation limit,
	// in km. Range: at least 0.
	PeakSurge float64

	// InfluenceRadius is the collision's radius of influence, in km.
	// Range: 0 to Config.CollisionDistance.
	InfluenceRadius float64

	// Centroid is the terrane's area-weighted unit-vector centroid at
	// collision, in the axes of Positions. It is zero for a terrane that
	// circles the sphere; otherwise it is a unit vector.
	Centroid [3]float64

	// ConvergenceDirection is the unit tangent vector at Centroid in the
	// direction the terrane-giving plate moved relative to the recipient,
	// or zero when that direction is undefined. It has no unit.
	ConvergenceDirection [3]float64

	// ConvergenceSpeed is the relative speed at Centroid, in km/My.
	// Range: 0 to 2 × Config.MaxPlateSpeed.
	ConvergenceSpeed float64

	// Samples contains the surviving footprint of this collision, in
	// ascending sample-number order. It may be empty if no footprint
	// remains at the end of the simulation.
	Samples []CollisionSample
}

// CollisionSample is one sample's contribution to a CollisionEvent.
type CollisionSample struct {
	// Sample is the sample number in World.Positions.
	Sample int32

	// Influence is the dimensionless collision-profile weight. It is
	// greater than 0 and at most 1; resampling may interpolate it.
	Influence float64

	// FoldDirection is the collision fold vector at this sample, in the
	// axes of World.Positions. It is tangent to the sphere and has length
	// at most 1.
	FoldDirection [3]float64
}

// PlateMotion is the final rigid rotation of one tectonic plate.
type PlateMotion struct {
	// Axis is the unit vector (x, y, z) about which the plate rotates.
	// Positive angular speed turns counter-clockwise as seen from the
	// tip of the axis.
	Axis [3]float64

	// AngularSpeed is the angular speed in radians per million years
	// (rad/My). It is at least 0.
	AngularSpeed float64
}

// Names of the attributes that Generate produces, in the order they
// appear in World.Attributes.
const (
	// AttrPlate is the number of the tectonic plate the sample belongs
	// to. Type Int32, 1 component, no unit. Range: 0 to P−1, with P
	// the number of plates in the world: 1 + the greatest value. Every
	// number in that range is used by at least one sample.
	//
	// In the initial world (Config.Duration 0) P is Config.Plates, and
	// the samples of one plate form a single connected region: any two
	// of them are joined by a path of neighbouring samples of the same
	// plate. Once plates have moved, a plate may be in several pieces,
	// and P may be less or greater than Config.Plates: a plate that
	// loses all its samples is removed, and the plates above it take
	// the next lower numbers; a plate that rifts becomes two to four
	// plates. A plate number therefore identifies a plate within one
	// world only.
	AttrPlate = "plate"

	// AttrCrustType is the type of the crust (x_C in the paper's
	// Table 1). Type Uint8, 1 component, no unit. Values: CrustOceanic
	// (0) or CrustContinental (1).
	AttrCrustType = "crust_type"

	// AttrThickness is the thickness of the crust (e). Type Float64,
	// 1 component, unit "km". Range: greater than 0. It starts at 7 for
	// oceanic crust and 35 for continental crust.
	AttrThickness = "thickness"

	// AttrElevation is the height of the surface above sea level (z).
	// Type Float64, 1 component, unit "km". Negative below sea level.
	// Range: Config.TrenchElevation to Config.MaxContinentalElevation.
	//
	// Oceanic crust sinks toward Config.AbyssalElevation as it ages and
	// is at Config.TrenchElevation in a trench at a subduction front.
	// Crust behind a subduction front is raised, and land is eroded
	// toward 0. After the simulation, noise of up to
	// Config.ElevationNoiseAmplitude is added. Oceanic crust may be
	// above 0 where it has been raised, and continental crust below 0
	// where the noise has lowered it: do not derive the crust type from
	// the sign of the elevation.
	AttrElevation = "elevation"

	// AttrOceanicAge is the time since oceanic crust formed at a ridge
	// (a_o). Type Float64, 1 component, unit "My". Range: at least 0.
	// It is 0 for continental crust.
	AttrOceanicAge = "oceanic_age"

	// AttrRidgeDirection is the direction of the ridge at which oceanic
	// crust formed (r). Type Float64, 3 components (x, y, z on the axes
	// of World.Positions), no unit. It is a unit vector perpendicular
	// to the sample's position, or (0, 0, 0) where no direction is
	// known. It is (0, 0, 0) for continental crust.
	AttrRidgeDirection = "ridge_direction"

	// AttrOrogenyAge is the time since the mountain building that last
	// affected the sample began (a_c). Type Float64, 1 component, unit
	// "My". Range: 0 to Config.Duration. It is 0 where the orogeny type
	// is OrogenyNone.
	AttrOrogenyAge = "orogeny_age"

	// AttrOrogenyType is the kind of mountain building that last
	// affected the sample (o). Type Uint8, 1 component, no unit.
	// Values: OrogenyNone (0), OrogenyAndean (1), or OrogenyHimalayan
	// (2).
	//
	// A sample becomes OrogenyAndean, with orogeny age 0, when
	// subduction raises it above sea level, or raises it while it is
	// above sea level and has no orogeny type. A sample of continental
	// crust becomes OrogenyHimalayan, with orogeny age 0, when a
	// continental collision raises it.
	AttrOrogenyType = "orogeny_type"

	// AttrFoldDirection is the direction in which the crust is folded
	// (f). Type Float64, 3 components (x, y, z on the axes of
	// World.Positions), no unit. It is a vector perpendicular to the
	// sample's position, not necessarily of length 1, or (0, 0, 0)
	// where the crust is not folded.
	//
	// Behind a subduction front it points the way the subducting plate
	// moves relative to the sample's plate, and its length is the
	// distance the two plates have converged while the sample was
	// behind a front, in units of 100 km.
	AttrFoldDirection = "fold_direction"

	// AttrUplift is the rate at which subduction raised the sample in
	// the last time step of the simulation (ũ). Type Float64, 1
	// component, unit "km/My". Range: 0 to 2 × Config.SubductionUplift.
	// It is 0 where nothing was raised, and for every sample when
	// Config.Duration is 0.
	AttrUplift = "uplift"

	// AttrRockType is the kind of rock at the surface. Type Uint8,
	// 1 component, no unit. Values: RockIgneous (1), RockMetamorphic
	// (2), or RockSedimentary (3); never RockUnclassified (0) in a world
	// that Generate returns.
	//
	// Alpha: until the rule is settled, a minor version may change the
	// values of this attribute for a given Config, and the Config
	// fields named Rock*. No other attribute is affected.
	//
	// Oceanic crust is RockIgneous. Continental crust gets a base rock
	// type by the first rule that applies: RockIgneous if its uplift is
	// greater than Config.RockArcUplift (an active volcanic arc);
	// RockIgneous for OrogenyAndean and RockMetamorphic for
	// OrogenyHimalayan, if the orogeny age is at most
	// Config.RockOrogenyMaxAge; otherwise RockSedimentary. Noise then
	// moves the edges between those regions and may put patches of one
	// inside another; Config.RockNoiseAmplitude says how. With
	// Config.RockNoiseAmplitude 0 the rock type is the base rock type, a
	// function of the crust type, uplift, orogeny type, and orogeny age.
	AttrRockType = "rock_type"

	// AttrSubductionUpliftBudget is the cumulative actual elevation change
	// caused by subduction uplift, after the elevation cap. Type Float64,
	// 1 component, unit "km"; positive is up.
	AttrSubductionUpliftBudget = "subduction_uplift_budget_km"

	// AttrCollisionUpliftBudget is the cumulative actual elevation change
	// caused by collision surges. Type Float64, 1 component, unit "km";
	// positive is up.
	AttrCollisionUpliftBudget = "collision_uplift_budget_km"

	// AttrErosionBudget is the cumulative elevation change caused by
	// continental erosion. Type Float64, 1 component, unit "km"; negative
	// is down.
	AttrErosionBudget = "erosion_budget_km"

	// AttrOceanDampeningBudget is the cumulative elevation change caused
	// by oceanic dampening. Type Float64, 1 component, unit "km".
	AttrOceanDampeningBudget = "ocean_dampening_budget_km"

	// AttrTrenchFormationBudget is the cumulative elevation change caused
	// by YAEE trench formation, excluding sediment filling. Type Float64,
	// 1 component, unit "km"; negative is down.
	AttrTrenchFormationBudget = "trench_formation_budget_km"

	// AttrSedimentAccretionBudget is the cumulative elevation change
	// caused by filling an existing trench. Type Float64, 1 component,
	// unit "km"; positive is up.
	AttrSedimentAccretionBudget = "sediment_accretion_budget_km"

	// AttrSubductionShorteningProxy is the cumulative YAEE-model
	// subduction-front normal displacement proxy in the overriding-side
	// sample's material frame. Type Float64, 3 components (x, y, z), unit
	// "km". It is tangent to the sample position and is not strain.
	AttrSubductionShorteningProxy = "subduction_shortening_proxy_km"

	// AttrSubductionLateralProxy is the cumulative YAEE-model subduction-
	// front tangential displacement proxy in the overriding-side sample's
	// material frame. Type Float64, 3 components (x, y, z), unit "km". It
	// is tangent to the sample position and is not strain.
	AttrSubductionLateralProxy = "subduction_lateral_proxy_km"

	// AttrSubductionProxyAvailability states which cumulative subduction
	// proxy channels had a usable local frame at least once on the sample's
	// surviving material. Type Uint8, 1 component, no unit. Bit 0 marks a
	// normal/shortening frame; bit 1 marks a tangent/lateral frame; bits
	// 2–7 are zero. A set bit with a zero vector is a valid zero/net-cancelled
	// proxy; clear bits mean unavailable support, not zero motion.
	AttrSubductionProxyAvailability = "subduction_proxy_availability"
)

// Values of the AttrCrustType attribute.
const (
	CrustOceanic     uint8 = 0
	CrustContinental uint8 = 1
)

// Values of the AttrOrogenyType attribute.
const (
	OrogenyNone      uint8 = 0 // no mountain building has affected the sample
	OrogenyAndean    uint8 = 1 // raised where an oceanic plate subducts beneath it
	OrogenyHimalayan uint8 = 2 // raised by the collision of two continents
)

// Values of the AttrRockType attribute.
const (
	RockUnclassified uint8 = 0 // not written by Generate
	RockIgneous      uint8 = 1 // formed from magma: ocean floor and volcanic arcs
	RockMetamorphic  uint8 = 2 // changed by heat and pressure: collision belts
	RockSedimentary  uint8 = 3 // laid down in layers: quiet continental interiors
)

// NumSamples returns the number of samples.
func (w *World) NumSamples() int { return len(w.Positions) }

// NumTriangles returns the number of triangles.
func (w *World) NumTriangles() int { return len(w.Triangles) }

// Attribute returns the attribute with the given name, or nil if the
// world has none. The result points into w.Attributes.
func (w *World) Attribute(name string) *Attribute {
	for i := range w.Attributes {
		if w.Attributes[i].Name == name {
			return &w.Attributes[i]
		}
	}
	return nil
}

// Attribute is one named kind of per-sample data.
//
// Exactly one of Uint8s, Int32s, Float32s, and Float64s is in use: the
// one that Type selects. Its length is the number of samples multiplied
// by Components, and the values for sample i are the Components elements
// starting at index i*Components. The other three slices are nil.
type Attribute struct {
	// Name identifies the attribute. It is 1 to 255 bytes of UTF-8.
	Name string

	// Unit is the unit of every element, such as "km" or "My". It is
	// empty for a value without a unit, and at most 255 bytes of UTF-8.
	Unit string

	// Type is the type of each element.
	Type ElementType

	// Components is the number of elements per sample, 1 to 255:
	// 1 for a scalar, 3 for a vector (x, y, z).
	Components int

	Uint8s   []uint8   // the data when Type is Uint8
	Int32s   []int32   // the data when Type is Int32
	Float32s []float32 // the data when Type is Float32
	Float64s []float64 // the data when Type is Float64
}

// ElementType is the type of an attribute's elements. Its numeric value
// is the type code stored in the datafile.
type ElementType uint8

// The element types.
const (
	Uint8   ElementType = 1 // unsigned 8-bit integer
	Int32   ElementType = 2 // signed 32-bit integer
	Float32 ElementType = 3 // IEEE 754 binary32
	Float64 ElementType = 4 // IEEE 754 binary64
)

// Size returns the number of bytes one element occupies in the datafile:
// 1, 4, 4, or 8. It returns 0 for a value that is not one of the element
// types.
func (t ElementType) Size() int {
	switch t {
	case Uint8:
		return 1
	case Int32, Float32:
		return 4
	case Float64:
		return 8
	}
	return 0
}

// String returns "uint8", "int32", "float32", or "float64", or
// "ElementType(n)" for any other value n.
func (t ElementType) String() string {
	switch t {
	case Uint8:
		return "uint8"
	case Int32:
		return "int32"
	case Float32:
		return "float32"
	case Float64:
		return "float64"
	}
	return fmt.Sprintf("ElementType(%d)", uint8(t))
}

// Config is the configuration that generated a world.
type Config = config.Config
