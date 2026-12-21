// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package world

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"slices"
	"unicode/utf8"

	"github.com/mattrcole/yaee/internal/cerrs"
	"github.com/mattrcole/yaee/internal/core/config"
)

// FormatVersion is the version of the datafile format that Write
// produces and Read accepts. The format is specified in docs/datafile.md.
const FormatVersion = 1

// Errors returned by Read and Write. Each is wrapped with detail; test
// for it with errors.Is.
const (
	// ErrNotDatafile means the input does not begin with the datafile
	// identifier.
	ErrNotDatafile = cerrs.Error("yaee: not a datafile")

	// ErrUnsupportedVersion means the input is a datafile of a format
	// version other than FormatVersion. The error text states the
	// version found.
	ErrUnsupportedVersion = cerrs.Error("yaee: unsupported datafile format version")

	// ErrTruncated means the input ended before the end of the datafile.
	ErrTruncated = cerrs.Error("yaee: truncated datafile")

	// ErrCorrupt means a checksum does not match or the contents break
	// a rule of the format.
	ErrCorrupt = cerrs.Error("yaee: corrupt datafile")

	// ErrInvalidWorld means the World given to Write is not consistent:
	// for example, an attribute's data has the wrong length.
	ErrInvalidWorld = cerrs.Error("yaee: invalid world")
)

// The datafile's fixed identifier and its section kinds.
const (
	fileMagic       = "YAEEDATA"
	kindMeta        = "META"
	kindSamples     = "SMPL"
	kindTris        = "TRIS"
	kindPlateMotion = "PLAT"
	kindCollision   = "COLL"
	kindLineage     = "PLIN"
	kindMotionHist  = "PMOT"
	kindSubduction  = "SFRN"
	kindTectonicEvt = "TEVT"
	kindDeformation = "DPRX"
	kindPaths       = "PATH"
	kindBoundaryKin = "BKIN"
	kindCrustDomain = "CRDM"
	kindAttr        = "ATTR"
	kindEnd         = "END "
)

// fileMeta is the JSON document in the META section.
type fileMeta struct {
	LibraryVersion *string        `json:"library_version"`
	Config         *config.Config `json:"config"`
}

// Write encodes the world as a datafile, in the format specified in
// docs/datafile.md, version FormatVersion.
//
// The bytes written depend only on the world: equal worlds give equal
// bytes. Write does not buffer or compress; it makes one call to
// w.Write for the header and one for each section.
//
// It returns an error wrapping ErrInvalidWorld, having written nothing,
// if the world is not consistent. It returns any error from w.
func Write(w io.Writer, world *World) error {
	if err := checkWorld(world); err != nil {
		return err
	}
	version := world.Version
	meta, err := json.Marshal(fileMeta{LibraryVersion: &version, Config: &world.Config})
	if err != nil {
		return fmt.Errorf("%w: Config cannot be encoded: %v", ErrInvalidWorld, err)
	}

	le := binary.LittleEndian
	header := le.AppendUint32([]byte(fileMagic), FormatVersion)
	if _, err := w.Write(header); err != nil {
		return err
	}

	// Each section is assembled whole, so that its length and checksum
	// are known before any of it is written.
	var buf []byte
	begin := func(kind string, payload int) {
		buf = make([]byte, 0, 12+payload+4)
		buf = append(buf, kind...)
		buf = le.AppendUint64(buf, uint64(payload))
	}
	end := func() error {
		buf = le.AppendUint32(buf, crc32.ChecksumIEEE(buf))
		_, err := w.Write(buf)
		buf = nil
		return err
	}

	begin(kindMeta, len(meta))
	buf = append(buf, meta...)
	if err := end(); err != nil {
		return err
	}

	begin(kindSamples, 4+24*len(world.Positions))
	buf = le.AppendUint32(buf, uint32(len(world.Positions)))
	for _, p := range world.Positions {
		for _, v := range p {
			buf = le.AppendUint64(buf, math.Float64bits(v))
		}
	}
	if err := end(); err != nil {
		return err
	}

	begin(kindTris, 4+12*len(world.Triangles))
	buf = le.AppendUint32(buf, uint32(len(world.Triangles)))
	for _, t := range world.Triangles {
		for _, v := range t {
			buf = le.AppendUint32(buf, uint32(v))
		}
	}
	if err := end(); err != nil {
		return err
	}

	if len(world.PlateMotions) > 0 {
		begin(kindPlateMotion, 4+32*len(world.PlateMotions))
		buf = le.AppendUint32(buf, uint32(len(world.PlateMotions)))
		for _, motion := range world.PlateMotions {
			for _, v := range motion.Axis {
				buf = le.AppendUint64(buf, math.Float64bits(v))
			}
			buf = le.AppendUint64(buf, math.Float64bits(motion.AngularSpeed))
		}
		if err := end(); err != nil {
			return err
		}
	}

	if len(world.CollisionHistory) > 0 {
		samples := 0
		for _, event := range world.CollisionHistory {
			samples += len(event.Samples)
		}
		begin(kindCollision, 4+92*len(world.CollisionHistory)+36*samples)
		buf = le.AppendUint32(buf, uint32(len(world.CollisionHistory)))
		for _, event := range world.CollisionHistory {
			for _, v := range []float64{
				event.Time, event.Area, event.PeakSurge, event.InfluenceRadius,
				event.Centroid[0], event.Centroid[1], event.Centroid[2],
				event.ConvergenceDirection[0], event.ConvergenceDirection[1], event.ConvergenceDirection[2],
				event.ConvergenceSpeed,
			} {
				buf = le.AppendUint64(buf, math.Float64bits(v))
			}
			buf = le.AppendUint32(buf, uint32(len(event.Samples)))
			for _, sample := range event.Samples {
				buf = le.AppendUint32(buf, uint32(sample.Sample))
				buf = le.AppendUint64(buf, math.Float64bits(sample.Influence))
				for _, v := range sample.FoldDirection {
					buf = le.AppendUint64(buf, math.Float64bits(v))
				}
			}
		}
		if err := end(); err != nil {
			return err
		}
	}

	if world.PlateLineage != nil {
		payload := encodePlateLineage(world.PlateLineage)
		begin(kindLineage, len(payload))
		buf = append(buf, payload...)
		if err := end(); err != nil {
			return err
		}
	}

	if world.PlateMotionHistory != nil {
		payload := encodePlateMotionHistory(world.PlateMotionHistory)
		begin(kindMotionHist, len(payload))
		buf = append(buf, payload...)
		if err := end(); err != nil {
			return err
		}
	}

	if world.SubductionFrontHistory != nil {
		payload := encodeSubductionFrontHistory(world.SubductionFrontHistory)
		begin(kindSubduction, len(payload))
		buf = append(buf, payload...)
		if err := end(); err != nil {
			return err
		}
	}

	if world.TectonicEventHistory != nil {
		payload := encodeTectonicEventHistory(world.TectonicEventHistory)
		begin(kindTectonicEvt, len(payload))
		buf = append(buf, payload...)
		if err := end(); err != nil {
			return err
		}
	}

	if world.DeformationHistory != nil {
		payload := encodeDeformationHistory(world.DeformationHistory)
		begin(kindDeformation, len(payload))
		buf = append(buf, payload...)
		if err := end(); err != nil {
			return err
		}
	}

	if world.CrustDomainHistory != nil {
		payload := encodeCrustDomainHistory(world.CrustDomainHistory)
		begin(kindCrustDomain, len(payload))
		buf = append(buf, payload...)
		if err := end(); err != nil {
			return err
		}
	}

	if world.Paths != nil {
		payload := encodePaths(world.Junctions, world.Paths)
		begin(kindPaths, len(payload))
		buf = append(buf, payload...)
		if err := end(); err != nil {
			return err
		}
	}

	if world.BoundaryKinematics != nil {
		payload := encodeBoundaryKinematics(world.BoundaryKinematics)
		begin(kindBoundaryKin, len(payload))
		buf = append(buf, payload...)
		if err := end(); err != nil {
			return err
		}
	}

	for i := range world.Attributes {
		a := &world.Attributes[i]
		count := len(world.Positions) * a.Components
		begin(kindAttr, 1+len(a.Name)+1+len(a.Unit)+2+count*a.Type.Size())
		buf = append(buf, byte(len(a.Name)))
		buf = append(buf, a.Name...)
		buf = append(buf, byte(len(a.Unit)))
		buf = append(buf, a.Unit...)
		buf = append(buf, byte(a.Type), byte(a.Components))
		switch a.Type {
		case Uint8:
			buf = append(buf, a.Uint8s...)
		case Int32:
			for _, v := range a.Int32s {
				buf = le.AppendUint32(buf, uint32(v))
			}
		case Float32:
			for _, v := range a.Float32s {
				buf = le.AppendUint32(buf, math.Float32bits(v))
			}
		case Float64:
			for _, v := range a.Float64s {
				buf = le.AppendUint64(buf, math.Float64bits(v))
			}
		}
		if err := end(); err != nil {
			return err
		}
	}

	begin(kindEnd, 0)
	return end()
}

// check reports whether the world can be written.
func checkWorld(w *World) error {
	invalid := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s", ErrInvalidWorld, fmt.Sprintf(format, args...))
	}
	if w == nil {
		return invalid("nil World")
	}
	n := len(w.Positions)
	if n > config.MaxSamples {
		return invalid("%d samples; the limit is %d", n, config.MaxSamples)
	}
	if len(w.Triangles) > math.MaxUint32 {
		return invalid("%d triangles; the limit is %d", len(w.Triangles), uint32(math.MaxUint32))
	}
	if !utf8.ValidString(w.Version) {
		return invalid("Version is not valid UTF-8")
	}
	for t, tri := range w.Triangles {
		for _, v := range tri {
			if v < 0 || int(v) >= n {
				return invalid("triangle %d has corner %d; there are %d samples", t, v, n)
			}
		}
	}
	seen := make(map[string]bool, len(w.Attributes))
	for i := range w.Attributes {
		a := &w.Attributes[i]
		if len(a.Name) < 1 || len(a.Name) > 255 || !utf8.ValidString(a.Name) {
			return invalid("attribute %d: name %q must be 1 to 255 bytes of UTF-8", i, a.Name)
		}
		if seen[a.Name] {
			return invalid("attribute %q appears more than once", a.Name)
		}
		seen[a.Name] = true
		if len(a.Unit) > 255 || !utf8.ValidString(a.Unit) {
			return invalid("attribute %q: unit %q must be at most 255 bytes of UTF-8", a.Name, a.Unit)
		}
		if a.Type.Size() == 0 {
			return invalid("attribute %q: unknown element type %d", a.Name, uint8(a.Type))
		}
		if a.Components < 1 || a.Components > 255 {
			return invalid("attribute %q: %d components; must be 1 to 255", a.Name, a.Components)
		}
		for _, d := range []struct {
			typ ElementType
			len int
		}{
			{Uint8, len(a.Uint8s)}, {Int32, len(a.Int32s)}, {Float32, len(a.Float32s)}, {Float64, len(a.Float64s)},
		} {
			switch {
			case d.typ == a.Type && d.len != n*a.Components:
				return invalid("attribute %q: %d %s elements; %d samples of %d components need %d",
					a.Name, d.len, d.typ, n, a.Components, n*a.Components)
			case d.typ != a.Type && d.len != 0:
				return invalid("attribute %q: has %s data but its type is %s", a.Name, d.typ, a.Type)
			}
		}
	}
	if err := checkSubductionProxyAvailability(w.Attribute(AttrSubductionProxyAvailability)); err != nil {
		return invalid("%s", err)
	}
	if len(w.PlateMotions) > 0 {
		if len(w.PlateMotions) > n {
			return invalid("%d plate motions for %d samples", len(w.PlateMotions), n)
		}
		plate := w.Attribute(AttrPlate)
		if plate == nil || plate.Type != Int32 || plate.Components != 1 {
			return invalid("plate motions require an int32 plate attribute with 1 component")
		}
		seen := make([]bool, len(w.PlateMotions))
		for i, motion := range w.PlateMotions {
			x, y, z := motion.Axis[0], motion.Axis[1], motion.Axis[2]
			length2 := x*x + y*y + z*z
			if math.IsNaN(length2) || math.IsInf(length2, 0) || math.Abs(length2-1) > 1e-12 {
				return invalid("plate motion %d axis is not a unit vector", i)
			}
			if motion.AngularSpeed < 0 || math.IsNaN(motion.AngularSpeed) || math.IsInf(motion.AngularSpeed, 0) {
				return invalid("plate motion %d angular speed is not finite and non-negative", i)
			}
		}
		for i, plateID := range plate.Int32s {
			if plateID < 0 || int(plateID) >= len(seen) {
				return invalid("sample %d has plate %d; there are %d plate motions", i, plateID, len(seen))
			}
			seen[plateID] = true
		}
		for k, exists := range seen {
			if !exists {
				return invalid("plate %d has no samples", k)
			}
		}
	}
	if err := checkCollisionHistory(w.CollisionHistory, w.Positions, w.Config.Duration, w.Config.MaxPlateSpeed, w.Config.CollisionDistance); err != nil {
		return invalid("%s", err)
	}
	if err := checkPlateLineage(w.PlateLineage, w.Attribute(AttrPlate), len(w.PlateMotions), w.CollisionHistory, w.Config); err != nil {
		return invalid("%s", err)
	}
	if err := checkPlateMotionHistory(w.PlateMotionHistory, w.PlateLineage, w.Config); err != nil {
		return invalid("%s", err)
	}
	if err := checkSubductionFrontHistory(w.SubductionFrontHistory, w.PlateLineage, w.PlateMotionHistory, w.Config); err != nil {
		return invalid("%s", err)
	}
	if err := checkTectonicEventHistory(w.TectonicEventHistory, w.PlateLineage, w.CollisionHistory, w.Config); err != nil {
		return invalid("%s", err)
	}
	if err := checkDeformationHistory(w.DeformationHistory, w.PlateLineage, w.CollisionHistory, w.TectonicEventHistory, w.Config); err != nil {
		return invalid("%s", err)
	}
	if err := checkCrustDomainHistory(w.CrustDomainHistory, w.Positions,
		w.Attribute(AttrCrustType), w.CollisionHistory, w.PlateLineage, w.Config.Duration); err != nil {
		return invalid("CRDM: %s", err)
	}
	if err := checkPaths(w.Junctions, w.Paths); err != nil {
		return invalid("%s", err)
	}
	if err := checkPathPlateReferences(w.Attributes, w.Paths); err != nil {
		return invalid("%s", err)
	}
	if err := checkBoundaryKinematics(w.BoundaryKinematics, w.Paths, w.PlateMotions); err != nil {
		return invalid("%s", err)
	}
	return nil
}

