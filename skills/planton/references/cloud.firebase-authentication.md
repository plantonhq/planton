---
title: Firebase Authentication Through Planton
description: An app's sign-in that Planton deployed (a GcpIdentityPlatformConfig component, and any GcpIdentityPlatformTenant on it), read without a Google Cloud login. Covers how sign-in is set up (edition, sign-in methods, authorized domains, multi-factor, SMS regions, request logging, tenants, how many users), usage (monthly active users by pricing tier, daily new sign-ins, SMS by region), finding a user by a whole email, phone number or UID, pages of users, one user's record with custom claims, sign-in activity from Identity Platform's request logs (why a user can't sign in), disabling, enabling, signing out everywhere and deleting a user (the person's acts, never an agent's), the Access Log, the MCP tools, the connection's Firebase Authentication Operations use, who may do what, what Planton never does, and the objections people raise. Read when someone asks why a user can't sign in, whether a user exists, what sign-in methods or domains an app allows, how many users or monthly active users it has, to disable, sign out or delete a user, whether Planton can read passwords, or who looked at the users.
---

# Firebase Authentication Through Planton

A person asks why a customer can't sign in, whether an address has an account, which sign-in methods their app allows, or how many monthly active users it has. Planton answers without a Google Cloud login: through `planton gcp firebase-auth` on the CLI arm, through the platform's Firebase Authentication tools on the platform-tools arm. Every look, read and act is judged in the environment of the component that deploys the sign-in and written to the organization's Access Log before Google is asked. A coding agent looks wherever its person may, reads users and sign-in activity only outside protected environments and only through the CLI, and never disables, enables, signs out or deletes a user. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every read here obeys.

An app's users are people. Before a read, tell the person what it will show and that it is its own line in the Access Log; after it, say what the record means for their question and nothing more.

## Name the project once

Sign-in is named by the GcpIdentityPlatformConfig infra component that deploys it. A tenant is its own GcpIdentityPlatformTenant component, and either opens the same view.

- `<slug> --env <env>`, or `-r GcpIdentityPlatformConfig/<slug> --env <env>` (or `-r GcpIdentityPlatformTenant/<slug>`).
- The whole `-r <org>/<env>/GcpIdentityPlatformConfig/<slug>`, or the component's id. In a script, write the whole form.
- `--tenant <id>` reads one tenant instead of the project.
- `planton gcp firebase-auth ls` lists the projects Planton deploys that you may see (`--env` narrows); it reads only Planton's records.

In the console, the component's page has **Open in Firebase Authentication**, at `/{org}/gcp/firebase-auth/{env}/{slug}`.

On the platform-tools arm, `find_gcp_firebase_auth_projects` lists them, and `get_gcp_firebase_auth_project` takes `org`, `env` and `slug`, and `part` (overview or usage). No MCP tool reads users, sign-in activity or the Access Log: those are read through the CLI.

## Look: how is sign-in set up?

```bash
planton gcp firebase-auth config shop-auth --env staging
planton gcp firebase-auth config -r GcpIdentityPlatformConfig/shop-auth --env staging --tenant acme-retail-k3p9q
```

