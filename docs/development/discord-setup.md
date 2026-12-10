# Set up Discord for the MVP demo

For Edouard. About 15 minutes. At the end, a workflow made in the web client posts two messages in a Discord channel every minute.

The MVP demo is: a time block → a Discord message → a condition on the weekday → a second Discord message. The server and the web pages for it are on `dev`. What's missing is a real Discord application whose ID and secret are in your `.env`. Without it, the Services page shows "Discord is not available on this server".

How Discord works in AREA (scopes, what is stored): [docs/services/discord.md](../services/discord.md).

## 1. Create the Discord application

1. Open the [Discord developer portal](https://discord.com/developers/applications) and sign in with your Discord account.
2. Click **New Application**, name it `AREA (dev)`, accept the terms, and click **Create**.
3. Open **OAuth2** in the left menu.
4. Under **Redirects**, click **Add Redirect** and paste exactly:
   ```
   http://localhost:8080/services/discord/callback
   ```
   Then click **Save Changes** at the bottom of the page.
   - This is `AREA_SERVER_URL` followed by `/services/discord/callback`. If your server runs elsewhere, use that address instead.
5. Copy the **Client ID**.
6. Click **Reset Secret**, confirm, and copy the **Client Secret**. Discord shows it only once.

No bot is needed. AREA asks only for the `identify` and `webhook.incoming` scopes.

## 2. Make a test Discord server

1. In the Discord app, click **+** (Add a Server) → **Create My Own** → **For me and my friends**. Name it `AREA test`.
2. Create a text channel `#area-demo`.

You own this server, so you have the "Manage Webhooks" permission that connecting needs. On a server you don't own, ask for that permission first.

## 3. Put the credentials in `.env`

1. From the repository root, create `.env` if you don't have it yet:
   ```sh
   cp .env.example .env
   ```
2. Open `.env` in your editor and fill in the two lines:
   ```
   DISCORD_CLIENT_ID=<the client ID>
   DISCORD_CLIENT_SECRET=<the client secret>
   ```
   - Set both or neither. With only one set, the server refuses to start.
3. Restart the stack so the server reads them:
   ```sh
   docker compose up -d --build --wait
   docker compose up -d --force-recreate --wait server
   ```

**The secret stays secret.**
- `.env` is ignored by git: never commit it.
- Never paste the secret in Jira, a pull request, Discord or any chat.
- If a teammate needs the same application, send the secret through a private channel that keeps no history, such as a password manager's sharing.
- If it ever leaks, click **Reset Secret** again and update `.env`.

## 4. Check that Discord is on

1. Open `http://localhost:8081` and register. Confirm the account with the link in Mailpit (`http://localhost:8025`), then sign in.
2. Click **Services** in the link bar.
3. Discord must show **Not connected** with a **Connect** link. If it says "Discord is not available on this server", see [Troubleshooting](#6-troubleshooting).

## 5. Run the demo

1. On **Services**, click **Connect** next to Discord.
2. On Discord's page, pick the `AREA test` server and the `#area-demo` channel, then click **Authorize**.
3. You're back on Services with "Discord connected." and "Connected as <your Discord name>".
4. Click **Workflows**, then **New workflow**, and fill in the form:

   | Field | Value |
   |---|---|
   | Name | `Demo` |
   | Every | `1`, unit `minutes`, time zone left as is (your browser's) |
   | First message | `It is {{ clock.time }}` |
   | If | `weekday`, `is`, and today's weekday in lower case, such as `thursday` |
   | Second message | `Same day! First message: {{ first_message.message_id }}` |

   Type the `{{ … }}` keys exactly as shown: the server fills them in when the workflow runs.
5. Click **Save**. The status must read **complete**.
   - **draft** with "Connect Discord": Discord was connected after the form was opened. Click **Save** again.
   - Anything shown in red next to a field: fix it and save again.
6. Tick **On** next to **Save**.
7. Wait about 75 seconds: the first run starts 60 to 75 seconds after switching on. To skip the wait, click **Run now**: the run's page opens, and **Reload** shows its steps.
8. Check the result:
   - `#area-demo` has the two messages.
   - **Runs** (on the workflow's page) lists a run with the outcome `succeeded`. Open it: four steps, `check` took the `then` branch.
9. Change the condition to another weekday and save: the workflow stays on. The next run posts only the first message: `check` takes the `else` branch, and `second_message` is `not run`.
10. Untick **On** when you're done, or Discord gets a message every minute.

That's the MVP demo, done.

## 6. Troubleshooting

| What you see | Cause | Fix |
|---|---|---|
| "Discord is not available on this server" | The server started without both Discord variables | Check the two lines in `.env`, then run the `--force-recreate` command of step 3 |
| The server container doesn't start | Only one of the two variables is set | Set both, or empty both |
| Discord's page says "Invalid OAuth2 redirect_uri" | The redirect in the portal doesn't match | Make it exactly `http://localhost:8080/services/discord/callback`, then **Save Changes** |
| "Connecting was cancelled." | You clicked **Cancel** on Discord's page | Click **Connect** again |
| "Connecting failed. Try again." | Discord refused the code, often after a secret reset | Check that `.env` has the current secret, recreate the server, and connect again |
| A run failed with `Unknown Webhook (HTTP 404)` | The webhook was deleted in Discord (channel settings → Integrations) | On Services, click **Disconnect**, then **Connect** again |
| "This workflow is already running." | **Run now** while a run of it is still going | Wait a few seconds, then click again |
| No run after 2 minutes | The workflow is off, or not `complete` | On Workflows, check the status and that **On** is ticked |

Server logs: `docker compose logs server`. They never contain the secret or the webhook token.

## Done when

- [ ] Steps 1 to 5 pass on your machine.
- [ ] Your `.env` has the Discord credentials, and nothing secret is in git, Jira or chat.
