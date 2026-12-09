# Architecture

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Sources** | [requirements](../requirements/README.md), [decisions](../decisions/) |

## Purpose

This folder describes how AREA is built: what it does for each actor, the data it stores, how its modules are split, and how they talk to each other. The [requirements](../requirements/README.md) say what AREA must do; the [decisions](../decisions/) say why each choice was made; these pages say what the result looks like.

The architecture is being rewritten, one chapter at a time, starting from the use cases. Each chapter is built from the ones before it.

## Chapters

| # | Chapter | Content | Status |
|---|---|---|---|
| 1 | Overview | Goals, glossary, the system in its context, tech stack summary | To be rewritten. The current version is [overview.md](overview.md) |
| 2 | [Use cases](use-cases/README.md) | Actors, and one page per use case with its flow, inputs and outputs, with n8n as the reference product | Validated: 41 use cases |
| 3 | [Data model](data-model/README.md) | MERISE: data dictionary, business rules, MCD and MLD | Validated |
| 4 | [Backend](backend/README.md) | The developer's guide to the server: project structure, layers, components, class diagrams, services, workflow engine, sequence diagrams, background work, HTTP API, security, deployment, testing | In progress: 4.1 to 4.3 drafted |
| 5 | Frontend | The web and mobile clients, and the generated API client | Not started |

## Reading order

1. [Use cases](use-cases/README.md): what each actor can do, and what the system does on its own.
2. [Data model](data-model/README.md): what is stored, and the rules the data follows.
3. [Backend](backend/README.md): how the server is built.
4. The [decisions](../decisions/) the chapters link to, when a choice needs its reasons.

## Pages to be replaced

These pages were written before the use cases. They are kept until the chapter that replaces them is written, and may disagree with the validated use cases. When they do, the use cases win.

| Page | Replaced by | Known differences |
|---|---|---|
| [overview.md](overview.md) | Chapter 1, and [4.1](backend/project-structure.md) and [4.2](backend/layers.md) for the layers and folders | Its layers and repository layout are replaced by [4.1](backend/project-structure.md) and [4.2](backend/layers.md) |
| [flows.md](flows.md) | Chapter 4: sequences (4.7) | Google sign-in refuses to merge accounts by email, as in the superseded [ADR 0011](../decisions/0011-google-sign-in-without-email-linking.md); [UC-A4](use-cases/uc-a4-sign-in-google.md) merges verified emails ([ADR 0014](../decisions/0014-google-sign-in-merges-verified-emails.md)) |
| [workflow-engine.md](workflow-engine.md) | Chapter 4: workflow engine (4.6) | Workflows as an ordered list of nodes; they are now a graph of nodes and connections ([ADR 0016](../decisions/0016-workflows-as-graphs.md)) |
| [interfaces.md](interfaces.md) | Chapter 4: components, class diagrams, services, HTTP API (4.3 to 4.5, 4.9) | Its folders, hand-written `openapi.yaml` and interfaces predate the new layout ([4.1](backend/project-structure.md)) and [ADR 0019](../decisions/0019-openapi-generated-with-huma.md) |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version: chapters, reading order, and the pages to be replaced. | Jean-Marc |
| 2026-12-07 | All use cases and the data model validated. | Jean-Marc |
| 2026-12-07 | Chapters reorganised: the backend chapter (4) holds the flows and class diagrams; the data model becomes chapter 3; a frontend chapter (5) is planned. | Jean-Marc |
