# Computed values for the objects this module still builds itself: the
# namespace, the env and image-pull Secrets, the env ExternalSecret, the
# headless governing Service and the PDB. The StatefulSet itself arrives whole
# in var.workload_object (statefulset.tf), rendered in Go.
#
# The load-bearing decisions here:
#  - selector_labels and final_labels come from the rendered object, so
#    nothing here re-derives a label the pods carry.
#  - module_owns_size decides whether the module holds the replica count
#    (statefulset.tf, kubectl_manifest.replicas).

locals {
  # The labels are the renderer's (pkg/kubernetes/workload): the workload
  # object carries them, so every object this module builds beside it reads
  # the same set from there -- the Service and PDB selectors above all, which
  # must select exactly the pods the workload runs.
  selector_labels = var.workload_object.spec.selector.matchLabels
  final_labels    = var.workload_object.metadata.labels

  namespace = var.spec.namespace

  # Satellite resource names, prefixed with metadata.name so multiple
  # instances sharing a namespace never collide. The rendered pod references
  # them by these same names.
  # How secrets reach the pod (pod.secret_delivery): as the module's own
  # <workload>-env-secrets Secret, or through external-secrets, whose operator
  # writes <workload>-env-external from the store.
  env_secret_external    = try(var.spec.pod.secret_delivery.external_secret, null) != null
  env_secret_name        = local.env_secret_external ? "${var.metadata.name}-env-external" : "${var.metadata.name}-env-secrets"
  image_pull_secret_name = "${var.metadata.name}-image-pull"

  # Every container whose env.secrets feed the env Secret: the app container,
  # the sidecars and the init containers.
  secret_env_containers = concat(
    [var.spec.container.app],
    try(var.spec.container.sidecars, []),
    try(var.spec.pod.init_containers, [])
  )

  # Literal secret env values across ALL containers (app, sidecars, init),
  # materialized into one workload-scoped Secret. secretRef entries are wired
  # directly as env references and never pass through this map.
  # A secret's value is optional(string): an unset one arrives as null, and
  # try() passes null through, so both filters below test null before "".
  env_secret_data = local.env_secret_external ? {} : merge([
    for c in local.secret_env_containers : {
      for s in try(c.env.secrets, []) : s.name => s.value
      if try(s.value, null) != null && s.value != "" && try(s.secret_ref, null) == null
    }
  ]...)

  # Through external-secrets the module writes no value: each secret names where
  # it lives in the store (remote_ref), and the operator reads it from there.
  env_secret_remote = local.env_secret_external ? merge([
    for c in local.secret_env_containers : {
      for s in try(c.env.secrets, []) : s.name => s.remote_ref
      if try(s.remote_ref, null) != null
    }
  ]...) : {}

  # A secret still holding a value in that mode: a $secret/ reference only
  # Planton resolves to where it lives, or a literal that would land in the
  # ExternalSecret in plain text. Refused by the env_secret_delivery check.
  env_secret_values_in_external = local.env_secret_external ? flatten([
    for c in local.secret_env_containers : [
      for s in try(c.env.secrets, []) : s.name
      if try(s.value, null) != null && s.value != ""
    ]
  ]) : []

  env_secret_store_ref = local.env_secret_external ? (
    try(var.spec.pod.secret_delivery.external_secret.store.cluster_secret_store, null) != null
    ? { name = var.spec.pod.secret_delivery.external_secret.store.cluster_secret_store.name, kind = "ClusterSecretStore" }
    : { name = var.spec.pod.secret_delivery.external_secret.store.secret_store.name }
  ) : null

  # Registry logins the workload declares on pod.image_registries, rendered as the
  # .dockerconfigjson document of the module-owned image-pull Secret: one `auths`
  # record per server, with the base64 "user:password" pair the kubelet reads.
  # The same shape the kubernetessecret module's locals.tf renders for its docker
  # arm (and the Go twin, pkg/kubernetes/dockerconfigjson). The password arrives
  # already resolved from its $secret/ reference. A server named twice is refused
  # by the spec's own validation rule before any plan runs.
  image_registries = try(var.spec.pod.image_registries, [])

  image_pull_docker_config_json = jsonencode({
    auths = {
      for r in local.image_registries : r.server => merge(
        {
          username = r.username
          password = r.password
          auth     = base64encode("${r.username}:${r.password}")
        },
        try(r.email, "") != "" ? { email = r.email } : {}
      )
    }
  })

  create_image_pull_secret = length(local.image_registries) > 0

  # ---------------------------------------------------------------------------
  # Governing Service wiring. The headless Service ALWAYS exists — StatefulSets
  # require one for per-pod DNS regardless of whether the app exposes ports —
  # so every service-derived output is unconditionally populated. The port list
  # comes from the app container's ports; service_port defaults to
  # container_port so the common "expose as-is" case needs no extra config.
  # ---------------------------------------------------------------------------
  app_ports = try(var.spec.container.app.ports, [])

  service_ports = [
    for p in local.app_ports : {
      name         = p.name
      protocol     = try(p.protocol, "") != "" && try(p.protocol, null) != null ? p.protocol : "TCP"
      port         = try(p.service_port, 0) > 0 ? p.service_port : p.container_port
      target_port  = p.container_port
      app_protocol = try(p.app_protocol, "") != "" ? p.app_protocol : null
    }
  ]

  kube_service_name = var.metadata.name
  kube_service_fqdn = "${local.kube_service_name}.${local.namespace}.svc.cluster.local"

  kube_port_forward_command = "kubectl port-forward -n ${local.namespace} service/${local.kube_service_name} 8080:8080"

  # Per-replica DNS template: {ordinal} is a literal placeholder the consumer
  # substitutes with the replica index (e.g. "0") to address a specific
  # member — this is how clustered clients build their member lists.
  pod_dns_template = "${var.metadata.name}-{ordinal}.${local.kube_service_name}.${local.namespace}.svc.cluster.local"

  # Selector labels rendered as a deterministic sorted "k=v,k=v" string — the
  # exact syntax kubectl -l and NetworkPolicy tooling accept.
  selector_labels_string = join(",", [for k in sort(keys(local.selector_labels)) : "${k}=${local.selector_labels[k]}"])

  pdb_enabled = try(var.spec.availability.pod_disruption_budget.enabled, false)

  # The live replica count has exactly one owner. Scaling stateful members is
  # application-aware work (data sync, quorum changes), so this kind has no
  # inline HPA: the module owns the count when the spec declares replicas;
  # unset, Kubernetes or an external autoscaler does. Pulumi twin: the
  # workloadreplicas package.
  module_owns_size = try(var.spec.availability.replicas, null) != null
}
