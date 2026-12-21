# KubernetesMongodbBackup Terraform Module

This module creates one PerconaServerMongoDBBackup (`psmdb.percona.com/v1`), named exactly as the resource: the name a KubernetesMongodbRestore references. The operator takes a backup once and never reads its spec again, so a changed spec replaces the object (`replace_triggered_by` on a `terraform_data` tracker that holds the spec's hash): the old object is deleted first, its own finalizers deciding whether its data goes, then a new backup is taken under the same name. A change to the finalizers alone is applied in place. There is no wait on the backup; its outcome is the object's status. A destroy waits (`wait = true`, up to 30 minutes) until the operator has run the object's finalizers.

The converter hands the module the manifest's spec with Percona's keys, null fields pruned and references resolved to plain strings; `namespace` and `finalizers` become the object's metadata and everything else its spec, verbatim. It is hand-owned, not generated, because of the replacement keyed on the spec.

## Prerequisites

- The Percona Operator for MongoDB and its definitions on the cluster (`KubernetesPerconaMongoOperator`).
- The cluster to back up, a `KubernetesMongodb`, ready, with the storage named in `storageName`.

## Usage

```bash
planton tofu apply --manifest backup.yaml
```

## Outputs

| Output | Description |
|--------|-------------|
| `backup_name` | The backup's object name, the resource's name; its status carries the state, the destination and any error |
| `namespace` | The backup's namespace, its cluster's |

## Import

An existing object imports with the ID `psmdb.percona.com/v1//PerconaServerMongoDBBackup//<backup_name>//<namespace>` (see `../import-map.yaml`). The spec tracker is never imported: the first apply after an import creates it and leaves the backup untouched.
