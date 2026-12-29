// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"

	"github.com/mattrcole/yaee/simulation/internal/cerrs"
)

const (
	// ArtifactMagic is the identifier at the start of a simulation artifact.
	ArtifactMagic = "SIMU"
	// ArtifactFormatVersion is the format version Write produces and Read
	// accepts.
	ArtifactFormatVersion = 13
	// Version is the simulation module version recorded in artifacts.
	Version = "0.14.0-alpha"
)

// ErrMechanismMismatch means the mechanisms recorded in the artifact differ
// from the mechanisms registered in this build.
const ErrMechanismMismatch = cerrs.Error("simulation: mechanisms differ from this build")

// artifact is the on-disk form of an Engine. The field order is the order
// encoding/json writes.
type artifact struct {
	Magic             string            `json:"magic"`
	FormatVersion     int               `json:"format_version"`
	SimulationVersion string            `json:"simulation_version"`
	Mechanisms        []MechanismInfo   `json:"mechanisms"`
	Config            Config            `json:"config"`
	Substrate         *Substrate        `json:"substrate"`
	Branch            string            `json:"branch"`
	Now               Time              `json:"time_days"`
	Sequence          uint64            `json:"sequence"`
	NextSettlement    int               `json:"next_settlement"`
	NextEntity        int               `json:"next_entity"`
	NextRelation      int               `json:"next_relation"`
	NextBelief        int               `json:"next_belief"`
	NextTelling       int               `json:"next_telling"`
	NextRecord        int               `json:"next_record"`
	Entities          []Entity          `json:"entities"`
	Relations         []Relation        `json:"relations"`
	Beliefs           []Belief          `json:"beliefs"`
	Tellings          []Telling         `json:"tellings"`
	Records           []Record          `json:"records"`
	Events            []Event           `json:"events"`
	Changes           []Change          `json:"changes"`
	Settlements       []Settlement      `json:"settlements"`
	Snapshots         []Snapshot        `json:"snapshots"`
	Patches           map[string]*Patch `json:"patches"`
}

// Write encodes the engine as a simulation artifact.
//
// The encoding is one JSON object, followed by a newline, as specified in
// docs/artifact.md. Equal engines write equal bytes on one architecture.
func (e *Engine) Write(w io.Writer) error {
	entities := e.entities
	if entities == nil {
		entities = []Entity{}
	}
	relations := e.relations
	if relations == nil {
		relations = []Relation{}
	}
	beliefs := e.beliefs
	if beliefs == nil {
		beliefs = []Belief{}
	}
	tellings := e.tellings
	if tellings == nil {
		tellings = []Telling{}
	}
	records := e.records
	if records == nil {
		records = []Record{}
	}
	changes := make([]Change, len(e.changes))
	for i, c := range e.changes {
		changes[i] = c.clone()
		if changes[i].Changes == nil {
			changes[i].Changes = []FieldChange{}
		}
	}
	settlements := make([]Settlement, len(e.settlements))
	for i, s := range e.settlements {
		settlements[i] = settlementForWrite(s)
	}
	snapshots := make([]Snapshot, len(e.snapshots))
	for i, snap := range e.snapshots {
		c := snap.clone()
		for j := range c.Settlements {
			c.Settlements[j] = settlementForWrite(c.Settlements[j])
		}
		snapshots[i] = c
	}
	a := artifact{
		Magic:             ArtifactMagic,
		FormatVersion:     ArtifactFormatVersion,
		SimulationVersion: Version,
		Mechanisms:        mechanismInfos(e.mechanisms),
		Config:            e.cfg,
		Substrate:         e.sub,
		Branch:            e.branch,
		Now:               e.now,
		Sequence:          e.seq,
		NextSettlement:    e.nextSettlement,
		NextEntity:        e.nextEntity,
		NextRelation:      e.nextRelation,
		NextBelief:        e.nextBelief,
		NextTelling:       e.nextTelling,
		NextRecord:        e.nextRecord,
		Entities:          entities,
		Relations:         relations,
		Beliefs:           beliefs,
		Tellings:          tellings,
		Records:           records,
		Events:            e.events,
		Changes:           changes,
		Settlements:       settlements,
		Snapshots:         snapshots,
		Patches:           e.patches,
	}
	data, err := json.Marshal(a)
	if err != nil {
		return fmt.Errorf("simulation: encoding artifact: %w", err)
	}
	data = append(data, '\n')
	_, err = w.Write(data)
	return err
}

