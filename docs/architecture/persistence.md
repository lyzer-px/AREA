# Persistence

PostgreSQL stores the server's state. Each workflow is one JSON document, so the engine loads a whole workflow in one query. Migrations are SQL files in `server/migrations/`.

## Tables

| Table | Stores | Notes |
| --- | --- | --- |
| `users` | id, username, email, password hash, role, confirmed at, failed logins, locked until | Role is `user` or `admin`. A password account cannot log in until its email is confirmed. Five failed logins in 15 minutes lock it for 15 minutes. |
| `oidc_identities` | user id, provider, subject | Links a Google account to a local user. The subject (`sub`) is unique. |
| `passkeys` | credential ID, user id, public key, sign counter | Used for passkey sign-in. The sign counter must increase on each sign-in. |
| `sessions` | id, user id, token hash, created at, last used at, expires at | One row per signed-in client. The token itself is never stored. Expires 30 days after last use. |
| `service_subscriptions` | user id, service, encrypted credentials, status, sync cursor, watch expiry | Status is `active` or `revoked`. Cursors: Gmail `historyId`, Calendar `syncToken`. Watch expiry: Gmail watch. |
| `workflows` | user id, name, definition (JSON), status | Status is `draft` (cannot run), `enabled`, or `disabled`. Drafts are hidden from the mobile list. |
| `processed_events` | workflow id, service, event ID, processed at | Unique per workflow and event. Prevents the same event from running a workflow twice. |
| `executions` | id, workflow id, status, failed node, error, started at, ended at, seen at | Run history, shown in the app and linked from the admin area. Status is `queued`, `running`, `succeeded`, `failed`, or `stopped`. |
| `admin_audit` | admin id, action, target, created at | Actions taken by admins. Each entry links to its execution where one applies. |

## Rules

- Passwords are stored as hashes only. **Decided.**
- Session tokens are stored as SHA-256 hashes only. **Decided:** [ADR 0010](../decisions/0010-server-side-sessions.md).
- Delegated credentials are encrypted before storage. The encryption key comes from the environment, never from the repository. **Decided.**
- Google-only accounts have no password hash. **Decided.**
- A daily job deletes execution records 90 days after they end. A failed or stopped run that the user has not seen is kept until it is seen. **Decided.**
- Deleting a user removes their sessions, Google links, passkeys, subscriptions, workflows, and execution records. **Decided.**
