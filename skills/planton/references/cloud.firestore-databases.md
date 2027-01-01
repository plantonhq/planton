---
title: Working in a Firestore Database Through Planton
description: A Firestore database Planton deployed (a GcpFirestoreDatabase), worked in without a Google Cloud login. Covers whether it is healthy over the last hour (requests answered, refused as the app expected, throttled, or failed on Google's side), what it is (Firestore Native, or with Datastore or MongoDB compatibility; edition, location, point-in-time recovery, delete protection), its usage and today's cost at list price, reading its documents (a collection's page, one document, a question built as the console's query builder builds one, counting) with each read's cost, a query Firestore refuses for want of an index and the component that declares it, changing one document (the person's act, never an agent's), its TTL policies and index exemptions as GcpFirestoreField components, who may do what (Firestore Viewer, Reader, Editor, Developer, the protected edge, the agent rule), the Access Log, the MCP tools, and what to tell a wary person. Read when someone asks whether a Firestore database is healthy, why requests fail, what it costs today, what is in a collection or whether a document was written, how many documents match, why a query needs an index, to change or delete a document, how far back it can be read, whether it is protected from deletion, to expire documents or stop indexing a field, who read or changed what, or who may do what.
---

# Working in a Firestore Database Through Planton

A person asks whether their Firestore database is healthy, why their app's requests fail, what it costs today, what a collection holds, whether a document was written, or who read or changed it. Planton answers without a Google Cloud login: through `planton firestore` on the CLI arm, through the platform's Firestore tools on the platform-tools arm. Each look, read and change is judged in the environment of the component that deploys the database, and written to the organization's Access Log before Google is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every act here obeys.

## Name the database once

A database is named by the infra component that deploys it:

- `-r GcpFirestoreDatabase/<slug> --env <env>`, or the whole `-r <org>/<env>/GcpFirestoreDatabase/<slug>`, or the component's id. In a script, write the whole form.
- On `databases describe`, `metrics` and `access-log`, its slug or its resource name as the argument, the resource name quoted for the shell: `'projects/acme-prod/databases/(default)'`. On a `documents` verb, whose argument is a path, the same with `--database`.

On the platform-tools arm, `find_firestore_databases` lists the databases; `get_firestore_database` takes `org`, `env` and `slug`. A component not deployed yet, torn down, or whose database was deleted or recreated outside Planton is said so (Firestore's `uid` tells a recreated database apart), and nothing in Google Cloud is read for it.

## Look: is it healthy?

```bash
planton firestore databases list
planton firestore databases describe orders-db --env prod
planton firestore metrics -r GcpFirestoreDatabase/orders-db --env prod --range 1d
```

- `describe` leads with the verdict on the last hour: Healthy, Failing (Google answered UNAVAILABLE, INTERNAL, DEADLINE_EXCEEDED or UNKNOWN), Throttled (RESOURCE_EXHAUSTED: a quota or limit), Quiet (no requests) or Unread (Cloud Monitoring couldn't be read; never called healthy). Then every response by code and method. FAILED_PRECONDITION (often a missing index), ALREADY_EXISTS, NOT_FOUND, ABORTED (a lost race), PERMISSION_DENIED (Security Rules) and the like are the app's own requests refused as expected, never a sign Firestore is unhealthy: say so before anyone files an incident.
- Then the database as Firestore has it: Firestore Native, Firestore with Datastore compatibility or Firestore with MongoDB compatibility; Standard or Enterprise; location; concurrency; point-in-time recovery (Google keeps every version of the last 7 days when on, of the past hour when off) and the earliest moment it can still read; delete protection; free tier; encryption.
- `metrics` (`--range 1h|6h|1d|7d|30d`) opens with Planton's verdict on whether anything is leaking reads over the range: steady, quiet, a read spike (its minute, and how many times a usual one it read), or listeners climbing with the reads (a listener an app never closes reads every watched document again whenever it changes). Then it reads Firestore's usage from Cloud Monitoring: reads, writes and deletes by kind (Enterprise: billable read and write units), TTL deletes, snapshot listeners, active connections and requests. The numbers trail by up to four minutes. Planton stores none of them.
- Today's cost is at list price from the release's price book, the same prices the component's Cost tab cites. Google's free daily allowance is named, never subtracted (Google gives it to one database per project), and Google's bill is the final word.
- Mode, location, edition, point-in-time recovery and delete protection change through the component, never here. The mode changes only while the database holds no documents.

## Read documents

Reading documents is its own permission, **Read Documents**, because a database's documents are its app's data. Planton builds every read from a question: there is no query text.

```bash
planton firestore documents list users --database orders-db --env prod
planton firestore documents get users/u_0042 --database orders-db --env prod
planton firestore documents query orders --database orders-db --env prod --where 'status == "shipped"' --order-by 'createdAt desc'
planton firestore documents query orders --collection-group --where 'total >= 100' -r acme/prod/GcpFirestoreDatabase/orders-db
planton firestore documents count users --database orders-db --env prod --where 'plan == "team"'
```

- **Where the documents go.** A person gets Firestore's REST JSON on stdout: each document's full name, every field under its type (`integerValue` as text, `doubleValue`, `timestampValue` to the microsecond, `referenceValue`, `geoPointValue`, `bytesValue`, arrays and maps), `createTime` and `updateTime`. A coding agent's read always lands in a file, mode 0600: the file `--out` names, or a new `firestore-<collection>-<time>.json` in the current folder. Stdout then says only the path, the count and the reads. Read the file to answer, and summarize; never paste a user's documents into the conversation. No read ever replaces a file already there unless `--force` says so.
- **Pages.** `list` and `query` read up to 50 documents a page. The cost goes to stderr in Firestore's own count ("50 documents · 50 reads"; read units on Enterprise), and `more: --page-token <token>` when there is a next page: pass the token back with `--page-token`. A page can hold fewer than 50 with more behind it: only a missing `more:` ends the read. Pages go by cursor, never by offset. A string or bytes value longer than 2,048 bytes is cut on a page; `get` reads that document whole.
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

## Change a document: the person's act

A coding agent never creates, edits or deletes a document: Planton refuses it, whatever the person's role, and no role changes that. When the person wants a change, hand them the command to run as themselves.

```bash
planton firestore documents update users/u_0042 --set '{"plan":"team","seats":12}' --remove trialEndsAt --database orders-db --env staging
planton firestore documents create users --id u_0043 --data @user.json --database orders-db --env staging
planton firestore documents delete users/u_0042/carts/c_9 --database orders-db --env staging
```

- `update` and `delete` read the document first (a recorded read) and show what will change: each field as it is and as it becomes, naming a type change (`age: 41 → "41" (number → string)`), or what a delete takes with the subcollections that stay. The change lands only if the document is still the version just read; a create only if no document has its id. `--update-time` pins the change to an earlier read instead (the `updateTime` `get` printed), and the command says when the document has moved past it. A document that changed before the change landed is refused, "Changed Since You Read It": nothing was written, and running the command again reads it afresh.
- `--set` and `--data` take JSON or `@<file>`, typed by the rules above, or the document as `get` printed it. `update` sets and removes top-level fields; a changed nested value sends its top-level field whole. A delete keeps the document's subcollections, as Firestore does.
- Each change asks first, below its diff, naming the document, the database, its environment, the fields by name and the version; `--yes` is the yes ahead of time. A protected environment asks why: `--reason "<why>"`. Each change is made once, never retried.

## Who may do what

Each act on a Firestore database is its own permission, held in an environment: **Look** (health, settings, usage, collections' names), **Read Documents** (a page, one document, a query, a count) and **Change Documents** (create, edit, delete one document).

| Role | Look | Read Documents | Change Documents |
|---|---|---|---|
| Firestore Viewer | Yes | | |
| Firestore Reader | Yes | Yes | |
| Firestore Editor | Yes | Yes | Yes |
| Developer | Yes | Yes | Yes |
| Organization Owner | Yes | Yes | Yes |
| Infrastructure Admin, Auditor, Release Approver | Yes | | |

- **A protected environment holds back organization-wide changes.** A role granted on the organization still looks and reads documents in a protected environment, but changes them there only when granted on that environment itself, and each change there asks why.
- **A key made for a coding agent** looks and reads documents wherever its holder may, reading through the CLI only; no MCP tool returns a document. It never changes one. A refusal says so; do not look for another way in.
- **A refusal by Planton** names the role that is missing and who can grant it there. Relay it.
- **Granting a role** is the person's (an Access Admin or an Organization Owner):

  ```bash
  planton grant firestore-reader --to team/mobile --env staging
  ```

## Who did what: the Access Log

```bash
planton firestore access-log -r GcpFirestoreDatabase/orders-db --env prod --since 168h
planton firestore access-log --act change --person maya@acme.example
```

Planton writes each look, read and change as an Access Log line before Google is asked, and an act whose line can't be written doesn't happen. A Read Documents line names the question: the path with every document id as `{id}` (`users/{id}/orders`), the fields with their operators (`status ==`), the order (`createdAt desc`) and the page, never an id or a value: an id is often a user's id or email. The same person asking the same page of the same question within ten minutes adds to one line. A Change Documents line is its own every time: its kind, the path's shape, the fields set and removed by name, the reason, and the document's new version or when a delete committed. `--act` takes `look`, `read` or `change`. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. A change that landed also shows on the organization's activity feed.

## Expire documents, stop indexing a field

A TTL policy and a field's single-field index settings are a `GcpFirestoreField` component beside the database's `GcpFirestoreIndex` components: declare it, show the plan, apply it on the person's yes. TTL deletes a document typically within 24 hours after the timestamp field's moment; one TTL field per collection group; TTL deletes bill like deletes. Exempting a field from single-field indexing applies to Standard edition (Enterprise's single-field indexes are `GcpFirestoreIndex`). A clone or restore of a database doesn't carry TTL policies.

## The platform-tools arm

| Tool | What it answers |
|---|---|
| `find_firestore_databases` | The organization's Firestore databases Planton deploys |
| `get_firestore_database` | `part`: overview or usage |
| `list_firestore_access_entries` | The Access Log's Firestore lines; `act`: look, read or change |

Every tool only looks, and none returns a document. Documents are read through the CLI, and changed only by the person.

## When Google refuses

"Google refused … monitoring.timeSeries.list" or "datastore.databases.getMetadata" means the connection's grant lacks the newest Firestore Operations, and so does "Missing or insufficient permissions." on a read or change of documents (Google names no permission there; reading needs `datastore.entities.list` and `get`, changing `create`, `update` and `delete`): an Owner or Infrastructure Admin uses Update the Grant on the connection. No Planton role fixes it. "The Cloud Firestore API is off" names the project to turn it on in. "Google is throttling reads" means the project's own quota is spent; ask again shortly.

## When the person is wary

- **"Can someone read our users' documents through this?"** Only people who hold Read Documents in the database's environment, and each question they ask is an Access Log line naming the path's shape and the fields asked, never an id or a value. Looking alone never reads a document.
- **"Does reading cost us?"** Each page says what Firestore billed for it: reads on Standard, read units on Enterprise. Looking reads no document and bills no Firestore read.
- **"Can an AI agent change our data?"** No. A coding agent reads only through the CLI, into a file in its workspace, and never creates, edits or deletes a document.
- **"Can Planton change the database behind our back?"** No. Its settings and indexes change only through the components and their plans, and a document changes only when a person with Firestore Editor asks, on the version they read.
- **"How do I cut it off?"** Remove a person's or team's role grant in Planton. Narrow or delete the connection's grant in their own Google Cloud project to stop Planton reaching the database at all.
