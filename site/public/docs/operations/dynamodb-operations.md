---
title: "Amazon DynamoDB Tables"
description: "Work with the DynamoDB tables Planton deployed: health and throttling, reading and changing items safely, backups and restores, and a record of every act"
icon: aws
order: 22
tags:
  - Cloud Ops
  - AWS
  - DynamoDB
  - Access Log
---

# Amazon DynamoDB Tables

Your team works with the DynamoDB tables Planton deployed from Planton instead of the AWS console. Nobody needs an AWS sign-in. Each person and each coding agent sees and does only what their role allows in the table's environment, and every act is written down before it reaches DynamoDB. The console, Planton Desktop and the `planton aws dynamodb` commands do the same things, and the commands take `aws dynamodb`'s own flags.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner]
  R --> D[Your DynamoDB table]
```

## Open a Table

A table opens from its [infra component](/docs/infrastructure/infra-components)'s page with **Open in Amazon DynamoDB**. Its page leads with the table's name, its region, its account, and the component that deploys it. Its tabs follow the DynamoDB console's order: **Settings**, **Indexes**, **Explore Items**, **Monitor**, **Global Tables**, **Backups**, **Exports and Streams**, **Permissions** and **Access Log**.

From the terminal, name a table by its component's slug, by its ARN, or with `-r`:

```bash
planton aws dynamodb ls
planton aws dynamodb describe-table orders --env prod
planton aws dynamodb describe-table -r AwsDynamodb/orders --env prod
```

## Is It Healthy

**Settings** opens on a health line for the last hour: *Healthy*, *Throttled*, *System Errors* or *Not Active*. Throttling is counted in throttle events, with the place that throttled (the table, or a global index, which slows the table's writes too) and DynamoDB's own cause: provisioned capacity, a hot partition, the on-demand maximum, or the account's limit. The cause decides the fix; more capacity doesn't cure a hot partition.

Below it, the table as AWS holds it now: its keys, capacity ("Provisioned · 5 read, 5 write (no autoscaling)", or "On-demand"), its item count and size (AWS updates both about every six hours), table class, deletion protection, encryption, point-in-time recovery, time to live, its stream and Contributor Insights. **Indexes** lists each index's keys, projection, status and capacity. **Monitor** draws the console's chart groups from CloudWatch: capacity against what is provisioned, throttle events by cause, latency by operation, and conditional writes "rejected by your condition".

```bash
planton aws dynamodb metrics -r AwsDynamodb/orders --env prod --range 3h
```

What the table declares (capacity, indexes, time to live, streams, recovery, encryption, protection and replicas) changes through its component. Each setting's **Change in the Component** opens it there.

## Read Items

**Explore Items** opens on a question, never an automatic scan: a query by the table's partition key, with one sort key condition, filters, an index and a direction. A scan is your choice, and the page says first what it reads: the whole table, in no order. Each page holds up to 50 items with DynamoDB's own cost line: items returned, items scanned, how efficient the read was and the read units it consumed. A page can return fewer items, even none, with more behind it; **Next 50** reads on until DynamoDB says it's the end. Lists, maps and sets read as data, and an opened item shows its DynamoDB JSON on demand.

Planton builds every read. There is no PartiQL and no free query text, so what a read can reach is always what the question says.

```bash
planton aws dynamodb query orders --env prod \
  --key-condition-expression "customerId = :c AND begins_with(orderDate, :d)" \
  --expression-attribute-values '{":c":{"S":"c-77"},":d":{"S":"2026-12"}}'
planton aws dynamodb get-item orders --env prod --key '{"customerId":{"S":"c-77"},"orderDate":{"S":"2026-12-30#o-1042"}}'
planton aws dynamodb scan orders --env prod --filter-expression "attribute_exists(refund)"
planton aws dynamodb count orders --env prod
```

`count` counts the items now by reading the whole table, and says what that costs first.

## Change Items Safely

Planton never writes an item blind: a create never replaces an item, an edit lands only if every attribute it changes still holds the value you read, and a delete lands only if the whole item is as you opened it. Your edit never overwrites a teammate's or your application's change to the same attribute.

```mermaid
flowchart LR
  A[Read the item] --> B[Review Changes: the diff]
  B -->|you agree| C{Still as you read it?}
  C -->|yes| D[Saved]
  C -->|no| E[Changed since you read it: nothing written]
```

- **Create Item** writes a new item only when no item holds its key. It never replaces one, unlike `aws dynamodb put-item`.
- **Edit**, on an opened item, changes only the attributes you changed. Each must still hold the value you read, and the item must still exist, so a deleted item is never brought back. A change your application made meanwhile to another attribute is kept: your edit lands beside it. When the item keeps a Number attribute named exactly `version`, the edit also lands only if it is unchanged, and raises it by one, so an application that checks its own `version` before writing sees your change. An attribute with any other name (`ver`, `_version`) is left alone.
- **Delete**, on an opened item, deletes it only if it is unchanged since you opened it.
- **Review Changes** shows every attribute before and after, with its type, before anything is saved. A number that turned into a string shows there.
- **When someone changed the item first,** nothing is written. The page shows the item as it is now beside your change, and you reapply or discard.

From the terminal: `put-item`, `update-item` and `delete-item` take `aws dynamodb`'s own flags, but they behave the safe way above, which differs from the AWS CLI: `put-item` never replaces an item, and `update-item` only sets or removes whole attributes. Each reads the item first, prints the change before and after, and asks:

```bash
planton aws dynamodb put-item orders --env staging \
  --item '{"customerId":{"S":"c-77"},"orderDate":{"S":"2027-01-02#o-1100"},"status":{"S":"NEW"}}'
