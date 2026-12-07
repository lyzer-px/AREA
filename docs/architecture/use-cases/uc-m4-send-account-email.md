# UC-M4. Send a user an account email

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Group** | [Administration](README.md#administration) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Admin |
| Other actors | Mail server |
| Clients | Web |
| Goal | Help a user who lost access to their account. |
| Preconditions | The admin is signed in with the admin role. |
| Trigger | The admin chooses to send an email to a user. |
| Postconditions | The admin never sees or sets the password. |
| Traces to | [ENG-ADMIN](../../requirements/features.md#eng-admin), [X14](../../requirements/constraints.md#x14) |

## Inputs

```json
{
  "user_id": "u_42",
  "email": "password_reset"
}
```

## Outputs

```json
{
  "sent": true,
  "audit_entry_id": "aud_90"
}
```

## Main flow

1. The admin opens a user ([UC-M1](uc-m1-inspect-users.md)).
2. They choose to send a password reset email, or an email with the username. Both go to the address on the account, never to an address given by the person asking for help.
3. They confirm.
4. The server sends the email to the user's address. A reset email continues as [UC-A6](uc-a6-reset-password.md), from step 5.
5. The action is recorded in the audit log.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The account is disabled or banned ([UC-M2](uc-m2-disable-ban-user.md#disable-and-ban-rules)) | Neither email is offered: the user could not sign in anyway. The admin re-enables the account first, if that is the decision. |
| 4a | The email cannot be sent | The admin sees the error. The attempt is recorded. |
| 4b | A reset email to an account that only signs in with Google | It follows [UC-A6](uc-a6-reset-password.md), alternative 3b: the link adds a password, and the email says the account signs in with Google. |

## Notes

- Users can also recover their username on their own: the "Forgot password" email reminds it ([UC-A6](uc-a6-reset-password.md)). The username email is for users who ask support directly.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | Validated. Both emails go to the address on the account. Not offered for disabled or banned accounts. A reset for a Google-only account follows UC-A6 3b. | Jean-Marc |
