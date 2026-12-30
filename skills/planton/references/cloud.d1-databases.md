---
title: Working in a Cloudflare D1 Database Through Planton
description: A Cloudflare D1 database Planton deployed (a CloudflareD1Database), read without a Cloudflare login. Covers whether it is healthy, what is slow (its statements by shape, D1's index recommendations), its tables and migrations, a page of a table's rows, what is refused and why, and who may look or read data.
---

# Working in a Cloudflare D1 Database Through Planton

A person asks whether their D1 database is healthy, which query costs them rows, what their migrations made, or what a row behind a bug holds. Planton answers without a Cloudflare login through `planton d1` on the CLI arm and the D1 tools on the MCP arm. It reads with the connection Planton deploys the database through, and never writes to the database.

## Name the database once

Name the CloudflareD1Database component that deploys it with `-r`: `-r CloudflareD1Database/<slug> --env <env>`. MCP's `find_cloudflare_d1_databases` lists the ones the person can see. Only databases Planton deployed open; one deleted or made again outside Planton is said so, and nothing of it is read.

## Is it healthy

```bash
planton d1 status -r CloudflareD1Database/site-content --env staging
planton d1 metrics -r CloudflareD1Database/site-content --env staging --range 7d
```

`status` says where the primary runs, its size against each Workers plan's limit, "Answering" when queries reached SQL in the last hour, how many queries failed and D1's error, the last 24 hours' reads, writes, rows and latency, and the account's rows today against Workers Free's daily limit (Cloudflare never says which plan an account is on, so both plans' limits are given). D1 counts a query only when it reached SQL, so a quiet chart is never proof of health. When D1's analytics hide a name in an error, the answer says so in words.

## What is slow

```bash
planton d1 queries -r CloudflareD1Database/site-content --env staging
planton d1 queries -r CloudflareD1Database/site-content --env staging --sort slowest --range 7d
planton d1 queries -r CloudflareD1Database/site-content --env staging --sql-text
```

Each statement is reduced to its shape: every literal value replaced by `?`, so a statement sent with many values is one row. Each row has its runs, rows read, rows read for each row returned, rows written, and p50 and p99. D1's rule for slow: a query reads many more rows than it returns, and D1 bills and caps by rows read, so an index on what it filters or sorts by usually fixes it, added with `wrangler d1 execute` or a migration. The numbers are D1's sampled estimates over at most seven days.

`--sql-text` reads each shape's statements with their values, as D1 captured them, and D1's index recommendations in full. Values can be anything an application sends, so this is Read Data, its own permission and its own line in the Access Log. On MCP, `get_cloudflare_d1_database` with `part=queries` gives the shapes, and `read_cloudflare_d1_query_text` the values.

## What it holds

```bash
planton d1 tables -r CloudflareD1Database/site-content --env staging
planton d1 tables -r CloudflareD1Database/site-content --env staging case_studies
planton d1 rows -r CloudflareD1Database/site-content --env staging case_studies
```

`tables` lists each table with its columns (type, primary key, unique, references, can be empty, default), its indexes, its views, and the migrations Wrangler applied; "No d1_migrations table" means nothing was applied with `wrangler d1 migrations apply`. `rows` reads 50 rows in key order, then prints the command for the next 50. Long text is cut and a blob shows its size; `--row` reads one row whole. There is no row count, because counting reads the whole table, and every page is billed as rows read. Rows are Read Data too, and reach a coding agent only through the CLI, never MCP.

Planton builds every statement it sends; a person's own SQL runs through `wrangler d1 execute`.

## What a refusal means

- **Planton refused the read:** the person holds nothing that looks at D1 (or reads its data) in the component's environment. The answer names who can grant D1 Viewer or D1 Reader there.
- **Cloudflare refused a part:** the connection's token lacks D1 Read or Account Analytics Read. Include D1 Operations in the connection's grant, add the group to the token, then verify the connection. The parts Cloudflare answered still show.
- **Cloudflare is limiting the account's API calls,** or **D1 is busy:** said as such; ask again in a few minutes.

## Who may do what

Looking takes D1 Viewer, or a Developer, Infrastructure Admin, Auditor or Release Approver seat, in the environment of the component that deploys the database. Reading data (statements' values, rows) takes D1 Reader or a Developer seat there; an organization-wide grant reaches production. A coding agent looks wherever its person may, and reads data only in an environment that isn't protected. Every look and every read is a line in the organization's Access Log (`planton d1 access-log`).
