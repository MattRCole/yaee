# Needs, resources, and scarcity contract

Multi-resource needs (food, water, fuel), scarcity events, and need-dependent
population dynamics. Implemented in `simulation/resources.go`,
`simulation/engine.go` (`stepSubsistence`), `simulation/config.go`,
`simulation/event.go`, and validated in `simulation/artifact.go`.

Normative words: **must**, **should**, **may**.

## 1. Resources

`simulation/resources.go`:

```go
type ResourceKind string

const (
    ResourceFood  ResourceKind = "food"
    ResourceWater ResourceKind = "water"
    ResourceFuel  ResourceKind = "fuel"
)

// ResourceStock is one consumable stock of a settlement, in person-years.
type ResourceStock struct {
    Kind  ResourceKind `json:"kind"`
    Stock float64      `json:"stock_person_years"`
}
```

The fixed resource order everywhere (stock lists, scarcity lists, event fields,
event emission) is:

| Order | Constant | JSON value | Unit |
|---|---|---|---|
| 1 | `ResourceFood` | `food` | person-years |
| 2 | `ResourceWater` | `water` | person-years |
| 3 | `ResourceFuel` | `fuel` | person-years |

`Settlement.Resources` (`resources`) always has exactly three entries in that
order. `Settlement.NeedSatisfaction` (`need_satisfaction`) is the least
resource satisfaction of the last step, in `[0, 1]` (1 at founding).
`Settlement.Scarcity` (`scarcity`, omitted when empty) lists the resources
whose available supply was below demand in the last step, in fixed order.
`Settlement.LastScarcity` (`last_scarcity_event`, omitted when empty) is the ID
of the most recent `scarcity` event affecting the settlement.

## 2. Config fields

Added to `Config` (defaults, ranges, and units):

| Field | JSON | Default | Range | Unit / meaning |
|---|---|---|---|---|
| `WaterConsumptionPerCapita` | `water_consumption_per_capita` | 1 | > 0 | person-years of water per person per year |
| `WaterYieldPerCapita` | `water_yield_per_capita` | 1.5 | > 0 | person-years of water per person per year at supply factor 1 |
| `FuelConsumptionPerCapita` | `fuel_consumption_per_capita` | 1 | > 0 | person-years of fuel per person per year |
| `FuelYieldPerCapita` | `fuel_yield_per_capita` | 1.5 | > 0 | person-years of fuel per person per year at supply factor 1 |
| `ScarcityMortality` | `scarcity_mortality` | 0.1 | finite, `[0, 1]` | share of population that dies in one step at total absence of water or fuel |

Existing fields reused:

| Field | JSON | Default | Meaning |
|---|---|---|---|
| `ConsumptionPerCapita` | `consumption_per_capita` | 1 | food eaten per person per year, person-years; > 0 |
| `YieldPerCapita` | `yield_per_capita` | 1.05 | food produced per person per year at harvest index 1; >= 0 |
| `StorageYears` | `storage_years` | 3 | years of demand storable for **each** resource; > 0 |

`Config.Validate` returns an error wrapping `ErrInvalidConfig` naming each bad
field. `Validate` checks `!(x > 0)` for the four per-capita water/fuel fields
(so NaN and zero are rejected) and `finite && [0, 1]` for `ScarcityMortality`.

Command flags (`simulation run`), with the same defaults:

| Flag | Config field | Type | Default |
|---|---|---|---|
| `-water-consumption` | `WaterConsumptionPerCapita` | float64 | 1 |
| `-water-yield` | `WaterYieldPerCapita` | float64 | 1.5 |
| `-fuel-consumption` | `FuelConsumptionPerCapita` | float64 | 1 |
| `-fuel-yield` | `FuelYieldPerCapita` | float64 | 1.5 |
| `-scarcity-mortality` | `ScarcityMortality` | float64 | 0.1 |

## 3. Founding

For each settlement founded with population `pop`:

| Resource | Founding stock |
|---|---|
| food | `pop * initialFoodYears` (`initialFoodYears = 1`) |
| water | `pop * WaterConsumptionPerCapita` |
| fuel | `pop * FuelConsumptionPerCapita` |

At founding `NeedSatisfaction = 1` and `Scarcity = nil` (omitted from JSON).
The resources are stored in fixed order food, water, fuel.

## 4. Per-step formulas

The `subsistence` mechanism visits each active settlement with positive
population in founding order. It draws the harvest index exactly as before:
`harvest = clamp(Normal(HarvestMean, HarvestStdDev), 0.05, 2.5)` from
`newStream(Seed, 2, settlementIndex, stepIndex)`, and emits `poor_harvest`
when `harvest < PoorHarvestThreshold` exactly as before.

