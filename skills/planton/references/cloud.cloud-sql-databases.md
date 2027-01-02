---
title: Working in a Cloud SQL Instance Through Planton
description: A Cloud SQL instance Planton deployed (a GcpCloudSql, a primary or a read replica, each its own component), read without a Google Cloud login. Covers its status, metrics and operations with who started each, what is slow (Query insights: the load and what it is, the normalized queries, databases, users, tags and client addresses), its logs (each error with its statement, restarts and failovers placed), backups, maintenance and restoring to a new instance, restarting, failing over and backing up as recorded acts, who did what (the Access Log), who may look, read logs or act, the MCP tools, and what a refusal means. Read when someone asks how a Cloud SQL database is doing, whether it failed over, who restarted it, what is slow, which query holds the lock, which app sends the load, what the database logged, whether and to when it can be restored, or to restart, fail over or back it up.
---

# Working in a Cloud SQL Instance Through Planton

A person asks how a Cloud SQL database is doing, whether it failed over and which zone serves it now, who restarted it, or what is slow. Planton answers without a Google Cloud login: through `planton gcp cloudsql` on the CLI arm, through the platform's Cloud SQL tools on the platform-tools arm. Each look is judged in the environment of the component that deploys the instance and written to the organization's Access Log before Google is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every read here obeys.

## Name the instance once

An instance is named by the GcpCloudSql infra component that deploys it. A read replica is its own GcpCloudSql component, named the same way.

- `<slug> --env <env>`, or `-r GcpCloudSql/<slug> --env <env>`.
- The whole `-r <org>/<env>/GcpCloudSql/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_gcp_cloud_sql_instances` lists the instances; `get_gcp_cloud_sql_instance` takes `org`, `env` and `slug`, and `part`.

A component not deployed yet or torn down is said so, and Google isn't asked. An instance without Planton's planton_dev_id label is refused until its component is deployed again; one deleted or recreated outside Planton is said so.

## Look: is it healthy?

```bash
planton gcp cloudsql status booking-db --env staging
planton gcp cloudsql metrics -r GcpCloudSql/booking-db --env staging --range 1d
planton gcp cloudsql operations -r acme/staging/GcpCloudSql/booking-db
```

- `status` opens with the instance's health: one verdict Planton's control plane judges, in Cloud SQL's words, with a title and the sentence Planton writes. The console, the CLI and `get_gcp_cloud_sql_instance` print that same verdict ([how it's judged](#how-the-health-is-judged)). Then its state (RUNNABLE reads Running; a stopped instance is RUNNABLE with activation policy NEVER), whether it is highly available and which zone serves it now (after a failover, the former standby's zone, whatever the component declares), the engine and version, edition, machine with its vCPUs and memory, the connection limit and where it comes from (the max_connections flag, Cloud SQL's default for the machine, or unknown), how to connect, its databases and users by name (never a password), its read replicas with their replay lag, and its newest operations.
- **Who started each operation:** a Planton run (the person and the run, the instance's or a replica's, database's or user's component that names it), Planton's connection with no run, Automatic (Cloud SQL on its own), or the account Google names, outside Planton.
- `metrics` (`--range 1h|6h|12h|1d|7d|30d`, 1h by default) prints Cloud Monitoring's charts, grouped as System insights groups them, from the moment the instance was created: a reused name carries an earlier instance's history.
- `operations` pages through every operation, newest first.

Planton stores no metrics: each answer is read live.

### How the health is judged

Planton judges the instance on every read, from Cloud SQL's record, its operations and Cloud Monitoring's last hour, and keeps nothing. In order:

1. **A state that means it isn't serving:** creating, suspended (with Google's reason), failed, stopped, restarting, failing over, in maintenance.
2. **The disk:** full (from Cloud Monitoring's reading: the disk used has reached its quota, so Cloud SQL isn't taking writes), or at or above 90% of its quota used.
3. **CPU** at or above 85% of the reserved vCPUs for at least 5 minutes.
4. **On PostgreSQL, lock waits:** a session waiting on a lock in each of the last 5 minutes.
5. **The fill forecast:** a disk that fills within 14 days at the last week's pace ("Disk Filling Up", with the date).
6. **A highly available instance's standby out of sync.**
7. **Not judged** when CPU, disk or (on PostgreSQL) lock waits couldn't be read, with the reason, never healthy.
8. **A failover that ended within the last hour**, with the zone it now serves from and who started it. Otherwise healthy.

