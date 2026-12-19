// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "testing"

func TestParseDepths(t *testing.T) {
	got, err := parseDepths("0, 2.5,10")
	if err != nil || len(got) != 3 || got[1] != 2.5 {
		t.Fatalf("parseDepths = %v, %v", got, err)
	}
	for _, bad := range []string{"", "x", "-1", "NaN", "1,x"} {
		if _, err := parseDepths(bad); err == nil {
			t.Errorf("parseDepths(%q) accepted it", bad)
		}
	}
}
