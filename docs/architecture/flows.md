# Flows

Three flows cross the layers: saving a workflow, running it, and handling revoked access. Each diagram names the layers it touches.

## Saving a workflow

The web builder sends the workflow as JSON. The server checks it before storing it. Incomplete workflows are stored as drafts that cannot run.

```mermaid
sequenceDiagram
    autonumber
    participant Web as Web builder
    participant API as HTTP API
    participant Dom as Domain
    participant Repo as Repository
    Web->>API: Save workflow (JSON)
    API->>Dom: Check structure and references
    alt Valid
        Dom-->>API: OK
        API->>Repo: Store workflow
        API-->>Web: Saved
    else Required field missing
        Dom-->>API: Incomplete
        API->>Repo: Store as draft
        API-->>Web: Saved as draft, cannot run
    else Invalid structure
        Dom-->>API: Error with the invalid node
        API-->>Web: Rejected, link shown in red
    end
```

The editor blocks invalid links while the user draws them. The server repeats the check, because the API can be called without the editor.

## Running a workflow

A hook detects an Action, the engine runs the workflow, and an adapter performs each REAction. No client needs to be open.

```mermaid
sequenceDiagram
    autonumber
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

- If a REAction fails, the run stops and the app shows a warning to the user. No email is sent.
- If an event arrives twice, `processed_events` stops the second run.
- How the warning reaches the user (at next login or live) is still open.

## Revoked access

Before a run, the engine checks the delegated credentials of the service. If the user has revoked access, the workflow stops before any REAction runs, and the user is asked to reconnect the service.

```mermaid
sequenceDiagram
    autonumber
    participant Hook as Hook
    participant Eng as Workflow engine
    participant Repo as Repository
    participant App as Web or mobile app

    Hook->>Eng: Start workflow run
    Eng->>Repo: Load subscription for the service
    Repo-->>Eng: Status revoked
    Eng->>Repo: Mark workflow as needing reconnection
    Eng-->>Hook: Run stopped, no REAction executed
    App->>Repo: Load workflows
    Repo-->>App: Workflow shows "Reconnect service"
```