The disk, CPU and fill-forecast limits are the same for every SQL database Planton judges; lock waits are Cloud SQL's own.

What that means in practice:
- **A failover Cloud SQL made on its own needs attention,** and it's told even when a metric couldn't be read. One a person made, through Planton or in Google Cloud, reads healthy with who made it, and never stands in for "not judged".
- **A stopped instance is idle.** Its component declares it stopped, so that's never failing.
- **A read that failed is said.** If Cloud Monitoring refused or didn't answer in time, a running instance reads "not judged" with the reason, never healthy (unless Cloud SQL failed it over on its own, which is told first).
- **Every verdict carries the shared scale:** failing, needs attention, in progress, healthy, idle or unknown. The words are Cloud SQL's; the scale is what every Planton health judgment shares.

## What is slow: Query insights

```bash
planton gcp cloudsql insights booking-db --env staging
planton gcp cloudsql insights -r GcpCloudSql/booking-db --env staging --range 1d --by tags
planton gcp cloudsql insights booking-db --env staging --database bookings --user app
```

- `insights` (`--range 1h|6h|1d|7d|30d`, 1h by default) reads Query insights from Cloud Monitoring, its only public source: the database load at its peak against the vCPUs, what the load is (CPU and CPU wait, lock wait, IO wait), what the lock wait waited on (heavyweight locks such as a row another transaction holds, lightweight locks, buffer pins), then one table.
- `--by queries` (the default) ranks the queries by their share of the load, with Cloud SQL's columns: average execution time, times called, average rows returned, and lock wait. `--by databases|users|tags|clients` shows the load by database, by database user, by application tag (sqlcommenter's action and controller; untagged queries are one row), or by client address.
- **Queries are normalized:** values are replaced by `$1`, `$2` (or `?` on MySQL), as Query insights keeps them. Nothing here shows a value from the data, so it is a look like the charts.
- `--database` and `--user` narrow every number to one database or one user. A name that ran nothing in the range answers empty and names the ones that did.
- Enterprise keeps 7 days; 30 days is Enterprise Plus's, and asked of an Enterprise instance it is refused with the command to read 7 days.
- **Every session reads [local]** on an instance reached only through Cloud SQL's connectors, so client addresses tell no callers apart there; tags do.
- Query insights off is said, with the component field that turns it on: `spec.insightsConfig.queryInsightsEnabled: true` (with `recordApplicationTags` and `recordClientAddress` for the tags and addresses). It costs nothing.
- **What stays in Google Cloud:** a query's plans, and on Enterprise Plus its wait events, index advice and 30-day plans, have no public read. SQL Server's Query insights writes no published metrics, so Planton says so and points at Google Cloud's console.

On the platform-tools arm, `get_gcp_cloud_sql_instance` with `part: insights` returns the same answer whole (`range`, and `database` and `user` to narrow), with a one-line summary of what the load was spent on and the query that led it.

## What it logged: Read Logs

```bash
planton gcp cloudsql logs booking-db --env staging
planton gcp cloudsql logs booking-db --env staging --since 1h --show errors -f
planton gcp cloudsql logs -r GcpCloudSql/booking-db --env staging --show slow --since 6h
planton gcp cloudsql logs shop-db --env staging --type mysql-slow.log
```

