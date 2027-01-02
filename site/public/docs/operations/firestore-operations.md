---
title: "Firestore Databases"
description: "Work with the Firestore databases Planton deployed: health, documents read and changed safely, indexes, backups, restore and clone, and a record of every act"
icon: gcp
order: 33
tags:
  - Cloud Ops
  - Google Cloud
  - Firestore
  - Access Log
---

# Firestore Databases

Your team works with the Firestore databases Planton deployed from Planton instead of the Firebase and Google Cloud consoles. Nobody needs a Google Cloud sign-in. A developer sees whether a database is healthy, reads and changes its documents, checks its indexes, and gets lost data back from a backup or an earlier minute. Each person and each coding agent sees and does only what their role allows in the database's environment, and every look, read and change is written down before it reaches Google. The console, Planton Desktop and the `planton gcp firestore` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> F[Your Firestore database]
```

The [runner](/docs/runner) works inside your network, so your Google Cloud credentials never leave it.

What a database is stays with its component. Its mode, edition, location, point-in-time recovery and delete protection change only through its GcpFirestoreDatabase component and a deploy. Its composite indexes are GcpFirestoreIndex components, its TTL policies and index exemptions GcpFirestoreField components, and its backup schedules GcpFirestoreBackupSchedule components.

## Open a Database

A database opens from its GcpFirestoreDatabase [infra component](/docs/infrastructure/infra-components)'s page with **Open in Firestore**. Its header shows the database's id as Google writes it (`(default)` keeps its parentheses), its environment, its mode and edition ("Firestore Native · Standard edition"), its location, its Google Cloud project and the connection it is read through. Its tabs are **Overview**, **Data**, **Indexes**, **Disaster Recovery** and **Usage**. **Access Log** and **Access** sit in the header.

From the terminal, name the database by its component's slug with `--env`, by its resource name, or with `-r`:

```bash
planton gcp firestore databases list
planton gcp firestore databases describe orders-db --env prod
planton gcp firestore databases describe 'projects/acme-prod/databases/(default)'
planton gcp firestore databases describe -r acme/prod/GcpFirestoreDatabase/orders-db
```

Here `orders-db` is the component's name in Planton. Quote a resource name: the shell reads the parentheses in `(default)`. On a `documents` command, whose argument is a path, the database goes in `--database` or `-r`.

Only a database Planton deployed opens. One not deployed yet, torn down, or deleted or recreated outside Planton says so, and nothing in Google Cloud is read for it. Planton tells a recreated database apart by its UID, which Google gives every database when it's made.

## Is It Healthy

**Overview** opens on the last hour, in one verdict: *Healthy*, *Google Is Failing Some Requests* (Google answered `UNAVAILABLE`, `INTERNAL`, `DEADLINE_EXCEEDED` or `UNKNOWN`), *Google Is Throttling Some Requests* (`RESOURCE_EXHAUSTED`: a quota or a limit), *Quiet* (no requests), or *Last Hour Unknown* when Cloud Monitoring couldn't be read. An unread hour is never called healthy.

**Requests by Response** lists every response by its code and method. `FAILED_PRECONDITION` (often a missing index), `ALREADY_EXISTS`, `NOT_FOUND`, `ABORTED` (a lost race) and `PERMISSION_DENIED` (your Security Rules) are your app's own requests refused as your app expected. They are never a sign that Firestore is unhealthy.

Below the verdict is the database as Firestore has it: Firestore Native, Firestore with Datastore compatibility, or Firestore with MongoDB compatibility; Standard or Enterprise edition; location; concurrency; point-in-time recovery and the earliest moment it can still read; delete protection; free tier; and encryption. **Where Each Setting Changes** says which component owns each setting, and **Change in the Component** opens it.

**Usage** reads Firestore's numbers from Cloud Monitoring over 1 hour to 30 days: reads, writes and deletes (billable read and write units on Enterprise), TTL deletes, snapshot listeners, active connections and requests. It opens with a verdict on whether anything is leaking reads: *Steady*, *Quiet*, a read spike with its minute, or *Listeners Climbing* (a listener your app never closes reads every watched document again whenever it changes). **Today at List Price** prices today's operations at Google's list prices. Google's free daily quota is named, never subtracted, and Google's bill is the final word. The numbers trail by up to four minutes, and Planton stores none of them.

```bash
planton gcp firestore metrics -r GcpFirestoreDatabase/orders-db --env prod --range 1d
```

`--range` takes `1h`, `6h`, `1d`, `7d` or `30d`.

## Read Documents

Reading documents is its own permission, because a database's documents are its app's data. Looking at a database never reads one. Planton builds every read from a question, and there is no query text.

**Data** reads the way the Firebase console does:

- **Panel View** walks collections and documents: a collection's documents by name, one document whole with its fields under their types, and its subcollections. **Read Next Page** reads on. An id that holds subcollections but no document is listed with Google's sentence: "This document does not exist, it will not appear in queries or snapshots."
- **Query Builder** asks a question: **Add Where** with a field, one of Firestore's operators (`==`, `!=`, `<`, `<=`, `>`, `>=`, `in`, `not-in`, `array-contains`, `array-contains-any`) and a value, and **Add Order By**, then **Run**, or **Count Documents** for how many match now.

Each page holds up to 50 documents, with what Firestore billed for it: reads on Standard, read units on Enterprise. Enterprise answers a question no index serves by scanning, and the page says so: its read units grow with the collection.

```bash
planton gcp firestore documents list users --database orders-db --env prod
planton gcp firestore documents get users/u_0042 --database orders-db --env prod
planton gcp firestore documents query orders --database orders-db --env prod --where 'status == "shipped"' --order-by 'createdAt desc'
planton gcp firestore documents query orders --collection-group --where 'total >= 100' -r acme/prod/GcpFirestoreDatabase/orders-db
planton gcp firestore documents count users --database orders-db --env prod --where 'plan == "team"'
```

The commands print Firestore's REST JSON. The cost goes to stderr ("50 documents · 50 reads"), with `more: --page-token <token>` when there is a next page. A page can hold fewer than 50 documents with more behind it, so only a missing `more:` ends the read. `--out` saves a page to a file at mode 0600, and never replaces a file already there unless you add `--force`.

Values are JSON: `41` is an integer and `41.0` a double, `"shipped"` a string, and `["a","b"]` the list for `in`, `not-in` and `array-contains-any`. Any other type is written in Firestore's REST form, such as `'lastSeen < {"timestampValue":"2026-12-01T00:00:00Z"}'`.

A database with Datastore or MongoDB compatibility has no documents to read here. Its **Data** tab says so in Google's words and opens the Google Cloud console. Its other tabs read as for any database.

### When a query needs an index

On Standard, Firestore refuses a query that no index serves. Planton shows "This Query Needs an Index the Database Doesn't Have" with Google's sentence and link, and **Add This Index**, which opens a new GcpFirestoreIndex component for this database, filled in. A collection group query that needs a single-field index gets a GcpFirestoreField component instead. On the CLI, the refusal prints the component's manifest, ready to save and apply. Run the query again once the index reads Ready.

## Change a Document Safely

Planton never writes a document blind. A create lands only if no document has its id. An edit or a delete lands only if the document is still the version you read. Your change never overwrites a teammate's or your app's change to the same document.

```mermaid
flowchart LR
  A[Read the document] --> B[See the change: each field before and after]
  B -->|you agree| C{Still the version you read?}
  C -->|yes| D[Saved]
  C -->|no| E[Changed Since You Read It: nothing written]
