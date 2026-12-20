# KubernetesMongodb Pulumi Module

This Pulumi module creates one PerconaServerMongoDB (`psmdb.percona.com/v1`) and waits for it to report ready.

It builds the object from the manifest's projection (`pkg/kubernetes/manifestprojection`), the same projection the Terraform module applies: every spec key reaches the custom resource under Percona's own key, `namespace` becomes `metadata.namespace` and `finalizers` `metadata.finalizers`. The module adds only what the projection cannot know (`module.Object`): the default finalizer when the manifest names none, and the `pulumi.com/waitFor` await on `status.state == ready` (skipped for a paused or unmanaged cluster). It derives the connection outputs from the operator's naming contract (`module.Connection`).

## Prerequisites

- The Percona Operator for MongoDB and its definitions on the cluster (the `KubernetesPerconaMongoOperator` kind), watching the target namespace.
- The target namespace (see `KubernetesNamespace`).
- Go toolchain and the Pulumi CLI, and access to the target cluster.

## Usage

```bash
planton pulumi up --manifest ../../e2e/manifest.yaml --stack <org>/<project>/<stack>
```

The entrypoint loads the `KubernetesMongodbIacInput` from `IAC_INPUT_YAML_FILE` (a path) or `IAC_INPUT_YAML` (inline).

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

## Module Structure

```
pulumi/
├── main.go          # Pulumi entrypoint (loads the IaC input)
├── Pulumi.yaml      # Pulumi project configuration
├── README.md        # This file
└── module/
    ├── main.go      # Renders the object, adds the finalizer and the await, applies it
    ├── outputs.go   # Output names and the connection derivation
    └── parity_test.go # Holds this module and the Terraform module to the same object and outputs
```
