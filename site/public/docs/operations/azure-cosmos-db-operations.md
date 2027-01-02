---
title: "Azure Cosmos DB Accounts"
description: "Work with the Cosmos DB accounts Planton deployed: health and throttling, items read and changed safely, restore to a new account, and a record of every act"
icon: azure
order: 26
tags:
  - Cloud Ops
  - Azure
  - Cosmos DB
  - Access Log
---

# Azure Cosmos DB Accounts

Your team works with the Azure Cosmos DB accounts Planton deployed from Planton instead of the Azure portal. Nobody needs an Azure login or the account's keys. A developer sees why an app gets 429s, which partition is hot, what a container holds, and how far back a restore reaches. Each person and each coding agent sees and does only what their role allows in the account's environment, and every look, read and change is written down before Azure is asked. The console and the `planton azure cosmosdb` commands do the same things, and Planton Desktop opens the same account pages.

Planton never reads the account's keys or connection strings. It reads the account with the connection's Microsoft Entra ID sign-in, and reaches items only through a data role you declare for it in your own account.

```mermaid
flowchart LR
  P[You or your coding agent] -->|look, read or change| PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner]
  R -->|Microsoft Entra ID, never a key| C[Your Cosmos DB account]
```

The [runner](/docs/runner) makes each call to Azure.

What an account is stays with its components. Its regions, consistency, backup policy, throughput, indexing and data-role assignments change only through its AzureCosmosdbAccount, AzureCosmosdbSqlDatabase, AzureCosmosdbSqlContainer and AzureCosmosdbSqlRoleAssignment components and a deploy.

## Open an Account

An account opens from its AzureCosmosdbAccount [infra component](/docs/infrastructure/infra-components)'s page with **Open in Azure Cosmos DB**. A SQL database's or container's own component opens the same page at its row. Its tabs follow the portal: **Overview**, **Insights**, **Data Explorer**, **Replicate Data Globally**, **Backup & Restore** and **Data Access**. In the web console, **Access Log** and **Access** sit in the header.

From the terminal, name the account by its name or endpoint, as your clients connect to it, or by its component with `-r`:

```bash
planton azure cosmosdb list
planton azure cosmosdb show cosmos-orders
planton azure cosmosdb show cosmos-orders.documents.azure.com
planton azure cosmosdb show -r AzureCosmosdbAccount/cosmos-orders --env prod
```

Never paste a connection string: it carries a key, and `planton azure cosmosdb` refuses one before anything is asked.

Planton shows an account only when it is the one the component deployed. It checks the account's Azure resource id and its Planton tag together, because Azure reuses account names and a point-in-time restore copies its source's tags. A database or container no component declares is listed as "Not declared in Planton".

## Is It Healthy

**Overview** opens on a health line over Azure Monitor's last hour, worst first:

- **Not online:** the account is Creating, Deleting or Failed, in Azure's words.
- **Throttled:** the share of requests Azure answered with 429, said against Microsoft's guidance that up to 5% is healthy. A 429 means a partition ran out of request units. The SDK retries it, so your app sees latency before it sees errors.
- **Hot partition:** one partition key range at 100% of its request units. Throughput is split evenly across partitions, so one hot range throttles while the account's total looks fine. The fix is a key that spreads the load, or more throughput.
- **Slow:** server-side latency above 10 milliseconds, Azure's read SLA.
- **Availability dropped:** Azure's newest hourly availability under 100%.
- **A region change in progress:** a region being added or removed. Azure holds other account changes until it finishes.
- Otherwise **Healthy**, or **Idle** with no requests.

Below it, the Essentials in the portal's words (Status, API, Capacity mode, Consistency, Regions, Backup, Keys, Public network access, Created), then each SQL database and container with its partition key, its throughput and the component that declares it. **Insights** draws Azure Monitor's charts: requests by status code, request units against provisioned throughput, normalized request units by partition key range, server-side latency, availability and storage. A serverless account has no provisioned throughput or partition chart, because Azure Monitor emits neither for it. **Replicate Data Globally** lists each region, its failover priority, whether it takes writes, and the default consistency.

