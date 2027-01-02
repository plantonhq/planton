---
title: Working in a DynamoDB Table Through Planton
description: An Amazon DynamoDB table Planton deployed (an AwsDynamodb), read without an AWS login. Covers whether it is healthy and why not (throttling by cause and place), its settings, capacity and indexes, its CloudWatch charts, reading its items (a query or a scan Planton builds, one item, counting items now), changing items safely (put-item, update-item, delete-item: the diff, the conflict, consent, the reason), its backups and how far back it can be restored, taking a backup, restoring to a new table, its replicas, who may do what (AWS DynamoDB Viewer, AWS DynamoDB Reader, AWS DynamoDB Editor, Developer, the protected edge, the agent rule), the Access Log, the MCP tools, and what to tell a wary person. Read when someone asks whether a table is throttled and why, what is in it, whether an item was written, to create, fix or delete an item, how many items it holds, whether it can be restored and to when, to back it up, where its replicas are, who read it, who changed an item, or who may do what on it.
---

# Working in a DynamoDB Table Through Planton

A person asks whether a table is healthy, why it throttles, what is in it, whether an item was written, to fix an item, how far back it can be restored, to back it up, or who read or changed it. Planton answers without an AWS login: through `planton aws dynamodb` on the CLI arm, through the platform's DynamoDB tools on the platform-tools arm. Each look, read, change and backup is judged in the environment of the component that deploys the table, and written to the organization's Access Log before AWS is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every act here obeys.

## Name the table once

A table is named by the infra component that deploys it:

- `-r AwsDynamodb/<slug> --env <env>`, or the whole `-r <org>/<env>/AwsDynamodb/<slug>`, or the component's id. In a script, write the whole form.
- Its slug or its ARN as the first argument (`planton aws dynamodb describe-table orders --env prod`, or `arn:aws:dynamodb:us-east-1:123456789012:table/orders`).

On the platform-tools arm, `find_aws_dynamodb_tables` lists the tables; `get_aws_dynamodb_table` takes `org`, `env` and `slug`. A component not deployed yet, torn down, or whose table was deleted or recreated outside Planton is said so, and nothing in AWS is read for it.

## Look: is it healthy?

```bash
planton aws dynamodb ls
planton aws dynamodb describe-table orders --env prod
planton aws dynamodb metrics -r AwsDynamodb/orders --env prod --range 3h
```

- `describe-table` leads with the health line over the last hour: Healthy, Throttled, System Errors, Not Active, or Last Hour Unknown when CloudWatch couldn't be read (never called healthy). Throttling is counted in throttle events, at the place with the most (the table or a global index, which throttles the table's writes too), with DynamoDB's own cause: provisioned capacity, a hot partition, the on-demand maximum, or the account's limit. The cause decides the fix: a hot partition isn't fixed by more capacity.
- Then General Information: keys, capacity as AWS holds it now ("Provisioned · 5 read, 5 write (no autoscaling)", "On-demand"), the item count and size (AWS updates both about every six hours), table class, deletion protection, encryption; its settings, indexes, streams, replicas and resource policy.
- `metrics` (`--range 1h|3h|12h|1d|3d|1w`) reads the DynamoDB console's chart groups from CloudWatch, with how many keys Contributor Insights ranked (counts only). Planton stores no metrics.
- Capacity, indexes, time to live, streams, recovery, encryption, protection and replicas change through the component, never here.

## Read items

Reading items is its own permission, Read Items, because a table's items are its data. Planton builds every read: there is no PartiQL and no free text. The flags are `aws dynamodb`'s own, so a command the person already has works as written.

```bash
planton aws dynamodb query orders --env prod \
  --key-condition-expression "customerId = :c AND begins_with(orderDate, :d)" \
  --expression-attribute-values '{":c":{"S":"c-77"},":d":{"S":"2026-12"}}'
planton aws dynamodb query orders --env prod --index-name GSI1 \
  --key-condition-expression "#s = :s" --expression-attribute-names '{"#s":"status"}' \
  --expression-attribute-values '{":s":{"S":"SHIPPED"}}' --no-scan-index-forward
planton aws dynamodb get-item orders --env prod --key '{"customerId":{"S":"c-77"},"orderDate":{"S":"2026-12-30#o-1042"}}'
planton aws dynamodb scan orders --env prod --filter-expression "attribute_exists(refund)"
planton aws dynamodb count orders --env prod
```

