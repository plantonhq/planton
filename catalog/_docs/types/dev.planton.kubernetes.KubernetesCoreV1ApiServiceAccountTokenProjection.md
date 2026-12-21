# KubernetesCoreV1ApiServiceAccountTokenProjection

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiServiceAccountTokenProjection` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiServiceAccountTokenProjection represents a projected
service account token volume. This projection can be used to insert a service
account token into the pods runtime filesystem for use against APIs
(Kubernetes API Server or otherwise).

Faithful to upstream core/v1 ServiceAccountTokenProjection.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `audience` | `string` |  |  |  |
| `expirationSeconds` | `int64` |  |  |  |
| `path` | `string` | yes |  |  |
| `user` | `int64` |  |  |  |

## Field Details

### audience

`string`

audience is the intended audience of the token. A recipient of a token must
identify itself with an identifier specified in the audience of the token,
and otherwise should reject the token. The audience defaults to the
identifier of the apiserver.

### expirationSeconds

`int64` · optional (explicit presence)

expirationSeconds is the requested duration of validity of the service
account token. As the token approaches expiration, the kubelet volume
plugin will proactively rotate the service account token. The kubelet will
start trying to rotate the token if the token is older than 80 percent of
its time to live or if the token is older than 24 hours.Defaults to 1 hour
and must be at least 10 minutes.

### path

`string` · required

path is the path relative to the mount point of the file to project the
token into.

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
