// SPDX-License-Identifier: AGPL-3.0-or-later

package render

import (
	"errors"
	"image/color"
	"math"
	"testing"

	"github.com/mattrcole/yaee"
)

func TestDifferenceColour(t *testing.T) {
	const limit = 2.0
	tests := []struct {
		delta float64
		want  color.NRGBA
	}{
		{0, color.NRGBA{R: 240, G: 240, B: 240, A: 255}},
		{limit, color.NRGBA{R: 179, G: 23, B: 43, A: 255}},
		{-limit, color.NRGBA{R: 33, G: 102, B: 171, A: 255}},
	}
	for _, test := range tests {
		if got := DifferenceColour(test.delta, limit); got != test.want {
			t.Errorf("DifferenceColour(%v) = %v, want %v", test.delta, got, test.want)
		}
	}
	if DifferenceColour(10, limit) != DifferenceColour(limit, limit) {
		t.Error("a difference past the limit is not clamped")
	}
	if got, want := DifferenceColour(math.NaN(), limit), (color.NRGBA{R: 255, G: 0, B: 255, A: 255}); got != want {
		t.Errorf("DifferenceColour(NaN) = %v, want %v", got, want)
	}
}

func TestDifference(t *testing.T) {
	w := world(t, 500, func(x, y, z float64) float64 { return 0 })
	n := w.NumSamples()
	a := make([]float64, n)
	b := make([]float64, n)
	for i := range a {
		a[i] = float64(i%7) - 3
		b[i] = float64(i%3) - 1
	}
	w.Attributes = append(w.Attributes,
		yaee.Attribute{Name: "a", Type: yaee.Float64, Components: 1, Float64s: a},
		yaee.Attribute{Name: "b", Type: yaee.Float64, Components: 1, Float64s: b},
	)

	_, stats, err := Difference(w, w, "a", "b", 64, 0)
	if err != nil {
		t.Fatal(err)
	}
	minimum, maximum, sum, limit := math.Inf(1), math.Inf(-1), 0.0, 0.0
	for i := range a {
		d := a[i] - b[i]
		minimum = math.Min(minimum, d)
		maximum = math.Max(maximum, d)
		sum += d
		limit = math.Max(limit, math.Abs(d))
	}
	if stats.Min != minimum || stats.Max != maximum || stats.Mean != sum/float64(n) || stats.Limit != limit {
		t.Errorf("stats = %+v, want min %v max %v mean %v limit %v",
			stats, minimum, maximum, sum/float64(n), limit)
	}
	if stats.Saturated != 0 {
		t.Errorf("Saturated = %v without a clamp", stats.Saturated)
	}

	_, clamped, err := Difference(w, w, "a", "b", 64, 1)
	if err != nil {
		t.Fatal(err)
	}
	if clamped.Limit != 1 || clamped.Saturated <= 0 {
		t.Errorf("clamped = %+v, want limit 1 and some saturation", clamped)
	}
}

func TestDifferenceErrors(t *testing.T) {
	w := world(t, 500, func(x, y, z float64) float64 { return 0 })
	other := world(t, 100, func(x, y, z float64) float64 { return 0 })
	if _, _, err := Difference(w, other, yaee.AttrElevation, yaee.AttrElevation, 64, 0); !errors.Is(err, ErrMismatch) {
		t.Errorf("mismatched worlds: err = %v, want ErrMismatch", err)
	}
	if _, _, err := Difference(w, w, "missing", yaee.AttrElevation, 64, 0); !errors.Is(err, ErrNoAttribute) {
		t.Errorf("missing attribute: err = %v, want ErrNoAttribute", err)
	}
	if _, _, err := Difference(w, w, yaee.AttrElevation, yaee.AttrElevation, 64, -1); !errors.Is(err, ErrClamp) {
		t.Errorf("negative clamp: err = %v, want ErrClamp", err)
	}
}
