# UC-A8. Set the server address

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Group** | [Account](README.md#account) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Visitor |
| Clients | Mobile |
| Goal | Point the mobile app to the AREA server to use. |
| Preconditions | The app is installed. |
| Trigger | The visitor opens the server setting. |
| Postconditions | The app talks to the chosen server. The server takes no part in this use case. |
| Traces to | [MO2](../../requirements/constraints.md#mo2) |

## Inputs

```json
{
  "server_address": "http://192.168.1.20:8080"
}
```

## Outputs

Kept on the phone:

```json
{
  "server_address": "http://192.168.1.20:8080",
  "reachable": true,
  "signed_out": false
}
```

## Main flow

1. The visitor opens the server setting, on the sign-in screen.
2. They type an address, for example `http://192.168.1.20:8080` for a laptop on the same Wi-Fi. Plain `http://` is accepted for local addresses (see [address rules](#address-rules)).
3. The app calls a public endpoint at that address, to check that an AREA server answers.
4. The app saves the address on the phone. Every later call uses it.
5. The app shows the sign-in screen for that server.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 1a | First launch | The field is pre-filled with the production address, so most users never change it. |
| 2a | The address uses `http://` and is not local | It is refused, with a message asking for `https://`. The previous address is kept. |
| 3a | Nothing answers, or not an AREA server | An error is shown, and the previous address is kept. |
| 4a | The user was signed in to another server | They are signed out, because their session belongs to the old server. |

## Address rules

| Rule | Value |
|---|---|
| `https://` | Accepted for every address. The production address uses it |
| `http://` | Accepted only for local addresses: `localhost`, `127.0.0.1`, `10.0.2.2` (the computer seen from the Android emulator), and private networks (`10.x.x.x`, `172.16.x.x` to `172.31.x.x`, `192.168.x.x`) |
| Android setting | Android blocks every `http://` connection by default, local or not. The app turns on cleartext traffic, and the check above keeps it to local addresses |
| Why not `http://` everywhere | Over the internet, `http://` sends the password and the session token in clear text |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-05 | `http://` accepted for local addresses, so a phone can reach a development server; other addresses need `https://`. | Jean-Marc |
| 2026-12-07 | Validated: `http://` only for local addresses. | Jean-Marc |
