# Additional features

| | |
|---|---|
| **Status** | Selected - revised at the MVP, 2026-12-10 |
| **Last updated** | 2026-12-10 |
| **Owner** | Liam |
| **Constraints** | [constraints](constraints.md), section 7 |

Each group selects additional features from the catalogue. The selection is decided and justified at the Plan milestone, and can be revised once at the MVP milestone. Points come from each feature's category: 1 is small, 2 is medium, 3 is large.

The selection is spread across three domains: systems (SYS), engineering (ENG) and security (SEC).

## Selection

| ID | Feature | Points | Need | Learning rationale | Owner |
| --- | --- | --- | --- | --- | --- |
| <a id="sys-release"></a>SYS-RELEASE | Release automation | 2 | Every version builds, ships, and can be rolled back with one command. | Release pipelines, image tagging, and rollback. | Liam Lequet |
| <a id="sys-secrets"></a>SYS-SECRETS | Secrets management | 1 | Secrets never reach git or logs, and a fresh clone runs from a complete example file. | Safe configuration across Docker Compose and CI. | Liam Lequet |
| <a id="sys-health"></a>SYS-HEALTH | Server health checks | 1 | Operators see the state of the database, the auth providers, and the hooks in one fast endpoint. | Health reporting and timeouts. | Jean-Marc Guigonon KOTTIN |
| <a id="eng-admin"></a>ENG-ADMIN | Admin area | 2 | Admins can inspect and disable users and services, ban users, send a user a password reset or a username email, and every admin action is recorded. | Role-based access and audit trails. | Lucas Boucher |
| <a id="eng-templates"></a>ENG-TEMPLATES | Shareable workflows | 3 | Users can start from predefined templates, and copy a workflow's JSON to share it with someone else. | Portable, versioned formats, clipboard exchange, and validation. | Edouard Silvestre |
| <a id="eng-adr"></a>ENG-ADR | Architecture decision records | 1 | The reasons behind the important architecture choices are kept, short enough to be read. | Writing decisions with real alternatives and their consequences. | Jean-Marc Guigonon KOTTIN |
| <a id="eng-async"></a>ENG-ASYNC | Asynchronous execution | 3 | A slow service never holds the product up, and no queued run is lost when a worker stops. | Job queues, separate workers, and timeouts. | Liam Lequet |
| <a id="sec-auth"></a>SEC-AUTH | Authentication hardening | 2 | Nobody can abuse the login callbacks, and a bot trying passwords is slowed down and leaves evidence. | OAuth redirect and callback attacks, PKCE, and rate limiting. | Lucas Boucher |
| <a id="sec-gdpr"></a>SEC-GDPR | Personal data compliance | 2 | A user can see what personal data we hold, export it, and have it deleted without a developer. | Data inventories, retention, and deletion that really deletes. | Jean-Marc Guigonon KOTTIN |

Total: 17 points. The subject requires at least 8 for a group of four.

Points per owner: Liam Lequet 6, Lucas Boucher 4, Jean-Marc Guigonon KOTTIN 4, Edouard Silvestre 3. Each member owns at least one feature.

## Acceptance criteria

A feature counts as delivered only when all of its criteria can be observed. The criteria are the catalogue's definition of done, plus the team's additions, marked *(team)*.

Some criteria are met by a document. Such a document counts only if every claim in it can be shown live, and any member can defend it.

Each SEC feature also has an evidence note: the attack scenario, how to reproduce it, what was observed, the protection and where it lives, the protected result, and its limitations.