```bash
planton azure cosmosdb metrics cosmos-orders --range 24h
planton azure cosmosdb regions cosmos-orders
planton azure cosmosdb sql container show cosmos-orders --database-name shop --name orders
```

An account that doesn't speak the NoSQL API (MongoDB, Cassandra, Gremlin, Table) shows its Essentials, health and Insights only.

## Who Can Reach Items

Cosmos DB lets an identity read or change items only through a data role assigned on the account, a database or a container: Cosmos DB Built-in Data Reader, Built-in Data Contributor, or a custom role. Azure roles on the subscription don't reach items. **Data Access**, under **Who Can Read and Change Items**, lists each assignment with its role, the identity and where it reaches, with Planton's own identity marked. With keys off, only those identities reach items at all.

```bash
planton azure cosmosdb sql role assignment list cosmos-orders
```

An app that gets 403 with substatus 5301 has no data role. Substatus 5302 means its role doesn't allow what it tried, such as a write with Built-in Data Reader. A data role is declared as an AzureCosmosdbSqlRoleAssignment component, never assigned behind Planton's back.

## Read Items

**Data Explorer** opens a container on a question, never a scan you didn't ask for. You give the partition key first, one level at a time for a hierarchical key, then **Find by ID**, **Add Filter** and **Sort**. Planton builds the query and shows it with its parameters apart, ready to copy into your code. There is no free query text. **Run Query** reads one page of up to 100 items, with the portal's Query Stats: the request charge, the items Cosmos DB read and the items it returned. When a page read far more than it kept, a callout says so and why. **Load More** reads on.

- **A sort needs the whole partition key.** Across partitions Cosmos DB returns items in its own order, so Planton sorts only inside one partition. Two properties sort only where a composite index of the container serves that pair.
- **An item opens beside the list,** read whole by its id and partition key: a point read, about 1 request unit. Its JSON shows without Cosmos DB's system properties.

```bash
planton azure cosmosdb query cosmos-orders --container shop/orders --partition-key cust-0161 --order-by createdAt:desc
planton azure cosmosdb query cosmos-orders --container shop/orders --where 'status = shipped' --where 'total > 100'
planton azure cosmosdb item show ord-cust-0161-0002 cosmos-orders --container shop/orders --partition-key cust-0161
```

`--show-sql` prints the query Planton built.

When Planton holds no data role on the account, Data Explorer says so in place of the items. **Let Planton Read Items** opens the create wizard for an AzureCosmosdbSqlRoleAssignment already filled in: this account, Planton's identity, Cosmos DB Built-in Data Reader, the whole account. Nothing changes until that component deploys.

## Change Items Safely

Planton never writes an item blind. A create is refused when another item already holds its id in the same partition. A replace and a delete carry the item's etag as you read it, and Cosmos DB writes only if the item still carries it. In the console that is the item as you opened it, so a teammate's or your app's newer save stops yours. In a terminal, `item replace` reads the item when it runs and shows what your file changes against it before asking, so read that diff: a change someone made after you saved your file shows there as one you would undo.

```mermaid
sequenceDiagram
  participant P as You
  participant PL as Planton
  participant R as Runner
  participant C as Cosmos DB
  P->>PL: Replace the item, with the etag you read
  PL->>PL: Check your role, ask why if protected, record the act
  PL->>R: Over the secure connection
  R->>C: Replace, only if the item still carries that etag
  alt The item is as you read it
    C-->>R: Written, with a new etag
    PL-->>P: Saved
  else Someone changed it first
    C-->>R: Refused: the etag no longer matches
    PL-->>P: Changed since you read it: nothing written
  end
```

In Data Explorer, **New Item** asks for the item's id and partition key first, then its JSON. An opened item has **Edit** and **Delete**. Edit shows the item's JSON without Cosmos DB's system properties, and **Review Your Change** lists each top-level property that changes, `status: "delivered" → "returned"`, naming a changed type in words, before **Save Changes**. From a terminal, each command reads what it needs, prints what it will write, and asks before it writes (`--yes` answers ahead of time). `item show … -o json > order.json` saves an item to edit:

