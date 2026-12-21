# KubernetesPerconaMongodbApiPodDisruptionBudgetSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiPodDisruptionBudgetSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiPodDisruptionBudgetSpec bounds how many of a
group's pods a voluntary disruption (a drain) may take at once. Faithful to
upstream PodDisruptionBudgetSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `minAvailable` | `string` |  |  |  |
| `maxUnavailable` | `string` |  |  |  |

## Field Details

### minAvailable

`string` · optional (explicit presence)

Pods that must stay available: a number (`2`) or a percentage (`50%`).

### maxUnavailable

`string` · optional (explicit presence)

Pods that may be down at once: a number (`1`) or a percentage.

## Validation Rules

- `pdb.one_bound`: Set minAvailable or maxUnavailable, not both.

## Used By

- KubernetesMongodb
- KubernetesMongodbClusterSync
