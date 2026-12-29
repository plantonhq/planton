# KubernetesPerconaMongoOperator Terraform module.
#
# Installs the Percona Operator for MongoDB from the official
# psmdb-operator Helm chart as a single Helm release named after
# metadata.name. The operator reconciles PerconaServerMongoDB custom
# resources (declared through KubernetesMongodb) into replica sets and
# sharded clusters with automated failover and Percona Backup for MongoDB.
#
# CRD LIFECYCLE: the chart ships its CustomResourceDefinitions only in its
# Helm-native crds/ directory, which Helm installs on first install and
# never upgrades, so a chart_version bump alone would run the new operator
# against the old schema. The module therefore OWNS the CRDs through the
# catalog's derive-branch primitive (the generated helm_crds.tf): the
# pinned chart is rendered at plan time with the release's own values, each
# CustomResourceDefinition from its crds/ directory is applied keyed by its
# own name as a kept resource (retained on destroy unless
# crds.keep_on_uninstall is false; re-adopted on reinstall; refused when the
# manifest lowers chart_version below what the cluster carries), and the
# release below installs with skip_crds = true so Helm never touches them.
# The release depends on the CRDs so the operator never starts against an
# unregistered or older API.
#
# The typed spec renders into chart values (locals.typed_values); the
# helm_values escape hatch is the SECOND values document
# (locals.helm_release_values) — the exact semantic twin of the Pulumi
# module's buildHelmValues + mergeMaps.

# The optional installation namespace. Created before the release; deleted
# with the resource (pre-existing-namespace installs leave create_namespace
# false).
resource "kubernetes_namespace_v1" "percona_mongo_operator" {
  count = try(var.spec.create_namespace, false) ? 1 : 0

  metadata {
    name   = local.namespace
    labels = local.labels
  }

  # A namespace is gone only once every finalizer in it is released; some
  # clusters release theirs on their own schedule (GKE frees a Gateway-routed
  # service's network endpoint group about 25 minutes after the delete).
  timeouts {
    delete = "45m"
  }
}

# The operator release.
resource "helm_release" "percona_mongo_operator" {
  name       = local.release_name
  repository = local.helm_chart_repo
  chart      = local.helm_chart_name
  version    = local.chart_version
  namespace  = local.namespace

  # The module owns namespace creation (create_namespace flag).
  create_namespace = false

  # Wait for the operator to become Available — an operator that never
  # becomes ready (an unpullable image from a private mirror is the
  # classic case) should fail THIS apply with a readiness timeout, not
  # surface later as PerconaServerMongoDB resources that mysteriously
  # never reconcile.
  wait            = true
  atomic          = true
  cleanup_on_fail = true
  timeout         = 600

  # The same values list the CRD render consumed (locals.tf).
  values = local.helm_release_values

  # The module owns the CRDs (helm_crds.tf); Helm must never install its
  # own copy of them from the chart's crds/ directory.
  skip_crds = true

  depends_on = [
    kubernetes_namespace_v1.percona_mongo_operator,
    kubectl_manifest.helm_crds,
  ]
}
