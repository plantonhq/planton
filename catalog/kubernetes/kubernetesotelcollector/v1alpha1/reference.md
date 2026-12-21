# KubernetesOtelCollector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesOtelCollectorSpec** declares one OpenTelemetry Collector —
the telemetry pipeline that receives, processes and exports logs,
metrics and traces — as an `OpenTelemetryCollector` custom resource
reconciled by the OpenTelemetry Operator (deploy
KubernetesOtelOperator first).

THE PIPELINE IS THE PRODUCT: `config_yaml` carries the collector's
own configuration document (receivers → processors → exporters wired
into service pipelines) on the collector's OWN open contract — the
OpenTelemetry component registry is unbounded by design, so this is
the upstream grain, not an escape hatch. The presets carry the
high-demand pipelines ready to remix: cluster logs → Loki (daemonset
mode — this kind is how logs reach a KubernetesLoki), traces →
Tempo, and OTLP fan-in → both.

MODES: `deployment` (default) for a scalable gateway/fan-in
collector; `daemonset` for per-node collection (log files, host and
kubelet metrics — pair with `volumes` hostPath mounts to reach
/var/log); `statefulset` when the target allocator or persistent
queues need stable identities; `sidecar` registers the CR for the
operator's per-pod injection (pods opt in with the
`sidecar.opentelemetry.io/inject` annotation) — no standalone
workload is created.

SECRETS: never inline credentials in `config_yaml`. Load them as
environment variables from existing Secrets (`env_from_secrets`) and
reference them in the config as `${env:VAR_NAME}` — the collector
expands them at start, so tokens never land in the rendered
ConfigMap.

PERMISSIONS: receivers that read cluster state (k8s_events,
kubeletstats, k8s_cluster, filelog with kubernetes enrichment) need
RBAC beyond the default ServiceAccount — compose a
KubernetesServiceAccount + KubernetesRbac and set `service_account`.

The operator injects the collector image when `image` is empty and
derives Service ports from the declared receivers — the exported
OTLP endpoints assume the standard `otlp` receiver on 4317/4318
(every preset declares it).

## Example

