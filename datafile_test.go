// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package yaee_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/maloquacious/yaee"
)

var update = flag.Bool("update", false, "rewrite testdata/example.yaee and the example in docs/datafile.md")

func encode(t testing.TB, w *yaee.World) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := yaee.Write(&buf, w); err != nil {
		t.Fatalf("Write: %v", err)
	}
	return buf.Bytes()
}

// section encodes one section as docs/datafile.md specifies it,
// independently of the writer.
func section(kind string, payload []byte) []byte {
	b := []byte(kind)
	b = binary.LittleEndian.AppendUint64(b, uint64(len(payload)))
	b = append(b, payload...)
	return binary.LittleEndian.AppendUint32(b, crc32.ChecksumIEEE(b))
}

func replaceSection(data []byte, kind string, payload []byte) []byte {
	out := bytes.Clone(data[:12])
	for at := 12; at < len(data); {
		length := binary.LittleEndian.Uint64(data[at+4:])
		end := at + 16 + int(length)
		current := string(data[at : at+4])
		if current == kind {
			out = append(out, section(kind, payload)...)
		} else {
			out = append(out, data[at:end]...)
		}
		at = end
	}
	return out
}

func removeSection(data []byte, kind string) []byte {
	out := bytes.Clone(data[:12])
	for at := 12; at < len(data); {
		length := binary.LittleEndian.Uint64(data[at+4:])
		end := at + 16 + int(length)
		if string(data[at:at+4]) != kind {
			out = append(out, data[at:end]...)
		}
		at = end
	}
	return out
}

func sectionPayload(data []byte, kind string) []byte {
	for at := 12; at < len(data); {
		length := int(binary.LittleEndian.Uint64(data[at+4:]))
		if string(data[at:at+4]) == kind {
			return bytes.Clone(data[at+12 : at+12+length])
		}
		at += 16 + length
	}
	return nil
}

// attrPayload encodes the payload of an ATTR section.
func attrPayload(name, unit string, typ, components byte, data []byte) []byte {
	b := append([]byte{byte(len(name))}, name...)
	b = append(append(b, byte(len(unit))), unit...)
	return append(append(b, typ, components), data...)
}

// handWorld is a world with every element type, several components, and
// values that are easy to corrupt in a round trip.
func handWorld() *yaee.World {
	return &yaee.World{
		Config:    yaee.Config{Seed: math.MaxUint64, Radius: 1, SampleSpacing: 0.1 + 0.2, Duration: 0, TimeStep: math.Pi},
		Version:   "9.8.7-test",
		Positions: [][3]float64{{0, 0, 1}, {1, 0, 0}, {0, 1, 0}, {math.Copysign(0, -1), 0, -1}},
		Triangles: [][3]int32{{0, 1, 2}, {3, 2, 1}},
		Attributes: []yaee.Attribute{
			{Name: "kind", Unit: "", Type: yaee.Uint8, Components: 1, Uint8s: []uint8{0, 1, 254, 255}},
			{Name: "plate", Unit: "", Type: yaee.Int32, Components: 1, Int32s: []int32{math.MinInt32, -1, 0, math.MaxInt32}},
			{Name: "température", Unit: "°C", Type: yaee.Float32, Components: 2,
				Float32s: []float32{0, float32(math.Copysign(0, -1)), math.SmallestNonzeroFloat32, math.MaxFloat32, float32(math.Inf(-1)), 1.5, -2.5, 3}},
			{Name: "fold", Unit: "km", Type: yaee.Float64, Components: 3,
				Float64s: []float64{0, math.Copysign(0, -1), math.SmallestNonzeroFloat64, math.MaxFloat64, math.Inf(1), math.Inf(-1), 0.1, 0.2, 0.3, -1, -2, -3}},
		},
	}
}

func cloneCrustDomainHistory(history *yaee.CrustDomainHistory) *yaee.CrustDomainHistory {
	if history == nil {
		return nil
	}
	cloned := *history
	cloned.FinalSampleIDs = slices.Clone(history.FinalSampleIDs)
	cloned.Domains = slices.Clone(history.Domains)
	cloned.Events = slices.Clone(history.Events)
	return &cloned
}

func TestRoundTripGenerated(t *testing.T) {
	w := mustGenerate(t, smallConfig(2000))
	if w.Paths == nil || w.Junctions == nil {
		t.Fatal("Generate did not provide path data")
	}
	if w.BoundaryKinematics == nil {
		t.Fatal("Generate did not provide boundary kinematics")
	}
	if w.PlateLineage == nil {
		t.Fatal("Generate did not provide plate lineage")
	}
	if w.PlateMotionHistory == nil {
		t.Fatal("Generate did not provide plate motion history")
	}
	if w.SubductionFrontHistory == nil {
		t.Fatal("Generate did not provide subduction-front snapshots")
	}
	if w.TectonicEventHistory == nil {
		t.Fatal("Generate did not provide tectonic-event snapshots")
	}
	if w.DeformationHistory == nil {
		t.Fatal("Generate did not provide deformation budgets")
	}
	if w.CrustDomainHistory == nil {
		t.Fatal("Generate did not provide crust-domain history")
	}
	if len(w.CrustDomainHistory.FinalSampleIDs) != len(w.Positions) ||
		len(w.CrustDomainHistory.Domains) == 0 {
		t.Fatalf("generated domain history has %d IDs and %d domain records for %d samples",
			len(w.CrustDomainHistory.FinalSampleIDs), len(w.CrustDomainHistory.Domains), len(w.Positions))
	}
	plate := w.Attribute(yaee.AttrPlate)
	if len(w.PlateLineage.FinalPlates) != len(w.PlateMotions) {
		t.Fatalf("final identity map has %d entries for %d motions", len(w.PlateLineage.FinalPlates), len(w.PlateMotions))
	}
	for i, label := range plate.Int32s {
		if label < 0 || int(label) >= len(w.PlateLineage.FinalPlates) {
			t.Fatalf("sample %d has unmapped plate label %d", i, label)
		}
	}
	data := encode(t, w)
	got, err := yaee.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !reflect.DeepEqual(got, w) {
		if !reflect.DeepEqual(got.TectonicEventHistory, w.TectonicEventHistory) {
			t.Fatalf("the TEVT section read back differs:\n got %+v\nwant %+v", got.TectonicEventHistory, w.TectonicEventHistory)
		}
		t.Fatal("the world read back differs from the world written")
	}
	// DeepEqual treats 0 and -0 as equal; the bytes do not.
	if !bytes.Equal(encode(t, got), data) {
		t.Fatal("writing the world read back gives different bytes")
	}
	badDomains := *w
	badDomains.CrustDomainHistory = cloneCrustDomainHistory(w.CrustDomainHistory)
	badDomains.CrustDomainHistory.FinalSampleIDs[0] = uint64(len(badDomains.CrustDomainHistory.Domains))
	if err := yaee.Write(io.Discard, &badDomains); !errors.Is(err, yaee.ErrInvalidWorld) {
		t.Fatalf("Write with an unknown domain ID: got %v, want ErrInvalidWorld", err)
	}
	badDomainBytes := sectionPayload(data, "CRDM")
	binary.LittleEndian.PutUint64(badDomainBytes[16:], uint64(len(w.CrustDomainHistory.Domains)))
	if _, err := yaee.Read(bytes.NewReader(replaceSection(data, "CRDM", badDomainBytes))); !errors.Is(err, yaee.ErrCorrupt) {
		t.Fatalf("Read with an unknown domain ID: got %v, want ErrCorrupt", err)
	}
	bad := *w
	bad.Attributes = slices.Clone(w.Attributes)
	availability := bad.Attribute(yaee.AttrSubductionProxyAvailability)
	availability.Uint8s = slices.Clone(availability.Uint8s)
	availability.Uint8s[0] |= 0x80
	if err := yaee.Write(io.Discard, &bad); !errors.Is(err, yaee.ErrInvalidWorld) {
		t.Fatalf("Write with reserved Y4 availability bits: got %v, want ErrInvalidWorld", err)
	}
	foundAccretion := false
	for i, event := range w.TectonicEventHistory {
		if event.Type != yaee.TectonicEventAccretionSnapshot {
			continue
		}
		foundAccretion = true
		bad := *w
		bad.TectonicEventHistory = cloneTectonicEvents(w.TectonicEventHistory)
		bad.TectonicEventHistory[i].Components = nil
		if err := yaee.Write(io.Discard, &bad); !errors.Is(err, yaee.ErrInvalidWorld) {
			t.Fatalf("Write with empty collision point set: got %v, want ErrInvalidWorld", err)
		}
		bad = *w
		bad.TectonicEventHistory = cloneTectonicEvents(w.TectonicEventHistory)
		bad.TectonicEventHistory[i].Anchors = []yaee.TectonicEventAnchor{{
			ChildIdentity: event.DonorIdentity,
			Position:      [3]float64{0, 0, 1},
		}}
		if err := yaee.Write(io.Discard, &bad); !errors.Is(err, yaee.ErrInvalidWorld) {
			t.Fatalf("Write with collision anchor: got %v, want ErrInvalidWorld", err)
		}
		break
	}
	if !foundAccretion {
		t.Fatal("round-trip setup has no collision point set to validate")
	}
	// The size the specification gives, with J the length of the META
	// JSON.
	want := 12 + (16 + 4 + 24*2000) + (16 + 4 + 12*3996) + (16 + 4 + 32*len(w.PlateMotions)) + 16
	if len(w.CollisionHistory) > 0 {
		collisionSamples := 0
		for _, event := range w.CollisionHistory {
			collisionSamples += len(event.Samples)
		}
		want += 16 + 4 + 92*len(w.CollisionHistory) + 36*collisionSamples
	}
	if w.Paths != nil {
		pathPayload := 8 + 24*len(w.Junctions)
		for _, path := range w.Paths {
			pathPayload += 24 + 48*len(path.Controls)
		}
		want += 16 + pathPayload
	}
	if w.BoundaryKinematics != nil {
		payload := 4
		for _, record := range w.BoundaryKinematics {
			payload += 8 + 89*len(record.Samples)
		}
		want += 16 + payload
	}
	lineagePayload := 8 + 8*len(w.PlateLineage.FinalPlates)
	for _, event := range w.PlateLineage.Events {
		lineagePayload += 12
		switch event.Type {
		case yaee.PlateLineageCreated, yaee.PlateLineageDisappeared:
			lineagePayload += 8
		case yaee.PlateLineageSplit:
			lineagePayload += 12 + 8*len(event.Children)
		case yaee.PlateLineageAccreted:
			lineagePayload += 20
		}
	}
	want += 16 + lineagePayload
	want += 16 + 4 + 60*len(w.PlateMotionHistory)
	if w.SubductionFrontHistory != nil {
		payload := 4
		for _, record := range w.SubductionFrontHistory {
			payload += 44 + 89*len(record.Vertices)
		}
		want += 16 + payload
	}
	if w.TectonicEventHistory != nil {
		payload := 4
		for _, event := range w.TectonicEventHistory {
			payload += 56 + 8*len(event.Children) + 32*len(event.Anchors)
			for _, component := range event.Components {
				payload += 24 + 89*len(component.Vertices)
			}
		}
		want += 16 + payload
	}
	if w.DeformationHistory != nil {
		payload := 4
		for _, proxy := range w.DeformationHistory.CollisionShortening {
			payload += 96 + 4*(len(proxy.CollisionEvents)+len(proxy.LineageEvents))
		}
		payload += 4
		for _, proxy := range w.DeformationHistory.RiftOpening {
			payload += 24 + 20*len(proxy.Vertices)
		}
		want += 16 + payload
	}
	if w.CrustDomainHistory != nil {
		payload := 16 + 8*len(w.CrustDomainHistory.FinalSampleIDs) +
			36*len(w.CrustDomainHistory.Domains) + 32*len(w.CrustDomainHistory.Events)
		want += 16 + payload
	}
	for _, a := range w.Attributes {
		want += 16 + 4 + len(a.Name) + len(a.Unit) + a.Type.Size()*a.Components*2000
	}
	if j := len(data) - want - 16; j < 100 || j > 1000 {
		t.Fatalf("file is %d bytes; want %d plus a META section, which leaves %d bytes of JSON", len(data), want, j)
	}
}

