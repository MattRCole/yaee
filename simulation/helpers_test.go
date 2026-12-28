// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"context"
	"testing"

	"github.com/mattrcole/yaee"
)

// smallWorld returns a tiny generated world: 4 plates, no tectonic motion, so
// the test is fast.
func smallWorld(t *testing.T) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.Seed = 1
	cfg.SampleSpacing = 2000
	cfg.Plates = 4
	cfg.Duration = 0
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// testConfig is a small, famine-prone configuration for tests.
func testConfig() Config {
	cfg := DefaultConfig()
	cfg.Seed = 1
	cfg.CellDegrees = 30
	cfg.MaxSettlements = 4
	cfg.MinimumCapacity = 1
	cfg.CarryingCapacityPerKm2 = 0.001
	cfg.YieldPerCapita = 0.85
	cfg.HarvestMean = 0.95
	cfg.HarvestStdDev = 0.5
	cfg.StorageYears = 1
	cfg.CensusYears = 5
	return cfg
}