```yaml
# Full-surface hack manifest for the offline plan/preview proofs: every
# module-rendered arm of the collector CR expressed at once — statefulset
# mode with the operator-managed autoscaler (CPU + memory targets), a
# custom image, an existing ServiceAccount, plain env vars plus the
# secret-env credential path (referenced in config as ${env:...} — the
# secret-safe contract), emptyDir and secret volumes with mounts, an
# extra UDP Service port the operator cannot infer, resources sized with
# the memory_limiter, and full scheduling — while the spec's validation
# rules stay satisfied (autoscaler excludes replicas; scaling only in
# workload modes).
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesOtelCollector
metadata:
  name: otel-gateway-full
spec:
  namespace:
    value: observability
  createNamespace: true
  mode: statefulset
  configYaml: |
    receivers:
      otlp:
        protocols:
          grpc:
            endpoint: 0.0.0.0:4317
          http:
            endpoint: 0.0.0.0:4318
      syslog:
        udp:
          listen_address: 0.0.0.0:54527
        protocol: rfc5424
    processors:
      memory_limiter:
        check_interval: 1s
        limit_mib: 400
        spike_limit_mib: 100
      batch: {}
    exporters:
      otlphttp:
        endpoint: http://tempo.observability.svc.cluster.local:4318
        headers:
          authorization: "Bearer ${env:TEMPO_BEARER_TOKEN}"
    service:
      pipelines:
        traces:
          receivers: [otlp]
          processors: [memory_limiter, batch]
          exporters: [otlphttp]
        logs:
          receivers: [syslog]
          processors: [memory_limiter, batch]
          exporters: [otlphttp]
  autoscaler:
    minReplicas: 2
    maxReplicas: 5
    targetCpuUtilization: 75
    targetMemoryUtilization: 80
  image: mirror.example.com/otel/custom-collector:0.156.0
  serviceAccount: otel-gateway-sa
  env:
    GOMAXPROCS: "2"
  envFromSecrets:
    - tempo-credentials
  volumes:
    - name: scratch
      mountPath: /var/lib/otelcol
      emptyDir:
        sizeLimit: 1Gi
    - name: extra-ca
      mountPath: /etc/ssl/extra
      readOnly: true
      secret:
        name: extra-ca-bundle
        key: ca.crt
  additionalPorts:
    - name: syslog
      port: 54527
      protocol: UDP
  resources:
    requests:
      cpu: 200m
      memory: 512Mi
    limits:
      memory: 512Mi
  scheduling:
    nodeSelector:
      workload: observability
    tolerations:
      - key: dedicated
        operator: Equal
        value: observability
        effect: NoSchedule
    priorityClassName: high-priority
  podSecurityContext:
    runAsNonRoot: true
    fsGroup: 10001
    fsGroupChangePolicy: OnRootMismatch
    seccompProfile:
      type: RuntimeDefault
  serviceMonitorEnabled: true
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.mode` | `enum` |  | `deployment` |  |
| `spec.configYaml` | `string` | yes |  |  |
| `spec.replicas` | `int32` |  | `1` |  |
| `spec.autoscaler` | `KubernetesOtelCollectorAutoscaler` |  |  |  |
| `spec.autoscaler.minReplicas` | `int32` |  | `1` |  |
| `spec.autoscaler.maxReplicas` | `int32` |  |  |  |
| `spec.autoscaler.targetCpuUtilization` | `int32` |  | `80` |  |
| `spec.autoscaler.targetMemoryUtilization` | `int32` |  |  |  |
| `spec.image` | `string` |  |  |  |
| `spec.serviceAccount` | `string` |  |  |  |
| `spec.env` | `map<string, string>` |  |  |  |
| `spec.envFromSecrets` | `[]string` |  |  |  |
| `spec.volumes` | `[]VolumeMount` |  |  |  |
| `spec.volumes[].name` | `string` | yes |  |  |
| `spec.volumes[].mountPath` | `string` | yes |  |  |
| `spec.volumes[].readOnly` | `bool` |  |  |  |
| `spec.volumes[].subPath` | `string` |  |  |  |
| `spec.volumes[].subPathExpr` | `string` |  |  |  |
| `spec.volumes[].mountPropagation` | `string` |  |  |  |
| `spec.volumes[].recursiveReadOnly` | `string` |  |  |  |
| `spec.volumes[].bindMountOptions` | `[]string` |  |  |  |
| `spec.volumes[].configMap` | `ConfigMapVolumeSource` |  |  |  |
| `spec.volumes[].configMap.name` | `string` | yes |  |  |
| `spec.volumes[].configMap.key` | `string` |  |  |  |
| `spec.volumes[].configMap.path` | `string` |  |  |  |
| `spec.volumes[].configMap.defaultMode` | `int32` |  |  |  |
| `spec.volumes[].secret` | `SecretVolumeSource` |  |  |  |
| `spec.volumes[].secret.name` | `string` | yes |  |  |
| `spec.volumes[].secret.key` | `string` |  |  |  |
| `spec.volumes[].secret.path` | `string` |  |  |  |
| `spec.volumes[].secret.defaultMode` | `int32` |  |  |  |
| `spec.volumes[].hostPath` | `HostPathVolumeSource` |  |  |  |
| `spec.volumes[].hostPath.path` | `string` | yes |  |  |
| `spec.volumes[].hostPath.type` | `string` |  |  |  |
| `spec.volumes[].emptyDir` | `EmptyDirVolumeSource` |  |  |  |
| `spec.volumes[].emptyDir.medium` | `string` |  |  |  |
| `spec.volumes[].emptyDir.sizeLimit` | `string` |  |  |  |
| `spec.volumes[].pvc` | `PvcVolumeSource` |  |  |  |
| `spec.volumes[].pvc.claimName` | `string` | yes |  |  |
| `spec.volumes[].pvc.readOnly` | `bool` |  |  |  |
| `spec.volumes[].serviceAccountToken` | `ServiceAccountTokenVolumeSource` |  |  |  |
| `spec.volumes[].serviceAccountToken.audience` | `string` | yes |  |  |
| `spec.volumes[].serviceAccountToken.expirationSeconds` | `int64` |  |  |  |
| `spec.volumes[].serviceAccountToken.path` | `string` |  |  |  |
| `spec.volumes[].clusterTrustBundle` | `ClusterTrustBundleVolumeSource` |  |  |  |
| `spec.volumes[].clusterTrustBundle.name` | `string \| valueFrom` |  |  | KubernetesAgentSubstrate (`status.outputs.api_trust_bundle_name`) |
| `spec.volumes[].clusterTrustBundle.signerName` | `string` |  |  |  |
| `spec.volumes[].clusterTrustBundle.labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.volumes[].clusterTrustBundle.labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.volumes[].clusterTrustBundle.labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.volumes[].clusterTrustBundle.labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.volumes[].clusterTrustBundle.labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.volumes[].clusterTrustBundle.labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.volumes[].clusterTrustBundle.optional` | `bool` |  |  |  |
| `spec.volumes[].clusterTrustBundle.path` | `string` |  |  |  |
| `spec.volumes[].podCertificate` | `PodCertificateVolumeSource` |  |  |  |
| `spec.volumes[].podCertificate.signerName` | `string` | yes |  |  |
| `spec.volumes[].podCertificate.keyType` | `string` |  |  |  |
| `spec.volumes[].podCertificate.maxExpirationSeconds` | `int32` |  |  |  |
| `spec.volumes[].podCertificate.credentialBundlePath` | `string` |  |  |  |
| `spec.volumes[].podCertificate.keyPath` | `string` |  |  |  |
| `spec.volumes[].podCertificate.certificateChainPath` | `string` |  |  |  |
| `spec.volumes[].podCertificate.userAnnotations` | `map<string, string>` |  |  |  |
| `spec.additionalPorts` | `[]KubernetesOtelCollectorPort` |  |  |  |
| `spec.additionalPorts[].name` | `string` | yes |  |  |
| `spec.additionalPorts[].port` | `int32` |  |  |  |
| `spec.additionalPorts[].protocol` | `string` |  | `TCP` |  |
| `spec.resources` | `ContainerResources` |  |  |  |
| `spec.resources.limits` | `CpuMemory` |  |  |  |
| `spec.resources.limits.cpu` | `string` |  |  |  |
| `spec.resources.limits.memory` | `string` |  |  |  |
| `spec.resources.requests` | `CpuMemory` |  |  |  |
| `spec.resources.requests.cpu` | `string` |  |  |  |
| `spec.resources.requests.memory` | `string` |  |  |  |
| `spec.scheduling` | `KubernetesOtelCollectorScheduling` |  |  |  |
| `spec.scheduling.nodeSelector` | `map<string, string>` |  |  |  |
| `spec.scheduling.tolerations` | `[]KubernetesCoreV1ApiToleration` |  |  |  |
| `spec.scheduling.tolerations[].key` | `string` |  |  |  |
| `spec.scheduling.tolerations[].operator` | `string` |  |  |  |
| `spec.scheduling.tolerations[].value` | `string` |  |  |  |
| `spec.scheduling.tolerations[].effect` | `string` |  |  |  |
| `spec.scheduling.tolerations[].tolerationSeconds` | `int64` |  |  |  |
| `spec.scheduling.priorityClassName` | `string` |  |  |  |
| `spec.podSecurityContext` | `KubernetesCoreV1ApiPodSecurityContext` |  |  |  |
| `spec.podSecurityContext.seLinuxOptions` | `KubernetesCoreV1ApiSELinuxOptions` |  |  |  |
| `spec.podSecurityContext.seLinuxOptions.user` | `string` |  |  |  |
| `spec.podSecurityContext.seLinuxOptions.role` | `string` |  |  |  |
| `spec.podSecurityContext.seLinuxOptions.type` | `string` |  |  |  |
| `spec.podSecurityContext.seLinuxOptions.level` | `string` |  |  |  |
| `spec.podSecurityContext.windowsOptions` | `KubernetesCoreV1ApiWindowsSecurityContextOptions` |  |  |  |
| `spec.podSecurityContext.windowsOptions.gmsaCredentialSpecName` | `string` |  |  |  |
| `spec.podSecurityContext.windowsOptions.gmsaCredentialSpec` | `string` |  |  |  |
| `spec.podSecurityContext.windowsOptions.runAsUserName` | `string` |  |  |  |
| `spec.podSecurityContext.windowsOptions.hostProcess` | `bool` |  |  |  |
| `spec.podSecurityContext.runAsUser` | `int64` |  |  |  |
| `spec.podSecurityContext.runAsGroup` | `int64` |  |  |  |
| `spec.podSecurityContext.runAsNonRoot` | `bool` |  |  |  |
| `spec.podSecurityContext.supplementalGroups` | `[]int64` |  |  |  |
| `spec.podSecurityContext.supplementalGroupsPolicy` | `string` |  |  |  |
| `spec.podSecurityContext.fsGroup` | `int64` |  |  |  |
| `spec.podSecurityContext.sysctls` | `[]KubernetesCoreV1ApiSysctl` |  |  |  |
| `spec.podSecurityContext.sysctls[].name` | `string` | yes |  |  |
| `spec.podSecurityContext.sysctls[].value` | `string` | yes |  |  |
| `spec.podSecurityContext.fsGroupChangePolicy` | `string` |  |  |  |
| `spec.podSecurityContext.seccompProfile` | `KubernetesCoreV1ApiSeccompProfile` |  |  |  |
| `spec.podSecurityContext.seccompProfile.type` | `string` |  |  |  |
| `spec.podSecurityContext.seccompProfile.localhostProfile` | `string` |  |  |  |
| `spec.podSecurityContext.appArmorProfile` | `KubernetesCoreV1ApiAppArmorProfile` |  |  |  |
| `spec.podSecurityContext.appArmorProfile.type` | `string` |  |  |  |
| `spec.podSecurityContext.appArmorProfile.localhostProfile` | `string` |  |  |  |
| `spec.podSecurityContext.seLinuxChangePolicy` | `string` |  |  |  |
| `spec.serviceMonitorEnabled` | `bool` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Namespace to deploy into. Accepts a literal namespace name or a
reference to a KubernetesNamespace resource.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}} -- a bare string does not parse

