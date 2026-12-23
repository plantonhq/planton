# Workload-scoped satellite Secrets.
#
# env secret: literal secret env values collected across the app container,
# every sidecar, and every init container (all read from spec.job_template),
# materialized into ONE Secret (locals.env_secret_data). Secrets referenced
# from existing Kubernetes Secrets are wired directly as env references and
# never pass through here.
resource "kubernetes_secret_v1" "env_secrets" {
  count = length(local.env_secret_data) > 0 ? 1 : 0

  metadata {
    name      = local.env_secret_name
    namespace = local.namespace
    labels    = local.final_labels
  }

  type = "Opaque"
  # The provider's `data` argument takes plaintext and base64-encodes it on the
  # wire (there is no string_data argument on kubernetes_secret_v1).
  data = local.env_secret_data

  depends_on = [kubernetes_namespace_v1.this]
}

# env external secret: through external-secrets (pod.secret_delivery), the
# workload's secrets reach the pod from the store. The module declares ONE
# ExternalSecret naming where each value lives; the operator reads the values
# and writes the <workload>-env-external Secret the containers reference. No
# value passes through this module. Applied through kubectl_manifest, which
# needs no cluster at plan time, the same as the KubernetesExternalSecret kind;
# no wait: the Secret appears when the operator reaches the store.
resource "kubectl_manifest" "env_external_secret" {
  count             = local.env_secret_external && length(local.env_secret_remote) > 0 ? 1 : 0
  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true

  yaml_body = yamlencode({
    apiVersion = "external-secrets.io/v1"
    kind       = "ExternalSecret"
    metadata = {
      name      = local.env_secret_name
      namespace = local.namespace
      labels    = local.final_labels
    }
    spec = merge(
      {
        secretStoreRef = local.env_secret_store_ref
        target = {
          name           = local.env_secret_name
          creationPolicy = "Owner"
        }
        data = [
          for name in sort(keys(local.env_secret_remote)) : {
            secretKey = name
            remoteRef = merge(
              { key = local.env_secret_remote[name].key },
              try(local.env_secret_remote[name].property, "") != "" ? { property = local.env_secret_remote[name].property } : {}
            )
          }
        ]
      },
      try(var.spec.job_template.pod.secret_delivery.external_secret.refresh_interval, null) != null ? { refreshInterval = var.spec.job_template.pod.secret_delivery.external_secret.refresh_interval } : {}
    )
  })

  depends_on = [kubernetes_namespace_v1.this]
}

# A secret still holding a value when the workload's secrets come through
# external-secrets is refused before anything applies (a check block would only
# warn): its value would otherwise land in the ExternalSecret in plain text.
resource "terraform_data" "env_secret_delivery" {
  count = local.env_secret_external ? 1 : 0

  lifecycle {
    precondition {
      condition     = length(local.env_secret_values_in_external) == 0
      error_message = "These secrets hold a value, but this workload's secrets reach the pod through external-secrets, which reads each value from the store: ${join(", ", local.env_secret_values_in_external)}. Name where each lives with remote_ref (a $secret/ reference is resolved to where it lives only by Planton), or deliver the workload's secrets as a Kubernetes Secret."
    }
  }
}

# image-pull secret: the registry logins the workload declares on
# pod.image_registries, materialized into ONE kubernetes.io/dockerconfigjson
# Secret named <workload>-image-pull — the twin of the env secret above. Pods
# reference it through the pod-level image pull secret list (see
# locals.image_pull_secret_names). Nothing outside the spec feeds it: a public
# image, a same-cloud registry the cluster's own identity reaches, or a Secret
# declared beside the workload and named in pod.image_pull_secrets all leave it
# uncreated.
resource "kubernetes_secret_v1" "image_pull" {
  count = local.create_image_pull_secret ? 1 : 0

  metadata {
    name      = local.image_pull_secret_name
    namespace = local.namespace
    labels    = local.final_labels
  }

  type = "kubernetes.io/dockerconfigjson"
  data = {
    ".dockerconfigjson" = local.image_pull_docker_config_json
  }

  depends_on = [kubernetes_namespace_v1.this]
}