// checkCollisionHistory validates the public collision-history contract.
func checkCollisionHistory(history []CollisionEvent, positions [][3]float64, duration, maxPlateSpeed, collisionDistance float64) error {
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	vector := func(v [3]float64) (length float64, ok bool) {
		for _, x := range v {
			if !finite(x) {
				return 0, false
			}
			length += x * x
		}
		return math.Sqrt(length), true
	}
	var previousTime float64
	for i, event := range history {
		if !finite(event.Time) || event.Time < 0 || !finite(duration) || event.Time > duration {
			return fmt.Errorf("event %d time is outside 0 to Config.Duration", i)
		}
		if i > 0 && event.Time < previousTime {
			return fmt.Errorf("event %d is earlier than the preceding event", i)
		}
		previousTime = event.Time
		if !finite(event.Area) || event.Area <= 0 {
			return fmt.Errorf("event %d area is not finite and greater than 0", i)
		}
		if !finite(event.PeakSurge) || event.PeakSurge < 0 {
			return fmt.Errorf("event %d peak surge is not finite and non-negative", i)
		}
		if !finite(event.InfluenceRadius) || !finite(collisionDistance) ||
			event.InfluenceRadius < 0 || event.InfluenceRadius > collisionDistance {
			return fmt.Errorf("event %d influence radius is outside 0 to Config.CollisionDistance", i)
		}
		if !finite(event.ConvergenceSpeed) || event.ConvergenceSpeed < 0 ||
			!finite(maxPlateSpeed) || event.ConvergenceSpeed > 2*maxPlateSpeed*(1+1e-12) {
			return fmt.Errorf("event %d convergence speed is outside 0 to 2 × Config.MaxPlateSpeed", i)
		}
		centroidLength, ok := vector(event.Centroid)
		if !ok || centroidLength != 0 && math.Abs(centroidLength-1) > 1e-12 {
			return fmt.Errorf("event %d centroid is not zero or a unit vector", i)
		}
		directionLength, ok := vector(event.ConvergenceDirection)
		if !ok || directionLength != 0 && math.Abs(directionLength-1) > 1e-12 {
			return fmt.Errorf("event %d convergence direction is not zero or a unit vector", i)
		}
		if directionLength > 0 && math.Abs(
			event.Centroid[0]*event.ConvergenceDirection[0]+
				event.Centroid[1]*event.ConvergenceDirection[1]+
				event.Centroid[2]*event.ConvergenceDirection[2],
		) > 1e-10 {
			return fmt.Errorf("event %d convergence direction is not tangent to its centroid", i)
		}
		last := int32(-1)
		for j, sample := range event.Samples {
			if sample.Sample < 0 || int(sample.Sample) >= len(positions) || sample.Sample <= last {
				return fmt.Errorf("event %d sample %d is out of range or not in ascending order", i, j)
			}
			last = sample.Sample
			if !finite(sample.Influence) || sample.Influence <= 0 || sample.Influence > 1 {
				return fmt.Errorf("event %d sample %d influence is outside (0, 1]", i, sample.Sample)
			}
			foldLength, ok := vector(sample.FoldDirection)
			if !ok || foldLength > 1+1e-12 {
				return fmt.Errorf("event %d sample %d fold direction is not finite or is longer than 1", i, sample.Sample)
			}
			p := positions[sample.Sample]
			dot := p[0]*sample.FoldDirection[0] + p[1]*sample.FoldDirection[1] + p[2]*sample.FoldDirection[2]
			if math.Abs(dot) > 1e-10 {
				return fmt.Errorf("event %d sample %d fold direction is not tangent to its position", i, sample.Sample)
			}
		}
	}
	return nil
}

// decodeCollisionHistory decodes the COLL section payload. Config-dependent
// checks are deferred until END because section order does not constrain META.
func decodeCollisionHistory(payload []byte, samples int) ([]CollisionEvent, error) {
	if len(payload) < 4 {
		return nil, errors.New("payload is too short for an event count")
	}
	le := binary.LittleEndian
	count := uint64(le.Uint32(payload))
	if count == 0 {
		return nil, errors.New("event count is 0")
	}
	payload = payload[4:]
	if count > uint64(len(payload))/92 {
		return nil, errors.New("payload is too short for its event count")
	}
	history := make([]CollisionEvent, int(count))
	for i := range history {
		if len(payload) < 92 {
			return nil, errors.New("payload is too short for an event")
		}
		values := make([]float64, 11)
		for j := range values {
			values[j] = math.Float64frombits(le.Uint64(payload[8*j:]))
		}
		event := CollisionEvent{
			Time:                 values[0],
			Area:                 values[1],
			PeakSurge:            values[2],
			InfluenceRadius:      values[3],
			Centroid:             [3]float64{values[4], values[5], values[6]},
			ConvergenceDirection: [3]float64{values[7], values[8], values[9]},
			ConvergenceSpeed:     values[10],
		}
		n := uint64(le.Uint32(payload[88:]))
		payload = payload[92:]
		if n > uint64(len(payload))/36 {
			return nil, errors.New("payload is too short for an event's sample count")
		}
		if n > 0 {
			event.Samples = make([]CollisionSample, int(n))
		}
		for j := range event.Samples {
			sample := CollisionSample{
				Sample:    int32(le.Uint32(payload)),
				Influence: math.Float64frombits(le.Uint64(payload[4:])),
				FoldDirection: [3]float64{
					math.Float64frombits(le.Uint64(payload[12:])),
					math.Float64frombits(le.Uint64(payload[20:])),
					math.Float64frombits(le.Uint64(payload[28:])),
				},
			}
			if sample.Sample < 0 || int(sample.Sample) >= samples {
				return nil, fmt.Errorf("event %d has sample %d outside 0 to %d", i, sample.Sample, samples-1)
			}
			event.Samples[j] = sample
			payload = payload[36:]
		}
		history[i] = event
	}
	if len(payload) != 0 {
		return nil, fmt.Errorf("payload has %d trailing bytes", len(payload))
	}
	return history, nil
}

func encodePlateLineage(lineage *PlateLineage) []byte {
	le := binary.LittleEndian
	payload := le.AppendUint32(nil, uint32(len(lineage.FinalPlates)))
	for _, id := range lineage.FinalPlates {
		payload = le.AppendUint64(payload, id)
	}
	payload = le.AppendUint32(payload, uint32(len(lineage.Events)))
	for _, event := range lineage.Events {
		payload = append(payload, byte(event.Type), 0, 0, 0)
		payload = le.AppendUint64(payload, math.Float64bits(event.Time))
		switch event.Type {
		case PlateLineageCreated, PlateLineageDisappeared:
			payload = le.AppendUint64(payload, event.PlateIdentity)
		case PlateLineageSplit:
			payload = le.AppendUint64(payload, event.PlateIdentity)
			payload = le.AppendUint32(payload, uint32(len(event.Children)))
			for _, id := range event.Children {
				payload = le.AppendUint64(payload, id)
			}
		case PlateLineageAccreted:
			payload = le.AppendUint64(payload, event.DonorIdentity)
			payload = le.AppendUint64(payload, event.RecipientIdentity)
			payload = le.AppendUint32(payload, event.CollisionEvent)
		}
	}
	return payload
}

func decodePlateLineage(payload []byte) (*PlateLineage, error) {
	le := binary.LittleEndian
	readU32 := func() (uint32, error) {
		if len(payload) < 4 {
			return 0, errors.New("payload is truncated")
		}
		value := le.Uint32(payload)
		payload = payload[4:]
		return value, nil
	}
	readU64 := func() (uint64, error) {
		if len(payload) < 8 {
			return 0, errors.New("payload is truncated")
		}
		value := le.Uint64(payload)
		payload = payload[8:]
		return value, nil
	}
	count, err := readU32()
	if err != nil {
		return nil, errors.New("payload is too short for final plate count")
	}
	if uint64(count) > uint64(len(payload))/8 {
		return nil, errors.New("payload is too short for final plate identities")
	}
	lineage := &PlateLineage{FinalPlates: make([]uint64, count)}
	for i := range lineage.FinalPlates {
		lineage.FinalPlates[i] = le.Uint64(payload)
		payload = payload[8:]
	}
	eventCount, err := readU32()
	if err != nil {
		return nil, errors.New("payload is too short for event count")
	}
	if uint64(eventCount) > uint64(len(payload))/12 {
		return nil, errors.New("payload is too short for event headers")
	}
	lineage.Events = make([]PlateLineageEvent, int(eventCount))
	for i := range lineage.Events {
		if len(payload) < 12 {
			return nil, fmt.Errorf("event %d header is truncated", i)
		}
		typ := PlateLineageEventType(payload[0])
		if payload[1] != 0 || payload[2] != 0 || payload[3] != 0 {
			return nil, fmt.Errorf("event %d reserved bytes are not zero", i)
		}
		time := math.Float64frombits(le.Uint64(payload[4:]))
		payload = payload[12:]
		event := PlateLineageEvent{Type: typ, Time: time}
		switch typ {
		case PlateLineageCreated, PlateLineageDisappeared:
			event.PlateIdentity, err = readU64()
		case PlateLineageSplit:
			event.PlateIdentity, err = readU64()
			if err == nil {
				var children uint32
				children, err = readU32()
				if err == nil {
					if uint64(children) > uint64(len(payload))/8 {
						err = errors.New("payload is too short for split children")
					} else {
						event.Children = make([]uint64, children)
						for j := range event.Children {
							event.Children[j] = le.Uint64(payload)
							payload = payload[8:]
						}
					}
				}
			}
		case PlateLineageAccreted:
			event.DonorIdentity, err = readU64()
			if err == nil {
				event.RecipientIdentity, err = readU64()
			}
			if err == nil {
				event.CollisionEvent, err = readU32()
			}
		default:
			return nil, fmt.Errorf("event %d has unknown type %d", i, typ)
		}
		if err != nil {
			return nil, fmt.Errorf("event %d: %w", i, err)
		}
		lineage.Events[i] = event
	}
	if len(payload) != 0 {
		return nil, fmt.Errorf("payload has %d trailing bytes", len(payload))
	}
	return lineage, nil
}

func encodePlateMotionHistory(history []PlateMotionInterval) []byte {
	le := binary.LittleEndian
	payload := le.AppendUint32(nil, uint32(len(history)))
	for _, interval := range history {
		payload = le.AppendUint64(payload, interval.PlateIdentity)
		payload = le.AppendUint64(payload, math.Float64bits(interval.StartTime))
		payload = le.AppendUint64(payload, math.Float64bits(interval.EndTime))
		payload = le.AppendUint32(payload, interval.Frame)
		for _, v := range interval.Rotation {
			payload = le.AppendUint64(payload, math.Float64bits(v))
		}
	}
	return payload
}

func decodePlateMotionHistory(payload []byte) ([]PlateMotionInterval, error) {
	const recordSize = 60
	le := binary.LittleEndian
	if len(payload) < 4 {
		return nil, errors.New("payload is too short for an interval count")
	}
	count := uint64(le.Uint32(payload))
	payload = payload[4:]
	if count > uint64(len(payload))/recordSize {
		return nil, errors.New("payload is too short for its interval count")
	}
	history := make([]PlateMotionInterval, int(count))
	for i := range history {
		data := payload[:recordSize]
		interval := &history[i]
		interval.PlateIdentity = le.Uint64(data)
		interval.StartTime = math.Float64frombits(le.Uint64(data[8:]))
		interval.EndTime = math.Float64frombits(le.Uint64(data[16:]))
		interval.Frame = le.Uint32(data[24:])
		for j := range interval.Rotation {
			interval.Rotation[j] = math.Float64frombits(le.Uint64(data[28+8*j:]))
		}
		payload = payload[recordSize:]
	}
	if len(payload) != 0 {
		return nil, fmt.Errorf("payload has %d trailing bytes", len(payload))
	}
	return history, nil
}

const subductionFrontVertexSize = 89
const subductionFrontRecordHeaderSize = 44

func encodeSubductionFrontHistory(history []SubductionFrontSnapshot) []byte {
	le := binary.LittleEndian
	payload := le.AppendUint32(nil, uint32(len(history)))
	for _, record := range history {
		payload = append(payload, byte(record.Type))
		if record.Closed {
			payload = append(payload, 1)
		} else {
			payload = append(payload, 0)
		}
		payload = le.AppendUint16(payload, 0)
		payload = le.AppendUint32(payload, record.ID)
		payload = le.AppendUint64(payload, math.Float64bits(record.StartTime))
		payload = le.AppendUint64(payload, math.Float64bits(record.EndTime))
		payload = le.AppendUint64(payload, record.OverridingIdentity)
		payload = le.AppendUint64(payload, record.DowngoingIdentity)
		payload = le.AppendUint32(payload, uint32(len(record.Vertices)))
		for _, vertex := range record.Vertices {
			for _, v := range vertex.Position {
				payload = le.AppendUint64(payload, math.Float64bits(v))
			}
			for _, v := range vertex.Normal {
				payload = le.AppendUint64(payload, math.Float64bits(v))
			}
			for _, v := range vertex.Tangent {
				payload = le.AppendUint64(payload, math.Float64bits(v))
			}
			payload = le.AppendUint64(payload, math.Float64bits(vertex.NormalSpeed))
			payload = le.AppendUint64(payload, math.Float64bits(vertex.TangentialSpeed))
			payload = append(payload, vertex.Flags)
		}
	}
	return payload
}

