---
title: Working in an RDS Database Through Planton
description: An Amazon RDS database Planton deployed (an AwsRdsInstance, or an AwsRdsCluster for Aurora or a Multi-AZ DB cluster), read and run without an AWS login. Covers its status, metrics, what is slow (Database Insights and SQL text), its logs, what changed (events), backups and maintenance, the acts (reboot, failover, snapshot), restoring to a new database, who may do what (AWS RDS Viewer, AWS RDS Operator, Developer, the protected edge, the agent rule, granting a role), the Access Log, the MCP tools, and what to tell a wary person. Read when someone asks how a database is doing, what is slow, what it logged, who changed it, whether it can be restored, to reboot, fail over or snapshot it, who did what to it, or who may do what on it.
---

# Working in an RDS Database Through Planton

A person asks how a database is doing, what is slow, what it logged, who changed it, whether it can be restored and to when, to reboot it, fail it over or snapshot it, or who did what to it in production. Planton answers all of it without an AWS login: through `planton aws rds` on the CLI arm, through the platform's RDS tools on the platform-tools arm. Each look, read and act is judged in the environment of the component that deploys the database, and written to the organization's Access Log before AWS is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every act here obeys.

## Name the database once

A database is named only by the infra component that deploys it, with `-r`. There is no positional form.

- `-r AwsRdsInstance/<slug> --env <env>` for a DB instance.
- `-r AwsRdsCluster/<slug> --env <env>` for an Aurora or Multi-AZ DB cluster.
- The whole `-r <org>/<env>/<Kind>/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_aws_rds_databases` lists the databases; every other tool takes `org`, `env`, `kind` and `slug`.

A component not deployed yet, torn down, or whose database was deleted or recreated outside Planton is said so, and nothing in AWS is read for it.

## Look: is it healthy?

```bash
planton aws rds status -r AwsRdsInstance/orders-db --env prod
planton aws rds status -r acme/prod/AwsRdsCluster/orders-db
planton aws rds metrics -r AwsRdsCluster/orders-db --env prod --range 1d
```

- `status` opens with the database's health: one verdict Planton's control plane judges, in RDS's words, with a title and the sentence Planton writes ("Storage Nearly Full · 46 of 50 GiB used. When it runs out, RDS stops the database taking writes…"). The console, the CLI and `get_aws_rds_database` print that same verdict, so they never disagree. Then its engine and version, its class with its vCPUs and memory ("limit unknown" for a class with no EC2 twin), Multi-AZ and zones, storage, the endpoint, the master username and the Secrets Manager secret's ARN (never the password), read replicas, and RDS's newest events.
- **A cluster lists each instance with the role AWS gives it now.** Roles move on a failover, so never read the writer from an instance's name.

### How the health is judged

Planton judges the database on every read, from RDS's record and CloudWatch's last hour, and keeps nothing. The order is the judgment:

1. A state RDS names that means it isn't serving: creating, starting, stopping, stopped, rebooting, failing over, failed, storage full.
2. A limit it has reached. Storage, the fill forecast and CPU are the same for every SQL database Planton judges (RDS, Cloud SQL, Azure PostgreSQL and MySQL); the replication slot and the capacity maximum are RDS's own:
   - storage at or above 90% used (measured against storage autoscaling's ceiling when autoscaling is on);
   - storage that fills within 14 days at the last week's pace ("Storage Filling", with the date);
   - on RDS for PostgreSQL, a replication slot holding transaction logs: the logs take 10% or more of the storage and the oldest slot is at least 1 GiB behind (a consumer that stopped reading a slot keeps its logs until the disk fills);
   - an Aurora Serverless v2 instance at its capacity maximum;
   - CPU at or above 85% for at least 5 minutes.
3. RDS changing it as someone asked (modifying).
4. Otherwise healthy, but only when CloudWatch's hour was read.

Some things follow from that:
- **Aurora has no storage check.** Aurora grows its own volume. A cluster's instances are judged one by one, writer first, and the worst is named.
- **Stopped is idle, not failing.** RDS keeps no record of whether a stop was meant. The verdict says when AWS starts it again, which is 7 days after the stop.
- **A read Planton couldn't make is said, never guessed.** If CloudWatch refused or didn't answer in time, the verdict says "not judged" with the reason. States the record itself proves, like stopped or storage full, are still judged.
- **Every verdict carries the shared scale**: failing, needs attention, in progress, healthy, idle or unknown. Failing means it refuses or loses work now (failed, storage full). Attention means a limit. The words are RDS's; the scale is what every Planton health judgment shares.
- `metrics` (`--range 1h|3h|12h|1d|5d`, 1h by default) reads CloudWatch's metrics grouped as the RDS console's Monitoring tab groups them. Database load appears only while Performance Insights is on. Planton stores no metrics: each answer is read live.

## What is slow: Database Insights and SQL text

```bash
planton aws rds insights -r AwsRdsInstance/orders-db --env prod --range 3h
planton aws rds insights -r AwsRdsCluster/orders-db --env prod --db-instance orders-db-2
planton aws rds sql-text -r AwsRdsInstance/orders-db --env prod B50FB5FEA94888AE772EF8B5F2EB5A3E636C3D40 --db-instance orders-db
```

- `insights` (`--range 15m|1h|3h|12h`, 1h by default; on a cluster `--db-instance`, the writer now by default) reads Database Insights: the load against the instance's vCPUs, what it waited on (CPU, `Lock:relation`, `IO:DataFileRead`), and the statements, client hosts and database users behind it.
- **Statements are tokenized:** values are replaced by `?`, and each statement carries its digest id.
- `sql-text <digest-id> --db-instance <id>` reads the statements behind one digest with their values. `--db-instance` is required, because a digest ran on one instance; `insights` names the instance with each statement and prints this command. `--range` is the range the digest was read over.
- Performance Insights off is said, with the component field that turns it on: `spec.performanceInsightsEnabled: true` (the answer names it `performance_insights_enabled`). Standard mode is free and keeps 7 days.

Reading SQL text is its own permission, Read SQL Text, because values can be anything an application sends: an email, an id, a token.

## What it logged

```bash
planton aws rds logs -r AwsRdsInstance/orders-db --env staging
planton aws rds logs -r AwsRdsInstance/orders-db --env staging --since 1h --grep 'duration|still waiting' -f
planton aws rds logs -r acme/staging/AwsRdsCluster/orders-db --db-instance orders-db-2
planton aws rds logs -r AwsRdsInstance/shop-db --env staging --type slowquery --since-time 2026-12-26T09:00:00Z --until 2026-12-26T10:00:00Z
```

`planton aws rds logs` prints a log RDS exports to CloudWatch Logs, word for word, PostgreSQL's or MySQL's line prefix included.

- `--type` names the log by RDS's export name: postgresql, error, slowquery, general, audit, upgrade. Without it, the engine's main log: postgresql for PostgreSQL, error for MySQL and MariaDB.
- `--db-instance` reads one of a cluster's instances; otherwise each line names its instance.
- `--since`, `--since-time`, `--until`, `--tail` (the newest lines, 500 by default, up to 5,000) and `--grep` (RE2, over the whole range; `(?i)` for any case) work as `planton aws ecs logs` takes them. `-f` keeps reading live. `-o json` writes one object per line.
- **A log the database doesn't export is said,** with the logs it does export and the component field that turns the export on (`spec.enabledCloudwatchLogsExports`), never as "no lines".
- A slow statement's `duration:` line and a lock wait are in the postgresql log only when the database's parameters log them (`log_min_duration_statement`, `log_lock_waits`).

Reading a log is its own permission, Read Logs, because a log holds statements with their values, client addresses and users.

## What changed: events

```bash
planton aws rds events -r AwsRdsInstance/orders-db --env prod --since 7d
```

`events` (`--since 1h|12h|1d|7d|14d`, 1d by default; RDS keeps 14 days) prints RDS's events newest first, in RDS's words, grouped by what Planton knows of their cause:

- "<who> deployed <slug>", when a Planton change to the component was applying, with its infra job.
- "Rebooted through Planton", "Rebooted with failover through Planton", "Failed over through Planton" or "Snapshot taken through Planton", for an event one of Planton's acts caused, with its Access Log line.
- "During RDS's daily backup window" or "During RDS's weekly maintenance window".
- "Not from a Planton change".

**RDS's events never name who.** For an act through Planton, the event names its Access Log line, and that line names the person and the reason ([below](#who-did-what-the-access-log)). For "Not from a Planton change", Planton can't say who and you never guess: the caller of RDS's API is in the account's own AWS CloudTrail, which the person reads in AWS.

## Backups and maintenance

```bash
planton aws rds backups -r AwsRdsInstance/orders-db --env prod
planton aws rds maintenance -r AwsRdsInstance/orders-db --env prod
```

- `backups` prints the span a point-in-time restore can reach, how long RDS keeps automated backups and when it takes them, and the database's own snapshots (automated and manual), newest first. Only the live database's snapshots are shown, never those of a database deleted earlier under the same name.
- `maintenance` prints the weekly maintenance window, whether each instance takes minor version upgrades on its own, and what RDS has pending, in its words, with when it applies. Applying it now happens in AWS.
- Retention, the backup window, the maintenance window and minor upgrades change in the component.

## The acts: reboot, failover, snapshot

Each act changes what runs in the person's AWS account. Before: say what the act will do and what it won't (nothing the database declares changes), then ask. During: say which command you are running. After: say what RDS answered (the status it moved to, the snapshot it started). `cloud.exploration.md` has the consent rules.

```bash
planton aws rds reboot -r AwsRdsInstance/orders-db --env staging
planton aws rds reboot -r AwsRdsInstance/orders-db --env staging --fail-over
planton aws rds reboot -r AwsRdsCluster/orders-db --env prod --db-instance orders-db-reader --reason "Clear the stuck lock"
planton aws rds failover -r AwsRdsCluster/orders-db --env staging
planton aws rds snapshot -r AwsRdsInstance/orders-db --env prod --name orders-db-before-migration --reason "Before Friday's migration"
```

- **Reboot.** `reboot` restarts a DB instance, or one of a cluster's instances. On a cluster `--db-instance` is required (a cluster reboots one instance at a time; `status` lists them). `--fail-over` fails a Multi-AZ DB instance over to its standby as it reboots. The instance is unavailable while it restarts, usually about a minute.
- **Failover.** `failover` is for a cluster only: RDS promotes a reader to writer, by each reader's failover priority, and restarts the old writer as a reader. Writes stop for the seconds it takes. A DB instance on its own doesn't fail over: reboot a Multi-AZ one with `--fail-over` instead.
- **Snapshot.** `snapshot` takes a manual snapshot. `--name` names it (letters, digits and hyphens, starting with a letter); left out, it is the component's slug and the time in UTC. A manual snapshot is kept until someone deletes it, after the database too, and is billed as backup storage.
- **Each asks first.** `--yes` is the yes ahead of time; without a terminal the act refuses unless `--yes` was given. Ask the person before you add `--yes`.
- **A protected environment asks why.** Add `--reason "<why>"`. The reason is kept on the Access Log line.
- **RDS refusing in the database's state now** (a reboot while it backs up, a second failover, a cluster with no reader) is its own sentence, in RDS's words. Wait as it says.
- `-o json` writes what RDS answered.

**What never happens through these acts:** the class, storage, engine version, log exports, backups and windows don't change. Those are what the database declares, and they change only through its component, so its plan and approvals run.

## Restore to a new database

A restore makes a new database. It never changes the source.

1. Read `planton aws rds backups` for the restore window and the snapshots. Ask which time zone the person means; restore times are UTC.
2. Start from the source component's own manifest (`planton get AwsRdsInstance orders-db`, or `AwsRdsCluster`): copy its spec, so the new database keeps the source's network, class and parameter groups wired as they are (`valueFrom`, never pasted ids). Name it anew.
3. Give it one restore source:
   - **A point in time:** `spec.restoreToPointInTime`. On an instance, the source is `sourceDbiResourceId`, the source component's `resource_id` output (`status.outputs.resource_id` in the same manifest), with `useLatestRestorableTime: true` or a `restoreTime` inside the window, in RFC 3339 UTC (`2026-12-26T08:30:00Z`). On a cluster, the source is `sourceClusterResourceId`, with `useLatestRestorableTime: true` or a `restoreToTime`.
   - **A snapshot:** `spec.snapshotIdentifier`.
4. Leave `dbName` out of an instance's restore: RDS refuses it beside a restore source.
5. Show the plan and apply it on the person's yes, as any new component. The restored database is a database of its own: it costs what its class costs until it is torn down, and with `manageMasterUserPassword` it gets its own secret. Once the person has what they need, offer to tear it down.

```yaml
apiVersion: aws.planton.dev/v1alpha1
kind: AwsRdsInstance
metadata:
  name: orders-db-restored
spec:
  region: us-west-2
  subnetIds:
    - value: subnet-0a1b2c3d4e5f60718
    - value: subnet-0f1e2d3c4b5a69788
  securityGroupIds:
    - value: sg-0123456789abcdef0
  instanceClass: db.m6g.large
  finalSnapshotIdentifier: orders-db-restored-final
  restoreToPointInTime:
    sourceDbiResourceId: db-ABCDEFGHIJKLMNOPQRSTUVWXY0
    useLatestRestorableTime: true
```

Never change the source's restore fields. In the console, **Restore to a New Database…** on the Maintenance & Backups tab (or a snapshot's row) asks where to restore from, then opens the kind's create wizard as a restore of this database, where the new one is named and created.

