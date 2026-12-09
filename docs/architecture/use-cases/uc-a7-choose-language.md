# UC-A7. Choose the language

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
| Actor | Visitor, User |
| Clients | Web, mobile |
| Goal | Use AREA in a language the person understands. |
| Preconditions | None. |
| Trigger | The person opens the language selector. |
| Postconditions | The interface is in the chosen language, on the whole main flow, from registration to creating a workflow. |
| Traces to | [W4](../../requirements/constraints.md#w4), [MO4](../../requirements/constraints.md#mo4) |

## Inputs

```json
{
  "language": "fr"
}
```

## Outputs

```json
{
  "language": "fr"
}
```

## Main flow

1. The person opens the language selector.
2. They pick one of the [supported languages](#language-rules).
3. The whole interface switches to it, without signing out or losing what they were typing.
4. The choice is kept on the device for the next visit.
5. If the person is signed in, the client also sends the choice to the server, which stores it in the account. It then follows the user on every device, and sets the language of the emails AREA sends them.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 1a | First visit | The language comes from the browser or phone settings when it is supported, and from the default language otherwise. |
| 3a | A text has no translation | It is shown in the default language, English. |
| 5a | The person is a visitor | Nothing is sent to the server. When they register ([UC-A1](uc-a1-register.md)), the account takes the language in use on the device. |
| 5b | The server cannot be reached | The interface stays in the chosen language on this device. The client sends the choice again at the next request that succeeds. |

## Language rules

| Rule | Value |
|---|---|
| Supported languages | English (`en`) and French (`fr`) |
| Default language | English: used on a first visit when the device language is not supported, and for any text without a translation |
| Where the choice is kept | On the device for everyone; also in the account for signed-in users |
| Which one wins | After sign-in ([UC-A3](uc-a3-sign-in-local.md), [UC-A4](uc-a4-sign-in-google.md)), the account's language replaces the device's |
| Emails | Sent in the account's language; emails to an address with no account yet use the language of the request |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-05 | Validated. English and French are supported, English is the default. A signed-in user's choice is stored in the account and sets the language of their emails. | Jean-Marc |
