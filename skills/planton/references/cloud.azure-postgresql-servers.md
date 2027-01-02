---
title: Working in an Azure PostgreSQL Flexible Server Through Planton
description: An Azure Database for PostgreSQL flexible server Planton deployed (an AzurePostgresqlFlexibleServer, a primary or a read replica, each its own component), read without an Azure login. Covers its Overview with the health line, high availability and the zones serving now, its replicas, Azure Monitor's metrics, the activity log with who caused each entry, what is slow from Query Store and its SQL text, the server's log (followed, grepped, or from its Server logs files), its backups and earliest restore point, its maintenance, restoring to a new server, the acts (restart, Planned or Forced failover, stop, start, an on-demand backup, moving or applying maintenance now), who may look and act, the MCP tools, and what a refusal means. Read when someone asks how an Azure PostgreSQL database is doing, whether it failed over and which zone serves it now, why it is slow to answer and which query costs the most, why sign-ins fail or what a lock wait held up, whether a replica keeps up, who restarted it, how far back it can be restored, when Azure maintains it next, or to restart, fail over, stop, start or back it up.
---

# Working in an Azure PostgreSQL Flexible Server Through Planton

A person asks how an Azure PostgreSQL database is doing, whether it failed over and which zone serves it now, whether a replica keeps up, who restarted it, or how far back it can be restored; or asks to restart, fail over, stop, start or back it up. Planton answers and acts without an Azure login: through `planton azure postgres` on the CLI arm, through the platform's Azure PostgreSQL tools on the platform-tools arm. Each look and act is judged in the environment of the component that deploys the server and written to the organization's Access Log before Azure is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every read and act here obeys.

## Name the server once

A server is named by the AzurePostgresqlFlexibleServer infra component that deploys it. A read replica is its own component, named the same way.

- `<slug> --env <env>`, or `-r AzurePostgresqlFlexibleServer/<slug> --env <env>`.
- The whole `-r <org>/<env>/AzurePostgresqlFlexibleServer/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_azure_postgresql_servers` lists the servers; `get_azure_postgresql_server` takes `org`, `env` and `slug`, and `part` (overview, metrics, events, insights, backups or maintenance); `read_azure_postgresql_sql_text` reads the statements; `read_azure_postgresql_logs` reads the log (`show`, `since`, `until`, `grep`, `server_logs`, `file`, `max_lines` up to 500), a bounded range, never followed.

A component not deployed yet or torn down is said so, and Azure isn't asked. A server without Planton's planton_dev_id tag, or with another component's, is refused until its component is deployed again; one deleted or recreated outside Planton under the same name is said so.

## Look: is it healthy?

```bash
planton azure postgres show quotes-db --env staging
planton azure postgres metrics -r AzurePostgresqlFlexibleServer/quotes-db --env staging --range 1d
planton azure postgres events -r acme/staging/AzurePostgresqlFlexibleServer/quotes-db --range 7d
```

