// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee/simulation/internal/cerrs"
)

// ErrInvalidRecord means a record has an empty medium or bad reference.
const ErrInvalidRecord = cerrs.Error("simulation: invalid record")

// Record is one durable in-world record: a written account of an event, with
// an author, medium, and optional claim that may differ from the truth.
type Record struct {
	// ID is unique in the branch, "record-%04d".
	ID string `json:"id"`
	// EventID is the journal event this record is about.
	EventID EventID `json:"event_id"`
	// EventType is copied from the referenced event.
	EventType EventType `json:"event_type"`
	// Author is the entity ID of the author or keeping institution, or empty.
	Author string `json:"author,omitempty"`
	// Medium is the recording medium: "chronicle" for automatic records, or a
	// GM-given medium.
	Medium string `json:"medium"`
	// Claim is the written account; it may differ from the truth.
	Claim string `json:"claim,omitempty"`
	// Numeric is an optional numeric content of the record.
	Numeric float64 `json:"numeric,omitempty"`
	// Label is an optional categorical content of the record.
	Label string `json:"label,omitempty"`
	// AsOf is when the record was written, in simulation days.
	AsOf Time `json:"as_of_days"`
}

// RecordQuery filters records.
type RecordQuery struct {
	// EventID, if not empty, matches records about this event.
	EventID EventID `json:"event_id,omitempty"`
	// EventType, if not empty, matches records of this event type.
	EventType EventType `json:"event_type,omitempty"`
	// Author, if not empty, matches records kept by this entity.
	Author string `json:"author,omitempty"`
	// Medium, if not empty, matches records in this medium.
	Medium string `json:"medium,omitempty"`
	// AsOf keeps only records written at or before this day. 0 means the
	// engine's current time.
	AsOf Time `json:"as_of_days,omitempty"`
}

// Records returns a copy of every record, in creation order.
func (e *Engine) Records() []Record {
	out := make([]Record, len(e.records))
	copy(out, e.records)
	return out
}

// QueryRecords returns the records matching q, in creation order.
func (e *Engine) QueryRecords(q RecordQuery) []Record {
	asOf := q.AsOf
	if asOf <= 0 {
		asOf = e.now
	}
	out := []Record{}
	for _, rec := range e.records {
		if q.EventID != "" && rec.EventID != q.EventID {
			continue
		}
		if q.EventType != "" && rec.EventType != q.EventType {
			continue
		}
		if q.Author != "" && rec.Author != q.Author {
			continue
		}
		if q.Medium != "" && rec.Medium != q.Medium {
			continue
		}
		if rec.AsOf > asOf {
			continue
		}
		out = append(out, rec)
	}
	return out
}

// AddRecord creates a GM-authored record about an existing event and journals a
// record_added event. It ignores any ID the caller set.
func (e *Engine) AddRecord(rec Record) (Record, error) {
	// Validate the referenced event exists.
	var ev *Event
	for i := range e.events {
		if e.events[i].ID == rec.EventID {
			ev = &e.events[i]
			break
		}
	}
	if ev == nil {
		return Record{}, fmt.Errorf("%w: event %q", ErrNotFound, rec.EventID)
	}
	if rec.Author != "" {
		if _, ok := e.Entity(rec.Author); !ok {
			return Record{}, fmt.Errorf("%w: author %q", ErrNotFound, rec.Author)
		}
	}
	if rec.Medium == "" {
		return Record{}, fmt.Errorf("%w: medium must not be empty", ErrInvalidRecord)
	}
	if math.IsNaN(rec.Numeric) || math.IsInf(rec.Numeric, 0) {
		return Record{}, fmt.Errorf("%w: numeric must be finite: %v", ErrInvalidRecord, rec.Numeric)
	}
	e.nextRecord++
	newRec := Record{
		ID:        fmt.Sprintf("record-%04d", e.nextRecord),
		EventID:   rec.EventID,
		EventType: ev.Type,
		Author:    rec.Author,
		Medium:    rec.Medium,
		Claim:     rec.Claim,
		Numeric:   rec.Numeric,
		Label:     rec.Label,
		AsOf:      e.now,
	}
	e.records = append(e.records, newRec)

	subjects := []string{string(rec.EventID)}
	if rec.Author != "" {
		subjects = append(subjects, rec.Author)
	}
	detail := map[string]string{
		"event":  string(rec.EventID),
		"medium": rec.Medium,
		"claim":  rec.Claim,
	}
	if rec.Author != "" {
		detail["author"] = rec.Author
	}
	e.emit(Event{
		Time:       e.now,
		Type:       EventRecordAdded,
		Subjects:   subjects,
		Reason:     "GM added a record",
		Importance: 0.2,
		Recorded:   false,
		Evidence:   Observed,
		Detail:     detail,
	})
	e.refreshCurrentSnapshot()
	return newRec, nil
}
