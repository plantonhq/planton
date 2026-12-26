locals {
  # An access point has no name argument at all — the Name tag IS its console
  # display name, so metadata.name is the resource's only human-readable
  # identity (the same basis the Pulumi module uses).
  resource_name = var.metadata.name

  # Resource-identity tags match the Pulumi module key-for-key -- the
  # canonical six-key identity map, no label merge (a merge here would make
  # the two engines tag the same manifest differently).
  aws_tags = {
    "Name"             = local.resource_name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsEfsAccessPoint"
    "planton.dev/id"   = var.metadata.id
  }
}
