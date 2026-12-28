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

| Measure (median of 3 rounds) | Rust + Axum | Python + FastAPI | Go + Gin + Huma |
| --- | --- | --- | --- |
| Requests per second, `GET /ping` | 17 348 | 1 307 | 23 051 |
| Mean latency at 50 connections | 2.9 ms | 38.2 ms | 2.2 ms |
| p99 latency | 11.0 ms | 66.3 ms | 8.9 ms |
| Memory under load | 16.4 MiB | 53.3 MiB | 8.7 MiB |
| Wrong answers or errors (all rounds) | 0 of 1 517 391 | 0 of 117 820 | 0 of 2 056 024 |

In this setup, Go served about 1.3 times the requests per second of Rust, and about 18 times those of Python. Every Go round was faster than every Rust round, with the order rotated. But the gap between Go and Rust depends on the setup (see [what changes the ranking](#what-changes-the-ranking)): outside Docker, a short check found them close. Python is an order of magnitude slower in every setup tried.

## Setup

| Item | Value |
| --- | --- |
| Machine | Laptop, Intel Core i5-5300U @ 2.30 GHz, 2 cores with 2 threads each, 7.6 GiB RAM, Linux 7.0. A desktop session and two unrelated containers were running |
| Servers | The spike images, unchanged: `spike-rust` (`6adf2cbeff08`), `spike-python` (`6c94a85028e9`), `spike-go` (`73c7378e07e8`) |
| Network | `--network host`: the load reaches each server directly, without Docker's port forwarding |
| Server limits | Pinned to one physical core (`--cpuset-cpus=0,2`), with `--memory=512m`. The three containers run at the same time; only one is under load at a time |
| Request | `GET /ping`, which returns `{"status":"ok"}`. No database, no input |
| Load tool | `loadgen`, a small Go program using only the standard library, written for this benchmark ([bench](bench/README.md)). It checks the status and body of every response |
| Load tool limits | Pinned to the other physical core (`taskset -c 1,3`) |
| Load settings | 50 keep-alive connections. 5 s warm-up per server, then 3 rounds of 30 s per server. The order rotates (Rust, Python, Go; then Python, Go, Rust; then Go, Rust, Python), so each server runs first, second and third once. The median is kept |

Each server runs with the defaults of its spike: Tokio's multi-threaded runtime for Rust (a static musl binary), one Uvicorn process with its access log on for Python, and the Go runtime defaults with `GIN_MODE=release` and no request log for Go. Nothing was tuned.

## Commands

```sh
# from docs/selection/studies/back-end/bench/
./run.sh
```

For each server, `run.sh` runs:

```sh
docker run -d --name bench-<tech> --network host -e PORT=<port> --cpuset-cpus=0,2 --memory=512m spike-<tech>
taskset -c 1,3 ./loadgen -url http://127.0.0.1:<port>/ping -c 50 -d 5s -body '{"status":"ok"}'     # warm-up, discarded
taskset -c 1,3 ./loadgen -url http://127.0.0.1:<port>/ping -c 50 -d 30s -body '{"status":"ok"}'    # once per round
docker stats --no-stream bench-<tech>                                                                # 20 s into each run
```

## Results

| Server | Round 1 (req/s) | Round 2 (req/s) | Round 3 (req/s) | Median (req/s) | Mean latency, median | p99, median | CPU, median |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Go + Gin + Huma | 24 366.4 | 23 051.2 | 21 113.4 | 23 051.2 | 2.17 ms | 8.85 ms | 169 % |
| Rust + Axum | 17 569.7 | 17 347.8 | 15 656.8 | 17 347.8 | 2.88 ms | 11.04 ms | 176 % |
| Python + FastAPI | 1 361.6 | 1 252.8 | 1 307.3 | 1 307.3 | 38.22 ms | 66.33 ms | 105 % |

100 % CPU is one hardware thread; the server's core has two. Python's single process uses only one. The load average of the machine rose from 1.7 to 5.7 during the session, and every server lost speed in its last round.

## What changes the ranking

Three other measurements were made the same day, on the same machine and with the same core pinning. They were shorter (one or two runs of 15 s, or 3 runs of 30 s for the first), so they show a direction, not a result.

| Setup | Rust + Axum | Go + Gin + Huma | Python + FastAPI |
| --- | --- | --- | --- |
| This page: Docker, host network, rotated rounds | 17 348 | 23 051 | 1 307 |
| Docker, published port (`-p 127.0.0.1:<port>:8080`), 3 runs, fixed order Rust, Python, Go | 12 366 | 8 277 | 939 |
| Docker, published port, one run each | 14 514 | 13 572 | |
| Outside Docker, binaries built on the machine (Rust with glibc) | 21 524 and 25 120 | 25 355 and 23 478 | |
| Outside Docker, plain Gin without Huma | | 22 938 and 22 819 | |

What they show:

- **Docker's port forwarding is a bottleneck.** With `-p`, requests from the host to `127.0.0.1` pass through `docker-proxy`, a separate process that is not pinned to a core. Every server served far less through it. The first run of the day used it, and its ranking (Rust first) did not hold.
- **Outside Docker, Rust and Go were close**, within the run-to-run spread.
- **Huma costs nothing measurable** on this route: plain Gin and Gin with Huma served the same rate.
- **The cause of Rust's lower rate in Docker was not identified.** The Rust image runs a static musl binary, and musl's memory allocator is known to be slower than glibc's under multi-threaded load. A short test of that binary outside Docker was inconclusive: 20 092 then 11 110 req/s.

## Same response check

All three servers return `{"status":"ok"}` with status 200 on every request. Go's body ends with a newline, which `loadgen` ignores when it compares bodies.

## Limits

- One route that does no work: no database, no input, no call to another service. It measures the framework and the runtime, not AREA's workload.
- Defaults, not tuned. Python runs one Uvicorn process and logs every request; more workers or no access log would change its number. Rust and Go use both threads of their core.
- The load generator runs on the same machine, on the other core. The machine also ran a desktop session, and its load rose during the session, so the numbers compare the servers with each other, not as absolute speeds.
- `loadgen` was written for this benchmark and is not a reviewed load tool. Its numbers are not directly comparable with oha or k6.
- One machine, one session, one day. Run-to-run spread in this run: 11 % for Rust, 8 % for Python, 14 % for Go. The Go and Rust gap (33 %) is larger than that spread here, but depends on the setup, as shown above.

## Earlier run, 2026-11-30

The first version of this page measured another set of servers: Actix Web, FastAPI and Gin, on `GET /rows/1` reading one row from PostgreSQL, with oha 1.17.0 on a 2 vCPU virtual machine. Gin came first (23 265 req/s), then Actix Web (14 226), then FastAPI (2 651). Its code is in [`poc/`](../../../../poc/), and the full page is in git history (commit `cb41204`).

Do not compare its numbers with this run: the frameworks (Actix Web, not Axum; Gin without Huma), the route, the database, the machine and the load tool all differ.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-30 | Results for FastAPI and Actix Web, then Gin with all three options run again, then judgments and reasons for choosing Go. | Liam |
| 2026-12-01 | Moved from `docs/benchmark/back-end.md`. To be redone. | Jean-Marc |
| 2026-12-02 | Redone on the three spike images (Axum, FastAPI, Gin with Huma) on `GET /ping`. The run of 2026-11-30 is summarized as history. | Jean-Marc |
| 2026-12-02 | Run again on the host network, with the order of the servers rotated across rounds. The first run of the day, through Docker's port forwarding, is kept as history. | Jean-Marc |
