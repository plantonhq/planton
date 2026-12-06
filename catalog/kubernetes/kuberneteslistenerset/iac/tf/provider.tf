# Provider requirements for the KubernetesListenerSet module.
#
# kubectl (alekc/kubectl) applies the ListenerSet CR: unlike the hashicorp
# kubernetes provider's kubernetes_manifest resource, kubectl_manifest needs
# no cluster connection at plan time, so the ListenerSet can be planned before the
# Gateway API CRDs exist (single-run infra charts, offline plan proofs).
# This module creates no other Kubernetes objects, so kubectl is its only
# provider.
#
# The provider is configured by the calling workspace/environment (the same
# kubeconfig environment contract).

terraform {
  required_version = ">= 1.0"

  required_providers {
    kubectl = {
      source  = "alekc/kubectl"
      version = ">= 3.0.3, < 4.0"
    }
  }
}

provider "kubectl" {
}
