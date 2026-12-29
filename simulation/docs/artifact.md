# Simulation artifact format

The byte layout of a simulation artifact, written by `(*Engine).Write` and
read by `simulation.Read` (`simulation/artifact.go`).

Normative words: **must**, **should**, **may**.

## 1. Overview

An artifact is **one JSON object**, followed by one newline (`0x0a`). It is
written by Go's `encoding/json` with no indentation. JSON object member order
is the struct field order below; maps (`detail`, `attributes`, `patches`) are
written with keys sorted.

There is no separate header section: the first two members are the magic and
the format version.

Constants:

| Name | Value |
|---|---|
| `ArtifactMagic` | `SIMU` |
| `ArtifactFormatVersion` | `13` |
| `Version` (`simulation_version`) | `0.14.0-alpha` |

A reader **must** reject a file whose `magic` is not `SIMU` and a file whose
`format_version` is not `13`. A reader should ignore unknown members if a
newer writer adds them, but must not assume the meaning of a member absent
from this document.

## 2. Top-level members, in order

| JSON member | Type | Meaning |
|---|---|---|
| `magic` | string | Must be `SIMU` |
| `format_version` | integer | Must be 13 |
| `simulation_version` | string | Version of the simulation module that wrote it, `0.14.0-alpha` today |
| `mechanisms` | array | The mechanisms in run order (section 3) |
| `config` | object | The full `Config` (section 4) |
| `substrate` | object | The static `Substrate` (section 5), including the cell table |
| `branch` | string | The branch name; `main` for a new engine |
| `time_days` | integer | Current simulation time in days |
| `sequence` | integer | Number of events in the journal |
| `next_settlement` | integer | Next settlement counter; incremented by initial foundings and satellites |
| `next_entity` | integer | Next generated entity counter |
| `next_relation` | integer | Next generated relation counter |
| `next_belief` | integer | Next generated belief counter |
| `next_telling` | integer | Next generated telling counter |
| `next_record` | integer | Next generated record counter |
| `entities` | array | Entities in creation order (section 6) |
| `relations` | array | Relations in creation order (section 7) |
| `beliefs` | array | Current first-class beliefs in creation order (section 8) |
| `tellings` | array | Tellings, delivered or in transit, in creation order (section 9) |
| `records` | array | Records in creation order (section 9a) |
| `events` | array | Every `Event` in the branch's journal, in sequence order (section 10) |
| `changes` | array | Every `Change` audit receipt in recording order (section 10a) |
| `settlements` | array | Current `Settlement` state (section 11) |
| `snapshots` | array | `Snapshot` state at time 0 and after every step (section 12) |
| `patches` | object | Map from settlement ID to `Patch` (section 13); `{}` when none |

The artifact does not embed the yaee datafile. It embeds the derived substrate
and its SHA-256 `hash`, so it can be queried and advanced on its own.

## 3. `mechanisms`

An array of mechanism records in the order they run in a step. Each member
has:

| JSON member | Type | Presence | Meaning |
|---|---|---|---|
| `name` | string | always | Unique mechanism name |
| `phase` | integer | always | Phase number; lower runs first |
| `phase_name` | string | always | `ecology`, `subsistence`, `information`, `society`, `migration`, `conflict`, `settlement`, or `phase-<n>` |
| `stream` | integer | omitted when 0 | RNG stream number the mechanism draws from |
| `description` | string | omitted when empty | What the mechanism does |

`Read` compares the recorded mechanisms with the mechanisms registered in the
running build: same count, and for each position the same `name`, `phase`, and
`stream`. A difference returns an error wrapping `ErrMechanismMismatch`. The
contract is in [mechanism-contract.md](mechanism-contract.md).

## 4. `config`

JSON names, in order:

| JSON member | Type | Default | Unit / meaning |
|---|---|---|---|
| `seed` | integer | 1 | master seed |
| `step_days` | integer | 365 | days per step |
| `cell_degrees` | number | 5 | substrate cell side, degrees |
| `carrying_capacity_per_km2` | number | 2 | persons per km² of fully suitable land |
| `minimum_capacity` | number | 5000 | least capacity for a settlement, persons |
| `growth_rate_per_year` | number | 0.02 | logistic growth rate, per year |
| `consumption_per_capita` | number | 1 | food person-years per person per year |
| `yield_per_capita` | number | 1.05 | food person-years per person per year at harvest 1 |
| `water_consumption_per_capita` | number | 1 | water person-years per person per year |
| `water_yield_per_capita` | number | 1.5 | water person-years per person per year at supply factor 1 |
| `fuel_consumption_per_capita` | number | 1 | fuel person-years per person per year |
| `fuel_yield_per_capita` | number | 1.5 | fuel person-years per person per year at supply factor 1 |
| `harvest_mean` | number | 1 | mean annual harvest index |
| `harvest_std_dev` | number | 0.25 | standard deviation of the annual harvest index |
| `poor_harvest_threshold` | number | 0.75 | harvest index below which a poor harvest is journaled |
| `storage_years` | number | 3 | years of consumption that can be stored, per resource |
| `scarcity_mortality` | number | 0.1 | share of population dying in one step at total absence of water or fuel, 0 to 1 |
| `literacy_rate` | number | 0.5 | share of settlements that keep records |
| `census_years` | integer | 10 | years between censuses of a settlement with an active chronicle chain |
| `max_settlements` | integer | 0 | cap on initial settlements; 0 means no cap |
| `surprise_budget` | number | 0.05 | largest share of capacity one materialization may revise |
| `height_attribute` | string | omitted | height attribute override; omitted when empty |
| `travel_speed_km_per_day` | number | 30 | overland speed of tellings, km/day |
| `travel_neighbors` | integer | 3 | nearest settlements joined per settlement; 0 disables transport |
| `telling_max_hops` | integer | 2 | maximum hops a telling may travel |
| `telling_decay` | number | 0.85 | confidence multiplier per relay hop |
| `telling_drift` | number | 0.25 | relative standard deviation of numeric drift per relay hop |
| `famine_fear_growth_penalty` | number | 0.5 | share of growth removed at full `famine_nearby` confidence |
| `river_min_drainage_km2` | number | 10000 | least drainage area for a river sample, km² |
| `lake_min_depth_km` | number | 0.01 | least lake depth for a lake sample, km |
| `game_regeneration` | number | 0.1 | share of the game gap regenerated per step, 0 to 1 |
| `forest_regeneration` | number | 0.1 | share of the forest gap regenerated per step, 0 to 1 |
| `game_harvest_at_capacity` | number | 0.5 | share of game harvested per step at full population pressure, 0 to 1 |
| `forest_harvest_at_capacity` | number | 0.3 | share of forest harvested per step at full population pressure, 0 to 1 |
| `game_yield_per_capita` | number | 0.1 | wild food person-years per person per year at game density 1 |
| `depletion_threshold` | number | 0.5 | share of carrying density below which a stock is depleted, > 0 and <= 1 |
| `migration_rate` | number | 0.05 | share of a completely unsatisfied settlement's population that may leave per step, 0 to 1 |
| `satellite_radius_km` | number | 1500 | maximum distance from a parent cell to a satellite target cell, km; 0 disables |
| `satellite_pressure` | number | 0.8 | share of effective carrying capacity at which a satisfied settlement may found a satellite, > 0 and <= 1 |
| `raid_chance` | number | 0.25 | probability per step that a scarce settlement raids a richer neighbour, 0 to 1; 0 disables raids |
| `raid_share` | number | 0.1 | share of population raiding and share of defender food sought, > 0 and <= 1 |
| `raid_mortality` | number | 0.1 | share of the raiding party that dies on each side of a raid, 0 to 1 |
| `belief_decay_per_step` | number | 0.1 | share of confidence a telling-derived belief loses per step without new evidence, 0 to 1 |

The ecological capacity weights are the constants
`FloraCapacityWeight = 0.7` and `FaunaCapacityWeight = 0.3` in
`simulation/ecology.go`; see [ecology-contract.md](ecology-contract.md). The
dynamic game and forest stock fields and formulas are in
[ecology-dynamics-contract.md](ecology-dynamics-contract.md).

## 5. `substrate`

