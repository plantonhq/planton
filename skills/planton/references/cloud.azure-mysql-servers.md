---
title: Working in an Azure MySQL Flexible Server Through Planton
description: An Azure Database for MySQL flexible server Planton deployed (an AzureMysqlFlexibleServer, a source server or a read replica, each its own component), read without an Azure login. Covers its Overview with the health line, high availability and the zones serving now, its replicas' threads and lag, Azure Monitor's metrics, the activity log with who caused each entry, who may look, the MCP tools, and what a refusal means. Read when someone asks how an Azure MySQL database is doing, whether it failed over and which zone serves it now, why host CPU is pinned, whether a replica keeps up, or who restarted it.
---

# Working in an Azure MySQL Flexible Server Through Planton

A person asks how an Azure MySQL database is doing, whether it failed over and which zone serves it now, whether a replica keeps up, or who restarted it. Planton answers without an Azure login: through `planton azure-mysql` on the CLI arm, through the platform's Azure MySQL tools on the platform-tools arm. Each look is judged in the environment of the component that deploys the server and written to the organization's Access Log before Azure is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every read here obeys.

## Name the server once

A server is named by the AzureMysqlFlexibleServer infra component that deploys it. A read replica is its own component, named the same way.

- `<slug> --env <env>`, or `-r AzureMysqlFlexibleServer/<slug> --env <env>`.
- The whole `-r <org>/<env>/AzureMysqlFlexibleServer/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_azure_mysql_servers` lists the servers; `get_azure_mysql_server` takes `org`, `env` and `slug`, and `part` (overview, metrics or events).

A component not deployed yet or torn down is said so, and Azure isn't asked. A server without Planton's planton_dev_id tag, or with another component's, is refused until its component is deployed again; one deleted or recreated outside Planton under the same name is said so.

## Look: is it healthy?

```bash
planton azure-mysql show orders-db --env staging
planton azure-mysql metrics -r AzureMysqlFlexibleServer/orders-db --env staging --range 1d
planton azure-mysql events -r acme/staging/AzureMysqlFlexibleServer/orders-db --range 7d
```

- `show` (the verb `az mysql flexible-server show` uses) answers in Azure's own words, every value as Azure writes it: its state (Ready, Updating, Restarting, Stopped and the rest), then the one thing that matters now with the figure that proves it: restarting, failing over, a standby being created, stopped with the day Azure starts it again (30 days after it stopped), host CPU pinned, or storage nearly full. Then high availability with the zones serving now (after a failover, the former standby's zone, whatever the component declares, and that is not drift), the compute, the version as declared beside the one Azure runs (8.0.21 running 8.0.46), storage with its redundancy, auto-growth, auto IO scaling and Accelerated Logs, connections against the server's live max_connections, how to connect (the endpoint and port, the administrator login, never a password), its read replicas, and its newest events.
- **Replicas:** MySQL names no replication state, so each replica reads from Azure Monitor: its IO and SQL threads running or stopped (Replica IO Status, Replica SQL Status) and its lag (Replication Lag In Seconds).
- **Who caused each event:** a Planton run (the person and the run), Planton's connection with no run, Automatic (Azure on its own: a health event, maintenance, a backup), or the caller Azure names, outside Planton. Azure logs a failover as "Restart MySQL Server", the same entry as a restart.
- `metrics` (`--range 1h|6h|12h|1d|7d|30d`, 1h by default) prints Azure Monitor's charts by MySQL's own names (Host CPU Percent, Storage IO Percent, Slow Queries), grouped as compute and memory, connections, storage and IO, and replication and high availability, from the moment the server was created: a server made again under the same name keeps the earlier one's metrics.
- `events` (`--range 1h|6h|1d|7d|30d`, 1d by default) lists the activity log, newest first, at most 500 entries.

Planton stores no metrics or events: each answer is read live. `-o json` writes the answers whole.

## Who may look

- Azure MySQL Viewer, a Developer or Infrastructure Admin seat in the component's environment, or a role that reads everything there (the Owner, the Auditor, the Release Approver).
- A coding agent looks wherever its person may, and changes nothing: restarts, failovers, stops, the size, storage, version, high availability, parameters and replicas change through the component.
- A replica's own state shows on its source's page only where you may also look in the replica's environment.
- Every look is a line in the organization's Access Log.

## When Azure refuses

"Azure refused … Microsoft.DBforMySQL/flexibleServers/read" (or `Microsoft.Insights/Metrics/Read`, or the activity log's read) means the connection's grant lacks Azure MySQL Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Azure refused on its own (the replicas, the configuration that holds max_connections) is named while the rest still reads. A resource provider the subscription hasn't registered (Microsoft.DBforMySQL) is named, with `az provider register`; the subscription's owner registers it once. Azure throttling the subscription's reads is said; ask again shortly.
