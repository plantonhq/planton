---
title: Working in a Firestore Database Through Planton
description: A Firestore database Planton deployed (a GcpFirestoreDatabase), worked in without a Google Cloud login. Covers whether it is healthy over the last hour (requests answered, refused as the app expected, throttled, or failed on Google's side), what it is (Firestore Native, or with Datastore or MongoDB compatibility; edition, location, point-in-time recovery, delete protection), its usage and today's cost at list price, reading its documents (a collection's page, one document, a question built as the console's query builder builds one, counting) with each read's cost and a coding agent's next page read with --continue-from, a query Firestore refuses for want of an index and the component that declares it, changing one document (the person's act, never an agent's), its composite indexes, exemptions and TTL policies with the component declaring each, its recovery window, backup schedules and backups, restoring a backup or cloning a minute into a new database recorded as its own component and then imported (the person's act, never an agent's), who may do what (GCP Firestore Viewer, Reader, Editor, Developer, the protected edge, the agent rule), the Access Log, the MCP tools, and what to tell a wary person. Read when someone asks whether a Firestore database is healthy, why requests fail, what it costs today, what is in a collection or whether a document was written, how many documents match, why a query needs an index or whether an index is built, to change or delete a document, how far back it can be read or restored, whether it has backups, to get lost or deleted data back, whether it is protected from deletion, to expire documents or stop indexing a field, who read, changed or restored what, or who may do what.
---

# Working in a Firestore Database Through Planton

A person asks whether their Firestore database is healthy, why their app's requests fail, what it costs today, what a collection holds, whether a document was written, whether an index is built, how far back it can be brought, how to get lost data back, or who read, changed or restored it. Planton answers without a Google Cloud login: through `planton gcp firestore` on the CLI arm, through the platform's Firestore tools on the platform-tools arm. Each look, read, change, restore and clone is judged in the environment of the component that deploys the database, and written to the organization's Access Log before Google is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every act here obeys.

## Name the database once

A database is named by the infra component that deploys it:

- `-r GcpFirestoreDatabase/<slug> --env <env>`, or the whole `-r <org>/<env>/GcpFirestoreDatabase/<slug>`, or the component's id. In a script, write the whole form.
- On `databases describe`, `databases restore`, `databases clone`, `metrics`, `indexes composite list`, `indexes fields list`, `backups list`, `backups schedules list` and `access-log`, its slug or its resource name as the argument, the resource name quoted for the shell: `'projects/acme-prod/databases/(default)'`. On a `documents` verb, whose argument is a path, the same with `--database`.

On the platform-tools arm, `find_gcp_firestore_databases` lists the databases; `get_gcp_firestore_database` takes `org`, `env` and `slug`. A component not deployed yet, torn down, or whose database was deleted or recreated outside Planton is said so (Firestore's `uid` tells a recreated database apart), and nothing in Google Cloud is read for it, except one deleted outside Planton: its backups are still listed by the `uid` Planton recorded, and a restore can bring it back.

## Look: is it healthy?

```bash
planton gcp firestore databases list
planton gcp firestore databases describe orders-db --env prod
planton gcp firestore metrics -r GcpFirestoreDatabase/orders-db --env prod --range 1d
```

- `describe` leads with the verdict on the last hour: Healthy, Failing (Google answered UNAVAILABLE, INTERNAL, DEADLINE_EXCEEDED or UNKNOWN), Throttled (RESOURCE_EXHAUSTED: a quota or limit), Quiet (no requests) or Unread (Cloud Monitoring couldn't be read; never called healthy). Then every response by code and method. FAILED_PRECONDITION (often a missing index), ALREADY_EXISTS, NOT_FOUND, ABORTED (a lost race), PERMISSION_DENIED (Security Rules) and the like are the app's own requests refused as expected, never a sign Firestore is unhealthy: say so before anyone files an incident.
- Then the database as Firestore has it: Firestore Native, Firestore with Datastore compatibility or Firestore with MongoDB compatibility; Standard or Enterprise; location; concurrency; point-in-time recovery (Google keeps every version of the last 7 days when on, of the past hour when off) and the earliest moment it can still read; delete protection; free tier; encryption.
- `metrics` (`--range 1h|6h|1d|7d|30d`) opens with Planton's verdict on whether anything is leaking reads over the range: steady, quiet, a read spike (its minute, and how many times a usual one it read), or listeners climbing with the reads (a listener an app never closes reads every watched document again whenever it changes). Then it reads Firestore's usage from Cloud Monitoring: reads, writes and deletes by kind (Enterprise: billable read and write units), TTL deletes, snapshot listeners, active connections and requests. The numbers trail by up to four minutes. Planton stores none of them.
- Today's cost is at list price from the release's price book, the same prices the component's Cost tab cites. Google's free daily allowance is named, never subtracted (Google gives it to one database per project), and Google's bill is the final word.
- Mode, location, edition, point-in-time recovery and delete protection change through the component, never here. The mode changes only while the database holds no documents.

## Read documents

Reading documents is its own permission, **Read Documents**, because a database's documents are its app's data. Planton builds every read from a question: there is no query text.

```bash
planton gcp firestore documents list users --database orders-db --env prod
planton gcp firestore documents get users/u_0042 --database orders-db --env prod
planton gcp firestore documents query orders --database orders-db --env prod --where 'status == "shipped"' --order-by 'createdAt desc'
planton gcp firestore documents query orders --collection-group --where 'total >= 100' -r acme/prod/GcpFirestoreDatabase/orders-db
planton gcp firestore documents count users --database orders-db --env prod --where 'plan == "team"'
```

- **Where the documents go.** A person gets Firestore's REST JSON on stdout: each document's full name, every field under its type (`integerValue` as text, `doubleValue`, `timestampValue` to the microsecond, `referenceValue`, `geoPointValue`, `bytesValue`, arrays and maps), `createTime` and `updateTime`. A coding agent's read always lands in a file, mode 0600: the file `--out` names, or a new `firestore-<collection>-<time>.json` in the current folder. Stdout then says only the path, the count and the reads, and on a page with more the command that reads on. Read the file to answer, and summarize; never paste a user's documents into the conversation. No read ever replaces a file already there unless `--force` says so.
- **Pages.** `list` and `query` read up to 50 documents a page. The cost goes to stderr in Firestore's own count ("50 documents · 50 reads"; read units on Enterprise), and, for a person, `more: --page-token <token>` when there is a next page: pass the token back with `--page-token`. A page can hold fewer than 50 with more behind it: only a missing `more:` ends the read. Pages go by cursor, never by offset. A string or bytes value longer than 2,048 bytes is cut on a page; `get` reads that document whole.
- **A coding agent reads on from its file.** A page token carries the last document's name and its ordered values (an email, when the page is ordered by email), so an agent never sees one. Its file holds where the next page starts, and stdout's `more:` line names the command that reads on: `planton gcp firestore documents list --continue-from firestore-users-20270102-142233.json` (or `documents query --continue-from <file>`). The file already carries the database, the collection and the question: give `--continue-from` with no argument, no `--database` or `-r`, no `--page-token`, and on `query` no `--where`, `--order-by` or `--collection-group`; the command refuses them, reading nothing. Each page lands in a new file (or the one `--out` names), whose own `more:` line reads on again. The last page names no next one. `count` and `get` have no pages.
- **`list`** is the console's Data panel: a collection's documents by name. An id that holds subcollections but no document is listed by its name alone, with Google's sentence: "This document does not exist, it will not appear in queries or snapshots."
- **`get`** reads one document whole, with its version (its `updateTime`, which `--update-time` takes to pin a later change to this read) and its subcollections by name on stderr. No document at the path exits 3.
- **`query`** is the console's query builder. Each `--where` is a field, one of Firestore's ten operators (`==`, `!=`, `<`, `<=`, `>`, `>=`, `in`, `not-in`, `array-contains`, `array-contains-any`) and a value; rows are joined by AND. Each `--order-by` is a field and `asc` or `desc`. `--collection-group` reads every collection with that id, wherever it sits.
- **Values** are JSON, typed by simple rules so int64 and double stay apart: `41` is an integer, `41.0` a double; `true`, `false`, `null`; `"shipped"` a string (quote it, inside the shell's single quotes); `["a","b"]` the candidates of `in` (up to 30), `not-in` (up to 10) and `array-contains-any` (up to 30). Any other type is written in Firestore's REST form: `'lastSeen < {"timestampValue":"2026-12-01T00:00:00Z"}'`, `'owner == {"referenceValue":"users/u_0042"}'`. A field with a space goes in backticks; a nested field is dotted (`address.city`).
- **`count`** counts the documents that answer a question now. Firestore bills one read for up to 1,000 index entries counted. A coding agent gets the count line on stdout, since a count holds no document.
- **Enterprise** reads a query no index serves by scanning; the cost line says so, and its read units grow with the collection. Say that before you run it again.
- Datastore-mode and MongoDB-compatible databases have no documents to read here: Firestore's own sentence says so, and Google's console is where their data is read.

## When Firestore asks for an index

On Standard, a query no index serves is refused, exit 1, with Google's sentence ("The query requires an index. You can create it here: …"), its link, and the component that declares the index in Planton, ready to save: a `GcpFirestoreIndex` for a composite index, or a `GcpFirestoreField` for the single-field index a collection group query needs. The field manifest keeps the field's three collection defaults beside the asked index, because declaring a field's indexes replaces every index it inherits.

Declaring it in Planton keeps the index with the database's other components, recorded and planned like them. Save the manifest, show the plan, and apply it on the person's yes (`planton apply -f <file>`); the link builds the same index by hand. Ask the query again once the index is built.

## Look: indexes

```bash
planton gcp firestore indexes composite list orders-db --env prod
planton gcp firestore indexes fields list orders-db --env prod
```

- `indexes composite list` is `gcloud firestore indexes composite list`'s table: each index's name, collection group, query scope (Collection or Collection Group), state, fields in order with their order or array config (API Scope for a MongoDB driver's indexes, Density on Enterprise), and a Planton column: the `GcpFirestoreIndex/<slug>` that declares it, "Set outside Planton", or "Declared, not in Firestore yet" for a component not deployed. `-o json` gives the answer whole.
- `indexes fields list` lists the fields whose single-field settings are their own: each single-field index kept, or "None: exempt from single-field indexes", and its TTL policy, with the `GcpFirestoreField/<slug>` that declares it. The database's own defaults (`__default__`) aren't listed.
- **States, in gcloud's words.** Creating: Firestore is building it, and refuses a query that needs it until it reads Ready; Google gives no progress, so ask again in a few minutes. Needs Repair: the build failed, often on a document too large to index. For one Planton declares, destroy its component and deploy it again, on the person's yes. A TTL policy reads Creating, Active or Needs Repair.
- **A row set outside Planton** changes in Google's console or gcloud, or is declared as a component and imported, the person's call. Every index a component declares changes only through that component and its plan: changing one makes a new index, which Firestore builds while the old one serves. Looking changes nothing.
- Every mode lists its indexes this way, Datastore and MongoDB compatibility included.

## Change a document: the person's act

A coding agent never creates, edits or deletes a document: Planton refuses it, whatever the person's role, and no role changes that. When the person wants a change, hand them the command to run as themselves.

```bash
planton gcp firestore documents update users/u_0042 --set '{"plan":"team","seats":12}' --remove trialEndsAt --database orders-db --env staging
planton gcp firestore documents create users --id u_0043 --data @user.json --database orders-db --env staging
planton gcp firestore documents delete users/u_0042/carts/c_9 --database orders-db --env staging
```

- `update` and `delete` read the document first (a recorded read) and show what will change: each field as it is and as it becomes, naming a type change (`age: 41 → "41" (number → string)`), or what a delete takes with the subcollections that stay. The change lands only if the document is still the version just read; a create only if no document has its id. `--update-time` pins the change to an earlier read instead (the `updateTime` `get` printed), and the command says when the document has moved past it. A document that changed before the change landed is refused, "Changed Since You Read It": nothing was written, and running the command again reads it afresh.
- `--set` and `--data` take JSON or `@<file>`, typed by the rules above, or the document as `get` printed it. `update` sets and removes top-level fields; a changed nested value sends its top-level field whole. A delete keeps the document's subcollections, as Firestore does.
- Each change asks first, below its diff, naming the document, the database, its environment, the fields by name and the version; `--yes` is the yes ahead of time. A protected environment asks why: `--reason "<why>"`. Each change is made once, never retried.

## Look: backups and the recovery window

```bash
planton gcp firestore backups list orders-db --env prod
planton gcp firestore backups schedules list orders-db --env prod
```

- `backups list` lists the backups newest first: id, state (Creating, Ready or Not Available), the moment each holds the database as of, when Google deletes it, and its size. Then the restore command with the newest Ready backup's full name, and how far back a clone reaches: every version of the past 7 days with point-in-time recovery on, the past hour with it off, from the earliest version time. `-o json` gives each backup's full name (`projects/<project>/locations/<location>/backups/<id>`), which a restore takes.
- Backups are found by the database's recorded `uid` in its own location, so a database deleted outside Planton still lists them: "The database was deleted outside Planton; a backup can bring it back."
- `backups schedules list` lists each schedule's recurrence (daily, or weekly on a day), how long it keeps each backup, and the `GcpFirestoreBackupSchedule/<slug>` that declares it. With no schedule, Firestore takes no backup, and only the recovery window can bring data back: a schedule is its own component, declared, planned and applied on the person's yes; Firestore takes its first backup within a day. Point-in-time recovery changes through the database's component.
- Backups outlive the database and Google bills them until they expire. Planton never deletes one.

## Restore and clone: the person's act, then the import

A restore (a Ready backup) or a clone (the database as it was at one minute) makes a new database. It never touches the source. A coding agent never restores or clones: Planton refuses it, whatever the person's role, because a copy hands over every document and makes a database Google bills. When the person wants their data back, explain what will happen, then hand them the command to run as themselves.

```bash
planton gcp firestore databases restore orders-db --env staging --source-backup projects/acme-staging/locations/us-central1/backups/0c070f08-674b-4c18-802c-e795bd62e239 --destination-database orders-db-0102
planton gcp firestore databases clone orders-db --env prod --snapshot-time 2027-01-02T13:59:00Z --destination-database orders-db-1359 --reason "Orders lost at 14:00"
```

- **What it makes.** Planton records the new database first, as its own `GcpFirestoreDatabase` component in the source's environment, in the same Google Cloud project and location (Google allows no other), saved without deploying. Then Google copies every document and the composite index definitions. Single-field index exemptions, TTL policies, backup schedules and the source's index components stay with the source: declare the ones the copy needs through its own components after the import. Google bills a restore by the backup's size, then the new database as its own.
- **What to ask for.** `--source-backup` is a backup's full name from `backups list -o json`, and must be Ready. `--snapshot-time` is RFC 3339 on a whole minute, in the past and inside the recovery window; a database deleted outside Planton can't be cloned, only restored from a backup. `--destination-database` is the new database's id and the component's slug: 4 to 63 lowercase letters, digits and hyphens, starting with a letter, ending with a letter or digit, not shaped like a UUID, and taken by no component or database in the project. Planton checks each before Google is asked.
- **It asks first,** naming the source, the new id and its environment; `--yes` is the yes ahead of time. A protected environment asks why: `--reason "<why>"`. It is sent once, never retried.
- **After it starts,** it prints the new component's page, the describe that says where Google stands, and the import. `--wait` follows Google every 10 seconds instead, and exits 0 once ready to import, 1 if Google's copy failed. A large database takes many minutes.

```bash
planton gcp firestore databases describe orders-db-0102 --env staging
```

- **Where it stands.** `databases describe` on the new component reads Restoring or Cloning with Google's progress ("30 of 100 done"), Ready to Import, or Failed with Google's sentence, when Planton removes the component and nothing was made. Nothing reads or changes the new database until it is imported. It comes up with its own settings (a clone has come up with point-in-time recovery and delete protection off), which its component takes from Google once it is done: say so, so the person can turn them on through the component after the import.
- **The import is the person's next step, never automatic.** Hand them the command the restore printed, `planton tofu state import GcpFirestoreDatabase orders-db-0102 --env staging` (or `pulumi` or `terraform` for the engine the component names), or Import Existing State on its page. It plans first and imports exactly what the plan showed; in a protected environment it waits for an approver. Then the database is managed like any component. The import records the component's own deletion policy, so destroying or purging the copy deletes it from Google. To throw a copy away, import it, then `planton purge GcpFirestoreDatabase orders-db-0102 --env staging` (the person runs it; it asks first): Planton deletes only a database it manages, and the purge names anything it left running. A restore or clone copies the whole database, never one collection.
- The copy's indexes read "Set outside Planton" on its own Indexes, since no component declares them.

## Who may do what

Each act on a Firestore database is its own permission, held in an environment: **Look** (health, settings, usage, collections' names), **Read Documents** (a page, one document, a query, a count), **Change Documents** (create, edit, delete one document) and **Restore** (restore a backup or clone a minute into a new component; it also takes Read Documents and the right to create an infra component in that environment).

| Role | Look | Read Documents | Change Documents | Restore |
|---|---|---|---|---|
| GCP Firestore Viewer | Yes | | | |
| GCP Firestore Reader | Yes | Yes | | |
| GCP Firestore Editor | Yes | Yes | Yes | |
| Developer | Yes | Yes | Yes | Yes |
| Organization Owner | Yes | Yes | Yes | Yes |
| Infrastructure Admin, Auditor, Release Approver | Yes | | | |

- **A protected environment holds back organization-wide changes.** A role granted on the organization still looks and reads documents in a protected environment, but changes them, restores or clones there only when granted on that environment itself, and each act there asks why.
- **A key made for a coding agent** looks and reads documents wherever its holder may, reading through the CLI only; no MCP tool returns a document. It never changes one, restores or clones. A refusal says so; do not look for another way in.
- **A refusal by Planton** names the role that is missing and who can grant it there. Relay it.
- **Granting a role** is the person's (an Access Admin or an Organization Owner):

  ```bash
  planton grant gcp-firestore-reader --to team/mobile --env staging
  ```

## Who did what: the Access Log

```bash
planton gcp firestore access-log -r GcpFirestoreDatabase/orders-db --env prod --since 168h
planton gcp firestore access-log --act change --person maya@acme.example
planton gcp firestore access-log --act restore
```

Planton writes each look, read, change, restore and clone as an Access Log line before Google is asked, and an act whose line can't be written doesn't happen. A Read Documents line names the question: the path with every document id as `{id}` (`users/{id}/orders`), the fields with their operators (`status ==`), the order (`createdAt desc`) and the page, never an id or a value: an id is often a user's id or email. The same person asking the same page of the same question within ten minutes adds to one line. A Change Documents line is its own every time: its kind, the path's shape, the fields set and removed by name, the reason, and the document's new version or when a delete committed. A restore or clone line names what it copied (a backup's snapshot time, or the minute) and the new component, and ends with the new database's name and `uid`. `--act` takes `look`, `read`, `change`, `restore` or `clone`. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. A change that landed, and a restore or clone Google finished, also shows on the organization's activity feed.

## Expire documents, stop indexing a field

A TTL policy and a field's single-field index settings are a `GcpFirestoreField` component beside the database's `GcpFirestoreIndex` components: declare it, show the plan, apply it on the person's yes. TTL deletes a document typically within 24 hours after the timestamp field's moment; one TTL field per collection group; TTL deletes bill like deletes. Exempting a field from single-field indexing applies to Standard edition (Enterprise's single-field indexes are `GcpFirestoreIndex`). A clone or restore of a database doesn't carry TTL policies.

## The platform-tools arm

| Tool | What it answers |
|---|---|
| `find_gcp_firestore_databases` | The organization's Firestore databases Planton deploys |
| `get_gcp_firestore_database` | `part`: overview, usage, indexes or disaster_recovery (the window, schedules and backups) |
| `list_gcp_firestore_access_entries` | The Access Log's Firestore lines; `act`: look, read, change, restore or clone |

Every tool only looks, and none returns a document. Documents are read through the CLI; changed, restored and cloned only by the person.

## When Google refuses

"Google refused … monitoring.timeSeries.list" or "datastore.databases.getMetadata" means the connection's grant lacks the newest Firestore Operations, and so does "Missing or insufficient permissions." on a read or change of documents (Google names no permission there; reading needs `datastore.entities.list` and `get`, changing `create`, `update` and `delete`). The same holds when Google refuses the indexes or backups (they need `datastore.indexes.list`, `datastore.backupSchedules.list` and `datastore.backups.list`) or a restore or clone (`datastore.backups.restoreDatabase`, `datastore.databases.clone` and `datastore.operations.get`). An Owner or Infrastructure Admin uses Update the Grant on the connection. No Planton role fixes it. "The Cloud Firestore API is off" names the project to turn it on in. "Google is throttling reads" means the project's own quota is spent; ask again shortly.

## When the person is wary

- **"Can someone read our users' documents through this?"** Only people who hold Read Documents in the database's environment, and each question they ask is an Access Log line naming the path's shape and the fields asked, never an id or a value. Looking alone never reads a document.
- **"Does reading cost us?"** Each page says what Firestore billed for it: reads on Standard, read units on Enterprise. Looking reads no document and bills no Firestore read.
- **"Can an AI agent change our data?"** No. A coding agent reads only through the CLI, into a file in its workspace, and never creates, edits or deletes a document, restores or clones.
- **"Does a restore overwrite our database?"** Never. A restore or a clone makes a new database beside it, recorded as its own component, and the source stays as it is. Nothing is managed until the person imports it.
- **"Can Planton change the database behind our back?"** No. Its settings and indexes change only through the components and their plans, a document changes only when a person with GCP Firestore Editor asks, on the version they read, and a new database is made only when a person with a Developer seat or the Owner restores or clones.
- **"How do I cut it off?"** Remove a person's or team's role grant in Planton. Narrow or delete the connection's grant in their own Google Cloud project to stop Planton reaching the database at all.