func withTestSubductionFront(t *testing.T, w *yaee.World) *yaee.World {
	t.Helper()
	copy := *w
	var first yaee.PlateMotionInterval
	var second *yaee.PlateMotionInterval
	haveFirst := false
	for i := range w.PlateMotionHistory {
		interval := &w.PlateMotionHistory[i]
		if interval.StartTime != 0 {
			continue
		}
		if !haveFirst {
			first = *interval
			haveFirst = true
			continue
		}
		if interval.EndTime == first.EndTime && interval.PlateIdentity != first.PlateIdentity {
			second = interval
			break
		}
	}
	if second == nil {
		t.Fatal("generated test world has fewer than two identities in its first PMOT interval")
	}
	p := math.Sin(0.1)
	c := math.Cos(0.1)
	copy.SubductionFrontHistory = []yaee.SubductionFrontSnapshot{{
		ID:                 0,
		Type:               yaee.SubductionFrontTypeSubductionFront,
		StartTime:          first.StartTime,
		EndTime:            first.EndTime,
		OverridingIdentity: first.PlateIdentity,
		DowngoingIdentity:  second.PlateIdentity,
		Vertices: []yaee.SubductionFrontVertex{
			{
				Position:        [3]float64{0, 0, 1},
				Normal:          [3]float64{0, 1, 0},
				Tangent:         [3]float64{1, 0, 0},
				NormalSpeed:     1,
				TangentialSpeed: -0.5,
				Flags:           yaee.SubductionFrontNormalAvailable | yaee.SubductionFrontTangentAvailable,
			},
			{
				Position:        [3]float64{p, 0, c},
				Normal:          [3]float64{0, 1, 0},
				Tangent:         [3]float64{c, 0, -p},
				NormalSpeed:     0,
				TangentialSpeed: 0,
				Flags:           yaee.SubductionFrontNormalAvailable | yaee.SubductionFrontTangentAvailable,
			},
		},
	}}
	return &copy
}

func TestRoundTripSubductionFrontHistory(t *testing.T) {
	w := withTestSubductionFront(t, mustGenerate(t, smallConfig(24)))
	data := encode(t, w)
	got, err := yaee.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !reflect.DeepEqual(got.SubductionFrontHistory, w.SubductionFrontHistory) {
		t.Fatalf("round trip changed SFRN:\n got %+v\nwant %+v", got.SubductionFrontHistory, w.SubductionFrontHistory)
	}
	if !bytes.Equal(encode(t, got), data) {
		t.Fatal("writing the world read back gives different bytes")
	}
}

func riftingEventConfig() yaee.Config {
	cfg := smallConfig(24)
	cfg.Plates = 1
	cfg.Duration = 2
	cfg.RiftingRate = 100
	return cfg
}

func TestRoundTripTectonicEventHistory(t *testing.T) {
	cfg := riftingEventConfig()
	w := mustGenerate(t, cfg)
	if len(w.TectonicEventHistory) != 1 {
		t.Fatalf("forced rifting produced %d event snapshots, want one", len(w.TectonicEventHistory))
	}
	event := w.TectonicEventHistory[0]
	if event.Type != yaee.TectonicEventRiftSplitSnapshot || event.Time != cfg.TimeStep ||
		event.ID >= uint32(len(w.PlateLineage.Events)) ||
		w.PlateLineage.Events[event.ID].Type != yaee.PlateLineageSplit ||
		len(event.Children) < 2 || len(event.Anchors) != len(event.Children) ||
		len(event.Components) == 0 {
		t.Fatalf("forced rift snapshot has invalid timing, linkage, or geometry: %+v", event)
	}
	if len(w.DeformationHistory.RiftOpening) != 1 {
		t.Fatalf("rift opening proxies = %d, want one", len(w.DeformationHistory.RiftOpening))
	}
	opening := w.DeformationHistory.RiftOpening[0]
	if opening.EventID != event.ID || opening.StartTime != cfg.Duration || opening.EndTime != cfg.Duration {
		t.Fatalf("split at run end has invalid zero-duration opening support: %+v", opening)
	}
	for _, vertex := range opening.Vertices {
		if vertex.Available || vertex.OpeningKm != 0 {
			t.Fatalf("run-end split has an available following-step proxy: %+v", vertex)
		}
	}
	for i, anchor := range event.Anchors {
		if anchor.ChildIdentity != event.Children[i] {
			t.Fatalf("anchor %d identifies child %d, want %d", i, anchor.ChildIdentity, event.Children[i])
		}
		length2 := anchor.Position[0]*anchor.Position[0] +
			anchor.Position[1]*anchor.Position[1] +
			anchor.Position[2]*anchor.Position[2]
		if math.Abs(length2-1) > 1e-12 {
			t.Fatalf("anchor %d position has squared length %g, want 1", i, length2)
		}
	}
	data := encode(t, w)
	got, err := yaee.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !reflect.DeepEqual(got.TectonicEventHistory, w.TectonicEventHistory) {
		t.Fatalf("round trip changed TEVT:\n got %+v\nwant %+v", got.TectonicEventHistory, w.TectonicEventHistory)
	}
	if !bytes.Equal(encode(t, got), data) ||
		!bytes.Equal(data, encode(t, mustGenerate(t, cfg))) {
		t.Fatal("same configuration did not produce identical TEVT datafile bytes")
	}
}

func TestY4ZeroDurationHasAvailableZeroBudgets(t *testing.T) {
	cfg := smallConfig(24)
	cfg.Duration = 0
	w := mustGenerate(t, cfg)
	if w.DeformationHistory == nil || len(w.DeformationHistory.CollisionShortening) != 0 ||
		len(w.DeformationHistory.RiftOpening) != 0 {
		t.Fatalf("zero-duration deformation history = %+v, want present and empty", w.DeformationHistory)
	}
	for _, name := range []string{
		yaee.AttrSubductionUpliftBudget,
		yaee.AttrCollisionUpliftBudget,
		yaee.AttrErosionBudget,
		yaee.AttrOceanDampeningBudget,
		yaee.AttrTrenchFormationBudget,
		yaee.AttrSedimentAccretionBudget,
		yaee.AttrSubductionShorteningProxy,
		yaee.AttrSubductionLateralProxy,
		yaee.AttrSubductionProxyAvailability,
	} {
		a := w.Attribute(name)
		if a == nil {
			t.Fatalf("missing zero-duration budget attribute %q", name)
		}
		if a.Type == yaee.Uint8 {
			for i, value := range a.Uint8s {
				if value != 0 {
					t.Fatalf("attribute %q element %d = %v, want unavailable", name, i, value)
				}
			}
			continue
		}
		for i, value := range a.Float64s {
			if value != 0 {
				t.Fatalf("attribute %q element %d = %v, want a valid zero", name, i, value)
			}
		}
	}
}

