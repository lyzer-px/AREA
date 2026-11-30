# Back-end benchmark: Gin, FastAPI, Actix Web

Study: [back-end](../study/back-end.md). Plan: [poc-evidence](../planning/poc-evidence.md). Run on 2026-11-30.

Gin was not measured. Its Go modules could not be downloaded in the test environment (see [Gin status](#gin-status)).

## Result summary

| Measure | Gin | FastAPI | Actix Web |
| --- | --- | --- | --- |
| Requests per second, `GET /rows/1` (median of 3 runs) | Not run | 2 803 | 14 602 |
| Mean latency at 50 connections (median of 3 runs) | Not run | 17.837 ms | 3.421 ms |
| Lines of code, whole server file (non-blank) | 79 (not compiled) | 36 | 62 |
| Minutes to write both routes | Not measured | Not measured | Not measured |

Actix Web served about 5.2 times the requests per second of FastAPI. These numbers compare the options on one small machine. They do not predict production load.

## Setup

| Item | Value |
| --- | --- |
| Machine | 2 vCPU Intel Xeon @ 2.30 GHz, 1 thread per core, 7.8 GiB RAM, Linux 6.18 (sandbox VM) |
| Database | PostgreSQL 17.9 (pgembed binaries), database `poc`, table `poc_rows`. One instance for all servers |
| Pool | min 2, max 10 connections, in each server |
| Request | `GET /rows/1`. The same row for every run |
| Load tool | oha 1.17.0, run on the same machine as the servers |
| Load settings | 50 connections. 5 s warm-up, then 3 runs of 30 s. The median is kept |

The team's testing page names k6. k6 could not be downloaded in the test environment, so oha was used. A k6 run is needed to compare with the testing page.

## Commands

| Server | Start command | Notes |
| --- | --- | --- |
| FastAPI | `.venv/bin/uvicorn app:app --host 127.0.0.1 --port 8001 --no-access-log` | 1 process (default). Access log off |
| Actix Web | `cargo build --release`, then `./target/release/poc-actix` (port 8003) | 2 workers (default, one per core). No request log by default |
| Gin | Not run | See Gin status |

Load command, for each server and each run:

`oha -z 30s -c 50 --no-tui --output-format json http://127.0.0.1:PORT/rows/1`

The warm-up uses `-z 5s` with the same options and its output is discarded.

## Results

| Server | Run 1 (req/s) | Run 2 (req/s) | Run 3 (req/s) | Median (req/s) | Mean latency, median | Success |
| --- | --- | --- | --- | --- | --- | --- |
| FastAPI | 3 077.4 | 2 803.1 | 2 721.5 | 2 803.1 | 17.837 ms | 100 % |
| Actix Web | 14 602.3 | 14 567.8 | 14 761.1 | 14 602.3 | 3.421 ms | 100 % |

Raw oha output for each run is in the test environment (`results/*_run*.json`). It is not committed.

## Same response check

The PoC rule is that both routes return the same response to the same request.

| Request | FastAPI | Actix Web | Same |
| --- | --- | --- | --- |
| `GET /rows/1` | 200 `{"id":1,"name":"seed","value":42}` | 200, same body | Yes |
| `GET /rows/999` | 404 `{"error":"not found"}` | 404, same body | Yes |
| `POST /rows` with `{"name":"seed","value":42}` | 201, one new row | 201, one new row | Body shape yes. `id` differs because both servers share one sequence |

## Measures

### Lines of code

Count of non-blank lines in the server file. This includes imports, models, both route handlers and the setup.

| Server | File | Lines |
| --- | --- | --- |
| FastAPI | `app.py` | 36 |
| Actix Web | `src/main.rs` | 62 |
| Gin | `main.go` (written, never compiled) | 79 |

### Minutes to write

Not measured. An AI agent wrote all the code, so the time it took does not show how long a developer would take. No value is recorded.

### Documentation used per step

These are the official references for each step. In this run they were used from memory and were not opened, so no page was checked line by line. Each step was checked by running the server and comparing the responses.

| Step | Documentation | Opened in this run |
| --- | --- | --- |
| FastAPI routes, models, lifespan | fastapi.tiangolo.com (path operations, lifespan events) | No |
| FastAPI database access | magicstack.github.io/asyncpg (pools, `fetchrow`) | No |
| Actix Web handlers, `Data`, `Json`, `HttpServer` | actix.rs/docs | No |
| Actix Web database access | docs.rs/sqlx (`PgPoolOptions`, `query_as`, `FromRow`) | No |
| Gin routes and JSON | gin-gonic.com/docs | No |
| Gin database access | pkg.go.dev/github.com/jackc/pgx/v5 | No |

### Ease of use and documentation quality

Recorded as observations from this run, not scored.

| Option | Observation |
| --- | --- |
| FastAPI | Worked on the first run. Pinned versions: FastAPI 0.165.0, asyncpg 0.32.0, uvicorn 0.55.0, pydantic 2.14.4 |
| Actix Web | `FromRow` needed the sqlx `macros` feature. Release build took 2 m 46 s on this machine, while oha was building in parallel. Versions: actix-web 4.20.0, sqlx 0.8.6, Rust 1.97.0 |
| Gin | Not run. The Go toolchain here is 1.24.7, and the latest Gin needs Go 1.25 or later |

## Gin status

Gin was not measured. The Go module proxy refused the downloads in the test environment:

- Gin v1.10.1 failed on `golang.org/x/arch`, a dependency of `bytedance/sonic`. The proxy returned Forbidden.
- Gin v1.9.1 failed on the Gin module itself. The proxy returned Forbidden.

No mirror, stub or `replace` directive was used. Any of these would change the code under test.

The Gin source is written at `gin/main.go` in the test environment, with the same two routes. It has not been compiled.

Next step: run the Gin server on a machine with Go module access, with the same load command and settings, then add a row to the results table.

## Limits

- The load tool and the servers share 2 vCPUs. Use the numbers to compare the options, not as absolute speeds.
- Each server uses its framework's default worker setup. Nothing was tuned.
- FastAPI runs without an access log, to match Actix Web's default of no request log.
- Malformed request bodies get different error codes: FastAPI returns 422 and Actix Web returns 400. This was not benchmarked.
- One endpoint, one row, one machine, one day.

## Code

The PoC code is not committed to the repository, as the PoC rules require. It is kept outside the repository in the test environment.
