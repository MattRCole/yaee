// SPDX-License-Identifier: AGPL-3.0-or-later

// Package simulation runs the history and society layer over a yaee world.
//
// A simulation reads a static substrate from a yaee world, founds settlements,
// advances them with seeded deterministic mechanisms, and journals what
// happened. The journal is the truth layer. Records and beliefs are pure
// projections of it, and queries never change state.
//
// This first slice is subsistence: settlements on habitable substrate cells
// carry food, water, and fuel stocks in person-years (Resources, in fixed
// order food, water, fuel), grow toward their carrying capacity scaled by
// NeedSatisfaction (the least resource satisfaction of the step), and journal
// scarcity when a resource's available supply falls below demand. A seeded
// annual harvest can fail, a failed harvest can cause a famine, water or fuel
// scarcity kills a share proportional to ScarcityMortality, and loss of life
// can abandon a settlement. Every settlement gets a society chain at founding:
// a council institution, a speaker office, and a speaker person. A seeded
// founding draw decides whether it is literate: a literate settlement also gets
// a chronicle institution, a keeper office, and a keeper person, which hold
// its census and records. Settlements without an active chronicle chain hold
// mythic beliefs instead. A GM can override state and fork the history with
// Branch, and can Materialize a settlement into households to exercise the
// refinement contract.
//
// Mechanisms are registered in the package and run in phase order each step
// (Mechanisms reports them); see docs/mechanism-contract.md. Entities and
// typed, time-scoped relations (AddEntity, AddRelation, EndRelation, Entities,
// Relations, QueryRelations, AuthoritiesAt) are independent of territory, so a
// people or polity may have no territory, a place may have overlapping
// authorities, and authority can be queried at any past time; see
// docs/entity-contract.md.
//
// Beliefs are first-class state (Beliefs, Belief, QueryBeliefs, SetBelief) and
// aggregate multiple reports into Numeric, Uncertainty, and Confidence with
// accounts; see docs/query-contract.md. News of a famine travels over a
// derived overland transport graph as Tellings (TravelEdges, Tellings,
// QueryTellings, Tell), arrives no earlier than its travel time, and appends
// an account to a receiver's belief; see docs/information-contract.md.
//
// Durable records (Records, QueryRecords, AddRecord) are first-class state
// distinct from truth and belief; see docs/records-contract.md.
//
// The substrate reads hydrology from erosion's drainage_area, receiver,
// lake_depth, and filled_elevation attributes: NewRiverMap derives the
// sample-level river network and NewLakeMap the sample-level lake/basin map,
// and each substrate cell carries land, river, and lake sample counts, river
// and lake shares, maximum drainage area, maximum lake depth, and a freshwater
// factor used for settlement suitability and capacity; see
// docs/rivers-contract.md and docs/lakes-contract.md.
//
// Each substrate cell also carries a biome derived from its climate, and
// flora (vegetation productivity) and fauna (wild animal resource density),
// both in [0, 1]. Optional flora and fauna attributes override the derived
// values; carrying capacity is driven by both flora and fauna alongside
// suitability. See docs/ecology-contract.md.
//
// Each settlement carries dynamic Game and Forest densities in [0, 1],
// founded at its cell's fauna and flora. The ecology mechanism (phase 5, before
// subsistence) regenerates them toward the cell's carrying densities and
// harvests them by population pressure; a transition below DepletionThreshold
// of carrying density journals overhunting or deforestation. Game adds wild
// food production, Forest sets fuel production, and both scale the effective
// carrying capacity used for growth. See docs/ecology-dynamics-contract.md.
//
// The migration mechanism (phase 25, after census and before conflict and
// settlement-fate) moves people from a scarce settlement to a one-hop transport
// neighbour with spare capacity and higher need satisfaction, and lets a
// satisfied settlement above SatellitePressure of its effective capacity found
// a satellite on the nearest unoccupied suitable cell within SatelliteRadiusKm.
// Each settlement records the most recent scarcity event in LastScarcity. See
// docs/migration-contract.md.
//
// The conflict mechanism (phase 27, stream 8) lets a scarce settlement raid a
// one-hop transport neighbour with more food, killing people on both sides and
// transferring food; it journals a raid event. Recorded events carry the
// chronicle institution as their Author, and automatic records use it when set.
// See docs/society-contract.md.
//
// Continuous state changes (growth, stocks, ecology, belief decay) are
// recorded as Change receipts with mechanism, subject, before/after fields,
// emitted events, and reason; Changes and QueryChanges read them. Multi-cause
// events list same-step enabling events in Event.Contributors. Telling-derived
// beliefs decay in the belief-decay mechanism and are forgotten below the
// confidence floor. See docs/audit-contract.md and docs/design-principles.md.
//
// Start from DefaultConfig and a world produced by yaee:
//
//	cfg := simulation.DefaultConfig()
//	cfg.Seed = 42
//	eng, err := simulation.New(world, cfg)
//	err = eng.Advance(ctx, 100)
//	res, err := eng.Query(simulation.FactQuery{
//		View: simulation.ViewTruth, Property: simulation.PropertyPopulation,
//	})
//
// The architecture, contracts, and data formats are documented in README.md
// and docs/.
package simulation