- `show` (the verb `az postgres flexible-server show` uses) answers in Azure's own words, every value as Azure writes it. It opens with the server's health: one verdict Planton's control plane judges, with a title and the sentence Planton writes, which the console, the CLI and `get_azure_postgresql_server` print the same ([how it's judged](#how-the-health-is-judged)). Then its state (Ready, Updating, Restarting, Stopped and the rest), high availability with the zones serving now (after a failover, the former standby's zone, whatever the component declares, and that is not drift), the compute, version and storage, connections against the server's live max_connections, how to connect (the administrator login, never a password), its read replicas with Azure's replication state and their lag, and its newest events.
- **Who caused each event:** one of Planton's acts, named as the act ("Planned failover through Planton", with its Access Log line), a Planton run (the person and the run), Planton's connection with no run, Automatic (Azure on its own: a health event, maintenance, a backup), or the caller Azure names, outside Planton. Azure logs a failover as "Restart PostgreSQL server", the same entry as a restart; only an act made through Planton says which it was, because Planton hands Azure its Access Log line's id as the request's correlation id.
- `metrics` (`--range 1h|6h|12h|1d|7d|30d`, 1h by default) prints Azure Monitor's charts by their own names, grouped as compute and memory, connections, storage and IO, and replication and high availability, from the moment the server was created: a server made again under the same name keeps the earlier one's metrics.
- `events` (`--range 1h|6h|1d|7d|30d`, 1d by default) lists the activity log, newest first, at most 500 entries.

Planton stores no metrics or events: each answer is read live. `-o json` writes the answers whole.

### How the health is judged

Planton judges the server on every read, from Azure's answer, its newest activity log entries and Azure Monitor's last hour, and keeps nothing. Worst first:

1. **Azure's state and what Azure is doing:** provisioning, stopped (with the day Azure starts it again, 7 days after the stop), disabled (failing: Azure refuses the server), dropping, restarting, starting, stopping, failing over, a standby being recreated or set up.
2. **Whether PostgreSQL answers.** "Database Not Answering" means Azure reads it Ready but the server's is-alive reading says no.
3. **A limit it has reached.** These limits are the same for every SQL database Planton judges:
   - storage at or above 90% used;
   - Azure's read-only limit, judged on its own: Azure makes the server read-only at 95% used or under 5 GiB free, so a small server can reach it at 86%. With storage autogrow off, reaching it is failing.
   - CPU at or above 85% for at least 5 minutes.
4. **Where storage is heading:** with autogrow off, storage that fills within 14 days at the last week's pace ("Storage Full in About N Days").
5. **A failover or restart that ended within the last hour.** One Azure made on its own needs attention. One a person made, through Planton or in Azure, reads healthy, with who made it.
6. **Otherwise healthy**, but only when Azure Monitor's readings were read.

What the verdict always does:
- **It never guesses past a failed read.** A reading Azure refused or didn't answer in time hides only what it would prove. Azure's state is still judged, and the server is never called healthy on a check that wasn't made.
- **It carries the shared scale:** failing, needs attention, in progress, healthy, idle or unknown. Failing means it refuses work now: disabled, the database not answering, read-only storage. Stopped is idle.

## What is slow: Query Store

```bash
planton azure postgres insights quotes-db --env staging
planton azure postgres insights quotes-db --env staging --range 24h
planton azure postgres insights quotes-db --env staging --window 2026-12-28T11:30:00Z --sql-text
```

- `insights` reads Query Store as the server's diagnostic setting copies it to Log Analytics. Planton never opens a database connection. With no flag it reads the newest closed window (five minutes by default) and lists the newer windows to pass to `--window`; `--range 1h|6h|24h|7d` sums the windows instead.
- It answers each query by its Query Store id, with its calls, total and mean time, rows, and the database it ran in. A user shows only as its OID: Query Store and Azure's tables name no login, and OID 10 is Azure's own work (a failover's promotion, a backup, its monitoring), folded apart. Then what the queries waited on.
- **The statements are their own act.** Query Store keeps a query's first run with its literal values, so `--sql-text` is Read SQL Text, its own line in the Access Log, naming the window or range read. Without it a query is its numbers alone. On the platform-tools arm, `part=insights` answers `caller_may.read_sql_text`, saying whether `read_azure_postgresql_sql_text` will answer.
- **A switch that's off is said in Azure's words, and Planton never turns it on for you:** `pg_qs.query_capture_mode` set to none, `pg_qs.emit_query_text` off (numbers and ids, no text), or no diagnostic setting sending Query Store to a workspace. Each changes through the component (its `server_parameters`) or a diagnostic setting component.
- Query Store's first window reaches the workspace about 30 minutes after it is turned on, so a new server reads "nothing recorded yet".

## What it logged

```bash
planton azure postgres logs quotes-db --env staging
planton azure postgres logs quotes-db --env staging --since 1h --show errors -f
planton azure postgres logs -r AzurePostgresqlFlexibleServer/quotes-db --env staging --show lock-waits --grep ShareLock --since-time 2026-12-28T11:00:00Z --until 2026-12-28T12:00:00Z
planton azure postgres logs quotes-db --env staging --server-logs
```

`planton azure postgres logs` prints the server's log, word for word, from the Log Analytics workspace its diagnostic setting sends it to (`PostgreSQLLogs`, in either table shape). Planton never opens a database connection.

- Each line is its time, PostgreSQL's own level word (LOG, WARNING, ERROR, FATAL, PANIC), what it says with its session and SQLSTATE (28P01 is a failed password), and the lines PostgreSQL wrote about it under it (an error's STATEMENT, a lock wait's DETAIL). Azure's own work (its `azuresu` sessions) is labelled.
- `--show errors,lock-waits,slow-statements,connections` narrows to kinds of line. `--grep` keeps only the lines whose text or details match a regular expression (RE2; case-sensitive like grep, `(?i)` for any case). `--since`, `--since-time`, `--until` and `--tail` (the newest lines, 500 by default, up to 5,000) set the range. `-o json` writes one object per line.
- **Azure keeps no live tail of the log.** `-f` follows it as Azure takes rows into the workspace and says how far behind they arrive ("Following · about 34 s behind"); a line can arrive late, out of time order, and prints once.
- **A switch that's off is said in Azure's words, never as "no lines", and Planton never turns it on for you:** no diagnostic setting sending the log to a workspace (an AzureMonitorDiagnosticSetting component sends it), or a kind of line the server doesn't write: slow statements need `log_min_duration_statement`, lock waits `log_lock_waits`, connections `log_connections`, each in the component's `server_parameters`.
- `--server-logs` reads the server's Server logs files instead, when `logfiles.download_enable` is on: about 10 minutes behind, read once, never followed. Alone it reads the newest file and lists the others; `--server-logs=<key>` reads another by its key, because every node's file is named for the same hour.
- Only lines since the live server was created are read.

Reading the log is its own permission, Read Logs, because a log holds failed sign-ins and statements with their values.

## Backups, maintenance and restoring

```bash
planton azure postgres backups quotes-db --env staging
planton azure postgres maintenance quotes-db --env staging
```

- `backups` says the earliest restore point (a point-in-time restore reaches any moment from it to now), the retention and geo-redundancy, and plainly what survives deleting the server: nothing, its backups go with it (Azure can restore a deleted server for 5 days, outside Planton). Then its backups newest first in Azure's words (Full, Customer On-Demand), each with who made it: Azure's automatic backup, one made through Planton (with its Access Log line), or one made outside Planton.
- A backup taken through Planton shows at once as being taken, with who asked for it, until Azure lists it.
- A read replica has no backups of its own: its source's are what restore it. A new server reads "Not yet" until its first backup completes.
- `maintenance` says the custom maintenance window or Azure's own, then the maintenance events Azure has planned or run in Azure's words (PlannedMaintenance; Planned, Rescheduled, InProgress, Complete, Canceled), each with the downtime Azure expects and until when it can be moved, and the commands that move the next planned event or apply it now. Times are in UTC. Only a server with a custom window lets an event be moved. The window, retention and geo-redundancy are the component's (`spec.maintenanceWindow`, `spec.backupRetentionDays`, `spec.geoRedundantBackupEnabled`).
- **Restoring makes a new server, never a change to this one.** Write a new AzurePostgresqlFlexibleServer component from the source's spec with a new name and `serverName` (Azure's names are global), `createMode: POINT_IN_TIME_RESTORE`, `sourceServerId` (the source's `server_id` output) and `pointInTimeRestoreTimeInUtc` (RFC 3339, from the earliest restore point to now). Leave out the source's replication role, its databases and its cluster; keep its storage at least as large as the source's live storage. In the console, Restore to a New Server opens the create wizard filled in this way.

On the platform-tools arm, `get_azure_postgresql_server` with `part: backups` returns the same answer whole, and `part: maintenance` its maintenance half.

## Restart, fail over, stop, start, back up, move maintenance

```bash
planton azure postgres restart quotes-db --env staging
planton azure postgres failover quotes-db --env prod --reason "connections stuck after deploy 412"
planton azure postgres failover quotes-db --env staging --forced
planton azure postgres stop quotes-db --env dev
planton azure postgres start quotes-db --env dev
planton azure postgres backup quotes-db --env staging --name before-migration-0042
planton azure postgres reschedule-maintenance quotes-db 8V6R-9DG --env staging --to 2027-01-14T02:00:00Z
planton azure postgres apply-maintenance-now quotes-db 8V6R-9DG --env staging
```

- `restart` restarts PostgreSQL; every connection drops until it is back, usually within two minutes. `failover` makes a highly available server's standby the primary, in the standby's zone, and Azure recreates a standby: Planned by default (Azure waits for the standby to catch up, so nothing written is lost), `--forced` at once, as Azure would if the primary failed. Azure refuses a failover with no standby (high availability off, a read replica) or while the standby isn't healthy.
- `stop` stops the server: its compute isn't billed, storage and backups go on, and Azure starts it again by itself after 7 days. `start` starts it sooner. A stop isn't drift.
- `backup` takes an on-demand backup, named with `--name` or after the server and the minute in UTC. Azure keeps at most 7, and a Burstable server or a read replica takes none; Azure says so in its words.
- `reschedule-maintenance <event> --to <time>` moves a planned event (by the id `maintenance` lists, after the server) to a later start, no later than its deferral deadline; `apply-maintenance-now <event>` has Azure start it within minutes.
- None changes what the server declares.
- Each asks first; `--yes` is that yes ahead of time, and without a terminal the CLI refuses and prints the command with `--yes`. A protected environment asks why: the CLI prints your command with `--reason` added.
- Each is a line in the organization's Access Log before Azure is asked, and Azure keeps the act under that line's id as its correlation id, so the server's Events name the act. The command returns once Azure accepted it, with the line and the correlation id, and points at the read that follows it. Azure refusing an act in the server's state now is said in Azure's words. Azure accepts a maintenance act first and settles it afterwards, so one it can't carry out (an event it no longer holds) shows as Failed in the server's Events, under the act.
- There is no MCP tool for these: an agent runs them through the CLI, only in an environment that isn't protected.

## Who may look and act

- Azure PostgreSQL Viewer, a Developer or Infrastructure Admin seat in the component's environment, or a role that reads everything there (the Owner, the Auditor, the Release Approver).
- Read SQL Text and Read Logs: Azure PostgreSQL Viewer, a Developer seat or the Owner; an organization-wide grant reaches a protected environment. The Infrastructure Admin, the Auditor and the Release Approver see the numbers only, and the Logs tab tells them who holds Read Logs.
- Restarting, failing over, stopping, starting, backing up and moving or applying maintenance is Operate: Azure PostgreSQL Operator, a Developer seat or the Owner in the component's environment; an organization-wide grant stops at a protected environment, where only a grant made there acts. The Infrastructure Admin, the Auditor and the Release Approver don't act.
- A coding agent looks wherever its person may, and reads SQL text and logs and acts only in an environment that isn't protected. The size, storage, version, high availability, parameters, backups setup, maintenance window and replicas change through the component.
- A replica's own state shows on its primary's page only where you may also look in the replica's environment.
- Every look and act is a line in the organization's Access Log.

## Who did what: the Access Log

```bash
planton azure postgres access-log quotes-db --env staging --act operate --since 168h
planton azure postgres access-log -r AzurePostgresqlFlexibleServer/quotes-db --env staging --person arjun@acme.example
planton azure postgres access-log --env prod --act read-sql-text --since 2026-12-01
```

Planton writes each look, SQL text read, log read and act as an Access Log line before Azure is asked, and an act whose line can't be written doesn't happen. Refusals are lines too. Each line says who acted and with which agent, the act (Restart, Planned or Forced Failover, Stop, Start, Take Backup, Reschedule Maintenance or Apply Maintenance Now for an Operate), the server and its resource group, when, how it ended, and for an act the reason given and the correlation id Azure's activity log keeps it under (a backup also its name). A Read SQL Text line names the Query Store window or range read, and a Read Logs line the log, the kinds of line, the range and the search, never a statement or a line.

`planton azure postgres access-log` lists the lines, newest first. It narrows by server (its slug with `--env`, or `-r`, as every `planton azure postgres` verb names it, or nothing for every server), act (`--act look|read-sql-text|read-logs|operate`), person (`--person`), environment (`--env`) and time (`--since`, `--until`: a duration such as `24h` or a date). The tool is `list_azure_postgresql_access_entries`.

Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own, and the answer says so. In the console, every runtime's lines are under Infrastructure, Access Log, and the server page's header has **Access Log**, narrowed to that server.

This is the answer to "who restarted it?": Azure's activity log names only the identity Planton acts as, and logs a failover as "Restart PostgreSQL server", the same entry as a restart. Because Planton hands Azure the line's id as the correlation id, the server's Events name the act exactly and who made it ("Planned failover through Planton by Arjun Mehta", or "by Arjun Mehta (via Claude Code)"), and the line also says why. An entry made outside Planton names the identity Azure saw; Planton can't say more.

## When Azure refuses

"Azure refused … Microsoft.DBforPostgreSQL/flexibleServers/read" (or `Microsoft.Insights/Metrics/Read`, the activity log's read, `Microsoft.Insights/DiagnosticSettings/Read` `Microsoft.Insights/logs/*/read` for Query Store and the log, `Microsoft.DBforPostgreSQL/flexibleServers/logFiles/read` for the Server logs files, `backups/read` and `maintenanceEvents/GetMaintenanceEvent/read` for backups and maintenance, or `restart/action`, `stop/action`, `start/action`, `backups/write`, `maintenanceEvents/reschedule/action` and `maintenanceEvents/applyNow/action` for the acts; a failover is `restart/action`) means the connection's grant lacks Azure PostgreSQL Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Azure refused on its own (the replicas, the configuration that holds max_connections, the backups, the maintenance events) is named while the rest still reads. A resource provider the subscription hasn't registered (Microsoft.DBforPostgreSQL) is named, with `az provider register`; the subscription's owner registers it once. Azure throttling the subscription's reads is said; ask again shortly.
