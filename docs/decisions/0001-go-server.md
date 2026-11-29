# ADR 0001: Go for the server

- **Status:** accepted
- **Date:** TBD

## Context

The server runs the HTTP API, the workflow engine, the hooks, and the service adapters. At the kick-off, the team listed Python, Rust, and Go as server candidates.

## Decision

The server is written in Go.

## Alternatives considered

- Python
- Rust

The comparison criteria and the final reasons belong in the back-end technology selection document. That document is not written yet.

## Consequences

- The back-end selection document must record why Go was chosen over Python and Rust.
- The server is built and packaged by Docker Compose.