```

- **Add Document** writes a new document only if no document has its id, so it never overwrites one. **Start Collection** begins a collection with its first document.
- **Edit**, on an opened document, shows each field as it is and as it becomes, and says when a value changes type, such as `age: 41 → "41"`, a number that became a string. Firestore would accept it without a word. **Save Change** lands only on the version you opened.
- **Delete** deletes the document only if it is unchanged since you opened it. Its subcollections stay, as Firestore keeps them.
- **When someone changed it first,** nothing is written. The page shows the document as it is now beside your change, and you **Reapply My Change** or **Discard**.

From the terminal, `update` and `delete` read the document first, print the change, and ask. `--yes` is that yes ahead of time. In a [protected environment](/docs/security/authentication-and-authorization#resource-hierarchy) each change asks why, and `--reason` answers:

```bash
planton gcp firestore documents update users/u_0042 --set '{"plan":"team","seats":12}' --remove trialEndsAt --database orders-db --env staging
planton gcp firestore documents create users --id u_0043 --data @user.json --database orders-db --env staging
planton gcp firestore documents delete users/u_0042/carts/c_9 --database orders-db --env staging
```

`--set` and `--data` take JSON or `@file`. `update` sets and removes top-level fields, and a changed nested value sends its top-level field whole. `--update-time` pins the change to an earlier read: the `updateTime` that `get` printed. When the document changed first, the command says "Changed Since You Read It", writes nothing and exits 1; run it again to read it afresh. Each change is sent once and never retried. Bulk changes are not offered.

## Indexes

**Indexes** lists what Firestore holds for the database, each row beside the component that declares it:

- **Composite Indexes**: each index's collection, scope (Collection or Collection group), its fields in order with ascending, descending or array-contains, density on Enterprise, and its state in Firestore's words: *Building*, *Ready* or *Needs Repair*. Firestore refuses a query that needs an index until it reads Ready and gives no progress for a build, so the tab reads Firestore again every 30 seconds while one builds. **Add Index** opens a new GcpFirestoreIndex component for this database.
- **Single-Field Exemptions**: fields whose single-field index settings are their own, or that are exempt from them.
- **TTL Policies**: each collection group's timestamp field and its policy's state (*Creating*, *Serving* or *Needs Repair*). Firestore deletes an expired document typically within 24 hours of its timestamp.

A row a component declares links to it. A row no component declares reads **Set outside Planton** and opens Google's console. A component that declares an index but hasn't been deployed reads *Not in Firestore Yet*. Changing an index's component makes a new index, which Firestore builds while the old one serves. Databases with Datastore or MongoDB compatibility list their indexes the same way.

```bash
planton gcp firestore indexes composite list orders-db --env prod
planton gcp firestore indexes fields list orders-db --env prod
```

The commands use `gcloud firestore indexes`' columns, with a Planton column naming the component. They say the states the way gcloud does: *Creating* for an index being built, *Active* for a TTL policy that serves.

## Backups and Point-in-Time Recovery

**Disaster Recovery** shows how far back the database can be brought, in three parts:

- **Point-in-Time Recovery**: whether it's on, how long Google keeps every version (7 days when on, 1 hour when off), and the **Earliest Version Time**. **Clone to New Database** copies the database as it was at one minute. Point-in-time recovery changes through the database's component.
- **Backup Schedules**: each schedule's recurrence (daily, or weekly on a day), how long it keeps each backup, and the GcpFirestoreBackupSchedule component that declares it. Firestore takes no backup without a schedule. With none, **Add a Backup Schedule** opens a new schedule component for this database, and Firestore takes the first backup within a day.
- **Backups**: each backup's snapshot time, state, expiry and size, newest first. **Restore…** sits on each backup and opens once the backup is Ready. Backups outlive the database, and Google bills them until they expire. Planton never deletes one.

When the database was deleted outside Planton, the tab still lists its backups, found by the UID Planton recorded: a backup can bring it back as a new database. That's when you need it most.

```bash
planton gcp firestore backups list orders-db --env prod
planton gcp firestore backups schedules list orders-db --env prod
```

`backups list` ends with the restore command for the newest Ready backup and how far back a clone reaches. `-o json` gives each backup's full name, which a restore takes.

## Restore and Clone, Then Import

A restore or a clone always makes a new database. It never touches the one you copy from. Restore brings back a backup; clone brings back any minute inside the point-in-time recovery window, so it reaches moments no backup holds.

Google makes the new database in the same Google Cloud project and location as the source; it allows no other. Planton records it first as its own GcpFirestoreDatabase component in the same environment, saved without deploying, because Google makes the database, not a deploy. Google copies every document and the composite index definitions. Single-field index exemptions, TTL policies, backup schedules and the source's index components stay with the source; declare the ones the copy needs through its own components once it's imported.

```mermaid
flowchart LR
  A[Restore or Clone] rec@-- Planton records it first --> B[A new component]
  B -- Google copies the data --> C[Restoring or Cloning]
  C done@-- Google is done --> D[Ready to Import]
  C -- Google fails --> X[Component removed, nothing made]
  D -- you import it --> E[Managed like any component]
  rec@{animate: true}
  done@{animate: true}
