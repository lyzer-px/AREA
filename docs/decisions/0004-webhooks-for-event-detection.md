# ADR 0004: Webhooks for event detection

- **Status:** accepted
- **Date:** 2026-11-29

## Context

Hooks must detect Actions without any client open. Some services push events to AREA. Spotify does not.

## Decision

- Use webhooks wherever the service offers them.
- GitHub: webhooks.
- Gmail: Google Pub/Sub watch, renewed every 7 days, with the `historyId` as cursor.
- Google Calendar: push channel, with the `syncToken` as cursor.
- Spotify: polling, because it offers no webhooks.

## Alternatives considered

- Polling for every service. Not chosen: each check costs a call to the provider, and a new event waits for the next check. A webhook delivers it when it happens.

## Consequences

- Google watches expire and must be renewed by a scheduled job.
- Events can arrive more than once, so `processed_events` stores each one per workflow.
- Polling Spotify costs one API call per check.
- The time block is a periodic trigger, separate from webhooks.
