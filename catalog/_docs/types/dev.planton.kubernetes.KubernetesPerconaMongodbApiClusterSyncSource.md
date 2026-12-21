# KubernetesPerconaMongodbApiClusterSyncSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiClusterSyncSource` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiClusterSyncSource is the MongoDB a sync copies
from. Faithful to upstream ClusterSyncSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `uri` | `string \| valueFrom` | yes |  | KubernetesMongodb (`status.outputs.connection_uri`) |
| `credentialsSecret` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |

## Field Details

### uri

`string | valueFrom` · required

The source's connection string, without credentials
(`mongodb://host1:27017,host2:27017/?replicaSet=rs0`). A
KubernetesMongodb's `connection_uri` by default, or any MongoDB's URI as
a literal.

- references: KubernetesMongodb (`status.outputs.connection_uri`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesMongodb, name: <that resource's name>, fieldPath: status.outputs.connection_uri}}

### credentialsSecret

`string | valueFrom` · required

A Secret in the sync's namespace holding the source user's `username` and
`password`. A KubernetesSecret by default. The operator percent-encodes
them into the URI.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

## Used By

- KubernetesMongodbClusterSync
