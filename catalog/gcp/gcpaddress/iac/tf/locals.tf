locals {
  resource_id = (
    var.metadata.id != null && var.metadata.id != ""
    ? var.metadata.id
    : var.metadata.name
  )

  # Honor the spec contract: an empty project_id falls back to the provider's
  # default project. Passing null (instead of "") lets the google provider
  # resolve its own project from configuration or the GOOGLE_PROJECT /
  # GOOGLE_CLOUD_PROJECT environment chain; an empty string would be sent
  # verbatim and rejected by the API.
  project_id = var.spec.project_id != "" ? var.spec.project_id : null

  address_name = var.spec.address_name

  address            = var.spec.address != "" ? var.spec.address : null
  description        = var.spec.description != "" ? var.spec.description : null
  network            = var.spec.network != "" ? var.spec.network : null
  subnetwork         = var.spec.subnetwork != "" ? var.spec.subnetwork : null
  purpose            = var.spec.purpose != "" ? var.spec.purpose : null
  network_tier       = var.spec.network_tier != "" ? var.spec.network_tier : null
  ipv6_endpoint_type = var.spec.ipv6_endpoint_type != "" ? var.spec.ipv6_endpoint_type : null
  ip_collection      = var.spec.ip_collection != "" ? var.spec.ip_collection : null

  # The same planton_dev_* label set the Pulumi module applies, so a resource
  # is attributable to its Planton object regardless of the engine that
  # created it. Conditional labels appear under the same conditions on both
  # sides.
  base_labels = {
    "planton_dev_name" = var.spec.address_name
    "planton_dev_kind" = "gcpaddress"
  }

  org_label = (
    var.metadata.org != null && var.metadata.org != ""
  ) ? { "planton_dev_org" = var.metadata.org } : {}

  env_label = (
    var.metadata.env != null && var.metadata.env != ""
  ) ? { "planton_dev_env" = var.metadata.env } : {}

  id_label = (
    var.metadata.id != null && var.metadata.id != ""
  ) ? { "planton_dev_id" = var.metadata.id } : {}

  # User labels first: the platform labels win on key conflicts.
  final_labels = merge(var.spec.labels, local.base_labels, local.org_label, local.env_label, local.id_label)
}