func decodeSubductionFrontHistory(payload []byte) ([]SubductionFrontSnapshot, error) {
	le := binary.LittleEndian
	if len(payload) < 4 {
		return nil, errors.New("payload is too short for a record count")
	}
	count := uint64(le.Uint32(payload))
	payload = payload[4:]
	if count > uint64(len(payload))/subductionFrontRecordHeaderSize {
		return nil, errors.New("payload is too short for its record count")
	}
	history := make([]SubductionFrontSnapshot, int(count))
	for i := range history {
		if len(payload) < subductionFrontRecordHeaderSize {
			return nil, fmt.Errorf("record %d header is truncated", i)
		}
		data := payload[:subductionFrontRecordHeaderSize]
		if data[1]&^byte(1) != 0 || le.Uint16(data[2:]) != 0 {
			return nil, fmt.Errorf("record %d has unknown flags or non-zero reserved bits", i)
		}
		vertexCount := uint64(le.Uint32(data[40:]))
		payload = payload[subductionFrontRecordHeaderSize:]
		if vertexCount > uint64(len(payload))/subductionFrontVertexSize {
			return nil, fmt.Errorf("record %d payload is too short for its vertex count", i)
		}
		record := SubductionFrontSnapshot{
			ID:                 le.Uint32(data[4:]),
			Type:               SubductionFrontType(data[0]),
			StartTime:          math.Float64frombits(le.Uint64(data[8:])),
			EndTime:            math.Float64frombits(le.Uint64(data[16:])),
			OverridingIdentity: le.Uint64(data[24:]),
			DowngoingIdentity:  le.Uint64(data[32:]),
			Closed:             data[1]&1 != 0,
			Vertices:           make([]SubductionFrontVertex, int(vertexCount)),
		}
		for j := range record.Vertices {
			vertex := &record.Vertices[j]
			data := payload[:subductionFrontVertexSize]
			for k := range 3 {
				vertex.Position[k] = math.Float64frombits(le.Uint64(data[8*k:]))
				vertex.Normal[k] = math.Float64frombits(le.Uint64(data[24+8*k:]))
				vertex.Tangent[k] = math.Float64frombits(le.Uint64(data[48+8*k:]))
			}
			vertex.NormalSpeed = math.Float64frombits(le.Uint64(data[72:]))
			vertex.TangentialSpeed = math.Float64frombits(le.Uint64(data[80:]))
			vertex.Flags = data[88]
			payload = payload[subductionFrontVertexSize:]
		}
		history[i] = record
	}
	if len(payload) != 0 {
		return nil, fmt.Errorf("payload has %d trailing bytes", len(payload))
	}
	return history, nil
}

func checkSubductionFrontHistory(history []SubductionFrontSnapshot, lineage *PlateLineage, motions []PlateMotionInterval, cfg Config) error {
	if history == nil {
		return nil
	}
	if lineage == nil {
		return errors.New("SFRN requires PLIN stable plate identities")
	}
	if motions == nil {
		return errors.New("SFRN requires PMOT step motion")
	}
	if uint64(len(history)) > math.MaxUint32 {
		return errors.New("record count exceeds u32")
	}
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	withinTimeTolerance := func(a, b float64) bool {
		scale := max(math.Abs(a), math.Abs(b))
		return math.Abs(a-b) <= 1e-12*scale+8*math.SmallestNonzeroFloat64
	}
	stepIdentities := make(map[[2]float64]map[uint64]bool)
	for _, interval := range motions {
		key := [2]float64{interval.StartTime, interval.EndTime}
		if stepIdentities[key] == nil {
			stepIdentities[key] = make(map[uint64]bool)
		}
		stepIdentities[key][interval.PlateIdentity] = true
	}
	var (
		previousStart float64
		previousEnd   float64
		previousID    uint32
		previousOver  uint64
		previousDown  uint64
		havePrevious  bool
	)
	for i, record := range history {
		if record.Type != SubductionFrontTypeSubductionFront {
			return fmt.Errorf("record %d has unknown type %d", i, record.Type)
		}
		if record.OverridingIdentity == record.DowngoingIdentity {
			return fmt.Errorf("record %d has identical participant identities", i)
		}
		if !finite(record.StartTime) || !finite(record.EndTime) ||
			record.StartTime < 0 || record.EndTime > cfg.Duration || !(record.EndTime > record.StartTime) {
			return fmt.Errorf("record %d has invalid time bounds", i)
		}
		expected := min(cfg.TimeStep, cfg.Duration-record.StartTime)
		if !withinTimeTolerance(record.EndTime-record.StartTime, expected) {
			return fmt.Errorf("record %d does not span one simulation step", i)
		}
		if havePrevious {
			switch {
			case record.StartTime < previousStart:
				return fmt.Errorf("record %d is not ordered by time", i)
			case record.StartTime == previousStart:
				if record.EndTime != previousEnd || record.ID != previousID+1 {
					return fmt.Errorf("record %d has inconsistent interval bounds or ID order", i)
				}
				if record.OverridingIdentity < previousOver ||
					record.OverridingIdentity == previousOver && record.DowngoingIdentity < previousDown {
					return fmt.Errorf("record %d is not ordered by stable participant identities", i)
				}
			default:
				if record.ID != 0 {
					return fmt.Errorf("record %d does not start its interval IDs at 0", i)
				}
			}
		} else if record.ID != 0 {
			return errors.New("first record does not start interval IDs at 0")
		}
		previousStart, previousEnd, previousID = record.StartTime, record.EndTime, record.ID
		previousOver, previousDown, havePrevious = record.OverridingIdentity, record.DowngoingIdentity, true
		active := stepIdentities[[2]float64{record.StartTime, record.EndTime}]
		if !active[record.OverridingIdentity] || !active[record.DowngoingIdentity] {
			return fmt.Errorf("record %d participants do not both have matching PMOT intervals", i)
		}
		if len(record.Vertices) == 0 || uint64(len(record.Vertices)) > math.MaxUint32 {
			return fmt.Errorf("record %d has no vertices or too many vertices", i)
		}
		if record.Closed && len(record.Vertices) < 3 {
			return fmt.Errorf("record %d is closed with fewer than 3 vertices", i)
		}
		if record.Closed && record.Vertices[0].Position == record.Vertices[len(record.Vertices)-1].Position {
			return fmt.Errorf("record %d repeats its first vertex to close the path", i)
		}
		for j, vertex := range record.Vertices {
			if vertex.Flags & ^(SubductionFrontNormalAvailable|SubductionFrontTangentAvailable) != 0 {
				return fmt.Errorf("record %d vertex %d has unknown flags", i, j)
			}
			if !finite(vertex.NormalSpeed) || !finite(vertex.TangentialSpeed) {
				return fmt.Errorf("record %d vertex %d has a non-finite speed", i, j)
			}
			positionLength, ok := vectorLength(vertex.Position)
			if !ok || math.Abs(positionLength-1) > 1e-12 {
				return fmt.Errorf("record %d vertex %d position is not a unit vector", i, j)
			}
			normalOK := vertex.Flags&SubductionFrontNormalAvailable != 0
			tangentOK := vertex.Flags&SubductionFrontTangentAvailable != 0
			if normalOK && !tangentOK {
				return fmt.Errorf("record %d vertex %d has a normal without a tangent", i, j)
			}
			if !normalOK && (vertex.Normal != [3]float64{} || vertex.NormalSpeed != 0) {
				return fmt.Errorf("record %d vertex %d has unavailable normal data that is not zero", i, j)
			}
			if !tangentOK && (vertex.Tangent != [3]float64{} || vertex.TangentialSpeed != 0) {
				return fmt.Errorf("record %d vertex %d has unavailable tangent data that is not zero", i, j)
			}
			if tangentOK {
				length, ok := vectorLength(vertex.Tangent)
				if !ok || math.Abs(length-1) > 1e-12 || math.Abs(dot(vertex.Position, vertex.Tangent)) > 1e-10 {
					return fmt.Errorf("record %d vertex %d tangent is not a unit tangent vector", i, j)
				}
			}
			if normalOK {
				length, ok := vectorLength(vertex.Normal)
				positionDot := dot(vertex.Position, vertex.Normal)
				tangentDot := dot(vertex.Normal, vertex.Tangent)
				if !ok || math.Abs(length-1) > 1e-12 {
					return fmt.Errorf("record %d vertex %d normal length %.17g is not 1", i, j, length)
				}
				if math.Abs(positionDot) > 1e-10 {
					return fmt.Errorf("record %d vertex %d normal-position dot %.17g exceeds tolerance", i, j, positionDot)
				}
				if math.Abs(tangentDot) > 1e-10 {
					return fmt.Errorf("record %d vertex %d normal-tangent dot %.17g exceeds tolerance", i, j, tangentDot)
				}
			}
			limit := 2 * cfg.MaxPlateSpeed * (1 + 1e-12)
			if math.Abs(vertex.NormalSpeed) > limit || math.Abs(vertex.TangentialSpeed) > limit {
				return fmt.Errorf("record %d vertex %d speed exceeds 2 × Config.MaxPlateSpeed", i, j)
			}
		}
	}
	return nil
}

const (
	tectonicEventVertexSize     = 89
	tectonicEventHeaderSize     = 48
	tectonicComponentHeaderSize = 24
)

func encodeTectonicEventHistory(history []TectonicEventSnapshot) []byte {
	le := binary.LittleEndian
	payload := le.AppendUint32(nil, uint32(len(history)))
	for _, event := range history {
		payload = le.AppendUint32(payload, event.ID)
		payload = append(payload, byte(event.Type), 0, 0, 0)
		payload = le.AppendUint64(payload, math.Float64bits(event.Time))
		payload = le.AppendUint32(payload, event.CollisionEvent)
		payload = le.AppendUint64(payload, event.DonorIdentity)
		payload = le.AppendUint64(payload, event.RecipientIdentity)
		payload = le.AppendUint64(payload, event.ParentIdentity)
		payload = le.AppendUint32(payload, uint32(len(event.Children)))
		for _, child := range event.Children {
			payload = le.AppendUint64(payload, child)
		}
		payload = le.AppendUint32(payload, uint32(len(event.Anchors)))
		for _, anchor := range event.Anchors {
			payload = le.AppendUint64(payload, anchor.ChildIdentity)
			for _, v := range anchor.Position {
				payload = le.AppendUint64(payload, math.Float64bits(v))
			}
		}
		payload = le.AppendUint32(payload, uint32(len(event.Components)))
		for _, component := range event.Components {
			payload = append(payload, byte(component.Type))
			if component.Closed {
				payload = append(payload, 1)
			} else {
				payload = append(payload, 0)
			}
			payload = le.AppendUint16(payload, 0)
			payload = le.AppendUint64(payload, component.SideAIdentity)
			payload = le.AppendUint64(payload, component.SideBIdentity)
			payload = le.AppendUint32(payload, uint32(len(component.Vertices)))
			for _, vertex := range component.Vertices {
				for _, v := range vertex.Position {
					payload = le.AppendUint64(payload, math.Float64bits(v))
				}
				for _, v := range vertex.Normal {
					payload = le.AppendUint64(payload, math.Float64bits(v))
				}
				for _, v := range vertex.Tangent {
					payload = le.AppendUint64(payload, math.Float64bits(v))
				}
				payload = le.AppendUint64(payload, math.Float64bits(vertex.NormalSpeed))
				payload = le.AppendUint64(payload, math.Float64bits(vertex.TangentialSpeed))
				payload = append(payload, vertex.Flags)
			}
		}
	}
	return payload
}

