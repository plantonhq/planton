---
title: Working in an Azure PostgreSQL Flexible Server Through Planton
description: An Azure Database for PostgreSQL flexible server Planton deployed (an AzurePostgresqlFlexibleServer, a primary or a read replica, each its own component), read without an Azure login. Covers its Overview with the health line, high availability and the zones serving now, its replicas, Azure Monitor's metrics, the activity log with who caused each entry, what is slow from Query Store and its SQL text, the server's log (followed, grepped, or from its Server logs files), who may look, the MCP tools, and what a refusal means. Read when someone asks how an Azure PostgreSQL database is doing, whether it failed over and which zone serves it now, why it is slow to answer and which query costs the most, why sign-ins fail or what a lock wait held up, whether a replica keeps up, or who restarted it.
---

# Working in an Azure PostgreSQL Flexible Server Through Planton

A person asks how an Azure PostgreSQL database is doing, whether it failed over and which zone serves it now, whether a replica keeps up, or who restarted it. Planton answers without an Azure login: through `planton azure-postgres` on the CLI arm, through the platform's Azure PostgreSQL tools on the platform-tools arm. Each look is judged in the environment of the component that deploys the server and written to the organization's Access Log before Azure is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every read here obeys.

## Name the server once

A server is named by the AzurePostgresqlFlexibleServer infra component that deploys it. A read replica is its own component, named the same way.

- `<slug> --env <env>`, or `-r AzurePostgresqlFlexibleServer/<slug> --env <env>`.
- The whole `-r <org>/<env>/AzurePostgresqlFlexibleServer/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_azure_postgresql_servers` lists the servers; `get_azure_postgresql_server` takes `org`, `env` and `slug`, and `part` (overview, metrics, events or insights); `read_azure_postgresql_sql_text` reads the statements; `read_azure_postgresql_logs` reads the log (`show`, `since`, `until`, `grep`, `server_logs`, `file`, `max_lines` up to 500), a bounded range, never followed.

A component not deployed yet or torn down is said so, and Azure isn't asked. A server without Planton's planton_dev_id tag, or with another component's, is refused until its component is deployed again; one deleted or recreated outside Planton under the same name is said so.

## Look: is it healthy?

```bash
planton azure-postgres show quotes-db --env staging
planton azure-postgres metrics -r AzurePostgresqlFlexibleServer/quotes-db --env staging --range 1d
planton azure-postgres events -r acme/staging/AzurePostgresqlFlexibleServer/quotes-db --range 7d
```

- `show` (the verb `az postgres flexible-server show` uses) answers in Azure's own words, every value as Azure writes it: its state (Ready, Updating, Restarting, Stopped and the rest), then the one thing that matters now with the figure that proves it: restarting, failing over, a standby being recreated while it still serves, stopped with the day Azure starts it again (7 days after it stopped), the database not answering though Azure reads it Ready, CPU pinned, or storage nearly full. Then high availability with the zones serving now (after a failover, the former standby's zone, whatever the component declares, and that is not drift), the compute, version and storage, connections against the server's live max_connections, how to connect (the administrator login, never a password), its read replicas with Azure's replication state and their lag, and its newest events.
- **Who caused each event:** a Planton run (the person and the run), Planton's connection with no run, Automatic (Azure on its own: a health event, maintenance, a backup), or the caller Azure names, outside Planton. Azure logs a failover as "Restart PostgreSQL server", the same entry as a restart.
- `metrics` (`--range 1h|6h|12h|1d|7d|30d`, 1h by default) prints Azure Monitor's charts by their own names, grouped as compute and memory, connections, storage and IO, and replication and high availability, from the moment the server was created: a server made again under the same name keeps the earlier one's metrics.
- `events` (`--range 1h|6h|1d|7d|30d`, 1d by default) lists the activity log, newest first, at most 500 entries.

Planton stores no metrics or events: each answer is read live. `-o json` writes the answers whole.

## What is slow: Query Store

```bash
planton azure-postgres insights quotes-db --env staging
planton azure-postgres insights quotes-db --env staging --range 24h
planton azure-postgres insights quotes-db --env staging --window 2026-12-28T11:30:00Z --sql-text
```