## Who may do what

Each act on an RDS database is its own permission, held in an environment: **Look** (status, instances and their roles, events, metrics, Database Insights with statements tokenized), **Read SQL Text** (a statement with its values), **Read Logs** and **Operate** (reboot, failover, snapshot).

| Role | Look | Read SQL Text | Read Logs | Operate |
|---|---|---|---|---|
| AWS RDS Viewer | Yes | Yes | Yes | |
| AWS RDS Operator | Yes | Yes | Yes | Yes |
| Developer | Yes | Yes | Yes | Yes |
| Organization Owner | Yes | Yes | Yes | Yes |
| Infrastructure Admin, Auditor, Release Approver | Yes | | | |

- **A protected environment stops organization-wide Operate.** A role granted on the organization still looks, reads SQL text and reads logs in a protected environment, but operates there only when it is granted on that environment itself. Organization Owners are stopped the same way.
- **A key made for a coding agent** (made with `--for-agent`, marked Agent in the key lists) looks anywhere its holder may. It reads SQL text, reads logs and operates only where the environment isn't protected, even where its holder's role is granted on the protected environment. It operates through the CLI only: no MCP tool acts on a database. A refusal says so; do not look for another way in. An agent using the person's own sign-in or ordinary key is, to Planton, that person.
- **What the database declares** (class, storage, engine version, log exports, backups) is never an RDS role's: it changes through its component, under what every deploy asks.
- **A refusal by Planton** names the role that is missing and who can grant it there. Relay it.
- **Granting a role.** Granting is the person's: it takes the right to manage access (an Access Admin or an Organization Owner). Give them the command, which shows the role's rules and asks before it saves:

  ```bash
  planton grant aws-rds-viewer --to priya@acme.com --env staging
  planton grant aws-rds-operator --to team/data --env prod
  ```

  `--to` takes an email, `team/<slug>` or a principal id. Without `--env` the grant covers the whole organization, which a protected environment stops for Operate. `--until 30d --reason "<why>"` makes it expire. `planton role get aws-rds-operator` shows a role's rules. In the console, a person grants from the database's Access view, or from Grant Access on the environment's Access tab or on a member's page.

