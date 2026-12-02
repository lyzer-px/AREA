# Back-end benchmark: Gin, FastAPI, Actix Web

| | |
|---|---|
| **Status** | To be redone - measured on 2026-11-30 |
| **Last updated** | 2026-12-01 |
| **Owner** | Jean-Marc |
| **Study** | [back-end](README.md) |
| **Plan** | [poc-evidence](../../../planning/poc-evidence.md) |

All three options were measured with the same route, load tool, settings and machine, in one session.

## Result summary

| Measure | Gin | FastAPI | Actix Web |
| --- | --- | --- | --- |
| Requests per second, `GET /rows/1` (median of 3 runs) | 23 265 | 2 651 | 14 226 |
| Mean latency at 50 connections (median of 3 runs) | 2.147 ms | 18.860 ms | 3.512 ms |
| Lines of code, whole server file (non-blank) | 79 | 36 | 62 |
| Minutes to write both routes | Not measured | Not measured | Not measured |

Relative to FastAPI, Actix Web served about 5.4 times the requests per second and Gin about 8.8 times. Gin served about 1.6 times the requests per second of Actix Web. These numbers compare the options on one small machine. They do not predict production load.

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
| Gin | `go build -o poc-gin .`, then `GIN_MODE=release ./poc-gin` (port 8002) | Go runtime default. `gin.New()` with recovery only, no request logger |

Load command, for each server and each run:

`oha -z 30s -c 50 --no-tui --output-format json http://127.0.0.1:PORT/rows/1`

The warm-up uses `-z 5s` with the same options and its output is discarded.

## Results

| Server | Run 1 (req/s) | Run 2 (req/s) | Run 3 (req/s) | Median (req/s) | Mean latency, median | Success |
| --- | --- | --- | --- | --- | --- | --- |
| Gin | 23 742.0 | 20 542.6 | 23 264.8 | 23 264.8 | 2.147 ms | 100 % |
| Actix Web | 14 225.8 | 14 007.7 | 14 724.0 | 14 225.8 | 3.512 ms | 100 % |
| FastAPI | 2 778.0 | 2 641.5 | 2 651.0 | 2 651.0 | 18.860 ms | 100 % |

Raw oha output for each run is in the test environment (`results/*_run*.json`). It is not committed.

### Earlier run, same machine

An earlier run on the same day, with FastAPI and Actix Web only, gave a median of 2 803 req/s for FastAPI and 14 602 req/s for Actix Web. The gap between the two runs is the run-to-run variation on this machine. Compare the options within the same run.

## Same response check

The PoC rule is that all routes return the same response to the same request.

| Request | FastAPI | Actix Web | Gin | Same |
| --- | --- | --- | --- | --- |
| `GET /rows/1` | 200 `{"id":1,"name":"seed","value":42}` | 200, same body | 200, same body | Yes |
| `GET /rows/999` | 404 `{"error":"not found"}` | 404, same body | 404, same body | Yes |
| `POST /rows` with `{"name":"seed","value":42}` | 201, one new row | 201, one new row | 201, one new row | Body shape yes. `id` differs because all servers share one sequence |

## Measures

### Lines of code

Count of non-blank lines in the server file. This includes imports, models, route handlers and setup.

| Server | File | Lines |
| --- | --- | --- |
| FastAPI | `app.py` | 36 |
| Actix Web | `src/main.rs` | 62 |
| Gin | `main.go` | 79 |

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

### Ease of writing and documentation

These are judgments, not test results. The documentation pages were not opened, so the documentation ratings must be checked against the official docs.

| Criterion | FastAPI | Actix Web | Gin |
| --- | --- | --- | --- |
| Ease of writing (judgment) | Easiest of the three. Least code: 36 lines | Hardest of the three. Rust ownership and async. 62 lines | Simple language, verbose error handling. Easier than Rust (team judgment). 79 lines |
| Documentation (judgment, to verify) | Detailed docs with tutorials | Docs and examples exist. Learning material thinner than for Go and Python (team study, to verify) | Strong official Go docs. Gin has a guide and examples |

Line count does not show Go as easier than Rust in this PoC: Gin's file is 79 lines, and Actix Web's is 62. The team's reason for Go rests on its own judgment, not on this count.

#### Observations from this run

Recorded as observations from this run, not scored.

