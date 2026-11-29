# Workflow engine

The workflow engine runs a workflow when its trigger fires. It runs on the server only. It checks access, walks the nodes in order, and passes data from one node to the next.

Status labels used on this page:

- **Decided:** required by the subject, or agreed by the team.
- **Open:** not decided yet.

## Responsibilities

| Responsibility | Status |
| --- | --- |
| Run workflows on the server only, never in a client | Decided |
| Never run drafts | Decided |
| Stop before a reaction when access to its service has been revoked | Decided |
| Stop the run at the first failed node, and show a warning in the app | Decided |
| Pass data between nodes through declared keys | Decided |

## Position in the architecture

The engine is in layer 3, Execution. Hooks and the time block call it. It uses the domain for validation, the service adapters to run reactions, and the store for workflows, connections, processed events, and execution records. The interfaces are in [interfaces](interfaces.md#workflow-engine).

## Workflow model

A workflow has three kinds of node.

| Kind | Count | Successors | Status |
| --- | --- | --- | --- |
| Trigger | Exactly one, always the first node | One | Decided |
| Reaction | Any number in the chain. The minimum is one | One, or none at the end of a branch | Decided |
| Condition | Zero or one | Two, one per branch | Decided |

Structural rules, checked when the workflow is saved:

1. The normal chain is linear.
2. A condition has exactly two successors.
3. A workflow has at most one condition. Conditions never nest.
4. A branch ends the workflow. Branches never merge.
5. A workflow without a condition is valid. So is a workflow with a single reaction.
6. The data model does not cap the number of reactions. The final demo must show a workflow with at least four.
7. A branch with no reaction (an empty branch) is valid or invalid. This is **Open**.

### Example: a linear workflow

A new mail arrives in Gmail. The engine sends a Discord message whose content includes the mail's subject, written as `{{ trigger.subject }}`.

### Example: a condition

A mail arrives. The condition checks whether its subject contains "invoice". If yes, a Discord message is sent. If no, the workflow ends. The condition's syntax is **Open**.

## Run outcomes

| Outcome | When | Status |
| --- | --- | --- |
| Failed | A node returns an error. The run stops at that node | Decided |
| Stopped | Access to a service was revoked before a reaction needed it. The reaction does not run | Decided |

A run that reaches the end of a branch has finished. Branches end the workflow (rule 4).

## Run procedure

1. A trigger fires: a hook delivers a new event, or the time block fires.
2. The workflow is loaded. A draft does not run.
3. Every service the workflow uses is checked for access. If one is revoked, the run is Stopped before any reaction runs.
4. The engine walks the chain from the trigger, one node at a time. A reaction substitutes its references, then calls its service. A condition follows one branch.
5. A failed node stops the run, and the warning is shown in the app.
6. A run ends at the end of its branch.

### On failure

- The app shows the warning in the middle of the user's screen. Email is not used.
- Failed runs are not retried. Retries (ENG-RETRY) were not selected.
- When the user sees the warning is **Open**: at the next login, or live while the app is open.

## Access

| Check | Status |
| --- | --- |
| Every service the workflow uses is checked before the run starts | Decided |
| The user is asked to reconnect a service whose access was revoked | Decided |
| When the reconnect notice is shown | Open |

## Data between nodes

- The trigger's values are available under `trigger`, as in `{{ trigger.subject }}`. **Decided.**
- Each node type declares the keys it may publish. **Decided.**
- A reference must name a node that comes before it on the path, and a key that node declares. References to other keys are rejected when the workflow is saved. **Decided.**
- Branches never merge, so a node cannot reference a node from another branch. **Decided.**
- References are written as `{{ node.key }}` inside text fields. **Decided.**
- Substitution replaces text only. It never evaluates code. **Decided.**
- A referenced value that is missing at runtime is **Open**. The options are to fail the run and name the missing key, or to substitute an empty string.

## Triggers

### Event triggers

- A hook calls the engine with a new event. An event already processed for a workflow does not start it again. **Decided.**

### Time block

- Units are minutes, hours, days, months, and years. **Decided.**
- Values are integers only. **Decided.**
- Months and years follow the calendar, not fixed lengths. **Decided.**
- A run that was due while the server was down is skipped, not run on restart. **Decided.**
- How the schedule is stored and computed is **Open**.
- Whether the next run time is stored is **Open**.

## Condition node

- The two successors are the two branches. **Decided.**
- The condition's syntax is **Open**.
- Whether an empty branch is valid is **Open** (rule 7).

## Concurrency

- One workflow receiving two events at the same time is **Open**. The options are to queue the runs, or to run them in parallel.
- A timeout for one reaction is **Open**.

## Errors

| Error | Raised by | Effect |
| --- | --- | --- |
| `ErrInvalidWorkflow` | Validation on save | The workflow is not stored, and the editor shows the invalid node |
| Missing required field | Validation on save | The workflow is saved as a draft |
| `ErrRevoked` | Access check | The run is Stopped |
| Reaction error | Service call | The run fails, and the warning is shown |

## Execution records

Each run has an execution record, which the admin area links to (ENG-ADMIN). **Decided.**

## Testing

Unit and functional tests cover the success and failure paths of the engine, as the subject requires. **Decided.**

## Open points

- Empty branch: valid or invalid.
- Condition syntax.
- Behaviour when a referenced value is missing at runtime.
- When the warning is shown: at next login, or live.
- How the time block schedule is stored and computed.
- Whether the next run time is stored.
- Concurrency when one workflow receives two events at once.
- Timeout for one reaction.
