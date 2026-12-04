# UC-X4. Mark access as revoked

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
| Actor | Clock |
| Other actors | External service |
| Clients | Server |
| Goal | React cleanly when AREA has lost access to a service. |
| Preconditions | An active subscription. |
| Trigger | A token refresh is answered with `invalid_grant` ([UC-X3](uc-x3-refresh-token.md)). |
| Postconditions | The subscription is revoked, and nothing runs with it until the user reconnects. |
| Traces to | [B6](../../requirements/constraints.md#b6) |

## Inputs

The service's answer to the refresh:

```json
{
  "error": "invalid_grant",
  "subscription_id": "sub_5"
}
```

## Outputs

```json
{
  "subscription": {
    "id": "sub_5",
    "service": "spotify",
    "status": "revoked"
  },
  "run": {
    "id": "run_288",
    "outcome": "stopped",
    "reason": "access_revoked"
  },
  "affected_workflows": [
    "wf_9"
  ],
  "notice": {
    "kind": "reconnect",
    "service": "spotify"
  }
}
```

## Data changes

```json
{
  "updated": {
    "subscription": {
      "id": "sub_5",
      "status": "revoked",
      "revoked_at": "2026-12-04T10:15:00Z"
    },
    "run": {
      "id": "run_288",
      "outcome": "stopped",
      "finished_at": "2026-12-04T10:15:00Z"
    }
  },
  "created": {
    "notice": {
      "id": "n_6",
      "account_id": "u_42",
      "kind": "reconnect",
      "service": "spotify",
      "created_at": "2026-12-04T10:15:00Z",
      "seen_at": null
    }
  }
}
```

## Main flow

1. The service answers the refresh with `invalid_grant`: the user withdrew access, or the provider expired it.
2. The server marks the subscription **revoked**.
3. The current run is stopped before any reaction runs.
4. The workflows that use the service show a "Reconnect" notice.
5. The user is told ([UC-W10](uc-w10-failures-warnings.md)), and can reconnect ([UC-S4](uc-s4-reconnect-service.md)).

## Alternative flows

None.

## Open questions

- Whether the affected workflows stay enabled (each trigger adds a stopped run) or are paused.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
