# Society and conflict contract

How institutions, offices, and people are represented at founding, how
literacy and record authorship are resolved from them, and how scarcity-driven
raids between settlements work. Implemented in `simulation/entity.go`
(vocabulary), `simulation/engine.go` (`foundSociety`, `speakerAt`,
`chronicleAt`, `isLiterate`, `personName`, `emit`), `simulation/mechanisms.go`
(`censusMechanism`, `migrationMechanism`, `conflictMechanism`,
`PhaseConflict`), `simulation/config.go`, `simulation/event.go`, and validated
in `simulation/artifact.go`.

Normative words: **must**, **should**, **may**.

## 1. Entity and relation vocabulary

`simulation/entity.go` adds:

| Constant | Value | Kind / direction | Meaning |
|---|---|---|---|
| `EntityOffice` | `office` | entity kind | An office held by a person in an institution |
| `RelationHoldsOffice` | `holds_office` | person -> office | A person holds an office |
| `RelationOfficeOf` | `office_of` | office -> institution | An office belongs to an institution |
| `RelationLocatedAt` | `located_at` | institution -> settlement (or place) | Where an institution is located |

These are open-vocabulary conventions like the other entity and relation
kinds; the entity and relation validation rules in
[entity-contract.md](entity-contract.md) apply unchanged.

## 2. Society chains at founding

`func (e *Engine) foundSociety(s *Settlement, literate bool, target Time)` is
the only place that creates society entities and relations. It appends to
`e.entities`/`e.relations`, using `nextEntity`/`nextRelation` and IDs
`entity-%04d`/`relation-%04d`. It writes **no** journal events: the
settlement's `settlement_founded` event covers the whole founding.

Every settlement gets:

| Order | Entity / relation | Kind | Name / attributes | Relation |
|---|---|---|---|---|
| 1 | council | `institution` | `Council of <s.Name>`, `role: council` | — |
| 2 | speaker office | `office` | `Speaker of <s.Name>`, `role: speaker` | `office_of` -> council |
| 3 | speaker person | `person` | `personName(Seed, personEntityNumber)`, `role: speaker` | `holds_office` -> speaker office |
| 4 | council location | — | — | council `located_at` -> `s.ID` |

When `literate` is true, it also gets:

| Order | Entity / relation | Kind | Name / attributes | Relation |
|---|---|---|---|---|
| 5 | chronicle | `institution` | `Chronicle of <s.Name>`, `role: chronicle` | — |
| 6 | keeper office | `office` | `Keeper of the <s.Name> Chronicle`, `role: keeper` | `office_of` -> chronicle |
| 7 | keeper person | `person` | `personName(Seed, personEntityNumber)`, `role: keeper` | `holds_office` -> keeper office |
| 8 | chronicle location | — | — | chronicle `located_at` -> `s.ID` |

All entities have `Created = target`; all relations have `Since = target`,
`Until = 0`, and `Strength = 1`. Relations are created in the order:
`holds_office` (person -> office), `office_of` (office -> institution),
`located_at` (institution -> settlement), first for council/speaker and then
for chronicle/keeper when literate.

A non-literate settlement therefore adds 3 generated entities and 3 relations
(plus its settlement entity); a literate one adds 6 generated entities and 6
relations (plus its settlement entity).

### 2a. Naming and determinism

`func personName(seed, index uint64) string` draws from stream 7:

```
rng = newStream(seed, streamPerson, index, 0)
name = nameStarts[rng.IntN(len(nameStarts))] + nameEnds[rng.IntN(len(nameEnds))]
```

`streamPerson uint64 = 7` is declared in `engine.go` (stream 6 is telling
drift). Society people use their generated entity number as `index`, so names
are unique per person entity and deterministic for a given seed.

