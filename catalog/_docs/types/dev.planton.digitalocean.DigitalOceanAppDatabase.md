# DigitalOceanAppDatabase

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppDatabase` -- described once here; every kind that holds it links to this page.

In-app database attachment. A non-production database is created and
managed by App Platform; a production database references an existing
DigitalOceanDatabaseCluster via cluster_name.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` |  |  |  |
| `engine` | `enum` |  |  |  |
| `version` | `string` |  |  |  |
| `production` | `bool` |  |  |  |
| `clusterName` | `string \| valueFrom` |  |  | DigitalOceanDatabaseCluster (`spec.cluster_name`) |
| `dbName` | `string` |  |  |  |
| `dbUser` | `string` |  |  |  |

## Field Details

### name

`string`

### engine

`enum`

Allowed values (use exactly as shown):

- `digital_ocean_app_database_engine_unspecified`
- `mysql`
- `pg`
- `redis`
- `mongodb`
- `kafka`
- `opensearch`
- `valkey`

### version

`string`

### production

`bool`

When true, this attachment points at an existing managed cluster
(cluster_name required by the API). When false, App Platform creates a
dev database.

### clusterName

`string | valueFrom`

Existing cluster name. Required by the API when production is true.
Literal cluster name, or a reference to a DigitalOceanDatabaseCluster.

Containment-exempt: an app ATTACHES an existing managed cluster as a
dependency it connects to; the app is not created inside the cluster.
On a diagram the app stays where its VPC places it, with a line to the
cluster it attaches.

- references: DigitalOceanDatabaseCluster (`spec.cluster_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: DigitalOceanDatabaseCluster, name: <that resource's name>, fieldPath: spec.cluster_name}}

### dbName

`string`

### dbUser

`string`

## Used By

- DigitalOceanApp
