# UC-X1. Detect an Action

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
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
| Trigger | A polling interval elapses, a webhook arrives, or a time block is due. |
| Postconditions | Each event starts each workflow at most once, even after a restart. |
| Traces to | [B7](../../requirements/constraints.md#b7), [B8](../../requirements/constraints.md#b8), [D3](../../requirements/constraints.md#d3), [SV3](../../requirements/constraints.md#sv3) |

## Inputs

Polling, the stored position sent to the service:

```json
{
  "service": "gmail",
  "subscription_id": "sub_3",
  "cursor": "historyId:91234"
}
```

Webhook, the request received from the service:

```json
{
  "headers": {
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

Time block, the workflow that is due:

```json
{
  "workflow_id": "wf_9",
  "due_at": "2026-12-04T07:00:00Z"
}
```

## Outputs

```json
{
  "cursor": "historyId:91240",
  "events": [
    {
      "id": "18c2f0a9b",
      "new": true
    },
    {
      "id": "18c2f09e1",
      "new": false
    }
  ],
  "runs_started": [
    {
      "workflow_id": "wf_4",
      "event_id": "18c2f0a9b",
      "run_id": "run_302"
    }
  ]
}
```

## Data changes

Polling or webhook:

```json
{
  "updated": {
    "hook_state": {
      "workflow_id": "wf_4",
      "cursor": "historyId:91240",
      "last_checked_at": "2026-12-04T10:15:00Z"
    }
  },
  "created": {
    "processed_event": {
      "workflow_id": "wf_4",
      "event_id": "18c2f0a9b",
      "received_at": "2026-12-04T10:15:00Z"
    }
  }
}
```

Time block (alternative 1b):

```json
{
  "updated": {
    "hook_state": {
      "workflow_id": "wf_9",
      "next_due_at": "2026-12-05T07:00:00Z"
    }
  }
}
```

Already seen, or service unreachable (step 3, alternative 1c):

NA

## Main flow

1. At its interval, the hook asks the service for the events since its stored position.
2. It identifies each event.
3. It skips the events it has already seen.
4. It stores the new position, or the identifiers of the new events.
5. For each new event and each enabled workflow with this trigger, it starts a run ([UC-X2](uc-x2-run-workflow.md)) with the event's data.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 1a | A webhook arrives | The server checks that it really comes from the service, then continues at step 2. |
| 1b | A time block is due | The run starts with the time as its data, and the next due time is stored. |
| 1c | The service cannot be reached | The position is not moved. The hook tries again at the next interval. |
| 1d | Access was revoked | See [UC-X4](uc-x4-mark-revoked.md). |

## Open questions

- The polling interval of each service.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
