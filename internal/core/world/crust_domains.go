// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package world

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

func encodeCrustDomainHistory(history *CrustDomainHistory) []byte {
	le := binary.LittleEndian
	payload := le.AppendUint32(nil, uint32(len(history.FinalSampleIDs)))
	payload = le.AppendUint32(payload, history.ResamplingCount)
	payload = le.AppendUint32(payload, uint32(len(history.Domains)))
	payload = le.AppendUint32(payload, uint32(len(history.Events)))
	for _, id := range history.FinalSampleIDs {
		payload = le.AppendUint64(payload, id)
	}
	for _, domain := range history.Domains {
		payload = le.AppendUint64(payload, domain.ID)
		payload = append(payload, domain.CrustType, byte(domain.Origin))
		if domain.Disappeared {
			payload = append(payload, 1, 0)
		} else {
			payload = append(payload, 0, 0)
		}
		payload = le.AppendUint64(payload, math.Float64bits(domain.CreatedAt))
		payload = le.AppendUint32(payload, domain.CreationResample)
		payload = le.AppendUint32(payload, domain.CreationSample)
		payload = le.AppendUint64(payload, math.Float64bits(domain.DisappearedAt))
	}
	for _, event := range history.Events {
		payload = append(payload, byte(event.Type), 0, 0, 0)
		payload = le.AppendUint64(payload, math.Float64bits(event.Time))
		payload = le.AppendUint64(payload, event.DomainID)
		payload = le.AppendUint32(payload, event.Resampling)
		payload = le.AppendUint32(payload, event.CollisionEvent)
		payload = le.AppendUint32(payload, event.PlateEvent)
	}
	return payload
}

func decodeCrustDomainHistory(payload []byte) (*CrustDomainHistory, error) {
	if len(payload) < 16 {
		return nil, errors.New("payload is too short for the header")
	}
	le := binary.LittleEndian
	n := uint64(le.Uint32(payload))
	resamplings := le.Uint32(payload[4:])
	domainCount := uint64(le.Uint32(payload[8:]))
	eventCount := uint64(le.Uint32(payload[12:]))
	payload = payload[16:]
	sampleBytes := 8 * n
	if sampleBytes > uint64(len(payload)) {
		return nil, errors.New("payload is too short for sample IDs")
	}
	remaining := uint64(len(payload)) - sampleBytes
	domainBytes := 36 * domainCount
	if domainBytes > remaining || domainCount > remaining/36 {
		return nil, errors.New("payload is too short for domain records")
	}
	remaining -= domainBytes
	if eventCount > remaining/32 {
		return nil, errors.New("payload is too short for lifecycle events")
	}
	history := &CrustDomainHistory{
		FinalSampleIDs:  make([]uint64, n),
		Domains:         make([]CrustDomain, domainCount),
		Events:          make([]CrustDomainEvent, eventCount),
		ResamplingCount: resamplings,
	}
	for i := range history.FinalSampleIDs {
		history.FinalSampleIDs[i] = le.Uint64(payload)
		payload = payload[8:]
	}
	for i := range history.Domains {
		data := payload[:36]
		if data[10] > 1 || data[11] != 0 {
			return nil, fmt.Errorf("domain %d has unknown flags or non-zero reserved bytes", i)
		}
		history.Domains[i] = CrustDomain{
			ID:               le.Uint64(data),
			CrustType:        data[8],
			Origin:           CrustDomainOrigin(data[9]),
			Disappeared:      data[10]&1 != 0,
			CreatedAt:        math.Float64frombits(le.Uint64(data[12:])),
			CreationResample: le.Uint32(data[20:]),
			CreationSample:   le.Uint32(data[24:]),
			DisappearedAt:    math.Float64frombits(le.Uint64(data[28:])),
		}
		payload = payload[36:]
	}
	for i := range history.Events {
		data := payload[:32]
		if data[1] != 0 || data[2] != 0 || data[3] != 0 {
			return nil, fmt.Errorf("event %d has non-zero reserved bytes", i)
		}
		history.Events[i] = CrustDomainEvent{
			Type:           CrustDomainEventType(data[0]),
			Time:           math.Float64frombits(le.Uint64(data[4:])),
			DomainID:       le.Uint64(data[12:]),
			Resampling:     le.Uint32(data[20:]),
			CollisionEvent: le.Uint32(data[24:]),
			PlateEvent:     le.Uint32(data[28:]),
		}
		payload = payload[32:]
	}
	if len(payload) != 0 {
		return nil, fmt.Errorf("payload has %d trailing bytes", len(payload))
	}
	return history, nil
}

