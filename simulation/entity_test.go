// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"encoding/json"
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
	if len(eng.Entities()) < len(eng.Settlements()) {
		t.Fatalf("%d entities for %d settlements", len(eng.Entities()), len(eng.Settlements()))
	}
	if len(eng.Relations()) == 0 {
		t.Fatal("new engine has no society relations")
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

func TestRelationLifecycleAndQueries(t *testing.T) {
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
	relA, err := eng.AddRelation(RelationControls, kingdom.ID, place, 1)
	if err != nil {
		t.Fatal(err)
	}
	relB, err := eng.AddRelation(RelationControls, duchy.ID, place, 0.8)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
	now := eng.Now()
	if now != 3*Time(testConfig().StepDays) {
		t.Fatalf("Now = %d, want %d", now, 3*testConfig().StepDays)
	}
	if got := eng.AuthoritiesAt(place, 0); len(got) != 2 {
		t.Fatalf("AuthoritiesAt now = %d, want 2", len(got))
	}
	if got := eng.AuthoritiesAt(place, 1); len(got) != 2 {
		t.Fatalf("AuthoritiesAt day 1 = %d, want 2", len(got))
	}

	ended, err := eng.EndRelation(relA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ended.Until != now {
		t.Fatalf("ended relation Until = %d, want %d", ended.Until, now)
	}
	// Now only the duchy remains.
	auth := eng.AuthoritiesAt(place, 0)
	if len(auth) != 1 || auth[0].ID != relB.ID {
		t.Fatalf("AuthoritiesAt after ending = %+v, want only %s", auth, relB.ID)
	}
	// Just before the end, both were in force.
	if got := eng.AuthoritiesAt(place, now-1); len(got) != 2 {
		t.Fatalf("AuthoritiesAt before end = %d, want 2", len(got))
	}
	// Interval end is exclusive.
	if got := eng.AuthoritiesAt(place, now); len(got) != 1 {
		t.Fatalf("AuthoritiesAt exactly at end = %d, want 1", len(got))
	}

	if got := eng.QueryRelations(RelationQuery{Kind: RelationControls, To: place}); len(got) != 1 {
		t.Fatalf("QueryRelations now = %d, want 1", len(got))
	}
	if got := eng.QueryRelations(RelationQuery{Kind: RelationControls, To: place, AsOf: now - 1}); len(got) != 2 {
		t.Fatalf("QueryRelations before end = %d, want 2", len(got))
	}
	if got := eng.QueryRelations(RelationQuery{From: kingdom.ID, AsOf: now - 1}); len(got) != 1 {
		t.Fatalf("QueryRelations by from = %d, want 1", len(got))
	}
	if got := eng.QueryRelations(RelationQuery{From: kingdom.ID}); len(got) != 0 {
		t.Fatalf("QueryRelations now by ended from = %d, want 0", len(got))
	}

	// History still holds both relations.
	foundA, foundB := false, false
	for _, r := range eng.Relations() {
		if r.ID == relA.ID {
			foundA = true
		}
		if r.ID == relB.ID {
			foundB = true
		}
	}
	if !foundA || !foundB || len(eng.RelationsFrom(kingdom.ID)) != 1 {
		t.Fatalf("history lost an ended relation: foundA=%v foundB=%v fromKingdom=%d",
			foundA, foundB, len(eng.RelationsFrom(kingdom.ID)))
	}

	endedEvents := eng.QueryEvents(EventQuery{Type: EventRelationEnded})
	if len(endedEvents) != 1 {
		t.Fatalf("%d relation_ended events, want 1", len(endedEvents))
	}
	ev := endedEvents[0]
	if ev.Recorded || ev.Importance != 0.1 || ev.Detail["relation"] != relA.ID {
		t.Fatalf("relation_ended event = %+v", ev)
	}
	b, _ := fieldValue(ev.Before, "to_days")
	a, _ := fieldValue(ev.After, "to_days")
	if b != 0 || a != float64(now) {
		t.Fatalf("relation_ended to_days = %v -> %v, want 0 -> %d", b, a, now)
	}

	if _, err := eng.EndRelation(relA.ID); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("ending an ended relation: err = %v, want ErrInvalidRelation", err)
	}
	if _, err := eng.EndRelation("relation-9999"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ending an unknown relation: err = %v, want ErrNotFound", err)
	}

	// A new relation gets the next ID and is active now.
	relC, err := eng.AddRelation(RelationControls, kingdom.ID, place, 1)
	if err != nil {
		t.Fatal(err)
	}
	if relC.ID == relA.ID || relC.ID == relB.ID {
		t.Fatalf("new relation ID %q collides with an existing one", relC.ID)
	}
	if got := eng.AuthoritiesAt(place, 0); len(got) != 2 {
		t.Fatalf("AuthoritiesAt after re-adding = %d, want 2", len(got))
	}

	// The ended relation's interval survives an artifact round trip.
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	foundEnded := false
	for _, r := range loaded.Relations() {
		if r.ID == relA.ID && r.Until == now {
			foundEnded = true
		}
	}
	if !foundEnded {
		t.Fatal("the ended relation's Until was not kept through the artifact")
	}
	if got := loaded.AuthoritiesAt(place, 0); len(got) != 2 {
		t.Fatalf("loaded AuthoritiesAt now = %d, want 2", len(got))
	}
}

func TestArtifactRejectsBadEntityAndRelationData(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	a, err := eng.AddEntity(EntityPolity, "A")
	if err != nil {
		t.Fatal(err)
	}
	b, err := eng.AddEntity(EntityPolity, "B")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.AddRelation(RelationControls, a.ID, b.ID, 0.5); err != nil {
		t.Fatal(err)
	}
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	mutate := func(f func(m map[string]any)) []byte {
		var m map[string]any
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		f(m)
		out, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	// A relation to an entity that does not exist.
	badEndpoint := mutate(func(m map[string]any) {
		rels := m["relations"].([]any)
		rels[0].(map[string]any)["to"] = "entity-9999"
	})
	if _, err := Read(bytes.NewReader(badEndpoint)); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("unknown endpoint: err = %v, want ErrCorrupt", err)
	}
	// A relation whose end is before its start.
	badInterval := mutate(func(m map[string]any) {
		rels := m["relations"].([]any)
		rels[0].(map[string]any)["to_days"] = -5
	})
	if _, err := Read(bytes.NewReader(badInterval)); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("negative to_days: err = %v, want ErrCorrupt", err)
	}
	// A relation with strength outside [0, 1].
	badStrength := mutate(func(m map[string]any) {
		rels := m["relations"].([]any)
		rels[0].(map[string]any)["strength"] = 2
	})
	if _, err := Read(bytes.NewReader(badStrength)); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("bad strength: err = %v, want ErrCorrupt", err)
	}
	// Duplicate entity IDs.
	badEntities := mutate(func(m map[string]any) {
		ents := m["entities"].([]any)
		ents[1].(map[string]any)["id"] = ents[0].(map[string]any)["id"]
	})
	if _, err := Read(bytes.NewReader(badEntities)); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("duplicate entity id: err = %v, want ErrCorrupt", err)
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
