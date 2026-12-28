# Records contract

Durable in-world records: what was written down, by whom, in what medium, and
how a record may differ from the truth.

Normative words: **must**, **should**, **may**.

## 1. `Record`

```go
type Record struct {
    ID        string    `json:"id"`           // "record-%04d"
    EventID   EventID   `json:"event_id"`
    EventType EventType `json:"event_type"`
    Author    string    `json:"author,omitempty"` // entity ID
    Medium    string    `json:"medium"`           // "chronicle" or GM-given
    Claim     string    `json:"claim,omitempty"`  // may differ from truth
    Numeric   float64   `json:"numeric,omitempty"`
    Label     string    `json:"label,omitempty"`
    AsOf      Time      `json:"as_of_days"`
}
```

## 2. Automatic records

Every time `Engine.emit` appends an `Event` with `Recorded == true`, it appends
a `Record` with:

- `ID = "record-%04d"` (incrementing `next_record`)
- `EventID = ev.ID`, `EventType = ev.Type`
- `Author = ev.Author` when non-empty, otherwise `ev.Subjects[0]` if there is
  a subject, else empty. For recorded events at a settlement with an active
  chronicle chain, `ev.Author` is that settlement's chronicle institution ID,
  so the record's author is the chronicle institution, not the settlement.
- `Medium = "chronicle"`
- `AsOf = ev.Time`
- `Claim`, `Numeric`, `Label` empty

No extra event is emitted for an automatic record. Events with `Recorded ==
false` (including events at settlements with no active chronicle chain) produce
no record.
In `emit`, a recorded event with an empty `Author` and a subject whose
chronicle chain is active at `e.now` gets `Author` set to the chronicle
institution ID.

## 3. GM records

`AddRecord(rec Record) (Record, error)`:

- validates `rec.EventID` exists in the journal (else `ErrNotFound`)
- validates `rec.Author` is empty or an existing entity (else `ErrNotFound`)
- validates `rec.Medium` is non-empty (else `ErrInvalidRecord`)
- ignores any ID the caller set, assigns the next ID
- copies `EventType` from the referenced event
- sets `AsOf = e.now`, keeps `Claim`/`Numeric`/`Label`
- appends the record
- journals a `record_added` event (`Recorded = false`, importance 0.2,
  evidence `observed`, subjects `[eventID]` plus `[author]` when author non-empty,
  reason `GM added a record`, detail `event`/`author`/`medium`/`claim`)

`record_added` does not create an automatic record because it is not recorded.

## 4. Reads

- `Records() []Record` returns all records in creation order.
- `QueryRecords(RecordQuery{EventID, EventType, Author, Medium, AsOf}) []Record`
  filters by all non-empty fields and `rec.AsOf <= AsOf` (0 means now). Returns
  `[]`, never `null`.

## 5. Validation on read

`Read` rejects records with a non-unique or empty ID, an empty medium, an
`EventID` not present among the artifact's events, or an `Author` that is
non-empty and not an entity in the artifact, with `ErrCorrupt`.

## 6. Limits

- Records are not truth; a record's claim may differ from the truth.
- There is no in-world copying, survival, or loss of records yet.
- `AddRecord` validates that `Numeric` is finite (returns `ErrInvalidRecord` otherwise).