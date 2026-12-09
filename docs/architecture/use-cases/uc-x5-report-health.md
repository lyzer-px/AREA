# UC-X5. Report the server's health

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
| Actor | Clock (deployment checks), Admin |
| Clients | Server |
| Goal | Know quickly whether the server and what it depends on work. |
| Preconditions | None. |
| Trigger | A deployment check or an operator calls the health endpoint. |
| Postconditions | Nothing changes. The answer contains no secret, connection string or stack trace. |
| Traces to | [X9](../../requirements/constraints.md#x9), [X10](../../requirements/constraints.md#x10) |

## Inputs

NA

## Outputs

```json
{
  "status": "degraded",
  "version": "1.2.0",
  "checks": {
    "database": {
      "status": "up",
      "latency_ms": 3
    },
    "google_oidc": {
      "status": "down",
      "error": "timeout after 800 ms"
    },
    "hooks": {
      "status": "up",
      "last_tick": "2026-12-04T10:14:55Z"
    }
  }
}
```

## Main flow

1. The caller requests the health endpoint.
2. The server checks the database, the authentication providers, and the hooks, in parallel, each with a time limit.
3. It returns a machine-readable status for each, and an overall status.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | A dependency does not answer in time | It is reported as down. The endpoint still answers within one second. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
