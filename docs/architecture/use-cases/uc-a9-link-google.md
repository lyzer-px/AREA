# UC-A9. Link Google to an existing account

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
| Other actors | Identity provider (Google) |
| Clients | Web |
| Goal | Be able to sign in to a local account with Google as well. |
| Preconditions | The user is signed in to a local account with no Google identity linked. |
| Trigger | The user chooses "Link Google" in their account settings. |
| Postconditions | The account has a local password and a linked Google identity. |
| Traces to | [B5](../../requirements/constraints.md#b5), [D1](../../requirements/constraints.md#d1) |

## Inputs

From the identity provider, after the user accepts:

```json
{
  "code": "4/0AeaYSH...",
  "state": "f3a9c1..."
}
```

## Outputs

```json
{
  "identities": [
    {
      "provider": "local",
      "username": "jmk"
    },
    {
      "provider": "google",
      "email": "jm@example.com"
    }
  ]
}
```

## Main flow

1. The user chooses "Link Google".
2. AREA sends them to Google.
3. They sign in to Google and accept.
4. Google sends them back with a signed proof of identity.
5. The server checks the proof, and that this Google identity is not linked to another account.
6. The server links the Google identity to the account.
7. The user can now sign in either way ([UC-A3](uc-a3-sign-in-local.md) or [UC-A4](uc-a4-sign-in-google.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The user cancels at Google | Nothing changes. |
| 5a | The Google identity is already linked to another account | The link is refused, and nothing changes. |

## Linking rules

| Rule | Value |
|---|---|
| Unlinking | Not offered in the MVP. Once linked, a Google identity stays linked to the account |
| One account per Google identity | A Google identity belongs to at most one account (5a) |
| Accounts created with Google | They get a username at creation ([UC-A4](uc-a4-sign-in-google.md), 6a), but no password. Google stays their only way to sign in |
| Adding a password to them | Only through the reset path ([UC-A6](uc-a6-reset-password.md), 3b). The account then also signs in with its username and that password ([UC-A3](uc-a3-sign-in-local.md)), and Google stays linked |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-05 | No unlinking in the MVP. An account created with Google adds a password only through the reset path. | Jean-Marc |
| 2026-12-05 | Validated. | Jean-Marc |