| JSON member | Type | Meaning |
|---|---|---|
| `radius_km` | number | world radius |
| `cell_degrees` | number | nominal cell size |
| `rows`, `cols` | integer | grid dimensions |
| `cells` | array | `Cell`s in row-major order, index `row*cols + col` |
| `height_attribute` | string | attribute read as elevation |
| `temperature_attribute` | string | attribute read as temperature; omitted when the fallback was used |
| `precipitation_attribute` | string | attribute read as precipitation; omitted when the fallback was used |
| `drainage_attribute` | string | attribute read as drainage area (`drainage_area`); omitted when absent |
| `receiver_attribute` | string | attribute read as downstream receiver (`receiver`); omitted when absent |
| `river_min_drainage_km2` | number | drainage-area threshold used for river samples, km² |
| `filled_elevation_attribute` | string | attribute read as spill elevation (`filled_elevation`); omitted when absent |
| `lake_depth_attribute` | string | attribute read as lake depth (`lake_depth`); omitted when absent |
| `lake_min_depth_km` | number | depth threshold used for lake samples, km |
| `flora_attribute` | string | attribute read as flora (`flora`); omitted when flora was derived from the biome and climate |
| `fauna_attribute` | string | attribute read as fauna (`fauna`); omitted when fauna was derived from the biome and climate |
| `hash` | string | lowercase hex SHA-256 of the radius, rows, cols, and per-cell values |

`Cell` members in order: `index`, `row`, `col`, `lat_deg`, `lon_deg`,
`area_km2`, `land_fraction`, `elevation_km`, `temperature_c`, `precipitation`,
`coast_distance_km`, `land_samples`, `river_samples`, `river_share`,
`max_drainage_area_km2`, `lake_samples`, `lake_share`, `max_lake_depth_km`,
`freshwater`, `biome`, `flora`, `fauna`, `suitability`, `habitable_area_km2`,
`capacity`.

The hash is computed over the little-endian IEEE-754 float64 bits of:
`radius_km`, `rows`, `cols`, then for each cell in order: `index`, `lat_deg`,
`lon_deg`, `area_km2`, `land_fraction`, `elevation_km`, `temperature_c`,
`precipitation`, `coast_distance_km`, `land_samples`, `river_samples`,
`river_share`, `max_drainage_area_km2`, `lake_samples`, `lake_share`,
`max_lake_depth_km`, `freshwater`, the `biome` string (its little-endian
`uint64` byte length followed by its UTF-8 bytes), `flora`, `fauna`,
`suitability`, `habitable_area_km2`, `capacity`.

The river fields and the sample-level river map are specified in
[rivers-contract.md](rivers-contract.md); the lake fields and lake map are
specified in [lakes-contract.md](lakes-contract.md). The biome, flora, fauna,
and capacity formulas are specified in [ecology-contract.md](ecology-contract.md).
Neither sample-level map is stored in the artifact; only the per-cell
aggregates are.

## 6. `entities`

An array of `Entity` objects in creation order. Each has:

| JSON member | Type | Presence | Meaning |
|---|---|---|---|
| `id` | string | always | Unique ID; settlements use their settlement ID, generated entities use `entity-%04d` |
| `kind` | string | always | Open-vocabulary kind: `settlement`, `person`, `people`, `polity`, `institution`, `office`, or another name |
| `name` | string | omitted when empty | Display name |
| `created_days` | integer | always | When the entity came into being |
| `attributes` | object of string to string | omitted when empty | Extra stable data |

A polity or people does not need a territory; territorial relationships are `relations`, not fields. Entities are not created for built-in things without a relation: settlement entities are created at founding. Every settlement also gets its society entities at founding: a `council` institution, a `speaker` office, and a `speaker` person; a literate settlement also gets a `chronicle` institution, a `keeper` office, and a `keeper` person. These are created silently and covered by `settlement_founded`; see [society-contract.md](society-contract.md) and [entity-contract.md](entity-contract.md).

## 7. `relations`

An array of `Relation` objects in creation order. Each has:

| JSON member | Type | Presence | Meaning |
|---|---|---|---|
| `id` | string | always | Unique ID, `relation-%04d` |
| `kind` | string | always | Open-vocabulary relation kind |
| `from` | string | always | Source entity ID |
| `to` | string | always | Target entity ID |
| `from_days` | integer | always | When the relation began |
| `to_days` | integer | omitted when 0 | When it ended; 0 means it still holds |
| `strength` | number | always | 0 to 1 |
| `attributes` | object of string to string | omitted when empty | Extra stable data |

