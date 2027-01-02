---
title: "Azure Database for PostgreSQL"
description: "Work with the Azure PostgreSQL flexible servers Planton deployed: health, Query Store, logs, backups, restart, failover, restore, and a record of every act"
icon: azure
order: 26
tags:
  - Cloud Ops
  - Azure
  - PostgreSQL
  - Access Log
---

# Azure Database for PostgreSQL

From Planton, instead of the Azure portal, your team works with the Azure Database for PostgreSQL flexible servers Planton deployed. Nobody needs an Azure login. Each person and each coding agent sees and does only what their role allows in the server's environment. Every look at a server, every read of SQL text or logs, and every act (a restart, a failover, a backup) is written down before Azure is asked. The console and the `planton azure postgres` commands do the same things, and Planton Desktop opens the same server pages.

Planton never connects to a database and never reads a password. It reads what Azure says about the server, and acts as the portal's buttons do.

```mermaid
flowchart LR
  P[You or your coding agent] -->|look, read or act| PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner]
  R -->|Azure's API| S[Your server in Azure]
```

The [runner](/docs/runner) makes each call to Azure's API.

## Open a Server

**Open in Azure PostgreSQL** is in the **More** menu of the AzurePostgresqlFlexibleServer infra component that deploys the server. If your role doesn't let you open it, it stays there, locked, with the reason. A read replica is its own component and opens the same way. Its page says whose replica it is and links the source.

