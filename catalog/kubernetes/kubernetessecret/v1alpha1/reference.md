# KubernetesSecret

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesSecretSpec** defines the configuration for creating and managing a Kubernetes Secret.
This spec implements a "Secret-as-a-Service" pattern, providing type-safe configuration for all
standard Kubernetes secret types while keeping values as plain strings matching the Kubernetes API.
It is the confidential mirror of KubernetesConfigMap.

The type-safe oneof design ensures that exactly one secret type is configured per resource,
with type-specific fields and validations for each variant. Every standard secret type is
expressible: Opaque (with UTF-8 and binary entries), TLS, docker-registry, basic-auth,
ssh-auth, and service-account-token.

## Example

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesSecret
metadata:
  name: test-secret
spec:
  name: test-secret
  namespace:
    value: default
  labels:
    team: platform-engineering
    environment: test
    created-by: planton
  annotations:
    description: "Test secret created by Planton"
  opaque:
    data:
      username: "test-user"
      password: "test-password"
      api-key: "test-api-key-12345"
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.name` | `string` | yes |  |  |
| `spec.namespace` | `string \| valueFrom` |  |  | KubernetesNamespace (`spec.name`) |
| `spec.labels` | `map<string, string>` |  |  |  |
| `spec.annotations` | `map<string, string>` |  |  |  |
| `spec.immutable` | `bool` |  |  |  |
| `spec.opaque` | `KubernetesSecretOpaqueData` |  |  |  |
| `spec.opaque.data` | `map<string, string>` (sensitive) |  |  |  |
| `spec.opaque.binaryData` | `map<string, string>` (sensitive) |  |  |  |
| `spec.tls` | `KubernetesSecretTlsData` |  |  |  |
| `spec.tls.tlsCrt` | `string` | yes |  |  |
| `spec.tls.tlsKey` | `string` (sensitive) | yes |  |  |
| `spec.dockerConfigJson` | `KubernetesSecretDockerConfigJsonData` |  |  |  |
| `spec.dockerConfigJson.registryServer` | `string` | yes |  |  |
| `spec.dockerConfigJson.username` | `string` | yes |  |  |
| `spec.dockerConfigJson.password` | `string` (sensitive) | yes |  |  |
| `spec.dockerConfigJson.email` | `string` |  |  |  |
| `spec.basicAuth` | `KubernetesSecretBasicAuthData` |  |  |  |
| `spec.basicAuth.username` | `string` | yes |  |  |
| `spec.basicAuth.password` | `string` (sensitive) | yes |  |  |
| `spec.sshAuth` | `KubernetesSecretSshAuthData` |  |  |  |
| `spec.sshAuth.sshPrivateKey` | `string` (sensitive) | yes |  |  |
| `spec.serviceAccountToken` | `KubernetesSecretServiceAccountTokenData` |  |  |  |
| `spec.serviceAccountToken.serviceAccountName` | `string \| valueFrom` | yes |  | KubernetesServiceAccount (`spec.name`) |

## Field Details

### spec.name

`string` · required

The name of the Kubernetes Secret.
Must be a valid DNS subdomain name (lowercase alphanumeric, hyphens, and dots).

- rule: Name must be a valid DNS subdomain (lowercase alphanumeric, hyphens, and dots, no leading/trailing dots or hyphens)
- rule: {"string":{"minLen":"1","maxLen":"253"}}

### spec.namespace

`string | valueFrom`

The namespace in which the Secret is created. Accepts a literal namespace name or a
reference to a KubernetesNamespace resource, so an infra chart can create the namespace
and the Secret in one run. When omitted, the Secret lands in the cluster's `default`
namespace — the same behavior as kubectl without a namespace flag.

- references: KubernetesNamespace (`spec.name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.labels

`map<string, string>`

Additional labels to apply to the secret.
These are merged with standard Planton labels for resource tracking and governance.

### spec.annotations

`map<string, string>`

Additional annotations to apply to the secret.

### spec.immutable

`bool`

When true, the secret data cannot be updated after creation.
Immutable secrets provide protection against accidental updates and
improve cluster performance by reducing watch load on the API server.

