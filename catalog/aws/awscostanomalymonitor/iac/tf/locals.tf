locals {
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"                     = var.metadata.name
    "planton.ai/resource"      = "true"
    "planton.ai/organization"  = var.metadata.org
    "planton.ai/environment"   = var.metadata.env
    "planton.ai/resource-kind" = "AwsCostAnomalyMonitor"
    "planton.ai/resource-id"   = var.metadata.id
  }

  # Subscriptions are keyed by their spec name - the for_each key and
  # the outputs-map key (duplicate names are spec-rejected).
  subscriptions_by_name = { for s in var.spec.subscriptions : s.name => s }

  # The members the provider's filter type has, all of which it writes on
  # every read (null when unused). The list is the provider's own: the
  # Expression struct of the Cost Explorer SDK it is built with. A member a
  # newer provider adds has to be added here, or the monitor is replaced on
  # every plan. The Pulumi module's list is shorter because the plugin it
  # uses is built with an older SDK.
  filter_members = {
    And               = null
    CostCategories    = null
    Dimensions        = null
    Not               = null
    Or                = null
    ProductAttributes = null
    Tags              = null
  }
  filter_leaf_members = {
    Key          = null
    MatchOptions = null
    Values       = null
  }

  # The filter in the form the provider reads back. AWS accepts exactly one
  # dimension, tag or cost category here and refuses And, Or and Not, so
  # there is nothing nested to complete. Cost Explorer returns a tag key with
  # its prefix ("user:" for your own tags), so a bare one gets it here.
  monitor_specification = var.spec.monitor_specification == null ? null : jsonencode(merge(
    local.filter_members,
    {
      # Encoded and decoded so both sides of the condition are text: OpenTofu
      # refuses a condition whose sides are objects of different shapes.
      for member, value in var.spec.monitor_specification : member => jsondecode(
        value != null && contains(["CostCategories", "Dimensions", "Tags"], member) ? jsonencode(merge(
          local.filter_leaf_members,
          value,
          member == "Tags" ? { Key = can(regex("^(user|aws):", value.Key)) ? value.Key : "user:${value.Key}" } : {},
        )) : jsonencode(value)
      )
    },
  ))
}
