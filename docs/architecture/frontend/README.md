# 4. Frontend

| | |
|---|---|
| **Status** | In progress |
| **Last updated** | 2026-12-10 |
| **Owner** | Jean-Marc |
| **Sources** | [use cases](../use-cases/README.md), [backend](../backend/README.md), [decisions](../../decisions/) |

## Purpose

This chapter describes the two clients of AREA: the web client, built with Next.js ([ADR 0013](../../decisions/0013-nextjs-web-client.md)), and the mobile app, built with Flutter ([ADR 0006](../../decisions/0006-flutter-mobile-client.md)). Both call the server through API clients generated from its OpenAPI description ([ADR 0012](../../decisions/0012-generated-api-clients.md), [3.6](../backend/http-api.md)).

It starts from the screens, which the design then turns into wireframes and a visual design. The pages on how each client is built come after the design.

## Pages

| § | Page | Content | Status |
|---|---|---|---|
| 4.1 | [Screens](screens/README.md) | Every screen of both clients: what it shows, its actions and routes, its messages and states; the navigation; shared elements and dialogs; the design images of each screen, web and mobile, light and dark | Draft |
| 4.2 | Design | Wireframes and the visual design of both clients | Not started |
| 4.3 | Web client | Project structure, routing, session, API calls, state, live progress, translations, accessibility, tests | Not started |
| 4.4 | Mobile client | The same for the Flutter app, with the server address and secure storage | Not started |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-08 | First version: purpose and pages; 4.1 Screens drafted. | Jean-Marc |
| 2026-12-10 | 4.1 Screens moved to `screens/README.md`, with the design images of each screen. | Jean-Marc |
