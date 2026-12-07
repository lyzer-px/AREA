# ADR 0004: Webhooks for event detection

- **Status:** accepted. The polling interval is set per trigger since [ADR 0017](0017-polling-triggers-with-poll-times.md).
- **Date:** 2026-11-29

## Context

Hooks must detect Actions without any client open. Some services push events to AREA. Spotify does not.

## Decision

- Use webhooks wherever the service offers them.
- GitHub: webhooks.
- Gmail: Google Pub/Sub watch, renewed every 7 days, with the `historyId` as cursor.
- Google Calendar: push channel, with the `syncToken` as cursor.
- Spotify: polling every 60 seconds, because it offers no webhooks.

## Alternatives considered

- Polling for every service. Not chosen: each check costs a call to the provider, and a new event waits for the next check. A webhook delivers it when it happens.

## Consequences

- Google watches expire. A daily check renews each watch that expires within two days, and the expiry is stored in `service_subscriptions`.
- Webhooks arrive at `POST /hooks/{service}`. The route is public, so it checks each provider's signature before any other work.
- Events can arrive more than once, so `processed_events` stores each one per workflow.
- Polling Spotify costs one API call per check.
- The time block is a periodic trigger, separate from webhooks.
