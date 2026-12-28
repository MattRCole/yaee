// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/mattrcole/yaee/simulation/internal/cerrs"
)

// ErrInvalidTelling means a GM telling has bad arguments.
const ErrInvalidTelling = cerrs.Error("simulation: invalid telling")

// Transport and telling constants.
const (
	// TransportChannelOverland is the only transport channel in slice 1:
	// a direct great-circle path between neighbouring settlements at
	// Config.TravelSpeedKmPerDay.
	TransportChannelOverland = "overland"

	// tellingOriginConfidence is the confidence of a telling when its origin
	// settlement first sends it.
	tellingOriginConfidence = 0.8

	// minRelayConfidence is the least confidence with which a telling is
	// relayed further.
	minRelayConfidence = 0.1

	// tellingEventImportance is the importance of telling_sent events.
	tellingSentImportance = 0.2
	// tellingArrivedImportance is the importance of telling_arrived events.
	tellingArrivedImportance = 0.25
)

// TravelEdge is one directed edge of the overland transport graph. The graph
// is built from the settlements' positions: each settlement is joined to its
// Config.TravelNeighbors nearest other settlements, and both directions are
// stored.
//
// Slice 1 has no roads, rivers, sea lanes, or telegraphs, so every edge is the
// "overland" channel at one speed. Later channels add edges or shorten travel
// time without changing the telling model.
type TravelEdge struct {
	From       string  `json:"from"`
	To         string  `json:"to"`
	DistanceKm float64 `json:"distance_km"`
	TravelDays int     `json:"travel_days"`
}

// Telling is one piece of information travelling from one settlement to
// another. It is first-class state: an undelivered telling is kept in the
// artifact and continues after a load or branch.
type Telling struct {
	// ID is unique in the branch, "telling-%04d".
	ID string `json:"id"`
	// Origin is the event that started the telling, if any.
	Origin EventID `json:"origin_event,omitempty"`
	// From and To are the sending and receiving settlement IDs.
	From string `json:"from"`
	To   string `json:"to"`
	// Proposition and Label are what is asserted, in the form of a belief.
	Proposition string  `json:"proposition"`
	Label       string  `json:"label,omitempty"`
	Numeric     float64 `json:"numeric,omitempty"`
	// Confidence is the confidence carried by this hop, 0 to 1.
	Confidence float64 `json:"confidence"`
	// Channel is the transport channel: "overland" in slice 1.
	Channel string `json:"channel"`
	// Hops is the number of graph edges traversed to reach To, starting at 1.
	Hops int `json:"hops"`
	// Sent and Arrives are the day the telling left From and the earliest day
	// it can be delivered at To.
	Sent    Time `json:"sent_days"`
	Arrives Time `json:"arrives_days"`
	// Delivered is true once the arriving mechanism has processed it.
	Delivered bool `json:"delivered"`
	// SentEvent and ArrivedEvent are the journal events for this hop.
	SentEvent    EventID `json:"sent_event,omitempty"`
	ArrivedEvent EventID `json:"arrived_event,omitempty"`
}

func (t Telling) clone() Telling { return t }

// TravelEdges returns a copy of the directed transport graph in deterministic
// order: by sending settlement, then receiving settlement.
func (e *Engine) TravelEdges() []TravelEdge {
	return append([]TravelEdge(nil), e.travel...)
}

// Tellings returns a copy of every telling, delivered or in transit, in
// creation order.
func (e *Engine) Tellings() []Telling {
	out := make([]Telling, len(e.tellings))
	copy(out, e.tellings)
	return out
}

// TellingQuery filters tellings.
type TellingQuery struct {
	// From, if not empty, matches the sending settlement ID.
	From string `json:"from,omitempty"`
	// To, if not empty, matches the receiving settlement ID.
	To string `json:"to,omitempty"`
	// Proposition, if not empty, matches what the telling asserts.
	Proposition string `json:"proposition,omitempty"`
	// SentBy keeps only tellings sent at or before this day. 0 means the
	// engine's current time.
	SentBy Time `json:"sent_by_days,omitempty"`
	// ArrivedBy, if greater than 0, keeps only tellings that arrived at or
	// before this day (and are marked delivered).
	ArrivedBy Time `json:"arrived_by_days,omitempty"`
}

