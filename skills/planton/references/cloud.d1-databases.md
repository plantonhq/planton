---
title: Working in a Cloudflare D1 Database Through Planton
description: A Cloudflare D1 database Planton deployed (a CloudflareD1Database), read without a Cloudflare login. Covers whether it is healthy, what is slow (its statements by shape, D1's index recommendations), its tables and migrations, a page of a table's rows, how far back Time Travel can restore it and who restores (a person, never an agent), what is refused and why, and who may look, read data or restore.
---

# Working in a Cloudflare D1 Database Through Planton

A person asks whether their D1 database is healthy, which query costs them rows, what their migrations made, what a row behind a bug holds, or how to take the database back before a bad change. Planton answers without a Cloudflare login through `planton cloudflare d1` on the CLI arm and the D1 tools on the MCP arm. It reads with the connection Planton deploys the database through. Its one write is a Time Travel restore, which a person makes and a coding agent never does.

## Name the database once

Name the CloudflareD1Database component that deploys it with `-r`: `-r CloudflareD1Database/<slug> --env <env>`. MCP's `find_cloudflare_d1_databases` lists the ones the person can see. Only databases Planton deployed open; one deleted or made again outside Planton is said so, and nothing of it is read.

## Is it healthy

```bash
planton cloudflare d1 status -r CloudflareD1Database/site-content --env staging
planton cloudflare d1 metrics -r CloudflareD1Database/site-content --env staging --range 7d
```

`status` says where the primary runs, its size against each Workers plan's limit, "Answering" when queries reached SQL in the last hour, how many queries failed and D1's error, the last 24 hours' reads, writes, rows and latency, and the account's rows today against Workers Free's daily limit (Cloudflare never says which plan an account is on, so both plans' limits are given). D1 counts a query only when it reached SQL, so a quiet chart is never proof of health. When D1's analytics hide a name in an error, the answer says so in words.

## What is slow

```bash
planton cloudflare d1 queries -r CloudflareD1Database/site-content --env staging
planton cloudflare d1 queries -r CloudflareD1Database/site-content --env staging --sort slowest --range 7d
planton cloudflare d1 queries -r CloudflareD1Database/site-content --env staging --sql-text
```

Each statement is reduced to its shape: every literal value replaced by `?`, so a statement sent with many values is one row. Each row has its runs, rows read, rows read for each row returned, rows written, and p50 and p99. D1's rule for slow: a query reads many more rows than it returns, and D1 bills and caps by rows read, so an index on what it filters or sorts by usually fixes it, added with `wrangler d1 execute` or a migration. The numbers are D1's sampled estimates over at most seven days. A shape's share is of the database's own rows read, the figure `status` gives. The statements Planton itself sends to read the schema and pages of rows are said in one line apart, counted in the rows read and never listed as the database's queries.

`--sql-text` reads each shape's statements with their values, as D1 captured them, and D1's index recommendations in full. Values can be anything an application sends, so this is Read Data, its own permission and its own line in the Access Log. On MCP, `get_cloudflare_d1_database` with `part=queries` gives the shapes, and `read_cloudflare_d1_query_text` the values.

## What it holds

```bash
planton cloudflare d1 tables -r CloudflareD1Database/site-content --env staging
planton cloudflare d1 tables -r CloudflareD1Database/site-content --env staging case_studies
planton cloudflare d1 rows -r CloudflareD1Database/site-content --env staging case_studies
```

`tables` lists each table with its columns (type, primary key, unique, references, can be empty, default), its indexes, its views, and the migrations Wrangler applied; "No d1_migrations table" means nothing was applied with `wrangler d1 migrations apply`. `rows` reads 50 rows in key order, then prints the command for the next 50. Long text is cut and a blob shows its size; `--row` reads one row whole. There is no row count, because counting reads the whole table, and every page is billed as rows read. Rows are Read Data too, and reach a coding agent only through the CLI, never MCP.

Planton builds every statement it sends; a person's own SQL runs through `wrangler d1 execute`.

## Taking it back to a minute (Time Travel)

```bash
planton cloudflare d1 time-travel -r CloudflareD1Database/site-content --env staging
planton cloudflare d1 time-travel -r CloudflareD1Database/site-content --env staging --at 25m
```

`time-travel` says how far back the database can be restored: any minute from the first one D1 answers, which is as far back as D1 keeps the database's history (30 days on Workers Paid, 7 on Workers Free), or, for a database younger than that, a minute or two after it was created, since D1 keeps no history of a database's first moments. It also gives the current bookmark, and every restore made through Planton: who, when, to what moment, and whether the newest can be undone. `--at` (a time, or how long ago) also reads D1's bookmark for that minute. On MCP, `get_cloudflare_d1_database` with `part=time_travel` answers the same.

A restore overwrites the whole database in place: writes since that minute are replaced and queries in flight are cancelled, and D1 can't restore into a new database. So it is a person's act, never an agent's. When the person asks to restore, explain that, then hand them the command to run themselves:

```bash
planton cloudflare d1 restore -r CloudflareD1Database/site-content --env staging --at 25m
planton cloudflare d1 restore -r CloudflareD1Database/site-content --env staging --undo
```

A restore takes back everything in the database, Wrangler's `d1_migrations` table included, so a migration applied after that minute counts as not applied and the next `wrangler d1 migrations apply` runs it again: fix or remove the bad migration before that. It shows the bookmark the minute resolves to and asks before it runs; Planton keeps the bookmark that undoes it on the restore's Access Log line, and `--undo` takes the database back to just before the newest restore. In a protected environment it needs `--reason`. A restore Planton sent without hearing D1's answer reads as unheard in `time-travel`, and its undo says what Planton can't know.

## What a refusal means

- **Planton refused the read:** the person holds nothing that looks at D1 (or reads its data) in the component's environment. The answer names who can grant Cloudflare D1 Viewer or Cloudflare D1 Reader there.
- **Cloudflare refused a part:** the connection's token lacks D1 Read, Account Analytics Read or (for a restore) D1 Write. Include D1 Operations in the connection's grant, add the group to the token, then verify the connection. The parts Cloudflare answered still show.
- **Cloudflare is limiting the account's API calls,** or **D1 is busy:** said as such; ask again in a few minutes.

## Who may do what

Looking takes Cloudflare D1 Viewer, or a Developer, Infrastructure Admin, Auditor or Release Approver seat, in the environment of the component that deploys the database. Reading data (statements' values, rows) takes Cloudflare D1 Reader or a Developer seat there; an organization-wide grant reaches production. Restoring takes Cloudflare D1 Editor or a Developer seat there; an organization-wide grant stops at a protected environment, where only a grant made on that environment restores, with a reason. A coding agent looks wherever its person may, reads data only in an environment that isn't protected, and never restores. Every look, read and restore is a line in the organization's Access Log (`planton cloudflare d1 access-log`, `--act restore` for the restores).

Granting is the person's: it takes the right to manage access (an Access Admin or an Organization Owner). Give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant cloudflare-d1-viewer --to team/support --env production
planton grant cloudflare-d1-editor --to priya@acme.com --env staging
```

`--to` takes an email, `team/<slug>` or a principal id. Without `--env` the grant covers the whole organization, which a protected environment stops for restores. `planton role get cloudflare-d1-reader` shows a role's rules. In the console, a person grants them from Access on the database's page (Grant Access starts on Cloudflare D1 Viewer), the environment's Access tab or a member's page.
