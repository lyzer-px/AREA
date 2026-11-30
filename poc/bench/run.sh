#!/bin/bash
# Benchmark: GET /rows/1 on each back-end PoC server, same tool, same settings, same machine.
# Start the three servers first: FastAPI on 8001, Gin on 8002, Actix Web on 8003.
# Usage: bench/run.sh   (needs oha on PATH, or set OHA=/path/to/oha)
# Output: one JSON file per run in bench/results/, then bench/results/summary.json.
set -u
DIR="$(cd "$(dirname "$0")" && pwd)"
OHA="${OHA:-oha}"
export OUT="${OUT:-$DIR/results}"
CONC=50
DUR=30s
WARM=5s
mkdir -p "$OUT"

for entry in "fastapi:8001" "actix:8003" "gin:8002"; do
  name=${entry%%:*}
  port=${entry##*:}
  url="http://127.0.0.1:${port}/rows/1"

  echo "== ${name} warm-up (${WARM})"
  "$OHA" -z "$WARM" -c "$CONC" --no-tui --output-format json "$url" > /dev/null

  for run in 1 2 3; do
    echo "== ${name} run ${run} (${DUR}, c=${CONC})"
    "$OHA" -z "$DUR" -c "$CONC" --no-tui --output-format json "$url" > "${OUT}/${name}_run${run}.json"
  done
done

python3 -I "$DIR/summary.py"
