---
title: Notifications in Slack -- the Team's Channel for Planton's Failures and Approvals
description: How an organization connects its Slack workspace (Add to Slack, or its own Slack app on a self-hosted Planton or Planton Desktop) and routes Planton's own notices -- each failure and each run waiting for approval, from the environments it picks -- to a channel; the SlackConnection and NotificationRoute manifests, `planton apply`/`get`/`delete` and the MCP tools (`list_slack_channels`, `apply_notification_route` and their siblings), what Slack is allowed to do and never does, every refusal a route shows and its fix, and who may do what. Read when a person asks to send failures or approvals to Slack, connect Slack, why a channel got nothing, or how to stop the posts.
---

# Notifications in Slack

Read this when someone says "send our prod failures to #prod-alerts", "connect Slack to Planton", "why didn't Slack get the failed deploy", or "stop posting to that channel". People-facing steps are the console's **Connections → New Connection → Slack** and **Organization Settings → Notifications**; this file is the agent's version, with the reasons.

## The doctrine in one sentence

A team connects its Slack workspace once and routes Planton's own notices -- a run that failed, a run waiting for a person -- to the channels it already watches; people keep their own notices as before, and Planton only ever posts and lists channels, never reads.

## What it is

- **A Slack connection** (`SlackConnection`) is one workspace, connected once per organization. Planton posts into it as the bot `@planton`, through a bot token kept as a secret in the organization.
- **A notification route** (`NotificationRoute`) sends the organization's notices to one channel through a connection: `failures`, `waiting_for_approval` (a monthly limit's hold included), or both, from the environments it names. No environments means every environment, including ones made later.
- **A route posts each matching notice once**, with what happened, the environment and the resource, and an **Open in Planton** button. It posts only runs that start after the route exists, never older ones. A notice missed while Slack was down is not sent again.
- **A route names its channel by Slack's id** (`C0123ABCD`, `G...` for a private channel), so renaming the channel keeps the posts coming.

## Before you act: what to tell the person

Say what will happen, then ask for the yes; narrate as you go; say the result after.

- **What Slack will let Planton do:** post notices, post in public channels without an invite, list public channels, and list the private channels it was invited to. Nothing else: Planton never reads messages, never sees people, and holds no user token.
- **Where the token lives:** with Add to Slack, Slack hands the bot token to Planton's server, which keeps it as a new organization secret named after the connection; it never reaches the browser or the agent. With their own Slack app, the person stores the token as a secret themselves.
- **How to undo it:** delete the route (its channel stops getting notices), or delete the connection (its routes stop). Deleting a connection never removes Planton from the workspace, because Slack gives an app one bot token per workspace, shared with anything else of Planton's installed there; removing Planton is done in Slack's own app settings.

## Connecting Slack

- **Add to Slack** (hosted Planton) needs a person at the consent screen, so it is the person's step in the console: **Connections → New Connection → Slack**, name it, **Add to Slack**, pick the workspace, **Allow**. Send them there; an agent cannot complete it. One connection per workspace.
- **Your Own Slack App** (a self-hosted Planton, Planton Desktop): the wizard shows the app manifest (bot Planton, the four scopes, token rotation off). The person creates and installs the app in Slack and stores its **Bot User OAuth Token** (`xoxb-...`) as a secret. Then the connection can be applied:

```yaml
apiVersion: connect.planton.ai/v1alpha1
kind: SlackConnection
metadata:
  org: acme
  slug: acme-slack
spec:
  auth_mode: customer_app
  bot_token:
    secret: acme-slack-bot-token
```

A rotating token (`xoxe.`) is refused: it expires within hours, and Slack can't turn rotation off once an app has it. The fix is a new app made from Planton's manifest (rotation off), and its bot token. Never a user token (`xoxp-`): it would post as the person who made it.

## Routing notices: the loop

1. **Find the connection.** `search_api_resources` with `api_resource_kind` `slack_connection`, or `planton get SlackConnection <slug> -o json`. None: send the person to connect Slack first.
2. **Find the channel's id.** `list_slack_channels` with the org and the connection's slug answers every public channel and the private channels Planton was invited to. A private channel that isn't listed needs `/invite @planton` in Slack first.
3. **Show the route and ask for the yes:** the channel, which notices, which environments (none = every environment).
4. **Apply it.** `apply_notification_route` (org, name, connection, channel_id, channel_name, categories, environments), or `planton apply -f route.yaml`:

```yaml
apiVersion: notification.planton.ai/v1alpha1
kind: NotificationRoute
metadata:
  org: acme
  slug: prod-alerts
spec:
  slack:
    connection: acme-slack
    channel_id: C0123ABCD
    channel_name: prod-alerts
  categories:
    - failures
    - waiting_for_approval
  environments:
    - prod
```

5. **Say the result:** the route, and that the next matching notice posts there. Read routes back with `list_notification_routes` or `get_notification_route`; remove one with `delete_notification_route` or `planton delete NotificationRoute <slug>`, on the person's yes.

## When a post doesn't land

The route's page in **Organization Settings → Notifications** shows what its last delivery did. Slack's refusals, and the fix for each:

| The route says | Fix |
|---|---|
| Planton isn't in the private channel | In Slack, `/invite @planton` in that channel |
| The channel is gone or archived | Apply the route with another channel |
| The app was removed from the workspace | The person runs **Verify** on the connection and chooses **Add to Slack Again** |
| Slack doesn't accept the token, or the workspace is deactivated | Verify the connection; add Planton again, or store a new token for their own app |
| A scope is missing | **Add to Slack Again**, which asks for every scope it needs |
| Slack is limiting the workspace's app | Nothing: the next notice posts as usual |

## Who may do what

- Owners and Infrastructure Admins connect Slack, change or delete a connection, and add, edit or delete routes.
- Developers may also verify a connection and list its channels (acting through it).
- Every member reads connections and routes.

A refusal names the role it takes; tell the person, never retry around it.

## Objections, answered with facts

- **"Will it read our Slack?"** No. Its four scopes post and list channels; it never reads messages or sees people.
- **"Where's the token?"** In the organization's secret store, read by Planton's server only when it posts.
- **"Will it spam the channel?"** One post per failed or waiting run, from the environments the route names, and only runs that start after the route exists.
- **"Can we approve from Slack?"** No. Approvals stay in Planton, behind its passkey.
- **"How do we remove it?"** Delete the routes and the connection in Planton; uninstall the app in Slack's own settings to remove Planton from the workspace.