planton aws dynamodb update-item orders --env staging \
  --key '{"customerId":{"S":"c-77"},"orderDate":{"S":"2027-01-02#o-1100"}}' \
  --update-expression "SET #s = :s REMOVE note" \
  --expression-attribute-names '{"#s":"status"}' --expression-attribute-values '{":s":{"S":"SHIPPED"}}'
planton aws dynamodb delete-item orders --env staging \
  --key '{"customerId":{"S":"c-77"},"orderDate":{"S":"2027-01-02#o-1100"}}'
```

An update sets a top-level attribute whole (`SET name = :value`) or removes it (`REMOVE name`). A nested path, arithmetic, `ADD` and `DELETE` are refused before anything is read, naming the `SET` that does the same. A key's attributes can't be edited: create the item under its new key and delete the old one. Each command asks first; `--yes` is that yes ahead of time. In a protected environment each asks why, and `--reason` answers. Bulk deletes are not offered.

## Backups and Restore

**Backups** shows how far back point-in-time recovery reaches now, or that it's off, and lists the table's backups: on-demand, the ones DynamoDB keeps, and AWS Backup's, with their size once DynamoDB measures it. **Back Up Now** takes an on-demand backup. It is kept until someone deletes it, even after the table, and is billed as backup storage. Planton never deletes a backup: it may be the only copy.

```bash
planton aws dynamodb list-backups orders --env prod
planton aws dynamodb create-backup orders --env prod --backup-name orders-before-v2 --reason "Before the v2 migration"
```

A restore makes a new table and never touches the source. **Restore to a New Table**, on Backups or on a backup's row, opens the create wizard for a new DynamoDB component with the source filled in: a point in time inside the window, the latest restorable time, or a backup. The new component declares the source's keys, attributes and indexes exactly as the source has them, and carries its other settings, so the autoscaling, time to live, streams and protection that AWS leaves behind on a restore come back on the first deploy. In YAML, the restore source is one of `restoreSourceName`, `restoreSourceTableArn` or `restoreBackupArn`; a point-in-time source also names `restoreDateTime` (UTC) or `restoreToLatestTime: true`.

**Global Tables** lists the replicas, their status and replication latency. Regions are added and removed in the component.

## Who May Do What

| You want to | Console | CLI | Role in the table's environment |
|---|---|---|---|
| Look at health, settings, indexes, charts, backups and replicas | Settings, Indexes, Monitor, Global Tables, Backups | `planton aws dynamodb describe-table`, `metrics`, `list-backups` | AWS DynamoDB Viewer |
| Read items | Explore Items, Count Items Now | `planton aws dynamodb query`, `scan`, `get-item`, `count` | AWS DynamoDB Reader |
| Create, edit and delete items, and take a backup | Create Item, Edit, Delete, Back Up Now | `planton aws dynamodb put-item`, `update-item`, `delete-item`, `create-backup` | AWS DynamoDB Editor |

Each role includes the one above it: AWS DynamoDB Reader can also look, and AWS DynamoDB Editor can also look and read. A Developer seat in the environment reads items, changes them and backs up too. In a [protected environment](/docs/security/authentication-and-authorization#resource-hierarchy), changing items and backing up are held back from grants made on the whole organization: only a grant made on that environment does them, and each asks why. **Access**, in the table's header, shows who can **Look**, **Read Items**, **Change Items** and **Back Up** there and where each grant was made; **Grant Access** starts a grant on AWS DynamoDB Viewer; pick AWS DynamoDB Reader or AWS DynamoDB Editor in its role list.

```bash
planton grant aws-dynamodb-editor --to maya@acme.example --env staging
planton grant aws-dynamodb-editor --to team/payments --env staging
```

## Coding Agents

A key made for a coding agent looks and reads items wherever its person may, reading items through the CLI only. It never changes an item or takes a backup: "Coding agents don't change a table's items or take its backups; a person with access can." An agent asked to change an item hands the command to its person. Planton's MCP tools list tables, describe them and read the Access Log; none returns an item.

## Who Did What: the Access Log

Every look, read, change and backup made through Planton is a line, written before DynamoDB is asked; an act whose line can't be written doesn't happen. A line says who, the coding agent they acted through, what, where and how it ended. A read names the question (query or scan, the index, the key and filter attribute names with their operators), never a value. A change names the operation and the names of the key's attributes and the attributes it changed, never their values: a partition key is often a customer. A change refused because the item had changed is its own line, and the reason is kept when one was asked.

Item changes and backups DynamoDB has made also appear in **Organization Activity** for the people who read every line, each opening its line. The table's **Access Log** tab lists its own lines; Owners, Infrastructure Admins and Auditors read everyone's, anyone else their own. Writes made outside Planton are in AWS CloudTrail.

```bash
planton aws dynamodb access-log orders --env prod --since 168h
planton aws dynamodb access-log orders --env prod --act change-items
```

## What Planton Needs in AWS

The table's AWS connection holds **Amazon DynamoDB Operations**: it describes the tables Planton deployed, their backups, capacity and CloudWatch metrics; reads items with Query, Scan and GetItem; writes items with PutItem, UpdateItem and DeleteItem; and takes backups with CreateBackup, each only when a person with the right role asks. There is no PartiQL action. Planton acts only on tables it deployed, and checks the table's Planton tag on every call. An older connection gains new actions through **Update the Grant** on the connection.
