# KubernetesExternalSecretsOperator Terraform module.
#
# Installs the External Secrets Operator from the official Helm chart as a
# real Helm release. The typed spec renders into chart values
# (locals.helm_values); the helm_values escape hatch is passed as a SECOND
# values document, which the provider merges over the first with Helm -f
# semantics — the exact semantic twin of the Pulumi module's buildHelmValues
# + mergeMaps.
#
# The chart owns ALL of the operator's Kubernetes objects — the three
# Deployments (controller, webhook, cert-controller), their ServiceAccounts
# (identity annotations ride serviceAccount.annotations), RBAC, and the
# CRDs. The module itself creates only the optional anchor namespace.

# The optional installation namespace. Created before the release; deleted
# with the resource.
resource "kubernetes_namespace_v1" "external_secrets" {
  count = var.spec.create_namespace ? 1 : 0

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

resource "helm_release" "external_secrets" {
  # Fixed release name (locals.release_name) — one operator per cluster is
  # an upstream constraint.
  name       = local.release_name
  repository = local.helm_chart_repo
  chart      = local.helm_chart_name
  version    = local.chart_version
  namespace  = local.namespace

  # The module owns namespace creation (create_namespace flag).
  create_namespace = false

  # Wait for all three Deployments (controller, webhook, cert-controller)
  # to become Available. The webhook validates every ESO resource at
  # admission — an operator whose webhook is not ready rejects every
  # SecretStore/ExternalSecret apply, so a premature "success" would just
  # move the failure downstream.
  wait            = true
  atomic          = true
  cleanup_on_fail = true
  timeout         = 600

  # Two documents, merged in order by the provider (helm -f semantics):
  # the typed rendering first, the user's escape hatch last.
  values = [
    yamlencode(local.helm_values),
    try(var.spec.helm_values, ""),
  ]

  depends_on = [kubernetes_namespace_v1.external_secrets]
}
