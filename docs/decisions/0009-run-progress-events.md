# ADR 0009: Run progress: asynchronous start and Server-Sent Events

- **Status:** accepted
- **Date:** 2026-11-30

## Context

A run calls services one node at a time, and each call can take up to 30 seconds. The app shows the running step, and any failure, while it is open. When the app is closed, it shows the failure at the next login.

## Decision

- `POST /workflows/{id}/run` starts the run and returns `202 Accepted` with the run ID. It does not wait for the run to finish.
- `GET /runs/{id}/events` streams the step events of one run as Server-Sent Events. A new subscriber first receives the events already buffered for that run, then the live ones. The stream ends after the final event.
- The final event has an empty node ID and carries the outcome of the run.
- `GET /runs?unseen=true` lists the user's failed and stopped runs that were not yet seen. `POST /runs/{id}/seen` marks a run as seen. The app calls them at login.

## Alternatives considered

- **Synchronous start.** The request would stay open for the length of the run. A run of four reactions can take over two minutes, which clients and proxies often cut off.
- **WebSocket.** Two-way, and the feature needs only one way. It also needs a second protocol in each client.
- **Polling `GET /runs/{id}`.** Each check is a request, and a change shows late.

## Consequences

- The application layer keeps a hub. The hub buffers each run's events for five minutes after the run ends, then drops them. The execution record keeps the outcome.
- A client that reconnects with the run ID receives the buffered events again.
- The `executions` table has a `seen_at` column.
- A queued run sends no events until it starts. Its status is `Queued` until then.
- The engine (layer 4) defines `StepObserver`, and the application layer (layer 5) implements it.
