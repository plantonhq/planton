locals {
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsPrivateCa"
    "planton.dev/id"   = var.metadata.id
  }

  # Which composed-activation path applies (ROOT self-signs; a
  # SUBORDINATE activates from a parent AwsPrivateCa when configured;
  # otherwise the CA waits in PENDING_CERTIFICATE for out-of-band
  # activation).
  is_root                 = var.spec.type == "ROOT"
  activates_subordinate   = var.spec.type == "SUBORDINATE" && var.spec.subordinate_activation != null
  has_composed_activation = var.spec.type == "ROOT" || (var.spec.type == "SUBORDINATE" && var.spec.subordinate_activation != null)
}