func decodeTectonicEventHistory(payload []byte) ([]TectonicEventSnapshot, error) {
	le := binary.LittleEndian
	if len(payload) < 4 {
		return nil, errors.New("payload is too short for an event count")
	}
	count := uint64(le.Uint32(payload))
	payload = payload[4:]
	if count > uint64(len(payload))/tectonicEventHeaderSize {
		return nil, errors.New("payload is too short for its event count")
	}
	history := make([]TectonicEventSnapshot, int(count))
	for i := range history {
		if len(payload) < tectonicEventHeaderSize {
			return nil, fmt.Errorf("event %d header is truncated", i)
		}
		data := payload[:tectonicEventHeaderSize]
		if data[5] != 0 || data[6] != 0 || data[7] != 0 {
			return nil, fmt.Errorf("event %d has non-zero reserved bytes", i)
		}
		childCount := uint64(le.Uint32(data[44:]))
		payload = payload[tectonicEventHeaderSize:]
		if childCount > uint64(len(payload))/8 {
			return nil, fmt.Errorf("event %d payload is too short for its child count", i)
		}
		event := TectonicEventSnapshot{
			ID:                le.Uint32(data),
			Type:              TectonicEventType(data[4]),
			Time:              math.Float64frombits(le.Uint64(data[8:])),
			CollisionEvent:    le.Uint32(data[16:]),
			DonorIdentity:     le.Uint64(data[20:]),
			RecipientIdentity: le.Uint64(data[28:]),
			ParentIdentity:    le.Uint64(data[36:]),
		}
		if childCount > 0 {
			event.Children = make([]uint64, int(childCount))
		}
		for j := range event.Children {
			event.Children[j] = le.Uint64(payload)
			payload = payload[8:]
		}
		if len(payload) < 4 {
			return nil, fmt.Errorf("event %d is missing an anchor count", i)
		}
		anchorCount := uint64(le.Uint32(payload))
		payload = payload[4:]
		if anchorCount > uint64(len(payload))/32 {
			return nil, fmt.Errorf("event %d payload is too short for its anchor count", i)
		}
		if anchorCount > 0 {
			event.Anchors = make([]TectonicEventAnchor, int(anchorCount))
		}
		for j := range event.Anchors {
			anchor := &event.Anchors[j]
			anchor.ChildIdentity = le.Uint64(payload)
			for k := range 3 {
				anchor.Position[k] = math.Float64frombits(le.Uint64(payload[8+8*k:]))
			}
			payload = payload[32:]
		}
		if len(payload) < 4 {
			return nil, fmt.Errorf("event %d is missing a component count", i)
		}
		componentCount := uint64(le.Uint32(payload))
		payload = payload[4:]
		if componentCount > uint64(len(payload))/tectonicComponentHeaderSize {
			return nil, fmt.Errorf("event %d payload is too short for its component count", i)
		}
		if componentCount > 0 {
			event.Components = make([]TectonicEventComponent, int(componentCount))
		}
		for j := range event.Components {
			if len(payload) < tectonicComponentHeaderSize {
				return nil, fmt.Errorf("event %d component %d header is truncated", i, j)
			}
			data := payload[:tectonicComponentHeaderSize]
			if data[1]&^byte(1) != 0 || le.Uint16(data[2:]) != 0 {
				return nil, fmt.Errorf("event %d component %d has unknown flags or non-zero reserved bytes", i, j)
			}
			vertexCount := uint64(le.Uint32(data[20:]))
			payload = payload[tectonicComponentHeaderSize:]
			if vertexCount > uint64(len(payload))/tectonicEventVertexSize {
				return nil, fmt.Errorf("event %d component %d payload is too short for its vertex count", i, j)
			}
			component := TectonicEventComponent{
				Type:          TectonicEventGeometryType(data[0]),
				Closed:        data[1]&1 != 0,
				SideAIdentity: le.Uint64(data[4:]),
				SideBIdentity: le.Uint64(data[12:]),
				Vertices:      make([]TectonicEventVertex, int(vertexCount)),
			}
			for k := range component.Vertices {
				vertex := &component.Vertices[k]
				data := payload[:tectonicEventVertexSize]
				for c := range 3 {
					vertex.Position[c] = math.Float64frombits(le.Uint64(data[8*c:]))
					vertex.Normal[c] = math.Float64frombits(le.Uint64(data[24+8*c:]))
					vertex.Tangent[c] = math.Float64frombits(le.Uint64(data[48+8*c:]))
				}
				vertex.NormalSpeed = math.Float64frombits(le.Uint64(data[72:]))
				vertex.TangentialSpeed = math.Float64frombits(le.Uint64(data[80:]))
				vertex.Flags = data[88]
				payload = payload[tectonicEventVertexSize:]
			}
			event.Components[j] = component
		}
		history[i] = event
	}
	if len(payload) != 0 {
		return nil, fmt.Errorf("payload has %d trailing bytes", len(payload))
	}
	return history, nil
}

func checkTectonicEventHistory(history []TectonicEventSnapshot, lineage *PlateLineage, collisions []CollisionEvent, cfg Config) error {
	if history == nil {
		return nil
	}
	if lineage == nil {
		return errors.New("TEVT requires PLIN stable plate identities")
	}
	if uint64(len(history)) > math.MaxUint32 {
		return errors.New("event count exceeds u32")
	}
	linkedLineage := make([]bool, len(lineage.Events))
	linkedCollisions := make([]bool, len(collisions))
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	zero := [3]float64{}
	var previousID uint32
	for i, event := range history {
		if i > 0 && event.ID <= previousID {
			return fmt.Errorf("event %d ID is not in increasing PLIN order", i)
		}
		previousID = event.ID
		if uint64(event.ID) >= uint64(len(lineage.Events)) {
			return fmt.Errorf("event %d ID is outside PLIN", i)
		}
		if linkedLineage[event.ID] {
			return fmt.Errorf("event %d repeats a PLIN event ID", i)
		}
		linkedLineage[event.ID] = true
		lineageEvent := lineage.Events[event.ID]
		if !finite(event.Time) || event.Time < 0 || event.Time > cfg.Duration || event.Time != lineageEvent.Time {
			return fmt.Errorf("event %d time differs from linked PLIN event or is out of range", i)
		}
		if len(event.Components) > math.MaxUint32 || len(event.Children) > math.MaxUint32 ||
			len(event.Anchors) > math.MaxUint32 {
			return fmt.Errorf("event %d has too many children, anchors, or geometry components", i)
		}

		switch event.Type {
		case TectonicEventAccretionSnapshot:
			if lineageEvent.Type != PlateLineageAccreted ||
				event.CollisionEvent != lineageEvent.CollisionEvent ||
				uint64(event.CollisionEvent) >= uint64(len(collisions)) ||
				linkedCollisions[event.CollisionEvent] {
				return fmt.Errorf("event %d does not link one unique PLIN accretion and COLL record", i)
			}
			linkedCollisions[event.CollisionEvent] = true
			if event.DonorIdentity != lineageEvent.DonorIdentity ||
				event.RecipientIdentity != lineageEvent.RecipientIdentity ||
				event.DonorIdentity == event.RecipientIdentity ||
				event.ParentIdentity != 0 || len(event.Children) != 0 ||
				len(event.Anchors) != 0 {
				return fmt.Errorf("event %d has invalid accretion participants", i)
			}
			if collisions[event.CollisionEvent].Time != event.Time {
				return fmt.Errorf("event %d time differs from linked COLL record", i)
			}
			if len(event.Components) != 1 || event.Components[0].Type != TectonicEventPointSet {
				return fmt.Errorf("event %d must have one collision point-set component", i)
			}
		case TectonicEventRiftSplitSnapshot:
			if lineageEvent.Type != PlateLineageSplit ||
				event.CollisionEvent != NoCollisionEvent ||
				event.ParentIdentity != lineageEvent.PlateIdentity ||
				!slices.Equal(event.Children, lineageEvent.Children) ||
				len(event.Anchors) != len(event.Children) ||
				event.DonorIdentity != 0 || event.RecipientIdentity != 0 {
				return fmt.Errorf("event %d does not match its PLIN split event", i)
			}
			for j, anchor := range event.Anchors {
				if anchor.ChildIdentity != event.Children[j] {
					return fmt.Errorf("event %d anchor %d does not identify its corresponding child", i, j)
				}
				length, ok := vectorLength(anchor.Position)
				if !ok || math.Abs(length-1) > 1e-12 {
					return fmt.Errorf("event %d anchor %d position is not a unit vector", i, j)
				}
			}
		default:
			return fmt.Errorf("event %d has unknown type %d", i, event.Type)
		}

		for j, component := range event.Components {
			if uint64(len(component.Vertices)) > math.MaxUint32 || len(component.Vertices) == 0 {
				return fmt.Errorf("event %d component %d has no vertices or too many vertices", i, j)
			}
			switch component.Type {
			case TectonicEventPointSet:
				if event.Type != TectonicEventAccretionSnapshot || component.Closed ||
					component.SideAIdentity != 0 || component.SideBIdentity != 0 {
					return fmt.Errorf("event %d component %d has invalid point-set metadata", i, j)
				}
			case TectonicEventPolyline:
				if event.Type != TectonicEventRiftSplitSnapshot ||
					component.SideAIdentity >= component.SideBIdentity ||
					!slices.Contains(event.Children, component.SideAIdentity) ||
					!slices.Contains(event.Children, component.SideBIdentity) {
					return fmt.Errorf("event %d component %d has invalid rift participant sides", i, j)
				}
				if component.Closed && len(component.Vertices) < 3 ||
					!component.Closed && len(component.Vertices) < 2 {
					return fmt.Errorf("event %d component %d has too few polyline vertices", i, j)
				}
			default:
				return fmt.Errorf("event %d component %d has unknown geometry type %d", i, j, component.Type)
			}

			for k, vertex := range component.Vertices {
				if vertex.Flags & ^(TectonicEventNormalAvailable|TectonicEventTangentAvailable) != 0 {
					return fmt.Errorf("event %d component %d vertex %d has unknown flags", i, j, k)
				}
				positionLength, ok := vectorLength(vertex.Position)
				if !ok || math.Abs(positionLength-1) > 1e-12 {
					return fmt.Errorf("event %d component %d vertex %d position is not a unit vector", i, j, k)
				}
				if !finite(vertex.NormalSpeed) || !finite(vertex.TangentialSpeed) {
					return fmt.Errorf("event %d component %d vertex %d has a non-finite speed", i, j, k)
				}
				if component.Type == TectonicEventPointSet {
					if vertex.Flags != 0 || vertex.Normal != zero || vertex.Tangent != zero ||
						vertex.NormalSpeed != 0 || vertex.TangentialSpeed != 0 {
						return fmt.Errorf("event %d component %d vertex %d point has invented frame or kinematics", i, j, k)
					}
					continue
				}
				normalOK := vertex.Flags&TectonicEventNormalAvailable != 0
				tangentOK := vertex.Flags&TectonicEventTangentAvailable != 0
				if normalOK && !tangentOK {
					return fmt.Errorf("event %d component %d vertex %d has a normal without a tangent", i, j, k)
				}
				if !normalOK && (vertex.Normal != zero || vertex.NormalSpeed != 0) {
					return fmt.Errorf("event %d component %d vertex %d has unavailable normal data that is not zero", i, j, k)
				}
				if !tangentOK && (vertex.Tangent != zero || vertex.TangentialSpeed != 0) {
					return fmt.Errorf("event %d component %d vertex %d has unavailable tangent data that is not zero", i, j, k)
				}
				if tangentOK {
					length, ok := vectorLength(vertex.Tangent)
					if !ok || math.Abs(length-1) > 1e-12 || math.Abs(dot(vertex.Position, vertex.Tangent)) > 1e-10 {
						return fmt.Errorf("event %d component %d vertex %d tangent is not a unit tangent vector", i, j, k)
					}
				}
				if normalOK {
					length, ok := vectorLength(vertex.Normal)
					if !ok || math.Abs(length-1) > 1e-12 ||
						math.Abs(dot(vertex.Position, vertex.Normal)) > 1e-10 ||
						math.Abs(dot(vertex.Tangent, vertex.Normal)) > 1e-10 {
						return fmt.Errorf("event %d component %d vertex %d normal is not a unit cross-boundary tangent", i, j, k)
					}
				}
				limit := 2 * cfg.MaxPlateSpeed * (1 + 1e-12)
				if math.Abs(vertex.NormalSpeed) > limit || math.Abs(vertex.TangentialSpeed) > limit {
					return fmt.Errorf("event %d component %d vertex %d speed exceeds 2 × Config.MaxPlateSpeed", i, j, k)
				}
			}
			if component.Closed && component.Vertices[0].Position == component.Vertices[len(component.Vertices)-1].Position {
				return fmt.Errorf("event %d component %d repeats its first vertex to close the path", i, j)
			}
		}
	}
	for i, event := range lineage.Events {
		if event.Type == PlateLineageAccreted || event.Type == PlateLineageSplit {
			if !linkedLineage[i] {
				return fmt.Errorf("PLIN event %d has no TEVT snapshot", i)
			}
		}
	}
	for i, linked := range linkedCollisions {
		if !linked {
			return fmt.Errorf("COLL event %d has no TEVT snapshot", i)
		}
	}
	return nil
}

func encodeDeformationHistory(history *DeformationHistory) []byte {
	le := binary.LittleEndian
	payload := le.AppendUint32(nil, uint32(len(history.CollisionShortening)))
	for _, proxy := range history.CollisionShortening {
		payload = le.AppendUint64(payload, math.Float64bits(proxy.StartTime))
		payload = le.AppendUint64(payload, math.Float64bits(proxy.EndTime))
		payload = le.AppendUint64(payload, proxy.DonorIdentity)
		payload = le.AppendUint64(payload, proxy.RecipientIdentity)
		payload = le.AppendUint64(payload, math.Float64bits(proxy.ShorteningKm))
		for _, v := range proxy.Centroid {
			payload = le.AppendUint64(payload, math.Float64bits(v))
		}
		for _, v := range proxy.Direction {
			payload = le.AppendUint64(payload, math.Float64bits(v))
		}
		payload = le.AppendUint32(payload, uint32(len(proxy.CollisionEvents)))
		payload = le.AppendUint32(payload, uint32(len(proxy.LineageEvents)))
		for _, id := range proxy.CollisionEvents {
			payload = le.AppendUint32(payload, id)
		}
		for _, id := range proxy.LineageEvents {
			payload = le.AppendUint32(payload, id)
		}
	}
	payload = le.AppendUint32(payload, uint32(len(history.RiftOpening)))
	for _, proxy := range history.RiftOpening {
		payload = le.AppendUint32(payload, proxy.EventID)
		payload = le.AppendUint64(payload, math.Float64bits(proxy.StartTime))
		payload = le.AppendUint64(payload, math.Float64bits(proxy.EndTime))
		payload = le.AppendUint32(payload, uint32(len(proxy.Vertices)))
		for _, vertex := range proxy.Vertices {
			payload = le.AppendUint32(payload, vertex.Component)
			payload = le.AppendUint32(payload, vertex.Vertex)
			payload = le.AppendUint64(payload, math.Float64bits(vertex.OpeningKm))
			if vertex.Available {
				payload = append(payload, 1, 0, 0, 0)
			} else {
				payload = append(payload, 0, 0, 0, 0)
			}
		}
	}
	return payload
}