// Read decodes a simulation artifact written by Write.
//
// It returns an error wrapping ErrNotArtifact, ErrUnsupportedVersion,
// ErrMechanismMismatch, or ErrCorrupt when the data is not a valid artifact.
func Read(r io.Reader) (*Engine, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var a artifact
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&a); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing data after the artifact object", ErrCorrupt)
	}
	if a.Magic != ArtifactMagic {
		return nil, fmt.Errorf("%w: magic %q is not %q", ErrNotArtifact, a.Magic, ArtifactMagic)
	}
	if a.FormatVersion != ArtifactFormatVersion {
		return nil, fmt.Errorf("%w: format version %d, want %d", ErrUnsupportedVersion, a.FormatVersion, ArtifactFormatVersion)
	}
	if err := checkMechanisms(a.Mechanisms); err != nil {
		return nil, err
	}
	if err := a.Config.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	if a.Substrate == nil || len(a.Substrate.Cells) == 0 {
		return nil, fmt.Errorf("%w: artifact has no substrate", ErrCorrupt)
	}
	if err := checkSubstrate(a.Substrate); err != nil {
		return nil, err
	}
	if a.Branch == "" {
		return nil, fmt.Errorf("%w: artifact has no branch", ErrCorrupt)
	}
	if len(a.Snapshots) == 0 || a.Snapshots[len(a.Snapshots)-1].Time != a.Now {
		return nil, fmt.Errorf("%w: snapshots do not end at the artifact time", ErrCorrupt)
	}
	if a.Sequence != uint64(len(a.Events)) {
		return nil, fmt.Errorf("%w: sequence %d does not match %d events", ErrCorrupt, a.Sequence, len(a.Events))
	}
	for i, ev := range a.Events {
		if ev.ID == "" || ev.Seq != uint64(i+1) {
			return nil, fmt.Errorf("%w: event %d has id %q sequence %d, want sequence %d", ErrCorrupt, i, ev.ID, ev.Seq, i+1)
		}
	}
	entityIDs := make(map[string]bool, len(a.Entities))
	for i, en := range a.Entities {
		if en.ID == "" || en.Kind == "" {
			return nil, fmt.Errorf("%w: entity %d has empty id or kind", ErrCorrupt, i)
		}
		if entityIDs[en.ID] {
			return nil, fmt.Errorf("%w: duplicate entity id %q", ErrCorrupt, en.ID)
		}
		entityIDs[en.ID] = true
	}
	for i, ev := range a.Events {
		if ev.Author != "" && !entityIDs[ev.Author] {
			return nil, fmt.Errorf("%w: event %d %q names an unknown author %q", ErrCorrupt, i, ev.ID, ev.Author)
		}
	}
	for i, rel := range a.Relations {
		if rel.ID == "" || rel.Kind == "" || rel.From == "" || rel.To == "" {
			return nil, fmt.Errorf("%w: relation %d has an empty field", ErrCorrupt, i)
		}
		if !entityIDs[rel.From] || !entityIDs[rel.To] {
			return nil, fmt.Errorf("%w: relation %q names an unknown entity", ErrCorrupt, rel.ID)
		}
		if math.IsNaN(rel.Strength) || math.IsInf(rel.Strength, 0) || rel.Strength < 0 || rel.Strength > 1 {
			return nil, fmt.Errorf("%w: relation %q has strength %v outside [0, 1]", ErrCorrupt, rel.ID, rel.Strength)
		}
		if rel.Until != 0 && rel.Until < rel.Since {
			return nil, fmt.Errorf("%w: relation %q ends at %d before it begins at %d", ErrCorrupt, rel.ID, rel.Until, rel.Since)
		}
	}
	if err := checkBeliefList(a.Beliefs, entityIDs, "belief"); err != nil {
		return nil, err
	}
	for i, snap := range a.Snapshots {
		if err := checkBeliefList(snap.Beliefs, entityIDs, fmt.Sprintf("snapshot %d belief", i)); err != nil {
			return nil, err
		}
	}
	if err := checkTellingList(a.Tellings, entityIDs); err != nil {
		return nil, err
	}
	eventIDs := make(map[EventID]bool, len(a.Events))
	for _, ev := range a.Events {
		eventIDs[ev.ID] = true
	}
	if err := checkRecordList(a.Records, entityIDs, eventIDs); err != nil {
		return nil, err
	}
	if err := checkChangeList(a.Changes, entityIDs, eventIDs); err != nil {
		return nil, err
	}
	for i, s := range a.Settlements {
		if err := checkSettlement(s, fmt.Sprintf("settlement %d", i)); err != nil {
			return nil, err
		}
	}
	for i, snap := range a.Snapshots {
		for j, s := range snap.Settlements {
			if err := checkSettlement(s, fmt.Sprintf("snapshot %d settlement %d", i, j)); err != nil {
				return nil, err
			}
		}
	}
	patches := a.Patches
	if patches == nil {
		patches = make(map[string]*Patch)
	}
	entities := a.Entities
	if entities == nil {
		entities = []Entity{}
	}
	relations := a.Relations
	if relations == nil {
		relations = []Relation{}
	}
	beliefs := a.Beliefs
	if beliefs == nil {
		beliefs = []Belief{}
	}
	tellings := a.Tellings
	if tellings == nil {
		tellings = []Telling{}
	}
	records := a.Records
	if records == nil {
		records = []Record{}
	}
	changes := a.Changes
	if changes == nil {
		changes = []Change{}
	}
	eng := &Engine{
		cfg:            a.Config,
		sub:            a.Substrate,
		mechanisms:     orderedMechanisms(mechanismRegistry),
		branch:         a.Branch,
		now:            a.Now,
		seq:            a.Sequence,
		nextSettlement: a.NextSettlement,
		nextEntity:     a.NextEntity,
		nextRelation:   a.NextRelation,
		nextBelief:     a.NextBelief,
		nextTelling:    a.NextTelling,
		nextRecord:     a.NextRecord,
		events:         a.Events,
		settlements:    a.Settlements,
		snapshots:      a.Snapshots,
		patches:        patches,
		entities:       entities,
		relations:      relations,
		beliefs:        beliefs,
		tellings:       tellings,
		records:        records,
		changes:        changes,
	}
	eng.travel = buildTravelGraph(eng.settlements, eng.sub.RadiusKm, eng.cfg)
	return eng, nil
}

