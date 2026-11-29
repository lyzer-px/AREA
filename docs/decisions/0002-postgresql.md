# ADR 0002: PostgreSQL for persistence

- **Status:** accepted
- **Date:** TBD

## Context

The server stores users, linked identities, passkeys, service subscriptions with their delegated credentials, workflows, and processed events. Workflows are stored as JSON documents (see [ADR 0003](0003-one-json-document-per-workflow.md)).

## Decision

The database is PostgreSQL.

## Alternatives considered

Not recorded yet. The persistence technology selection document must list the options compared and the criteria used, including security.

## Consequences

- The schema is versioned as SQL files in `server/migrations/`.
- JSON columns hold workflow documents, so queries on workflow content stay simple.
- The persistence selection document must record the alternatives.