| Option | Observation |
| --- | --- |
| FastAPI | Worked on the first run. Pinned versions: FastAPI 0.165.0, asyncpg 0.32.0, uvicorn 0.55.0, pydantic 2.14.4 |
| Actix Web | `FromRow` needed the sqlx `macros` feature. Release build took 2 m 46 s on this machine, while oha was building in parallel. Versions: actix-web 4.20.0, sqlx 0.8.6, Rust 1.97.0 |
| Gin | Needed extra module mappings before it compiled (see below). Versions: Gin 1.10.1, pgx 5.7.5, Go 1.24.7. The latest Gin needs Go 1.25, so 1.10.1 was pinned |

## Gin build and module sources

Gin was built from the official module sources, with one change to how they were fetched.

- The default Go module proxy (`proxy.golang.org`) and `golang.org` were blocked in the test environment. The proxy refused requests for these hosts, and later refused them entirely.
- Modules were fetched directly from GitHub with `GOPROXY=direct`.
- Some modules are hosted under vanity paths that the test environment could not reach. These were mapped to their GitHub repositories with `go mod replace`:

| Module path | Replaced with |
| --- | --- |
| `golang.org/x/arch` | `github.com/golang/arch` v0.8.0 |
| `golang.org/x/sys` | `github.com/golang/sys` v0.20.0 |
| `golang.org/x/crypto` | `github.com/golang/crypto` v0.37.0 |
| `golang.org/x/text` | `github.com/golang/text` v0.24.0 |
| `golang.org/x/net` | `github.com/golang/net` v0.25.0 |
| `golang.org/x/sync` | `github.com/golang/sync` v0.13.0 |
| `google.golang.org/protobuf` | `github.com/protocolbuffers/protobuf-go` v1.34.1 |
| `gopkg.in/yaml.v3` | `github.com/go-yaml/yaml` v3.0.1+incompatible |
| `gopkg.in/check.v1` | `github.com/go-check/check` (commit 20d25e280405) |
| `nullprogram.com/x/optparse` | `github.com/skeeto/optparse-go` v1.0.0 |
| `rsc.io/pdf` | `github.com/rsc/pdf` v0.1.1 |

The GitHub copies are the sources published by the same projects. Checksums were not checked against `sum.golang.org` (`GOSUMDB=off`), so the module hashes are not independently verified. Gin and pgx themselves are the pinned versions, Gin v1.10.1 and pgx v5.7.5.

The Gin source is `main.go`, with the same two routes, in the test environment. It is not committed.

## Conclusion

The team chose Go with Gin ([ADR 0005](../../../decisions/0005-gin-http-framework.md)). This benchmark covers the three reasons the team gives:

| Reason | Evidence | Status |
| --- | --- | --- |
| Best performance | Gin had the highest request rate in this run, 23 265 req/s | Measured, one route |
| Easier to develop than Rust | Team judgment, see the study page. The PoC line count does not show it (Gin 79 lines, Actix Web 62) | Judgment, not measured |
| Goroutines run several workflows at once | Each request runs in its own goroutine. Concurrent workflows were not tested, since the benchmark uses one route and one client group | Design reason, not measured |

The benchmark supports the choice of Go on performance. It does not show the other two reasons. The Options table in the study page still lists Rust as highest for performance. This run measured Gin above Actix Web, so the team needs to update that cell.

## Limits

- Ease-of-writing and documentation ratings are judgments, not measurements.
- The load tool and the servers share 2 vCPUs. Use the numbers to compare the options, not as absolute speeds. Go runs one process using both cores, and Actix Web uses two workers. Both compete with oha for the same cores.
- Each server uses its framework's default worker setup. Nothing was tuned.
- FastAPI and Gin run without a request log, to match Actix Web's default of no request log.
- Gin's modules came from GitHub mirrors with checksums not verified (see above).
- Run-to-run variation on this machine is about 3 to 6 %, based on the two sessions. Differences smaller than that are not meaningful.
- Malformed request bodies get different error codes: FastAPI returns 422, Actix Web returns 400, and Gin returns 400. This was not benchmarked.
- One endpoint, one row, one machine, one day.

## Code

The PoC code is not committed to the repository, as the PoC rules require. It is kept outside the repository in the test environment.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-30 | Results for FastAPI and Actix Web, then Gin with all three options run again, then judgments and reasons for choosing Go. | Liam |
| 2026-12-01 | Moved from `docs/benchmark/back-end.md`. To be redone. | Jean-Marc |
