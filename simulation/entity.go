// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee/simulation/internal/cerrs"
)

// Sentinel errors of the entity and relation store.
const (
	// ErrInvalidEntity means an entity has an empty kind or invalid field.
	ErrInvalidEntity = cerrs.Error("simulation: invalid entity")
	// ErrInvalidRelation means a relation has an empty kind or a bad strength.
	ErrInvalidRelation = cerrs.Error("simulation: invalid relation")
)

// Standard entity kinds. Kinds are an open string vocabulary; these are the
// conventions the slice uses.
const (
	EntitySettlement  = "settlement"
	EntityPerson      = "person"
	EntityPeople      = "people"
	EntityPolity      = "polity"
	EntityInstitution = "institution"
	EntityOffice      = "office"
)

// Standard relation kinds. Relation kinds are an open string vocabulary; these
// are the conventions the slice uses.
const (
	// RelationMemberOf points from a member to a group (a people, a
	// congregation, a guild, a polity). It does not imply territory.
	RelationMemberOf = "member_of"
	// RelationSubjectOf points from a subject (a person, a polity) to the
	// polity or institution it owes allegiance to.
	RelationSubjectOf = "subject_of"
	// RelationControls points from a polity or institution to a place or
	// settlement it controls. It is optional for a polity and is not
	// exclusive: several entities may control or claim the same place.
	RelationControls = "controls"
	// RelationClaims points from a polity or institution to a place it
	// claims without controlling.
	RelationClaims = "claims"
	// RelationMeetsAt points from a group or institution to a place where it
	// meets. It confers no territorial control.
	RelationMeetsAt = "meets_at"
	// RelationHoldsOffice points from a person to the office they hold.
	RelationHoldsOffice = "holds_office"
	// RelationOfficeOf points from an office to the institution it serves.
	RelationOfficeOf = "office_of"
	// RelationLocatedAt points from an institution to the settlement (or place
	// entity) where it is located.
	RelationLocatedAt = "located_at"
)

// Entity is a thing with a stable identity: a settlement, person, people,
// polity, institution, or any other named actor.
//
// Entities are not tied to substrate cells. A people or polity may have no
// territorial relations at all, and a place may have several entities related
// to it at once.
type Entity struct {
	// ID is unique in the engine's branch. Settlements use their settlement
	// ID; generated entities are "entity-%04d".
	ID string `json:"id"`
	// Kind is the entity's open-vocabulary kind, such as "settlement",
	// "person", "people", "polity", or "institution".
	Kind string `json:"kind"`
	// Name is an optional display name.
	Name string `json:"name,omitempty"`
	// Created is when the entity came into being.
	Created Time `json:"created_days"`
	// Attributes are optional stable name/value data.
	Attributes map[string]string `json:"attributes,omitempty"`
}

func (en Entity) clone() Entity {
	c := en
	if en.Attributes != nil {
		c.Attributes = make(map[string]string, len(en.Attributes))
		for k, v := range en.Attributes {
			c.Attributes[k] = v
		}
	}
	return c
}

// Relation is a typed, time-scoped edge between two entities. It is the only
// way the simulation represents membership, allegiance, authority, or
// territorial control; none of these are fields on an entity.
//
// A relation holds from Since (inclusive) until Until (exclusive). Until 0
// means it still holds. Membership history is therefore carried by the
// relation's own interval, not by snapshots: several relations of the same
// kind between the same entities may exist in sequence, and ended relations
// stay in the artifact and journal.
type Relation struct {
	// ID is unique in the engine's branch, "relation-%04d".
	ID string `json:"id"`
	// Kind is the relation kind, such as "member_of", "subject_of",
	// "controls", "claims", or "meets_at".
	Kind string `json:"kind"`
	// From is the source entity ID.
	From string `json:"from"`
	// To is the target entity ID.
	To string `json:"to"`
	// Since is when the relation began.
	Since Time `json:"from_days"`
	// Until is when it ended; 0 means it still holds.
	Until Time `json:"to_days,omitempty"`
	// Strength is from 0 to 1: how strong the claim, tie, or obligation is.
	Strength float64 `json:"strength"`
	// Attributes are optional stable name/value data.
	Attributes map[string]string `json:"attributes,omitempty"`
}

