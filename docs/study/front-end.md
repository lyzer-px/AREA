# Front-end technology selection

The mobile client is decided: Flutter for Android, with iOS later. This page compares the options for the web client, which hosts the workflow builder. The final choice is a proposal, to validate with the team.

## Criteria

| Criterion | Why it matters for AREA |
| --- | --- |
| Workflow editor | A node graph with drag and drop, mouse linking, and immediate feedback on invalid links. |
| Accessibility | Both clients must meet WCAG AA, with an audit report. |
| Internationalization | Both clients must support at least two languages. |
| Separation from the server | Full-stack frameworks are discouraged by the subject. The client calls the HTTP API only. |
| Shared code with mobile | The mobile client is Flutter, so shared code reduces work. |
| Security | The client handles user sessions and passkeys. Output must be escaped, and token storage needs a decision. |
| Team experience | Time to a working MVP depends on what the team already knows. |

## Options

| Criterion | React with TypeScript | Flutter Web |
| --- | --- | --- |
| Workflow editor | Mature libraries exist for node-based editors (to verify). | Fewer ready-made node editors. More custom drawing. |
| Accessibility | Semantic HTML and ARIA. Mature audit tooling (to verify). | Semantics are supported. Web accessibility tooling is less mature (to verify). |
| Internationalization | Standard libraries such as i18next. | Built-in localization from ARB files. |
| Separation from the server | A single-page app that calls the HTTP API. | A client app that calls the HTTP API. |
| Shared code with mobile | Little. The UI is written twice. | Widgets and logic shared with the Flutter mobile client. |
| Security | The framework escapes output by default. Token storage needs a decision. | Same concerns for token storage. Rendering is canvas-based, which affects text selection and search (to verify). |
| Initial load | Small, with code splitting. | Larger first download (to verify). |
| Team experience | To fill in | To fill in |

## Decision

Proposed: React with TypeScript for the web client. The reasons:

- Node-editor libraries and accessibility tooling are more mature for React.
- React keeps the web client separate from the Flutter mobile client, as the subject expects.

The trade-off is that the UI is written twice, once in React and once in Flutter. The team must confirm this choice.

## Evidence

Not done yet. The planned proof of concept is a React page with:

1. One draggable node and one link drawn with the mouse.
2. A check with an accessibility tool, recorded in the page.

## Open points

- Team experience for each option.
- State management and testing libraries.
- Where the session token is stored.
