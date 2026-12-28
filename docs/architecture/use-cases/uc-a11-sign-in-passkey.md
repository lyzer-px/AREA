# UC-A11. Sign in with a passkey

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Group** | [Account](README.md#account) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md), [coverage](../../requirements/coverage.md#f-04) |

## Summary

| Field | Content |
|---|---|
| Actor | Visitor |
| Clients | Web |
| Goal | Open a session without typing a username or a password. |
| Preconditions | The visitor added a passkey to their account ([UC-A10](uc-a10-add-passkey.md)), on this device or in their password manager. |
| Trigger | The visitor chooses "Sign in with a passkey". |
| Postconditions | A session is open, with the same rules as a password sign-in ([UC-A3](uc-a3-sign-in-local.md#session-rules)). |
| Traces to | [F-04](../../requirements/coverage.md#f-04) |

## Inputs

From the browser, after the visitor confirmed on their device (WebAuthn):

```json
{
  "credential": {
    "id": "Kx3fQ9...",
    "response": {
      "clientDataJSON": "eyJ0eXBlIjoid2ViYXV0aG4uZ2V0Ii...",
      "authenticatorData": "SZYN5YgOjGh0NBcPZHZgW4_krrmihjLHmVzzuoMdl2MFAAAABw",
      "signature": "MEUCIQDx..."
    },
    "type": "public-key"
  }
}
```

## Outputs

The same as [UC-A3](uc-a3-sign-in-local.md):

```json
{
  "session": {
    "token": "eyJhbGciOi...",
    "expires_at": "2026-12-14T10:15:00Z"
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

1. The visitor chooses "Sign in with a passkey".
2. The server creates a single-use challenge, valid for 5 minutes.
3. The browser shows the passkeys saved for AREA. The visitor picks one and confirms with their fingerprint, face or PIN.
4. The device signs the challenge with the passkey's private key, and the browser sends the signature.
5. The server finds the passkey by its id, and checks the signature with the stored public key, the challenge, AREA's domain, and the sign counter ([passkey rules](uc-a10-add-passkey.md#passkey-rules)).
6. The server checks that the account is confirmed and active, as in [UC-A3](uc-a3-sign-in-local.md), step 3.
7. The server stores the new sign counter and the time of use, opens a session and returns its token.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The visitor cancels, or has no passkey for AREA | Nothing happens. They can sign in another way. |
| 5a | The passkey is unknown, for example removed from the account | Refused: "This passkey is not registered". No session is opened. |
| 5b | The signature, the challenge or the domain is wrong | Refused. No session is opened. |
| 5c | The sign counter did not increase, although both values are above zero | Refused: the passkey may have been copied. The owner is told by email. |
| 6a | The account is disabled or banned | No session is opened, as in [UC-A3](uc-a3-sign-in-local.md), 3b. |

## Notes

- Many passkeys synced by password managers always send a counter of zero. The counter is then not checked (5c).
- A passkey sign-in is not affected by the password lockout ([UC-A3](uc-a3-sign-in-local.md#lockout-rules)).

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version, from the passkey rules of the former persistence page. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
