# ADR 0001: Go for the server

- **Status:** accepted
- **Date:** 2026-11-29

## Context

The server runs the HTTP API, the workflow engine, the hooks, and the service adapters. At the kick-off, the team listed Python, Rust, and Go as server candidates.

## Decision

The server is written in Go.

## Alternatives considered

- Python
- Rust

The comparison criteria and the reasons are in the [back-end technology selection](../selection/studies/back-end/README.md).

## Consequences

- The back-end selection document must record why Go was chosen over Python and Rust.
- The server is built and packaged by Docker Compose.
