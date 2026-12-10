# UC-S3. Disconnect a service

| | |
|---|---|
| **Status** | Validated on 2026-12-05 |
| **Last updated** | 2026-12-05 |
| **Owner** | Jean-Marc |
| **Group** | [Services](README.md#services) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Other actors | External service |
| Clients | Web |
| Goal | Stop AREA from acting for the user in a service. |
| Preconditions | The user is signed in. The service is connected. |
| Trigger | The user chooses "Disconnect" on a service. |
| Postconditions | AREA holds no credentials for this service. No workflow using it can run. |
| Traces to | [B6](../../requirements/constraints.md#b6), [D1](../../requirements/constraints.md#d1) |

## Inputs

```json
{
  "service": "github",
  "confirmed": true
}
```

## Outputs

```json
{
  "service": "github",
  "disconnected": true,
  "disabled_workflows": [
    {
      "id": "wf_7",
      "name": "Bug issues to Discord"
    }
  ],
  "revoke_failed": false
}
```

## Main flow

1. The user chooses "Disconnect".
2. The client lists the workflows that use this service.
3. The user confirms.
4. The server revokes the tokens at the service, where the service allows it.
5. The server deletes the stored tokens and the subscription.
6. The workflows that use the service are disabled, and marked as missing it.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The user cancels | Nothing changes. |
| 4a | The revocation fails at the service | The tokens are deleted anyway, and the user is told to revoke AREA in the service's settings. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-05 | Validated. | Jean-Marc |
| 2026-12-10 | Output `revoke_failed`: true in 4a, so the client can tell the user (AREA-306). | Liam |
