# 4.1 Screens

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-14 |
| **Owner** | Jean-Marc |
| **Chapter** | [4. Frontend](../README.md) |

## Purpose

This page lists every screen of the two clients, the web client and the mobile app, and what each one must let the user do. Each screen comes from the [use cases](../../use-cases/README.md): it names the ones it carries out and the API routes it calls ([3.6](../../backend/http-api.md#routes)).

It is the input of the design: the wireframes and the visual design cover exactly these screens, in the states listed for each. The text says **what** is on a screen; the images next to it show how it looks ([Design](#design)).

## Design

The design is made in a Claude design canvas, [AREA – Web and mobile design](https://claude.ai/artifact/Q18UbuM3RBYsdPkXbajw6s). The images in this folder are exported from it:

| Folder | Content |
|---|---|
| `SCR-NN/web/` | The web screen |
| `SCR-NN/mobile/` | The mobile screen, for the screens the app has |
| [`shared/`](shared/) | The foundations (colours, type, controls, statuses), the [dialogs](#dialogs), and the loading, empty and failed states shared by every screen |

Every image comes in two themes: `name.png` (light) and `name-dark.png` (dark). An image is 1440 pixels wide on the web and 390 × 844 on mobile.

SCR-01 and SCR-09 have one image per message and state, numbered. The other screens have one image of their main state for now, with their other states written under it; they get one image per state as they are designed in detail.

The builder (SCR-09) works like a node editor: the workflow runs from left to right, nodes are tiles joined by links, and a **+** ends each branch; a smaller **+** beside what follows a node starts a parallel branch. The picker stays open beside the canvas. A node is added by dragging it onto the canvas: dropped on a node, it comes after that node, as a new branch when something already does; elsewhere, it links to the nearest node. The link it would get shows while it is held. A click in the picker adds at the marked **+**, so every drag has a click and keyboard equivalent. A node opens in an editor over the canvas, with the data from earlier nodes on the left, its fields in the middle and its settings on the right.

## Rules every screen follows

| Topic | Rule | Source |
|---|---|---|
| Languages | Every text in English and French, including errors and emails. The language switch is on every screen, signed in or not | [UC-A7](../../use-cases/uc-a7-choose-language.md), [W4](../../../requirements/constraints.md#w4), [MO4](../../../requirements/constraints.md#mo4) |
| Accessibility | WCAG 2 level AA: keyboard use, visible focus, labels on every field, contrast, errors announced to screen readers. The builder too | [W3](../../../requirements/constraints.md#w3), [MO4](../../../requirements/constraints.md#mo4) |
| Layout | The web client is responsive, down to a phone's width. The builder may ask for a wider screen, and says so | [W5](../../../requirements/constraints.md#w5) |
| Errors | Each error shown comes from the `code` of the answer, translated by the client; `detail` is never shown ([3.6](../../backend/http-api.md#errors)). A field error is shown next to its field | [3.6 Errors](../../backend/http-api.md#errors) |
| States | Each screen that loads data is designed in four states: **loading**, **empty**, **loaded**, **failed** (with a way to retry). Those that do not apply are marked "—" below | |
| Mobile scope | The app lists workflows, switches them on and off, and shows their runs and notices. It never builds or edits a workflow | [MO3](../../../requirements/constraints.md#mo3) |
| Confirmation | Every action that deletes or cannot be undone asks for confirmation in a dialog that says what will happen | [UC-W7](../../use-cases/uc-w7-delete-workflow.md), [UC-S3](../../use-cases/uc-s3-disconnect-service.md), [UC-A12](../../use-cases/uc-a12-delete-account.md) |

## Inventory

**Web** and **Mobile** say whether the screen exists on that client. "Read" means it is shown without the actions that change data.

| ID | Screen | Web | Mobile | Use cases | Who |
|---|---|---|---|---|---|
| [SCR-01](#scr-01-sign-in) | Sign in | Yes | Yes | [A3](../../use-cases/uc-a3-sign-in-local.md), [A4](../../use-cases/uc-a4-sign-in-google.md), [A11](../../use-cases/uc-a11-sign-in-passkey.md) | Visitor |
| [SCR-02](#scr-02-register) | Register | Yes | Yes | [A1](../../use-cases/uc-a1-register.md) | Visitor |
| [SCR-03](#scr-03-check-your-email) | Check your email | Yes | Yes | [A1](../../use-cases/uc-a1-register.md), [A2](../../use-cases/uc-a2-confirm-account.md) 3a | Visitor |
| [SCR-04](#scr-04-confirm-account) | Confirm account | Yes | | [A2](../../use-cases/uc-a2-confirm-account.md) | Visitor |
| [SCR-05](#scr-05-forgot-password) | Forgot password | Yes | Yes | [A6](../../use-cases/uc-a6-reset-password.md) 1–4 | Visitor |
| [SCR-06](#scr-06-new-password) | New password | Yes | | [A6](../../use-cases/uc-a6-reset-password.md) 5–8 | Visitor |
| [SCR-07](#scr-07-server-address) | Server address | | Yes | [A8](../../use-cases/uc-a8-set-server-address.md) | Visitor |
| [SCR-08](#scr-08-workflows) | Workflows | Yes | Yes | [W5](../../use-cases/uc-w5-list-workflows.md), [W6](../../use-cases/uc-w6-enable-disable-workflow.md), [W7](../../use-cases/uc-w7-delete-workflow.md), [T3](../../use-cases/uc-t3-copy-json.md), [T5](../../use-cases/uc-t5-create-template.md) | User |
| [SCR-09](#scr-09-builder) | Builder | Yes | | [W1](../../use-cases/uc-w1-create-workflow.md), [W2](../../use-cases/uc-w2-map-data.md), [W3](../../use-cases/uc-w3-save-workflow.md), [W4](../../use-cases/uc-w4-edit-workflow.md), [T2](../../use-cases/uc-t2-add-template.md), [T4](../../use-cases/uc-t4-import-json.md) | User |
| [SCR-10](#scr-10-run-history) | Run history | Yes | Yes | [W8](../../use-cases/uc-w8-run-history.md) | User |
| [SCR-11](#scr-11-run) | Run | Yes | Yes | [W9](../../use-cases/uc-w9-view-run.md) | User |
| [SCR-12](#scr-12-notices) | Notices | Yes | Yes | [W10](../../use-cases/uc-w10-failures-warnings.md), [S4](../../use-cases/uc-s4-reconnect-service.md) | User |
| [SCR-13](#scr-13-services) | Services | Yes | Read | [S1](../../use-cases/uc-s1-browse-catalogue.md), [S2](../../use-cases/uc-s2-connect-service.md), [S3](../../use-cases/uc-s3-disconnect-service.md), [S4](../../use-cases/uc-s4-reconnect-service.md) | User |
| [SCR-14](#scr-14-service) | Service | Yes | Read | [S1](../../use-cases/uc-s1-browse-catalogue.md) 5–6, [S2](../../use-cases/uc-s2-connect-service.md), [S3](../../use-cases/uc-s3-disconnect-service.md) | User |
| [SCR-15](#scr-15-templates) | Templates | Yes | | [T1](../../use-cases/uc-t1-browse-templates.md), [T2](../../use-cases/uc-t2-add-template.md), [T5](../../use-cases/uc-t5-create-template.md) | User |
| [SCR-16](#scr-16-import-a-workflow) | Import a workflow | Yes | | [T4](../../use-cases/uc-t4-import-json.md) | User |
| [SCR-17](#scr-17-account) | Account | Yes | Yes | [A5](../../use-cases/uc-a5-sign-out.md), [A7](../../use-cases/uc-a7-choose-language.md), [A9](../../use-cases/uc-a9-link-google.md), [A12](../../use-cases/uc-a12-delete-account.md) | User |
| [SCR-18](#scr-18-passkeys) | Passkeys | Yes | | [A10](../../use-cases/uc-a10-add-passkey.md) | User |
| [SCR-19](#scr-19-admin-users) | Admin: users | Yes | | [M1](../../use-cases/uc-m1-inspect-users.md) | Admin |
| [SCR-20](#scr-20-admin-one-user) | Admin: one user | Yes | | [M1](../../use-cases/uc-m1-inspect-users.md), [M2](../../use-cases/uc-m2-disable-ban-user.md), [M4](../../use-cases/uc-m4-send-account-email.md) | Admin |
| [SCR-21](#scr-21-admin-services) | Admin: services | Yes | | [M3](../../use-cases/uc-m3-disable-service.md) | Admin |
| [SCR-22](#scr-22-admin-audit-log) | Admin: audit log | Yes | | [M5](../../use-cases/uc-m5-audit-log.md) | Admin |
| [SCR-23](#scr-23-not-found-and-errors) | Not found, and errors | Yes | Yes | | Anyone |

That is 23 screens on the web and 12 on mobile, plus the [shared elements](#shared-elements) and the [dialogs](#dialogs).

## How the screens connect

### Web

```mermaid
flowchart LR
    subgraph Visitor
        S01["SCR-01<br/>Sign in"]
        S02["SCR-02<br/>Register"]
        S03["SCR-03<br/>Check your email"]
        S04["SCR-04<br/>Confirm account"]
        S05["SCR-05<br/>Forgot password"]
        S06["SCR-06<br/>New password"]
    end
    subgraph User
        S08["SCR-08<br/>Workflows"]
        S09["SCR-09<br/>Builder"]
        S10["SCR-10<br/>Run history"]
        S11["SCR-11<br/>Run"]
        S12["SCR-12<br/>Notices"]
        S13["SCR-13<br/>Services"]
        S14["SCR-14<br/>Service"]
        S15["SCR-15<br/>Templates"]
        S16["SCR-16<br/>Import"]
        S17["SCR-17<br/>Account"]
        S18["SCR-18<br/>Passkeys"]
    end
    subgraph Admin
        S19["SCR-19<br/>Users"]
        S20["SCR-20<br/>One user"]
        S21["SCR-21<br/>Services"]
        S22["SCR-22<br/>Audit log"]
    end
    S01 --> S02 --> S03
    S01 --> S05
    MAIL(("Email link")) --> S04 --> S01
    MAIL --> S06 --> S01
    S01 -- "signed in" --> MENU(("Main menu"))
    MENU --> S08 & S15 & S13 & S12 & S17
    MENU -- "admins" --> S19 & S21 & S22
    S08 --> S09
    S08 --> S16
    S08 --> S10 --> S11
    S15 --> S09
    S16 --> S09
    S12 --> S11
    S12 --> S13
    S13 --> S14
    S17 --> S18
    S19 --> S20
```

The main menu of a signed-in user leads to Workflows, Templates, Services, Notices and Account; an admin also sees the admin area (SCR-19, SCR-21, SCR-22). Workflows is the first screen after sign-in.

### Mobile

```mermaid
flowchart LR
    S07["SCR-07<br/>Server address"] --> S01["SCR-01<br/>Sign in"]
    S01 --> S02["SCR-02<br/>Register"] --> S03["SCR-03<br/>Check your email"]
    S01 --> S05["SCR-05<br/>Forgot password"]
    S01 -- "signed in" --> TAB(("Tab bar"))
    TAB --> S08["SCR-08<br/>Workflows"]
    TAB --> S12["SCR-12<br/>Notices"]
    TAB --> S13["SCR-13<br/>Services, read"]
    TAB --> S17["SCR-17<br/>Account"]
    S08 --> S10["SCR-10<br/>Run history"] --> S11["SCR-11<br/>Run"]
    S12 --> S11
    S13 --> S14["SCR-14<br/>Service, read"]
```

The app's tab bar leads to Workflows, Notices, Services and Account. Email links (confirmation, reset) open the **web** client, even from the phone ([UC-A2](../../use-cases/uc-a2-confirm-account.md)), so SCR-04 and SCR-06 have no mobile version.

## Visitor screens

### SCR-01. Sign in

The first screen for a visitor, and the screen a session ends on.

| | |
|---|---|
| **Web path** | `/sign-in`; `/sign-in?error=<code>` after a refused Google sign-in; `/sign-in?password_changed=1` after a new password (SCR-06) |
| **Shows** | Username and password fields; "Sign in with Google"; on the web, "Sign in with a passkey"; links to Register (SCR-02) and Forgot password (SCR-05); on mobile, the server address in use and a link to change it (SCR-07) |
| **Actions** | Sign in with a password: `POST /sessions`. With Google: `GET /auth/google` (mobile: `?client=mobile`, then `POST /auth/google/exchange`, [3.6](../../backend/http-api.md#signing-in-with-google-on-mobile)). With a passkey: `POST /auth/passkey/begin` and `/finish` |
| **Messages** | Wrong username or password; too many attempts, with the time left (`Retry-After`); account not confirmed, with a button to send a new link (SCR-03); account not available; Google refused (`?error=` on return), each case of [UC-A4](../../use-cases/uc-a4-sign-in-google.md) 5a to 7a with its own message; passkey not registered |
| **States** | Loading: the button shows progress and the form is locked. Empty, failed: — |

**Design:** [web](SCR-01/web/), [mobile](SCR-01/mobile/).

![SCR-01. Sign in](SCR-01/web/01-default.png)

### SCR-02. Register

| | |
|---|---|
| **Web path** | `/register` |
| **Shows** | Username, email and password fields. The [username](../../use-cases/uc-a1-register.md#username-rules) and [password rules](../../use-cases/uc-a1-register.md#password-rules) as hints, shown before the user types. A link back to sign-in |
| **Actions** | `POST /account`, with the device language ([RG8](../../data-model/business-rules.md#rg8)). On 202, go to SCR-03 |
| **Messages** | Each wrong field marked with its reason (4c), the username taken (4a). An email already used gives **no** message: the screen goes to SCR-03 as for a success (4b) |
| **States** | Loading only |

**Design:** [web](SCR-02/web/), [mobile](SCR-02/mobile/).

![SCR-02. Register](SCR-02/web/register.png)

### SCR-03. Check your email

| | |
|---|---|
| **Web path** | `/check-email` |
| **Shows** | "We sent a link to your address", the link's lifetime (24 hours), and that the email can take a few minutes |
| **Actions** | "Send a new link", with an email field: `POST /account/confirm/resend`. The answer is the same for any email |
| **States** | Loading only |

**Design:** [web](SCR-03/web/), [mobile](SCR-03/mobile/).

![SCR-03. Check your email](SCR-03/web/check-your-email.png)

### SCR-04. Confirm account

Opened from the link in the email (`/confirm?token=…`). Web only.

| | |
|---|---|
| **Web path** | `/confirm?token=…` |
| **Shows** | While checking: a waiting message. Then one of the results below |
| **Actions** | On opening, `POST /account/confirm` with the token. Never on a `GET`: the token is read from the URL by the page, then posted ([3.7](../../backend/security.md#tokens)) |
| **Results** | Confirmed: a link to sign in. Already confirmed (3b): the same, with that message. Expired (3a): a field to ask for a new link (as SCR-03). Unknown (3c): "This link is not valid", with no detail |

**Design:** [web](SCR-04/web/).

![SCR-04. Confirm account](SCR-04/web/confirm-account.png)

### SCR-05. Forgot password

| | |
|---|---|
| **Web path** | `/forgot-password` |
| **Shows** | An email field, and that the email also reminds the username |
| **Actions** | `POST /password-reset`. Then the same message whatever the answer: "If an account uses this address, we sent a link" |
| **States** | Loading only |

**Design:** [web](SCR-05/web/), [mobile](SCR-05/mobile/).

![SCR-05. Forgot password](SCR-05/web/forgot-password.png)

### SCR-06. New password

Opened from the reset email (`/reset-password?token=…`). Web only.

| | |
|---|---|
| **Web path** | `/reset-password?token=…`. The page keeps the token in memory and drops it from the address bar ([3.7](../../backend/security.md#tokens)) |
| **Shows** | A new password field with the [password rules](../../use-cases/uc-a1-register.md#password-rules) as hints, and that every device will be signed out |
| **Actions** | `POST /password-reset/confirm`. On success, go to sign-in with "Your password was changed" |
| **Messages** | A rule broken (7b): next to the field, and the link stays usable. Expired or used (7a): a link to SCR-05 |

**Design:** [web](SCR-06/web/).

![SCR-06. New password](SCR-06/web/new-password.png)

### SCR-07. Server address

Mobile only. Reached from SCR-01, and shown first when no address is saved.

| | |
|---|---|
| **Shows** | An address field with an example (`http://192.168.1.20:8080`), and the [address rules](../../use-cases/uc-a8-set-server-address.md#address-rules) in one sentence |
| **Actions** | "Check and save": calls a public route at that address (`GET /about.json` or `GET /health`), saves it on success, goes to SCR-01 |
| **Messages** | Not an address; `http://` refused for a non-local address; no AREA server answers |

**Design:** [mobile](SCR-07/mobile/).

![SCR-07. Server address](SCR-07/mobile/server-address.png)

## User screens

### SCR-08. Workflows

The home screen after sign-in, on both clients.

| | |
|---|---|
| **Web path** | `/workflows`, and `/` leads there |
| **Shows** | One row per workflow ([UC-W5](../../use-cases/uc-w5-list-workflows.md)): name, trigger (service and Action, or time block), status (`complete`, `draft`, `invalid`), the on/off switch, whether it is paused and why (for example "Reconnect GitHub"), and the last run's outcome and time |
| **Actions** | Switch on or off: `POST /workflows/{id}/enable` or `/disable` ([UC-W6](../../use-cases/uc-w6-enable-disable-workflow.md)); the switch is disabled, with the reason, when the status is not `complete`. Run now: `POST /workflows/{id}/run`, then the run (SCR-11), for a `complete` workflow, on or off ([UC-W11](../../use-cases/uc-w11-run-now.md)). Open the history (SCR-10). Web only: New workflow (SCR-09), open in the builder, Copy JSON (`GET /workflows/{id}/export`, then the clipboard, [UC-T3](../../use-cases/uc-t3-copy-json.md)), Save as template ([dialog](#dialogs), [UC-T5](../../use-cases/uc-t5-create-template.md)), Delete ([dialog](#dialogs), [UC-W7](../../use-cases/uc-w7-delete-workflow.md)), Import (SCR-16) |
| **Messages** | Enabling or running refused: not complete, a service not connected, revoked or disabled by an admin ([UC-W6](../../use-cases/uc-w6-enable-disable-workflow.md)); running refused while the workflow is already running ([UC-W11](../../use-cases/uc-w11-run-now.md) 3a) |
| **States** | Loading; empty: "No workflow yet", with New workflow and Templates on the web, and "Create workflows on the web" on mobile; loaded; failed |

**Design:** [web](SCR-08/web/), [mobile](SCR-08/mobile/).

![SCR-08. Workflows](SCR-08/web/workflows.png)

### SCR-09. Builder

Web only. Opened empty (New workflow), on an existing workflow (`GET /workflows/{id}`), from a template (`GET /templates/{id}`), or from an import (SCR-16). The hardest screen: it gets its own wireframes before the others ([W2](../../../requirements/constraints.md#w2)).

A document the canvas cannot draw whole (a node nothing leads to, two triggers, branches that rejoin) opens read-only.

| Part | What it does |
|---|---|
| **Header** | The workflow's name (empty with the template's name as a suggestion when started from a template, [UC-T2](../../use-cases/uc-t2-add-template.md) 3), its status, Save, and once saved the on/off switch and Run now, which runs the saved version ([UC-W11](../../use-cases/uc-w11-run-now.md)) |
| **Canvas** | The nodes and their connections: the trigger first, then its branches side by side, each on its own rows; a condition has its `then` branches above it and its `else` branches below, and can hold other conditions ([UC-W1](../../use-cases/uc-w1-create-workflow.md), [structure rules](../../use-cases/uc-w3-save-workflow.md#structure-rules)). Adding a node at the end of a branch, or beside what follows a node to start a parallel branch, by drag, click or keyboard. Several nodes dropped on the same node are its parallel branches; on a condition, the upper half is `then` and the lower half `else`. A node already there, dragged onto another node or a **+**, moves to that place, a condition with its branches; elsewhere on the canvas, it only changes position on screen. Pulling a link from a node's port to an empty place adds a node there; to another node, the link shows in red and is refused. Removing a node; removing a condition removes its branches, and Ctrl+Z brings them back |
| **Node picker** | The services and their Actions (for the trigger) or REActions (after it), grouped by service, plus the time block; from `GET /services` and `GET /services/{id}`. Services not connected are marked, with Connect ([UC-S2](../../use-cases/uc-s2-connect-service.md)) |
| **Node panel** | The selected node's fields, from the catalogue: required ones marked; the [node settings](../../use-cases/uc-w1-create-workflow.md#node-settings); for a condition, its tests, `all` or `any`, and the [operators](../../use-cases/uc-w1-create-workflow.md#condition-rules) |
| **Data picker** | On a field, the keys published by the earlier nodes on the same path, with type and example; picking one inserts `{{ node.key }}`; a default can follow `??` ([UC-W2](../../use-cases/uc-w2-map-data.md)) |
| **Problems** | After a save, the `missing` and `errors` lists ([statuses](../../use-cases/uc-w3-save-workflow.md#statuses)), each pointing to its node and field, which are marked in red on the canvas |
| **Missing services** | From a template or an import, the services the user has not connected, with Connect ([UC-T2](../../use-cases/uc-t2-add-template.md) 4, [UC-T4](../../use-cases/uc-t4-import-json.md) 4) |

| | |
|---|---|
| **Actions** | Save: `POST /workflows` the first time, `PUT /workflows/{id}` afterwards, always the whole workflow ([3.6](../../backend/http-api.md#workflows-and-templates)). A save never fails because the workflow is incomplete: it stores `draft` or `invalid` and shows the problems. Leaving with unsaved changes asks for confirmation |
| **Messages** | Unreadable document or a body over 1 MiB (the only refused saves); enabling or running refused (as SCR-08) |
| **States** | Loading (an existing workflow or a template); loaded; failed. Empty is the new workflow: a canvas that asks for the trigger first |

**Design:** [web](SCR-09/web/).

![SCR-09. Builder](SCR-09/web/02-loaded.png)

### SCR-10. Run history

| | |
|---|---|
| **Web path** | `/workflows/{id}/runs`, with `?page=` from page 2 |
| **Shows** | The workflow's runs, most recent first, 20 a page ([UC-W8](../../use-cases/uc-w8-run-history.md)): time, what triggered it, outcome (`succeeded`, `partial`, `failed`, `stopped`), duration. Also for a deleted workflow, reached from a notice ([RG26](../../data-model/business-rules.md#rg26)) |
| **Actions** | Open a run (SCR-11). Next page: `GET /workflows/{id}/runs?page=` |
| **States** | Loading; empty: "This workflow has not run yet"; loaded; failed |

**Design:** [web](SCR-10/web/), [mobile](SCR-10/mobile/).

![SCR-10. Run history](SCR-10/web/run-history.png)

### SCR-11. Run

| | |
|---|---|
| **Web path** | `/runs/{id}` |
| **Shows** | Each node in order ([UC-W9](../../use-cases/uc-w9-view-run.md)): service and Action or REAction, whether it ran, outcome, start and end, and the error when it failed; for each condition, the branch followed. Never the data the nodes published |
| **Live** | While the run is in progress, the steps update as they happen: `GET /runs/{id}/events` (Server-Sent Events, [ADR 0009](../../../decisions/0009-run-progress-events.md)). When the stream ends or breaks, the screen reloads `GET /runs/{id}` |
| **States** | Loading; loaded (in progress or finished); failed |

**Design:** [web](SCR-11/web/), [mobile](SCR-11/mobile/).

![SCR-11. Run](SCR-11/web/run.png)

### SCR-12. Notices

A list, and a counter in the main menu with the number not yet seen.

| | |
|---|---|
| **Shows** | Each notice ([UC-W10](../../use-cases/uc-w10-failures-warnings.md)): what happened (a run failed, stopped or partial; access to a service lost), the workflow or service, when, and whether it is new |
| **Actions** | Open: leads to the run (SCR-11) or to the service with Reconnect (SCR-14, [UC-S4](../../use-cases/uc-s4-reconnect-service.md)), and marks it seen: `POST /notices/{id}/seen`. Dismiss: marks it seen. At sign-in, the new notices are shown first ([UC-W10](../../use-cases/uc-w10-failures-warnings.md) 3) |
| **While open** | A new notice appears at once, as a short message on any screen (2). How the client learns of it is an [open point](#open-points) |
| **States** | Loading; empty: "Nothing to report"; loaded; failed |

**Design:** [web](SCR-12/web/), [mobile](SCR-12/mobile/).

![SCR-12. Notices](SCR-12/web/notices.png)

### SCR-13. Services

| | |
|---|---|
| **Web path** | `/services`; back from a service: `/services?connected=<id>` or `/services?error=<code>` |
| **Shows** | Every service ([UC-S1](../../use-cases/uc-s1-browse-catalogue.md)): name, description, its Actions and REActions in short, and the user's connection: not connected, connected (with the account name at the service), access lost, or disabled by an admin |
| **Actions** | Web only: Connect or Reconnect (`GET /services/{id}/connect`, a full-page redirect, back on this screen with the result), Disconnect ([dialog](#dialogs)). Open a service (SCR-14) |
| **Messages** | After the return from the service: connected; consent refused; another account at the service than before, on a reconnect ([UC-S4](../../use-cases/uc-s4-reconnect-service.md)) |
| **States** | Loading; loaded; failed. Never empty: the catalogue always has services |

**Design:** [web](SCR-13/web/), [mobile](SCR-13/mobile/).

![SCR-13. Services](SCR-13/web/services.png)

### SCR-14. Service

| | |
|---|---|
| **Shows** | One service (`GET /services/{id}`): each Action with how it is detected (`webhook` or `polling`) and the keys it publishes; each REAction with the fields it takes. The connection as in SCR-13 |
| **Actions** | As in SCR-13, for this service |
| **States** | Loading; loaded; failed |

**Design:** [web](SCR-14/web/), [mobile](SCR-14/mobile/).

![SCR-14. Service](SCR-14/web/service.png)

### SCR-15. Templates

Web only.

| | |
|---|---|
| **Shows** | The built-in templates and the user's own, marked as theirs ([UC-T1](../../use-cases/uc-t1-browse-templates.md)): name, what it does, the services it needs, and which of those are connected |
| **Actions** | Use this template: opens the builder filled with it, nothing stored ([UC-T2](../../use-cases/uc-t2-add-template.md)). Delete one of the user's own: `DELETE /templates/{id}`, with confirmation |
| **States** | Loading; loaded; failed. The built-in templates mean it is never empty |

**Design:** [web](SCR-15/web/).

![SCR-15. Templates](SCR-15/web/templates.png)

### SCR-16. Import a workflow

Web only. A dialog or a page reached from SCR-08.

| | |
|---|---|
| **Shows** | A large text area for the pasted JSON, and what the format is ([UC-T4](../../use-cases/uc-t4-import-json.md)) |
| **Actions** | Import: `POST /workflows/import`. On success, the builder opens with the workflow, stored disabled; the name can be changed before the next save |
| **Messages** | Refused as a whole on any error ([X16](../../../requirements/constraints.md#x16), [X17](../../../requirements/constraints.md#x17)): not JSON, unsupported version, unknown service, Action or REAction, a structure rule broken, a key path or a default wrong. Each problem listed with where it is |

**Design:** [web](SCR-16/web/).

![SCR-16. Import a workflow](SCR-16/web/import-a-workflow.png)

### SCR-17. Account

| | |
|---|---|
| **Shows** | Username, email, role, language (`GET /account`); whether Google is linked; whether the account has a password |
| **Actions** | Change the language: `PATCH /account` ([UC-A7](../../use-cases/uc-a7-choose-language.md)). Web only: Link Google, when not linked (`GET /account/google/link`, [UC-A9](../../use-cases/uc-a9-link-google.md)); Passkeys (SCR-18). Sign out: `DELETE /sessions/current` ([UC-A5](../../use-cases/uc-a5-sign-out.md)). Delete my account ([dialog](#dialogs), [UC-A12](../../use-cases/uc-a12-delete-account.md)) |
| **Messages** | Google linked; Google already linked to another account ([UC-A9](../../use-cases/uc-a9-link-google.md) 5a) |
| **States** | Loading; loaded; failed |

**Design:** [web](SCR-17/web/), [mobile](SCR-17/mobile/).

![SCR-17. Account](SCR-17/web/account.png)

### SCR-18. Passkeys

Web only. A section of SCR-17 or its own page.

| | |
|---|---|
| **Shows** | The user's passkeys: name, added, last used ([UC-A10](../../use-cases/uc-a10-add-passkey.md)); up to 10, and how many are left |
| **Actions** | Add: ask for a name, then `POST /account/passkeys/begin`, the browser's own prompt, `POST /account/passkeys/finish`. Remove: `DELETE /account/passkeys/{id}`, with confirmation |
| **Messages** | The device does not support passkeys, or the user cancelled (3a); the limit of 10 reached; already registered (5b) |
| **States** | Loading; empty: "No passkey yet", with what a passkey is in one sentence; loaded; failed |

**Design:** [web](SCR-18/web/).

![SCR-18. Passkeys](SCR-18/web/passkeys.png)

## Admin screens

Web only, in an admin area reached from the main menu by admins ([X11](../../../requirements/constraints.md#x11)). Every action here asks for confirmation, and those that change a user or a service ask for a reason.

### SCR-19. Admin: users

| | |
|---|---|
| **Shows** | A search field (username or email) and the matching users, 20 a page (`GET /admin/users?search=`): username, email, state, role, created |
| **Actions** | Open a user (SCR-20) |
| **States** | Loading; empty: no match; loaded; failed |

**Design:** [web](SCR-19/web/).

![SCR-19. Admin: users](SCR-19/web/admin-users.png)

### SCR-20. Admin: one user

| | |
|---|---|
| **Shows** | Account state, linked identities, connected services with their status, workflows with their last runs (`GET /admin/users/{id}`). Never a token ([X13](../../../requirements/constraints.md#x13)) |
| **Actions** | Disable or enable; ban or lift the ban, with a reason ([UC-M2](../../use-cases/uc-m2-disable-ban-user.md)). Send a password reset email or a username reminder, always to the account's own address ([UC-M4](../../use-cases/uc-m4-send-account-email.md)). See this user's entries in the audit log (SCR-22, filtered) |
| **Messages** | Each action done, or refused (for example disabling the last admin) |
| **States** | Loading; loaded; failed |

**Design:** [web](SCR-20/web/).

![SCR-20. Admin: one user](SCR-20/web/admin-one-user.png)

### SCR-21. Admin: services

| | |
|---|---|
| **Shows** | Every service, enabled or not, with the number of workflows using it (`GET /admin/services`) |
| **Actions** | Disable, with a reason and a warning on the workflows that will stop; enable again ([UC-M3](../../use-cases/uc-m3-disable-service.md)) |
| **States** | Loading; loaded; failed |

**Design:** [web](SCR-21/web/).

![SCR-21. Admin: services](SCR-21/web/admin-services.png)

### SCR-22. Admin: audit log

| | |
|---|---|
| **Shows** | Every admin action, most recent first, 20 a page (`GET /admin/audit`): who, what, to whom, when, the reason, and links to the related run records ([UC-M5](../../use-cases/uc-m5-audit-log.md)) |
| **Actions** | Filter by admin, by user and by action |
| **States** | Loading; empty: no entry, or none for the filters; loaded; failed |

**Design:** [web](SCR-22/web/).

![SCR-22. Admin: audit log](SCR-22/web/admin-audit-log.png)

## Other screens

### SCR-23. Not found, and errors

| | |
|---|---|
| **Shows** | Not found: the page or the object does not exist, or belongs to someone else (the API answers 404 for both, [3.2](../../backend/layers.md#errors)). Signed out: the session expired, back to sign-in, then to the page asked for. Server unreachable: a retry button; on mobile, a link to SCR-07 |

**Design:** [web](SCR-23/web/), [mobile](SCR-23/mobile/).

![SCR-23. Not found, and errors](SCR-23/web/not-found-and-errors.png)

## Shared elements

| Element | Where | Content |
|---|---|---|
| Main menu | Every signed-in screen | Workflows, Templates (web), Services, Notices with the unseen counter, Account; Admin for admins. A tab bar on mobile |
| Language switch | Every screen | English, French ([UC-A7](../../use-cases/uc-a7-choose-language.md)) |
| Short messages | Every screen | Success and failure of an action, and new notices. Read by screen readers |
| Status badges | SCR-08, SCR-09, SCR-10, SCR-11 | Workflow status (`complete`, `draft`, `invalid`), on/off, paused; run outcome (`succeeded`, `partial`, `failed`, `stopped`). Never shown by color alone |
| Service mark | Everywhere a service appears | Its name and logo, and its connection state |

## Dialogs

| Dialog | From | Content | Route |
|---|---|---|---|
| Delete a workflow | SCR-08, SCR-09 | Its name; run records are kept ([UC-W7](../../use-cases/uc-w7-delete-workflow.md)) | `DELETE /workflows/{id}` |
| Save as template | SCR-08 | Name and description ([UC-T5](../../use-cases/uc-t5-create-template.md)) | `POST /templates` |
| Disconnect a service | SCR-13, SCR-14 | The workflows that use it, which will be disabled ([UC-S3](../../use-cases/uc-s3-disconnect-service.md)) | `DELETE /services/{id}/connection` |
| Delete my account | SCR-17 | What will be deleted ([UC-A12](../../use-cases/uc-a12-delete-account.md) 2), and the proof of identity: password, passkey, or Google | `DELETE /account` |
| Name a passkey | SCR-18 | A name, such as "Laptop" | |
| Disable, ban, lift | SCR-20, SCR-21 | The reason, and what will happen to the user's sessions, workflows and services ([UC-M2](../../use-cases/uc-m2-disable-ban-user.md)) | `/admin/…` |
| Unsaved changes | SCR-09 | Leave without saving, or stay | |

## Open points

| Point | Options | Owner |
|---|---|---|
| How a new notice reaches an open client ([UC-W10](../../use-cases/uc-w10-failures-warnings.md) 2) | Poll `GET /notices?unseen=true` every 30 seconds, or a server-sent stream per user. The API has neither stream nor guidance yet ([3.6](../../backend/http-api.md#runs-and-notices)) | Jean-Marc |
| The proof of identity with Google before deleting an account ([UC-A12](../../use-cases/uc-a12-delete-account.md) 3) | Not defined in the API yet | Jean-Marc |
| The web path after linking Google ([SCR-17](#scr-17-account)) | `/account?google=linked`, to fix with the account page ([UC-A9](../../use-cases/uc-a9-link-google.md), AREA-297). `/sign-in?error=` (SCR-01) and `/services?…` (SCR-13) are set | Lucas |
| A public landing page | [UC-A12](../../use-cases/uc-a12-delete-account.md) 7 speaks of a "welcome screen". Taken as SCR-01 for now | Team |
| Dark theme | Designed: every screen has a light and a dark version. Still to decide: whether the clients follow the system setting, and where the user changes it | Lucas, Edouard |
| Health in the admin area | [UC-X5](../../use-cases/uc-x5-report-health.md) lists the admin as an actor, but no screen shows `/health`. A small panel in SCR-21 is possible | Team |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-08 | First version: 23 screens from the use cases, with their actions, routes, messages and states, the navigation on both clients, shared elements, dialogs and open points. | Jean-Marc |
| 2026-12-10 | Web paths of SCR-01 to SCR-04 and SCR-08; the open point on OAuth returns keeps only `/account?google=linked` (AREA-311). | Liam |
| 2026-12-10 | Web paths of SCR-10, SCR-11 and SCR-13; the fixed MVP form in place of the builder (AREA-312). | Liam |
| 2026-12-10 | Run now on SCR-08 and SCR-09, and its refusals (AREA-312). | Liam |
| 2026-12-10 | Moved to `screens/README.md`, with the design: images of every screen, web and mobile, light and dark, exported from the design canvas; SCR-01 shown in each of its messages and states. Dark theme designed. | Jean-Marc |
| 2026-12-10 | SCR-09 Builder designed as a node editor (left to right, drag and drop, node editor over the canvas), with one image per state. | Jean-Marc |
| 2026-12-10 | SCR-05 and SCR-06 built on the web, with the "Forgot your password?" link on SCR-01 (AREA-311). | Liam |
| 2026-12-23 | SCR-09: parallel branches and nested conditions, links pulled from a port, and the rows 140 px apart (AREA-316). | Liam |
| 2026-12-23 | SCR-09: the picker stays open, and nodes are dropped anywhere on the canvas, or on a node to branch from it. | Liam |
