locals {
  # Resource-identity tags match the Pulumi module key-for-key. The
  # organization resource itself is untaggable - the tags land on the
  # taggable folded satellite (the resource policy).
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsOrganization"
    "planton.dev/id"   = var.metadata.id
  }

  # Delegated administrator registrations key by account and principal.
  # The "//" separator is the import machinery's segment delimiter --
  # each half of the provider's "{account_id}/{service_principal}"
  # import composite derives from its own key segment.
  delegated_administrators = {
    for d in var.spec.delegated_administrators :
    "${d.account_id}//${d.service_principal}" => d
  }
}
