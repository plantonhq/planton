---
title: Working in a DynamoDB Table Through Planton
description: An Amazon DynamoDB table Planton deployed (an AwsDynamodb), read without an AWS login. Covers whether it is healthy and why not (throttling by cause and place), its settings, capacity and indexes, its CloudWatch charts, reading its items (a query or a scan Planton builds, one item, counting items now), its backups and how far back it can be restored, taking a backup, restoring to a new table, its replicas, who may do what (DynamoDB Viewer, DynamoDB Reader, Developer, the protected edge, the agent rule), the Access Log, the MCP tools, and what to tell a wary person. Read when someone asks whether a table is throttled and why, what is in it, whether an item was written, how many items it holds, whether it can be restored and to when, to back it up, where its replicas are, who read it, or who may do what on it.
---

# Working in a DynamoDB Table Through Planton

A person asks whether a table is healthy, why it throttles, what is in it, whether an item was written, how far back it can be restored, to back it up, or who read it. Planton answers without an AWS login: through `planton dynamodb` on the CLI arm, through the platform's DynamoDB tools on the platform-tools arm. Each look, read and backup is judged in the environment of the component that deploys the table, and written to the organization's Access Log before AWS is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every act here obeys.

## Name the table once

A table is named by the infra component that deploys it:

- `-r AwsDynamodb/<slug> --env <env>`, or the whole `-r <org>/<env>/AwsDynamodb/<slug>`, or the component's id. In a script, write the whole form.
- Its slug or its ARN as the first argument (`planton dynamodb describe-table orders --env prod`, or `arn:aws:dynamodb:us-east-1:123456789012:table/orders`).

On the platform-tools arm, `find_dynamodb_tables` lists the tables; `get_dynamodb_table` takes `org`, `env` and `slug`. A component not deployed yet, torn down, or whose table was deleted or recreated outside Planton is said so, and nothing in AWS is read for it.

## Look: is it healthy?

```bash
planton dynamodb ls
planton dynamodb describe-table orders --env prod
planton dynamodb metrics -r AwsDynamodb/orders --env prod --range 3h
```

- `describe-table` leads with the health line over the last hour: Healthy, Throttled, System Errors, Not Active, or Last Hour Unknown when CloudWatch couldn't be read (never called healthy). Throttling is counted in throttle events, at the place with the most (the table or a global index, which throttles the table's writes too), with DynamoDB's own cause: provisioned capacity, a hot partition, the on-demand maximum, or the account's limit. The cause decides the fix: a hot partition isn't fixed by more capacity.
- Then General Information: keys, capacity as AWS holds it now ("Provisioned · 5 read, 5 write (no autoscaling)", "On-demand"), the item count and size (AWS updates both about every six hours), table class, deletion protection, encryption; its settings, indexes, streams, replicas and resource policy.
- `metrics` (`--range 1h|3h|12h|1d|3d|1w`) reads the DynamoDB console's chart groups from CloudWatch, with how many keys Contributor Insights ranked (counts only). Planton stores no metrics.
- Capacity, indexes, time to live, streams, recovery, encryption, protection and replicas change through the component, never here.

## Read items

Reading items is its own permission, Read Items, because a table's items are its data. Planton builds every read: there is no PartiQL and no free text. The flags are `aws dynamodb`'s own, so a command the person already has works as written.

```bash
planton dynamodb query orders --env prod \
  --key-condition-expression "customerId = :c AND begins_with(orderDate, :d)" \
  --expression-attribute-values '{":c":{"S":"c-77"},":d":{"S":"2026-12"}}'
planton dynamodb query orders --env prod --index-name GSI1 \
  --key-condition-expression "#s = :s" --expression-attribute-names '{"#s":"status"}' \
  --expression-attribute-values '{":s":{"S":"SHIPPED"}}' --no-scan-index-forward
planton dynamodb get-item orders --env prod --key '{"customerId":{"S":"c-77"},"orderDate":{"S":"2026-12-30#o-1042"}}'
planton dynamodb scan orders --env prod --filter-expression "attribute_exists(refund)"
planton dynamodb count orders --env prod
```

- **Query first.** A query reads one partition key value (always `=`) and at most one sort key condition (`=`, `<`, `<=`, `>`, `>=`, `BETWEEN`, `begins_with`). A scan reads the whole table or index in no order, up to 1 MB a page, and consumes capacity for everything it passes. Say so before you scan a provisioned table: it competes with the person's app.
- **Filters** (`--filter-expression`) are comparisons, `BETWEEN`, `begins_with`, `contains`, `attribute_exists` and `attribute_not_exists`, joined by `AND`. DynamoDB applies them after it reads, so a filter never lowers what a read costs. `OR`, `NOT` and nesting are refused by name; split the question instead.
- **Pages.** Each command prints up to 50 items and DynamoDB's own cost line ("50 returned · 50 scanned · 100% efficient · 6.5 RCUs"), and a next token. Pass it back with `--starting-token`. A page can return fewer items, even none, with more behind it: only an empty token ends the read.
- **Values** print in DynamoDB's own AttributeValue JSON with `-o json`. Numbers stay exact, as text.
- **`count`** counts the items now by scanning the whole table in stretches. Say its cost first: it consumes the read capacity of a full scan.
- **Writes the CLI to a file, never to chat.** When an agent reads items for a person, write them to the workspace (`-o json > items.json`) and summarize; don't paste a customer's data into the conversation.
- Changing items isn't offered yet.

