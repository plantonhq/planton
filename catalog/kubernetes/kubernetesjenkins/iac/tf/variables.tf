variable "metadata" {
  description = "Metadata for the resource, including name and labels"
  type = object({
    name    = string,
    id      = optional(string),
    org     = optional(string),
    env     = optional(string),
    labels  = optional(map(string)),
    tags    = optional(list(string)),
    version = optional(object({ id = string, message = string }))
  })
}


variable "spec" {
  description = "spec"
  type = object({

    # Kubernetes namespace to install Jenkins.
    namespace = string

    # flag to indicate if the namespace should be created
    create_namespace = optional(bool, false)

    # The resource requests and limits of the Jenkins container, in
    # Kubernetes' own keys: cpu, memory, or any resource Kubernetes takes
    # (e.g. "ephemeral-storage").
    container_resources = optional(object({

      # The maximum amount of each resource the container can use
      # (e.g. { cpu = "1000m", memory = "1Gi" }).
      limits = optional(map(string))

      # The minimum amount of each resource the container is guaranteed
      # (e.g. { cpu = "50m", memory = "100Mi" }).
      requests = optional(map(string))

      # Dynamic resource claims (pod.spec.resourceClaims entries) the
      # container uses.
      claims = optional(list(object({
        name    = string
        request = optional(string)
      })))
    }))

    # A map of key-value pairs that provide additional customization options for the Helm chart used to deploy Jenkins.
    # These values allow for further refinement of the deployment, such as customizing resource limits, setting environment variables,
    # or specifying version tags. For detailed information on the available options, refer to the Helm chart documentation at:
    # https://github.com/jenkinsci/helm-charts/blob/main/charts/jenkins/values.yaml
    helm_values = optional(map(string))

    # The ingress configuration for the Jenkins deployment.
    ingress = object({

      # A flag to enable or disable ingress.
      is_enabled = bool

      # The dns domain.
      dns_domain = string
    })
  })
}