### spec.opaque

`KubernetesSecretOpaqueData`

Opaque secret with arbitrary key-value string data.
Maps to Kubernetes secret type "Opaque".

- rule: at least one entry is required in data or binary_data
- rule: data and binary_data must not contain the same key

### spec.opaque.data

`map<string, string>` · sensitive

Key-value pairs of secret data. Each value is a secret field: on Planton it takes only a
reference to a managed secret (`$secret/<slug>`, or `$secret/<slug>/<key>` for one key of a
key-value secret), which the runner resolves at deploy, so the secret itself is never stored
with the resource; a deploy without the platform takes the literal. The resolved values are
plain strings (Kubernetes stringData semantics), which Kubernetes stores base64-encoded at
rest. Use `binary_data` for values that are not valid UTF-8.

### spec.opaque.binaryData

`map<string, string>` · sensitive

Binary secret entries with base64-encoded values — the exact wire form the Kubernetes
API uses for `data` in YAML manifests. Use this for payloads that are not valid UTF-8
(keystores, certificates in binary form, serialized blobs). Keys must not overlap with
`data` keys: both maps merge into the same underlying Secret data.

Each value is a secret field: on Planton it takes only a reference to a managed secret
(`$secret/...`) in place of the literal. The platform checks the base64 rule on the value
the reference resolves to, before the module runs, and the stored value is then the base64
the module writes. A deploy without the platform takes the literal, and the rule refuses
malformed base64 before any apply.

- rule: {"map":{"keys":{"string":{"maxLen":"253","pattern":"^[-._a-zA-Z0-9]+$"}},"values":{"string":{"pattern":"^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$"}}}}

### spec.tls

`KubernetesSecretTlsData`

TLS secret containing a certificate and private key.
Maps to Kubernetes secret type "kubernetes.io/tls".

### spec.tls.tlsCrt

`string` · required

PEM-encoded TLS certificate (or certificate chain).
Stored as the "tls.crt" key in the Kubernetes Secret.

- rule: {"string":{"minLen":"1"}}

### spec.tls.tlsKey

`string` · required · sensitive

PEM-encoded TLS private key, and a secret field: on Planton only a `$secret/<slug>`
reference to the managed secret that holds it (a deploy without the platform takes the
literal). Stored as the "tls.key" key in the Kubernetes Secret.

- rule: {"string":{"minLen":"1"}}

### spec.dockerConfigJson

`KubernetesSecretDockerConfigJsonData`

Docker registry credentials for image pulls.
Maps to Kubernetes secret type "kubernetes.io/dockerconfigjson".

### spec.dockerConfigJson.registryServer

`string` · required

Docker registry server URL (e.g., "https://index.docker.io/v1/", "gcr.io", "ghcr.io").

- rule: {"string":{"minLen":"1"}}

### spec.dockerConfigJson.username

`string` · required

Username for registry authentication.

- rule: {"string":{"minLen":"1"}}

### spec.dockerConfigJson.password

`string` · required · sensitive

Password or access token for registry authentication. Never plaintext in a
manifest: only a `$secret/<slug>` reference to an organization secret is
accepted, and the runner resolves it inside your infrastructure at deploy time.

- rule: {"string":{"minLen":"1"}}

### spec.dockerConfigJson.email

`string`

Optional email associated with the registry account.

### spec.basicAuth

`KubernetesSecretBasicAuthData`

Basic authentication credentials (username/password).
Maps to Kubernetes secret type "kubernetes.io/basic-auth".

### spec.basicAuth.username

`string` · required

Username for basic authentication.
Stored as the "username" key in the Kubernetes Secret.

- rule: {"string":{"minLen":"1"}}

### spec.basicAuth.password

`string` · required · sensitive

Password for basic authentication, and a secret field: on Planton only a `$secret/<slug>`
reference to the managed secret that holds it (a deploy without the platform takes the
literal). Stored as the "password" key in the Kubernetes Secret.

- rule: {"string":{"minLen":"1"}}

### spec.sshAuth

`KubernetesSecretSshAuthData`

SSH authentication credentials (private key).
Maps to Kubernetes secret type "kubernetes.io/ssh-auth".

