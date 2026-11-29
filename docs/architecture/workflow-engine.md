# Workflow engine

The workflow engine runs a workflow when its trigger fires. It runs on the server only. It checks access, walks the nodes in order, passes data from one node to the next, and records the outcome.

Status labels used on this page:

- **Decided:** required by the subject, or agreed by the team.
- **Proposed:** our design, to validate.
- **Open:** not decided yet.

## Responsibilities

| Responsibility | Status |
| --- | --- |
| Run workflows on the server only, never in a client | Decided |
| Run only enabled workflows. Drafts never run | Decided (drafts), Proposed (disabled) |
| Stop before a reaction when access to its service has been revoked | Decided |
| Stop the run at the first failed node, and show a warning in the app | Decided |
| Pass data between nodes through declared keys | Decided |
| Record each run and the outcome of each node | Proposed |

## Position in the architecture

The engine is in layer 3, Execution. Hooks and the time block call it. It uses the domain for validation, the service adapters to run reactions, and the store for workflows, connections, processed events, and execution records. The interfaces are in [interfaces](interfaces.md#workflow-engine).

## Workflow model

A workflow has three kinds of node.

| Kind | Count | Successors | Status |
| --- | --- | --- | --- |
| Trigger | Exactly one, always the first node | One | Decided |
| Reaction | Any number in the chain. The minimum is one | One, or none at the end of a branch | Decided |
| Condition | Zero or one | Two, one per branch | Decided |

Structural rules:

1. The normal chain is linear.
2. A condition has exactly two successors.
3. A workflow has at most one condition. Conditions never nest.
4. A branch ends the workflow. Branches never merge.
5. A workflow without a condition is valid. So is a workflow with a single reaction.
6. The data model does not cap the number of reactions. The final demo must show a workflow with at least four.
7. A branch with no reaction (an empty branch) is valid or invalid. This is **Open**. The group must decide and document it.

Each rule is checked when the workflow is saved.

### Example: a linear workflow

```json
{
  "id": "wf_example",
  "name": "New mail to Discord",
  "status": "enabled",
  "nodes": [
    {
      "id": "trigger",
      "kind": "trigger",
      "service": "gmail",
      "name": "new_mail",
      "inputs": {},
      "next": ["send"]
    },
    {
      "id": "send",
      "kind": "reaction",
      "service": "discord",
      "name": "send_message",
      "inputs": {
        "content": "New mail: {{ trigger.subject }}"
      },
      "next": []
    }
  ]
}
```

The JSON layout is **Proposed**. Its versioning is an open question in [architecture questions](../planning/architecture-questions.md).

### Example: a condition

A mail arrives. The condition checks whether its subject contains "invoice". If yes, a Discord message is sent. If no, the workflow ends. The condition's syntax is **Open** (see [Condition node](#condition-node)).

## Run states

```mermaid
stateDiagram-v2
    [*] --> Running: trigger fires
    Running --> Succeeded: every node on the path completed
    Running --> Failed: a node returned an error
    Running --> Stopped: access revoked
    Succeeded --> [*]
    Failed --> [*]
    Stopped --> [*]
```

| State | Meaning | Status |
| --- | --- | --- |
| Running | The run started, and nodes are executing | Proposed |
| Succeeded | Every node on the chosen path completed | Proposed |
| Failed | A node returned an error, and the run stopped there | Decided (stop), Proposed (name) |
| Stopped | Access was revoked before a reaction that needed it. No service was called for that reaction | Decided |

## Run procedure

```mermaid
flowchart TD
    A([Trigger fires]) --> B[Load workflow]
    B --> C{Enabled?}
    C -- no --> X([Not run])
    C -- yes --> D[Resolve connections]
    D -- revoked --> S([Stopped])
    D -- ok --> E[Take next node]
    E --> F{Node kind}
    F -- reaction --> G[Substitute references]
    G --> H[Check connection, then call the service]
    H -- error --> FA([Failed])
    H -- ok --> I[Store published values]
    F -- condition --> J[Evaluate, pick one branch]
    I --> L{More nodes?}
    J --> L
    L -- yes --> E
    L -- no --> OK([Succeeded])
```

Steps:

1. **Start.** A trigger fires: a hook delivers a new event, or the time block fires. A new run starts in state Running. Each run has its own data context.
2. **Load.** The workflow is loaded in one query. If it is a draft or disabled, the run does not start.
3. **Resolve connections.** Every service the workflow uses gets a connection. If one has been revoked, the run is Stopped before any reaction runs.
4. **Walk the chain.** The engine takes the next node. For a reaction, it substitutes references, checks the connection again, calls the service through its adapter, and stores the published values. For a condition, it evaluates the condition and follows one branch.
5. **Finish.** The run is Succeeded when it reaches the end of a branch or the last node.
6. **Record.** The run and the outcome of each node are written to the execution records (**Proposed**).

### On failure

When a node fails, the run stops at that node. The engine records the node and the error. The app shows a warning in the middle of the user's screen. Email is not used.

Failed runs are not retried. Retries (ENG-RETRY) were not selected, so stopping on failure stays.

When the user sees the warning is **Open**: at the next login, or live while the app is open.

## Access checks

| Check | When | Status |
| --- | --- | --- |
| Connection resolved for every service | Before the run starts | Decided |
| Connection checked again | Before each reaction | Proposed |
| Workflow flagged as needing reconnection | When access was revoked | Decided |
| Notice shown to the user | At next login or live | Open |

The second check matters because a user can revoke access while a run is in progress.

## Data between nodes

- **Run context.** Each run keeps a map from node ID to the values that node published. The trigger's values are available under `trigger`, as in `{{ trigger.subject }}` (**Decided**).
- **Declared keys.** Each node type declares the keys it may publish, for example `subject` and `from` for a new mail (**Decided**).
- **Checked on save.** A reference must name a node that comes before it on the path, and a key that node declares. References to other keys are rejected when the workflow is saved (**Decided**). Because branches never merge, a node cannot reference a node from another branch.
- **Reference syntax.** References are written as `{{ node.key }}` inside text fields (**Decided**).
- **Substitution.** Substitution replaces text only. It never evaluates code (**Decided**).
- **Missing value at runtime.** This is **Open**. The options are:
  - Fail the run and name the missing key. **Proposed**, because it stops a wrong message from being sent.
  - Substitute an empty string and continue.

## Triggers

### Event triggers

A hook calls the engine with a new event. Before the run starts, the event is checked against `processed_events`, so the same event never starts the same workflow twice (**Decided**).

### Time block

- Units are minutes, hours, days, months, and years. Values are integers only (**Decided**).
- Months and years follow the calendar, not fixed lengths (**Decided**).
- A run that was due while the server was down is skipped. It is not run on restart (**Decided**).
- How the schedule is stored and computed is **Open**. The options are one timer per workflow, or one loop that checks which workflows are due.
- Whether the next run time is stored is **Open**.

## Condition node

- The two successors are the two branches (**Decided**).
- The condition is evaluated against the run context (**Proposed**).
- The condition's syntax is **Open**. The proposed option is a comparison of one value against a constant, using equals, contains, or greater than. A full expression language is more work and is not proposed.

## Concurrency

- Different workflows may run at the same time (**Proposed**).
- One workflow receiving two events at the same time: **Open**. The options are to queue the runs, or to run them in parallel.
- Timeout for one reaction: **Open**.

## Errors

| Error | Raised by | Effect |
| --- | --- | --- |
| `ErrInvalidWorkflow` | Validation on save | The workflow is not stored, and the editor shows the invalid node |
| Missing required field | Validation on save | The workflow is saved as a draft |
| `ErrRevoked` | Connection resolution | The run is Stopped |
| Reaction error | Service adapter | The run is Failed, and the warning is shown |

## Execution records

Each run is stored in `executions`. This table is **Proposed** and is planned in [persistence](persistence.md#tables).

- Run: ID, workflow ID, trigger event ID, start time, end time, state, failed node, error.
- Node outcome: node ID, state, duration.

The records are shown in the app, and the admin panel links to them (ENG-ADMIN).

## Testing the engine

The engine is tested without the network. Tests use fake adapters and an in-memory store.

- **Validation:** one test per structural rule, and one per data reference rule.
- **Run:** a linear chain succeeds, a failing node stops the run, a revoked connection stops the run before any reaction, and a condition follows the right branch.
- **Substitution:** references are replaced, and text that looks like code is left as text.
- **Idempotency:** the same event processed twice starts one run.
- **Time block:** a missed run is skipped, months and years follow the calendar, and only integers are accepted.

## Open points

- Empty branch: valid or invalid.
- Condition syntax.
- Behaviour when a referenced value is missing at runtime.
- Where the warning is shown: next login or live.
- How the time block schedule is computed and stored.
- Whether the next run time is stored.
- Concurrency for one workflow receiving two events.
- Timeout for one reaction.
