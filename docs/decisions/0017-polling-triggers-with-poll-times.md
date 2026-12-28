# ADR 0017: Polling triggers with a poll times setting

- **Status:** proposed, to be reviewed by the team. Amends [ADR 0004](0004-webhooks-for-event-detection.md).
- **Date:** 2026-12-07

## Context

[ADR 0004](0004-webhooks-for-event-detection.md) detects events with webhooks and push wherever the service offers them, and polls Spotify every 60 seconds, because Spotify has no webhooks. Other services that may come later, such as weather or RSS, offer polling only.

A fixed interval suits nobody completely. Some workflows need to react within a minute; others only need a daily check, and checking every minute wastes calls to the service and its rate limits. n8n solves this with polling triggers that have a "Poll Times" setting.

The use case is [UC-X1](../architecture/use-cases/uc-x1-detect-action.md).

## Decision

- Webhooks and push stay the first choice, as in [ADR 0004](0004-webhooks-for-event-detection.md).
- An Action that cannot be pushed is a **polling trigger**. The catalogue marks how each Action is detected: `webhook` or `polling`.
- A polling trigger has a `poll` setting on its node: every X minutes or hours, every day at a time, or every week on a day at a time, with a time zone for the last two.
- The default is every minute, which is the 60 seconds of [ADR 0004](0004-webhooks-for-event-detection.md). The minimum is every minute.
- Each trigger keeps its own position at the service, and the time of its next check.

## Alternatives considered

- **A fixed interval per service.** Simple, but too often for slow workflows and never fast enough to change. Rejected.
- **Several poll times per trigger**, as n8n allows. Not needed for now: one setting covers the cases we know.

## Consequences

- The scheduler that runs time blocks also runs the checks: both are "something is due at this time".
- The cost of polling depends on the users' settings. The minimum of one minute bounds it.
- An event is only noticed at the next check. The builder says so next to the setting.
