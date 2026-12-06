terraform {
  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = ">= 3.3.0, < 4.0"
    }
    # alekc/kubectl for the PlantonPlatform CR: kubectl_manifest needs no
    # cluster connection at plan time — the CRD installed by the
    # prerequisite operator may not exist yet when a composed infra chart
    # plans this resource.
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
