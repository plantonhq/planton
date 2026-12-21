variable "metadata" {
  description = "Catalog object metadata"
  type = object({
    name        = string
    id          = optional(string, "")
    org         = optional(string, "")
    env         = optional(string, "")
    labels      = optional(map(string), {})
    annotations = optional(map(string), {})
    tags        = optional(list(string), [])
  })
}

variable "spec" {
  description = "KubernetesSparkOperator specification"
  type = object({
    namespace        = string
    create_namespace = optional(bool, false)
    chart_version    = optional(string)
    replicas         = optional(number)
    workload = optional(object({
      namespaces      = optional(list(string), [])
      service_account = optional(string)
    }))
    operator_properties = optional(map(string), {})
    dynamic_config = optional(object({
      enabled    = optional(bool, false)
      properties = optional(map(string), {})
    }))
    jvm_args = optional(string, "")
    resources = optional(object({
      limits   = optional(map(string))
      requests = optional(map(string))
      claims = optional(list(object({
        name    = string
        request = optional(string)
      })))
    }))
    image_registry     = optional(string, "")
    image_pull_secrets = optional(list(string), [])
    scheduling = optional(object({
      node_selector = optional(map(string), {})
      tolerations = optional(list(object({
        key               = optional(string)
        operator          = optional(string)
        value             = optional(string)
        effect            = optional(string)
        tolerationSeconds = optional(number)
      })), [])
      priority_class_name = optional(string, "")
    }))
    helm_values = optional(string, "")
  })
}