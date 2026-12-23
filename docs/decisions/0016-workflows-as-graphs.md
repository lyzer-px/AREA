# ADR 0016: Workflows are stored as a graph of nodes and connections

- **Status:** proposed, to be reviewed by the team
- **Date:** 2026-12-06

## Context

Each workflow is stored as one JSON document ([ADR 0003](0003-one-json-document-per-workflow.md)). The same shape is used by the API ([UC-W1](../architecture/use-cases/uc-w1-create-workflow.md), [UC-W3](../architecture/use-cases/uc-w3-save-workflow.md)) and by the shared templates ([UC-T3](../architecture/use-cases/uc-t3-copy-json.md), [UC-T4](../architecture/use-cases/uc-t4-import-json.md)).

The subject allows a linear chain of reactions and at most one condition, not nested ([B9](../requirements/constraints.md#b9)). After the MVP, we plan to go further, as n8n does: one node leading to several reactions, and conditions inside branches.

The first shape was a tree: an ordered list of nodes, with the condition's branches nested inside it (`then: [...]`, `else: [...]`). The order of the list was the order of execution. That shape cannot describe one node leading to several nodes. Upgrading would mean converting every stored workflow and every shared template, and rewriting the editor, the validation and the engine at the same time.

## Decision

- A workflow is a flat list of `nodes` and a list of `connections`, as in n8n.
- Each node has an `id` and a `type`: `trigger`, `reaction` or `condition`. The trigger is a node like the others.
- A connection goes `from` one node `to` another. A connection from a condition also names its `output`: `then` or `else`.
- The document carries a `version` field, starting at 1.
- The rules of the subject are checks made when the workflow is saved ([structure rules](../architecture/use-cases/uc-w3-save-workflow.md#structure-rules)), not limits of the format.
- In the MVP, the engine follows the connections from the trigger, one node at a time. Since AREA-316 (2026-12-23), a node may lead to several nodes, each branch running in its own goroutine, and conditions may nest.

## Alternatives considered

- **Keep the tree.** It matches the MVP rules exactly, but cannot grow without converting the stored data. Rejected.
- **One table row per node and per connection.** Rejected for the reasons in [ADR 0003](0003-one-json-document-per-workflow.md).

## Consequences

- Allowing several next nodes and nested conditions (AREA-316) only loosened the save checks: the format did not change. Stored workflows and templates stay valid.
- The order of execution comes from the connections, not from the order of the list.
- "Earlier nodes on the same path", used for data mapping ([UC-W2](../architecture/use-cases/uc-w2-map-data.md)), means the nodes the connections pass through before a node.
- The save must check more than with a tree: one trigger, no loops, no unreachable nodes, and branches never joining again.
- Running several branches at the same time will change how run progress is reported ([ADR 0009](0009-run-progress-events.md)). That change comes with the live progress; the format does not need to change for it.
