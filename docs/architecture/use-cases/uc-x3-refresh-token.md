# UC-X3. Refresh an access token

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
| Goal | Keep a valid access token while the user is away. |
| Preconditions | An active subscription, about to be used by a run. |
| Trigger | A run needs the service ([UC-X2](uc-x2-run-workflow.md)), and its access token has expired or is about to. |
| Postconditions | The subscription holds a valid access token. |
| Traces to | [B6](../../requirements/constraints.md#b6) |

## Inputs

Read from the subscription, never shown:

```json
{
  "subscription_id": "sub_3",
  "service": "gmail",
  "refresh_token": "(encrypted)",
  "expires_at": "2026-12-04T10:14:00Z"
}
```

## Outputs

Stored in the subscription:

```json
{
  "subscription_id": "sub_3",
  "access_token": "(encrypted)",
  "expires_at": "2026-12-04T11:15:00Z",
  "refresh_token_rotated": false
}
```

## Main flow

1. The server sees that the access token has expired, or is about to.
2. It sends the stored refresh token to the service. Only one refresh runs at a time per subscription: a run that needs the token while a refresh is going waits for it, then uses the new token.
3. The service returns a new access token, and sometimes a new refresh token.
4. The server stores them, encrypted, in place of the old ones.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 1a | The access token is still valid | Nothing is refreshed. |
| 3a | The service answers `invalid_grant` | Access was withdrawn ([UC-X4](uc-x4-mark-revoked.md)). |
| 3b | A temporary failure: network error, provider outage | Access is not revoked. The run fails with a warning ([UC-X2](uc-x2-run-workflow.md), alternative 2b). |

## Notes

- Some services return a new refresh token at every refresh, and invalidate the old one. If two runs refreshed the same subscription at once, one of them would keep a dead token, and the next refresh would fail as if access had been withdrawn. Refreshing once at a time per subscription prevents this ([UC-X2](uc-x2-run-workflow.md#concurrent-runs)).

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | A refresh runs once at a time per subscription, because runs can overlap (UC-X2). | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