```

1. **Restore…** on a Ready backup, or **Clone to New Database** on point-in-time recovery, opens the dialog. It holds the source (the backup, or a minute inside the window, the newest by default) and the new database's id. The id is also the component's slug: 4 to 63 lowercase letters, numbers and hyphens, starting with a letter and ending with a letter or a number. In a protected environment the dialog asks why.
2. Planton records the component, then asks Google once. The new component's page follows Google: *Restoring* or *Cloning*, with Google's progress. A large database takes many minutes. Nothing reads or changes it until Google is done and you import it.
3. When Google is done, the page reads **Ready to Import**, and the component holds the new database's settings as Google made them. A copy comes up with its own settings, not the source's: a clone can come up with point-in-time recovery and delete protection off. **Import Existing State** opens the [import](/docs/infrastructure/importing-resources), which brings the database Google made under its component: it plans first, then imports exactly what the plan showed, and in a protected environment it waits for an approver. Then the database is managed like any other component, and its settings, such as point-in-time recovery and delete protection, change through it.
4. If Google's restore or clone fails, the page says so in Google's words. Planton removes the component, and nothing was made.

Before the import, the copy can't be deleted from its page: import it first, then **Destroy** it from its component, because Planton deletes only a database it manages. The import records the component's own deletion policy, so the destroy deletes the copy from Google. Google bills a restore by the backup's size, then the new database as its own.

From the terminal, the commands take `gcloud firestore databases restore` and `clone`'s flags:

```bash
planton gcp firestore databases restore orders-db --env staging \
  --source-backup projects/acme-staging/locations/us-central1/backups/0c070f08-674b-4c18-802c-e795bd62e239 \
  --destination-database orders-db-0102
