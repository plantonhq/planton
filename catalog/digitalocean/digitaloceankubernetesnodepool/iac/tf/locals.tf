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

  tags = distinct(concat(coalesce(var.spec.tags, []), local.planton_tags))

  # The same Planton identity as Kubernetes node labels, with user labels
  # winning on key collisions — the exact map the Pulumi module applies.
  planton_labels = merge(
    {
      "planton_dev_name" = var.metadata.name
      "planton_dev_kind" = "DigitalOceanKubernetesNodePool"
    },
    try(var.metadata.org, "") != "" && var.metadata.org != null ? { "planton_dev_org" = var.metadata.org } : {},
    try(var.metadata.env, "") != "" && var.metadata.env != null ? { "planton_dev_env" = var.metadata.env } : {},
    try(var.metadata.id, "") != "" && var.metadata.id != null ? { "planton_dev_id" = var.metadata.id } : {},
  )

  node_labels = merge(local.planton_labels, coalesce(var.spec.labels, {}))
}
