# KubernetesCloudNativePgOperator

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesCloudNativePgOperatorSpec** installs CloudNativePG — the CNCF
PostgreSQL operator — from the official Helm chart (`cloudnative-pg` at
https://cloudnative-pg.github.io/charts). The operator reconciles
`Cluster` custom resources into highly available PostgreSQL clusters:
streaming replication, automated failover with a safe primary election,
rolling updates, declarative roles and storage, and plugin-based backups.

This component installs and configures the ENGINE. The databases
themselves are declared with KubernetesPostgres resources — one per
PostgreSQL cluster — which the operator reconciles.

ONE INSTALLATION PER CLUSTER: the operator registers cluster-scoped CRDs
and mutating/validating webhooks whose service name is fixed by the chart
(it is baked into the webhook certificate), so a second installation
would fight over both. The Helm release name is therefore fixed to
"cnpg".

BACKUPS ARE A SEPARATE BLOCK: CloudNativePG delegates object-store
backups to the Barman Cloud plugin (its built-in object-store support is
deprecated upstream and scheduled for removal). The plugin is its own
chart, pin, and dependency set, and the catalog installs it with its own
kind -- KubernetesCnpgBarmanCloudPlugin, declared in THIS operator's
namespace (reference this resource). KubernetesPostgres backup blocks
then declare WHERE backups land. Without the plugin on the cluster a
backup-declaring database never reconciles (the operator parks it in an
unknown-plugin phase), so install the plugin before the first backup
block, not after.

A CLUSTER THAT ALREADY RUNS CLOUDNATIVEPG -- installed by a platform
operator, by Helm, by GitOps -- cannot take a second copy (see above);
declare only what that cluster is missing (typically the plugin kind).
Beware the reverse case too: a CloudNativePG that was UNINSTALLED by a
non-Helm owner can leave its cluster-scoped CRDs, webhooks, and RBAC
behind with that owner's labels, and an install here then fails at the
Helm ownership check ("managed-by must equal Helm") -- delete the
leftovers first; nothing here adopts them. Deciding which case applies:
`kubectl get deploy -A -l app.kubernetes.io/name=cloudnative-pg` -- a hit
means an operator is resident.

The typed fields below cover the chart's meaningful configuration
surface; `helm_values` remains as the escape hatch for chart values
beyond them (merged last, Helm `-f` semantics, identical on both
engines) — a safety valve, never the primary interface.

## Example

```yaml
# Full-surface test manifest: exercises every typed arm of the spec so the
# offline plan proofs cover what the live lanes may not. Not a realistic
# production shape — see presets for those.
#
# watch.clusterWide is true here, so watch.namespaces stays empty (the spec
# CEL rules reject namespaces on a cluster-wide operator). The
# WATCH_NAMESPACE entry in operatorConfig below is DELIBERATE: it proves
# the typed watch field owns that key — the modules strip it.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesCloudNativePgOperator
metadata:
  name: hack-cnpg
spec:
  namespace:
    value: hack-cnpg-system
  createNamespace: true
  chartVersion: "0.29.0"
  crds:
    install: true
  replicas: 2
  resources:
    requests:
      cpu: 100m
      memory: 128Mi
    limits:
      cpu: "1"
      memory: 512Mi
  watch:
    clusterWide: true
  operatorConfig:
    INHERITED_ANNOTATIONS: categories
    INHERITED_LABELS: environment,workload
    WATCH_NAMESPACE: stripped-by-typed-watch
  maxConcurrentReconciles: 20
  monitoring:
    podMonitorEnabled: true
    grafanaDashboard: true
  priorityClassName: system-cluster-critical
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
    - hack-registry-credentials
  image:
    repository: mirror.example.com/cloudnative-pg/cloudnative-pg
    tag: 1.30.0
  helmValues: |
    webhook:
      livenessProbe:
        initialDelaySeconds: 5
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.chartVersion` | `string` |  | `0.29.0` |  |
| `spec.crds` | `KubernetesCloudNativePgOperatorCrds` |  |  |  |
| `spec.crds.install` | `bool` |  | `true` |  |
| `spec.replicas` | `int32` |  | `1` |  |
| `spec.resources` | [`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `spec.watch` | `KubernetesCloudNativePgOperatorWatch` |  |  |  |
| `spec.watch.clusterWide` | `bool` |  | `true` |  |
| `spec.watch.namespaces` | `[]string` |  |  |  |
| `spec.operatorConfig` | `map<string, string>` |  |  |  |
| `spec.maxConcurrentReconciles` | `int32` |  | `10` |  |
| `spec.monitoring` | `KubernetesCloudNativePgOperatorMonitoring` |  |  |  |
| `spec.monitoring.podMonitorEnabled` | `bool` |  |  |  |
| `spec.monitoring.grafanaDashboard` | `bool` |  |  |  |
| `spec.priorityClassName` | `string` |  |  |  |
| `spec.nodeSelector` | `map<string, string>` |  |  |  |
| `spec.tolerations` | [`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) |  |  |  |
| `spec.imagePullSecrets` | `[]string` |  |  |  |
| `spec.image` | `KubernetesCloudNativePgOperatorImage` |  |  |  |
| `spec.image.repository` | `string` |  |  |  |
| `spec.image.tag` | `string` |  |  |  |
| `spec.helmValues` | `string` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Namespace to install the operator into ("cnpg-system" is the upstream
convention). Accepts a literal namespace name or a reference to a
KubernetesNamespace resource.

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

Helm chart version to install (e.g. "0.29.0", which ships operator
1.30.0 — chart and app versions move separately; the chart pin
governs). Pin deliberately; upgrades re-run the release with the new
chart. Pick versions from the chart repository's index
(`helm search repo`): the served chart is the contract — the upstream
source tree's Chart.yaml can claim a version at a tag that was never
served.

- default: `0.29.0`

### spec.crds

`KubernetesCloudNativePgOperatorCrds`

CloudNativePG custom resource definitions (Cluster, ScheduledBackup,
Backup, Pooler, Database, ...) lifecycle.

### spec.crds.install

`bool` · optional (explicit presence)

Install the CRDs with the release. Chart default: true. Disable only
when something else manages them. The chart stamps every CRD with
`helm.sh/resource-policy: keep` unconditionally, so uninstalling the
release NEVER cascade-deletes the Cluster resources (and the
databases behind them) — the upstream safety posture, kept as-is.

- default: `true`

### spec.replicas

`int32` · optional (explicit presence)

Operator replica count. Chart default: 1. Extra replicas are
leader-elected warm standbys that shorten failover of the OPERATOR
itself — they add no reconciliation throughput.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.resources

[`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

Operator container resources. Empty = no requests/limits (the chart
ships none by default).

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### spec.watch

`KubernetesCloudNativePgOperatorWatch`

What the operator watches: the whole cluster (chart default) or a
fenced set of namespaces.

- rule: watch namespaces only apply when cluster_wide is explicitly false — a cluster-wide operator (the default) already watches everything
- rule: a namespace-fenced operator (cluster_wide false) needs at least one namespace to watch

### spec.watch.clusterWide

`bool` · optional (explicit presence)

Watch the whole cluster. Chart default: true — the normal posture;
RBAC is created as ClusterRoles. Set false to fence the operator
into specific namespaces (namespace-scoped RBAC).

- default: `true`

### spec.watch.namespaces

`[]string`

Namespaces to watch when cluster_wide is false (rendered as the
WATCH_NAMESPACE operator-config entry).

### spec.operatorConfig

`map<string, string>`

Operator configuration entries (the chart's `config.data` map —
INHERITED_ANNOTATIONS, INHERITED_LABELS, PULL_SECRET_NAME, ...; see
the operator-configuration page of the upstream documentation for the
full vocabulary). Namespace scoping has its own typed field above —
WATCH_NAMESPACE set here would be overwritten by it.

### spec.maxConcurrentReconciles

`int32` · optional (explicit presence)

Maximum number of Cluster resources reconciled concurrently. Chart
default: 10. Raise on control planes managing many databases.

- default: `10`
- rule: {"int32":{"gte":1}}

### spec.monitoring

`KubernetesCloudNativePgOperatorMonitoring`

The operator's own Prometheus telemetry (reconcile-loop metrics) and
the upstream Grafana dashboard.

### spec.monitoring.podMonitorEnabled

`bool`

Create a PodMonitor for the operator's own metrics. Requires the
Prometheus operator CRDs on the cluster — the release FAILS to
install without them.

### spec.monitoring.grafanaDashboard

`bool`

Ship the upstream Grafana dashboard as a ConfigMap labeled for the
Grafana sidecar to auto-load.

### spec.priorityClassName

`string`

PriorityClass for the operator pod. Databases stop failing over
without their operator — keep it above workload priority.

### spec.nodeSelector

`map<string, string>`

Node selector for the operator pod.

### spec.tolerations

[`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md)

Tolerations for the operator pod.

Its fields are described once, on the [[]KubernetesCoreV1ApiToleration](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) page.

- rule: A toleration with operator Exists matches any value, so it takes no value

### spec.imagePullSecrets

`[]string`

Names of image-pull secrets (in the installation namespace) for
pulling the operator image from a private mirror.

### spec.image

`KubernetesCloudNativePgOperatorImage`

Override the operator image (registry mirrors, air-gapped clusters).
Empty = the chart default (ghcr.io/cloudnative-pg/cloudnative-pg at
the chart's app version).

### spec.image.repository

`string`

Image repository (e.g. "my-mirror.example.com/cloudnative-pg").

### spec.image.tag

`string`

Image tag. Empty = the chart's app version.

### spec.helmValues

`string`

Escape hatch: additional chart values as a YAML document, merged LAST
over everything the typed fields render (Helm `-f` semantics,
identical on both engines). For the chart surface beyond the typed
fields (webhook tuning, update strategy, security contexts, topology
spread, host network, ...) — never the substitute for them. Do not
put secrets here.

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesCloudNativePgOperator, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | Namespace the operator runs in. The Barman Cloud plugin (KubernetesCnpgBarmanCloudPlugin) must be installed into this same namespace -- reference this output from its `namespace` field. |
| `status.outputs.release_name` | `string` | Helm release name of the operator (fixed: "cnpg" — one installation per cluster). |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| KubernetesCnpgBarmanCloudPlugin | `spec.namespace` | `status.outputs.namespace` |

## See Also

- [Overview](../README.md)
