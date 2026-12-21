// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package world

import "math"

// DeriveBoundaryKinematics projects the relative velocities of the final
// PLAT rotations onto the final PATH controls. It adds no event history or
// geology; the geometry is the final contour extracted as in §6.
func DeriveBoundaryKinematics(paths []Path, meshNormals [][][3]float64, motions []PlateMotion, radius float64) []BoundaryPathKinematics {
	out := make([]BoundaryPathKinematics, 0)
	for pathIndex, path := range paths {
		if path.Kind != PathPlateBoundary {
			continue
		}
		record := BoundaryPathKinematics{PathIndex: uint32(pathIndex), Samples: make([]BoundaryKinematicSample, len(path.Controls))}
		for i, control := range path.Controls {
			sample := BoundaryKinematicSample{Position: control.Position}
			if pathIndex < len(meshNormals) && i < len(meshNormals[pathIndex]) {
				tangent, tangentOK := localUnitTangent(control.Position, control.Tangent)
				if tangentOK {
					sample.Tangent = tangent
					sample.Flags |= BoundaryKinematicsTangentAvailable
					rawNormal := meshNormals[pathIndex][i]
					// Make the mesh-derived A-to-B direction orthogonal to the
					// path direction. If that projection is degenerate, the
					// local cross-boundary frame is unavailable.
					normal := sub(rawNormal, scale(tangent, dot(rawNormal, tangent)))
					normal = sub(normal, scale(control.Position, dot(normal, control.Position)))
					if unit, ok := localUnitTangent(control.Position, normal); ok &&
						math.Abs(dot(unit, tangent)) <= 1e-10 {
						sample.Normal = unit
						sample.Flags |= BoundaryKinematicsNormalAvailable
					}
				}
			}
			if path.PlateA >= 0 && path.PlateB >= 0 &&
				int(path.PlateA) < len(motions) && int(path.PlateB) < len(motions) {
				relative := sub(plateVelocity(motions[path.PlateB], control.Position, radius),
					plateVelocity(motions[path.PlateA], control.Position, radius))
				if finiteVec(relative) {
					if sample.Flags&BoundaryKinematicsNormalAvailable != 0 {
						speed := dot(relative, sample.Normal)
						if finite(speed) {
							sample.NormalSpeed = speed
						} else {
							sample.Flags &^= BoundaryKinematicsNormalAvailable
							sample.Normal = [3]float64{}
						}
					}
					if sample.Flags&BoundaryKinematicsTangentAvailable != 0 {
						speed := dot(relative, sample.Tangent)
						if finite(speed) {
							sample.TangentialSpeed = speed
						} else {
							sample.Flags &^= BoundaryKinematicsTangentAvailable
							sample.Tangent = [3]float64{}
						}
					}
				} else {
					sample.Flags = 0
					sample.Normal = [3]float64{}
					sample.Tangent = [3]float64{}
				}
			} else {
				// Without both final rotations, directions may still be
				// meaningful, but this record promises usable velocities;
				// mark both components unavailable rather than imply zero.
				sample.Flags = 0
				sample.Normal = [3]float64{}
				sample.Tangent = [3]float64{}
			}
			record.Samples[i] = sample
		}
		out = append(out, record)
	}
	return out
}

func plateVelocity(motion PlateMotion, position [3]float64, radius float64) [3]float64 {
	axis := motion.Axis
	cross := [3]float64{
		axis[1]*position[2] - axis[2]*position[1],
		axis[2]*position[0] - axis[0]*position[2],
		axis[0]*position[1] - axis[1]*position[0],
	}
	return scale(cross, radius*motion.AngularSpeed)
}

func localUnitTangent(position, vector [3]float64) ([3]float64, bool) {
	if !finiteVec(position) || !finiteVec(vector) {
		return [3]float64{}, false
	}
	tangent := sub(vector, scale(position, dot(position, vector)))
	length2 := dot(tangent, tangent)
	if !finite(length2) || length2 <= 1e-28 {
		return [3]float64{}, false
	}
	return scale(tangent, 1/math.Sqrt(length2)), true
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
