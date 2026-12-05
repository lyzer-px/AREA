# UC-S1. Browse the catalogue

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-05 |
| **Owner** | Jean-Marc |
| **Group** | [Services](README.md#services) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Clients | Web, mobile |
| Goal | See which services AREA supports, and what it can detect and do in each. |
| Preconditions | The user is signed in. |
| Trigger | The user opens the services page. |
| Postconditions | Nothing changes. The clients hard-code no service: everything comes from the server. |
| Traces to | [B13](../../requirements/constraints.md#b13) |

## Inputs

Catalogue: NA.

One service (step 5): its name, in the URL.

```json
{
  "service": "github"
}
```

## Outputs

The catalogue (step 3), one summary per service:

```json
{
  "services": [
    {
      "name": "github",
      "description": "Issues, pull requests and repositories",
      "enabled": true,
      "connected": true,
      "actions": [
        {
          "name": "new_issue",
          "description": "An issue is opened in a repository"
        }
      ],
      "reactions": [
        {
          "name": "create_comment",
          "description": "Comment on an issue"
        }
      ]
    }
  ]
}
```

One service (step 6), with the fields each Action and REAction takes and the keys it publishes:

```json
{
  "name": "github",
  "description": "Issues, pull requests and repositories",
  "enabled": true,
  "connected": true,
  "actions": [
    {
      "name": "new_issue",
      "description": "An issue is opened in a repository",
      "fields": [
        {
          "name": "repository",
          "type": "string",
          "required": true
        }
      ],
      "publishes": [
        {
          "key": "title",
          "type": "string"
        },
        {
          "key": "labels",
          "type": "list of strings"
        },
        {
          "key": "url",
          "type": "string"
        }
      ]
    }
  ],
  "reactions": [
    {
      "name": "create_comment",
      "description": "Comment on an issue",
      "fields": [
        {
          "name": "issue_url",
          "type": "string",
          "required": true
        },
        {
          "name": "text",
          "type": "string",
          "required": true
        }
      ],
      "publishes": [
        {
          "key": "comment_url",
          "type": "string"
        }
      ]
    }
  ]
}
```

## Main flow

1. The user opens the services page.
2. The client asks the server for the catalogue.
3. The server returns a summary of every service: its name and description, whether it is enabled and connected, and the names and descriptions of its Actions (events AREA can detect) and REActions (tasks AREA can perform).
4. The client shows them, and marks the services the user has connected.
5. The user opens one service, and the client asks the server for it.
6. The server returns the full service: for each Action and REAction, the fields it takes and the keys it publishes. The workflow editor uses the same answer ([UC-W1](uc-w1-create-workflow.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | An admin disabled a service | It is shown as unavailable and cannot be connected ([UC-M3](uc-m3-disable-service.md)). |
| 5a | The service does not exist | The server answers "not found". |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-05 | The catalogue returns a summary of each service; the fields and published keys come with one service ([ADR 0015](../../decisions/0015-rest-api-with-openapi.md)). | Jean-Marc |
