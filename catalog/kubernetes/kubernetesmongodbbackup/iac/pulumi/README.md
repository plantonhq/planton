# KubernetesMongodbBackup Pulumi Module

This Pulumi module creates one PerconaServerMongoDBBackup (`psmdb.percona.com/v1`), named exactly as the resource: the name a KubernetesMongodbRestore references. The operator takes a backup once and never reads its spec again, so a changed spec replaces the object (`ReplaceOnChanges` on `spec`, with `DeleteBeforeReplace` because the name stays the same): the old object's own finalizers decide whether its data goes, then a new backup is taken. A change to the finalizers alone is applied in place. There is no wait on the backup; its outcome is the object's status. A destroy waits up to 30 minutes for the operator to run the object's finalizers.

It builds the object from the manifest's projection, the same projection the Terraform module applies, so every spec key reaches the custom resource under Percona's own key, and `namespace` and `finalizers` become the object's metadata.

## Prerequisites

- The Percona Operator for MongoDB and its definitions on the cluster (`KubernetesPerconaMongoOperator`).
- The cluster to back up, a `KubernetesMongodb`, ready.
- Go toolchain and the Pulumi CLI, and access to the target cluster.

## Usage

```bash
planton pulumi up --manifest ../../e2e/manifest.yaml --stack <org>/<project>/<stack>
```

The entrypoint loads the `KubernetesMongodbBackupIacInput` from `IAC_INPUT_YAML_FILE` (a path) or `IAC_INPUT_YAML` (inline).

## Outputs

| Output | Description |
|--------|-------------|
| `backup_name` | The backup's object name, the resource's name; its status carries the state, the destination and any error |
| `namespace` | The backup's namespace, its cluster's |
