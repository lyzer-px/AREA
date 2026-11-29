# ADR 0004: Webhooks for event detection

- **Status:** accepted
- **Date:** TBD

## Context

Hooks must detect Actions without any client open. Some services push events to AREA. Spotify does not.

## Decision

- Use webhooks wherever the service offers them.
- GitHub: webhooks.
- Gmail: Google Pub/Sub watch, renewed every 7 days, with the `historyId` as cursor (proposed).
- Google Calendar: push channel, with the `syncToken` as cursor (proposed).
- Spotify: polling, because it offers no webhooks.

## Alternatives considered

- Polling for every service. The reason for not choosing it is still to record.

## Consequences

- Google watches expire and must be renewed by a scheduled job.
- Events can arrive more than once, so `processed_events` stores each one per workflow.
- Polling Spotify costs one API call per check.
- The time block is a periodic trigger, separate from webhooks.
