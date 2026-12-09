# UC-S4. Reconnect a service whose access was revoked

| | |
|---|---|
| **Status** | Validated on 2026-12-06 |
| **Last updated** | 2026-12-06 |
| **Owner** | Jean-Marc |
| **Group** | [Services](README.md#services) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Other actors | External service |
| Clients | Web. The notice also shows on mobile, but reconnecting is done on the web, as connecting is ([UC-S2](uc-s2-connect-service.md)). |
| Goal | Get the workflows running again after AREA lost access to a service. |
| Preconditions | The user is signed in. A subscription is **revoked** ([UC-X4](uc-x4-mark-revoked.md)). |
| Trigger | The user sees a "Reconnect" notice ([UC-W10](uc-w10-failures-warnings.md)) and chooses it. |
| Postconditions | The subscription is active. The workflows paused when access was lost are enabled again, and their content is unchanged. |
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
  "enabled_workflows": [
    {
      "id": "wf_7",
      "name": "Bug issues to Discord"
    }
  ]
}
```

## Main flow

1. The user sees the notice, for example "GitHub access was lost".
2. They choose "Reconnect".
3. AREA sends them to the service's consent page, as in [UC-S2](uc-s2-connect-service.md).
4. They accept.
5. The server exchanges the code for new tokens, and checks that they belong to the same account at the service as before.
6. The server replaces the tokens **in the same subscription**, and sets it back to active.
7. The server enables again the workflows that were paused when access was lost ([UC-X4](uc-x4-mark-revoked.md)). They run at their next trigger, with nothing to rebuild.
8. Events that happened while access was lost are not processed: only new events start runs.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 4a | The user refuses consent | The subscription stays revoked, the workflows stay paused, and the notice stays. |
| 5a | The user signed in to a different account at the service than before | It is refused: "You signed in as `other-account`, but this connection belongs to `jm-github`. To switch accounts, disconnect the service and connect it again" ([UC-S3](uc-s3-disconnect-service.md), [UC-S2](uc-s2-connect-service.md)). The new tokens are discarded, the subscription stays revoked, and the workflows stay paused. |
| 7a | A paused workflow also uses another service whose access is lost | It stays paused until that service is reconnected too. |
| 7b | The user had disabled a workflow themselves | It stays disabled: only the workflows paused by the lost access are enabled again. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-05 | Workflows are paused while access is lost and enabled again here. Missed events are not processed. Reconnecting is done on the web, like connecting. | Jean-Marc |
| 2026-12-06 | Validated. Reconnecting with a different account at the service is refused. | Jean-Marc |
