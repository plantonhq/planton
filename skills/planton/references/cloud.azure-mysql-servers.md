---
title: Working in an Azure MySQL Flexible Server Through Planton
description: An Azure Database for MySQL flexible server Planton deployed (an AzureMysqlFlexibleServer, a source server or a read replica, each its own component), read without an Azure login. Covers its Overview with the health line, high availability and the zones serving now, its replicas' threads and lag, Azure Monitor's metrics, the activity log with who caused each entry, what is slow from the slow query log and its SQL text, its slow, audit and error logs line by line, its backups and earliest restore point, its maintenance, restoring to a new server, the acts (restart, Forced failover, stop, start, an on-demand backup, moving maintenance), who may look and act, the MCP tools, and what a refusal means. Read when someone asks how an Azure MySQL database is doing, whether it failed over and which zone serves it now, why host CPU is pinned and which statements are slow, why sign-ins fail, whether a replica keeps up, who restarted it, how far back it can be restored, when Azure maintains it next, or to restart, fail over, stop, start or back it up.
---

# Working in an Azure MySQL Flexible Server Through Planton

A person asks how an Azure MySQL database is doing, whether it failed over and which zone serves it now, whether a replica keeps up, who restarted it, or how far back it can be restored; or asks to restart, fail over, stop, start or back it up. Planton answers and acts without an Azure login: through `planton azure mysql` on the CLI arm, through the platform's Azure MySQL tools on the platform-tools arm. Each look and act is judged in the environment of the component that deploys the server and written to the organization's Access Log before Azure is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every read and act here obeys.

## Name the server once

A server is named by the AzureMysqlFlexibleServer infra component that deploys it. A read replica is its own component, named the same way.

- `<slug> --env <env>`, or `-r AzureMysqlFlexibleServer/<slug> --env <env>`.
- The whole `-r <org>/<env>/AzureMysqlFlexibleServer/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_azure_mysql_servers` lists the servers; `get_azure_mysql_server` takes `org`, `env` and `slug`, and `part` (overview, metrics, events, slow_queries, backups or maintenance); `read_azure_mysql_sql_text` reads the statements; `read_azure_mysql_logs` reads a log (`log` slow, audit or error, `show`, `since`, `until`, `grep`, `file`, `max_lines` up to 500), a bounded range, never followed.

A component not deployed yet or torn down is said so, and Azure isn't asked. A server without Planton's planton_dev_id tag, or with another component's, is refused until its component is deployed again; one deleted or recreated outside Planton under the same name is said so.

## Look: is it healthy?

```bash
planton azure mysql show orders-db --env staging
planton azure mysql metrics -r AzureMysqlFlexibleServer/orders-db --env staging --range 1d
planton azure mysql events -r acme/staging/AzureMysqlFlexibleServer/orders-db --range 7d
```

