# Physical Backup, Deleted With the Resource

A fast physical backup that cleans up after itself: deleting the resource deletes the backup from the bucket.

## When to Use

- A large cluster, where a copy of the data files is much faster to take and to restore than a dump.
- A short-lived restore point (an upgrade window) that should not linger in the bucket once it is no longer declared.

## How It Works

Percona Backup for MongoDB copies the data files into the cluster's `gcs` storage, compressed with zstd. The `percona.com/delete-backup` finalizer tells the operator to delete the backup from storage when the object is deleted. The outcome is the object's status: `kubectl get psmdb-backup pre-upgrade-snapshot -n prod-mongo`.

## Key Configuration Choices

- **`type: physical`.** A copy of the data files: restores into a cluster of the same MongoDB version and topology.
- **`percona.com/delete-backup`.** The data goes when the resource goes. The operator deletes only a backup that is ready (or canceled), so deleting one still running cancels it and leaves what it wrote. Changing this backup's spec replaces it, deleting this backup's data before the new one exists: declare a new backup instead when this one must stay until the next is safe.
- **`compressionType: zstd`.** Smaller and faster than the default gzip.

## Prerequisites

- The `prod-mongo` KubernetesMongodb, ready, with a backup storage named `gcs`.
- The KubernetesPerconaMongoOperator running whenever the backup is deleted: it deletes the data, and releases a lock it keeps on every backup.

## Placeholders to Replace

None: the storage name `gcs` must match one of the cluster's `backup.storages`.