// settlementForWrite returns a deep copy of s whose Resources is always a
// three-entry food/water/fuel slice, so Write never emits a null resources
// member.
func settlementForWrite(s Settlement) Settlement {
	c := s.clone()
	if c.Resources == nil {
		c.Resources = newResourceStocks(func(ResourceKind) float64 { return 0 })
	}
	return c
}

// checkSettlement validates a settlement's resource and ecology state: exactly
// the three resources food, water, fuel in that order, finite non-negative
// stocks, finite game and forest densities in [0, 1], a finite need
// satisfaction in [0, 1], and a scarcity list of unique known resource kinds.
func checkSettlement(s Settlement, where string) error {
	if len(s.Resources) != len(resourceKinds) {
		return fmt.Errorf("%w: %s has %d resources, want %d (food, water, fuel)", ErrCorrupt, where, len(s.Resources), len(resourceKinds))
	}
	for i, want := range resourceKinds {
		r := s.Resources[i]
		if r.Kind != want {
			return fmt.Errorf("%w: %s resource %d is %q, want %q", ErrCorrupt, where, i, r.Kind, want)
		}
		if math.IsNaN(r.Stock) || math.IsInf(r.Stock, 0) || r.Stock < 0 {
			return fmt.Errorf("%w: %s %s stock %v; stock must be finite and non-negative", ErrCorrupt, where, r.Kind, r.Stock)
		}
	}
	if math.IsNaN(s.Game) || math.IsInf(s.Game, 0) || s.Game < 0 || s.Game > 1 {
		return fmt.Errorf("%w: %s has game %v outside [0, 1]", ErrCorrupt, where, s.Game)
	}
	if math.IsNaN(s.Forest) || math.IsInf(s.Forest, 0) || s.Forest < 0 || s.Forest > 1 {
		return fmt.Errorf("%w: %s has forest %v outside [0, 1]", ErrCorrupt, where, s.Forest)
	}
	if math.IsNaN(s.NeedSatisfaction) || math.IsInf(s.NeedSatisfaction, 0) || s.NeedSatisfaction < 0 || s.NeedSatisfaction > 1 {
		return fmt.Errorf("%w: %s has need satisfaction %v outside [0, 1]", ErrCorrupt, where, s.NeedSatisfaction)
	}
	seen := make(map[ResourceKind]bool, len(s.Scarcity))
	for _, k := range s.Scarcity {
		if !isKnownResource(k) {
			return fmt.Errorf("%w: %s names unknown scarce resource %q", ErrCorrupt, where, k)
		}
		if seen[k] {
			return fmt.Errorf("%w: %s lists scarce resource %q twice", ErrCorrupt, where, k)
		}
		seen[k] = true
	}
	return nil
}

