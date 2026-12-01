# Back-end technology selection

| | |
|---|---|
| **Status** | Decided - scoring not done |
| **Last updated** | 2026-12-01 |
| **Owner** | Jean-Marc |
| **Constraints** | [constraints](../../requirements/constraints.md) |
| **Criteria** | [backend](../criteria/backend.md) |
| **Decision** | [ADR 0001](../../decisions/0001-go-server.md), [ADR 0005](../../decisions/0005-gin-http-framework.md) |

The server language and HTTP framework are decided: Go with Gin ([ADR 0001](../../decisions/0001-go-server.md), [ADR 0005](../../decisions/0005-gin-http-framework.md)). This page compares the options against the team's criteria.

## Criteria

| Criterion | What we check |
| --- | --- |
| Performance | Speed and resource use of the server: hooks, polling, the workflow engine, and many concurrent clients. |
| Easy to write | How quickly the team writes correct code, and how much code a feature takes. |
| Well documented | Quality of the official docs, the framework docs, and the examples. |
| Security | Required by the subject. Memory safety, standard libraries, and the dependency ecosystem. |

## Options

| Criterion | Go with Gin | Python with FastAPI | Rust with Actix Web |
| --- | --- | --- | --- |
| Performance | Good. Compiled, with lightweight goroutines for concurrent work. | Lowest of the three for CPU-bound work. Async I/O handles many connections. | Highest of the three. Compiled, with no garbage collector. |
| Easy to write | Simple language and a small feature set. Error handling is verbose. | Easiest of the three. Less code per feature. Typed models generate the OpenAPI spec. | Hardest of the three. The borrow checker takes time to learn. |
| Well documented | Strong official Go docs. Gin has a guide and examples. | Detailed docs with tutorials. | Docs and examples exist. Learning material is thinner than for Go and Python (to verify). |
| Security | Memory-safe. The standard library covers TLS and crypto. Dependencies must be scanned. | Memory-safe. Large dependency tree to scan. | Memory-safe by default. Every `unsafe` block needs review. |

## Decision

Go with Gin.

- **Performance:** good enough for concurrent hooks and the engine, without the cost of Rust.
- **Easy to write:** simpler than Rust. Python is easier, which is the main trade-off.
- **Well documented:** the Go docs are strong, and Gin is stable.
- **Security:** memory-safe, with standard-library crypto.

Trade-offs:

- Python would be easier to write, but slower.
- Rust would be faster, but the hardest to write.
- Gin does not generate the OpenAPI spec. The spec is written by hand or with a generator, and tested against the code.

## Evidence

Measured on 2026-11-30, with the same route, load tool and settings for each option. Method, commands and sources: [benchmark](../benchmarks/back-end.md).

| Measure | Gin | FastAPI | Actix Web |
| --- | --- | --- | --- |
| Requests per second, `GET /rows/{id}` (median of 3) | 23 265 | 2 651 | 14 226 |
| Lines of code, server file (non-blank) | 79 | 36 | 62 |
| Minutes to write | Not measured | Not measured | Not measured |
| Documentation | Used, not rated | Used, not rated | Used, not rated |

Gin had the highest requests per second in this run, followed by Actix Web and FastAPI. The results come from a 2 vCPU machine with the load tool on the same host, so compare the options with each other, not with production. Gin's modules came from GitHub mirrors with checksums not verified. See the benchmark page for details.

## Ways to organize a web API

The language and framework are decided. This section compares how each stack organizes a web API. The stacks differ in what they impose on the code and what they leave to the team. Laravel is the framework a PHP team would choose, so it is compared with the three stacks above.

| Question | Laravel (PHP) | Go with Gin | Rust with Actix Web | Python with FastAPI |
| --- | --- | --- | --- | --- |
| Structure | Imposed: routes, controllers, models, and a service container. | Chosen by the team. Gin routes and binds requests. | Chosen by the team, with modules and crates. | Chosen by the team, with routers and dependency functions. |
| Layer rules | By convention. Nothing stops a controller from querying the database (to verify with a linter). | By packages, and by `depguard` in CI for the [layer rules](../../architecture/overview.md#dependency-rules). | By crates and module visibility, which the compiler enforces. | By convention. Import linters exist (to verify). |
| Data access | Eloquent, an active record ORM: models save themselves. | Explicit, with a driver such as pgx, as in the proof of concept. | Explicit SQL with sqlx, as in the proof of concept. | Explicit SQL with asyncpg, as in the proof of concept. An ORM is also possible. |
| Input checks | Validation rules in requests and models. | In the handler or the domain. Our `Validate` sits in layer 1. | Typed extractors refuse invalid input before the handler runs. | Pydantic models refuse invalid input before the handler runs. |
| OpenAPI | Added by packages (to verify). | Written by hand or generated. Our contract is `openapi.yaml` ([ADR 0012](../../decisions/0012-generated-api-clients.md)). | Added by packages (to verify). | Generated from the models. |
| Fit with the 8 layers | Weak by default: logic tends to sit in models and controllers. Holds with discipline. | Strong: explicit imports, and the framework only in layer 6 ([ADR 0005](../../decisions/0005-gin-http-framework.md)). | Strong: visibility rules. | Medium: flexible, so the rules depend on the team. |
| Learning curve | Low for PHP developers. | Low to medium. | High. | Low. |
| Measured in the proof of concept | Not measured. | See the Evidence table above. | See the Evidence table above. | See the Evidence table above. |

Laravel 13 is the current major version. It was released on March 17, 2026, and requires PHP 8.3 at least. Its bug fixes run until Q3 2027, and its security fixes until Q1 2028.

What it means for AREA:

- The layer rules are easiest to keep in Go, where the compiler and `depguard` check the imports, as [ADR 0007](../../decisions/0007-github-actions-ci.md) requires.
- A Laravel back end follows the framework's conventions. The eight layers would need a linter and a review rule to hold.
- The measured numbers compare frameworks on one route. They say nothing about how the code is organized.
- The decision does not change: Go with Gin.

Sources:

- Laravel 13 release, PHP 8.3 minimum: <https://laravel-news.com/index.php/laravel-13-released>
- Laravel 13.0.0 publication date: <https://benjamincrozat.com/laravel-versions>

## Open points

- Team experience with each option.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First version, then evaluated against performance, ease of writing and documentation. | Liam |
| 2026-11-30 | Benchmark results for FastAPI, Actix Web and Gin added. | Liam |
| 2026-11-30 | Comparison of the ways to organize a web API added. | Liam |
| 2026-12-01 | Moved from `docs/study/` to `docs/selection/studies/`. | Jean-Marc |
