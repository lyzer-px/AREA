# 2.3 MCD (modèle conceptuel de données)

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Chapter** | [2. Data model](README.md) |

Entities, attributes, and relationships derived from the [data dictionary](data-dictionary.md). Nullability, exact lengths, and descriptions are not repeated here: see [2.1](data-dictionary.md) for those.

Solid lines are relationships kept by a foreign key. Dashed lines are **copies**: the record keeps the other entity's id and name, without a foreign key, so it survives that entity's deletion ([RG26](business-rules.md#rg26), [RG36](business-rules.md#rg36)).

```mermaid
erDiagram
   USERS ||--o| GOOGLE_IDENTITIES : "signs in with"
   USERS ||--o{ SESSIONS : "opens"
   USERS ||--o{ ACCOUNT_TOKENS : "receives"
   USERS ||--o{ PASSKEYS : "signs in with"
   USERS |o--o{ PASSKEY_CHALLENGES : "is asked"
   USERS ||--o{ SUBSCRIPTIONS : "connects"
   SERVICES ||--o{ SUBSCRIPTIONS : "is connected through"
   USERS ||--o{ WORKFLOWS : "owns"
   WORKFLOWS ||--o| TRIGGER_STATES : "remembers"
   WORKFLOWS ||--o{ PROCESSED_EVENTS : "has handled"
   USERS |o--o{ TEMPLATES : "creates"
   USERS ||--o{ RUNS : "owns"
   RUNS ||--|{ RUN_STEPS : "is made of"
   USERS ||--o{ NOTICES : "is told by"
   RUNS |o--o{ NOTICES : "is reported by"
   SERVICES |o--o{ NOTICES : "is reported by"
   AUDIT_ENTRIES ||--o{ AUDIT_ENTRY_RUNS : "links to"
   WORKFLOWS |o..o{ RUNS : "is copied into"
   AUDIT_ENTRY_RUNS }o..o| RUNS : "keeps the id of"
   USERS |o..o{ AUDIT_ENTRIES : "is copied into"

   USERS {
      uuid id PK
      varchar username UK
      varchar email UK
      varchar password_hash
      varchar role
      varchar state
      timestamptz confirmed_at
      varchar language
      timestamptz created_at
      timestamptz updated_at
   }
   GOOGLE_IDENTITIES {
      uuid id PK
      uuid user_id FK, UK
      varchar subject UK
      varchar email
      timestamptz linked_at
   }
   SESSIONS {
      uuid id PK
      uuid user_id FK
      bytea token_hash UK "SHA-256"
      timestamptz created_at
      timestamptz expires_at
   }
   ACCOUNT_TOKENS {
      uuid id PK
      uuid user_id FK
      varchar purpose
      bytea token_hash UK "SHA-256"
      timestamptz created_at
      timestamptz expires_at
      timestamptz used_at
   }
   PASSKEYS {
      uuid id PK
      uuid user_id FK
      bytea credential_id UK
      bytea public_key
      bigint sign_count
      varchar name
      timestamptz created_at
      timestamptz last_used_at
   }
   PASSKEY_CHALLENGES {
      uuid id PK
      uuid user_id FK "null: sign-in"
      varchar purpose
      bytea challenge UK
      timestamptz expires_at
   }
   SIGN_IN_LOCKS {
      varchar identifier PK "username, or login typed"
      smallint failed_count
      timestamptz window_started_at
      timestamptz locked_until
   }
   SERVICES {
      varchar id PK "fixed key, e.g. github"
      boolean enabled
      text disabled_reason
      timestamptz updated_at
   }
   SUBSCRIPTIONS {
      uuid id PK
      uuid user_id FK
      varchar service_id FK
      varchar external_account_id
      varchar external_account_name
      varchar status
      bytea access_token "Encrypted"
      bytea refresh_token "Encrypted"
      timestamptz token_expires_at
      text scopes
      varchar watch_id
      timestamptz watch_expires_at
      timestamptz created_at
      timestamptz updated_at
   }
   WORKFLOWS {
      uuid id PK
      uuid user_id FK
      varchar name
      jsonb definition "nodes and connections"
      varchar status
      boolean enabled
      jsonb missing
      jsonb errors
      timestamptz created_at
      timestamptz updated_at
   }
   TRIGGER_STATES {
      uuid workflow_id PK, FK
      text cursor
      timestamptz next_check_at
      varchar external_hook_id
      timestamptz updated_at
   }
   PROCESSED_EVENTS {
      uuid workflow_id PK, FK
      varchar event_id PK
      timestamptz processed_at
   }
   TEMPLATES {
      uuid id PK
      uuid owner_id FK "null: predefined"
      varchar name
      text description
      jsonb definition
      timestamptz created_at
   }
   RUNS {
      uuid id PK
      uuid user_id FK
      uuid workflow_id "copy"
      varchar workflow_name "copy"
      varchar triggered_by
      varchar event_id
      varchar outcome
      varchar stop_reason
      timestamptz started_at
      timestamptz finished_at
   }
   RUN_STEPS {
      uuid id PK
      uuid run_id FK
      smallint position
      varchar node_id "copy"
      varchar node_type
      varchar service_id "copy"
      varchar operation "copy"
      varchar outcome
      varchar branch
      text error
      timestamptz started_at
      timestamptz finished_at
   }
   NOTICES {
      uuid id PK
      uuid user_id FK
      varchar kind
      uuid run_id FK
      varchar service_id FK
      timestamptz created_at
      timestamptz seen_at
   }
   AUDIT_ENTRIES {
      uuid id PK
      uuid admin_id "copy"
      varchar admin_username "copy"
      varchar action
      uuid target_user_id "copy"
      varchar target_username "copy"
      varchar target_service_id
      text reason
      boolean succeeded
      timestamptz created_at
   }
   AUDIT_ENTRY_RUNS {
      uuid audit_entry_id PK, FK
      uuid run_id PK "kept id"
   }
```

## Cardinalities

| Relationship | Reads as |
|---|---|
| USERS – GOOGLE_IDENTITIES | A user has zero or one Google identity; an identity belongs to exactly one user ([RG6](business-rules.md#rg6)) |
| USERS – PASSKEYS | A user has zero to 10 passkeys; a passkey belongs to exactly one user ([RG37](business-rules.md#rg37)) |
| SIGN_IN_LOCKS | No relationship: a lock is kept per username typed, even one no account has ([RG40](business-rules.md#rg40)) |
| USERS – SUBSCRIPTIONS – SERVICES | A user connects zero or more services, at most once each ([RG14](business-rules.md#rg14)) |
| WORKFLOWS – TRIGGER_STATES | A workflow has zero or one trigger state: none until its trigger first runs |
| USERS – TEMPLATES | A template has zero or one owner: none for a predefined template ([RG30](business-rules.md#rg30)) |
| RUNS – RUN_STEPS | A run has one or more steps: at least the trigger |
| RUNS – NOTICES | A notice is about zero or one run: none for `reconnect` |
| WORKFLOWS ⋯ RUNS | A copy: the run keeps the workflow's id and name ([RG26](business-rules.md#rg26)) |
| AUDIT_ENTRY_RUNS ⋯ RUNS | A copy: the link keeps the run's id ([RG36](business-rules.md#rg36)) |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version, derived from the validated use cases. | Jean-Marc |
| 2026-12-07 | Passkeys and sign-in lockout added (UC-A10, UC-A11, UC-A3), from the former persistence page. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
| 2026-12-07 | Chapter renumbered from 4 to 2: the overview chapter is removed, and the backend chapter takes number 3. | Jean-Marc |