**[SYS-RELEASE](#sys-release)**

- Every merge into `main` builds the server and web images once, tags them with their commit, and pushes them to a registry. Each image can be pulled by its tag.
- A merge of a `release-x.x.x` branch into `main` creates a release named `x.x.x` by automation. It references the published images, carries the Android APK and the iOS build, and lists a changelog since the previous release.
- The deployment runs the published images and never builds on its target. The version the running product reports matches a release and its commit.
- A failed post-deploy check stops the deployment and puts the previous release back with no human action. This check does not depend on [SYS-HEALTH](#sys-health).
- One documented command redeploys any earlier release.
- The README shows a live status badge for `main` that links to its latest run.

**[SYS-SECRETS](#sys-secrets)**

- Secret scanning over the current content and the git history is clean, or each old secret is documented as revoked, with proof.
- `.env.example` documents every required variable with a description and a harmless placeholder.
- A fresh clone configured from `.env.example` starts the product.
- Secrets reach containers through the environment or the orchestrator, never through committed files or built images.
- No secret appears in any service log, checked by searching the logs of a full run.

**[SYS-HEALTH](#sys-health)**

- A machine-readable HTTP endpoint reports the database, the auth providers, and the hooks, each separately.
- A failed required dependency makes the answer a failing status.
- Stopping the database container makes the endpoint name the database.
- The endpoint answers within one second, even when a dependency is unreachable.
- The endpoint exposes no secret, connection string or stack trace.

**[ENG-ADMIN](#eng-admin)**

- An admin role protects the admin area, and a normal user is refused.
- Admins can inspect and disable users and services. A disabled user can no longer sign in, and workflows that use a disabled service stop triggering.
- Admins can inspect users' workflows without seeing any third-party token.
- Every admin action that changes state is recorded in an audit log, with who did it and when.
- Admins can ban users. *(team)*
- Admins can send a user a password reset email or a username email. *(team)*
- Audit entries link to the run records instead of copying them. *(team)*

**[ENG-TEMPLATES](#eng-templates)**

- A user exports a workflow from the web client as one portable file that holds no credentials or tokens.
- Another user imports it, and it uses their own connected services.
- A service the importing user hasn't connected is reported by name, and nothing is created.
- A tampered or invalid definition is rejected, and nothing is created.
- The format is documented and versioned, with a policy for older versions.
- Predefined templates are available to every user. *(team)*
- In the graph editor, one Copy action puts the workflow's full JSON in the clipboard and confirms it with a short message. *(team)*
- Pasting that JSON with Ctrl+V into another user's graph editor rebuilds the whole graph, after the same checks as an import. *(team)*

**[ENG-ADR](#eng-adr)**

- At least three significant decision records are committed, one of them about the workflow engine. Each says why it deserved a record.
- Each record gives the context, the real alternatives, the decision, and the consequences the team accepts.
- A rejected alternative is rejected for this project, not called bad in general.
- Each record is dated and has a status. A superseded record links to the one that replaces it.
- Any member can say what the product would look like under a rejected option.

**[ENG-ASYNC](#eng-async)**

- A run continues outside the request that started it, and the request answers before the run ends.
- An existing broker or job queue holds the pending runs, and the choice is justified.
- A worker separate from the API server can be stopped, runs queued, then the worker restarted, with no run lost.
- Every wait on a third-party service has a documented timeout.
- The number of workers is set in configuration, not in the code.

**[SEC-AUTH](#sec-auth)**

- Redirect targets follow an exact allow list, documented with who controls it. A target that is close but not exact is rejected.
- An unsolicited or replayed OAuth callback is rejected, and the team explains what tells the second attempt apart.
- Authorization code interception is prevented, and the team explains how the protection works and where it stops.
- The same protections are shown on the mobile sign-in, not only in the browser.
- Registration and sign-in are rate limited, with documented limits.
- Going over a limit returns `429` with a retry signal. This is shown by replaying the attack loop that worked before the limit existed.
- A real user is never locked out for good, and the way back is stated.
- Limited attempts are logged with the address and the time, never with the password. At least two signs of such an attack are documented.

**[SEC-GDPR](#sec-gdpr)**

- A committed data inventory maps each piece of personal data to its purpose, where it is stored, and how long it is kept.
- A signed-in user exports their data from the web client as a machine-readable file.
- Deleting an account leaves no personal data in the database, apart from what is documented as kept on purpose, with the reason.
- Deleting an account revokes or destroys its third-party tokens.
- How long run records are kept is stated and enforced by the server.
- What deletion means for backups is documented: rewritten, expired after a stated delay, or replayed on restore.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First version. Owners assigned, copy-and-paste templates added, CI and release decisions and branch model applied. | Liam |
| 2026-12-01 | Ban and account emails added to ENG-ADMIN. | Liam |
| 2026-12-01 | Moved from `docs/planning/features.md`. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-10 | Selection revised at the MVP: ENG-ADR, ENG-ASYNC, SEC-AUTH and SEC-GDPR added (17 points). Criteria aligned with the catalogue's definition of done, team additions marked, graph editor copy and paste added to ENG-TEMPLATES, SEC evidence notes required. | Liam |
