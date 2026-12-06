terraform {
  required_providers {
    kubectl = {
      source  = "alekc/kubectl"
      version = ">= 3.0.3, < 4.0"
    }
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = ">= 3.3.0, < 4.0"
    }
  }
}

provider "kubernetes" {
}

# kubectl (alekc/kubectl) applies the env ExternalSecret when the workload's
# secrets reach the pod through external-secrets: kubectl_manifest needs no
# cluster connection at plan time, so the workload plans before the External
# Secrets Operator's CRDs exist.
provider "kubectl" {
}
