---
title: Working in an Azure MySQL Flexible Server Through Planton
description: An Azure Database for MySQL flexible server Planton deployed (an AzureMysqlFlexibleServer, a source server or a read replica, each its own component), read without an Azure login. Covers its Overview with the health line, high availability and the zones serving now, its replicas' threads and lag, Azure Monitor's metrics, the activity log with who caused each entry, what is slow from the slow query log and its SQL text, its slow, audit and error logs line by line, who may look, the MCP tools, and what a refusal means. Read when someone asks how an Azure MySQL database is doing, whether it failed over and which zone serves it now, why host CPU is pinned and which statements are slow, why sign-ins fail, whether a replica keeps up, or who restarted it.
---

# Working in an Azure MySQL Flexible Server Through Planton

A person asks how an Azure MySQL database is doing, whether it failed over and which zone serves it now, whether a replica keeps up, or who restarted it. Planton answers without an Azure login: through `planton azure-mysql` on the CLI arm, through the platform's Azure MySQL tools on the platform-tools arm. Each look is judged in the environment of the component that deploys the server and written to the organization's Access Log before Azure is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every read here obeys.

## Name the server once

A server is named by the AzureMysqlFlexibleServer infra component that deploys it. A read replica is its own component, named the same way.

- `<slug> --env <env>`, or `-r AzureMysqlFlexibleServer/<slug> --env <env>`.
- The whole `-r <org>/<env>/AzureMysqlFlexibleServer/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_azure_mysql_servers` lists the servers; `get_azure_mysql_server` takes `org`, `env` and `slug`, and `part` (overview, metrics, events or slow_queries); `read_azure_mysql_sql_text` reads the statements; `read_azure_mysql_logs` reads a log (`log` slow, audit or error, `show`, `since`, `until`, `grep`, `file`, `max_lines` up to 500), a bounded range, never followed.

A component not deployed yet or torn down is said so, and Azure isn't asked. A server without Planton's planton_dev_id tag, or with another component's, is refused until its component is deployed again; one deleted or recreated outside Planton under the same name is said so.

## Look: is it healthy?

```bash
planton azure-mysql show orders-db --env staging
planton azure-mysql metrics -r AzureMysqlFlexibleServer/orders-db --env staging --range 1d
planton azure-mysql events -r acme/staging/AzureMysqlFlexibleServer/orders-db --range 7d
```

- `show` (the verb `az mysql flexible-server show` uses) answers in Azure's own words, every value as Azure writes it: its state (Ready, Updating, Restarting, Stopped and the rest), then the one thing that matters now with the figure that proves it: restarting, failing over, a standby being created, stopped with the day Azure starts it again (30 days after it stopped), host CPU pinned, or storage nearly full. Then high availability with the zones serving now (after a failover, the former standby's zone, whatever the component declares, and that is not drift), the compute, the version as declared beside the one Azure runs (8.0.21 running 8.0.46), storage with its redundancy, auto-growth, auto IO scaling and Accelerated Logs, connections against the server's live max_connections, how to connect (the endpoint and port, the administrator login, never a password), its read replicas, and its newest events.
- **Replicas:** MySQL names no replication state, so each replica reads from Azure Monitor: its IO and SQL threads running or stopped (Replica IO Status, Replica SQL Status) and its lag (Replication Lag In Seconds).
- **Who caused each event:** a Planton run (the person and the run), Planton's connection with no run, Automatic (Azure on its own: a health event, maintenance, a backup), or the caller Azure names, outside Planton. Azure logs a failover as "Restart MySQL Server", the same entry as a restart.
- `metrics` (`--range 1h|6h|12h|1d|7d|30d`, 1h by default) prints Azure Monitor's charts by MySQL's own names (Host CPU Percent, Storage IO Percent, Slow Queries), grouped as compute and memory, connections, storage and IO, and replication and high availability, from the moment the server was created: a server made again under the same name keeps the earlier one's metrics.
- `events` (`--range 1h|6h|1d|7d|30d`, 1d by default) lists the activity log, newest first, at most 500 entries.

Planton stores no metrics or events: each answer is read live. `-o json` writes the answers whole.

## What is slow: the slow query log

```bash
planton azure-mysql slow-queries quotes --env staging
planton azure-mysql slow-queries quotes --env staging --range 24h --sql-text
```

