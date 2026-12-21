// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package tectonics

import (
	"context"
	"slices"
	"testing"

	"github.com/mattrcole/yaee/internal/core/model"
)

func TestInitialDomainComponentsAreOrderedByMinimumSample(t *testing.T) {
	makeWorld := func() *model.World {
		w := newWorld(t, 240, earth())
		for i := range w.CrustType {
			w.CrustType[i] = model.Oceanic
			if i%9 < 4 {
				w.CrustType[i] = model.Continental
			}
		}
		initializeDomains(w)
		return w
	}
	w, repeat := makeWorld(), makeWorld()
	if !slices.Equal(w.DomainIDs, repeat.DomainIDs) || !slices.Equal(w.CrustDomains, repeat.CrustDomains) {
		t.Fatal("initial cohort assignment is not deterministic")
	}
	if len(w.DomainIDs) != len(w.CrustType) {
		t.Fatalf("got %d domain IDs for %d samples", len(w.DomainIDs), len(w.CrustType))
	}

	seen := make([]bool, len(w.CrustType))
	queue := make([]int32, 0)
	nextID := uint64(0)
	for first := range w.CrustType {
		if seen[first] {
			continue
		}
		typ := w.CrustType[first]
		queue = append(queue[:0], int32(first))
		seen[first] = true
		for head := 0; head < len(queue); head++ {
			i := queue[head]
			if got := w.DomainIDs[i]; got != nextID {
				t.Fatalf("sample %d has domain %d, want component ID %d", i, got, nextID)
			}
			for _, j := range w.Mesh.Neighbours(int(i)) {
				if !seen[j] && w.CrustType[j] == typ {
					seen[j] = true
					queue = append(queue, j)
				}
			}
		}
		domain := w.CrustDomains[nextID]
		if domain.ID != nextID || domain.CrustType != typ ||
			domain.Origin != domainOriginInitial || domain.CreationSample != uint32(first) ||
			domain.CreationResample != initialDomainResample || domain.CreatedAt != 0 {
			t.Fatalf("domain %d metadata = %+v", nextID, domain)
		}
		nextID++
	}
	if uint64(len(w.CrustDomains)) != nextID {
		t.Fatalf("got %d domains, want %d connected components", len(w.CrustDomains), nextID)
	}
}

func TestRidgeDomainsAreNewPerConnectedGapComponent(t *testing.T) {
	w := newWorld(t, 240, earth())
	for i := range w.CrustType {
		w.CrustType[i] = model.Oceanic
	}
	initializeDomains(w)
	old := slices.Clone(w.DomainIDs)
	// Select isolated samples at regular intervals; components are computed
	// by the same native mesh graph used by initial-domain assignment.
	gaps := make([]int32, 0)
	for i := range w.Mesh.Points {
		if i%13 == 0 {
			gaps = append(gaps, int32(i))
		}
	}
	ids := slices.Clone(old)
	w.DomainResamplings = 4
	createRidgeDomains(w, ids, gaps, 12)

	isGap := make([]bool, len(ids))
	seen := make([]bool, len(ids))
	for _, i := range gaps {
		isGap[i] = true
	}
	queue := make([]int32, 0)
	nextID := uint64(1)
	var expected []model.CrustDomain
	for _, first := range gaps {
		if seen[first] {
			continue
		}
		queue = append(queue[:0], first)
		seen[first] = true
		for head := 0; head < len(queue); head++ {
			i := queue[head]
			if ids[i] != nextID {
				t.Fatalf("gap sample %d has domain %d, want %d", i, ids[i], nextID)
			}
			for _, j := range w.Mesh.Neighbours(int(i)) {
				if isGap[j] && !seen[j] {
					seen[j] = true
					queue = append(queue, j)
				}
			}
		}
		expected = append(expected, model.CrustDomain{
			ID:               nextID,
			CrustType:        model.Oceanic,
			Origin:           domainOriginGapFill,
			CreatedAt:        12,
			CreationResample: 4,
			CreationSample:   uint32(first),
		})
		nextID++
	}
	if len(w.CrustDomains) != len(expected)+1 {
		t.Fatalf("got %d domains, want %d", len(w.CrustDomains), len(expected)+1)
	}
	for i, want := range expected {
		if got := w.CrustDomains[i+1]; got != want {
			t.Errorf("gap-fill domain %d = %+v, want %+v", i, got, want)
		}
	}
	for i := range ids {
		if !isGap[i] && ids[i] != old[i] {
			t.Fatalf("surviving oceanic sample %d changed domain from %d to %d", i, old[i], ids[i])
		}
	}
}

