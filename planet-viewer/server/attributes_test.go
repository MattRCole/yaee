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
		"elevation":                      groupSurface,
		"eroded_elevation":               groupSurface,
		"thickness":                      groupSurface,
		"soil_depth":                     groupSurface,
		"oceanic_age":                    groupAges,
		"orogeny_age":                    groupAges,
		"uplift":                         groupRates,
		"subduction_uplift_budget_km":    groupBudgets,
		"sediment_accretion_budget_km":   groupBudgets,
		"subduction_shortening_proxy_km": groupDisplacement,
		"subduction_proxy_availability":  groupDisplacement,
		"drainage_area":                  groupHydrology,
		"temperature_c":                  groupClimate,
		"precipitation":                  groupClimate,
		"runoff":                         groupClimate,
		"plate":                          groupOther,
	} {
		if got := attributeGroup(name); got != want {
			t.Errorf("attributeGroup(%q) = %q, want %q", name, got, want)
		}
	}
}
