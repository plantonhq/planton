---
title: "Messaging"
description: "Connect your team's Slack workspace and route Planton's failure and approval notices to the channels your team watches"
icon: connect
order: 65
tags:
  - Connect
  - Slack
  - Notifications
---

# Messaging

Planton tells the people involved when their own runs fail or wait for them. A team also wants the 2 a.m. scheduled deploy that failed to land where it already watches its systems, whether or not anyone started it. Messaging connections carry Planton's notices into your team's chat. Today that is Slack.

Two records do the work:

- **A Slack connection** is one Slack workspace, connected once. Planton posts into it as its bot, `@planton`, through a bot token kept as a secret in your organization.
- **A notification route** sends your organization's notices to one Slack channel through that connection: which notices, and from which environments.

People keep getting their own notices exactly as before. A route adds the team's channel beside them.

## Connect Slack

Open **Connections**, choose **New Connection**, then **Slack**. The wizard offers two ways in.

### Add to Slack

Name the connection and choose **Add to Slack**. Slack opens a window that asks your workspace's admin to let Planton:

- post notices;
- post in public channels without an invite;
- list public channels;
- list the private channels it was invited to.

Planton never reads messages and never sees your people. Pick the workspace and choose **Allow**. Slack hands the bot token to Planton's server, which keeps it as a new secret in your organization, named after the connection. The token never reaches your browser. The connection opens ready, and **Verify** says which bot it posts as and in which workspace.

An organization holds one connection per Slack workspace. When the app was removed from your workspace, or Planton needs a scope it wasn't given, the connection's **Verify** says so and offers **Add to Slack Again**.

### Your Own Slack App

On a self-hosted Planton or on Planton Desktop, where Planton's own Slack app isn't available, you create the app yourself:

1. The wizard shows the app manifest: a bot named Planton, the same four scopes, and token rotation off. Copy it, and create the app in Slack from that manifest.
2. Install the app in your workspace, copy its **Bot User OAuth Token** (`xoxb-...`), and store it as a secret in Planton.
3. Pick that secret in the wizard's **Bot Token** step. Planton asks Slack who the token belongs to and fills in the workspace.

A token that rotates (one starting `xoxe.`) is refused, because it expires within hours. Slack can't turn rotation off once an app has it, so create a new app from Planton's manifest, which keeps rotation off, and use its bot token.

You can also apply the connection from a manifest:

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

## Send notices to a channel

Open **Organization Settings**, then **Notifications**, and choose **Add Route**. Pick:

- the **Slack connection** to post through;
- the **channel**: every public channel, and the private channels Planton was invited to;
- the **notices**: **Failures** (a change that failed) and **Waiting for Approval** (a run waiting for a person, a monthly limit's hold included);
- the **environments** whose notices it carries. None means every environment, including ones you create later.

Each matching notice posts once, with what happened, the environment and the resource, and an **Open in Planton** button. A route posts only runs that start after it exists, never older ones.

Owners and Infrastructure Admins add, edit and delete routes. Every member can read where the organization's notices go.

The same route as a manifest, for `planton apply -f`:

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

A route names its channel by Slack's id, so renaming the channel in Slack keeps the posts coming. A coding agent can do the same through Planton's MCP server: `list_slack_channels` finds the channel's id and `apply_notification_route` saves the route.

## When a post doesn't land

Each route shows what its last delivery did. When Slack refuses a post, the route says why and what to do:

| What the route says | What to do |
|---|---|
| Planton isn't in the private channel | In Slack, type `/invite @planton` in that channel |
| The channel is gone or archived | Edit the route and choose another channel |
| The app was removed from the workspace | Open the connection, run **Verify**, and choose **Add to Slack Again** |
| Slack doesn't accept the token, or the workspace is deactivated | Verify the connection, and add Planton again or store a new token |
| A scope is missing | Run **Verify** on the connection and choose **Add to Slack Again**, which asks for every scope it needs |
| Slack is limiting the workspace's app | Nothing: the next notice posts as usual |

A notice missed while Slack was down isn't sent again; the next one posts as usual.

## Who can do what

| Action | Who |
|---|---|
| Connect Slack, change or delete a Slack connection | Owners and Infrastructure Admins |
| Verify a Slack connection, list its channels | Owners, Infrastructure Admins and Developers |
| Add, edit or delete a route | Owners and Infrastructure Admins |
| Read connections and routes | Every member |

## Removing Slack

Deleting a Slack connection lists the routes that post through it before you confirm, and they stop posting. A connection made with **Add to Slack** takes the secret Planton made for its token with it. Deleting it never removes Planton from your workspace: Slack gives an app one bot token per workspace, shared with anything else of Planton's installed there, such as a status page subscription. To remove Planton from the workspace, uninstall it in Slack's own app settings.

## What Planton doesn't do in Slack

- Approve a run. Approvals stay in Planton, behind its passkey.
- Read messages, people or channels' contents.
- Install across a whole Enterprise Grid organization. Installing in one workspace works on Grid.