func TestDomainDisappearanceIsRecordedOnlyAtZeroSurvivors(t *testing.T) {
	w := newWorld(t, 20, earth())
	w.DomainsInitialized = true
	w.DomainIDs = make([]uint64, len(w.Mesh.Points))
	w.CrustDomains = []model.CrustDomain{
		{ID: 0, CrustType: model.Oceanic},
		{ID: 1, CrustType: model.Continental},
	}
	for i := range w.DomainIDs {
		w.DomainIDs[i] = uint64(i % 2)
	}
	next := slices.Clone(w.DomainIDs)
	for i := range next {
		next[i] = 1
	}
	recordDomainDisappearance(w, next, 10)
	if !w.CrustDomains[0].HasDisappeared || w.CrustDomains[0].DisappearedAt != 10 ||
		w.CrustDomains[1].HasDisappeared || len(w.CrustDomainEvents) != 1 {
		t.Fatalf("disappearance state = %+v, events %+v", w.CrustDomains, w.CrustDomainEvents)
	}
	event := w.CrustDomainEvents[0]
	if event.Type != model.CrustDomainDisappeared || event.DomainID != 0 || event.Resampling != 0 {
		t.Fatalf("disappearance event = %+v", event)
	}
}

func TestDominantSourceTieUsesLowestSampleIndex(t *testing.T) {
	corners := []int32{9, 3, 7}
	weights := [3]float64{1.0 / 3, 1.0 / 3, 1.0 / 3}
	selected := corners[nearestCorner(corners, weights)]
	domainIDs := []uint64{90, 30, 70, 31, 40, 50, 60, 71, 80, 91}
	if got, want := domainIDs[selected], uint64(31); got != want {
		t.Fatalf("dominant-source domain = %d, want sample %d's domain %d", got, selected, want)
	}
}

func TestSubductedMaterialIsReplacedByNewRidgeCohorts(t *testing.T) {
	w := moving(t, 2400, 7, earth())
	oldIDs := slices.Clone(w.DomainIDs)
	oldCount := uint64(len(w.CrustDomains))
	var consumed []int
	wasConsumed := make([]bool, len(w.Plate))
	for i, plate := range w.Plate {
		if plate == 0 {
			w.Subducted[i] = true
			wasConsumed[i] = true
			consumed = append(consumed, i)
		}
	}
	if len(consumed) == 0 {
		t.Fatal("fixture has no samples on plate 0")
	}
	if err := ResampleAt(context.Background(), w, 2, 2); err != nil {
		t.Fatal(err)
	}
	replaced := 0
	for _, sample := range consumed {
		if w.DomainIDs[sample] >= oldCount {
			replaced++
			if w.CrustType[sample] != model.Oceanic {
				t.Fatalf("replaced sample %d has crust type %d, want oceanic gap-fill crust", sample, w.CrustType[sample])
			}
		}
	}
	if replaced == 0 {
		t.Fatal("subducted material was not replaced by newly created ridge cohorts")
	}
	for i, oldID := range oldIDs {
		if !wasConsumed[i] && w.DomainIDs[i] != oldID {
			t.Fatalf("surviving sample %d changed domain from %d to %d", i, oldID, w.DomainIDs[i])
		}
	}
	if w.DomainResamplings != 1 {
		t.Fatalf("resampling count = %d, want 1", w.DomainResamplings)
	}
}
