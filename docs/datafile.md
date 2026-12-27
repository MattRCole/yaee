# Datafile format

This document specifies version 1 of the `yaee` datafile.
It is complete: a reader can be written from it without any other source.

A datafile holds one generated world: the samples spread over a sphere, the triangulation that connects them, and named data for each sample.
The Go functions `yaee.Write` and `yaee.Read` write and read it.

The conventional file name extension is `.yaee`.
Nothing depends on it.

## Conventions

- The file is a sequence of bytes.
  Offsets and lengths are in bytes.
- Every multi-byte number is **little-endian**.
  There is no padding or alignment anywhere.
- The file is not compressed.
- The same world always encodes to the same bytes.
  The file holds no timestamp, host name, or other data that is not part of the world.

| Type | Width | Encoding |
|------|-------|----------|
| `u8` | 1 | Unsigned integer |
| `u32` | 4 | Unsigned integer, little-endian |
| `u64` | 8 | Unsigned integer, little-endian |
| `i32` | 4 | Signed two's complement integer, little-endian |
| `f32` | 4 | IEEE 754 binary32, little-endian |
| `f64` | 8 | IEEE 754 binary64, little-endian |
| `bytes[n]` | n | n bytes, as they are |

Lengths are in kilometres (km) and times in millions of years (My).

### Provenance and uncertainty

Except for `META`, each value in the file is either YAEE simulation state or a
deterministic summary/derivation of YAEE state, as specified for its field or
section. `META.library_version` identifies the producing library, and
`META.config` records its run parameters; neither asserts that a configured
process occurred at a particular place. The file contains no downstream
scenario assumptions, independent geological observations, confidence scores,
or statistical uncertainty estimates. Its outputs are YAEE model results, not
independently validated geology.

The format records no quantified uncertainty model. Resolution limits,
approximations, and unmodeled quantities are stated in the relevant section.
Where a value can be unavailable, its section defines the availability flag,
sentinel, or omission rule. A zero sentinel must not be interpreted as a valid
zero when that rule says the value is unavailable; an absent optional section
or legacy attribute means data is unavailable, not zero.

## Structure

A file is a 12-byte header followed by sections, the last of which has the kind `END `.

```text
file    = header section ... section
header  = identifier version
section = kind length payload checksum
```

### Header

| Offset | Width | Type | Field | Value |
|--------|-------|------|-------|-------|
| 0 | 8 | `bytes[8]` | identifier | The ASCII text `YAEEDATA`: hexadecimal `59 41 45 45 44 41 54 41` |
| 8 | 4 | `u32` | format version | `1` |

### Section

Every section has the same envelope.
Offsets are from the start of the section; L is the payload length.

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `bytes[4]` | kind | Four ASCII characters naming what the payload holds |
| 4 | 8 | `u64` | length | L, the number of bytes in the payload. May be 0 |
| 12 | L | `bytes[L]` | payload | Laid out as the kind requires |
| 12 + L | 4 | `u32` | checksum | CRC-32 of the 12 + L bytes before it: kind, length, and payload |

The next section, if any, starts at offset 16 + L.

The checksum is the CRC-32 used by zlib, gzip, and PNG (CRC-32/ISO-HDLC): polynomial `0x04C11DB7`, reflected input and output (reflected polynomial `0xEDB88320`), initial value `0xFFFFFFFF`, final XOR `0xFFFFFFFF`.
The CRC-32 of the nine ASCII bytes `123456789` is `0xCBF43926`.
It is what `zlib.crc32` returns in Python, `crc32.ChecksumIEEE` in Go, and `java.util.zip.CRC32` in Java.

### Section kinds and their order

A file written by `Generate` has these sections, in this order (unchanged since version 1.12.0):

| Order | Kind | Hexadecimal | Count | Payload |
|-------|------|-------------|-------|---------|
| 1 | `META` | `4d 45 54 41` | 1 | The library version and the configuration, as JSON |
| 2 | `SMPL` | `53 4d 50 4c` | 1 | Sample positions |
| 3 | `TRIS` | `54 52 49 53` | 1 | Triangles |
| 4 | `PLAT` | `50 4c 41 54` | 0 or 1 | Final motion of each tectonic plate |
| 5 | `COLL` | `43 4f 4c 4c` | 0 or 1 | Historical continental collision records |
| 6 | `PLIN` | `50 4c 49 4e` | 0 or 1 | Stable plate identities and lifecycle events |
| 7 | `PMOT` | `50 4d 4f 54` | 0 or 1 | Time-resolved stable-identity plate rotations |
| 8 | `SFRN` | `53 46 52 4e` | 0 or 1 | Per-step YAEE-model subduction-front snapshots |
| 9 | `TEVT` | `54 45 56 54` | 0 or 1 | Event-time collision/accretion and rift-split snapshots |
| 10 | `DPRX` | `44 50 52 58` | 0 or 1 | Collision-closure and rift-opening displacement proxies |
| 11 | `CRDM` | `43 52 44 4d` | 0 or 1 | Final sample-to-material-origin cohort map and cohort lifecycle records |
| 12 | `PATH` | `50 41 54 48` | 0 or 1 | Final plate-boundary and shoreline splines |
| 13 | `BKIN` | `42 4b 49 4e` | 0 or 1 | Final relative kinematics at boundary PATH controls |
| 14 | `ATTR` | `41 54 54 52` | 0 or more | One per-sample attribute each |
| 15 | `END ` | `45 4e 44 20` | 1 | Empty. The fourth character is a space |

A later version of the library may add sections of other kinds, anywhere between the header and `END `, without changing the format version.
A reader must skip a section whose kind it does not know; see "Reading a file".
Files written before library version 1.2.0 do not have `PLAT`.
`Write` omits `PLAT` when `World.PlateMotions` is empty; `Generate` always supplies it.
`Write` omits `COLL` when `World.CollisionHistory` is empty; `Generate` supplies it only when at least one terrane was accreted in a collision.
`Write` omits `PATH` when `World.Paths` is nil; `Generate` always supplies it, including when there are no boundary or shoreline paths.
When `World.Paths` is non-nil, `World.Junctions` must also be non-nil; either slice may be empty.
`Write` omits `BKIN` when `World.BoundaryKinematics` is nil; `Generate` always supplies it, including when there are no boundary paths.
Files written before library version 1.6.0 do not have `BKIN`.
Files written before library version 1.7.0 do not have `PLIN`.
`Write` omits `PLIN` when `World.PlateLineage` is nil; `Generate` always supplies it, including when there are no lifecycle events after initial plate creation.
Files written before library version 1.8.0 do not have `PMOT`.
`Write` omits `PMOT` when `World.PlateMotionHistory` is nil; `Generate` always supplies it, including an empty history when `duration_my` is 0.
Files written before library version 1.9.0 do not have `SFRN`.
`Write` omits `SFRN` when `World.SubductionFrontHistory` is nil; `Generate` always supplies it, including an empty history when no front was detected or `duration_my` is 0.
Files written before library version 1.10.0 do not have `TEVT`.
`Write` omits `TEVT` when `World.TectonicEventHistory` is nil; `Generate` always supplies it, including an empty history when no supported event occurred or `duration_my` is 0.
Files written before library version 1.11.0 do not have `DPRX`.
`Write` omits `DPRX` when `World.DeformationHistory` is nil; `Generate` always supplies it, including empty proxy lists.
Files written before library version 1.12.0 do not have `CRDM`.
`Write` omits `CRDM` when `World.CrustDomainHistory` is nil; `Generate` always supplies it.

### Reading a file

This is what the library's reader does. A reader that follows it accepts every file the library writes and every file a later version writes with format version 1.

1. Read the 12-byte header. If the identifier differs, the input is not a datafile. If the format version is not 1, the reader cannot read the file. Stop in either case.
2. Read sections one after another until the `END ` section. For each: read the kind and the length L, then L bytes of payload, then the checksum. L has no stated limit and may be wrong in a damaged file, so do not allocate L bytes before the data arrives.
3. Compute the checksum of every section, including one that will be skipped. If it differs from the one recorded, the file is corrupt: stop.
4. Act on the kind:
   - `META`, `SMPL`, `TRIS`: decode the payload. A second section of the same kind makes the file corrupt.
   - `PLAT`: corrupt if no `SMPL` section has been read, if a second `PLAT` section has been read, if P is 0 or greater than N, or if the payload length is not exactly 4 + 32 × P.
   - `COLL`: corrupt if no `SMPL` section has been read, if a second `COLL` section has been read, or if its payload is invalid as specified below.
   - `PLIN`: corrupt if no `SMPL` section has been read, if a second `PLIN` section has been read, or if its payload is invalid as specified below.
    - `PMOT`: corrupt if no `SMPL` section has been read, if a second `PMOT` section has been read, or if its payload is invalid as specified below. Its stable-identity and timeline checks are made at `END `, so `PLIN` may appear later.
    - `SFRN`: corrupt if no `SMPL` section has been read, if a second `SFRN` section has been read, or if its payload is invalid as specified below. Its participant and motion-interval checks are made at `END `, so `PLIN` and `PMOT` may appear later.
    - `TEVT`: corrupt if no `SMPL` section has been read, if a second `TEVT` section has been read, or if its payload is invalid as specified below. Its event-reference checks are made at `END `, so `PLIN` and `COLL` may appear later.
    - `DPRX`: corrupt if no `SMPL` section has been read, if a second `DPRX` section has been read, or if its payload is invalid as specified below. Its event-reference checks are made at `END `, so `PLIN`, `COLL`, and `TEVT` may appear later.
    - `CRDM`: corrupt if no `SMPL` section has been read, if a second `CRDM` section has been read, or if its payload is invalid as specified below. Its sample-type and event-reference checks are made at `END `, so `ATTR`, `PLIN`, and `COLL` may appear later.
    - `PATH`: corrupt if no `SMPL` section has been read, if a second `PATH` section has been read, or if its payload is invalid as specified below.
    - `BKIN`: corrupt if no `SMPL` section has been read, if a second `BKIN` section has been read, or if its payload is invalid as specified below.
    - `TRIS` and `ATTR`: corrupt if no `SMPL` section has been read, because N is not known.
    - `ATTR`: corrupt if A is 0, C is 0, the name or the unit is not valid UTF-8, or an earlier `ATTR` section had the same name. These are checked before the element type, so they apply to an attribute that is then skipped. If the element type code is known, the payload length must be exactly as `ATTR` states.
    - `END `: corrupt if L is not 0, or if `META`, `SMPL`, or `TRIS` has not been read. Otherwise the file is complete: stop, and read nothing after the section's checksum. Bytes that follow are not part of the file.
    - Any other kind: skip the section.
5. If the input ends before the checksum of the `END ` section has been read, the file is truncated.

The reader enforces no order of sections beyond step 4. It accepts `META` after `SMPL`, and an `ATTR` section before `TRIS`.

The reader checks the lengths that each payload's layout states, that every triangle corner is less than N, and the PLAT, PLIN, PMOT, SFRN, TEVT, DPRX, CRDM, PATH and BKIN rules above. It does not check the other properties this document states of the contents: that positions have length 1 and decreasing z, that the triangles are the Delaunay triangulation, that plate axes have length 1, that PLAT records correspond to every plate attribute value, that values are within their ranges, or which attributes are present. Those are properties of what the library writes. A reader may rely on them for a file the library wrote, and need not verify them.

In `META`, the reader accepts any JSON object that has the members `library_version` and `config`, with any whitespace and member order. It ignores members it does not know, and of two members with the same name it keeps the last. It does not check the members of `config` against their ranges.

## Section payloads

### `META`

The payload is one JSON object, encoded as UTF-8, with no byte order mark and no trailing newline.

| Member | JSON type | Meaning |
|--------|-----------|---------|
| `library_version` | string | The version of the `yaee` library that generated the world, as a semantic version such as `1.0.0` |
| `config` | object | The configuration that generated the world |

Members of `config`:

| Member | JSON type | Unit | Range | Meaning |
|--------|-----------|------|-------|---------|
| `seed` | integer | none | 0 to 18446744073709551615 (2^64 − 1) | The seed of all randomness |
| `radius_km` | number | km | greater than 0 | Radius of the sphere at sea level |
| `sample_spacing_km` | number | km | greater than 0 | Distance between neighbouring samples |
| `duration_my` | number | My | at least 0, and at most 1,000,000 × `time_step_my` | Span of time simulated. 0 gives the initial world, in which no plate has moved |
| `time_step_my` | number | My | greater than 0 | Length of one simulation step |
| `plates` | integer | none | 1 to 1000, and at most N | Number of tectonic plates at the start |
| `plate_warp_amplitude_km` | number | km | at least 0 | How far the boundaries of the initial plates are bent away from the straight boundaries of Voronoi cells |
| `plate_warp_feature_size_km` | number | km | greater than 0 | Length of the largest bends in the boundaries of the initial plates |
| `land_coverage` | number | none; a fraction | 0 to 1 | Share of the sphere's area that is continental crust at the start |
| `ridge_elevation_km` | number | km | less than 0, greater than `abyssal_elevation_km` | Highest elevation of oceanic crust: that of a mid-ocean ridge |
| `abyssal_elevation_km` | number | km | less than `ridge_elevation_km`, greater than `trench_elevation_km` | Elevation of the abyssal plains: the elevation that oceanic crust sinks toward as it ages. Only a trench or the elevation noise puts oceanic crust below it |
| `trench_elevation_km` | number | km | less than `abyssal_elevation_km` | Elevation of the deepest oceanic trench. No elevation is below it |
| `max_continental_elevation_km` | number | km | greater than 0 | Highest elevation of continental crust. No elevation is above it |
| `max_plate_speed_km_per_my` | number | km/My | at least 0 | Greatest speed of any point of a plate over the surface. 1 km/My equals 1 mm/y |
| `oceanic_dampening_km_per_my` | number | km/My | at least 0 | Rate at which oceanic crust at sea level sinks as it ages. See "After the start" under "Attributes written" |
| `subduction_distance_km` | number | km | at least 0 | How far behind a subduction front the overriding plate is raised. 0 gives no uplift |
| `subduction_uplift_km_per_my` | number | km/My | at least 0 | Base rate at which subduction raises the overriding plate. 0 gives no uplift |
| `continental_erosion_km_per_my` | number | km/My | at least 0 | Rate at which continental crust at `max_continental_elevation_km` is eroded. 0 gives no erosion |
| `sediment_accretion_km_per_my` | number | km/My | at least 0 | Rate at which sediment fills an oceanic trench that is no longer being formed. 0 gives trenches that stay |
| `collision_penetration_km` | number | km | at least 0 | How far the continental crust of one plate goes beneath that of another before the two collide. See "After the start" under "Attributes written" |
| `collision_distance_km` | number | km | at least 0 | Greatest distance from a continental collision at which land is raised. 0 gives collisions that raise nothing |
| `collision_coefficient_per_km` | number | 1/km | at least 0 | Rise in km at the suture of a continental collision per km² of the continent that changes plates. 0 gives collisions that raise nothing |
| `rifting_rate_per_my` | number | 1/My | at least 0 | Mean number of times per My that a wholly continental plate of area a₀ = 4π × `radius_km`² / `plates` breaks into two to four plates. See "After the start" under "Attributes written". 0 gives plates that never break |
| `elevation_noise_amplitude_km` | number | km | at least 0 | Greatest change that the elevation noise makes to an `elevation`. See "After the start" under "Attributes written". 0 gives no noise |
| `elevation_noise_feature_size_km` | number | km | greater than 0 | Distance across the largest features of the elevation noise |
| `rock_noise_amplitude_km` | number | km | at least 0 | How far the rock type noise moves the edges between rock types of continental crust. See "Rock type". 0 gives no noise |
| `rock_noise_feature_size_km` | number | km | greater than 0 | Distance across the largest features of the rock type noise |
| `rock_reach_km` | number | km | greater than 0 | Distance beyond which a rock type's nearness no longer favours it. See "Rock type" |
| `rock_orogeny_max_age_my` | number | My | at least 0 | Greatest `orogeny_age` at which an orogeny still sets the rock type. See "Rock type" |
| `rock_arc_uplift_km_per_my` | number | km/My | at least 0 | `uplift` above which continental crust is igneous rock. See "Rock type" |

Files written by library version 1.0.0 lack the five `rock_` members.

`seed` can exceed 2^53.
A JSON parser that reads every number as an IEEE 754 double corrupts such a seed; use a parser that keeps 64-bit integers if the seed matters to you.

A later version of the library may add members to either object without changing the format version.
A reader must ignore members it does not know.

The number of samples is in the `SMPL` section.
Do not compute it from `config`.

The default configuration, which this document refers to where it gives figures for the default world, is this `config` object:

```json
{"seed":0,"radius_km":6370,"sample_spacing_km":25,"duration_my":250,"time_step_my":2,"plates":40,"plate_warp_amplitude_km":1500,"plate_warp_feature_size_km":2500,"land_coverage":0.3,"ridge_elevation_km":-2.5,"abyssal_elevation_km":-6,"trench_elevation_km":-10,"max_continental_elevation_km":10,"max_plate_speed_km_per_my":100,"oceanic_dampening_km_per_my":0.17,"subduction_distance_km":600,"subduction_uplift_km_per_my":0.6,"continental_erosion_km_per_my":0.1,"sediment_accretion_km_per_my":0.3,"collision_penetration_km":300,"collision_distance_km":1000,"collision_coefficient_per_km":5e-7,"rifting_rate_per_my":0.004,"elevation_noise_amplitude_km":0.5,"elevation_noise_feature_size_km":2000,"rock_noise_amplitude_km":500,"rock_noise_feature_size_km":1000,"rock_reach_km":300,"rock_orogeny_max_age_my":150,"rock_arc_uplift_km_per_my":0.01}
```

The library writes the payload without whitespace, with the members in the order of the two tables above, and each number with the fewest digits that give the same 64-bit value back.

