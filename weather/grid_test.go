// SPDX-License-Identifier: AGPL-3.0-or-later

package weather

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/mattrcole/yaee/internal/climate"
)

func TestWriteClimateGrid(t *testing.T) {
	dir := t.TempDir()
	monthlyDir := filepath.Join(dir, "monthly")
	writeTestMonthly(t, monthlyDir)
	gridDir := filepath.Join(dir, "grid")
	if err := WriteClimateGrid(monthlyDir, gridDir); err != nil {
		t.Fatal(err)
	}
	g, err := climate.Read(gridDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Lat) != 4 || len(g.Lon) != 8 {
		t.Fatalf("grid is %dx%d, want 4x8", len(g.Lat), len(g.Lon))
	}
	cells := len(g.Lat) * len(g.Lon)
	if len(g.TasMonthly) != cells*12 || len(g.PrMonthly) != cells*12 ||
		len(g.UaLowestMonthly) != cells*12 || len(g.VaLowestMonthly) != cells*12 {
		t.Fatalf("monthly lengths = %d/%d/%d/%d, want %d",
			len(g.TasMonthly), len(g.PrMonthly), len(g.UaLowestMonthly), len(g.VaLowestMonthly), cells*12)
	}
	// writeTestMonthly uses lat {45, 15, -15, -45}, lon {0, 45, ..., 315},
	// tas = 270 + 5*i + 0.1*m, pr = 1e-5*(1+0.5*i) + 1e-7*m, and 3-D
	// lowest level ua = va = 1 + i + 0.01*m.
	for i := 0; i < len(g.Lat); i++ {
		for m := 0; m < 12; m++ {
			cell := i * len(g.Lon)
			wantTas := 270.0 + 5.0*float64(i) + 0.1*float64(m)
			wantPr := 1e-5*(1.0+0.5*float64(i)) + 1e-7*float64(m)
			wantWind := 1.0 + float64(i) + 0.01*float64(m)
			if math.Abs(g.TasMonthly[cell*12+m]-wantTas) > 1e-12 {
				t.Errorf("tas[%d,0,%d] = %v, want %v", i, m, g.TasMonthly[cell*12+m], wantTas)
			}
			if math.Abs(g.PrMonthly[cell*12+m]-wantPr) > 1e-15 {
				t.Errorf("pr[%d,0,%d] = %v, want %v", i, m, g.PrMonthly[cell*12+m], wantPr)
			}
			if math.Abs(g.UaLowestMonthly[cell*12+m]-wantWind) > 1e-12 {
				t.Errorf("ua_lowest[%d,0,%d] = %v, want %v", i, m, g.UaLowestMonthly[cell*12+m], wantWind)
			}
			if math.Abs(g.VaLowestMonthly[cell*12+m]-wantWind) > 1e-12 {
				t.Errorf("va_lowest[%d,0,%d] = %v, want %v", i, m, g.VaLowestMonthly[cell*12+m], wantWind)
			}
		}
	}
	if err := WriteClimateGrid(filepath.Join(dir, "missing"), gridDir); err == nil {
		t.Error("a missing monthly directory was accepted")
	}
	if err := WriteClimateGrid(monthlyDir, ""); err == nil {
		t.Error("an empty grid directory was accepted")
	}
}
