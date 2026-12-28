// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"context"
	"fmt"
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

// endSocietyHoldsOffice ends the holds_office relation between the holder of
// the given institution/office role chain and the office, making that chain
// inactive.
func endSocietyHoldsOffice(e *Engine, settlementID, institutionRole, officeRole string) (Relation, error) {
	_, office, holder, ok := e.societyChain(settlementID, institutionRole, officeRole)
	if !ok {
		return Relation{}, fmt.Errorf("no active %s/%s chain for %s", institutionRole, officeRole, settlementID)
	}
	for _, r := range e.relations {
		if r.Kind == RelationHoldsOffice && r.From == holder && r.To == office && r.Until == 0 {
			return e.EndRelation(r.ID)
		}
	}
	return Relation{}, fmt.Errorf("no active holds_office relation for %s in %s", holder, settlementID)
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
