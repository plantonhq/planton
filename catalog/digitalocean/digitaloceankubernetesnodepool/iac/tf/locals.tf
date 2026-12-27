locals {
  # Standard Planton labels rendered as DigitalOcean "key:value" tags —
  # the exact set and key spelling the Pulumi module applies, so both
  # provisioners tag identically.
  planton_tags = concat(
    [
      "planton_dev_name:${var.metadata.name}",
      "planton_dev_kind:DigitalOceanKubernetesNodePool",
    ],
    try(var.metadata.org, "") != "" && var.metadata.org != null ? ["planton_dev_org:${var.metadata.org}"] : [],
    try(var.metadata.env, "") != "" && var.metadata.env != null ? ["planton_dev_env:${var.metadata.env}"] : [],
    try(var.metadata.id, "") != "" && var.metadata.id != null ? ["planton_dev_id:${var.metadata.id}"] : [],
  )

  # The user's tags, minus any that start with planton_dev_, then Planton's
  # identity tags: a list can't let one entry win over another, so a user
  # tag that would give an identity key a second value is dropped.
  tags = distinct(concat([for t in coalesce(var.spec.tags, []) : t if !startswith(t, "planton_dev_")], local.planton_tags))

  # The same Planton identity as Kubernetes node labels, laid over the user's
  # labels so an identity key always wins — the exact map the Pulumi module
  # applies.
  planton_labels = merge(
    {
      "planton_dev_name" = var.metadata.name
      "planton_dev_kind" = "DigitalOceanKubernetesNodePool"
    },
    try(var.metadata.org, "") != "" && var.metadata.org != null ? { "planton_dev_org" = var.metadata.org } : {},
    try(var.metadata.env, "") != "" && var.metadata.env != null ? { "planton_dev_env" = var.metadata.env } : {},
    try(var.metadata.id, "") != "" && var.metadata.id != null ? { "planton_dev_id" = var.metadata.id } : {},
  )

  node_labels = merge(coalesce(var.spec.labels, {}), local.planton_labels)
}