### `SMPL`

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | N | The number of samples. At most 357,913,941, the most the library generates |
| 4 | 24 × N | `f64` × 3 × N | positions | For each sample in order: x, y, z |

The payload length is exactly 4 + 24 × N.

Samples are numbered from 0 to N − 1 in the order stored.
The x coordinate of sample i is at payload offset 4 + 24 × i, y at 12 + 24 × i, and z at 20 + 24 × i.

A position is a unit vector from the centre of the sphere: x² + y² + z² = 1 to within 1e-12.
It has no unit.

- The +z axis passes through the north pole.
- Latitude in radians is `asin(z)`, from −π/2 at the south pole to π/2 at the north pole.
- Longitude in radians is `atan2(y, x)`, from −π to π, positive toward the east.
  Longitude 0 is the half-plane y = 0, x > 0.
- The sample's point at sea level, in km from the centre, is `radius_km` × (x, y, z).
- The sample's point on the surface, in km from the centre, is (`radius_km` + elevation) × (x, y, z), where elevation is the sample's value of the `elevation` attribute.

Sample 0 is the nearest to the north pole and sample N − 1 the nearest to the south pole; z strictly decreases as the sample number increases.
The samples are spread evenly: each represents the same area, 4π × `radius_km`² / N km².

### `TRIS`

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | T | The number of triangles |
| 4 | 12 × T | `u32` × 3 × T | corners | For each triangle in order: the sample numbers of its three corners |

The payload length is exactly 4 + 12 × T.
Every corner is less than N.

The triangles are the Delaunay triangulation of the samples on the sphere.

- T = 2 × N − 4.
- The triangles cover the sphere with no gaps and no overlaps.
- The corners of each triangle are listed counter-clockwise as seen from outside the sphere.
- Every sample is a corner of at least three triangles.
- Every edge belongs to exactly two triangles.
  If one triangle has corners a then b in that cyclic order, the other has b then a.

**Neighbours.** Two samples are neighbours when some triangle has both as corners.
To build every sample's list of neighbours: for each triangle (a, b, c), add b and c to the set of a, a and c to the set of b, and a and b to the set of c.
The sets together hold 6 × N − 12 entries, an average of just under 6 per sample.

### `PLAT`

`PLAT` holds one final motion record for each tectonic plate. It is not a per-sample section.

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | P | Number of plates; from 1 to N |
| 4 + 32 × k | 24 | `f64` × 3 | axis | Unit rotation axis (x, y, z) for plate k |
| 28 + 32 × k | 8 | `f64` | angular speed | Non-negative angular speed of plate k, in radians per My |

The payload length is exactly 4 + 32 × P.
Plate k's record is at offset 4 + 32 × k, for k from 0 to P − 1.
The record index is the plate number stored in the `plate` attribute.
Every plate number from 0 to P − 1 occurs in that attribute.

The axis is a unit vector.
Positive angular speed turns the plate counter-clockwise as seen from the tip of its axis.
The rotation is about the sphere's centre.
At unit position **p**, the plate's instantaneous surface velocity, in km/My, is `radius_km × angular_speed × (axis × p)`.
This is the plate motion at the end of generation; it does not record the path the plate took to reach that state.

### `COLL`

`COLL` is present only when at least one continental terrane was accreted. It has no plate numbers: plate identifiers change during rifting and removal.

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | E | Number of collision records; at least 1 |
| 4 + preceding records | 92 | fields below | event | One record per accreted terrane, ordered by collision occurrence |
| event + 0 | 8 | `f64` | time | Time of collision since simulation start, in My; 0 to `duration_my` |
| event + 8 | 8 | `f64` | area | Terrane area at collision, in km²; greater than 0 |
| event + 16 | 8 | `f64` | peak surge | `collision_coefficient_per_km` × `area`, in km, before the elevation limit |
| event + 24 | 8 | `f64` | influence radius | Radius of influence, in km; 0 to `collision_distance_km` |
| event + 32 | 24 | `f64` × 3 | centroid | Terrane's area-weighted unit-vector centroid at collision; zero if the terrane circles the sphere |
| event + 56 | 24 | `f64` × 3 | convergence direction | Unit tangent vector at the centroid, in the direction the terrane-giving plate moved relative to the recipient; zero if undefined |
| event + 80 | 8 | `f64` | convergence speed | Relative speed at the centroid, in km/My; 0 to 2 × `max_plate_speed_km_per_my` |
| event + 88 | 4 | `u32` | S | Number of surviving footprint samples; 0 to N |
| event + 92 | 36 × S | records below | samples | Current sample-space footprint |
| sample + 0 | 4 | `u32` | sample | Sample number, from 0 to N − 1 |
| sample + 4 | 8 | `f64` | influence | Dimensionless collision-profile weight; greater than 0 and at most 1 |
| sample + 12 | 24 | `f64` × 3 | fold direction | Tangent vector at the sample, length at most 1 |

The payload length is exactly `4 + Σ(92 + 36 × S)` over the E event records. Every number is finite. Each event's sample records are in strictly ascending sample-number order.

The collision record is per accreted terrane, not per pair of plates. Its footprint initially covers continental samples within the event's radius of influence. Its `influence` is `(1 − (d/r)²)²`, with `d` the distance used by the collision uplift profile and `r` its recorded influence radius. The fold direction is the collision fold direction at that sample. The event also records the terrane's area, collision time, convergence orientation and speed, and peak unbounded surge.

If the centroid is the zero vector, the terrane's area-weighted centroid is
undefined because the terrane circles the sphere. In that case the stored
convergence direction and convergence speed are both zero unavailable
sentinels: no speed at an undefined centroid is available. If the centroid is
a unit vector, zero convergence speed is a valid zero relative velocity; the
convergence direction is then zero because a zero velocity has no direction.

At each later resampling, the footprint is interpolated from the same-crust corners used to resample the sample's crust; directions are rotated with their plate and projected tangent to the new sample position. Thus the sample numbers refer to the current fixed sample grid and the footprint follows surviving material, not the historical plate numbers or the collision's original geographic location. Replaced or subducted crust loses its footprint; new oceanic crust has none. Different collision events remain separate even when their footprints overlap. An event record remains if its entire footprint has since been replaced, in which case S is 0.

`COLL` supplements rather than changes `orogeny_age`, `orogeny_type`, and `fold_direction`: those attributes retain their existing latest-orogeny semantics. The history supports relief generation from earlier Himalayan collision events (§4.2, §5); it does not contain detailed relief or an erosion record.

### `PLIN`

`PLIN` stores stable plate identities and lifecycle events. Plate labels in the `plate` attribute and the record indexes in `PLAT` are temporary labels: they can be renumbered when empty plates are removed. A stable identity is a `u64` assigned once during a run and is never reused. It does not identify an ancient geological domain.

The payload is a final-label map followed by an ordered event list:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | P | Number of final plate labels; at least 1 |
| 4 + 8 × k | 8 | `u64` | identity | Stable identity for final plate label k |
| 4 + 8 × P | 4 | `u32` | E | Number of lifecycle events; at least 1 |
| next | variable | — | events | E event records, in recorded order |

The section length is the sum of the 4-byte count, 8 × P map bytes, 4-byte event count, and event records. `PLIN` requires `PLAT` and an `ATTR` named `plate` with element type 2 (`int32`) and 1 component. Final map entry k is the stable identity for label k in the final `plate` attribute and `PLAT`. Every final label from 0 to P − 1 has samples and maps to exactly one active identity. No active identity is mapped more than once.

Every event starts with a 12-byte header:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 1 | `u8` | type | Event type: 1 creation, 2 split, 3 accretion, 4 disappearance |
| 1 | 3 | `bytes[3]` | reserved | All zero |
| 4 | 8 | `f64` | time | Event time in My since simulation start |

The event body depends on `type`:

| Type | Body layout | Meaning |
|------|-------------|---------|
| 1, creation | `u64` identity | One initial plate identity created at time 0 |
| 2, split | `u64` parent identity; `u32` C; `u64` × C child identities | A rift split under §4.4. C is 2 to 4. Child identities are in fragment-centroid order; the first is the parent's continuing identity, and each later entry is a newly allocated identity. |
| 3, accretion | `u64` donor identity; `u64` recipient identity; `u32` COLL index | One terrane transfer recorded in `COLL`. The index is zero-based among the records in that section. |
| 4, disappearance | `u64` identity | The identity had no samples after the resampling and subsequent collision/rift processing at this event time. |

Every time is finite and from 0 through `META.config.duration_my`. Events are ordered by time; equal-time events preserve simulation execution order. Initial creation records appear first in ascending identity order. During each step, successful terrane transfers are recorded first in the order of `COLL`; rift splits follow in ascending pre-removal plate-label order; disappearance records follow in ascending pre-removal plate-label order. Identity numbers start at 0 for initial plates in initial-label order. Each rift child after the continuing parent receives the next unused number, in split event and child order. These rules make IDs and event ordering deterministic for a configuration on one CPU architecture.

An accretion is a terrane transfer, not a merge of whole plate identities. Donor and recipient identities remain distinct; either can continue to hold samples. If the donor later has no samples, a separate disappearance record is written. Accretion records exist only for terranes the current collision implementation actually transfers and records in `COLL`; they do not represent every collision attempt. The `COLL` section itself is unchanged, and the PLIN event links its participants to that existing collision record.

Disappearance has no cause field. The simulation establishes only that no sample remains for that identity after the resampling and plate processing. It does not reliably distinguish complete subduction, terrane transfer, or a combination as the cause. The event does not imply geological extinction or whole-plate merger.

The event record contains no event-time plate-label snapshot, motion history, or boundary geometry. `TEVT`, when present, references selected split/accretion events by their `PLIN` event indexes and contains their event-time geometry. Use stable IDs to join lifecycle records and the final map only for final labels. `PLIN` does not identify plate-carried crustal domains or geological terranes beyond the YAEE collision's recorded terrane transfer.

The payload length must exactly match all counts. A reader rejects an unknown event type, nonzero reserved bytes, truncated records, trailing payload bytes, non-finite/out-of-range times, non-sequential or repeated created identities, invalid split parent/children, accretion participants that are not active, invalid or repeated `COLL` links, disappearance of an inactive identity, a final map inconsistent with the `plate` attribute or `PLAT`, or lifecycle events that do not account for every final active identity. When `PLIN` is present, every `COLL` record must have exactly one accretion event link. A file without `PLIN` has no stable identity or lineage data; readers must not infer it from plate labels.

### `PMOT`

`PMOT` stores one exact rigid rotation for every stable plate identity active during each actual simulation step. It is plate motion only. It does not assert that a hotspot, plume, or other persistent source exists; preserve crustal-domain trajectories through collision/accretion; or contain event-time boundary geometry. The records join to `PLIN` by stable identity, never by mutable plate label or final `PLAT` index.

The payload is a `u32` interval count M followed by M fixed-size records of 60 bytes each:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | M | Number of motion intervals; 0 to `2^32 − 1` |
| 4 + 60 × i | 8 | `u64` | stable identity | Stable plate identity from `PLIN` |
| record + 8 | 8 | `f64` | start time | Interval start in My since simulation start |
| record + 16 | 8 | `f64` | end time | Interval end in My since simulation start; greater than start |
| record + 24 | 4 | `u32` | frame | Resampling-frame number at interval start; the initial frame is 0 |
| record + 28 | 32 | `f64` × 4 | rotation | Active unit quaternion `(w, x, y, z)` |

The payload length is exactly `4 + 60 × M`. Every value is little-endian. `PMOT` requires a valid `PLIN` section. A version 1.7.0 or earlier file may omit both `PLIN` and `PMOT`; an older file without `PLIN` remains valid when it has no `PMOT`.

All quaternion rotations use the fixed global sphere axes of `SMPL`, not a frame that rotates with a plate. For a unit point **p**, quaternion `q = (w, **v**)`, and cross product `×`, the active rotation is:

```text
rotate(q, p) = p + 2w(**v** × p) + 2(**v** × (**v** × p))
```

This is the unit-quaternion operation `q ⊗ (0, p) ⊗ conjugate(q)`, where `conjugate(w, x, y, z) = (w, −x, −y, −z)`. For quaternions `a = (a_w, a_x, a_y, a_z)` and `b = (b_w, b_x, b_y, b_z)`, their product `a ⊗ b` is:

```text
(a_w b_w − a_x b_x − a_y b_y − a_z b_z,
 a_w b_x + a_x b_w + a_y b_z − a_z b_y,
 a_w b_y − a_x b_z + a_y b_w + a_z b_x,
 a_w b_z + a_x b_y − a_y b_x + a_z b_w)
```

A stored transform maps a plate-attached unit-vector point at `start time` to the same point at `end time`. To replay in increasing time, apply each interval's transform to the current point. If quaternion products are used, a later transform `q₂` composes on the left: the result is `q₂ ⊗ q₁`, which applies `q₁` first and `q₂` second. Consecutive transforms are composed in record time order; do not multiply them in reverse order.

Each interval is one whole YAEE simulation step, including a shorter final step when `duration_my` is not a multiple of `time_step_my`. For a step of length Δt, YAEE advances with the step-start axis **a** and angular speed ω using the active quaternion for an angle ωΔt about **a**. The transform is the exact step rotation used by the simulation, not an estimate from `PLAT`. Slab pull and resampling speed limiting happen after the step's motion and therefore affect the next interval. Every active plate identity, including a zero-speed plate, has one record for each step in which it is active.

`frame` names the resampling epoch whose fixed sample mesh is the anchor for YAEE's internal accumulated plate rotation at the interval start. It begins at 0 and increments by 1 after every simulation resampling. A transform is nevertheless expressed in the fixed global `SMPL` axes: a frame increment is not a global coordinate rotation and requires no conversion when replaying a point. It records when YAEE reset its mesh-relative accumulated rotations to identity.

Initial identities begin motion at time 0. For a split at time t, the old identity's interval ends at t; new child identities have no interval before t and their first interval, if any, starts at t in the post-resampling frame. The rift-assigned axis and speed take effect at t for every fragment, including the continuing identity retained by the first child. The first child retains the parent's stable identity as specified by `PLIN`. An identity that disappears at time t has its last interval end at t and has no later intervals. A rift child created at the end of the run may have no motion intervals. Collision/accretion events do not themselves change a plate identity's motion; the participating identities continue with their current motions unless an identity disappears. Equal-time lifecycle events use the order in `PLIN`. Motion intervals are ordered by ascending start time, then ascending stable identity; intervals starting at the same time share one frame.

For `duration_my` 0, `PMOT` has M = 0. For positive duration, intervals cover the full simulation time within the same time tolerance: per identity they are contiguous from its creation/split time through its disappearance time or `duration_my`. A split at the end of the run may leave a child with no interval. A zero-speed interval has the identity quaternion `(1, 0, 0, 0)`. Times are finite, `0 ≤ start < end ≤ duration_my`, and each interval spans one simulation step: `end − start` equals the lesser of `time_step_my` and `duration_my − start`, within a relative tolerance of 1e-12 plus eight smallest-positive binary64 values. Each quaternion is finite and unit length within 1e-12. Records must be sorted as specified; intervals for an identity may not overlap or have gaps. Intervals with equal start times have equal end times and frame numbers. Frame numbers start at 0 and stay constant or increase by exactly 1 between consecutive step starts.

The history is piecewise at YAEE's actual simulation intervals. It is not a reconstruction from the endpoint rotation in `PLAT`. Replay can follow a hypothetical source relative to a chosen stable plate while that identity exists, but this section does not identify which rift child contains a particular source, supply split geometry, preserve a source through accretion or disappearance, or establish that a source exists.

### `SFRN`

`SFRN` stores independent snapshots of subduction fronts detected by YAEE at the end of each simulation step. A record's time support is the step interval `[start time, end time]`; its geometry and local frame are sampled at `end time`. Records are snapshots, not episodes or tracks. Record IDs restart at 0 in every interval and establish no continuity between steps.

The only record type is 1, a YAEE-model subduction-front component. This is a tectonic cue, not a trench, fault, suture, mountain belt, subduction episode, geological observation, or physical slab geometry.

The payload is a `u32` record count R followed by R variable-length records:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | R | Number of records; 0 to `2^32 − 1` |
| 4 + preceding records | 44 | fields below | record | One component from one step snapshot |
| record + 0 | 1 | `u8` | type | 1, YAEE-model subduction-front component |
| record + 1 | 1 | `u8` | flags | Bit 0: closed path; bits 1–7 are zero |
| record + 2 | 2 | `u16` | reserved | Zero |
| record + 4 | 4 | `u32` | ID | Zero-based record order within this time interval |
| record + 8 | 8 | `f64` | start time | Step start in My since simulation start |
| record + 16 | 8 | `f64` | end time | Step end in My since simulation start; greater than start |
| record + 24 | 8 | `u64` | overriding identity | Stable `PLIN` identity in the overriding role |
| record + 32 | 8 | `u64` | downgoing identity | Stable `PLIN` identity in the downgoing role |
| record + 40 | 4 | `u32` | V | Number of ordered vertices; at least 1 |
| next + 0 | 24 | `f64` × 3 | position | Unit vector `(x, y, z)` on the `SMPL` sphere axes |
| next + 24 | 24 | `f64` × 3 | normal | Unit tangent from downgoing side into overriding side, or zero when unavailable |
| next + 48 | 24 | `f64` × 3 | tangent | Unit path tangent in increasing vertex order, or zero when unavailable |
| next + 72 | 8 | `f64` | normal speed | Signed normal relative speed in km/My, or zero when unavailable |
| next + 80 | 8 | `f64` | tangential speed | Signed tangential relative speed in km/My, or zero when unavailable |
| next + 88 | 1 | `u8` | flags | Bit 0: normal and normal speed available; bit 1: tangent and tangential speed available; bits 2–7 are zero |

Each vertex is 89 bytes. Each record is `44 + 89 × V` bytes. The entire payload length is exactly `4 + Σ(44 + 89 × V)` over the R records. A one-record, one-vertex payload is 137 bytes; its complete section, including the 12-byte section header and 4-byte checksum, is 153 bytes. All multibyte values use the file's little-endian encoding.

