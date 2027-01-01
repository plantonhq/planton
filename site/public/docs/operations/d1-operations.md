---
title: "Cloudflare D1 Databases"
description: "Work with the D1 databases Planton deployed: whether they're healthy, what is slow, their tables and rows, and taking a database back to a minute with Time Travel, with a record of every act"
icon: cloudflare
order: 27
tags:
  - Cloud Ops
  - Cloudflare
  - D1
  - Access Log
---

# Cloudflare D1 Databases

Your team works with the D1 databases Planton deployed from Planton instead of the Cloudflare dashboard. Nobody needs a Cloudflare login. Each person and each coding agent sees and does only what their role allows in the database's environment, and every act is written down before it reaches D1. The console and the `planton cloudflare d1` commands do the same things, and Planton Desktop opens the same database pages.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner]
  R --> D[Your D1 database in Cloudflare]
```

## Open a Database

A database opens from its component's page with **Open in Cloudflare D1**, and from a Worker's page through the binding that names it. Its page leads with the database's name, where its primary runs, and the component that deploys it. Its tabs follow D1's own: **Overview**, **Queries**, **Tables**, **Time Travel** and **Settings**.

From the terminal, name a database by its component:

```bash
planton cloudflare d1 status -r CloudflareD1Database/site-content --env staging
```

## Is It Healthy

**Overview** shows the last 24 hours, 7 days or 31 days in D1's words: read and write queries, rows read and written, latency, the database's size against each Workers plan's limit, and the account's rows today against Workers Free's daily limit. D1 counts a query only when it reached SQL, so the failed statements are counted by D1's error words beside the charts.

```bash
planton cloudflare d1 metrics -r CloudflareD1Database/site-content --env staging --range 7d
```

## What Is Slow

**Queries** lists what the database ran, each statement reduced to its shape: every value replaced by `?`, so a statement sent with many values is one row. It opens on the shape that read the most rows, the figure D1 bills and Workers Free caps, and sorts by **Most Rows Read**, **Slowest** or **Most Run**. A shape's share is of the database's own rows read. Planton's own reads of the schema and rows are said in one line apart, counted in the rows read and never listed as the database's queries.

**Show SQL Text** reads each shape's statements with their values, and D1's index recommendations in full. Values are the database's data, so this takes its own permission and is its own line in the Access Log.

```bash
planton cloudflare d1 queries -r CloudflareD1Database/site-content --env staging --sort slowest
planton cloudflare d1 queries -r CloudflareD1Database/site-content --env staging --sql-text
```

## What It Holds

**Tables** lists each table with its columns, keys and indexes, and the migrations Wrangler applied. **Show Rows** reads 50 rows in key order, **Next 50** the next page, and a row opens whole. Every page is billed as rows read, so Planton never counts a table's rows. Planton builds every statement it sends; a statement of your own runs through `wrangler d1 execute`.

```bash
planton cloudflare d1 tables -r CloudflareD1Database/site-content --env staging
planton cloudflare d1 rows -r CloudflareD1Database/site-content --env staging case_studies
```

## Take It Back to a Minute: Time Travel

**Time Travel** says how far back the database can be restored: from the first minute D1 answers, which is as far back as D1 keeps the database's history (30 days on Workers Paid, 7 on Workers Free), or a minute or two after a new database was created. Pick a minute to see its bookmark. **Restore** asks with D1's own warning: it overwrites the whole database in place, writes since that minute are replaced, and queries in flight are cancelled. Wrangler's migrations record goes back too, so a migration applied after that minute runs again on the next `wrangler d1 migrations apply`.

Planton keeps the bookmark that undoes each restore on its Access Log line, and **Undo** takes the database back to just before the newest restore. Below, every restore made through Planton: who, when, and to what moment. In a protected environment a restore asks why.

```bash
planton cloudflare d1 time-travel -r CloudflareD1Database/site-content --env staging
planton cloudflare d1 restore -r CloudflareD1Database/site-content --env staging --at 25m
planton cloudflare d1 restore -r CloudflareD1Database/site-content --env staging --undo
```

Coding agents read the window and bookmarks; they never restore.

## Who May Do What

| You want to | Console | CLI | Role in the database's environment |
|---|---|---|---|
| Look at its health, queries' shapes and schema | Overview, Queries, Tables | `planton cloudflare d1 status`, `metrics`, `queries`, `tables`, `time-travel` | Cloudflare D1 Viewer |
| Read statements' values and rows | Show SQL Text, Show Rows | `planton cloudflare d1 queries --sql-text`, `planton cloudflare d1 rows` | Cloudflare D1 Reader |
| Restore, or undo a restore | Restore, Undo | `planton cloudflare d1 restore` | Cloudflare D1 Editor |

A Developer seat in the environment reads data and restores too. **Access**, in the database's header, shows who can **Look**, **Read** and **Restore** there and where each grant was made; **Grant Access** starts a grant on Cloudflare D1 Viewer. In a protected environment, Restore is held back from grants made on the whole organization: only a grant made on that environment restores. A coding agent looks wherever its person may, reads data only in an environment that isn't protected, and never restores.

```bash
planton grant cloudflare-d1-viewer --to team/support --env production
```

## Who Did What: the Access Log

Every look, read and restore made through Planton is a line, written before D1 is asked: who, the coding agent they acted through, what, where and how it ended. A restore's line keeps the moment it went back to, the reason when one was asked, and the bookmark that undoes it. **Access Log**, in the database's header, opens the organization's log narrowed to D1. Owners, Infrastructure Admins and Auditors read everyone's lines, anyone else their own. Restores also appear in **Organization Activity**.

```bash
planton cloudflare d1 access-log -r CloudflareD1Database/site-content --env staging --act restore
```

## What Planton Needs in Cloudflare

The database's Cloudflare connection holds **D1 Operations**: D1 Read for the database, its schema, its rows and Time Travel's bookmarks, D1 Write for a restore, and Account Analytics Read for its charts and statements. Planton opens only the databases it deployed, and reads each by the name and id its last deploy recorded.
