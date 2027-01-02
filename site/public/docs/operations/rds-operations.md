---
title: "Amazon RDS Databases"
description: "Work with the RDS databases and Aurora clusters Planton deployed: health, what is slow, logs, events, reboot, failover, snapshots, restores and the Access Log"
icon: aws
order: 25
tags:
  - Cloud Ops
  - AWS
  - RDS
  - Aurora
  - Access Log
---

# Amazon RDS Databases

Your team works with the Amazon RDS databases Planton deployed from Planton instead of the AWS console: DB instances, Aurora clusters and Multi-AZ DB clusters. Planton shows whether each one is healthy, what is slow, what it logged, what changed and why, and how far back it can be restored. People with the right role reboot it, fail it over or take a snapshot from the same page. Its settings (class, storage, engine version, log exports, backups, and the backup and maintenance windows) change only through the component that deploys it.

Nobody needs an AWS login to see a database or act on it in Planton. Connecting with psql or mysql, opening the password in Secrets Manager, opening the database in the AWS console, and applying pending maintenance early still need your own AWS access.

Each person and each coding agent sees and does only what their role allows in the database's environment. Every read and act is written down before AWS is asked. Looks are too, with one line for each person and database every ten minutes. The console, Planton Desktop and the `planton aws rds` commands do the same things, except where this page says otherwise.

```mermaid
flowchart LR
  P["You or your coding agent"] -->|asks| PL["Planton: checks your role, writes it in the Access Log"]
  PL -->|secure connection| R["Runner"]
  R -->|calls| A["Amazon RDS, CloudWatch and Database Insights in your AWS account"]
```

Planton stores no metrics, logs or events. Each answer is read live from your AWS account through your [runner](/docs/runner).

## Open a Database

Two component kinds deploy the databases this page covers:

| Kind | What it deploys |
|---|---|
| `AwsRdsInstance` | A DB instance, Single-AZ or Multi-AZ |
| `AwsRdsCluster` | An Aurora cluster (Aurora MySQL or Aurora PostgreSQL), or a Multi-AZ DB cluster (MySQL or PostgreSQL) |

**Open in Amazon RDS** is in the **More** menu of the component that deploys the database. If your role doesn't let you open it, the menu item stays in place, locked, and says why. One page serves every kind of database above.

