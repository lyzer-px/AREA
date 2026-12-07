# UC-X4. Mark access as revoked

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
  "paused_workflows": [
    "wf_9"
  ],
  "notice": {
    "kind": "reconnect",
    "service": "spotify"
  }
}
```

## Main flow

1. The service answers the refresh with `invalid_grant`: the user withdrew access, or the provider expired it.
2. The server marks the subscription **revoked**.
3. The current run is stopped before any reaction runs.
4. The workflows that use the service are paused, and show a "Reconnect" notice. Reconnecting enables them again ([UC-S4](uc-s4-reconnect-service.md)).
5. The user is told ([UC-W10](uc-w10-failures-warnings.md)), and can reconnect ([UC-S4](uc-s4-reconnect-service.md)).

## Alternative flows

None.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-05 | The workflows that use the service are paused, as decided in UC-S4. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