`SFRN` requires valid `PLIN` and `PMOT` sections. Each record's start and end times equal one `PMOT` step interval, and both participant identities have a `PMOT` record for that interval. Participants are distinct. The role order is not sorted: overriding identity is always first, downgoing identity second. Records are ordered by ascending start time, then their zero-based ID. Within an interval, IDs are contiguous from 0, records share the same end time, and records are ordered by ascending overriding identity then downgoing identity, followed by deterministic path order.

The geometry consists of ordered unit-vector sample positions in the fixed global sphere axes. Positions are those of YAEE's front samples after the plate advancement for the step. The detection and path ordering use YAEE's native sample-neighbour graph internally; sample indexes are not serialized, and a downstream reader needs neither `TRIS` nor `ATTR` to use the coordinates. The source discretization is YAEE's native sample scale. Paths add no sub-grid detail.

Within one participant pair, connected front samples are split into maximal ordered segments at every graph vertex whose degree is not 2. A degree-0 sample is encoded as one vertex and is a point, not a line. Each open segment lists its endpoints and every intermediate vertex once; no connection is implied beyond consecutive vertices. A simple closed component has at least three vertices, sets the closed bit, and connects its final vertex to its first without repeating the first vertex. At a branch, each incident segment ends at the branch vertex; shared branch vertices may therefore occur in multiple records. Disconnected components remain separate. If multiple downgoing identities occur along one overriding front, records are split by the stable participant pair.

For deterministic ordering, participant pairs are ordered by `(overriding identity, downgoing identity)`. Within a pair, YAEE sorts path starts by the internal sample number and then the first following sample number. An open segment starts at the lower-numbered endpoint encountered by that ordering; a closed component starts at its lowest-numbered sample and proceeds toward its lower-numbered neighbour. These internal numbers are only canonical sort keys and are not present in the file. The stored vertex sequence is sufficient for traversal.

The tangent follows increasing stored vertex order. At an open path's first vertex it points along the spherical logarithm toward the next vertex; at its last vertex it points opposite the logarithm toward the previous vertex. At an interior or closed-path vertex it points along half the difference between the logarithms toward the next and previous vertices, wrapping indices for a closed path. The spherical logarithm from unit vector **p** toward **q** is `θ × normalize(q − (p · q)p)`, where `θ = atan2(‖p × q‖, p · q)`, or zero when `θ < 1e-15` or the projected direction has length below 1e-15. YAEE projects the tangent into the tangent plane at **p**, normalizes it, projects it once more to remove radial round-off, and normalizes again. If either projected length is less than 1e-12, the tangent and its speed are unavailable.

The normal is opposite the local outward direction of the overriding plate's edge: it points from the downgoing side into the overriding side. YAEE forms the cross-boundary direction as `normalize(position × tangent)` and chooses its sign to point toward the negative of that edge-outward direction. If the absolute dot product between those two directions is less than 1e-12, the normal and its speed are unavailable. This construction keeps an available normal perpendicular to the ordered path tangent; it does not infer a geological boundary normal. For a vertex at position **p**, with stable identities `D` (downgoing) and `O` (overriding), YAEE evaluates the exact rigid-body velocity from the motion at the start of this step at the end-time position **p**:

```text
v_k(**p**) = radius_km × angular_speed_k × (axis_k × **p**)  km/My
v_rel      = v_D(**p**) − v_O(**p**)                          km/My
normal_speed     = v_rel · normal                             km/My
tangential_speed = v_rel · tangent                            km/My
```

The axis and angular speed are the values that produced this interval's displacement. This is deliberate: the front is sampled after `Advance`, before `SlabPull` changes the next-step axis. Do not substitute final `PLAT` motion or the following step's motion. A positive normal speed means convergence; negative means divergence; zero means no normal component. Positive tangential speed means the downgoing plate moves relative to the overriding plate in increasing vertex order. The availability bits distinguish a valid zero speed from an unavailable frame or calculation. An unavailable vector and its speed must both be exactly zero. When both components are available, the unit normal and tangent are perpendicular.

A line graph with branches is represented by separate deterministic segments, not by an invented traversal through the branch. Isolated samples remain explicit one-vertex records. The data does not contain sample indexes, source/material trajectories, boundary persistence, accumulated displacement, a slab surface, or geological process validation. Do not join records across steps as an episode unless a downstream model independently defines that interpretation.

At `END `, a reader rejects an unknown type or flag, nonzero reserved bytes, truncated records or vertices, trailing payload bytes, zero vertices, a closed record with fewer than three vertices or a repeated first vertex, non-finite/out-of-range times, an interval whose duration differs from `min(time_step_my, duration_my − start_time)` by more than `1e-12 × max(abs(actual), abs(expected)) + 8 × smallest-positive-binary64`, non-sequential interval-local IDs, records out of time or stable-participant order, identical participant identities, missing participant motion intervals with exactly matching times, non-unit/non-finite positions or available frame vectors (unit-length tolerance 1e-12), frame vectors not tangent/perpendicular within 1e-10, nonzero values for unavailable components, and speeds whose magnitude exceeds `2 × max_plate_speed_km_per_my` (allowing relative tolerance 1e-12). A file without `SFRN` is valid and has no subduction-front snapshot data; readers must not reconstruct it from final `PATH`, elevation, or `PMOT`.

### `TEVT`

`TEVT` stores event-time geometry for successful YAEE terrane transfers and rift splits. Every event is an instant at its recorded time, not an interval. `ID` is the zero-based index of the corresponding lifecycle record in `PLIN`; it is stable within that `PLIN` history and does not use a mutable plate number. The section contains one snapshot for every `PLIN` accretion and split event. Older files may omit the section.

The payload is a `u32` event count R followed by R variable-length event records:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | R | Number of event snapshots; 0 to `2^32 − 1` |
| 4 + preceding records | 48 | fields below | event header | Fixed header before child identities, anchors, and components |
| event + 0 | 4 | `u32` | ID | Index of the corresponding event in `PLIN` |
| event + 4 | 1 | `u8` | type | 1 accretion contact snapshot; 2 rift split snapshot |
| event + 5 | 3 | `bytes[3]` | reserved | All zero |
| event + 8 | 8 | `f64` | time | Instant in My since simulation start |
| event + 16 | 4 | `u32` | COLL index | Corresponding `COLL` record, or `0xffffffff` for a rift |
| event + 20 | 8 | `u64` | donor identity | Stable `PLIN` identity giving up a terrane; zero for a rift |
| event + 28 | 8 | `u64` | recipient identity | Stable `PLIN` identity receiving a terrane; zero for a rift |
| event + 36 | 8 | `u64` | parent identity | Stable split-parent identity; zero for an accretion |
| event + 44 | 4 | `u32` | C | Number of child identities; zero for an accretion |
| event + 48 | `8 × C` | `u64` × C | child identities | Stable rift child IDs in `PLIN` fragment-centroid order |
| event + 48 + `8 × C` | 4 | `u32` | A | Number of child anchors |
| event + 52 + `8 × C` | `32 × A` | records | anchors | One child identity and position per anchor |
| event + 52 + `8 × C` + `32 × A` | 4 | `u32` | G | Number of geometry components; 0 to `2^32 − 1` |
| event + 56 + `8 × C` + `32 × A` | variable | — | components | G components, each with a 24-byte header and vertices |

Each anchor is 32 bytes:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 8 | `u64` | child identity | Stable child identity this anchor locates |
| 8 | 24 | `f64` × 3 | position | Unit vector `(x, y, z)` on the `SMPL` sphere axes |

An event occupies `56 + 8 × C + 32 × A + Σ(24 + 89 × V)` bytes, where C and A are its child and anchor counts, the sum is over its components, and V is that component's vertex count.

Each component has this header followed by V fixed-size vertices:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 1 | `u8` | type | 1 deterministic point set; 2 ordered polyline |
| 1 | 1 | `u8` | flags | Bit 0: closed polyline; bits 1–7 are zero |
| 2 | 2 | `u16` | reserved | Zero |
| 4 | 8 | `u64` | side A identity | Lower stable child identity for a rift polyline; zero for a point set |
| 12 | 8 | `u64` | side B identity | Higher stable child identity for a rift polyline; zero for a point set |
| 20 | 4 | `u32` | V | Number of vertices |

Each vertex is exactly 89 bytes:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 24 | `f64` × 3 | position | Unit vector `(x, y, z)` on the `SMPL` sphere axes |
| 24 | 24 | `f64` × 3 | normal | Unit tangent from side A toward side B, or zero when unavailable |
| 48 | 24 | `f64` × 3 | tangent | Unit path tangent in increasing component order, or zero when unavailable |
| 72 | 8 | `f64` | normal speed | `(velocity_B − velocity_A) · normal`, in km/My; zero when unavailable |
| 80 | 8 | `f64` | tangential speed | `(velocity_B − velocity_A) · tangent`, in km/My; zero when unavailable |
| 88 | 1 | `u8` | flags | Bit 0: normal and normal speed available; bit 1: tangent and tangential speed available; bits 2–7 are zero |

All multibyte values use the file's little-endian encoding. Positions and vectors use the fixed global sphere axes of `SMPL`; vectors are tangent to the sphere at their position. An unavailable vector and its speed must both be exactly zero. A valid zero speed has its availability bit set.

For type 1, `ID` selects a type-3 accretion in `PLIN`, and `COLL index` selects that record in `COLL`. Time, donor identity, and recipient identity exactly match those linked records. `A` is zero. There is exactly one component, of type 1, and its vertices are YAEE collision-front sample positions captured after the detecting step's plate advance and before the forced resampling at that same event time. Their order is the source sample-number order, but the sample numbers are not stored and the order does **not** imply a line or any point-to-point connection. These are a YAEE-model contact point set, not a proven geological suture or a terrane outline. The source `Collision.At` geometry is pair-wide; if one detected plate-pair collision transfers multiple terranes, that point set is repeated for each linked accretion record. Normal, tangent, and local speeds are unavailable: the collision detector does not establish a continuous ordered contact trace and local boundary frame for each transferred terrane. The aggregate convergence direction and speed remain in the linked `COLL` record.

For type 2, `ID` selects a type-2 split in `PLIN`. `COLL index`, donor, and recipient are `0xffffffff`, zero, and zero respectively. Parent and children exactly match `PLIN`; the first child retains the parent's stable identity. `A` equals C. In child order, each anchor records the actual per-fragment seed sample selected by YAEE's `RiftAt` split algorithm, including its fallback seed when needed. Its position is that sample's unit vector on the `SMPL` axes at the split instant. An anchor is a split-generator seed/placement cue, **not** a boundary vertex, exact rift axis, fault, or geological observation.

Components, if any, are the interfaces between child labels immediately after YAEE's split assignment at the event time, before any child moves. The triangulation is used internally: edge crossings are normalized sample-edge midpoints, and a triangle with three child labels has a normalized triangle-centre junction. Coordinates are standalone unit vectors and sample indexes are not stored. If no child labels are direct mesh neighbors—for example, because other plates lie between them—`G` is zero. The split time, lineage, and per-child seed anchors remain available, but no connected child boundary is resolvable at native mesh scale. Anchors are not used to invent a boundary or fill in missing components. This is native-sample-scale, mesh-derived YAEE split geometry, not sub-grid detail or geologically authoritative topology. It is not a fault system or graben. No other plate boundary is included.

Rift components are ordered by ascending `(side A identity, side B identity)`, with side A lower than side B. Within each pair, the graph is split into maximal paths at every node whose degree differs from 2; branch vertices may occur in multiple components. Open paths are ordered by their first node and then first neighbor. A closed component starts at its lowest node and walks toward its lower-key neighbor; its first point is not repeated. Internal node keys sort edge midpoints by ascending endpoint sample numbers before triangle centres by triangle number. These sample/triangle indexes are canonicalization keys only and are not serialized. Only consecutive vertices are connected; a closed component also connects its final and first vertices.

For rift components, the normal points from the side-A child toward the side-B child. The tangent follows increasing stored vertex order. Relative velocities use the new child axes and angular speeds assigned by the split at time `time`, evaluated at each trace position: `velocity_k = radius_km × angular_speed_k × (axis_k × position)`. Positive normal speed means opening; negative means closing. Positive tangential speed means side B moves relative to side A in increasing component order. A degenerate local frame is marked unavailable, not as zero motion. The values are exact rigid-body velocities from the split-assigned motions at the instant; they do not represent accumulated extension.

Every event's `ID` equals its `PLIN` index. Records are ordered by strictly ascending ID. Every `PLIN` split/accretion event has exactly one `TEVT` record when the section is present, and every `COLL` record is linked exactly once through the corresponding accretion snapshot. Accretion records have A = 0 and exactly one non-empty point-set component. Rift records have exactly one anchor per child, in child order; each anchor identity equals the matching child identity in the record and each position is a unit vector. Rift G may be zero. Times exactly match `PLIN` and, for accretion, `COLL`. The section does not claim that an event's geometry persists or continues into another record.

At `END `, a reader rejects an unknown event/component type or flag, nonzero reserved bytes, truncated records/anchors/vertices, trailing payload bytes, non-finite/out-of-range times or positions/speeds, an anchor identity that differs from its corresponding child identity, a non-unit anchor or vertex position or available frame vector, a frame vector not tangent to its position, a normal without a tangent, nonzero values for an unavailable frame component, speeds exceeding `2 × max_plate_speed_km_per_my` (allowing relative tolerance `1e-12`), invalid or repeated `PLIN`/`COLL` references, mismatch between linked event type/time/participants, missing snapshots for a `PLIN` split/accretion event, a rift anchor count that differs from its child count, an accretion point set without A = 0 and exactly one non-empty point-set component, a point set with invalid side/closure metadata or nonzero frame data, a rift side identity not listed among the event's children, or a closed polyline with fewer than three vertices or a repeated first vertex. An open polyline has at least two vertices. A rift split may have zero components when no child boundary is resolvable at native sample scale. A file without `TEVT` has no collision point sets or rift split anchors/traces; readers must not reconstruct them from final `PATH`.

### `DPRX`

`DPRX` stores compact, event-linked horizontal displacement proxies. These are YAEE-model kinematic measurements, not physical strain or geological observations. The per-sample subduction proxies are in `ATTR`; this section stores the pair-level collision-closure proxy and one-step rift-opening projections.

The payload is a `u32` collision-proxy count C, C variable-length collision records, a `u32` rift-proxy count R, and R variable-length rift records:

Collision record header, 96 bytes before its link lists:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 8 | `f64` | start time | First step in the detector's accumulated closure interval, in My since simulation start |
| 8 | 8 | `f64` | end time | Collision-detection step end, in My; greater than start time |
| 16 | 8 | `u64` | donor identity | Stable `PLIN` identity giving up the terrane(s) |
| 24 | 8 | `u64` | recipient identity | Stable `PLIN` identity receiving the terrane(s) |
| 32 | 8 | `f64` | shortening proxy | Pair-level accumulated closure, in km; non-negative |
| 40 | 24 | `f64` × 3 | centroid | Centroid of the first linked `COLL` terrane; zero if undefined |
| 64 | 24 | `f64` × 3 | direction | First linked `COLL` convergence direction at that `COLL` centroid; zero if undefined |
| 88 | 4 | `u32` | collision count Cᵢ | Number of linked `COLL` indexes; at least 1 |
| 92 | 4 | `u32` | lineage count Lᵢ | Number of linked `PLIN` indexes; exactly Cᵢ |
| 96 | 4 × Cᵢ | `u32` × Cᵢ | collision indexes | `COLL` record indexes, in occurrence order |
| next | 4 × Lᵢ | `u32` × Lᵢ | lineage indexes | Corresponding `PLIN` accretion-event indexes, in the same order |

The collision record length is exactly `96 + 4 × (Cᵢ + Lᵢ)` bytes. Collision records are ordered by collision occurrence time; links within one record are in ascending occurrence/index order.

The collision `shortening proxy` is the simulation's own interpenetration accumulator: for every step with continental collision-front samples, YAEE finds the greatest local closing speed c in km/My for the plate pair and adds `c × step_duration` km. If a front is temporarily absent, YAEE carries its last closing speed until the pair has moved 500 km without a collision front; this carried interval is included in the accumulator. Its time support starts at the first step where a front is measured and ends at the step that detects collision. Step-end detection can make the value exceed `collision_penetration_km`. It is one scalar for the pair, not a local field; this record exists only if that detected collision results in one or more successful terrane transfers. A record with multiple `COLL` links has one pair-level value and must not be summed once per link. The centroid and direction are copied from the first linked `COLL` record, not calculated from the whole collision-front point set or averaged over the closure interval. The centroid is a position and the direction is a tangent vector in the fixed global `SMPL` sphere axes, exactly as defined for `COLL`. A reader joins the links to the stable participants and event times; mutable plate labels are not used.

Rift record header, 24 bytes before its vertex records:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | event ID | Matching event index in both `PLIN` and `TEVT` |
| 4 | 8 | `f64` | start time | Split instant, in My |
| 12 | 8 | `f64` | end time | `min(start_time + time_step_my, duration_my)`, in My |
| 20 | 4 | `u32` | V | Number of following-step proxy vertices |
| 24 | 20 × V | records | vertices | One record per vertex of every `TEVT` type-2 polyline, in component then vertex order |

Each rift vertex record is 20 bytes:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | component | Component index in the referenced `TEVT` event |
| 4 | 4 | `u32` | vertex | Vertex index in that component |
| 8 | 8 | `f64` | opening proxy | `max(0, TEVT.normal_speed) × (end_time − start_time)`, in km |
| 16 | 1 | `u8` | availability | 1 if the `TEVT` normal is available and the following interval has positive duration; otherwise 0 |
| 17 | 3 | `bytes[3]` | reserved | Zero |