- `show` (the verb `az mysql flexible-server show` uses) answers in Azure's own words, every value as Azure writes it. It opens with the server's health: one verdict Planton's control plane judges, with a title and the sentence Planton writes, which the console, the CLI and `get_azure_mysql_server` print the same ([how it's judged](#how-the-health-is-judged)). Then its state (Ready, Updating, Restarting, Stopped and the rest), high availability with the zones serving now (after a failover, the former standby's zone, whatever the component declares, and that is not drift), the compute, the version as declared beside the one Azure runs (8.0.21 running 8.0.46), storage with its redundancy, auto-growth, auto IO scaling and Accelerated Logs, connections against the server's live max_connections, how to connect (the endpoint and port, the administrator login, never a password), its read replicas, and its newest events.
- **Replicas:** MySQL names no replication state, so each replica reads from Azure Monitor: its IO and SQL threads running or stopped (Replica IO Status, Replica SQL Status) and its lag (Replication Lag In Seconds).
- **Who caused each event:** one of Planton's acts, named as the act ("Forced failover through Planton", with its Access Log line), a Planton run (the person and the run), Planton's connection with no run, Automatic (Azure on its own: a health event, maintenance, a backup), or the caller Azure names, outside Planton. Azure logs a failover as "Restart MySQL Server", the same entry as a restart; only an act made through Planton says which it was, because Planton hands Azure its Access Log line's id as the request's correlation id.
- `metrics` (`--range 1h|6h|12h|1d|7d|30d`, 1h by default) prints Azure Monitor's charts by MySQL's own names (Host CPU Percent, Storage IO Percent, Slow Queries), grouped as compute and memory, connections, storage and IO, and replication and high availability, from the moment the server was created: a server made again under the same name keeps the earlier one's metrics.
- `events` (`--range 1h|6h|1d|7d|30d`, 1d by default) lists the activity log, newest first, at most 500 entries.

Planton stores no metrics or events: each answer is read live. `-o json` writes the answers whole.

### How the health is judged

Planton judges the server on every read, from Azure's answer, its newest activity log entries and Azure Monitor's last hour, and keeps nothing. Worst first:

1. Azure's state and what Azure is doing: provisioning, stopped (with the day Azure starts it again, 30 days after the stop), disabled (failing: Azure refuses the server), dropping, restarting, starting, stopping, failing over, a standby being created or set up.
2. A limit it has reached, the same limits every SQL database Planton judges is held to:
   - storage at or above 90% used (when it fills, Azure makes the server read-only);
   - host CPU at or above 85% for at least 5 minutes.
3. With storage autogrow off, storage that fills within 14 days at the last week's pace ("Storage Full in About N Days").
4. A failover or restart that ended within the last hour. One Azure made on its own needs attention; one a person made, through Planton or in Azure, reads healthy, with who made it.
5. Otherwise healthy, but only when Azure Monitor's readings were read.

A reading Azure refused or didn't answer in time hides only what it would prove: Azure's state is still judged, and the server is never called healthy on a check that wasn't made. Every verdict carries the shared scale (failing, needs attention, in progress, healthy, idle or unknown). Disabled is failing; stopped is idle.

## What is slow: the slow query log

```bash
planton azure mysql slow-queries quotes --env staging
planton azure mysql slow-queries quotes --env staging --range 24h --sql-text
```

- `slow-queries` reads MySQL's slow query log as the server's diagnostic setting sends it to Log Analytics (`MySqlSlowLogs`), since the server was created by default (`--range since-created|1h|24h|7d`), with Azure's Slow Queries metric above it. Planton never opens a database connection.
- **Statements are grouped by their shape**, as pt-query-digest groups them: literals become `?`, so `WHERE id = 9` and `WHERE id = 10` are one row. It ranks them by times logged, with the longest and total time, rows examined, the database and the user (never the client's address). Only statements over the server's `long_query_time` are in the log.
- **The statements are their own act.** The slow log keeps each statement with its values, so `--sql-text` is Read SQL Text, its own line in the Access Log, showing each group's shape and its slowest statement as MySQL logged it. Azure cuts a statement at 2,048 characters. Without it a group is its numbers alone.
- **A switch that's off is said in Azure's words, and Planton never turns it on for you:** `slow_query_log` off, or no diagnostic setting sending the slow log to a workspace. Each changes through the component (`server_parameters`) or a diagnostic setting component.
- A statement still running isn't in the log yet: MySQL writes it when it finishes, and it reaches the workspace a minute or two later.

## What it logged

```bash
planton azure mysql logs quotes --env staging
planton azure mysql logs quotes --env staging --log audit --show failed-sign-ins --since 1h -f
planton azure mysql logs -r AzureMysqlFlexibleServer/quotes --env staging --log error --grep "Aborted connection"
```

`planton azure mysql logs` prints one of the server's logs line by line. Planton never opens a database connection.

- `--log slow` (the default) and `--log audit` read the slow query log and the audit log from the Log Analytics workspace the server's diagnostic settings send them to (`MySqlSlowLogs`, `MySqlAuditLogs`, in the shared AzureDiagnostics table). A slow line is the statement with how long it ran, its rows, its database and who ran it from where; an audit line is the event (CONNECT, QUIT, QUERY, READ and the rest) with the user and the client's address. A sign-in MySQL refused (error 1045) reads "failed sign-in".
- `--log error` reads MySQL's error log from the server's Server logs files, the only place MySQL keeps it, when `error_server_log_file` is on: about 10 minutes behind, read once, never followed. It reads the newest file and lists the others; `--file <key>` reads another.
- Azure's own work (user `boot` or `azure_superuser`) is labelled.
- `--show failed-sign-ins,errors,connections,azure-own` narrows to kinds of line (the audit log holds all four, the slow log Azure's own, the error log errors). `--grep` keeps only the lines whose text or details match a regular expression (RE2; case-sensitive like grep, `(?i)` for any case). `--since`, `--since-time`, `--until` and `--tail` (500 by default, up to 5,000) set the range. `-o json` writes one object per line.
- **Azure keeps no live tail of either log.** `-f` follows it as Azure takes rows into the workspace and says how far behind they arrive ("Following · about 2 min behind"); the audit log runs a few minutes behind.
- **A switch that's off is said in Azure's words, never as "no lines", and Planton never turns it on for you:** `slow_query_log` or `audit_log_enabled` off, no diagnostic setting sending the log to a workspace, or `audit_log_events` without CONNECTION when you ask for sign-ins. Each changes through the component (`server_parameters`) or a diagnostic setting component.
- Only lines since the live server was created are read.

Reading a log is its own permission, Read Logs, because a log holds failed sign-ins and statements with their values.

## Backups, maintenance and restoring

```bash
planton azure mysql backups orders-db --env staging
planton azure mysql maintenance orders-db --env staging
```

- `backups` says the earliest restore point (a point-in-time restore reaches any moment from it to a few minutes ago), the retention, how often Azure takes a full backup and geo-redundancy, and plainly what survives deleting the server: nothing, its backups go with it (Azure can restore a deleted server for 5 days, outside Planton). Then its backups newest first in Azure's words (FULL; Automatic, Customer), each with who made it: Azure's automatic backup, one made through Planton (with its Access Log line), or one made outside Planton. After a forced or automatic failover Azure may list fewer, as its portal warns.
- A backup taken through Planton shows at once as being taken, with who asked for it, until Azure lists it.
- A read replica has no backups of its own: its source's are what restore it. A new server reads "Not yet" until its first backup completes.
- `maintenance` says the custom maintenance window or Azure's own, how Azure patches the server (Regular, or VirtualCanary early, as Burstable servers are enrolled) and its batch, then the maintenance Azure has planned or run in Azure's words (RoutineMaintenance, MinorVersionUpgrade, SecurityPatches, HotFixes; Scheduled, ReScheduled, InPreparation, Processing, Completed, Canceled), each with the span it can be moved within, and the command that moves the next one that can be. Times are in UTC. A Burstable server's maintenance can't be moved. The window, retention and geo-redundancy are the component's (`spec.maintenanceWindow`, `spec.backupRetentionDays`, `spec.geoRedundantBackupEnabled`).
- **Restoring makes a new server, never a change to this one.** Write a new AzureMysqlFlexibleServer component from the source's spec with a new name and `serverName` (Azure's names are global), `createMode: POINT_IN_TIME_RESTORE`, `sourceServerId` (the source's `server_id` output) and `pointInTimeRestoreTimeInUtc` (RFC 3339, from the earliest restore point to a few minutes ago: MySQL's newest restorable moment lags now). Leave out the source's replication role and its databases; keep its storage at least as large as the source's live storage. In the console, Restore to a New Server opens the create wizard filled in this way.

On the platform-tools arm, `get_azure_mysql_server` with `part: backups` returns the same answer whole, and `part: maintenance` its maintenance half.

## Restart, fail over, stop, start, back up, move maintenance

```bash
planton azure mysql restart orders-db --env staging
planton azure mysql failover orders-db --env prod --reason "connections stuck after deploy 412"
planton azure mysql stop orders-db --env dev
planton azure mysql start orders-db --env dev
planton azure mysql backup orders-db --env staging --name before-migration-0042
planton azure mysql reschedule-maintenance orders-db _T9Q-P8Z --env staging --to 2027-01-14T02:00:00Z
```

- `restart` restarts MySQL; every connection drops until it is back, usually within a minute. `failover` is the portal's Forced failover, the only one MySQL offers: a highly available server's standby becomes the primary at once, in the standby's zone. Azure refuses a failover with no standby (high availability off, a read replica) or while the standby isn't healthy.
- `stop` stops the server: its compute isn't billed, storage and backups go on, and Azure starts it again by itself after 30 days. A server that has a read replica, or is one, can't be stopped: Planton refuses it before Azure is asked, in Azure's words, since Azure would accept the stop and fail it a minute later. `start` starts it sooner. A stop isn't drift.
- `backup` takes an on-demand backup, named with `--name` or after the server and the minute in UTC. Azure keeps at most 50, and a read replica takes none; Azure says so in its words.
- `reschedule-maintenance <name> --to <time>` moves a planned maintenance (by the name `maintenance` lists, after the server) to another start inside the span Azure allows for it.
- None changes what the server declares.
- Each asks first; `--yes` is that yes ahead of time, and without a terminal the CLI refuses and prints the command with `--yes`. A protected environment asks why: the CLI prints your command with `--reason` added.
- Each is a line in the organization's Access Log before Azure is asked, and Azure keeps the act under that line's id as its correlation id, so the server's Events name the act. The command returns once Azure accepted it, with the line and the correlation id, and points at the read that follows it. Azure refusing an act in the server's state now is said in Azure's words.
- There is no MCP tool for these: an agent runs them through the CLI, only in an environment that isn't protected.

## Who may look and act

- Azure MySQL Viewer, a Developer or Infrastructure Admin seat in the component's environment, or a role that reads everything there (the Owner, the Auditor, the Release Approver).
- Read SQL Text and Read Logs: Azure MySQL Viewer, a Developer seat or the Owner; an organization-wide grant reaches a protected environment. The Infrastructure Admin, the Auditor and the Release Approver see the numbers only, and the Logs tab tells them who holds Read Logs.
- Restarting, failing over, stopping, starting, backing up and moving maintenance is Operate: Azure MySQL Operator, a Developer seat or the Owner in the component's environment; an organization-wide grant stops at a protected environment, where only a grant made there acts. The Infrastructure Admin, the Auditor and the Release Approver don't act.
- A coding agent looks wherever its person may, and reads SQL text and logs and acts only in an environment that isn't protected. The size, storage, version, high availability, parameters, backups setup, maintenance window and replicas change through the component.
- A replica's own state shows on its source's page only where you may also look in the replica's environment.
- Every look and act is a line in the organization's Access Log.

## Who did what: the Access Log

```bash
planton azure mysql access-log orders-db --env staging --act operate --since 168h
planton azure mysql access-log -r AzureMysqlFlexibleServer/orders-db --env staging --person arjun@acme.example
planton azure mysql access-log --env prod --act read-sql-text --since 2026-12-01
```

Planton writes each look, SQL text read, log read and act as an Access Log line before Azure is asked, and an act whose line can't be written doesn't happen. Refusals are lines too. Each line says who acted and with which agent, the act (Restart, Failover, Stop, Start, Take Backup or Reschedule Maintenance for an Operate), the server and its resource group, when, how it ended, and for an act the reason given and the correlation id Azure's activity log keeps it under (a backup also its name). A Read SQL Text line names the slow-log range read, and a Read Logs line the log, the kinds of line, the range and the search, never a statement or a line.

`planton azure mysql access-log` lists the lines, newest first. It narrows by server (its slug with `--env`, or `-r`, as every `planton azure mysql` verb names it, or nothing for every server), act (`--act look|read-sql-text|read-logs|operate`), person (`--person`), environment (`--env`) and time (`--since`, `--until`: a duration such as `24h` or a date). The tool is `list_azure_mysql_access_entries`.

Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own, and the answer says so. In the console, every runtime's lines are under Infrastructure, Access Log, and the server page's header has **Access Log**, narrowed to that server.

This is the answer to "who restarted it?": Azure's activity log names only the identity Planton acts as, and logs a failover as "Restart MySQL Server", the same entry as a restart. Because Planton hands Azure the line's id as the correlation id, the server's Events name the act exactly and who made it ("Forced failover through Planton by Arjun Mehta", or "by Arjun Mehta (via Claude Code)"), and the line also says why. An entry made outside Planton names the identity Azure saw; Planton can't say more.

## When Azure refuses

"Azure refused … Microsoft.DBforMySQL/flexibleServers/read" (or `Microsoft.Insights/Metrics/Read`, the activity log's read, `Microsoft.Insights/DiagnosticSettings/Read` `Microsoft.Insights/logs/*/read` for the slow and audit logs, `Microsoft.DBforMySQL/flexibleServers/logFiles/read` for the error log's Server logs files, `backupsv2/read` and `maintenances/read` for backups and maintenance, or `restart/action`, `failover/action`, `stop/action`, `start/action`, `backupsv2/write` and `maintenances/write` for the acts) means the connection's grant lacks Azure MySQL Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Azure refused on its own (the replicas, the configuration that holds max_connections, the backups, the maintenance) is named while the rest still reads. A resource provider the subscription hasn't registered (Microsoft.DBforMySQL) is named, with `az provider register`; the subscription's owner registers it once. Azure throttling the subscription's reads is said; ask again shortly.