Let `pop` be the settlement's population at the start of its step, before any
deaths, and `cell = Substrate.Cells[s.Cell]`. Let `stockBefore_r` be the stock
of resource `r` from the previous step. For each resource `r` in fixed order
food, water, fuel:

```
demand_food  = pop * ConsumptionPerCapita
demand_water = pop * WaterConsumptionPerCapita
demand_fuel  = pop * FuelConsumptionPerCapita

production_food  = pop * YieldPerCapita * harvest
                   + pop * GameYieldPerCapita * clamp01(s.Game)
production_water = pop * WaterYieldPerCapita * (0.5 + 0.5 * clamp01(cell.Freshwater))
production_fuel  = pop * FuelYieldPerCapita  * (0.5 + 0.5 * clamp01(s.Forest))

available_r    = stockBefore_r + production_r
satisfaction_r = 1 if demand_r <= 0, else clamp01(available_r / demand_r)
shortfall_r    = max(0, demand_r - available_r)
stockAfter_r   = min(max(0, available_r - demand_r), StorageYears * demand_r)
```

`clamp01(x)` is 0 below 0, 1 above 1, and `x` in between.
`NeedSatisfaction = min(satisfaction_food, satisfaction_water,
satisfaction_fuel)`.

`StorageYears * demand_r` is the per-resource storage capacity.
`Settlement.Capacity` (`capacity_persons`) is the carrying capacity in persons
from the substrate ecology (`docs/ecology-contract.md`) and is not changed by
the needs model, except by materialization's existing revision rule.

`Settlement.Game` (`game`) and `Settlement.Forest` (`forest`) are dynamic
0..1 stocks updated by the `ecology` mechanism before subsistence; food
production adds wild food from `s.Game` and fuel production reads `s.Forest`
instead of the static cell flora. Their regeneration, harvesting, depletion
events, and config fields are in
[ecology-dynamics-contract.md](ecology-dynamics-contract.md).

### Deaths

- **Food**: when `shortfall_food > 0` (equivalently `stockBefore_food +
  production_food - demand_food < 0`), the existing famine rule applies,
  unchanged:
  - `deaths = min(pop, shortfall_food / ConsumptionPerCapita)`
  - population drops by `deaths`; food stock becomes 0.
  - `famine` event with `before` (`population`, `food` = stock before),
    `after` (`population`, `food` = 0, `deaths`), `cause` =
    `Settlement.LastPoorHarvest` when non-empty (else empty), reason `food
    stock exhausted` or `food stock exhausted with no recorded poor harvest`,
    importance 0.85, `recorded = isLiterate(settlementID)`, evidence `derived`,
    and detail `settlement`, `deaths`, `harvest`.
  - `Settlement.LastFamine` is set to the event ID and the `famine_cause`
    belief is updated exactly as before (active chronicle chain:
    `poor_harvest` at 0.7 when the cause is non-empty, else `unknown` at 0.3,
    source `observation`; no active chronicle chain: a myth cause at 0.4,
    source `myth`).
  - The `deaths` recorded for food in the scarcity event are these famine
    deaths.
- **Water, then fuel**: after food deaths, in the order water, then fuel, if
  `satisfaction_r < 1`:
  ```
  extraDeaths = min(currentPop, currentPop * ScarcityMortality * (1 - satisfaction_r))
  ```
  where `currentPop` is the population after the preceding deaths. Population
  drops by `extraDeaths`; the settlement's population never goes below 0. Food
  gets no extra scarcity mortality because its shortfall is already the
  famine's deaths.

### Growth

After all deaths, using the surviving population `s.Population` and
`s.NeedSatisfaction` of this step:

```
carryForest = clamp01(cell.Flora)
carryGame   = clamp01(cell.Fauna)
denom = 0.7 * carryForest + 0.3 * carryGame
ratio = 1 if denom <= 0 else clamp01((0.7 * clamp01(s.Forest) + 0.3 * clamp01(s.Game)) / denom)
effectiveCapacity = s.Capacity * ratio

if s.Population > 0 and effectiveCapacity > 0:
    growth = GrowthRatePerYear * s.Population * (1 - s.Population / effectiveCapacity)
    growth = max(0, growth)
    growth *= clamp01(s.NeedSatisfaction)
    if Settlement has famine_nearby belief with label "famine" and FamineFearGrowthPenalty > 0:
        growth *= 1 - FamineFearGrowthPenalty * clamp01(belief.Confidence)
    s.Population += growth
    if s.Population > s.Capacity: s.Population = s.Capacity
```

