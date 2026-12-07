# ADR 0015: A REST API described with OpenAPI

- **Status:** proposed, to be reviewed by the team
- **Date:** 2026-12-05

## Context

Both clients call the server through one HTTP API ([B1](../requirements/constraints.md#b1)). Two styles were considered for it: REST, with one URL per resource, and GraphQL, with one endpoint that answers queries written by the client.

Several requirements and decisions already depend on an OpenAPI description:

- the server serves an OpenAPI description and a browsable interface ([B2](../requirements/constraints.md#b2)), and tests fail when the code disagrees with it ([B3](../requirements/constraints.md#b3));
- the OpenAPI description is the contract between client and server developers ([G4](../requirements/constraints.md#g4));
- both clients are generated from it ([ADR 0012](0012-generated-api-clients.md)).

Some traffic is plain HTTP whatever the style: service webhooks ([ADR 0004](0004-webhooks-for-event-detection.md)), the Google and OAuth callbacks, the health check, and run progress over Server-Sent Events ([ADR 0009](0009-run-progress-events.md)).

## Decision

- The server exposes a REST API: one URL per resource, the HTTP methods for the operations, and the HTTP status codes for the outcome.
- The API is described with OpenAPI. The description is the contract, and the clients are generated from it ([ADR 0012](0012-generated-api-clients.md)).
- Lists return a summary of each item. The full item comes from its own URL.

## Alternatives considered

- **GraphQL.** Its strength is letting each client fetch related data in the shape it needs, in one request. AREA's data is small and each screen uses one or two resources, so this gains little. It would add a second contract beside the OpenAPI description that [B2](../requirements/constraints.md#b2) requires, a second toolchain for the generated clients, access rules per field, limits on query cost, and the N+1 query problem. Rejected.
- **gRPC.** Built for calls between services. Browsers cannot call it without a proxy, and it is not described with OpenAPI. Rejected.

## Consequences

- One description covers the whole API, and the webhooks, callbacks and event streams fit in it as ordinary routes.
- HTTP caching and the standard tools (browsers, `curl`, proxies) work without extra setup.
- A screen that needs data from several resources makes several requests. The API can add a dedicated route when this becomes a problem.
