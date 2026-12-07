# Workflow engine

The workflow engine runs a workflow when its trigger fires. It runs on the server only. It checks access, walks the nodes in order, and passes data from one node to the next.

Status labels used on this page:

- **Decided:** required by the subject, or agreed by the team. Every rule on this page is decided.
- **Optional:** an idea from the team's notes. Not required by the subject, not selected.

## Responsibilities

| Responsibility | Status |
| --- | --- |
| Run workflows on the server only, never in a client | Decided |
| Never run drafts | Decided |
| Run several workflows concurrently | Decided |
| Stop before a reaction when access to its service has been revoked | Decided |
| Stop the run at the first failed node, and show a warning in the app | Decided |
| Pass data between nodes through declared keys | Decided |

## Position in the architecture

The engine is in layer 4, Execution. Hooks and the time block call it. It uses the domain's workflow model, the service adapters to run reactions, and the store for workflows, connections, processed events, and execution records. The interfaces are in [interfaces](interfaces.md#workflow-engine).

## Workflow model

A workflow has three kinds of node.

| Kind | Count | Successors | Status |
| --- | --- | --- | --- |
| Trigger | Exactly one, always the first node | One | Decided |
| Reaction | Any number in the chain. The minimum is one | One, or none at the end of a branch | Decided |
| Condition | Zero or one | Two branches: the `if` and the `else`. `else if` is a bonus. | Decided |

Structural rules, checked when the workflow is saved:

1. The normal chain is linear.
2. A condition has two successors: the `if` and the `else`. `else if` is a bonus.
3. A workflow has at most one condition. Conditions never nest.
4. A branch ends the workflow. Branches never merge.
5. A workflow without a condition is valid. So is a workflow with a single reaction.
6. The data model does not cap the number of reactions. The final demo must show a workflow with at least four.
7. A branch with no reaction (an empty branch) is valid. Nothing at the tip of a branch means the workflow ends there. **Decided.**

### Example: a linear workflow

A new mail arrives in Gmail. The engine sends a Discord message whose content includes the mail's subject, written as `{{ trigger.subject }}`.

### Example: a condition

A mail arrives. The condition checks whether its subject contains "invoice". If yes, a Discord message is sent. If no, the branch is empty and the workflow ends (rule 7). The condition is set in the editor as a field, an operator, and a value.

## Run outcomes

| Outcome | When | Status |
| --- | --- | --- |
| Failed | A node returns an error. The run stops at that node | Decided |
| Stopped | Access to a service was revoked before a reaction needed it. The reaction does not run | Decided |

A run that reaches the end of a branch has finished. Branches end the workflow (rule 4).

A run has one of five statuses: Queued, Running, Succeeded, Failed, or Stopped. A queued run waits for the run before it on the same workflow. **Decided.**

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
- The warning is shown live while the app is open. If the app is closed, it is shown at the next login. **Decided.**

## Access

| Check | Status |
| --- | --- |
| Every service the workflow uses is checked before the run starts | Decided |
| Access is revoked when the token refresh fails with `invalid_grant` | Decided |
| A token refresh that fails for another reason (network error, provider outage) does not revoke access. The run fails with a warning, as a reaction error does, and is not retried. | Decided |
| The user is asked to reconnect a service whose access was revoked | Decided |
| The reconnect notice is shown like the warnings: live while the app is open, otherwise at the next login | Decided |

## Data between nodes

- The trigger's values are available under `trigger`, as in `{{ trigger.subject }}`. **Decided.**
- Each node type declares the keys it may publish. **Decided.**
- A reference must name a node that comes before it on the path, and a key that node declares. References to other keys are rejected when the workflow is saved. **Decided.**
- Branches never merge, so a node cannot reference a node from another branch. **Decided.**
- References are written as `{{ node.key }}` inside text fields. **Decided.**
- Substitution replaces text only. It never evaluates code. **Decided.**
- A referenced value that is missing at runtime fails the run. The failure names the missing key. **Decided.**

## Triggers

### Event triggers

- A hook calls the engine with a new event. An event already processed for a workflow does not start it again. **Decided.**
- Polled services are checked every 60 seconds. Gmail watches are renewed by a daily check. **Decided.**

### Time block

- Units are minutes, hours, days, months, and years. **Decided.**
- Values are integers only. **Decided.**
- Months and years follow the calendar, not fixed lengths. **Decided.**
- A run that was due while the server was down is skipped, not run on restart. **Decided.**
- The schedule is stored as a unit and an integer in the workflow document. The server computes the next run with calendar arithmetic. **Decided.**
- The next run time is stored in the database. A run missed while the server was down is skipped by moving to the next future time. **Decided.**

## Condition node

- A condition has an `if` branch and an `else` branch. `else if` is a bonus. **Decided.**
- A condition is a field, an operator, and a value, set in the editor. No typed syntax. **Decided.**
- The operators for text are: is, is not, contains, does not contain, starts with, ends with, is empty, and is not empty. **Decided.**
- An empty branch is valid and ends the workflow (rule 7). **Decided.**

## Concurrency

- The server runs multiple workflows concurrently. **Decided.**
- One workflow receiving two events at the same time queues the runs. The second run waits for the first. **Decided.**
- Each reaction's service call has a fixed timeout of 30 seconds. A call that takes longer fails the run. **Decided.**

## Errors

| Error | Raised by | Effect |
| --- | --- | --- |
| `ErrInvalidWorkflow` | Validation on save | The workflow is not stored, and the editor shows the invalid node |
| Missing required field | Validation on save | The workflow is saved as a draft |
| `ErrRevoked` | Access check | The run is Stopped |
| Reaction error | Service call | The run fails, and the warning is shown |

## Execution records

Each run has an execution record, which the admin area links to (ENG-ADMIN). It stores the workflow, the start and end times, the status, the failed node, the error text, and the time the user saw the outcome. Records are deleted 90 days after they end, as [data model](data-model/business-rules.md#rg28) describes. **Decided.**

## Testing

Unit and functional tests cover the success and failure paths of the engine, as the subject requires. **Decided.**

## Optional features

These are ideas from the team's notes, marked in blue. They are not part of the base workflow above and are not selected. Adopting one changes the structural rule it names.

| Feature | Idea | Rule it changes |
| --- | --- | --- |
| Nested conditions | An `if` inside a branch of another `if` | Rule 3 |
| Combined conditions | Several conditions joined by a logical operator, drawn as `O` in the notes (most likely OR) | Rule 3 |
