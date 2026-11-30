# Back-end technology selection

The server language and HTTP framework are decided: Go with Gin ([ADR 0001](../decisions/0001-go-server.md), [ADR 0005](../decisions/0005-gin-http-framework.md)). This page compares the options against the team's criteria.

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

Measured on 2026-11-30, with the same route, load tool and settings for each option. Method, commands and sources: [benchmark](../benchmark/back-end.md).

| Measure | Gin | FastAPI | Actix Web |
| --- | --- | --- | --- |
| Requests per second, `GET /rows/{id}` (median of 3) | 23 265 | 2 651 | 14 226 |
| Lines of code, server file (non-blank) | 79 | 36 | 62 |
| Minutes to write | Not measured | Not measured | Not measured |
| Documentation | Used, not rated | Used, not rated | Used, not rated |

Gin had the highest requests per second in this run, followed by Actix Web and FastAPI. The results come from a 2 vCPU machine with the load tool on the same host, so compare the options with each other, not with production. Gin's modules came from GitHub mirrors with checksums not verified. See the benchmark page for details.

## Open points

- Team experience with each option.
