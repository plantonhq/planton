---
title: Working in a Cloud SQL Instance Through Planton
description: A Cloud SQL instance Planton deployed (a GcpCloudSql, a primary or a read replica, each its own component), read without a Google Cloud login. Covers its status, metrics and operations with who started each, what is slow (Query insights: the load and what it is, the normalized queries, databases, users, tags and client addresses), the Access Log, who may look, the MCP tools, and what a refusal means. Read when someone asks how a Cloud SQL database is doing, whether it failed over, who restarted it, what is slow, which query holds the lock, or which app sends the load.
---

# Working in a Cloud SQL Instance Through Planton

A person asks how a Cloud SQL database is doing, whether it failed over and which zone serves it now, who restarted it, or what is slow. Planton answers without a Google Cloud login: through `planton cloudsql` on the CLI arm, through the platform's Cloud SQL tools on the platform-tools arm. Each look is judged in the environment of the component that deploys the instance and written to the organization's Access Log before Google is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every read here obeys.

## Name the instance once

An instance is named by the GcpCloudSql infra component that deploys it. A read replica is its own GcpCloudSql component, named the same way.

- `<slug> --env <env>`, or `-r GcpCloudSql/<slug> --env <env>`.
- The whole `-r <org>/<env>/GcpCloudSql/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_cloud_sql_instances` lists the instances; `get_cloud_sql_instance` takes `org`, `env` and `slug`, and `part`.

A component not deployed yet or torn down is said so, and Google isn't asked. An instance without Planton's planton_dev_id label is refused until its component is deployed again; one deleted or recreated outside Planton is said so.

## Look: is it healthy?

```bash
planton cloudsql status booking-db --env staging
planton cloudsql metrics -r GcpCloudSql/booking-db --env staging --range 1d
planton cloudsql operations -r acme/staging/GcpCloudSql/booking-db
```

- `status` answers in Cloud SQL's own words: its state (RUNNABLE reads Running; a stopped instance is RUNNABLE with activation policy NEVER), the one thing that matters now with the figure that proves it (CPU saturated, disk nearly full, restarting, in maintenance, the standby not ready, or a failover in the last hour with who started it), whether it is highly available and which zone serves it now (after a failover, the former standby's zone, whatever the component declares), the engine and version, edition, machine with its vCPUs and memory, the connection limit and where it comes from (the max_connections flag, Cloud SQL's default for the machine, or unknown), how to connect, its databases and users by name (never a password), its read replicas with their replay lag, and its newest operations.
- **Who started each operation:** a Planton run (the person and the run, the instance's or a replica's, database's or user's component that names it), Planton's connection with no run, Automatic (Cloud SQL on its own), or the account Google names, outside Planton.
- `metrics` (`--range 1h|6h|12h|1d|7d|30d`, 1h by default) prints Cloud Monitoring's charts, grouped as System insights groups them, from the moment the instance was created: a reused name carries an earlier instance's history.
- `operations` pages through every operation, newest first.

Planton stores no metrics: each answer is read live.

## What is slow: Query insights

```bash
planton cloudsql insights booking-db --env staging
planton cloudsql insights -r GcpCloudSql/booking-db --env staging --range 1d --by tags
planton cloudsql insights booking-db --env staging --database bookings --user app
```

- `insights` (`--range 1h|6h|1d|7d|30d`, 1h by default) reads Query insights from Cloud Monitoring, its only public source: the database load at its peak against the vCPUs, what the load is (CPU and CPU wait, lock wait, IO wait), what the lock wait waited on (heavyweight locks such as a row another transaction holds, lightweight locks, buffer pins), then one table.
- `--by queries` (the default) ranks the queries by their share of the load, with Cloud SQL's columns: average execution time, times called, average rows returned, and lock wait. `--by databases|users|tags|clients` shows the load by database, by database user, by application tag (sqlcommenter's action and controller; untagged queries are one row), or by client address.
- **Queries are normalized:** values are replaced by `$1`, `$2` (or `?` on MySQL), as Query insights keeps them. Nothing here shows a value from the data, so it is a look like the charts.
- `--database` and `--user` narrow every number to one database or one user. A name that ran nothing in the range answers empty and names the ones that did.
- Enterprise keeps 7 days; 30 days is Enterprise Plus's, and asked of an Enterprise instance it is refused with the command to read 7 days.
- **Every session reads [local]** on an instance reached only through Cloud SQL's connectors, so client addresses tell no callers apart there; tags do.
- Query insights off is said, with the component field that turns it on: `spec.insightsConfig.queryInsightsEnabled: true` (with `recordApplicationTags` and `recordClientAddress` for the tags and addresses). It costs nothing.
- **What stays in Google Cloud:** a query's plans, and on Enterprise Plus its wait events, index advice and 30-day plans, have no public read. SQL Server's Query insights writes no published metrics, so Planton says so and points at Google Cloud's console.

On the platform-tools arm, `get_cloud_sql_instance` with `part: insights` returns the same answer whole (`range`, and `database` and `user` to narrow), with a one-line summary of what the load was spent on and the query that led it.

## Who may look

- Cloud SQL Observer, a Developer or Infrastructure Admin seat in the component's environment, or a role that reads everything there (the Owner, the Auditor, the Release Approver).
- A coding agent looks wherever its person may, and only looks: restarts, failovers, backups, the machine, flags and replicas change through the component.
- A replica's own state shows on its primary's page only where you may also look in the replica's environment.
- Every look is a line in the organization's Access Log.

## When Google refuses

"Google refused … cloudsql.instances.get" (or `monitoring.timeSeries.list`) means the connection's grant lacks Cloud SQL Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Google refused on its own (the databases, the users) is named while the rest still reads. An API turned off in the connection's project is named, with the command that turns it on. Google throttling the project's reads is said; ask again shortly.
