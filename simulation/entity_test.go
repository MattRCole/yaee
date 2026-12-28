// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestSettlementEntitiesExistAtFounding(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range eng.Settlements() {
		en, ok := eng.Entity(s.ID)
		if !ok {
			t.Fatalf("settlement %s has no entity", s.ID)
		}
		if en.Kind != EntitySettlement || en.Name != s.Name || en.Created != 0 {
			t.Fatalf("settlement entity = %+v, want kind %q name %q at 0", en, EntitySettlement, s.Name)
		}
	}
	if len(eng.Entities()) != len(eng.Settlements()) {
		t.Fatalf("%d entities for %d settlements", len(eng.Entities()), len(eng.Settlements()))
	}
	if len(eng.Relations()) != 0 {
		t.Fatalf("new engine has %d relations, want 0", len(eng.Relations()))
	}
}

func TestNonTerritorialAndOverlappingEntities(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	place := eng.Settlements()[0].ID

	kingdom, err := eng.AddEntity(EntityPolity, "Kingdom")
	if err != nil {
		t.Fatal(err)
	}
	duchy, err := eng.AddEntity(EntityPolity, "Duchy")
	if err != nil {
		t.Fatal(err)
	}
	people, err := eng.AddEntity(EntityPeople, "Diaspora")
	if err != nil {
		t.Fatal(err)
	}
	person, err := eng.AddEntity(EntityPerson, "A wanderer")
	if err != nil {
		t.Fatal(err)
	}
	guild, err := eng.AddEntity(EntityInstitution, "Free Masons")
	if err != nil {
		t.Fatal(err)
	}

	// Overlapping territorial authority: both the kingdom and the duchy
	// control the same settlement.
	if _, err := eng.AddRelation(RelationControls, kingdom.ID, place, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.AddRelation(RelationControls, duchy.ID, place, 0.8); err != nil {
		t.Fatal(err)
	}
	// The duchy is nested inside the kingdom.
	if _, err := eng.AddRelation(RelationSubjectOf, duchy.ID, kingdom.ID, 1); err != nil {
		t.Fatal(err)
	}
	// A person belongs to a non-territorial people and is subject to the
	// kingdom.
	if _, err := eng.AddRelation(RelationMemberOf, person.ID, people.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.AddRelation(RelationSubjectOf, person.ID, kingdom.ID, 1); err != nil {
		t.Fatal(err)
	}
	// A fraternity meets in the settlement but controls nothing.
	if _, err := eng.AddRelation(RelationMeetsAt, guild.ID, place, 1); err != nil {
		t.Fatal(err)
	}

	// Overlapping control at one place.
	authorities := eng.RelationsTo(place)
	controlCount := 0
	for _, r := range authorities {
		if r.Kind == RelationControls {
			controlCount++
		}
	}
	if controlCount != 2 {
		t.Fatalf("%d controls relations at %s, want 2 (kingdom and duchy)", controlCount, place)
	}

	// The people and the guild have no territorial control.
	for _, id := range []string{people.ID, guild.ID} {
		for _, r := range eng.RelationsFrom(id) {
			if r.Kind == RelationControls || r.Kind == RelationClaims {
				t.Fatalf("non-territorial entity %s has a territorial relation: %+v", id, r)
			}
		}
	}

	// The person is in two overlapping groups at once.
	personRelations := eng.RelationsFrom(person.ID)
	kindTo := map[string]string{}
	for _, r := range personRelations {
		kindTo[r.Kind] = r.To
	}
	if kindTo[RelationMemberOf] != people.ID || kindTo[RelationSubjectOf] != kingdom.ID {
		t.Fatalf("person relations = %v, want member_of %s and subject_of %s", kindTo, people.ID, kingdom.ID)
	}

	// Nested polity: the duchy is a subject of the kingdom.
	duchyRelations := eng.RelationsFrom(duchy.ID)
	foundNested := false
	for _, r := range duchyRelations {
		if r.Kind == RelationSubjectOf && r.To == kingdom.ID {
			foundNested = true
		}
	}
	if !foundNested {
		t.Fatalf("duchy relations = %+v, want subject_of %s", duchyRelations, kingdom.ID)
	}

	// Entity and relation additions are journaled and not in-world records.
	events := eng.Events()
	for _, ev := range events[len(events)-7:] {
		if ev.Type != EventEntityAdded && ev.Type != EventRelationAdded {
			t.Fatalf("unexpected event %+v", ev)
		}
		if ev.Recorded {
			t.Fatalf("GM structural event %s is marked recorded", ev.ID)
		}
		if ev.Importance != 0.1 {
			t.Fatalf("GM structural event %s has importance %v, want 0.1", ev.ID, ev.Importance)
		}
	}

	// Round-trip keeps entities and relations.
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != len(eng.Entities()) || len(loaded.Relations()) != len(eng.Relations()) {
		t.Fatalf("loaded %d entities and %d relations, want %d and %d",
			len(loaded.Entities()), len(loaded.Relations()), len(eng.Entities()), len(eng.Relations()))
	}
	if len(loaded.RelationsTo(place)) != len(eng.RelationsTo(place)) {
		t.Fatal("relations did not survive the artifact round trip")
	}

	// A branch keeps the entities and relations and its additions do not
	// leak into the parent.
	branch, err := eng.Branch("what-if")
	if err != nil {
		t.Fatal(err)
	}
	extra, err := branch.AddEntity(EntityPolity, "Rebel League")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := eng.Entity(extra.ID); ok {
		t.Fatal("an entity added on the branch appeared in the parent")
	}
	if _, ok := branch.Entity(extra.ID); !ok {
		t.Fatal("an entity added on the branch is missing from it")
	}
	if len(branch.Entities()) != len(eng.Entities())+1 {
		t.Fatalf("branch has %d entities, want %d", len(branch.Entities()), len(eng.Entities())+1)
	}
}

func TestEntityAndRelationValidation(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.AddEntity("", "nameless"); !errors.Is(err, ErrInvalidEntity) {
		t.Fatalf("empty kind: err = %v, want ErrInvalidEntity", err)
	}
	place := eng.Settlements()[0].ID
	if _, err := eng.AddRelation("", place, place, 1); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("empty relation kind: err = %v, want ErrInvalidRelation", err)
	}
	if _, err := eng.AddRelation(RelationMemberOf, place, place, -1); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("negative strength: err = %v, want ErrInvalidRelation", err)
	}
	if _, err := eng.AddRelation(RelationMemberOf, place, place, 2); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("strength above 1: err = %v, want ErrInvalidRelation", err)
	}
	if _, err := eng.AddRelation(RelationMemberOf, place, "entity-9999", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown to entity: err = %v, want ErrNotFound", err)
	}
	if _, err := eng.AddRelation(RelationMemberOf, "entity-9999", place, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown from entity: err = %v, want ErrNotFound", err)
	}
}

func TestBranchPreservesEntitiesAndRelations(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	en, err := eng.AddEntity(EntityPeople, "Wanderers")
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 2); err != nil {
		t.Fatal(err)
	}
	branch, err := eng.Branch("b")
	if err != nil {
		t.Fatal(err)
	}
	got, ok := branch.Entity(en.ID)
	if !ok || got.Name != "Wanderers" {
		t.Fatalf("branch entity = %+v (ok %v), want Wanderers", got, ok)
	}
}
