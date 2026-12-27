locals {
  # Create-only network placement. The provider validates the CIDRs and
  # rejects empty strings, so unset must arrive as null, not "".
  cluster_subnet     = try(var.spec.cluster_subnet, "") != "" ? var.spec.cluster_subnet : null
  service_subnet     = try(var.spec.service_subnet, "") != "" ? var.spec.service_subnet : null
  worker_subnet_uuid = try(var.spec.worker_subnet_uuid, "") != "" ? var.spec.worker_subnet_uuid : null

  # 0 (proto3 unset) means DigitalOcean's 7-day default; keep it out of
  # state rather than pinning an explicit zero.
  kubeconfig_expire_seconds = var.spec.kubeconfig_expire_seconds > 0 ? var.spec.kubeconfig_expire_seconds : null

  # Standard Planton labels rendered as DigitalOcean "key:value" tags —
  # the exact set and key spelling the Pulumi module applies, so both
  # provisioners tag identically.
  planton_tags = concat(
    [
      "planton_dev_name:${var.metadata.name}",
      "planton_dev_kind:DigitalOceanKubernetesCluster",
    ],
    try(var.metadata.org, "") != "" && var.metadata.org != null ? ["planton_dev_org:${var.metadata.org}"] : [],
    try(var.metadata.env, "") != "" && var.metadata.env != null ? ["planton_dev_env:${var.metadata.env}"] : [],
    try(var.metadata.id, "") != "" && var.metadata.id != null ? ["planton_dev_id:${var.metadata.id}"] : [],
  )

  # The user's tags, minus any that start with planton_dev_, then Planton's
  # identity tags: a list can't let one entry win over another, so a user
  # tag that would give an identity key a second value is dropped.
  tags = distinct(concat([for t in coalesce(var.spec.tags, []) : t if !startswith(t, "planton_dev_")], local.planton_tags))

  # The same Planton identity as Kubernetes node labels on the default
  # pool, laid over the user's labels so an identity key always wins — the
  # exact map the Pulumi module applies.
  planton_labels = merge(
    {
      "planton_dev_name" = var.metadata.name
      "planton_dev_kind" = "DigitalOceanKubernetesCluster"
    },
    try(var.metadata.org, "") != "" && var.metadata.org != null ? { "planton_dev_org" = var.metadata.org } : {},
    try(var.metadata.env, "") != "" && var.metadata.env != null ? { "planton_dev_env" = var.metadata.env } : {},
    try(var.metadata.id, "") != "" && var.metadata.id != null ? { "planton_dev_id" = var.metadata.id } : {},
  )

  default_node_pool_labels = merge(coalesce(var.spec.default_node_pool.labels, {}), local.planton_labels)
}
