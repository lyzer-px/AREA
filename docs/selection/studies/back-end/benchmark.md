# Back-end benchmark: Axum, FastAPI, Gin

| | |
|---|---|
| **Status** | Measured on 2026-12-02 - information only, not scored |
| **Last updated** | 2026-12-02 |
| **Owner** | Jean-Marc |
| **Study** | [back-end](README.md) |
| **Spikes** | [Rust](rust/README.md), [Python](python/README.md), [Go](go/README.md) |
| **Tools** | [bench](bench/README.md) |

This page measures how many requests per second each back-end spike serves, and how fast. Raw performance is deliberately not a criterion ([backend criteria](../../criteria/backend.md#deliberately-not-a-criterion)): AREA mostly waits on third-party APIs, so these numbers inform the choice but are not scored.

All three servers were measured with the same route, load tool, settings and machine, in one session, from the images built in the spikes, with no code change.

## Result summary

| Measure (median of 3 runs) | Rust + Axum | Python + FastAPI | Go + Gin + Huma |
| --- | --- | --- | --- |
| Requests per second, `GET /ping` | 12 366 | 939 | 8 277 |
| Mean latency at 50 connections | 4.0 ms | 53.2 ms | 6.0 ms |
| p99 latency | 9.8 ms | 102.0 ms | 22.5 ms |
| Memory under load (during run 3) | 19.9 MiB | 55.2 MiB | 9.1 MiB |
| Wrong answers or errors (all runs) | 0 of 1 153 020 | 0 of 89 424 | 0 of 754 823 |

Rust served about 1.5 times the requests per second of Go, and about 13 times those of Python. Go served about 9 times those of Python. On this machine, the run-to-run spread was 9 to 18 %, so only differences larger than that mean something.

## Setup

| Item | Value |
| --- | --- |
| Machine | Laptop, Intel Core i5-5300U @ 2.30 GHz, 2 cores with 2 threads each, 7.6 GiB RAM, Linux 7.0. A desktop session and two unrelated containers were running |
| Servers | The spike images, unchanged: `spike-rust` (`6adf2cbeff08`), `spike-python` (`6c94a85028e9`), `spike-go` (`73c7378e07e8`) |
| Server limits | One container at a time, pinned to one physical core (`--cpuset-cpus=0,2`), with `--memory=512m` |
| Request | `GET /ping`, which returns `{"status":"ok"}`. No database, no input |
| Load tool | `loadgen`, a small Go program using only the standard library, written for this run ([bench](bench/README.md)). It checks the status and body of every response. No load tool was installed on the machine |
| Load tool limits | Pinned to the other physical core (`taskset -c 1,3`) |
| Load settings | 50 keep-alive connections. 5 s warm-up, then 3 runs of 30 s. The median is kept |

Each server runs with the defaults of its spike: Tokio's multi-threaded runtime for Rust, one Uvicorn process with its access log on for Python, and the Go runtime defaults with `GIN_MODE=release` and no request log for Go. Nothing was tuned.

## Commands

```sh
# from docs/selection/studies/back-end/bench/
./run.sh
```

For each server, `run.sh` runs:

```sh
docker run -d --name bench-<tech> --cpuset-cpus=0,2 --memory=512m -p 127.0.0.1:<port>:8080 spike-<tech>
taskset -c 1,3 ./loadgen -url http://127.0.0.1:<port>/ping -c 50 -d 5s -body '{"status":"ok"}'     # warm-up, discarded
taskset -c 1,3 ./loadgen -url http://127.0.0.1:<port>/ping -c 50 -d 30s -body '{"status":"ok"}'    # 3 times
```

Memory under load was read with `docker stats --no-stream` 20 s into run 3. `run.sh` does not take that reading.

## Results

| Server | Run 1 (req/s) | Run 2 (req/s) | Run 3 (req/s) | Median (req/s) | Mean latency, median | p99, median | CPU during run 3 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Rust + Axum | 12 143.7 | 12 366.0 | 13 921.1 | 12 366.0 | 4.04 ms | 9.77 ms | 131 % |
| Go + Gin + Huma | 8 052.3 | 8 829.1 | 8 277.1 | 8 277.1 | 6.04 ms | 22.50 ms | 95 % |
| Python + FastAPI | 1 102.7 | 932.0 | 939.3 | 939.3 | 53.16 ms | 101.95 ms | 104 % |

100 % CPU is one hardware thread; the server's core has two.

## Same response check

All three servers return `{"status":"ok"}` with status 200 on every request. Go's body ends with a newline, which `loadgen` ignores when it compares bodies.

## Limits

- One route that does no work: no database, no input, no call to another service. It measures the framework and the runtime, not AREA's workload.
- Defaults, not tuned. Python runs one Uvicorn process and logs every request; more workers or no access log would change its number. Rust and Go use both threads of their core.
- The load generator runs on the same machine, on the other core. The machine also ran a desktop session, so the numbers compare the servers with each other, not as absolute speeds.
- `loadgen` was written for this run and is not a reviewed load tool. Its numbers are not directly comparable with oha or k6.
- One machine, one session, one day. Run-to-run spread: 14 % for Rust, 18 % for Python, 9 % for Go.

## Earlier run, 2026-11-30

The previous version of this page measured another set of servers: Actix Web, FastAPI and Gin, on `GET /rows/1` reading one row from PostgreSQL, with oha 1.17.0 on a 2 vCPU virtual machine. Gin came first (23 265 req/s), then Actix Web (14 226), then FastAPI (2 651). Its code is in [`poc/`](../../../../poc/), and the full page is in git history (commit `cb41204`).

Do not compare its numbers with this run: the frameworks (Actix Web, not Axum; Gin without Huma), the route, the database, the machine and the load tool all differ. The ranking of Rust and Go is reversed between the two runs, so neither run supports a claim that one of them is faster in general.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-30 | Results for FastAPI and Actix Web, then Gin with all three options run again, then judgments and reasons for choosing Go. | Liam |
| 2026-12-01 | Moved from `docs/benchmark/back-end.md`. To be redone. | Jean-Marc |
| 2026-12-02 | Redone on the three spike images (Axum, FastAPI, Gin with Huma) on `GET /ping`. The run of 2026-11-30 is summarized as history. | Jean-Marc |
