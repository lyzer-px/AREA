# UC-A3. Sign in with a username or an email and a password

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
| Clients | Web, mobile |
| Goal | Open a session on a local account. |
| Preconditions | The visitor has a local account. |
| Trigger | The visitor submits the sign-in form. |
| Postconditions | A session is open. Its token authenticates every request of the client. |
| Traces to | [B4](../../requirements/constraints.md#b4), [MO5](../../requirements/constraints.md#mo5), [X12](../../requirements/constraints.md#x12) |

## Inputs

```json
{
  "username": "jmk",
  "password": "********"
}
```

`username` takes the username or the email of the account, without regard to case: `jm@example.com` signs in as well.

## Outputs

```json
{
  "session": {
    "token": "eyJhbGciOi...",
    "expires_at": "2026-12-11T10:15:00Z"
  },
  "user": {
    "id": "u_42",
    "username": "jmk",
    "role": "user",
    "language": "fr"
  }
}
```

## Main flow

1. The visitor enters their username or email, and their password.
2. The server finds the account by its username or its email, and checks the password.
3. The server checks that the account is confirmed, enabled and not banned.
4. The server opens a session and returns its token. The session lasts **7 days** from sign-in (see [session rules](#session-rules)).
5. The client keeps the token and shows the user's workflows ([UC-W5](uc-w5-list-workflows.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The login is unknown, or the password is wrong | The same message for both: "Wrong username or password". No session is opened. |
| 2b | Too many failed attempts | Password sign-in for that account is locked for a while ([lockout rules](#lockout-rules)). The message says "Too many attempts, try again in 15 minutes". No session is opened. |
| 3a | The account is not confirmed | No session is opened. The message offers a new confirmation email ([UC-A2](uc-a2-confirm-account.md)). |
| 3b | The account is disabled or banned | No session is opened, and the message says the account is not available. |

## Session rules

| Rule | Value |
|---|---|
| Lifetime | 7 days from sign-in, the same for web and mobile ([ADR 0018](../../decisions/0018-sessions-last-seven-days.md)) |
| Extension | None: activity does not extend a session. After 7 days, the user signs in again |
| Ended early by | Signing out ([UC-A5](uc-a5-sign-out.md)), a password change ([UC-A6](uc-a6-reset-password.md)), or an admin disabling or banning the account ([UC-M2](uc-m2-disable-ban-user.md)) |
| Storage | The server keeps a hash of the token, never the token itself |

The same rules apply to sessions opened with Google ([UC-A4](uc-a4-sign-in-google.md)) and with a passkey ([UC-A11](uc-a11-sign-in-passkey.md)).

## Lockout rules

| Rule | Value |
|---|---|
| Limit | **5** failed attempts within **15 minutes** for the same account, whether its username or its email was typed |
| Lock | Password sign-in for that account is refused for **15 minutes**, even with the right password |
| Unknown logins | Counted under the login typed, and locked the same way, so the lock does not reveal whether an account exists |
| Reset of the count | A successful sign-in, and a password reset ([UC-A6](uc-a6-reset-password.md)) |
| Other ways to sign in | Not locked: the owner can still sign in with Google ([UC-A4](uc-a4-sign-in-google.md)) or a passkey ([UC-A11](uc-a11-sign-in-passkey.md)), or reset their password |
| Storage | In the database, so a restart does not clear a lock |

Someone can lock another person's password sign-in on purpose by failing 5 times. The lock is short and leaves the other ways open, so this costs the owner little.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-04 | Validated. Sessions last 7 days from sign-in, with no extension. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | Lockout: 5 failed attempts in 15 minutes lock password sign-in for that username for 15 minutes, from the former persistence page. Passkey sessions follow the same rules. | Jean-Marc |
| 2026-12-07 | Session lifetime recorded in ADR 0018. | Jean-Marc |
| 2026-12-16 | Sign-in accepts the account's email as well as its username. The lock belongs to the account, so both share one count. | — |
