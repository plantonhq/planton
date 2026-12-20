# Kubernetes MongoDB Cluster Sync

Copies a live MongoDB into a Percona Server for MongoDB cluster (a `KubernetesMongodb`) and keeps it in sync until it is finalized: the `psmdb.percona.com/v1` PerconaServerMongoDBClusterSync custom resource, field for field, at operator 1.24.0. The operator runs Percona ClusterSync for MongoDB (PCSM) against the target.

## Lifecycle

The resource existing is what runs the sync. The operator creates the `clustersync-<name>` user on the target, starts PCSM, copies the source's data, then follows its changes.

- **`mode: running`** (the default) copies and follows.
- **`mode: paused`** holds the sync, for a cutover window.
- **`mode: finalized`** builds the indexes and ends the sync. It is one-way.
- **Deleting the resource** stops the sync and releases the target. The data copied so far stays on the target, without the indexes only finalizing builds; the source is untouched; the `clustersync-<name>` user stays on the target; creating the resource again starts a fresh copy.

A sync starts or resumes only while no backup or restore runs on the target, and the target's backups wait while a sync holds it. PCSM's TLS to the target, its probes and its default spreading need the target at crVersion 1.24.0.

## Essential settings

| Setting | What it decides |
|---|---|
| `clusterName` | The target cluster (a KubernetesMongodb reference). |
| `source.uri` | The source's connection string, without credentials. |
| `source.credentialsSecret` | A Secret in the sync's namespace with the source user's `username` and `password`. |
| `mode` | `running`, `paused` or `finalized`. |

The PCSM pods take Kubernetes' own resources, placement, security contexts and probes; `size` above 1 adds standby instances; `excludeNamespaces` skips `database.collection` namespaces.

## Outputs

| Output | Description |
|---|---|
| `cluster_sync_name` | The sync's object name; its status reports the state, lag and initial copy. |
| `namespace` | The sync's namespace, its target cluster's. |

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