- **Query first.** A query reads one partition key value (always `=`) and at most one sort key condition (`=`, `<`, `<=`, `>`, `>=`, `BETWEEN`, `begins_with`). A scan reads the whole table or index in no order, up to 1 MB a page, and consumes capacity for everything it passes. Say so before you scan a provisioned table: it competes with the person's app.
- **Filters** (`--filter-expression`) are comparisons, `BETWEEN`, `begins_with`, `contains`, `attribute_exists` and `attribute_not_exists`, joined by `AND`. DynamoDB applies them after it reads, so a filter never lowers what a read costs. `OR`, `NOT` and nesting are refused by name; split the question instead.
- **Pages.** Each command prints up to 50 items and DynamoDB's own cost line ("50 returned · 50 scanned · 100% efficient · 6.5 RCUs"), and a next token. Pass it back with `--starting-token`. A page can return fewer items, even none, with more behind it: only an empty token ends the read.
- **Values** print in DynamoDB's own AttributeValue JSON with `-o json`. Numbers stay exact, as text.
- **`count`** counts the items now by scanning the whole table in stretches. Say its cost first: it consumes the read capacity of a full scan.
- **Writes the CLI to a file, never to chat.** When an agent reads items for a person, write them to the workspace (`-o json > items.json`) and summarize; don't paste a customer's data into the conversation.

## Change items: the person's act

Creating, editing and deleting an item is its own permission, Change Items, and always a person's act. A coding agent is refused every write ("Coding agents don't change a table's items or take its backups; a person with access can."): prepare the command, explain it, and hand it to the person to run. Never look for another way in, and never write the item with `aws dynamodb` instead.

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

- **`put-item` only creates.** It writes the item only when no item holds its key, and never replaces one, unlike `aws dynamodb put-item`. When the key is taken it says so and the existing item is untouched: to change that item, use `update-item`.
- **`update-item` reads the item first, whole and strongly consistent, and prints the change before and after** for each attribute, with its type. It lands only if each changed attribute still holds the value it read and the item still exists; when the item holds a Number `version`, that must be unchanged too, and the edit raises it by one. An update sets a top-level attribute whole (`SET name = :value`) or removes it (`REMOVE name`). A nested path, arithmetic (`+`, `-`), `if_not_exists`, `list_append`, `ADD` and `DELETE` are refused before anything is read, naming the whole-attribute `SET` that does the same. A key attribute can't be edited: create the item under its new key, then delete the old one.
- **`delete-item`** deletes the item only if it is unchanged since it was read.
- **When the item changed since it was read,** nothing is written and the command says so. Read it again (`get-item`, to a file), tell the person what differs, and let them decide whether to run their change again. It is the item's news, never an error to retry blindly.
- **Consent and the reason.** Each write asks first; `--yes` is the yes ahead of time, and without a terminal it refuses unless `--yes` was given. A protected environment asks why: add `--reason "<why>"` in the person's words, which the Access Log line keeps.
- **Not offered:** bulk deletes, atomic counters, and `ADD` or `DELETE` on sets. Say so plainly; a person who needs them uses their own tools outside Planton.
- In the console, an opened item has **Edit** and **Delete**, and Explore Items has **Create Item**; **Review Changes** shows the same diff before anything is saved, and a conflict shows the item as it is now beside the person's change.

**Educate and reassure, every time.** Before: say which item, what will change (the diff), that it lands only if the item is still as read, and that it is an Access Log line naming attribute names, never values; then ask. During: say what the command is doing (reading the item, asking, writing). After: say what DynamoDB did, or that nothing was written because the item had changed, and what the person can do next.

## Backups and restoring to a new table

```bash
planton aws dynamodb list-backups orders --env prod
planton aws dynamodb create-backup orders --env prod --backup-name orders-before-v2-migration --reason "Before the v2 migration"
```

- `describe-table` shows point-in-time recovery and its window: how far back a restore can reach now. `list-backups` lists the table's backups (on-demand, system and AWS Backup's), newest first, with their size once DynamoDB measures it.
- **`create-backup`** takes an on-demand backup. It is kept until someone deletes it, after the table too, and is billed as backup storage; Planton never deletes a backup. It asks first; `--yes` is the yes ahead of time, and without a terminal it refuses unless `--yes` was given. Ask the person before you add `--yes`. A protected environment asks why: add `--reason "<why>"`.
- **A restore makes a new table.** It never changes the source. Start from the source component's manifest (`planton get AwsDynamodb orders`), name the new one, and give it one restore source: `spec.restoreSourceName` (the source table's name, same account and region) or `spec.restoreSourceTableArn` with `restoreToLatestTime: true` or a `restoreDateTime` inside the window in RFC 3339 UTC (`2026-12-30T08:35:00Z`); or `spec.restoreBackupArn` for a backup. Keep the source's key schema, attribute definitions and indexes in the copy, exactly as they are: AWS restores them, and a restored table whose manifest leaves out a local index can't be planned again. Remove the source's restore fields, replicas, resource policy and Kinesis destination from the copy. Show the plan and apply it on the person's yes, as any new component. Ask which time zone the person means; restore times are UTC.
- In the console, **Restore to a New Table** on the Backups tab opens the kind's create wizard as a restore of this table, with the source's settings filled in.