// QueryTellings returns the tellings matching q, in creation order.
func (e *Engine) QueryTellings(q TellingQuery) []Telling {
	by := q.SentBy
	if by <= 0 {
		by = e.now
	}
	out := []Telling{}
	for _, t := range e.tellings {
		if q.From != "" && t.From != q.From {
			continue
		}
		if q.To != "" && t.To != q.To {
			continue
		}
		if q.Proposition != "" && t.Proposition != q.Proposition {
			continue
		}
		if t.Sent > by {
			continue
		}
		if q.ArrivedBy > 0 && (!t.Delivered || t.Arrives > q.ArrivedBy) {
			continue
		}
		out = append(out, t.clone())
	}
	return out
}

// buildTravelGraph builds the directed overland graph from the settlements'
// positions. Each settlement is joined to its Config.TravelNeighbors nearest
// other settlements; both directions of each such edge are stored. Ties are
// broken by settlement order. The cost is O(S²) in the number of settlements.
func buildTravelGraph(settlements []Settlement, radiusKm float64, cfg Config) []TravelEdge {
	n := len(settlements)
	if n < 2 || cfg.TravelNeighbors <= 0 {
		return []TravelEdge{}
	}
	type pair struct{ a, b int }
	edges := make(map[pair]bool)
	positions := make([][3]float64, n)
	for i, s := range settlements {
		positions[i] = latLonVec(s.Lat, s.Lon)
	}
	k := min(cfg.TravelNeighbors, n-1)
	type candidate struct {
		j    int
		dist float64
	}
	for i := 0; i < n; i++ {
		cands := make([]candidate, 0, n-1)
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			cands = append(cands, candidate{j: j, dist: greatCircleKm(positions[i], positions[j], radiusKm)})
		}
		slices.SortFunc(cands, func(a, b candidate) int {
			if d := cmp.Compare(a.dist, b.dist); d != 0 {
				return d
			}
			return cmp.Compare(a.j, b.j)
		})
		for _, c := range cands[:k] {
			a, b := i, c.j
			if a > b {
				a, b = b, a
			}
			edges[pair{a, b}] = true
		}
	}
	// Sort undirected pairs by settlement order.
	pairs := make([]pair, 0, len(edges))
	for p := range edges {
		pairs = append(pairs, p)
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		if d := cmp.Compare(a.a, b.a); d != 0 {
			return d
		}
		return cmp.Compare(a.b, b.b)
	})
	out := make([]TravelEdge, 0, 2*len(pairs))
	for _, p := range pairs {
		dist := greatCircleKm(positions[p.a], positions[p.b], radiusKm)
		days := int(math.Ceil(dist / cfg.TravelSpeedKmPerDay))
		if days < 1 {
			days = 1
		}
		out = append(out,
			TravelEdge{From: settlements[p.a].ID, To: settlements[p.b].ID, DistanceKm: dist, TravelDays: days},
			TravelEdge{From: settlements[p.b].ID, To: settlements[p.a].ID, DistanceKm: dist, TravelDays: days},
		)
	}
	slices.SortFunc(out, func(a, b TravelEdge) int {
		if d := cmp.Compare(a.From, b.From); d != 0 {
			return d
		}
		return cmp.Compare(a.To, b.To)
	})
	return out
}

