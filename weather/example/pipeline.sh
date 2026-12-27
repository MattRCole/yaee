#!/usr/bin/env bash
# Example end-to-end weather pipeline for a yaee world.
#
# 1. Pre-erosion surface -> slab-ocean PlaSiC pre-run (cheap).
# 2. Attach that climate to the pre-erosion world.
# 3. Erode the world using PlaSiC runoff.
# 4. Eroded surface -> cold-start 3-D-ocean PlaSiC final run, seeding its
#    initial surface temperature and sea ice from the slab run's final year.
# 5. Attach the final climate to the eroded world.
#
# PlaSiC warm starts deliberately ignore --data-dir and restore orography and
# land mask from the restart, and a restart also cannot change resolution.
# Both runs below are therefore cold starts; the slab run is reused only for
# its climate output and as an initial-condition seed.
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
WORLD="${WORLD:-$REPO/tmp/tune25-baked.yaee}"
HEIGHT_PRE="${HEIGHT_PRE:-baked_elevation}"
HEIGHT_ERODED="${HEIGHT_ERODED:-eroded_elevation}"
WORK="${WORK:-$REPO/tmp/plasic-pipeline-example}"

PLASIC_ROOT="${PLASIC_ROOT:-$HOME/src/PlaSiC}"
PLASIC_SLAB="${PLASIC_SLAB:-$PLASIC_ROOT/build/T21_L10_MPI_P16/plasic.x}"
PLASIC_3D="${PLASIC_3D:-$PLASIC_ROOT/build/T21_L10_MPI_P16_O16/plasic.x}"
MPIRUN="${MPIRUN:-mpirun}"
RANKS="${RANKS:-16}"
CO2_PPM="${CO2_PPM:-360}"

# Demo lengths: one simulated year in each stage. Increase for production.
SLAB_YEARS="${SLAB_YEARS:-1}"
FINAL_YEARS="${FINAL_YEARS:-1}"
SLAB_STEPS="${SLAB_STEPS:-$((SLAB_YEARS * 360 * 48))}"
FINAL_STEPS="${FINAL_STEPS:-$((FINAL_YEARS * 360 * 48))}"

EROSION_STEPS="${EROSION_STEPS:-5}"
EROSION_DT="${EROSION_DT:-2}"
EROSION_K="${EROSION_K:-0.001}"
EROSION_DIFFUSION="${EROSION_DIFFUSION:-10}"

mkdir -p "$WORK"
echo "repo=$REPO"
echo "world=$WORLD height_pre=$HEIGHT_PRE height_eroded=$HEIGHT_ERODED work=$WORK"
echo "slab_binary=$PLASIC_SLAB"
echo "3d_binary=$PLASIC_3D ranks=$RANKS slab_steps=$SLAB_STEPS final_steps=$FINAL_STEPS"

cd "$REPO/weather"

echo "== 1. pre-erosion surface =="
go run ./cmd/weather surface \
  -in "$WORLD" \
  -out "$WORK/surface-pre" \
  -resolution T21 \
  -height-attribute "$HEIGHT_PRE"

echo "== 2. slab-ocean pre-run ($SLAB_YEARS simulated year(s)) =="
go run ./cmd/weather run \
  -mpirun "$MPIRUN" \
  -plasic "$PLASIC_SLAB" \
  -ranks "$RANKS" \
  -data-dir "$WORK/surface-pre" \
  -monthly-dir "$WORK/monthly-slab" \
  -progress "$WORK/progress-slab.txt" \
  -steps "$SLAB_STEPS" \
  -co2-ppm "$CO2_PPM" \
  -calendar 360day

echo "== 3. attach slab climate to the pre-erosion world =="
go run ./cmd/weather attach \
  -in "$WORLD" \
  -monthly "$WORK/monthly-slab" \
  -land-attribute "$HEIGHT_PRE" \
  -out "$WORK/world-pre-climate.yaee" \
  -manifest "$WORK/pre-climate-manifest.json"

echo "== 4. erode using PlaSiC runoff =="
(
  cd "$REPO/erosion"
  go run ./cmd/erode \
    -in "$WORK/world-pre-climate.yaee" \
    -height-attribute "$HEIGHT_PRE" \
    -runoff-attribute runoff \
    -out "$WORK/world-eroded.yaee" \
    -steps "$EROSION_STEPS" \
    -dt "$EROSION_DT" \
    -k "$EROSION_K" \
    -diffusion "$EROSION_DIFFUSION"
)

echo "== 5. eroded surface, seeded from the slab final year =="
go run ./cmd/weather surface \
  -in "$WORK/world-eroded.yaee" \
  -out "$WORK/surface-eroded" \
  -resolution T21 \
  -height-attribute "$HEIGHT_ERODED" \
  -seed-monthly "$WORK/monthly-slab"

echo "== 6. 3-D-ocean final run ($FINAL_YEARS simulated year(s)) =="
go run ./cmd/weather run \
  -mpirun "$MPIRUN" \
  -plasic "$PLASIC_3D" \
  -ranks "$RANKS" \
  -data-dir "$WORK/surface-eroded" \
  -monthly-dir "$WORK/monthly-final" \
  -progress "$WORK/progress-final.txt" \
  -steps "$FINAL_STEPS" \
  -co2-ppm "$CO2_PPM" \
  -calendar 360day

echo "== 7. attach final climate to the eroded world =="
go run ./cmd/weather attach \
  -in "$WORK/world-eroded.yaee" \
  -monthly "$WORK/monthly-final" \
  -out "$WORK/world-eroded-climate.yaee" \
  -manifest "$WORK/final-climate-manifest.json"

echo "done: $WORK/world-eroded-climate.yaee"
