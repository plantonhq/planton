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
  }

  required_version = ">= 1.0"
}

# Both providers are configured by the calling workspace/environment (the
# same kubeconfig environment contract every kubernetes-provider module
# rides). Keep these blocks empty -- do not wire cluster coordinates here.
provider "kubernetes" {
}

provider "helm" {
}
