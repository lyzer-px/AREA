# UC-A5. Sign out

| | |
|---|---|
| **Status** | Validated on 2026-12-05 |
| **Last updated** | 2026-12-05 |
| **Owner** | Jean-Marc |
| **Group** | [Account](README.md#account) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Clients | Web, mobile |
| Goal | End the session on this device. |
| Preconditions | The user is signed in. |
| Trigger | The user chooses "Sign out". |
| Postconditions | The token no longer works. Sessions on other devices stay open. |
| Traces to | [B4](../../requirements/constraints.md#b4) |

## Inputs

```json
{
  "session_token": "eyJhbGciOi..."
}
```

## Outputs

NA

## Main flow

1. The user chooses "Sign out".
2. The client asks the server to end the session.
3. The server invalidates the session token.
4. The client forgets the token and shows the sign-in screen.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The session had already expired, or the server cannot be reached | The client forgets the token anyway and shows the sign-in screen. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-05 | Validated. | Jean-Marc |
