locals {
  # The cluster name is metadata.name -- create-only in AWS (changing it
  # replaces the cluster), and the basis both engines share so a manifest
  # deploys identically on either.
  cluster_name = var.metadata.name

  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"                     = var.metadata.name
    "planton.ai/resource"      = "true"
    "planton.ai/organization"  = var.metadata.org
    "planton.ai/environment"   = var.metadata.env
    "planton.ai/resource-kind" = "AwsEcsCluster"
    "planton.ai/resource-id"   = var.metadata.id
  }

  # The providers that need the association: the Fargate built-ins plus
  # every folded EC2 capacity provider. ECS attaches a managed-instances
  # provider itself at create, so a cluster with only those needs no
  # association at all.
  associated_capacity_providers = concat(
    var.spec.capacity_providers,
    [for p in var.spec.ec2_capacity_providers : p.name],
  )

  # Every provider services can name in a capacity_provider_strategy,
  # including the managed-instances ones ECS attaches itself: what the
  # association sends, and what the outputs report.
  all_capacity_provider_names = concat(
    local.associated_capacity_providers,
    [for p in var.spec.managed_instances_capacity_providers : p.name],
  )
}
