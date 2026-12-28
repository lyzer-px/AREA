#!/bin/sh
# Load-tests the three spike images on GET /ping, as described in ../benchmark.md.
# Needs the images spike-rust, spike-python and spike-go (see each spike's README),
# Docker, Go, curl and taskset. Results go to ./results/.
set -eu
cd "$(dirname "$0")"
go build -o loadgen .
rm -rf results && mkdir -p results

SERVERS="rust:9201 python:9202 go:9203"
port_of() { for e in $SERVERS; do [ "${e%%:*}" = "$1" ] && echo "${e##*:}"; done; }
load() { # name duration output
  taskset -c 1,3 ./loadgen -url "http://127.0.0.1:$(port_of "$1")/ping" -c 50 -d "$2" -body '{"status":"ok"}' > "$3"
}

cleanup() { for e in $SERVERS; do docker rm -f "bench-${e%%:*}" >/dev/null 2>&1 || true; done; }
trap cleanup EXIT
cleanup

# Each server runs on the host network (no Docker port forwarding), pinned to one
# physical core (CPUs 0 and 2). The load generator runs on the other core (CPUs 1 and 3).
for e in $SERVERS; do
  name=${e%%:*}; port=${e##*:}
  docker run -d --name "bench-$name" --network host -e PORT="$port" \
    --cpuset-cpus=0,2 --memory=512m "spike-$name" >/dev/null
  i=0
  until [ "$(curl -s -m 1 "localhost:$port/ping")" = '{"status":"ok"}' ]; do
    i=$((i + 1)); [ "$i" -lt 30 ] || { echo "spike-$name did not answer" >&2; exit 1; }; sleep 0.5
  done
  load "$name" 5s /dev/null   # warm-up
done

# Three rounds; the order rotates so that each server runs first, second and third once.
for round in 1 2 3; do
  case $round in 1) order="rust python go";; 2) order="python go rust";; 3) order="go rust python";; esac
  for name in $order; do
    echo "round $round: $name (load average $(cut -d' ' -f1 /proc/loadavg))"
    (sleep 20; docker stats --no-stream --format '{{.MemUsage}} {{.CPUPerc}}' "bench-$name" \
      > "results/$name-round$round-stats.txt") &
    load "$name" 30s "results/$name-round$round.json"
    wait
    cat "results/$name-round$round.json"
  done
done
