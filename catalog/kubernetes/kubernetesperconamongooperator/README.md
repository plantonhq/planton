# Kubernetes Percona Mongo Operator

## When NOT to Use This

**This component installs the ENGINE, not a database.** It deploys the
Percona Operator for MongoDB — the controller that reconciles
`PerconaServerMongoDB` custom resources into running replica sets and
sharded clusters. To get an actual MongoDB database, deploy this first,
then declare a KubernetesMongodb.

Also not the right kind when:

- **You want a MongoDB database** — that is KubernetesMongodb; this
  component is the operator it requires.
- **You want managed MongoDB** — use AtlasMongodb or the host cloud's
  managed document-store kinds; this operator is for running MongoDB ON
  the cluster.

## What It Deploys

The operator's custom resource definitions, derived from the pinned chart
and applied ahead of the operator, then one Helm release of the official
`psmdb-operator` chart (pinned 1.24.0 — chart and operator versions move
together), named after `metadata.name`. The release renders the operator
Deployment, its ServiceAccount, watch-scoped RBAC, and an optional
PodDisruptionBudget.

### Watch scope decides where databases can live

- **Default (no `watch` block):** the operator watches its OWN namespace
  only, with a namespaced Role. KubernetesMongodb databases must be
  declared in that same namespace.
- **`watch.cluster_wide: true`:** one operator reconciles databases in
  every namespace, with a ClusterRole.
- **`watch.namespaces: [...]`:** an explicit namespace fence, each a
  KubernetesNamespace reference or a literal name; the chart grants this
  arm a ClusterRole too.

The two widened arms are mutually exclusive (validated at the spec).

### CRD lifecycle

The module owns the `PerconaServerMongoDB`,
`PerconaServerMongoDBBackup`, `PerconaServerMongoDBRestore` and
`PerconaServerMongoDBClusterSync` definitions. It derives them from the
pinned chart on every apply (the chart ships them only in Helm's
install-once `crds/` directory) and applies them before the operator, so
raising `chart_version` moves the schema with the operator. A lower
`chart_version` than the definitions on the cluster is refused before
anything changes. The definitions are kept when this resource is
destroyed (`crds.keep_on_uninstall`, default true), so uninstalling the
operator never cascade-deletes the database clusters; they stop being
reconciled until an operator returns.

## Configuration Surface

Every value the chart offers is a typed field: control-plane sizing
(`replicas`, `resources`, `revision_history_limit`,
`pod_disruption_budget`), reconcile timing (`max_concurrent_reconciles`,
`env`), logging (`log`), telemetry opt-out (`disable_telemetry`),
identity (`workload_identity`, `service_account`, `rbac`), Deployment and
pod metadata, the security contexts, scheduling (`node_selector`,
`tolerations`, `affinity`), `host_aliases`, probe timings, the
cert-manager namespace, and private-registry images (`image`,
`image_pull_secrets`). Kubernetes' own types (`resources`, `tolerations`,
`affinity`, the security contexts, `host_aliases`) take their exact
Kubernetes shape. `helm_values` remains as the escape hatch (merged last,
Helm `-f` semantics) on top of the typed surface.

## Outputs

| Output | Meaning |
|---|---|
| `namespace` | Namespace the operator runs in |
| `release_name` | Helm release name (`metadata.name`) |
| `service_account_name` | The operator's ServiceAccount, the subject a cloud identity binding names for keyless backup storage |

Databases compose against the CRDs the operator installs — declare a
[KubernetesMongodb](../kubernetesmongodb/README.md) with its namespace
inside the operator's watch scope.

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