func TestRiftOpeningProxyUsesFollowingStepInterval(t *testing.T) {
	cfg := riftingEventConfig()
	cfg.Duration = 4
	w := mustGenerate(t, cfg)
	if len(w.TectonicEventHistory) == 0 || len(w.DeformationHistory.RiftOpening) == 0 {
		t.Fatal("forced rifting produced no event or opening proxy")
	}
	event := w.TectonicEventHistory[0]
	proxy := w.DeformationHistory.RiftOpening[0]
	if proxy.EventID != event.ID || proxy.StartTime != event.Time || proxy.EndTime != min(event.Time+cfg.TimeStep, cfg.Duration) ||
		proxy.EndTime <= proxy.StartTime {
		t.Fatalf("opening proxy interval/link = %+v for event %+v", proxy, event)
	}
	available := 0
	for _, vertex := range proxy.Vertices {
		source := event.Components[vertex.Component].Vertices[vertex.Vertex]
		if source.Flags&yaee.TectonicEventNormalAvailable == 0 {
			t.Fatalf("proxy includes a vertex without a TEVT normal: %+v", vertex)
		}
		want := math.Max(0, source.NormalSpeed) * (proxy.EndTime - proxy.StartTime)
		if !vertex.Available || math.Abs(vertex.OpeningKm-want) > 1e-12*math.Max(1, want) {
			t.Fatalf("opening proxy vertex %+v, want available %v km", vertex, want)
		}
		available++
	}
	if available == 0 {
		t.Fatal("rift event has no locally available opening proxy vertices")
	}
}

func TestTectonicEventHistoryZeroComponentRiftRoundTrip(t *testing.T) {
	w := mustGenerate(t, riftingEventConfig())
	if len(w.TectonicEventHistory) != 1 ||
		w.TectonicEventHistory[0].Type != yaee.TectonicEventRiftSplitSnapshot {
		t.Fatalf("forced rifting produced unexpected event history: %+v", w.TectonicEventHistory)
	}
	zero := *w
	zero.TectonicEventHistory = cloneTectonicEvents(w.TectonicEventHistory)
	deformation := *w.DeformationHistory
	deformation.RiftOpening = slices.Clone(w.DeformationHistory.RiftOpening)
	deformation.RiftOpening[0].Vertices = nil
	zero.DeformationHistory = &deformation
	event := &zero.TectonicEventHistory[0]
	event.Components = nil
	id, parent, children, anchors, time := event.ID, event.ParentIdentity,
		slices.Clone(event.Children), slices.Clone(event.Anchors), event.Time

	data := encode(t, &zero)
	got, err := yaee.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read split snapshot with no resolvable boundary: %v", err)
	}
	if len(got.TectonicEventHistory) != 1 {
		t.Fatalf("Read returned %d event snapshots, want one", len(got.TectonicEventHistory))
	}
	gotEvent := got.TectonicEventHistory[0]
	if gotEvent.ID != id || gotEvent.Time != time || gotEvent.ParentIdentity != parent ||
		!slices.Equal(gotEvent.Children, children) || !reflect.DeepEqual(gotEvent.Anchors, anchors) ||
		len(gotEvent.Components) != 0 {
		t.Fatalf("zero-component round trip lost split identity or metadata: %+v", gotEvent)
	}
	if !bytes.Equal(encode(t, got), data) {
		t.Fatal("re-encoding zero-component split changed the datafile")
	}
}

func TestTectonicEventHistoryMalformedPayloads(t *testing.T) {
	w := mustGenerate(t, riftingEventConfig())
	data := encode(t, w)
	payload := sectionPayload(data, "TEVT")
	if len(payload) < 4+52+16 {
		t.Fatalf("TEVT payload has %d bytes, want a split record", len(payload))
	}
	childCount := int(binary.LittleEndian.Uint32(payload[4+44:]))
	anchorCountOffset := 4 + 48 + 8*childCount
	anchorCount := int(binary.LittleEndian.Uint32(payload[anchorCountOffset:]))
	anchorOffset := anchorCountOffset + 4
	componentOffset := anchorCountOffset + 4 + 32*anchorCount + 4
	if len(payload) < componentOffset+24+89 {
		t.Fatalf("TEVT payload has %d bytes, want a component vertex", len(payload))
	}
	tests := []struct {
		name string
		data []byte
	}{
		{
			name: "truncated vertex",
			data: replaceSection(data, "TEVT", payload[:len(payload)-1]),
		},
		{
			name: "unknown event type",
			data: func() []byte {
				bad := bytes.Clone(payload)
				bad[8] = 255
				return replaceSection(data, "TEVT", bad)
			}(),
		},
		{
			name: "reserved event byte",
			data: func() []byte {
				bad := bytes.Clone(payload)
				bad[9] = 1
				return replaceSection(data, "TEVT", bad)
			}(),
		},
		{
			name: "non-unit position",
			data: func() []byte {
				bad := bytes.Clone(payload)
				binary.LittleEndian.PutUint64(bad[componentOffset+24:], math.Float64bits(2))
				return replaceSection(data, "TEVT", bad)
			}(),
		},
		{
			name: "anchor child identity mismatch",
			data: func() []byte {
				bad := bytes.Clone(payload)
				binary.LittleEndian.PutUint64(bad[anchorOffset:], math.MaxUint64)
				return replaceSection(data, "TEVT", bad)
			}(),
		},
		{
			name: "non-unit anchor position",
			data: func() []byte {
				bad := bytes.Clone(payload)
				binary.LittleEndian.PutUint64(bad[anchorOffset+8:], math.Float64bits(2))
				return replaceSection(data, "TEVT", bad)
			}(),
		},
		{
			name: "missing PLIN",
			data: removeSection(data, "PLIN"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := yaee.Read(bytes.NewReader(tt.data)); !errors.Is(err, yaee.ErrCorrupt) {
				t.Fatalf("Read: got %v, want ErrCorrupt", err)
			}
		})
	}
}

func TestDeformationHistoryMalformedPayload(t *testing.T) {
	w := mustGenerate(t, smallConfig(2000))
	data := encode(t, w)
	payload := sectionPayload(data, "DPRX")
	if len(payload) < 8 {
		t.Fatalf("DPRX payload has %d bytes, want two counts", len(payload))
	}
	corrupt := replaceSection(data, "DPRX", payload[:len(payload)-1])
	if _, err := yaee.Read(bytes.NewReader(corrupt)); !errors.Is(err, yaee.ErrCorrupt) {
		t.Fatalf("Read truncated DPRX payload: got %v, want ErrCorrupt", err)
	}
}

func TestTectonicEventHistoryWriterValidation(t *testing.T) {
	w := mustGenerate(t, riftingEventConfig())
	tests := []struct {
		name   string
		change func(*yaee.World)
	}{
		{
			name: "missing lineage",
			change: func(w *yaee.World) {
				w.PlateLineage = nil
			},
		},
		{
			name: "missing split snapshot",
			change: func(w *yaee.World) {
				w.TectonicEventHistory = []yaee.TectonicEventSnapshot{}
			},
		},
		{
			name: "missing child anchor",
			change: func(w *yaee.World) {
				w.TectonicEventHistory = cloneTectonicEvents(w.TectonicEventHistory)
				w.TectonicEventHistory[0].Anchors = nil
			},
		},
		{
			name: "anchor child identity mismatch",
			change: func(w *yaee.World) {
				w.TectonicEventHistory = cloneTectonicEvents(w.TectonicEventHistory)
				w.TectonicEventHistory[0].Anchors[0].ChildIdentity++
			},
		},
		{
			name: "non-unit anchor position",
			change: func(w *yaee.World) {
				w.TectonicEventHistory = cloneTectonicEvents(w.TectonicEventHistory)
				w.TectonicEventHistory[0].Anchors[0].Position = [3]float64{2, 0, 0}
			},
		},
		{
			name: "unknown vertex flags",
			change: func(w *yaee.World) {
				w.TectonicEventHistory = cloneTectonicEvents(w.TectonicEventHistory)
				w.TectonicEventHistory[0].Components[0].Vertices[0].Flags = 0x80
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bad := *w
			tt.change(&bad)
			if err := yaee.Write(io.Discard, &bad); !errors.Is(err, yaee.ErrInvalidWorld) {
				t.Fatalf("Write: got %v, want ErrInvalidWorld", err)
			}
		})
	}
}

func cloneTectonicEvents(events []yaee.TectonicEventSnapshot) []yaee.TectonicEventSnapshot {
	cloned := slices.Clone(events)
	for i := range cloned {
		cloned[i].Children = slices.Clone(events[i].Children)
		cloned[i].Anchors = slices.Clone(events[i].Anchors)
		cloned[i].Components = slices.Clone(events[i].Components)
		for j := range cloned[i].Components {
			cloned[i].Components[j].Vertices = slices.Clone(events[i].Components[j].Vertices)
		}
	}
	return cloned
}