- `logs` prints one of the instance's logs from Cloud Logging, word for word: the time, the engine's own level word (PostgreSQL's ERROR, FATAL, PANIC; Google files FATAL as ALERT and PANIC as EMERGENCY), what the line says with the session's database and user, and the lines PostgreSQL wrote about it (an error's `STATEMENT`, a lock wait's `DETAIL`) joined under it. Without `-f` it prints the newest lines (500 unless `--tail` says) and ends; with `-f` it follows.
- `--type` names the log by Cloud Logging's name (`postgres.log`, `mysql.err`, `mysql-slow.log`, `mysql-general.log`, `sqlserver.err`); without it, the engine's server log. `--show errors,lock-waits,slow,server` narrows to kinds of line, each with its details; `--grep` matches a line or any of its details (RE2).
- A restart, a failover or maintenance prints where it happened, with who started it (a Planton run, someone outside Planton, Cloud SQL on its own) and, for a failover, the zone it left the instance in. The server's lines it explains are labelled with it, so a failover's `PANIC: could not open file "global/pg_control"` reads as the failover, not a dying disk. Cloud SQL's own work (a backup, signed in as `cloudsqladmin`) is labelled too.
- A kind of line the instance doesn't write is said, naming the flag: no slow statements without `log_min_duration_statement`, no lock waits without `log_lock_waits`, no MySQL slow or general log without `slow_query_log` or `general_log` and `log_output=FILE`. Those flags are set on the component (a change the person approves), never through the view.
- Only lines since the live instance was created are read: Cloud Logging keeps a deleted instance's lines under its name.

On the platform-tools arm, `read_gcp_cloud_sql_logs` returns a bounded read (at most 1000 lines, never a live stream) with the same `type`, `show`, `since`, `until` and `grep`, each detail indented under its line and each operation as an Operation line.

## Backups, maintenance and restoring

```bash
planton gcp cloudsql backups booking-db --env staging
planton gcp cloudsql maintenance booking-db --env staging
```

- `backups` says how far back a point-in-time restore reaches (any second in the window, a few minutes behind now), how automated backups are set up (daily start, how many kept, where), and plainly what survives deleting the instance (nothing, unless it keeps its backups or takes a final backup). Then its backups newest first in Cloud SQL's words, failed, skipped and overdue ones too, each with who made it: Cloud SQL's daily backup, one made through Planton (with who asked for it and its Access Log line), or one made outside Planton.
- A read replica has no backups of its own: its primary's are what restore it.
- `maintenance` says the weekly window and release track, what Google has scheduled, the maintenance version and the newer ones, and the spans Google may not maintain it. The window and deny periods are the component's (`spec.maintenanceWindow`, `spec.denyMaintenancePeriod`); rescheduling one scheduled maintenance is done in Google Cloud.
- **Restoring makes a new instance, never a change to this one.** Write a new GcpCloudSql component from the source's spec with a new `instanceName` and one restore source: `spec.clone` with `sourceInstanceName` (the source's `instance_name` output) and `pointInTime` (RFC 3339, inside the window) for a moment, or `spec.restoreBackupContext` with `backupRunId` (a backup's id from `backups`) and `instanceId` (the source's `instance_name`) for a backup. Leave out the source's replica and read-pool fields and any restore source it carries; keep its disk at least as large as the source's. A name Cloud SQL deleted holds for about a week. Never set a restore source on an existing instance: adding one there runs a restore over it.

On the platform-tools arm, `get_gcp_cloud_sql_instance` with `part: backups` (or `maintenance`) returns the same answer whole.

## Restart, fail over, back up

```bash
planton gcp cloudsql restart booking-db --env staging
planton gcp cloudsql failover booking-db --env prod --reason "Zone us-central1-a degraded"
planton gcp cloudsql backup booking-db --env staging --description "before migration 0042"
```

