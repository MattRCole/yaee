// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/maloquacious/yaee/feature-engine"
)

func TestApplyOverrides(t *testing.T) {
	base := func() []fengine.Layer {
		return []fengine.Layer{
			{Type: "a", Enabled: true, Weight: 1},
			{Type: "b", Enabled: true, Weight: 2, Params: fengine.Params{"x": 1}},
		}
	}
	got, err := applyOverrides(base(), []string{"b.y=3"}, []string{"a=0.5"}, []string{"b"})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Weight != 0.5 || !got[0].Enabled {
		t.Errorf("layer a = %+v, want weight 0.5 and still enabled", got[0])
	}
	if got[1].Enabled || got[1].Params["x"] != 1 || got[1].Params["y"] != 3 {
		t.Errorf("layer b = %+v, want disabled with params x=1, y=3", got[1])
	}

	for _, bad := range [][]string{
		{"missing.x=1"}, // no such layer
		{"a"},           // no =value
		{"a.x"},         // no value
		{".x=1"},        // no type
		{"a.x=nope"},    // not a number
	} {
		if _, err := applyOverrides(base(), bad, nil, nil); err == nil {
			t.Errorf("param %q was accepted", bad[0])
		}
	}
	if _, err := applyOverrides(base(), nil, []string{"missing=1"}, nil); err == nil {
		t.Error("weight for a missing layer was accepted")
	}
	if _, err := applyOverrides(base(), nil, nil, []string{"missing"}); err == nil {
		t.Error("disable of a missing layer was accepted")
	}
}

func TestLayerStackJSONRoundTrip(t *testing.T) {
	want := []fengine.Layer{
		{Type: "a", Enabled: true, Weight: 1, Seed: 7, Params: fengine.Params{"x": 2, "y": -0.5}},
		{Type: "b", Enabled: false, Weight: 0.25},
	}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got []fengine.Layer
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip changed the stack:\n got %+v\nwant %+v", got, want)
	}
}
