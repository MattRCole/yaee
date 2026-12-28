// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"bytes"
	"context"
	"testing"

	"github.com/mattrcole/yaee"
)

func TestResultAddToRoundTrips(t *testing.T) {
	w := smallWorld(t)
	before := len(w.Attributes)
	res, err := Run(context.Background(), w, Params{K: 0.01, M: 0.5, Dt: 2, Steps: 2})
	if err != nil {
		t.Fatal(err)
	}
	res.AddTo(w)
	res.AddTo(w) // a second run replaces, it does not duplicate
	if got, want := len(w.Attributes), before+8; got != want {
		t.Fatalf("%d attributes after two AddTo calls, want %d", got, want)
	}
	for _, name := range []string{AttrErodedElevation, AttrDrainageArea, AttrReceiver, AttrFluvialErosion, AttrHillslopeChange, AttrErosionPower, AttrFilledElevation, AttrLakeDepth} {
		if w.Attribute(name) == nil {
			t.Errorf("attribute %q is missing", name)
		}
	}

	var buf bytes.Buffer
	if err := yaee.Write(&buf, w); err != nil {
		t.Fatal(err)
	}
	got, err := yaee.Read(&buf)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{AttrErodedElevation, AttrDrainageArea, AttrReceiver, AttrFluvialErosion, AttrHillslopeChange, AttrErosionPower, AttrFilledElevation, AttrLakeDepth} {
		a := got.Attribute(name)
		if a == nil {
			t.Fatalf("attribute %q did not survive the round trip", name)
		}
		if len(a.Float64s)+len(a.Int32s) != got.NumSamples() {
			t.Errorf("attribute %q has %d values, want %d", name, len(a.Float64s)+len(a.Int32s), got.NumSamples())
		}
	}
	// Types and units of the two new attributes.
	for _, tc := range []struct {
		name string
		unit string
	}{
		{AttrFilledElevation, "km"},
		{AttrLakeDepth, "km"},
	} {
		a := got.Attribute(tc.name)
		if a.Type != yaee.Float64 || a.Components != 1 {
			t.Errorf("%s: type/components = %v/%d, want float64/1", tc.name, a.Type, a.Components)
		}
		if a.Unit != tc.unit {
			t.Errorf("%s: unit = %q, want %q", tc.name, a.Unit, tc.unit)
		}
	}
}
