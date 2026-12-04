# UC-A7. Choose the language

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

## Data changes

None on the server. Kept on the device:

```json
{
  "language": "fr"
}
```

## Main flow

1. The person opens the language selector.
2. They pick one of the supported languages.
3. The whole interface switches to it, without signing out or losing what they were typing.
4. The choice is kept on the device for the next visit.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 1a | First visit | The language comes from the browser or phone settings when it is supported, and from the default language otherwise. |
| 3a | A text has no translation | It is shown in the default language. |

## Open questions

- Whether the choice is also stored in the account, so it follows the user across devices and sets the language of account emails.
- The supported languages, and which one is the default.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
