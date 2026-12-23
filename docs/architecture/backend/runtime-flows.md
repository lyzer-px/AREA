# 3.5 Runtime flows

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Chapter** | [3. Backend](README.md) |

## Purpose

[3.4 Class model](class-model.md) shows what the server is made of. This page shows what it **does** while it runs, with the same class names:

- **States**: the states a workflow, a subscription, a run and a step go through.
- **Activities**: the decisions inside one piece of work, such as an event becoming a run.
- **Sequences**: who calls whom, in which order, for the flows that cross several components or reach an external service.

Each flow links to the use case it carries out. The use case says *what* must happen; this page says *how* the server does it.

| Flow | Diagram | Use cases |
|---|---|---|
| [Lifecycle of a workflow](#lifecycle-of-a-workflow) | State | [UC-W3](../use-cases/uc-w3-save-workflow.md), [W6](../use-cases/uc-w6-enable-disable-workflow.md), [X4](../use-cases/uc-x4-mark-revoked.md) |
| [Lifecycle of a subscription](#lifecycle-of-a-subscription) | State | [UC-S2](../use-cases/uc-s2-connect-service.md) to [S4](../use-cases/uc-s4-reconnect-service.md), [X4](../use-cases/uc-x4-mark-revoked.md) |
| [Lifecycle of a run and its steps](#lifecycle-of-a-run-and-its-steps) | State | [UC-X2](../use-cases/uc-x2-run-workflow.md) |
| [Saving a workflow](#saving-a-workflow) | Activity | [UC-W3](../use-cases/uc-w3-save-workflow.md), [W4](../use-cases/uc-w4-edit-workflow.md) |
| [Enabling a workflow](#enabling-a-workflow) | Sequence | [UC-W6](../use-cases/uc-w6-enable-disable-workflow.md) |
| [Detecting an Action](#detecting-an-action) | Sequence | [UC-X1](../use-cases/uc-x1-detect-action.md) |
| [Running a workflow by hand](#running-a-workflow-by-hand) | Sequence | [UC-W11](../use-cases/uc-w11-run-now.md) |
| [From an event to a finished run](#from-an-event-to-a-finished-run) | Activity | [UC-X1](../use-cases/uc-x1-detect-action.md), [X2](../use-cases/uc-x2-run-workflow.md), [W2](../use-cases/uc-w2-map-data.md) |
| [Tokens during a run](#tokens-during-a-run) | Sequence | [UC-X3](../use-cases/uc-x3-refresh-token.md), [X4](../use-cases/uc-x4-mark-revoked.md) |
| [Signing in](#signing-in) | Sequence, activity | [UC-A3](../use-cases/uc-a3-sign-in-local.md), [A4](../use-cases/uc-a4-sign-in-google.md), [A11](../use-cases/uc-a11-sign-in-passkey.md) |
| [Connecting and disconnecting a service](#connecting-and-disconnecting-a-service) | Sequence, activity | [UC-S2](../use-cases/uc-s2-connect-service.md), [S3](../use-cases/uc-s3-disconnect-service.md), [S4](../use-cases/uc-s4-reconnect-service.md) |
| [Background work](#background-work) | Table, activity | [UC-X1](../use-cases/uc-x1-detect-action.md), [X3](../use-cases/uc-x3-refresh-token.md), retention rules |
| [Stopping the server](#stopping-the-server) | Activity | |

## Lifecycle of a workflow

A workflow has two separate values ([UC-W3](../use-cases/uc-w3-save-workflow.md#statuses)):

- `Status`, set by the server at every save: `complete`, `draft` or `invalid`;
- `Enabled`, the user's switch, possible only when the status is `complete` ([RG21](../data-model/business-rules.md#rg21)).

**Paused** is not stored. A workflow is paused when it is enabled and `complete`, but something outside it blocks it: a revoked subscription, a service disabled by an admin, or a disabled account ([RG22](../data-model/business-rules.md#rg22)). Because it is computed, removing the block is enough to make the workflow run again: nothing has to be "re-enabled".

```mermaid
stateDiagram-v2
    direction LR
    [*] --> Draft : saved, something missing
    [*] --> Invalid : saved, something wrong
    [*] --> Complete : saved, no problem

    state "Not enabled" as Off {
        Draft
        Invalid
        Complete
    }

    Draft --> Complete : saved with the missing items filled
    Invalid --> Complete : saved with the errors fixed
    Complete --> Draft : saved with something missing
    Complete --> Invalid : saved with something wrong

    Complete --> Watching : enabled (UC-W6)

    state "Enabled and complete" as On {
        Watching --> Paused : a service is revoked or disabled,<br/>or the account is disabled
        Paused --> Watching : reconnected, re-enabled by an admin
    }

    Watching --> Complete : disabled by the user
    Paused --> Complete : disabled by the user
    On --> Draft : saved with something missing,<br/>or its service disconnected (RG18)
    On --> Invalid : saved with something wrong (RG21)
    Off --> [*] : deleted
    On --> [*] : deleted
```

| State | Stored as | Trigger armed | Runs |
|---|---|---|---|
| Draft, Invalid | `status`, `enabled = false` | No | No |
| Complete, not enabled | `status = complete`, `enabled = false` | No | No |
| Watching | `status = complete`, `enabled = true` | Yes | Yes |
| Paused | As Watching. The block is in another table: `SUBSCRIPTIONS`, `SERVICES` or `USERS` | Yes, but events are dropped | No |

"Trigger armed" means a `TriggerState` exists, and a webhook is registered at the service where the Action needs one ([Enabling a workflow](#enabling-a-workflow)). A paused workflow stays armed: its events are dropped by `deliver`, and when the block goes, the trigger starts again **from now** ([UC-S4](../use-cases/uc-s4-reconnect-service.md), step 8).

## Lifecycle of a subscription

```mermaid
stateDiagram-v2
    direction LR
    [*] --> Active : connected (UC-S2)
    Active --> Active : token refreshed (UC-X3)
    Active --> Revoked : the service answers invalid_grant (UC-X4)
    Revoked --> Active : reconnected with the same account (UC-S4)
    Active --> [*] : disconnected (UC-S3),<br/>account banned or deleted
    Revoked --> [*] : disconnected (UC-S3),<br/>account banned or deleted
```

- **Revoked** keeps the row, so reconnecting replaces the tokens in place, and the workflows using it are paused rather than changed ([RG17](../data-model/business-rules.md#rg17)).
- **Disconnected** deletes the row. The workflows using it are disabled, and their next check makes them `draft`, with the service listed as missing ([RG18](../data-model/business-rules.md#rg18)).

## Lifecycle of a run and its steps

```mermaid
stateDiagram-v2
    direction LR
    [*] --> Queued : Engine.Submit
    Queued --> Running : a worker is free (at most 20)
    Running --> Stopped : a service is revoked,<br/>before any reaction
    Running --> Failed : a reaction fails,<br/>or a token refresh fails
    Running --> Partial : the end is reached,<br/>a continue_on_failure node failed
    Running --> Succeeded : the end is reached,<br/>every step succeeded
    Stopped --> [*]
    Failed --> [*]
    Partial --> [*]
    Succeeded --> [*]
```

| State | Stored | Notice ([RG29](../data-model/business-rules.md#rg29)) |
|---|---|---|
| Queued | No: the job waits in the engine's in-memory `Queue` | |
| Running | `RUNS` row with `outcome = running`, written when the run starts | |
| Succeeded | `outcome`, `finished_at` | None |
| Partial | Same | `run_partial` |
| Failed | Same, and the error on the failed step | `run_failed` |
| Stopped | Same, and `stop_reason` | `run_stopped` |

A run never goes back: once it ends, its record never changes ([RG26](../data-model/business-rules.md#rg26)), and a failed run is never retried ([UC-X2](../use-cases/uc-x2-run-workflow.md#concurrent-runs)).

Each step ends in one of three states:

```mermaid
stateDiagram-v2
    direction LR
    [*] --> Pending : the run starts
    Pending --> Succeeded : the node ran<br/>(a condition: a branch was chosen)
    Pending --> Failed : the REAction returned an error,<br/>or a required value is missing
    Pending --> NotRun : the run ended before it,<br/>or it is on the branch not taken
    Succeeded --> [*]
    Failed --> [*]
    NotRun --> [*]
```

`Pending` exists only in memory. Each `RUN_STEPS` row is written once, with its final outcome: as soon as the step ends, or as `not_run` when the run ends. For a condition, `Branch` records `then` or `else` ([UC-W9](../use-cases/uc-w9-view-run.md)).

The trigger's step is always at position 0. The steps that ran follow in the order they ended, then the `not_run` ones in the order of the definition. `RUNS` has no error column, so an error that is not a REAction's goes on a step:

| When | The run | Its steps |
|---|---|---|
| A subscription is revoked | `stopped`, `stop_reason = access_revoked` | The trigger `succeeded`, the others `not_run` |
| Another token error, such as a service not connected | `failed` | The first node of that service `failed`, with "Discord is not connected" or "the access to Discord could not be read"; the others `not_run` |
| `Stop` cancels the run | `failed` | The step in progress `failed`, with "the server stopped"; the others `not_run` |
| A panic in `Run` | As for a failed REAction | The step `failed`, with "the service failed unexpectedly". The worker goes on |
| `Run` takes more than 30 s | As for a failed REAction | The step `failed`, with "Discord did not answer within 30s" |

## Saving a workflow

`usecases.Workflows.Save` with `usecases.Checker` ([UC-W3](../use-cases/uc-w3-save-workflow.md)). Only an unreadable document is refused; every other problem is saved, with its status.

```mermaid
flowchart TD
    IN(("Save: create or change")) --> PARSE{"graph.Parse:<br/>readable JSON, known node types,<br/>right value types, size limit?"}
    PARSE -- No --> R422(("422, nothing stored"))
    PARSE -- Yes --> OWN{"New, or owned<br/>by this user?"}
    OWN -- No --> R404(("404"))
    OWN -- Yes --> STRUCT["Structure rules (graph):<br/>one trigger, no loop,<br/>branches never rejoin…"]
    STRUCT --> KEYS["Each key path names a key<br/>published by an earlier node.<br/>Each default is quoted text"]
    KEYS --> CAT["Each node exists in the catalogue.<br/>Required fields filled.<br/>Each service connected"]
    CAT --> ST{"Problems found?"}
    ST -- "Something wrong" --> INV["status = invalid,<br/>errors and missing listed"]
    ST -- "Only something missing" --> DRF["status = draft,<br/>missing listed"]
    ST -- None --> CMP["status = complete"]
    INV --> WAS{"Was it enabled?"}
    DRF --> WAS
    CMP --> TRG{"Enabled, and<br/>the trigger changed?"}
    WAS -- Yes --> OFF["enabled = false,<br/>Triggers.Disarm (RG21)"]
    WAS -- No --> SAVE
    OFF --> SAVE
    TRG -- Yes --> REARM["Triggers.Disarm, then Arm:<br/>the old state is dropped,<br/>the new trigger watches from now (RG24)"]
    TRG -- No --> SAVE
    REARM --> SAVE[("Save the workflow,<br/>in one transaction")]
    SAVE --> OUT(("200, with status,<br/>missing and errors"))
```

The checks run in order, but they do not stop at the first problem: the user gets every problem of the workflow in one answer. Only the structure check stops the rest, because the key paths cannot be checked on a broken graph.

## Enabling a workflow

[3.2](layers.md#how-a-request-crosses-the-server) shows the request crossing the layers. This is what happens behind `Workflows.Enable`: the trigger is **armed**. The external call (registering the webhook) happens before the transaction, never inside it ([3.2](layers.md#transactions)).

```mermaid
sequenceDiagram
    autonumber
    participant UC as usecases.Workflows
    participant T as triggers.Triggers
    participant C as usecases.Connections
    participant S as GitHub (WebhookSource)
    participant DB as PostgreSQL

    UC->>DB: Get the workflow, check RG21 and RG22
    UC->>T: Arm(workflow)
    alt webhook Action (GitHub)
        T->>C: Token(user, github)
        C-->>T: access token
        T->>S: Register(token, fields), the hook URL is /hooks/github
        S-->>T: hook id
    else push Action (Gmail, Calendar)
        Note over T: the watch belongs to the subscription,<br/>started at connection, nothing to register
    else polling Action (Spotify)
        Note over T: empty cursor, next check from the poll times.<br/>The first poll only sets the starting point
    else clock (time block)
        Note over T: next check = the next due time
    end
    T-->>UC: TriggerState
    UC->>DB: BEGIN, enabled = true, insert TRIGGER_STATES, COMMIT
    alt the transaction fails
        UC->>T: Disarm(workflow)
        T->>S: Unregister(token, hook id)
    end
```

Saving an enabled workflow whose trigger changed stores the new state in the same transaction as the workflow. Disconnecting a service disarms the workflows it switches off inside its transaction: a time block's `Disarm` only deletes its row.

`Disarm` does the opposite: it unregisters the webhook where there is one, and deletes the `TriggerState` ([RG24](../data-model/business-rules.md#rg24)). It is called when the workflow is disabled, deleted, or saved with another trigger. A failed `Unregister` is logged and ignored: the hook may still send deliveries, which find no `TriggerState` and are dropped.

## Detecting an Action

`triggers.Triggers` turns what comes from outside into `Event`s, then calls `deliver` for each workflow that watches it ([UC-X1](../use-cases/uc-x1-detect-action.md)). There are three ways in.

### A webhook or a push arrives

```mermaid
sequenceDiagram
    autonumber
    participant GH as GitHub
    participant H as handlers.Hooks
    participant T as triggers.Triggers
    participant SRC as services/github (WebhookSource)
    participant DB as PostgreSQL
    participant E as engine.Engine

    GH->>H: POST /hooks/github, X-Hub-Signature-256
    H->>T: Receive(github, request)
    T->>SRC: Parse(request)
    alt the signature is wrong
        SRC-->>T: error
        T-->>H: Unauthenticated
        H-->>GH: 401, nothing else done
    else the signature is right
        SRC-->>T: events, with their ids (X-GitHub-Delivery)
        T->>DB: TriggerStates with this hook id
        DB-->>T: workflows wf_7, wf_8
        loop each event, each workflow
            T->>T: deliver(workflow, event)
            Note over T,E: see "From an event to a finished run"
            T->>E: Submit(workflow, event)
        end
        T-->>H: done
        H-->>GH: 204, at once
    end
```

- The answer does not wait for the runs: `Submit` only puts a job in the queue. Services expect an answer within seconds, and retry otherwise.
- **Push** (Gmail, Calendar) takes the same route. The notification says only that something changed, so `Parse` calls the service's API to fetch what changed, then returns the events. The workflows are found by the subscription's `WatchID`, not by a hook id.

### A polling trigger is due

```mermaid
sequenceDiagram
    autonumber
    participant SCH as scheduler (every 15 s)
    participant T as triggers.Triggers
    participant C as usecases.Connections
    participant SP as services/spotify (Poller)
    participant DB as PostgreSQL

    SCH->>T: PollDue()
    T->>DB: TriggerStates with next_check_at before now
    DB-->>T: wf_9, cursor added_at 08:55
    T->>T: can wf_9 run? (RG22)
    alt paused: revoked, service or account disabled
        T->>DB: cursor emptied, next_check_at from the poll times
        Note over T: nothing is polled. After the block,<br/>the first poll starts from then (UC-S4, 8)
    else can run
        T->>C: Token(user, spotify)
        C-->>T: access token
        T->>SP: Poll(token, fields, cursor)
        alt the service answers
            SP-->>T: events, new cursor added_at 09:02
            loop each event
                T->>T: deliver(wf_9, event)
            end
            T->>DB: cursor = 09:02, next_check_at from the poll times
        else unreachable
            SP-->>T: error
            T->>DB: cursor unchanged, next_check_at as planned (UC-X1, 1c)
        end
    end
```

`Poll` with an empty cursor returns no event, only the current position. This is how a trigger starts **from now**, both when it is armed and after a pause.

Each workflow has its own `TriggerState`, so two workflows on the same playlist are polled separately, at their own poll times ([UC-X1](../use-cases/uc-x1-detect-action.md#poll-times)).

### A time block is due

`FireClocks` works like `PollDue`, without a service: for each due `TriggerState`, it builds one event whose id is the due time (`timeblock:wf_11:2026-12-07T07:00:00Z`), calls `deliver`, and stores the next due time. Using the due time as the id means a restart in the middle cannot fire the same block twice.

| Rule | Value |
|---|---|
| Units | Minutes, hours, days, months and years, with an integer value, such as "every 2 days" |
| Stored as | The unit and the value, in the trigger node of the workflow's graph. The next due time is in `TRIGGER_STATES` |
| Next due time | Calendar arithmetic in the trigger's time zone: "every month" from 31 January gives the last day of February, not 30 days later |
| Missed while the server was down | Skipped, not caught up: when a due time is more than one tick (15 s) late, `FireClocks` moves to the next due time in the future without firing |
| Anchor | The time the block was armed, kept in `TRIGGER_STATES.cursor`. Due times are the anchor plus whole intervals, so they never drift |
| Paused (RG22) | The due time passes without a run, and the next one is stored |
| Event id | `timeblock:<workflow id>:<due time in UTC>`, claimed in `PROCESSED_EVENTS`. The run's `event_id` stays null: a time block has no id at a service |

## Running a workflow by hand

The user clicks "Run now" ([UC-W11](../use-cases/uc-w11-run-now.md)). The run skips `deliver`: it is no event, so nothing is claimed in `PROCESSED_EVENTS` (RG25), and the trigger's next event still runs. The checks of RG22 that `deliver` makes are made before, as for an enable, except that the workflow may be off.

```mermaid
sequenceDiagram
    autonumber
    actor U as User (web)
    participant H as handlers (POST /workflows/{id}/run)
    participant W as usecases.Workflows
    participant R as usecases.Runnable
    participant T as triggers.Triggers
    participant E as engine.Engine

    U->>H: Run now
    H->>W: Run(user, id)
    W->>W: Get: another user's is not found (404)
    alt not complete
        W-->>H: 422 workflow_not_complete, the missing items and errors
    else complete
        W->>R: Usable(user, graph)
        alt a service disabled or revoked
            R-->>W: service_disabled, service_revoked
            W-->>H: 422
        else usable
            W->>T: RunNow(workflow)
            T->>T: the trigger's keys now (a time block: time, date, weekday in its zone)
            T->>E: SubmitIdle(workflow, event "Run by hand")
            alt a run of the workflow is queued or running
                E-->>T: refused
                T-->>H: 409 run_in_progress
            else idle
                E->>E: a job in the Queue, with a new run id
                E-->>H: run id
                H-->>U: 202 {run_id}, then the client opens /runs/{id}
            end
        end
    end
```

- The engine counts each workflow's jobs queued or running, in memory. Runs from the trigger still overlap, as UC-X2 allows; only a run by hand waits for the others to end.
- The run id is made when the job is queued, so the answer can name a run that has not started. If the server stops first, the job is dropped and the id is never found ([Stopping the server](#stopping-the-server)).

## From an event to a finished run

The whole path, across the three parts that handle it. `deliver` decides whether the event starts a run; the engine decides when; the execution walks the graph. A run by hand enters at `Engine.SubmitIdle`, past `deliver` ([Running a workflow by hand](#running-a-workflow-by-hand)).

```mermaid
flowchart TD
    subgraph TRG["triggers.Triggers: deliver(workflow, event)"]
        A0(("Event")) --> A1{"Can the workflow run? (RG22)<br/>enabled, complete, services enabled,<br/>subscriptions active, account active"}
        A1 -- No --> DROP(("Dropped:<br/>paused workflows<br/>skip their events"))
        A1 -- Yes --> A2{"Insert PROCESSED_EVENTS<br/>(workflow, event id)"}
        A2 -- "Already there" --> DUP(("Dropped:<br/>already handled (RG25)"))
        A2 -- Inserted --> A3["Engine.Submit"]
    end

    subgraph ENG["engine.Engine"]
        A3 --> B1["Job in the Queue,<br/>in event order"]
        B1 --> B2{"Fewer than 20<br/>runs going?"}
        B2 -- No --> B1
        B2 -- Yes --> B3["New Execution.<br/>Insert RUNS, outcome running"]
    end

    subgraph EXE["engine.Execution"]
        B3 --> C1["Connections.Token for every<br/>service the workflow uses"]
        C1 --> C2{"All tokens?"}
        C2 -- "A service is revoked" --> STOP["Stopped (UC-X4)"]
        C2 -- "Temporary failure" --> FAIL
        C2 -- Yes --> C3["values = the event's values.<br/>node = the trigger, step succeeded"]
        C3 --> C4{"Next nodes?<br/>Graph.Next.<br/>Several: one goroutine each"}
        C4 -- "None" --> JOIN["The branch ends.<br/>Wait for the others"]
        JOIN --> END{"Did a step fail?"}
        END -- No --> OK["Succeeded"]
        END -- "Yes, and its branch went on" --> PART["Partial"]
        END -- "Yes, and its branch stopped" --> FAIL
        C4 -- Condition --> D1["Resolve the tests' values,<br/>evaluate with all or any"]
        D1 --> D2["Step succeeded, Branch = then or else.<br/>The other output: not_run"]
        D2 --> C4
        C4 -- Reaction --> E1["resolve: replace each key path<br/>with a value from earlier nodes"]
        E1 --> E2{"A value missing?"}
        E2 -- "Default given" --> E3["Use the default"]
        E2 -- "Optional field" --> E4["Leave it empty"]
        E2 -- "Required field" --> EF
        E2 -- No --> E5
        E3 --> E5["ReactionSpec.Run(token, fields)"]
        E4 --> E5
        E5 -- Error --> EF["Step failed"]
        E5 -- OK --> E6["Step succeeded.<br/>Add its published values to values"]
        E6 --> C4
        EF --> E7{"continue_on_failure?"}
        E7 -- Yes --> C4
        E7 -- No --> JOIN
        FAIL["Failed.<br/>Remaining steps: not_run"]
    end

    STOP --> F1
    FAIL --> F1
    OK --> F1
    PART --> F1
    F1["Write the outcome and finished_at.<br/>ProgressHub: final event"] --> F2{"Succeeded?"}
    F2 -- Yes --> DONE(("Done"))
    F2 -- No --> F3["Notices.RunEnded:<br/>a notice for the owner (RG29)"] --> DONE
```

Points worth knowing:

- **The order of the checks in `deliver` matters.** RG22 comes before the claim, so an event dropped while a workflow is paused is not marked as handled. It does not matter in practice: services never resend old events, and a reconnected workflow starts from now.
- **Claim, then submit.** The insert in `PROCESSED_EVENTS` is what makes a webhook delivered twice start one run ([B8](../../requirements/constraints.md#b8)). It is a plain insert that fails on the unique pair (workflow, event id), so two deliveries arriving at the same moment cannot both win.
- **`values` lives only in memory**, keyed by node id, for the length of the run. It is never stored ([RG27](../data-model/business-rules.md#rg27)).
- **Branches share the run, not their data.** `values`, the steps' positions and the outcome are behind one mutex, and a node only reads the nodes before it on its path, as the save checked. A failed REAction stops its branch; the run waits for the others.
- **Each step is written when it ends**, and its event is sent to the `ProgressHub`, which streams it to the owner's open run page ([ADR 0009](../../decisions/0009-run-progress-events.md)).
- **Each REAction call has 30 seconds.** `Execution` gives `Run` a context with a 30-second deadline; a call that takes longer fails its step, like any other error.
- **A wait is not a call.** A REAction with `Wait` in place of `Run`, the time block's `sleep`, has no deadline: `Execution` waits itself. While every branch left of a run waits, the run gives its place to another run, so sleeping runs never block the server. The first branch to wake up takes a place again.
- **The token is read before each call**, not kept from the start of the run: a branch may have slept for days since. A service disconnected meanwhile fails its step.
- **No transaction spans the run.** A run can last minutes and calls external services; each write (the run, each step, the outcome) is its own short statement.

In Go, one goroutine takes the jobs in order, and starts each in its own goroutine once one of the 20 places is free. A channel holds the places taken:

```go
// engine/engine.go, shortened
func (e *Engine) dispatch(ctx context.Context) {
    for e.pending() {
        e.places <- struct{}{} // engine.Workers, 20: fixed, not configured (3.8)
        j, _ := e.pop()
        e.wg.Go(func() {
            e.newExecution(j).Execute(ctx)
            <-e.places
        })
    }
}
```

## Tokens during a run

Every component that needs a service's token asks `Connections.Token`. It refreshes the token when it expires within a minute, **one refresh at a time per subscription** ([UC-X3](../use-cases/uc-x3-refresh-token.md)): some services invalidate the old refresh token at every refresh, so two refreshes at once would leave one of them with a dead token.

```mermaid
sequenceDiagram
    autonumber
    participant X1 as Execution run_301
    participant X2 as Execution run_302
    participant C as usecases.Connections
    participant G as Google (oauth.Flow)
    participant DB as PostgreSQL
    participant N as usecases.Notices

    X1->>C: Token(u_42, gmail)
    X2->>C: Token(u_42, gmail)
    Note over C: the token expires in 20 s.<br/>run_302 waits for run_301's refresh
    C->>G: Refresh(refresh token)
    alt new tokens
        G-->>C: access token, maybe a new refresh token
        C->>DB: store both, encrypted
        C-->>X1: access token
        C-->>X2: the same access token
    else invalid_grant
        G-->>C: invalid_grant
        C->>DB: BEGIN, subscription revoked, notice reconnect, COMMIT
        C-->>X1: Revoked
        C-->>X2: Revoked
        Note over X1,X2: each run ends as stopped,<br/>before any reaction (UC-X4)
    else network error, outage
        G-->>C: error
        C-->>X1: Unavailable
        C-->>X2: Unavailable
        Note over X1,X2: each run fails with a warning,<br/>the subscription stays active (UC-X3, 3b)
    end
```

The server is a single process, so an in-memory lock per subscription is enough. `golang.org/x/sync/singleflight` does exactly this: callers with the same key share the result of one call.

```go
// usecases/connections.go
func (u *Connections) Token(ctx context.Context, userID uuid.UUID, service string) (string, error) {
    sub, err := u.subs.Get(ctx, userID, service)
    if err != nil {
        return "", notFoundOr(err, "subscription")
    }
    if sub.Status == models.SubscriptionRevoked {
        return "", ErrRevoked
    }
    if time.Until(sub.TokenExpiresAt) > time.Minute {
        return u.cipher.Decrypt(sub.AccessToken)
    }
    tok, err, _ := u.refreshing.Do(sub.ID.String(), func() (any, error) {
        return u.refresh(ctx, sub) // reads the row again: another call may have refreshed it
    })
    if err != nil {
        return "", err
    }
    return tok.(string), nil
}
```

Once a subscription is revoked, nothing else changes: the workflows using it are paused because RG22 is computed. Reconnecting sets it back to `active`, and they run again at their next event.

## Signing in

The three ways end the same way: `SignIn` creates a `Session` with a random 32-byte token, stores its SHA-256 hash, and returns the token ([RG9](../data-model/business-rules.md#rg9), [RG10](../data-model/business-rules.md#rg10)). The web client gets it in an `HttpOnly` cookie, the mobile client in the body, to send as a bearer token.

### With a password

```mermaid
sequenceDiagram
    autonumber
    actor V as Visitor
    participant H as handlers.Sessions
    participant S as usecases.SignIn
    participant DB as PostgreSQL

    V->>H: POST /sessions, username, password
    H->>S: WithPassword(username, password)
    S->>DB: SIGN_IN_LOCKS for this username
    alt locked (RG40)
        S-->>H: Limited
        H-->>V: 429, try again in 15 minutes
    else not locked
        S->>DB: USERS by username, without regard to case
        Note over S: Argon2id check. With an unknown username,<br/>a dummy hash is checked, so both take the same time
        alt unknown username or wrong password
            S->>DB: count the failure, lock at 5 in 15 minutes
            S-->>H: Unauthenticated
            H-->>V: 401, wrong username or password
        else right password
            S->>DB: clear the lock (RG41)
            alt not confirmed, disabled or banned
                S-->>H: Forbidden, with the reason
                H-->>V: 403 (UC-A3, 3a and 3b)
            else active and confirmed
                S->>DB: insert SESSIONS, token hash, expires in 7 days
                S-->>H: session, token
                H-->>V: 201, cookie or token
            end
        end
    end
```

The account's state is checked only after the right password, so a stranger cannot learn whether an account is banned or unconfirmed.

### With Google

OpenID Connect, with the authorization code flow and PKCE ([ADR 0014](../../decisions/0014-google-sign-in-merges-verified-emails.md)).

```mermaid
sequenceDiagram
    autonumber
    actor V as Visitor (browser)
    participant H as handlers.Google
    participant S as usecases.GoogleSignIn
    participant F as oauth.Google
    participant G as Google

    V->>H: GET /auth/google
    H->>F: AuthURL(google, state, PKCE challenge)
    H-->>V: 302 to Google, state and PKCE verifier in a short-lived signed cookie
    V->>G: sign in, consent
    G-->>V: 302 to /auth/google/callback, code, state
    V->>H: GET /auth/google/callback, code, state, cookie
    alt state differs from the cookie, or expired
        H-->>V: back to the sign-in screen, nothing opened
    else state matches
        H->>S: WithGoogle(code, verifier, nonce)
        S->>F: Exchange(code, verifier)
        F->>G: token request
        G-->>F: ID token
        S->>S: check the ID token's signature, audience, expiry
        S->>S: find or create the account (below)
        S-->>H: session, token
        H-->>V: 302 to the app, with the session
    end
```

Finding the account is the part with rules ([UC-A4](../use-cases/uc-a4-sign-in-google.md#merging-by-email), [RG7](../data-model/business-rules.md#rg7)):

```mermaid
flowchart TD
    IN(("Verified ID token")) --> L{"GOOGLE_IDENTITIES<br/>has this subject?"}
    L -- Yes --> ST
    L -- No --> E{"An account<br/>with this email?"}
    E -- No --> NEW["Create an account: confirmed,<br/>no password, username from the email (6a)"]
    E -- "Yes, banned" --> REF(("Refused,<br/>as for a banned account (6e)"))
    E -- "Yes, unconfirmed" --> DEL["Delete it, with its links (6c)"] --> NEW
    E -- "Yes, confirmed" --> VER{"email_verified<br/>in the token?"}
    VER -- No --> ASK(("Refused: sign in with the password,<br/>then link Google (6d)"))
    VER -- Yes --> LINK["Link the identity to the account.<br/>Email the owner (6b)"]
    NEW --> LINKNEW["Link the identity"] --> ST
    LINK --> ST{"Account active?"}
    ST -- No --> NO(("Refused (7a)"))
    ST -- Yes --> SES(("Open a session"))
```

Everything from "create" or "link" to "open a session" is one transaction. The email of 6b is sent after the commit.

### With a passkey

WebAuthn, with `go-webauthn` ([UC-A11](../use-cases/uc-a11-sign-in-passkey.md)).

```mermaid
sequenceDiagram
    autonumber
    actor V as Visitor
    participant B as Browser or phone
    participant H as handlers.Passkeys
    participant S as usecases.SignIn
    participant DB as PostgreSQL

    V->>H: POST /auth/passkey/begin
    H->>S: begin
    S->>DB: insert PASSKEY_CHALLENGES, no user, expires in 5 minutes
    S-->>V: challenge, AREA's domain
    V->>B: pick a passkey, fingerprint or PIN
    B-->>V: signed challenge, credential id, counter
    V->>H: POST /auth/passkey/finish
    H->>S: WithPasskey(assertion)
    S->>DB: delete the challenge, single use (RG39)
    S->>DB: PASSKEYS by credential id
    alt unknown passkey, wrong signature, challenge or domain
        S-->>V: 401, refused (5a, 5b)
    else counter did not increase, both above zero (RG38)
        S-->>V: 401, refused, and the owner is emailed (5c)
    else valid
        S->>DB: account active and confirmed?
        S->>DB: store the counter and last use, insert SESSIONS
        S-->>V: 201, session
    end
```

Deleting the challenge comes first, even when the rest fails: a challenge can never be tried twice.

## Connecting and disconnecting a service

### Connecting

The same OAuth 2.0 code flow as Google sign-in, through `oauth.Flow`, with the service's `OAuthSettings` from the registry ([UC-S2](../use-cases/uc-s2-connect-service.md)). The user is signed in, so the cookie also carries their id.

```mermaid
sequenceDiagram
    autonumber
    actor U as User
    participant H as handlers.Connections
    participant C as usecases.Connections
    participant F as oauth.Flow
    participant SV as Service (GitHub)
    participant DB as PostgreSQL

    U->>H: connect github
    H->>C: Start(user, github)
    C->>DB: SERVICES: is github enabled? (RG16)
    C->>F: AuthURL(github settings, state)
    C-->>U: 302 to GitHub's consent page, state in the sealed area_oauth cookie
    U->>SV: accept
    SV-->>U: 302 to the callback, code, state
    U->>H: callback, code, state, cookie
    H->>C: Complete(state, code)
    C->>F: Exchange(code)
    F->>SV: token request
    SV-->>F: access and refresh tokens
    C->>SV: who is this account?
    SV-->>C: jm-github
    C->>DB: insert SUBSCRIPTIONS, active, tokens encrypted (RG14, RG15)
    opt Gmail or Calendar
        C->>SV: start the push watch
        C->>DB: WatchID, WatchExpiresAt
    end
    C-->>U: back to the services screen, connected
```

**Reconnecting** ([UC-S4](../use-cases/uc-s4-reconnect-service.md)) is the same flow. `Complete` sees a revoked subscription for this service, and checks that the account at the service is the same one (`ExternalAccountID`). If it is, the tokens are replaced in place and the subscription is `active` again; if not, the new tokens are discarded ([RG17](../data-model/business-rules.md#rg17)). The paused workflows then run again with nothing to rebuild, and their triggers start **from now**: webhooks only bring new deliveries, and the polling cursors were emptied during the pause.

### Disconnecting

The order matters: the webhooks and the token must be removed at the service **while the token still exists** ([UC-S3](../use-cases/uc-s3-disconnect-service.md)).

```mermaid
flowchart TD
    IN(("Disconnect github")) --> W["Workflows using github"]
    W --> D["Watches.StopForService:<br/>Triggers.Disarm on each,<br/>unregisters their webhooks, stops the push watch"]
    D --> R["OAuthSettings.Revoke:<br/>revoke the token at the service"]
    R --> RQ{"Revoked?"}
    RQ -- No --> WARN["Tell the user to revoke AREA<br/>in the service's settings (4a)"]
    RQ -- Yes --> TX
    WARN --> TX["One transaction: delete the subscription,<br/>disable the workflows, check them again (draft, RG18)"]
    TX --> OUT(("200, with revoke_failed"))
```

## Background work

The server does six kinds of work on its own. Each **job** is a goroutine in `scheduler/` with its own `time.Ticker`, started by `serve` and stopped with it. A job calls a use case, like a handler does ([L4](layers.md#rules)).

| Job | Every | Calls | Does | Rules |
|---|---|---|---|---|
| Polling | 15 s | `Triggers.PollDue` | Polls the triggers whose `next_check_at` has passed | [UC-X1](../use-cases/uc-x1-detect-action.md#poll-times), [ADR 0017](../../decisions/0017-polling-triggers-with-poll-times.md) |
| Clock | 15 s | `Triggers.FireClocks` | Fires the time blocks that are due | [UC-X1](../use-cases/uc-x1-detect-action.md) |
| Token refresh | 5 min | `Connections.RefreshDue` | Refreshes the tokens that expire within 10 minutes, so most runs never wait for a refresh | [UC-X3](../use-cases/uc-x3-refresh-token.md) |
| Watch renewal | 1 h | `Connections.RenewWatches` | Renews the Gmail and Calendar push watches that expire within 24 hours | [UC-X1](../use-cases/uc-x1-detect-action.md#how-each-service-is-watched) |
| Provider check | 1 min | `Health.CheckProviders` | Checks Google's discovery document, with a 5 s limit, and keeps the result for `/health` | [UC-X5](../use-cases/uc-x5-report-health.md), [3.6](http-api.md#health) |
| Cleanup | 1 h | `PurgeExpired` of each owner | Deletes what has expired, each owner in its own tables ([L9](layers.md#rules)): sessions, email links and passkey challenges (`SignIn`, `Accounts`), ended locks, processed events after 15 days (`Triggers`, [RG25](../data-model/business-rules.md#rg25)), runs after 15 days unless an audit entry keeps them (runs, [RG28](../data-model/business-rules.md#rg28), [RG36](../data-model/business-rules.md#rg36)) | [Data model](../data-model/business-rules.md) |

The 15-second tick is not the poll time: it is how often the server **looks** for due triggers. A trigger set to "every minute" is checked between 60 and 75 seconds after the previous check.

One tick of a job:

```mermaid
flowchart TD
    T(("Tick")) --> BUSY{"Is the previous tick<br/>of this job still going?"}
    BUSY -- Yes --> SKIP(("Skip this tick"))
    BUSY -- No --> DUE["Load the due items,<br/>at most 100, oldest first"]
    DUE --> ANY{"Any?"}
    ANY -- No --> IDLE(("Wait for the next tick"))
    ANY -- Yes --> ONE["Handle one item, with a time limit"]
    ONE --> ERR{"Error?"}
    ERR -- Yes --> LOG["Log it with the item's id.<br/>The item keeps its next date,<br/>so it is tried again later"]
    ERR -- No --> NEXT
    LOG --> NEXT{"More items, and<br/>the server not stopping?"}
    NEXT -- Yes --> ONE
    NEXT -- No --> IDLE
```

- **An error never stops a job.** It is logged, and the item is tried again at its next date. A panic in a job is caught and logged, as in the HTTP middleware.
- **A tick that takes too long skips the next one** rather than running twice in parallel, so the same trigger is never polled twice at once.
- **Batches of 100**: a backlog after a long stop is worked through over several ticks, without one huge query.

The loop of a job, in Go:

```go
// scheduler/scheduler.go
func (s *Scheduler) every(ctx context.Context, name string, period time.Duration, job func(context.Context) error) {
    s.wg.Add(1)
    go func() {
        defer s.wg.Done()
        ticker := time.NewTicker(period)
        defer ticker.Stop()
        for {
            select {
            case <-ctx.Done():
                return
            case <-ticker.C:
                // A tick that runs late makes the ticker drop the ticks it missed:
                // the same job never runs twice at once.
                if err := s.safely(ctx, job); err != nil {
                    s.log.Error("job failed", "job", name, "err", err)
                }
            }
        }
    }()
}
```

## Stopping the server

On `SIGTERM` (Docker Compose stopping it) or Ctrl+C, `serve` stops in this order, so no work is cut in the middle when it can be avoided:

```mermaid
flowchart TD
    SIG(("SIGTERM")) --> HTTP["Stop accepting requests.<br/>Let the current ones finish, up to 10 s"]
    HTTP --> SCH["Stop the scheduler:<br/>no new tick starts, the current one ends"]
    SCH --> ENG["Stop the engine:<br/>no new run starts.<br/>Let the running ones finish, up to 30 s"]
    ENG --> LEFT{"Runs still going?"}
    LEFT -- No --> DB
    LEFT -- Yes --> CUT["Cancel them. Each ends as failed,<br/>with 'the server stopped'"]
    CUT --> DB["Close the database"]
    DB --> EXIT(("Exit 0"))
```

At start, before the workers, `Engine.Start` marks every run still `running` as `failed`, with its `finished_at`. These are runs a crash cut off. `RUNS` has no error column, so no message is stored; their steps stay as written.

Jobs still in the queue when the server stops are lost: their events are already claimed, so they will not run. Services do not resend an event that AREA answered with 2xx. See the open points below.

## Open points

| # | Point | Proposal |
|---|---|---|
| 1 | Queued runs live in memory: a stop or a crash loses the events waiting in the queue | Accept it for the MVP: the queue is empty most of the time, and 20 workers drain it fast. Later, the queue can be a table read with `FOR UPDATE SKIP LOCKED` |
| 2 | Where the OAuth `state` and the PKCE verifier are kept between the redirect and the callback | Settled: a signed `area_oauth` cookie, valid 10 minutes, with `state`, the PKCE verifier and the user who started the flow ([3.7](security.md#oauth-flows)) |
| 3 | The periods (15 s, 5 min, 1 h), the batch size (100) and the stop delays (10 s, 30 s) | Defaults in `config/`, to adjust after measuring. Only the 20 workers come from a use case |
| 4 | `Connections.RenewWatches` and the `PurgeExpired` methods are new | Added to [3.4](class-model.md) |
| 5 | A run that sleeps lives in memory: a stop of the server fails it | Accept it: a sleep is 7 days at most, and the run shows as failed. Surviving a stop needs the published values stored, which [RG27](../data-model/business-rules.md#rg27) forbids |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version: lifecycles of workflows, subscriptions, runs and steps; saving and enabling a workflow; detecting an Action; from an event to a run; tokens; the three sign-ins; connecting and disconnecting a service; background work; stopping the server. | Jean-Marc |
| 2026-12-08 | Passkey sign-in paths aligned with 3.6 HTTP API. | Jean-Marc |
| 2026-12-08 | Provider check job added, for `/health`. | Jean-Marc |
| 2026-12-08 | Time block rules and the 30-second limit on each REAction, from the former workflow engine page. | Jean-Marc |
| 2026-12-08 | OAuth state open point settled in 3.7 Security. | Jean-Marc |
| 2026-12-10 | Google sign-in: `usecases.GoogleSignIn` and `oauth.Google`; the nonce goes with the verifier (AREA-296). | Liam |
| 2026-12-10 | Disconnecting answers 200 with `revoke_failed`; the connect flow's cookie is sealed (AREA-306). | Liam |
| 2026-12-10 | Runs (AREA-308): where the errors of a run go; the 20 workers are a constant; `Engine.Start` fails the runs a crash cut off. | Liam |
| 2026-12-10 | Time blocks (AREA-309): the anchor, a paused workflow, the event id; re-arming on save and disarming on disconnect. | Liam |
| 2026-12-10 | Running a workflow by hand (AREA-312): the sequence, and its entry into the run's path. | Liam |
| 2026-12-23 | Parallel branches in the run's path (AREA-316). | Liam |
| 2026-12-23 | A REAction can wait: the places of the runs, the token read before each call. | Liam |