Initial foundings in `New` call `foundSociety` at `target = 0`; satellites in
the `migration` mechanism call it at `target` (the step's end time). In both
cases the literate flag comes from the existing founding draw:

- initial: `newStream(Seed, streamFounding, uint64(k), 0).Float64() < LiteracyRate`
- satellite: `newStream(Seed, streamFounding, uint64(nextSettlement-1), uint64(stepIndex+1)).Float64() < LiteracyRate`

`Settlement` has no `Literate` field. The `settlement_founded` detail keeps
`"literate"` (`"true"`/`"false"`) for readability and adds `"council"` (the
council institution ID) and, when literate, `"chronicle"` (the chronicle
institution ID).

## 3. Resolving chains: `speakerAt`, `chronicleAt`, `isLiterate`

All chain lookups use relations active at `e.now`
(`Relation.ActiveAt(e.now)`: `Since <= now && (Until == 0 || now < Until)`).
They return the first matching entity in creation order.

`func (e *Engine) chronicleAt(settlementID string) (institutionID, officeID, holderID string, ok bool)`:

1. Find the first `institution` entity with `Attributes["role"] == "chronicle"`
   that is the `From` of an active `located_at` relation whose `To` is
   `settlementID`.
2. Find the first `office` entity with `Attributes["role"] == "keeper"` that is
   the `From` of an active `office_of` relation whose `To` is that institution.
3. Find the first `person` entity that is the `From` of an active
   `holds_office` relation whose `To` is that office.

`ok` is true only when all three are found. If an institution is located at the
settlement but its office or holder relation is not active, the search
continues to the next matching institution.

`func (e *Engine) speakerAt(settlementID string) (institutionID, officeID, holderID string, ok bool)`
is the same chain for role `"council"` institution, role `"speaker"` office,
and a person `holds_office` to that office.

`func (e *Engine) isLiterate(settlementID string) bool` is true exactly when
`chronicleAt` succeeds.

### 3a. Ending relations

Any relation can be ended with `EndRelation`. Ending the keeper's
`holds_office` relation makes `chronicleAt` and `isLiterate` fail for that
settlement from `e.now` onward: it stops its censuses, stops recorded
mechanism events for it, and makes later famine explanations mythic. Ending
the speaker's `holds_office` relation makes `speakerAt` fail (and a raid's
leader detail becomes empty). Ending `office_of` or `located_at` has the same
breaking effect on the corresponding chain.

Ended relations stay in the artifact and journal; branches deep-copy the
entities and relations, so ending a relation on a branch does not affect its
parent and vice versa.

Note: because `Until == 0` means "still holds", `EndRelation` called at
simulation time 0 sets `Until = 0` and does not deactivate the relation. End
society relations after the clock has advanced past day 0.

