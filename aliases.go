// SPDX-License-Identifier: AGPL-3.0-or-later

package yaee

import (
	"github.com/mattrcole/yaee/internal/core/config"
	"github.com/mattrcole/yaee/internal/core/world"
)

// The public data model and configuration are defined in internal/core and
// re-exported here, so the root package stays the one public surface.

// Config is the configuration of a world. See config.Config.
type Config = config.Config

// ErrInvalidConfig is wrapped by every error that Config.Validate returns.
const ErrInvalidConfig = config.ErrInvalidConfig

// Limits on what a Config may ask for.
const (
	MinSamples = config.MinSamples
	MaxSamples = config.MaxSamples
	MaxPlates  = config.MaxPlates
	MaxSteps   = config.MaxSteps
)

// DefaultConfig returns the configuration of an Earth-like world at about
// 25 km per sample.
func DefaultConfig() Config { return config.DefaultConfig() }

// World is a generated world. See world.World.
type World = world.World

// The world data types.
type (
	Attribute                 = world.Attribute
	ElementType               = world.ElementType
	DeformationHistory        = world.DeformationHistory
	CrustDomainHistory        = world.CrustDomainHistory
	CrustDomainOrigin         = world.CrustDomainOrigin
	CrustDomain               = world.CrustDomain
	CrustDomainEventType      = world.CrustDomainEventType
	CrustDomainEvent          = world.CrustDomainEvent
	CollisionShorteningProxy  = world.CollisionShorteningProxy
	RiftOpeningProxy          = world.RiftOpeningProxy
	RiftOpeningVertex         = world.RiftOpeningVertex
	PlateLineage              = world.PlateLineage
	PlateLineageEventType     = world.PlateLineageEventType
	PlateLineageEvent         = world.PlateLineageEvent
	PlateMotionInterval       = world.PlateMotionInterval
	SubductionFrontSnapshot   = world.SubductionFrontSnapshot
	SubductionFrontType       = world.SubductionFrontType
	SubductionFrontVertex     = world.SubductionFrontVertex
	TectonicEventType         = world.TectonicEventType
	TectonicEventGeometryType = world.TectonicEventGeometryType
	TectonicEventSnapshot     = world.TectonicEventSnapshot
	TectonicEventAnchor       = world.TectonicEventAnchor
	TectonicEventComponent    = world.TectonicEventComponent
	TectonicEventVertex       = world.TectonicEventVertex
	PathJunction              = world.PathJunction
	Path                      = world.Path
	PathKind                  = world.PathKind
	SplineControl             = world.SplineControl
	BoundaryPathKinematics    = world.BoundaryPathKinematics
	BoundaryKinematicSample   = world.BoundaryKinematicSample
	CollisionEvent            = world.CollisionEvent
	CollisionSample           = world.CollisionSample
	PlateMotion               = world.PlateMotion
)

// Element types.
const (
	Uint8   = world.Uint8
	Int32   = world.Int32
	Float32 = world.Float32
	Float64 = world.Float64
)

// Names of the per-sample attributes.
const (
	AttrPlate                       = world.AttrPlate
	AttrCrustType                   = world.AttrCrustType
	AttrThickness                   = world.AttrThickness
	AttrElevation                   = world.AttrElevation
	AttrOceanicAge                  = world.AttrOceanicAge
	AttrRidgeDirection              = world.AttrRidgeDirection
	AttrOrogenyAge                  = world.AttrOrogenyAge
	AttrOrogenyType                 = world.AttrOrogenyType
	AttrFoldDirection               = world.AttrFoldDirection
	AttrUplift                      = world.AttrUplift
	AttrRockType                    = world.AttrRockType
	AttrSubductionUpliftBudget      = world.AttrSubductionUpliftBudget
	AttrCollisionUpliftBudget       = world.AttrCollisionUpliftBudget
	AttrErosionBudget               = world.AttrErosionBudget
	AttrOceanDampeningBudget        = world.AttrOceanDampeningBudget
	AttrTrenchFormationBudget       = world.AttrTrenchFormationBudget
	AttrSedimentAccretionBudget     = world.AttrSedimentAccretionBudget
	AttrSubductionShorteningProxy   = world.AttrSubductionShorteningProxy
	AttrSubductionLateralProxy      = world.AttrSubductionLateralProxy
	AttrSubductionProxyAvailability = world.AttrSubductionProxyAvailability
)

// Values of the crust, orogeny, and rock type attributes.
const (
	CrustOceanic     = world.CrustOceanic
	CrustContinental = world.CrustContinental
	OrogenyNone      = world.OrogenyNone
	OrogenyAndean    = world.OrogenyAndean
	OrogenyHimalayan = world.OrogenyHimalayan
	RockUnclassified = world.RockUnclassified
	RockIgneous      = world.RockIgneous
	RockMetamorphic  = world.RockMetamorphic
	RockSedimentary  = world.RockSedimentary
)

// Crust-domain lifecycle values.
const (
	CrustDomainOriginInitial     = world.CrustDomainOriginInitial
	CrustDomainOriginGapFill     = world.CrustDomainOriginGapFill
	CrustDomainInitialResample   = world.CrustDomainInitialResample
	CrustDomainDisappearance     = world.CrustDomainDisappearance
	CrustDomainCollisionTransfer = world.CrustDomainCollisionTransfer
	CrustDomainNoEvent           = world.CrustDomainNoEvent
)

// Plate-lineage event types.
const (
	PlateLineageCreated     = world.PlateLineageCreated
	PlateLineageSplit       = world.PlateLineageSplit
	PlateLineageAccreted    = world.PlateLineageAccreted
	PlateLineageDisappeared = world.PlateLineageDisappeared
)

// Subduction-front snapshot values.
const (
	SubductionFrontTypeSubductionFront = world.SubductionFrontTypeSubductionFront
	SubductionFrontNormalAvailable     = world.SubductionFrontNormalAvailable
	SubductionFrontTangentAvailable    = world.SubductionFrontTangentAvailable
)

// Tectonic-event snapshot values.
const (
	TectonicEventAccretionSnapshot = world.TectonicEventAccretionSnapshot
	TectonicEventRiftSplitSnapshot = world.TectonicEventRiftSplitSnapshot
	TectonicEventPointSet          = world.TectonicEventPointSet
	TectonicEventPolyline          = world.TectonicEventPolyline
	NoCollisionEvent               = world.NoCollisionEvent
	TectonicEventNormalAvailable   = world.TectonicEventNormalAvailable
	TectonicEventTangentAvailable  = world.TectonicEventTangentAvailable
)

// Path values.
const (
	PathPlateBoundary = world.PathPlateBoundary
	PathShoreline     = world.PathShoreline
)

// Boundary-kinematics availability bits.
const (
	BoundaryKinematicsNormalAvailable  = world.BoundaryKinematicsNormalAvailable
	BoundaryKinematicsTangentAvailable = world.BoundaryKinematicsTangentAvailable
)
