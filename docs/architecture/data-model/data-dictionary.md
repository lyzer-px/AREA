# 2.1 Data dictionary

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Chapter** | [2. Data model](README.md) |

All attributes across all entities, their type, meaning, and nullability. Entities and relationships are derived from this dictionary in [2.3 MCD](mcd.md). The rules (RG) are in [2.2 Business rules](business-rules.md).

## Accounts

<a id="users"></a>**USERS**

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| username | VARCHAR(30) | Sign-in and display name, unique without regard to case ([RG1](business-rules.md#rg1), [UC-A1](../use-cases/uc-a1-register.md#username-rules)). Generated from the email for accounts created with Google ([RG5](business-rules.md#rg5)) | No |
| email | VARCHAR(254) | Email address, unique without regard to case ([RG2](business-rules.md#rg2)) | No |
| password_hash | VARCHAR(255) | Argon2id hash ([RG3](business-rules.md#rg3)). Never returned, never logged | Yes: null for an account that only signs in with Google ([RG5](business-rules.md#rg5)) |
| role | VARCHAR(10) | `user` or `admin` | No |
| state | VARCHAR(10) | `active`, `disabled` or `banned` ([RG32](business-rules.md#rg32)) | No |
| confirmed_at | TIMESTAMPTZ | When the email was confirmed ([UC-A2](../use-cases/uc-a2-confirm-account.md)). Null means unconfirmed | Yes |
| language | VARCHAR(2) | `en` or `fr`, `en` by default ([RG8](business-rules.md#rg8)) | No |
| created_at | TIMESTAMPTZ | Account creation | No |
| updated_at | TIMESTAMPTZ | Last change to the account | No |

<a id="google_identities"></a>**GOOGLE_IDENTITIES**

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| user_id | UUID (FK → USERS) | The account this Google identity signs in to. At most one per account ([RG6](business-rules.md#rg6)) | No |
| subject | VARCHAR(255) | Google's stable identifier of the person (the `sub` claim), unique ([RG6](business-rules.md#rg6)) | No |
| email | VARCHAR(254) | The Google email when the identity was linked, shown in the account settings ([UC-A9](../use-cases/uc-a9-link-google.md)) | No |
| linked_at | TIMESTAMPTZ | When the identity was linked | No |

<a id="sessions"></a>**SESSIONS**

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| user_id | UUID (FK → USERS) | Signed-in user | No |
| token_hash | BYTEA | SHA-256 of the session token, unique. The token itself is never stored ([RG9](business-rules.md#rg9)) | No |
| created_at | TIMESTAMPTZ | Sign-in time | No |
| expires_at | TIMESTAMPTZ | `created_at` + 7 days ([RG10](business-rules.md#rg10)) | No |

<a id="account_tokens"></a>**ACCOUNT_TOKENS**

Single-use links sent by email: account confirmation and password reset.

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| user_id | UUID (FK → USERS) | Account the link is for | No |
| purpose | VARCHAR(20) | `confirm_email` or `reset_password` | No |
| token_hash | BYTEA | SHA-256 of the token in the link, unique | No |
| created_at | TIMESTAMPTZ | When the link was sent | No |
| expires_at | TIMESTAMPTZ | 24 hours after `created_at` for `confirm_email`, 1 hour for `reset_password` ([RG12](business-rules.md#rg12)) | No |
| used_at | TIMESTAMPTZ | When the link was used. Null while unused ([RG13](business-rules.md#rg13)) | Yes |

<a id="passkeys"></a>**PASSKEYS**

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| user_id | UUID (FK → USERS) | Account the passkey signs in to. Up to 10 per account ([RG37](business-rules.md#rg37)) | No |
| credential_id | BYTEA | The passkey's id, chosen by the device, unique ([RG37](business-rules.md#rg37)) | No |
| public_key | BYTEA | The passkey's public key, used to check signatures. The private key is never sent to AREA | No |
| sign_count | BIGINT | Last sign counter received ([RG38](business-rules.md#rg38)) | No |
| name | VARCHAR(50) | Name given by the user, such as `Laptop` | No |
| created_at | TIMESTAMPTZ | When the passkey was added ([UC-A10](../use-cases/uc-a10-add-passkey.md)) | No |
| last_used_at | TIMESTAMPTZ | Last sign-in with it ([UC-A11](../use-cases/uc-a11-sign-in-passkey.md)) | Yes: null until first used |

<a id="passkey_challenges"></a>**PASSKEY_CHALLENGES**

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| user_id | UUID (FK → USERS) | The user adding a passkey | Yes: null for a sign-in, where the user is not known yet |
| purpose | VARCHAR(10) | `register` or `sign_in` | No |
| challenge | BYTEA | Random value the device must sign, unique | No |
| expires_at | TIMESTAMPTZ | 5 minutes after creation ([RG39](business-rules.md#rg39)) | No |

<a id="sign_in_locks"></a>**SIGN_IN_LOCKS**

Failed password sign-ins, counted per account: its username, or the login typed when no account has it, whether it exists or not ([RG40](business-rules.md#rg40)).

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| identifier | VARCHAR(254) (PK) | The account's username in lower case, or the login typed when no account has it (an email can be longer than a username) | No |
| failed_count | SMALLINT | Failed attempts in the current window | No |
| window_started_at | TIMESTAMPTZ | First failure of the current 15-minute window | No |
| locked_until | TIMESTAMPTZ | End of the lock | Yes: null while not locked |

## Services

<a id="services"></a>**SERVICES**

The services the server code defines, with the state an admin can change. Their Actions and REActions are in the code, not in the database.

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | VARCHAR(32) (PK) | Fixed service key, such as `github` ([UC-S1](../use-cases/uc-s1-browse-catalogue.md#identifiers)) | No |
| enabled | BOOLEAN | False when an admin disabled the service ([UC-M3](../use-cases/uc-m3-disable-service.md)) | No |
| disabled_reason | TEXT | Reason given by the admin | Yes: null while enabled |
| updated_at | TIMESTAMPTZ | Last change of state | No |

<a id="subscriptions"></a>**SUBSCRIPTIONS**

A user's connection to a service: the delegated access AREA uses for their workflows.

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| user_id | UUID (FK → USERS) | Owner | No |
| service_id | VARCHAR(32) (FK → SERVICES) | Connected service. At most one connection per user and service ([RG14](business-rules.md#rg14)) | No |
| external_account_id | VARCHAR(255) | The account's identifier at the service, used to refuse reconnecting with another account ([RG17](business-rules.md#rg17)) | No |
| external_account_name | VARCHAR(255) | The account's name at the service, shown to the user, such as `jm-github` | No |
| status | VARCHAR(10) | `active` or `revoked` ([UC-X4](../use-cases/uc-x4-mark-revoked.md)) | No |
| access_token | BYTEA | Access token, encrypted ([RG15](business-rules.md#rg15)) | No |
| refresh_token | BYTEA | Refresh token, encrypted | Yes: some services give none |
| token_expires_at | TIMESTAMPTZ | Expiry of the access token ([UC-X3](../use-cases/uc-x3-refresh-token.md)) | Yes: some tokens do not expire |
| scopes | TEXT | Permissions granted, as returned by the service | No |
| watch_id | VARCHAR(255) | Identifier of the push watch or channel at the service (Gmail, Google Calendar) | Yes: null for services without push |
| watch_expires_at | TIMESTAMPTZ | Expiry of the watch, renewed before it ([ADR 0004](../../decisions/0004-webhooks-for-event-detection.md)) | Yes |
| created_at | TIMESTAMPTZ | First connection | No |
| updated_at | TIMESTAMPTZ | Last change, such as a token refresh or a reconnection | No |

## Workflows

<a id="workflows"></a>**WORKFLOWS**

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| user_id | UUID (FK → USERS) | Owner | No |
| name | VARCHAR(100) | Name given by the user ([RG19](business-rules.md#rg19)) | No |
| definition | JSONB | Nodes and connections, with the format `version` ([ADR 0016](../../decisions/0016-workflows-as-graphs.md)). Contains no credentials | No |
| status | VARCHAR(10) | `complete`, `draft` or `invalid`, set by the server at every save ([RG20](business-rules.md#rg20)) | No |
| enabled | BOOLEAN | Whether the user switched the workflow on ([RG21](business-rules.md#rg21)) | No |
| missing | JSONB | What makes it a draft: empty required fields, services not connected ([UC-W3](../use-cases/uc-w3-save-workflow.md#statuses)) | No: an empty list when nothing is missing |
| errors | JSONB | What makes it invalid: broken rules, unknown keys, bad defaults | No: an empty list when there is no error |
| created_at | TIMESTAMPTZ | Creation | No |
| updated_at | TIMESTAMPTZ | Last save | No |

<a id="trigger_states"></a>**TRIGGER_STATES**

What a workflow's trigger remembers between two events. Dropped when the trigger changes or the workflow is deleted ([RG24](business-rules.md#rg24)).

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| workflow_id | UUID (PK, FK → WORKFLOWS) | The workflow, one state per workflow | No |
| cursor | TEXT | Position at the service for polling and push, such as `historyId:91240`. For a time block, the anchor its due times count from, in RFC 3339: the time it was armed, so they never drift | Yes: null before the first check |
| next_check_at | TIMESTAMPTZ | Next check of a polling trigger, or next due time of a time block ([UC-X1](../use-cases/uc-x1-detect-action.md#poll-times)) | Yes: null for webhook and push triggers |
| external_hook_id | VARCHAR(255) | Identifier of the webhook registered at the service, such as a GitHub hook id | Yes: null when no webhook is registered |
| updated_at | TIMESTAMPTZ | Last change | No |

<a id="processed_events"></a>**PROCESSED_EVENTS**

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| workflow_id | UUID (PK, FK → WORKFLOWS) | Workflow the event was handled for | No |
| event_id | VARCHAR(255) (PK) | The event's identifier at the service, such as GitHub's delivery id ([RG25](business-rules.md#rg25)) | No |
| processed_at | TIMESTAMPTZ | When the event started a run. The row is deleted 15 days later ([RG25](business-rules.md#rg25)) | No |

<a id="templates"></a>**TEMPLATES**

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| owner_id | UUID (FK → USERS) | The user who made it ([UC-T5](../use-cases/uc-t5-create-template.md)) | Yes: null for a predefined template, shared by everyone ([RG30](business-rules.md#rg30)) |
| name | VARCHAR(100) | Template name | No |
| description | TEXT | What the template does | No |
| definition | JSONB | Nodes and connections, as in WORKFLOWS, without credentials | No |
| created_at | TIMESTAMPTZ | Creation | No |

## Runs and notices

<a id="runs"></a>**RUNS**

A run record is a snapshot: it copies what it needs instead of pointing to the workflow ([RG26](business-rules.md#rg26)).

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| user_id | UUID (FK → USERS) | Owner of the workflow when it ran | No |
| workflow_id | UUID | Copy of the workflow's id. Not a foreign key: the workflow may be deleted | No |
| workflow_name | VARCHAR(100) | Copy of the workflow's name at the time of the run | No |
| triggered_by | VARCHAR(255) | Short description of the event, such as `Issue #12 opened` | No |
| event_id | VARCHAR(255) | The event's identifier at the service | Yes: null for time blocks |
| outcome | VARCHAR(10) | `running`, `succeeded`, `partial`, `failed` or `stopped` ([UC-X2](../use-cases/uc-x2-run-workflow.md)) | No |
| stop_reason | VARCHAR(30) | Why a run was stopped, such as `access_revoked` | Yes: null unless stopped |
| started_at | TIMESTAMPTZ | Start of the run | No |
| finished_at | TIMESTAMPTZ | End of the run | Yes: null while running |

<a id="run_steps"></a>**RUN_STEPS**

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| run_id | UUID (FK → RUNS) | The run | No |
| position | SMALLINT | Order of the step in the run, from 0 | No |
| node_id | VARCHAR(64) | Copy of the node's id in the definition, such as `notify` | No |
| node_type | VARCHAR(10) | `trigger`, `reaction` or `condition` | No |
| service_id | VARCHAR(32) | Copy of the service key. Not a foreign key | Yes: null for a condition |
| operation | VARCHAR(64) | Copy of the Action or REAction id, such as `send_message` | Yes: null for a condition |
| outcome | VARCHAR(10) | `succeeded`, `failed` or `not_run` | No |
| branch | VARCHAR(4) | `then` or `else`: the branch a condition followed | Yes: null for other nodes |
| error | TEXT | Error message, without secrets | Yes: null unless failed |
| started_at | TIMESTAMPTZ | Start of the step | Yes: null if not run |
| finished_at | TIMESTAMPTZ | End of the step | Yes: null if not run |

The data published by the nodes is not stored ([RG27](business-rules.md#rg27)).

<a id="notices"></a>**NOTICES**

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| user_id | UUID (FK → USERS) | User to tell | No |
| kind | VARCHAR(15) | `run_failed`, `run_stopped`, `run_partial` or `reconnect` ([UC-W10](../use-cases/uc-w10-failures-warnings.md)) | No |
| run_id | UUID (FK → RUNS) | The run the notice is about | Yes: null for `reconnect`, or once the run record is deleted |
| service_id | VARCHAR(32) (FK → SERVICES) | The service to reconnect | Yes: null unless `reconnect` |
| created_at | TIMESTAMPTZ | When the notice was raised | No |
| seen_at | TIMESTAMPTZ | When the user opened or dismissed it | Yes: null while unseen |

## Administration

<a id="audit_entries"></a>**AUDIT_ENTRIES**

Entries are never changed or deleted ([RG35](business-rules.md#rg35)). They copy the names they show, so they stay readable after an account is deleted.

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| id | UUID (PK) | Unique identifier | No |
| admin_id | UUID | Copy of the admin's id. Not a foreign key | No |
| admin_username | VARCHAR(30) | Copy of the admin's username | No |
| action | VARCHAR(30) | `disable_user`, `enable_user`, `ban_user`, `lift_ban`, `disable_service`, `enable_service`, `send_reset_email` or `send_username_email` | No |
| target_user_id | UUID | Copy of the user's id | Yes: null when the target is a service |
| target_username | VARCHAR(30) | Copy of the user's username | Yes: null when the target is a service |
| target_service_id | VARCHAR(32) | The service's key | Yes: null when the target is a user |
| reason | TEXT | Reason given by the admin | Yes: optional for emails |
| succeeded | BOOLEAN | False when the action failed, such as an email that could not be sent ([UC-M4](../use-cases/uc-m4-send-account-email.md), 4a) | No |
| created_at | TIMESTAMPTZ | When the action happened | No |

<a id="audit_entry_runs"></a>**AUDIT_ENTRY_RUNS**

| Attribute | Type | Description | Nullable |
|---|---|---|---|
| audit_entry_id | UUID (PK, FK → AUDIT_ENTRIES) | The audit entry | No |
| run_id | UUID (PK) | A run linked to the entry, as evidence. Not a foreign key: the entry keeps the id if the run is deleted with its account ([RG36](business-rules.md#rg36)) | No |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version, derived from the validated use cases. | Jean-Marc |
| 2026-12-07 | Passkeys and sign-in lockout added (UC-A10, UC-A11, UC-A3), from the former persistence page. | Jean-Marc |
| 2026-12-07 | Validated. Processed events are kept 15 days. | Jean-Marc |
| 2026-12-07 | Chapter renumbered from 4 to 2: the overview chapter is removed, and the backend chapter takes number 3. | Jean-Marc |
| 2026-12-10 | `TRIGGER_STATES.cursor` holds a time block's anchor (AREA-309). | Liam |
