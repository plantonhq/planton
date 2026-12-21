# Kubernetes MongoDB Restore

Restores a backup into a Percona Server for MongoDB cluster (a `KubernetesMongodb`): the `psmdb.percona.com/v1` PerconaServerMongoDBRestore custom resource, field for field, at operator 1.24.0. From a backup the cluster knows (by name) or one located in storage (another cluster's, or one taken before a rebuild), optionally rolled forward to a point in time.

## A restore is a run

The operator runs a restore once and never reads its spec again. So each declaration is its own run: the object is named after this resource plus a hash of its spec. Applying the same spec again does nothing; changing it (another backup, a later moment) deletes the finished run and starts a new one. The apply does not wait for the run: its outcome is the object's `status.state`, `ready` or `error`:

```bash
kubectl get psmdb-restore -n <namespace>
```

The run starts only once the target cluster is ready, because the KubernetesMongodb apply waits for that.

## Essential settings

| Setting | What it decides |
|---|---|
| `clusterName` | The cluster to restore into (a KubernetesMongodb reference). |
| `backupName` | A backup the cluster knows: a reference to a `KubernetesMongodbBackup`, or a scheduled backup's name as a value. |
| `backupSource` | A backup's location in storage: its `type` and `destination` (`gs://...`, `s3://...`). |
| `pitr` | Replay the oplog to a `date` (UTC, `YYYY-MM-DD HH:MM:SS`) or to the `latest` chunk. |

`storageName` picks which of the target's `backup.storages` to read `backupSource` from; `selective` restores only some namespaces; `replsetRemapping` maps replica set names that differ.

## Rules checked before anything is created

- A restore names a backup: `backupName` or `backupSource`.
- `pitr.type: date` needs a date in the operator's format; `latest` takes none.
- `selective.nsFrom` and `nsTo` come together and differ.

## Outputs

| Output | Description |
|---|---|
| `restore_name` | The run's object name; read its status for the outcome. |
| `namespace` | The run's namespace, its target cluster's. |

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