func decodeDeformationHistory(payload []byte) (*DeformationHistory, error) {
	le := binary.LittleEndian
	readU32 := func(data *[]byte) (uint32, error) {
		if len(*data) < 4 {
			return 0, errors.New("payload is truncated")
		}
		value := le.Uint32(*data)
		*data = (*data)[4:]
		return value, nil
	}
	readU64 := func(data *[]byte) (uint64, error) {
		if len(*data) < 8 {
			return 0, errors.New("payload is truncated")
		}
		value := le.Uint64(*data)
		*data = (*data)[8:]
		return value, nil
	}
	count, err := readU32(&payload)
	if err != nil {
		return nil, errors.New("payload is too short for collision proxy count")
	}
	if uint64(count) > uint64(len(payload))/96 {
		return nil, errors.New("payload is too short for collision proxy records")
	}
	history := &DeformationHistory{CollisionShortening: make([]CollisionShorteningProxy, count)}
	for i := range history.CollisionShortening {
		record := &history.CollisionShortening[i]
		readFloat := func() (float64, error) {
			value, err := readU64(&payload)
			return math.Float64frombits(value), err
		}
		var err error
		record.StartTime, err = readFloat()
		if err != nil {
			return nil, fmt.Errorf("collision proxy %d: %w", i, err)
		}
		record.EndTime, err = readFloat()
		if err != nil {
			return nil, fmt.Errorf("collision proxy %d: %w", i, err)
		}
		record.DonorIdentity, err = readU64(&payload)
		if err != nil {
			return nil, fmt.Errorf("collision proxy %d: %w", i, err)
		}
		record.RecipientIdentity, err = readU64(&payload)
		if err != nil {
			return nil, fmt.Errorf("collision proxy %d: %w", i, err)
		}
		record.ShorteningKm, err = readFloat()
		if err != nil {
			return nil, fmt.Errorf("collision proxy %d: %w", i, err)
		}
		for j := range 3 {
			record.Centroid[j], err = readFloat()
			if err != nil {
				return nil, fmt.Errorf("collision proxy %d: %w", i, err)
			}
		}
		for j := range 3 {
			record.Direction[j], err = readFloat()
			if err != nil {
				return nil, fmt.Errorf("collision proxy %d: %w", i, err)
			}
		}
		collisionCount, err := readU32(&payload)
		if err != nil {
			return nil, fmt.Errorf("collision proxy %d has no collision-link count", i)
		}
		lineageCount, err := readU32(&payload)
		if err != nil {
			return nil, fmt.Errorf("collision proxy %d has no lineage-link count", i)
		}
		if uint64(collisionCount) > uint64(len(payload))/4 {
			return nil, fmt.Errorf("collision proxy %d is too short for collision links", i)
		}
		record.CollisionEvents = make([]uint32, collisionCount)
		for j := range record.CollisionEvents {
			record.CollisionEvents[j] = le.Uint32(payload)
			payload = payload[4:]
		}
		if uint64(lineageCount) > uint64(len(payload))/4 {
			return nil, fmt.Errorf("collision proxy %d is too short for lineage links", i)
		}
		record.LineageEvents = make([]uint32, lineageCount)
		for j := range record.LineageEvents {
			record.LineageEvents[j] = le.Uint32(payload)
			payload = payload[4:]
		}
	}
	riftCount, err := readU32(&payload)
	if err != nil {
		return nil, errors.New("payload is too short for rift proxy count")
	}
	if uint64(riftCount) > uint64(len(payload))/24 {
		return nil, errors.New("payload is too short for rift proxy records")
	}
	history.RiftOpening = make([]RiftOpeningProxy, riftCount)
	for i := range history.RiftOpening {
		record := &history.RiftOpening[i]
		var eventID, vertexCount uint32
		eventID, err = readU32(&payload)
		if err != nil {
			return nil, fmt.Errorf("rift proxy %d header is truncated", i)
		}
		start, err := readU64(&payload)
		if err != nil {
			return nil, fmt.Errorf("rift proxy %d header is truncated", i)
		}
		end, err := readU64(&payload)
		if err != nil {
			return nil, fmt.Errorf("rift proxy %d header is truncated", i)
		}
		vertexCount, err = readU32(&payload)
		if err != nil {
			return nil, fmt.Errorf("rift proxy %d header is truncated", i)
		}
		record.EventID = eventID
		record.StartTime, record.EndTime = math.Float64frombits(start), math.Float64frombits(end)
		if uint64(vertexCount) > uint64(len(payload))/20 {
			return nil, fmt.Errorf("rift proxy %d is too short for its vertex count", i)
		}
		if vertexCount > 0 {
			record.Vertices = make([]RiftOpeningVertex, vertexCount)
		}
		for j := range record.Vertices {
			data := payload[:20]
			if data[17] != 0 || data[18] != 0 || data[19] != 0 || data[16] > 1 {
				return nil, fmt.Errorf("rift proxy %d vertex %d has invalid flags or reserved bytes", i, j)
			}
			record.Vertices[j] = RiftOpeningVertex{
				Component: le.Uint32(data),
				Vertex:    le.Uint32(data[4:]),
				OpeningKm: math.Float64frombits(le.Uint64(data[8:])),
				Available: data[16] == 1,
			}
			payload = payload[20:]
		}
	}
	if len(payload) != 0 {
		return nil, fmt.Errorf("payload has %d trailing bytes", len(payload))
	}
	return history, nil
}

func checkDeformationHistory(history *DeformationHistory, lineage *PlateLineage, collisions []CollisionEvent,
	events []TectonicEventSnapshot, cfg Config) error {
	if history == nil {
		return nil
	}
	if lineage == nil || events == nil {
		return errors.New("DPRX requires PLIN and TEVT")
	}
	if uint64(len(history.CollisionShortening)) > math.MaxUint32 ||
		uint64(len(history.RiftOpening)) > math.MaxUint32 {
		return errors.New("proxy count exceeds u32")
	}
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	vector := func(v [3]float64) (float64, bool) {
		length2 := 0.0
		for _, x := range v {
			if !finite(x) {
				return 0, false
			}
			length2 += x * x
		}
		return math.Sqrt(length2), true
	}
	linkedCollisions := make([]bool, len(collisions))
	linkedLineage := make([]bool, len(lineage.Events))
	var previousCollisionEnd float64
	for i, proxy := range history.CollisionShortening {
		if i > 0 && proxy.EndTime < previousCollisionEnd {
			return fmt.Errorf("collision proxy %d is out of event-time order", i)
		}
		previousCollisionEnd = proxy.EndTime
		if !finite(proxy.StartTime) || !finite(proxy.EndTime) ||
			proxy.StartTime < 0 || !(proxy.EndTime > proxy.StartTime) || proxy.EndTime > cfg.Duration {
			return fmt.Errorf("collision proxy %d has invalid time bounds", i)
		}
		if !finite(proxy.ShorteningKm) || proxy.ShorteningKm < 0 ||
			proxy.ShorteningKm > 2*cfg.MaxPlateSpeed*(proxy.EndTime-proxy.StartTime)*(1+1e-12) {
			return fmt.Errorf("collision proxy %d has invalid shortening distance", i)
		}
		if proxy.DonorIdentity == proxy.RecipientIdentity ||
			len(proxy.CollisionEvents) == 0 || len(proxy.CollisionEvents) != len(proxy.LineageEvents) ||
			uint64(len(proxy.CollisionEvents)) > math.MaxUint32 || uint64(len(proxy.LineageEvents)) > math.MaxUint32 {
			return fmt.Errorf("collision proxy %d has invalid participants or links", i)
		}
		centroidLength, ok := vector(proxy.Centroid)
		if !ok || centroidLength != 0 && math.Abs(centroidLength-1) > 1e-12 {
			return fmt.Errorf("collision proxy %d centroid is not zero or a unit vector", i)
		}
		directionLength, ok := vector(proxy.Direction)
		if !ok || directionLength != 0 && math.Abs(directionLength-1) > 1e-12 {
			return fmt.Errorf("collision proxy %d direction is not zero or a unit vector", i)
		}
		if directionLength > 0 && (centroidLength == 0 || math.Abs(dot(proxy.Centroid, proxy.Direction)) > 1e-10) {
			return fmt.Errorf("collision proxy %d direction is not tangent at its centroid", i)
		}
		var previousCollisionID, previousLineageID uint32
		for j, collisionID := range proxy.CollisionEvents {
			lineageID := proxy.LineageEvents[j]
			if uint64(collisionID) >= uint64(len(collisions)) || uint64(lineageID) >= uint64(len(lineage.Events)) ||
				linkedCollisions[collisionID] || linkedLineage[lineageID] ||
				j > 0 && (collisionID <= previousCollisionID || lineageID <= previousLineageID) {
				return fmt.Errorf("collision proxy %d has an invalid or repeated event link", i)
			}
			previousCollisionID, previousLineageID = collisionID, lineageID
			collision, lifecycle := collisions[collisionID], lineage.Events[lineageID]
			if lifecycle.Type != PlateLineageAccreted || lifecycle.CollisionEvent != collisionID ||
				lifecycle.Time != proxy.EndTime || collision.Time != proxy.EndTime ||
				lifecycle.DonorIdentity != proxy.DonorIdentity || lifecycle.RecipientIdentity != proxy.RecipientIdentity {
				return fmt.Errorf("collision proxy %d links inconsistent COLL and PLIN records", i)
			}
			if j == 0 && (proxy.Centroid != collision.Centroid || proxy.Direction != collision.ConvergenceDirection) {
				return fmt.Errorf("collision proxy %d location or direction differs from its first COLL link", i)
			}
			linkedCollisions[collisionID], linkedLineage[lineageID] = true, true
		}
	}
	for i, linked := range linkedCollisions {
		if !linked {
			return fmt.Errorf("COLL record %d has no collision-closure proxy", i)
		}
	}
	for i, lifecycle := range lineage.Events {
		if lifecycle.Type == PlateLineageAccreted && !linkedLineage[i] {
			return fmt.Errorf("PLIN accretion %d has no collision-closure proxy", i)
		}
	}

	byEvent := make(map[uint32]TectonicEventSnapshot)
	for _, event := range events {
		byEvent[event.ID] = event
	}
	linkedRifts := make(map[uint32]bool)
	var previousRiftEvent uint32
	for i, proxy := range history.RiftOpening {
		if i > 0 && proxy.EventID <= previousRiftEvent {
			return fmt.Errorf("rift proxy %d is not ordered by event ID", i)
		}
		previousRiftEvent = proxy.EventID
		event, ok := byEvent[proxy.EventID]
		if !ok || event.Type != TectonicEventRiftSplitSnapshot || linkedRifts[proxy.EventID] {
			return fmt.Errorf("rift proxy %d does not reference one unique TEVT split", i)
		}
		linkedRifts[proxy.EventID] = true
		if !finite(proxy.StartTime) || !finite(proxy.EndTime) ||
			proxy.StartTime != event.Time || proxy.EndTime != min(event.Time+cfg.TimeStep, cfg.Duration) {
			return fmt.Errorf("rift proxy %d has invalid one-step time bounds", i)
		}
		vertices := make([]struct {
			component, vertex uint32
			value             TectonicEventVertex
		}, 0)
		for c, component := range event.Components {
			if component.Type != TectonicEventPolyline {
				continue
			}
			for v, vertex := range component.Vertices {
				vertices = append(vertices, struct {
					component, vertex uint32
					value             TectonicEventVertex
				}{uint32(c), uint32(v), vertex})
			}
		}
		if len(vertices) != len(proxy.Vertices) {
			return fmt.Errorf("rift proxy %d has %d vertices; TEVT has %d", i, len(proxy.Vertices), len(vertices))
		}
		if uint64(len(proxy.Vertices)) > math.MaxUint32 {
			return fmt.Errorf("rift proxy %d has more than u32 vertices", i)
		}
		step := proxy.EndTime - proxy.StartTime
		for j, record := range proxy.Vertices {
			want := vertices[j]
			if record.Component != want.component || record.Vertex != want.vertex {
				return fmt.Errorf("rift proxy %d vertex %d is not in TEVT order", i, j)
			}
			available := step > 0 && want.value.Flags&TectonicEventNormalAvailable != 0
			if record.Available != available || !finite(record.OpeningKm) ||
				!available && record.OpeningKm != 0 {
				return fmt.Errorf("rift proxy %d vertex %d has invalid availability or value", i, j)
			}
			if available {
				expected := max(0, want.value.NormalSpeed) * step
				if math.Abs(record.OpeningKm-expected) > 1e-12*max(1, math.Abs(expected)) {
					return fmt.Errorf("rift proxy %d vertex %d opening differs from its TEVT projection", i, j)
				}
			}
		}
	}
	for _, event := range events {
		if event.Type == TectonicEventRiftSplitSnapshot && !linkedRifts[event.ID] {
			return fmt.Errorf("TEVT rift split %d has no opening proxy", event.ID)
		}
	}
	return nil
}

func checkSubductionProxyAvailability(attribute *Attribute) error {
	if attribute == nil {
		return nil
	}
	if attribute.Type != Uint8 || attribute.Components != 1 {
		return errors.New("subduction_proxy_availability must be uint8 with 1 component")
	}
	for i, value := range attribute.Uint8s {
		if value&^uint8(3) != 0 {
			return fmt.Errorf("subduction_proxy_availability sample %d has reserved bits set", i)
		}
	}
	return nil
}

func vectorLength(v [3]float64) (float64, bool) {
	length2 := 0.0
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return 0, false
		}
		length2 += x * x
	}
	if math.IsNaN(length2) || math.IsInf(length2, 0) {
		return 0, false
	}
	return math.Sqrt(length2), true
}