The header names the database by its RDS identifier. Beside the name are its status and its engine as RDS names them ("RDS for PostgreSQL 18.7", "Aurora PostgreSQL 18.7"), its class with its vCPUs and memory (or an Aurora Serverless v2 range in ACUs), its zone and whether it is Single-AZ or Multi-AZ (a cluster's zones), and the component that manages it. Its buttons are **Open in AWS Console**, **Access Log**, **Access**, **Reboot…** (on a DB instance) or **Fail Over…** (on a cluster), **Take Snapshot…** and **More**. **More** also holds **Restore to a New Database…** and **Open Component**. The tabs are **Overview**, **Monitoring**, **Database Insights**, **Logs**, **Events** and **Maintenance & Backups**.

<!-- SCREENSHOT: An RDS database's Overview
  Page: /{org}/aws/rds/instance/{env}/{slug}
  Action: Open an available DB instance on its Overview
  Focus: The header's status, engine, class and zone, the health line under it, and the Connect section
  Alt: An Amazon RDS DB instance in Planton: its status and engine, its health, and how to connect to it
-->

From the terminal, name the database by the component that deploys it:

```bash
planton aws rds status -r AwsRdsInstance/orders-db --env prod
planton aws rds status -r AwsRdsCluster/orders-db --env prod
```

## Is It Healthy

**Overview** opens with the database's health: a title and a sentence that say what's wrong, if anything, with the figures that prove it. Planton judges it in one place, so the page, `planton aws rds status` and an agent asking through MCP read the same words.

The judgment goes in this order:

1. **A state RDS names that means the database isn't serving:** creating, starting, stopping, stopped, rebooting, failing over, failed, or storage full.
2. **A limit it has reached:**
   - storage at or above 90% used;
   - storage that fills within 14 days at the last week's pace;
   - on RDS for PostgreSQL, a replication slot holding transaction logs: the logs take 10% or more of the storage and the oldest slot is at least 1 GiB behind;
   - an Aurora Serverless v2 instance at its capacity maximum;
   - CPU at or above 85% for at least 5 minutes.
3. **RDS changing it as someone asked.**
4. **Otherwise healthy.**

A few rules sit under that order:
- **Every SQL database, one policy:** the storage limit, the fill forecast and the CPU limit are the same for RDS, Cloud SQL and Azure's PostgreSQL and MySQL. The replication slot and the capacity maximum are RDS's own.
- **Storage autoscaling:** when it's on, storage is measured against its ceiling.
- **Aurora:** it grows its own storage, so it has no storage check. A cluster's instances are judged one by one, and the worst is named.
- **Stopped:** the line says when AWS starts the database again, 7 days after the stop.
- **Nothing guessed:** when CloudWatch can't be read, the line says so and why, never healthy. Planton keeps no metrics; each judgment reads the cloud's own.

Below it:

- **Instances**, on a cluster: each instance with the role AWS gives it now. Roles move on a failover, so read the writer here, never from an instance's name.
- **Last 15 Minutes**: four charts. On a DB instance: CPU, database load against its vCPUs, connections, and memory used. On a cluster: the writer's capacity (Serverless v2) or connections, its CPU and its database load, and the readers' replica lag, each following its role across a failover.
- **Connect**: the endpoint (a cluster's writer and reader endpoints), the port, the database's name and the master username, each with a copy button.
  - **Password** says whether RDS manages and rotates it, with **Open in Secrets Manager**. Planton never shows its value.
  - When RDS manages the password, **Copy psql Command** (**Copy mysql Command** on MySQL, MariaDB and Aurora MySQL) copies a command that fetches it with your own AWS CLI and connects.
  - **IAM Authentication** and, on a cluster, **Data API** say whether each is on.
  - **Public Access** says whether the database can be reached from the internet. When it can, **Make Private** opens the component, where you turn public access off and deploy.
- **Database**: its storage and how much is free, its read replicas, Aurora Serverless v2's range, and whether Database Insights is on.
- **Recent Events**, with a link to all of them on **Events**.

**Monitoring** shows CloudWatch's metrics in groups: **Compute and Connections**, **Memory and Storage**, **I/O and Network**, and on a cluster **Capacity and Replication**. Ranges run from 15 minutes to 5 days. **Database Load** is charted only while Database Insights is on.

```bash
planton aws rds metrics -r AwsRdsCluster/orders-db --env prod --range 1d
```

`--range` takes 1h, 3h, 12h, 1d or 5d, and reads 1h when left out.

## What Is Slow

**Database Insights** shows one instance at a time; on a cluster it opens on the writer. It charts the load against the instance's vCPUs and what it waited on (CPU, locks, IO), then the statements, client hosts and database users behind it. Statements are tokenized: every value shows as `?`. When Database Insights is off, the tab says so, with **Edit Component**, which opens the component, where it is turned on.

To see one statement with its values, click **View Full Statement** on its row. Values can be anything an application sends (an email, an id, a token), so reading them is its own permission, **Read SQL Text**, and each read is written to the Access Log. For someone without it, **View Full Statement** is locked before they click.

```bash
planton aws rds insights -r AwsRdsInstance/orders-db --env prod --range 3h
planton aws rds sql-text -r AwsRdsInstance/orders-db --env prod B50FB5FEA94888AE772EF8B5F2EB5A3E636C3D40 --db-instance orders-db
```

`insights` names each statement's digest and the instance it ran on, and prints the `sql-text` command that reads it. `sql-text` always needs `--db-instance`, because a digest ran on one instance.

## What It Logged

**Logs** shows a log the database exports to CloudWatch Logs, one row per log line, with the level the engine wrote. Choose three things. First, the log, by RDS's export name (postgresql, error, slowquery, general, audit, upgrade). On a cluster, the instance. Then a range: **Newest Lines**, or anything from the last 15 minutes to the last day. Whichever you choose then keeps following live. A log the database doesn't export says so, with **Edit Component**, which opens the component, where the export is turned on.

A log holds statements with their values, client addresses and users, so reading it is its own permission, **Read Logs**. Someone without it sees which permission it takes, with **Request Access**, and no log is opened.

```bash
planton aws rds logs -r AwsRdsInstance/orders-db --env staging
planton aws rds logs -r AwsRdsInstance/orders-db --env staging --since 1h --grep 'duration|still waiting' -f
planton aws rds logs -r AwsRdsCluster/orders-db --env staging --db-instance orders-db-2
```

Without `--type`, the command reads the engine's main log: postgresql for PostgreSQL, error for MySQL and MariaDB. It prints the newest 500 lines; `--tail` asks for up to 5,000. `--since` (a duration such as 15m or 2h), `--since-time` and `--until` (times such as 2026-12-26T10:00:00Z) read a range, and `-f` keeps following. `--grep` takes a regular expression in RE2, Go's grammar, and searches the whole range.

## What Changed, and Why

**Events** lists what RDS recorded for the database over the last 14 days (all RDS keeps), newest first. RDS's events never say who did something, so Planton groups them by the cause it knows:

| Cause | On the Events tab | In `planton aws rds events` |
|---|---|---|
| A change to the component was applying | "Deployed orders-db by priya", which opens its [infra job](/docs/infrastructure/infra-jobs) | "priya deployed orders-db", with its infra job |
| A reboot, failover or snapshot made through Planton | "Rebooted through Planton", "Rebooted with failover through Planton", "Failed over through Planton" or "Took a snapshot through Planton", which opens its Access Log line | "Rebooted through Planton", "Rebooted with failover through Planton", "Failed over through Planton" or "Snapshot taken through Planton", with its Access Log line |
| RDS's own schedule | "Backed up by RDS, in its daily backup window" or "Maintained by RDS, in its weekly maintenance window" | "During RDS's daily backup window" or "During RDS's weekly maintenance window" |
| Anything else | "Changed in AWS, outside Planton" | "Not from a Planton change" |

The group for a reboot, failover or snapshot names no one. Who made it and why are on its Access Log line, for the people who may read it. Events RDS records while such an act runs are grouped under it. A cluster's failover, for example, groups the events on the cluster and on all its instances until RDS says the failover completed.

```bash
planton aws rds events -r AwsRdsInstance/orders-db --env prod --since 7d
```

`--since` takes 1h, 12h, 1d, 7d or 14d, and reads 1d when left out.

## Backups and Maintenance

**Maintenance & Backups** shows:

- **Restore Window**: how far back a point-in-time restore reaches, with **Restore to a New Database…**. When automated backups are off, it says so, with a link to the component.
- **Backups**: how long RDS keeps automated backups, its daily backup window, and whether snapshots copy the database's tags.
- **Maintenance**: the weekly window and when it next opens, whether each instance takes minor version upgrades on its own, and what RDS has pending, with when it comes. Applying pending maintenance sooner happens in Amazon RDS itself.
- **Snapshots**: the database's own snapshots, automated and manual, newest first, each with its status. Only the live database's snapshots are shown, never those of a database deleted earlier under the same name.

**Backups** and **Maintenance** each end in **Change in the Component**, which opens the component. The component holds those settings, so a change made anywhere else would be undone by its next deploy.

```bash
planton aws rds backups -r AwsRdsInstance/orders-db --env prod
planton aws rds maintenance -r AwsRdsInstance/orders-db --env prod
```

## Reboot, Fail Over, Take a Snapshot

These are the three acts Planton makes on an RDS database:

- **Reboot…** restarts a DB instance, or one of a cluster's instances from its row in **Instances**. It is unavailable for about a minute; when it is a cluster's writer, writes stop until it is back. On a Multi-AZ DB instance, the Reboot… confirmation offers **Fail Over to the Standby**. It promotes the standby as the instance restarts, as RDS's Reboot with failover does.
- **Fail Over…**, on a cluster, has RDS promote a reader to writer and restart the old writer as a reader. Writes stop for the seconds it takes.
- **Take Snapshot…** takes a manual snapshot. It is kept until someone deletes it, even after the database is gone, and is billed as backup storage.

Each confirmation says what the act will do before it does it. In a [protected environment](/docs/security/authentication-and-authorization#resource-hierarchy) it asks why, and keeps your reason on the Access Log line. RDS acts only on an available database, fails over only a cluster with a reader, and never starts a second failover while one runs. While an act can't be made, its button stays in place and says why. None of them changes the database's settings.

```bash
planton aws rds reboot -r AwsRdsInstance/orders-db --env staging
planton aws rds reboot -r AwsRdsInstance/orders-db --env staging --fail-over
planton aws rds reboot -r AwsRdsCluster/orders-db --env prod --db-instance orders-db-2 --reason "Clear the stuck lock"
planton aws rds failover -r AwsRdsCluster/orders-db --env staging
planton aws rds snapshot -r AwsRdsInstance/orders-db --env prod --name orders-db-before-migration --reason "Before the migration"
```

On a cluster, `reboot` needs `--db-instance`, because a cluster reboots one instance at a time; `planton aws rds status` lists them. `snapshot` names the snapshot after the component and the time in UTC when `--name` is left out. In a protected environment, each command needs `--reason`.

Each command asks first, unless `--yes` gives the answer ahead of time. Without a terminal to ask in, a command refuses unless `--yes` was given. A coding agent that runs it without a terminal passes `--yes`, and nobody is asked at that point.

## Restore to a New Database

A restore always makes a new database. The one it restores from never changes. Restore from the console or from a manifest; `planton aws rds` has no restore command.

```mermaid
flowchart LR
  S["orders-db, unchanged"] -->|its restore window and snapshots| B["Maintenance & Backups"]
  B -->|Restore to a New Database| C["Restore from: the latest time, an earlier time or a snapshot"]
  C -->|Set Up the New Database| W["Create wizard, filled in as a restore"]
  W -->|you create it and it deploys| N["orders-db-restored"]
```

On **Maintenance & Backups**, click **Restore to a New Database…**, or **Restore…** on a snapshot's row. Choose where to restore from: **Latest Restorable Time**, **Earlier Point in Time** (a time inside the restore window), or a **Snapshot**. **Set Up the New Database** opens the create wizard for a new component of the same kind. It is filled in as a restore of this database, in the same environment and through the same connection, with the name `orders-db-restored`. Change the name if you want, and create it like any other component. Nothing changes in AWS until it deploys. Restoring takes the right to create infra components in the environment, as every new component does.

If a cluster's component hasn't recorded the cluster's ID yet, the dialog offers only snapshots. It says so and links to the component. Deploying the component again records the ID.

### From a Manifest

Read the source's manifest, with its outputs (`AwsRdsCluster` for a cluster):

```bash
planton get AwsRdsInstance orders-db --env prod -o yaml
```

Write a new component of the same kind with a new `metadata.name`. Copy the source's `spec` into it (its region, subnets, security groups, class and parameter groups), then add one restore source at the top level of `spec`. On an instance, a point-in-time restore names the source by the source's `status.outputs.resourceId`:

```yaml
apiVersion: aws.planton.dev/v1alpha1
kind: AwsRdsInstance
metadata:
  name: orders-db-restored
  env: prod
spec:
  # ...the rest of orders-db's spec, copied as it is...
  restoreToPointInTime:
    sourceDbiResourceId: db-ABCDEFGHIJKLMNOPQRSTUVWXY0
    restoreTime: "2026-12-26T08:30:00Z"
```

On a cluster, the block names the source by the source's `status.outputs.clusterResourceId`, and its time field is `restoreToTime`:

```yaml
apiVersion: aws.planton.dev/v1alpha1
kind: AwsRdsCluster
metadata:
  name: orders-db-restored
  env: prod
spec:
  # ...the rest of orders-db's spec, copied as it is...
  restoreToPointInTime:
    sourceClusterResourceId: cluster-ABCDEFGHIJKLMNOPQRSTUVWXY0
    useLatestRestorableTime: true
```

On either kind, `useLatestRestorableTime: true` restores to the latest moment in place of a time. To restore from a snapshot, set `snapshotIdentifier: orders-db-before-migration` at the top level of `spec` instead of `restoreToPointInTime`. Then create the component, which deploys it:

```bash
planton apply -f orders-db-restored.yaml
```

## Who May Do What

A database has four permissions, each held in the environment of the component that deploys it:

| Permission | What it covers | Who |
|---|---|---|
| **Look** | Overview, Monitoring, Database Insights with statements tokenized, Events, Maintenance & Backups; `planton aws rds status`, `metrics`, `insights`, `events`, `backups`, `maintenance` | AWS RDS Viewer, AWS RDS Operator, Developer, Organization Owner, Infrastructure Admin, Auditor, Release Approver |
| **Read SQL Text** | View Full Statement; `planton aws rds sql-text` | AWS RDS Viewer, AWS RDS Operator, Developer, Organization Owner |
| **Read Logs** | The Logs tab; `planton aws rds logs` | AWS RDS Viewer, AWS RDS Operator, Developer, Organization Owner |
| **Operate** | Reboot, Fail Over, Take Snapshot; `planton aws rds reboot`, `failover`, `snapshot` | AWS RDS Operator, Developer, Organization Owner |

- **Read SQL Text and Read Logs go together.** Every role holds both or neither. A protected environment stops neither for a person. It stops both for a coding agent's key ([below](#give-a-coding-agent-its-own-key)).
- **Operate stops at a protected environment** for a role granted on the whole organization. Only a grant made on that environment operates there. Organization Owners are stopped the same way.
- **An Infrastructure Admin only looks.** Reading SQL text or logs, or operating, also takes AWS RDS Viewer, AWS RDS Operator or Developer. Infrastructure Admins, with Organization Owners, are the ones who update the connection's grant when AWS refuses ([below](#when-it-cant-be-done)).
- **A database's settings** (class, storage, engine version, log exports, backups, and the backup and maintenance windows) change through its component, never through an RDS role.
- **Planton's staff** never open an RDS database's page, whatever role they are let in with ([Planton's Staff](/docs/security#plantons-staff)).

**Access**, in the database's header, shows who holds each permission in the database's environment, in the columns **Look**, **Read SQL Text**, **Logs** and **Operate**. Holders are grouped by where each grant was made, and the page says when a protected environment holds Operate back from grants made on the whole organization. Under the table it names who changes the database's settings and who may restore it. **Grant Access** starts a grant on the environment, with AWS RDS Viewer chosen. The Access view is in the web console; Planton Desktop leaves it out.

Someone who may not operate sees one line under the header saying which permission it takes, with **Request Access**.

```bash
planton grant aws-rds-viewer --to priya@acme.com --env staging
planton grant aws-rds-operator --to team/data --env prod
```

`planton role get aws-rds-operator` shows the role's rules.

## Give a Coding Agent Its Own Key

When you make an [API key](/docs/security/authentication-and-authorization#api-keys) for a coding agent, choose **A Coding Agent** under "Who will use this key?", or pass `--for-agent` to `planton api-key new`. On RDS databases, that key looks wherever its holder may. It reads SQL text and logs, reboots, fails over and takes snapshots only in an environment that isn't protected. In a protected one it is refused, with a message that says why, even when its holder's role is granted on that environment itself. An agent that uses your own sign-in or an ordinary key, and doesn't say it is an agent, is, to Planton, you.

Planton's [MCP tools](/docs/coding-agents) for RDS only read: `find_aws_rds_databases`, `get_aws_rds_database`, `read_aws_rds_sql_text`, `read_aws_rds_logs` (a bounded read up to now, never live) and `list_aws_rds_access_entries` (the RDS lines of the Access Log). No tool reboots, fails over or takes a snapshot; those run through `planton aws rds`. It asks first, unless `--yes` gives the answer ahead of time, as a command without a terminal must.

## Who Did What: the Access Log

Planton records every look, read and act before AWS is asked, as below. If it can't record one, it doesn't do it. Refusals are recorded too.

- **A look** writes one line per person and database, which covers their looks for ten minutes, however often the page refreshes.
- **A Read SQL Text line** names the digest, the instance and the range read, never the statement. The same person reading the same digest over the same range shares that line.
- **A Read Logs line** names the log, the instance, the range and the search, never what the log says. One Access Log line covers the whole read, a live one included.
- **A reboot, failover or snapshot** gets a line of its own, naming what was done, the instance or snapshot, the reason given, and what RDS answered.

Each line also says who did it, and the coding agent when one acted for them. Open **Access Log** in the database's header for its lines, or **Infrastructure → Access Log** for the lines of RDS and everything else Planton operates.

Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. For those who may read it, this is where "who rebooted it?" is answered: the Events tab links each act to its line, and the line names the person.

```bash
planton aws rds access-log --act operate --since 168h
planton aws rds access-log -r AwsRdsInstance/orders-db --env prod --act read-sql-text --since 168h
planton aws rds access-log --person kofi@acme.com
```

`--act` takes look, read-sql-text, read-logs or operate. `--since` and `--until` take a duration in hours or minutes, such as 168h, or a date such as 2026-12-22.

## What Planton Needs in AWS

The database's [AWS connection](/docs/connections/keyless-cloud-connections#aws) needs **RDS Operations** in its grant. It holds these actions:

| What Planton does with it | AWS actions |
|---|---|
| Reads the database, a cluster's instances and their roles, and RDS's events | `rds:DescribeDBInstances`, `rds:DescribeDBClusters`, `rds:DescribeEvents` |
| Reads what an instance class gives (vCPUs and memory) | `ec2:DescribeInstanceTypes` |
| Charts RDS's CloudWatch metrics | `cloudwatch:GetMetricData` |
| Reads Database Insights, and one statement's text for Read SQL Text | `pi:GetResourceMetrics`, `pi:DescribeDimensionKeys`, `pi:GetDimensionKeyDetails` |
| Reads the logs RDS exports, live and over a range, and how long CloudWatch keeps them | `logs:FilterLogEvents` and `logs:StartLiveTail` on RDS's own `/aws/rds/` log groups, `logs:DescribeLogGroups` |
| Reads snapshots, automated backups and pending maintenance | `rds:DescribeDBSnapshots`, `rds:DescribeDBClusterSnapshots`, `rds:DescribeDBInstanceAutomatedBackups`, `rds:DescribePendingMaintenanceActions` |
| Reboots, fails over and takes a snapshot when someone allowed asks | `rds:RebootDBInstance`, `rds:FailoverDBCluster`, `rds:CreateDBSnapshot`, `rds:CreateDBClusterSnapshot` |

A connection made before RDS Operations existed needs its grant applied again, with **Update the Grant**.

Planton acts only on databases it deployed: it reads the database afresh and confirms it is the one Planton deployed before it acts. RDS Operations holds no Secrets Manager read, no `rds-db:connect` and no Data API call, so the RDS page never signs in to a database or runs a query in it. It holds no action that changes a database's settings either.

## When It Can't Be Done

A refusal from AWS names the action the connection's grant lacks, and says who can fix it. **Update the Grant** opens the connection's grant, where an Organization Owner or Infrastructure Admin adds RDS Operations; granting someone a Planton role doesn't fix it. When AWS throttles your account's reads, the page says so and reads the database less often.

When RDS refuses an act in the database's state now (a reboot while it backs up, a second failover), RDS's own message is shown, and the page reads the database again to say what RDS sees. A component that isn't deployed yet says so, with a link to it. A database deleted outside Planton reads **Deleted Outside Planton**, with where AWS may have kept its backups or a final snapshot, and **Restore to a New Database**.
