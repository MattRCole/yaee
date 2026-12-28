# Dynamic game and forest stocks contract

How a settlement's wild game and forest stocks regenerate, are harvested,
journal depletion, and feed the needs model. Implemented in
`simulation/engine.go` (`Settlement`, `New`, `stepSubsistence`),
`simulation/mechanisms.go` (`PhaseEcology`, `ecologyMechanism`),
`simulation/config.go`, `simulation/event.go`, and validated in
`simulation/artifact.go`.

Normative words: **must**, **should**, **may**.

## 1. Settlement fields

`Settlement` carries, after `Resources` and before `NeedSatisfaction`:

| Field | JSON | Type | Range | Meaning |
|---|---|---|---|---|
| `Game` | `game` | number | `[0, 1]` | Wild animal density of the settlement's cell |
| `Forest` | `forest` | number | `[0, 1]` | Forest/wood density of the settlement's cell |

At founding (`New`) a settlement starts with:

```
Game   = clamp01(cell.Fauna)
Forest = clamp01(cell.Flora)
```

Both fields are scalars, so `Settlement.clone()` (and therefore
`Settlements()`, `Settlement(id)`, snapshots, and `Branch`) copies them
without special handling. `Write` always emits both members as JSON numbers and
never emits `null` for them.

## 2. The `ecology` mechanism

`PhaseEcology Phase = 5`, whose `String()` is `"ecology"`, runs before
`PhaseSubsistence` (10). `ecologyMechanism` is registered before
`subsistenceMechanism` in `init()`, with:

- `Name`: `"ecology"`
- `Phase`: `PhaseEcology` (5)
- `Stream`: 0 (it draws no random numbers)
- `Description`: `Regenerates and harvests each settlement's wild game and forest stocks and journals depletion.`

For each active (not `Abandoned`) settlement with `Population > 0`, in
founding order:

```
cell = Engine.substrate.Cells[s.Cell]
carryGame   = clamp01(cell.Fauna)
carryForest = clamp01(cell.Flora)
prevGame     = s.Game     (before this step's ecology update)
prevForest   = s.Forest   (before this step's ecology update)

// 1. Regenerate toward carrying density.
s.Game   = clamp01(s.Game   + GameRegeneration   * (carryGame   - s.Game))
s.Forest = clamp01(s.Forest + ForestRegeneration * (carryForest - s.Forest))

// 2. Harvest by population pressure.
pressure         = clamp01(s.Population / max(1, s.Capacity))
gameHarvestShare = clamp01(pressure * GameHarvestAtCapacity)
forestHarvestShare = clamp01(pressure * ForestHarvestAtCapacity)
s.Game   = clamp01(s.Game   * (1 - gameHarvestShare))
s.Forest = clamp01(s.Forest * (1 - forestHarvestShare))
```

`clamp01(x)` is 0 below 0, 1 above 1, and `x` in between. `s.Capacity` is the
settlement's base carrying capacity in persons, including any materialization
revision. Stocks can never leave `[0, 1]` or exceed the cell's carrying
density when starting at or below it.

The step order is therefore: `ecology` (phase 5) updates the stocks,
`subsistence` (phase 10) produces and consumes from them, `information` (15),
`census` (20), `migration` (25), `conflict` (27), and `settlement-fate` (30).
Migration moves people between settlements but carries no game or forest stocks
(see [migration-contract.md](migration-contract.md)); conflict changes
populations and food stocks but not game or forest (see
[society-contract.md](society-contract.md)).

## 3. Depletion events

Event constants in `simulation/event.go`:

```go
EventOverhunting   EventType = "overhunting"
EventDeforestation EventType = "deforestation"
```

After the stock update above, the mechanism emits an event on the transition
from at-or-above to below the threshold, and only then:

- **Overhunting**: `carryGame > 0`, `s.Game < carryGame * DepletionThreshold`,
  and `prevGame >= carryGame * DepletionThreshold`.
- **Deforestation**: `carryForest > 0`,
  `s.Forest < carryForest * DepletionThreshold`, and
  `prevForest >= carryForest * DepletionThreshold`.

