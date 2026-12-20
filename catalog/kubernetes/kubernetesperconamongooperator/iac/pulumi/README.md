# KubernetesPerconaMongoOperator Pulumi Module

Installs the Percona Operator for MongoDB from the official
`psmdb-operator` Helm chart
(`https://percona.github.io/percona-helm-charts`) as a single Helm
release named after `metadata.name`. The typed spec renders into chart
values in `module/values.go`; the `helm_values` escape hatch merges
LAST over them with Helm `-f` semantics (maps deep-merge, later
document wins, lists replace) — the exact semantic twin of the
Terraform module's `helm_release` with `values = [typed, helm_values]`.

## What the Module Creates

1. **Namespace** (optional) — created with the standard governance
   labels when `create_namespace` is true; otherwise the namespace must
   already exist
2. **The psmdb.percona.com CRDs** (unless `crds.install` is false) —
   derived from the pinned chart's `crds/` directory and applied kept,
   ahead of the release
3. **Helm Release `<metadata.name>`** — the `psmdb-operator` chart
   (pinned default 1.24.0; chart and operator versions move together
   for this chart). The chart derives every resource name from the
   release through its fullname helper, so distinct release names keep
   multiple namespace-scoped installations from colliding

## Rendering Notes

- **Chart-default-matching values render only on divergence** —
  `watchAllNamespaces`, `logStructured`, and `disableTelemetry` all
  default false upstream and render only when on — the rendered values
  stay minimal on both engines.
- **Watch scope maps to two independent chart values** —
  `watch.cluster_wide` renders `watchAllNamespaces: true`;
  `watch.namespaces` renders the comma-joined `watchNamespace` string.
  Spec CEL rules make the two arms mutually exclusive, so at most one
  renders; both unset means the operator watches its own namespace (the
  upstream default). The chart's own `createNamespace` value (create
  the WATCHED namespaces as kept objects nothing owns) is never rendered
  — watched namespaces are KubernetesNamespace resources in the graph.
- **`maxConcurrentReconciles` renders as a STRING** — the chart's own
  default is the string `"1"` (the deployment template quotes the value
  into an environment variable either way); rendering the string keeps
  both engines byte-identical with the chart's values file.
- **Kubernetes' own types render under Kubernetes' keys** —
  `resources`, `tolerations`, `affinity`, the security contexts and
  `host_aliases` arrive in proto spelling and are written back under the
  Kubernetes keys, unset fields dropped (the Pulumi module does the same
  through `specprojection.JSONKeys`). Probe timings merge over the
  chart's own `httpGet` probes.
- **Workload identity rides the chart's ServiceAccount** — its
  annotation joins `service_account.annotations`; the AKS arm also adds
  the `azure.workload.identity/use` pod label. The spec refuses an
  identity beside `service_account.create: false`, where the chart writes
  no annotations.
- **Pull secrets render as the raw Kubernetes object list**
  (`[{name: ...}]`) — the chart pipes `imagePullSecrets` straight into
  the pod spec with `toYaml`.
- **The image override renders only the halves that are set** — the
  chart composes `<repository>:<tag>` itself, so an unset half keeps
  the chart's default for it (repository
  `percona/percona-server-mongodb-operator`; tag = the chart version).
- **The module owns the CRDs** — the chart ships its four
  psmdb.percona.com CRDs only in Helm's install-once `crds/` directory
  and has no CRD switch, so `keptcrds.Apply` renders the pinned chart
  with the release's own values and no override (the `crds/` surface is
  then the module's), stamps each CRD, and applies it kept ahead of the
  release, which installs with `SkipCrds`. A `chart_version` bump
  re-applies them at the new pin; a version below what the cluster
  carries is refused at preview; destroy keeps them unless
  `crds.keep_on_uninstall` is false, so uninstalling the operator never
  cascade-deletes a database.

## Wait / Atomic Posture

The release installs with `Atomic` + `CleanupOnFail` and a 600s
timeout, waiting for readiness. An operator that never becomes ready
(an unpullable image from a private mirror is the classic case) fails
THIS deploy with a readiness timeout instead of surfacing later as
PerconaServerMongoDB resources that mysteriously never reconcile.

## Usage

```shell
planton pulumi up --manifest e2e/manifest.yaml --module-dir <path-to-this-module>
```

## Outputs

| Output | Description |
|---|---|
| `namespace` | Namespace the operator runs in |
| `release_name` | Helm release name of the operator (`metadata.name`) |
| `service_account_name` | The operator's ServiceAccount (the chart's fullname helper: the release name when it contains `psmdb-operator`, else `<release>-psmdb-operator`, cut to 63 characters) |

## Module Structure

- `main.go`: entrypoint that calls the module
- `module/main.go`: namespace → derived CRDs (`keptcrds`) → operator
  release → output exports
- `module/values.go`: typed-spec → chart values rendering (sizing,
  watch scope, reconcile timing, logging, telemetry, identity, metadata,
  security contexts, scheduling, probes, disruption budget, image) and
  the escape-hatch merge
- `module/locals.go`: resolved namespace, release name
  (`metadata.name`), chart version, the ServiceAccount name, the watch
  list — kept in lockstep with the Terraform module's `locals.tf`
- `module/vars.go`: chart identity (repository, `psmdb-operator`), the
  pinned default version (1.24.0), the 600s timeout
- `module/helpers.go`: the projection of Kubernetes-typed messages under
  their JSON keys, and the Helm `-f` merge
- `module/parity_test.go`: the cross-engine proof against a planned
  Terraform module, and the ServiceAccount name rule
