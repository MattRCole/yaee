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
	if got, want := len(w.Attributes), before+6; got != want {
		t.Fatalf("%d attributes after two AddTo calls, want %d", got, want)
	}
	for _, name := range []string{AttrErodedElevation, AttrDrainageArea, AttrReceiver, AttrFluvialErosion, AttrHillslopeChange, AttrErosionPower} {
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
	for _, name := range []string{AttrErodedElevation, AttrDrainageArea, AttrReceiver, AttrFluvialErosion, AttrHillslopeChange, AttrErosionPower} {
		a := got.Attribute(name)
		if a == nil {
			t.Fatalf("attribute %q did not survive the round trip", name)
		}
		if len(a.Float64s)+len(a.Int32s) != got.NumSamples() {
			t.Errorf("attribute %q has %d values, want %d", name, len(a.Float64s)+len(a.Int32s), got.NumSamples())
		}
	}
}
