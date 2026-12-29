// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import "github.com/mattrcole/yaee/simulation/internal/cerrs"

// ErrEventNotFound is returned when a query names an event that is not in the
// journal.
const ErrEventNotFound = cerrs.Error("simulation: event not found")

// EventID identifies one event in a simulation journal. IDs are of the form
// "evt-000001" and increase by one within a branch.
type EventID string

// EventType names the kind of state change an Event records.
type EventType string

// The event types of the slice.
const (
	EventSettlementFounded   EventType = "settlement_founded"
	EventOverhunting         EventType = "overhunting"
	EventDeforestation       EventType = "deforestation"
	EventPoorHarvest         EventType = "poor_harvest"
	EventFamine              EventType = "famine"
	EventScarcity            EventType = "scarcity"
	EventMigration           EventType = "migration"
	EventRaid                EventType = "raid"
	EventSettlementAbandoned EventType = "settlement_abandoned"
	EventCensus              EventType = "census"
	EventPatchMaterialized   EventType = "patch_materialized"
	EventEstimateRevised     EventType = "estimate_revised"
	EventOverrideApplied     EventType = "override_applied"
	EventBranchCreated       EventType = "branch_created"
	EventEntityAdded         EventType = "entity_added"
	EventRelationAdded       EventType = "relation_added"
	EventRelationEnded       EventType = "relation_ended"
	EventBeliefSet           EventType = "belief_set"
	EventBeliefForgotten     EventType = "belief_forgotten"
	EventTellingSent         EventType = "telling_sent"
	EventTellingArrived      EventType = "telling_arrived"
	EventRecordAdded         EventType = "record_added"
)

// Evidence labels how a statement or event was established.
type Evidence string

// The evidence vocabulary.
const (
	Observed     Evidence = "observed"
	Corroborated Evidence = "corroborated"
	Derived      Evidence = "derived"
	Heuristic    Evidence = "heuristic"
	Uncertain    Evidence = "uncertain"
)

// Field is one named numeric value of state, used in an event's before and
// after slices.
type Field struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

// Event is one immutable entry in the journal. The journal is the truth
// layer; records and beliefs are projections of it.
type Event struct {
	// ID is the event's stable identifier within its branch.
	ID EventID `json:"id"`
	// Branch is the branch on which the event was written.
	Branch string `json:"branch"`
	// Seq is the event's 1-based position in the branch's journal.
	Seq uint64 `json:"sequence"`
	// Time is when the event happened, in days since the start.
	Time Time `json:"time_days"`
	// Type names the kind of state change.
	Type EventType `json:"type"`
	// Subjects are the entities affected, in a fixed order.
	Subjects []string `json:"subjects,omitempty"`
	// Author is the entity ID of the chronicle institution that recorded the
	// event, or empty when the event was not recorded by a chronicle.
	Author string `json:"author,omitempty"`
	// Before holds the changed fields before the event.
	Before []Field `json:"before,omitempty"`
	// After holds the changed fields after the event.
	After []Field `json:"after,omitempty"`
	// Cause is the event that directly caused this one, or empty.
	Cause EventID `json:"cause,omitempty"`
	// Contributors are enabling events, in journal order.
	Contributors []EventID `json:"contributors,omitempty"`
	// Reason says why the mechanism or actor did this.
	Reason string `json:"reason,omitempty"`
	// Importance is 0 to 1, captured when the event happens, not inferred
	// later.
	Importance float64 `json:"importance"`
	// Recorded says whether the event entered a durable in-world record at
	// the time it happened.
	Recorded bool `json:"recorded"`
	// Evidence labels how the event was established.
	Evidence Evidence `json:"evidence"`
	// Detail holds stable name/value pairs, such as the settlement name.
	Detail map[string]string `json:"detail,omitempty"`
}

// fieldValue returns the value of the named field in a field slice, and
// whether it was present.
func fieldValue(fields []Field, name string) (float64, bool) {
	for _, f := range fields {
		if f.Name == name {
			return f.Value, true
		}
	}
	return 0, false
}

// cloneEvent returns a deep copy of e, so a caller cannot mutate the journal.
func cloneEvent(e Event) Event {
	c := e
	if e.Subjects != nil {
		c.Subjects = append([]string(nil), e.Subjects...)
	}
	if e.Before != nil {
		c.Before = append([]Field(nil), e.Before...)
	}
	if e.After != nil {
		c.After = append([]Field(nil), e.After...)
	}
	if e.Contributors != nil {
		c.Contributors = append([]EventID(nil), e.Contributors...)
	}
	if e.Detail != nil {
		c.Detail = make(map[string]string, len(e.Detail))
		for k, v := range e.Detail {
			c.Detail[k] = v
		}
	}
	return c
}