## Replicas

`describe-table` lists a global table's replicas (region, status, how it replicates, a replica's read autoscaling), its global table version, and a strongly consistent table's witness. Regions are added and removed in the component.

## Who may do what

Each act on a DynamoDB table is its own permission, held in an environment: **Look** (health, settings, capacity, indexes, charts, backups, replicas, policy), **Read Items** (a query, a scan, one item, counting items now, which keys Contributor Insights ranked), **Change Items** (create, edit, delete) and **Back Up**.

| Role | Look | Read Items | Change Items | Back Up |
|---|---|---|---|---|
| AWS DynamoDB Viewer | Yes | | | |
| AWS DynamoDB Reader | Yes | Yes | | |
| AWS DynamoDB Editor | Yes | Yes | Yes | Yes |
| Developer | Yes | Yes | Yes | Yes |
| Organization Owner | Yes | Yes | Yes | Yes |
| Infrastructure Admin, Auditor, Release Approver | Yes | | | |

- **A protected environment stops organization-wide Change Items and Back Up.** A role granted on the organization still looks and reads items in a protected environment, but changes items and backs up there only when granted on that environment itself, and each asks why.
- **A key made for a coding agent** looks and reads items wherever its holder may, reading items through the CLI only; no MCP tool returns an item. It never changes an item or takes a backup: a change to a table's data, or a backup that bills every month and that Planton never deletes, is a person's decision. A refusal says so; do not look for another way in.
- **A refusal by Planton** names the role that is missing and who can grant it there. Relay it.
- **Granting a role** is the person's (an Access Admin or an Organization Owner):

  ```bash
  planton grant aws-dynamodb-reader --to team/support --env staging
  planton grant aws-dynamodb-editor --to maya@acme.example --env staging
  ```

  `planton grant` prints what the role allows and asks before granting. Granted on an environment, AWS DynamoDB Editor changes items there even when it is protected; granted on the organization, it stops at protected environments.

## Who did what: the Access Log

```bash
planton aws dynamodb access-log orders --env prod --since 168h
planton aws dynamodb access-log --act read-items --person maya@acme.example
```

Planton writes each look, read, change and backup as an Access Log line before AWS is asked, and an act whose line can't be written doesn't happen. A Read Items line names the question (query or scan, the index, the key and filter attribute names with their operators, the page), never a key's value or an item: a partition key is often a customer. The same person asking the same page of the same question within ten minutes adds to one line. A Change Items or Delete Items line names the operation, the key's attribute names and the changed attributes' names, never their values, and the reason when one was asked; a change refused because the item had changed is its own line. A Back Up line names the backup and the reason. Changes and backups DynamoDB made also appear as cards in Organization Activity for the people who read every line. `--act` takes `look`, `read-items`, `change-items`, `delete-items` or `back-up`. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## The platform-tools arm

| Tool | What it answers |
|---|---|
| `find_aws_dynamodb_tables` | The organization's DynamoDB tables Planton deploys |
| `get_aws_dynamodb_table` | `part`: settings, indexes, metrics, backups or global-tables |
| `list_aws_dynamodb_access_entries` | The Access Log's DynamoDB lines |

Every tool only looks. Items are read through the CLI, never an MCP tool; no tool changes an item or takes a backup, which a person does through the CLI or the console.

## When AWS refuses

"AWS refused … dynamodb:Query" (or `Scan`, `GetItem`, `PutItem`, `UpdateItem`, `DeleteItem`, `ListBackups`, `CreateBackup`) means the connection's grant lacks the newest Amazon DynamoDB Operations: an Owner or Infrastructure Admin uses Update the Grant on the connection. No Planton role fixes it. "AWS is throttling reads" means the account's own DynamoDB API limits are spent; ask again shortly.

## When the person is wary

- **"Can someone read our customers' data through this?"** Only people who hold Read Items in the table's environment, and each page they read is an Access Log line naming the question, never the values.
- **"Does reading cost us?"** Each page says the read capacity it consumed. A scan reads the whole table; a query reads only what it returns.
- **"Can Planton change the table behind our back?"** No. Capacity, indexes, streams, time to live, recovery and replicas change only through the component and its plan. An item changes only when a person with Change Items asks, after seeing the diff, and never a coding agent. Planton never deletes a backup.
- **"Will my edit overwrite what the app just wrote?"** No. An edit lands only if each attribute it changes still holds the value read; otherwise nothing is written and the person sees the item as it is now. A create never replaces an item.
- **"Does the Access Log leak our data?"** No. A change's line names attribute names, never a key's or an attribute's value.
- **"How do I cut it off?"** Remove a person's or team's role grant in Planton. Narrow or delete the connection's role in their own AWS account to stop Planton reaching the table at all.