`s.Capacity` itself is not overwritten; `effectiveCapacity` is only used for
the logistic term. This replaces the old `foodYears = food / (pop *
ConsumptionPerCapita)` scaling with `NeedSatisfaction`. The logistic form, the
belief-based `FamineFearGrowthPenalty`, the clamp to base capacity, and patch
reconciliation (`reconcilePatch`) are unchanged.

## 5. Scarcity events

`EventScarcity EventType = "scarcity"` in `simulation/event.go`.

A `scarcity` event is emitted for a resource `r` in fixed order (food, water,
fuel) when both hold:

1. `satisfaction_r < 1` in this step; and
2. the previous `Settlement.Scarcity` did **not** contain `r` (transition into
   scarcity).

Consecutive scarce steps do not repeat the event. A resource that recovers
(a step with `satisfaction_r == 1`, so it leaves `Settlement.Scarcity`) and
later becomes scarce again emits a new event.

Exact fields:

| Field | Value |
|---|---|
| `type` | `scarcity` |
| `subjects` | `[settlement ID]` |
| `before` | omitted |
| `after` | `stock` = `stockAfter_r`; `production` = `production_r`; `demand` = `demand_r`; `satisfaction` = `satisfaction_r`; `deaths` = `deaths_r` (food: famine deaths; water/fuel: extra scarcity deaths), in that order |
| `cause` | for food scarcity: the `famine` event ID of the same step when there was one; otherwise empty |
| `reason` | `available supply below demand` |
| `importance` | 0.5 |
| `recorded` | `isLiterate(settlementID) && 0.5 >= 0.2`, i.e. active chronicle chain |
| `evidence` | `derived` |
| `detail` | `settlement`, `resource` (kind string), `stock_before`, `stock_after`, `production`, `demand`, `satisfaction`, `deaths` — floats formatted with `%.6f` |

`Settlement.Scarcity` is set to every resource with `satisfaction_r < 1` this
step, in fixed order, or `nil` when none. `Settlement.LastScarcity` is set to
the ID of the last `scarcity` event emitted for the settlement in the step (in
resource order food, water, fuel) and is kept across later steps until the next
scarcity event.

Event order within one settlement's step: `poor_harvest` (if any), `famine`
(if food shortfall), then `scarcity` events in resource order (food, water,
fuel) for transitions only.

## 6. Artifact fields and validation

`Settlement` JSON members, in order: `id`, `name`, `cell`, `lat_deg`,
`lon_deg`, `population`, `resources`, `game`, `forest`, `need_satisfaction`,
`scarcity` (omitted when empty), `capacity_persons`,
`founded_days`, `abandoned`, `last_poor_harvest_event` (omitted when empty),
`last_famine_event` (omitted when empty), `last_scarcity_event` (omitted when
empty). `food_person_years` no longer exists, and `literate` was removed in
format version 12 (literacy is the active chronicle chain in
`entities`/`relations`).

`resources` is always present and never `null`: an array of objects
`{"kind": <kind>, "stock_person_years": <number>}`. `need_satisfaction` is
always present as a number.

`Write` emits a three-entry `resources` array for every settlement and
snapshot settlement even if the in-memory field were nil (writing zero stocks
in fixed order). `Read` validates every top-level settlement and every snapshot
settlement with `ErrCorrupt` when:

- `resources` does not have exactly three entries, or its kinds are not
  `food`, `water`, `fuel` in that order (missing, extra, wrong order, or
  `null` all fail);
- any stock is NaN, infinite, or negative;
- `need_satisfaction` is NaN, infinite, or outside `[0, 1]`;
- `scarcity` contains an unknown kind (not `food`, `water`, or `fuel`) or a
  duplicate kind.

`Settlement.clone()` deep-copies `Resources` and `Scarcity`. Snapshots,
`Settlements()`, `Settlement(id)`, and `Branch` all use `clone()`, so no
snapshot or branch shares a resource slice with the live settlement or another
branch.

## 7. Limits

- Production and consumption are per-step rates in person-years; there is no
  within-step ordering of consumption beyond the fixed order for deaths and
  events.
- Water production reads the static `cell.Freshwater`. Game and forest are now
  dynamic per-settlement stocks updated by the `ecology` mechanism and used
  for food, fuel, and effective capacity; their limits (per-cell equivalence,
  no weather shocks, no cultivation, no species-level ecology) are in
  [ecology-dynamics-contract.md](ecology-dynamics-contract.md).
- Migration between settlements exists (see
  [migration-contract.md](migration-contract.md)) but carries no resources:
  people move while food, water, fuel, game, and forest stay with the
  settlement. There is no trade or other redistribution of resources between
  settlements.
- There are no institutions, technology, conflict, or other mechanisms that
  consume or produce resources.
- `NeedSatisfaction` is a single scalar (the minimum across the three
  resources) used for growth; there are no separate preference weights.
