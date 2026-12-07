# AREA documentation

This folder is the developer documentation for AREA, a suite that connects online services through workflows. It is an Epitech team project.

## Where to start

Read in this order if you are new to the project:

1. [Architecture](architecture/README.md): the chapters of the architecture, and where to start.
2. [Requirements](requirements/README.md): what AREA must do, what limits our choices, and where each requirement is covered.
3. [Flows](architecture/flows.md): how a workflow is saved and run, and what happens when access is revoked.
4. [Data model](architecture/data-model/README.md): the data dictionary, business rules, MCD and MLD.
5. [Backend](architecture/backend/README.md): how the server is built.
6. [Decisions](decisions/): why things are the way they are.

## Contents

| Page | What it covers |
| --- | --- |
| [requirements/README.md](requirements/README.md) | Entry page of the requirements: reading order and identifiers |
| [requirements/constraints.md](requirements/constraints.md) | What limits the technology choices, with a source for each constraint |
| [requirements/coverage.md](requirements/coverage.md) | Where each requirement is covered |
| [requirements/features.md](requirements/features.md) | Selected additional features, their learning rationale, and acceptance criteria |
| [architecture/README.md](architecture/README.md) | Entry page of the architecture: chapters, reading order, and the pages being replaced |
| [architecture/overview.md](architecture/overview.md) | Goals, non-goals, glossary, layers, components, dependency rules, repository layout |
| [architecture/use-cases/](architecture/use-cases/README.md) | Actors and use cases, with n8n as the reference product |
| [architecture/data-model/](architecture/data-model/README.md) | Data model (MERISE): data dictionary, business rules, MCD and MLD |
| [architecture/backend/](architecture/backend/README.md) | Backend: the developer's guide to the server |
| [architecture/flows.md](architecture/flows.md) | Saving a workflow, running it, revoked access |
| [architecture/workflow-engine.md](architecture/workflow-engine.md) | Workflow model, run outcomes and procedure, data between nodes, triggers, and open points |
| [architecture/interfaces.md](architecture/interfaces.md) | Functions exposed between modules: services, hooks, engine, nodes (proposed) |
| [decisions/](decisions/) | Architecture decision records |
| [selection/README.md](selection/README.md) | How technologies are chosen: criteria, studies (with their spikes and benchmarks) and scoring, with the status of each layer |
| [services/README.md](services/README.md) | How to add a service: module, hook, tests, registry, and service page, with a code example |
| [development/testing.md](development/testing.md) | How unit tests are written and run: table-driven tests, fake services, and the tools |
| [development/ci.md](development/ci.md) | CI and release workflows: what each job checks, how to release, and the one-time setup |
| [development/benchmarks.md](development/benchmarks.md) | Performance benchmark results: date, machine, command, and number |
| [planning/project-management.md](planning/project-management.md) | Scrum roles, meetings, milestones, and the board |
| [planning/roadmap.md](planning/roadmap.md) | Plan from the Plan milestone to delivery: phases, tasks, owners, baseline and bonus, risks |
| [planning/poc-evidence.md](planning/poc-evidence.md) | Checks for each proof of concept behind the technology choices, with owners and where results go |
| [planning/architecture-questions.md](planning/architecture-questions.md) | The architecture question each member investigates |
| [planning/questions/](planning/questions/) | One brief per architecture question: options, recommendation, and evidence |
| [../HOWTOCONTRIBUTE.md](../HOWTOCONTRIBUTE.md) | How to set up the project, add a service, and open a pull request |

Not written yet: pages for each service.

## Conventions

- All documentation is in English.
- Each folder in `docs/` has a `README.md`, so that opening the folder always shows a page.
- Diagrams are [Mermaid](https://mermaid.js.org/) blocks, so they render on GitHub and are reviewed like code.
- Each architectural decision has an ADR in [decisions/](decisions/). An ADR states its status, context, decision, alternatives considered, and consequences.
- When the code and a page disagree, fix whichever is wrong in the same pull request.
