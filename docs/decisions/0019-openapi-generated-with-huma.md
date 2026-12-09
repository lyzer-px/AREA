# ADR 0019: The OpenAPI description is generated with Huma

- **Status:** proposed, to be reviewed by the team. Supersedes the hand-written description in [ADR 0005](0005-gin-http-framework.md); the rest of ADR 0005 stands. Changes the source file of [ADR 0012](0012-generated-api-clients.md).
- **Date:** 2026-12-07

## Context

[ADR 0005](0005-gin-http-framework.md) kept Gin, which does not produce an OpenAPI description. It chose to write the description by hand in `server/internal/api/openapi.yaml`, with a test that fails when the routes and the file disagree. Every route is then written twice, once in Go and once in YAML, and the test only checks that the paths match, not the bodies.

The [Go back-end spike](../selection/studies/back-end/go/README.md) tried Huma v2 with its Gin adapter, `humagin`. Huma registers each route with a typed input and output, and builds the description from those types.

## Decision

- Routes are registered through Huma, on top of Gin, with `humagin`. Gin still does the routing and runs the middleware.
- The OpenAPI description is generated from the code. The server serves it at `/openapi.json` and `/openapi.yaml`, and the browsable docs at `/docs` ([B2](../requirements/constraints.md#b2)).
- The `openapi` command of the server binary prints the description without a database. Its output is committed as `server/openapi.yaml`, and the clients are generated from that file ([ADR 0012](0012-generated-api-clients.md)).
- CI runs the command and fails when the result differs from the committed file.
- Huma's default `$schema` field in responses is turned off.

## Alternatives considered

- **A hand-written description, as in ADR 0005.** Each route is written twice, and the bodies can drift without any test noticing. Replaced.
- **Comments read by a generator, such as `swag`.** The description comes from comments, which the compiler does not check. Rejected.

## Consequences

- The route test of ADR 0005 is no longer needed: the description cannot disagree with the routes, because it is made from them ([B3](../requirements/constraints.md#b3)).
- Handlers take and return Huma's typed structs. Their `doc` and `example` tags end up in the description.
- Errors use Huma's problem-details format (RFC 9457).
- ADR 0012's source file moves from `server/internal/api/openapi.yaml` to `server/openapi.yaml`.