Planton reads and acts through the server's [Azure connection](/docs/connections/keyless-cloud-connections#azure). A connection's grant is what Planton may do through it: the kinds it may deploy, and Planton's own uses, each a named set of Azure permissions for one thing Planton does itself ([What Planton May Deploy](/docs/connections/cloud-providers#what-planton-may-deploy)). This page needs the **Azure PostgreSQL Operations** use. It is one of **Planton's Own Uses**, and a grant of **Everything Planton Can Deploy** includes it. [What Planton Can Do in Azure](#what-planton-can-do-in-azure) lists its Azure actions.

The header leads with the server's name in Azure. Under it: Azure's state word for word, high availability and its state (or "Read replica of" its source), and the zones Azure reports serving now. Then "Azure Database for PostgreSQL flexible server", the resource group, and the component that manages the server. The header's buttons:

- **Access Log** and **Access**
- The acts: **Restart**, **Fail Over**, **Take Backup**, and **Start** while the server is stopped
- **Azure Portal**, which opens the same server in the portal
- **More**: **Stop**, **Restore to a New Server**, **Open Component**, **Copy Link** and **Copy Server ID**

The tabs are **Overview**, **Monitoring**, **Events**, **Query Store**, **Logs** and **Backups & Maintenance**.

<!-- SCREENSHOT: An Azure PostgreSQL server's Overview
  Page: /{org}/azure/postgresql/server/{env}/{slug}
  Action: Open a highly available server that failed over in the last hour
  Focus: The header's state, high availability and zones, the health line naming the failover, the four charts with the failover marked
  Alt: An Azure PostgreSQL flexible server in Planton: Ready, highly available, the zones serving now, a line saying it failed over and to which zone, and charts of CPU, connections, memory and storage with the failover marked
-->

From the terminal, name a server by its component's slug, or by the component's full path with `-r`. If you leave out `--env` and the component lives in one environment, Planton uses it. If it lives in several, Planton asks you to choose; a script or a coding agent is refused with the command to run with `--env`.

```bash
planton azure postgres show orders-db --env staging
planton azure postgres show -r acme/staging/AzurePostgresqlFlexibleServer/orders-db
```

## Is It Healthy?

**Overview** leads with the server's health, with the figure that proves it. Planton judges it in one place, so the page, `planton azure postgres show` and an agent asking through MCP read the same words. Worst first:

1. Azure's state and what Azure is doing to it: being provisioned or dropped, disabled (which reads as failing), a restart or failover under way, a standby being recreated while the server still serves, or a stopped server with the day Azure starts it again (7 days after the stop).
2. The database not answering: Azure Monitor's **Database Is Alive** metric says no while Azure reads the server Ready.
3. A limit it has reached: storage at or above 90% used, or CPU at or above 85% for at least 5 minutes. Azure's read-only limit is judged on its own: Azure makes a server read-only at 95% used or under 5 GiB free, so a small server can reach it at 86%. With storage autogrow off, reaching it reads as failing.
4. Storage that fills within 14 days at the last week's pace, when autogrow is off.
5. A failover or restart that ended in the last hour. One Azure made on its own is flagged for a look; one a person made reads as fine, with who made it.

The limits are the same for every SQL database Planton judges. When Azure Monitor can't be read, the line says so and why, and the server is never called healthy on a check that wasn't made. When all is well, it says nothing.

Four charts follow on one time axis: CPU, connections against the server's `max_connections`, memory, and storage. A read replica charts its replication lag in place of connections. They cover the last hour, or the time since the server was created when that is shorter, and mark every restart and failover.

Below them:

- **Essentials**, in the portal's words: the endpoint and port, the administrator login (never a password), the configuration, the version with the minor version Azure runs, high availability with the zones serving now, storage, public network access, when Azure created it, and the `psql` line Azure's Connect page writes, ready to copy. After a failover, the zones serving move. Planton doesn't count that as drift, even when they differ from what the component declares.
- **Replicas:** each read replica with Azure's replication state and its lag.
- **The newest events,** with who caused each.

**Monitoring** reads one range at a time, from the last hour to the last 30 days, and no chart starts before the server was created. It opens with the range's peaks: CPU, connections, memory, storage, and the minutes the database didn't answer. Then come Azure Monitor's charts, grouped by the question they answer: **Compute and Memory**, **Connections**, **Storage and IO**, and, where it applies, **Replication and HA**. Planton reads Azure Monitor live and stores none of it. **Azure Portal** opens the metrics this page doesn't chart.

```bash
planton azure postgres metrics orders-db --env staging --range 7d
```

## What Azure Did, and Who Caused It

**Events** is the server's activity log, newest first, from the last hour to the last 30 days; it opens on the last day. Azure writes one entry per step of an operation, so Planton shows each operation once, with how it ended and who caused it:

- **Through Planton:** a deploy, with the person and the run behind it, or an act someone made in Planton, named as the act, with its Access Log line.
- **Outside Planton:** anyone else, named as Azure names the caller.
- **Automatic:** Azure on its own, such as a health event, maintenance or a backup.

The filter above the list names that last cause **Azure**: **All**, **Through Planton**, **Outside Planton** or **Azure**. Azure logs a failover as "Restart PostgreSQL server", the same entry as a restart. An act made through Planton reads as what it was ("Planned Failover"). Planton gives Azure the act's Access Log line id as the request's correlation id.

```bash
planton azure postgres events orders-db --env staging --range 7d
```

## What Is Slow: Query Store

**Query Store** ranks the server's queries by the time they spent: each with its share of that time, its calls, mean time and rows, and the database it ran in. It reads Azure's Query Store from the Log Analytics workspace the server's diagnostic setting sends it to, so nothing connects to the database. Query Store records in windows of a few minutes (`pg_qs.interval_length_minutes`), and the tab opens on the newest window the workspace holds. Pick an older window, or a range from **Last Hour** to **Last 7 Days**. Azure's own work (a failover's promotion, backups, its monitoring) is grouped into one row. Below the queries, the tab shows what they waited on.

Each query is listed by its number, not its text. Azure keeps each query's first run with its literal values, so seeing it takes its own permission, Read SQL Text. **Show SQL Text** reads it, and each read is its own line in the Access Log. The tab reads no text until you press it.

When there is nothing to rank, the tab says why. Query Store is off by default in Azure; when it is, the tab offers **Change in Component**, because turning it on takes one server parameter. Waits take a second one:

```yaml
spec:
  serverParameters:
    pg_qs.query_capture_mode: top
    pgms_wait_sampling.query_capture_mode: all
```

When no diagnostic setting sends Query Store to a workspace, **Add a Diagnostic Setting** opens Planton's create wizard for an AzureMonitorDiagnosticSetting infra component, already pointed at this server. The setting is then deployed through Planton like any component. Planton never turns on Query Store or a diagnostic setting for you.

```bash
planton azure postgres insights orders-db --env staging --range 24h
planton azure postgres insights orders-db --env staging --sql-text
```

## Logs

**Logs** reads the server's PostgreSQL log from the workspace its diagnostic setting sends it to. Each line is a row in PostgreSQL's own words: the level, the session and what it says. Under it come the lines PostgreSQL wrote about it, such as an error's statement or a lock wait's detail. Azure keeps no live tail, so when the tab follows new lines it says how far behind they arrive ("Following · about 34 s behind").

- **Range** picks the newest lines, a range from the last hour to the last 7 days, or everything since the server was created.
- **Show** narrows to **Errors**, **Lock Waits**, **Slow Statements** (named for the server's threshold when it has one, such as **Statements Over 300 ms**) or **Connections**.
- **From** reads the workspace or, when the server keeps them, its **Server Logs Files**. Those run about 10 minutes behind and are read once, not followed.

Entries from Azure's activity log (a restart, a failover or a backup, with who caused it) appear among the lines at the moment they happened.

When the server's log goes to no workspace, the tab says so and offers **Add a Diagnostic Setting** and, when the server keeps them, **Read Server Logs Files**. A log holds failed sign-ins and statements with their values, so reading it takes its own permission, Read Logs, and every read is a line in the Access Log.

```bash
planton azure postgres logs orders-db --env staging --since 1h --show errors -f
planton azure postgres logs orders-db --env staging --show lock-waits --grep ShareLock --since 6h
planton azure postgres logs orders-db --env staging --server-logs
```

## Backups and Maintenance

**Backups & Maintenance** leads with the earliest moment you can restore to, with **Restore to a New Server**. Then:

- **Backup Settings** and **Maintenance:** the retention, geo-redundant backup and maintenance window the component declares, each with **Change in the Component**. A change made in the component isn't undone by the next deploy.
- **Backups:** newest first, each with **Who** made it (**Automatic**, **Through Planton** with its Access Log line, or **Outside Planton**), when it **Completed**, and until when Azure keeps it (**Kept Until**). Each backup's menu restores to a new server at its moment. **Take Backup** is in the page's header.
- **Maintenance Events:** Azure's type and **Status**, **When** each runs, the **Downtime** Azure expects, and how late it can still move (**Can Move As Late As**). A planned event has **Reschedule** and **Apply Now**.

A read replica has no backups of its own. The tab says so and links its source.

```bash
planton azure postgres backups orders-db --env staging
planton azure postgres maintenance orders-db --env staging
```

## Restore to a New Server

A restore never changes the server you restore from. **Restore to a New Server** asks one question: the **Latest Restore Point**, or **A Moment You Pick** between the earliest restore point and now. **Open in New Component** then opens Planton's create wizard, filled in from this server:

- the name `orders-db-restored`, suggested (Azure's server names are global, so a name in use anywhere is refused)
- the same connection
- storage at least as large as the server has now, since Azure lands a restore only on as much storage as the source had
- its source: this server, at that moment

Azure restores the data, the databases and the users. The new component applies its own firewall rules and parameters when it deploys. A read replica restores from its source.

Restoring creates a new infra component, so it needs the permission to create an infra component in that environment. From the terminal, start from the source component's manifest:

```bash
planton get AzurePostgresqlFlexibleServer orders-db --env staging -o yaml > orders-db-restored.yaml
```

In the file, set `metadata.name` to the new name, and delete `metadata.id`, `metadata.slug` and `status`, so the file makes a new component instead of changing the source. In `spec`, delete `databases` (Azure restores them), `cluster` and `replicationRole`, keep the storage at least as large as the server has now, and set these keys:

```yaml
spec:
  serverName: orders-db-restored
  createMode: POINT_IN_TIME_RESTORE
  sourceServerId:
    valueFrom:
      kind: AzurePostgresqlFlexibleServer
      name: orders-db
      fieldPath: status.outputs.server_id
  pointInTimeRestoreTimeInUtc: "2027-01-01T08:30:00Z"
```

`pointInTimeRestoreTimeInUtc` takes one moment in UTC. `planton azure postgres backups` prints the earliest restore point, and a restore reaches any moment from it to now, so the latest restore point is the current time. Then deploy the new component:

```bash
planton apply -f orders-db-restored.yaml
```

## Restart, Fail Over, Stop, Start, Back Up and Move Maintenance

Each act says what Azure will do before you confirm. None changes what the server declares: its size, storage, version, parameters, backup settings and maintenance window change through its component. So does promoting a read replica to a primary of its own (`replicationRole: NONE`, which can't be undone).

- **Restart** restarts PostgreSQL. Every connection drops until it is back, usually within two minutes.
- **Fail Over** makes a highly available server's standby the primary, and Azure recreates a standby. It asks which: **Planned Failover**, picked first, waits for the standby to catch up, so nothing written is lost; **Forced Failover** goes at once, as Azure would if the primary failed. Azure fails over only a primary whose standby is healthy.
- **Stop** stops the server: its compute isn't billed, and storage and backups go on. Azure starts it again by itself after 7 days; **Start** starts it sooner. A stopped server isn't drift: the next deploy leaves it stopped.
- **Take Backup** takes an on-demand backup, named after the server and the minute in UTC unless you name it. Azure keeps at most 7 on-demand backups of a server. On a Burstable server or a read replica, which Azure takes none of, **Take Backup** is turned off and says why.
- **Reschedule** moves a planned maintenance event to a later start, and **Apply Now** has Azure start it within minutes.

In a [protected environment](/docs/security/authentication-and-authorization) every act asks why. When Azure refuses an act in the server's state, the refusal is in Azure's words.

From the terminal, a maintenance event is named by the id `planton azure postgres maintenance` lists, after the server:

```bash
planton azure postgres restart orders-db --env staging
planton azure postgres failover orders-db --env production --reason "connections stuck after deploy 412"
planton azure postgres failover orders-db --env staging --forced
planton azure postgres stop orders-db --env dev
planton azure postgres start orders-db --env dev
planton azure postgres backup orders-db --env staging --name before-migration-0042
planton azure postgres reschedule-maintenance orders-db 8V6R-9DG --env staging --to 2027-01-14T02:00:00Z
planton azure postgres apply-maintenance-now orders-db 8V6R-9DG --env staging
```

Each command asks you to confirm; `--yes` confirms ahead of time.

## Who May Do What

| Act | Who, in the server's environment |
|---|---|
| Look: **Overview**, **Monitoring**, **Events**, Query Store's numbers, **Backups & Maintenance** | Azure PostgreSQL Viewer, Azure PostgreSQL Operator, Developer; Organization Owners, Infrastructure Admins, Auditors and Release Approvers |
| Read SQL Text and Read Logs | Azure PostgreSQL Viewer, Azure PostgreSQL Operator, Developer, Organization Owner. A grant made on the whole organization reaches a protected environment too |
| Restart, fail over, stop, start, take a backup, reschedule or apply maintenance | Azure PostgreSQL Operator, Developer, Organization Owner; in a protected environment, only when the role is granted on that environment itself |

Grant a role by environment from the environment's **Access** tab, or from the command line. The role slugs spell the engine in full, while the command group is `planton azure postgres`:

```bash
planton grant azure-postgresql-viewer --to priya@acme.com --env staging
planton grant azure-postgresql-operator --to team/data --env production
```

**Access**, in the server's header, shows who holds **Look**, **Read SQL Text**, **Logs** (Read Logs) and **Operate** there, and where each grant was made. **Grant Access** opens with Azure PostgreSQL Viewer picked.

## Coding Agents

A coding agent looks wherever its person may. It reads SQL text and logs, and restarts, fails over, stops, starts, backs up or moves maintenance, only in an environment nothing protects. This holds whatever roles its person has, both for an agent that says it is one and for an agent that holds a key made for a coding agent.

An agent works through the same `planton azure postgres` commands, or through Planton's MCP tools: `find_azure_postgresql_servers`, `get_azure_postgresql_server`, `read_azure_postgresql_sql_text`, `read_azure_postgresql_logs` and `list_azure_postgresql_access_entries`. `read_azure_postgresql_logs` reads a range of up to 500 lines and never follows. No MCP tool acts on a server: an agent acts through the CLI.

## Who Did What: the Access Log

Every look, read of SQL text or logs, and act made through Planton is a line, written before Azure is asked. If Planton can't write the line, the act doesn't happen. Refusals are lines too. Each line says who, the agent they acted through, what, where and how it ended. A read names what was asked (the Query Store window, or the log and its range), never a statement or a line. An act's line keeps the reason given and the correlation id Azure's activity log keeps the act under. Azure's activity log names only the identity Planton acts as; Planton's line names who asked.

**Access Log**, in the server's header, opens the organization's Access Log narrowed to this server; **Infrastructure → Access Log** holds every runtime's. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. Acts Azure accepted are also cards in your organization's activity.

`--since` takes a duration in hours, such as `168h`, or a date:

```bash
planton azure postgres access-log orders-db --env staging --act operate --since 168h
planton azure postgres access-log --env production --act read-sql-text
```

## What Planton Can Do in Azure

The server's Azure connection holds the **Azure PostgreSQL Operations** use. Azure grants it on the subscription the connection names.

| What | Azure actions |
|---|---|
| Read the server, its replicas, its `max_connections` and its size's cores and memory | `Microsoft.DBforPostgreSQL/flexibleServers/read`, `replicas/read`, `configurations/read`; `Microsoft.DBforPostgreSQL/locations/capabilities/read` |
| Read metrics and the activity log | `Microsoft.Insights/Metrics/Read`, `Microsoft.Insights/eventtypes/values/Read` |
| Read Query Store and the log from the workspace | `Microsoft.Insights/DiagnosticSettings/Read`, `Microsoft.Insights/logs/*/read` |
| Read Server logs files | `Microsoft.DBforPostgreSQL/flexibleServers/logFiles/read` |
| Read backups and maintenance | `Microsoft.DBforPostgreSQL/flexibleServers/backups/read`, `maintenanceEvents/GetMaintenanceEvent/read` |
| Act: restart and fail over, stop, start, back up, reschedule and apply maintenance | `Microsoft.DBforPostgreSQL/flexibleServers/restart/action`, `stop/action`, `start/action`, `backups/write`, `maintenanceEvents/reschedule/action`, `maintenanceEvents/applyNow/action` |

Planton reads only the server named in its record of the component. It acts only on servers it deployed, and reads the server afresh before each act. Nothing in the use connects to a database, reads a password or reads what a backup holds. A query's text and a log's lines go only to a person or agent allowed to read them, and the signed link Azure gives each Server logs file is never passed on. Metrics, events, Query Store and logs are read live and never stored.

## When Azure Refuses

A refusal from Azure names the action the connection's grant lacks. An Organization Owner or Infrastructure Admin fixes it with **Update the Grant** on the connection, which adds Azure PostgreSQL Operations. Granting a Planton role doesn't fix it. When Azure refuses only one part (the replicas, the backups or the maintenance events), the page names that part and still shows the rest. A resource provider the subscription hasn't registered is named, with the command that registers it. When Azure throttles the subscription's reads, Planton reads the server less often and says so.
