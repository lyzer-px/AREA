# Persistence

PostgreSQL stores the server's state. Each workflow is one JSON document, so the engine loads a whole workflow in one query. Migrations are SQL files in `server/migrations/`.

## Tables

| Table | Stores | Notes |
| --- | --- | --- |
| `users` | id, username, email, password hash, role, confirmed at | Role is `user` or `admin`. A password account cannot log in until its email is confirmed. |
| `oidc_identities` | user id, provider, subject | Links a Google account (its `sub` ID) to a local user. |
| `passkeys` | credential ID, user id, public key, sign counter | Used for passkey sign-in. |
| `service_subscriptions` | user id, service, encrypted credentials, status, sync cursor | Status becomes `revoked` when access is withdrawn. Cursors: Gmail `historyId`, Calendar `syncToken` (proposed). |
| `workflows` | user id, name, definition (JSON), status | Status is `draft` (cannot run), `enabled`, or `disabled`. Drafts are hidden from the mobile list. |
| `processed_events` | workflow id, service, event ID, processed at | Unique per workflow and event. Prevents the same event from running a workflow twice. |
| `executions` (planned) | workflow id, started at, status, error | Run history, shown in the app and the admin panel. |
| `admin_audit` (planned) | admin id, action, target, created at | Actions taken by admins. |

## Rules

- Passwords are stored as hashes only.
- Delegated credentials are encrypted before storage. The encryption key comes from the environment, never from the repository.
- Google-only accounts have no password hash (proposed).
- Deleting a user removes their subscriptions, workflows, and passkeys (proposed).
