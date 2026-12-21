# KubernetesPerconaMongoOperator

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesPerconaMongoOperatorSpec** installs the Percona Operator
for MongoDB from the official `psmdb-operator` Helm chart
(https://percona.github.io/percona-helm-charts). The operator
reconciles `PerconaServerMongoDB` custom resources into highly
available MongoDB deployments: replica sets with automated failover,
sharded clusters (mongos + config servers), scheduled logical,
physical, and incremental backups with point-in-time recovery via
Percona Backup for MongoDB, TLS, and user management.

This component installs and configures the ENGINE. The databases
themselves are declared with KubernetesMongodb resources — one per
MongoDB cluster — which the operator reconciles.

WATCH SCOPE: by default the operator watches ITS OWN namespace only
(the upstream default — databases live beside their operator). Set
`watch.cluster_wide` for one operator managing databases in every
namespace, or `watch.namespaces` for a fenced set.

CRD LIFECYCLE: the module owns the operator's custom resource
definitions (PerconaServerMongoDB, its backups and restores, and
ClusterSync). It derives them from the pinned chart's `crds/` directory
on every apply and applies them ahead of the operator, so raising
`chart_version` moves the definitions and the operator together — the
operator never runs against an older schema than its own. A lower
`chart_version` than the definitions on the cluster is refused before
anything changes (a downgrade would strip fields live databases use).
The definitions are KEPT when this resource is destroyed (`crds`), so
uninstalling the operator never cascade-deletes a database.

Every value the chart offers is a typed field below. Fields that are
Kubernetes' own types (affinity, the security contexts, tolerations,
resources, host aliases) take the exact Kubernetes shape, keyed as
Kubernetes documents them. `helm_values` remains as the escape hatch,
merged last — a safety valve, never the primary interface.

## Example

