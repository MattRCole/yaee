#!/usr/bin/env bash
# Build a world directory from scratch by running every pipeline stage.
# See docs/world-directory.md and docs/pipeline.md.
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)

usage() {
  cat <<'EOF'
Usage:
  scripts/build-world.sh WORLD_DIR [options]

Builds WORLD_DIR from scratch by running yaee generate, fengine pack,
erode, optional weather attach, simulation run, and finally verifies the
world directory with "yaee world -dir WORLD_DIR -verify".

WORLD_DIR is required. It is created if it does not exist.

Options:
  --seed N               Tectonic seed passed to "yaee generate". Default: 1.
  --spacing KM          Sample spacing in km passed as -spacing. Default: 25.
  --duration MY         Simulated time in My passed as -duration. Default: 250.
  --domain-spacing KM   Erosion domain spacing in km passed as
                          -domain-spacing to erode. Default: 12.5.
  --erosion-steps N     Number of erosion steps passed as -steps. Default: 100.
  --simulation-years N  Number of simulated years passed as -years. Default: 100.
  --monthly-dir DIR      PlaSiC monthly output directory. When given, runs
                          "weather attach -world WORLD_DIR -monthly DIR" after
                          erosion. Default: none (weather is skipped).
  --no-features         Skip the "fengine pack" stage.
  --no-simulation       Skip the "simulation run" stage.
  -h, --help             Print this usage text and exit.

Each option taking a value also accepts --name=value.
EOF
}

if [[ $# -lt 1 ]]; then
  echo "build-world.sh: WORLD_DIR is required" >&2
  usage >&2
  exit 2
fi

case "$1" in
  -h|--help)
    usage
    exit 0
    ;;
esac

WORLD_DIR=$1
shift

SEED=1
SPACING=25
DURATION=250
DOMAIN_SPACING=12.5
EROSION_STEPS=100
SIMULATION_YEARS=100
MONTHLY_DIR=""
NO_FEATURES=0
NO_SIMULATION=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --seed|--spacing|--duration|--domain-spacing|--erosion-steps|--simulation-years|--monthly-dir)
      if [[ $# -lt 2 ]]; then
        echo "build-world.sh: $1 requires a value" >&2
        usage >&2
        exit 2
      fi
      opt=$1
      val=$2
      shift 2
      ;;
    --seed=*|--spacing=*|--duration=*|--domain-spacing=*|--erosion-steps=*|--simulation-years=*|--monthly-dir=*)
      opt=${1%%=*}
      val=${1#*=}
      shift
      ;;
    --no-features)
      NO_FEATURES=1
      shift
      continue
      ;;
    --no-simulation)
      NO_SIMULATION=1
      shift
      continue
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "build-world.sh: unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac

  case "$opt" in
    --seed)             SEED=$val ;;
    --spacing)         SPACING=$val ;;
    --duration)        DURATION=$val ;;
    --domain-spacing) DOMAIN_SPACING=$val ;;
    --erosion-steps)  EROSION_STEPS=$val ;;
    --simulation-years) SIMULATION_YEARS=$val ;;
    --monthly-dir)    MONTHLY_DIR=$val ;;
  esac
done

case "$WORLD_DIR" in
  /*) WORLD=$WORLD_DIR ;;
  *)  WORLD="$PWD/$WORLD_DIR" ;;
esac

if [[ -n "$MONTHLY_DIR" ]]; then
  case "$MONTHLY_DIR" in
    /*) ;;
    *) MONTHLY_DIR="$PWD/$MONTHLY_DIR" ;;
  esac
fi

echo "Stage 1/6: yaee generate (seed $SEED, spacing $SPACING km, duration $DURATION My)"
(
  cd "$ROOT"
  go run ./cmd/yaee generate \
    -seed "$SEED" \
    -spacing "$SPACING" \
    -duration "$DURATION" \
    -world "$WORLD"
)

if [[ "$NO_FEATURES" -eq 0 ]]; then
  echo "Stage 2/6: fengine pack"
  (
    cd "$ROOT/feature-engine"
    go run ./cmd/fengine pack -world "$WORLD"
  )
else
  echo "Stage 2/6: fengine pack (skipped: --no-features)"
fi

echo "Stage 3/6: erode (domain spacing $DOMAIN_SPACING km, steps $EROSION_STEPS)"
(
  cd "$ROOT/erosion"
  go run ./cmd/erode \
    -world "$WORLD" \
    -domain-spacing "$DOMAIN_SPACING" \
    -steps "$EROSION_STEPS"
)

if [[ -n "$MONTHLY_DIR" ]]; then
  echo "Stage 4/6: weather attach (-monthly $MONTHLY_DIR)"
  (
    cd "$ROOT/weather"
    go run ./cmd/weather attach -world "$WORLD" -monthly "$MONTHLY_DIR"
  )
else
  echo "Stage 4/6: weather attach (skipped: no --monthly-dir)"
fi

if [[ "$NO_SIMULATION" -eq 0 ]]; then
  echo "Stage 5/6: simulation run (years $SIMULATION_YEARS)"
  (
    cd "$ROOT/simulation"
    go run ./cmd/simulation run -world "$WORLD" -years "$SIMULATION_YEARS"
  )
else
  echo "Stage 5/6: simulation run (skipped: --no-simulation)"
fi

echo "Stage 6/6: yaee world -verify"
(
  cd "$ROOT"
  go run ./cmd/yaee world -dir "$WORLD" -verify >/dev/null
)

echo "World directory: $WORLD"
