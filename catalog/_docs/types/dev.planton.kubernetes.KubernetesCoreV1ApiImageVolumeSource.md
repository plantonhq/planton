# KubernetesCoreV1ApiImageVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiImageVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiImageVolumeSource represents a image volume resource.

Faithful to upstream core/v1 ImageVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `reference` | `string` |  |  |  |
| `pullPolicy` | `string` |  |  |  |

## Field Details

### reference

`string`

Required: Image or artifact reference to be used. Behaves in the same way
as pod.spec.containers[*].image. Pull secrets will be assembled in the same
way as for the container image by looking up node credentials, SA image
pull secrets, and pod spec image pull secrets. More info:
https://kubernetes.io/docs/concepts/containers/images This field is
optional to allow higher level config management to default or override
container images in workload controllers like Deployments and StatefulSets.

### pullPolicy

`string` · optional (explicit presence)

Policy for pulling OCI objects. Possible values are: Always: the kubelet
always attempts to pull the reference. Container creation will fail If the
pull fails. Never: the kubelet never pulls the reference and only uses a
local image or artifact. Container creation will fail if the reference
isn't present. IfNotPresent: the kubelet pulls if the reference isn't
already present on disk. Container creation will fail if the reference
isn't present and the pull fails. Defaults to Always if :latest tag is
specified, or IfNotPresent otherwise.

- rule: {"string":{"in":["Always","Never","IfNotPresent"]}}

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
