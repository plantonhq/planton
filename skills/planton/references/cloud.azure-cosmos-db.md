---
title: Looking at Azure Cosmos DB Through Planton
description: An Azure Cosmos DB account Planton deployed (an AzureCosmosdbAccount, and an AzureCosmosdbSqlDatabase or AzureCosmosdbSqlContainer when a database or container has its own component), looked at without an Azure login or the account's keys. Covers the health line (throttled requests against Microsoft's 5%, a hot partition, server-side latency, availability, a region change), the Essentials, databases and containers with their partition keys, throughput and who declares each, Replicate data globally and the default consistency, who can read and change items through data roles and whether Planton can, Insights from Azure Monitor and why a serverless account has no partition chart, how far back a restore reaches, the Access Log, the MCP tools, who may look, and what a refusal means. Read when someone asks why their app gets 429s, which partition is hot, what a container's partition key is, who can reach items, how far back they can restore, or who looked.
---

# Looking at Azure Cosmos DB Through Planton

A person asks why their app keeps getting 429s, which partition is hot, what partition key a container uses, whether their app's identity can read items, or how far back they could restore after a bad deploy. Planton answers without an Azure login and without the account's keys: through `planton azure cosmosdb` on the CLI arm, through the platform's Cosmos DB tools on the platform-tools arm, and in the console with **Open in Azure Cosmos DB** on the component's page. Planton reads with the connection's Microsoft Entra ID sign-in. Each look is judged in the account component's environment (and a database's or container's own, for a view opened from one) and written to the organization's Access Log before Azure is asked. Nothing here reads an item or changes the account. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name the account once

- By its name or its endpoint, as its clients connect to it: `planton azure cosmosdb show cosmos-orders.documents.azure.com`, or `cosmos-orders`. Planton finds the AzureCosmosdbAccount component whose last deploy recorded it.
- By the component: `-r AzureCosmosdbAccount/<slug> --env <env>`, or one database's or container's own component, `-r AzureCosmosdbSqlDatabase/<slug>` or `AzureCosmosdbSqlContainer/<slug>`, which opens its account at its row. In a script, write the whole form, `-r <org>/<env>/<Kind>/<slug>`.
- `planton azure cosmosdb list` lists the accounts, databases and containers Planton deployed that you may see.

Never paste a connection string: it carries a key. `planton azure cosmosdb` refuses one before anything is asked.

On the platform-tools arm, `find_azure_cosmos_db_accounts` lists the components (`envs` narrows them), and `get_azure_cosmos_db_account` takes `org`, `env`, `kind` (AzureCosmosdbAccount by default) and `slug`, and `part`: overview (the default), containers, insights (with a `range`), regions, backup or data-access.

A component not deployed yet or torn down is said so, and Azure isn't asked. An account deleted and made again outside Planton, or carrying another component's tag, is refused: only the account the component deployed is shown. A point-in-time restore copies its source's tags, so Planton checks the account's ARM id and its tag together. A database or container no component declares is listed as "Not declared in Planton".

## Is it throttled?

```bash
planton azure cosmosdb show cosmos-orders
```

The health line leads, worst first, over Azure Monitor's last hour:

- **Not online:** the account is Creating, Deleting or Failed, in Azure's words.
- **Throttled:** the share of requests Azure answered 429, said against Microsoft's guidance that up to 5% is healthy: "25% of requests in the last hour were throttled (429)". A 429 means a partition ran out of request units; the SDK retries it, so the app sees latency before it sees errors.
- **Hot partition:** one partition key range at 100% of its request units. Throughput is split evenly across partitions, so one hot key range throttles while the account's total looks fine. The fix is a key that spreads the load, or more throughput; the key is fixed when the container is made.
- **Slow:** server-side latency above 10 milliseconds, Azure's read SLA.
- **Availability dropped:** Azure's newest hourly availability under 100%. It is hourly, never "now".
- **A region change in progress:** a region being added or removed. Azure holds other account changes until it finishes, which takes minutes.
- Otherwise **Healthy**, or **Idle** with no requests. Nothing is called healthy that Azure Monitor didn't answer.

Then the Essentials in the portal's words (Status, API, Capacity mode, Consistency, Regions with the write region, Backup, Keys, Public network access, Created), and the SQL databases and containers, each with its partition key, its throughput (manual or autoscale, on the database and shared by its containers, or on the container), its indexing in brief, and the component that declares it.

```bash
planton azure cosmosdb sql database list cosmos-orders
planton azure cosmosdb sql container list cosmos-orders --database-name shop
planton azure cosmosdb sql container show cosmos-orders --database-name shop --name orders
```

