# 2.2 Business rules (règles de gestion)

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Chapter** | [2. Data model](README.md) |

The rules the stored data must follow. Each rule links to the use case or decision it comes from. The attributes are described in [2.1 Data dictionary](data-dictionary.md).

## Accounts

- <a id="rg1"></a>**RG1** — A username is unique without regard to case, 3 to 30 characters, made of letters, digits, `_`, `.` and `-` ([UC-A1](../use-cases/uc-a1-register.md#username-rules)).
- <a id="rg2"></a>**RG2** — An email is unique without regard to case. Registering with an email already used creates nothing, and the screen does not reveal it ([UC-A1](../use-cases/uc-a1-register.md), 4b).
- <a id="rg3"></a>**RG3** — A password is 12 to 128 characters, with no forced composition, and contains neither the username nor the email, nor a common password. It is stored only as an Argon2id hash ([UC-A1](../use-cases/uc-a1-register.md#password-rules)).
- <a id="rg4"></a>**RG4** — A local account is created unconfirmed (`confirmed_at` null) and cannot sign in until it is confirmed ([UC-A1](../use-cases/uc-a1-register.md), [UC-A2](../use-cases/uc-a2-confirm-account.md)).
- <a id="rg5"></a>**RG5** — An account created with Google is confirmed at once, has no password, and gets a username made from the part of its email before `@`, with a number added if it is taken ([UC-A4](../use-cases/uc-a4-sign-in-google.md), 6a). It gets a password only through a reset ([UC-A6](../use-cases/uc-a6-reset-password.md), 3b).
- <a id="rg6"></a>**RG6** — A Google identity belongs to at most one account, and an account has at most one Google identity. It is never unlinked in the MVP ([UC-A9](../use-cases/uc-a9-link-google.md#linking-rules)).
- <a id="rg7"></a>**RG7** — A new Google identity is linked automatically to the account using its email only when the account is confirmed and Google says the email is verified. An unconfirmed account with that email is deleted and replaced. A banned account with that email gets nothing ([UC-A4](../use-cases/uc-a4-sign-in-google.md#merging-by-email), [ADR 0014](../../decisions/0014-google-sign-in-merges-verified-emails.md)).
- <a id="rg8"></a>**RG8** — An account's language is `en` or `fr`, `en` by default. At registration, it takes the language in use on the device ([UC-A7](../use-cases/uc-a7-choose-language.md#language-rules)).

## Sessions and email links

- <a id="rg9"></a>**RG9** — A session token, a confirmation token and a reset token are stored only as a SHA-256 hash ([UC-A3](../use-cases/uc-a3-sign-in-local.md#session-rules), [ADR 0010](../../decisions/0010-server-side-sessions.md)).
- <a id="rg10"></a>**RG10** — A session lasts 7 days from sign-in, with no extension ([UC-A3](../use-cases/uc-a3-sign-in-local.md#session-rules), [ADR 0018](../../decisions/0018-sessions-last-seven-days.md)).
- <a id="rg11"></a>**RG11** — All the sessions of an account are deleted when its password changes, and when it is disabled or banned ([UC-A6](../use-cases/uc-a6-reset-password.md), [UC-M2](../use-cases/uc-m2-disable-ban-user.md)). Signing out deletes one session ([UC-A5](../use-cases/uc-a5-sign-out.md)).
- <a id="rg12"></a>**RG12** — A confirmation link is valid 24 hours; a reset link, 1 hour ([UC-A2](../use-cases/uc-a2-confirm-account.md), [UC-A6](../use-cases/uc-a6-reset-password.md)).
- <a id="rg13"></a>**RG13** — A confirmation or reset link can be used once. Using it sets `used_at`.

## Passkeys and lockout

- <a id="rg37"></a>**RG37** — A passkey belongs to one account, and an account has at most 10 passkeys. Only its public key is stored. Adding one emails the owner ([UC-A10](../use-cases/uc-a10-add-passkey.md#passkey-rules)).
- <a id="rg38"></a>**RG38** — A passkey sign-in is refused when the sign counter did not increase while both the stored and the received values are above zero ([UC-A11](../use-cases/uc-a11-sign-in-passkey.md), 5c).
- <a id="rg39"></a>**RG39** — A passkey challenge is single-use and valid 5 minutes.
- <a id="rg40"></a>**RG40** — 5 failed password sign-ins within 15 minutes for the same account, whether its username or its email was typed, lock password sign-in for that account for 15 minutes. A login that no account has is counted under itself, the same way ([UC-A3](../use-cases/uc-a3-sign-in-local.md#lockout-rules)).
- <a id="rg41"></a>**RG41** — A successful password sign-in and a password reset clear the count and the lock of that account. Google and passkey sign-ins are never locked.

## Services

- <a id="rg14"></a>**RG14** — A user has at most one connection per service ([UC-S2](../use-cases/uc-s2-connect-service.md), 1a).
- <a id="rg15"></a>**RG15** — Service tokens are stored encrypted, and are never returned to a client, nor shown to an admin ([X13](../../requirements/constraints.md#x13)).
- <a id="rg16"></a>**RG16** — A service disabled by an admin cannot be connected, and no workflow using it triggers ([UC-M3](../use-cases/uc-m3-disable-service.md), [UC-S2](../use-cases/uc-s2-connect-service.md), 1b).
- <a id="rg17"></a>**RG17** — Reconnecting a revoked subscription replaces its tokens in place, only with the same account at the service ([UC-S4](../use-cases/uc-s4-reconnect-service.md)).
- <a id="rg18"></a>**RG18** — Disconnecting a service deletes its subscription and tokens. The workflows that use it are switched off, and become drafts ([UC-S3](../use-cases/uc-s3-disconnect-service.md)).

## Workflows

- <a id="rg19"></a>**RG19** — A workflow has a name, and belongs to one user, who alone can read, change or delete it ([UC-W4](../use-cases/uc-w4-edit-workflow.md), [UC-T2](../use-cases/uc-t2-add-template.md), 6a).
- <a id="rg20"></a>**RG20** — The server sets a workflow's status at every save: `invalid` when something is wrong, otherwise `draft` when something is missing, otherwise `complete`. The client never sends it ([UC-W3](../use-cases/uc-w3-save-workflow.md#statuses)).
- <a id="rg21"></a>**RG21** — Only a `complete` workflow can be enabled. A change that makes an enabled workflow a draft or invalid switches it off ([UC-W6](../use-cases/uc-w6-enable-disable-workflow.md), [UC-W3](../use-cases/uc-w3-save-workflow.md), 4b).
- <a id="rg22"></a>**RG22** — A workflow triggers only when it is enabled, its status is `complete`, and every service it uses is enabled and has an active subscription. A revoked subscription pauses it until reconnected ([UC-X4](../use-cases/uc-x4-mark-revoked.md), [UC-S4](../use-cases/uc-s4-reconnect-service.md)).
- <a id="rg23"></a>**RG23** — A saved definition follows the [structure rules](../use-cases/uc-w3-save-workflow.md#structure-rules), or is stored as `invalid`. A document the server cannot read is never stored.
- <a id="rg24"></a>**RG24** — A trigger's state is dropped when the trigger changes or the workflow is deleted ([UC-W4](../use-cases/uc-w4-edit-workflow.md), 4b, [UC-W7](../use-cases/uc-w7-delete-workflow.md)).
- <a id="rg25"></a>**RG25** — An event starts a given workflow at most once: the pair (workflow, event id) is unique ([B8](../../requirements/constraints.md#b8), [UC-X1](../use-cases/uc-x1-detect-action.md)). A processed event is forgotten 15 days after it was handled: services resend an event within minutes or hours, never weeks later.

## Runs and notices

- <a id="rg26"></a>**RG26** — A run record copies the workflow's id and name, and each step's node, service and operation, so it stays readable after the workflow changes or is deleted. It never changes once the run ends ([UC-W7](../use-cases/uc-w7-delete-workflow.md#run-records-after-deletion)).
- <a id="rg27"></a>**RG27** — The data published by nodes is never stored in a run record ([UC-W9](../use-cases/uc-w9-view-run.md)).
- <a id="rg28"></a>**RG28** — A run record is deleted 15 days after the run ends, unless an audit entry links to it. All run records are deleted with their account ([UC-W8](../use-cases/uc-w8-run-history.md#retention)).
- <a id="rg29"></a>**RG29** — A failed, stopped or partial run raises a notice for its owner, and so does a revoked subscription. A notice is seen once opened or dismissed ([UC-W10](../use-cases/uc-w10-failures-warnings.md)).

## Templates

- <a id="rg30"></a>**RG30** — A predefined template has no owner and is visible to everyone. A user's template is visible only to them, and only they can delete it ([UC-T1](../use-cases/uc-t1-browse-templates.md), [UC-T5](../use-cases/uc-t5-create-template.md#template-rules)).
- <a id="rg31"></a>**RG31** — A template is a copy, without credentials: changing or deleting the workflow it came from does not change it. An `invalid` workflow cannot become a template ([UC-T5](../use-cases/uc-t5-create-template.md)).

## Administration

- <a id="rg32"></a>**RG32** — An account is `active`, `disabled` or `banned`. Only an active account can sign in ([UC-M2](../use-cases/uc-m2-disable-ban-user.md#disable-and-ban-rules)).
- <a id="rg33"></a>**RG33** — Banning an account deletes its subscriptions, and its email and Google identity cannot register again until the ban is lifted ([UC-M2](../use-cases/uc-m2-disable-ban-user.md#disable-and-ban-rules)).
- <a id="rg34"></a>**RG34** — An admin cannot disable or ban their own account ([UC-M2](../use-cases/uc-m2-disable-ban-user.md), 2a).
- <a id="rg35"></a>**RG35** — Every state-changing admin action creates an audit entry, which is never changed or deleted ([X14](../../requirements/constraints.md#x14), [UC-M5](../use-cases/uc-m5-audit-log.md)).
- <a id="rg36"></a>**RG36** — A run linked from an audit entry is kept as long as the entry, unless its account is deleted; the entry then keeps the run's id ([UC-M5](../use-cases/uc-m5-audit-log.md)).

## Account deletion

- <a id="rg42"></a>**RG42** — Deleting an account deletes everything it owns: sessions, links, passkeys, Google identity, subscriptions (after revoking their tokens), workflows with their trigger states and processed events, templates, runs and notices. Audit entries are kept, with their copied names ([UC-A12](../use-cases/uc-a12-delete-account.md#what-is-deleted)).
- <a id="rg43"></a>**RG43** — The last admin cannot delete their account ([UC-A12](../use-cases/uc-a12-delete-account.md), 5a).

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version, derived from the validated use cases. | Jean-Marc |
| 2026-12-07 | Passkeys and sign-in lockout added (UC-A10, UC-A11, UC-A3), from the former persistence page. | Jean-Marc |
| 2026-12-07 | Validated. RG1 follows the username rules of UC-A1; RG10 cites ADR 0018; processed events are kept 15 days (RG25); passkey email (RG37); account deletion (RG42, RG43). | Jean-Marc |
| 2026-12-07 | Chapter renumbered from 4 to 2: the overview chapter is removed, and the backend chapter takes number 3. | Jean-Marc |
