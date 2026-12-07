# UC-A1. Register with a username and a password

| | |
|---|---|
| **Status** | Validated on 2026-12-04 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Group** | [Account](README.md#account) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Visitor |
| Other actors | Mail server |
| Clients | Web, mobile |
| Goal | Create a local account, to sign in without Google. |
| Preconditions | The visitor is not signed in. |
| Trigger | The visitor chooses "Create an account". |
| Postconditions | An unconfirmed account exists. It cannot sign in until it is confirmed. |
| Traces to | [B4](../../requirements/constraints.md#b4), [D1](../../requirements/constraints.md#d1) |

## Inputs

```json
{
  "username": "jmk",
  "email": "jm@example.com",
  "password": "********"
}
```

## Outputs

Same answer when the email is already used (alternative 4b):

```json
{
  "status": "confirmation_sent"
}
```

## Main flow

1. The visitor opens the registration form.
2. They enter a username, an email address and a password.
3. They submit the form.
4. The server checks the fields: the username is free, the email is valid, and the password meets the [password rules](#password-rules).
5. The server creates the account as **unconfirmed**, and sends a confirmation email with a single-use link, valid for 24 hours ([UC-A2](uc-a2-confirm-account.md)).
6. The client tells the visitor to check their email.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 4a | The username is already taken | The form says so and asks for another one. Nothing is created. |
| 4b | The email already belongs to an account | The client shows the same message as in step 6, so nobody can test which emails have an account. The email sent to that address says an account already exists, and links to sign-in and password reset. Nothing is created. |
| 4c | A field is invalid, the username breaks the [username rules](#username-rules), or the password breaks the [password rules](#password-rules) | Each wrong field is marked with the reason, for example "At least 12 characters". Nothing is created. |
| 4d | The email belongs to a banned account ([UC-M2](uc-m2-disable-ban-user.md#disable-and-ban-rules)) | The client shows the same message as in step 6. No email is sent, and nothing is created. |
| 5a | The email cannot be sent | The account is still created. The visitor can ask for a new confirmation email ([UC-A2](uc-a2-confirm-account.md), alternative 3a). |

## Username rules

| Rule | Value |
|---|---|
| Length | 3 to 30 characters |
| Characters | Letters `a` to `z` and `A` to `Z`, digits, `_`, `.` and `-` |
| Uniqueness | Unique without regard to case: `JMK` and `jmk` cannot both exist |
| Display | Shown as typed; compared in lower case |

## Password rules

The server checks these rules; the clients may show them as hints, but never decide. They follow NIST's guidance on passwords (SP 800-63B): length matters more than forced complexity.

| Rule | Value |
|---|---|
| Minimum length | 12 characters |
| Maximum length | 128 characters, so that very long inputs cannot slow the hashing down |
| Characters | All allowed, including spaces, accents and emoji. No forced mix of digits, symbols or capital letters |
| Refused | A password that contains the username or the email, and the most common passwords, from a list shipped with the server |
| Expiry | None. A password only has to change after a suspected leak |
| Storage | Hashed with Argon2id. Never stored in clear, never logged, never returned |

The same rules apply to every new password: at registration, and at reset ([UC-A6](uc-a6-reset-password.md)).

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-04 | Validated: a taken username is shown, a used email is not revealed. Password rules added. | Jean-Marc |
| 2026-12-04 | The confirmation link is valid for 24 hours, as set in UC-A2. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | A banned email cannot register again; the screen does not reveal it (4d). | Jean-Marc |
| 2026-12-07 | Username rules: 3 to 30 characters, letters, digits, `_`, `.` and `-`, unique without regard to case. | Jean-Marc |
