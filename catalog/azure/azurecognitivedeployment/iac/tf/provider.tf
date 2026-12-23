# azurerm deploys the model; azapi only reads which version Azure runs or would pick
# (main.tf says why). azapi's pin is exact, never a range, as everywhere in the
# catalog: a raw-ARM client must not move under a kind on its own.
terraform {
  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 5.0"
    }
    azapi = {
      source  = "Azure/azapi"
      version = "2.11.0"
    }
  }
}

provider "azurerm" {
  features {}
}

provider "azapi" {}
