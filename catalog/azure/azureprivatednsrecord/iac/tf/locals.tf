locals {
  # Identity tags -- the same keys and values the Pulumi module writes.
  # planton_dev_kind is the CatalogKind enum name lowercased, spelled as
  # that exact literal; planton_dev_id is added (id_tag below) only when the
  # resource has an id, never with the name as a stand-in.
  base_tags = {
    "planton_dev_kind" = "azureprivatednsrecord"
    "planton_dev_name" = var.metadata.name
  }

  org_tag = (
    var.metadata.org != null && var.metadata.org != ""
  ) ? { "planton_dev_org" = var.metadata.org } : {}

  env_tag = (
    var.metadata.env != null && var.metadata.env != ""
  ) ? { "planton_dev_env" = var.metadata.env } : {}

  id_tag = (
    var.metadata.id != null && var.metadata.id != ""
  ) ? { "planton_dev_id" = var.metadata.id } : {}

  # The user's spec tags first, then Planton's identity tags over them: the
  # identity keys always win, since Planton finds and attributes the
  # resource by them. Every other key (cost center, owner) is the user's.
  # ARM stores these as record-set METADATA (record sets carry no ARM tags
  # proper) -- the provider maps its tags argument onto that map.
  final_tags = merge(var.spec.tags, local.base_tags, local.org_tag, local.env_tag, local.id_tag)

  # Azure has no server-side TTL default for record sets -- 300 (5 minutes)
  # applies when the spec leaves it unset, always sent explicitly so plans
  # stay deterministic.
  ttl = coalesce(var.spec.ttl_seconds, 300)
}