func checkCrustDomainHistory(history *CrustDomainHistory, positions [][3]float64, crust *Attribute,
	collisions []CollisionEvent, lineage *PlateLineage, duration float64) error {
	if history == nil {
		return nil
	}
	if len(history.FinalSampleIDs) != len(positions) {
		return fmt.Errorf("has %d sample IDs for %d samples", len(history.FinalSampleIDs), len(positions))
	}
	if crust == nil || crust.Type != Uint8 || crust.Components != 1 || len(crust.Uint8s) != len(positions) {
		return errors.New("requires a uint8 crust_type attribute with 1 component")
	}
	if len(history.Domains) == 0 || uint64(len(history.Domains)) > uint64(^uint32(0)) {
		return errors.New("domain count must be from 1 through 2^32-1")
	}
	if uint64(len(history.Events)) > uint64(^uint32(0)) {
		return errors.New("event count exceeds u32")
	}
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	finalCounts := make([]uint64, len(history.Domains))
	for i, id := range history.FinalSampleIDs {
		if id >= uint64(len(history.Domains)) {
			return fmt.Errorf("sample %d has unknown domain ID %d", i, id)
		}
		domain := history.Domains[id]
		if domain.Disappeared {
			return fmt.Errorf("sample %d refers to disappeared domain %d", i, id)
		}
		if crust.Uint8s[i] != domain.CrustType {
			return fmt.Errorf("sample %d crust type does not match domain %d", i, id)
		}
		finalCounts[id]++
	}
	disappearanceEvents := make([]bool, len(history.Domains))
	lastInitialSample := uint32(0)
	lastRidgeResample, lastRidgeSample := uint32(0), uint32(0)
	seenRidge := false
	for i, domain := range history.Domains {
		if domain.ID != uint64(i) {
			return fmt.Errorf("domain %d has ID %d; IDs must be sequential from zero", i, domain.ID)
		}
		if domain.CrustType > CrustContinental ||
			domain.Origin != CrustDomainOriginInitial && domain.Origin != CrustDomainOriginGapFill ||
			!finite(domain.CreatedAt) || domain.CreatedAt < 0 || domain.CreatedAt > duration ||
			uint64(domain.CreationSample) >= uint64(len(positions)) {
			return fmt.Errorf("domain %d has invalid type, origin, creation time, or creation sample", i)
		}
		switch domain.Origin {
		case CrustDomainOriginInitial:
			if domain.CreatedAt != 0 || domain.CreationResample != CrustDomainInitialResample ||
				seenRidge || i > 0 && domain.CreationSample <= lastInitialSample {
				return fmt.Errorf("initial domain %d has invalid or unordered creation metadata", i)
			}
			lastInitialSample = domain.CreationSample
		case CrustDomainOriginGapFill:
			seenRidge = true
			if domain.CrustType != CrustOceanic || domain.CreationResample >= history.ResamplingCount {
				return fmt.Errorf("gap-fill domain %d has invalid creation resampling index", i)
			}
			if i > 0 && history.Domains[i-1].Origin == CrustDomainOriginGapFill {
				if domain.CreationResample < lastRidgeResample ||
					domain.CreationResample == lastRidgeResample && domain.CreationSample <= lastRidgeSample {
					return fmt.Errorf("gap-fill domain %d is out of deterministic creation order", i)
				}
			}
			lastRidgeResample, lastRidgeSample = domain.CreationResample, domain.CreationSample
		}
		if domain.Disappeared {
			if !finite(domain.DisappearedAt) || domain.DisappearedAt < domain.CreatedAt ||
				domain.DisappearedAt > duration || finalCounts[i] != 0 {
				return fmt.Errorf("domain %d has invalid disappearance metadata", i)
			}
		} else if domain.DisappearedAt != 0 || finalCounts[i] == 0 {
			return fmt.Errorf("domain %d has invalid no-disappearance metadata", i)
		}
	}
	seenTransfer := make(map[uint64]bool)
	var previousTime float64
	for i, event := range history.Events {
		if event.DomainID >= uint64(len(history.Domains)) ||
			!finite(event.Time) || event.Time < 0 || event.Time > duration ||
			i > 0 && event.Time < previousTime {
			return fmt.Errorf("event %d has invalid domain or time", i)
		}
		previousTime = event.Time
		domain := history.Domains[event.DomainID]
		switch event.Type {
		case CrustDomainDisappearance:
			if event.Resampling >= history.ResamplingCount ||
				event.CollisionEvent != CrustDomainNoEvent || event.PlateEvent != CrustDomainNoEvent ||
				!domain.Disappeared || event.Time != domain.DisappearedAt {
				return fmt.Errorf("event %d has invalid disappearance references", i)
			}
			if disappearanceEvents[event.DomainID] {
				return fmt.Errorf("domain %d has repeated disappearance events", event.DomainID)
			}
			disappearanceEvents[event.DomainID] = true
		case CrustDomainCollisionTransfer:
			if event.Resampling != CrustDomainInitialResample ||
				uint64(event.CollisionEvent) >= uint64(len(collisions)) ||
				lineage == nil || uint64(event.PlateEvent) >= uint64(len(lineage.Events)) {
				return fmt.Errorf("event %d has invalid collision-transfer references", i)
			}
			plateEvent := lineage.Events[event.PlateEvent]
			if plateEvent.Type != PlateLineageAccreted ||
				plateEvent.CollisionEvent != event.CollisionEvent ||
				collisions[event.CollisionEvent].Time != event.Time || plateEvent.Time != event.Time {
				return fmt.Errorf("event %d does not match its collision and plate-lineage records", i)
			}
			key := event.DomainID<<32 | uint64(event.PlateEvent)
			if seenTransfer[key] {
				return fmt.Errorf("event %d repeats a domain/plate-event link", i)
			}
			seenTransfer[key] = true
		default:
			return fmt.Errorf("event %d has unknown type %d", i, event.Type)
		}
	}
	for i, domain := range history.Domains {
		if domain.Disappeared != disappearanceEvents[i] {
			return fmt.Errorf("domain %d disappearance flag does not match its event", i)
		}
	}
	return nil
}