// checkSubstrate validates the stored substrate's ecology fields: every cell
// has a known biome name, finite flora and fauna in [0, 1], and a finite
// non-negative capacity; a recorded flora or fauna attribute name must be the
// corresponding documented attribute name.
func checkSubstrate(sub *Substrate) error {
	if sub.FloraAttribute != "" && sub.FloraAttribute != AttrFlora {
		return fmt.Errorf("%w: substrate flora attribute is %q, want %q or empty", ErrCorrupt, sub.FloraAttribute, AttrFlora)
	}
	if sub.FaunaAttribute != "" && sub.FaunaAttribute != AttrFauna {
		return fmt.Errorf("%w: substrate fauna attribute is %q, want %q or empty", ErrCorrupt, sub.FaunaAttribute, AttrFauna)
	}
	for i, c := range sub.Cells {
		if !isKnownBiome(c.Biome) {
			return fmt.Errorf("%w: cell %d has unknown biome %q", ErrCorrupt, i, c.Biome)
		}
		if math.IsNaN(c.Flora) || math.IsInf(c.Flora, 0) || c.Flora < 0 || c.Flora > 1 {
			return fmt.Errorf("%w: cell %d has flora %v outside [0, 1]", ErrCorrupt, i, c.Flora)
		}
		if math.IsNaN(c.Fauna) || math.IsInf(c.Fauna, 0) || c.Fauna < 0 || c.Fauna > 1 {
			return fmt.Errorf("%w: cell %d has fauna %v outside [0, 1]", ErrCorrupt, i, c.Fauna)
		}
		if math.IsNaN(c.Capacity) || math.IsInf(c.Capacity, 0) || c.Capacity < 0 {
			return fmt.Errorf("%w: cell %d has capacity %v; capacity must be finite and non-negative", ErrCorrupt, i, c.Capacity)
		}
	}
	return nil
}

