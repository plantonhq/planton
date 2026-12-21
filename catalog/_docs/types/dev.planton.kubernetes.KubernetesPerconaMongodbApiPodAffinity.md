# KubernetesPerconaMongodbApiPodAffinity

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiPodAffinity is where a pod group's pods may run:
Percona's spreading key, or a full Kubernetes affinity. Faithful to
upstream PodAffinity.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `antiAffinityTopologyKey` | `string` |  |  |  |
| `advanced` | [`KubernetesCoreV1ApiAffinity`](dev.planton.kubernetes.KubernetesCoreV1ApiAffinity.md) |  |  |  |

## Field Details

### antiAffinityTopologyKey

`string` · optional (explicit presence)

Spreads the group's pods across this topology: `kubernetes.io/hostname`
(the default, one per node), `topology.kubernetes.io/zone`,
`topology.kubernetes.io/region`, or `none` to turn spreading off.

### advanced

[`KubernetesCoreV1ApiAffinity`](dev.planton.kubernetes.KubernetesCoreV1ApiAffinity.md)

A full Kubernetes affinity, which replaces `antiAffinityTopologyKey` when
set.

Its fields are described once, on the [KubernetesCoreV1ApiAffinity](dev.planton.kubernetes.KubernetesCoreV1ApiAffinity.md) page.

## Validation Rules

- `affinity.topology_key_known`: antiAffinityTopologyKey must be none, kubernetes.io/hostname, topology.kubernetes.io/zone or topology.kubernetes.io/region; use advanced for any other affinity.

## Used By

- KubernetesMongodb
- KubernetesMongodbClusterSync
