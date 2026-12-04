# Computed values shared across the module's resources.
#
# The load-bearing decisions here:
#  - selector_labels are OUR pod-location labels (metadata.name based). The Job
#    controller adds its own controller-uid/job-name labels to each stamped-out
#    run's pods; these labels are stamped on the pod template so
#    `kubectl get pods -l` and `kubectl logs -l` find every run's pods without
#    knowing controller internals. There is deliberately NO version label.
#  - all_containers normalizes the app container (default name "app") and the
#    sidecars into ONE uniform list, so cron_job.tf renders every container
#    through a single dynamic block — identical semantics for app and sidecars.
#  - pod_volumes derives the pod-level volume list from the union of every
#    container's mounts, de-duplicated by name (two containers sharing an
#    EmptyDir declare the same mount name and source).

locals {
  resource_id = (
    var.metadata.id != null && var.metadata.id != ""
    ? var.metadata.id
    : var.metadata.name
  )

  selector_labels = {
    "app"           = var.metadata.name
    "resource_name" = var.metadata.name
  }

  base_labels = merge(local.selector_labels, {
    "resource"      = "true"
    "resource_id"   = local.resource_id
    "resource_kind" = "KubernetesCronJob"
  })

  org_label = (
    var.metadata.org != null && var.metadata.org != ""
  ) ? { "organization" = var.metadata.org } : {}

  env_label = (
    var.metadata.env != null && try(var.metadata.env, "") != ""
  ) ? { "environment" = var.metadata.env } : {}

  final_labels = merge(local.base_labels, local.org_label, local.env_label)

  namespace = var.spec.namespace

  # Satellite resource names, prefixed with metadata.name so multiple
  # instances sharing a namespace never collide.
  # How secrets reach the pod (pod.secret_delivery): as the module's own
  # <workload>-env-secrets Secret, or through external-secrets, whose operator
  # writes <workload>-env-external from the store. The containers reference
  # whichever Secret this names, so the env wiring is the same in both modes.
  env_secret_external    = try(var.spec.job_template.pod.secret_delivery.external_secret, null) != null
  env_secret_name        = local.env_secret_external ? "${var.metadata.name}-env-external" : "${var.metadata.name}-env-secrets"
  image_pull_secret_name = "${var.metadata.name}-image-pull"

  # ---------------------------------------------------------------------------
  # Container normalization: app first (named "app" unless the spec names it),
  # then sidecars in declared order. Kubernetes shows containers in declaration
  # order and tooling conventionally treats the first as primary. All work
  # definition lives under spec.job_template.
  # ---------------------------------------------------------------------------
  app_container = merge(var.spec.job_template.container.app, {
    name = try(var.spec.job_template.container.app.name, "") != "" ? var.spec.job_template.container.app.name : "app"
  })

  all_containers = concat([local.app_container], try(var.spec.job_template.container.sidecars, []))

  init_containers = try(var.spec.job_template.pod.init_containers, [])

  # Literal secret env values across ALL containers (app, sidecars, init),
  # materialized into one workload-scoped Secret. secretRef entries are wired
  # directly as env references and never pass through this map.
  env_secret_data = local.env_secret_external ? {} : merge([
    for c in concat(local.all_containers, local.init_containers) : {
      for s in try(c.env.secrets, []) : s.name => s.value
      if try(s.value, "") != "" && try(s.secret_ref, null) == null
    }
  ]...)

  # Through external-secrets the module writes no value: each secret names where
  # it lives in the store (remote_ref), and the operator reads it from there.
  env_secret_remote = local.env_secret_external ? merge([
    for c in concat(local.all_containers, local.init_containers) : {
      for s in try(c.env.secrets, []) : s.name => s.remote_ref
      if try(s.remote_ref, null) != null
    }
  ]...) : {}

  # A secret still holding a value in that mode: a $secret/ reference only
  # Planton resolves to where it lives, or a literal that would land in the
  # ExternalSecret in plain text. Refused by the env_secret_delivery check.
  env_secret_values_in_external = local.env_secret_external ? flatten([
    for c in concat(local.all_containers, local.init_containers) : [
      for s in try(c.env.secrets, []) : s.name
      if try(s.value, "") != ""
    ]
  ]) : []

  env_secret_store_ref = local.env_secret_external ? (
    try(var.spec.job_template.pod.secret_delivery.external_secret.store.cluster_secret_store, null) != null
    ? { name = var.spec.job_template.pod.secret_delivery.external_secret.store.cluster_secret_store.name, kind = "ClusterSecretStore" }
    : { name = var.spec.job_template.pod.secret_delivery.external_secret.store.secret_store.name }
  ) : null

  # Pod-level volumes: union of every container's mounts, first declaration of
  # a name wins. A mount with NO source references a volume defined elsewhere
  # and contributes no pod volume.
  volume_mounts_flat = flatten([
    for c in concat(local.all_containers, local.init_containers) : try(c.volume_mounts, [])
  ])

  pod_volumes = {
    for vm in local.volume_mounts_flat : vm.name => vm...
    if(
      try(vm.config_map, null) != null || try(vm.secret, null) != null || try(vm.host_path, null) != null ||
      try(vm.empty_dir, null) != null || try(vm.pvc, null) != null || try(vm.service_account_token, null) != null ||
      try(vm.cluster_trust_bundle, null) != null || try(vm.pod_certificate, null) != null
    )
  }

  # PARITY-EXCEPTION: the hashicorp/kubernetes provider models neither the
  # clusterTrustBundle nor the podCertificate projection, so this engine cannot
  # write either; the workload resource's precondition refuses them by name.
  # The Pulumi engine writes both (pkg/iac/pulumi/pulumimodule/provider/
  # kubernetes/workloadpod).
  unsupported_projected_mounts = distinct([
    for vm in local.volume_mounts_flat : vm.name
    if try(vm.cluster_trust_bundle, null) != null || try(vm.pod_certificate, null) != null
  ])

  # Registry logins the workload declares on pod.image_registries, rendered as the
  # .dockerconfigjson document of the module-owned image-pull Secret: one `auths`
  # record per server, with the base64 "user:password" pair the kubelet reads.
  # The same shape the kubernetessecret module's locals.tf renders for its docker
  # arm (and the Go twin, pkg/kubernetes/dockerconfigjson). The password arrives
  # already resolved from its $secret/ reference. A server named twice is refused
  # by the spec's own validation rule before any plan runs.
  image_registries = try(var.spec.job_template.pod.image_registries, [])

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

  # Pod-level image pull secrets: Secrets declared beside the workload and named in
  # pod.image_pull_secrets, plus the module-owned Secret when the pod declares
  # registries. ServiceAccount-attached pull secrets need no entry here.
  image_pull_secret_names = concat(
    try(var.spec.job_template.pod.image_pull_secrets, []),
    local.create_image_pull_secret ? [local.image_pull_secret_name] : []
  )

  # Pod template labels: controller labels win over user pod labels so a user
  # label can never break pod location.
  pod_template_labels = merge(try(var.spec.job_template.pod.labels, {}), local.final_labels)

  # Restart policy defaults to "Never": one pod per attempt, so failed pods
  # survive for post-mortem inspection — and pod_failure_policy requires it.
  # coalesce treats both null (unset optional) and "" as absent.
  restart_policy = try(coalesce(var.spec.job_template.restart_policy, "Never"), "Never")

  # Concurrency policy defaults to "Forbid" — deliberately safer than
  # upstream's "Allow". Overlapping cron runs are the classic
  # scheduled-workload incident (two backups writing the same target, two
  # migrations racing), so the spec documents Forbid as OUR default and the
  # module applies it explicitly rather than letting Kubernetes fall back to
  # Allow when the field is unset.
  concurrency_policy = try(var.spec.concurrency_policy, "") != "" && try(var.spec.concurrency_policy, null) != null ? var.spec.concurrency_policy : "Forbid"
}
