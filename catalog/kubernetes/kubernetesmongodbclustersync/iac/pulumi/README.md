# KubernetesMongodbClusterSync Pulumi Module

This Pulumi module creates one PerconaServerMongoDBClusterSync (`psmdb.percona.com/v1`). There is no wait: the operator runs Percona ClusterSync for MongoDB, which copies the source for as long as the data takes, then follows its changes until the sync is finalized.

It builds the object from the manifest's projection, the same projection the Terraform module applies, so every spec key reaches the custom resource under Percona's own key and `namespace` becomes `metadata.namespace`.

## Prerequisites

- The Percona Operator for MongoDB and its definitions on the cluster (`KubernetesPerconaMongoOperator`).
- The target cluster, a `KubernetesMongodb`, ready.
- Go toolchain and the Pulumi CLI, and access to the target cluster.

## Usage

```bash
planton pulumi up --manifest ../../e2e/manifest.yaml --stack <org>/<project>/<stack>
```

The entrypoint loads the `KubernetesMongodbClusterSyncIacInput` from `IAC_INPUT_YAML_FILE` (a path) or `IAC_INPUT_YAML` (inline).

## Outputs

| Output | Description |
|--------|-------------|
| `cluster_sync_name` | The PerconaServerMongoDBClusterSync's name |
| `namespace` | The sync's namespace, its target cluster's |
