// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package world

import (
	"reflect"
	"testing"
)

func TestCrustDomainHistoryTransferEncodingAndValidation(t *testing.T) {
	history := &CrustDomainHistory{
		FinalSampleIDs:  []uint64{0, 1},
		ResamplingCount: 1,
		Domains: []CrustDomain{
			{
				ID: 0, CrustType: CrustOceanic, Origin: CrustDomainOriginInitial,
				CreatedAt: 0, CreationResample: CrustDomainInitialResample, CreationSample: 0,
			},
			{
				ID: 1, CrustType: CrustContinental, Origin: CrustDomainOriginInitial,
				CreatedAt: 0, CreationResample: CrustDomainInitialResample, CreationSample: 1,
			},
		},
		Events: []CrustDomainEvent{{
			Type: CrustDomainCollisionTransfer, Time: 3, DomainID: 1,
			Resampling: CrustDomainInitialResample, CollisionEvent: 0, PlateEvent: 0,
		}},
	}
	payload := encodeCrustDomainHistory(history)
	got, err := decodeCrustDomainHistory(payload)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !reflect.DeepEqual(got, history) {
		t.Fatalf("round trip = %+v, want %+v", got, history)
	}
	lineage := &PlateLineage{Events: []PlateLineageEvent{{
		Type: PlateLineageAccreted, Time: 3, CollisionEvent: 0,
	}}}
	collisions := []CollisionEvent{{Time: 3}}
	crust := &Attribute{
		Name: AttrCrustType, Type: Uint8, Components: 1,
		Uint8s: []uint8{CrustOceanic, CrustContinental},
	}
	if err := checkCrustDomainHistory(got, make([][3]float64, 2), crust, collisions, lineage, 5); err != nil {
		t.Fatalf("valid history: %v", err)
	}
	got.Events[0].PlateEvent = 1
	if err := checkCrustDomainHistory(got, make([][3]float64, 2), crust, collisions, lineage, 5); err == nil {
		t.Fatal("invalid PLIN reference was accepted")
	}
}
