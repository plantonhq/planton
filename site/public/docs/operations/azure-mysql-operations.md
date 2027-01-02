---
title: "Azure Database for MySQL"
description: "Work with the Azure MySQL flexible servers Planton deployed: health, slow queries, logs, backups, restart, failover, restore, and a record of every act"
icon: azure
order: 26
tags:
  - Cloud Ops
  - Azure
  - MySQL
  - Access Log
---

# Azure Database for MySQL

From Planton, instead of the Azure portal, your team works with the Azure Database for MySQL flexible servers Planton deployed. Nobody needs an Azure login. Each person and each coding agent sees and does only what their role allows in the server's environment. Every look at a server, every read of SQL text or logs, and every act (a restart, a failover, a backup) is written down before Azure is asked. The console and the `planton azure mysql` commands do the same things, and Planton Desktop opens the same server pages.

Planton never connects to a database and never reads a password. It reads what Azure says about the server, and acts as the portal's buttons do.

```mermaid
flowchart LR
  P[You or your coding agent] -->|look, read or act| PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner]
  R -->|Azure's API| S[Your server in Azure]
```

The [runner](/docs/runner) makes each call to Azure's API.

## Open a Server

**Open in Azure MySQL** is in the **More** menu of the AzureMysqlFlexibleServer infra component that deploys the server. If your role doesn't let you open it, it stays there, locked, with the reason. A read replica is its own component and opens the same way. Its page says whose replica it is and links the source.

