# KubernetesMongodb Terraform Module

This module creates one PerconaServerMongoDB (`psmdb.percona.com/v1`) through `kubectl_manifest` (alekc/kubectl) and waits for it to report ready.

The converter hands the module the manifest's spec with Percona's keys, null fields pruned and references resolved to plain strings. The module routes the envelope to the object's metadata (`namespace`, and `finalizers`, defaulting to `percona.com/delete-psmdb-pods-in-order`), passes everything else to the custom resource's spec verbatim, and waits for `status.state == ready` (not for a paused or unmanaged cluster). It is hand-owned, not generated, because of that wait and the connection outputs it derives; the Pulumi module's `parity_test.go` holds the two engines to the same object and outputs.

## Prerequisites

- The Percona Operator for MongoDB and its definitions on the cluster (`KubernetesPerconaMongoOperator`). `kubectl_manifest` needs no cluster connection at plan time, so the cluster can be planned before the definitions exist.
- The target namespace (`KubernetesNamespace`).

## Usage

```bash
planton tofu apply --manifest mongodb.yaml
```

## Outputs

| Output | Description |
|--------|-------------|
| `namespace` | The cluster's namespace |
| `cluster_name` | The PerconaServerMongoDB's name |
| `service` | `<name>-<rs>`, or `<name>-mongos` when sharded |
| `kube_endpoint` | `<service>.<namespace>.<dns suffix>:<port>` |
| `replica_set` | The first replica set's name; empty when sharded |
| `port_forward_command` | A port-forward one-liner |
| `admin_password_secret` | The system users Secret and its database-admin password key |
| `connection_uri` | The connection string, with no credentials |

## Import

An existing cluster imports with the ID `psmdb.percona.com/v1//PerconaServerMongoDB//<name>//<namespace>` (see `../import-map.yaml`).