- `slow-queries` reads MySQL's slow query log as the server's diagnostic setting sends it to Log Analytics (`MySqlSlowLogs`), since the server was created by default (`--range since-created|1h|24h|7d`), with Azure's Slow Queries metric above it. Planton never opens a database connection.
- **Statements are grouped by their shape**, as pt-query-digest groups them: literals become `?`, so `WHERE id = 9` and `WHERE id = 10` are one row. It ranks them by times logged, with the longest and total time, rows examined, the database and the user (never the client's address). Only statements over the server's `long_query_time` are in the log.
- **The statements are their own act.** The slow log keeps each statement with its values, so `--sql-text` is Read SQL Text, its own line in the Access Log, showing each group's shape and its slowest statement as MySQL logged it. Azure cuts a statement at 2,048 characters. Without it a group is its numbers alone.
- **A switch that's off is said in Azure's words, and Planton never turns it on for you:** `slow_query_log` off, or no diagnostic setting sending the slow log to a workspace. Each changes through the component (`server_parameters`) or a diagnostic setting component.
- A statement still running isn't in the log yet: MySQL writes it when it finishes, and it reaches the workspace a minute or two later.

## What it logged

```bash
planton azure-mysql logs quotes --env staging
planton azure-mysql logs quotes --env staging --log audit --show failed-sign-ins --since 1h -f
planton azure-mysql logs -r AzureMysqlFlexibleServer/quotes --env staging --log error --grep "Aborted connection"
```

`planton azure-mysql logs` prints one of the server's logs line by line. Planton never opens a database connection.

- `--log slow` (the default) and `--log audit` read the slow query log and the audit log from the Log Analytics workspace the server's diagnostic settings send them to (`MySqlSlowLogs`, `MySqlAuditLogs`, in the shared AzureDiagnostics table). A slow line is the statement with how long it ran, its rows, its database and who ran it from where; an audit line is the event (CONNECT, QUIT, QUERY, READ and the rest) with the user and the client's address. A sign-in MySQL refused (error 1045) reads "failed sign-in".
- `--log error` reads MySQL's error log from the server's Server logs files, the only place MySQL keeps it, when `error_server_log_file` is on: about 10 minutes behind, read once, never followed. It reads the newest file and lists the others; `--file <key>` reads another.
- Azure's own work (user `boot` or `azure_superuser`) is labelled.
- `--show failed-sign-ins,errors,connections,azure-own` narrows to kinds of line (the audit log holds all four, the slow log Azure's own, the error log errors). `--grep` keeps only the lines whose text or details match a regular expression (RE2; case-sensitive like grep, `(?i)` for any case). `--since`, `--since-time`, `--until` and `--tail` (500 by default, up to 5,000) set the range. `-o json` writes one object per line.
- **Azure keeps no live tail of either log.** `-f` follows it as Azure takes rows into the workspace and says how far behind they arrive ("Following · about 2 min behind"); the audit log runs a few minutes behind.
- **A switch that's off is said in Azure's words, never as "no lines", and Planton never turns it on for you:** `slow_query_log` or `audit_log_enabled` off, no diagnostic setting sending the log to a workspace, or `audit_log_events` without CONNECTION when you ask for sign-ins. Each changes through the component (`server_parameters`) or a diagnostic setting component.
- Only lines since the live server was created are read.

Reading a log is its own permission, Read Logs, because a log holds failed sign-ins and statements with their values.

## Who may look

- Azure MySQL Viewer, a Developer or Infrastructure Admin seat in the component's environment, or a role that reads everything there (the Owner, the Auditor, the Release Approver).
- Read SQL Text and Read Logs: Azure MySQL Viewer, a Developer seat or the Owner; an organization-wide grant reaches a protected environment. The Infrastructure Admin, the Auditor and the Release Approver see the numbers only, and the Logs tab tells them who holds Read Logs.
- A coding agent looks wherever its person may, reads SQL text and logs only in an environment that isn't protected, and changes nothing: restarts, failovers, stops, the size, storage, version, high availability, parameters and replicas change through the component.
- A replica's own state shows on its source's page only where you may also look in the replica's environment.
- Every look is a line in the organization's Access Log.

## When Azure refuses

"Azure refused … Microsoft.DBforMySQL/flexibleServers/read" (or `Microsoft.Insights/Metrics/Read`, the activity log's read, `Microsoft.Insights/DiagnosticSettings/Read` `Microsoft.Insights/logs/*/read` for the slow and audit logs, or `Microsoft.DBforMySQL/flexibleServers/logFiles/read` for the error log's Server logs files) means the connection's grant lacks Azure MySQL Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Azure refused on its own (the replicas, the configuration that holds max_connections) is named while the rest still reads. A resource provider the subscription hasn't registered (Microsoft.DBforMySQL) is named, with `az provider register`; the subscription's owner registers it once. Azure throttling the subscription's reads is said; ask again shortly.
