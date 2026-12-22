locals {
  # Planton identity labels — the planton.ai/* family defined once in
  # pkg/kubernetes/manifestprojection, which the Pulumi projection helper
  # stamps too. Conditional entries use the null-prune idiom: heterogeneous
  # conditional merges fail HCL type unification when sibling entries infer
  # as different object types.
  labels = {
    for k, v in {
      "planton.ai/resource"      = "true"
      "planton.ai/resource-name" = var.metadata.name
      "planton.ai/resource-kind" = "KubernetesMongodb"
      "planton.ai/resource-id"   = (var.metadata.id != null && var.metadata.id != "") ? var.metadata.id : null
      "planton.ai/organization"  = (var.metadata.org != null && var.metadata.org != "") ? var.metadata.org : null
      "planton.ai/environment"   = (var.metadata.env != null && var.metadata.env != "") ? var.metadata.env : null
    } : k => v if v != null
  }

  # The cluster's finalizers: the manifest's, else ordered member deletion
  # with the volumes kept (module.DefaultFinalizer in the Pulumi module).
  finalizers = length(try(var.spec.finalizers, [])) > 0 ? var.spec.finalizers : ["percona.com/delete-psmdb-pods-in-order"]

  # The CR spec is var.spec minus the envelope: the namespace and the
  # finalizers map to the object's metadata instead. The system users Secret
  # is always named: `<name>-secrets` unless the manifest names one, because
  # the operator's own default is one fixed name per namespace that every
  # cluster in it would share (module.Object).
  manifest_spec = merge(
    { for k, v in var.spec : k => v if !contains(["namespace", "finalizers"], k) },
    { secrets = merge(try({ for k, v in var.spec.secrets : k => v if v != null }, {}), { users = local.users_secret_name }) },
  )

  # A paused cluster reports `paused` and an unmanaged one is configured
  # elsewhere: neither ever reports ready, so neither is waited on
  # (module.AwaitsReady).
  awaits_ready = !(try(var.spec.pause, false) || try(var.spec.unmanaged, false))

  # Connection outputs, from the operator's naming contract: every object it
  # creates is named after metadata.name (module.Connection).
  namespace         = var.spec.namespace
  cluster_name      = var.metadata.name
  sharded           = try(var.spec.sharding.enabled, false)
  first_replica_set = try(var.spec.replsets[0].name, "")
  service_name      = local.sharded ? "${local.cluster_name}-mongos" : "${local.cluster_name}-${local.first_replica_set}"
  replica_set       = local.sharded ? "" : local.first_replica_set
  port              = local.sharded ? coalesce(try(var.spec.sharding.mongos.port, null), 27017) : 27017
  dns_suffix        = coalesce(try(var.spec.clusterServiceDNSSuffix, null), "svc.cluster.local")
  kube_endpoint     = "${local.service_name}.${local.namespace}.${local.dns_suffix}:${local.port}"
  connection_uri    = local.replica_set == "" ? "mongodb://${local.kube_endpoint}" : "mongodb://${local.kube_endpoint}/?replicaSet=${local.replica_set}"
  users_secret_name = coalesce(try(var.spec.secrets.users, null), "${local.cluster_name}-secrets")
}