func checkPlateMotionHistory(history []PlateMotionInterval, lineage *PlateLineage, cfg Config) error {
	if history == nil {
		return nil
	}
	if lineage == nil {
		return errors.New("PMOT requires PLIN stable plate identities")
	}
	if math.IsNaN(cfg.Duration) || math.IsInf(cfg.Duration, 0) || cfg.Duration < 0 {
		return errors.New("Config.Duration is not finite and non-negative")
	}
	if math.IsNaN(cfg.TimeStep) || math.IsInf(cfg.TimeStep, 0) || cfg.TimeStep <= 0 {
		return errors.New("Config.TimeStep is not finite and greater than 0")
	}
	if uint64(len(history)) > math.MaxUint32 {
		return errors.New("interval count exceeds u32")
	}
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	withinTimeTolerance := func(a, b float64) bool {
		scale := max(math.Abs(a), math.Abs(b))
		return math.Abs(a-b) <= 1e-12*scale+8*math.SmallestNonzeroFloat64
	}
	type life struct {
		birth float64
		death float64
	}
	lives := make(map[uint64]life)
	for _, event := range lineage.Events {
		switch event.Type {
		case PlateLineageCreated:
			lives[event.PlateIdentity] = life{birth: event.Time, death: cfg.Duration}
		case PlateLineageSplit:
			for _, id := range event.Children[1:] {
				lives[id] = life{birth: event.Time, death: cfg.Duration}
			}
		case PlateLineageDisappeared:
			span := lives[event.PlateIdentity]
			span.death = event.Time
			lives[event.PlateIdentity] = span
		}
	}

	perIdentity := make(map[uint64][]PlateMotionInterval)
	var (
		previousStart float64
		previousID    uint64
		previousEnd   float64
		previousFrame uint32
		havePrevious  bool
	)
	for i, interval := range history {
		if !finite(interval.StartTime) || !finite(interval.EndTime) ||
			interval.StartTime < 0 || interval.EndTime > cfg.Duration ||
			!(interval.EndTime > interval.StartTime) {
			return fmt.Errorf("interval %d has invalid time bounds", i)
		}
		duration := interval.EndTime - interval.StartTime
		expectedDuration := min(cfg.TimeStep, cfg.Duration-interval.StartTime)
		if !withinTimeTolerance(duration, expectedDuration) {
			return fmt.Errorf("interval %d does not span one simulation step", i)
		}
		if havePrevious {
			if interval.StartTime < previousStart ||
				interval.StartTime == previousStart && interval.PlateIdentity <= previousID {
				return fmt.Errorf("interval %d is not ordered by start time and stable identity", i)
			}
			if interval.StartTime != previousStart {
				if interval.StartTime != previousEnd {
					return fmt.Errorf("interval %d does not continue the preceding simulation step", i)
				}
				if interval.Frame < previousFrame || interval.Frame > previousFrame+1 {
					return fmt.Errorf("interval %d has an invalid resampling frame transition", i)
				}
			} else {
				if interval.Frame != previousFrame {
					return fmt.Errorf("interval %d differs in frame from another interval starting at the same time", i)
				}
				if interval.EndTime != previousEnd {
					return fmt.Errorf("interval %d has a different end time from another interval starting at the same time", i)
				}
			}
		} else if interval.StartTime != 0 || interval.Frame != 0 {
			return errors.New("first interval does not start at time 0 in frame 0")
		}
		previousStart, previousID = interval.StartTime, interval.PlateIdentity
		previousEnd, previousFrame, havePrevious = interval.EndTime, interval.Frame, true

		span, ok := lives[interval.PlateIdentity]
		if !ok || interval.StartTime < span.birth || interval.EndTime > span.death {
			return fmt.Errorf("interval %d is outside stable identity %d's lifetime", i, interval.PlateIdentity)
		}
		norm2 := 0.0
		for _, x := range interval.Rotation {
			if !finite(x) {
				return fmt.Errorf("interval %d rotation is not finite", i)
			}
			norm2 += x * x
		}
		if math.Abs(norm2-1) > 1e-12 {
			return fmt.Errorf("interval %d rotation is not a unit quaternion", i)
		}
		perIdentity[interval.PlateIdentity] = append(perIdentity[interval.PlateIdentity], interval)
	}
	if cfg.Duration == 0 {
		if len(history) != 0 {
			return errors.New("zero-duration world has motion intervals")
		}
		return nil
	}
	if len(history) == 0 || history[0].StartTime != 0 || !withinTimeTolerance(previousEnd, cfg.Duration) {
		return errors.New("motion history does not cover Config.Duration")
	}
	for id, span := range lives {
		intervals := perIdentity[id]
		if !(span.death > span.birth) {
			if len(intervals) != 0 {
				return fmt.Errorf("stable identity %d has intervals but no lifetime", id)
			}
			continue
		}
		if len(intervals) == 0 {
			if withinTimeTolerance(span.birth, cfg.Duration) {
				continue
			}
			return fmt.Errorf("stable identity %d has no motion intervals", id)
		}
		if intervals[0].StartTime != span.birth ||
			!withinTimeTolerance(intervals[len(intervals)-1].EndTime, span.death) {
			return fmt.Errorf("stable identity %d motion intervals do not cover its lifetime", id)
		}
		for i := 1; i < len(intervals); i++ {
			if intervals[i].StartTime != intervals[i-1].EndTime {
				return fmt.Errorf("stable identity %d has a gap or overlap in its motion history", id)
			}
		}
	}
	return nil
}

func checkPlateLineage(lineage *PlateLineage, plate *Attribute, motionCount int, collisions []CollisionEvent, cfg Config) error {
	if lineage == nil {
		return nil
	}
	if plate == nil || plate.Type != Int32 || plate.Components != 1 {
		return errors.New("PLIN requires an int32 plate attribute with 1 component")
	}
	if len(lineage.FinalPlates) == 0 || len(lineage.FinalPlates) > len(plate.Int32s) {
		return errors.New("final plate identity count is outside 1 to the sample count")
	}
	if uint64(len(lineage.Events)) > math.MaxUint32 {
		return errors.New("lifecycle event count exceeds u32")
	}
	if len(lineage.FinalPlates) != motionCount {
		return errors.New("final plate identity count differs from PLAT")
	}
	finalSeen := make([]bool, len(lineage.FinalPlates))
	for sample, label := range plate.Int32s {
		if label < 0 || int(label) >= len(finalSeen) {
			return fmt.Errorf("sample %d has plate label %d outside PLIN", sample, label)
		}
		finalSeen[label] = true
	}
	for label, seen := range finalSeen {
		if !seen {
			return fmt.Errorf("final plate label %d has no samples", label)
		}
	}

	active := make(map[uint64]bool)
	nextID := uint64(0)
	initialCount := 0
	initialEnded := false
	linkedCollisions := make([]bool, len(collisions))
	var previousTime float64
	for i, event := range lineage.Events {
		if math.IsNaN(event.Time) || math.IsInf(event.Time, 0) || event.Time < 0 || event.Time > cfg.Duration {
			return fmt.Errorf("event %d time is outside 0 to Config.Duration", i)
		}
		if i > 0 && event.Time < previousTime {
			return fmt.Errorf("event %d is earlier than the preceding event", i)
		}
		previousTime = event.Time
		switch event.Type {
		case PlateLineageCreated:
			if initialEnded {
				return fmt.Errorf("event %d creates an initial plate after lifecycle events began", i)
			}
			if event.Time != 0 || event.PlateIdentity != nextID {
				return fmt.Errorf("event %d has an invalid initial identity or time", i)
			}
			active[event.PlateIdentity] = true
			nextID++
			initialCount++
		case PlateLineageSplit:
			initialEnded = true
			if !active[event.PlateIdentity] || len(event.Children) < 2 {
				return fmt.Errorf("event %d splits an inactive plate or has fewer than two children", i)
			}
			if len(event.Children) > 4 {
				return fmt.Errorf("event %d has more than four split children", i)
			}
			if event.Children[0] != event.PlateIdentity {
				return fmt.Errorf("event %d does not retain the parent identity as its first child", i)
			}
			for j, id := range event.Children {
				if j == 0 {
					continue
				}
				if id != nextID {
					return fmt.Errorf("event %d child %d is not the next stable identity", i, j)
				}
				active[id] = true
				nextID++
			}
		case PlateLineageAccreted:
			initialEnded = true
			if !active[event.DonorIdentity] || !active[event.RecipientIdentity] || event.DonorIdentity == event.RecipientIdentity {
				return fmt.Errorf("event %d has invalid accretion participants", i)
			}
			if int(event.CollisionEvent) >= len(collisions) || linkedCollisions[event.CollisionEvent] {
				return fmt.Errorf("event %d has an invalid or duplicate COLL link", i)
			}
			if collisions[event.CollisionEvent].Time != event.Time {
				return fmt.Errorf("event %d time differs from linked COLL record", i)
			}
			linkedCollisions[event.CollisionEvent] = true
		case PlateLineageDisappeared:
			initialEnded = true
			if !active[event.PlateIdentity] {
				return fmt.Errorf("event %d disappears an inactive plate", i)
			}
			active[event.PlateIdentity] = false
		default:
			return fmt.Errorf("event %d has unknown type %d", i, event.Type)
		}
	}
	if cfg.Plates > 0 && initialCount != cfg.Plates {
		return fmt.Errorf("has %d initial identities, Config.Plates is %d", initialCount, cfg.Plates)
	}
	for i, linked := range linkedCollisions {
		if !linked {
			return fmt.Errorf("COLL record %d has no PLIN accretion link", i)
		}
	}
	finalIDs := make(map[uint64]bool, len(lineage.FinalPlates))
	for label, id := range lineage.FinalPlates {
		if !active[id] || finalIDs[id] {
			return fmt.Errorf("final plate label %d maps to an inactive or repeated identity", label)
		}
		finalIDs[id] = true
	}
	for id, isActive := range active {
		if isActive && !finalIDs[id] {
			return fmt.Errorf("active identity %d has no final plate label", id)
		}
		if !isActive && finalIDs[id] {
			return fmt.Errorf("inactive identity %d has a final plate label", id)
		}
	}
	return nil
}

// encodePaths encodes the optional PATH section.
func encodePaths(junctions []PathJunction, paths []Path) []byte {
	le := binary.LittleEndian
	payload := make([]byte, 0, 8+24*len(junctions)+24*len(paths))
	payload = le.AppendUint32(payload, uint32(len(junctions)))
	for _, junction := range junctions {
		for _, v := range junction.Position {
			payload = le.AppendUint64(payload, math.Float64bits(v))
		}
	}
	payload = le.AppendUint32(payload, uint32(len(paths)))
	for _, path := range paths {
		payload = append(payload, byte(path.Kind))
		if path.Closed {
			payload = append(payload, 1)
		} else {
			payload = append(payload, 0)
		}
		payload = le.AppendUint16(payload, 0)
		payload = le.AppendUint32(payload, uint32(path.PlateA))
		payload = le.AppendUint32(payload, uint32(path.PlateB))
		payload = le.AppendUint32(payload, uint32(path.StartJunction))
		payload = le.AppendUint32(payload, uint32(path.EndJunction))
		payload = le.AppendUint32(payload, uint32(len(path.Controls)))
		for _, control := range path.Controls {
			for _, v := range control.Position {
				payload = le.AppendUint64(payload, math.Float64bits(v))
			}
			for _, v := range control.Tangent {
				payload = le.AppendUint64(payload, math.Float64bits(v))
			}
		}
	}
	return payload
}

// encodeBoundaryKinematics encodes the optional BKIN section.
func encodeBoundaryKinematics(records []BoundaryPathKinematics) []byte {
	le := binary.LittleEndian
	payload := le.AppendUint32(nil, uint32(len(records)))
	for _, record := range records {
		payload = le.AppendUint32(payload, uint32(record.PathIndex))
		payload = le.AppendUint32(payload, uint32(len(record.Samples)))
		for _, sample := range record.Samples {
			for _, v := range sample.Position {
				payload = le.AppendUint64(payload, math.Float64bits(v))
			}
			for _, v := range sample.Normal {
				payload = le.AppendUint64(payload, math.Float64bits(v))
			}
			for _, v := range sample.Tangent {
				payload = le.AppendUint64(payload, math.Float64bits(v))
			}
			payload = le.AppendUint64(payload, math.Float64bits(sample.NormalSpeed))
			payload = le.AppendUint64(payload, math.Float64bits(sample.TangentialSpeed))
			payload = append(payload, sample.Flags)
		}
	}
	return payload
}

// decodeBoundaryKinematics decodes the BKIN section payload. Each sample
// has a fixed 89-byte record, so counts are checked before allocation.
func decodeBoundaryKinematics(payload []byte) ([]BoundaryPathKinematics, error) {
	const sampleSize = 89
	le := binary.LittleEndian
	if len(payload) < 4 {
		return nil, errors.New("payload is too short for a record count")
	}
	count := uint64(le.Uint32(payload))
	payload = payload[4:]
	if count > uint64(len(payload))/8 {
		return nil, errors.New("payload is too short for its record count")
	}
	records := make([]BoundaryPathKinematics, int(count))
	for i := range records {
		if len(payload) < 8 {
			return nil, fmt.Errorf("record %d header is truncated", i)
		}
		pathIndex := le.Uint32(payload)
		sampleCount := uint64(le.Uint32(payload[4:]))
		payload = payload[8:]
		if sampleCount > uint64(len(payload))/sampleSize {
			return nil, fmt.Errorf("record %d payload is too short for its sample count", i)
		}
		record := BoundaryPathKinematics{
			PathIndex: pathIndex,
			Samples:   make([]BoundaryKinematicSample, int(sampleCount)),
		}
		for j := range record.Samples {
			data := payload[:sampleSize]
			sample := &record.Samples[j]
			for k := range 3 {
				sample.Position[k] = math.Float64frombits(le.Uint64(data[8*k:]))
				sample.Normal[k] = math.Float64frombits(le.Uint64(data[24+8*k:]))
				sample.Tangent[k] = math.Float64frombits(le.Uint64(data[48+8*k:]))
			}
			sample.NormalSpeed = math.Float64frombits(le.Uint64(data[72:]))
			sample.TangentialSpeed = math.Float64frombits(le.Uint64(data[80:]))
			sample.Flags = data[88]
			payload = payload[sampleSize:]
		}
		records[i] = record
	}
	if len(payload) != 0 {
		return nil, fmt.Errorf("payload has %d trailing bytes", len(payload))
	}
	return records, nil
}

