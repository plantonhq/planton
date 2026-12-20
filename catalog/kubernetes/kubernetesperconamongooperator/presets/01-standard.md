# Standard

This preset installs the Percona Operator for MongoDB in its standard
posture: the pinned `psmdb-operator` chart, own-namespace watch scope,
telemetry off, structured logs, and explicit control-plane resources.
Databases are declared afterwards as KubernetesMongodb resources in the
SAME namespace — the operator watches its own namespace by default, and
that is a deliberate posture (databases live beside their operator),
not a limitation to work around.

## When to Use

- Any cluster that will run KubernetesMongodb databases
- The 30-second choice: this is the standard first installation; widen
  the watch only when one operator must manage databases across
  namespaces

## Key Configuration Choices

- **`namespace: percona-mongo` + `create_namespace: true`** — the
  operator's namespace is where the databases it reconciles live (the
  default watch scope); this resource creates and owns it
- **Own-namespace watch (no `watch` block)** — the upstream default.
  `watch.cluster_wide: true` makes one operator manage every
  namespace; `watch.namespaces` fences an explicit set. The two are
  mutually exclusive
- **`chart_version: "1.24.0"`** (the spec default, stated explicitly)
  — chart and operator versions move together for this chart, and the
  module applies the new release's definitions before the new operator
  starts; a lower version than the cluster's definitions is refused
- **`disable_telemetry: true`** — no anonymous version/feature pings
  to check.percona.com
- **`log.structured: true`** — JSON logs instead of the console
  encoder, for whatever pipeline collects control-plane logs
- **Explicit resources** — the chart ships no requests/limits by
  default; a control-plane component should have both
- **CRDs outlive the release** — the module owns the operator's
  definitions (derived from the pinned chart, applied ahead of the
  operator) and keeps them when this resource is destroyed, so
  uninstalling the operator never cascade-deletes the database
  clusters (`crds.keep_on_uninstall` defaults to true)

## Placeholders to Replace

None — this preset deploys as-is.

## Related Kinds

- **KubernetesMongodb** — the databases this operator reconciles, one
  resource per MongoDB cluster, declared in the watched namespace
