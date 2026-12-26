locals {
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsRestApiDomain"
    "planton.dev/id"   = var.metadata.id
  }

  # The resolved endpoint type: the spec's choice, or REGIONAL when
  # endpoint_configuration is omitted (the right default for almost
  # every new domain). Certificate fan-in keys off it.
  endpoint_type = var.spec.endpoint_configuration != null && try(var.spec.endpoint_configuration.type, "") != "" ? var.spec.endpoint_configuration.type : "REGIONAL"

  # Mappings keyed by base path -- the same keys as the Pulumi loop and
  # the output map. The empty (root) path keys as "(none)", AWS's own
  # empty-base-path sentinel, so the blind import derivation composes
  # "{domain}/(none)" -- exactly what the provider's import parser
  # accepts for a root mapping.
  base_path_mappings = { for m in var.spec.base_path_mappings : (m.base_path != "" ? m.base_path : "(none)") => m }

  # Associations keyed by the VPC endpoint they grant.
  access_associations = { for a in var.spec.access_associations : a.vpc_endpoint_id => a }
}
