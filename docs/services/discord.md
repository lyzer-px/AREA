# Discord

Discord posts messages in a channel. When connecting, the user picks a server and a channel on Discord's page, and Discord creates a webhook in that channel for AREA. Package: `server/internal/services/discord`.

## Actions

None.

## REActions

### `send_message`: post a message in the connected channel

| Field | Type | Required | Values |
|---|---|---|---|
| `text` | string | Yes | 1 to 2,000 characters, not only spaces |

| Published key | Type | Example |
|---|---|---|
| `message_id` | string | `1198765432109876543`: the id of the message posted |

- **The channel is the one picked when connecting.** The node has no channel field. To post in another channel, disconnect and connect again.
- **No mention pings anyone.** The message is sent with `allowed_mentions: {"parse": []}`: an `@everyone` copied from another service stays text.
- **A text Discord would refuse fails before any request**, with `text` `too_long` or `required`.
- **A refusal by Discord** is a `catalog.ServiceError` with Discord's message and status, such as `Unknown Webhook (HTTP 404)` when the webhook was deleted in Discord, or `You are being rate limited. (HTTP 429)`.

## Scopes

| Scope | Why |
|---|---|
| `identify` | The Discord username shown in the catalogue (`GET /users/@me`) |
| `webhook.incoming` | The webhook in the channel the user picks, which the messages go through |

The credential AREA keeps is the webhook: `<webhook id>/<webhook token>`, stored encrypted. The access and refresh tokens are not kept: posting through the webhook needs none. Disconnecting deletes the webhook (`DELETE /webhooks/{id}/{token}`); a webhook already deleted counts as done.

## Credentials

1. Open the [Discord developer portal](https://discord.com/developers/applications) and create an application.
2. In **OAuth2**, copy the client ID and reset the client secret.
3. Add the redirect `AREA_SERVER_URL/services/discord/callback`, such as `http://localhost:8080/services/discord/callback`.
4. Set `DISCORD_CLIENT_ID` and `DISCORD_CLIENT_SECRET` in `.env`. Both empty: Discord shows disabled in the catalogue. Only one set: the server does not start.

The whole setup, down to the MVP demo in the web client, step by step: [Set up Discord for the MVP demo](../development/discord-setup.md).

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-10 | First version: the `send_message` REAction, the scopes and the webhook kept as the credential (AREA-305). | Liam |
| 2026-12-10 | A link to the step-by-step setup guide (AREA-312). | Liam |
