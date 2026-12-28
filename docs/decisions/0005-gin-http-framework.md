# ADR 0005: Gin for the HTTP API

- **Status:** accepted. The hand-written OpenAPI description is superseded by [ADR 0019](0019-openapi-generated-with-huma.md), proposed.
- **Date:** 2026-11-29

## Context

The server exposes the HTTP API that both clients call. It also serves the OpenAPI description, the service discovery endpoint, and the health endpoint. The API needs routing and middleware, for example for authentication.

## Decision

The HTTP API is built with the Gin web framework for Go.

## Alternatives considered

- FastAPI (Python)
- Actix Web (Rust)

The comparison criteria and the reasons are in the [back-end technology selection](../selection/studies/back-end/README.md).

## Consequences

- Only the HTTP API layer imports Gin. The domain, the engine, the hooks, and the service adapters do not depend on it.
- Authentication runs as Gin middleware.
- Gin does not generate the OpenAPI description. It is written by hand in `server/internal/api/openapi.yaml`, and embedded in the binary with `go:embed`. The server serves it at `GET /openapi.yaml`.
- A unit test in the `api` package lists the routes that Gin registers, and fails when a route is missing from the description or the description lists a route Gin does not serve. **Decided.**