Planton reads and acts through the server's [Azure connection](/docs/connections/keyless-cloud-connections#azure). A connection's grant is what Planton may do through it: the kinds it may deploy, and Planton's own uses, each a named set of Azure permissions for one thing Planton does itself ([What Planton May Deploy](/docs/connections/cloud-providers#what-planton-may-deploy)). This page needs the **Azure MySQL Operations** use. It is one of **Planton's Own Uses**, and a grant of **Everything Planton Can Deploy** includes it. [What Planton Can Do in Azure](#what-planton-can-do-in-azure) lists its Azure actions.

The header leads with the server's name in Azure. Under it: Azure's state word for word, high availability and its state (or "Read replica of" its source), and the zones Azure reports serving now. Then "Azure Database for MySQL flexible server", the resource group, and the component that manages the server. The header's buttons:

- **Access Log** and **Access**
- The acts: **Restart**, **Fail Over**, **Take Backup**, and **Start** while the server is stopped
- **Azure Portal**, which opens the same server in the portal
- **More**: **Stop**, **Restore to a New Server**, **Open Component**, **Copy Link** and **Copy Server ID**

The tabs are **Overview**, **Monitoring**, **Events**, **Slow Queries**, **Logs** and **Backups & Maintenance**.

<!-- SCREENSHOT: An Azure MySQL server's Slow Queries
  Page: /{org}/azure/mysql/server/{env}/{slug}?view=slow-queries
  Action: Open a server whose slow query log is on and sent to a workspace, on Since Created
  Focus: The chart of slow queries a minute, the statements grouped by shape with Times Logged and Longest, and Show SQL Text
  Alt: An Azure MySQL flexible server's Slow Queries in Planton: Azure Monitor's slow queries a minute, then the slow statements grouped by shape and ranked by how often MySQL logged them, each by its number until its text is read
-->

From the terminal, name a server by its component's slug, or by the component's full path with `-r`. If you leave out `--env` and the component lives in one environment, Planton uses it. If it lives in several, Planton asks you to choose; a script or a coding agent is refused with the command to run with `--env`.

```bash
planton azure mysql show billing-db --env staging
planton azure mysql show -r acme/staging/AzureMysqlFlexibleServer/billing-db
```

## Is It Healthy?

**Overview** leads with the server's health, with the figure that proves it. Planton judges it in one place, so the page, `planton azure mysql show` and an agent asking through MCP read the same words. Worst first:

1. Azure's state and what Azure is doing to it: being provisioned or dropped, disabled (which reads as failing), a restart or failover under way, a standby being created, or a stopped server with the day Azure starts it again (30 days after the stop).
2. A limit it has reached: storage at or above 90% used (when it fills, Azure makes the server read-only), or host CPU at or above 85% for at least 5 minutes.
3. Storage that fills within 14 days at the last week's pace, when autogrow is off.
4. A failover or restart that ended in the last hour. One Azure made on its own is flagged for a look; one a person made reads as fine, with who made it.

The limits are the same for every SQL database Planton judges. When Azure Monitor can't be read, the line says so and why, and the server is never called healthy on a check that wasn't made. When all is well, it says nothing.

Four charts follow on one time axis: host CPU, connections against the server's `max_connections`, memory, and storage. A read replica charts its replication lag in place of connections. They cover the last hour, or the time since the server was created when that is shorter, and mark every restart and failover.

Below them:

- **Essentials**, in the portal's words: the endpoint and port, the administrator login (never a password), the configuration, the version Azure runs (beside the one the component declares, when they differ), high availability with the zones serving now, storage, public network access, when Azure created it, and the `mysql` line Azure's Connect page writes, ready to copy. After a failover, the zones serving move. Planton doesn't count that as drift, even when they differ from what the component declares.
- **Replicas:** MySQL names no replication state, so each read replica shows what Azure Monitor reports, as the portal does: its IO and SQL threads and how far behind it is ("IO running · SQL running · 0s behind").
- **The newest events,** with who caused each.

**Monitoring** reads one range at a time, from the last hour to the last 30 days, and no chart starts before the server was created. It opens with the range's peaks: host CPU, connections, memory, storage, and the slow queries MySQL counted. Then come Azure Monitor's charts, grouped by the question they answer: **Compute and Memory**, **Connections**, **Storage and IO**, and, where it applies, **Replication and HA**. Planton reads Azure Monitor live and stores none of it. **Azure Portal** opens the metrics this page doesn't chart.

```bash
planton azure mysql metrics billing-db --env staging --range 7d
```

## What Azure Did, and Who Caused It

**Events** is the server's activity log, newest first, from the last hour to the last 30 days; it opens on the last day. Azure writes one entry per step of an operation, so Planton shows each operation once, with how it ended and who caused it:

- **Through Planton:** a deploy, with the person and the run behind it, or an act someone made in Planton, named as the act, with its Access Log line.
- **Outside Planton:** anyone else, named as Azure names the caller.
- **Automatic:** Azure on its own, such as a health event, maintenance or a backup.

The filter above the list names that last cause **Azure**: **All**, **Through Planton**, **Outside Planton** or **Azure**. Azure logs a failover as "Restart MySQL Server", the same entry as a restart. An act made through Planton reads as what it was ("Forced Failover"). Planton gives Azure the act's Access Log line id as the request's correlation id.

```bash
planton azure mysql events billing-db --env staging --range 7d
```

## What Is Slow: Slow Queries

MySQL's slow query log names each slow statement. **Slow Queries** reads that log from the Log Analytics workspace the server's diagnostic setting sends it to, so nothing connects to the database. Above the list is a chart of Azure Monitor's slow queries a minute. Below it is every statement that ran longer than the server's `long_query_time`. Statements are grouped by shape (literal values replaced) and ranked by **Times Logged**. Each group shows its **Longest** run, the database it ran in and the MySQL user. Azure's own statements are grouped into one row. The range is **Since Created** (the default), **Last Hour**, **Last 24 Hours** or **Last 7 Days**. MySQL logs a statement when it finishes, so the one running now isn't listed yet.

Each group is listed by its number, not its text. The slow log keeps each statement as it ran, values included, so seeing it takes its own permission, Read SQL Text. **Show SQL Text** reads each group's slowest statement, and each read is its own line in the Access Log. The tab reads no text until you press it.

When there is nothing to list, the tab says why, and the chart above still shows Azure Monitor's count. The slow log is off by default in Azure; when it is, the tab offers **Change in Component**, because turning it on takes server parameters:

```yaml
spec:
  serverParameters:
    slow_query_log: "ON"
    long_query_time: "2"
```

When no diagnostic setting sends the slow log to a workspace, **Add a Diagnostic Setting** opens Planton's create wizard for an AzureMonitorDiagnosticSetting infra component, already pointed at this server. The setting is then deployed through Planton like any component. Planton never turns on the slow log or a diagnostic setting for you.

```bash
planton azure mysql slow-queries billing-db --env staging --range 24h
planton azure mysql slow-queries billing-db --env staging --sql-text
```

## Logs

**Logs** reads three of the server's logs, each in MySQL's own words. Pick one with the switch above the lines:

- **Slow Log:** each slow statement with how long it ran, its rows, its database and who ran it, from the workspace.
- **Audit Log:** each audit event by its class, with the user and the client's address, from the workspace. A sign-in MySQL refused reads as a failed sign-in.
- **Error Log:** MySQL's error log. Azure keeps it only in the server's Server logs files, so it runs about 10 minutes behind and is read once, not followed.

Azure keeps no live tail of the workspace's logs, so when the tab follows new lines it says how far behind they arrive ("Following · about 34 s behind").

- **Range** picks the newest lines, a range from the last hour to the last 7 days, or everything since the server was created.
- **Show**, on the audit log, narrows to **Failed Sign-Ins**, **Errors**, **Connections** or **Azure's Own**.

Entries from Azure's activity log (a restart, a failover or a backup, with who caused it) appear among the lines at the moment they happened.

When MySQL doesn't write a log (`slow_query_log`, `audit_log_enabled` or `error_server_log_file` is off), the tab names the parameter and offers **Change in Component**. When the slow or audit log goes to no workspace, the tab names the setting and offers **Add a Diagnostic Setting** and, when the server keeps them, **Read the Error Log**. A log holds failed sign-ins and statements with their values, so reading it takes its own permission, Read Logs, and every read is a line in the Access Log.

Without `--log`, `planton azure mysql logs` reads the slow log:

```bash
planton azure mysql logs billing-db --env staging
planton azure mysql logs billing-db --env staging --log audit --show failed-sign-ins --since 1h -f
planton azure mysql logs billing-db --env staging --log error --grep "Aborted connection"
```

## Backups and Maintenance

**Backups & Maintenance** leads with the earliest moment you can restore to, with **Restore to a New Server**. Then:

- **Backup Settings** and **Maintenance:** the retention, geo-redundant backup, how often Azure takes a full backup, and the maintenance window the component declares, each with **Change in the Component**. A change made in the component isn't undone by the next deploy.
- **Backups:** newest first, each with **Who** made it (**Automatic**, **Through Planton** with its Access Log line, or **Outside Planton**), when it **Completed**, and until when Azure keeps it (**Kept Until**). Each backup's menu restores to a new server at its moment. **Take Backup** is in the page's header. After a forced or automatic failover, Azure may stop listing backups it still takes, and the tab says so. A restore still reaches every moment since the earliest restore point.
- **Planned and Past Maintenance:** Azure's title, type and **State**, **When** each runs, and the span it **Can Move** within. A scheduled maintenance has **Reschedule**.

A read replica has no backups of its own. The tab says so and links its source.

```bash
planton azure mysql backups billing-db --env staging
planton azure mysql maintenance billing-db --env staging
```

## Restore to a New Server

A restore never changes the server you restore from. **Restore to a New Server** asks one question: the **Latest Restore Point**, or **A Moment You Pick** between the earliest restore point and about 5 minutes ago, because MySQL's newest restorable moment trails now by about that much. **Open in New Component** then opens Planton's create wizard, filled in from this server:

- the name `billing-db-restored`, suggested (Azure's server names are global, so a name in use anywhere is refused)
- the same connection
- storage at least as large as the server has now, since Azure lands a restore only on as much storage as the source had
- its source: this server, at that moment

Azure restores the data, the databases, the users and the firewall rules. The new component leaves the firewall rules out, so its first deploy doesn't try to make them again, and applies its own parameters. A read replica restores from its source.

Restoring creates a new infra component, so it needs the permission to create an infra component in that environment. From the terminal, start from the source component's manifest:

```bash
planton get AzureMysqlFlexibleServer billing-db --env staging -o yaml > billing-db-restored.yaml
```

In the file, set `metadata.name` to the new name, and delete `metadata.id`, `metadata.slug` and `status`, so the file makes a new component instead of changing the source. In `spec`, delete `databases` and `firewallRules` (Azure restores both) and `replicationRole`, keep the storage at least as large as the server has now, and set these keys:

```yaml
spec:
  serverName: billing-db-restored
  createMode: POINT_IN_TIME_RESTORE
  sourceServerId:
    valueFrom:
      kind: AzureMysqlFlexibleServer
      name: billing-db
      fieldPath: status.outputs.server_id
  pointInTimeRestoreTimeInUtc: "2027-01-01T08:30:00Z"
```

`pointInTimeRestoreTimeInUtc` takes one moment in UTC. `planton azure mysql backups` prints the earliest restore point, and a restore reaches any moment from it to a few minutes ago, so the latest restore point is a few minutes before now. Then deploy the new component:

```bash
planton apply -f billing-db-restored.yaml
```

## Restart, Fail Over, Stop, Start, Back Up and Move Maintenance

Each act says what Azure will do before you confirm. None changes what the server declares: its size, storage, version, parameters, backup settings and maintenance window change through its component. So does promoting a read replica to a primary of its own (`replicationRole: NONE`, which can't be undone).

- **Restart** restarts MySQL. Every connection drops until it is back, usually within a minute.
- **Fail Over** makes a highly available server's standby the primary at once, and Azure recreates a standby. Azure offers only a forced failover for MySQL. Azure fails over only a primary whose standby is healthy.
- **Stop** stops the server: its compute isn't billed, and storage and backups go on. Azure starts it again by itself after 30 days; **Start** starts it sooner. Azure won't stop a server while a read replica reads from it, so **Stop** says so instead. A stopped server isn't drift: the next deploy leaves it stopped.
- **Take Backup** takes an on-demand backup, named after the server and the minute in UTC unless you name it. Azure keeps at most 50 on-demand backups of a server. On a read replica, which Azure takes none of, **Take Backup** is turned off and says why.
- **Reschedule** moves a scheduled maintenance to another start, inside the span Azure allows for it. A Burstable server's maintenance can't be moved.

In a [protected environment](/docs/security/authentication-and-authorization) every act asks why. When Azure refuses an act in the server's state, the refusal is in Azure's words.

From the terminal, a maintenance is named by the name `planton azure mysql maintenance` lists, after the server:

```bash
planton azure mysql restart billing-db --env staging
planton azure mysql failover billing-db --env production --reason "connections stuck after deploy 412"
planton azure mysql stop billing-db --env dev
planton azure mysql start billing-db --env dev
planton azure mysql backup billing-db --env staging --name before-migration-0042
planton azure mysql reschedule-maintenance billing-db _T9Q-P8Z --env staging --to 2027-01-14T02:00:00Z
```

Each command asks you to confirm; `--yes` confirms ahead of time.

## Who May Do What

| Act | Who, in the server's environment |
|---|---|
| Look: **Overview**, **Monitoring**, **Events**, Slow Queries' numbers, **Backups & Maintenance** | Azure MySQL Viewer, Azure MySQL Operator, Developer; Organization Owners, Infrastructure Admins, Auditors and Release Approvers |
| Read SQL Text and Read Logs | Azure MySQL Viewer, Azure MySQL Operator, Developer, Organization Owner. A grant made on the whole organization reaches a protected environment too |
| Restart, fail over, stop, start, take a backup or reschedule maintenance | Azure MySQL Operator, Developer, Organization Owner; in a protected environment, only when the role is granted on that environment itself |

Grant a role by environment from the environment's **Access** tab, or from the command line:

```bash
planton grant azure-mysql-viewer --to priya@acme.com --env staging
planton grant azure-mysql-operator --to team/billing --env production
```

**Access**, in the server's header, shows who holds **Look**, **Read SQL Text**, **Logs** (Read Logs) and **Operate** there, and where each grant was made. **Grant Access** opens with Azure MySQL Viewer picked.

## Coding Agents

A coding agent looks wherever its person may. It reads SQL text and logs, and restarts, fails over, stops, starts, backs up or moves maintenance, only in an environment nothing protects. This holds whatever roles its person has, both for an agent that says it is one and for an agent that holds a key made for a coding agent.

An agent works through the same `planton azure mysql` commands, or through Planton's MCP tools: `find_azure_mysql_servers`, `get_azure_mysql_server`, `read_azure_mysql_sql_text`, `read_azure_mysql_logs` and `list_azure_mysql_access_entries`. `read_azure_mysql_logs` reads a range of up to 500 lines and never follows. No MCP tool acts on a server: an agent acts through the CLI.

## Who Did What: the Access Log

Every look, read of SQL text or logs, and act made through Planton is a line, written before Azure is asked. If Planton can't write the line, the act doesn't happen. Refusals are lines too. Each line says who, the agent they acted through, what, where and how it ended. A read names what was asked (the slow log's range, or the log and its range), never a statement or a line. An act's line keeps the reason given and the correlation id Azure's activity log keeps the act under. Azure's activity log names only the identity Planton acts as; Planton's line names who asked.

**Access Log**, in the server's header, opens the organization's Access Log narrowed to this server; **Infrastructure → Access Log** holds every runtime's. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. Acts Azure accepted are also cards in your organization's activity.

`--since` takes a duration in hours, such as `168h`, or a date:

```bash
planton azure mysql access-log billing-db --env staging --act operate --since 168h
planton azure mysql access-log --env production --act read-logs
```

## What Planton Can Do in Azure

The server's Azure connection holds the **Azure MySQL Operations** use. Azure grants it on the subscription the connection names.

| What | Azure actions |
|---|---|
| Read the server, its replicas, its `max_connections` and its size's cores and memory | `Microsoft.DBforMySQL/flexibleServers/read`, `replicas/read`, `configurations/read`; `Microsoft.DBforMySQL/locations/capabilities/read` |
| Read metrics and the activity log | `Microsoft.Insights/Metrics/Read`, `Microsoft.Insights/eventtypes/values/Read` |
| Read the slow and audit logs from the workspace | `Microsoft.Insights/DiagnosticSettings/Read`, `Microsoft.Insights/logs/*/read` |
| Read the error log from Server logs files | `Microsoft.DBforMySQL/flexibleServers/logFiles/read` |
| Read backups and maintenance | `Microsoft.DBforMySQL/flexibleServers/backupsv2/read`, `maintenances/read` |
| Act: restart, fail over, stop, start, back up, reschedule maintenance | `Microsoft.DBforMySQL/flexibleServers/restart/action`, `failover/action`, `stop/action`, `start/action`, `backupsv2/write`, `maintenances/write` |

Planton reads only the server named in its record of the component. It acts only on servers it deployed, and reads the server afresh before each act. Nothing in the use connects to a database, reads a password or reads what a backup holds. A statement and a log's lines go only to a person or agent allowed to read them, and the signed link Azure gives each Server logs file is never passed on. Metrics, events and logs are read live and never stored.

## When Azure Refuses

A refusal from Azure names the action the connection's grant lacks. An Organization Owner or Infrastructure Admin fixes it with **Update the Grant** on the connection, which adds Azure MySQL Operations. Granting a Planton role doesn't fix it. When Azure refuses only one part (the replicas, the backups or the maintenance), the page names that part and still shows the rest. A resource provider the subscription hasn't registered is named, with the command that registers it. When Azure throttles the subscription's reads, Planton reads the server less often and says so.
