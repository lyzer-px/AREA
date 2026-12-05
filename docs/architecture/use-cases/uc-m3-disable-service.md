# UC-M3. Disable a service

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-05 |
| **Owner** | Jean-Marc |
| **Group** | [Administration](README.md#administration) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Admin |
| Clients | Web |
| Goal | Stop a service for everyone, for example when its API misbehaves. |
| Preconditions | The admin is signed in with the admin role. |
| Trigger | The admin chooses "Disable" on a service. |
| Postconditions | No workflow using the service runs. The users' subscriptions are kept. |
| Traces to | [X12](../../requirements/constraints.md#x12), [X14](../../requirements/constraints.md#x14) |

## Inputs

```json
{
  "service": "spotify",
  "action": "disable",
  "reason": "Spotify API outage"
}
```

## Outputs

```json
{
  "service": "spotify",
  "enabled": false,
  "workflows_stopped": 14,
  "audit_entry_id": "aud_89"
}
```

## Main flow

1. The admin opens the services of the admin area.
2. They choose "Disable" on a service and confirm.
3. The server marks the service disabled. Every workflow that depends on it stops triggering, and nobody can connect it.
4. The catalogue shows it as unavailable ([UC-S1](uc-s1-browse-catalogue.md)).
5. The action is recorded in the audit log.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The admin enables the service again | Workflows that depend on it trigger again from now. The action is recorded. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