```bash
planton azure cosmosdb item create cosmos-orders --container shop/orders --file new-order.json
planton azure cosmosdb item replace ord-cust-0161-0002 cosmos-orders --container shop/orders --partition-key cust-0161 --file order.json
planton azure cosmosdb item delete ord-test-0001 cosmos-orders --container shop/orders --partition-key cust-0161
```

- **Create** writes a new item. An item with the same id in the same partition stays untouched, and the create is refused.
- **Replace** writes the item whole. It is never patched, so what you saw before saving is exactly what Cosmos DB holds after. The item's `id` and partition key stay as they are: changing either makes a different item, so create the new one and delete the old.
- **Delete** removes the item only if it is unchanged since you read it. Cosmos DB keeps no copy of a deleted item; getting it back means restoring the account to a new one.
- **When someone changed the item first,** nothing is written. Read the item again and decide.
- **Limits.** An item is a JSON object of at most 2 MB, Cosmos DB's own limit. Cosmos DB's system properties (`_rid`, `_self`, `_etag`, `_attachments`, `_ts`) are dropped before writing, and a whole number larger than JavaScript's safe range keeps every digit.
- **No answer.** A write is never replayed when it may have landed. When Cosmos DB doesn't answer or fails, the change may or may not have been made: read the item before writing again. When Cosmos DB throttles the container (429), nothing was written; try again shortly.
- **In a [protected environment](/docs/security/authentication-and-authorization#resource-hierarchy)** each change asks why, and the reason is kept on its Access Log line.

Planton changes items through the same declared data role it reads with. Cosmos DB Built-in Data Reader never writes, so to let Planton change items, the account declares an AzureCosmosdbSqlRoleAssignment that gives Planton's identity **Cosmos DB Built-in Data Contributor**. Until then, Data Explorer says Planton can read items there but not change them, and **Let Planton Change Items** opens that assignment's create wizard already filled in (this account, Built-in Data Contributor, Planton's identity), the way Let Planton Read Items does for the Reader. Bulk changes are not offered.

## Restore to a New Account

**Backup & Restore** says how far back a restore reaches. A continuous-backup account shows its restore window ("Restorable from Dec 31, 22:31 to now"), each region's own window, and **What Changed**: Azure's record of each database and container created, deleted, recreated or replaced, newest first. A container deleted inside the window leads the tab, with **Restore to Just Before**. A periodic account shows its interval and retention; Azure support restores it, and **Copy Restore Request** gives you a ready text for whoever holds the subscription's support access.

```bash
planton azure cosmosdb backup cosmos-orders
```

A restore makes a new account and never touches the source. **Restore to a New Account** opens the create wizard for a new AzureCosmosdbAccount component with the restore filled in. In YAML, it is `createMode: RESTORE` with `restore.sourceCosmosdbAccountId` (the restorable account id `backup` prints), `restore.restoreTimestampInUtc` inside the window, continuous backup and one region. Everything in the account at that moment comes back unless `restore.databases` names some. Azure restores data, not settings, so the new component declares what it must keep (keys off, network rules, consistency). It comes back without data-role assignments, so Planton reads its items only after one is declared again.

## Who May Do What

| You want to | Role in the account's environment |
|---|---|
| Look at health, Essentials, databases and containers, data roles, Insights, regions and the restore window: Overview, Insights, Replicate Data Globally, Backup & Restore, Data Access; `planton azure cosmosdb show`, `metrics`, `regions`, `backup`, `sql` | Azure Cosmos DB Viewer |
| Read items: Data Explorer; `planton azure cosmosdb query`, `item show` | Azure Cosmos DB Reader |
| Create, replace and delete items, one at a time: Data Explorer's New Item, Edit and Delete; `planton azure cosmosdb item create`, `item replace`, `item delete` | Azure Cosmos DB Editor |

Each role includes the one above it: Azure Cosmos DB Reader can also look, and Azure Cosmos DB Editor can also look and read. A Developer seat and the Organization Owner do all three. Infrastructure Admins, Auditors and Release Approvers only look. For a container its own component declares, reading and changing its items is also asked in that component's environment.

A role granted on the whole organization reads items in a protected environment, since a read changes nothing. It changes items there only when granted on that environment itself, and each change asks why. **Access**, in the account's header, shows who may do each there and where each grant was made. **Grant Access** starts a grant on Azure Cosmos DB Viewer; pick Azure Cosmos DB Reader or Azure Cosmos DB Editor in its role list.

```bash
planton grant azure-cosmos-db-editor --to team/orders --env staging
planton grant azure-cosmos-db-reader --to team/orders --env prod
planton grant azure-cosmos-db-viewer --to priya@acme.example --env prod
```

Restoring to a new account creates an infra component, so it takes the right to create one in that environment.

## Coding Agents

A key made for a coding agent looks wherever its person may. It reads items only in an environment that isn't protected, and only through the CLI: Planton's MCP tools (`find_azure_cosmos_db_accounts`, `get_azure_cosmos_db_account` and `list_azure_cosmos_db_access_entries`) never return an item. It never creates, replaces or deletes an item, whatever its person's role: "coding agents don't create, edit or delete a Cosmos DB container's items; a person with access can." An agent asked to change an item hands the change to its person.

## Who Did What: the Access Log

Every look, every page of items read and every change made through Planton is a line, written before Azure is asked. An act whose line can't be written doesn't happen. A line says who, the coding agent they acted through, the account and the database or container, the Azure subscription and resource group, the connection, and how it ended.

- A read names the question: the partition key by level, each filter's property and operator, the sort and the page ("Queried shop/orders · partition key level 1 =, ORDER BY /createdAt DESC · page 2"). It never names an item, an id or a value.
- A change names the container, the operation (create, replace or delete) and the top-level properties it changed, by name. It never names the item's id, its partition key's value or any value.

The account's **Access Log**, in its header, lists its own lines, and every runtime's lines are under **Infrastructure**, then **Access Log**. Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

```bash
planton azure cosmosdb access-log cosmos-orders --since 168h
planton azure cosmosdb access-log cosmos-orders --act change-items
planton azure cosmosdb access-log --person ravi@acme.example
```

`--act` takes `look`, `read-items` or `change-items`.

## What Planton Needs in Azure

Two things, both in your own Azure account.

**The connection's grant** holds the **Azure Cosmos DB Operations** use. Azure grants it on the subscription the connection names. Every action is a read of the account's management plane:

| What Planton reads | Azure actions |
|---|---|
| The account, its SQL databases and containers, their throughput, and its data-role assignments and definitions | `Microsoft.DocumentDB/databaseAccounts/read`, `sqlDatabases/read`, `sqlDatabases/containers/read`, `sqlDatabases/throughputSettings/read`, `sqlDatabases/containers/throughputSettings/read`, `sqlRoleAssignments/read`, `sqlRoleDefinitions/read` |
| The restore window and what changed in it | `Microsoft.DocumentDB/locations/restorableDatabaseAccounts/read`, `restorableDatabaseAccounts/*/read` |
| Insights | `Microsoft.Insights/Metrics/Read` |

Nothing in the use reads an item or can list the account's keys or connection strings. Cosmos DB's data plane ignores Azure role data actions, so none is listed.

**Planton's data role** reaches items: an AzureCosmosdbSqlRoleAssignment on the account that names Planton's identity, with Cosmos DB Built-in Data Reader to read items, or Built-in Data Contributor to read and change them. You declare it as a component, see it under **Data Access**, and can narrow it to a database or container, or delete it to stop Planton reaching items at all. Planton never assigns itself a role.

Planton reads only the account named in its record of the component, and checks the live account is that one before it shows an answer or changes an item. It never changes what the account declares.

## When Azure Refuses

A refusal from Azure names the action the connection's grant lacks. An Organization Owner or Infrastructure Admin fixes it with **Update the Grant** on the connection, which adds Azure Cosmos DB Operations. Granting a Planton role doesn't fix it. When Azure refuses only one part (the role assignments, the charts or the restore window), the page names that part and still shows the rest. A subscription that hasn't registered Microsoft.DocumentDB is said so. The account's firewall refusing Planton's runner is said in words, with the account's component, where its network access is declared.