### spec.sshAuth.sshPrivateKey

`string` · required · sensitive

PEM-encoded SSH private key, and a secret field: on Planton only a `$secret/<slug>`
reference to the managed secret that holds it (a deploy without the platform takes the
literal). Stored as the "ssh-privatekey" key in the Kubernetes Secret.

- rule: {"string":{"minLen":"1"}}

### spec.serviceAccountToken

`KubernetesSecretServiceAccountTokenData`

Long-lived API token bound to a ServiceAccount, populated by the cluster's
token controller. Maps to Kubernetes secret type "kubernetes.io/service-account-token".

### spec.serviceAccountToken.serviceAccountName

`string | valueFrom` · required

The name of the ServiceAccount the token authenticates as. Applied as the
"kubernetes.io/service-account.name" annotation; the ServiceAccount must exist in the
same namespace as the Secret. Accepts a literal name or a reference to a
KubernetesServiceAccount resource, so a chart can create the identity and its
long-lived token in one run.

- references: KubernetesServiceAccount (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: spec.name}}

## Validation Rules

- `secret_data_required`: Exactly one secret data type must be provided (opaque, tls, docker_config_json, basic_auth, ssh_auth, or service_account_token)

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesSecret, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.secret_name` | `string` | The name of the created Kubernetes Secret. This is the primary identifier for referencing the secret in other resources. |
| `status.outputs.secret_namespace` | `string` | The namespace where the Kubernetes Secret was created. |
| `status.outputs.secret_type` | `string` | The Kubernetes secret type string. Possible values: "Opaque", "kubernetes.io/tls", "kubernetes.io/dockerconfigjson", "kubernetes.io/basic-auth", "kubernetes.io/ssh-auth", "kubernetes.io/service-account-token" |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.serviceAccountToken.serviceAccountName` | KubernetesServiceAccount | `spec.name` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| KubernetesAgentSandbox | `spec.podTemplate.spec.volumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.volumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.volumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.volumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.volumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.volumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.volumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.volumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.volumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.volumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.volumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.initContainers[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.initContainers[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.containers[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.containers[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.ephemeralContainers[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.ephemeralContainers[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandbox | `spec.podTemplate.spec.imagePullSecrets[].name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxController | `spec.controller.tracing.headers.secret` | `status.outputs.secret_name` |
| KubernetesAgentSandboxController | `spec.router.authorization.scopedToken.v1Secret.secret` | `status.outputs.secret_name` |
| KubernetesAgentSandboxController | `spec.router.authorization.scopedToken.verificationKeys.secret` | `status.outputs.secret_name` |
| KubernetesAgentSandboxController | `spec.router.tls.clientCa.secret` | `status.outputs.secret_name` |
| KubernetesAgentSandboxController | `spec.router.telemetry.headers.secret` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.volumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.volumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.volumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.volumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.volumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.volumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.volumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.volumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.volumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.volumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.volumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.initContainers[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.initContainers[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.containers[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.containers[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.ephemeralContainers[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.ephemeralContainers[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesAgentSandboxTemplate | `spec.podTemplate.spec.imagePullSecrets[].name` | `status.outputs.secret_name` |
| KubernetesAgentSubstrate | `spec.database.external.readWriteConnectionString.name` | `status.outputs.secret_name` |
| KubernetesAgentSubstrate | `spec.database.external.ownerConnectionString.name` | `status.outputs.secret_name` |
| KubernetesAgentSubstrate | `spec.database.cloudSql.readWriteConnectionString.name` | `status.outputs.secret_name` |
| KubernetesAgentSubstrate | `spec.database.cloudSql.ownerConnectionString.name` | `status.outputs.secret_name` |
| KubernetesAgentSubstrate | `spec.storage.s3.credentials.secretName` | `status.outputs.secret_name` |
| KubernetesCronJob | `spec.jobTemplate.pod.imagePullSecrets` | `spec.name` |
| KubernetesCronJob | `spec.jobTemplate.pod.volumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesCronJob | `spec.jobTemplate.pod.volumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesCronJob | `spec.jobTemplate.pod.volumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesCronJob | `spec.jobTemplate.pod.volumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesCronJob | `spec.jobTemplate.pod.volumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesCronJob | `spec.jobTemplate.pod.volumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesCronJob | `spec.jobTemplate.pod.volumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesCronJob | `spec.jobTemplate.pod.volumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesCronJob | `spec.jobTemplate.pod.volumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesCronJob | `spec.jobTemplate.pod.volumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesCronJob | `spec.jobTemplate.pod.volumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesDaemonSet | `spec.pod.imagePullSecrets` | `spec.name` |
| KubernetesDaemonSet | `spec.pod.volumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesDaemonSet | `spec.pod.volumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDaemonSet | `spec.pod.volumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDaemonSet | `spec.pod.volumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDaemonSet | `spec.pod.volumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDaemonSet | `spec.pod.volumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDaemonSet | `spec.pod.volumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesDaemonSet | `spec.pod.volumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesDaemonSet | `spec.pod.volumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDaemonSet | `spec.pod.volumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDaemonSet | `spec.pod.volumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesDeployment | `spec.pod.imagePullSecrets` | `spec.name` |
| KubernetesDeployment | `spec.pod.volumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesDeployment | `spec.pod.volumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDeployment | `spec.pod.volumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDeployment | `spec.pod.volumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDeployment | `spec.pod.volumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDeployment | `spec.pod.volumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDeployment | `spec.pod.volumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesDeployment | `spec.pod.volumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesDeployment | `spec.pod.volumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDeployment | `spec.pod.volumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesDeployment | `spec.pod.volumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesFlagd | `spec.pod.imagePullSecrets` | `spec.name` |
| KubernetesFlagd | `spec.pod.volumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesFlagd | `spec.pod.volumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesFlagd | `spec.pod.volumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesFlagd | `spec.pod.volumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesFlagd | `spec.pod.volumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesFlagd | `spec.pod.volumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesFlagd | `spec.pod.volumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesFlagd | `spec.pod.volumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesFlagd | `spec.pod.volumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesFlagd | `spec.pod.volumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesFlagd | `spec.pod.volumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesGateway | `spec.listeners[].tls.certificateRefs[].name` | `status.outputs.secret_name` |
| KubernetesGateway | `spec.tls.backend.clientCertificateRef.name` | `status.outputs.secret_name` |
| KubernetesIngress | `spec.tls[].secretName` | `status.outputs.secret_name` |
| KubernetesJob | `spec.pod.imagePullSecrets` | `spec.name` |
| KubernetesJob | `spec.pod.volumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesJob | `spec.pod.volumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesJob | `spec.pod.volumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesJob | `spec.pod.volumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesJob | `spec.pod.volumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesJob | `spec.pod.volumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesJob | `spec.pod.volumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesJob | `spec.pod.volumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesJob | `spec.pod.volumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesJob | `spec.pod.volumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesJob | `spec.pod.volumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesKarapace | `spec.httpAuthentication.basic.secretName` | `status.outputs.secret_name` |
| KubernetesListenerSet | `spec.listeners[].tls.certificateRefs[].name` | `status.outputs.secret_name` |
| KubernetesMetricsServer | `spec.tls.existingSecretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.imagePullSecrets[].name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecars[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecars[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecarVolumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecarVolumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecarVolumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecarVolumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecarVolumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecarVolumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecarVolumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecarVolumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecarVolumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecarVolumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].sidecarVolumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecars[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecars[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecarVolumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecarVolumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecarVolumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecarVolumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecarVolumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecarVolumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecarVolumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecarVolumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecarVolumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecarVolumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].arbiter.sidecarVolumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecars[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecars[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecarVolumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecarVolumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecarVolumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecarVolumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecarVolumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecarVolumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecarVolumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecarVolumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecarVolumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecarVolumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].nonvoting.sidecarVolumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecars[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecars[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecarVolumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecarVolumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecarVolumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecarVolumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecarVolumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecarVolumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecarVolumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecarVolumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecarVolumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecarVolumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].hidden.sidecarVolumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.replsets[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.secrets.users` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.secrets.ssl` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.secrets.sslInternal` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.secrets.sslPBM` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.secrets.keyFile` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.secrets.encryptionKey` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.secrets.vault` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.secrets.sse` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.secrets.ldapSecret` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.backup.storages.*.s3.credentialsSecret` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.backup.storages.*.minio.credentialsSecret` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.backup.storages.*.minio.caBundle.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.backup.storages.*.gcs.credentialsSecret` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.backup.storages.*.azure.credentialsSecret` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.backup.storages.*.oss.credentialsSecret` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.backup.storages.*.oss.serverSideEncryption.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.backup.storages.*.oci.credentials.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.backup.storages.*.oci.serverSideEncryption.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecars[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecars[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecarVolumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecarVolumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecarVolumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecarVolumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecarVolumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecarVolumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecarVolumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecarVolumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecarVolumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecarVolumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.sidecarVolumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecars[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecars[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecars[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecars[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecars[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecars[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.configsvrReplSet.envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecars[].envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecars[].env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecarVolumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecarVolumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecarVolumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecarVolumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecarVolumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecarVolumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecarVolumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecarVolumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecarVolumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecarVolumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.sidecarVolumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.sharding.mongos.envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.users[].passwordSecretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.logcollector.env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.logcollector.envFrom[].secretRef.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.logcollector.logrotate.extraConfig.name` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.vault.tlsSecret` | `status.outputs.secret_name` |
| KubernetesMongodb | `spec.vault.syncUsers.tokenSecret` | `status.outputs.secret_name` |
| KubernetesMongodbClusterSync | `spec.imagePullSecrets[].name` | `status.outputs.secret_name` |
| KubernetesMongodbClusterSync | `spec.source.credentialsSecret` | `status.outputs.secret_name` |
| KubernetesMongodbClusterSync | `spec.env[].valueFrom.secretKeyRef.name` | `status.outputs.secret_name` |
| KubernetesMongodbRestore | `spec.backupSource.s3.credentialsSecret` | `status.outputs.secret_name` |
| KubernetesMongodbRestore | `spec.backupSource.minio.credentialsSecret` | `status.outputs.secret_name` |
| KubernetesMongodbRestore | `spec.backupSource.minio.caBundle.name` | `status.outputs.secret_name` |
| KubernetesMongodbRestore | `spec.backupSource.gcs.credentialsSecret` | `status.outputs.secret_name` |
| KubernetesMongodbRestore | `spec.backupSource.azure.credentialsSecret` | `status.outputs.secret_name` |
| KubernetesMongodbRestore | `spec.backupSource.oss.credentialsSecret` | `status.outputs.secret_name` |
| KubernetesMongodbRestore | `spec.backupSource.oss.serverSideEncryption.secretName` | `status.outputs.secret_name` |
| KubernetesMongodbRestore | `spec.backupSource.oci.credentials.secretName` | `status.outputs.secret_name` |
| KubernetesMongodbRestore | `spec.backupSource.oci.serverSideEncryption.secretName` | `status.outputs.secret_name` |
| KubernetesOpenSearch | `spec.security.transportTls.caSecret` | `status.outputs.secret_name` |
| KubernetesOpenSearch | `spec.security.config.securityConfigSecret` | `status.outputs.secret_name` |
| KubernetesOpenSearch | `spec.security.config.adminSecret` | `status.outputs.secret_name` |
| KubernetesOpenSearch | `spec.security.config.adminCredentialsSecret` | `status.outputs.secret_name` |
| KubernetesOpenSearch | `spec.dashboards.opensearchCredentialsSecret` | `status.outputs.secret_name` |
| KubernetesOpenSearch | `spec.monitoring.monitoringUserSecret` | `status.outputs.secret_name` |
| KubernetesOpenSearch | `spec.keystore[].secret` | `status.outputs.secret_name` |
| KubernetesPerconaMongoOperator | `spec.imagePullSecrets[].name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].tlsConfig.ca.secret.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].tlsConfig.cert.secret.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].tlsConfig.keySecret.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].bearerTokenSecret.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].authorization.credentials.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].basicAuth.username.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].basicAuth.password.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].oauth2.clientId.secret.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].oauth2.clientSecret.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].oauth2.tlsConfig.ca.secret.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].oauth2.tlsConfig.cert.secret.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].oauth2.tlsConfig.keySecret.name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].oauth2.proxyConnectHeader.*.values[].name` | `status.outputs.secret_name` |
| KubernetesPodMonitor | `spec.podMetricsEndpoints[].proxyConnectHeader.*.values[].name` | `status.outputs.secret_name` |
| KubernetesRabbitMq | `spec.tls.caSecretName` | `status.outputs.secret_name` |
| KubernetesServiceAccount | `spec.imagePullSecrets` | `spec.name` |
| KubernetesServiceMonitor | `spec.endpoints[].tlsConfig.ca.secret.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].tlsConfig.cert.secret.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].tlsConfig.keySecret.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].bearerTokenSecret.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].authorization.credentials.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].basicAuth.username.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].basicAuth.password.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].oauth2.clientId.secret.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].oauth2.clientSecret.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].oauth2.tlsConfig.ca.secret.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].oauth2.tlsConfig.cert.secret.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].oauth2.tlsConfig.keySecret.name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].oauth2.proxyConnectHeader.*.values[].name` | `status.outputs.secret_name` |
| KubernetesServiceMonitor | `spec.endpoints[].proxyConnectHeader.*.values[].name` | `status.outputs.secret_name` |
| KubernetesSolr | `spec.security.basicAuthSecret` | `status.outputs.secret_name` |
| KubernetesSolrOperator | `spec.mtls.clientCertSecret` | `status.outputs.secret_name` |
| KubernetesSolrOperator | `spec.mtls.caCertSecret` | `status.outputs.secret_name` |
| KubernetesStatefulSet | `spec.pod.imagePullSecrets` | `spec.name` |
| KubernetesStatefulSet | `spec.pod.volumes[].secret.secretName` | `status.outputs.secret_name` |
| KubernetesStatefulSet | `spec.pod.volumes[].iscsi.secretRef.name` | `status.outputs.secret_name` |
| KubernetesStatefulSet | `spec.pod.volumes[].rbd.secretRef.name` | `status.outputs.secret_name` |
| KubernetesStatefulSet | `spec.pod.volumes[].flexVolume.secretRef.name` | `status.outputs.secret_name` |
| KubernetesStatefulSet | `spec.pod.volumes[].cinder.secretRef.name` | `status.outputs.secret_name` |
| KubernetesStatefulSet | `spec.pod.volumes[].cephfs.secretRef.name` | `status.outputs.secret_name` |
| KubernetesStatefulSet | `spec.pod.volumes[].azureFile.secretName` | `status.outputs.secret_name` |
| KubernetesStatefulSet | `spec.pod.volumes[].projected.sources[].secret.name` | `status.outputs.secret_name` |
| KubernetesStatefulSet | `spec.pod.volumes[].scaleIO.secretRef.name` | `status.outputs.secret_name` |
| KubernetesStatefulSet | `spec.pod.volumes[].storageos.secretRef.name` | `status.outputs.secret_name` |
| KubernetesStatefulSet | `spec.pod.volumes[].csi.nodePublishSecretRef.name` | `status.outputs.secret_name` |
| KubernetesStigmer | `spec.runner.model.existingSecretName` | `status.outputs.secret_name` |
| KubernetesStigmer | `spec.temporal.external.tls.existingSecret.name` | `status.outputs.secret_name` |
| KubernetesStigmer | `spec.temporal.external.apiKey.existingSecret.name` | `status.outputs.secret_name` |
| KubernetesStigmer | `spec.objectStore.s3.credentials.existingSecretName` | `status.outputs.secret_name` |
| KubernetesStigmer | `spec.identity.bundled.smtp.credentials.existingSecretName` | `status.outputs.secret_name` |
| KubernetesStigmer | `spec.enterprise.license.existingSecret.name` | `status.outputs.secret_name` |

## See Also

- [Overview](../README.md)
