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

Not done yet. The planned proof of concept builds the same route in Gin and in FastAPI, then:

1. Measures requests per second for that route under the same load, which covers performance.
2. Records the time and line count to write it, which covers ease of writing.
3. Notes the documentation found for each step, which covers documentation.

Results are added to the table above.

## Open points

- Measured results for the proof of concept.
- Team experience with each option.
