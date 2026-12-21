// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package tectonics

import "github.com/mattrcole/yaee/internal/core/model"

const (
	domainOriginInitial uint8 = iota + 1
	domainOriginGapFill

	initialDomainResample = ^uint32(0)
)

// initializeDomains gives each connected initial crust-type component one
// material-origin cohort. Scanning samples in order makes IDs follow each
// component's lowest sample index.
func initializeDomains(w *model.World) {
	if w.DomainsInitialized {
		return
	}
	n := len(w.Mesh.Points)
	w.DomainIDs = make([]uint64, n)
	seen := make([]bool, n)
	queue := make([]int32, 0)
	for first := range n {
		if seen[first] {
			continue
		}
		id := w.NextDomainID
		typ := w.CrustType[first]
		queue = append(queue[:0], int32(first))
		seen[first] = true
		w.DomainIDs[first] = id
		for head := 0; head < len(queue); head++ {
			i := queue[head]
			for _, j := range w.Mesh.Neighbours(int(i)) {
				if !seen[j] && w.CrustType[j] == typ {
					seen[j] = true
					w.DomainIDs[j] = id
					queue = append(queue, j)
				}
			}
		}
		w.CrustDomains = append(w.CrustDomains, model.CrustDomain{
			ID:               id,
			CrustType:        typ,
			Origin:           domainOriginInitial,
			CreatedAt:        0,
			CreationResample: initialDomainResample,
			CreationSample:   uint32(first),
		})
		w.NextDomainID++
	}
	w.DomainsInitialized = true
}

// createRidgeDomains assigns one newly allocated cohort to each connected
// component of samples created by this resampling's gap fill. gaps is in
// ascending sample order, so cohort IDs are ordered by component minimum.
func createRidgeDomains(w *model.World, ids []uint64, gaps []int32, time float64) {
	if len(gaps) == 0 {
		return
	}
	n := len(w.Mesh.Points)
	isGap := make([]bool, n)
	seen := make([]bool, n)
	for _, i := range gaps {
		isGap[i] = true
	}
	queue := make([]int32, 0)
	for _, first := range gaps {
		if seen[first] {
			continue
		}
		id := w.NextDomainID
		queue = append(queue[:0], first)
		seen[first] = true
		ids[first] = id
		for head := 0; head < len(queue); head++ {
			i := queue[head]
			for _, j := range w.Mesh.Neighbours(int(i)) {
				if isGap[j] && !seen[j] {
					seen[j] = true
					ids[j] = id
					queue = append(queue, j)
				}
			}
		}
		w.CrustDomains = append(w.CrustDomains, model.CrustDomain{
			ID:               id,
			CrustType:        model.Oceanic,
			Origin:           domainOriginGapFill,
			CreatedAt:        time,
			CreationResample: w.DomainResamplings,
			CreationSample:   uint32(first),
		})
		w.NextDomainID++
	}
}

// recordDomainDisappearance records cohorts that had represented samples
// before resampling and none after it. Domain IDs are already in ascending
// order, which fixes equal-time event order.
func recordDomainDisappearance(w *model.World, next []uint64, time float64) {
	before := make([]uint64, len(w.CrustDomains))
	after := make([]uint64, len(w.CrustDomains))
	for _, id := range w.DomainIDs {
		if id < uint64(len(before)) {
			before[id]++
		}
	}
	for _, id := range next {
		if id < uint64(len(after)) {
			after[id]++
		}
	}
	for i := range w.CrustDomains {
		domain := &w.CrustDomains[i]
		if before[i] == 0 || after[i] != 0 || domain.HasDisappeared {
			continue
		}
		domain.HasDisappeared = true
		domain.DisappearedAt = time
		w.CrustDomainEvents = append(w.CrustDomainEvents, model.CrustDomainEvent{
			Type:           model.CrustDomainDisappeared,
			Time:           time,
			DomainID:       domain.ID,
			Resampling:     w.DomainResamplings,
			CollisionEvent: ^uint32(0),
			PlateEvent:     ^uint32(0),
		})
	}
}