For unavailable vertices, opening proxy is exactly 0. A zero value with availability 1 is a valid zero opening projection. The direction is the matching `TEVT` normal, which points from side A to side B; positive speed means opening. This is a one-step projection from the split-time normal speed, not accumulated opening through the remaining run. If a split occurs at `duration_my`, `start_time` equals `end_time` and every vertex is unavailable. A rift with no resolvable `TEVT` polyline has V = 0; no line or extension is inferred from its child anchors.

The total `DPRX` payload length is exactly `4 + Σ(96 + 4 × (Cᵢ + Lᵢ)) + 4 + Σ(24 + 20 × V)` over its C collision and R rift records. Counts and indexes are unsigned little-endian integers. All other numbers are little-endian binary64. `DPRX` requires `PLIN` and `TEVT`. Every `COLL` record and every `PLIN` accretion must be linked exactly once by one collision proxy; link pairs must identify the same `PLIN` accretion and `COLL` record and have matching stable participants and end time. Each `TEVT` split has exactly one rift proxy; its event ID and time match, and its vertex indexes list every `TEVT` type-2 polyline vertex exactly once in component/vertex order. Rift proxies are in ascending event-ID order. Values and times must be finite and in range. A file without `DPRX` has no collision closure or rift opening projection; readers must not reconstruct those proxies from final attributes, `PATH`, or global configuration values.

### `CRDM`

`CRDM` stores the final per-sample map to YAEE material-origin cohorts, metadata for every cohort created during the run, and supported disappearance/collision-transfer records. A cohort ID identifies material origin. It is not a connected-region, plate, collision-terrane, craton, or geological-province ID. Cohorts can occupy disconnected samples or samples on multiple plates. A rift does not split a cohort ID; collision does not merge participating IDs or create a synthetic ID.

The payload is a 16-byte header, the final sample map, fixed-size domain records, and fixed-size lifecycle events:

| Offset | Width | Type | Field | Meaning |
|---|---:|---|---|---|
| 0 | 4 | `u32` | N | Sample count; must equal the `SMPL` count |
| 4 | 4 | `u32` | R | Number of resampling operations completed |
| 8 | 4 | `u32` | D | Number of cohorts; at least 1 |
| 12 | 4 | `u32` | E | Number of lifecycle events |
| 16 | 8 × N | `u64` × N | final sample IDs | Cohort ID for each sample in ascending sample-number order |
| 16 + 8 × N | 36 × D | records | domains | Cohort records in ascending ID order |
| 16 + 8 × N + 36 × D | 32 × E | records | events | Cohort events in recorded simulation order |

Each 36-byte domain record has this layout:

| Offset | Width | Type | Field | Meaning |
|---|---:|---|---|---|
| 0 | 8 | `u64` | ID | Run-local cohort ID; records are exactly IDs 0 through D − 1 |
| 8 | 1 | `u8` | crust type | 0 oceanic, 1 continental; matches the cohort's YAEE crust class at creation |
| 9 | 1 | `u8` | origin | 1 initial component, 2 resampling gap-fill component |
| 10 | 1 | `u8` | flags | Bit 0: disappeared; bits 1–7 are zero |
| 11 | 1 | `u8` | reserved | Zero |
| 12 | 8 | `f64` | creation time | My since simulation start |
| 20 | 4 | `u32` | creation resampling | Zero-based resampling index for origin 2; `0xffffffff` for origin 1 |
| 24 | 4 | `u32` | creation sample | Lowest sample number in the connected component that created this cohort |
| 28 | 8 | `f64` | disappearance time | My since simulation start; zero when the disappeared flag is clear |

Initial cohorts are connected components of samples with the same initial `crust_type`, using the native sample-neighbour graph. IDs are assigned in ascending order of each component's lowest sample number; their creation time is 0, origin is 1, and creation resampling is `0xffffffff`. These are initialization cohorts, not geological continents, ocean basins, or age/provenance claims.

At each resampling, each connected component of samples created by that operation's gap fill receives a new oceanic cohort. This means newly assigned oceanic crust; the component need not have an axis identified by YAEE as a ridge. Those components are ordered by lowest sample number, after all previously allocated IDs. Origin is 2, the creation time is the resampling time, and creation resampling is that operation's zero-based index among all `R` resamplings. A resampled oceanic sample that survives from an earlier cohort does not create a new cohort. IDs are never reused.

For a held sample, domain ID follows the same source sample as the categorical `crust_type`: among the three triangle corners, choose the one with greatest barycentric weight; equal weights choose the corner with the lowest sample number. When plate overlap occurs, first use the winning plate selected by the existing crust-override rule, then use that plate's categorical source sample. This is a dominant-source approximation: minority IDs in the interpolation are discarded, not recorded as weighted ancestry. Existing numeric fields retain their existing interpolation and are unchanged by `CRDM`.

To read YAEE-supported properties at the final time, join each final sample ID to that sample's existing `ATTR` values: `crust_type` (unitless), `thickness` (km), and `oceanic_age` (My since ridge formation, zero for continental crust). `thickness` and `oceanic_age` are per-sample final values, not constants for a cohort or historical values at creation time. The cohort record's crust type is the categorical type at cohort creation.

The current map is final-only. It does not contain per-resampling extent snapshots, sample-area totals, partial material-loss amounts, or geometric boundaries. A domain's `creation_sample` is only a deterministic component key, not a persistent anchor. Resampling and the native sample graph limit spatial detail; the map must not be interpreted as authoritative geological topology or a terrane outline.

Each 32-byte event has this layout:

| Offset | Width | Type | Field | Meaning |
|---|---:|---|---|---|
| 0 | 1 | `u8` | type | 1 disappearance, 2 collision transfer |
| 1 | 3 | `bytes[3]` | reserved | Zero |
| 4 | 8 | `f64` | time | My since simulation start |
| 12 | 8 | `u64` | domain ID | Existing cohort involved |
| 20 | 4 | `u32` | resampling index | Disappearance's zero-based resampling index; `0xffffffff` for a collision transfer |
| 24 | 4 | `u32` | COLL index | Collision-transfer `COLL` record; `0xffffffff` for disappearance |
| 28 | 4 | `u32` | PLIN event index | Collision-transfer accretion event; `0xffffffff` for disappearance |

Type 1 records that a cohort had at least one sample before a resampling and none after it. The matching domain record has its disappeared flag set and the same time. This means no sample remains represented in YAEE output; it does not mean geological extinction, and the cause is not distinguished between subduction, overriding/replacement, or their combination. Partial losses are not recorded.

Type 2 links a cohort represented in the samples of one transferred collision terrane to that terrane's `COLL` record and corresponding `PLIN` accretion event. It does not say that the entire cohort transferred: a cohort may remain elsewhere, and a terrane may contain multiple cohorts. Each `(domain ID, PLIN event index)` pair appears at most once.

All times are finite and in `[0, META.config.duration_my]`. For origin 2, creation resampling is less than R and the crust type is oceanic. The ID order is: initial cohorts by creation sample, followed by gap-fill cohorts by creation-resampling index and then creation sample. A domain with the disappeared flag has no final samples and exactly one matching disappearance event; a domain without the flag has at least one final sample and no disappearance event. A disappearance event's index is less than R and both collision references are `0xffffffff`. A collision-transfer event uses resampling index `0xffffffff`, references existing `COLL` and `PLIN` records with equal event times, and points to a `PLIN` accretion that references the same `COLL` record. Events are ordered by nondecreasing time; equal-time records retain simulation execution order.

YAEE does not infer crustal strength, layering, temperature, basement age, composition, cratons, ancient provenance, or external geological provinces. Those values remain unknown and are not encoded in this section. A file without `CRDM` has no Y5 cohort map or lifecycle information; readers must not infer cohorts from plate IDs, current crust connectivity, `COLL`, or `rock_type`.

### `PATH`

`PATH` is optional and contains only final plate-boundary and shoreline geometry. It contains no collision suture. All positions are unit vectors on the same sphere axes as `SMPL`; there are no longitude/latitude coordinates or map projections.

The payload is a `u32` junction count J, J junction positions, a `u32` path count K, and K variable-length path records:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | J | Number of junctions |
| 4 + 24 × j | 24 | `f64` × 3 | junction position | Unit vector (x, y, z), for j from 0 to J − 1 |
| 4 + 24 × J | 4 | `u32` | K | Number of paths |
| next + 0 | 1 | `u8` | kind | 1 plate boundary; 2 shoreline |
| next + 1 | 1 | `u8` | flags | Bit 0 is closed; bits 1–7 are zero |
| next + 2 | 2 | `u16` | reserved | Zero |
| next + 4 | 4 | `i32` | plate A | Lower plate number for kind 1; −1 for kind 2 |
| next + 8 | 4 | `i32` | plate B | Higher plate number for kind 1; −1 for kind 2 |
| next + 12 | 4 | `u32` | start junction | Junction number, or `0xffffffff` for a closed path |
| next + 16 | 4 | `u32` | end junction | Junction number, or `0xffffffff` for a closed path |
| next + 20 | 4 | `u32` | C | Number of spline controls |
| next + 24 + 48 × c | 48 | `f64` × 6 | control | Position (x, y, z), then tangent (x, y, z), for c from 0 to C − 1 |

`next` advances by 24 + 48 × C after each path record. The payload length is exactly `8 + 24 × J + Σ(24 + 48 × C)` over the K path records. The payload ends immediately after path K − 1. Every multibyte value uses the file's little-endian encoding. Positions and tangents use binary64.

An open path has at least 2 controls, valid start and end junction numbers, and its first and last control positions equal those junction positions. A closed path has at least 3 controls, no endpoint junctions (`0xffffffff` for both), and connects its final control back to its first. Every junction is referenced by at least one open-path endpoint. A junction position and every control position have squared length 1 within 1e-12. Every tangent is finite and perpendicular to its control position within 1e-10. A path of kind 1 has `0 ≤ plate A < plate B`; kind 2 has both plate values −1. If any kind-1 path exists, `ATTR` must contain `plate` with element type 2 (`int32`) and 1 component, and both plate numbers in every path must occur in that attribute.

Paths are ordered by kind (1 before 2), then ascending plate A and plate B. Shoreline paths use −1 for both plate numbers. Within each group, open paths are ordered by their start node and then their first neighbor; closed paths follow and start at the lowest mesh-derived node, walking toward its lower node key. Junctions are ordered by kind and then by node key. A mesh edge key is its ordered pair of sample numbers; a triple-junction key is its triangle number; a zero-elevation vertex key is its sample number. Node-key kinds sort in the order mesh edge, triangle, vertex, then their integer fields in ascending order.

#### Geometry and spline semantics

These are deterministic contours of the final sample data over `TRIS`, not new terrain samples. They do not exceed the resolution of the source mesh and must not be interpreted as sub-grid geological detail.

- A plate boundary separates neighbouring samples with different `plate` values. In a triangle with two plate values, the segment joins the midpoints of the two differing-label edges. A mesh-edge midpoint is the normalized sum of its endpoint unit vectors. In a triangle with three plate values, each pairwise boundary joins its edge midpoint to the normalized sum of the triangle's three sample positions. All three pairwise paths refer to the same explicit triple-junction number.
- A shoreline is the final zero contour of the `elevation` attribute, not a `crust_type` boundary. On an edge with endpoint elevations e₀ and e₁ on opposite sides of zero, `t = e₀ / (e₀ − e₁)` and the crossing is `normalize((1 − t)p₀ + t p₁)`. An exactly zero sample is assigned to the non-negative side and crossings at it share that sample's vertex key.
- Paths are split at every graph node whose degree differs from 2. Such endpoints, including plate triple junctions, use shared junction records; degree-2 nodes remain spline controls. A closed component has no junction record.
- A control tangent is the derivative in unit-sphere Cartesian coordinates for a parameter interval of 1, in radians per interval. At an open endpoint it is the spherical logarithm toward the adjacent control (negated at the last endpoint). At an interior or closed control it is half the difference between the spherical logarithms toward its next and previous controls. The spherical logarithm from unit vector p toward q is `acos(p·q) × normalize(q − (p·q)p)`, or zero when the points coincide.
- Between consecutive controls, evaluate `H(t) = (2t³ − 3t² + 1)p₀ + (t³ − 2t² + t)m₀ + (−2t³ + 3t²)p₁ + (t³ − t²)m₁` for t in [0, 1], then normalize H(t) to unit length. Here p₀ and p₁ are the endpoint positions, and m₀ and m₁ their tangents. A closed path also interpolates from its final control to its first. This gives a smooth spherical interpolation; it does not add finer source geometry.

The construction is a final-mesh contour extraction and departs from §6's boundary tracking, which tracks moving boundary triangles to detect collisions during simulation. It does not record event-time plate boundaries. Historical collision sutures are also omitted: the recorded collision influence is a diffuse uplift footprint, not a connected front. Reliable sutures require storing event-time contact segments with their connected mesh topology (and the participating terrane/contact labels) before resampling changes the sample-space boundary.

### `BKIN`

`BKIN` contains the final relative kinematics for every kind-1 boundary in `PATH`. It contains no shoreline samples. It is an endpoint snapshot derived from the matching `PATH` plate pair and `PLAT` rotations; it is not an event-time boundary history, fault trace, suture, mountain range, validation of geology, or sub-grid geological detail.

The payload is a `u32` record count R, followed by R variable-length records:

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `u32` | R | Number of boundary-path records |
| 4 + preceding records | 8 | fields below | record | One for each kind-1 PATH, in ascending PATH index |
| record + 0 | 4 | `u32` | path index | Index in PATH, whose path kind is 1 |
| record + 4 | 4 | `u32` | S | Number of samples; exactly the PATH control count |
| sample + 0 | 24 | `f64` × 3 | position | Unit vector (x, y, z), exactly the matching PATH control position |
| sample + 24 | 24 | `f64` × 3 | normal | Unit cross-boundary tangent from PlateA toward PlateB, or zero when unavailable |
| sample + 48 | 24 | `f64` × 3 | tangent | Unit path tangent in increasing control order, or zero when unavailable |
| sample + 72 | 8 | `f64` | normal speed | Signed cross-boundary relative speed, in km/My; −2 × `max_plate_speed_km_per_my` to +2 × that value; zero when unavailable |
| sample + 80 | 8 | `f64` | tangential speed | Signed along-boundary relative speed, in km/My; −2 × `max_plate_speed_km_per_my` to +2 × that value; zero when unavailable |
| sample + 88 | 1 | `u8` | flags | Bit 0: normal and normal speed available; bit 1: tangent and tangential speed available; bits 2–7 are zero |

Each sample is exactly 89 bytes. Each record is exactly `8 + 89 × S` bytes. The entire payload length is exactly `4 + Σ(8 + 89 × S)` over the R records. All values use the file's little-endian encoding. R is exactly the number of kind-1 paths in PATH; records are in ascending PATH index and each record's S equals its path's control count. A record exists even when every local frame is unavailable. With no boundary paths, R is zero.

All positions and frame vectors use the axes and unit-sphere convention of `SMPL`. Frame vectors are tangent to the sphere at `position`; when both are available, normal and tangent are mutually perpendicular. Unavailable vectors and their speed components are exactly zero. A reader must not infer zero speed from an unavailable component; check its flag.

For unit position **p**, radius r km, and PLAT record k with unit axis **a** and non-negative angular speed ω radians/My, its local velocity is:

```text
v_k = r × ω × (**a** × **p**)                 km/My
v_rel = v_PlateB − v_PlateA                  km/My
normal_speed = v_rel · normal                km/My
tangential_speed = v_rel · tangent           km/My
```

Example: at **p** = (0, 0, 1), let PlateA be stationary, let PlateB have axis **a** = (1, 0, 0) and ω = 1 rad/My, and let r = 2 km. Then **v**rel = (0, −2, 0) km/My. With normal = (0, 1, 0) and tangent = (1, 0, 0), normal speed is −2 km/My (convergence) and tangential speed is 0. The simple perpendicular trend cue is the unoriented line ±(**p** × normal) = ±(−1, 0, 0).

PATH stores the plate pair as `PlateA < PlateB`, so the normal always points from the lower-numbered plate's side toward the higher-numbered plate's side. Positive normal speed means divergence; negative means convergence; zero means no relative motion across the normal. Positive tangential speed means PlateB moves relative to PlateA in the increasing-control-order direction. Reversing PATH traversal reverses tangent and tangential-speed signs, but does not reverse normal or normal-speed signs. Plate-pair ordering and PATH traversal are deterministic as specified above.

The two signed components permit component-based labels without another geometry pass: negative normal speed is convergent, positive is divergent, and zero has no normal component. A purely lateral sample has zero normal speed and non-zero tangential speed. A sample is oblique when both components are non-zero. For a local “mostly lateral” versus “mostly normal” comparison, compare `abs(tangential_speed)` with `abs(normal_speed)`; the greater component dominates, and equality is balanced oblique motion. YAEE imposes no additional category threshold.

There is one output sample at each stored PATH spline control, in control order. No points are added between controls. These locations inherit the native mesh-derived PATH sampling density and do not claim finer spatial resolution. For an open path, increasing order is the first control to the last. For a closed path, it follows the stored order and wraps from the final control to the first.

The normal direction comes from the tangent-plane direction between final mesh samples labelled PlateA and PlateB at the corresponding boundary node, projected perpendicular to the spline tangent. At a triple junction this is evaluated independently for each PATH plate pair. If this local A-to-B direction or the spline tangent is degenerate, the normal flag is clear and normal and normal speed are zero. If the path tangent is degenerate, its flag is clear and tangent and tangential speed are zero. Non-finite calculations are unavailable, never NaN or infinity. Zero or identical plate motion gives available zero speeds wherever the frame is valid. A file without PLAT can omit BKIN; if BKIN is present, each referenced boundary must have matching PLAT records.

#### Using the cue for a stylized buckle/fold generator

