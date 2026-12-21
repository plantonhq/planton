# Long-Running Sync with a Standby

A sync meant to run for days before the cutover: two PCSM instances so a node loss doesn't stop it, and the collections not worth moving left behind.

## When to Use

- A large source whose initial copy takes hours, followed by a long verification period before the cutover.
- Some data (session stores, scratch collections) should not move.

## How It Works

`size: 2` runs an active and a standby PCSM instance; they elect a leader through a lease on the target, and the disruption budget keeps a drain from taking both. `excludeNamespaces` names the `database.collection` namespaces the sync skips. Logs are structured JSON for the cluster's log pipeline.

## Key Configuration Choices

- **`size: 2` with `podDisruptionBudget.maxUnavailable: "1"`.** The budget applies only when there is more than one instance.
- **`excludeNamespaces`.** Skipped namespaces never reach the target.
- **`pcsmConfig.logJSON: true`.** One JSON object per log line.

## Prerequisites

- As for the migration preset: a ready `prod-mongo` at crVersion 1.24.0, a source user and its `KubernetesSecret`.

## Placeholders to Replace

| Placeholder | Description |
|---|---|
| `<source-host-1>` | The source's first member host. |
| `<source-host-2>` | The source's second member host. |
| `<source-host-3>` | The source's third member host. |
| `<source-replica-set>` | The source's replica set name. |