Consecutive depleted steps do **not** repeat the event. A stock that recovers
to at or above `carry * DepletionThreshold` and later falls below it emits a
new event.

Exact fields:

| Field | `overhunting` | `deforestation` |
|---|---|---|
| `type` | `overhunting` | `deforestation` |
| `subjects` | `[settlement ID]` | `[settlement ID]` |
| `before` | omitted | omitted |
| `after` | `game` = `s.Game`; `carry_game` = `carryGame`; `harvest_share` = `gameHarvestShare`, in that order | `forest` = `s.Forest`; `carry_forest` = `carryForest`; `harvest_share` = `forestHarvestShare`, in that order |
| `cause` | empty | empty |
| `reason` | `game stock fell below DepletionThreshold of its carrying density` | `forest stock fell below DepletionThreshold of its carrying density` |
| `importance` | 0.5 | 0.5 |
| `recorded` | `isLiterate(settlementID) && 0.5 >= 0.2`, i.e. active chronicle chain | `isLiterate(settlementID) && 0.5 >= 0.2`, i.e. active chronicle chain |
| `evidence` | `derived` | `derived` |
| `detail` | `settlement`, `game`, `carry_game`, `harvest_share` — floats formatted `%.6f` | `settlement`, `forest`, `carry_forest`, `harvest_share` — floats formatted `%.6f` |

Within one settlement's ecology update, `overhunting` is emitted before
`deforestation`. Because `ecology` runs before `subsistence`, these events
precede the settlement's subsistence events (poor harvest, famine, scarcity) in
a step.

## 4. Use in the needs model (`stepSubsistence`)

Let `pop` be the settlement's population at the start of its subsistence step
and `cell = Substrate.Cells[s.Cell]`. Production is:

```
production_food  = pop * YieldPerCapita * harvest
                   + pop * GameYieldPerCapita * clamp01(s.Game)
production_water = pop * WaterYieldPerCapita * (0.5 + 0.5 * clamp01(cell.Freshwater))
production_fuel  = pop * FuelYieldPerCapita * (0.5 + 0.5 * clamp01(s.Forest))
```

The harvest index draw, `poor_harvest` event, demand, satisfaction,
shortfall, storage cap, famine, scarcity, and mortality formulas are
unchanged; see [needs-contract.md](needs-contract.md).

Growth uses an **effective capacity** derived from the dynamic stocks relative
to the cell's carrying densities:

```
carryForest = clamp01(cell.Flora)
carryGame   = clamp01(cell.Fauna)
denom = 0.7 * carryForest + 0.3 * carryGame
if denom <= 0:
    ratio = 1
else:
    ratio = clamp01((0.7 * clamp01(s.Forest) + 0.3 * clamp01(s.Game)) / denom)
effectiveCapacity = s.Capacity * ratio
```

`s.Capacity` is **not** overwritten: materialization's revision stays on the
base capacity and the ratio is applied only to this step's logistic growth.
When `effectiveCapacity > 0`:

```
growth = GrowthRatePerYear * s.Population * (1 - s.Population / effectiveCapacity)
growth = max(0, growth)
growth *= clamp01(s.NeedSatisfaction)
if famine_nearby belief has label "famine" and FamineFearGrowthPenalty > 0:
    growth *= 1 - FamineFearGrowthPenalty * clamp01(belief.Confidence)
s.Population += growth
if s.Population > s.Capacity:
    s.Population = s.Capacity
```

When `effectiveCapacity <= 0` (or population is not positive), growth is 0.
The weights 0.7 and 0.3 are `FloraCapacityWeight` and `FaunaCapacityWeight`
from `simulation/ecology.go`, matching the carrying-capacity formula in
[ecology-contract.md](ecology-contract.md).

## 5. Config fields

Added to `Config`, in this JSON order after `lake_min_depth_km`:

