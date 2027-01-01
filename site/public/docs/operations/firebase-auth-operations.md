---
title: "Firebase Authentication"
description: "Work with your app's users in the Firebase Authentication Planton deployed: find a user, see how they sign in and why a sign-in failed, disable, sign out or delete them, read your monthly active users, and a record of every act"
icon: gcp
order: 31
tags:
  - Cloud Ops
  - Google Cloud
  - Firebase Authentication
  - Access Log
---

# Firebase Authentication

Your team works with the users of an app whose sign-in Planton deployed, from Planton instead of the Firebase console. Nobody needs a Google Cloud sign-in. A developer finds a user, sees whether and how they can sign in, reads why their last sign-ins failed, and disables, signs out or deletes them. Each person and each coding agent sees and does only what their role allows in the component's environment, and every read of a user and every act is written down before it reaches Google. The console, Planton Desktop and the `planton gcp firebase-auth` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the read or act]
  PL -->|secure connection| R[Runner in your network]
  R --> G[Your project's Firebase Authentication]
```

The [runner](/docs/runner) works inside your network, so your Google Cloud credentials never leave it.

## Open Your App's Users

The view opens from a GcpIdentityPlatformConfig component's page with **Open in Firebase Authentication**. A GcpIdentityPlatformTenant component opens its project's view with the tenant picked. The page leads with the project's edition, its Google Cloud project, how many users it holds, this month's monthly active users and whether sign-ins are logged. Its tabs are **Users**, **Sign-In Activity**, **Sign-In Method**, **Usage** and **Access Log**.

From the terminal, name the component by its slug with `--env`, or with `-r` as every Planton page opens it:

```bash
planton gcp firebase-auth ls
planton gcp firebase-auth config fbauth --env prod
planton gcp firebase-auth config -r GcpIdentityPlatformConfig/fbauth --env prod
```

Here `fbauth` is the component's name in Planton.

Only authentication Planton deployed can be opened. A project whose Firebase Authentication you already run opens once you declare it as a GcpIdentityPlatformConfig infra component with `adoptExisting: true` and deploy it: Planton takes over the existing config, and every user it already has, without remaking anything. A project recreated outside Planton, or a tenant deleted outside it, says so instead of showing something else.

## Find a User

**Users** opens on a search and a count. Nothing about any user is read until you search or browse:

- **Search** takes a whole email, a phone number with its country code (`+16505550101`), or a UID. Part of an email is refused before Google is asked, because Google, given part of an email, answers with every user.
- **Browse** lists users 50 at a time, newest first by last sign-in or by creation.

A user's page answers whether they can sign in: *Enabled* or *Disabled*, whether their email is verified, how they sign in (Password, Phone, Google, Apple, or Anonymous), when they were created, last signed in and last active, when they were last signed out everywhere and by whom, their second factors with the number masked, and their custom claims.

```bash
planton gcp firebase-auth users get fbauth --env prod --email maya@example.com
planton gcp firebase-auth users list fbauth --env prod --sort created --page 2
```

A user's password hash and salt, and your project's password-hash key, never reach Planton.

## Why Can't This User Sign In?

**Sign-In Activity** reads Identity Platform's request logs: each sign-in, sign-up, code sent and account change your app's users made, with its result, over a range or live. Narrow it to failures, or to one user by UID or whole email.

| Result | What it means |
|---|---|
| *Signed In* | Google accepted the sign-in |
| *Wrong Email or Password* (`INVALID_LOGIN_CREDENTIALS`) | Either the email or the password was wrong; Google doesn't say which, so nobody can learn which emails have accounts |
| *Account Disabled* (`USER_DISABLED`) | The user is disabled |
| Google's code (`TOO_MANY_ATTEMPTS_TRY_LATER`, `EMAIL_EXISTS`, ...) | Google refused the call for that reason |

Google writes these logs only while **User Activity Logging** is on. It is a setting of the GcpIdentityPlatformConfig component: set `requestLoggingEnabled: true` in its spec and deploy it. Google writes the logs to your project's Cloud Logging, which bills by the volume ingested beyond its free allotment. When it is off, the tab says so and reads nothing. A tenant keeps its own setting, which the tenant kind can't turn on yet. Token refreshes are never logged.

```bash
planton gcp firebase-auth activity fbauth --env prod --email maya@example.com --since 24h
planton gcp firebase-auth activity fbauth --env prod --result failed --follow
```

## Disable, Enable, Sign Out Everywhere, Delete

Each act is on one user's page, in **More**:

| Act | What it does |
|---|---|
| **Disable** | Stops new sign-ins and signs the user out on every device at their next token refresh, within the hour. It signs them out too because enabling a user again would otherwise bring back the sessions they held before |
| **Enable** | The user can sign in again. Sessions from before a disable stay ended |
| **Sign Out Everywhere** | The user's apps lose their session at their next token refresh, within about an hour, or sooner where your backend checks revocation (`verifyIdToken` with `checkRevoked`). They can sign in again at once |
| **Delete** | For good: their UID, sign-in methods and second factors go, your app's on-delete functions run, and a later sign-up gets a new UID |

Each act asks you to confirm, changes nothing a component declares, is written to the Access Log before Google is asked, and is sent to Google once: if the answer is lost on the way back, Planton says so and asks you to read the user again, rather than sending a disable or a delete twice. In a [protected environment](/docs/security/authentication-and-authorization) (one your team has marked as needing care, such as production), Planton asks you why first.

```bash
planton gcp firebase-auth users disable fbauth --env prod --uid sqlx6fIZqPe0rBOsO01vTxcnCEG2 --reason "Account takeover reported"
planton gcp firebase-auth users delete fbauth --env staging --uid vU1bEC2NuvYzbSVqsJVwkZmn2XL2
```

What your project declares (sign-in methods, authorized domains, multi-factor, SMS regions, request logging, tenants) shows on **Sign-In Method**, read live from Google, with test phone numbers' codes hidden. It changes only through its component and a deploy, so Planton's record and Google stay the same.

### What stays in the Firebase console

Creating or importing users, editing a user or their custom claims, resetting a password, resending a verification email, removing a second factor, acting on many users at once and exporting users stay in the Firebase console or your Admin SDK code. Search takes whole values only: Google can't search by part of an email.

## Usage

**Usage** reads Google's own numbers from Cloud Monitoring: this month's monthly active users by pricing tier, new sign-ins per day, and SMS sent, verified and refused by your SMS region policy, by region. Google calls these metrics beta, writes them for the whole project, and keeps six weeks of them.

```bash
planton gcp firebase-auth usage fbauth --env prod
```

## Who May Do What

| You want to | Console | CLI | Role in the component's environment |
|---|---|---|---|
| Look at the project, its sign-in method and usage | The view's page | `planton gcp firebase-auth config`, `usage` | GCP Firebase Authentication Viewer |
| Find and read users, read sign-in activity | Users, Sign-In Activity | `planton gcp firebase-auth users list`, `users get`, `activity` | GCP Firebase Authentication Reader |
| Disable, enable, sign out or delete a user | A user's More | `planton gcp firebase-auth users disable`, `enable`, `sign-out`, `delete` | GCP Firebase Authentication Editor |

The built-in Developer role holds all three. Infrastructure Admins and Auditors only look. Reading users and sign-in activity is reading personal data: each page and each search is its own line in the Access Log. A role granted on the whole organization reads in a protected environment, but acts there only when granted on that environment itself. A tenant's users are checked in the tenant's environment and in its config's, and a refusal in either refuses. **Access**, in the view's header, shows who can look, read and change, and where each grant was made.

A coding agent works through the same `planton gcp firebase-auth` commands, or Planton's MCP tools `find_gcp_firebase_auth_projects` and `get_gcp_firebase_auth_project`, which name no user. It looks wherever its person may. It reads users and sign-in activity only in environments that aren't protected and only through the CLI, writing them to a file in its workspace with `--out`, so people's records stay in a file rather than in what the agent says back. It never disables, enables, signs out or deletes a user: Planton refuses those, whatever its person may do, and the agent hands the command to its person.

## Who Did What: the Access Log

Every look, read and act made through Planton is a line, written before Google is asked: who, the coding agent they acted through, what, where and how it ended. A read names what was asked (the email, phone number or UID typed, or the page and its order, or the range and filter of a sign-in read), never what Google answered. An act names the user by UID and the reason given. The view's **Access Log** tab lists its own lines; Owners, Infrastructure Admins and Auditors read everyone's, anyone else their own. Acts that succeeded at Google also appear in **Organization Activity**.

```bash
planton gcp firebase-auth access-log fbauth --env prod --since 168h
```

## What Planton Needs in Google Cloud

The component's Google Cloud connection holds **Firebase Authentication Operations**. You grant it when you connect your project, or later with **Update the Grant** on the connection, which also turns on the Identity Toolkit, Cloud Logging and Cloud Monitoring APIs in the connection's project.

| What Planton does | Google permissions |
|---|---|
| Read the config, tenants and users | `firebaseauth.configs.get`, `identitytoolkit.tenants.get`, `identitytoolkit.tenants.list`, `firebaseauth.users.get` |
| Read sign-in activity | `logging.logEntries.list` |
| Read usage | `monitoring.timeSeries.list` |
| Disable, enable, sign out and delete a user | `firebaseauth.users.update`, `firebaseauth.users.delete` |

Planton never asks for the password-hash configuration (`firebaseauth.configs.getHashConfig`) or for creating users. Google grants these permissions for the whole project. Planton reads and acts only on the authentication it deployed, checks before every act that the live config is still the one it recorded, and acts only when someone with the right role asks.
