# Entity and relation contract

How the simulation represents things that exist and how they relate: entities,
typed relations, time intervals, and the queries over them.

Normative words: **must**, **should**, **may**.

## 1. Entities

`simulation.Entity` (`simulation/entity.go`) is a thing with a stable
identity, independent of any substrate cell:

| Field | JSON | Meaning |
|---|---|---|
| `ID` | `id` | Unique in the branch. Settlements use their settlement ID; generated entities use `entity-%04d`. |
| `Kind` | `kind` | Open-vocabulary kind. |
| `Name` | `name` (omitted when empty) | Display name. |
| `Created` | `created_days` | When it came into being. |
| `Attributes` | `attributes` (omitted when empty) | Stable name/value data. |

Standard kinds (`EntitySettlement`, `EntityPerson`, `EntityPeople`,
`EntityPolity`, `EntityInstitution`) are conventions, not a closed set: any
non-empty string is a valid kind.

- Settlement entities are created together with the settlement at founding and
  are covered by the `settlement_founded` event; no separate `entity_added`
  event is written for them.
- `AddEntity(kind, name string) (Entity, error)` creates an entity at the
  current time, journals `entity_added`, and returns a copy. An empty kind
  returns an error wrapping `ErrInvalidEntity`.
- Entities are global identities in the branch; branching copies them.

Entities are **not** tied to territory. A people, a faith, a guild, or a
polity may exist with no territorial relation at all.

## 2. Relations

`simulation.Relation` is a typed, time-scoped edge from one entity to another:

| Field | JSON | Meaning |
|---|---|---|
| `ID` | `id` | `relation-%04d`, unique in the branch. |
| `Kind` | `kind` | Open-vocabulary relation kind. |
| `From` | `from` | Source entity ID. |
| `To` | `to` | Target entity ID. |
| `Since` | `from_days` | Start of validity, inclusive. |
| `Until` | `to_days` (omitted when 0) | End of validity, exclusive; 0 means it still holds. |
| `Strength` | `strength` | 0 to 1: how strong the tie, obligation, or claim is. |
| `Attributes` | `attributes` (omitted when empty) | Stable name/value data. |

Standard kinds (`RelationMemberOf`, `RelationSubjectOf`, `RelationControls`,
`RelationClaims`, `RelationMeetsAt`) are conventions, not a closed set.
Territory is represented by `controls` or `claims` relations and nothing else.

### Validity

A relation holds at time `t` iff:

```
r.Since <= t && (r.Until == 0 || t < r.Until)
```

This is `Relation.ActiveAt(t)`. `Until` is exclusive: a relation ended at day
1095 was in force on day 1094 and is not in force on day 1095.

- Membership history is carried by the relation's own interval. Sequential
  relations of the same kind between the same entities represent a change; an
  ended relation stays in the artifact and journal forever.
- A relation's strength is not mutated in place. To change the strength, end
  the relation and add another.
- No sequence of relations is required to be unique: a place may have several
  active `controls` relations from different polities (overlap), a polity may
  be `subject_of` another (nesting), and a person may be `member_of` a people
  while also `subject_of` a polity (plural membership).

### Commands

- `AddRelation(kind, from, to string, strength float64) (Relation, error)`
  creates a relation at the current time, journals `relation_added`, and
  returns a copy. The kind must be non-empty; both entities must exist; strength
  must be finite and in `[0, 1]`. Bad kind/strength returns an error wrapping
  `ErrInvalidRelation`; a missing endpoint returns one wrapping `ErrNotFound`.
- `EndRelation(id string) (Relation, error)` sets `Until` to the current time and
  journals `relation_ended` with `to_days` 0 -> current time. An unknown ID
  returns `ErrNotFound`; an already-ended relation returns `ErrInvalidRelation`.

## 3. Queries

All query methods return deep copies and never change the engine.

| Method | Returns |
|---|---|
| `Entities() []Entity` | Every entity, creation order. |
| `Entity(id string) (Entity, bool)` | One entity by ID. |
| `Relations() []Relation` | Every relation, active or ended, creation order. |
| `RelationsFrom(id string) []Relation` | Every relation whose source is `id`, active or ended. |
| `RelationsTo(id string) []Relation` | Every relation whose target is `id`, active or ended. |
| `QueryRelations(RelationQuery) []Relation` | Relations matching the filters that are active at `AsOf`. `AsOf` 0 means the engine's current time. |
| `AuthoritiesAt(placeID string, asOf Time) []Relation` | Active `controls` and `claims` relations whose target is `placeID`, at `asOf` (0 means now), creation order. |

`RelationQuery` has optional `Kind`, `From`, and `To` filters and `AsOf`.
`QueryRelations` returns `[]` when nothing matches, never `null`.

`AuthoritiesAt` is the query for overlapping and nested authority: it returns
every active polity or institution that controls or claims a place, with the
relation kind and strength.

## 4. Journal events

Adding or ending entities and relations is always journaled:

| Type | Written by | Importance | Recorded | Detail |
|---|---|---|---|---|
| `entity_added` | `AddEntity` | 0.1 | false | `kind`, `name` |
| `relation_added` | `AddRelation` | 0.1 | false | `kind`, `from`, `to`, `strength` |
| `relation_ended` | `EndRelation` | 0.1 | false | `relation`, `kind`, `from`, `to`; before/after `to_days` |

These are GM structural actions, not in-world records, so `recorded` is false.
They are visible in truth (`QueryEvents` / `log -view truth`) and in the raw
artifact.

## 5. Artifact validation

On `Read`, every entity must have a non-empty unique `id` and a non-empty
`kind`. Every relation must have non-empty `id`, `kind`, `from`, and `to`; its
endpoints must be entities in the artifact; its strength must be finite and in
`[0, 1]`; and if `to_days` is not 0 it must not be before `from_days`. A
violation wraps `ErrCorrupt`.

## 6. What is not built yet

- Ending or dissolving an entity itself (a polity's fall is currently
  represented by ending its relations, not by an entity end time).
- Mutating entity or relation attributes after creation.
- Entity and relation snapshots for as-of queries: snapshots hold settlements
  only; relation history at a time comes from the relation intervals.
- Mechanisms that automatically create, end, or act on entities (for example
  state formation, conversion, or guild membership); today they are created by
  the GM API and tests.