When `normal speed` is negative and the normal is available, `normal` is a local shortening axis: the relative motion of PlateB toward PlateA is along `−normal`. The sign and PlateA/PlateB side convention let a client retain which side is which; the shortening axis itself can be treated as unoriented. Under a deliberately simple orthogonal-shortening heuristic, an approximate fold-axis/crest trend is the unoriented tangent line `±normalize(position × normal)`, which is perpendicular to the shortening axis on the sphere. The stored PATH tangent provides a second direction check for the local boundary.

This is only a final kinematic cue for a client to decide whether and how to place its own stylized features. YAEE does not emit folds, buckle locations, fold wavelengths, amplitudes, or actual geological features. The snapshot does not contain strain accumulation, material properties, crustal strength, lithology-specific response, event-time boundary migration, or a buckling model. A client must not treat a convergent cue as proof that a fold exists.

### `ATTR`

Each `ATTR` section holds one attribute: one named kind of data, with a value for every sample.

| Order | Width | Type | Field | Meaning |
|-------|-------|------|-------|---------|
| 1 | 1 | `u8` | name length | A, from 1 to 255 |
| 2 | A | `bytes[A]` | name | UTF-8, not terminated. Unique within the file |
| 3 | 1 | `u8` | unit length | U, from 0 to 255 |
| 4 | U | `bytes[U]` | unit | UTF-8, not terminated. Empty when the values have no unit |
| 5 | 1 | `u8` | element type | A code from the table below |
| 6 | 1 | `u8` | components | C, from 1 to 255: the number of elements per sample |
| 7 | S × C × N | element × C × N | data | For each sample in order, its C elements |

Element types:

| Code | Name | S, bytes per element | Encoding |
|------|------|----------------------|----------|
| 1 | uint8 | 1 | `u8` |
| 2 | int32 | 4 | `i32` |
| 3 | float32 | 4 | `f32` |
| 4 | float64 | 8 | `f64` |

The payload length is exactly 1 + A + 1 + U + 2 + S × C × N.
The data begins at payload offset D = 4 + A + U.
Component k (from 0) of sample i is at payload offset D + S × (C × i + k).

A scalar attribute has C = 1.
A vector attribute has C = 3 and stores x, y, z on the same axes as the positions.

`SMPL` comes before every `ATTR`, so N is known when an attribute is read.

A later version of the library may add attributes, and may add element type codes, without changing the format version.

- An attribute with a name the reader does not know is valid data.
  A reader that has no use for it skips the section.
- An attribute with an element type code the reader does not know cannot be decoded, because S is unknown.
  The reader must skip the section, using the section's length, and carry on.

#### Attributes written

Library version 1.17.1 writes these attributes, in this order (unchanged since 1.11.0).
Library version 1.0.0 wrote the same attributes, with the same values for the same `config`, except `rock_type`, which it did not write.
Library version 1.2.0 adds the `PLAT` section; it does not change these attributes.
Library version 1.3.0 adds the optional `COLL` section; it does not change these attributes.
Library version 1.4.0 adds the optional `PATH` section; it does not change these attributes.
Library version 1.6.0 adds the optional `BKIN` section; it does not change these attributes.
Library version 1.11.0 adds nine attributes after `rock_type`; the preceding eleven attributes and their values for a given `config` are unchanged.

