# KubernetesPerconaMongoOperator Terraform Module

Installs the Percona Operator for MongoDB from the official
`psmdb-operator` Helm chart
(`https://percona.github.io/percona-helm-charts`) as a single Helm
release named after `metadata.name`. The typed spec renders into chart
values in `locals.tf` (`local.typed_values`); the `helm_values` escape
hatch is passed as a SECOND values document the provider merges over
the first with Helm `-f` semantics — the exact semantic twin of the
Pulumi module's `buildHelmValues` + `mergeMaps`.

## Module Behavior

- **The release name is `metadata.name`** — the chart derives every
  resource name from the release (Deployment, ServiceAccount, RBAC
  through its fullname helper), so distinct release names keep multiple
  namespace-scoped installations from colliding.
- **The module owns the CRDs** — the chart ships its four
  psmdb.percona.com CRDs only in Helm's install-once `crds/` directory
  and has no CRD switch, so the generated `helm_crds.tf` renders the
  pinned chart with the release's own values and no render override (the
  `crds/` surface is then the module's), stamps each CRD, and applies it
  kept (`kubectl_manifest`, server-side apply, `apply_only`) ahead of the
  release, which installs with `skip_crds = true`. A `chart_version` bump
  re-applies them at the new pin; a version below what the cluster
  carries is refused at plan time; destroy keeps them unless
  `crds.keep_on_uninstall` is false, so uninstalling the operator never
  cascade-deletes a database.
- **Readiness is verified at install time** — `wait` + `atomic` +
  `cleanup_on_fail` with a 600s timeout. An operator that never becomes
  ready (an unpullable image from a private mirror is the classic case)
  fails THIS apply with a readiness timeout instead of surfacing later
  as PerconaServerMongoDB resources that never reconcile.
- **The module (not Helm) owns namespace creation** — `create_namespace`
  drives a `kubernetes_namespace_v1` resource carrying the standard
  governance labels; `helm_release.create_namespace` is always false.

## Rendering Quirks

- **Chart-default-matching values render only on divergence** —
  `watchAllNamespaces`, `logStructured`, and `disableTelemetry` all
  default false upstream and render only when on.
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
- **Null-prune idiom throughout** — conditional entries are written as
  `key = cond ? value : null` inside one object literal and pruned, so
  numbers and booleans keep their types in the rendered YAML.

## Resources

| Resource | Condition |
|---|---|
| `kubernetes_namespace_v1.percona_mongo_operator` | `spec.create_namespace` |
| `kubectl_manifest.helm_crds` (one per CRD) | `spec.crds.install` (default true) |
| `helm_release.percona_mongo_operator` | always |

## Usage

```bash
planton tofu apply --manifest percona-mongo-operator.yaml
```

## Local Development

```bash
terraform init
terraform validate
terraform plan -var-file=terraform.tfvars.json
terraform apply -var-file=terraform.tfvars.json
```

## Inputs

See `variables.tf` for the full variable specification (generated from
the spec proto). The spec arrives from the proto→tfvars converter in
snake_case with every foreign key (the namespaces, the pull secrets, the
workload identity) resolved to a literal string before Terraform runs.

## Outputs

| Output | Description |
|--------|-------------|
| `namespace` | Namespace the operator runs in |
| `release_name` | Helm release name of the operator (`metadata.name`) |
| `service_account_name` | The operator's ServiceAccount (the chart's fullname helper: the release name when it contains `psmdb-operator`, else `<release>-psmdb-operator`, cut to 63 characters) |

## Parity

Kept in lockstep with the Pulumi module (`../pulumi/module/`): same
chart identity and pinned default version (1.24.0), same
`metadata.name` release name, same derived CRDs, same values rendering
(the divergence-only rendering of chart defaults, the string-typed
`maxConcurrentReconciles`, the watch-scope mapping, Kubernetes' own
types under their own keys), same atomic/wait posture, same outputs.
`../pulumi/module/parity_test.go` plans this module and compares the
release values and outputs with the Pulumi module's, key by key.
