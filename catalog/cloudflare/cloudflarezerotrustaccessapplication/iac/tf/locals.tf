locals {
  resource_name = coalesce(try(var.metadata.name, null), "cloudflare-zero-trust-access-application")

  # The type enum flattens to its string name; unspecified maps to self_hosted.
  app_type = (
    try(var.spec.type, "") == "" || var.spec.type == "application_type_unspecified"
  ) ? "self_hosted" : var.spec.type

  # Policies are referenced by ID; the proto's `policy` value carries the policy ID.
  policies = [
    for p in try(var.spec.policies, []) : {
      id         = p.policy
      precedence = try(p.precedence, 0) > 0 ? p.precedence : null
    }
  ]

  # Rebuild the provider's map-of-lists attributes from the proto's
  # [{name|key, values}] lists (proto maps can't carry repeated values): the
  # legacy target_attributes map ({name => values}) and each rule's tags map
  # ({key => values}). Unset formats and selectors send null.
  target_criteria = [
    for tc in try(var.spec.target_criteria, []) : {
      port     = tc.port
      protocol = tc.protocol
      target_attributes = (
        length(tc.target_attributes) > 0
        ? { for a in tc.target_attributes : a.name => a.values }
        : null
      )
      include = tc.include == null ? null : {
        tags = (
          length(tc.include.tags) > 0
          ? { for t in tc.include.tags : t.key => t.values }
          : null
        )
        target_attributes = tc.include.target_attributes
      }
      require = tc.require == null ? null : {
        tags = (
          length(tc.require.tags) > 0
          ? { for t in tc.require.tags : t.key => t.values }
          : null
        )
        target_attributes = tc.require.target_attributes
      }
      exclude = tc.exclude == null ? null : {
        tags = (
          length(tc.exclude.tags) > 0
          ? { for t in tc.exclude.tags : t.key => t.values }
          : null
        )
        target_attributes = tc.exclude.target_attributes
      }
    }
  ]
}
