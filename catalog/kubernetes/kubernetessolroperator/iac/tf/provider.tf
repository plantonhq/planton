# Provider requirements for the KubernetesSolrOperator module.
#
# helm installs the operator release and renders the pinned chart to
# derive its CRDs; kubernetes creates the optional installation namespace
# and reads the CRDs already on the cluster for the never-downgrade check;
# kubectl (alekc/kubectl) applies the module-owned CRDs (server-side
# apply — the SolrCloud CRD's schema exceeds the client-side last-applied
# annotation cap — plus apply_only, the keep-on-uninstall mechanism); http
# is the index read and the bundle-fetch branch of the shared helm_crds.tf,
# declared because init resolves every data source in that file.
#
# Providers are configured by the calling workspace/environment (the same
# kubeconfig environment contract).

terraform {
  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = ">= 3.3.0, < 4.0"
    }
    helm = {
      source  = "hashicorp/helm"
      version = "~> 3.0"
    }
    kubectl = {
      source  = "alekc/kubectl"
      version = ">= 3.0.3, < 4.0"
    }
    http = {
      source  = "hashicorp/http"
      version = "~> 3.4"
    }
  }
}

provider "kubernetes" {
}

provider "helm" {
}

provider "kubectl" {
}