Standard relation kinds: `member_of` (member to group; no territory implied), `subject_of` (subject to polity or institution), `controls` (polity/institution to place; optional and non-exclusive), `claims` (polity/institution to place), `meets_at` (group to place; no control), `holds_office` (person to office), `office_of` (office to institution), `located_at` (institution to settlement or place).

A relation holds on the half-open interval `[from_days, to_days)`; `to_days` 0 means it still holds. Ended relations are kept in the array; active-at-time queries use the interval. The society chains use `holds_office`, `office_of`, and `located_at` with `from_days` equal to the founding time, `to_days` 0, and `strength` 1; see [entity-contract.md](entity-contract.md) and [society-contract.md](society-contract.md).

## 8. `beliefs`

An array of first-class `Belief` objects in creation order. Each has:

| JSON member | Type | Presence | Meaning |
|---|---|---|---|
| `id` | string | always | Unique ID, `belief-%04d` |
| `holder` | string | always | Entity ID holding the belief |
| `proposition` | string | always | What the belief is about; built-ins use `population`, `famine_cause`, and `famine_nearby` |
| `numeric` | number | omitted when 0 | Numeric content |
| `label` | string | omitted when empty | Categorical content |
| `confidence` | number | always | 0 to 1 |
| `uncertainty` | number | omitted when 0 | confidence-weighted population standard deviation of accounts |
| `source` | string | always | `founding`, `census`, `observation`, `myth`, `gm`, `telling` |
| `as_of_days` | integer | always | When the belief was last updated |
| `provenance` | string[] | omitted when empty | Event IDs the belief derives from |
| `accounts` | array | always | One entry per report; never empty |

One holder has at most one belief per proposition. Snapshots carry the beliefs in force at their time, so as-of belief queries read the snapshot rather than the current `beliefs` array.

### 8a. `BeliefAccount`

Each account has: `telling` (omitted when empty), `origin_event` (omitted when empty), `event` (omitted when empty), `label` (omitted when empty), `numeric` (omitted when 0), `confidence` (always), `received_days` (always).

## 9. `tellings`

An array of `Telling` objects in creation order (see [information-contract.md](information-contract.md)). Each has:

| JSON member | Type | Presence | Meaning |
|---|---|---|---|
| `id` | string | always | Unique ID, `telling-%04d` |
| `origin_event` | string | omitted when empty | Event that started the telling (empty for a GM telling) |
| `from`, `to` | string | always | Sending and receiving settlement IDs |
| `proposition` | string | always | What is asserted; `famine_nearby` for famine news, any proposition for `Tell` |
| `label` | string | omitted when empty | Categorical content, e.g. `famine` |
| `numeric` | number | omitted when 0 | Numeric content, e.g. famine deaths or a drifted value |
| `confidence` | number | always | Confidence of this hop, 0 to 1 |
| `channel` | string | always | `overland` |
| `hops` | integer | always | Edges traversed, at least 1 |
| `sent_days`, `arrives_days` | integer | always | Day sent and earliest arrival day |
| `delivered` | bool | always | Whether the receiver has processed it |
| `sent_event`, `arrived_event` | string | omitted when empty | Journal event IDs for this hop |

The transport graph itself is not stored; `Read` rebuilds it from the settlement positions and the config.

### 9a. `records`

An array of `Record` objects in creation order. Each has: `id` (always), `event_id` (always), `event_type` (always), `author` (omitted when empty), `medium` (always), `claim` (omitted when empty), `numeric` (omitted when 0), `label` (omitted when empty), `as_of_days` (always).

## 10. `events`

Each event is an array entry with these members in order (omitted when empty:
`subjects`, `author`, `before`, `after`, `cause`, `contributors`, `reason`,
`detail`):

`id` (string), `branch` (string), `sequence` (integer), `time_days`
(integer), `type` (string), `subjects` (string[]), `author` (string), `before`
(Field[]), `after` (Field[]), `cause` (string), `contributors` (string[]),
`reason` (string), `importance` (number), `recorded` (bool), `evidence`
(string), `detail` (object of string to string).

