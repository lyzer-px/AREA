# UC-A6. Reset a forgotten password

| | |
|---|---|
| **Status** | Validated on 2026-12-05 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Group** | [Account](README.md#account) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Visitor |
| Other actors | Mail server |
| Clients | Web, mobile (request); web (new password) |
| Goal | Choose a new password when the old one is forgotten. |
| Preconditions | The visitor has a confirmed account. |
| Trigger | The visitor chooses "Forgot password", or an admin sends a reset email ([UC-M4](uc-m4-send-account-email.md)). |
| Postconditions | The password is changed, and every previous session is closed. |
| Traces to | [B4](../../requirements/constraints.md#b4) |

## Inputs

Request (steps 1 to 4):

```json
{
  "email": "jm@example.com"
}
```

New password (steps 5 to 7):

```json
{
  "token": "7d0b2a...",
  "new_password": "********"
}
```

## Outputs

After the request (the same whether or not an account matched):

```json
{
  "status": "reset_email_sent"
}
```

After the new password:

```json
{
  "status": "password_changed",
  "sessions_closed": 2
}
```

## Main flow

1. The visitor chooses "Forgot password".
2. They enter their email address.
3. If a confirmed account with a password uses it, the server sends a single-use reset link, valid for **1 hour**. The email also reminds the account's username, so a user who forgot it can sign in again on their own.
4. The client shows the same message whether or not an account matched.
5. The visitor opens the link, which opens the web client.
6. They choose a new password.
7. The server checks the token, sets the new password, invalidates the token, ends every open session of the account, and clears any sign-in lock ([UC-A3](uc-a3-sign-in-local.md#lockout-rules)). Passkeys are kept.
8. The visitor can sign in with the new password ([UC-A3](uc-a3-sign-in-local.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | No account uses this email | No email is sent. Step 4 shows the same message. |
| 3b | The account only signs in with Google | The reset link is sent as in step 3. The email says that the account signs in with Google, gives its username, and explains that the link adds a password. Step 4 shows the same message, so the screen still reveals nothing. After step 7, the account can also sign in with its username and that password ([UC-A3](uc-a3-sign-in-local.md)); Google stays linked ([UC-A9](uc-a9-link-google.md#linking-rules)). |
| 7a | The token has expired or was already used | The reset is refused, and the visitor can start again from step 1. |
| 7b | The new password breaks the [password rules](uc-a1-register.md#password-rules) | The form says which rule. The token stays valid until it expires. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-04 | The new password follows the password rules of UC-A1. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-05 | Validated. A reset link is valid for 1 hour. An account that only signs in with Google gets an email pointing to Google sign-in instead of a link. | Jean-Marc |
| 2026-12-05 | An account that only signs in with Google gets a reset link too: it is how such an account adds a password. | Jean-Marc |
| 2026-12-07 | The reset email also reminds the username, which serves as "Forgot username". | Jean-Marc |
| 2026-12-07 | A reset clears the sign-in lock, and keeps the passkeys. | Jean-Marc |