func TestSubductionFrontHistoryMalformedPayloads(t *testing.T) {
	w := withTestSubductionFront(t, mustGenerate(t, smallConfig(24)))
	data := encode(t, w)
	payload := sectionPayload(data, "SFRN")
	if len(payload) < 4+44+2*89 {
		t.Fatalf("SFRN payload has %d bytes, want a complete record", len(payload))
	}
	tests := []struct {
		name string
		data []byte
	}{
		{
			name: "truncated vertex",
			data: replaceSection(data, "SFRN", payload[:len(payload)-1]),
		},
		{
			name: "unknown type",
			data: func() []byte {
				bad := bytes.Clone(payload)
				bad[4] = 255
				return replaceSection(data, "SFRN", bad)
			}(),
		},
		{
			name: "unknown record flags",
			data: func() []byte {
				bad := bytes.Clone(payload)
				bad[5] = 2
				return replaceSection(data, "SFRN", bad)
			}(),
		},
		{
			name: "non-unit position",
			data: func() []byte {
				bad := bytes.Clone(payload)
				binary.LittleEndian.PutUint64(bad[4+44:], math.Float64bits(2))
				return replaceSection(data, "SFRN", bad)
			}(),
		},
		{
			name: "missing PMOT",
			data: removeSection(data, "PMOT"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := yaee.Read(bytes.NewReader(tt.data)); !errors.Is(err, yaee.ErrCorrupt) {
				t.Fatalf("Read: got %v, want ErrCorrupt", err)
			}
		})
	}
}

func TestSubductionFrontHistoryWriterValidation(t *testing.T) {
	original := withTestSubductionFront(t, mustGenerate(t, smallConfig(24)))
	tests := []struct {
		name   string
		change func(*yaee.World)
	}{
		{
			name: "missing lineage",
			change: func(w *yaee.World) {
				w.PlateLineage = nil
			},
		},
		{
			name: "missing motion intervals",
			change: func(w *yaee.World) {
				w.PlateMotionHistory = nil
			},
		},
		{
			name: "unknown flags",
			change: func(w *yaee.World) {
				w.SubductionFrontHistory[0].Vertices[0].Flags = 0x80
			},
		},
		{
			name: "invalid record ID",
			change: func(w *yaee.World) {
				w.SubductionFrontHistory[0].ID = 1
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bad := *original
			bad.PlateMotionHistory = slices.Clone(original.PlateMotionHistory)
			bad.SubductionFrontHistory = slices.Clone(original.SubductionFrontHistory)
			bad.SubductionFrontHistory[0].Vertices = slices.Clone(original.SubductionFrontHistory[0].Vertices)
			tt.change(&bad)
			if err := yaee.Write(io.Discard, &bad); !errors.Is(err, yaee.ErrInvalidWorld) {
				t.Fatalf("Write: got %v, want ErrInvalidWorld", err)
			}
		})
	}
}

func TestMotionHistoryShortFinalStep(t *testing.T) {
	cfg := smallConfig(24)
	cfg.Duration, cfg.TimeStep = 1, 0.3
	w := mustGenerate(t, cfg)
	data := encode(t, w)
	got, err := yaee.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !reflect.DeepEqual(got.PlateMotionHistory, w.PlateMotionHistory) {
		t.Fatal("reading the short-final-step history changed its intervals")
	}
	if len(w.PlateMotionHistory) == 0 || w.PlateMotionHistory[len(w.PlateMotionHistory)-1].EndTime > cfg.Duration {
		t.Fatalf("final motion interval does not end within Duration: %+v", w.PlateMotionHistory)
	}
}

func TestMotionHistoryMalformedPayloads(t *testing.T) {
	w := mustGenerate(t, smallConfig(24))
	data := encode(t, w)
	payload := sectionPayload(data, "PMOT")
	if len(payload) < 4+60 {
		t.Fatalf("PMOT payload has %d bytes, want at least one interval", len(payload))
	}
	tests := []struct {
		name string
		data []byte
	}{
		{
			name: "truncated record",
			data: replaceSection(data, "PMOT", payload[:len(payload)-1]),
		},
		{
			name: "non-unit quaternion",
			data: func() []byte {
				bad := bytes.Clone(payload)
				binary.LittleEndian.PutUint64(bad[4+28:], math.Float64bits(2))
				return replaceSection(data, "PMOT", bad)
			}(),
		},
		{
			name: "missing lineage",
			data: removeSection(data, "PLIN"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := yaee.Read(bytes.NewReader(tt.data)); !errors.Is(err, yaee.ErrCorrupt) {
				t.Fatalf("Read: got %v, want ErrCorrupt", err)
			}
		})
	}
}

func TestMotionHistoryWriterValidation(t *testing.T) {
	w := mustGenerate(t, smallConfig(24))
	tests := []struct {
		name   string
		change func(*yaee.World)
	}{
		{
			name: "missing lineage",
			change: func(w *yaee.World) {
				w.PlateLineage = nil
			},
		},
		{
			name: "invalid quaternion",
			change: func(w *yaee.World) {
				w.PlateMotionHistory[0].Rotation = [4]float64{2, 0, 0, 0}
			},
		},
		{
			name: "time gap",
			change: func(w *yaee.World) {
				for i := 1; i < len(w.PlateMotionHistory); i++ {
					if w.PlateMotionHistory[i].PlateIdentity == w.PlateMotionHistory[0].PlateIdentity {
						w.PlateMotionHistory[i].StartTime++
						return
					}
				}
				t.Fatal("generated history has no second interval for its first identity")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bad := *w
			bad.PlateMotionHistory = append([]yaee.PlateMotionInterval(nil), w.PlateMotionHistory...)
			tt.change(&bad)
			if err := yaee.Write(io.Discard, &bad); !errors.Is(err, yaee.ErrInvalidWorld) {
				t.Fatalf("Write: got %v, want ErrInvalidWorld", err)
			}
		})
	}
}

func TestSubductionFrontRejectsNearlyRadialFrameResidual(t *testing.T) {
	w := withTestSubductionFront(t, mustGenerate(t, smallConfig(24)))
	vertex := &w.SubductionFrontHistory[0].Vertices[0]
	const radialResidual = 5e-11
	tangentX := math.Sqrt(1 - radialResidual*radialResidual)
	vertex.Tangent = [3]float64{tangentX, 0, radialResidual}

	// This is the result of the former successive tangent-plane
	// projections for an inward direction with a radial component. The
	// tangent's position dot is within tolerance, but the normal/path dot
	// is just outside it.
	alpha := 3 * radialResidual
	normalX := -tangentX * alpha
	normalLength := math.Hypot(normalX, 1)
	vertex.Normal = [3]float64{normalX / normalLength, 1 / normalLength, 0}
	if math.Abs(vertex.Position[0]*vertex.Tangent[0]+vertex.Position[1]*vertex.Tangent[1]+vertex.Position[2]*vertex.Tangent[2]) > 1e-10 {
		t.Fatal("regression tangent is outside its position tolerance")
	}
	tangentDot := vertex.Normal[0]*vertex.Tangent[0] +
		vertex.Normal[1]*vertex.Tangent[1] +
		vertex.Normal[2]*vertex.Tangent[2]
	if math.Abs(tangentDot) <= 1e-10 {
		t.Fatal("regression normal/path dot does not exceed tolerance")
	}
	if err := yaee.Write(io.Discard, w); !errors.Is(err, yaee.ErrInvalidWorld) ||
		!strings.Contains(err.Error(), "normal-tangent dot") {
		t.Fatalf("Write: got %v, want invalid SFRN normal/tangent dot", err)
	}
}

func TestReadLegacyVersion110WithoutY4(t *testing.T) {
	w := mustGenerate(t, smallConfig(2000))
	legacy := *w
	legacy.Version = "1.10.0"
	legacy.Attributes = slices.Clone(w.Attributes[:11])
	legacy.DeformationHistory = nil
	legacy.CrustDomainHistory = nil
	data := encode(t, &legacy)
	got, err := yaee.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read v1.10.0-compatible file: %v", err)
	}
	if got.DeformationHistory != nil {
		t.Fatalf("legacy file has DPRX data %#v; want nil", got.DeformationHistory)
	}
	if got.CrustDomainHistory != nil {
		t.Fatalf("legacy file has CRDM data %#v; want nil", got.CrustDomainHistory)
	}
	for _, name := range []string{
		yaee.AttrSubductionUpliftBudget,
		yaee.AttrCollisionUpliftBudget,
		yaee.AttrErosionBudget,
		yaee.AttrOceanDampeningBudget,
		yaee.AttrTrenchFormationBudget,
		yaee.AttrSedimentAccretionBudget,
		yaee.AttrSubductionShorteningProxy,
		yaee.AttrSubductionLateralProxy,
		yaee.AttrSubductionProxyAvailability,
	} {
		if got.Attribute(name) != nil {
			t.Fatalf("legacy file unexpectedly has Y4 attribute %q", name)
		}
	}
}

