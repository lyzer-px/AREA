# ADR 0003: One JSON document per workflow

- **Status:** accepted
- **Date:** TBD

## Context

A workflow is a trigger, a chain of reaction nodes, and at most one condition with two branches. The server checks its structure when it is saved, and the engine reads it at runtime.

## Decision

Each workflow is stored as one JSON document in the `workflows` table.

## Alternatives considered

- One table row per node and link. The reason for not choosing it is still to record.

## Consequences

- The engine loads a whole workflow in one query.
- Validation runs on the whole document when it is saved.
- Changing one node rewrites the whole document.
- A version field in the JSON would let the format change later (proposed).