## Backups and restoring to a new table

```bash
planton dynamodb list-backups orders --env prod
planton dynamodb create-backup orders --env prod --backup-name orders-before-v2-migration --reason "Before the v2 migration"
```

- `describe-table` shows point-in-time recovery and its window: how far back a restore can reach now. `list-backups` lists the table's backups (on-demand, system and AWS Backup's), newest first, with their size once DynamoDB measures it.
- **`create-backup`** takes an on-demand backup. It is kept until someone deletes it, after the table too, and is billed as backup storage; Planton never deletes a backup. It asks first; `--yes` is the yes ahead of time, and without a terminal it refuses unless `--yes` was given. Ask the person before you add `--yes`. A protected environment asks why: add `--reason "<why>"`.
- **A restore makes a new table.** It never changes the source. Start from the source component's manifest (`planton get AwsDynamodb orders`), name the new one, and give it one restore source: `spec.restoreSourceName` (the source table's name, same account and region) or `spec.restoreSourceTableArn` with `restoreToLatestTime: true` or a `restoreDateTime` inside the window in RFC 3339 UTC (`2026-12-30T08:35:00Z`); or `spec.restoreBackupArn` for a backup. Keep the source's key schema, attribute definitions and indexes in the copy, exactly as they are: AWS restores them, and a restored table whose manifest leaves out a local index can't be planned again. Remove the source's restore fields, replicas, resource policy and Kinesis destination from the copy. Show the plan and apply it on the person's yes, as any new component. Ask which time zone the person means; restore times are UTC.
- In the console, **Restore to a New Table** on the Backups tab opens the kind's create wizard as a restore of this table, with the source's settings filled in.

## Replicas

`describe-table` lists a global table's replicas (region, status, how it replicates, a replica's read autoscaling), its global table version, and a strongly consistent table's witness. Regions are added and removed in the component.

## Who may do what

Each act on a DynamoDB table is its own permission, held in an environment: **Look** (health, settings, capacity, indexes, charts, backups, replicas, policy), **Read Items** (a query, a scan, one item, counting items now, which keys Contributor Insights ranked) and **Back Up**.

| Role | Look | Read Items | Back Up |
|---|---|---|---|
| DynamoDB Viewer | Yes | | |
| DynamoDB Reader | Yes | Yes | |
| Developer | Yes | Yes | Yes |
| Organization Owner | Yes | Yes | Yes |
| Infrastructure Admin, Auditor, Release Approver | Yes | | |

- **A protected environment stops organization-wide Back Up.** A role granted on the organization still looks and reads items in a protected environment, but backs up there only when granted on that environment itself.
- **A key made for a coding agent** looks and reads items wherever its holder may, reading items through the CLI only; no MCP tool returns an item. It never takes a backup: a backup bills every month and Planton never deletes one, so a person decides. A refusal says so; do not look for another way in.
- **A refusal by Planton** names the role that is missing and who can grant it there. Relay it.
- **Granting a role** is the person's (an Access Admin or an Organization Owner):

  ```bash
  planton grant dynamodb-reader --to team/support --env staging
  ```

## Who did what: the Access Log

```bash
planton dynamodb access-log orders --env prod --since 168h
planton dynamodb access-log --act read-items --person maya@acme.example
```

Planton writes each look, read and backup as an Access Log line before AWS is asked, and an act whose line can't be written doesn't happen. A Read Items line names the question (query or scan, the index, the key and filter attribute names with their operators, the page), never a key's value or an item: a partition key is often a customer. The same person asking the same page of the same question within ten minutes adds to one line. A Back Up line names the backup and the reason. `--act` takes `look`, `read-items` or `back-up`. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## The platform-tools arm

| Tool | What it answers |
|---|---|
| `find_dynamodb_tables` | The organization's DynamoDB tables Planton deploys |
| `get_dynamodb_table` | `part`: settings, indexes, metrics, backups or global-tables |
| `list_dynamodb_access_entries` | The Access Log's DynamoDB lines |

Every tool only looks. Items are read through the CLI, never an MCP tool, and backups are taken through the CLI after the person's yes.

## When AWS refuses

"AWS refused … dynamodb:Query" (or `Scan`, `GetItem`, `ListBackups`, `CreateBackup`) means the connection's grant lacks the newest Amazon DynamoDB Operations: an Owner or Infrastructure Admin uses Update the Grant on the connection. No Planton role fixes it. "AWS is throttling reads" means the account's own DynamoDB API limits are spent; ask again shortly.

## When the person is wary

- **"Can someone read our customers' data through this?"** Only people who hold Read Items in the table's environment, and each page they read is an Access Log line naming the question, never the values.
- **"Does reading cost us?"** Each page says the read capacity it consumed. A scan reads the whole table; a query reads only what it returns.
- **"Can Planton change the table behind our back?"** No. Capacity, indexes, streams, time to live, recovery and replicas change only through the component and its plan. Planton never writes an item here, and never deletes a backup.
- **"How do I cut it off?"** Remove a person's or team's role grant in Planton. Narrow or delete the connection's role in their own AWS account to stop Planton reaching the table at all.
