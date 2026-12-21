# KubernetesPerconaMongoOperator Guide

The judgment this guide carries: this operator has TWO legitimate
placement shapes — and the upstream default (databases living beside
their operator, own-namespace watch) is the opposite of what the other
operator kinds on this platform default to in practice. Choose the
shape deliberately; do not assume the shared-chart shape silently
works.

## Two placement shapes, one choice

- **Co-located (upstream default)**: the operator sits in the SAME
  namespace as the KubernetesMongodb clusters it reconciles, watch
  block empty. Right when one team owns both operator and databases,
  and the blast radius of operator upgrades should end at their
  namespace.
- **Shared-chart, cluster-wide**: one operator in the shared-cluster
  chart with `watch.clusterWide: true` (or a fenced `watch.namespaces`
  list), serving every application environment. Right for the
  platform shape where teams declare databases without touching the
  shared-cluster layer.

Either way the coupling is invisible in the manifests (the
[operator-prerequisite pattern](../../_patterns/operator-prerequisite.md)
explains why). When a KubernetesMongodb sits NotReady with nothing
reconciling it, the watch scope is the first thing to check.

## Upgrades carry the definitions; downgrades are refused

The module owns the operator's custom resource definitions: it derives
them from the pinned chart on every apply and applies them before the
operator, so raising `chartVersion` moves the schema and the operator
together. That is what lets a KubernetesMongodb use a field the new
release adds (a keyless GCS backup, `vpa`) the moment the operator is
upgraded. Two consequences belong in any upgrade proposal:

- **A downgrade is refused** before anything changes when the cluster's
  definitions are newer than the chart asked for — an older schema would
  strip fields live databases use. Lowering the version is a deliberate
  act: remove the definitions first, knowing what that deletes.
- **Uninstall keeps the definitions** (`crds.keepOnUninstall`, default
  true), so it never cascade-deletes a database. Set it false only to
  take every MongoDB cluster on the cluster down with the operator.

An operator installed before the module owned its definitions stops once
on its next apply with a refusal naming the two `kubectl` commands that
hand the definitions over; after that, upgrades carry them.

## Keyless backup storage needs the operator's identity too

The operator reads backup storage itself: it checks a backup exists
before restoring from it, and deletes a backup's data when a
KubernetesMongodbBackup listing `percona.com/delete-backup` is deleted. A
keyless (workload identity) backup therefore binds the operator's
ServiceAccount as well as the database pods'. Set `workloadIdentity` here,
and bind the cloud identity by reference to this resource's `namespace`
and `service_account_name` outputs (on GKE, a GcpGkeWorkloadIdentityBinding
whose `ksaNamespace` and `ksaName` reference them). The operator serves
every cluster it watches, so give it its own identity and grant that
identity each cluster's bucket. The `02-gke-workload-identity` preset is
this operator.

## Namespace ownership

In the shared-chart shape, a dedicated single-tenant namespace with
`createNamespace: true` is the normal form (the
[namespace-ownership pattern](../../_patterns/namespace-ownership.md)'s
sole-tenant case). In the co-located shape the namespace is shared with
the databases — use a dedicated KubernetesNamespace and wire everyone
through it.

## Pairs well with

- KubernetesMongodb — the clusters this operator reconciles (see its
  [guide](../kubernetesmongodb/GUIDE.md)).