// checkTellingList validates the telling list: unique non-empty IDs, known
// endpoints, a non-empty proposition and channel, a finite confidence in
// [0, 1], at least one hop, and an arrival after the sending day.
func checkTellingList(tellings []Telling, entityIDs map[string]bool) error {
	ids := make(map[string]bool, len(tellings))
	for i, tl := range tellings {
		if tl.ID == "" {
			return fmt.Errorf("%w: telling %d has an empty id", ErrCorrupt, i)
		}
		if ids[tl.ID] {
			return fmt.Errorf("%w: duplicate telling id %q", ErrCorrupt, tl.ID)
		}
		ids[tl.ID] = true
		if tl.From == "" || !entityIDs[tl.From] || tl.To == "" || !entityIDs[tl.To] {
			return fmt.Errorf("%w: telling %q names an unknown settlement", ErrCorrupt, tl.ID)
		}
		if tl.Proposition == "" || tl.Channel == "" {
			return fmt.Errorf("%w: telling %q has an empty proposition or channel", ErrCorrupt, tl.ID)
		}
		if math.IsNaN(tl.Confidence) || math.IsInf(tl.Confidence, 0) || tl.Confidence < 0 || tl.Confidence > 1 {
			return fmt.Errorf("%w: telling %q has confidence %v outside [0, 1]", ErrCorrupt, tl.ID, tl.Confidence)
		}
		if tl.Hops < 1 {
			return fmt.Errorf("%w: telling %q has %d hops", ErrCorrupt, tl.ID, tl.Hops)
		}
		if tl.Arrives <= tl.Sent {
			return fmt.Errorf("%w: telling %q arrives at %d, not after it was sent at %d", ErrCorrupt, tl.ID, tl.Arrives, tl.Sent)
		}
	}
	return nil
}

// checkBeliefList validates a belief list: unique non-empty IDs, a known holder
// entity, a non-empty proposition, a finite numeric value, and a confidence in
// [0, 1].
func checkBeliefList(beliefs []Belief, entityIDs map[string]bool, where string) error {
	ids := make(map[string]bool, len(beliefs))
	for i, b := range beliefs {
		if b.ID == "" {
			return fmt.Errorf("%w: %s %d has an empty id", ErrCorrupt, where, i)
		}
		if ids[b.ID] {
			return fmt.Errorf("%w: duplicate %s id %q", ErrCorrupt, where, b.ID)
		}
		ids[b.ID] = true
		if b.Holder == "" || !entityIDs[b.Holder] {
			return fmt.Errorf("%w: %s %q names an unknown holder %q", ErrCorrupt, where, b.ID, b.Holder)
		}
		if b.Proposition == "" {
			return fmt.Errorf("%w: %s %q has an empty proposition", ErrCorrupt, where, b.ID)
		}
		if math.IsNaN(b.Numeric) || math.IsInf(b.Numeric, 0) {
			return fmt.Errorf("%w: %s %q has a non-finite numeric value", ErrCorrupt, where, b.ID)
		}
		if math.IsNaN(b.Confidence) || math.IsInf(b.Confidence, 0) || b.Confidence < 0 || b.Confidence > 1 {
			return fmt.Errorf("%w: %s %q has confidence %v outside [0, 1]", ErrCorrupt, where, b.ID, b.Confidence)
		}
		if math.IsNaN(b.Uncertainty) || math.IsInf(b.Uncertainty, 0) || b.Uncertainty < 0 {
			return fmt.Errorf("%w: %s %q has uncertainty %v; uncertainty must be finite and non-negative", ErrCorrupt, where, b.ID, b.Uncertainty)
		}
		if len(b.Accounts) == 0 {
			return fmt.Errorf("%w: %s %q has no accounts", ErrCorrupt, where, b.ID)
		}
		for j, a := range b.Accounts {
			if math.IsNaN(a.Confidence) || math.IsInf(a.Confidence, 0) || a.Confidence < 0 || a.Confidence > 1 {
				return fmt.Errorf("%w: %s %q account %d has confidence %v outside [0, 1]", ErrCorrupt, where, b.ID, j, a.Confidence)
			}
			if math.IsNaN(a.Numeric) || math.IsInf(a.Numeric, 0) {
				return fmt.Errorf("%w: %s %q account %d has a non-finite numeric value", ErrCorrupt, where, b.ID, j)
			}
		}
	}
	return nil
}

