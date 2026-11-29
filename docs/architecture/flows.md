# Flows

Five flows cross the layers: saving a workflow, running it, handling revoked access, confirming an account, and resetting a password. Each diagram names the layers it touches. Client requests enter through the HTTP API, which calls only the application layer. The application layer calls the domain, the store and the mailer. Hooks and the engine run without the HTTP API.

## Saving a workflow

The web builder sends the workflow as JSON. The server checks it before storing it. Incomplete workflows are stored as drafts that cannot run.

```mermaid
sequenceDiagram
    autonumber
    participant Web as Web builder
    participant API as HTTP API
    participant Wf as Workflow use case
    participant Dom as Domain
    participant Repo as Repository
    Web->>API: Save workflow (JSON)
    API->>Wf: Save workflow
    Wf->>Dom: Check structure and references
    alt Valid
        Dom-->>Wf: OK
        Wf->>Repo: Store workflow
        Wf-->>API: Saved
        API-->>Web: Saved
    else Required field missing
        Dom-->>Wf: Incomplete
        Wf->>Repo: Store as draft
        Wf-->>API: Saved as draft
        API-->>Web: Saved as draft, cannot run
    else Invalid structure
        Dom-->>Wf: Error with the invalid node
        Wf-->>API: Invalid workflow
        API-->>Web: Rejected, link shown in red
    end
```

The editor blocks invalid links while the user draws them. The server repeats the check, because the API can be called without the editor.

## Running a workflow

A hook detects an Action, the engine runs the workflow, and an adapter performs each REAction. No client needs to be open.

```mermaid
sequenceDiagram
    autonumber
    participant Ext as External service
    participant Hook as Hook
    participant Eng as Workflow engine
    participant Repo as Repository
    participant Adp as Service adapter

    Ext->>Hook: Event (webhook or poll)
    Hook->>Repo: Is this event already processed?
    Repo-->>Hook: No
    Hook->>Repo: Mark event as processed
    Hook->>Eng: Start workflow run
    Eng->>Repo: Load workflow
    Repo-->>Eng: Workflow JSON
    Eng->>Adp: Run each REAction in order
    Adp->>Ext: API call
    Ext-->>Adp: Response
    Adp-->>Eng: Result
```

- If a REAction fails, the run stops and the app shows a warning to the user. No email is sent.
- If an event arrives twice, `processed_events` stops the second run.
- The app shows the warning live while it is open. If the app is closed, the warning is shown at the next login.

## Revoked access

Before a run, the engine refreshes the OAuth access token of each service the workflow uses. The provider answers `invalid_grant` when the user has revoked access. The workflow then stops before any REAction runs, and the user is asked to reconnect the service. A refresh that fails for another reason does not revoke access. The run fails with a warning and is not retried. **Decided.**

```mermaid
sequenceDiagram
    autonumber
    participant Hook as Hook
    participant Eng as Workflow engine
    participant Repo as Repository
    participant App as Web or mobile app

    Hook->>Eng: Start workflow run
    Eng->>Repo: Load subscription for the service
    Repo-->>Eng: Status revoked
    Eng->>Repo: Mark workflow as needing reconnection
    Eng-->>Hook: Run stopped, no REAction executed
    App->>Repo: Load workflows
    Repo-->>App: Workflow shows "Reconnect service"
```

## Confirming an account

An account with a password can log in only after it confirms its email address. Accounts created with Google sign-in are not asked to confirm, because Google has verified the address.

```mermaid
sequenceDiagram
    autonumber
    participant User
    participant App as Web or mobile app
    participant API as HTTP API
    participant Acc as Account use case
    participant Repo as Repository
    participant Mail as Mailer
    participant SMTP as SMTP server

    User->>App: Register with username, email, password
    App->>API: Register
    API->>Acc: Register
    Acc->>Repo: Store user, not yet confirmed
    Acc->>Mail: Send confirmation link
    Mail->>SMTP: Send email
    alt Sent
        Acc-->>API: Account created
        API-->>App: Account created, check your email
    else Not sent
        Acc-->>API: Stored, mail failed
        API-->>App: Warning, the email could not be sent
    end
    SMTP-->>User: Confirmation email
    User->>App: Open the link
    App->>API: Confirm (token)
    API->>Acc: Confirm (token)
    Acc->>Repo: Set confirmed at
    Acc-->>API: Email confirmed
    API-->>App: Email confirmed
    User->>App: Log in
    App->>API: Log in
    API->>Acc: Log in
    Acc->>Repo: Check confirmed at
    alt Not confirmed
        Acc-->>API: Refused
        API-->>App: Refused, confirm your email first
    else Confirmed
        Acc-->>API: Logged in
        API-->>App: Logged in
    end
```

- Email is sent over SMTP. The server reads the SMTP settings from environment variables.
- Docker Compose runs Mailpit in development. It catches every email in a web page, so no real mail is sent during development or the demo.
- The link carries a token and is valid for 20 minutes. A link used after that is refused. **Decided.**
- A user can request a new link. **Decided.**
- When the email cannot be sent, the app warns the user. **Decided.**

## Resetting a password

A user with a password who forgets it asks for a reset by email. Accounts created with Google sign-in have no password to reset.

```mermaid
sequenceDiagram
    autonumber
    participant User
    participant App as Web or mobile app
    participant API as HTTP API
    participant Acc as Account use case
    participant Repo as Repository
    participant Mail as Mailer
    participant SMTP as SMTP server

    User->>App: Forgot password, enter email
    App->>API: Request reset
    API->>Acc: Request reset
    Acc->>Repo: Find account by email
    alt Account exists
        Acc->>Mail: Send reset link
        Mail->>SMTP: Send email
    end
    Acc-->>API: Check your email
    API-->>App: Check your email
    SMTP-->>User: Reset email
    User->>App: Open the link, enter a new password
    App->>API: Reset (token, new password)
    API->>Acc: Reset (token, new password)
    Acc->>Repo: Check token, store new password hash
    Acc-->>API: Password changed
    API-->>App: Password changed, you can log in
```

- The reset email is sent over SMTP, like the confirmation email. Mailpit catches it in development.
- The link is valid for 20 minutes, as the confirmation link is. **Decided.**
- The app gives the same answer whether or not the email has an account, so it does not reveal which emails are registered. **Decided.**
- A reset ends the user's other sessions. **Decided.**

## Screens

The screens each client shows. Both clients follow the same flow order: landing, login, then the main screens.

**Web client:** landing page, login, services, admin, and the workflow editor.

**Mobile client:** landing, login, workflow list (with enable and disable), runs and warnings, and the server address setting. The mobile client does not build workflows.