A satellite founded during a step has `Since = target`, while `e.now` is still
the pre-step time until the step completes; `speakerAt`/`chronicleAt` at that
instant therefore do not yet resolve the satellite's chains. They resolve from
the next step (and after the step's clock advance) onward.

## 4. Where literacy gates behaviour

Every previous use of `Settlement.Literate` now calls `e.isLiterate(s.ID)`:

| Place | Behaviour |
|---|---|
| `New` / satellite founding | `settlement_founded.Recorded = literate && 0.3 >= recordImportance` (and detail includes `council` and, when literate, `chronicle`) |
| `stepSubsistence` | `poor_harvest.Recorded`, `famine.Recorded`, and `scarcity.Recorded` are `isLiterate(s.ID) && importance >= recordImportance` |
| Famine belief | `isLiterate(s.ID)` -> `poor_harvest` at 0.7 (or `unknown` at 0.3) with source `observation`; otherwise a myth cause at 0.4 with source `myth` |
| `abandon` | `settlement_abandoned.Recorded = isLiterate(s.ID) && 0.9 >= recordImportance` |
| `ecologyMechanism` | `overhunting`/`deforestation.Recorded = isLiterate(s.ID) && 0.5 >= recordImportance` |
| `deliverTelling` | `telling_arrived.Recorded = isLiterate(t.To)` |
| `censusMechanism` | only runs when `chronicleAt(s.ID)` succeeds; otherwise skipped |
| `migrationMechanism` | `migration.Recorded = isLiterate(src.ID) \|\| isLiterate(dst.ID)`; satellite founding `Recorded = literate` for the new settlement |
| `conflictMechanism` | `raid.Recorded = isLiterate(attacker.ID) \|\| isLiterate(defender.ID)` |

Events with `Recorded == false` produce no automatic `Record`.

## 5. Event authors and automatic records

`Event` has `Author string` (`json:"author,omitempty"`) immediately after
`Subjects`. In `emit`, before appending a recorded event, it scans `ev.Subjects` in order and uses the first subject that has an active chronicle chain as `Author`:

```
if ev.Recorded && ev.Author == "" {
    for _, subject := range ev.Subjects {
        if inst, _, _, ok := e.chronicleAt(subject); ok {
            ev.Author = inst
            break
        }
    }
}
```

So:

- a recorded event at a settlement with an active chronicle gets that
  settlement's chronicle institution as `Author`;
- for an event naming several settlements (such as a raid or a migration), the
  first subject with an active chronicle is the author; if the attacker has no
  chronicle but the defender does, the defender's chronicle is the author;
- the census mechanism sets `Author` explicitly to the chronicle institution;
- events at settlements without an active chronicle keep `Author == ""` and
  their `Recorded` flag as set by the mechanism (mechanism events are then
  `recorded: false`; a recorded GM command keeps `recorded: true` and gets no
  chronicle author);
- the automatic record created by `emit` uses `ev.Author` when non-empty,
  otherwise `ev.Subjects[0]` when there is a subject, otherwise empty.

`Read` validates that a non-empty `Author` names an entity in the artifact,
returning an error wrapping `ErrCorrupt` otherwise.

### 5a. Census

The `census` mechanism (phase 20) visits active settlements with
`Population > 0` in founding order. It calls
`institution, office, holder, ok := e.chronicleAt(s.ID)` and skips the
settlement unless `ok` and
`target - lastCensusBelief.AsOf >= CensusYears * Year` (a missing population
belief counts as day 0). It then emits:

- `type`: `census`
- `subjects`: `[s.ID]`
- `author`: the chronicle institution ID
- `after`: `population` = `math.Round(s.Population)`
- `reason`: `periodic census`; `importance`: 0.2; `recorded`: true;
  `evidence`: `observed`
- `detail`: `settlement`, `institution`, `office`, `holder`

and updates the population belief with source `census`, confidence 0.95,
`as_of_days = target`, and provenance `[census event ID]`.

## 6. Scarcity-driven raids (the `conflict` mechanism)

`EventRaid EventType = "raid"` is in `simulation/event.go`.
`PhaseConflict Phase = 27` has `String() == "conflict"` and sits between
`PhaseMigration` (25) and `PhaseSettlement` (30). `conflictMechanism` is
registered after `migrationMechanism` and before `settlementFateMechanism`:

- `Name`: `"conflict"`
- `Phase`: `PhaseConflict` (27)
- `Stream`: `streamConflict` (8)
- `Description`: `Scarce settlements may raid richer neighbours for food; both sides lose people and the raiders take food.`

### 6a. Algorithm

Let `n` be the number of settlements at the start of the mechanism. For each
attacker settlement index `i` from `0` to `n-1` in founding order:

1. Let `s = &e.settlements[i]`. Skip if `s.Abandoned`, `s.Population <= 0`, or
   `s.NeedSatisfaction >= 1` (only scarce settlements raid).
2. Skip if `Config.RaidChance <= 0` or `Config.RaidShare <= 0`.
3. Let `attackerFoodBefore = resourceStock(s.Resources, ResourceFood)`.
   Candidate defenders are one-hop transport neighbours (`e.neighborsOf(s.ID)`)
   that are not `s`, not abandoned, have `Population > 0`, and have food
   strictly greater than `attackerFoodBefore`. Pick the candidate with the
   greatest food stock; ties go to the lower settlement index. If none, skip.
4. Draw
   `draw = newStream(Config.Seed, streamConflict, uint64(i), uint64(stepIndex)+1).Float64()`.
   Skip if `draw >= Config.RaidChance`.
5. `raiders = s.Population * Config.RaidShare`. Skip if `raiders < 1`.
6. Compute:
   ```
   attackerDeaths   = min(s.Population,    raiders * Config.RaidMortality)
   defenderDeaths   = min(dst.Population,  raiders * Config.RaidMortality)
   attackerPopAfter = max(0, s.Population   - attackerDeaths)
   defenderPopAfter = max(0, dst.Population - defenderDeaths)

   lootWanted        = min(defenderFoodBefore, defenderFoodBefore * Config.RaidShare)
   attackerCap       = Config.StorageYears * attackerPopAfter * Config.ConsumptionPerCapita
   loot               = min(lootWanted, max(0, attackerCap - attackerFoodBefore))
   attackerFoodAfter = attackerFoodBefore + loot
   defenderFoodAfter = max(0, defenderFoodBefore - loot)
   ```
   (`dst` is the chosen defender; `defenderFoodBefore` is its food stock.)
7. Write the new populations and food stocks; preserve water and fuel stocks.
   Reconcile materialized patches for both settlements if present.
8. Emit the `raid` event described below.

Because settlements are processed in founding order, a later settlement sees
earlier raids' updated populations and stocks. Each attacker raids at most once
per step. `NeedSatisfaction` is not recomputed by the conflict mechanism: the
attacker's value stays from its subsistence step, and the defender's reduced
food stock is seen by the next step's subsistence.

### 6b. The `raid` event

| Field | Value |
|---|---|
| `type` | `raid` |
| `subjects` | `[attacker.ID, defender.ID]` |
| `before` | `attacker_population`, `defender_population`, `attacker_food`, `defender_food` (in that order) |
| `after` | `attacker_population`, `defender_population`, `attacker_food`, `defender_food`, `attacker_deaths`, `defender_deaths`, `loot` (in that order) |
| `cause` | `s.LastScarcity` (the attacker's most recent `scarcity` event ID), or empty |
| `reason` | `a scarce settlement raided a neighbour for food` |
| `importance` | 0.7 |
| `recorded` | `e.isLiterate(s.ID) \|\| e.isLiterate(dst.ID)` |
| `evidence` | `derived` |
| `detail` | `attacker`, `defender` (settlement IDs); `raiders`, `attacker_deaths`, `defender_deaths`, `loot`, `attacker_satisfaction`, `defender_satisfaction` (floats formatted `%.6f`); `attacker_leader`, `defender_leader` (person entity ID from `speakerAt`, empty when none) |

`Author` is filled by `emit` from the first subject with an active chronicle:
the attacker's chronicle when the attacker is literate, otherwise the
defender's chronicle when only the defender is literate.

## 7. Config fields

Added to `Config` after `SatellitePressure`:

| Field | JSON | Default | Range | Unit / meaning |
|---|---|---|---|---|
| `RaidChance` | `raid_chance` | 0.25 | finite, `[0, 1]` | Probability per step that a scarce settlement with a richer neighbour raids it; 0 disables raids |
| `RaidShare` | `raid_share` | 0.1 | finite, `(0, 1]` | Share of attacker population that raids, and share of defender food sought |
| `RaidMortality` | `raid_mortality` | 0.1 | finite, `[0, 1]` | Share of the raiding party that dies on each side |

`Config.Validate` returns an error wrapping `ErrInvalidConfig` naming each bad
field. Command flags for `simulation run`:

| Flag | Config field | Type | Default |
|---|---|---|---|
| `-raid-chance` | `RaidChance` | float64 | 0.25 |
| `-raid-share` | `RaidShare` | float64 | 0.1 |
| `-raid-mortality` | `RaidMortality` | float64 | 0.1 |

## 8. Artifact and version

- Module `Version` is `0.14.0-alpha` and `ArtifactFormatVersion` is `13`.
- `Settlement` loses the `literate` JSON member.
- `Event` gains `author` after `subjects`, omitted when empty.
- Entities/relations created by `foundSociety` are stored in the artifact's
  `entities` and `relations` arrays and are preserved by `Write`, `Read`, and
  `Branch` deterministically.
- `Read` validates that every non-empty event `author` is an entity in the
  artifact, wrapping `ErrCorrupt` otherwise.
- Mechanism schedule now includes `conflict` at phase 27 with stream 8 between
  `migration` (25) and `settlement-fate` (30).

## 9. Limits

- There is no conversion, promotion, election, or appointment mechanism: the
  society chains are created at founding only; GM commands (`AddEntity`,
  `AddRelation`, `EndRelation`) are the only way to add or end other roles.
- A settlement has one council/speaker chain and (when literate) one
  chronicle/keeper chain. Multiple institutions can exist, but `speakerAt` and
  `chronicleAt` return the first matching chain in entity creation order.
- A raid is a one-hop event on the existing overland transport graph; there is
  no war state, diplomacy, tribute, fortification, or resource transfer other
  than food. Water and fuel are preserved.
- The raid target is chosen by highest food stock among neighbours, not by
  distance or strength, and the raid only triggers when the attacker's
  `NeedSatisfaction < 1`.
- There is no way over the public API to query `speakerAt`/`chronicleAt`
  directly yet; they are package-internal and visible to the `simulation`
  package's tests. Entities and relations are public through `Entities`,
  `Entity`, `Relations`, `RelationsFrom`, `RelationsTo`, `QueryRelations`, and
  `AuthoritiesAt`.
