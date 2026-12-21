# KubernetesPerconaMongodbApiRoleAuthenticationRestriction

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiRoleAuthenticationRestriction` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiRoleAuthenticationRestriction limits where a
role's users connect from and to. Faithful to upstream
RoleAuthenticationRestriction.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `clientSource` | `[]string` |  |  |  |
| `serverAddress` | `[]string` |  |  |  |

## Field Details

### clientSource

`[]string`

Client IP addresses or CIDR ranges allowed to connect.

### serverAddress

`[]string`

Server IP addresses or CIDR ranges clients may connect to.

## Used By

- KubernetesMongodb