func TestReadLegacyWithoutMotionHistory(t *testing.T) {
	w := mustGenerate(t, smallConfig(24))
	data := encode(t, w)
	legacy := removeSection(removeSection(removeSection(removeSection(removeSection(data, "PMOT"), "SFRN"), "TEVT"), "DPRX"), "CRDM")
	// Use the running library's version so the rewrite never goes stale.
	meta := bytes.Replace(sectionPayload(legacy, "META"),
		[]byte(`"library_version":"`+yaee.Version().String()+`"`),
		[]byte(`"library_version":"1.7.0"`), 1)
	legacy = replaceSection(legacy, "META", meta)
	got, err := yaee.Read(bytes.NewReader(legacy))
	if err != nil {
		t.Fatalf("Read v1.7-compatible file: %v", err)
	}
	if got.Version != "1.7.0" {
		t.Fatalf("legacy library version = %q, want 1.7.0", got.Version)
	}
	if got.PlateMotionHistory != nil {
		t.Fatalf("legacy file has motion history %#v; want nil", got.PlateMotionHistory)
	}
	if got.SubductionFrontHistory != nil {
		t.Fatalf("legacy file has subduction-front history %#v; want nil", got.SubductionFrontHistory)
	}
	if got.TectonicEventHistory != nil {
		t.Fatalf("legacy file has tectonic-event history %#v; want nil", got.TectonicEventHistory)
	}
	if got.CrustDomainHistory != nil {
		t.Fatalf("legacy file has crust-domain history %#v; want nil", got.CrustDomainHistory)
	}

	// A legacy lineage-less file remains valid too; stable IDs are never
	// inferred from its mutable plate labels.
	withoutLineage := handWorld()
	got, err = yaee.Read(bytes.NewReader(encode(t, withoutLineage)))
	if err != nil {
		t.Fatalf("Read file without PLIN or PMOT: %v", err)
	}
	if got.PlateLineage != nil || got.PlateMotionHistory != nil {
		t.Fatalf("legacy file inferred lineage/history: %+v", got)
	}
}

func TestRoundTripEveryType(t *testing.T) {
	w := handWorld()
	data := encode(t, w)
	got, err := yaee.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !reflect.DeepEqual(got, w) {
		t.Fatalf("round trip changed the world:\n got %+v\nwant %+v", got, w)
	}
	if !bytes.Equal(encode(t, got), data) {
		t.Fatal("writing the world read back gives different bytes")
	}
}

func TestRoundTripCollisionHistory(t *testing.T) {
	w := handWorld()
	w.CollisionHistory = []yaee.CollisionEvent{{
		Time:                 0,
		Area:                 12,
		PeakSurge:            0.5,
		Centroid:             [3]float64{0, 0, 0},
		ConvergenceDirection: [3]float64{0, 0, 0},
		ConvergenceSpeed:     0,
		Samples: []yaee.CollisionSample{{
			Sample:    2,
			Influence: 0.75,
			FoldDirection: [3]float64{
				1, 0, 0,
			},
		}},
	}}
	data := encode(t, w)
	got, err := yaee.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !reflect.DeepEqual(got, w) {
		t.Fatalf("round trip changed the collision history:\n got %+v\nwant %+v", got.CollisionHistory, w.CollisionHistory)
	}
	if !bytes.Equal(encode(t, got), data) {
		t.Fatal("writing the world read back gives different bytes")
	}
}

// NaN is not equal to itself, so compare its bits.
func TestRoundTripNaNBits(t *testing.T) {
	w := handWorld()
	nan64 := math.Float64frombits(0x7ff8_dead_beef_0001)
	nan32 := math.Float32frombits(0x7fc1_2345)
	w.Attributes[3].Float64s[0] = nan64
	w.Attributes[2].Float32s[0] = nan32
	got, err := yaee.Read(bytes.NewReader(encode(t, w)))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if b := math.Float64bits(got.Attributes[3].Float64s[0]); b != math.Float64bits(nan64) {
		t.Errorf("float64 NaN came back as %016x", b)
	}
	if b := math.Float32bits(got.Attributes[2].Float32s[0]); b != math.Float32bits(nan32) {
		t.Errorf("float32 NaN came back as %08x", b)
	}
}

func TestWriteTwiceIdentical(t *testing.T) {
	w := mustGenerate(t, smallConfig(1000))
	if !bytes.Equal(encode(t, w), encode(t, w)) {
		t.Fatal("writing the same world twice gave different bytes")
	}
	if !bytes.Equal(encode(t, w), encode(t, mustGenerate(t, smallConfig(1000)))) {
		t.Fatal("two worlds from equal Configs gave different bytes")
	}
}

func TestReadStopsAtEnd(t *testing.T) {
	data := encode(t, handWorld())
	r := bytes.NewReader(append(append([]byte{}, data...), "trailing"...))
	if _, err := yaee.Read(r); err != nil {
		t.Fatalf("Read: %v", err)
	}
	rest, _ := io.ReadAll(r)
	if string(rest) != "trailing" {
		t.Fatalf("Read left %q unread, want %q", rest, "trailing")
	}
}

func TestReadNotDatafile(t *testing.T) {
	for _, in := range []string{"\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR", "yaeedata\x01\x00\x00\x00", `{"seed":0}  `} {
		if _, err := yaee.Read(strings.NewReader(in)); !errors.Is(err, yaee.ErrNotDatafile) {
			t.Errorf("%q: got %v, want ErrNotDatafile", in, err)
		}
	}
}

func TestReadUnknownVersion(t *testing.T) {
	for _, v := range []uint32{0, 2, 7, 0x01000000} {
		data := encode(t, handWorld())
		binary.LittleEndian.PutUint32(data[8:], v)
		_, err := yaee.Read(bytes.NewReader(data))
		if !errors.Is(err, yaee.ErrUnsupportedVersion) {
			t.Errorf("version %d: got %v, want ErrUnsupportedVersion", v, err)
			continue
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("found version %d,", v)) {
			t.Errorf("version %d: the error does not state the version found: %v", v, err)
		}
	}
}

// Every proper prefix of a file is a truncated file. That covers every
// section boundary and the inside of every section.
func TestReadTruncated(t *testing.T) {
	for _, w := range []*yaee.World{handWorld(), mustGenerate(t, smallConfig(12))} {
		data := encode(t, w)
		for n := range len(data) {
			got, err := yaee.Read(bytes.NewReader(data[:n]))
			if !errors.Is(err, yaee.ErrTruncated) {
				t.Fatalf("first %d of %d bytes: got %v, want ErrTruncated", n, len(data), err)
			}
			if got != nil {
				t.Fatalf("first %d of %d bytes: Read returned a world with the error", n, len(data))
			}
		}
	}
}

// Changing any one byte must be detected, whatever it is changed to.
func TestReadOneByteChanged(t *testing.T) {
	data := encode(t, handWorld())
	for i := range data {
		for _, flip := range []byte{0x01, 0x80, 0xff} {
			bad := bytes.Clone(data)
			bad[i] ^= flip
			if _, err := yaee.Read(bytes.NewReader(bad)); err == nil {
				t.Fatalf("byte %d changed from %02x to %02x: Read returned no error", i, data[i], bad[i])
			}
		}
	}
}

// A file whose length field claims far more data than exists must be
// rejected without allocating what it claims.
func TestReadHugeLength(t *testing.T) {
	data := append([]byte("YAEEDATA\x01\x00\x00\x00META"), 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f)
	data = append(data, "{}"...)
	if _, err := yaee.Read(bytes.NewReader(data)); !errors.Is(err, yaee.ErrTruncated) {
		t.Fatalf("got %v, want ErrTruncated", err)
	}
}

// parts returns the header and the sections of a valid file for a world
// of 4 samples, built by hand from the specification.
func parts() (header, meta, samples, tris, attr, end []byte) {
	le := binary.LittleEndian
	header = []byte("YAEEDATA\x01\x00\x00\x00")
	meta = section("META", []byte(`{"library_version":"1.2.3","config":{"seed":5,"radius_km":1,"sample_spacing_km":2,"duration_my":3,"time_step_my":4},"added_later":[1,2]}`))
	p := le.AppendUint32(nil, 4)
	for _, v := range []float64{0, 0, 1, 1, 0, 0, 0, 1, 0, 0, 0, -1} {
		p = le.AppendUint64(p, math.Float64bits(v))
	}
	samples = section("SMPL", p)
	p = le.AppendUint32(nil, 2)
	for _, v := range []uint32{0, 1, 2, 3, 2, 1} {
		p = le.AppendUint32(p, v)
	}
	tris = section("TRIS", p)
	attr = section("ATTR", attrPayload("kind", "", 1, 1, []byte{9, 8, 7, 6}))
	end = section("END ", nil)
	return
}

func join(parts ...[]byte) []byte { return bytes.Join(parts, nil) }

func TestReadHandBuiltFile(t *testing.T) {
	header, meta, samples, tris, attr, end := parts()
	got, err := yaee.Read(bytes.NewReader(join(header, meta, samples, tris, attr, end)))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	want := &yaee.World{
		Config:     yaee.Config{Seed: 5, Radius: 1, SampleSpacing: 2, Duration: 3, TimeStep: 4},
		Version:    "1.2.3",
		Positions:  [][3]float64{{0, 0, 1}, {1, 0, 0}, {0, 1, 0}, {0, 0, -1}},
		Triangles:  [][3]int32{{0, 1, 2}, {3, 2, 1}},
		Attributes: []yaee.Attribute{{Name: "kind", Type: yaee.Uint8, Components: 1, Uint8s: []uint8{9, 8, 7, 6}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestReadPlateMotions(t *testing.T) {
	header, meta, samples, tris, attr, end := parts()
	motions := []yaee.PlateMotion{
		{Axis: [3]float64{1, 0, 0}, AngularSpeed: 0.125},
		{Axis: [3]float64{0, 0, -1}, AngularSpeed: 2},
	}
	p := binary.LittleEndian.AppendUint32(nil, uint32(len(motions)))
	for _, motion := range motions {
		for _, v := range motion.Axis {
			p = binary.LittleEndian.AppendUint64(p, math.Float64bits(v))
		}
		p = binary.LittleEndian.AppendUint64(p, math.Float64bits(motion.AngularSpeed))
	}
	plat := section("PLAT", p)
	got, err := yaee.Read(bytes.NewReader(join(header, meta, samples, tris, plat, attr, end)))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !reflect.DeepEqual(got.PlateMotions, motions) {
		t.Fatalf("plate motions = %+v, want %+v", got.PlateMotions, motions)
	}
}

// A reader skips what a later version of the library added: an attribute
// with an element type it does not know, and a section of a kind it does
// not know. It still reads everything else.
func TestReadSkipsUnknown(t *testing.T) {
	header, meta, samples, tris, attr, end := parts()
	future := section("ATTR", attrPayload("future", "furlong", 200, 3, []byte("any number of bytes, since the type is unknown")))
	other := section("FUTR", []byte("unknown section"))
	second := section("ATTR", attrPayload("age", "My", 4, 1, make([]byte, 32)))

	got, err := yaee.Read(bytes.NewReader(join(header, meta, other, samples, tris, future, attr, other, second, end)))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(got.Attributes) != 2 || got.Attributes[0].Name != "kind" || got.Attributes[1].Name != "age" {
		t.Fatalf("attributes read: %+v; want kind and age", got.Attributes)
	}
	if got.Attribute("future") != nil {
		t.Fatal("the attribute of unknown type was not skipped")
	}
	if got.NumSamples() != 4 || got.NumTriangles() != 2 || got.Version != "1.2.3" {
		t.Fatalf("the rest of the file was not read: %+v", got)
	}

	// The checksum of a skipped section is still verified.
	bad := bytes.Clone(other)
	bad[14] ^= 1
	if _, err := yaee.Read(bytes.NewReader(join(header, meta, bad, samples, tris, attr, end))); !errors.Is(err, yaee.ErrCorrupt) {
		t.Fatalf("corrupt unknown section: got %v, want ErrCorrupt", err)
	}
}

// Files whose checksums are right but whose contents break the format.
func TestReadCorrupt(t *testing.T) {
	header, meta, samples, tris, attr, end := parts()
	le := binary.LittleEndian
	collisionPayload := le.AppendUint32(nil, 1)
	for range 11 {
		collisionPayload = le.AppendUint64(collisionPayload, math.Float64bits(0))
	}
	collisionPayload = le.AppendUint32(collisionPayload, 0)
	collision := section("COLL", collisionPayload)
	onePlate := le.AppendUint32(nil, 1)
	for _, v := range []float64{1, 0, 0, 0} {
		onePlate = le.AppendUint64(onePlate, math.Float64bits(v))
	}
	plat := section("PLAT", onePlate)
	lineagePayload := le.AppendUint32(nil, 1)
	lineagePayload = le.AppendUint64(lineagePayload, 0)
	lineagePayload = le.AppendUint32(lineagePayload, 1)
	lineagePayload = append(lineagePayload, byte(yaee.PlateLineageCreated), 0, 0, 0)
	lineagePayload = le.AppendUint64(lineagePayload, math.Float64bits(0))
	lineagePayload = le.AppendUint64(lineagePayload, 0)
	lineage := section("PLIN", lineagePayload)
	tests := []struct {
		name string
		file []byte
	}{
		{"no META", join(header, samples, tris, attr, end)},
		{"no SMPL", join(header, meta, end)},
		{"no TRIS", join(header, meta, samples, attr, end)},
		{"two META", join(header, meta, meta, samples, tris, end)},
		{"two SMPL", join(header, meta, samples, samples, tris, end)},
		{"two TRIS", join(header, meta, samples, tris, tris, end)},
		{"ATTR before SMPL", join(header, meta, attr, samples, tris, end)},
		{"TRIS before SMPL", join(header, meta, tris, samples, end)},
		{"duplicate attribute", join(header, meta, samples, tris, attr, attr, end)},
		{"END with payload", join(header, meta, samples, tris, section("END ", []byte{0}))},
		{"META not JSON", join(header, section("META", []byte("not json")), samples, tris, end)},
		{"META without config", join(header, section("META", []byte(`{"library_version":"1"}`)), samples, tris, end)},
		{"META without version", join(header, section("META", []byte(`{"config":{}}`)), samples, tris, end)},
		{"SMPL too short", join(header, meta, section("SMPL", []byte{1, 0}), tris, end)},
		{"SMPL wrong length", join(header, meta, section("SMPL", le.AppendUint32(nil, 4)), tris, end)},
		{"TRIS wrong length", join(header, meta, samples, section("TRIS", le.AppendUint32(nil, 2)), end)},
		{"TRIS corner out of range", join(header, meta, samples, section("TRIS", []byte{1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 4, 0, 0, 0}), end)},
		{"PLAT before SMPL", join(header, meta, section("PLAT", nil), samples, tris, end)},
		{"PLAT too short", join(header, meta, samples, tris, section("PLAT", []byte{1, 0}), end)},
		{"PLAT zero count", join(header, meta, samples, tris, section("PLAT", le.AppendUint32(nil, 0)), end)},
		{"PLAT wrong length", join(header, meta, samples, tris, section("PLAT", le.AppendUint32(nil, 1)), end)},
		{"duplicate PLAT", join(header, meta, samples, tris, plat, plat, end)},
		{"COLL before SMPL", join(header, meta, collision, samples, tris, end)},
		{"duplicate COLL", join(header, meta, samples, tris, collision, collision, end)},
		{"PLIN before SMPL", join(header, meta, lineage, samples, tris, end)},
		{"PLIN truncated", join(header, meta, samples, tris, section("PLIN", le.AppendUint32(nil, 1)), end)},
		{"duplicate PLIN", join(header, meta, samples, tris, lineage, lineage, end)},
		{"BKIN before SMPL", join(header, meta, section("BKIN", le.AppendUint32(nil, 0)), samples, tris, end)},
		{"duplicate BKIN", join(header, meta, samples, tris, section("BKIN", le.AppendUint32(nil, 0)), section("BKIN", le.AppendUint32(nil, 0)), end)},
		{"BKIN truncated count", join(header, meta, samples, tris, section("BKIN", []byte{1, 0}), end)},
		{"COLL zero events", join(header, meta, samples, tris, section("COLL", le.AppendUint32(nil, 0)), end)},
		{"COLL truncated event", join(header, meta, samples, tris, section("COLL", le.AppendUint32(nil, 1)), end)},
		{"ATTR empty", join(header, meta, samples, tris, section("ATTR", nil), end)},
		{"ATTR empty name", join(header, meta, samples, tris, section("ATTR", attrPayload("", "", 1, 1, make([]byte, 4))), end)},
		{"ATTR name runs past the end", join(header, meta, samples, tris, section("ATTR", []byte{200, 'a'}), end)},
		{"ATTR without type", join(header, meta, samples, tris, section("ATTR", []byte{1, 'a', 0}), end)},
		{"ATTR name not UTF-8", join(header, meta, samples, tris, section("ATTR", attrPayload("\xff", "", 1, 1, make([]byte, 4))), end)},
		{"ATTR unit not UTF-8", join(header, meta, samples, tris, section("ATTR", attrPayload("a", "\xff", 1, 1, make([]byte, 4))), end)},
		{"ATTR zero components", join(header, meta, samples, tris, section("ATTR", attrPayload("a", "", 1, 0, nil)), end)},
		{"ATTR wrong data length", join(header, meta, samples, tris, section("ATTR", attrPayload("a", "", 4, 1, make([]byte, 31))), end)},
	}
	for _, tt := range tests {
		if _, err := yaee.Read(bytes.NewReader(tt.file)); !errors.Is(err, yaee.ErrCorrupt) {
			t.Errorf("%s: got %v, want ErrCorrupt", tt.name, err)
		}
	}
}

func TestWriteInvalidWorld(t *testing.T) {
	tests := []struct {
		name   string
		change func(*yaee.World)
	}{
		{"corner out of range", func(w *yaee.World) { w.Triangles[0][1] = 4 }},
		{"negative corner", func(w *yaee.World) { w.Triangles[1][2] = -1 }},
		{"empty name", func(w *yaee.World) { w.Attributes[0].Name = "" }},
		{"long name", func(w *yaee.World) { w.Attributes[0].Name = strings.Repeat("n", 256) }},
		{"name not UTF-8", func(w *yaee.World) { w.Attributes[0].Name = "\xff" }},
		{"duplicate name", func(w *yaee.World) { w.Attributes[1].Name = w.Attributes[0].Name }},
		{"long unit", func(w *yaee.World) { w.Attributes[0].Unit = strings.Repeat("u", 256) }},
		{"unknown type", func(w *yaee.World) { w.Attributes[0].Type = 0 }},
		{"zero components", func(w *yaee.World) { w.Attributes[0].Components = 0 }},
		{"too many components", func(w *yaee.World) { w.Attributes[0].Components = 256 }},
		{"short data", func(w *yaee.World) { w.Attributes[3].Float64s = w.Attributes[3].Float64s[:11] }},
		{"data of another type", func(w *yaee.World) { w.Attributes[0].Int32s = []int32{1} }},
		{"wrong type for data", func(w *yaee.World) { w.Attributes[1].Type = yaee.Float32 }},
		{"Config not encodable", func(w *yaee.World) { w.Config.Radius = math.NaN() }},
	}
	for _, tt := range tests {
		w := handWorld()
		tt.change(w)
		var buf bytes.Buffer
		if err := yaee.Write(&buf, w); !errors.Is(err, yaee.ErrInvalidWorld) {
			t.Errorf("%s: got %v, want ErrInvalidWorld", tt.name, err)
		}
		if buf.Len() != 0 {
			t.Errorf("%s: Write wrote %d bytes of an invalid world", tt.name, buf.Len())
		}
	}
	if err := yaee.Write(io.Discard, nil); !errors.Is(err, yaee.ErrInvalidWorld) {
		t.Errorf("nil world: got %v, want ErrInvalidWorld", err)
	}
}

func TestWriteInvalidPlateMotions(t *testing.T) {
	tests := []struct {
		name   string
		change func(*yaee.World)
	}{
		{"non-unit axis", func(w *yaee.World) { w.PlateMotions[0].Axis = [3]float64{2, 0, 0} }},
		{"negative speed", func(w *yaee.World) { w.PlateMotions[0].AngularSpeed = -1 }},
		{"non-finite speed", func(w *yaee.World) { w.PlateMotions[0].AngularSpeed = math.Inf(1) }},
		{"plate id out of range", func(w *yaee.World) { w.Attributes[1].Int32s[0] = 1 }},
		{"plate id gap", func(w *yaee.World) {
			w.PlateMotions = append(w.PlateMotions, yaee.PlateMotion{Axis: [3]float64{0, 1, 0}})
		}},
	}
	for _, tt := range tests {
		w := handWorld()
		w.Attributes[1].Int32s = []int32{0, 0, 0, 0}
		w.PlateMotions = []yaee.PlateMotion{{Axis: [3]float64{1, 0, 0}}}
		tt.change(w)
		var buf bytes.Buffer
		if err := yaee.Write(&buf, w); !errors.Is(err, yaee.ErrInvalidWorld) {
			t.Errorf("%s: got %v, want ErrInvalidWorld", tt.name, err)
		}
		if buf.Len() != 0 {
			t.Errorf("%s: Write wrote %d bytes of an invalid world", tt.name, buf.Len())
		}
	}
}

func TestWriteInvalidCollisionHistory(t *testing.T) {
	tests := []struct {
		name   string
		change func(*yaee.World)
	}{
		{"negative time", func(w *yaee.World) { w.CollisionHistory[0].Time = -1 }},
		{"zero area", func(w *yaee.World) { w.CollisionHistory[0].Area = 0 }},
		{"influence out of range", func(w *yaee.World) { w.CollisionHistory[0].Samples[0].Influence = 2 }},
		{"sample out of range", func(w *yaee.World) { w.CollisionHistory[0].Samples[0].Sample = 4 }},
	}
	for _, tt := range tests {
		w := handWorld()
		w.CollisionHistory = []yaee.CollisionEvent{{
			Area: 1,
			Samples: []yaee.CollisionSample{{
				Sample: 2, Influence: 1,
			}},
		}}
		tt.change(w)
		var buf bytes.Buffer
		if err := yaee.Write(&buf, w); !errors.Is(err, yaee.ErrInvalidWorld) {
			t.Errorf("%s: got %v, want ErrInvalidWorld", tt.name, err)
		}
		if buf.Len() != 0 {
			t.Errorf("%s: Write wrote %d bytes of an invalid world", tt.name, buf.Len())
		}
	}
}

type failAfter struct{ calls int }

func (f *failAfter) Write(p []byte) (int, error) {
	if f.calls == 0 {
		return 0, errDiskFull
	}
	f.calls--
	return len(p), nil
}

var errDiskFull = errors.New("disk full")

func TestWriteReturnsWriterError(t *testing.T) {
	// The header and each of the eight sections is one call.
	for calls := range 9 {
		if err := yaee.Write(&failAfter{calls: calls}, handWorld()); !errors.Is(err, errDiskFull) {
			t.Errorf("writer failing on call %d: got %v, want its error", calls+1, err)
		}
	}
	if err := yaee.Write(&failAfter{calls: 9}, handWorld()); err != nil {
		t.Errorf("writer that does not fail: %v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errDiskFull }

func TestReadReturnsReaderError(t *testing.T) {
	if _, err := yaee.Read(failingReader{}); !errors.Is(err, errDiskFull) {
		t.Fatalf("got %v, want the reader's error", err)
	}
}

// exampleWorld is the zero-duration world of the example in docs/datafile.md.
// Its recorded library version is fixed so the example only changes when
// the documented file contract changes.
func exampleWorld(t testing.TB) *yaee.World {
	cfg := yaee.DefaultConfig()
	cfg.Seed = 42
	cfg.SampleSpacing = 10000
	cfg.Plates = 2
	cfg.Duration = 0 // the initial world, which later versions change least
	w := mustGenerate(t, cfg)
	w.Version = "1.11.0"
	// Keep this compact example focused on the generated Y4 contract and
	// lifecycle/motion history; paths and boundary kinematics are optional.
	w.Junctions, w.Paths, w.BoundaryKinematics = nil, nil, nil
	return w
}

const (
	examplePath  = "testdata/example.yaee"
	specPath     = "docs/datafile.md"
	exampleBegin = "<!-- example:begin -->\n"
	exampleEnd   = "<!-- example:end -->\n"
)

// The committed example is a fixed version 1.11.0 world. Its annotated
// listing is exact; its plate motions may differ from a local Generate
// because floating-point math can vary by CPU architecture.
//
// After a deliberate change to the output, run
//
//	go test . -run TestExampleFile -update
//
// and state the change in the commit message.
func TestExampleFile(t *testing.T) {
	generated := encode(t, exampleWorld(t))
	spec, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatal(err)
	}
	i, j := bytes.Index(spec, []byte(exampleBegin)), bytes.Index(spec, []byte(exampleEnd))
	if i < 0 || j < i {
		t.Fatalf("%s has no example markers", specPath)
	}
	j += len(exampleEnd)

	if *update {
		listing := exampleBegin + "```text\n" + annotate(t, generated) + "```\n" + exampleEnd
		if err := os.WriteFile(examplePath, generated, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(specPath, join(spec[:i], []byte(listing), spec[j:]), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	committed, err := os.ReadFile(examplePath)
	if err != nil {
		t.Fatal(err)
	}
	listing := exampleBegin + "```text\n" + annotate(t, committed) + "```\n" + exampleEnd
	if string(spec[i:j]) != listing {
		t.Errorf("the example in %s is not a listing of %s", specPath, examplePath)
	}
	if !bytes.Contains(spec, fmt.Appendf(nil, "is %d bytes", len(committed))) {
		t.Errorf("%s does not state the example's size, %d bytes", specPath, len(committed))
	}

	got, err := yaee.Read(bytes.NewReader(committed))
	if err != nil {
		t.Fatalf("Read(%s): %v", examplePath, err)
	}
	if !bytes.Equal(encode(t, got), committed) {
		t.Errorf("writing the world read from %s gives different bytes", examplePath)
	}
	want := exampleWorld(t)
	if got.Version != want.Version || !reflect.DeepEqual(got.Config, want.Config) ||
		!reflect.DeepEqual(got.Positions, want.Positions) || !reflect.DeepEqual(got.Triangles, want.Triangles) ||
		!reflect.DeepEqual(got.Attributes, want.Attributes) ||
		!reflect.DeepEqual(got.PlateLineage, want.PlateLineage) ||
		!reflect.DeepEqual(got.PlateMotionHistory, want.PlateMotionHistory) ||
		!reflect.DeepEqual(got.SubductionFrontHistory, want.SubductionFrontHistory) ||
		!reflect.DeepEqual(got.TectonicEventHistory, want.TectonicEventHistory) ||
		!reflect.DeepEqual(got.DeformationHistory, want.DeformationHistory) {
		t.Errorf("%s does not contain the example config, samples, triangles, Y4 attributes, and histories", examplePath)
	}
}

// annotate lists a datafile field by field: offset, bytes, meaning. It
// walks the bytes by the rules of the specification, independently of
// Read.
func annotate(t testing.TB, data []byte) string {
	t.Helper()
	le := binary.LittleEndian
	var out strings.Builder
	off := 0
	field := func(n int, format string, args ...any) []byte {
		t.Helper()
		if off+n > len(data) {
			t.Fatalf("annotate: field of %d bytes at offset %d runs past the end", n, off)
		}
		b := data[off : off+n]
		text := fmt.Sprintf(format, args...)
		for i := 0; i < n || i == 0; i += 16 {
			row := b[i:min(n, i+16)]
			fmt.Fprintf(&out, "%04x  %-47s  %s\n", off+i, fmt.Sprintf("% x", row), text)
			text = ""
		}
		off += n
		return b
	}
	lazy := func(n int, describe func(b []byte) string) []byte {
		return field(n, "%s", describe(data[off:min(len(data), off+n)]))
	}
	float := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
	trim := func() string {
		lines := strings.Split(out.String(), "\n")
		for i, line := range lines {
			lines[i] = strings.TrimRight(line, " ")
		}
		return strings.Join(lines, "\n")
	}

	field(8, "identifier \"YAEEDATA\"")
	lazy(4, func(b []byte) string { return fmt.Sprintf("format version = %d", le.Uint32(b)) })

	n := 0
	for {
		out.WriteString("\n")
		kind := string(field(4, "section kind %q", data[off:off+4]))
		length := int(le.Uint64(lazy(8, func(b []byte) string { return fmt.Sprintf("payload length = %d", le.Uint64(b)) })))
		end := off + length
		switch kind {
		case "META":
			field(length, "payload: the JSON text shown above")
		case "SMPL":
			n = int(le.Uint32(lazy(4, func(b []byte) string { return fmt.Sprintf("N = %d samples", le.Uint32(b)) })))
			for i := range n {
				for _, axis := range "xyz" {
					lazy(8, func(b []byte) string {
						return fmt.Sprintf("sample %d %c = %s", i, axis, float(math.Float64frombits(le.Uint64(b))))
					})
				}
			}
		case "TRIS":
			count := int(le.Uint32(lazy(4, func(b []byte) string { return fmt.Sprintf("T = %d triangles", le.Uint32(b)) })))
			for i := range count {
				lazy(12, func(b []byte) string {
					return fmt.Sprintf("triangle %d = samples %d, %d, %d", i, le.Uint32(b), le.Uint32(b[4:]), le.Uint32(b[8:]))
				})
			}
		case "PLAT":
			count := int(le.Uint32(lazy(4, func(b []byte) string { return fmt.Sprintf("P = %d plates", le.Uint32(b)) })))
			for i := range count {
				for _, axis := range "xyz" {
					lazy(8, func(b []byte) string {
						return fmt.Sprintf("plate %d axis %c = %s", i, axis, float(math.Float64frombits(le.Uint64(b))))
					})
				}
				lazy(8, func(b []byte) string {
					return fmt.Sprintf("plate %d angular speed = %s rad/My", i, float(math.Float64frombits(le.Uint64(b))))
				})
			}
		case "PLIN":
			count := int(le.Uint32(lazy(4, func(b []byte) string {
				return fmt.Sprintf("P = %d final plate identities", le.Uint32(b))
			})))
			for label := range count {
				lazy(8, func(b []byte) string {
					return fmt.Sprintf("final plate label %d stable identity = %d", label, le.Uint64(b))
				})
			}
			events := int(le.Uint32(lazy(4, func(b []byte) string {
				return fmt.Sprintf("E = %d lifecycle events", le.Uint32(b))
			})))
			for i := range events {
				typ := data[off]
				lazy(1, func(b []byte) string {
					return fmt.Sprintf("event %d type = %d", i, b[0])
				})
				field(3, "event %d reserved bytes = zero", i)
				lazy(8, func(b []byte) string {
					return fmt.Sprintf("event %d time = %s My", i, float(math.Float64frombits(le.Uint64(b))))
				})
				switch typ {
				case 1, 4:
					lazy(8, func(b []byte) string {
						name := "created"
						if typ == 4 {
							name = "disappeared"
						}
						return fmt.Sprintf("event %d %s identity = %d", i, name, le.Uint64(b))
					})
				case 2:
					lazy(8, func(b []byte) string {
						return fmt.Sprintf("event %d split parent identity = %d", i, le.Uint64(b))
					})
					children := int(le.Uint32(lazy(4, func(b []byte) string {
						return fmt.Sprintf("event %d has %d child identities", i, le.Uint32(b))
					})))
					for child := range children {
						lazy(8, func(b []byte) string {
							return fmt.Sprintf("event %d child %d identity = %d", i, child, le.Uint64(b))
						})
					}
				case 3:
					lazy(8, func(b []byte) string {
						return fmt.Sprintf("event %d donor identity = %d", i, le.Uint64(b))
					})
					lazy(8, func(b []byte) string {
						return fmt.Sprintf("event %d recipient identity = %d", i, le.Uint64(b))
					})
					lazy(4, func(b []byte) string {
						return fmt.Sprintf("event %d COLL record index = %d", i, le.Uint32(b))
					})
				default:
					t.Fatalf("annotate: unknown PLIN event type %d", typ)
				}
			}
		case "PMOT":
			intervals := int(le.Uint32(lazy(4, func(b []byte) string {
				return fmt.Sprintf("M = %d plate-motion intervals", le.Uint32(b))
			})))
			for i := range intervals {
				lazy(8, func(b []byte) string {
					return fmt.Sprintf("interval %d stable identity = %d", i, le.Uint64(b))
				})
				lazy(8, func(b []byte) string {
					return fmt.Sprintf("interval %d start time = %s My", i, float(math.Float64frombits(le.Uint64(b))))
				})
				lazy(8, func(b []byte) string {
					return fmt.Sprintf("interval %d end time = %s My", i, float(math.Float64frombits(le.Uint64(b))))
				})
				lazy(4, func(b []byte) string {
					return fmt.Sprintf("interval %d resampling frame = %d", i, le.Uint32(b))
				})
				for _, component := range []string{"w", "x", "y", "z"} {
					lazy(8, func(b []byte) string {
						return fmt.Sprintf("interval %d rotation %s = %s", i, component, float(math.Float64frombits(le.Uint64(b))))
					})
				}
			}
		case "SFRN":
			count := int(le.Uint32(lazy(4, func(b []byte) string {
				return fmt.Sprintf("R = %d subduction-front snapshots", le.Uint32(b))
			})))
			if count != 0 {
				t.Fatalf("annotate: example SFRN has %d records; add a record annotation", count)
			}
		case "TEVT":
			count := int(le.Uint32(lazy(4, func(b []byte) string {
				return fmt.Sprintf("R = %d tectonic-event snapshots", le.Uint32(b))
			})))
			if count != 0 {
				t.Fatalf("annotate: example TEVT has %d records; add a record annotation", count)
			}
		case "DPRX":
			collisions := int(le.Uint32(lazy(4, func(b []byte) string {
				return fmt.Sprintf("C = %d collision-closure proxies", le.Uint32(b))
			})))
			if collisions != 0 {
				t.Fatalf("annotate: example DPRX has %d collision records; add a record annotation", collisions)
			}
			rifts := int(le.Uint32(lazy(4, func(b []byte) string {
				return fmt.Sprintf("R = %d rift-opening proxies", le.Uint32(b))
			})))
			if rifts != 0 {
				t.Fatalf("annotate: example DPRX has %d rift records; add a record annotation", rifts)
			}
		case "BKIN":
			records := int(le.Uint32(lazy(4, func(b []byte) string {
				return fmt.Sprintf("R = %d boundary-path records", le.Uint32(b))
			})))
			for i := range records {
				pathIndex := le.Uint32(lazy(4, func(b []byte) string {
					return fmt.Sprintf("record %d PATH index = %d", i, le.Uint32(b))
				}))
				samples := int(le.Uint32(lazy(4, func(b []byte) string {
					return fmt.Sprintf("record %d has %d control samples", i, le.Uint32(b))
				})))
				for j := range samples {
					for _, vector := range []string{"position", "normal", "tangent"} {
						for _, axis := range "xyz" {
							lazy(8, func(b []byte) string {
								return fmt.Sprintf("PATH %d control %d %s %c = %s", pathIndex, j, vector, axis,
									float(math.Float64frombits(le.Uint64(b))))
							})
						}
					}
					lazy(8, func(b []byte) string {
						return fmt.Sprintf("PATH %d control %d normal speed = %s km/My", pathIndex, j, float(math.Float64frombits(le.Uint64(b))))
					})
					lazy(8, func(b []byte) string {
						return fmt.Sprintf("PATH %d control %d tangential speed = %s km/My", pathIndex, j, float(math.Float64frombits(le.Uint64(b))))
					})
					lazy(1, func(b []byte) string {
						return fmt.Sprintf("PATH %d control %d availability flags = %02x", pathIndex, j, b[0])
					})
				}
			}
		case "ATTR":
			l := int(lazy(1, func(b []byte) string { return fmt.Sprintf("name length = %d", b[0]) })[0])
			name := string(field(l, "name %q", data[off:off+l]))
			l = int(lazy(1, func(b []byte) string { return fmt.Sprintf("unit length = %d", b[0]) })[0])
			field(l, "unit %q", data[off:off+l])
			typ := yaee.ElementType(lazy(1, func(b []byte) string { return fmt.Sprintf("element type = %d (%s)", b[0], yaee.ElementType(b[0])) })[0])
			comps := int(lazy(1, func(b []byte) string { return fmt.Sprintf("components = %d", b[0]) })[0])
			for i := range n {
				for c := range comps {
					what := fmt.Sprintf("%s of sample %d", name, i)
					if comps == 3 {
						what = fmt.Sprintf("%s %c of sample %d", name, "xyz"[c], i)
					} else if comps != 1 {
						what = fmt.Sprintf("%s component %d of sample %d", name, c, i)
					}
					lazy(typ.Size(), func(b []byte) string {
						switch typ {
						case yaee.Uint8:
							return fmt.Sprintf("%s = %d", what, b[0])
						case yaee.Int32:
							return fmt.Sprintf("%s = %d", what, int32(le.Uint32(b)))
						case yaee.Float32:
							return fmt.Sprintf("%s = %s", what, strconv.FormatFloat(float64(math.Float32frombits(le.Uint32(b))), 'g', -1, 32))
						case yaee.Float64:
							return fmt.Sprintf("%s = %s", what, float(math.Float64frombits(le.Uint64(b))))
						}
						t.Fatalf("annotate: attribute %q has unknown element type %d", name, typ)
						return ""
					})
				}
			}
		case "END ":
		default:
			t.Fatalf("annotate: unknown section %q", kind)
		}
		if off != end {
			t.Fatalf("annotate: section %q ends at offset %d, its length says %d", kind, off, end)
		}
		crc := crc32.ChecksumIEEE(data[end-length-12 : end])
		if got := le.Uint32(field(4, "CRC-32 of the %d bytes from offset %04x = %08x", length+12, end-length-12, crc)); got != crc {
			t.Fatalf("annotate: section %q records checksum %08x, computed %08x", kind, got, crc)
		}
		if kind == "END " {
			break
		}
	}
	if off != len(data) {
		t.Fatalf("annotate: %d bytes follow the END section", len(data)-off)
	}
	return trim()
}
