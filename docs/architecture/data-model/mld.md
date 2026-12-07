# 2.4 MLD (modèle logique de données)

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Chapter** | [2. Data model](README.md) |

The tables derived from the [MCD](mcd.md). Each foreign key is marked with `#`. `ON DELETE` says what happens to the row when the row it points to is deleted. `UK` with `lower(...)` means unique without regard to case.

## Accounts

```
USERS(id, username, email, password_hash, role, state, confirmed_at, language, created_at, updated_at)
  PK: id
  UK: lower(username), lower(email)
  CHECK: role IN ('user', 'admin')
  CHECK: state IN ('active', 'disabled', 'banned')
  CHECK: language IN ('en', 'fr')
  CHECK: char_length(username) BETWEEN 3 AND 30
  CHECK: username ~ '^[A-Za-z0-9_.-]+$'

GOOGLE_IDENTITIES(id, #user_id, subject, email, linked_at)
  PK: id
  FK: #user_id → USERS(id) ON DELETE CASCADE
  UK: user_id
  UK: subject

SESSIONS(id, #user_id, token_hash, created_at, expires_at)
  PK: id
  FK: #user_id → USERS(id) ON DELETE CASCADE
  UK: token_hash
  CHECK: expires_at = created_at + INTERVAL '7 days'

ACCOUNT_TOKENS(id, #user_id, purpose, token_hash, created_at, expires_at, used_at)
  PK: id
  FK: #user_id → USERS(id) ON DELETE CASCADE
  UK: token_hash
  CHECK: purpose IN ('confirm_email', 'reset_password')

PASSKEYS(id, #user_id, credential_id, public_key, sign_count, name, created_at, last_used_at)
  PK: id
  FK: #user_id → USERS(id) ON DELETE CASCADE
  UK: credential_id
  CHECK: sign_count >= 0

PASSKEY_CHALLENGES(id, #user_id, purpose, challenge, expires_at)
  PK: id
  FK: #user_id → USERS(id) ON DELETE CASCADE
  UK: challenge
  CHECK: purpose IN ('register', 'sign_in')
  CHECK: (purpose = 'register') = (user_id IS NOT NULL)

SIGN_IN_LOCKS(identifier, failed_count, window_started_at, locked_until)
  PK: identifier
  CHECK: identifier = lower(identifier)
  CHECK: failed_count >= 0
```

