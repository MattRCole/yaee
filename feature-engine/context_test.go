// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"os"
	"testing"

	"github.com/maloquacious/yaee"
)

// exampleWorld reads the small example world of the parent module.
func exampleWorld(t *testing.T) *yaee.World {
	t.Helper()
	f, err := os.Open("../testdata/example.yaee")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w, err := yaee.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestContextSharesByName(t *testing.T) {
	env, err := NewEnv(exampleWorld(t))
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	build := func() (any, error) { calls++; return "value", nil }
	first, err := env.Context("test.shared", build)
	if err != nil || first != "value" {
		t.Fatalf("Context = %v, %v", first, err)
	}
	if again, _ := env.Context("test.shared", build); again != "value" || calls != 1 {
		t.Fatalf("Context built %d times, want 1", calls)
	}
	if other, _ := env.Context("test.other", func() (any, error) { return "other", nil }); other != "other" {
		t.Fatalf("a different name gave %v", other)
	}
}

func TestEnvCachesSharedContext(t *testing.T) {
	env, err := NewEnv(exampleWorld(t))
	if err != nil {
		t.Fatal(err)
	}
	spacing := env.MeanSpacingKm()
	if !(spacing > 0) || spacing != env.MeanSpacingKm() {
		t.Errorf("MeanSpacingKm = %v, then %v", spacing, env.MeanSpacingKm())
	}
}