| Field | JSON | Default | Range | Unit / meaning |
|---|---|---|---|---|
| `GameRegeneration` | `game_regeneration` | 0.1 | finite, `[0, 1]` | Share of the gap to the cell's fauna carrying density regenerated per step |
| `ForestRegeneration` | `forest_regeneration` | 0.1 | finite, `[0, 1]` | Share of the gap to the cell's flora carrying density regenerated per step |
| `GameHarvestAtCapacity` | `game_harvest_at_capacity` | 0.5 | finite, `[0, 1]` | Share of game stock harvested per step when population equals capacity |
| `ForestHarvestAtCapacity` | `forest_harvest_at_capacity` | 0.3 | finite, `[0, 1]` | Share of forest stock harvested per step when population equals capacity |
| `GameYieldPerCapita` | `game_yield_per_capita` | 0.1 | finite, `>= 0` | Wild food produced per person per year at game density 1, person-years |
| `DepletionThreshold` | `depletion_threshold` | 0.5 | finite, `> 0` and `<= 1` | Share of carrying density below which a stock is depleted and journals its event |

`Config.Validate` returns an error wrapping `ErrInvalidConfig` naming each bad
field. Rejected values include negative, above-1 (where `[0, 1]` applies), NaN,
and ±Inf.

Command flags for `simulation run`:

| Flag | Config field | Type | Default |
|---|---|---|---|
| `-game-regeneration` | `GameRegeneration` | float64 | 0.1 |
| `-forest-regeneration` | `ForestRegeneration` | float64 | 0.1 |
| `-game-harvest-at-capacity` | `GameHarvestAtCapacity` | float64 | 0.5 |
| `-forest-harvest-at-capacity` | `ForestHarvestAtCapacity` | float64 | 0.3 |
| `-game-yield` | `GameYieldPerCapita` | float64 | 0.1 |
| `-depletion-threshold` | `DepletionThreshold` | float64 | 0.5 |

## 6. Artifact and validation

- Module `Version` is `0.13.0-alpha` and `ArtifactFormatVersion` is `12`.
- `Settlement` JSON members are, in order: `id`, `name`, `cell`, `lat_deg`,
  `lon_deg`, `population`, `resources`, `game`, `forest`, `need_satisfaction`,
  `scarcity` (omitted when empty), `capacity_persons`,
  `founded_days`, `abandoned`, `last_poor_harvest_event` (omitted when empty),
  `last_famine_event` (omitted when empty), `last_scarcity_event` (omitted when
  empty). `literate` was removed in format version 12; literacy is the active
  chronicle chain in `entities`/`relations`.
- `Read` rejects with `ErrCorrupt` any top-level settlement or snapshot
  settlement whose `game` or `forest` is NaN, infinite, or outside `[0, 1]`.

The full artifact layout is in [artifact.md](artifact.md).

## 7. Tests

`simulation/ecology_dynamics_test.go` covers founding stock values, mechanism
order, regeneration with zero pressure, depletion under pressure and bounds,
transition-only depletion events (including consecutive steps, recovery, a
second fall, fields, detail, and literacy), wild food production and
population response, forest-driven fuel production and scarcity, effective
capacity growth, deterministic bytes, artifact round trip, branch isolation,
snapshot values, and corrupt artifact rejection.

## 8. Limits

- Game and forest live on the settlement, not on the substrate cell. Satellite
  founding only targets unoccupied cells, so each founded settlement has its
  own cell; migration (see [migration-contract.md](migration-contract.md)) moves
  people without carrying game or forest stocks. If several settlements ever
  share a cell or stocks move between settlements (trade, conflict), this model
  must be revisited.
- There are no weather, drought, fire, disease, or other stochastic
  environmental shocks to the stocks yet; regeneration is deterministic.
- Wild game and forest are aggregate densities, not species or age classes.
  There is no cultivation, planting, or game management, and no spatial
  competition between neighbouring settlements.
- Dynamic stocks affect food production, fuel production (through `s.Forest`),
  and effective carrying capacity. Water production still uses the static
  `cell.Freshwater`.
- Abandoned settlements or settlements with population 0 are not updated by
  the ecology mechanism.
