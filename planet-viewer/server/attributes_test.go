// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "testing"

func TestAttributeGroups(t *testing.T) {
	s := testServer(t)
	if len(s.attributes) == 0 {
		t.Fatal("the test world has no single-component float64 attributes")
	}
	for _, a := range s.attributes {
		if a.Group == "" {
			t.Errorf("attribute %q has no group", a.Name)
		}
	}
}

func TestAttributeGroupClassification(t *testing.T) {
	for name, want := range map[string]string{
		"elevation":                      groupGeology,
		"thickness":                      groupGeology,
		"oceanic_age":                    groupGeology,
		"orogeny_age":                    groupGeology,
		"uplift":                         groupGeology,
		"subduction_uplift_budget_km":    groupGeology,
		"sediment_accretion_budget_km":   groupGeology,
		"subduction_shortening_proxy_km": groupGeology,
		"subduction_proxy_availability":  groupGeology,
		"temperature_c":                  groupWeather,
		"precipitation":                  groupWeather,
		"runoff":                         groupWeather,
		"rain_shadow":                    groupWeather,
		"eroded_elevation":               groupErosion,
		"drainage_area":                  groupErosion,
		"soil_depth":                     groupErosion,
		"sediment_depth":                 groupErosion,
		"fluvial_erosion_km":             groupErosion,
		"hillslope_change_km":            groupErosion,
		"soil_change_km":                 groupErosion,
		"plate":                          groupOther,
	} {
		if got := attributeGroup(name); got != want {
			t.Errorf("attributeGroup(%q) = %q, want %q", name, got, want)
		}
	}
}