- `restart` restarts the database server; every connection drops until it is back, usually within a minute or two. `failover` makes a highly available instance's standby the primary, in the standby's zone; it has no standby on a zonal instance or a replica, and waits for the standby to be ready. `backup` takes an on-demand backup (not on a replica). None changes what the instance declares.
- Each asks first; `--yes` is that yes ahead of time, and without a terminal the CLI refuses and prints the command with `--yes`. A protected environment asks why: the CLI prints your command with `--reason` added.
- Each is a line in the organization's Access Log before Google is asked, and the instance's operations (and its backups) name it as done through Planton. An act made through Planton (a restart, a failover, a backup) names who made it, or the coding agent that acted for them, to anyone who may look at the instance; why they did it stays on its Access Log line. Cloud SQL refusing an act in the instance's state now (another operation running) is said in Cloud SQL's words.
- There is no MCP tool for these: an agent runs them through the CLI.

## Who may look, read logs and act

- GCP Cloud SQL Observer, a Developer or Infrastructure Admin seat in the component's environment, or a role that reads everything there (the Owner, the Auditor, the Release Approver).
- A log holds failed and slow statements with their values, so reading it is its own permission, Read Logs: GCP Cloud SQL Observer, a Developer seat or the Owner in the component's environment; an organization-wide grant reaches production. The Infrastructure Admin, the Auditor and the Release Approver look only.
- Restarting, failing over and backing up is Operate: GCP Cloud SQL Operator, a Developer seat or the Owner in the component's environment; an organization-wide grant stops at a protected environment, where only a grant made there acts. The Infrastructure Admin, the Auditor and the Release Approver don't act.
- A coding agent looks wherever its person may, and reads logs and acts only in an environment that isn't protected. The machine, flags, backups setup, windows and replicas change through the component.
- A replica's own state shows on its primary's page only where you may also look in the replica's environment.
- Every look, log read and act is a line in the organization's Access Log ([below](#who-did-what-the-access-log)).

## Who did what: the Access Log

```bash
planton gcp cloudsql access-log booking-db --env staging --act operate --since 168h
planton gcp cloudsql access-log -r GcpCloudSql/booking-db --env staging --person sarah@acme.example
planton gcp cloudsql access-log --env prod --act read-logs --since 2026-12-01
```

Planton writes each look, log read and act as an Access Log line before Google is asked, and an act whose line can't be written doesn't happen. Refusals are lines too. Each line says who acted and with which agent, the act (Restart, Failover or Create Backup for an Operate), the instance and its project, when, how it ended, and for an act the reason given and Google's operation name (a backup also its run id). A Read Logs line names the log, the kinds of line, the range and the search, never a line.

`planton gcp cloudsql access-log` lists the Cloud SQL lines, newest first. It narrows by instance (its slug with `--env`, or `-r`, as every `planton gcp cloudsql` verb names it, or nothing for every instance), act (`--act look|read-logs|operate`), person (`--person`), environment (`--env`) and time (`--since`, `--until`: a duration such as `24h` or a date). The tool is `list_gcp_cloud_sql_access_entries`.

Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own, and the answer says so. In the console, every runtime's lines are under Infrastructure, Access Log, and the instance page's header has **Access Log**, narrowed to that instance.

This is the answer to "who restarted it?": Cloud SQL's operations name only the account Planton reads as, so an act through Planton reads "Restarted through Planton" with who made it ("by Sarah Chen", or "by Sarah Chen (via Claude Code)") and its Access Log line, and the line also says why. An operation started outside Planton names the Google account that started it; Planton can't say more.

## When Google refuses

"Google refused … cloudsql.instances.get" (or `monitoring.timeSeries.list`, `logging.logEntries.list` for logs, `cloudsql.backupRuns.list` for backups, `cloudsql.instances.restart`, `cloudsql.instances.failover` or `cloudsql.backupRuns.create` for the acts) means the connection's grant lacks Cloud SQL Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Google refused on its own (the databases, the users) is named while the rest still reads. An API turned off in the connection's project is named, with the command that turns it on. Google throttling the project's reads is said; ask again shortly.
