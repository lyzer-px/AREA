# UC-X1. Detect an Action

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Group** | [System](README.md#system) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Clock, External service |
| Clients | Server |
| Goal | Notice the events that should start enabled workflows, with no client open. |
| Preconditions | At least one enabled workflow has this trigger. |
| Trigger | A webhook or push arrives, a polling trigger is due, or a time block is due. |
| Postconditions | Each event starts each workflow at most once, even after a restart. |
| Traces to | [B7](../../requirements/constraints.md#b7), [B8](../../requirements/constraints.md#b8), [D3](../../requirements/constraints.md#d3), [SV3](../../requirements/constraints.md#sv3) |

## Inputs

Webhook, the request received from the service (GitHub):

```json
{
  "headers": {
    "X-GitHub-Delivery": "72d3162e-cc78",
    "X-Hub-Signature-256": "sha256=5d7c..."
  },
  "body": {
    "action": "opened",
    "issue": {
      "number": 12,
      "title": "Login fails"
    }
  }
}
```

Polling trigger that is due, with its poll times and its stored position (Spotify):

```json
{
  "workflow_id": "wf_9",
  "service": "spotify",
  "action": "track_added_to_playlist",
  "poll": {
    "mode": "every",
    "value": 5,
    "unit": "minutes"
  },
  "cursor": "added_at:2026-12-07T08:55:00Z"
}
```

Time block that is due:

```json
{
  "workflow_id": "wf_11",
  "due_at": "2026-12-07T07:00:00Z"
}
```

## Outputs

```json
{
  "events": [
    {
      "id": "72d3162e-cc78",
      "new": true
    }
  ],
  "runs_started": [
    {
      "workflow_id": "wf_7",
      "event_id": "72d3162e-cc78",
      "run_id": "run_302"
    }
  ]
}
```

For a polling trigger, the new position and the next check are stored too:

```json
{
  "cursor": "added_at:2026-12-07T09:02:00Z",
  "next_check_at": "2026-12-07T09:05:00Z"
}
```

## Main flow

1. A webhook or a push arrives at `POST /hooks/{service}` ([ADR 0004](../../decisions/0004-webhooks-for-event-detection.md)).
2. The server checks that it really comes from the service (its signature), before any other work.
3. It identifies the event, for example by GitHub's delivery id.
4. It skips the events already seen for each workflow ([B8](../../requirements/constraints.md#b8)).
5. For each new event and each enabled workflow with this trigger, it starts a run ([UC-X2](uc-x2-run-workflow.md)) with the event's data.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 1a | A polling trigger is due, according to its [poll times](#poll-times) | The server asks the service for what changed since the trigger's stored position, then continues at step 3. It stores the new position and the next check. |
| 1b | A time block is due | The run starts with the time as its data, and the next due time is stored. |
| 1c | The service cannot be reached | For polling, the position is not moved, and the next check happens as planned. |
| 1d | Access was revoked | See [UC-X4](uc-x4-mark-revoked.md). |
| 2a | The signature is wrong | The request is refused, and nothing else is done. |

## How each service is watched

| Service | Detection | Why |
|---|---|---|
| GitHub | Webhook | GitHub calls AREA when the event happens |
| Gmail | Push (Google Pub/Sub, watch renewed every 7 days) | As in [ADR 0004](../../decisions/0004-webhooks-for-event-detection.md) |
| Google Calendar | Push channel | As in [ADR 0004](../../decisions/0004-webhooks-for-event-detection.md) |
| Spotify | Polling trigger | Spotify has no webhooks |
| Time block | Clock | No service involved |

The catalogue says how each Action is detected (`detection` in [UC-S1](uc-s1-browse-catalogue.md)), so the builder knows when to show the poll times.

## Poll times

Polling triggers have a **poll times** setting, as in n8n ([ADR 0017](../../decisions/0017-polling-triggers-with-poll-times.md)). The user sets it on the trigger node ([UC-W1](uc-w1-create-workflow.md#node-settings)).

| Mode | Example | Setting |
|---|---|---|
| Every X minutes or hours | Every 5 minutes | `{"mode": "every", "value": 5, "unit": "minutes"}` |
| Every day at a time | Every day at 08:00 | `{"mode": "daily", "at": "08:00", "time_zone": "Europe/Paris"}` |
| Every week on a day, at a time | Every Monday at 08:00 | `{"mode": "weekly", "day": "monday", "at": "08:00", "time_zone": "Europe/Paris"}` |

- Default: every minute.
- Minimum: every minute. Each check costs one call to the service.
- Events are only noticed at the next check. With "every day at 08:00", a track added at 09:00 starts its run the next morning.
- Each workflow keeps its own position, so two workflows on the same playlist with different poll times do not affect each other.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | Validated. Webhooks and push are the main flow; polling triggers have a poll times setting, as in n8n (ADR 0017). Open question closed. | Jean-Marc |