// ActiveAt reports whether r holds at time t: r.Since <= t and either r.Until
// is 0 or t < r.Until.
func (r Relation) ActiveAt(t Time) bool {
	return r.Since <= t && (r.Until == 0 || t < r.Until)
}

func (r Relation) clone() Relation {
	c := r
	if r.Attributes != nil {
		c.Attributes = make(map[string]string, len(r.Attributes))
		for k, v := range r.Attributes {
			c.Attributes[k] = v
		}
	}
	return c
}

// Entities returns a deep copy of all entities, in creation order.
func (e *Engine) Entities() []Entity {
	out := make([]Entity, len(e.entities))
	for i, en := range e.entities {
		out[i] = en.clone()
	}
	return out
}

// Entity returns a copy of one entity by ID.
func (e *Engine) Entity(id string) (Entity, bool) {
	en, ok := e.entityByID(id)
	if !ok {
		return Entity{}, false
	}
	return en.clone(), true
}

// entityByID returns a copy of one entity by ID, scanning in creation order.
func (e *Engine) entityByID(id string) (Entity, bool) {
	for _, en := range e.entities {
		if en.ID == id {
			return en, true
		}
	}
	return Entity{}, false
}

// Relations returns a deep copy of all relations, in creation order.
func (e *Engine) Relations() []Relation {
	out := make([]Relation, len(e.relations))
	for i, r := range e.relations {
		out[i] = r.clone()
	}
	return out
}

// RelationsFrom returns every relation whose source is id, active or ended,
// in creation order.
func (e *Engine) RelationsFrom(id string) []Relation {
	out := []Relation{}
	for _, r := range e.relations {
		if r.From == id {
			out = append(out, r.clone())
		}
	}
	return out
}

// RelationsTo returns every relation whose target is id, active or ended, in
// creation order.
func (e *Engine) RelationsTo(id string) []Relation {
	out := []Relation{}
	for _, r := range e.relations {
		if r.To == id {
			out = append(out, r.clone())
		}
	}
	return out
}

// RelationQuery filters relations.
//
// It keeps only relations that held at AsOf, so it returns the relations in
// force at a moment, not the full history; use Relations, RelationsFrom, or
// RelationsTo for the history.
type RelationQuery struct {
	// Kind, if not empty, matches the relation kind.
	Kind string `json:"kind,omitempty"`
	// From, if not empty, matches the source entity ID.
	From string `json:"from,omitempty"`
	// To, if not empty, matches the target entity ID.
	To string `json:"to,omitempty"`
	// AsOf keeps only relations that held at this time (FromDays <= AsOf and
	// ToDays is 0 or AsOf < ToDays). 0 means the engine's current time.
	AsOf Time `json:"as_of_days,omitempty"`
}

// QueryRelations returns the relations matching q that were active at q.AsOf
// (or now when AsOf is 0), in creation order. It is a pure read.
func (e *Engine) QueryRelations(q RelationQuery) []Relation {
	asOf := q.AsOf
	if asOf <= 0 {
		asOf = e.now
	}
	out := []Relation{}
	for _, r := range e.relations {
		if q.Kind != "" && r.Kind != q.Kind {
			continue
		}
		if q.From != "" && r.From != q.From {
			continue
		}
		if q.To != "" && r.To != q.To {
			continue
		}
		if !r.ActiveAt(asOf) {
			continue
		}
		out = append(out, r.clone())
	}
	return out
}

// AuthoritiesAt returns the active relations of kind "controls" or "claims"
// whose target is placeID, at asOf (0 means now), in creation order. It is
// the query for overlapping and nested authority at a place.
func (e *Engine) AuthoritiesAt(placeID string, asOf Time) []Relation {
	if asOf <= 0 {
		asOf = e.now
	}
	out := []Relation{}
	for _, r := range e.relations {
		if r.To != placeID {
			continue
		}
		if r.Kind != RelationControls && r.Kind != RelationClaims {
			continue
		}
		if !r.ActiveAt(asOf) {
			continue
		}
		out = append(out, r.clone())
	}
	return out
}