The limit of 10 passkeys per account ([RG37](business-rules.md#rg37)) is checked by the server when a passkey is added.

## Services

```
SERVICES(id, enabled, disabled_reason, updated_at)
  PK: id

SUBSCRIPTIONS(id, #user_id, #service_id, external_account_id, external_account_name, status,
              access_token, refresh_token, token_expires_at, scopes, watch_id, watch_expires_at,
              created_at, updated_at)
  PK: id
  FK: #user_id → USERS(id) ON DELETE CASCADE
  FK: #service_id → SERVICES(id) ON DELETE RESTRICT
  UK: (user_id, service_id)
  CHECK: status IN ('active', 'revoked')
```

## Workflows

```
WORKFLOWS(id, #user_id, name, definition, status, enabled, missing, errors, created_at, updated_at)
  PK: id
  FK: #user_id → USERS(id) ON DELETE CASCADE
  CHECK: status IN ('complete', 'draft', 'invalid')
  CHECK: NOT enabled OR status = 'complete'

TRIGGER_STATES(#workflow_id, cursor, next_check_at, external_hook_id, updated_at)
  PK: workflow_id
  FK: #workflow_id → WORKFLOWS(id) ON DELETE CASCADE

PROCESSED_EVENTS(#workflow_id, event_id, processed_at)
  PK: (workflow_id, event_id)
  FK: #workflow_id → WORKFLOWS(id) ON DELETE CASCADE

TEMPLATES(id, #owner_id, name, description, definition, created_at)
  PK: id
  FK: #owner_id → USERS(id) ON DELETE CASCADE
```

## Runs and notices

```
RUNS(id, #user_id, workflow_id, workflow_name, triggered_by, event_id, outcome, stop_reason,
     started_at, finished_at)
  PK: id
  FK: #user_id → USERS(id) ON DELETE CASCADE
  CHECK: outcome IN ('running', 'succeeded', 'partial', 'failed', 'stopped')
  CHECK: (outcome = 'running') = (finished_at IS NULL)

RUN_STEPS(id, #run_id, position, node_id, node_type, service_id, operation, outcome, branch, error,
          started_at, finished_at)
  PK: id
  FK: #run_id → RUNS(id) ON DELETE CASCADE
  UK: (run_id, position)
  CHECK: node_type IN ('trigger', 'reaction', 'condition')
  CHECK: outcome IN ('succeeded', 'failed', 'not_run')
  CHECK: branch IN ('then', 'else')

NOTICES(id, #user_id, kind, #run_id, #service_id, created_at, seen_at)
  PK: id
  FK: #user_id → USERS(id) ON DELETE CASCADE
  FK: #run_id → RUNS(id) ON DELETE SET NULL
  FK: #service_id → SERVICES(id) ON DELETE RESTRICT
  CHECK: kind IN ('run_failed', 'run_stopped', 'run_partial', 'reconnect')
```

`RUNS.workflow_id`, `RUN_STEPS.service_id` and `RUN_STEPS.operation` are copies, not foreign keys ([RG26](business-rules.md#rg26)).

## Administration

```
AUDIT_ENTRIES(id, admin_id, admin_username, action, target_user_id, target_username,
              target_service_id, reason, succeeded, created_at)
  PK: id
  CHECK: action IN ('disable_user', 'enable_user', 'ban_user', 'lift_ban',
                    'disable_service', 'enable_service', 'send_reset_email', 'send_username_email')
  CHECK: (target_user_id IS NULL) <> (target_service_id IS NULL)

AUDIT_ENTRY_RUNS(#audit_entry_id, run_id)
  PK: (audit_entry_id, run_id)
  FK: #audit_entry_id → AUDIT_ENTRIES(id) ON DELETE RESTRICT
```

`AUDIT_ENTRIES.admin_id`, `target_user_id` and `AUDIT_ENTRY_RUNS.run_id` are copies, not foreign keys, so the entries survive the deletion of an account or a run ([RG35](business-rules.md#rg35), [RG36](business-rules.md#rg36)). The server never updates nor deletes audit rows.

## Indexes

Besides the primary and unique keys:

| Table | Index on | Used by |
|---|---|---|
| WORKFLOWS | `user_id` | The workflow list ([UC-W5](../use-cases/uc-w5-list-workflows.md)) |
| TRIGGER_STATES | `next_check_at` | The scheduler, to find what is due ([UC-X1](../use-cases/uc-x1-detect-action.md)) |
| SUBSCRIPTIONS | `watch_expires_at` | The daily renewal of push watches ([ADR 0004](../../decisions/0004-webhooks-for-event-detection.md)) |
| RUNS | `(workflow_id, started_at)` | The run history of a workflow ([UC-W8](../use-cases/uc-w8-run-history.md)) |
| RUNS | `finished_at` | The daily deletion after 15 days ([RG28](business-rules.md#rg28)) |
| PROCESSED_EVENTS | `processed_at` | The daily deletion after 15 days ([RG25](business-rules.md#rg25)) |
| NOTICES | `(user_id, seen_at)` | The unseen notices at sign-in ([UC-W10](../use-cases/uc-w10-failures-warnings.md)) |
| SESSIONS, ACCOUNT_TOKENS, PASSKEY_CHALLENGES | `expires_at` | Deleting expired rows |
| PASSKEYS | `user_id` | The user's list of passkeys ([UC-A10](../use-cases/uc-a10-add-passkey.md)) |
| SIGN_IN_LOCKS | `window_started_at` | Deleting windows older than 15 minutes that are not locked |
| AUDIT_ENTRIES | `created_at`, `target_user_id` | The audit log and its filters ([UC-M5](../use-cases/uc-m5-audit-log.md)) |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version, derived from the validated use cases. | Jean-Marc |
| 2026-12-07 | Passkeys and sign-in lockout added (UC-A10, UC-A11, UC-A3), from the former persistence page. | Jean-Marc |
| 2026-12-07 | Validated. Username characters checked; index for deleting processed events. | Jean-Marc |
| 2026-12-07 | Chapter renumbered from 4 to 2: the overview chapter is removed, and the backend chapter takes number 3. | Jean-Marc |
