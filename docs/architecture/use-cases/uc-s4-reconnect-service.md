# UC-S4. Reconnect a service whose access was revoked

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
| **Owner** | Jean-Marc |
| **Group** | [Services](README.md#services) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Other actors | External service |
| Clients | Web (notice also on mobile) |
| Goal | Get the workflows running again after AREA lost access to a service. |
| Preconditions | The user is signed in. A subscription is **revoked** ([UC-X4](uc-x4-mark-revoked.md)). |
| Trigger | The user sees a "Reconnect" notice ([UC-W10](uc-w10-failures-warnings.md)) and chooses it. |
| Postconditions | The subscription is active. The workflows are unchanged. |
| Traces to | [B6](../../requirements/constraints.md#b6), [D1](../../requirements/constraints.md#d1) |

## Inputs

From the user:

```json
{
  "service": "github"
}
```

From the service, after the user accepts:

```json
{
  "code": "a1b2c3...",
  "state": "e7d4f0..."
}
```

## Outputs

```json
{
  "subscription": {
    "service": "github",
    "status": "active",
    "account": "jm-github",
    "reconnected_at": "2026-12-04T10:15:00Z"
  },
  "affected_workflows": [
    {
      "id": "wf_7",
      "name": "Bug issues to Discord"
    }
  ]
}
```

## Data changes

```json
{
  "updated": {
    "subscription": {
      "id": "sub_8",
      "status": "active",
      "access_token": "(encrypted)",
      "refresh_token": "(encrypted)",
      "expires_at": "2026-12-04T18:15:00Z",
      "reconnected_at": "2026-12-04T10:15:00Z"
    }
  }
}
```

While the user is at the service: as in UC-S2:

```json
{
  "created": {
    "oauth_state": {
      "state_hash": "(sha256)",
      "account_id": "u_42",
      "service": "github",
      "expires_at": "2026-12-04T10:25:00Z"
    }
  },
  "deleted": {
    "oauth_state": {
      "state_hash": "(sha256)"
    }
  }
}
```

## Main flow

1. The user sees the notice, for example "GitHub access was lost".
2. They choose "Reconnect".
3. AREA sends them to the service's consent page, as in [UC-S2](uc-s2-connect-service.md).
4. They accept.
5. The server exchanges the code for new tokens.
6. The server replaces the tokens **in the same subscription**, and sets it back to active.
7. The workflows that use it run again at their next trigger, with nothing to rebuild.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 4a | The user refuses consent | The subscription stays revoked, and the notice stays. |
| 5a | The user signed in to a different account at the service than before | Open question, see below. |

## Open questions

- While access is revoked, do the affected workflows stay enabled, or are they paused and re-enabled here?
- Are the events missed while access was revoked processed after reconnecting, or only new ones?
- Alternative 5a: refuse the different account, or warn and accept it.
- Whether reconnecting is also possible from mobile.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
