# UC-A2. Confirm the account

| | |
|---|---|
| **Status** | Validated on 2026-12-04 |
| **Last updated** | 2026-12-05 |
| **Owner** | Jean-Marc |
| **Group** | [Account](README.md#account) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Visitor |
| Clients | Web |
| Goal | Prove that the email address belongs to the visitor, so the account can sign in. |
| Preconditions | An unconfirmed account exists, and its confirmation email was received. |
| Trigger | The visitor opens the link from the confirmation email. |
| Postconditions | The account is confirmed and can sign in. |
| Traces to | [B4](../../requirements/constraints.md#b4) |

## Inputs

From the link in the email:

```json
{
  "token": "c2f1e8..."
}
```

## Outputs

```json
{
  "account": {
    "username": "jmk",
    "status": "confirmed"
  }
}
```

## Main flow

1. The visitor opens the link. It opens the web client, even when the account was created on mobile.
2. The web client sends the token from the link to the server.
3. The server checks that the token exists, has not been used, and has not expired. A confirmation link is valid for **24 hours**.
4. The server marks the account as **confirmed**, and invalidates the token.
5. The web client shows that the account is confirmed, with a link to sign in.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The token has expired | The confirmation is refused. The visitor can enter their email to get a new link; the answer is the same whether or not the email has an unconfirmed account. |
| 3b | The account is already confirmed | The web client says so, and links to sign-in. |
| 3c | The token is unknown | The confirmation is refused, with no detail. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-04 | Validated. A confirmation link is valid for 24 hours. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
