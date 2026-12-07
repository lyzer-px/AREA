# UC-A10. Add a passkey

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
| Actor | User |
| Clients | Web |
| Goal | Sign in later without a password, with the device's fingerprint, face or PIN. |
| Preconditions | The user is signed in. |
| Trigger | The user chooses "Add a passkey" in their account settings. |
| Postconditions | The account has one more passkey. AREA keeps only its public key: the private key never leaves the device or the password manager. |
| Traces to | [F-04](../../requirements/coverage.md#f-04) |

## Inputs

From the browser, after the device created the passkey (WebAuthn):

```json
{
  "name": "Laptop",
  "credential": {
    "id": "Kx3fQ9...",
    "response": {
      "clientDataJSON": "eyJ0eXBlIjoid2ViYXV0aG4uY3JlYXRlIi...",
      "attestationObject": "o2NmbXRkbm9uZWdhdHRTdG10oGhhdXRoRGF0YV..."
    },
    "type": "public-key"
  }
}
```

## Outputs

```json
{
  "passkey": {
    "id": "pk_4",
    "name": "Laptop",
    "created_at": "2026-12-07T10:15:00Z",
    "last_used_at": null
  }
}
```

## Main flow

1. The user chooses "Add a passkey", and gives it a name, such as "Laptop".
2. The server creates a single-use challenge, valid for **5 minutes**, and sends it with AREA's identity and the user's.
3. The browser asks the device to create a passkey. The user confirms with their fingerprint, face or PIN.
4. The browser sends the new public key and the signed challenge.
5. The server checks the challenge, that it was signed for AREA's domain, and that this passkey is not already registered.
6. The server stores the passkey: its id, its public key and its sign counter ([passkey rules](#passkey-rules)).
7. The passkey appears in the user's list, and can be used to sign in ([UC-A11](uc-a11-sign-in-passkey.md)).
8. The server emails the account's address: "A passkey named Laptop was added to your account", with a link to the list of passkeys.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The user cancels, or the device does not support passkeys | Nothing is stored. |
| 5a | The challenge expired or was already used, or the domain does not match | Refused. Nothing is stored. |
| 5b | The passkey is already registered | Refused: a passkey belongs to one account only. |
| 7a | The user removes a passkey from the list | It is deleted, and can no longer sign in. The other ways to sign in are not affected. |

## Passkey rules

| Rule | Value |
|---|---|
| Number per account | Up to 10, so a user can register each device or password manager |
| Stored | The passkey's id, its public key, its sign counter, its name, and when it was added and last used. Never a private key |
| Challenge | Random, single-use, valid 5 minutes |
| Clients | Web only for now. A passkey is tied to AREA's domain, and the mobile app can point to any server address ([UC-A8](uc-a8-set-server-address.md)), so the app cannot be tied to one domain |
| A password reset ([UC-A6](uc-a6-reset-password.md)) | Keeps the passkeys. This is why step 8 warns the owner of each new passkey: someone who used a session briefly could otherwise add one and keep access after a reset |
| A ban ([UC-M2](uc-m2-disable-ban-user.md)) | Keeps them, but a banned account cannot sign in |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version, from the passkey table of the former persistence page. | Jean-Marc |
| 2026-12-07 | Validated. The owner is emailed when a passkey is added. | Jean-Marc |
