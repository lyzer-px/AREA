# Requirements

This folder says **what AREA must do and what limits our choices**. It comes before any technology choice: the choices are compared in [selection](../selection/README.md) and recorded in [decisions](../decisions/).

| Page | Question it answers |
| --- | --- |
| [constraints.md](constraints.md) | What limits our technology choices, and where does each limit come from? |
| [coverage.md](coverage.md) | Which page says how each requirement is met? |
| [features.md](features.md) | Which additional features did we select, why, who owns them, and when is each one done? |

## Reading order

1. [Constraints](constraints.md), to know what is not negotiable.
2. [Features](features.md), to know what we chose on top of the common base.
3. [Coverage](coverage.md), to find where each requirement is handled.

## Identifiers

Other pages refer to a requirement by its ID. An ID is never reused.

| Prefix | Meaning | Defined in |
| --- | --- | --- |
| `G` | Product scope | [constraints](constraints.md) |
| `B` | Application server | [constraints](constraints.md) |
| `D` | Persistence | [constraints](constraints.md) |
| `W`, `MO` | Web client, mobile client | [constraints](constraints.md) |
| `O`, `P` | Build and operations, deployment target | [constraints](constraints.md) |
| `X` | Selected additional features | [constraints](constraints.md) |
| `T`, `S`, `SV` | Team, schedule, services | [constraints](constraints.md) |
| `Q` | Open questions | [constraints](constraints.md) |
| `F-`, `D-` | Functional and documentation requirements that no constraint states | [coverage](coverage.md) |

The dash matters: `D1` is a persistence constraint, and `D-01` is a documentation requirement. The [roadmap](../planning/roadmap.md) also numbers its tasks with letters (`B1`, `D1`, `M1`), so write "roadmap [B1](../planning/roadmap.md#task-b1)" for a task.

## Changing a requirement

- A change to the selected features updates [features](features.md), section 7 of [constraints](constraints.md), and [coverage](coverage.md) in the same pull request.
- A constraint that no longer applies is marked `withdrawn`, and is not deleted.
