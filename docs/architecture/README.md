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
| 1 | [Use cases](use-cases/README.md) | Actors, and one page per use case with its flow, inputs and outputs, with n8n as the reference product | Validated: 41 use cases |
| 2 | [Data model](data-model/README.md) | MERISE: data dictionary, business rules, MCD and MLD | Validated |
| 3 | [Backend](backend/README.md) | The developer's guide to the server: principles, glossary, tech stack, project structure, layers, components, class diagrams, services, workflow engine, sequence diagrams, background work, HTTP API, security, deployment, testing | In progress: 3.1 to 3.6 and 3.8 drafted |
| 4 | Frontend | The web and mobile clients, and the generated API client | Not started |

## Reading order

1. [Use cases](use-cases/README.md): what each actor can do, and what the system does on its own.
2. [Data model](data-model/README.md): what is stored, and the rules the data follows.
3. [Backend](backend/README.md): how the server is built.
4. The [decisions](../decisions/) the chapters link to, when a choice needs its reasons.

## Pages to be replaced

These pages were written before the use cases. They are kept until the chapter that replaces them is written, and may disagree with the validated use cases. When they do, the use cases win.

| Page | Replaced by | Known differences |
|---|---|---|
| [flows.md](flows.md) | Chapter 3: runtime flows (3.5) | Google sign-in refuses to merge accounts by email, as in the superseded [ADR 0011](../decisions/0011-google-sign-in-without-email-linking.md); [UC-A4](use-cases/uc-a4-sign-in-google.md) merges verified emails ([ADR 0014](../decisions/0014-google-sign-in-merges-verified-emails.md)) |
| [workflow-engine.md](workflow-engine.md) | Chapter 3: class model and runtime flows (3.4, 3.5) | Workflows as an ordered list of nodes; they are now a graph of nodes and connections ([ADR 0016](../decisions/0016-workflows-as-graphs.md)) |
| [interfaces.md](interfaces.md) | Chapter 3: components, class model, HTTP API (3.3, 3.4, 3.6) | Its folders, hand-written `openapi.yaml` and interfaces predate the new layout ([3.1](backend/project-structure.md)) and [ADR 0019](../decisions/0019-openapi-generated-with-huma.md) |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version: chapters, reading order, and the pages to be replaced. | Jean-Marc |
| 2026-12-07 | All use cases and the data model validated. | Jean-Marc |
| 2026-12-07 | Chapters reorganised: the backend chapter (4) holds the flows and class diagrams; the data model becomes chapter 3; a frontend chapter (5) is planned. | Jean-Marc |
| 2026-12-07 | The overview chapter is removed: its server parts moved to the backend chapter (principles, glossary, configuration), the rest is dropped. Chapters renumbered 1 to 4. | Jean-Marc |
| 2026-12-07 | Backend: 3.5 Runtime flows drafted. | Jean-Marc |
| 2026-12-08 | Backend: 3.6 HTTP API drafted. | Jean-Marc |
| 2026-12-08 | Backend: 3.8 Configuration and deployment drafted. | Jean-Marc |