// checkBoundaryKinematics validates that BKIN records correspond one-to-one
// with boundary paths and contain finite, well-formed local frames.
func checkBoundaryKinematics(records []BoundaryPathKinematics, paths []Path, motions []PlateMotion) error {
	if records == nil {
		return nil
	}
	if paths == nil {
		return errors.New("BKIN is present but PATH is absent")
	}
	recordIndex := 0
	for pathIndex, path := range paths {
		if path.Kind != PathPlateBoundary {
			continue
		}
		if recordIndex >= len(records) {
			return fmt.Errorf("boundary path %d has no BKIN record", pathIndex)
		}
		record := records[recordIndex]
		if record.PathIndex != uint32(pathIndex) {
			return fmt.Errorf("BKIN record %d refers to path %d; want boundary path %d", recordIndex, record.PathIndex, pathIndex)
		}
		if path.PlateA < 0 || path.PlateB < 0 ||
			int(path.PlateA) >= len(motions) || int(path.PlateB) >= len(motions) {
			return fmt.Errorf("boundary path %d has no matching PLAT motions", pathIndex)
		}
		if len(record.Samples) != len(path.Controls) {
			return fmt.Errorf("BKIN record %d has %d samples for %d path controls", recordIndex, len(record.Samples), len(path.Controls))
		}
		for i, sample := range record.Samples {
			if sample.Position != path.Controls[i].Position {
				return fmt.Errorf("BKIN record %d sample %d location differs from its PATH control", recordIndex, i)
			}
			if sample.Flags&^(BoundaryKinematicsNormalAvailable|BoundaryKinematicsTangentAvailable) != 0 {
				return fmt.Errorf("BKIN record %d sample %d has unknown flags", recordIndex, i)
			}
			if !finite(sample.NormalSpeed) || !finite(sample.TangentialSpeed) {
				return fmt.Errorf("BKIN record %d sample %d has a non-finite speed", recordIndex, i)
			}
			normalOK := sample.Flags&BoundaryKinematicsNormalAvailable != 0
			tangentOK := sample.Flags&BoundaryKinematicsTangentAvailable != 0
			if normalOK && !tangentOK {
				return fmt.Errorf("BKIN record %d sample %d has a normal without a tangent", recordIndex, i)
			}
			if !normalOK && (sample.Normal != [3]float64{} || sample.NormalSpeed != 0) {
				return fmt.Errorf("BKIN record %d sample %d has unavailable normal data that is not zero", recordIndex, i)
			}
			if !tangentOK && (sample.Tangent != [3]float64{} || sample.TangentialSpeed != 0) {
				return fmt.Errorf("BKIN record %d sample %d has unavailable tangent data that is not zero", recordIndex, i)
			}
			if tangentOK && (!unitVector(sample.Tangent) ||
				math.Abs(dot(sample.Position, sample.Tangent)) > 1e-10) {
				return fmt.Errorf("BKIN record %d sample %d tangent is not a unit tangent vector", recordIndex, i)
			}
			if normalOK && (!unitVector(sample.Normal) ||
				math.Abs(dot(sample.Position, sample.Normal)) > 1e-10 ||
				math.Abs(dot(sample.Normal, sample.Tangent)) > 1e-10) {
				return fmt.Errorf("BKIN record %d sample %d normal is not a unit cross-boundary tangent", recordIndex, i)
			}
		}
		recordIndex++
	}
	if recordIndex != len(records) {
		return fmt.Errorf("BKIN has %d records for %d boundary paths", len(records), recordIndex)
	}
	return nil
}

func unitVector(v [3]float64) bool {
	if !finiteVec(v) {
		return false
	}
	return math.Abs(dot(v, v)-1) <= 1e-12
}

// decodePaths decodes the PATH section payload. Limits and geometric
// consistency are checked before counts are used to allocate slices.
func decodePaths(payload []byte) ([]PathJunction, []Path, error) {
	le := binary.LittleEndian
	if len(payload) < 8 {
		return nil, nil, errors.New("payload is too short for junction and path counts")
	}
	junctionCount := uint64(le.Uint32(payload))
	payload = payload[4:]
	if junctionCount > uint64(len(payload))/24 {
		return nil, nil, errors.New("payload is too short for its junction count")
	}
	junctions := make([]PathJunction, int(junctionCount))
	for i := range junctions {
		junctions[i].Position = [3]float64{
			math.Float64frombits(le.Uint64(payload)),
			math.Float64frombits(le.Uint64(payload[8:])),
			math.Float64frombits(le.Uint64(payload[16:])),
		}
		payload = payload[24:]
	}
	if len(payload) < 4 {
		return nil, nil, errors.New("payload is too short for a path count")
	}
	pathCount := uint64(le.Uint32(payload))
	payload = payload[4:]
	if pathCount > uint64(len(payload))/24 {
		return nil, nil, errors.New("payload is too short for its path count")
	}
	paths := make([]Path, int(pathCount))
	for i := range paths {
		if len(payload) < 24 {
			return nil, nil, errors.New("payload is too short for a path header")
		}
		kind, flags := PathKind(payload[0]), payload[1]
		if flags&^byte(1) != 0 || le.Uint16(payload[2:]) != 0 {
			return nil, nil, fmt.Errorf("path %d has unknown flags or non-zero reserved bits", i)
		}
		plateA, plateB := int32(le.Uint32(payload[4:])), int32(le.Uint32(payload[8:]))
		start, end := le.Uint32(payload[12:]), le.Uint32(payload[16:])
		count := uint64(le.Uint32(payload[20:]))
		payload = payload[24:]
		if count > uint64(len(payload))/48 {
			return nil, nil, fmt.Errorf("path %d payload is too short for its control count", i)
		}
		path := Path{
			Kind:          kind,
			PlateA:        plateA,
			PlateB:        plateB,
			Closed:        flags&1 != 0,
			StartJunction: int32(start),
			EndJunction:   int32(end),
			Controls:      make([]SplineControl, int(count)),
		}
		paths[i] = path
		for j := range paths[i].Controls {
			paths[i].Controls[j] = SplineControl{
				Position: [3]float64{
					math.Float64frombits(le.Uint64(payload)),
					math.Float64frombits(le.Uint64(payload[8:])),
					math.Float64frombits(le.Uint64(payload[16:])),
				},
				Tangent: [3]float64{
					math.Float64frombits(le.Uint64(payload[24:])),
					math.Float64frombits(le.Uint64(payload[32:])),
					math.Float64frombits(le.Uint64(payload[40:])),
				},
			}
			payload = payload[48:]
		}
	}
	if len(payload) != 0 {
		return nil, nil, fmt.Errorf("payload has %d trailing bytes", len(payload))
	}
	return junctions, paths, nil
}

// checkPaths validates the public path and junction contract.
func checkPaths(junctions []PathJunction, paths []Path) error {
	if paths == nil {
		if junctions != nil {
			return errors.New("Junctions is present but Paths is nil")
		}
		return nil
	}
	if junctions == nil {
		return errors.New("Paths is present but Junctions is nil")
	}
	if uint64(len(junctions)) > math.MaxUint32 || uint64(len(paths)) > math.MaxUint32 {
		return errors.New("junction or path count exceeds 2^32−1")
	}
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	unit := func(p [3]float64) bool {
		length2 := 0.0
		for _, x := range p {
			if !finite(x) {
				return false
			}
			length2 += x * x
		}
		return math.Abs(length2-1) <= 1e-12
	}
	for i, junction := range junctions {
		if !unit(junction.Position) {
			return fmt.Errorf("junction %d position is not a finite unit vector", i)
		}
	}
	used := make([]bool, len(junctions))
	for i, path := range paths {
		if uint64(len(path.Controls)) > math.MaxUint32 {
			return fmt.Errorf("path %d control count exceeds 2^32−1", i)
		}
		switch path.Kind {
		case PathPlateBoundary:
			if path.PlateA < 0 || path.PlateB <= path.PlateA {
				return fmt.Errorf("path %d plate numbers are not in ascending order", i)
			}
		case PathShoreline:
			if path.PlateA != -1 || path.PlateB != -1 {
				return fmt.Errorf("path %d shoreline has plate numbers", i)
			}
		default:
			return fmt.Errorf("path %d has unknown kind %d", i, path.Kind)
		}
		if path.Closed {
			if path.StartJunction != -1 || path.EndJunction != -1 {
				return fmt.Errorf("path %d is closed but has endpoint junctions", i)
			}
			if len(path.Controls) < 3 {
				return fmt.Errorf("path %d is closed with fewer than 3 controls", i)
			}
		} else {
			if len(path.Controls) < 2 {
				return fmt.Errorf("path %d is open with fewer than 2 controls", i)
			}
			for end, id := range []int32{path.StartJunction, path.EndJunction} {
				if id < 0 || int(id) >= len(junctions) {
					return fmt.Errorf("path %d endpoint %d has an invalid junction", i, end)
				}
				used[id] = true
				control := path.Controls[0]
				if end == 1 {
					control = path.Controls[len(path.Controls)-1]
				}
				p := junctions[id].Position
				for k := range 3 {
					if math.Abs(control.Position[k]-p[k]) > 1e-12 {
						return fmt.Errorf("path %d endpoint %d does not match its junction", i, end)
					}
				}
			}
		}
		for j, control := range path.Controls {
			if !unit(control.Position) {
				return fmt.Errorf("path %d control %d position is not a finite unit vector", i, j)
			}
			length2, tangentDot := 0.0, 0.0
			for k, x := range control.Tangent {
				if !finite(x) {
					return fmt.Errorf("path %d control %d tangent is not finite", i, j)
				}
				length2 += x * x
				tangentDot += control.Position[k] * x
			}
			if !finite(length2) || math.Abs(tangentDot) > 1e-10 {
				return fmt.Errorf("path %d control %d tangent is not finite and tangent to the sphere", i, j)
			}
		}
	}
	for i, exists := range used {
		if !exists {
			return fmt.Errorf("junction %d is not referenced by a path", i)
		}
	}
	return nil
}

// checkPathPlateReferences ensures boundary paths refer to labels in the
// world's final plate attribute.
func checkPathPlateReferences(attributes []Attribute, paths []Path) error {
	hasBoundary := false
	for _, path := range paths {
		hasBoundary = hasBoundary || path.Kind == PathPlateBoundary
	}
	if !hasBoundary {
		return nil
	}
	var plate *Attribute
	for i := range attributes {
		if attributes[i].Name == AttrPlate {
			plate = &attributes[i]
			break
		}
	}
	if plate == nil || plate.Type != Int32 || plate.Components != 1 {
		return errors.New("plate-boundary paths require the int32 plate attribute with 1 component")
	}
	labels := make(map[int32]bool)
	for i, id := range plate.Int32s {
		if id < 0 {
			return fmt.Errorf("sample %d has a negative plate number", i)
		}
		labels[id] = true
	}
	for i, path := range paths {
		if path.Kind == PathPlateBoundary && (!labels[path.PlateA] || !labels[path.PlateB]) {
			return fmt.Errorf("path %d refers to a plate number not present in the plate attribute", i)
		}
	}
	return nil
}

