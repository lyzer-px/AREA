# Additional features

Each group selects additional features from the catalogue. The selection is decided and justified at the Plan milestone, and can be revised once at the MVP milestone. Points come from each feature's category: 1 is small, 2 is medium, 3 is large.

The selection is spread across two domains: systems (SYS) and engineering (ENG).

## Selection

| ID | Feature | Points | Need | Learning rationale | Owner |
| --- | --- | --- | --- | --- | --- |
| SYS-RELEASE | Release automation | 2 | Every version builds, ships, and can be rolled back with one command. | Release pipelines, image tagging, and rollback. | TBD |
| SYS-SECRETS | Secrets management | 1 | Secrets never reach git or logs, and a fresh clone runs from a complete example file. | Safe configuration across Docker Compose and CI. | TBD |
| SYS-HEALTH | Server health checks | 1 | Operators see the state of the database, the auth providers, and the hooks in one fast endpoint. | Health reporting and timeouts. | TBD |
| ENG-ADMIN | Admin area | 2 | Admins can inspect and disable users and services, and every admin action is recorded. | Role-based access and audit trails. | TBD |
| ENG-TEMPLATES | Shareable workflows | 3 | A user can export a workflow without credentials, and import it into their own account. | Portable, versioned file formats and validation. | TBD |

Total: 9 points. The subject requires at least 8 for a group of four.

Each member owns at least one feature, so the work is shared.

## Acceptance criteria

A feature counts as delivered only when all of its criteria can be observed.

**SYS-RELEASE**

- Images are versioned, tagged by commit, and pushed to a registry.
- A version tag produces an APK and a changelog.
- A failed post-deploy check rolls back to the previous version.
- One command redeploys the stack.
- The README shows a status badge.

**SYS-SECRETS**

- Secret scanning runs in CI.
- `.env.example` is complete, and a fresh clone runs with it.
- Secrets come from the environment or the orchestrator, never from the repository.
- No secret appears in logs.

**SYS-HEALTH**

- A machine-readable endpoint reports the database, the auth providers, and the hooks, each separately.
- The endpoint answers within one second.
- The endpoint exposes no secrets.

**ENG-ADMIN**

- An admin role exists.
- Admins can inspect and disable users and services.
- Admin actions are recorded in an audit log.
- Audit entries link to the execution records.

**ENG-TEMPLATES**

- A workflow exports as a file that contains no credentials.
- Importing binds the workflow to the importer's own subscriptions.
- Missing services are reported by name.
- Invalid files are rejected.
- The file format is documented and versioned.
