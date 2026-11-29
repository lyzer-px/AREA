# Architecture

This document describes the layers of AREA and the path a workflow takes at runtime. The diagrams use Mermaid and render on GitHub.

## Layers

```mermaid
flowchart BT
    L1["<b>1. Persistence</b><br/>PostgreSQL, repositories"]
    L2["<b>2. Integration</b><br/>Service adapters, OAuth 2.0, webhooks, polling"]
    L3["<b>3. Execution</b><br/>Workflow engine, hooks"]
    L4["<b>4. Domain</b><br/>Workflow model, validation rules"]
    L5["<b>5. Application</b><br/>Use cases"]
    L6["<b>6. HTTP API</b><br/>Routes, authentication, OpenAPI"]
    L7["<b>7. API client</b><br/>Calls to the server API"]
    L8["<b>8. Presentation</b><br/>Pages, workflow editor"]
    L1 ~~~ L2 ~~~ L3 ~~~ L4 ~~~ L5 ~~~ L6 ~~~ L7 ~~~ L8
```

Each layer uses only the layers below it. Lower layers never import upper ones. Cross-cutting concerns (configuration and secrets, logging, health checks) are used by all layers.

| # | Layer | Responsibility | Where it lives |
|---|---|---|---|
| 1 | Persistence | Read and write PostgreSQL | `server/internal/store/`, `server/migrations/` |
| 2 | Integration | Talk to external services | `server/internal/services/` |
| 3 | Execution | Detect events and run workflows | `server/internal/engine/`, `server/internal/hooks/` |
| 4 | Domain | Workflow rules, checked on save | To decide |
| 5 | Application | Use cases for users | To decide |
| 6 | HTTP API | Routes, authentication, OpenAPI | `server/cmd/server/`, `server/internal/auth/`, rest to decide |
| 7 | API client | Calls to the server | `web/`, `mobile/` |
| 8 | Presentation | Screens and the workflow editor | `web/`, `mobile/` |

## Runtime flow

A hook detects an Action, the engine runs the workflow, and an adapter performs each REAction.

```mermaid
sequenceDiagram
    participant Ext as External service
    participant Hook as Hook
    participant Eng as Workflow engine
    participant Repo as Repository
    participant Adp as Service adapter

    Ext->>Hook: Event (webhook or poll)
    Hook->>Repo: Is this event already processed?
    Repo-->>Hook: No
    Hook->>Repo: Mark event as processed
    Hook->>Eng: Start workflow run
    Eng->>Repo: Load workflow
    Repo-->>Eng: Workflow JSON
    Eng->>Adp: Run each REAction in order
    Adp->>Ext: API call
    Ext-->>Adp: Response
    Adp-->>Eng: Result
```

If a REAction fails, the run stops and the app shows a warning to the user.
