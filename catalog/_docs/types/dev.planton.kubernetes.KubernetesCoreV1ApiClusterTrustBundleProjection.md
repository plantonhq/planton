# KubernetesCoreV1ApiClusterTrustBundleProjection

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiClusterTrustBundleProjection` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiClusterTrustBundleProjection describes how to select a set
of ClusterTrustBundle objects and project their contents into the pod
filesystem.

Faithful to upstream core/v1 ClusterTrustBundleProjection.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` |  |  |  |
| `signerName` | `string` |  |  |  |
| `labelSelector` | [`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) |  |  |  |
| `optional` | `bool` |  |  |  |
| `path` | `string` | yes |  |  |
| `user` | `int64` |  |  |  |

## Field Details

### name

`string` · optional (explicit presence)

Select a single ClusterTrustBundle by object name.  Mutually-exclusive with
signerName and labelSelector.

### signerName

`string` · optional (explicit presence)

Select all ClusterTrustBundles that match this signer name.
Mutually-exclusive with name.  The contents of all selected
ClusterTrustBundles will be unified and deduplicated.

### labelSelector

[`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md)

Select all ClusterTrustBundles that match this label selector.  Only has
effect if signerName is set.  Mutually-exclusive with name.  If unset,
interpreted as "match nothing".  If set but empty, interpreted as "match
everything".

Its fields are described once, on the [KubernetesCoreV1ApiLabelSelector](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) page.

### optional

`bool` · optional (explicit presence)

If true, don't block pod startup if the referenced ClusterTrustBundle(s)
aren't available.  If using name, then the named ClusterTrustBundle is
allowed not to exist.  If using signerName, then the combination of
signerName and labelSelector is allowed to match zero ClusterTrustBundles.

### path

`string` · required

Relative path from the volume root to write the bundle.

- rule: {"string":{"minLen":"1"}}

### user

`int64` · optional (explicit presence)

user is Optional: The owner UID of the created file. If specified, the
item-level user field takes precedence over defaultUser. (Alpha) This field
requires the AtomicWriteVolumeUserFields feature gate to be enabled.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesStatefulSet
