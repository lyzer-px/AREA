# Question: versioning the workflow JSON for templates

- **Owner:** Edouard Silvestre (templates)
- **Feature:** [ENG-TEMPLATES](../../requirements/features.md#eng-templates), shareable workflows (roadmap [B18](../roadmap.md#task-b18))
- **Status:** open. Recommendation below, to confirm.
- **Brief:** [architecture questions](../architecture-questions.md)

## Question

How do we version the workflow JSON, so that a template shared today still imports after the node types change?

## Why it matters

[ENG-TEMPLATES](../../requirements/features.md#eng-templates) requires a documented, versioned format. Node types change during the project, and each workflow is stored as one JSON document ([ADR 0003](../../decisions/0003-one-json-document-per-workflow.md)). A template copied with Ctrl+C and pasted by another user must still import, or the sharing feature fails for exactly the users it serves.

## Options

| Option | How it works | Trade-off |
| --- | --- | --- |
| Version field and converters | The JSON carries a `version` field. On import, a converter runs for each older version, up to the current one. | A converter is needed for each change to a node type. The history is explicit. |
| Node types stored with the template | The template records the node types it was built with. An importer rejects any unknown type, with a clear error. | Simple. An old template that uses a changed type fails, and is not converted. |

## Recommendation

Use a version field, with one converter per change to a node type. A change to a node type is not merged without its converter. A template with a version newer than the app understands is refused, with a clear message.

## Evidence to collect

| Check | Expect |
| --- | --- |
| Export a template at version 1, change a node type with a converter, then import the template | The template imports, and the converted nodes match the new type. |
| Import a template with a version newer than the app | The import is refused, with a message that names the version. |
| Import a template with a node type that has no converter | The import is refused, and the message names the node type. |

## Decision

When the owner confirms, record the decision as an ADR, and link it from this brief.
