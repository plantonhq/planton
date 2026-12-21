# Migrate a Live MongoDB into a Catalog Cluster

Copies a MongoDB running anywhere (VMs, another Kubernetes cluster, a self-run deployment) into a KubernetesMongodb, and keeps it in sync while applications still write to the source, so the cutover is minutes, not a maintenance night.

## When to Use

- Moving an existing MongoDB onto Planton without stopping it.
- The source is reachable from the target cluster's pods.

## How It Works

The operator runs Percona ClusterSync for MongoDB (PCSM) beside the target. It creates the `clustersync-legacy-to-prod` user on the target, copies the source's data, then follows its changes. For the cutover: stop writes to the source, wait for the lag in `kubectl get psmdb-clustersync -n prod-mongo` to reach zero, set `mode: finalized` (which builds the indexes and ends the sync), and point applications at the target's `connection_uri`.

## Key Configuration Choices

- **`mode`.** `running` copies and follows; `paused` holds the sync (for a cutover window); `finalized` ends it for good. Deleting the resource also stops the sync: the data copied so far stays on the target, without the indexes only finalizing builds.
- **The source URI without credentials.** The operator adds the user from `credentialsSecret`, percent-encoded.
- **Resources.** The initial copy is the heavy part; give PCSM room.

## Prerequisites

- The `prod-mongo` KubernetesMongodb, ready, at crVersion 1.24.0.
- A user on the source that can read every database and its oplog, and a `KubernetesSecret` named `legacy-mongo-sync-user` in `prod-mongo` with its `username` and `password`.
- No backup or restore running on the target: a sync starts only when none is.

## Placeholders to Replace

| Placeholder | Description |
|---|---|
| `<source-host-1>` | The source's first member host. |
| `<source-host-2>` | The source's second member host. |
| `<source-host-3>` | The source's third member host. |
| `<source-replica-set>` | The source's replica set name. |