## Who did what: the Access Log

```bash
planton aws rds access-log --act operate --since 168h
planton aws rds access-log -r AwsRdsInstance/orders-db --env prod --person kofi@acme.example
planton aws rds access-log --env prod --act read-sql-text --since 2026-12-01
```

Planton writes each look, read of SQL text, read of a log and act as an Access Log line before AWS is asked, and an act whose line can't be written doesn't happen. Refusals are lines too. Each line says who acted and with which agent, the act, the database and instance, when, how it ended, and for an act the reason given. A Read SQL Text line names the digest and instance read, never the statement; a Read Logs line names the log, the instance and the range, never a line.

`planton aws rds access-log` lists the RDS lines, newest first. It narrows by database (`-r`, as every `planton aws rds` verb names it, or nothing for every database), act (`--act look|read-sql-text|read-logs|operate`), person (`--person`), environment (`--env`) and time (`--since`, `--until`: a duration such as `24h` or a date). The tool is `list_aws_rds_access_entries`.

Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own, and the answer says so. In the console, every runtime's lines are under Infrastructure, Access Log, and the database page's header has **Access Log**, narrowed to that database.

This is the answer to "who rebooted it?": RDS's events say an act came through Planton and name the line; the line names the person.

## The platform-tools arm

| Tool | What it answers |
|---|---|
| `find_aws_rds_databases` | The organization's RDS databases Planton deploys |
| `get_aws_rds_database` | `kind` AwsRdsInstance or AwsRdsCluster; `part`: overview (with `health`, the judged verdict: state, scale, sentence, facts), metrics, insights, events, backups or maintenance, with `range`, and `instance` for insights. An event's `made_by` is the Planton change, one of Planton's acts (`planton_act`), RDS's window, or unset |
| `read_aws_rds_sql_text` | The statements behind one digest with their values (`instance`, `digest_id`, `range`) |
| `read_aws_rds_logs` | The bounded log read (`log_type`, `instance_identifier`, `since`, `until`, `grep`, `max_lines`); history only, never live |
| `list_aws_rds_access_entries` | The Access Log's RDS lines |

