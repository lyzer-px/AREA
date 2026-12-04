# ADR 0012: Generated API clients

- **Status:** accepted
- **Date:** 2026-11-30

## Context

Layer 7, the API client, calls the server API from both clients. The server API is described in `server/internal/api/openapi.yaml` ([ADR 0005](0005-gin-http-framework.md)). A hand-written client can drift from that description without any test noticing.

## Decision

- Layer 7 code is generated from `server/internal/api/openapi.yaml`. Nobody edits it by hand.
- The web client generates its types with `openapi-typescript`, and calls the API with `openapi-fetch` from TanStack Query. The generated code lives in `web/src/api/`. The Next.js server uses the same client for server-rendered pages ([ADR 0013](0013-nextjs-web-client.md)).
- The Flutter client generates its client with OpenAPI Generator, using the `dart-dio` generator. The generated code lives in `mobile/lib/api/`.
- The generated code is committed. CI regenerates it and fails when the result differs from the committed code.

## Alternatives considered

- **Hand-written clients.** Rejected: nothing would catch a route that changed on the server.
- **One generator for both clients.** Not chosen: the generators are written for different languages, so each client uses the generator for its own language.

## Consequences

- A change to the API starts in `openapi.yaml`. The clients regenerate from it.
- The service discovery check ([B12](../planning/roadmap.md#task-b12) in the [roadmap](../planning/roadmap.md)) and the route check in [ADR 0005](0005-gin-http-framework.md) run on the same file.