planton gcp firestore databases clone orders-db --env prod \
  --snapshot-time 2027-01-02T13:59:00Z --destination-database orders-db-1359 \
  --reason "Orders lost at 14:00"
```

`--source-backup` is the backup's full name, as `backups list -o json` gives it. `--snapshot-time` is an RFC 3339 time on a whole minute, in the past and inside the recovery window. Each asks first, and `--yes` is that yes ahead of time. Each prints the new component's page, the command that shows where Google stands, and the import to run once it reads Ready to Import. `--wait` follows Google instead, and exits 0 when the database is ready to import or 1 when Google's copy failed.

```bash
planton gcp firestore databases describe orders-db-0102 --env staging
planton tofu state import GcpFirestoreDatabase orders-db-0102 --env staging
```

The import runs through the engine the component names. The restore prints the exact command for it.

A copy's indexes read **Set outside Planton** on its own Indexes tab, because no component declares them yet. To manage one, declare it as a GcpFirestoreIndex component and [import it](/docs/infrastructure/importing-resources).

## Who May Do What

| You want to | Console | CLI | Role in the database's environment |
|---|---|---|---|
| Look at health, settings, usage, indexes, backups and schedules | Overview, Usage, Indexes, Disaster Recovery | `planton gcp firestore databases describe`, `metrics`, `indexes composite list`, `indexes fields list`, `backups list`, `backups schedules list` | GCP Firestore Viewer |
| Read documents | Data: Panel View, Query Builder, Count Documents | `planton gcp firestore documents list`, `get`, `query`, `count` | GCP Firestore Reader |
| Create, edit and delete documents | Add Document, Start Collection, Edit, Delete | `planton gcp firestore documents create`, `update`, `delete` | GCP Firestore Editor |
| Restore a backup or clone a minute | Restore…, Clone to New Database | `planton gcp firestore databases restore`, `clone` | Developer or Organization Owner |

Each Firestore role includes the one above it. A Developer seat and the Organization Owner do all four. Infrastructure Admins, Auditors and Release Approvers only look. Restoring and cloning need more than GCP Firestore Editor, because they create an infra component and copy every document: they take the right to read documents and to create a component in that environment.

A role granted on the whole organization reads documents in a [protected environment](/docs/security/authentication-and-authorization#resource-hierarchy), but changes documents, restores or clones there only when granted on that environment itself, and each act there asks why. **Access**, in the database's header, shows who can **Look**, **Read Documents**, **Change Documents** and **Restore** there, and where each grant was made. **Grant Access** starts a grant on GCP Firestore Viewer; pick GCP Firestore Reader or GCP Firestore Editor in its role list.

```bash
planton grant gcp-firestore-reader --to team/mobile --env staging
planton grant gcp-firestore-editor --to maya@acme.example --env staging
planton grant developer --to priya@acme.example --env staging
```

The last line is for someone who should also restore and clone in staging.

## Coding Agents

A coding agent works through the same `planton gcp firestore` commands, or Planton's MCP tools. Planton knows a coding agent by the key made for it, or when the CLI or MCP call comes from a coding agent's session. It looks wherever its person may, and reads documents only through the CLI.

An agent's read always lands in a file at mode 0600: the file `--out` names, or a new `firestore-<collection>-<time>.json` in the current folder. The agent sees only the path, the count and the reads, so your users' documents stay in a file rather than in what the agent says back. When there is a next page, the file holds where it continues, and the agent reads on with `--continue-from`:

```bash
planton gcp firestore documents list users --database orders-db --env prod
planton gcp firestore documents list --continue-from firestore-users-20270102-142233.json
```

An agent never sees the page token, which can hold a document's values.

An agent never creates, edits or deletes a document, and never restores or clones a database: Planton refuses each, whatever its person may do. It hands the command to its person instead. Its MCP tools are `find_gcp_firestore_databases`, `get_gcp_firestore_database` (its overview, usage, indexes or disaster recovery) and `list_gcp_firestore_access_entries`. None returns a document, and none restores or clones.

## Who Did What: the Access Log

Every look, read, change, restore and clone made through Planton is a line, written before Google is asked. An act whose line can't be written doesn't happen. A line says who, the coding agent they acted through, what, where and how it ended.

- A read names the question: the path with every document id as `{id}` (`users/{id}/orders`), the fields with their operators (`status ==`), the order and the page. It never names an id or a value, because an id is often a user's id or email. The same person asking the same page of the same question within ten minutes adds to one line.
- A change is always its own line: create, edit or delete, the path's shape, the fields set and removed by name, the reason, and the document's new version.
- A restore or a clone names what it copied (a backup's snapshot time, or the minute) and the new component, and ends with the new database's name and UID.

The database's **Access Log**, in its header, lists its own lines. Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. Changes that landed, and restores and clones Google finished, also appear in **Organization Activity** for Owners, Infrastructure Admins and Auditors, each opening its line.

```bash
planton gcp firestore access-log -r GcpFirestoreDatabase/orders-db --env prod --since 168h
planton gcp firestore access-log --act restore
```

`--act` takes `look`, `read`, `change`, `restore` or `clone`.

## What Planton Needs in Google Cloud

The database's Google Cloud connection holds **Firestore Operations**. You grant it when you connect your project, or later with **Update the Grant** on the connection. It turns on the Firestore and Cloud Monitoring APIs in the connection's own project, because Google checks an API in the project of the identity calling it.

| What Planton does | Google permissions |
|---|---|
| Read a database's settings | `datastore.databases.getMetadata` |
| Read health and usage | `monitoring.timeSeries.list` |
| Read documents | `datastore.entities.list`, `datastore.entities.get` |
| Change one document | `datastore.entities.create`, `datastore.entities.update`, `datastore.entities.delete` |
| Read indexes, backup schedules and backups | `datastore.indexes.list`, `datastore.backupSchedules.list`, `datastore.backups.list` |
| Restore a backup, clone a minute, and follow Google's progress | `datastore.backups.restoreDatabase`, `datastore.databases.clone`, `datastore.operations.get` |

Google grants these for the whole project. Planton itself reaches only the databases it deployed: it reads the database afresh before every read or change of documents and checks its UID is the one it recorded, checks a backup belongs to the database before a restore, and acts only when someone with the right role asks. It never changes a database's settings or indexes, and never deletes or changes an existing database. An older connection gains the indexes, backups, restore and clone permissions through **Update the Grant**. Until then, those parts say which permission Google refused.