### spec.createNamespace

`bool`

When true, the namespace is created (with the standard Planton
governance labels) before deploying and deleted with the resource.
When false, the namespace must already exist.

### spec.mode

`enum` · optional (explicit presence)

How the collector runs. Empty = deployment.

- default: `deployment`
- rule: {"enum":{"definedOnly":true}}

Allowed values (use exactly as shown):

- `kubernetes_otel_collector_mode_unspecified` -- Unspecified. Defaults to deployment.
- `deployment` -- A Deployment — the scalable gateway/fan-in shape (apps push to it, it fans out to backends). The default.
- `daemonset` -- A DaemonSet — one collector per node, for log files and host/kubelet metrics that only exist node-locally.
- `statefulset` -- A StatefulSet — stable identities, for the target allocator and persistent sending queues.
- `sidecar` -- No standalone workload: the operator injects this collector as a sidecar into pods annotated `sidecar.opentelemetry.io/inject`.

### spec.configYaml

`string` · required

The collector configuration document (YAML): receivers,
processors, exporters, connectors, extensions and the service
pipelines wiring them together. Validated for shape by the
operator's admission webhook at apply time. See the SECRETS note
above — credentials ride environment variables, never this
document.

- rule: {"required":true}

### spec.replicas

`int32` · optional (explicit presence)

Number of collector replicas. Deployment/statefulset modes only —
daemonset runs one per node and sidecar runs inside the target
pods. Ignored when `autoscaler` is set.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.autoscaler

`KubernetesOtelCollectorAutoscaler`

Horizontal autoscaling (the operator manages an HPA for the
collector). Deployment/statefulset modes only.

- rule: max_replicas must be at least min_replicas

### spec.autoscaler.minReplicas

`int32` · optional (explicit presence)

Minimum replicas.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.autoscaler.maxReplicas

`int32`

Maximum replicas.

- rule: {"int32":{"gte":1}}

### spec.autoscaler.targetCpuUtilization

`int32` · optional (explicit presence)

Target average CPU utilization percent across replicas.

- default: `80`
- rule: {"int32":{"lte":100,"gte":1}}

### spec.autoscaler.targetMemoryUtilization

`int32` · optional (explicit presence)

Target average memory utilization percent across replicas. Empty =
CPU-only scaling.

- rule: {"int32":{"lte":100,"gte":1}}

### spec.image

`string`

Collector image. Empty = the operator's default (the
opentelemetry-collector-k8s distribution at the operator's paired
version — override fleet-wide via the operator kind's
`default_collector_image`). Set for a custom distribution with
extra components (e.g. a builder image carrying a vendor
exporter).

### spec.serviceAccount

`string`

Existing ServiceAccount to run as. Empty = the operator creates a
default one. Set when the pipeline reads cluster state (see the
PERMISSIONS note above).

### spec.env

`map<string, string>`

Plain environment variables for the collector container
(referenced in config as `${env:NAME}`).

### spec.envFromSecrets

`[]string`