// checkRecordList validates the record list.
func checkRecordList(records []Record, entityIDs map[string]bool, eventIDs map[EventID]bool) error {
	ids := make(map[string]bool, len(records))
	for i, rec := range records {
		if rec.ID == "" {
			return fmt.Errorf("%w: record %d has an empty id", ErrCorrupt, i)
		}
		if ids[rec.ID] {
			return fmt.Errorf("%w: duplicate record id %q", ErrCorrupt, rec.ID)
		}
		ids[rec.ID] = true
		if rec.Medium == "" {
			return fmt.Errorf("%w: record %q has an empty medium", ErrCorrupt, rec.ID)
		}
		if !eventIDs[rec.EventID] {
			return fmt.Errorf("%w: record %q references unknown event %q", ErrCorrupt, rec.ID, rec.EventID)
		}
		if rec.Author != "" && !entityIDs[rec.Author] {
			return fmt.Errorf("%w: record %q names an unknown author %q", ErrCorrupt, rec.ID, rec.Author)
		}
	}
	return nil
}

// checkChangeList validates audit change records.
func checkChangeList(changes []Change, entityIDs map[string]bool, eventIDs map[EventID]bool) error {
	knownMechanisms := make(map[string]bool)
	for _, m := range Mechanisms() {
		knownMechanisms[m.Name] = true
	}
	for i, c := range changes {
		if c.Mechanism == "" || !knownMechanisms[c.Mechanism] {
			return fmt.Errorf("%w: change %d names unknown mechanism %q", ErrCorrupt, i, c.Mechanism)
		}
		if c.Subject == "" || !entityIDs[c.Subject] {
			return fmt.Errorf("%w: change %d names an unknown subject %q", ErrCorrupt, i, c.Subject)
		}
		if c.Time < 0 {
			return fmt.Errorf("%w: change %d has negative time %d", ErrCorrupt, i, c.Time)
		}
		for j, fc := range c.Changes {
			if fc.Name == "" {
				return fmt.Errorf("%w: change %d field %d has an empty name", ErrCorrupt, i, j)
			}
			if math.IsNaN(fc.Before) || math.IsInf(fc.Before, 0) || math.IsNaN(fc.After) || math.IsInf(fc.After, 0) {
				return fmt.Errorf("%w: change %d field %q is not finite", ErrCorrupt, i, fc.Name)
			}
		}
		for _, list := range [][]ResourceKind{c.BeforeScarcity, c.AfterScarcity} {
			seen := make(map[ResourceKind]bool, len(list))
			for _, k := range list {
				if !isKnownResource(k) {
					return fmt.Errorf("%w: change %d names unknown resource %q", ErrCorrupt, i, k)
				}
				if seen[k] {
					return fmt.Errorf("%w: change %d lists resource %q twice", ErrCorrupt, i, k)
				}
				seen[k] = true
			}
		}
		for _, id := range c.Events {
			if !eventIDs[id] {
				return fmt.Errorf("%w: change %d references unknown event %q", ErrCorrupt, i, id)
			}
		}
	}
	return nil
}

// Marshal returns the artifact bytes of Write.
func (e *Engine) Marshal() ([]byte, error) {
	var buf bytes.Buffer
	if err := e.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// checkMechanisms verifies that an artifact's mechanism list equals this
// build's registered mechanisms in order, name, phase, and stream.
func checkMechanisms(recorded []MechanismInfo) error {
	registered := Mechanisms()
	if len(recorded) != len(registered) {
		return fmt.Errorf("%w: artifact records %d mechanisms, this build has %d", ErrMechanismMismatch, len(recorded), len(registered))
	}
	for i := range registered {
		a, b := recorded[i], registered[i]
		if a.Name != b.Name || a.Phase != b.Phase || a.Stream != b.Stream {
			return fmt.Errorf("%w: mechanism %d is %q (phase %d, stream %d), this build has %q (phase %d, stream %d)",
				ErrMechanismMismatch, i, a.Name, a.Phase, a.Stream, b.Name, b.Phase, b.Stream)
		}
	}
	return nil
}
