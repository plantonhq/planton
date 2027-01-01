---
title: Working in a Firestore Database Through Planton
description: A Firestore database Planton deployed (a GcpFirestoreDatabase), read without a Google Cloud login. Covers whether it is healthy over the last hour (requests answered, refused as the app expected, throttled, or failed on Google's side), what it is (Firestore Native, or with Datastore or MongoDB compatibility; edition, location, point-in-time recovery, delete protection), its usage and today's cost at list price, its TTL policies and index exemptions as GcpFirestoreField components, who may look (Firestore Viewer, Developer, the agent rule), the Access Log, the MCP tools, and what to tell a wary person. Read when someone asks whether a Firestore database is healthy, why requests fail, what it costs today, how far back it can be read, whether it is protected from deletion, to expire documents or stop indexing a field, who looked at it, or who may look.
---

# Working in a Firestore Database Through Planton

A person asks whether their Firestore database is healthy, why their app's requests fail, what it costs today, or who looked at it. Planton answers without a Google Cloud login: through `planton firestore` on the CLI arm, through the platform's Firestore tools on the platform-tools arm. Each look is judged in the environment of the component that deploys the database, and written to the organization's Access Log before Google is asked. Nothing here reads a document. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name the database once

A database is named by the infra component that deploys it:

- `-r GcpFirestoreDatabase/<slug> --env <env>`, or the whole `-r <org>/<env>/GcpFirestoreDatabase/<slug>`, or the component's id. In a script, write the whole form.
- Its slug, or its resource name as Google writes it, quoted for the shell: `'projects/acme-prod/databases/(default)'`.

On the platform-tools arm, `find_firestore_databases` lists the databases; `get_firestore_database` takes `org`, `env` and `slug`. A component not deployed yet, torn down, or whose database was deleted or recreated outside Planton is said so (Firestore's `uid` tells a recreated database apart), and nothing in Google Cloud is read for it.

## Look: is it healthy?

```bash
planton firestore databases list
planton firestore databases describe orders-db --env prod
planton firestore metrics -r GcpFirestoreDatabase/orders-db --env prod --range 1d
```

- `describe` leads with the verdict on the last hour: Healthy, Failing (Google answered UNAVAILABLE, INTERNAL, DEADLINE_EXCEEDED or UNKNOWN), Throttled (RESOURCE_EXHAUSTED: a quota or limit), Quiet (no requests) or Unread (Cloud Monitoring couldn't be read; never called healthy). Then every response by code and method. FAILED_PRECONDITION (often a missing index), ALREADY_EXISTS, NOT_FOUND, ABORTED (a lost race), PERMISSION_DENIED (Security Rules) and the like are the app's own requests refused as expected, never a sign Firestore is unhealthy: say so before anyone files an incident.
- Then the database as Firestore has it: Firestore Native, Firestore with Datastore compatibility or Firestore with MongoDB compatibility; Standard or Enterprise; location; concurrency; point-in-time recovery (Google keeps every version of the last 7 days when on, of the past hour when off) and the earliest moment it can still read; delete protection; free tier; encryption.
- `metrics` (`--range 1h|6h|1d|7d|30d`) reads Firestore's usage from Cloud Monitoring: reads, writes and deletes by kind (Enterprise: billable read and write units), TTL deletes, snapshot listeners, active connections and requests. The numbers trail by up to four minutes. Planton stores none of them.
- Today's cost is at list price from the release's price book, the same prices the component's Cost tab cites. Google's free daily allowance is named, never subtracted (Google gives it to one database per project), and Google's bill is the final word.
- Mode, location, edition, point-in-time recovery and delete protection change through the component, never here. The mode changes only while the database holds no documents.

## Expire documents, stop indexing a field

A TTL policy and a field's single-field index settings are a `GcpFirestoreField` component beside the database's `GcpFirestoreIndex` components: declare it, show the plan, apply it on the person's yes. TTL deletes a document typically within 24 hours after the timestamp field's moment; one TTL field per collection group; TTL deletes bill like deletes. Exempting a field from single-field indexing applies to Standard edition (Enterprise's single-field indexes are `GcpFirestoreIndex`). A clone or restore of a database doesn't carry TTL policies.

## Who may look

Looking at a Firestore database is its own permission, **Look**, held in an environment: Firestore Viewer, a Developer seat, the Organization Owner, and the Infrastructure Admin, Auditor and Release Approver (who read everything by class). A key made for a coding agent looks wherever its holder may. A refusal by Planton names the role that is missing and who can grant it there; relay it. Granting is the person's:

```bash
planton grant firestore-viewer --to team/mobile --env staging
```

## Who looked: the Access Log

```bash
planton firestore access-log -r GcpFirestoreDatabase/orders-db --env prod --since 168h
```

Planton writes each look as an Access Log line before Google is asked, and a look whose line can't be written doesn't happen. The same person's looks at the same database within ten minutes share one line. A line never names a document. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## The platform-tools arm

| Tool | What it answers |
|---|---|
| `find_firestore_databases` | The organization's Firestore databases Planton deploys |
| `get_firestore_database` | `part`: overview or usage |
| `list_firestore_access_entries` | The Access Log's Firestore lines |

Every tool only looks, and none returns a document.

## When Google refuses

"Google refused … monitoring.timeSeries.list" or "datastore.databases.getMetadata" means the connection's grant lacks the newest Firestore Operations: an Owner or Infrastructure Admin uses Update the Grant on the connection. No Planton role fixes it. "The Cloud Firestore API is off" names the project to turn it on in. "Google is throttling reads" means the project's own read quota is spent; ask again shortly.

## When the person is wary

- **"Can someone read our users' documents through this?"** No. This view never reads a document; it reads the database's settings and Cloud Monitoring's counts.
- **"Does looking cost us?"** Looking reads no document, so it bills no Firestore read. Monitoring reads are Google's to price, and Planton shares each answer among everyone looking for up to a minute.
- **"Can Planton change the database behind our back?"** No. Its settings change only through the component and its plan.
- **"How do I cut it off?"** Remove a person's or team's role grant in Planton. Narrow or delete the connection's grant in their own Google Cloud project to stop Planton reaching the database at all.