`author` is the chronicle institution that recorded the event, when one was
resolved at emit time; it is omitted when empty. Each `Field` is
`{"name": string, "value": number}`.

The event types, their `before`/`after` fields, and their recording and
belief rules are specified in [event-schema.md](event-schema.md).

## 10a. `changes`

Each entry is a `Change` audit receipt, in recording order, with these
members in order (omitted when empty: `before_scarcity`, `after_scarcity`,
`events`):

`time_days` (integer), `mechanism` (string), `subject` (string), `changes`
(FieldChange[]), `before_scarcity` (string[]), `after_scarcity` (string[]),
`events` (string[]), `reason` (string).

`changes` is always an array; it is `[]` when only `scarcity` changed. Each
`FieldChange` is `{"name": string, "before": number, "after": number}`; the
names are `population`, `capacity`, `food`, `water`, `fuel`, `game`, `forest`,
`need_satisfaction`, or `belief.<proposition>.confidence`. `mechanism` is the
registered mechanism name that made the change. `subject` is the entity ID
whose state changed. `events` lists journal event IDs emitted by that
mechanism for that subject in that step.

The full rules for capture, querying, contributors, and belief decay are in
[audit-contract.md](audit-contract.md).

## 11. `settlements`

Each entry has these members in order:

| JSON member | Type | Meaning |
|---|---|---|
| `id` | string | `settlement-%04d` |
| `name` | string | cosmetic generated name |
| `cell` | integer | substrate cell index |
| `lat_deg`, `lon_deg` | number | cell centre, degrees |
| `population` | number | people |
| `resources` | array | always three entries in fixed order `food`, `water`, `fuel`; each is `{"kind": string, "stock_person_years": number}`, stock in person-years |
| `game` | number | wild animal density of the settlement's cell, 0 to 1 |
| `forest` | number | forest/wood density of the settlement's cell, 0 to 1 |
| `need_satisfaction` | number | least resource satisfaction of the last step, 0 to 1; 1 at founding |
| `scarcity` | string[] | omitted when empty; resources whose available supply was below demand in the last step, in fixed order |
| `capacity_persons` | number | carrying capacity |
| `founded_days` | integer | founding time |
| `abandoned` | bool | emptied |
| `last_poor_harvest_event` | string | omitted when empty |
| `last_famine_event` | string | omitted when empty |
| `last_scarcity_event` | string | omitted when empty; the most recent `scarcity` event affecting the settlement |

The `food_person_years` member was removed in format version 9; food is the
first entry of `resources`. Format version 10 added `game` and `forest`, always
written as numbers (never `null`). Format version 11 added
`last_scarcity_event` and the `migration` mechanism with satellite founding.
Format version 12 removed `literate` from settlements (literacy is now the
active chronicle chain in `entities`/`relations`), added `author` to events,
and added the society entities and relations and the `conflict` mechanism.
Format version 13 added the top-level `changes` audit array and the
`belief-decay` mechanism; the settlement fields are unchanged.
Resource formulas and the scarcity event are in
[needs-contract.md](needs-contract.md); the dynamic game and forest stocks are
in [ecology-dynamics-contract.md](ecology-dynamics-contract.md); migration and
satellite founding are in [migration-contract.md](migration-contract.md);
institutions, offices, people, and raids are in
[society-contract.md](society-contract.md).

The number of settlements is not fixed after time 0: the `migration` mechanism
can found satellites, appending to `settlements`, increasing `next_settlement`,
and adding to later snapshots. Snapshot `settlements` arrays therefore may grow
over time; the time-0 snapshot holds only the initial settlements.

Beliefs about a settlement are not fields here: they live in the belief store (section 8) and in each snapshot's `beliefs`.

## 12. `snapshots`

Each entry: `time_days` (integer), `sequence` (integer), `settlements` (array
of `Settlement`), `beliefs` (array of `Belief`), `total_population` (number).

The first snapshot is at time 0; one is appended after each step. The last
snapshot's `time_days` **must** equal the top-level `time_days`.

## 13. `patches`

An object keyed by settlement ID. Each `Patch` has `settlement` (string),
`created_at_days` (integer), and `households` (array of `Household`).

Each `Household` has `id` (integer, 1-based within the patch), `members`
(integer), and `workers` (integer).

