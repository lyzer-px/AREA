# Back-end technology selection

The server language and HTTP framework are decided: Go with Gin ([ADR 0001](../decisions/0001-go-server.md), [ADR 0005](../decisions/0005-gin-http-framework.md)). This page records the options compared, the criteria, and the evidence still missing.

## Criteria

| Criterion | Why it matters for AREA |
| --- | --- |
| Security | The server stores delegated OAuth 2.0 tokens and receives webhooks from the internet. |
| Concurrency | Hooks, polling, the time block, and the workflow engine run at the same time. |
| Service SDKs | Gmail, Google Calendar, GitHub, Discord, and Spotify each need a client library. |
| OpenAPI | The API must be described by an OpenAPI document that tests check against the code. |
| Build and deployment | The stack runs with Docker Compose and must build reproducibly. |
| Team experience | Time to a working MVP depends on what the team already knows. |

## Options

| Criterion | Go with Gin | Python with FastAPI | Rust with Actix Web |
| --- | --- | --- | --- |
| Security | Memory-safe. The standard library covers TLS and crypto. Dependencies must be scanned. | Memory-safe. Large dependency tree to scan. | Memory-safe by default. Every `unsafe` block needs review. |
| Concurrency | Goroutines are lightweight and simple to use. | `async` I/O. The GIL limits CPU-bound work in one process. | Async runtime. Strong guarantees, harder to write. |
| Service SDKs | Official Google API client. Maintained libraries for GitHub and Discord (to verify). | Mature clients for each planned service (to verify). | Fewer mature clients. More custom code (to verify). |
| OpenAPI | Gin does not generate the spec. Use a generator such as swag, or write it by hand, then test it against the code. | Generated from the code. | Needs a macro or a separate spec. |
| Build and deployment | One static binary. Small images. | Interpreter and dependencies in the image. | One binary. Long compile times. |
| Team experience | To fill in | To fill in | To fill in |

## Decision

Go with Gin. The reasons, as recorded in the ADRs:

- Goroutines fit the concurrency needs of hooks and the engine.
- Official and maintained client libraries exist for the planned services.
- The server ships as one small binary.

The trade-off is the OpenAPI spec, which Gin does not generate. The team must choose a generator or write it by hand, and test it.

Points against the alternatives, to confirm with the team:

- Python: slower CPU-bound work, and weaker typing discipline across a large codebase.
- Rust: fewer mature service SDKs, and a slower path to a working MVP.

## Evidence

Not done yet. The planned proof of concept is a minimal Gin server that:

1. Serves one route and its OpenAPI description.
2. Calls one service SDK.
3. Runs a test that fails when the route and the description disagree.

## Open points

- Team experience for each option.
- Choice of OpenAPI generator, or a hand-written spec.
