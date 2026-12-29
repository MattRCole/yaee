// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestAuditChangesRecordMechanismState(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
	changes := eng.Changes()
	if len(changes) == 0 {
		t.Fatal("no audit changes recorded")
	}
	ecology, subsistence := 0, 0
	for i, c := range changes {
		if c.Time <= 0 || c.Mechanism == "" || c.Subject == "" || c.Reason == "" {
			t.Fatalf("change %d is missing time/mechanism/subject/reason: %+v", i, c)
		}
		if _, ok := eng.Entity(c.Subject); !ok {
			t.Fatalf("change %d names unknown subject %q", i, c.Subject)
		}
		if len(c.Changes) == 0 && reflect.DeepEqual(c.BeforeScarcity, c.AfterScarcity) {
			t.Fatalf("change %d records nothing: %+v", i, c)
		}
		for _, fc := range c.Changes {
			if fc.Name == "" || fc.Before == fc.After {
				t.Fatalf("change %d has an empty or no-op field change: %+v", i, fc)
			}
		}
		switch c.Mechanism {
		case "ecology":
			ecology++
			for _, fc := range c.Changes {
				if fc.Name != "game" && fc.Name != "forest" {
					t.Fatalf("ecology change has field %q, want game or forest", fc.Name)
				}
			}
		case "subsistence":
			subsistence++
		}
	}
	if ecology == 0 || subsistence == 0 {
		t.Fatalf("ecology changes = %d, subsistence changes = %d, want both positive", ecology, subsistence)
	}

	// Query filters and deep copies.
	if got := eng.QueryChanges(ChangeQuery{Mechanism: "ecology"}); len(got) != ecology {
		t.Fatalf("QueryChanges(ecology) = %d, want %d", len(got), ecology)
	}
	subject := changes[0].Subject
	if got := eng.QueryChanges(ChangeQuery{Subject: subject, Mechanism: changes[0].Mechanism}); len(got) == 0 {
		t.Fatalf("QueryChanges for %s/%s returned nothing", subject, changes[0].Mechanism)
	}
	if got := eng.QueryChanges(ChangeQuery{Field: "game"}); len(got) == 0 {
		t.Fatal("QueryChanges(field game) returned nothing")
	}
	if got := eng.QueryChanges(ChangeQuery{Mechanism: "no-such-mechanism"}); got == nil || len(got) != 0 {
		t.Fatalf("QueryChanges(unknown) = %v, want an empty non-nil slice", got)
	}
	if got := eng.QueryChanges(ChangeQuery{From: eng.Now() + 1}); len(got) != 0 {
		t.Fatalf("QueryChanges after now = %d, want 0", len(got))
	}
	changes[0].Changes[0].Before = -12345
	if eng.Changes()[0].Changes[0].Before == -12345 {
		t.Fatal("Changes returned a slice sharing storage with the engine")
	}

	// Round trip preserves every change, and a branch does not share them.
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.Changes(), eng.Changes()) {
		t.Fatal("changes did not survive the artifact round trip")
	}
	parentCount := len(eng.Changes())
	branch, err := eng.Branch("audit-branch")
	if err != nil {
		t.Fatal(err)
	}
	if err := branch.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if len(eng.Changes()) != parentCount {
		t.Fatalf("advancing the branch changed the parent's %d changes to %d", parentCount, len(eng.Changes()))
	}
	if len(branch.Changes()) <= parentCount {
		t.Fatal("the branch did not record its own changes")
	}
}

func TestAuditChangesRecordScarcityTransitions(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 40); err != nil {
		t.Fatal(err)
	}
	sawScarcity := false
	for _, c := range eng.QueryChanges(ChangeQuery{Mechanism: "subsistence"}) {
		if len(c.AfterScarcity) == 0 && len(c.BeforeScarcity) == 0 {
			continue
		}
		if reflect.DeepEqual(c.BeforeScarcity, c.AfterScarcity) {
			t.Fatalf("change records equal scarcity lists: %+v", c)
		}
		sawScarcity = true
		if len(c.AfterScarcity) > 0 {
			hasScarcityEvent := false
			for _, id := range c.Events {
				for _, ev := range eng.Events() {
					if ev.ID == id && ev.Type == EventScarcity && ev.Time == c.Time {
						hasScarcityEvent = true
					}
				}
			}
			if !hasScarcityEvent {
				t.Fatalf("scarcity change has no scarcity event attached: %+v", c)
			}
		}
	}
	if !sawScarcity {
		t.Fatal("no change recorded a scarcity transition in 40 famine-prone years")
	}
}

func containsEventID(ids []EventID, want EventID) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

