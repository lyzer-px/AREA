# UC-S2. Connect a service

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
| Clients | Web |
| Goal | Allow AREA to act for the user in a service, so workflows can use it. |
| Preconditions | The user is signed in. The service is enabled and not yet connected. |
| Trigger | The user chooses "Connect" on a service. |
| Postconditions | An active subscription exists. Drafts that were waiting only for this service can now be completed and enabled. |
| Traces to | [B6](../../requirements/constraints.md#b6), [D1](../../requirements/constraints.md#d1), [SV2](../../requirements/constraints.md#sv2) |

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
    "connected_at": "2026-12-04T10:15:00Z"
  }
}
```

## Data changes

```json
{
  "created": {
    "subscription": {
      "id": "sub_8",
      "account_id": "u_42",
      "service": "github",
      "status": "active",
      "external_account": "jm-github",
      "access_token": "(encrypted)",
      "refresh_token": "(encrypted)",
      "expires_at": "2026-12-04T18:15:00Z",
      "scopes": [
        "repo",
        "read:user"
      ],
      "connected_at": "2026-12-04T10:15:00Z"
    }
  }
}
```

While the user is at the service (created at step 2, deleted at step 5):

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

1. The user chooses "Connect" on a service.
2. AREA sends them to the service's consent page, which lists the permissions AREA asks for.
3. The user signs in to the service if needed, and accepts.
4. The service sends them back to AREA with a one-time code.
5. The server checks that the answer matches the request it started, and exchanges the code for tokens.
6. The server stores the tokens, encrypted, as an **active** subscription.
7. The client shows the service as connected.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 1a | The service is already connected | The user is offered to reconnect instead ([UC-S4](uc-s4-reconnect-service.md)). |
| 3a | The user refuses consent | They come back to AREA. Nothing is stored. |
| 5a | The answer does not match the request, or has expired | It is refused. Nothing is stored. |
| 5b | The code exchange fails | An error is shown. Nothing is stored. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