## 14. Validation on read

`Read` checks, in this order:

1. The bytes decode as one JSON value and have no trailing non-whitespace data;
   otherwise the error wraps `ErrCorrupt`.
2. `magic == "SIMU"`; otherwise `ErrNotArtifact`.
3. `format_version == 13`; otherwise `ErrUnsupportedVersion`.
4. `mechanisms` equals this build's registered mechanisms in count, name,
   phase, and stream; otherwise `ErrMechanismMismatch`.
5. `Config.Validate()` passes; otherwise `ErrCorrupt`.
6. `substrate` is present and has at least one cell; otherwise `ErrCorrupt`.
   Every cell must then have a known non-empty `biome`, finite `flora` and
   `fauna` in `[0, 1]`, and finite non-negative `capacity`;
   `flora_attribute` must be empty or `"flora"`, and `fauna_attribute` empty
   or `"fauna"`; otherwise `ErrCorrupt`.
7. `branch` is non-empty; otherwise `ErrCorrupt`.
8. `snapshots` is non-empty and its last entry's `time_days` equals the
   top-level `time_days`; otherwise `ErrCorrupt`.
9. `sequence` equals the number of events; otherwise `ErrCorrupt`.
10. For event `i` (0-based), `id` is non-empty and `sequence` is `i+1`;
    otherwise `ErrCorrupt`.
11. Every entity has a non-empty, unique `id` and a non-empty `kind`;
    otherwise `ErrCorrupt`.
12. Every event with a non-empty `author` names an entity in the artifact;
    otherwise `ErrCorrupt`.
13. Every relation has non-empty `id`, `kind`, `from`, and `to`; both
    endpoints are entities in the artifact; `strength` is finite and in
    `[0, 1]`; and `to_days` is 0 or at least `from_days`; otherwise
    `ErrCorrupt`.
14. Every top-level belief has a non-empty unique `id`, a holder that is an
    entity in the artifact, a non-empty `proposition`, a finite `numeric`, and
    `confidence` in `[0, 1]`, a finite non-negative `uncertainty`, and a
    non-empty `accounts` array; each account has a `confidence` in `[0, 1]` and
    a finite `numeric`; the same holds for every belief in every snapshot;
    otherwise `ErrCorrupt`.
15. Every telling has a non-empty unique `id`, endpoints that are entities in
    the artifact, a non-empty `proposition` and `channel`, `confidence` finite
    in `[0, 1]`, at least 1 hop, and `arrives_days > sent_days`; otherwise
    `ErrCorrupt`.
16. Every record has a non-empty unique `id`, a non-empty `medium`, an
    `event_id` that exists among the artifact's events, and an `author` that is
    empty or an entity in the artifact; otherwise `ErrCorrupt`.
17. Every audit change has a non-empty registered mechanism name, a subject
    that is an entity in the artifact, a non-negative time, field changes with
    non-empty names and finite `before`/`after` values, unique known resource
    kinds in `before_scarcity`/`after_scarcity`, and event references that
    exist among the artifact's events; otherwise `ErrCorrupt`.
18. Every top-level settlement and every snapshot settlement has exactly three
    `resources` entries whose kinds are `food`, `water`, `fuel` in that order,
    each stock finite and non-negative, finite `game` and `forest` in `[0, 1]`,
    a finite `need_satisfaction` in `[0, 1]`, and a `scarcity` list of unique
    known resource kinds; otherwise `ErrCorrupt`. `last_scarcity_event` is an
    optional event ID string and gets no extra numeric validation.

All errors wrap one of the sentinels `ErrNotArtifact`, `ErrUnsupportedVersion`,
`ErrMechanismMismatch`, or `ErrCorrupt`, so `errors.Is` works.

## 15. Determinism

`Write` is deterministic for equal engine state: no clock is read, maps are
encoded with sorted keys, and all slices are in deterministic (creation,
founding, journal, or time) order. Equal worlds, configs, and command
sequences produce equal bytes on one CPU architecture; ARM and AMD may differ
in floating-point rounding, as throughout this repository. The artifact
records the mechanism schedule so a different build cannot silently continue
a history. Beliefs are stored in snapshots per time, so an as-of belief query
reads the snapshot at or before the requested day.
