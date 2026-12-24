##############################################
# locals.tf
#
# Computed local values for the
# KubernetesGatewayApiCrds module.
##############################################

locals {
  # Gateway API version
  version = coalesce(var.spec.version, "v1.6.1")

  # Determine if experimental channel is requested
  is_experimental = try(var.spec.install_channel.channel, "standard") == "experimental"

  # Channel name for outputs
  channel_name = local.is_experimental ? "experimental" : "standard"

  # Manifest filename based on channel
  manifest_file = local.is_experimental ? "experimental-install.yaml" : "standard-install.yaml"

  # Full URL to download CRD manifests
  manifest_url = "https://github.com/kubernetes-sigs/gateway-api/releases/download/${local.version}/${local.manifest_file}"

  # Every document of the bundle, keyed by its own kind and name (never its
  # position: a release that adds a document must not shift the others'
  # keys). The kind is part of the key because the admission policy and its
  # binding share one name. The split is on document separator lines, never
  # a bare "---" inside a description.
  bundle_documents = {
    for doc in split("\n---", data.http.gateway_api_crds.response_body) :
    "${yamldecode(doc).kind}/${yamldecode(doc).metadata.name}" => doc
    if trimspace(doc) != "" && can(yamldecode(doc).metadata.name)
  }

  # The documents applied after the CRDs (main.tf, gateway_api_policy).
  policy_kinds = ["ValidatingAdmissionPolicy", "ValidatingAdmissionPolicyBinding"]

  # Resource labels
  labels = {
    "app.kubernetes.io/name"       = "gateway-api-crds"
    "app.kubernetes.io/instance"   = var.metadata.name
    "app.kubernetes.io/managed-by" = "planton"
    "app.kubernetes.io/component"  = "crds"
    "gateway-api/version"          = local.version
    "gateway-api/channel"          = local.channel_name
  }
}
