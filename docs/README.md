# AREA documentation

This folder is the developer documentation for AREA, a suite that connects online services through workflows. It is an Epitech team project.

## Where to start

Read in this order if you are new to the project:

1. [Architecture overview](architecture/overview.md): goals, layers, components, and dependency rules.
2. [Requirements](architecture/requirements.md): what the subject asks for, and where each requirement is covered.
3. [Flows](architecture/flows.md): how a workflow is saved and run, and what happens when access is revoked.
4. [Persistence](architecture/persistence.md): the database tables.
5. [Decisions](decisions/): why things are the way they are.

## Contents

| Page | What it covers |
| --- | --- |
| [architecture/overview.md](architecture/overview.md) | Goals, non-goals, glossary, layers, components, dependency rules, repository layout |
| [architecture/requirements.md](architecture/requirements.md) | Subject requirements, where each one is covered, and the gaps |
| [architecture/flows.md](architecture/flows.md) | Saving a workflow, running it, revoked access |
| [architecture/workflow-engine.md](architecture/workflow-engine.md) | Workflow model, run outcomes and procedure, data between nodes, triggers, and open points |
| [architecture/interfaces.md](architecture/interfaces.md) | Functions exposed between modules: services, hooks, engine, nodes (proposed) |
| [architecture/persistence.md](architecture/persistence.md) | Database tables and their purpose |
| [decisions/](decisions/) | Architecture decision records |
| [study/](study/) | Technology selection: front-end, back-end, and persistence |
| [planning/features.md](planning/features.md) | Selected additional features, their learning rationale, and acceptance criteria |
| [planning/architecture-questions.md](planning/architecture-questions.md) | The architecture question each member investigates |
| [../HOWTOCONTRIBUTE.md](../HOWTOCONTRIBUTE.md) | How to set up the project, add a service, and open a pull request |

Not written yet: pages for each service and the development handbook.

## Conventions

- All documentation is in English.
- Diagrams are [Mermaid](https://mermaid.js.org/) blocks, so they render on GitHub and are reviewed like code.
- Each architectural decision has an ADR in [decisions/](decisions/). An ADR states its status, context, decision, alternatives considered, and consequences.
- When the code and a page disagree, fix whichever is wrong in the same pull request.
