# ADR 0005: Gin for the HTTP API

- **Status:** accepted
- **Date:** 2026-11-29

## Context

The server exposes the HTTP API that both clients call. It also serves the OpenAPI description, the service discovery endpoint, and the health endpoint. The API needs routing and middleware, for example for authentication.

## Decision

The HTTP API is built with the Gin web framework for Go.

## Alternatives considered

- FastAPI (Python)
- Actix Web (Rust)

The comparison criteria and the reasons are in the [back-end technology selection](../study/back-end.md).

## Consequences

- Only the HTTP API layer imports Gin. The domain, the engine, the hooks, and the service adapters do not depend on it.
- Authentication runs as Gin middleware.
- The OpenAPI description must match the routes that Gin registers. A test checks this.