// Tell creates first-hop tellings from a settlement to each of its transport
// neighbours, carrying the given proposition/label/numeric/confidence, and
// journals a telling_sent event for each. It returns the created tellings.
func (e *Engine) Tell(from, proposition, label string, numeric, confidence float64) ([]Telling, error) {
	if _, ok := e.Settlement(from); !ok {
		return nil, fmt.Errorf("%w: settlement %q", ErrNotFound, from)
	}
	if proposition == "" {
		return nil, fmt.Errorf("%w: proposition must not be empty", ErrInvalidTelling)
	}
	if math.IsNaN(numeric) || math.IsInf(numeric, 0) {
		return nil, fmt.Errorf("%w: numeric must be finite: %v", ErrInvalidTelling, numeric)
	}
	if math.IsNaN(confidence) || math.IsInf(confidence, 0) || confidence < 0 || confidence > 1 {
		return nil, fmt.Errorf("%w: confidence must be between 0 and 1: %v", ErrInvalidTelling, confidence)
	}
	out := []Telling{}
	for _, to := range e.neighborsOf(from) {
		if tl, ok := e.sendTelling(from, to, "", "", proposition, label, numeric, confidence, 1, e.now); ok {
			out = append(out, tl)
		}
	}
	return out, nil
}

// travelEdge returns the directed edge from one settlement to another.
func (e *Engine) travelEdge(from, to string) (TravelEdge, bool) {
	for _, edge := range e.travel {
		if edge.From == from && edge.To == to {
			return edge, true
		}
	}
	return TravelEdge{}, false
}

// neighborsOf returns the settlements reachable by one transport edge from
// id, in deterministic order.
func (e *Engine) neighborsOf(id string) []string {
	var out []string
	for _, edge := range e.travel {
		if edge.From == id {
			out = append(out, edge.To)
		}
	}
	return out
}

// sendTelling creates one hop of a telling from one settlement to an adjacent
// one, journals telling_sent, and appends the telling. It returns the telling
// and true, or false when there is no edge or the confidence is below
// minRelayConfidence.
//
// origin is the event that started the telling (the famine, or empty for a GM
// telling), cause is the event that triggered this hop (the famine for a first
// hop, the previous telling_arrived for a relay), proposition is what it
// asserts, and sent is the day it leaves.
//
// When relaying (hops >= 2), the numeric value drifts by
// max(0, numeric * exp(TellingDrift * z)) with z from streamTellingDrift keyed
// by the new telling's sequence number and hop count.
func (e *Engine) sendTelling(from, to string, origin, cause EventID, proposition, label string, numeric, confidence float64, hops int, sent Time) (Telling, bool) {
	if proposition == "" || confidence < minRelayConfidence {
		return Telling{}, false
	}
	edge, ok := e.travelEdge(from, to)
	if !ok {
		return Telling{}, false
	}
	e.nextTelling++
	seq := e.nextTelling
	driftedNumeric := numeric
	if hops >= 2 {
		z := newStream(e.cfg.Seed, streamTellingDrift, uint64(seq), uint64(hops)).NormFloat64()
		driftedNumeric = math.Max(0, numeric*math.Exp(e.cfg.TellingDrift*z))
	}
	arrives := sent + Time(edge.TravelDays)
	t := Telling{
		ID:          fmt.Sprintf("telling-%04d", seq),
		Origin:      origin,
		From:        from,
		To:          to,
		Proposition: proposition,
		Label:       label,
		Numeric:     driftedNumeric,
		Confidence:  confidence,
		Channel:     TransportChannelOverland,
		Hops:        hops,
		Sent:        sent,
		Arrives:     arrives,
	}
	sentEvent := e.emit(Event{
		Time:       sent,
		Type:       EventTellingSent,
		Subjects:   []string{from, to},
		After:      []Field{{Name: "confidence", Value: confidence}, {Name: "arrives_days", Value: float64(arrives)}},
		Cause:      cause,
		Reason:     "news was sent to a neighbouring settlement",
		Importance: tellingSentImportance,
		Recorded:   false,
		Evidence:   Derived,
		Detail: map[string]string{
			"telling":     t.ID,
			"from":        from,
			"to":          to,
			"channel":     t.Channel,
			"distance_km": fmt.Sprintf("%.3f", edge.DistanceKm),
			"travel_days": fmt.Sprintf("%d", edge.TravelDays),
			"hops":        fmt.Sprintf("%d", hops),
			"proposition": t.Proposition,
			"label":       t.Label,
			"numeric":     fmt.Sprintf("%.6f", driftedNumeric),
		},
	})
	t.SentEvent = sentEvent
	e.tellings = append(e.tellings, t)
	return t.clone(), true
}