A container's page has its partition key path (up to three for a hierarchical key), its throughput, its indexing mode with the included and excluded paths and how many composite indexes it declares, and its time to live. An excluded path makes a filter on it scan every item in each partition it reads. Every setting changes through the component and a deploy, never behind Planton's back.

An account that doesn't speak the NoSQL API (MongoDB, Cassandra, Gremlin, Table) shows its Essentials and health only: Planton reads databases and containers for the NoSQL API.

## Where it runs

```bash
planton azure cosmosdb regions cosmos-orders
```

Each region with its failover priority, whether it takes writes, whether it is zone redundant and Azure's state for it, and the default consistency (with bounded staleness's bounds). A region Creating or Deleting is a change in progress.

## Who can reach items

```bash
planton azure cosmosdb sql role assignment list cosmos-orders
```

Cosmos DB lets an identity read or change items only through a data-plane role assignment on the account, a database or a container: Cosmos DB Built-in Data Reader, Built-in Data Contributor, or a custom role. Azure RBAC roles on the subscription don't reach items. The list shows each assignment with its role, the identity (by name when Planton's record knows it) and where it reaches, with the identity Planton reads as marked. Keys off means only those identities reach items at all.

An app that gets 403 with substatus 5301 has no data role; 5302 means its role can read but not write. A data role is declared with an AzureCosmosdbSqlRoleAssignment component, never assigned behind Planton's back.

## Insights

```bash
planton azure cosmosdb metrics cosmos-orders --range 24h
```

`--range 1h|24h|7d|30d` (1h by default), from Azure Monitor: requests by status code (429 is throttled), request units against provisioned throughput, normalized request unit consumption by partition key range, server-side latency, availability, and storage (data, index and item count). A split line keeps the busiest lines and says when it was cut.

- **A serverless account has no provisioned throughput or partition chart:** Azure Monitor emits neither for it. Each request is billed as used, so the request units line is the bill.
- **Item count and storage trail writes;** read them as trends, not as a count now.
- A line Azure Monitor reported nothing for says so, never zero.

On the platform-tools arm, `get_azure_cosmos_db_account` with `part: insights` and a `range`.

## How far back can I restore?

```bash
planton azure cosmosdb backup cosmos-orders
```

The backup policy: Periodic (an interval and a retention, restored only by Azure support) or Continuous (7 or 30 days, restored to any second inside the window). For a continuous account, the oldest restorable moment, account-wide and per region. A restore makes a new account: it is declared as a new AzureCosmosdbAccount with `create_mode: RESTORE`, the source's restorable account id and the moment, and it comes back without the source's network rules or data-role assignments, which are declared again.

## Who may look

Looking at an account (its health, its databases and containers, its data roles, Insights and the restore window) is one permission, held in the account component's environment, and for a view opened from a database or container component also in that component's. A protected environment doesn't stop it: Azure Cosmos DB Viewer, Developer, Organization Owner, Infrastructure Admin, Auditor and Release Approver all look. A key made for a coding agent looks wherever its holder may. Granting the role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant azure-cosmos-db-viewer --to priya@acme.com --env prod
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton azure cosmosdb access-log cosmos-orders --since 168h
```

Every look is a line in the organization's Access Log before Azure is asked, with who (and whether a coding agent acted), the account and the database or container looked at, the Azure subscription and resource group, the connection, and how it ended; never an item. A read whose line can't be written doesn't happen. `--person`, `--since`, `--until` and `--env` narrow it; on the platform-tools arm, `list_azure_cosmos_db_access_entries`. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When Azure refuses

"Azure refused … Microsoft.DocumentDB/databaseAccounts/read" (or its `sqlDatabases`, `containers`, `throughputSettings`, `sqlRoleAssignments` or `sqlRoleDefinitions` reads, `Microsoft.DocumentDB/locations/restorableDatabaseAccounts/read`, or `Microsoft.Insights/Metrics/Read`) means the connection's role in Azure lacks Azure Cosmos DB Operations. A connection granted everything already includes it in Planton's grant; its role in Azure changes when its setup runs again. Otherwise an Owner or Infrastructure Admin adds the use to the connection's grant. No Planton role fixes it. A part Azure refuses on its own (the role assignments, the charts, the restore window) is named while the rest reads. The Azure subscription not registered for Microsoft.DocumentDB is said so. Throttling of reads is said in Azure's words; ask again shortly.

## What this doesn't do

It never reads, queries, creates, changes or deletes an item, and never reads a key or connection string. Never route around that with the Azure portal's Data Explorer, `az cosmosdb keys list` or an SDK holding the account's key: tell the person what the view shows and leave item work to them.