func TestStepContributorsAttachSameStepEvents(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.MaxSettlements = 1
	cfg.BeliefDecayPerStep = 0
	cfg.GrowthRatePerYear = 0
	cfg.YieldPerCapita = 0
	cfg.GameYieldPerCapita = 0
	cfg.FuelYieldPerCapita = 0.01
	cfg.WaterYieldPerCapita = 2.5
	cfg.MigrationRate = 0
	cfg.RaidChance = 0
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := &eng.settlements[0]
	cell := &eng.sub.Cells[s.Cell]
	cell.Fauna = 1
	cell.Flora = 1
	s.Game = 0.6
	s.Forest = 0.6
	s.Capacity = 100
	s.Population = 100
	setResourceStock(s, ResourceFood, 50)
	setResourceStock(s, ResourceWater, 1000)
	setResourceStock(s, ResourceFuel, 0)

	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	var overhunt, deforest, famine, fuelScarcity Event
	for _, ev := range eng.Events() {
		switch ev.Type {
		case EventOverhunting:
			overhunt = ev
		case EventDeforestation:
			deforest = ev
		case EventFamine:
			famine = ev
		case EventScarcity:
			if ev.Detail["resource"] == string(ResourceFuel) {
				fuelScarcity = ev
			}
		}
	}
	if overhunt.ID == "" || deforest.ID == "" {
		t.Fatalf("expected same-step overhunting and deforestation; got overhunting %q deforestation %q", overhunt.ID, deforest.ID)
	}
	if famine.ID == "" || fuelScarcity.ID == "" {
		t.Fatalf("expected same-step famine and fuel scarcity; got famine %q fuel scarcity %q", famine.ID, fuelScarcity.ID)
	}
	if !containsEventID(famine.Contributors, overhunt.ID) {
		t.Fatalf("famine contributors = %v, want overhunting %s", famine.Contributors, overhunt.ID)
	}
	if !containsEventID(fuelScarcity.Contributors, deforest.ID) {
		t.Fatalf("fuel scarcity contributors = %v, want deforestation %s", fuelScarcity.Contributors, deforest.ID)
	}
	if famine.Cause == overhunt.ID || fuelScarcity.Cause == deforest.ID {
		t.Fatal("a contributor is repeated as the primary cause")
	}

	// Explain follows contributors as causes.
	chain, err := eng.Explain(overhunt.ID)
	if err != nil {
		t.Fatal(err)
	}
	foundFamine := false
	for _, ev := range chain.Consequences {
		if ev.ID == famine.ID {
			foundFamine = true
		}
	}
	if !foundFamine {
		t.Fatalf("overhunting %s does not explain famine %s as a consequence", overhunt.ID, famine.ID)
	}
}

