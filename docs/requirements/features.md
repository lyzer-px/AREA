# Additional features

| | |
|---|---|
| **Status** | Selected - can be revised once, at the MVP |
| **Last updated** | 2026-12-01 |
| **Owner** | Liam |
| **Constraints** | [constraints](constraints.md), section 7 |

Each group selects additional features from the catalogue. The selection is decided and justified at the Plan milestone, and can be revised once at the MVP milestone. Points come from each feature's category: 1 is small, 2 is medium, 3 is large.

The selection is spread across two domains: systems (SYS) and engineering (ENG).

## Selection

| ID | Feature | Points | Need | Learning rationale | Owner |
| --- | --- | --- | --- | --- | --- |
| <a id="sys-release"></a>SYS-RELEASE | Release automation | 2 | Every version builds, ships, and can be rolled back with one command. | Release pipelines, image tagging, and rollback. | Liam Lequet |
| <a id="sys-secrets"></a>SYS-SECRETS | Secrets management | 1 | Secrets never reach git or logs, and a fresh clone runs from a complete example file. | Safe configuration across Docker Compose and CI. | Liam Lequet |
| <a id="sys-health"></a>SYS-HEALTH | Server health checks | 1 | Operators see the state of the database, the auth providers, and the hooks in one fast endpoint. | Health reporting and timeouts. | Jean-Marc Guigonon KOTTIN |
| <a id="eng-admin"></a>ENG-ADMIN | Admin area | 2 | Admins can inspect and disable users and services, ban users, send a user a password reset or a username email, and every admin action is recorded. | Role-based access and audit trails. | Lucas Boucher |
| <a id="eng-templates"></a>ENG-TEMPLATES | Shareable workflows | 3 | Users can start from predefined templates, and copy a workflow's JSON to share it with someone else. | Portable, versioned formats, clipboard exchange, and validation. | Edouard Silvestre |

Total: 9 points. The subject requires at least 8 for a group of four.

Points per owner: Liam Lequet 3, Edouard Silvestre 3, Lucas Boucher 2, Jean-Marc Guigonon KOTTIN 1. Each member owns at least one feature.

## Acceptance criteria

A feature counts as delivered only when all of its criteria can be observed.

**[SYS-RELEASE](#sys-release)**

- Images are versioned, tagged with their release version, and pushed to a registry.
- A merge of a `release-x.x.x` branch into `main` creates a release named `x.x.x`, with the Android APK, the iOS build, and a changelog.
- A failed post-deploy check rolls back to the previous version.
- One command redeploys the stack.
- The README shows a status badge.

**[SYS-SECRETS](#sys-secrets)**

- Secret scanning runs in CI.
- `.env.example` is complete, and a fresh clone runs with it.
- Secrets come from the environment or the orchestrator, never from the repository.
- No secret appears in logs.

**[SYS-HEALTH](#sys-health)**

- A machine-readable endpoint reports the database, the auth providers, and the hooks, each separately.
- The endpoint answers within one second.
- The endpoint exposes no secrets.

**[ENG-ADMIN](#eng-admin)**

- An admin role exists.
- Admins can inspect and disable users and services.
- Admins can ban users.
- Admins can send a user a password reset email or a username email.
- Admin actions are recorded in an audit log.
- Audit entries link to the execution records.

**[ENG-TEMPLATES](#eng-templates)**

- Predefined templates are available to every user.
- Adding a template to an account binds it to the user's own subscriptions.
- A workflow's JSON can be copied to the clipboard in one action.
- Pasting copied JSON imports the workflow.
- The JSON contains no credentials.
- Missing services are reported by name.
- Invalid JSON is rejected.
- The JSON format is documented and versioned.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First version. Owners assigned, copy-and-paste templates added, CI and release decisions and branch model applied. | Liam |
| 2026-12-01 | Ban and account emails added to ENG-ADMIN. | Liam |
| 2026-12-01 | Moved from `docs/planning/features.md`. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