- `insights` reads Query Store as the server's diagnostic setting copies it to Log Analytics. Planton never opens a database connection. With no flag it reads the newest closed window (five minutes by default) and lists the newer windows to pass to `--window`; `--range 1h|6h|24h|7d` sums the windows instead.
- It answers each query by its Query Store id, with its calls, total and mean time, rows, and the database it ran in. A user shows only as its OID: Query Store and Azure's tables name no login, and OID 10 is Azure's own work (a failover's promotion, a backup, its monitoring), folded apart. Then what the queries waited on.
- **The statements are their own act.** Query Store keeps a query's first run with its literal values, so `--sql-text` is Read SQL Text, its own line in the Access Log, naming the window or range read. Without it a query is its numbers alone. On the platform-tools arm, `part=insights` answers `caller_may.read_sql_text`, saying whether `read_azure_postgresql_sql_text` will answer.
- **A switch that's off is said in Azure's words, and Planton never turns it on for you:** `pg_qs.query_capture_mode` set to none, `pg_qs.emit_query_text` off (numbers and ids, no text), or no diagnostic setting sending Query Store to a workspace. Each changes through the component (its `server_parameters`) or a diagnostic setting component.
- Query Store's first window reaches the workspace about 30 minutes after it is turned on, so a new server reads "nothing recorded yet".

## What it logged

```bash
planton azure-postgres logs quotes-db --env staging
planton azure-postgres logs quotes-db --env staging --since 1h --show errors -f
planton azure-postgres logs -r AzurePostgresqlFlexibleServer/quotes-db --env staging --show lock-waits --grep ShareLock --since-time 2026-12-28T11:00:00Z --until 2026-12-28T12:00:00Z
planton azure-postgres logs quotes-db --env staging --server-logs
```

`planton azure-postgres logs` prints the server's log, word for word, from the Log Analytics workspace its diagnostic setting sends it to (`PostgreSQLLogs`, in either table shape). Planton never opens a database connection.

- Each line is its time, PostgreSQL's own level word (LOG, WARNING, ERROR, FATAL, PANIC), what it says with its session and SQLSTATE (28P01 is a failed password), and the lines PostgreSQL wrote about it under it (an error's STATEMENT, a lock wait's DETAIL). Azure's own work (its `azuresu` sessions) is labelled.
- `--show errors,lock-waits,slow-statements,connections` narrows to kinds of line. `--grep` keeps only the lines whose text or details match a regular expression (RE2; case-sensitive like grep, `(?i)` for any case). `--since`, `--since-time`, `--until` and `--tail` (the newest lines, 500 by default, up to 5,000) set the range. `-o json` writes one object per line.
- **Azure keeps no live tail of the log.** `-f` follows it as Azure takes rows into the workspace and says how far behind they arrive ("Following · about 34 s behind"); a line can arrive late, out of time order, and prints once.
- **A switch that's off is said in Azure's words, never as "no lines", and Planton never turns it on for you:** no diagnostic setting sending the log to a workspace (an AzureMonitorDiagnosticSetting component sends it), or a kind of line the server doesn't write: slow statements need `log_min_duration_statement`, lock waits `log_lock_waits`, connections `log_connections`, each in the component's `server_parameters`.
- `--server-logs` reads the server's Server logs files instead, when `logfiles.download_enable` is on: about 10 minutes behind, read once, never followed. Alone it reads the newest file and lists the others; `--server-logs=<key>` reads another by its key, because every node's file is named for the same hour.
- Only lines since the live server was created are read.

Reading the log is its own permission, Read Logs, because a log holds failed sign-ins and statements with their values.

## Who may look

- Azure PostgreSQL Viewer, a Developer or Infrastructure Admin seat in the component's environment, or a role that reads everything there (the Owner, the Auditor, the Release Approver).
- Read SQL Text and Read Logs: Azure PostgreSQL Viewer, a Developer seat or the Owner; an organization-wide grant reaches a protected environment. The Infrastructure Admin, the Auditor and the Release Approver see the numbers only, and the Logs tab tells them who holds Read Logs.
- A coding agent looks wherever its person may, reads SQL text and logs only in an environment that isn't protected, and changes nothing: restarts, failovers, stops, the size, storage, version, high availability, parameters and replicas change through the component.
- A replica's own state shows on its primary's page only where you may also look in the replica's environment.
- Every look is a line in the organization's Access Log.

## When Azure refuses

"Azure refused … Microsoft.DBforPostgreSQL/flexibleServers/read" (or `Microsoft.Insights/Metrics/Read`, the activity log's read, `Microsoft.Insights/DiagnosticSettings/Read` `Microsoft.Insights/logs/*/read` for Query Store and the log, or `Microsoft.DBforPostgreSQL/flexibleServers/logFiles/read` for the Server logs files) means the connection's grant lacks Azure PostgreSQL Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Azure refused on its own (the replicas, the configuration that holds max_connections) is named while the rest still reads. A resource provider the subscription hasn't registered (Microsoft.DBforPostgreSQL) is named, with `az provider register`; the subscription's owner registers it once. Azure throttling the subscription's reads is said; ask again shortly.