func TestBeliefDecayForgetsUnreinforcedTelling(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.BeliefDecayPerStep = 0.1
	cfg.TravelSpeedKmPerDay = 1e6
	cfg.TravelNeighbors = 3
	cfg.TellingMaxHops = 1
	cfg.GrowthRatePerYear = 0
	cfg.WaterYieldPerCapita = 2.5
	cfg.FuelYieldPerCapita = 2.5
	cfg.YieldPerCapita = 2
	cfg.HarvestStdDev = 0
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Tell(eng.Settlements()[0].ID, "rumor", "kept", 5, 0.8); err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	holder := ""
	for _, s := range eng.Settlements() {
		if b, ok := eng.Belief(s.ID, "rumor"); ok {
			if b.Source != BeliefSourceTelling || b.Confidence != 0.8 || b.AsOf != 365 {
				t.Fatalf("fresh telling belief = %+v, want source telling, confidence 0.8, as-of 365", b)
			}
			holder = s.ID
			break
		}
	}
	if holder == "" {
		t.Fatal("no settlement received the rumor telling")
	}

	// One decay step: confidence 0.8 * (1 - 0.1) = 0.72, with a Change receipt.
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	b, ok := eng.Belief(holder, "rumor")
	if !ok || math.Abs(b.Confidence-0.72) > 1e-12 {
		t.Fatalf("decayed belief = %+v (ok %v), want confidence 0.72", b, ok)
	}
	if len(b.Accounts) == 0 || math.Abs(b.Accounts[0].Confidence-0.72) > 1e-12 {
		t.Fatalf("decayed accounts = %+v, want account confidence 0.72", b.Accounts)
	}
	receipts := eng.QueryChanges(ChangeQuery{Subject: holder, Mechanism: "belief-decay", Field: "belief.rumor.confidence"})
	if len(receipts) != 1 {
		t.Fatalf("belief-decay receipts = %d, want 1", len(receipts))
	}
	if receipts[0].Time != 730 || receipts[0].Changes[0].Before != 0.8 || math.Abs(receipts[0].Changes[0].After-0.72) > 1e-12 {
		t.Fatalf("belief-decay receipt = %+v, want day 730 0.8 -> 0.72", receipts[0])
	}

	// Keep advancing: below the floor the belief is forgotten and an event is
	// journaled.
	if err := eng.Advance(context.Background(), 25); err != nil {
		t.Fatal(err)
	}
	if _, ok := eng.Belief(holder, "rumor"); ok {
		t.Fatalf("belief still held after 26 decay steps: %+v", b)
	}
	var forgotten Event
	for _, ev := range eng.QueryEvents(EventQuery{Type: EventBeliefForgotten}) {
		if ev.Subjects[0] == holder {
			forgotten = ev
		}
	}
	if forgotten.ID == "" {
		t.Fatal("no belief_forgotten event for the expired rumor")
	}
	if forgotten.Recorded || forgotten.Importance != 0.1 || forgotten.Evidence != Derived {
		t.Fatalf("belief_forgotten event = %+v, want unrecorded importance 0.1 derived", forgotten)
	}
	if forgotten.Detail["proposition"] != "rumor" || forgotten.Detail["holder"] != holder {
		t.Fatalf("belief_forgotten detail = %+v", forgotten.Detail)
	}
	if len(forgotten.Before) != 1 || forgotten.Before[0].Name != "confidence" || forgotten.Before[0].Value < minBeliefConfidence {
		t.Fatalf("belief_forgotten before = %+v, want the last confidence above the floor", forgotten.Before)
	}
	// Earlier snapshots still answer for the belief before it was forgotten.
	if past := eng.QueryBeliefs(BeliefQuery{Holder: holder, Proposition: "rumor", AsOf: 365}); len(past) != 1 || past[0].Confidence != 0.8 {
		t.Fatalf("QueryBeliefs as of day 365 = %+v, want the fresh 0.8 belief", past)
	}
	if receipts := eng.QueryChanges(ChangeQuery{Subject: holder, Mechanism: "belief-decay"}); len(receipts) < 2 {
		t.Fatalf("belief-decay receipts = %d, want decay steps plus the forgotten event", len(receipts))
	}
	last := eng.QueryChanges(ChangeQuery{Subject: holder, Mechanism: "belief-decay"})
	lastReceipt := last[len(last)-1]
	if len(lastReceipt.Events) != 1 || lastReceipt.Events[0] != forgotten.ID || lastReceipt.Changes[0].After != 0 {
		t.Fatalf("last belief-decay receipt = %+v, want the belief_forgotten event and after 0", lastReceipt)
	}

	// Decay 0 disables the mechanism.
	cfg.BeliefDecayPerStep = 0
	noDecay, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := noDecay.Tell(noDecay.Settlements()[0].ID, "rumor2", "kept", 5, 0.8); err != nil {
		t.Fatal(err)
	}
	if err := noDecay.Advance(context.Background(), 6); err != nil {
		t.Fatal(err)
	}
	held := false
	for _, s := range noDecay.Settlements() {
		if b, ok := noDecay.Belief(s.ID, "rumor2"); ok {
			held = true
			if b.Confidence != 0.8 {
				t.Fatalf("belief with decay 0 has confidence %v, want 0.8", b.Confidence)
			}
		}
	}
	if !held {
		t.Fatal("belief disappeared with BeliefDecayPerStep 0")
	}
}

func TestArtifactRejectsBadChanges(t *testing.T) {
	w := smallWorld(t)
	eng, err := New(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	data, err := eng.Marshal()
	if err != nil {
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
	cases := []struct {
		name   string
		mutate func(m map[string]any)
	}{
		{"empty mechanism", func(m map[string]any) {
			m["changes"].([]any)[0].(map[string]any)["mechanism"] = ""
		}},
		{"unknown mechanism", func(m map[string]any) {
			m["changes"].([]any)[0].(map[string]any)["mechanism"] = "no-such-mechanism"
		}},
		{"unknown subject", func(m map[string]any) {
			m["changes"].([]any)[0].(map[string]any)["subject"] = "settlement-9999"
		}},
		{"negative time", func(m map[string]any) {
			m["changes"].([]any)[0].(map[string]any)["time_days"] = -1
		}},
		{"empty field name", func(m map[string]any) {
			ch := m["changes"].([]any)[0].(map[string]any)
			ch["changes"].([]any)[0].(map[string]any)["name"] = ""
		}},
		{"unknown event", func(m map[string]any) {
			ch := m["changes"].([]any)[0].(map[string]any)
			ch["events"] = []any{"evt-999999"}
		}},
		{"unknown scarcity resource", func(m map[string]any) {
			ch := m["changes"].([]any)[0].(map[string]any)
			ch["after_scarcity"] = []any{"mana"}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Read(bytes.NewReader(mutate(tc.mutate))); !errors.Is(err, ErrCorrupt) {
				t.Fatalf("err = %v, want ErrCorrupt", err)
			}
		})
	}
}
