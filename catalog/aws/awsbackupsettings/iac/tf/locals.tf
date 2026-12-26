locals {
  # Resource-identity tags match the Pulumi module key-for-key. Neither
  # settings resource supports tags at the provider - the map exists so
  # the module keeps the catalog-wide shape if AWS ever adds them.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsBackupSettings"
    "planton.dev/id"   = var.metadata.id
  }
}
