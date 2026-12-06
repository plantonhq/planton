# Provider requirements for the KubernetesKafkaMirrorMaker2 module.
#
# kubectl (alekc/kubectl) applies the KafkaMirrorMaker2 custom resource:
# unlike the hashicorp kubernetes provider's kubernetes_manifest resource,
# kubectl_manifest needs no cluster connection at plan time, so the engine
# can be planned before the Strimzi operator's CRDs exist (single-run
# infra charts, offline plan proofs). The hashicorp kubernetes provider
# materializes the namespace and the metrics ConfigMap.
#
# Both providers are configured by the calling workspace/environment (the
# same kubeconfig environment contract).

terraform {
  required_version = ">= 1.0"

  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = ">= 3.3.0, < 4.0"
    }
    kubectl = {
      source  = "alekc/kubectl"
      version = ">= 3.0.3, < 4.0"
    }
  }
}

provider "kubernetes" {
}

provider "kubectl" {
}
