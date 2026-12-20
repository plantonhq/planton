# KubernetesMongodbRestore Pulumi Module

This Pulumi module creates one PerconaServerMongoDBRestore run (`psmdb.percona.com/v1`). The object is named after the resource plus the first 8 hex digits of the SHA-256 of its spec, so an unchanged declaration applies as a no-op and a changed one is a new run (the operator never reads a Restore's spec twice). There is no wait on the run; its outcome is the object's status.

It builds the object from the manifest's projection, the same projection the Terraform module applies, so every spec key reaches the custom resource under Percona's own key and `namespace` becomes `metadata.namespace`.

## Prerequisites

- The Percona Operator for MongoDB and its definitions on the cluster (`KubernetesPerconaMongoOperator`).
- The target cluster, a `KubernetesMongodb`, ready.
- Go toolchain and the Pulumi CLI, and access to the target cluster.

## Usage

```bash
planton pulumi up --manifest ../../e2e/manifest.yaml --stack <org>/<project>/<stack>
```

The entrypoint loads the `KubernetesMongodbRestoreIacInput` from `IAC_INPUT_YAML_FILE` (a path) or `IAC_INPUT_YAML` (inline).

## Outputs

| Output | Description |
|--------|-------------|
| `restore_name` | The run's object name (`<name>-<8 hex of the spec>`); its `status.state` is the outcome |
| `namespace` | The run's namespace, its target cluster's |