- `config` shows the project as the Firebase console leads it: the edition, how many users it holds, whether request logging writes sign-ins to Cloud Logging, the sign-in methods (a test phone number's code is never shown), authorized domains, multi-factor, SMS regions, its tenants, and the component that deploys it. `-o json` gives the answer whole.
- It names no user, so it is a look like the charts.
- Everything it shows changes through the component and a deploy, never behind Planton's back.

## Usage

```bash
planton gcp firebase-auth usage shop-auth --env staging
```

Monthly active users by pricing tier, daily new sign-ins, and SMS sent, verified and blocked by region. These are Google's beta Cloud Monitoring numbers: they are the project's, never one tenant's, and Cloud Monitoring keeps six weeks of them. Usage names no user. On the platform-tools arm, `get_gcp_firebase_auth_project` with `part: usage` returns the same.

## Find a user

```bash
planton gcp firebase-auth users get shop-auth --env staging --email maya@example.com
planton gcp firebase-auth users get shop-auth --env staging --phone +16505550101
planton gcp firebase-auth users get shop-auth --env staging --uid sqlx6fIZqPe0rBOsO01vTxcnCEG2 --out maya.json
planton gcp firebase-auth users list shop-auth --env staging --sort created --page 2
```

- `users get` finds one user by a whole `--email`, an E.164 `--phone` (with its country code) or a `--uid`: whether they can sign in and why not, their providers, when they were created, last signed in and last active, their second factors, and their custom claims. `--out` writes the record whole to a file (JSON) instead of the screen.
- **Partial text is refused before Google is asked.** Firebase Authentication matches whole values only, and a partial search would answer with every user, so `--email maya` never reaches Google.
- `users list` reads pages of 50 newest first, by last sign-in (`--sort signed-in`, the default) or by creation (`--sort created`); `--page` reads a later one. `--tenant` reads a tenant's users.
- **Password hashes and salts never reach Planton.** The connection never reads the project's password-hash key, so no record Planton reads carries a password in any form.
- Each read is its own Access Log line, naming what was asked (the email, phone number or UID typed, or the page and its order), never who Google answered with.

## Why can't this user sign in: sign-in activity

```bash
planton gcp firebase-auth activity shop-auth --env prod --email maya@example.com --since 24h
planton gcp firebase-auth activity shop-auth --env staging --result failed --tail 50
planton gcp firebase-auth activity shop-auth --env staging --uid sqlx6fIZqPe0rBOsO01vTxcnCEG2 --follow
planton gcp firebase-auth activity shop-auth --env staging --since 24h --out signins.json
```

- `activity` reads Identity Platform's request logs: each call's method, its result, the caller's IP address and user agent. `--result failed|succeeded`, `--uid` or `--email`, `--since` and `--until` narrow it; `--tail` sets how many lines; `--follow` keeps reading; `--out` writes it to a file.
- **INVALID_LOGIN_CREDENTIALS hides which part was wrong.** Google answers the same whether the email or the password was wrong, so never tell the person which one it was.
- **Token refreshes aren't logged.** A user who stays signed in writes nothing here until they sign in again.
- **Request logging must be on** (User Activity Logging). `config` says whether it is; it is the component's field `spec.requestLoggingEnabled: true`, a change the person approves. A tenant's own request logging can't be turned on through the GcpIdentityPlatformTenant kind.

A support answer reads the user first (`users get`: disabled, no such provider, a second factor), then their activity for the failing call, and says what the two show together. In a protected environment an agent reads neither: it hands the person these commands.

## Disable, enable, sign out, delete: the person's

A coding agent never disables, enables, signs out or deletes a user: the server refuses it, whatever role its person holds. When one is what the person needs, say what it does and hand them the command:

```bash
planton gcp firebase-auth users disable shop-auth --env prod --uid sqlx6fIZqPe0rBOsO01vTxcnCEG2 --reason "Account takeover reported"
planton gcp firebase-auth users enable shop-auth --env prod --uid sqlx6fIZqPe0rBOsO01vTxcnCEG2
planton gcp firebase-auth users sign-out shop-auth --env staging --uid sqlx6fIZqPe0rBOsO01vTxcnCEG2
planton gcp firebase-auth users delete shop-auth --env staging --uid sqlx6fIZqPe0rBOsO01vTxcnCEG2 --tenant acme-retail-k3p9q
```

- **Disable** stops the user signing in and also signs them out everywhere, because enabling them again would otherwise bring their old sessions back. **Enable** lets them sign in again.
- **Sign out everywhere** ends their sessions at the next token refresh, within about an hour, unless the app's backend checks revocation; it doesn't stop them signing in again.
- **Delete** is for good. The app's on-delete functions run, and if the person signs up again they get a new UID.
- Each asks first; `--yes` is that yes ahead of time. A protected environment asks why (`--reason`).
- Each is written to the Access Log before Google is asked, and sent once.

## Who may do what

| Act | Who, by default | A coding agent |
|---|---|---|
| Look (config, usage) | GCP Firebase Authentication Viewer, Infrastructure Admin, Auditor, Developer, Organization Owner | Wherever its person may, CLI and MCP |
| Read users and sign-in activity | GCP Firebase Authentication Reader, GCP Firebase Authentication Editor, Developer, Organization Owner | Only outside protected environments, only through the CLI |
| Disable, enable, sign out, delete | GCP Firebase Authentication Editor, Developer, Organization Owner | Never |

Each is held in the component's environment. Reading users is like reading logs: an organization-wide grant reaches a protected environment. For the acts, an organization-wide grant stops at a protected environment; a grant made on that environment itself acts there, and the act asks why. **A coding agent** writes a person's record or their sign-in activity to a workspace file (`--out`), never into the chat, and quotes only what answers the question. Tell the person before trying when you expect a refusal. Granting a role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant gcp-firebase-auth-viewer --to priya@acme.com --env prod
planton grant gcp-firebase-auth-reader --to leo@acme.com --env staging
planton grant gcp-firebase-auth-editor --to maya@acme.com --env prod
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton gcp firebase-auth access-log shop-auth --env staging --since 168h
planton gcp firebase-auth access-log --act read_users --person grace@acme.example
```

Every look, read and act is a line in the organization's Access Log before Google is asked, and one whose line can't be written doesn't happen. Refusals are lines too. Each line says who (and the agent that acted with them), what they asked, the project and tenant, the connection, the component's environment, and how it ended; never a user Google answered with. `--act`, `--person`, `--since` and `--until` narrow it. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## The connection, and when Google refuses

The Google Cloud connection's **Firebase Authentication Operations** use reads the config, tenants, users, request logs and usage, and changes users (update and delete). It never creates a user and never reads the password-hash key. A connection made before the use gets it by updating its grant, which an Owner or Infrastructure Admin does; no Planton role fixes a refusal from Google. Control stays in the customer's own Google Cloud project, where they can narrow or remove the grant at any time.

## What Planton doesn't do

Create or import users, edit a user, reset a password, act on many users at once, export users, or search by part of a value. Point the person to their app or the Firebase console for those.

## Objections, answered with facts

- **"Can Planton read my users' passwords?"** No. Password hashes and salts never reach Planton, and the connection never reads the password-hash key.
- **"Will the agent delete or lock out my users?"** No. A coding agent never disables, enables, signs out or deletes a user; the server refuses it. Those are the person's, each asked first.
- **"Can the agent browse all my users?"** Only outside protected environments, only through the CLI, one whole email, phone number or UID or one page at a time, each read its own Access Log line.
- **"Who saw whose record?"** The Access Log names each read and what was asked.
- **"How do I take the access back?"** Update the connection's grant to leave out Firebase Authentication Operations, or narrow or remove the role in your own Google Cloud project; a person's reach ends when their Planton role is taken away.
