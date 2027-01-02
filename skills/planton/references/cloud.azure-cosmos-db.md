---
title: Azure Cosmos DB Through Planton
description: An Azure Cosmos DB account Planton deployed (an AzureCosmosdbAccount, and an AzureCosmosdbSqlDatabase or AzureCosmosdbSqlContainer when a database or container has its own component), looked at and read without an Azure login or the account's keys. Covers the health line (throttled requests against Microsoft's 5%, a hot partition, server-side latency, availability, a region change), the Essentials, databases and containers with their partition keys, throughput and who declares each, Replicate data globally and the default consistency, who can read and change items through data roles and whether Planton can, reading a container's items through a query Planton builds (what it costs in request units, items read against returned, and why a sort needs the partition key), Insights from Azure Monitor and why a serverless account has no partition chart, how far back a restore reaches, what changed in its databases and containers, and how a restore makes a new account, the Access Log, the MCP tools, who may look and read, and what a refusal means. Read when someone asks why their app gets 429s, which partition is hot, what a container's partition key is, whether their code wrote an item, who can reach items, how far back they can restore, or who looked.
---

# Azure Cosmos DB Through Planton

A person asks why their app keeps getting 429s, which partition is hot, what partition key a container uses, whether their code wrote the item it meant to, whether their app's identity can read items, or how far back they could restore after a bad deploy. Planton answers without an Azure login and without the account's keys: through `planton azure cosmosdb` on the CLI arm, through the platform's Cosmos DB tools on the platform-tools arm, and in the console with **Open in Azure Cosmos DB** on the component's page. Planton reads with the connection's Microsoft Entra ID sign-in. Each look, and each page of items read, is judged in the account component's environment (and a database's or container's own, for a view opened from one or a container read) and written to the organization's Access Log before Azure is asked. Items are read only through the data role the account declares for Planton's identity, never a key. Nothing here changes an item or the account. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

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

## Read a container's items

```bash
planton azure cosmosdb query cosmos-orders --container shop/orders --partition-key cust-0042 --order-by createdAt:desc
planton azure cosmosdb query cosmos-orders --container shop/orders --where 'status = shipped' --where 'total > 100'
planton azure cosmosdb item show o-00042 --container shop/orders --partition-key cust-0042
```

Planton builds the query from these choices, never from free query text, and sends it with its values as parameters. `--show-sql` prints the SQL it built, parameters apart from their values, ready for the person's code.

- **The partition key first.** Giving every level of the container's key (`--partition-key` once per level of a hierarchical key) reads one partition, the cheapest query Cosmos DB has. Fewer levels of a hierarchical key read across partitions, narrowed by the prefix. None reads every partition.
- **A sort needs the whole partition key.** `--order-by` orders inside one partition; across partitions Cosmos DB returns items in its own order, and Planton says so instead of sorting. Two properties sort only when a composite index of the container serves that pair, as Azure itself requires.
- **`--where 'path op value'`**, all joined by AND: `=`, `!=`, `<`, `<=`, `>`, `>=`, `in a,b`, `startswith`, `contains`, `defined`, `undefined`. A quoted value stays a string; numbers, `true`, `false` and `null` keep their JSON type, since Cosmos DB tells `"42"` from `42`. A filter on a path the indexing policy excludes scans every item of each partition it reads.
- **Every page says what it cost:** the request charge in RU, and the items Cosmos DB read against the items it returned ("Read 694 items to return 100"), its Query Stats. A page can hold fewer items than asked with more behind it; `--continuation` takes the next one, and `--max-items` reads on up to a count.
- **One item by its id and partition key** is a point read, about 1 RU. Without the partition key, `--where 'id = o-00042'` finds it across partitions.

When Planton holds no data role on the account, the read says so, with the way to give it one: an AzureCosmosdbSqlRoleAssignment naming Planton's identity (shown by `sql role assignment list`) with Cosmos DB Built-in Data Reader on the account, which the console's **Let Planton Read Items** opens filled in. The account's firewall refusing Planton's runner, and a query Azure refuses, are said in words. On the platform-tools arm no tool returns an item: items are read through the CLI.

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

The backup policy: Periodic (an interval and a retention, restored only by Azure support) or Continuous (7 or 30 days, restored to any second inside the window). For a continuous account, the oldest restorable moment, account-wide and per region, the restorable account id a restore names, and what changed in its databases and containers inside the window (each created, deleted, recreated or replaced, with when), which is how a person finds the moment just before something went wrong.

A restore makes a new account, never one restored in place: it is declared as a new AzureCosmosdbAccount with `create_mode: RESTORE`, `restore.source_cosmosdb_account_id` set to the restorable account id `backup` prints, `restore.restore_timestamp_in_utc` inside the window, continuous backup, and one region. Everything in the account at that moment comes back unless `restore.databases` names some. The new account's name is its own (3 to 44 lowercase letters, digits and hyphens), and it should declare the source's settings it must keep (keys off, network rules, consistency), since Azure restores data, not the source's component. It comes back without data-role assignments, so Planton reads its items only after one is declared again. In the console, **Restore to a New Account** on Backup & Restore opens the create wizard with all of this filled in.

## Who may look and read

Looking at an account (its health, its databases and containers, its data roles, Insights and the restore window) is one permission, held in the account component's environment, and for a view opened from a database or container component also in that component's. A protected environment doesn't stop it: Azure Cosmos DB Viewer, Developer, Organization Owner, Infrastructure Admin, Auditor and Release Approver all look. Reading items is another, held by Azure Cosmos DB Reader, Developer and the Organization Owner, asked in the account component's environment and, for a container its own component declares, in that one's too; an organization-wide grant reaches a protected environment, since a read changes nothing. A key made for a coding agent looks wherever its holder may, and reads items only outside protected environments. Granting a role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant azure-cosmos-db-viewer --to priya@acme.com --env prod
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton azure cosmosdb access-log cosmos-orders --since 168h
```

Every look, and every page of items read, is a line in the organization's Access Log before Azure is asked, with who (and whether a coding agent acted), the account and the database or container, the Azure subscription and resource group, the connection, and how it ended. A read names the question (the partition key's and filters' properties with their operators, the sort, the page), never a value or an item. `--act read-items` keeps only reads. A read whose line can't be written doesn't happen. `--person`, `--since`, `--until` and `--env` narrow it; on the platform-tools arm, `list_azure_cosmos_db_access_entries`. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When Azure refuses

"Azure refused … Microsoft.DocumentDB/databaseAccounts/read" (or its `sqlDatabases`, `containers`, `throughputSettings`, `sqlRoleAssignments` or `sqlRoleDefinitions` reads, `Microsoft.DocumentDB/locations/restorableDatabaseAccounts/read`, or `Microsoft.Insights/Metrics/Read`) means the connection's role in Azure lacks Azure Cosmos DB Operations. A connection granted everything already includes it in Planton's grant; its role in Azure changes when its setup runs again. Otherwise an Owner or Infrastructure Admin adds the use to the connection's grant. No Planton role fixes it. A part Azure refuses on its own (the role assignments, the charts, the restore window) is named while the rest reads. The Azure subscription not registered for Microsoft.DocumentDB is said so. Throttling of reads is said in Azure's words; ask again shortly.

## What this doesn't do

It never creates, changes or deletes an item, takes no free query text, and never reads a key or connection string. Never route around that with the Azure portal's Data Explorer, `az cosmosdb keys list` or an SDK holding the account's key: read items through `planton azure cosmosdb query` where the person's access allows it, and leave changes to them.
