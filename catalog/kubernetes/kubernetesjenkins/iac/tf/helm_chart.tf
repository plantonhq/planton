resource "helm_release" "jenkins" {
  # Name the Helm release using the resource_id from locals
  name       = local.resource_id
  repository = local.jenkins_chart_repo
  chart      = local.jenkins_chart_name
  version    = local.jenkins_chart_version

  namespace = local.namespace

  # Merge container_resources into the user-defined helm_values:
  # "controller.resources" is how the Jenkins chart configures pod resource requests/limits.
  values = [
    yamlencode(
      merge(
        {
          "fullnameOverride" = local.resource_id,
          "controller" = merge(
            {
              "image" = {
                "tag" = "latest" # Or your chosen tag
              },
              "admin" = {
                "existingSecret" = local.admin_credentials_secret_name,
                "passwordKey"    = local.jenkins_admin_password_secret_key
              }
            },
            # Kubernetes' own ResourceRequirements from container_resources
            try(length(local.container_resources), 0) > 0 ? { "resources" = local.container_resources } : {}
          )
        },
        # Merge any user-provided overrides
        var.spec.helm_values != null ? var.spec.helm_values : {}
      )
    )
  ]
}
