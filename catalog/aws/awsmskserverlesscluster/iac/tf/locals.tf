locals {
  # The cluster name is metadata.name -- create-only in AWS (max 64 chars), and
  # the basis both engines share so a manifest deploys identically on either.
  cluster_name = var.metadata.name

  # Resource-identity tags match the Pulumi module key-for-key. Tags are the
  # ONLY mutable surface on a serverless MSK cluster -- everything else is
  # create-time (ForceNew).
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsMskServerlessCluster"
    "planton.dev/id"   = var.metadata.id
  }
}
