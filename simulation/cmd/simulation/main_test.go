// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"github.com/mattrcole/yaee/simulation"
)

func TestFormatEventLine(t *testing.T) {
	ev := simulation.Event{
		ID:       "evt-000290",
		Time:     730,
		Type:     simulation.EventFamine,
		Subjects: []string{"settlement-0149"},
		Before: []simulation.Field{
			{Name: "population", Value: 4931.646},
			{Name: "food", Value: 1410.538},
		},
		After: []simulation.Field{
			{Name: "population", Value: 4322.778},
			{Name: "food", Value: 0},
			{Name: "deaths", Value: 608.868},
		},
		Cause:      "evt-000289",
		Importance: 0.85,
		Recorded:   false,
	}
	got := formatEventLine(ev)
	for _, want := range []string{
		"day 730",
		"evt-000290",
		"famine",
		"settlement-0149",
		"population 4931.65 -> 4322.78",
		"food 1410.54 -> 0.00",
		"deaths=608.87",
		"cause=evt-000289",
		"importance=0.85",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("line %q does not contain %q", got, want)
		}
	}
	if strings.Contains(got, "recorded=true") {
		t.Errorf("unrecorded event printed recorded=true: %q", got)
	}

	founded := simulation.Event{
		ID:         "evt-000001",
		Time:       0,
		Type:       simulation.EventSettlementFounded,
		Subjects:   []string{"settlement-0001"},
		After:      []simulation.Field{{Name: "population", Value: 198}, {Name: "capacity", Value: 9900}},
		Importance: 0.3,
		Recorded:   true,
		Detail:     map[string]string{"name": "Aelwick"},
	}
	line := formatEventLine(founded)
	for _, want := range []string{"name=\"Aelwick\"", "population=198.00", "capacity=9900.00", "recorded=true"} {
		if !strings.Contains(line, want) {
			t.Errorf("founding line %q does not contain %q", line, want)
		}
	}
}