// AddEntity creates a new entity of the given kind and name, journals it, and
// returns it. The ID is "entity-%04d".
//
// The kind must not be empty. The entity starts at the current time.
func (e *Engine) AddEntity(kind, name string) (Entity, error) {
	if kind == "" {
		return Entity{}, fmt.Errorf("%w: kind must not be empty", ErrInvalidEntity)
	}
	e.nextEntity++
	en := Entity{
		ID:      fmt.Sprintf("entity-%04d", e.nextEntity),
		Kind:    kind,
		Name:    name,
		Created: e.now,
	}
	e.entities = append(e.entities, en)
	e.emit(Event{
		Time:       e.now,
		Type:       EventEntityAdded,
		Subjects:   []string{en.ID},
		Reason:     "GM added an entity",
		Importance: 0.1,
		Recorded:   false,
		Evidence:   Observed,
		Detail: map[string]string{
			"kind": kind,
			"name": name,
		},
	})
	return en.clone(), nil
}

// AddRelation creates a relation from one entity to another, journals it, and
// returns it. The ID is "relation-%04d".
//
// The kind must not be empty, both entities must exist, and strength must be
// finite and between 0 and 1. The relation starts at the current time and has
// Until 0 (still holding).
func (e *Engine) AddRelation(kind, from, to string, strength float64) (Relation, error) {
	if kind == "" {
		return Relation{}, fmt.Errorf("%w: kind must not be empty", ErrInvalidRelation)
	}
	if math.IsNaN(strength) || math.IsInf(strength, 0) || strength < 0 || strength > 1 {
		return Relation{}, fmt.Errorf("%w: strength must be between 0 and 1: %v", ErrInvalidRelation, strength)
	}
	if _, ok := e.Entity(from); !ok {
		return Relation{}, fmt.Errorf("%w: from entity %q", ErrNotFound, from)
	}
	if _, ok := e.Entity(to); !ok {
		return Relation{}, fmt.Errorf("%w: to entity %q", ErrNotFound, to)
	}
	e.nextRelation++
	r := Relation{
		ID:       fmt.Sprintf("relation-%04d", e.nextRelation),
		Kind:     kind,
		From:     from,
		To:       to,
		Since:    e.now,
		Strength: strength,
	}
	e.relations = append(e.relations, r)
	e.emit(Event{
		Time:       e.now,
		Type:       EventRelationAdded,
		Subjects:   []string{from, to},
		Reason:     "GM added a relation",
		Importance: 0.1,
		Recorded:   false,
		Evidence:   Observed,
		Detail: map[string]string{
			"kind":     kind,
			"from":     from,
			"to":       to,
			"strength": fmt.Sprintf("%.6f", strength),
		},
	})
	return r.clone(), nil
}

// EndRelation ends an active relation at the current time.
//
// It returns an error wrapping ErrNotFound for an unknown relation and
// ErrInvalidRelation if the relation has already ended.
func (e *Engine) EndRelation(id string) (Relation, error) {
	idx := -1
	for i := range e.relations {
		if e.relations[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Relation{}, fmt.Errorf("%w: relation %q", ErrNotFound, id)
	}
	r := &e.relations[idx]
	if r.Until != 0 {
		return Relation{}, fmt.Errorf("%w: relation %q already ended at day %d", ErrInvalidRelation, id, r.Until)
	}
	r.Until = e.now
	e.emit(Event{
		Time:       e.now,
		Type:       EventRelationEnded,
		Subjects:   []string{r.From, r.To},
		Before:     []Field{{Name: "to_days", Value: 0}},
		After:      []Field{{Name: "to_days", Value: float64(r.Until)}},
		Reason:     "GM ended a relation",
		Importance: 0.1,
		Recorded:   false,
		Evidence:   Observed,
		Detail: map[string]string{
			"relation": id,
			"kind":     r.Kind,
			"from":     r.From,
			"to":       r.To,
		},
	})
	return r.clone(), nil
}
