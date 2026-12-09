# Proof-of-concept evidence

The Plan must show evidence for each technology choice, not only the decision. This page lists the checks that each proof of concept (PoC) runs, who runs it, and where the result goes. The studies are in [study](../selection/studies/).

This page sets out the checks. It holds no results. The numbers come from the PoC code, run on the team's machines.

## Status

| PoC | Study | Owner | Roadmap | Status |
| --- | --- | --- | --- | --- |
| Back-end: Gin against FastAPI | [back-end](../selection/studies/back-end/README.md) | Jean-Marc Guigonon KOTTIN | [P2](../requirements/constraints.md#p2) | Measured. Time to write not measured |
| Persistence: PostgreSQL | [persistence](../selection/studies/persistence/README.md) | Jean-Marc Guigonon KOTTIN | [P5](../requirements/constraints.md#p5) | Not done |
| Front-end: React on Next.js against Flutter Web | [front-end](../selection/studies/front-end/README.md) | Lucas Boucher | [P3](../requirements/constraints.md#p3) | Not done |
| Mobile: Flutter | [mobile](../selection/studies/mobile/README.md) | Edouard Silvestre | [P4](../requirements/constraints.md#p4) | Not done |

## Rules for every PoC

- No PoC code is committed to the repository. Only the results go into the study pages.
- The options that are compared run on the same machine, with the same load.
- Each result records the date, the machine, the command, and the number.
- Each result goes in the Evidence section of its study page, in place of "Not done yet".
- The study pages set no pass mark. The numbers are compared, and the decision is confirmed or changed.

## Back-end: Gin against FastAPI

Owner: Jean-Marc Guigonon KOTTIN. Study: [back-end](../selection/studies/back-end/README.md). Gin is already decided ([ADR 0005](../decisions/0005-gin-http-framework.md)). This PoC supports that decision with numbers.

**Build** the same two routes in Gin and in FastAPI, on the same PostgreSQL database:

- `POST /rows` writes one row and returns it.
- `GET /rows/{id}` reads the row back.

**Measure**

1. Requests per second on `GET /rows/{id}`, under the same load, with the same load tool and settings.
2. Minutes to write both routes, and the lines of code for each.
3. The documentation used for each step, with its source.

**Done when** both routes return the same response for the same request, and all three measures are in the study page.

## Persistence: PostgreSQL

Owner: Jean-Marc Guigonon KOTTIN. Study: [persistence](../selection/studies/persistence/README.md).

**Build** a short Go program that:

1. Stores a workflow as JSON, and reads it back.
2. Inserts the same event twice for one workflow.

**Measure**

1. The time to read the workflow back.
2. Minutes to write the queries, and the lines of code.

**Done when**

- The JSON read back is identical to the JSON stored.
- The second insert of the same event is rejected by a unique constraint.

## Front-end: React on Next.js against Flutter Web

Owner: Lucas Boucher. Study: [front-end](../selection/studies/front-end/README.md).

**Build** the same screen twice, once in React with TypeScript on Next.js and once in Flutter Web. The screen shows one node and one link, drawn with the mouse.

**Measure**

1. The load time of each build, with an empty cache and the same network.
2. Minutes to write the screen.
3. An accessibility check of each build against WCAG AA, with the tool used and the number of issues found.

**Check** for each build whether it meets the three constraints in the study page: WCAG AA, two languages, and drawing links with the mouse. For the React build, also check that the first HTML from the Next.js server holds the screen text, with scripts turned off.

**Done when** both builds show the node and the link, and the measures and checks are in the study page.

## Mobile: Flutter

Owner: Edouard Silvestre. Study: [mobile](../selection/studies/mobile/README.md).

**Build** the login screen and the workflow list in Flutter, with placeholder data, on Android and iOS. iOS is built from day 1.

**Measure**

1. The start-up time on each platform.
2. Minutes to write the two screens.
3. An iOS build in CI. This runs on a macOS runner ([ADR 0007](../decisions/0007-github-actions-ci.md)).

**Done when** both screens show on each platform, and the measures are in the study page.

## Decisions

- iOS is built from day 1. The mobile PoC covers Android and iOS.
- No pass marks are set. The numbers are compared.
- No PoC code is committed to the repository.