Names of existing Secrets loaded WHOLE as environment variables
(each key becomes a variable) — the credential path for exporters;
see the SECRETS note above.

### spec.volumes

`[]VolumeMount`

Volumes mounted into the collector container. The daemonset
log-collection pattern mounts /var/log/pods (hostPath, read-only);
checkpoint state for the filelog receiver rides a hostPath or
emptyDir.

- rule: a volume mount takes at most one source (configMap, secret, hostPath, emptyDir, pvc, serviceAccountToken, clusterTrustBundle or podCertificate)

### spec.volumes[].name

`string` · required

Name of the volume mount. Must be unique within the container.
Used to correlate with the volume definition.

- rule: {"required":true}

### spec.volumes[].mountPath

`string` · required

Path within the container at which the volume should be mounted.
Must be an absolute path.

- rule: {"required":true}

### spec.volumes[].readOnly

`bool`

Whether the volume should be mounted read-only.
Default is false.

### spec.volumes[].subPath

`string`

Path within the volume from which the container's volume should be mounted.
Defaults to "" (volume's root).
Useful for mounting a subdirectory of a volume.

### spec.volumes[].subPathExpr

`string`

Expanded path within the volume from which the container's volume should be
mounted. Behaves similarly to SubPath but environment variable references
$(VAR_NAME) are expanded using the container's environment. Defaults to ""
(volume's root). SubPathExpr and SubPath are mutually exclusive.

### spec.volumes[].mountPropagation

`string` · optional (explicit presence)

mountPropagation determines how mounts are propagated from the host to
container and the other way around. When not set, MountPropagationNone is
used. This field is beta in 1.10. When RecursiveReadOnly is set to
IfPossible or to Enabled, MountPropagation must be None or unspecified
(which defaults to None).

- rule: {"string":{"in":["None","HostToContainer","Bidirectional"]}}

### spec.volumes[].recursiveReadOnly

`string` · optional (explicit presence)

`recursiveReadOnly` specifies whether read-only mounts should be handled
recursively.

If ReadOnly is false, this field has no meaning and must be unspecified.

If ReadOnly is true, and this field is set to Disabled, the mount is not
made recursively read-only.  If this field is set to IfPossible, the mount
is made recursively read-only, if it is supported by the container runtime.
If this field is set to Enabled, the mount is made recursively read-only if
it is supported by the container runtime, otherwise the pod will not be
started and an error will be generated to indicate the reason.

If this field is set to IfPossible or Enabled, MountPropagation must be set
to None (or be unspecified, which defaults to None).

If this field is not specified, it is treated as an equivalent of Disabled.

- rule: {"string":{"in":["Disabled","IfPossible","Enabled"]}}

### spec.volumes[].bindMountOptions

`[]string`

bindMountOptions is the list of additional bind mount options to apply when
mounting this volume into the container. Allowed values are noexec, nodev,
and nosuid. These are Linux mount options and have no effect on Windows
nodes. This field is not supported with image volumes. This is an alpha
field and requires enabling the VolumeBindMountOptions feature gate.

### spec.volumes[].configMap

`ConfigMapVolumeSource`

ConfigMap volume source.
Use this to mount a ConfigMap as a file or directory.

### spec.volumes[].configMap.name

`string` · required

Name of the ConfigMap to mount.
Can reference a ConfigMap defined in spec.config_maps or an existing one in the namespace.

- rule: {"required":true}

### spec.volumes[].configMap.key

`string`

Specific key from the ConfigMap to mount as a single file.
If not specified, all keys are mounted as files in the directory.

### spec.volumes[].configMap.path

`string`

If key is specified, this is the filename to use for the mounted file.
Defaults to the key name if not specified.
Example: key="config" path="app.yaml" mounts the "config" key as "app.yaml"

### spec.volumes[].configMap.defaultMode

`int32`

Mode bits to use on created files. Must be a value between 0 and 0777.
Defaults to 0644.
Use 0755 (493 in decimal) for executable scripts.

### spec.volumes[].secret

`SecretVolumeSource`

Secret volume source.
Use this to mount a Secret as a file or directory.

### spec.volumes[].secret.name

`string` · required

Name of the Secret to mount.

- rule: {"required":true}

### spec.volumes[].secret.key

`string`

Specific key from the Secret to mount as a single file.
If not specified, all keys are mounted as files in the directory.

### spec.volumes[].secret.path

`string`

If key is specified, this is the filename to use for the mounted file.
Defaults to the key name if not specified.

### spec.volumes[].secret.defaultMode

`int32`

Mode bits to use on created files. Must be a value between 0 and 0777.
Defaults to 0644.

### spec.volumes[].hostPath

`HostPathVolumeSource`

HostPath volume source.
Use this to mount a file or directory from the host node's filesystem.
Common for DaemonSets that need access to node-level resources.

### spec.volumes[].hostPath.path

`string` · required

Path on the host to mount.

- rule: {"required":true}

### spec.volumes[].hostPath.type

`string`

Type of the host path.
Valid values:
  "" - Empty string (default) means no check is performed before mounting
  "DirectoryOrCreate" - Create directory if it doesn't exist
  "Directory" - Directory must exist
  "FileOrCreate" - Create file if it doesn't exist
  "File" - File must exist
  "Socket" - UNIX socket must exist
  "CharDevice" - Character device must exist
  "BlockDevice" - Block device must exist

- rule: Type must be one of: "", "DirectoryOrCreate", "Directory", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice"

### spec.volumes[].emptyDir

`EmptyDirVolumeSource`

EmptyDir volume source.
Use this for temporary storage that is erased when the pod is removed.
Useful for scratch space, caching, or sharing data between containers.

### spec.volumes[].emptyDir.medium

`string`

Medium for the empty directory.
"" (default) uses the node's default medium (typically disk).
"Memory" uses a tmpfs (RAM-backed filesystem).

Memory-backed volumes are faster but:
- Count against container memory limits
- Are lost on node restart
- Should have sizeLimit set to prevent OOM

- rule: Medium must be either "" or "Memory"

### spec.volumes[].emptyDir.sizeLimit

`string`

Size limit for the empty directory.
Format: Kubernetes quantity (e.g., "1Gi", "500Mi").
Only strictly enforced when medium is "Memory".
For disk-backed volumes, this is a best-effort limit.

### spec.volumes[].pvc

`PvcVolumeSource`

PersistentVolumeClaim volume source.
Use this to mount an existing PVC.
For StatefulSets, this can reference a volumeClaimTemplate.

### spec.volumes[].pvc.claimName

`string` · required

Name of the PersistentVolumeClaim to mount.
For StatefulSets, this can be the name of a volumeClaimTemplate.

- rule: {"required":true}

### spec.volumes[].pvc.readOnly

`bool`

Whether the PVC should be mounted read-only.
Default is false.

### spec.volumes[].serviceAccountToken

`ServiceAccountTokenVolumeSource`

Projected ServiceAccount token volume source.
Use this to mount a short-lived, audience-bound identity token that the
kubelet issues for the pod's ServiceAccount and rotates automatically.

### spec.volumes[].serviceAccountToken.audience

`string` · required

Intended audience of the token. The receiving service must identify
itself with this audience when verifying the token; a token minted for a
different audience is rejected. Required: an audience-less token would be
replayable against any service in the cluster.

- rule: {"required":true}

### spec.volumes[].serviceAccountToken.expirationSeconds

`int64`

Requested lifetime of the token in seconds. The kubelet starts rotating
the token when it passes 80% of its lifetime or 24 hours, whichever is
shorter. Defaults to 3600 (1 hour). The Kubernetes API enforces a
minimum of 600 (10 minutes).

- rule: Expiration must be at least 600 seconds (the Kubernetes API minimum)

### spec.volumes[].serviceAccountToken.path

`string`

Filename for the token relative to the mount path.
Defaults to "token".

### spec.volumes[].clusterTrustBundle

`ClusterTrustBundleVolumeSource`

Projected ClusterTrustBundle volume source.
Use this to mount the CA certificates of a ClusterTrustBundle, so the
container can verify servers whose certificates a cluster signer issues
(the Agent Substrate API's, for one). The kubelet keeps the file current
as the bundle rotates, which a hand-copied ConfigMap never does.
Requires the cluster's ClusterTrustBundle and ClusterTrustBundleProjection
features (certificates.k8s.io/v1beta1).
OpenTofu engine: not supported -- the hashicorp/kubernetes provider has
no clusterTrustBundle projection; deploy the workload with the Pulumi
engine (set planton.dev/provisioner to pulumi).

- rule: set exactly one of name or signerName
- rule: labelSelector applies only with signerName

### spec.volumes[].clusterTrustBundle.name

`string | valueFrom`

The ClusterTrustBundle to project, by object name. A literal name, or a
reference to the KubernetesAgentSubstrate whose API trust bundle this is
(status.outputs.api_trust_bundle_name). Mutually exclusive with
signer_name. A by-name projection keeps the content the kubelet first
read, so for a bundle that a reinstall replaces, use signer_name.

- references: KubernetesAgentSubstrate (`status.outputs.api_trust_bundle_name`)
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesAgentSubstrate, name: <that resource's name>, fieldPath: status.outputs.api_trust_bundle_name}} -- a bare string does not parse

### spec.volumes[].clusterTrustBundle.signerName

`string`

Project every ClusterTrustBundle of this signer, deduplicated into one
file (e.g. "servicedns.podcert.ate.dev/identity"). Mutually exclusive
with name.

### spec.volumes[].clusterTrustBundle.labelSelector

`KubernetesCoreV1ApiLabelSelector`

Narrows the signer's bundles to those matching the selector. Applies only
with signer_name. Unset matches NOTHING; set but empty matches every
bundle of the signer -- upstream's own semantics.

### spec.volumes[].clusterTrustBundle.labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.volumes[].clusterTrustBundle.labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.volumes[].clusterTrustBundle.labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.volumes[].clusterTrustBundle.labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.volumes[].clusterTrustBundle.labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.volumes[].clusterTrustBundle.optional

`bool`

When true, the pod starts even if no bundle matches (the file is then
absent); when false the pod waits for the bundle.

### spec.volumes[].clusterTrustBundle.path

`string`

File name for the PEM bundle relative to the mount path.
Defaults to "ca.crt".

### spec.volumes[].podCertificate

`PodCertificateVolumeSource`

Projected pod certificate volume source.
Use this to give the container a private key and an X.509 certificate the
kubelet requests from a signer for the pod and rotates before expiry --
the client certificate a workload presents to an mTLS endpoint (the Agent
Substrate router's TLS listener, for one).
Requires the cluster's PodCertificateRequest feature
(certificates.k8s.io/v1beta1) and a signer controller for signer_name.
OpenTofu engine: not supported -- the hashicorp/kubernetes provider has
no podCertificate projection; deploy the workload with the Pulumi engine
(set planton.dev/provisioner to pulumi).

- rule: keyPath and certificateChainPath are set together

### spec.volumes[].podCertificate.signerName

`string` · required

The signer the kubelet's certificate requests are addressed to. A
controller for this signer must run in the cluster, or the pod never
starts. The Agent Substrate router's client certificates come from
"podidentity.podcert.ate.dev/identity" (the substrate's
status.outputs.router_client_signer_name).

- rule: {"required":true}

### spec.volumes[].podCertificate.keyType

`string`

The key pair the kubelet generates: RSA3072, RSA4096, ECDSAP256,
ECDSAP384, ECDSAP521 or ED25519. The signer decides which it accepts.

- rule: keyType must be one of RSA3072, RSA4096, ECDSAP256, ECDSAP384, ECDSAP521, ED25519

### spec.volumes[].podCertificate.maxExpirationSeconds

`int32` · optional (explicit presence)

The longest lifetime the certificate may have, in seconds (3600 to
7862400). Unset lets the API server choose 86400 (24 hours); the signer
may issue a shorter one, and kubernetes.io signers never exceed 24 hours.

- rule: {"int32":{"lte":7862400,"gte":3600}}

### spec.volumes[].podCertificate.credentialBundlePath

`string`

File name for the credential bundle -- one file holding the PKCS#8
private key followed by the certificate chain, so the application reads a
consistent pair in one atomic read. Defaults to "credential-bundle.pem"
when no path below is set.

### spec.volumes[].podCertificate.keyPath

`string`

File name for the private key alone. Set together with
certificate_chain_path; the application must then check the key matches
the leaf certificate, because the two files can be read mid-rotation.

### spec.volumes[].podCertificate.certificateChainPath

`string`

File name for the certificate chain alone (leaf first). Set together
with key_path.

### spec.volumes[].podCertificate.userAnnotations

`map<string, string>`

Extra information for the signer, copied into the certificate requests
the kubelet creates. Keys must be domain-prefixed; signers refuse keys
they do not recognize.

### spec.additionalPorts

`[]KubernetesOtelCollectorPort`

Extra Service ports beyond the ones the operator derives from the
declared receivers (it knows the standard components' ports —
OTLP, jaeger, zipkin, prometheus). Needed only for receivers the
operator cannot infer.

### spec.additionalPorts[].name

`string` · required

Port name (lowercase RFC-1123 label, e.g. "syslog").

- rule: {"required":true,"string":{"pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?$"}}

### spec.additionalPorts[].port

`int32`

Port number.

- rule: {"int32":{"lte":65535,"gte":1}}

### spec.additionalPorts[].protocol

`string` · optional (explicit presence)

Protocol: "TCP" (default) or "UDP".

- default: `TCP`
- rule: {"string":{"in":["TCP","UDP"]}}

### spec.resources

`ContainerResources`

CPU and memory for the collector container. Empty = no
requests/limits. Size memory with the memory_limiter processor's
limit — the collector sheds load instead of OOMing when they
agree.

### spec.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.resources.limits.cpu

`string`

### spec.resources.limits.memory

`string`

### spec.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.resources.requests.cpu

`string`

### spec.resources.requests.memory

`string`

### spec.scheduling

`KubernetesOtelCollectorScheduling`

Scheduling for the collector pods (deployment/daemonset/
statefulset modes). In sidecar mode the collector runs inside the
TARGET pods, whose scheduling this CR does not control —
tolerations and priority_class_name are rejected there (mirrored
from the CRD's own admission rules; see the message-level CEL).

### spec.scheduling.nodeSelector

`map<string, string>`

Node selector for the collector pods.

### spec.scheduling.tolerations

`[]KubernetesCoreV1ApiToleration`

Tolerations for the collector pods. A daemonset that reads every
node's logs tolerates every NoSchedule taint (`operator: Exists`,
`effect: NoSchedule`, no key): control-plane nodes and tainted pools
alike (build or GPU pools keep other pods off with a taint), so no
node's logs are skipped. A control-plane-only toleration silently
misses every other tainted node.

- rule: A toleration with operator Exists matches any value, so it takes no value

### spec.scheduling.tolerations[].key

`string`

`key` is the taint key that the toleration applies to. Empty means match
all taint keys. If the key is empty, operator must be Exists; this
combination means to match all values and all keys.

### spec.scheduling.tolerations[].operator

`string` · optional (explicit presence)

`operator` represents a key's relationship to the value. Valid operators
are Exists, Equal, Lt, and Gt. Defaults to Equal. Exists is equivalent to
wildcard for value, so that a pod can tolerate all taints of a particular
category. Lt and Gt perform numeric comparisons (requires feature gate
TaintTolerationComparisonOperators).

- rule: {"string":{"in":["Exists","Equal","Lt","Gt"]}}

### spec.scheduling.tolerations[].value

`string`

`value` is the taint value the toleration matches to. If the operator is
Exists, the value should be empty, otherwise just a regular string.

### spec.scheduling.tolerations[].effect

`string` · optional (explicit presence)

`effect` indicates the taint effect to match. Empty means match all taint
effects. When specified, allowed values are NoSchedule, PreferNoSchedule
and NoExecute.

- rule: {"string":{"in":["NoSchedule","PreferNoSchedule","NoExecute"]}}

### spec.scheduling.tolerations[].tolerationSeconds

`int64` · optional (explicit presence)

`tolerationSeconds` represents the period of time the toleration (which
must be of effect NoExecute, otherwise this field is ignored) tolerates the
taint. By default, it is not set, which means tolerate the taint forever
(do not evict). Zero and negative values will be treated as 0 (evict
immediately) by the system.

### spec.scheduling.priorityClassName

`string`

Priority class name for the collector pods.

### spec.podSecurityContext

`KubernetesCoreV1ApiPodSecurityContext`

Pod-level security context for the collector pods. The daemonset
log-collection pattern typically needs `run_as_user: 0` —
container runtimes write pod log files readable only by root, and
the default collector image runs as a non-root user that cannot
open them (the filelog receiver then reports permission errors
instead of shipping logs).

### spec.podSecurityContext.seLinuxOptions

`KubernetesCoreV1ApiSELinuxOptions`

The SELinux context to be applied to all containers. If unspecified, the
container runtime will allocate a random SELinux context for each
container.  May also be set in SecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence for that container. Note that this field
cannot be set when spec.os.name is windows.

### spec.podSecurityContext.seLinuxOptions.user

`string`

`user` is a SELinux user label that applies to the container.

### spec.podSecurityContext.seLinuxOptions.role

`string`

`role` is a SELinux role label that applies to the container.

### spec.podSecurityContext.seLinuxOptions.type

`string`

`type` is a SELinux type label that applies to the container.

### spec.podSecurityContext.seLinuxOptions.level

`string`

`level` is SELinux level label that applies to the container.

### spec.podSecurityContext.windowsOptions

`KubernetesCoreV1ApiWindowsSecurityContextOptions`

The Windows specific settings applied to all containers. If unspecified,
the options within a container's SecurityContext will be used. If set in
both SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is linux.

### spec.podSecurityContext.windowsOptions.gmsaCredentialSpecName

`string` · optional (explicit presence)

`gmsaCredentialSpecName` is the name of the GMSA credential spec to use.

### spec.podSecurityContext.windowsOptions.gmsaCredentialSpec

`string` · optional (explicit presence)

`gmsaCredentialSpec` is where the GMSA admission webhook
(https://github.com/kubernetes-sigs/windows-gmsa) inlines the contents of
the GMSA credential spec named by the GMSACredentialSpecName field.

### spec.podSecurityContext.windowsOptions.runAsUserName

`string` · optional (explicit presence)

The UserName in Windows to run the entrypoint of the container process.
Defaults to the user specified in image metadata if unspecified. May also
be set in PodSecurityContext. If set in both SecurityContext and
PodSecurityContext, the value specified in SecurityContext takes
precedence.

### spec.podSecurityContext.windowsOptions.hostProcess

`bool` · optional (explicit presence)

`hostProcess` determines if a container should be run as a 'Host Process'
container. All of a Pod's containers must have the same effective
HostProcess value (it is not allowed to have a mix of HostProcess
containers and non-HostProcess containers). In addition, if HostProcess is
true then HostNetwork must also be set to true.

### spec.podSecurityContext.runAsUser

`int64` · optional (explicit presence)

The UID to run the entrypoint of the container process. Defaults to user
specified in image metadata if unspecified. May also be set in
SecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence for that container.
Note that this field cannot be set when spec.os.name is windows.

### spec.podSecurityContext.runAsGroup

`int64` · optional (explicit presence)

The GID to run the entrypoint of the container process. Uses runtime
default if unset. May also be set in SecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence for that container. Note that this field
cannot be set when spec.os.name is windows.

### spec.podSecurityContext.runAsNonRoot

`bool` · optional (explicit presence)

Indicates that the container must run as a non-root user. If true, the
Kubelet will validate the image at runtime to ensure that it does not run
as UID 0 (root) and fail to start the container if it does. If unset or
false, no such validation will be performed. May also be set in
SecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence.

### spec.podSecurityContext.supplementalGroups

`[]int64`

A list of groups applied to the first process run in each container, in
addition to the container's primary GID and fsGroup (if specified).  If the
SupplementalGroupsPolicy feature is enabled, the supplementalGroupsPolicy
field determines whether these are in addition to or instead of any group
memberships defined in the container image. If unspecified, no additional
groups are added, though group memberships defined in the container image
may still be used, depending on the supplementalGroupsPolicy field. Note
that this field cannot be set when spec.os.name is windows.

### spec.podSecurityContext.supplementalGroupsPolicy

`string` · optional (explicit presence)

Defines how supplemental groups of the first container processes are
calculated. Valid values are "Merge" and "Strict". If not specified,
"Merge" is used. (Alpha) Using the field requires the
SupplementalGroupsPolicy feature gate to be enabled and the container
runtime must implement support for this feature. Note that this field
cannot be set when spec.os.name is windows.

- rule: {"string":{"in":["Merge","Strict"]}}

### spec.podSecurityContext.fsGroup

`int64` · optional (explicit presence)

A special supplemental group that applies to all containers in a pod. Some
volume types allow the Kubelet to change the ownership of that volume to be
owned by the pod:

1. The owning GID will be the FSGroup 2. The setgid bit is set (new files
created in the volume will be owned by FSGroup) 3. The permission bits are
OR'd with rw-rw----.

If unset, the Kubelet will not modify the ownership and permissions of any
volume. Note that this field cannot be set when spec.os.name is windows.

### spec.podSecurityContext.sysctls

`[]KubernetesCoreV1ApiSysctl`

`sysctls` hold a list of namespaced sysctls used for the pod. Pods with
unsupported sysctls (by the container runtime) might fail to launch. Note
that this field cannot be set when spec.os.name is windows.

### spec.podSecurityContext.sysctls[].name

`string` · required

`name` of a property to set.

- rule: {"string":{"minLen":"1"}}

### spec.podSecurityContext.sysctls[].value

`string` · required

`value` of a property to set.

- rule: {"string":{"minLen":"1"}}

### spec.podSecurityContext.fsGroupChangePolicy

`string` · optional (explicit presence)

fsGroupChangePolicy defines behavior of changing ownership and permission
of the volume before being exposed inside Pod. This field will only apply
to volume types which support fsGroup based ownership(and permissions). It
will have no effect on ephemeral volume types such as: secret, configmaps
and emptydir. Valid values are "OnRootMismatch" and "Always". If not
specified, "Always" is used. Note that this field cannot be set when
spec.os.name is windows.

- rule: {"string":{"in":["OnRootMismatch","Always"]}}

### spec.podSecurityContext.seccompProfile

`KubernetesCoreV1ApiSeccompProfile`

The seccomp options to use by the containers in this pod. Note that this
field cannot be set when spec.os.name is windows.

- rule: localhostProfile is required when type is Localhost, and must be unset for any other type

### spec.podSecurityContext.seccompProfile.type

`string`

type indicates which kind of seccomp profile will be applied. Valid options
are:

Localhost - a profile defined in a file on the node should be used.
RuntimeDefault - the container runtime default profile should be used.
Unconfined - no profile should be applied.

- rule: {"string":{"in":["Unconfined","RuntimeDefault","Localhost"]}}

### spec.podSecurityContext.seccompProfile.localhostProfile

`string` · optional (explicit presence)

localhostProfile indicates a profile defined in a file on the node should
be used. The profile must be preconfigured on the node to work. Must be a
descending path, relative to the kubelet's configured seccomp profile
location. Must be set if type is "Localhost". Must NOT be set for any other
type.

### spec.podSecurityContext.appArmorProfile

`KubernetesCoreV1ApiAppArmorProfile`

appArmorProfile is the AppArmor options to use by the containers in this
pod. Note that this field cannot be set when spec.os.name is windows.

### spec.podSecurityContext.appArmorProfile.type

`string`

type indicates which kind of AppArmor profile will be applied. Valid
options are: Localhost - a profile pre-loaded on the node. RuntimeDefault -
the container runtime's default profile. Unconfined - no AppArmor
enforcement.

- rule: {"string":{"in":["Unconfined","RuntimeDefault","Localhost"]}}

### spec.podSecurityContext.appArmorProfile.localhostProfile

`string` · optional (explicit presence)

localhostProfile indicates a profile loaded on the node that should be
used. The profile must be preconfigured on the node to work. Must match the
loaded name of the profile. Must be set if and only if type is "Localhost".

### spec.podSecurityContext.seLinuxChangePolicy

`string` · optional (explicit presence)

seLinuxChangePolicy defines how the container's SELinux label is applied to
all volumes used by the Pod. It has no effect on nodes that do not support
SELinux or to volumes does not support SELinux. Valid values are
"MountOption" and "Recursive".

"Recursive" means relabeling of all files on all Pod volumes by the
container runtime. This may be slow for large volumes, but allows mixing
privileged and unprivileged Pods sharing the same volume on the same node.

"MountOption" mounts all eligible Pod volumes with `-o context` mount
option. This requires all Pods that share the same volume to use the same
SELinux label. It is not possible to share the same volume among privileged
and unprivileged Pods. Eligible volumes are in-tree FibreChannel and iSCSI
volumes, and all CSI volumes whose CSI driver announces SELinux support by
setting spec.seLinuxMount: true in their CSIDriver instance. Other volumes
are always re-labelled recursively.

If not specified, "MountOption" is used.

This field affects only Pods that have SELinux label set, either in
PodSecurityContext or in SecurityContext of all containers.

All Pods that use the same volume should use the same seLinuxChangePolicy,
otherwise some pods can get stuck in ContainerCreating state. Note that
this field cannot be set when spec.os.name is windows.

Requires the SELinuxChangePolicy feature gate on the cluster; a cluster
without it drops this field from the pod.

- rule: {"string":{"in":["Recursive","MountOption"]}}

### spec.serviceMonitorEnabled

`bool`

When true, the operator creates a monitor for the collector's own
metrics, so Prometheus sees what the collector is doing: records
accepted and sent, sends that failed, and how full its sending queue
is (the first sign that a backend is refusing or away). A
ServiceMonitor on the collector's monitoring Service (port 8888) in
deployment, daemonset and statefulset modes; a PodMonitor in sidecar
mode. The collector serves these metrics either way; this only tells
Prometheus to read them. Needs the Prometheus operator's CRDs on the
cluster when the OTel operator starts: it looks for them once, at
start, so install the monitoring stack first (KubernetesOtelOperator
`depends_on` the KubernetesKubePrometheusStack). Default false.

## Validation Rules

- `spec.mode.sidecar.excludes_scheduling`: sidecar mode injects the collector into target pods — tolerations and priority_class_name have no standalone pod to apply to (the CRD rejects them at admission)
- `spec.mode.daemonset_sidecar.exclude_scaling`: replicas and autoscaler apply only to deployment/statefulset modes — a daemonset runs one collector per node and a sidecar runs inside the target pods
- `spec.autoscaler.excludes_replicas`: autoscaler manages the replica count — a non-default replicas must not be set with it

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesOtelCollector, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | namespace the collector runs in. |
| `status.outputs.collector_name` | `string` | name of the OpenTelemetryCollector custom resource (= metadata.name). The operator derives every child name from it. |
| `status.outputs.service` | `string` | name of the collector Service (`<name>-collector`) the operator creates, carrying the ports derived from the declared receivers. Empty in sidecar mode (no standalone workload exists). |
| `status.outputs.otlp_grpc_endpoint` | `string` | in-cluster OTLP gRPC ingest endpoint (`<service>:4317`) — where applications send telemetry. Valid when the config declares the standard `otlp` receiver (every preset does). Empty in sidecar mode. |
| `status.outputs.otlp_http_endpoint` | `string` | in-cluster OTLP HTTP ingest endpoint (`http://<service>:4318`). Valid when the config declares the standard `otlp` receiver. Empty in sidecar mode. |
| `status.outputs.headless_service` | `string` | name of the headless Service (`<name>-collector-headless`) — per-pod addressing for load-balancing-aware gRPC clients. Empty in sidecar mode. |
| `status.outputs.monitoring_service` | `string` | name of the monitoring Service (`<name>-collector-monitoring`, port 8888) — the collector's own metrics. Empty in sidecar mode. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.volumes[].clusterTrustBundle.name` | KubernetesAgentSubstrate | `status.outputs.api_trust_bundle_name` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| KubernetesLangfuse | `spec.observability.otlpEndpoint` | `status.outputs.otlp_http_endpoint` |
| KubernetesPlantonPlatform | `spec.observability.otlpHttpEndpoint` | `status.outputs.otlp_http_endpoint` |

## See Also

- [Overview](../README.md)
