# Architecture

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-08 |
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
| 3 | [Backend](backend/README.md) | The developer's guide to the server: principles, glossary, tech stack, project structure, layers, components, class diagrams, services, workflow engine, sequence diagrams, background work, HTTP API, security, deployment, testing | In progress: 3.1 to 3.8 drafted |
| 4 | [Frontend](frontend/README.md) | The web and mobile clients, and the generated API client | In progress: 4.1 drafted |

## Reading order

1. [Use cases](use-cases/README.md): what each actor can do, and what the system does on its own.
2. [Data model](data-model/README.md): what is stored, and the rules the data follows.
3. [Backend](backend/README.md): how the server is built.
4. [Frontend](frontend/README.md): what the clients show, and how they are built.
5. The [decisions](../decisions/) the chapters link to, when a choice needs its reasons.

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
| 2026-12-08 | The former flows, interfaces and workflow engine pages are deleted: the backend chapter replaces them. | Jean-Marc |
| 2026-12-08 | Backend: 3.7 Security drafted. | Jean-Marc |
| 2026-12-08 | Frontend: chapter started, 4.1 Screens drafted. | Jean-Marc |
