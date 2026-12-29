// SPDX-License-Identifier: AGPL-3.0-or-later

package climate

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
)

// DownscaledResampler resamples per-node arrays to world samples. values has
// length nodeCount*components, laid out [node*components + component]. It
// returns an array of length worldSampleCount*components, laid out
// [sample*components + component].
type DownscaledResampler func(values []float64, components int) ([]float64, error)

// ApplyDownscaledToWorld writes climate attributes derived from a downscaled
// climate artifact to w in memory and returns the names of the attributes
// written. It writes temperature_c (°C), precipitation (relative to the
// source grid's global mean), precipitation_mm_per_year, and runoff; when
// monthly is true it also writes tas_monthly (K) and pr_monthly
// (kg m-2 s-1). Existing attributes with the same names are replaced, not
// duplicated.
//
// resample maps per-node arrays of d onto w's samples; the returned arrays
// must hold w.NumSamples() values per component. It does not write the world
// to disk.
func ApplyDownscaledToWorld(w *yaee.World, d *Downscaled, resample DownscaledResampler, monthly bool) ([]string, error) {
	if w == nil {
		return nil, fmt.Errorf("climate: nil world")
	}
	if err := d.Validate(); err != nil {
		return nil, err
	}
	if resample == nil {
		return nil, fmt.Errorf("climate: resampler is nil")
	}
	n := w.NumSamples()
	tas, err := resample(d.TasMonthly, Months)
	if err != nil {
		return nil, fmt.Errorf("climate: resample tas_monthly: %w", err)
	}
	if len(tas) != n*Months {
		return nil, fmt.Errorf("climate: resampled tas_monthly has %d values, want %d", len(tas), n*Months)
	}
	pr, err := resample(d.PrMonthly, Months)
	if err != nil {
		return nil, fmt.Errorf("climate: resample pr_monthly: %w", err)
	}
	if len(pr) != n*Months {
		return nil, fmt.Errorf("climate: resampled pr_monthly has %d values, want %d", len(pr), n*Months)
	}
	runoff, err := resample(d.Runoff, 1)
	if err != nil {
		return nil, fmt.Errorf("climate: resample runoff: %w", err)
	}
	if len(runoff) != n {
		return nil, fmt.Errorf("climate: resampled runoff has %d values, want %d", len(runoff), n)
	}

	globalMeanPr := d.GlobalMeanPr
	if globalMeanPr <= 0 || math.IsNaN(globalMeanPr) || math.IsInf(globalMeanPr, 0) {
		globalMeanPr = 1
	}
	tempC := make([]float64, n)
	precip := make([]float64, n)
	prMM := make([]float64, n)
	for i := 0; i < n; i++ {
		tasSum := 0.0
		prSum := 0.0
		for m := 0; m < Months; m++ {
			tasSum += tas[i*Months+m]
			prSum += pr[i*Months+m]
		}
		annualTas := tasSum / float64(Months)
		annualPr := prSum / float64(Months)
		tempC[i] = annualTas - 273.15
		precip[i] = annualPr / globalMeanPr
		prMM[i] = annualPr * 86400 * 360
	}

	names := make([]string, 0, 6)
	setFloat64Attribute(w, "temperature_c", "°C", 1, tempC)
	names = append(names, "temperature_c")
	setFloat64Attribute(w, "precipitation", "", 1, precip)
	names = append(names, "precipitation")
	setFloat64Attribute(w, "precipitation_mm_per_year", "mm/year", 1, prMM)
	names = append(names, "precipitation_mm_per_year")
	setFloat64Attribute(w, "runoff", "", 1, runoff)
	names = append(names, "runoff")
	if monthly {
		setFloat64Attribute(w, "tas_monthly", "K", Months, tas)
		names = append(names, "tas_monthly")
		setFloat64Attribute(w, "pr_monthly", "kg m-2 s-1", Months, pr)
		names = append(names, "pr_monthly")
	}
	return names, nil
}
