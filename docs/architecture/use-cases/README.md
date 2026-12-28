# 1. Use cases

| | |
|---|---|
| **Status** | Draft - open questions at the end |
| **Last updated** | 2026-12-05 |
| **Owner** | Jean-Marc |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

This page lists what each actor can do with AREA, described from outside, with no technology. Each use case later becomes one method of the server's application layer, one or more routes, and one or more screens. [n8n](https://n8n.io) served as the reference product.

## Inputs and outputs

Each page shows the data a use case takes in and gives back, as JSON, or NA when there is none. The values are examples, and the shapes show what data flows, not the final API format. For a signed-in actor, the session token is implied and not repeated in the inputs. Secrets such as passwords and tokens are masked.

## Actors

| Actor | Who | Clients |
|---|---|---|
| Visitor | Someone not signed in | Web, mobile |
| User | A signed-in account | Web for everything; mobile without building workflows ([MO3](../../requirements/constraints.md#mo3)) |
| Admin | A user with the admin role | Web |
| Clock | Time passing: time blocks and polling intervals | Server only |
| External service | GitHub, Gmail, Google Calendar, Discord, Spotify: sends webhooks and answers polls | Server only |
| Identity provider | Google, for OpenID Connect sign-in | Server only |

```mermaid
flowchart LR
    V(["Visitor"])
    U(["User"])
    A(["Admin"])
    C(["Clock"])
    E(["External service"])
    G(["Identity provider"])

    subgraph AREA
        ACC["Account<br/>UC-A1 to UC-A12"]
        SRV["Services<br/>UC-S1 to UC-S4"]
        WF["Workflows<br/>UC-W1 to UC-W11"]
        TPL["Templates<br/>UC-T1 to UC-T5"]
        ADM["Administration<br/>UC-M1 to UC-M5"]
        SYS["System<br/>UC-X1 to UC-X5"]
    end

    V --> ACC
    U --> ACC & SRV & WF & TPL
    A --> ADM
    C --> SYS
    E --> SYS
    G --> ACC
    U -. "is also" .- A
```

An admin is also a user and can do everything a user can.

## Summary

| ID | Use case | Actor | Clients |
|---|---|---|---|
| [UC-A1](uc-a1-register.md) | Register with a username and a password | Visitor | Web, mobile |
| [UC-A2](uc-a2-confirm-account.md) | Confirm the account | Visitor | Web |
| [UC-A3](uc-a3-sign-in-local.md) | Sign in with a username or an email and a password | Visitor | Web, mobile |
| [UC-A4](uc-a4-sign-in-google.md) | Sign in with Google | Visitor | Web, mobile |
| [UC-A5](uc-a5-sign-out.md) | Sign out | User | Web, mobile |
| [UC-A6](uc-a6-reset-password.md) | Reset a forgotten password | Visitor | Web, mobile |
| [UC-A7](uc-a7-choose-language.md) | Choose the language | Visitor, User | Web, mobile |
| [UC-A8](uc-a8-set-server-address.md) | Set the server address | Visitor | Mobile |
| [UC-A9](uc-a9-link-google.md) | Link Google to an existing account | User | Web |
| [UC-A10](uc-a10-add-passkey.md) | Add a passkey | User | Web |
| [UC-A11](uc-a11-sign-in-passkey.md) | Sign in with a passkey | Visitor | Web |
| [UC-A12](uc-a12-delete-account.md) | Delete my account | User | Web, mobile |
| [UC-S1](uc-s1-browse-catalogue.md) | Browse the catalogue | User | Web, mobile |
| [UC-S2](uc-s2-connect-service.md) | Connect a service | User | Web |
| [UC-S3](uc-s3-disconnect-service.md) | Disconnect a service | User | Web |
| [UC-S4](uc-s4-reconnect-service.md) | Reconnect a service whose access was revoked | User | Web |
| [UC-W1](uc-w1-create-workflow.md) | Create a workflow | User | Web |
| [UC-W2](uc-w2-map-data.md) | Map data between nodes | User | Web |
| [UC-W3](uc-w3-save-workflow.md) | Save a workflow | User | Web |
| [UC-W4](uc-w4-edit-workflow.md) | Edit a workflow | User | Web |
| [UC-W5](uc-w5-list-workflows.md) | List my workflows | User | Web, mobile |
| [UC-W6](uc-w6-enable-disable-workflow.md) | Enable or disable a workflow | User | Web, mobile |
| [UC-W7](uc-w7-delete-workflow.md) | Delete a workflow | User | Web |
| [UC-W8](uc-w8-run-history.md) | View a workflow's run history | User | Web, mobile |
| [UC-W9](uc-w9-view-run.md) | View one run | User | Web, mobile |
| [UC-W10](uc-w10-failures-warnings.md) | See failures and warnings | User | Web, mobile |
| [UC-W11](uc-w11-run-now.md) | Run a workflow now | User | Web |
| [UC-T1](uc-t1-browse-templates.md) | Browse the templates | User | Web |
| [UC-T2](uc-t2-add-template.md) | Start a workflow from a template | User | Web |
| [UC-T3](uc-t3-copy-json.md) | Copy a workflow's JSON | User | Web |
| [UC-T4](uc-t4-import-json.md) | Import a workflow from JSON | User | Web |
| [UC-T5](uc-t5-create-template.md) | Create my own template | User | Web |
| [UC-M1](uc-m1-inspect-users.md) | Inspect users and their workflows | Admin | Web |
| [UC-M2](uc-m2-disable-ban-user.md) | Disable or ban a user | Admin | Web |
| [UC-M3](uc-m3-disable-service.md) | Disable a service | Admin | Web |
| [UC-M4](uc-m4-send-account-email.md) | Send a user an account email | Admin | Web |
| [UC-M5](uc-m5-audit-log.md) | Read the audit log | Admin | Web |
| [UC-X1](uc-x1-detect-action.md) | Detect an Action | Clock, External service | Server |
| [UC-X2](uc-x2-run-workflow.md) | Run a workflow | Clock, External service, User (UC-W11) | Server |
| [UC-X3](uc-x3-refresh-token.md) | Refresh an access token | Clock | Server |
| [UC-X4](uc-x4-mark-revoked.md) | Mark access as revoked | Clock | Server |
| [UC-X5](uc-x5-report-health.md) | Report the server's health | Clock, Admin | Server |

## Account

### UC-A1. Register with a username and a password

Full description: [UC-A1](uc-a1-register.md).

The visitor chooses a username, enters an email and a password, and submits. The server creates the account as unconfirmed and sends a confirmation email ([UC-A2](uc-a2-confirm-account.md)). An unconfirmed account cannot sign in. A username already taken is refused. An email already in use gets the same answer as a success, so nobody can test which emails have an account. Traces to [B4](../../requirements/constraints.md#b4), [D1](../../requirements/constraints.md#d1).

### UC-A2. Confirm the account

Full description: [UC-A2](uc-a2-confirm-account.md).

The visitor opens the link from the confirmation email. The server checks the single-use token, marks the account as confirmed, and the visitor can sign in. An expired or already used link is refused, and the visitor can ask for a new email. Traces to [B4](../../requirements/constraints.md#b4).

### UC-A3. Sign in with a username or an email and a password

Full description: [UC-A3](uc-a3-sign-in-local.md).

The visitor enters a username and a password. If they match a confirmed, enabled and unbanned account, the server opens a session and returns its token. A wrong password, an unconfirmed account and a disabled account each get a clear message, and 5 failures in 15 minutes lock password sign-in for that username for 15 minutes. Traces to [B4](../../requirements/constraints.md#b4), [MO5](../../requirements/constraints.md#mo5), [X12](../../requirements/constraints.md#x12).

### UC-A4. Sign in with Google

Full description: [UC-A4](uc-a4-sign-in-google.md).

The visitor clicks "Sign in with Google". AREA sends them to Google, which checks who they are and returns a signed proof of identity (OpenID Connect). The server finds the account linked to that Google identity, or creates one on the first sign-in, and opens a session. If the visitor cancels at Google, they come back to the sign-in screen. This is single sign-on: AREA never sees the Google password. It works on mobile as well as on the web. Traces to [B5](../../requirements/constraints.md#b5), [MO5](../../requirements/constraints.md#mo5).

### UC-A5. Sign out

Full description: [UC-A5](uc-a5-sign-out.md).

The user signs out. The server ends the session, so its token stops working, and the client forgets it. Traces to [B4](../../requirements/constraints.md#b4).

### UC-A6. Reset a forgotten password

Full description: [UC-A6](uc-a6-reset-password.md).

The visitor enters their email. If an account matches, the server sends a single-use reset link; the answer is the same either way, so nobody can test which emails have an account. The visitor opens the link, chooses a new password, and every open session of the account ends. An expired or used link is refused. Traces to [B4](../../requirements/constraints.md#b4).

### UC-A7. Choose the language

Full description: [UC-A7](uc-a7-choose-language.md).

The visitor or user picks English or French (English is the default). The whole interface switches, from registration to workflow creation, and the choice is kept on the device; for a signed-in user it is also stored in the account, so it follows them across devices and sets the language of their emails. Traces to [W4](../../requirements/constraints.md#w4), [MO4](../../requirements/constraints.md#mo4).

### UC-A8. Set the server address

Full description: [UC-A8](uc-a8-set-server-address.md).

On mobile only. The visitor types the address of the AREA server, for example `http://192.168.1.20:8080` for a laptop on the same Wi-Fi. The app calls a public endpoint to check that an AREA server answers there, then saves the address on the phone; every later call uses it. If nothing answers, the previous address is kept. Changing the address signs the user out, because their session belongs to the old server. The field is pre-filled with the production address. The server has no part in it. Traces to [MO2](../../requirements/constraints.md#mo2).

### UC-A9. Link Google to an existing account

Full description: [UC-A9](uc-a9-link-google.md).

A user who registered with a username and a password links their Google identity, so they can then sign in either way. The Google identity must not already belong to another account. Unlinking is not offered in the MVP. An account created with Google can add a password only through the reset path ([UC-A6](uc-a6-reset-password.md)). Traces to [B5](../../requirements/constraints.md#b5), [D1](../../requirements/constraints.md#d1).

### UC-A10. Add a passkey

Full description: [UC-A10](uc-a10-add-passkey.md).

A signed-in user registers a passkey from their device or password manager, confirmed with a fingerprint, face or PIN. AREA keeps only its public key. Up to 10 per account; a passkey can be removed. Web only. Traces to [F-04](../../requirements/coverage.md#f-04).

### UC-A11. Sign in with a passkey

Full description: [UC-A11](uc-a11-sign-in-passkey.md).

The visitor picks a passkey saved for AREA and confirms on their device. The server checks the signature with the stored public key, and opens a session with the same rules as a password sign-in. Traces to [F-04](../../requirements/coverage.md#f-04).

### UC-A12. Delete my account

Full description: [UC-A12](uc-a12-delete-account.md).

The user confirms with their password, Google or a passkey. The server revokes the service tokens, then deletes the account and everything it owns, at once and for good. Only the audit entries remain, with their copied names. The last admin cannot delete their account. Traces to [D1](../../requirements/constraints.md#d1).

## Services

### UC-S1. Browse the catalogue

Full description: [UC-S1](uc-s1-browse-catalogue.md).

The user sees every service AREA supports, with its Actions (events AREA can detect) and REActions (tasks AREA can perform), and which ones they have connected. The clients read the catalogue from the server and hard-code none of it. Traces to [B13](../../requirements/constraints.md#b13).

### UC-S2. Connect a service

Full description: [UC-S2](uc-s2-connect-service.md).

The user picks a service and clicks Connect. AREA sends them to the service's consent page, where they allow AREA to act for them. The server stores the delegated credentials, encrypted, as an active subscription. Connecting is not signing in: it gives AREA permission to act in the service, not proof of who the user is. If the user refuses consent, nothing is stored. Traces to [B6](../../requirements/constraints.md#b6), [D1](../../requirements/constraints.md#d1).

### UC-S3. Disconnect a service

Full description: [UC-S3](uc-s3-disconnect-service.md).

The user disconnects a service. The server deletes the stored credentials and, where the service allows it, revokes them at the provider. The workflows that use the service cannot run any more, and the user is told which ones before confirming. Traces to [B6](../../requirements/constraints.md#b6), [D1](../../requirements/constraints.md#d1).

### UC-S4. Reconnect a service whose access was revoked

Full description: [UC-S4](uc-s4-reconnect-service.md).

AREA lost access to a service ([UC-X4](uc-x4-mark-revoked.md)), for example because the user revoked it in their Google or GitHub settings. The user sees a "Reconnect" notice, goes through the service's consent page again, and the server replaces the credentials **in the same subscription** and sets it back to active. The workflows that point to it run again at their next trigger, with nothing to rebuild. If the user refuses consent, the subscription stays revoked. The notice is shown on mobile too, but reconnecting happens on the web. Traces to [B6](../../requirements/constraints.md#b6), [D1](../../requirements/constraints.md#d1).

## Workflows

### UC-W1. Create a workflow

Full description: [UC-W1](uc-w1-create-workflow.md).

In the web builder, the user picks a trigger (an Action or a time block), then adds reactions and conditions. A node can lead to several parallel branches, and a condition, with its `if` and `else` branches, can hold another. Each node's fields are filled from what its type declares. Building workflows is not possible on mobile. Traces to [B9](../../requirements/constraints.md#b9), [W2](../../requirements/constraints.md#w2).

### UC-W2. Map data between nodes

Full description: [UC-W2](uc-w2-map-data.md).

In a node's field, the user inserts a value published by an earlier node, such as `{{ gmail.subject }}`, by choosing it from a list of the keys available at that point. Substitution only copies data: it never evaluates code. Traces to [B11](../../requirements/constraints.md#b11), [B12](../../requirements/constraints.md#b12).

### UC-W3. Save a workflow

Full description: [UC-W3](uc-w3-save-workflow.md).

The user saves. The server checks the structure and every key path. A workflow with an error, such as an unknown key, is stored as **invalid**; one with a required field still empty, or a service not yet connected, is stored as a **draft**. Neither can be enabled, and the problems are listed. Otherwise it is stored as **complete**. Only a document the server cannot read is refused, with nothing stored. Traces to [B10](../../requirements/constraints.md#b10), [D2](../../requirements/constraints.md#d2).

### UC-W4. Edit a workflow

Full description: [UC-W4](uc-w4-edit-workflow.md).

The user opens one of their workflows in the builder, changes it, and saves it again with the same checks as [UC-W3](uc-w3-save-workflow.md). A run already in progress finishes with the version it started with. Traces to [B10](../../requirements/constraints.md#b10), [D2](../../requirements/constraints.md#d2).

### UC-W5. List my workflows

Full description: [UC-W5](uc-w5-list-workflows.md).

The user sees their workflows, each with its name, trigger, status (complete, draft or invalid), whether it is enabled, last run and any reconnect notice. Traces to [MO3](../../requirements/constraints.md#mo3).

### UC-W6. Enable or disable a workflow

Full description: [UC-W6](uc-w6-enable-disable-workflow.md).

The user switches a workflow on or off. Only a complete workflow can be enabled. A disabled workflow keeps its hook state but never runs. Traces to [MO3](../../requirements/constraints.md#mo3).

### UC-W7. Delete a workflow

Full description: [UC-W7](uc-w7-delete-workflow.md).

The user deletes a workflow after confirming. It stops running, and its hook state goes with it. Traces to [D2](../../requirements/constraints.md#d2).

### UC-W8. View a workflow's run history

Full description: [UC-W8](uc-w8-run-history.md).

The user sees the past runs of a workflow, most recent first, each with its time and outcome (succeeded, partial, failed or stopped). Runs are kept 15 days. Traces to [D4](../../requirements/constraints.md#d4), [MO3](../../requirements/constraints.md#mo3).

### UC-W9. View one run

Full description: [UC-W9](uc-w9-view-run.md).

The user opens a run and sees each node in order: whether it ran, its outcome, and the error if it failed. The data published by the nodes is not shown. While the app is open, a run in progress updates live. Traces to [D4](../../requirements/constraints.md#d4), [MO3](../../requirements/constraints.md#mo3).

### UC-W10. See failures and warnings

Full description: [UC-W10](uc-w10-failures-warnings.md).

Failed and stopped runs, and services that need reconnecting, are shown live while the app is open, otherwise at the next sign-in, until the user has seen them. No email is sent for failures. Traces to [D4](../../requirements/constraints.md#d4).

### UC-W11. Run a workflow now

Full description: [UC-W11](uc-w11-run-now.md).

The user starts a run of a complete workflow by hand, on or off, without waiting for its trigger, then reads it. One run of a workflow at a time. Traces to [B9](../../requirements/constraints.md#b9).

## Templates

### UC-T1. Browse the templates

Full description: [UC-T1](uc-t1-browse-templates.md).

The user sees the predefined templates available to every account, and the templates they made themselves, with what each one does and which services it needs. They can delete their own. Traces to [ENG-TEMPLATES](../../requirements/features.md#eng-templates).

### UC-T2. Start a workflow from a template

Full description: [UC-T2](uc-t2-add-template.md).

The user picks a template, and the builder opens filled with it. Nothing is stored yet. The user must name the workflow, can change it, and saves it; a service that is not connected makes it a draft. Traces to [X16](../../requirements/constraints.md#x16).

### UC-T3. Copy a workflow's JSON

Full description: [UC-T3](uc-t3-copy-json.md).

The user copies a workflow to the clipboard in one action, to share it with someone. The JSON follows the documented, versioned format and contains no credentials or tokens. Traces to [X15](../../requirements/constraints.md#x15), [X18](../../requirements/constraints.md#x18).

### UC-T4. Import a workflow from JSON

Full description: [UC-T4](uc-t4-import-json.md).

The user pastes JSON. The server checks it as a save would; invalid JSON is rejected and nothing is loaded. Valid JSON opens in the builder, where the user can change it, then saves it. Traces to [X16](../../requirements/constraints.md#x16), [X17](../../requirements/constraints.md#x17), [X18](../../requirements/constraints.md#x18).

### UC-T5. Create my own template

Full description: [UC-T5](uc-t5-create-template.md).

The user saves one of their workflows as a template, with a name and a description. The template is a copy without credentials, visible only to them, and listed with the other templates. Traces to [ENG-TEMPLATES](../../requirements/features.md#eng-templates), [X15](../../requirements/constraints.md#x15).

## Administration

### UC-M1. Inspect users and their workflows

Full description: [UC-M1](uc-m1-inspect-users.md).

The admin lists the users and opens one to see their account state, their connected services and their workflows, with the runs. Delegated tokens are never shown. Traces to [X11](../../requirements/constraints.md#x11), [X13](../../requirements/constraints.md#x13).

### UC-M2. Disable or ban a user

Full description: [UC-M2](uc-m2-disable-ban-user.md).

The admin disables or bans a user. The user can no longer sign in, and their open sessions end immediately. The action is recorded in the audit log. Traces to [X12](../../requirements/constraints.md#x12), [X14](../../requirements/constraints.md#x14).

### UC-M3. Disable a service

Full description: [UC-M3](uc-m3-disable-service.md).

The admin disables a service for everyone. Every workflow that depends on it stops triggering, and the service cannot be connected until it is enabled again. The action is recorded. Traces to [X12](../../requirements/constraints.md#x12), [X14](../../requirements/constraints.md#x14).

### UC-M4. Send a user an account email

Full description: [UC-M4](uc-m4-send-account-email.md).

The admin sends a user a password reset email or an email with their username. The admin never sees or sets the password. The action is recorded. Traces to [ENG-ADMIN](../../requirements/features.md#eng-admin), [X14](../../requirements/constraints.md#x14).

### UC-M5. Read the audit log

Full description: [UC-M5](uc-m5-audit-log.md).

The admin reads every state-changing admin action: who, what, on whom and when, with links to the related execution records. Traces to [X14](../../requirements/constraints.md#x14).

## System

### UC-X1. Detect an Action

Full description: [UC-X1](uc-x1-detect-action.md).

With no client open, hooks watch for the events that trigger enabled workflows: by receiving a webhook or a push, by polling the service at the poll times set on the trigger, or when a time block is due. Each event is identified, and its identifier or a cursor is stored, so the same event never starts a workflow twice. Polling works for every hook; webhooks are an optimisation. Traces to [B7](../../requirements/constraints.md#b7), [B8](../../requirements/constraints.md#b8), [D3](../../requirements/constraints.md#d3), [SV3](../../requirements/constraints.md#sv3).

### UC-X2. Run a workflow

Full description: [UC-X2](uc-x2-run-workflow.md).

When its trigger fires, the engine checks access to every service the workflow uses, then runs the nodes in order, substituting the data between them, and follows one branch of the condition. Each node's outcome is recorded. If a reaction fails, the run stops there and is marked failed. Traces to [B9](../../requirements/constraints.md#b9), [B11](../../requirements/constraints.md#b11), [D4](../../requirements/constraints.md#d4).

### UC-X3. Refresh an access token

Full description: [UC-X3](uc-x3-refresh-token.md).

Before a run uses a service, the server refreshes its short-lived access token with the stored refresh token, and stores the new tokens encrypted. A refresh that fails for a temporary reason (network error, provider outage) does not revoke access: the run fails with a warning. Traces to [B6](../../requirements/constraints.md#b6).

### UC-X4. Mark access as revoked

Full description: [UC-X4](uc-x4-mark-revoked.md).

When a refresh fails with `invalid_grant`, the user has withdrawn access, or the provider expired it. The subscription is marked revoked, the run is stopped before any reaction runs, and the affected workflows show a reconnect notice ([UC-S4](uc-s4-reconnect-service.md)). Traces to [B6](../../requirements/constraints.md#b6).

### UC-X5. Report the server's health

Full description: [UC-X5](uc-x5-report-health.md).

A machine-readable endpoint reports the state of the database, the authentication providers and the hooks, each separately. It answers within one second even when a dependency is down, and exposes no secret. Used by deployment checks and operators. Traces to [X9](../../requirements/constraints.md#x9), [X10](../../requirements/constraints.md#x10).

## Not included

These n8n features are not required by the subject or the selected features, and are not use cases of AREA for now.

| n8n feature | Why not |
|---|---|
| Retry a failed run | Not required. Open question |
| Duplicate a workflow | Not required; copying and importing the JSON does it. Open question |
| Delete my own account | Not required. Open question |
| Workflow version history | Not required |
| Sharing workflows between users, projects | Not required; sharing goes through JSON ([UC-T3](uc-t3-copy-json.md), [UC-T4](uc-t4-import-json.md)) |
| Error workflows, failure emails | Out of scope: failures are shown in the app only ([UC-W10](uc-w10-failures-warnings.md)) |
| Code node | Forbidden: substitution never evaluates user code ([B12](../../requirements/constraints.md#b12)) |
| AI nodes | Out of scope |

## Open questions

| # | Question | Use cases |
|---|---|---|
| 1 | Keep any of the n8n extras above: retry, duplicate, account deletion? The manual run is kept ([UC-W11](uc-w11-run-now.md)) | UC-W, UC-A |
| 2 | While access is revoked, do the affected workflows stay enabled (every trigger adds a stopped run), or are they paused and re-enabled on reconnect? | [UC-S4](uc-s4-reconnect-service.md), [UC-X4](uc-x4-mark-revoked.md) |
| 3 | After a reconnect, are the events missed during the outage processed, or only new ones? | [UC-S4](uc-s4-reconnect-service.md), [UC-X1](uc-x1-detect-action.md) |
| 4 | On reconnect, the user signs in to a different account at the service than before: refuse, or warn? | [UC-S4](uc-s4-reconnect-service.md) |
| 5 | Can a user connect services from mobile, or only on the web? | [UC-S2](uc-s2-connect-service.md), [UC-S4](uc-s4-reconnect-service.md) |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version: actors and 37 use cases, with n8n as the reference product. | Jean-Marc |
| 2026-12-04 | Links to the other architecture pages removed: those pages will be replaced. | Jean-Marc |
| 2026-12-04 | Moved to `use-cases/README.md`. One page per use case, with its full description, linked from this page. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added to every use case page. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added to every use case page. | Jean-Marc |
| 2026-12-05 | Data changes removed from the use case pages. | Jean-Marc |
| 2026-12-05 | UC-A7: English and French, English by default, and the choice is stored in the account. | Jean-Marc |
| 2026-12-05 | UC-A9: no unlinking in the MVP; an account created with Google gets a username from its email, and adds a password through the reset path. | Jean-Marc |
| 2026-12-06 | Workflows are written as nodes and connections (ADR 0016); a condition holds one or more tests. | Jean-Marc |
| 2026-12-07 | A workflow with errors is saved as `invalid` and cannot be enabled, like a draft. | Jean-Marc |
| 2026-12-07 | UC-W8: run records are kept 15 days. | Jean-Marc |
| 2026-12-07 | UC-W9: published data is neither shown nor kept in run records. | Jean-Marc |
| 2026-12-07 | Templates and imports open in the builder, and nothing is stored before saving. New UC-T5: users create their own templates. | Jean-Marc |
| 2026-12-07 | UC-X1: webhooks first; polling triggers have a poll times setting (ADR 0017). | Jean-Marc |
| 2026-12-07 | New UC-A10 and UC-A11: passkeys. UC-A3 gets precise lockout rules. | Jean-Marc |
| 2026-12-07 | New UC-A12: delete my account. UC-A8, UC-A10, UC-A11 and UC-T4 validated: every use case is validated. | Jean-Marc |
| 2026-12-07 | Chapter number 1 added to the title. | Jean-Marc |
| 2026-12-10 | UC-W11, Run a workflow now: the manual run leaves "Not included" and open question 1 (AREA-312). | Liam |