```yaml
# Full-surface test manifest: exercises every typed field of the spec so the
# offline plan proofs (and the cross-engine parity test) cover what the live
# lanes may not. Not a realistic production shape -- see presets for those.
#
# watch.namespaces is set (and watch.clusterWide left false): the spec CEL
# rules make the two arms mutually exclusive, and the namespace fence
# exercises the comma-joined watchNamespace rendering and the namespaced
# cert-manager lookup -- the richer of the two mappings.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesPerconaMongoOperator
metadata:
  name: hack-psmdb-operator
spec:
  namespace:
    value: hack-psmdb-system
  createNamespace: true
  chartVersion: "1.24.0"
  replicas: 2
  watch:
    namespaces:
      - value: team-a
      - value: team-b
  maxConcurrentReconciles: 5
  log:
    structured: true
    level: DEBUG
  disableTelemetry: true
  resources:
    requests:
      cpu: 100m
      memory: 128Mi
    limits:
      cpu: "1"
      memory: 512Mi
    claims:
      - name: gpu
        request: small
  nodeSelector:
    kubernetes.io/os: linux
  tolerations:
    - key: node-role.kubernetes.io/control-plane
      operator: Exists
      effect: NoSchedule
    - key: dedicated
      operator: Equal
      value: databases
      effect: NoExecute
      tolerationSeconds: 300
  imagePullSecrets:
    - name:
        value: hack-registry-credentials
  image:
    repository: mirror.example.com/percona/percona-server-mongodb-operator
    tag: 1.24.0
    pullPolicy: Always
  crds:
    install: true
    keepOnUninstall: true
  workloadIdentity:
    gke:
      serviceAccountEmail:
        value: psmdb-operator@hack-project.iam.gserviceaccount.com
  serviceAccount:
    create: true
    annotations:
      hack.planton.dev/owner: platform
  rbac:
    create: true
  annotations:
    hack.planton.dev/owner: platform
  labels:
    hack.planton.dev/tier: operators
  podAnnotations:
    prometheus.io/scrape: "true"
  podLabels:
    hack.planton.dev/tier: operators
  podSecurityContext:
    seLinuxOptions:
      level: s0:c123,c456
    runAsUser: 2
    runAsGroup: 2
    runAsNonRoot: true
    supplementalGroups:
      - 4000
    supplementalGroupsPolicy: Merge
    fsGroup: 2000
    sysctls:
      - name: net.ipv4.ip_local_port_range
        value: 1024 65535
    fsGroupChangePolicy: OnRootMismatch
    seccompProfile:
      type: RuntimeDefault
    appArmorProfile:
      type: RuntimeDefault
    seLinuxChangePolicy: MountOption
  securityContext:
    capabilities:
      add:
        - NET_BIND_SERVICE
      drop:
        - ALL
    privileged: false
    runAsNonRoot: true
    readOnlyRootFilesystem: true
    allowPrivilegeEscalation: false
    procMount: Default
    seccompProfile:
      type: Localhost
      localhostProfile: profiles/operator.json
  affinity:
    nodeAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        nodeSelectorTerms:
          - matchExpressions:
              - key: kubernetes.io/arch
                operator: In
                values:
                  - amd64
                  - arm64
            matchFields:
              - key: metadata.name
                operator: NotIn
                values:
                  - hack-excluded-node
      preferredDuringSchedulingIgnoredDuringExecution:
        - weight: 10
          preference:
            matchExpressions:
              - key: node.kubernetes.io/instance-type
                operator: Exists
    podAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        - labelSelector:
            matchLabels:
              app.kubernetes.io/name: cert-manager
          namespaces:
            - cert-manager
          topologyKey: topology.kubernetes.io/zone
    podAntiAffinity:
      preferredDuringSchedulingIgnoredDuringExecution:
        - weight: 100
          podAffinityTerm:
            labelSelector:
              matchExpressions:
                - key: app.kubernetes.io/name
                  operator: In
                  values:
                    - psmdb-operator
            namespaceSelector:
              matchLabels:
                hack.planton.dev/tier: operators
            topologyKey: kubernetes.io/hostname
            matchLabelKeys:
              - pod-template-hash
  hostAliases:
    - ip: 10.10.0.2
      hostnames:
        - minio.hack.internal
        - s3.hack.internal
  livenessProbe:
    initialDelaySeconds: 10
    periodSeconds: 20
    timeoutSeconds: 5
    successThreshold: 1
    failureThreshold: 6
    terminationGracePeriodSeconds: 30
  readinessProbe:
    periodSeconds: 10
    failureThreshold: 3
  env:
    resyncPeriod: 10s
    reconcileInterval: 5s
    backupReconcileInterval: 1m30s
    restoreReconcileInterval: 500ms
  certManagerNamespace: cert-manager
  podDisruptionBudget:
    enabled: true
    minAvailable: 50%
  revisionHistoryLimit: 5
  helmValues: |
    podAnnotations:
      prometheus.io/port: "8080"
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.chartVersion` | `string` |  | `1.24.0` |  |
| `spec.replicas` | `int32` |  | `1` |  |
| `spec.watch` | `KubernetesPerconaMongoOperatorWatch` |  |  |  |
| `spec.watch.clusterWide` | `bool` |  |  |  |
| `spec.watch.namespaces` | `[]string \| valueFrom` |  |  | KubernetesNamespace (`spec.name`) |
| `spec.maxConcurrentReconciles` | `int32` |  | `1` |  |
| `spec.log` | `KubernetesPerconaMongoOperatorLog` |  |  |  |
| `spec.log.structured` | `bool` |  |  |  |
| `spec.log.level` | `string` |  | `INFO` |  |
| `spec.disableTelemetry` | `bool` |  |  |  |
| `spec.resources` | [`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `spec.nodeSelector` | `map<string, string>` |  |  |  |
| `spec.tolerations` | [`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) |  |  |  |
| `spec.imagePullSecrets` | [`[]KubernetesCoreV1ApiLocalObjectReference`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |
| `spec.image` | `KubernetesPerconaMongoOperatorImage` |  |  |  |
| `spec.image.repository` | `string` |  |  |  |
| `spec.image.tag` | `string` |  |  |  |
| `spec.image.pullPolicy` | `string` |  |  |  |
| `spec.crds` | `KubernetesPerconaMongoOperatorCrds` |  |  |  |
| `spec.crds.install` | `bool` |  | `true` |  |
| `spec.crds.keepOnUninstall` | `bool` |  | `true` |  |
| `spec.workloadIdentity` | [`KubernetesWorkloadIdentity`](../../../_docs/types/dev.planton.kubernetes.KubernetesWorkloadIdentity.md) |  |  |  |
| `spec.serviceAccount` | `KubernetesPerconaMongoOperatorServiceAccount` |  |  |  |
| `spec.serviceAccount.create` | `bool` |  | `true` |  |
| `spec.serviceAccount.annotations` | `map<string, string>` |  |  |  |
| `spec.rbac` | `KubernetesPerconaMongoOperatorRbac` |  |  |  |
| `spec.rbac.create` | `bool` |  | `true` |  |
| `spec.annotations` | `map<string, string>` |  |  |  |
| `spec.labels` | `map<string, string>` |  |  |  |
| `spec.podAnnotations` | `map<string, string>` |  |  |  |
| `spec.podLabels` | `map<string, string>` |  |  |  |
| `spec.podSecurityContext` | [`KubernetesCoreV1ApiPodSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) |  |  |  |
| `spec.securityContext` | [`KubernetesCoreV1ApiSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `spec.affinity` | [`KubernetesCoreV1ApiAffinity`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiAffinity.md) |  |  |  |
| `spec.hostAliases` | [`[]KubernetesCoreV1ApiHostAlias`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md) |  |  |  |
| `spec.livenessProbe` | `KubernetesPerconaMongoOperatorProbe` |  |  |  |
| `spec.livenessProbe.initialDelaySeconds` | `int32` |  |  |  |
| `spec.livenessProbe.periodSeconds` | `int32` |  |  |  |
| `spec.livenessProbe.timeoutSeconds` | `int32` |  |  |  |
| `spec.livenessProbe.successThreshold` | `int32` |  |  |  |
| `spec.livenessProbe.failureThreshold` | `int32` |  |  |  |
| `spec.livenessProbe.terminationGracePeriodSeconds` | `int64` |  |  |  |
| `spec.readinessProbe` | `KubernetesPerconaMongoOperatorProbe` |  |  |  |
| `spec.readinessProbe.initialDelaySeconds` | `int32` |  |  |  |
| `spec.readinessProbe.periodSeconds` | `int32` |  |  |  |
| `spec.readinessProbe.timeoutSeconds` | `int32` |  |  |  |
| `spec.readinessProbe.successThreshold` | `int32` |  |  |  |
| `spec.readinessProbe.failureThreshold` | `int32` |  |  |  |
| `spec.readinessProbe.terminationGracePeriodSeconds` | `int64` |  |  |  |
| `spec.env` | `KubernetesPerconaMongoOperatorEnv` |  |  |  |
| `spec.env.resyncPeriod` | `string` |  |  |  |
| `spec.env.reconcileInterval` | `string` |  |  |  |
| `spec.env.backupReconcileInterval` | `string` |  |  |  |
| `spec.env.restoreReconcileInterval` | `string` |  |  |  |
| `spec.certManagerNamespace` | `string` |  |  |  |
| `spec.podDisruptionBudget` | `KubernetesPerconaMongoOperatorPodDisruptionBudget` |  |  |  |
| `spec.podDisruptionBudget.enabled` | `bool` |  |  |  |
| `spec.podDisruptionBudget.minAvailable` | `string` |  |  |  |
| `spec.podDisruptionBudget.maxUnavailable` | `string` |  |  |  |
| `spec.revisionHistoryLimit` | `int32` |  |  |  |
| `spec.helmValues` | `string` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Namespace to install the operator into. Accepts a literal namespace
name or a reference to a KubernetesNamespace resource.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.createNamespace

`bool`

When true, the namespace is created (with the standard Planton
governance labels) before installing and deleted with the resource.
When false, the namespace must already exist.

### spec.chartVersion

`string` · optional (explicit presence)

Helm chart version to install (e.g. "1.24.0" — chart and operator
versions move together for this chart; the chart pin governs). Raising
it applies the new release's definitions before the new operator
starts; lowering it below the definitions already on the cluster is
refused.

- default: `1.24.0`

### spec.replicas

`int32` · optional (explicit presence)

Operator replica count. Chart default: 1. Extra replicas are
leader-elected warm standbys for the OPERATOR itself — they add no
reconciliation throughput.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.watch

`KubernetesPerconaMongoOperatorWatch`

What the operator watches. Omitted = its own namespace only (the
upstream default).

- rule: cluster_wide and namespaces are mutually exclusive — a cluster-wide operator already watches everything

### spec.watch.clusterWide

`bool`

Watch every namespace in the cluster. Chart default: false.

### spec.watch.namespaces

`[]string | valueFrom`

Watch exactly these namespaces. Each names a KubernetesNamespace, or a
literal name with `value:`; every one must exist before the operator
starts. Empty with cluster_wide false = the operator's own namespace
only.

- references: KubernetesNamespace (`spec.name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.maxConcurrentReconciles

`int32` · optional (explicit presence)

Maximum number of PerconaServerMongoDB resources reconciled
concurrently. Chart default: 1. Raise on control planes managing
many databases.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.log

`KubernetesPerconaMongoOperatorLog`

Operator logging.

### spec.log.structured

`bool`

Emit structured (JSON) logs instead of the console encoder. Chart
default: false.

### spec.log.level

`string` · optional (explicit presence)

Log level: DEBUG, INFO (the chart default), or ERROR.

- default: `INFO`
- rule: log level must be DEBUG, INFO, or ERROR

### spec.disableTelemetry

`bool`

Disable Percona's anonymous telemetry (version and feature usage
pings to check.percona.com). Chart default: false (telemetry on).

### spec.resources

[`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

Operator container resources, in Kubernetes' own shape (`limits`,
`requests`, `claims`). Empty = no requests or limits (the chart ships
none by default).

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### spec.nodeSelector

`map<string, string>`

Node selector for the operator pod.

### spec.tolerations

[`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md)

Tolerations for the operator pod, in Kubernetes' own shape.

Its fields are described once, on the [[]KubernetesCoreV1ApiToleration](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) page.

- rule: A toleration with operator Exists matches any value, so it takes no value

### spec.imagePullSecrets

[`[]KubernetesCoreV1ApiLocalObjectReference`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

Image-pull secrets (in the installation namespace) for pulling the
operator image from a private mirror. Each names a KubernetesSecret,
or a literal name with `value:` for one Planton does not manage.

Its fields are described once, on the [[]KubernetesCoreV1ApiLocalObjectReference](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

### spec.image

`KubernetesPerconaMongoOperatorImage`

Override the operator image (registry mirrors, air-gapped
clusters). Empty = the chart default
(percona/percona-server-mongodb-operator at the chart version).

### spec.image.repository

`string`

Image repository (e.g.
"my-mirror.example.com/percona-server-mongodb-operator").

### spec.image.tag

`string`

Image tag. Empty = the chart version.

### spec.image.pullPolicy

`string`

When the kubelet pulls the image: Always, IfNotPresent (the chart
default) or Never.

- rule: pull_policy must be Always, IfNotPresent, or Never

### spec.crds

`KubernetesPerconaMongoOperatorCrds`

Lifecycle of the module-owned custom resource definitions. Omitted =
applied from the pinned chart and kept when this resource is
destroyed.

### spec.crds.install

`bool` · optional (explicit presence)

Derive and apply the definitions from the pinned chart ahead of the
operator. Default TRUE. Set false ONLY when the definitions are owned
elsewhere (a GitOps-managed bundle): the operator still installs with
the chart's definitions skipped, and with the definitions absent it
cannot start, so this is a bring-your-own-CRDs arm, never a lighter
install.

- default: `true`

### spec.crds.keepOnUninstall

`bool` · optional (explicit presence)

Keep the definitions (and therefore every MongoDB cluster, backup,
restore and sync declared through them) when this resource is
destroyed. Default TRUE: deleting the definitions deletes every
PerconaServerMongoDB and the databases it runs, a destructive act that
must be an explicit false. A later reinstall re-adopts kept
definitions.

- default: `true`

### spec.workloadIdentity

[`KubernetesWorkloadIdentity`](../../../_docs/types/dev.planton.kubernetes.KubernetesWorkloadIdentity.md)

A cloud identity for the operator's own ServiceAccount, for keyless
access to backup storage. The operator itself reads the backup bucket
(it checks a backup exists before restoring from it, and deletes
backups whose PerconaServerMongoDBBackup is deleted with storage
deletion on), so a keyless backup needs the operator bound as well as
the database pods. GKE: the `iam.gke.io/gcp-service-account`
annotation; EKS: `eks.amazonaws.com/role-arn`; AKS:
`azure.workload.identity/client-id` (plus the
`azure.workload.identity/use` pod label the module adds). The cloud
side binds the ServiceAccount named in this resource's
`service_account_name` output, in its `namespace` output. Requires the
chart to create the ServiceAccount (`service_account.create`).

Its fields are described once, on the [KubernetesWorkloadIdentity](../../../_docs/types/dev.planton.kubernetes.KubernetesWorkloadIdentity.md) page.

### spec.serviceAccount

`KubernetesPerconaMongoOperatorServiceAccount`

The operator's ServiceAccount.

### spec.serviceAccount.create

`bool` · optional (explicit presence)

Create the ServiceAccount. Default TRUE. With false, a ServiceAccount
named as the `service_account_name` output must already exist in the
installation namespace (a KubernetesServiceAccount, which can carry
its own workload identity), or the operator pod is never created.

- default: `true`

### spec.serviceAccount.annotations

`map<string, string>`

Annotations on the created ServiceAccount. `workload_identity` adds
its cloud's annotation beside these.

### spec.rbac

`KubernetesPerconaMongoOperatorRbac`

The operator's RBAC.

### spec.rbac.create

`bool` · optional (explicit presence)

Create the Role (or ClusterRole, see `watch`) and its binding that the
operator needs. Default TRUE. With false, the operator's
ServiceAccount must be granted the chart's rules some other way, or
every reconcile fails with forbidden errors.

- default: `true`

### spec.annotations

`map<string, string>`

Annotations on the operator Deployment.

### spec.labels

`map<string, string>`

Labels on the operator Deployment, beside the chart's own.

### spec.podAnnotations

`map<string, string>`

Annotations on the operator pod.

### spec.podLabels

`map<string, string>`

Labels on the operator pod, beside the chart's own (the chart's
selector labels always win).

### spec.podSecurityContext

[`KubernetesCoreV1ApiPodSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md)

Pod-level security context for the operator pod, in Kubernetes' own
shape. Empty = the chart's (none).

Its fields are described once, on the [KubernetesCoreV1ApiPodSecurityContext](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) page.

### spec.securityContext

[`KubernetesCoreV1ApiSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

Security context for the operator container, in Kubernetes' own
shape. Empty = the chart's (none).

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### spec.affinity

[`KubernetesCoreV1ApiAffinity`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiAffinity.md)

Scheduling affinity for the operator pod, in Kubernetes' own shape.

Its fields are described once, on the [KubernetesCoreV1ApiAffinity](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiAffinity.md) page.

### spec.hostAliases

[`[]KubernetesCoreV1ApiHostAlias`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md)

Extra /etc/hosts entries for the operator pod, in Kubernetes' own
shape. Use them when cluster DNS does not resolve a private
S3-compatible endpoint: the operator itself contacts backup storage
(to verify and delete backups), and a name it cannot resolve leaves
backup deletion stuck.

Its fields are described once, on the [[]KubernetesCoreV1ApiHostAlias](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md) page.

- rule: {"repeated":{"maxItems":"32"}}

### spec.livenessProbe

`KubernetesPerconaMongoOperatorProbe`

Timing of the operator's liveness probe. The probe itself (HTTP GET
/healthz on the container's `health` port) is the operator binary's
own endpoint and is not configurable; these fields tune only how
often and how patiently it is checked.

### spec.livenessProbe.initialDelaySeconds

`int32` · optional (explicit presence)

Seconds after the container starts before the first probe.
Kubernetes default: 0.

- rule: {"int32":{"gte":0}}

### spec.livenessProbe.periodSeconds

`int32` · optional (explicit presence)

Seconds between probes. Kubernetes default: 10.

- rule: {"int32":{"gte":1}}

### spec.livenessProbe.timeoutSeconds

`int32` · optional (explicit presence)

Seconds before a probe times out. Kubernetes default: 1.

- rule: {"int32":{"gte":1}}

### spec.livenessProbe.successThreshold

`int32` · optional (explicit presence)

Consecutive successes for the probe to pass after a failure.
Kubernetes default: 1; it must be 1 for a liveness probe.

- rule: {"int32":{"gte":1}}

### spec.livenessProbe.failureThreshold

`int32` · optional (explicit presence)

Consecutive failures before the probe fails. Chart default: 3.

- rule: {"int32":{"gte":1}}

### spec.livenessProbe.terminationGracePeriodSeconds

`int64` · optional (explicit presence)

Seconds the pod gets to stop after a failed liveness probe before it
is killed. Kubernetes default: the pod's grace period.

- rule: {"int64":{"gte":"1"}}

### spec.readinessProbe

`KubernetesPerconaMongoOperatorProbe`

Timing of the operator's readiness probe (HTTP GET /readyz on the
`health` port, fixed by the operator binary).

### spec.readinessProbe.initialDelaySeconds

`int32` · optional (explicit presence)

Seconds after the container starts before the first probe.
Kubernetes default: 0.

- rule: {"int32":{"gte":0}}

### spec.readinessProbe.periodSeconds

`int32` · optional (explicit presence)

Seconds between probes. Kubernetes default: 10.

- rule: {"int32":{"gte":1}}

### spec.readinessProbe.timeoutSeconds

`int32` · optional (explicit presence)

Seconds before a probe times out. Kubernetes default: 1.

- rule: {"int32":{"gte":1}}

### spec.readinessProbe.successThreshold

`int32` · optional (explicit presence)

Consecutive successes for the probe to pass after a failure.
Kubernetes default: 1; it must be 1 for a liveness probe.

- rule: {"int32":{"gte":1}}

### spec.readinessProbe.failureThreshold

`int32` · optional (explicit presence)

Consecutive failures before the probe fails. Chart default: 3.

- rule: {"int32":{"gte":1}}

### spec.readinessProbe.terminationGracePeriodSeconds

`int64` · optional (explicit presence)

Seconds the pod gets to stop after a failed liveness probe before it
is killed. Kubernetes default: the pod's grace period.

- rule: {"int64":{"gte":"1"}}

### spec.env

`KubernetesPerconaMongoOperatorEnv`

Operator reconcile timing.

### spec.env.resyncPeriod

`string`

How often the operator re-lists every watched resource.

- rule: resync_period must be a Go duration such as 5s or 1m30s

### spec.env.reconcileInterval

`string`

How often a PerconaServerMongoDB is reconciled without a change.

- rule: reconcile_interval must be a Go duration such as 5s or 1m30s

### spec.env.backupReconcileInterval

`string`

How often a running PerconaServerMongoDBBackup is reconciled.

- rule: backup_reconcile_interval must be a Go duration such as 5s or 1m30s

### spec.env.restoreReconcileInterval

`string`

How often a running PerconaServerMongoDBRestore is reconciled.

- rule: restore_reconcile_interval must be a Go duration such as 5s or 1m30s

### spec.certManagerNamespace

`string` · optional (explicit presence)

Namespace where cert-manager runs, for an operator that watches only
its own namespace or a namespace list (the operator issues database
TLS certificates through cert-manager when it is installed). Chart
default: "cert-manager". Not used by a cluster-wide operator, which
finds cert-manager itself, so it is refused beside
`watch.cluster_wide`.

- rule: {"string":{"maxLen":"63"}}

### spec.podDisruptionBudget

`KubernetesPerconaMongoOperatorPodDisruptionBudget`

A PodDisruptionBudget for the operator. Omitted = none (the chart
default).

- rule: set min_available or max_unavailable, not both — a PodDisruptionBudget takes one

### spec.podDisruptionBudget.enabled

`bool`

Create the budget.

### spec.podDisruptionBudget.minAvailable

`string`

Pods that must stay available: a count ("1") or a percentage
("50%").

- rule: min_available is a pod count such as 1 or a percentage such as 50%

### spec.podDisruptionBudget.maxUnavailable

`string`

Pods that may be unavailable: a count ("1") or a percentage ("50%").

- rule: max_unavailable is a pod count such as 1 or a percentage such as 50%

### spec.revisionHistoryLimit

`int32` · optional (explicit presence)

How many old ReplicaSets the operator Deployment keeps for rollback.
Kubernetes default: 10.

- rule: {"int32":{"gte":0}}

### spec.helmValues

`string`

Escape hatch: additional chart values as a YAML document, merged
LAST over everything the typed fields render (Helm `-f` semantics,
identical on both engines). For chart values a future chart adds
before this kind models them — never the substitute for a typed
field. Do not put secrets here.

## Validation Rules

- `spec.cert_manager_namespace_not_cluster_wide`: cert_manager_namespace has no effect on a cluster-wide operator (watch.cluster_wide), which finds cert-manager itself — remove it
- `spec.workload_identity_needs_created_service_account`: workload_identity is written onto the ServiceAccount the chart creates, and service_account.create is false — keep the chart's ServiceAccount, or bind the identity on a KubernetesServiceAccount named as this resource's service_account_name output

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesPerconaMongoOperator, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | Namespace the operator runs in. |
| `status.outputs.release_name` | `string` | Helm release name of the operator (`metadata.name`). |
| `status.outputs.service_account_name` | `string` | Name of the operator's ServiceAccount, in `namespace`: the subject a cloud identity binding names for keyless backup storage access (the operator reads and deletes backups itself). The chart's fullname: the release name when it already contains "psmdb-operator", otherwise "<release name>-psmdb-operator", cut to 63 characters. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.watch.namespaces` | KubernetesNamespace | `spec.name` |
| `spec.imagePullSecrets[].name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.workloadIdentity.gke.serviceAccountEmail` | GcpServiceAccount | `status.outputs.email` |
| `spec.workloadIdentity.eks.roleArn` | AwsIamRole | `status.outputs.role_arn` |
| `spec.workloadIdentity.aks.clientId` | AzureUserAssignedIdentity | `status.outputs.client_id` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| GcpGkeWorkloadIdentityBinding | `spec.ksaNamespace` | `status.outputs.namespace` |
| GcpGkeWorkloadIdentityBinding | `spec.ksaName` | `status.outputs.service_account_name` |

## See Also

- [Overview](../README.md)
