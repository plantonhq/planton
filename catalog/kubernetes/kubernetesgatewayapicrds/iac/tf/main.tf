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
# its binding, applied with the rest, as
# upstream's own install does.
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
  # Keyed by each document's OWN kind and name, never its position in the
  # file: a release that adds a document must not shift the others' keys,
  # because a shifted key deletes and recreates its CRD, and deleting a CRD
  # deletes every object of its kind. The kind is part of the key because
  # the admission policy and its binding share one name. The split is on
  # document separator lines, never a bare "---" inside a description.
  for_each = {
    for doc in split("\n---", data.http.gateway_api_crds.response_body) :
    "${yamldecode(doc).kind}/${yamldecode(doc).metadata.name}" => doc
    if trimspace(doc) != "" && can(yamldecode(doc).metadata.name)
  }

  yaml_body = each.value

  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true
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
