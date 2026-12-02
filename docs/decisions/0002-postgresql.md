# ADR 0002: PostgreSQL for persistence

- **Status:** accepted
- **Date:** 2026-11-29

## Context

The server stores users, linked identities, passkeys, service subscriptions with their delegated credentials, workflows, and processed events. Workflows are stored as JSON documents (see [ADR 0003](0003-one-json-document-per-workflow.md)).

## Decision

The database is PostgreSQL.

## Alternatives considered

MySQL or MariaDB, SQLite, MongoDB, and Supabase, which is hosted PostgreSQL with its own platform. The comparison, and the SQL versus NoSQL analysis, is in the [persistence technology selection](../selection/studies/persistence/README.md).

## Consequences

- The schema is versioned as SQL files in `server/migrations/`.
- JSON columns hold workflow documents, so queries on workflow content stay simple.
- The persistence selection document must record the alternatives.
- Docker Compose runs PostgreSQL 19, the latest major version.