| Name | Element type | Components | Unit | Range | Meaning |
|------|--------------|------------|------|-------|---------|
| `plate` | 2 (int32) | 1 | none (empty) | 0 to P − 1, with P the number of plates in the world (below) | The number of the tectonic plate the sample belongs to |
| `crust_type` | 1 (uint8) | 1 | none (empty) | 0 or 1 | Type of the crust: 0 is oceanic, 1 is continental |
| `thickness` | 4 (float64) | 1 | `km` | greater than 0 | Thickness of the crust |
| `elevation` | 4 (float64) | 1 | `km` | `trench_elevation_km` to `max_continental_elevation_km` | Height of the surface above sea level. Negative values are below sea level; 0 is sea level |
| `oceanic_age` | 4 (float64) | 1 | `My` | at least 0 | Time since oceanic crust formed at a ridge. 0 for continental crust |
| `ridge_direction` | 4 (float64) | 3 | none (empty) | each component −1 to 1 | Direction of the ridge at which oceanic crust formed, as a vector (x, y, z) along the ridge |
| `orogeny_age` | 4 (float64) | 1 | `My` | at least 0 | Time since the mountain building that last affected the sample began. 0 where `orogeny_type` is 0 |
| `orogeny_type` | 1 (uint8) | 1 | none (empty) | 0, 1, or 2 | Kind of mountain building that last affected the sample: 0 is none, 1 is Andean (an oceanic plate subducts beneath the sample's plate), 2 is Himalayan (two continents collide) |
| `fold_direction` | 4 (float64) | 3 | none (empty) | each component finite | Direction in which the crust is folded, as a vector (x, y, z) |
| `uplift` | 4 (float64) | 1 | `km/My` | 0 to 2 × `subduction_uplift_km_per_my` | Rate at which subduction raised the sample during the last step of the simulation. 0 where nothing was raised |
| `rock_type` | 1 (uint8) | 1 | none (empty) | 1, 2, or 3 | Kind of rock at the surface: 1 is igneous, 2 is metamorphic, 3 is sedimentary. 0 means unclassified and is never written. See "Rock type" |
| `subduction_uplift_budget_km` | 4 (float64) | 1 | `km` | finite and non-negative | Cumulative actual elevation increment from subduction uplift, after the elevation cap |
| `collision_uplift_budget_km` | 4 (float64) | 1 | `km` | finite and non-negative | Cumulative actual elevation increment from collision surges |
| `erosion_budget_km` | 4 (float64) | 1 | `km` | finite and non-positive | Cumulative elevation increment from continental erosion |
| `ocean_dampening_budget_km` | 4 (float64) | 1 | `km` | finite and non-positive | Cumulative elevation increment from oceanic dampening |
| `trench_formation_budget_km` | 4 (float64) | 1 | `km` | finite and non-positive | Cumulative elevation increment from forming an oceanic trench, excluding sediment filling |
| `sediment_accretion_budget_km` | 4 (float64) | 1 | `km` | finite and non-negative | Cumulative elevation increment from filling an existing trench |
| `subduction_shortening_proxy_km` | 4 (float64) | 3 | `km` | finite components | Cumulative YAEE-model subduction-front normal-displacement proxy vector; not strain |
| `subduction_lateral_proxy_km` | 4 (float64) | 3 | `km` | finite components | Cumulative YAEE-model subduction-front tangential-displacement proxy vector; not strain |
| `subduction_proxy_availability` | 1 (uint8) | 1 | none (empty) | bits 0–1 only | Bit 0: at least one usable normal frame supported the shortening proxy; bit 1: at least one usable tangent frame supported the lateral proxy |

Names in code font in the Range column, and below, are members of `config` in the `META` section.
No value of any attribute is NaN or infinite.

#### Y4 vertical budgets and subduction displacement proxies

These nine attributes are written for every generated sample. Numeric budget and proxy values are binary64; the availability mask is uint8. All use the sample order and native sample positions in `SMPL`. Budget and proxy time support is the complete run interval `[0, duration_my]`; they are not rates or per-step histories. Zero is a valid accumulated value, including when a process was absent. A file without an attribute has unavailable data; a reader must not infer zero for a legacy file.

The six `*_budget_km` attributes are signed cumulative changes to the YAEE `elevation` caused by the named process. Positive is upward and negative is downward. Each increment is the actual before/after change made by that process after its own limits, not an unconstrained formula or the final elevation:

- `subduction_uplift_budget_km` adds the elevation after uplift's `max_continental_elevation_km` cap minus the elevation before uplift.
- `collision_uplift_budget_km` adds the elevation returned by the collision `Raise` rule minus the elevation before that collision.
- `erosion_budget_km` adds the post-erosion elevation minus the pre-erosion elevation. It is zero where YAEE erosion does not act.
- `ocean_dampening_budget_km` adds the post-dampening elevation minus the pre-dampening elevation. It does not include trench changes.
- `trench_formation_budget_km` adds the elevation change when YAEE increases a sample's trench depth. It does not include sediment filling.
- `sediment_accretion_budget_km` adds the elevation increase when sediment fills an existing trench.

The initial elevation and new-crust creation are starting state, not vertical increments. The final `elevation_noise_amplitude_km` perturbation is not included: it is a separate final stochastic stage, not one of these tectonic budgets. The six values therefore need not sum to final `elevation` minus initial `elevation`; resampling changes sampled values, and the final noise is excluded.

At resampling, each scalar budget is interpolated with the same weights and same-crust corners as elevation. Budget values follow the surviving crust, not a geographic location or plate ID. Material discarded by subduction or overridden by another plate loses its budget. Crust transferred in collision/accretion keeps its budget. A gap filled by new oceanic crust starts with zero in all nine attributes. These fields are interpolated, not area-integral-conservative: a reader must not assume that the sum over samples, or the area-weighted sum, is invariant under resampling.

`subduction_shortening_proxy_km` and `subduction_lateral_proxy_km` are three-component vectors in the fixed global sphere axes of `SMPL`. They accumulate an explicitly model-specific local displacement proxy on the overriding-side front sample for each available `SFRN` vertex:

```text
shortening increment = normal × max(0, normal_speed) × step_duration
lateral increment    = tangent × tangential_speed × step_duration
```

`normal` points from the downgoing side into the overriding side; positive `normal_speed` means convergence. `tangent` and the sign of `tangential_speed` follow the increasing vertex order in the matching `SFRN` record. Speeds are evaluated at the step-end front position using the step-start rigid plate motions, as specified for `SFRN`; multiplying by the full step duration is an endpoint-rate projection, not an exact path integral. The vectors are pulled back by the overriding plate's inverse step rotation into the sample's material frame before accumulation. On resampling, they are interpolated from same-crust corners, rotated with the crust, and projected tangent to the new sample position. Their magnitudes are net vector magnitudes; increments in different directions can cancel. They are candidate kinematic cues, not physical strain, fault slip, or geological observations. Only YAEE-detected subduction fronts contribute. Extension at other boundaries, collision closure, and rift opening are not included in these two sample attributes.
Each stored vector's components are in km, are not normalized, and are tangent to the corresponding final `SMPL` sample position within floating-point round-off.

`subduction_proxy_availability` records whether each channel had at least one usable frame on the surviving material: bit 0 is normal/shortening availability, bit 1 is tangent/lateral availability, and bits 2–7 are zero. Bits are OR-combined from positive-weight same-crust corners at resampling; new crust starts at 0. If a bit is clear, that channel has no available frame support on the material. If set, a zero vector is a valid zero or a net cancellation. An unavailable SFRN frame contributes nothing; use the matching `SFRN` records for per-step frame availability and kinematics.
`Write` rejects, and `Read` treats as corrupt, a known `subduction_proxy_availability` value with bits 2–7 set.

`plate`:

- P, the number of plates in the world, is not stored: it is 1 + the greatest value of `plate`. Every plate number from 0 to P − 1 is used by at least one sample.
- In the initial world (`duration_my` 0) P equals `plates`. After the start P can be less or greater: a plate that loses all its samples is removed, and a plate that breaks becomes two to four plates.
- A plate number identifies a plate within one file only. When a plate is removed, every plate with a higher number takes the next lower number, so plate k of a world is not plate k of the initial world, nor of the same configuration with another `duration_my`.
- In a world whose plates have not moved (`duration_my` 0, or `max_plate_speed_km_per_my` 0) the samples of one plate form a single connected region: any two of them are joined by a path of neighbouring samples of the same plate. Neighbours are defined under `TRIS`. Once plates have moved, a plate may be in several pieces.
- A plate boundary runs between two neighbouring samples whose plate numbers differ. No sample lies on a boundary.

`crust_type`:

- A coast runs between two neighbouring samples whose crust types differ. No sample lies on a coast.
- Continental crust may lie below sea level, where the elevation noise has lowered it, and oceanic crust that subduction has raised may lie above it: `crust_type` says what the crust is made of, and `elevation` says whether it is under water. Do not derive one from the other.
- Each sample stands for a share of the sphere's area. The share of continental samples differs from `land_coverage` by at most 1.5/N in the initial world. It changes as plates move.
- Once plates have moved, continents contain channels of oceanic crust 1 to 6 samples wide and up to hundreds of km long. In a default world (N = 942,059), oceanic samples in channels no wider than 4 samples are 1.3% to 1.8% of all samples, and 2.8% to 3.6% with `land_coverage` 0.5. Most lie inside a single plate and stay for the rest of the simulation. The generator does not remove them. A client that does not want seas this narrow must fill them itself.

`ridge_direction` and `fold_direction`:

- The components are on the same axes as the positions in `SMPL`.
- A vector is either (0, 0, 0), meaning no direction is known, or perpendicular to the sample's position.
- A `ridge_direction` that is not (0, 0, 0) has length 1. It is (0, 0, 0) for continental crust, and for oceanic crust that did not form at a ridge during the run: the initial ocean, and crust that closed a hole within one plate.
- A `ridge_direction` and its negative mean the same ridge. The sign is that of (**p** − **q**) × **p**, with **p** the sample's position when the crust formed and **q** the nearest point of the ridge, so it is opposite on the two sides of a ridge.
- A `fold_direction` that is not (0, 0, 0) may have any length. It points the way the subducting plate moved relative to the sample's plate, and its length is the distance the two plates converged while the sample was behind a subduction front, in units of 100 km.

##### At the start

The initial world (`duration_my` 0) holds the initial crust.
With d the distance in km, along the surface, from a sample to the nearest sample that has a neighbour of the other crust type (0 for such a sample; infinite if the world has one crust type), and s(x) = x² × (3 − 2x) for x from 0 to 1 and s(x) = 1 for x greater than 1:

| Attribute | Oceanic sample | Continental sample |
|-----------|----------------|--------------------|
| `thickness` | 7 | 35 |
| `elevation` | `ridge_elevation_km` + (`abyssal_elevation_km` − `ridge_elevation_km`) × s(d / 500) | `max_continental_elevation_km` × (0.01 + 0.04 × s(d / 500)) |
| `oceanic_age` | 3 × \|`abyssal_elevation_km`\| / `oceanic_dampening_km_per_my`; 105.88235294117646 with the default configuration; 0 if `oceanic_dampening_km_per_my` is 0 | 0 |
| `ridge_direction` | (0, 0, 0) | (0, 0, 0) |
| `orogeny_age` | 0 | 0 |
| `orogeny_type` | 0 | 0 |
| `fold_direction` | (0, 0, 0) | (0, 0, 0) |
| `uplift` | 0 | 0 |
| `rock_type` | 1 | 3 |

With the default configuration the initial `elevation` is therefore −6 to −2.5 for oceanic samples and 0.1 to 0.5 for continental samples.

##### After the start

The simulation runs for `duration_my` in steps of `time_step_my`; if `duration_my` is not a multiple of `time_step_my`, the last step is the shorter remainder.
In this library version the plates move as rigid bodies, carrying their crust; oceanic crust ages and sinks; new oceanic crust forms where plates part; where plates meet, one subducts beneath the other, which is raised; trenches form along subduction fronts; continents that meet collide and join; land erodes; and plates break into smaller plates that move apart.

Where crust of two plates overlaps, one plate's crust subducts and is discarded; the other plate is the overriding plate there:

- Oceanic crust subducts beneath continental crust.
- Of two oceanic crusts, that of the plate whose oceanic crust is older on average subducts; at equal ages, that of the higher-numbered plate.
- Of two continental crusts, that of the higher-numbered plate subducts, until the two collide (below).

A subduction front is the edge of an overriding plate along which another plate moves beneath it.

Every step of length δt My, for every sample of oceanic crust:

- `oceanic_age` increases by δt.
- With z the `elevation` without the sample's trench (below) and z_a = `abyssal_elevation_km`: if z is above z_a, `elevation` falls by (z − z_a) × min(1, `oceanic_dampening_km_per_my` × δt / |z_a|).
  Otherwise it does not change.
  z approaches z_a and never passes it.
  Crust that formed at `ridge_elevation_km` is, t My later, within 0.04 km of z_a + (`ridge_elevation_km` − z_a) × exp(−`oceanic_dampening_km_per_my` × t / |z_a|) with the default configuration: −2.5 at 0 My, −4.5 at 30 My, −5.8 at 100 My, −6.0 at 250 My.

Every step, for every sample whose `orogeny_type` is not 0, `orogeny_age` increases by δt.

Every step, for every sample of an overriding plate, of either crust type, that is less than `subduction_distance_km` behind a subduction front of its plate, measured through the plate:

- `uplift` becomes u = `subduction_uplift_km_per_my` × f × g × h × (1 − max(z, 0) / `max_continental_elevation_km`), with z the sample's `elevation` and:
  - f from the distance d in km to the front and d₀ = `subduction_distance_km` / 6: with s(x) = x² × (3 − 2x), f = s(d / d₀) for d up to d₀ and f = 1 − s((d − d₀) / (`subduction_distance_km` − d₀)) beyond it. f is 0 at the front, 1 at d₀, and 0 at `subduction_distance_km`;
  - g = v / `max_plate_speed_km_per_my`, with v the speed in km/My at which the two plates move past each other at the sample. g is from 0 to 2;
  - h = ((z_s − `trench_elevation_km`) / (`max_continental_elevation_km` − `trench_elevation_km`))², with z_s the `elevation` of the subducting crust at the nearest point of the front, without its trench.
- `elevation` becomes z + u × δt, and at most `max_continental_elevation_km`.
- `fold_direction` gains 0.01 × δt × (the velocity in km/My of the subducting plate relative to the sample's plate), and is then made perpendicular to the sample's position.
- If u is greater than 0 and the new `elevation` is above 0, and either the old `elevation` was not above 0 or `orogeny_type` is 0, then `orogeny_type` becomes 1 and `orogeny_age` 0. `crust_type` does not change.

`uplift` is 0 for every other sample.

Every step, for every sample of oceanic crust of a subducting plate that is less than 150 km in front of a subduction front it is passing beneath, at the distance d km: the sample is lowered into a trench, to z_t + (z − z_t) × (1 − (1 − d / 150)²), with z_t = `trench_elevation_km` and z its `elevation` without the trench.
At the front the trench is at `trench_elevation_km`.
A trench that is no longer within 150 km of a front rises by `sediment_accretion_km_per_my` × δt each step until the crust is back at its elevation without the trench.

Every step, for every sample of continental crust whose `elevation` z is above 0: z becomes z × max(0, 1 − `continental_erosion_km_per_my` × δt / `max_continental_elevation_km`).
Land that is not raised is, t My later, at z × exp(−`continental_erosion_km_per_my` × t / `max_continental_elevation_km`), within 0.005 km with the default configuration; it never falls below 0.
Continental crust at or below 0 and oceanic crust are not eroded.

For each pair of plates, the distance D in km by which their continental crusts have gone into each other is tracked.
It starts at 0.
Every step in which continental crust of one plate moves beneath continental crust of the other, D grows by c × δt, with c the greatest speed in km/My at which the one moves into the edge of the other.
When D is at least `collision_penetration_km`, the plates collide, in that step:

- The continents in contact are the connected regions of continental crust, one or more on each plate, that touch where the plates meet.
  Those of the plate on which their total area is smaller leave that plate and join the other; if the areas are equal, those of the higher-numbered plate do.
  `plate` changes for their samples, and for samples of the same plate that they enclose. No crust is created or removed.
- For each such region, with area a in km², centre q (the mean position of its samples), and v the speed in km/My at which the two plates move past each other at q:
  - r = `collision_distance_km` × min(1, √((v / `max_plate_speed_km_per_my`) × (a / a₀))), with a₀ = 4π × `radius_km`² / `plates`.
  - s = `collision_coefficient_per_km` × a, and s′ = `max_continental_elevation_km` × (1 − exp(−s / `max_continental_elevation_km`)).
  - Every sample of continental crust less than r km from the suture, on either side of it, is raised: its `elevation` z becomes z + s′ × (1 − (d / r)²)² × (1 − max(z, 0) / `max_continental_elevation_km`). For a sample of the plate that the region joined, d is its distance in km from the region; for a sample of the region, d is its distance from the continental crust of that plate.
  - For each sample raised, `orogeny_type` becomes 2, `orogeny_age` becomes 0, and `fold_direction` becomes the unit vector from q toward the sample, made perpendicular to the sample's position (its length is then cos(θ / 2), with θ the angle between q and the sample).
- D returns to 0.

D also returns to 0 when the two continents stop converging.
A region of continental crust narrower than `collision_penetration_km` is consumed before it can collide.
`uplift` does not include the rise that a collision gives.

Every step, the rotation axis of each subducting plate turns toward its subduction fronts (slab pull).
The speed of the plate's fastest point does not change, so no point of a plate moves faster than `max_plate_speed_km_per_my`.

Every step of δt My, each plate may break (rift), independently of the others:

- a is the plate's area in km² and x the share of it that is continental crust, both as of the last step in which the world was rebuilt on its samples, and a₀ = 4π × `radius_km`² / `plates`.
- The plate breaks in the step with probability 1 − exp(−λ × δt), with λ = `rifting_rate_per_my` × (0.25 + 0.75 × x) × a / a₀. The number of breaks per My therefore does not depend on `time_step_my`. A plate with a less than a₀ does not break, and no plate breaks if `rifting_rate_per_my` or `max_plate_speed_km_per_my` is 0.
- A plate that breaks is divided into n plates, n being 2, 3, or 4 with equal probability, along irregular lines. Its samples are divided among the n plates; `plate` changes and no other attribute does. One of the n keeps the plate's number, and the others take the numbers P, P + 1, … in the world as it then is.
- Each of the n plates gets a new rotation: its centre moves straight away from the centre of the plate that broke, all n at one angular speed v / `radius_km` radians per My, with v drawn uniformly from 0 to `max_plate_speed_km_per_my`. New oceanic crust then forms between them as between any plates that part.

After the last step, if `duration_my` is greater than 0, the elevation noise is added to every sample, of either crust type: `elevation` z becomes z + `elevation_noise_amplitude_km` × F, limited to the range `trench_elevation_km` to `max_continental_elevation_km`.
F depends on the sample's position and on `seed`, `radius_km`, and `elevation_noise_feature_size_km` only. It is from −1 to 1, with a mean near 0 and a standard deviation of about 0.26, and it changes smoothly over the sphere: its largest features are `elevation_noise_feature_size_km` across and its smallest a quarter of that.
The noise is not added step by step, so its size does not depend on `duration_my` or `time_step_my`.
No other attribute is changed by it. A reader cannot remove it: F is not stored.

A plate with no sample left, because all its crust has subducted or has joined another plate in a collision, is removed, and the plates are numbered again as described under `plate`.

With `max_plate_speed_km_per_my` 0 no plate moves, nothing subducts, and no plate breaks: the world is the initial world with its oceanic crust aged and lowered, and its land eroded, by `duration_my`, and with the elevation noise added.

In the world that results:

- A sample's values are those of the crust that has moved to its position, interpolated between the up to three samples that crust came from.
  Oceanic and continental crust are never blended with each other: a coast is a step in `elevation` and `thickness`.
- Where plates have moved apart, the gap holds oceanic crust that formed at the ridge midway between them: `crust_type` 0, `thickness` 7, `orogeny_type` 0, `orogeny_age` 0, `fold_direction` (0, 0, 0), `uplift` 0.
  Its `oceanic_age` is 0 on the ridge and grows with distance from it, at the rate of 1 My for each (speed at which the plate leaves the ridge, in km/My) km.
  Its `elevation` is `ridge_elevation_km` on the ridge and falls with age as above; when it forms it is never above 0.
  Its `ridge_direction` has length 1.
  The ridge is the boundary between the two plates until they move again.
- Where plates have moved over one another, the crust of the overriding plate is kept and the other's is discarded.
- `uplift` is the value of the last step, interpolated like every other value. It is not a mean over the run.
- `orogeny_age` is interpolated among the source samples that have an `orogeny_type` other than 0.
- `oceanic_age` is at most its initial value plus `duration_my`.
- Oceanic crust is below `abyssal_elevation_km` only in a trench, or by at most `elevation_noise_amplitude_km` where the elevation noise has lowered it.
- Continental crust is below 0 only where the elevation noise has lowered it, and then by at most `elevation_noise_amplitude_km`.

##### Rock type

`rock_type` is an alpha attribute.
Until its rule is settled, a minor version of the library may change its values for a given `config`, and may change or add `config` members whose names begin with `rock_`.
Such a change is stated in the release notes and does not change any other attribute.
The values 1, 2, and 3 and their meanings stay.

`rock_type` is set last, from the final values of the other attributes, and changes none of them.
It is set the same way in the initial world and after the start.

Each sample first gets a base rock type B, by the first row that applies:

| `crust_type` | Condition | B |
|--------------|-----------|---|
| 0 (oceanic) | any | 1 (igneous) |
| 1 (continental) | `uplift` > `rock_arc_uplift_km_per_my` (an active volcanic arc) | 1 (igneous) |
| 1 (continental) | `orogeny_type` 1 (Andean) and `orogeny_age` ≤ `rock_orogeny_max_age_my` | 1 (igneous) |
| 1 (continental) | `orogeny_type` 2 (Himalayan) and `orogeny_age` ≤ `rock_orogeny_max_age_my` | 2 (metamorphic) |
| 1 (continental) | any other | 3 (sedimentary) |

A sample of oceanic crust has `rock_type` B.
A sample of continental crust has the `rock_type` c, of 1, 2, and 3, with the greatest score

S_c = −min(d_c, `rock_reach_km`) + `rock_noise_amplitude_km` × F_c

where:

- d_c is the great-circle distance in km from the sample to the nearest sample of continental crust whose B is c: 0 if the sample's own B is c, and infinite if no such sample exists.
- F_c is a noise value from −1 to 1, one smooth field for each c, that depends on the sample's position and on `seed`, `radius_km`, and `rock_noise_feature_size_km` only. Its largest features are `rock_noise_feature_size_km` across and its smallest a quarter of that. F_c is not stored.
- Of equal scores, the lower c wins.

Consequences a reader may rely on:

- Oceanic crust is always 1.
- With `rock_noise_amplitude_km` 0, `rock_type` is B: a function of `crust_type`, `uplift`, `orogeny_type`, and `orogeny_age` alone.
- A continental sample whose `rock_type` differs from its B is within 2 × `rock_noise_amplitude_km` of a continental sample whose B is that `rock_type`, or more than `rock_reach_km` from every continental sample of another B (a patch). If 2 × `rock_noise_amplitude_km` is at most `rock_reach_km` there are no patches.
- A reader cannot recompute B from `rock_type`, nor `rock_type` from the other attributes, because F_c is not stored. It can recompute B from the table above.

## Size

For N samples and P plates the file written by `Generate` is 12 + (16 + J_META) + (20 + 24 × N) + (20 + 12 × (2 × N − 4)) + (20 + 32 × P) + 16 bytes, where J_META is the length of the `META` JSON, plus 16 + 4 + A + U + S × C × N for each attribute, plus 16 + 4 + Σ(92 + 36 × S) bytes if `COLL` is present, plus 16 + 8 + 8 × P + Σ(L_event) bytes if `PLIN` is present, plus 16 + 4 + 60 × M bytes if `PMOT` is present, plus 16 + 4 + Σ(44 + 89 × V) bytes if `SFRN` is present, plus 16 + 8 + 24 × J_PATH + Σ(24 + 48 × C_path) bytes if `PATH` is present, plus 16 + 4 + Σ(8 + 89 × C_boundary) bytes if `BKIN` is present. `L_event` is the event length from the `PLIN` event table: 20 bytes for creation or disappearance, 32 bytes for accretion, and 24 + 8 × C bytes for a split with C children. M is the number of PMOT intervals; V is the vertex count of each SFRN record. J_PATH is its junction count, each PATH has C_path controls, and each boundary PATH has C_boundary controls.
For library version 1.10.0, add `16 + 4 + Σ(56 + 8 × C + 32 × A + Σ(24 + 89 × V))` bytes for `TEVT`, where C and A are the child and anchor counts in each event and the inner sum is over that event's components; V is each component's vertex count.
For library version 1.11.0, the nine Y4 attributes are included in the per-attribute sum above: six scalar float64 attributes, two three-component float64 attributes, and one uint8 availability attribute, adding `97 × N` data bytes plus their nine `ATTR` section headers and names. Add `16 + 8 + Σ(96 + 4 × (Cᵢ + Lᵢ)) + Σ(24 + 20 × Vᵣ)` bytes for `DPRX` when it is present. Cᵢ and Lᵢ are each collision proxy's COLL and PLIN link counts; Vᵣ is a rift proxy's vertex count. The two 4-byte counts in `DPRX` are included in the `8`.
The default world has N = 942,059. With library version 1.2.0, its size is 134,715,714 + 32 × P bytes, where P is the plate count in that world. Version 1.3.0 adds `COLL` when collision history exists; version 1.4.0 adds `PATH`; version 1.6.0 adds `BKIN`; version 1.7.0 adds `PLIN`; version 1.8.0 adds `PMOT`; version 1.9.0 adds `SFRN`. Their sizes are given by the formula above.
Version 1.10.0 adds `TEVT`; version 1.11.0 adds the Y4 attributes and optional `DPRX`. Version 1.12.0 adds optional `CRDM`, with payload length `16 + 8 × N + 36 × D + 32 × E`, where D is the number of cohorts and E the number of cohort lifecycle events. `Generate` always supplies CRDM; the section-envelope size adds another 16 bytes.

## Example

The file `testdata/example.yaee` in the repository is 3378 bytes.
It is a legacy initial world generated by library version 1.8.0 from this configuration, which gives N = 6 samples and T = 8 triangles, and, because `duration_my` is 0, contains only initial plate-creation lineage events and an empty PMOT history. It predates `SFRN`, which is validly absent:

```json
{"seed":42,"radius_km":6370,"sample_spacing_km":10000,"duration_my":0,"time_step_my":2,"plates":2,"plate_warp_amplitude_km":1500,"plate_warp_feature_size_km":2500,"land_coverage":0.3,"ridge_elevation_km":-2.5,"abyssal_elevation_km":-6,"trench_elevation_km":-10,"max_continental_elevation_km":10,"max_plate_speed_km_per_my":100,"oceanic_dampening_km_per_my":0.17,"subduction_distance_km":600,"subduction_uplift_km_per_my":0.6,"continental_erosion_km_per_my":0.1,"sediment_accretion_km_per_my":0.3,"collision_penetration_km":300,"collision_distance_km":1000,"collision_coefficient_per_km":5e-7,"rifting_rate_per_my":0.004,"elevation_noise_amplitude_km":0.5,"elevation_noise_feature_size_km":2000,"rock_noise_amplitude_km":500,"rock_noise_feature_size_km":1000,"rock_reach_km":300,"rock_orogeny_max_age_my":150,"rock_arc_uplift_km_per_my":0.01}
```

Its `META` payload is these 878 bytes of text:

```json
{"library_version":"1.8.0","config":{"seed":42,"radius_km":6370,"sample_spacing_km":10000,"duration_my":0,"time_step_my":2,"plates":2,"plate_warp_amplitude_km":1500,"plate_warp_feature_size_km":2500,"land_coverage":0.3,"ridge_elevation_km":-2.5,"abyssal_elevation_km":-6,"trench_elevation_km":-10,"max_continental_elevation_km":10,"max_plate_speed_km_per_my":100,"oceanic_dampening_km_per_my":0.17,"subduction_distance_km":600,"subduction_uplift_km_per_my":0.6,"continental_erosion_km_per_my":0.1,"sediment_accretion_km_per_my":0.3,"collision_penetration_km":300,"collision_distance_km":1000,"collision_coefficient_per_km":5e-7,"rifting_rate_per_my":0.004,"elevation_noise_amplitude_km":0.5,"elevation_noise_feature_size_km":2000,"rock_noise_amplitude_km":500,"rock_noise_feature_size_km":1000,"rock_reach_km":300,"rock_orogeny_max_age_my":150,"rock_arc_uplift_km_per_my":0.01}}
```

Every byte of the file is listed below.
The first column is the offset in hexadecimal, the second the bytes in hexadecimal, and the third the field they encode.
A field longer than 16 bytes continues on the following lines.

<!-- example:begin -->
```text
0000  59 41 45 45 44 41 54 41                          identifier "YAEEDATA"
0008  01 00 00 00                                      format version = 1

000c  4d 45 54 41                                      section kind "META"
0010  6f 03 00 00 00 00 00 00                          payload length = 879
0018  7b 22 6c 69 62 72 61 72 79 5f 76 65 72 73 69 6f  payload: the JSON text shown above
0028  6e 22 3a 22 31 2e 31 31 2e 30 22 2c 22 63 6f 6e
0038  66 69 67 22 3a 7b 22 73 65 65 64 22 3a 34 32 2c
0048  22 72 61 64 69 75 73 5f 6b 6d 22 3a 36 33 37 30
0058  2c 22 73 61 6d 70 6c 65 5f 73 70 61 63 69 6e 67
0068  5f 6b 6d 22 3a 31 30 30 30 30 2c 22 64 75 72 61
0078  74 69 6f 6e 5f 6d 79 22 3a 30 2c 22 74 69 6d 65
0088  5f 73 74 65 70 5f 6d 79 22 3a 32 2c 22 70 6c 61
0098  74 65 73 22 3a 32 2c 22 70 6c 61 74 65 5f 77 61
00a8  72 70 5f 61 6d 70 6c 69 74 75 64 65 5f 6b 6d 22
00b8  3a 31 35 30 30 2c 22 70 6c 61 74 65 5f 77 61 72
00c8  70 5f 66 65 61 74 75 72 65 5f 73 69 7a 65 5f 6b
00d8  6d 22 3a 32 35 30 30 2c 22 6c 61 6e 64 5f 63 6f
00e8  76 65 72 61 67 65 22 3a 30 2e 33 2c 22 72 69 64
00f8  67 65 5f 65 6c 65 76 61 74 69 6f 6e 5f 6b 6d 22
0108  3a 2d 32 2e 35 2c 22 61 62 79 73 73 61 6c 5f 65
0118  6c 65 76 61 74 69 6f 6e 5f 6b 6d 22 3a 2d 36 2c
0128  22 74 72 65 6e 63 68 5f 65 6c 65 76 61 74 69 6f
0138  6e 5f 6b 6d 22 3a 2d 31 30 2c 22 6d 61 78 5f 63
0148  6f 6e 74 69 6e 65 6e 74 61 6c 5f 65 6c 65 76 61
0158  74 69 6f 6e 5f 6b 6d 22 3a 31 30 2c 22 6d 61 78
0168  5f 70 6c 61 74 65 5f 73 70 65 65 64 5f 6b 6d 5f
0178  70 65 72 5f 6d 79 22 3a 31 30 30 2c 22 6f 63 65
0188  61 6e 69 63 5f 64 61 6d 70 65 6e 69 6e 67 5f 6b
0198  6d 5f 70 65 72 5f 6d 79 22 3a 30 2e 31 37 2c 22
01a8  73 75 62 64 75 63 74 69 6f 6e 5f 64 69 73 74 61
01b8  6e 63 65 5f 6b 6d 22 3a 36 30 30 2c 22 73 75 62
01c8  64 75 63 74 69 6f 6e 5f 75 70 6c 69 66 74 5f 6b
01d8  6d 5f 70 65 72 5f 6d 79 22 3a 30 2e 36 2c 22 63
01e8  6f 6e 74 69 6e 65 6e 74 61 6c 5f 65 72 6f 73 69
01f8  6f 6e 5f 6b 6d 5f 70 65 72 5f 6d 79 22 3a 30 2e
0208  31 2c 22 73 65 64 69 6d 65 6e 74 5f 61 63 63 72
0218  65 74 69 6f 6e 5f 6b 6d 5f 70 65 72 5f 6d 79 22
0228  3a 30 2e 33 2c 22 63 6f 6c 6c 69 73 69 6f 6e 5f
0238  70 65 6e 65 74 72 61 74 69 6f 6e 5f 6b 6d 22 3a
0248  33 30 30 2c 22 63 6f 6c 6c 69 73 69 6f 6e 5f 64
0258  69 73 74 61 6e 63 65 5f 6b 6d 22 3a 31 30 30 30
0268  2c 22 63 6f 6c 6c 69 73 69 6f 6e 5f 63 6f 65 66
0278  66 69 63 69 65 6e 74 5f 70 65 72 5f 6b 6d 22 3a
0288  35 65 2d 37 2c 22 72 69 66 74 69 6e 67 5f 72 61
0298  74 65 5f 70 65 72 5f 6d 79 22 3a 30 2e 30 30 34
02a8  2c 22 65 6c 65 76 61 74 69 6f 6e 5f 6e 6f 69 73
02b8  65 5f 61 6d 70 6c 69 74 75 64 65 5f 6b 6d 22 3a
02c8  30 2e 35 2c 22 65 6c 65 76 61 74 69 6f 6e 5f 6e
02d8  6f 69 73 65 5f 66 65 61 74 75 72 65 5f 73 69 7a
02e8  65 5f 6b 6d 22 3a 32 30 30 30 2c 22 72 6f 63 6b
02f8  5f 6e 6f 69 73 65 5f 61 6d 70 6c 69 74 75 64 65
0308  5f 6b 6d 22 3a 35 30 30 2c 22 72 6f 63 6b 5f 6e
0318  6f 69 73 65 5f 66 65 61 74 75 72 65 5f 73 69 7a
0328  65 5f 6b 6d 22 3a 31 30 30 30 2c 22 72 6f 63 6b
0338  5f 72 65 61 63 68 5f 6b 6d 22 3a 33 30 30 2c 22
0348  72 6f 63 6b 5f 6f 72 6f 67 65 6e 79 5f 6d 61 78
0358  5f 61 67 65 5f 6d 79 22 3a 31 35 30 2c 22 72 6f
0368  63 6b 5f 61 72 63 5f 75 70 6c 69 66 74 5f 6b 6d
0378  5f 70 65 72 5f 6d 79 22 3a 30 2e 30 31 7d 7d
0387  75 0f 49 1b                                      CRC-32 of the 891 bytes from offset 000c = 1b490f75

038b  53 4d 50 4c                                      section kind "SMPL"
038f  94 00 00 00 00 00 00 00                          payload length = 148
0397  06 00 00 00                                      N = 6 samples
039b  cd f4 a8 62 4c b0 e1 3f                          sample 0 x = 0.5527707983925666
03a3  00 00 00 00 00 00 00 00                          sample 0 y = 0
03ab  ab aa aa aa aa aa ea 3f                          sample 0 z = 0.8333333333333334
03b3  8d d1 d2 b3 3f 6f e4 bf                          sample 1 x = -0.6385801803758554
03bb  17 00 ef a0 40 b8 e2 bf                          sample 1 y = -0.5849917548403053
03c3  00 00 00 00 00 00 e0 3f                          sample 1 z = 0.5
03cb  2a 45 a8 20 65 11 b6 3f                          sample 2 x = 0.08620292708680624
03d3  29 36 2e 29 7e 6e ef 3f                          sample 2 y = 0.9822378925616181
03db  54 55 55 55 55 55 c5 3f                          sample 2 z = 0.16666666666666663
03e3  be 62 fd e5 9d 32 e3 3f                          sample 3 x = 0.5999288074482008
03eb  da ae 4b 50 3f 0a e9 bf                          sample 3 y = -0.7825008934282451
03f3  58 55 55 55 55 55 c5 bf                          sample 3 z = -0.16666666666666674
03fb  a3 33 61 bd 07 4a eb bf                          sample 4 x = -0.8527868937322761
0403  7c 4c 49 e9 eb 4e c3 3f                          sample 4 y = 0.15084599390920406
040b  00 00 00 00 00 00 e0 bf                          sample 4 z = -0.5
0413  66 a1 22 2d 8d d9 dd 3f                          sample 5 x = 0.46640328796140407
041b  21 af 85 f6 ed fc d2 3f                          sample 5 y = 0.29668759416994034
0423  aa aa aa aa aa aa ea bf                          sample 5 z = -0.8333333333333333
042b  c0 a8 d3 44                                      CRC-32 of the 160 bytes from offset 038b = 44d3a8c0

042f  54 52 49 53                                      section kind "TRIS"
0433  64 00 00 00 00 00 00 00                          payload length = 100
043b  08 00 00 00                                      T = 8 triangles
043f  00 00 00 00 05 00 00 00 02 00 00 00              triangle 0 = samples 0, 5, 2
044b  00 00 00 00 03 00 00 00 05 00 00 00              triangle 1 = samples 0, 3, 5
0457  05 00 00 00 03 00 00 00 04 00 00 00              triangle 2 = samples 5, 3, 4
0463  02 00 00 00 04 00 00 00 01 00 00 00              triangle 3 = samples 2, 4, 1
046f  04 00 00 00 03 00 00 00 01 00 00 00              triangle 4 = samples 4, 3, 1
047b  03 00 00 00 00 00 00 00 01 00 00 00              triangle 5 = samples 3, 0, 1
0487  05 00 00 00 04 00 00 00 02 00 00 00              triangle 6 = samples 5, 4, 2
0493  01 00 00 00 00 00 00 00 02 00 00 00              triangle 7 = samples 1, 0, 2
049f  3f 76 78 72                                      CRC-32 of the 112 bytes from offset 042f = 7278763f

04a3  50 4c 41 54                                      section kind "PLAT"
04a7  44 00 00 00 00 00 00 00                          payload length = 68
04af  02 00 00 00                                      P = 2 plates
04b3  0c 48 40 81 e1 c6 ee 3f                          plate 0 axis x = 0.9617774509845289
04bb  01 64 3b bd 93 43 c0 bf                          plate 0 axis y = -0.1270622896179532
04c3  f0 53 3d 28 79 0c cf bf                          plate 0 axis z = -0.2425681539995419
04cb  7e 92 ec 8a c2 28 7c 3f                          plate 0 angular speed = 0.006874809200586028 rad/My
04d3  ee a4 9a 84 15 3e b6 3f                          plate 1 axis x = 0.08688482749370838
04db  d6 fb 38 21 d3 c9 ed 3f                          plate 1 axis y = 0.930886807334782
04e3  1c 95 c2 e7 73 b5 d6 3f                          plate 1 axis z = 0.3548249972612483
04eb  8f 3f 15 84 c3 ec 8a 3f                          plate 1 angular speed = 0.01314690348468142 rad/My
04f3  11 5e 03 44                                      CRC-32 of the 80 bytes from offset 04a3 = 44035e11

04f7  50 4c 49 4e                                      section kind "PLIN"
04fb  40 00 00 00 00 00 00 00                          payload length = 64
0503  02 00 00 00                                      P = 2 final plate identities
0507  00 00 00 00 00 00 00 00                          final plate label 0 stable identity = 0
050f  01 00 00 00 00 00 00 00                          final plate label 1 stable identity = 1
0517  02 00 00 00                                      E = 2 lifecycle events
051b  01                                               event 0 type = 1
051c  00 00 00                                         event 0 reserved bytes = zero
051f  00 00 00 00 00 00 00 00                          event 0 time = 0 My
0527  00 00 00 00 00 00 00 00                          event 0 created identity = 0
052f  01                                               event 1 type = 1
0530  00 00 00                                         event 1 reserved bytes = zero
0533  00 00 00 00 00 00 00 00                          event 1 time = 0 My
053b  01 00 00 00 00 00 00 00                          event 1 created identity = 1
0543  ea e4 d8 47                                      CRC-32 of the 76 bytes from offset 04f7 = 47d8e4ea

0547  50 4d 4f 54                                      section kind "PMOT"
054b  04 00 00 00 00 00 00 00                          payload length = 4
0553  00 00 00 00                                      M = 0 plate-motion intervals
0557  df af 0f cf                                      CRC-32 of the 16 bytes from offset 0547 = cf0fafdf

055b  53 46 52 4e                                      section kind "SFRN"
055f  04 00 00 00 00 00 00 00                          payload length = 4
0567  00 00 00 00                                      R = 0 subduction-front snapshots
056b  18 31 23 67                                      CRC-32 of the 16 bytes from offset 055b = 67233118

056f  54 45 56 54                                      section kind "TEVT"
0573  04 00 00 00 00 00 00 00                          payload length = 4
057b  00 00 00 00                                      R = 0 tectonic-event snapshots
057f  f3 ec 53 1c                                      CRC-32 of the 16 bytes from offset 056f = 1c53ecf3

0583  44 50 52 58                                      section kind "DPRX"
0587  08 00 00 00 00 00 00 00                          payload length = 8
058f  00 00 00 00                                      C = 0 collision-closure proxies
0593  00 00 00 00                                      R = 0 rift-opening proxies
0597  43 6c 64 64                                      CRC-32 of the 20 bytes from offset 0583 = 64646c43

059b  41 54 54 52                                      section kind "ATTR"
059f  21 00 00 00 00 00 00 00                          payload length = 33
05a7  05                                               name length = 5
05a8  70 6c 61 74 65                                   name "plate"
05ad  00                                               unit length = 0
05ae                                                   unit ""
05ae  02                                               element type = 2 (int32)
05af  01                                               components = 1
05b0  01 00 00 00                                      plate of sample 0 = 1
05b4  01 00 00 00                                      plate of sample 1 = 1
05b8  00 00 00 00                                      plate of sample 2 = 0
05bc  01 00 00 00                                      plate of sample 3 = 1
05c0  00 00 00 00                                      plate of sample 4 = 0
05c4  00 00 00 00                                      plate of sample 5 = 0
05c8  cb 98 75 80                                      CRC-32 of the 45 bytes from offset 059b = 807598cb

05cc  41 54 54 52                                      section kind "ATTR"
05d0  14 00 00 00 00 00 00 00                          payload length = 20
05d8  0a                                               name length = 10
05d9  63 72 75 73 74 5f 74 79 70 65                    name "crust_type"
05e3  00                                               unit length = 0
05e4                                                   unit ""
05e4  01                                               element type = 1 (uint8)
05e5  01                                               components = 1
05e6  00                                               crust_type of sample 0 = 0
05e7  00                                               crust_type of sample 1 = 0
05e8  01                                               crust_type of sample 2 = 1
05e9  00                                               crust_type of sample 3 = 0
05ea  00                                               crust_type of sample 4 = 0
05eb  01                                               crust_type of sample 5 = 1
05ec  d9 55 40 92                                      CRC-32 of the 32 bytes from offset 05cc = 924055d9

05f0  41 54 54 52                                      section kind "ATTR"
05f4  3f 00 00 00 00 00 00 00                          payload length = 63
05fc  09                                               name length = 9
05fd  74 68 69 63 6b 6e 65 73 73                       name "thickness"
0606  02                                               unit length = 2
0607  6b 6d                                            unit "km"
0609  04                                               element type = 4 (float64)
060a  01                                               components = 1
060b  00 00 00 00 00 00 1c 40                          thickness of sample 0 = 7
0613  00 00 00 00 00 00 1c 40                          thickness of sample 1 = 7
061b  00 00 00 00 00 80 41 40                          thickness of sample 2 = 35
0623  00 00 00 00 00 00 1c 40                          thickness of sample 3 = 7
062b  00 00 00 00 00 00 1c 40                          thickness of sample 4 = 7
0633  00 00 00 00 00 80 41 40                          thickness of sample 5 = 35
063b  2c c8 e1 5a                                      CRC-32 of the 75 bytes from offset 05f0 = 5ae1c82c

063f  41 54 54 52                                      section kind "ATTR"
0643  3f 00 00 00 00 00 00 00                          payload length = 63
064b  09                                               name length = 9
064c  65 6c 65 76 61 74 69 6f 6e                       name "elevation"
0655  02                                               unit length = 2
0656  6b 6d                                            unit "km"
0658  04                                               element type = 4 (float64)
0659  01                                               components = 1
065a  00 00 00 00 00 00 04 c0                          elevation of sample 0 = -2.5
0662  00 00 00 00 00 00 04 c0                          elevation of sample 1 = -2.5
066a  9a 99 99 99 99 99 b9 3f                          elevation of sample 2 = 0.1
0672  00 00 00 00 00 00 04 c0                          elevation of sample 3 = -2.5
067a  00 00 00 00 00 00 04 c0                          elevation of sample 4 = -2.5
0682  9a 99 99 99 99 99 b9 3f                          elevation of sample 5 = 0.1
068a  a0 12 9a ad                                      CRC-32 of the 75 bytes from offset 063f = ad9a12a0

068e  41 54 54 52                                      section kind "ATTR"
0692  41 00 00 00 00 00 00 00                          payload length = 65
069a  0b                                               name length = 11
069b  6f 63 65 61 6e 69 63 5f 61 67 65                 name "oceanic_age"
06a6  02                                               unit length = 2
06a7  4d 79                                            unit "My"
06a9  04                                               element type = 4 (float64)
06aa  01                                               components = 1
06ab  78 78 78 78 78 78 5a 40                          oceanic_age of sample 0 = 105.88235294117646
06b3  78 78 78 78 78 78 5a 40                          oceanic_age of sample 1 = 105.88235294117646
06bb  00 00 00 00 00 00 00 00                          oceanic_age of sample 2 = 0
06c3  78 78 78 78 78 78 5a 40                          oceanic_age of sample 3 = 105.88235294117646
06cb  78 78 78 78 78 78 5a 40                          oceanic_age of sample 4 = 105.88235294117646
06d3  00 00 00 00 00 00 00 00                          oceanic_age of sample 5 = 0
06db  34 ab 8f f6                                      CRC-32 of the 77 bytes from offset 068e = f68fab34

06df  41 54 54 52                                      section kind "ATTR"
06e3  a3 00 00 00 00 00 00 00                          payload length = 163
06eb  0f                                               name length = 15
06ec  72 69 64 67 65 5f 64 69 72 65 63 74 69 6f 6e     name "ridge_direction"
06fb  00                                               unit length = 0
06fc                                                   unit ""
06fc  04                                               element type = 4 (float64)
06fd  03                                               components = 3
06fe  00 00 00 00 00 00 00 00                          ridge_direction x of sample 0 = 0
0706  00 00 00 00 00 00 00 00                          ridge_direction y of sample 0 = 0
070e  00 00 00 00 00 00 00 00                          ridge_direction z of sample 0 = 0
0716  00 00 00 00 00 00 00 00                          ridge_direction x of sample 1 = 0
071e  00 00 00 00 00 00 00 00                          ridge_direction y of sample 1 = 0
0726  00 00 00 00 00 00 00 00                          ridge_direction z of sample 1 = 0
072e  00 00 00 00 00 00 00 00                          ridge_direction x of sample 2 = 0
0736  00 00 00 00 00 00 00 00                          ridge_direction y of sample 2 = 0
073e  00 00 00 00 00 00 00 00                          ridge_direction z of sample 2 = 0
0746  00 00 00 00 00 00 00 00                          ridge_direction x of sample 3 = 0
074e  00 00 00 00 00 00 00 00                          ridge_direction y of sample 3 = 0
0756  00 00 00 00 00 00 00 00                          ridge_direction z of sample 3 = 0
075e  00 00 00 00 00 00 00 00                          ridge_direction x of sample 4 = 0
0766  00 00 00 00 00 00 00 00                          ridge_direction y of sample 4 = 0
076e  00 00 00 00 00 00 00 00                          ridge_direction z of sample 4 = 0
0776  00 00 00 00 00 00 00 00                          ridge_direction x of sample 5 = 0
077e  00 00 00 00 00 00 00 00                          ridge_direction y of sample 5 = 0
0786  00 00 00 00 00 00 00 00                          ridge_direction z of sample 5 = 0
078e  92 07 59 35                                      CRC-32 of the 175 bytes from offset 06df = 35590792

0792  41 54 54 52                                      section kind "ATTR"
0796  41 00 00 00 00 00 00 00                          payload length = 65
079e  0b                                               name length = 11
079f  6f 72 6f 67 65 6e 79 5f 61 67 65                 name "orogeny_age"
07aa  02                                               unit length = 2
07ab  4d 79                                            unit "My"
07ad  04                                               element type = 4 (float64)
07ae  01                                               components = 1
07af  00 00 00 00 00 00 00 00                          orogeny_age of sample 0 = 0
07b7  00 00 00 00 00 00 00 00                          orogeny_age of sample 1 = 0
07bf  00 00 00 00 00 00 00 00                          orogeny_age of sample 2 = 0
07c7  00 00 00 00 00 00 00 00                          orogeny_age of sample 3 = 0
07cf  00 00 00 00 00 00 00 00                          orogeny_age of sample 4 = 0
07d7  00 00 00 00 00 00 00 00                          orogeny_age of sample 5 = 0
07df  ae bc 7a 7f                                      CRC-32 of the 77 bytes from offset 0792 = 7f7abcae

07e3  41 54 54 52                                      section kind "ATTR"
07e7  16 00 00 00 00 00 00 00                          payload length = 22
07ef  0c                                               name length = 12
07f0  6f 72 6f 67 65 6e 79 5f 74 79 70 65              name "orogeny_type"
07fc  00                                               unit length = 0
07fd                                                   unit ""
07fd  01                                               element type = 1 (uint8)
07fe  01                                               components = 1
07ff  00                                               orogeny_type of sample 0 = 0
0800  00                                               orogeny_type of sample 1 = 0
0801  00                                               orogeny_type of sample 2 = 0
0802  00                                               orogeny_type of sample 3 = 0
0803  00                                               orogeny_type of sample 4 = 0
0804  00                                               orogeny_type of sample 5 = 0
0805  68 3c d7 22                                      CRC-32 of the 34 bytes from offset 07e3 = 22d73c68

0809  41 54 54 52                                      section kind "ATTR"
080d  a2 00 00 00 00 00 00 00                          payload length = 162
0815  0e                                               name length = 14
0816  66 6f 6c 64 5f 64 69 72 65 63 74 69 6f 6e        name "fold_direction"
0824  00                                               unit length = 0
0825                                                   unit ""
0825  04                                               element type = 4 (float64)
0826  03                                               components = 3
0827  00 00 00 00 00 00 00 00                          fold_direction x of sample 0 = 0
082f  00 00 00 00 00 00 00 00                          fold_direction y of sample 0 = 0
0837  00 00 00 00 00 00 00 00                          fold_direction z of sample 0 = 0
083f  00 00 00 00 00 00 00 00                          fold_direction x of sample 1 = 0
0847  00 00 00 00 00 00 00 00                          fold_direction y of sample 1 = 0
084f  00 00 00 00 00 00 00 00                          fold_direction z of sample 1 = 0
0857  00 00 00 00 00 00 00 00                          fold_direction x of sample 2 = 0
085f  00 00 00 00 00 00 00 00                          fold_direction y of sample 2 = 0
0867  00 00 00 00 00 00 00 00                          fold_direction z of sample 2 = 0
086f  00 00 00 00 00 00 00 00                          fold_direction x of sample 3 = 0
0877  00 00 00 00 00 00 00 00                          fold_direction y of sample 3 = 0
087f  00 00 00 00 00 00 00 00                          fold_direction z of sample 3 = 0
0887  00 00 00 00 00 00 00 00                          fold_direction x of sample 4 = 0
088f  00 00 00 00 00 00 00 00                          fold_direction y of sample 4 = 0
0897  00 00 00 00 00 00 00 00                          fold_direction z of sample 4 = 0
089f  00 00 00 00 00 00 00 00                          fold_direction x of sample 5 = 0
08a7  00 00 00 00 00 00 00 00                          fold_direction y of sample 5 = 0
08af  00 00 00 00 00 00 00 00                          fold_direction z of sample 5 = 0
08b7  78 68 10 90                                      CRC-32 of the 174 bytes from offset 0809 = 90106878

08bb  41 54 54 52                                      section kind "ATTR"
08bf  3f 00 00 00 00 00 00 00                          payload length = 63
08c7  06                                               name length = 6
08c8  75 70 6c 69 66 74                                name "uplift"
08ce  05                                               unit length = 5
08cf  6b 6d 2f 4d 79                                   unit "km/My"
08d4  04                                               element type = 4 (float64)
08d5  01                                               components = 1
08d6  00 00 00 00 00 00 00 00                          uplift of sample 0 = 0
08de  00 00 00 00 00 00 00 00                          uplift of sample 1 = 0
08e6  00 00 00 00 00 00 00 00                          uplift of sample 2 = 0
08ee  00 00 00 00 00 00 00 00                          uplift of sample 3 = 0
08f6  00 00 00 00 00 00 00 00                          uplift of sample 4 = 0
08fe  00 00 00 00 00 00 00 00                          uplift of sample 5 = 0
0906  b0 da e2 db                                      CRC-32 of the 75 bytes from offset 08bb = dbe2dab0

090a  41 54 54 52                                      section kind "ATTR"
090e  13 00 00 00 00 00 00 00                          payload length = 19
0916  09                                               name length = 9
0917  72 6f 63 6b 5f 74 79 70 65                       name "rock_type"
0920  00                                               unit length = 0
0921                                                   unit ""
0921  01                                               element type = 1 (uint8)
0922  01                                               components = 1
0923  01                                               rock_type of sample 0 = 1
0924  01                                               rock_type of sample 1 = 1
0925  03                                               rock_type of sample 2 = 3
0926  01                                               rock_type of sample 3 = 1
0927  01                                               rock_type of sample 4 = 1
0928  03                                               rock_type of sample 5 = 3
0929  94 c6 66 91                                      CRC-32 of the 31 bytes from offset 090a = 9166c694

092d  41 54 54 52                                      section kind "ATTR"
0931  51 00 00 00 00 00 00 00                          payload length = 81
0939  1b                                               name length = 27
093a  73 75 62 64 75 63 74 69 6f 6e 5f 75 70 6c 69 66  name "subduction_uplift_budget_km"
094a  74 5f 62 75 64 67 65 74 5f 6b 6d
0955  02                                               unit length = 2
0956  6b 6d                                            unit "km"
0958  04                                               element type = 4 (float64)
0959  01                                               components = 1
095a  00 00 00 00 00 00 00 00                          subduction_uplift_budget_km of sample 0 = 0
0962  00 00 00 00 00 00 00 00                          subduction_uplift_budget_km of sample 1 = 0
096a  00 00 00 00 00 00 00 00                          subduction_uplift_budget_km of sample 2 = 0
0972  00 00 00 00 00 00 00 00                          subduction_uplift_budget_km of sample 3 = 0
097a  00 00 00 00 00 00 00 00                          subduction_uplift_budget_km of sample 4 = 0
0982  00 00 00 00 00 00 00 00                          subduction_uplift_budget_km of sample 5 = 0
098a  30 79 c0 e6                                      CRC-32 of the 93 bytes from offset 092d = e6c07930

098e  41 54 54 52                                      section kind "ATTR"
0992  50 00 00 00 00 00 00 00                          payload length = 80
099a  1a                                               name length = 26
099b  63 6f 6c 6c 69 73 69 6f 6e 5f 75 70 6c 69 66 74  name "collision_uplift_budget_km"
09ab  5f 62 75 64 67 65 74 5f 6b 6d
09b5  02                                               unit length = 2
09b6  6b 6d                                            unit "km"
09b8  04                                               element type = 4 (float64)
09b9  01                                               components = 1
09ba  00 00 00 00 00 00 00 00                          collision_uplift_budget_km of sample 0 = 0
09c2  00 00 00 00 00 00 00 00                          collision_uplift_budget_km of sample 1 = 0
09ca  00 00 00 00 00 00 00 00                          collision_uplift_budget_km of sample 2 = 0
09d2  00 00 00 00 00 00 00 00                          collision_uplift_budget_km of sample 3 = 0
09da  00 00 00 00 00 00 00 00                          collision_uplift_budget_km of sample 4 = 0
09e2  00 00 00 00 00 00 00 00                          collision_uplift_budget_km of sample 5 = 0
09ea  ff 92 14 4a                                      CRC-32 of the 92 bytes from offset 098e = 4a1492ff

09ee  41 54 54 52                                      section kind "ATTR"
09f2  47 00 00 00 00 00 00 00                          payload length = 71
09fa  11                                               name length = 17
09fb  65 72 6f 73 69 6f 6e 5f 62 75 64 67 65 74 5f 6b  name "erosion_budget_km"
0a0b  6d
0a0c  02                                               unit length = 2
0a0d  6b 6d                                            unit "km"
0a0f  04                                               element type = 4 (float64)
0a10  01                                               components = 1
0a11  00 00 00 00 00 00 00 00                          erosion_budget_km of sample 0 = 0
0a19  00 00 00 00 00 00 00 00                          erosion_budget_km of sample 1 = 0
0a21  00 00 00 00 00 00 00 00                          erosion_budget_km of sample 2 = 0
0a29  00 00 00 00 00 00 00 00                          erosion_budget_km of sample 3 = 0
0a31  00 00 00 00 00 00 00 00                          erosion_budget_km of sample 4 = 0
0a39  00 00 00 00 00 00 00 00                          erosion_budget_km of sample 5 = 0
0a41  81 68 ce b7                                      CRC-32 of the 83 bytes from offset 09ee = b7ce6881

0a45  41 54 54 52                                      section kind "ATTR"
0a49  4f 00 00 00 00 00 00 00                          payload length = 79
0a51  19                                               name length = 25
0a52  6f 63 65 61 6e 5f 64 61 6d 70 65 6e 69 6e 67 5f  name "ocean_dampening_budget_km"
0a62  62 75 64 67 65 74 5f 6b 6d
0a6b  02                                               unit length = 2
0a6c  6b 6d                                            unit "km"
0a6e  04                                               element type = 4 (float64)
0a6f  01                                               components = 1
0a70  00 00 00 00 00 00 00 00                          ocean_dampening_budget_km of sample 0 = 0
0a78  00 00 00 00 00 00 00 00                          ocean_dampening_budget_km of sample 1 = 0
0a80  00 00 00 00 00 00 00 00                          ocean_dampening_budget_km of sample 2 = 0
0a88  00 00 00 00 00 00 00 00                          ocean_dampening_budget_km of sample 3 = 0
0a90  00 00 00 00 00 00 00 00                          ocean_dampening_budget_km of sample 4 = 0
0a98  00 00 00 00 00 00 00 00                          ocean_dampening_budget_km of sample 5 = 0
0aa0  70 98 1f 71                                      CRC-32 of the 91 bytes from offset 0a45 = 711f9870

0aa4  41 54 54 52                                      section kind "ATTR"
0aa8  50 00 00 00 00 00 00 00                          payload length = 80
0ab0  1a                                               name length = 26
0ab1  74 72 65 6e 63 68 5f 66 6f 72 6d 61 74 69 6f 6e  name "trench_formation_budget_km"
0ac1  5f 62 75 64 67 65 74 5f 6b 6d
0acb  02                                               unit length = 2
0acc  6b 6d                                            unit "km"
0ace  04                                               element type = 4 (float64)
0acf  01                                               components = 1
0ad0  00 00 00 00 00 00 00 00                          trench_formation_budget_km of sample 0 = 0
0ad8  00 00 00 00 00 00 00 00                          trench_formation_budget_km of sample 1 = 0
0ae0  00 00 00 00 00 00 00 00                          trench_formation_budget_km of sample 2 = 0
0ae8  00 00 00 00 00 00 00 00                          trench_formation_budget_km of sample 3 = 0
0af0  00 00 00 00 00 00 00 00                          trench_formation_budget_km of sample 4 = 0
0af8  00 00 00 00 00 00 00 00                          trench_formation_budget_km of sample 5 = 0
0b00  ea d5 4d 9d                                      CRC-32 of the 92 bytes from offset 0aa4 = 9d4dd5ea

0b04  41 54 54 52                                      section kind "ATTR"
0b08  52 00 00 00 00 00 00 00                          payload length = 82
0b10  1c                                               name length = 28
0b11  73 65 64 69 6d 65 6e 74 5f 61 63 63 72 65 74 69  name "sediment_accretion_budget_km"
0b21  6f 6e 5f 62 75 64 67 65 74 5f 6b 6d
0b2d  02                                               unit length = 2
0b2e  6b 6d                                            unit "km"
0b30  04                                               element type = 4 (float64)
0b31  01                                               components = 1
0b32  00 00 00 00 00 00 00 00                          sediment_accretion_budget_km of sample 0 = 0
0b3a  00 00 00 00 00 00 00 00                          sediment_accretion_budget_km of sample 1 = 0
0b42  00 00 00 00 00 00 00 00                          sediment_accretion_budget_km of sample 2 = 0
0b4a  00 00 00 00 00 00 00 00                          sediment_accretion_budget_km of sample 3 = 0
0b52  00 00 00 00 00 00 00 00                          sediment_accretion_budget_km of sample 4 = 0
0b5a  00 00 00 00 00 00 00 00                          sediment_accretion_budget_km of sample 5 = 0
0b62  6f 9b 17 50                                      CRC-32 of the 94 bytes from offset 0b04 = 50179b6f

0b66  41 54 54 52                                      section kind "ATTR"
0b6a  b4 00 00 00 00 00 00 00                          payload length = 180
0b72  1e                                               name length = 30
0b73  73 75 62 64 75 63 74 69 6f 6e 5f 73 68 6f 72 74  name "subduction_shortening_proxy_km"
0b83  65 6e 69 6e 67 5f 70 72 6f 78 79 5f 6b 6d
0b91  02                                               unit length = 2
0b92  6b 6d                                            unit "km"
0b94  04                                               element type = 4 (float64)
0b95  03                                               components = 3
0b96  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km x of sample 0 = 0
0b9e  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km y of sample 0 = 0
0ba6  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km z of sample 0 = 0
0bae  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km x of sample 1 = 0
0bb6  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km y of sample 1 = 0
0bbe  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km z of sample 1 = 0
0bc6  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km x of sample 2 = 0
0bce  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km y of sample 2 = 0
0bd6  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km z of sample 2 = 0
0bde  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km x of sample 3 = 0
0be6  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km y of sample 3 = 0
0bee  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km z of sample 3 = 0
0bf6  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km x of sample 4 = 0
0bfe  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km y of sample 4 = 0
0c06  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km z of sample 4 = 0
0c0e  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km x of sample 5 = 0
0c16  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km y of sample 5 = 0
0c1e  00 00 00 00 00 00 00 00                          subduction_shortening_proxy_km z of sample 5 = 0
0c26  6d 41 9d 05                                      CRC-32 of the 192 bytes from offset 0b66 = 059d416d

0c2a  41 54 54 52                                      section kind "ATTR"
0c2e  b1 00 00 00 00 00 00 00                          payload length = 177
0c36  1b                                               name length = 27
0c37  73 75 62 64 75 63 74 69 6f 6e 5f 6c 61 74 65 72  name "subduction_lateral_proxy_km"
0c47  61 6c 5f 70 72 6f 78 79 5f 6b 6d
0c52  02                                               unit length = 2
0c53  6b 6d                                            unit "km"
0c55  04                                               element type = 4 (float64)
0c56  03                                               components = 3
0c57  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km x of sample 0 = 0
0c5f  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km y of sample 0 = 0
0c67  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km z of sample 0 = 0
0c6f  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km x of sample 1 = 0
0c77  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km y of sample 1 = 0
0c7f  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km z of sample 1 = 0
0c87  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km x of sample 2 = 0
0c8f  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km y of sample 2 = 0
0c97  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km z of sample 2 = 0
0c9f  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km x of sample 3 = 0
0ca7  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km y of sample 3 = 0
0caf  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km z of sample 3 = 0
0cb7  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km x of sample 4 = 0
0cbf  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km y of sample 4 = 0
0cc7  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km z of sample 4 = 0
0ccf  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km x of sample 5 = 0
0cd7  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km y of sample 5 = 0
0cdf  00 00 00 00 00 00 00 00                          subduction_lateral_proxy_km z of sample 5 = 0
0ce7  64 9d 33 e3                                      CRC-32 of the 189 bytes from offset 0c2a = e3339d64

0ceb  41 54 54 52                                      section kind "ATTR"
0cef  27 00 00 00 00 00 00 00                          payload length = 39
0cf7  1d                                               name length = 29
0cf8  73 75 62 64 75 63 74 69 6f 6e 5f 70 72 6f 78 79  name "subduction_proxy_availability"
0d08  5f 61 76 61 69 6c 61 62 69 6c 69 74 79
0d15  00                                               unit length = 0
0d16                                                   unit ""
0d16  01                                               element type = 1 (uint8)
0d17  01                                               components = 1
0d18  00                                               subduction_proxy_availability of sample 0 = 0
0d19  00                                               subduction_proxy_availability of sample 1 = 0
0d1a  00                                               subduction_proxy_availability of sample 2 = 0
0d1b  00                                               subduction_proxy_availability of sample 3 = 0
0d1c  00                                               subduction_proxy_availability of sample 4 = 0
0d1d  00                                               subduction_proxy_availability of sample 5 = 0
0d1e  5e 04 05 e3                                      CRC-32 of the 51 bytes from offset 0ceb = e305045e

0d22  45 4e 44 20                                      section kind "END "
0d26  00 00 00 00 00 00 00 00                          payload length = 0
0d2e  1f 11 8b 42                                      CRC-32 of the 12 bytes from offset 0d22 = 428b111f
```
<!-- example:end -->

From the listing: sample 0 is at latitude asin(0.8333333333333334) = 0.9851 radians (56.44° north) and longitude atan2(0, 0.5527707983925666) = 0.
Its elevation is −2.5 km, so its point on the surface is 6367.5 × (0.5527707983925666, 0, 0.8333333333333334) km from the centre.
It belongs to plate 1, as do samples 1 and 3; samples 2, 4, and 5 belong to plate 0.
Samples 2 and 5 are continental crust, 35 km thick, at 0.1 km; the other four are oceanic crust, 7 km thick, 105.88235294117646 My old, at −2.5 km.
Every sample has a neighbour of the other crust type, so every sample is at its coastal elevation.
No sample has an orogeny, so samples 2 and 5 are sedimentary rock (`rock_type` 3) and the others igneous (1).
Its neighbours, from triangles 0, 1, 5, and 7, are samples 1, 2, 3, and 5.

This Go program reads the example and prints what the listing shows.
Run it from the repository root:

```go
package main

import (
	"fmt"
	"os"

	"github.com/mattrcole/yaee"
)

func main() {
	f, err := os.Open("testdata/example.yaee")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()
	world, err := yaee.Read(f)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(world.Version, world.NumSamples(), world.NumTriangles())
	fmt.Println(world.Positions[0], world.Triangles[0])
	fmt.Println(world.Attribute("plate").Int32s)
	fmt.Println(world.Attribute("crust_type").Uint8s)
	fmt.Println(world.Attribute("elevation").Float64s)
	fmt.Println(world.Attribute("oceanic_age").Float64s[0])
	fmt.Println(world.Attribute("ridge_direction").Float64s[0:3])
	fmt.Println(world.Attribute("rock_type").Uint8s)
}
```

Output:

```text
1.8.0 6 8
[0.5527707983925666 0 0.8333333333333334] [0 5 2]
[1 1 0 1 0 0]
[0 0 1 0 0 1]
[-2.5 -2.5 0.1 -2.5 -2.5 0.1]
105.88235294117646
[0 0 0]
[1 1 3 1 1 3]
```
