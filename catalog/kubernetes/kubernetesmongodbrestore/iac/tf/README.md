# KubernetesMongodbRestore Terraform Module

This module creates one PerconaServerMongoDBRestore run (`psmdb.percona.com/v1`). The object is named after the resource plus the first 8 hex digits of the SHA-256 of its spec, so an unchanged declaration applies as a no-op and a changed one is a new run (the operator never reads a Restore's spec twice). There is no wait on the run; its outcome is the object's status.

The converter hands the module the manifest's spec with Percona's keys, null fields pruned and references resolved to plain strings; `namespace` becomes the object's namespace and everything else its spec, verbatim. It is hand-owned, not generated, because of the hashed name; both engines compute it from the same JSON of the spec.

## Prerequisites

- The Percona Operator for MongoDB and its definitions on the cluster (`KubernetesPerconaMongoOperator`).
- The target cluster, a `KubernetesMongodb`, ready.

## Usage

```bash
planton tofu apply --manifest restore.yaml
```

## Outputs

| Output | Description |
|--------|-------------|
| `restore_name` | The run's object name (`<name>-<8 hex of the spec>`); its `status.state` is the outcome |
| `namespace` | The run's namespace, its target cluster's |

## Import

An existing object imports with the ID `psmdb.percona.com/v1//PerconaServerMongoDBRestore//<restore_name>//<namespace>` (see `../import-map.yaml`).
