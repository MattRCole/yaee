// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import "github.com/mattrcole/yaee"

// Names of the attributes that Result.AddTo writes.
const (
	// AttrErodedElevation is the elevation after erosion, in km. It is the
	// tectonic elevation under the sea.
	AttrErodedElevation = "eroded_elevation"
	// AttrDrainageArea is the upstream area at the end of the run, in km².
	AttrDrainageArea = "drainage_area"
	// AttrReceiver is the sample each sample drains to, or -1 at base level.
	AttrReceiver = "receiver"
	// AttrSoilDepth is the soil depth at the end of the run, in km. It is
	// written only when a soil process ran.
	AttrSoilDepth = "soil_depth"
	// AttrSedimentDepth is the deposited sediment thickness at the end of the
	// run, in km. It is written only when deposition ran.
	AttrSedimentDepth = "sediment_depth"
	// AttrFluvialErosion is the cumulative lowering by stream power, in km.
	AttrFluvialErosion = "fluvial_erosion_km"
	// AttrHillslopeChange is the cumulative surface change by hillslope
	// diffusion, in km.
	AttrHillslopeChange = "hillslope_change_km"
	// AttrSoilChange is the cumulative surface change by soil transport, in
	// km. It is written only when a soil process ran.
	AttrSoilChange = "soil_change_km"
	// AttrErosionPower is the accumulated stream-power exposure, in
	// km^(2m)·My.
	AttrErosionPower = "erosion_power"
	// AttrFilledElevation is the elevation with depressions filled by the
	// priority flood, in km.
	AttrFilledElevation = "filled_elevation"
	// AttrLakeDepth is the depth below the spill elevation, in km:
	// max(0, FilledElevation - Elevation). It is 0 outside a depression.
	AttrLakeDepth = "lake_depth"
)

// AddTo writes the result into w as attributes, replacing them if they
// are already present. Every other attribute is unchanged.
func (r *Result) AddTo(w *yaee.World) {
	SetFloat64Attribute(w, AttrErodedElevation, "km", r.Elevation)
	SetInt32Attribute(w, AttrReceiver, "", r.Receiver)
	SetFloat64Attribute(w, AttrDrainageArea, "km²", r.DrainageArea)
	if r.Soil != nil {
		SetFloat64Attribute(w, AttrSoilDepth, "km", r.Soil)
	}
	if r.Sediment != nil {
		SetFloat64Attribute(w, AttrSedimentDepth, "km", r.Sediment)
	}
	SetFloat64Attribute(w, AttrFluvialErosion, "km", r.FluvialErosion)
	SetFloat64Attribute(w, AttrHillslopeChange, "km", r.HillslopeChange)
	SetFloat64Attribute(w, AttrErosionPower, "km^(2m)·My", r.ErosionPower)
	SetFloat64Attribute(w, AttrFilledElevation, "km", r.FilledElevation)
	SetFloat64Attribute(w, AttrLakeDepth, "km", r.LakeDepth)
	if r.Soil != nil {
		SetFloat64Attribute(w, AttrSoilChange, "km", r.SoilChange)
	}
}

// SetFloat64Attribute replaces the attribute name, or adds it, with the
// values as float64 data.
func SetFloat64Attribute(w *yaee.World, name, unit string, values []float64) {
	removeAttribute(w, name)
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name: name, Unit: unit, Type: yaee.Float64, Components: 1, Float64s: values,
	})
}

// SetInt32Attribute replaces the attribute name, or adds it, with the values
// as int32 data.
func SetInt32Attribute(w *yaee.World, name, unit string, values []int32) {
	removeAttribute(w, name)
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name: name, Unit: unit, Type: yaee.Int32, Components: 1, Int32s: values,
	})
}

func removeAttribute(w *yaee.World, name string) {
	kept := w.Attributes[:0]
	for _, a := range w.Attributes {
		if a.Name != name {
			kept = append(kept, a)
		}
	}
	w.Attributes = kept
}
