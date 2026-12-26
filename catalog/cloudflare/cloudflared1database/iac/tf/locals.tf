# locals.tf

locals {
  # The tfvars converter OMITS unset enums entirely (EmitUnpopulated: false),
  # so an unset region simply never appears in tfvars; the try() covers the
  # omission and the sentinel-name guard below is defensive only -- the
  # converter never emits zero-value enum names.
  region = try(var.spec.region, "")
  primary_location_hint = (
    local.region != "" && local.region != "cloudflare_d1_region_unspecified"
  ) ? local.region : null

  # Data-residency jurisdiction (eu/us/fedramp); omitted -> null -> no constraint.
  jurisdiction = try(var.spec.jurisdiction, "") != "" ? var.spec.jurisdiction : null
}

