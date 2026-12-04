# UC-A1. Register with a username and a password

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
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
4. The server checks the fields: the username is free, the email is valid, and the password meets the rules.
5. The server creates the account as **unconfirmed**, and sends a confirmation email with a single-use link ([UC-A2](uc-a2-confirm-account.md)).
6. The client tells the visitor to check their email.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 4a | The username is already taken | The form says so and asks for another one. Nothing is created. |
| 4b | The email already belongs to an account | The client shows the same message as in step 6, so nobody can test which emails have an account. The email sent to that address says an account already exists, and links to sign-in and password reset. Nothing is created. |
| 4c | A field is invalid, or the password is too weak | Each wrong field is marked with the reason. Nothing is created. |
| 5a | The email cannot be sent | The account is still created. The visitor can ask for a new confirmation email ([UC-A2](uc-a2-confirm-account.md), alternative 3a). |

## Open questions

- The password rules: minimum length, and whether common passwords are refused.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