// Read decodes a datafile written by Write, in the format specified in
// docs/datafile.md.
//
// It reads from r up to and including the end of the datafile and no
// further. It makes a few large reads, so r need not be buffered.
//
// Everything in the file is checked: the identifier, the format version,
// each section's checksum, and the consistency of the contents. A world
// that Read returns can be given to Write, and Write then produces the
// bytes that were read, provided no attribute was skipped.
//
// An attribute whose element type this version of the library does not
// know is skipped: the world is returned without it. A section of a kind
// this version does not know is skipped likewise.
//
// Read does not call Config.Validate on the recorded Config.
//
// Errors wrap ErrNotDatafile, ErrUnsupportedVersion, ErrTruncated, or
// ErrCorrupt, or are the error that r returned.
func Read(r io.Reader) (*World, error) {
	le := binary.LittleEndian

	header := make([]byte, 12)
	if err := readFull(r, header, "the header"); err != nil {
		return nil, err
	}
	if string(header[:8]) != fileMagic {
		return nil, fmt.Errorf("%w: the first 8 bytes are %q, want %q", ErrNotDatafile, header[:8], fileMagic)
	}
	if v := le.Uint32(header[8:]); v != FormatVersion {
		return nil, fmt.Errorf("%w: found version %d, can read version %d", ErrUnsupportedVersion, v, FormatVersion)
	}

	corrupt := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s", ErrCorrupt, fmt.Sprintf(format, args...))
	}

	world := &World{}
	var haveMeta, haveSamples, haveTris, havePlateMotions, haveCollisionHistory, haveLineage, haveMotionHistory, haveSubductionHistory, haveTectonicEvents, haveDeformationHistory, haveCrustDomains, havePaths, haveBoundaryKinematics bool
	names := map[string]bool{}
	for index := 0; ; index++ {
		what := fmt.Sprintf("section %d", index)
		head := make([]byte, 12)
		if err := readFull(r, head, what); err != nil {
			return nil, err
		}
		kind := string(head[:4])
		what = fmt.Sprintf("section %d (%q)", index, kind)
		payload, err := readPayload(r, le.Uint64(head[4:]), what)
		if err != nil {
			return nil, err
		}
		sum := make([]byte, 4)
		if err := readFull(r, sum, what); err != nil {
			return nil, err
		}
		if got, want := crc32.Update(crc32.ChecksumIEEE(head), crc32.IEEETable, payload), le.Uint32(sum); got != want {
			return nil, corrupt("%s: checksum is %08x, the file records %08x", what, got, want)
		}

		switch kind {
		case kindMeta:
			if haveMeta {
				return nil, corrupt("%s: more than one META section", what)
			}
			haveMeta = true
			var meta fileMeta
			if err := json.Unmarshal(payload, &meta); err != nil {
				return nil, corrupt("%s: %v", what, err)
			}
			if meta.LibraryVersion == nil || meta.Config == nil {
				return nil, corrupt("%s: library_version or config is missing", what)
			}
			world.Version, world.Config = *meta.LibraryVersion, *meta.Config

		case kindSamples:
			if haveSamples {
				return nil, corrupt("%s: more than one SMPL section", what)
			}
			haveSamples = true
			if len(payload) < 4 {
				return nil, corrupt("%s: payload is %d bytes, too short for a count", what, len(payload))
			}
			n := uint64(le.Uint32(payload))
			if n > config.MaxSamples || uint64(len(payload)) != 4+24*n {
				return nil, corrupt("%s: payload is %d bytes for %d samples", what, len(payload), n)
			}
			world.Positions = make([][3]float64, n)
			for i, data := 0, payload[4:]; i < len(world.Positions); i, data = i+1, data[24:] {
				world.Positions[i] = [3]float64{
					math.Float64frombits(le.Uint64(data)),
					math.Float64frombits(le.Uint64(data[8:])),
					math.Float64frombits(le.Uint64(data[16:])),
				}
			}

		case kindTris:
			if haveTris {
				return nil, corrupt("%s: more than one TRIS section", what)
			}
			if !haveSamples {
				return nil, corrupt("%s: TRIS comes before SMPL", what)
			}
			haveTris = true
			if len(payload) < 4 {
				return nil, corrupt("%s: payload is %d bytes, too short for a count", what, len(payload))
			}
			n := uint64(le.Uint32(payload))
			if uint64(len(payload)) != 4+12*n {
				return nil, corrupt("%s: payload is %d bytes for %d triangles", what, len(payload), n)
			}
			world.Triangles = make([][3]int32, n)
			for t, data := 0, payload[4:]; t < len(world.Triangles); t, data = t+1, data[12:] {
				for c := range 3 {
					v := le.Uint32(data[4*c:])
					if uint64(v) >= uint64(len(world.Positions)) {
						return nil, corrupt("%s: triangle %d has corner %d; there are %d samples", what, t, v, len(world.Positions))
					}
					world.Triangles[t][c] = int32(v)
				}
			}

		case kindPlateMotion:
			if havePlateMotions {
				return nil, corrupt("%s: more than one PLAT section", what)
			}
			if !haveSamples {
				return nil, corrupt("%s: PLAT comes before SMPL", what)
			}
			havePlateMotions = true
			if len(payload) < 4 {
				return nil, corrupt("%s: payload is %d bytes, too short for a count", what, len(payload))
			}
			n := uint64(le.Uint32(payload))
			if n == 0 || n > uint64(len(world.Positions)) || uint64(len(payload)) != 4+32*n {
				return nil, corrupt("%s: payload is %d bytes for %d plate motions", what, len(payload), n)
			}
			world.PlateMotions = make([]PlateMotion, n)
			for k, data := 0, payload[4:]; k < len(world.PlateMotions); k, data = k+1, data[32:] {
				world.PlateMotions[k] = PlateMotion{
					Axis: [3]float64{
						math.Float64frombits(le.Uint64(data)),
						math.Float64frombits(le.Uint64(data[8:])),
						math.Float64frombits(le.Uint64(data[16:])),
					},
					AngularSpeed: math.Float64frombits(le.Uint64(data[24:])),
				}
			}

		case kindCollision:
			if haveCollisionHistory {
				return nil, corrupt("%s: more than one COLL section", what)
			}
			if !haveSamples {
				return nil, corrupt("%s: COLL comes before SMPL", what)
			}
			haveCollisionHistory = true
			history, err := decodeCollisionHistory(payload, len(world.Positions))
			if err != nil {
				return nil, corrupt("%s: %v", what, err)
			}
			world.CollisionHistory = history

		case kindLineage:
			if haveLineage {
				return nil, corrupt("%s: more than one PLIN section", what)
			}
			if !haveSamples {
				return nil, corrupt("%s: PLIN comes before SMPL", what)
			}
			haveLineage = true
			world.PlateLineage, err = decodePlateLineage(payload)
			if err != nil {
				return nil, corrupt("%s: %v", what, err)
			}

		case kindMotionHist:
			if haveMotionHistory {
				return nil, corrupt("%s: more than one PMOT section", what)
			}
			if !haveSamples {
				return nil, corrupt("%s: PMOT comes before SMPL", what)
			}
			haveMotionHistory = true
			world.PlateMotionHistory, err = decodePlateMotionHistory(payload)
			if err != nil {
				return nil, corrupt("%s: %v", what, err)
			}

		case kindSubduction:
			if haveSubductionHistory {
				return nil, corrupt("%s: more than one SFRN section", what)
			}
			if !haveSamples {
				return nil, corrupt("%s: SFRN comes before SMPL", what)
			}
			haveSubductionHistory = true
			world.SubductionFrontHistory, err = decodeSubductionFrontHistory(payload)
			if err != nil {
				return nil, corrupt("%s: %v", what, err)
			}

		case kindTectonicEvt:
			if haveTectonicEvents {
				return nil, corrupt("%s: more than one TEVT section", what)
			}
			if !haveSamples {
				return nil, corrupt("%s: TEVT comes before SMPL", what)
			}
			haveTectonicEvents = true
			world.TectonicEventHistory, err = decodeTectonicEventHistory(payload)
			if err != nil {
				return nil, corrupt("%s: %v", what, err)
			}

		case kindDeformation:
			if haveDeformationHistory {
				return nil, corrupt("%s: more than one DPRX section", what)
			}
			if !haveSamples {
				return nil, corrupt("%s: DPRX comes before SMPL", what)
			}
			haveDeformationHistory = true
			world.DeformationHistory, err = decodeDeformationHistory(payload)
			if err != nil {
				return nil, corrupt("%s: %v", what, err)
			}

		case kindCrustDomain:
			if haveCrustDomains {
				return nil, corrupt("%s: more than one CRDM section", what)
			}
			if !haveSamples {
				return nil, corrupt("%s: CRDM comes before SMPL", what)
			}
			haveCrustDomains = true
			world.CrustDomainHistory, err = decodeCrustDomainHistory(payload)
			if err != nil {
				return nil, corrupt("%s: %v", what, err)
			}

		case kindPaths:
			if havePaths {
				return nil, corrupt("%s: more than one PATH section", what)
			}
			if !haveSamples {
				return nil, corrupt("%s: PATH comes before SMPL", what)
			}
			havePaths = true
			world.Junctions, world.Paths, err = decodePaths(payload)
			if err != nil {
				return nil, corrupt("%s: %v", what, err)
			}

		case kindBoundaryKin:
			if haveBoundaryKinematics {
				return nil, corrupt("%s: more than one BKIN section", what)
			}
			if !haveSamples {
				return nil, corrupt("%s: BKIN comes before SMPL", what)
			}
			haveBoundaryKinematics = true
			world.BoundaryKinematics, err = decodeBoundaryKinematics(payload)
			if err != nil {
				return nil, corrupt("%s: %v", what, err)
			}

		case kindAttr:
			if !haveSamples {
				return nil, corrupt("%s: ATTR comes before SMPL", what)
			}
			a, known, err := decodeAttribute(payload, len(world.Positions))
			if err != nil {
				return nil, corrupt("%s: %v", what, err)
			}
			if names[a.Name] {
				return nil, corrupt("%s: attribute %q appears more than once", what, a.Name)
			}
			names[a.Name] = true
			if known {
				world.Attributes = append(world.Attributes, a)
			}

		case kindEnd:
			if len(payload) != 0 {
				return nil, corrupt("%s: payload is %d bytes, want 0", what, len(payload))
			}
			if !haveMeta || !haveSamples || !haveTris {
				return nil, corrupt("the file ends without a META, SMPL, or TRIS section")
			}
			if err := checkCollisionHistory(world.CollisionHistory, world.Positions, world.Config.Duration, world.Config.MaxPlateSpeed, world.Config.CollisionDistance); err != nil {
				return nil, corrupt("COLL: %v", err)
			}
			if err := checkPlateLineage(world.PlateLineage, world.Attribute(AttrPlate), len(world.PlateMotions), world.CollisionHistory, world.Config); err != nil {
				return nil, corrupt("PLIN: %v", err)
			}
			if err := checkPlateMotionHistory(world.PlateMotionHistory, world.PlateLineage, world.Config); err != nil {
				return nil, corrupt("PMOT: %v", err)
			}
			if err := checkSubductionFrontHistory(world.SubductionFrontHistory, world.PlateLineage, world.PlateMotionHistory, world.Config); err != nil {
				return nil, corrupt("SFRN: %v", err)
			}
			if err := checkTectonicEventHistory(world.TectonicEventHistory, world.PlateLineage, world.CollisionHistory, world.Config); err != nil {
				return nil, corrupt("TEVT: %v", err)
			}
			if err := checkDeformationHistory(world.DeformationHistory, world.PlateLineage, world.CollisionHistory, world.TectonicEventHistory, world.Config); err != nil {
				return nil, corrupt("DPRX: %v", err)
			}
			if err := checkCrustDomainHistory(world.CrustDomainHistory, world.Positions,
				world.Attribute(AttrCrustType), world.CollisionHistory, world.PlateLineage, world.Config.Duration); err != nil {
				return nil, corrupt("CRDM: %v", err)
			}
			if err := checkPaths(world.Junctions, world.Paths); err != nil {
				return nil, corrupt("PATH: %v", err)
			}
			if err := checkPathPlateReferences(world.Attributes, world.Paths); err != nil {
				return nil, corrupt("PATH: %v", err)
			}
			if err := checkBoundaryKinematics(world.BoundaryKinematics, world.Paths, world.PlateMotions); err != nil {
				return nil, corrupt("BKIN: %v", err)
			}
			if err := checkSubductionProxyAvailability(world.Attribute(AttrSubductionProxyAvailability)); err != nil {
				return nil, corrupt("ATTR: %v", err)
			}
			return world, nil

		default:
			// A section added by a later version of the library. Its
			// checksum has been verified; ignore its contents.
		}
	}
}

// decodeAttribute decodes the payload of an ATTR section for a world of
// n samples. known is false, and the attribute has a name but no data,
// when the element type is not one this version knows.
func decodeAttribute(payload []byte, n int) (a Attribute, known bool, err error) {
	short := errors.New("payload is too short for the attribute's header")
	text := func(what string) (string, error) {
		if len(payload) < 1 || len(payload) < 1+int(payload[0]) {
			return "", short
		}
		s := string(payload[1 : 1+payload[0]])
		payload = payload[1+payload[0]:]
		if !utf8.ValidString(s) {
			return "", fmt.Errorf("the %s is not valid UTF-8", what)
		}
		return s, nil
	}
	if a.Name, err = text("name"); err != nil {
		return a, false, err
	}
	if a.Name == "" {
		return a, false, errors.New("the name is empty")
	}
	if a.Unit, err = text("unit"); err != nil {
		return a, false, err
	}
	if len(payload) < 2 {
		return a, false, short
	}
	a.Type, a.Components = ElementType(payload[0]), int(payload[1])
	payload = payload[2:]
	if a.Components == 0 {
		return a, false, fmt.Errorf("attribute %q has 0 components", a.Name)
	}
	if a.Type.Size() == 0 {
		return a, false, nil
	}
	count := n * a.Components
	if len(payload) != count*a.Type.Size() {
		return a, false, fmt.Errorf("attribute %q has %d bytes of data; %d samples of %d %s components need %d",
			a.Name, len(payload), n, a.Components, a.Type, count*a.Type.Size())
	}
	le := binary.LittleEndian
	switch a.Type {
	case Uint8:
		a.Uint8s = append(make([]uint8, 0, count), payload...)
	case Int32:
		a.Int32s = make([]int32, count)
		for i := range a.Int32s {
			a.Int32s[i] = int32(le.Uint32(payload[4*i:]))
		}
	case Float32:
		a.Float32s = make([]float32, count)
		for i := range a.Float32s {
			a.Float32s[i] = math.Float32frombits(le.Uint32(payload[4*i:]))
		}
	case Float64:
		a.Float64s = make([]float64, count)
		for i := range a.Float64s {
			a.Float64s[i] = math.Float64frombits(le.Uint64(payload[8*i:]))
		}
	}
	return a, true, nil
}

// readFull fills buf from r. Running out of input is ErrTruncated.
func readFull(r io.Reader, buf []byte, what string) error {
	if _, err := io.ReadFull(r, buf); err != nil {
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return fmt.Errorf("%w: the input ends inside %s", ErrTruncated, what)
		}
		return err
	}
	return nil
}

// readPayload reads a payload of the given length. The length comes from
// the file and may be wrong, so memory is allocated only as fast as data
// actually arrives.
func readPayload(r io.Reader, length uint64, what string) ([]byte, error) {
	const step = 1 << 20
	buf := make([]byte, 0, min(length, step))
	for uint64(len(buf)) < length {
		grow := int(min(length-uint64(len(buf)), uint64(max(len(buf), step))))
		at := len(buf)
		buf = append(buf, make([]byte, grow)...)
		if err := readFull(r, buf[at:], what); err != nil {
			return nil, err
		}
	}
	return buf, nil
}
