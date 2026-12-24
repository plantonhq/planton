##############################################
# main.tf
#
# Main orchestration file for installing
# Kubernetes Gateway API CRDs.
#
# This module fetches and applies the official
# Gateway API CRD manifests from the kubernetes-sigs
# gateway-api GitHub repository.
#
# Resources Created:
#  1. Gateway API CRDs (cluster-scoped)
#
# For more information see:
#  - ../../e2e/manifest.yaml for usage examples
#  - ../README.md for kind's documentation
#  - ../../GUIDE.md for deployment patterns
##############################################

##############################################
# 1. Fetch Gateway API CRD Manifest
#
# Downloads the CRD manifest YAML from the
# official Gateway API GitHub releases.
##############################################
data "http" "gateway_api_crds" {
  url = local.manifest_url

  request_headers = {
    Accept = "application/yaml"
  }
}

##############################################
# 2. Apply the Gateway API bundle
#
# The Gateway API CRDs are cluster-scoped
# resources that enable Gateway, HTTPRoute,
# GRPCRoute, and other Gateway API resources.
# The bundle also carries upstream's
# safe-upgrades ValidatingAdmissionPolicy and
# its binding, applied after the CRDs
# (gateway_api_policy below).
#
# Depending on the channel:
# - Standard (GA/beta): GatewayClass, Gateway, ListenerSet, HTTPRoute,
#   GRPCRoute, TLSRoute, TCPRoute, UDPRoute, ReferenceGrant, BackendTLSPolicy
# - Experimental: everything in standard (with experimental fields) plus the
#   x- experimental resources
#
# Server-side apply with force_conflicts takes
# over objects the cluster already carries (a
# managed cluster often ships these CRDs). A
# destroy removes every object of the bundle,
# including ones that were there before.
##############################################
resource "kubectl_manifest" "gateway_api" {
  # Keyed by each document's OWN kind and name (locals.tf, bundle_documents):
  # a shifted key deletes and recreates its CRD, and deleting a CRD deletes
  # every object of its kind.
  # The bundle's admission policy and its binding are applied by
  # gateway_api_policy below, after these.
  for_each = {
    for key, doc in local.bundle_documents : key => doc
    if !contains(local.policy_kinds, yamldecode(doc).kind)
  }

  yaml_body = each.value

  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true

  depends_on = [terraform_data.preflight]
}

# Upstream's safe-upgrades ValidatingAdmissionPolicy and its binding, applied
# AFTER the CRDs. The policy refuses experimental CRDs over standard ones, so
# a channel switch can't update the CRDs while it is bound. After the person
# deletes the binding (preflight.tf tells them to), this order lets one
# deploy update the CRDs while no policy is active and then put the policy
# back. A destroy removes it with the CRDs.
resource "kubectl_manifest" "gateway_api_policy" {
  for_each = {
    for key, doc in local.bundle_documents : key => doc
    if contains(local.policy_kinds, yamldecode(doc).kind)
  }

  yaml_body = each.value

  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true

  depends_on = [kubectl_manifest.gateway_api]
}

# A state from before the policy was applied on its own holds the policy and
# its binding under gateway_api; these move them in place, nothing deleted.
moved {
  from = kubectl_manifest.gateway_api["ValidatingAdmissionPolicy/safe-upgrades.gateway.networking.k8s.io"]
  to   = kubectl_manifest.gateway_api_policy["ValidatingAdmissionPolicy/safe-upgrades.gateway.networking.k8s.io"]
}

moved {
  from = kubectl_manifest.gateway_api["ValidatingAdmissionPolicyBinding/safe-upgrades.gateway.networking.k8s.io"]
  to   = kubectl_manifest.gateway_api_policy["ValidatingAdmissionPolicyBinding/safe-upgrades.gateway.networking.k8s.io"]
}

# A state written before the bundle was keyed by name holds it under
# kubectl_manifest.gateway_api_crds, keyed by position. Destroying those
# entries would delete every Gateway API CRD, and with them every Gateway
# and route on the cluster. This block forgets them instead; the
# server-side apply above then takes the same objects over in place.
removed {
  from = kubectl_manifest.gateway_api_crds

  lifecycle {
    destroy = false
  }
}
