# UC-S1. Browse the catalogue

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
| **Owner** | Jean-Marc |
| **Group** | [Services](README.md#services) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Clients | Web, mobile |
| Goal | See which services AREA supports, and what it can detect and do in each. |
| Preconditions | The user is signed in. |
| Trigger | The user opens the services page. |
| Postconditions | Nothing changes. The clients hard-code no service: everything comes from the server. |
| Traces to | B13 |

## Main flow

1. The user opens the services page.
2. The client asks the server for the catalogue.
3. The server returns every service, with its Actions (events AREA can detect) and REActions (tasks AREA can perform), each with its fields and the keys it publishes.
4. The client shows them, and marks the services the user has connected.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | An admin disabled a service | It is shown as unavailable and cannot be connected ([UC-M3](uc-m3-disable-service.md)). |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