Every tool only reads. Reboot, failover and snapshot have no tool: they run through the CLI, after the person's yes.

## When AWS refuses

- "AWS refused … rds:DescribeDBInstances" (or a Performance Insights action such as pi:DescribeDimensionKeys, a logs action such as logs:FilterLogEvents, or an act such as rds:RebootDBInstance) means the connection's grant lacks RDS Operations: an Owner or Infrastructure Admin uses Update the Grant on the connection. No Planton role fixes it.
- "AWS is throttling reads" means the account's own RDS API limits are spent; ask again shortly.

## When the person is wary

Educate and reassure with facts. Before a first look, say what Planton reads and that it changes nothing. Before an act, say what it does, what it never does, and that it waits for their yes. During, name the command. After, say what RDS answered and where the Access Log line is.

- **"What can Planton do in my AWS account?"** What the connection's RDS Operations grant allows, on databases Planton deployed: read the databases, their metrics, Database Insights, the logs they export, their backups, snapshots and pending maintenance; and reboot, fail over or take a snapshot only when someone allowed asks. The grant is a role in their own account, which they can read, narrow or delete.
- **"Does my team need AWS logins now?"** No. Planton reads and acts through the organization's AWS connection, from the runner that connection names. People and agents never get AWS credentials from Planton, and every act passes Planton's checks and its record.
- **"Can someone read our data through this?"** Planton has no SQL console and runs no query against the database, so no one reads table rows through Planton. RDS Operations, the grant the RDS view uses, holds no Secrets Manager read, no `rds-db:connect` and no Data API call; show the person the grant's documents (`planton connect aws --print-documents`) rather than asking them to take your word. Statement text and logs can carry values an application sent; those reach only people who hold Read SQL Text or Read Logs, and each read is an Access Log line.
- **"Can Planton change our database's size behind our back?"** No act in the RDS view changes what the database declares. Class, storage, engine version and backups change only when someone changes its component and deploys, with the plan and the environment's approvals. The deploy itself runs with the connection's deploy grant, which is a role in their own account.
- **"Will your agent change things in production?"** Not on its own. A key made for a coding agent looks in a protected environment and does nothing more there. Elsewhere it reboots, fails over or snapshots only through the CLI, never through an MCP tool, and you act only on the person's yes. It never changes what the database declares.
- **"Can we see what an agent did?"** Every look, read and act, and every refusal, is an Access Log line naming the person and the agent, written before AWS is asked, with the reason for an act in a protected environment.
- **"How do I cut it off?"** Remove a person's or team's role grant in Planton to stop them. Narrow or delete the connection's role in their own AWS account to stop Planton reaching the databases at all.
