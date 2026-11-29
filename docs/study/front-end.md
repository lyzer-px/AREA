# Front-end technology selection

The mobile client is decided: Flutter, native for Android and iOS. See the [mobile selection](mobile.md). This page compares the options for the web client, which hosts the workflow builder. The choice is React with TypeScript ([ADR 0008](../decisions/0008-react-web-client.md)).

## Criteria

| Criterion | What we check |
| --- | --- |
| Performance | Load time and runtime speed of the workflow builder, including with many nodes. |
| Easy to write | How quickly the team builds screens and the node editor. |
| Well documented | Quality of the official docs, and of the libraries the editor needs. |
| Security | Required by the subject. Output escaping, session handling, and dependency scanning. |

## Constraints

Every option must meet these, whatever its score:

- WCAG AA on the web client.
- At least two languages on the main flow, from registration to creating an AREA.
- A node editor with drag and drop and linking with the mouse.

## Options

| Criterion | React with TypeScript | Flutter Web |
| --- | --- | --- |
| Performance | Small first load, with code splitting. Editor speed depends on the node library (to verify). | Larger first download (to verify). Rendering is canvas-based. |
| Easy to write | Large ecosystem and many examples. The UI is written again for the web, separate from mobile. | Same language (Dart) and widgets as the mobile client. |
| Well documented | Official docs and many tutorials. Node-editor libraries have their own docs (to verify). | Official docs with a widget catalogue. Fewer third-party node-editor examples (to verify). |
| Security | Output escaped by default. Token storage needs a decision. | Same token storage question. Canvas rendering affects text selection and search (to verify). |

## Decision

Decided: React with TypeScript.

- **Performance:** small first load, and mature node-editor libraries.
- **Well documented:** strong docs for editors and accessibility tooling (to verify).
- **Easy to write:** large ecosystem, but the UI is written twice.

Trade-off: Flutter Web would share widgets and logic with the mobile client, but the node editor would be built with fewer ready-made parts.

## Evidence

Not done yet. The planned proof of concept builds the same screen, with one node and one link drawn with the mouse, in React and in Flutter Web. It then:

1. Measures the load time of each build.
2. Records the time to write the screen.
3. Runs an accessibility check on each build.

Results are added to the table above.

## Libraries

- **Node editor:** React Flow.
- **API data:** TanStack Query. The editor keeps its own state in React Flow.
- **Tests:** Vitest, with React Testing Library.
- **Session token:** an httpOnly, Secure, SameSite cookie set by the server. It is never kept in local storage, so page scripts cannot read it.

## Open points

- Measured results for the proof of concept, not done yet.
