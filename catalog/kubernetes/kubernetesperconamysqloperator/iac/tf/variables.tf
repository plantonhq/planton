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
  description = "KubernetesPerconaMysqlOperator specification"
  type = object({
    namespace        = string
    create_namespace = optional(bool, false)
    chart_version    = optional(string)
    replicas         = optional(number)
    watch = optional(object({
      cluster_wide = optional(bool, false)
      namespaces   = optional(list(string), [])
    }))
    max_concurrent_reconciles = optional(number)
    s3_workers_limit          = optional(number)
    log = optional(object({
      structured = optional(bool, false)
      level      = optional(string)
    }))
    disable_telemetry = optional(bool, false)
    leader_election = optional(object({
      enabled        = optional(bool)
      lease_duration = optional(string)
      renew_deadline = optional(string)
      retry_period   = optional(string)
    }))
    xtrabackup_sidecar = optional(bool, false)
    resources = optional(object({
      limits   = optional(map(string))
      requests = optional(map(string))
      claims = optional(list(object({
        name    = string
        request = optional(string)
      })))
    }))
    node_selector = optional(map(string), {})
    tolerations = optional(list(object({
      key               = optional(string)
      operator          = optional(string)
      value             = optional(string)
      effect            = optional(string)
      tolerationSeconds = optional(number)
    })), [])
    image_pull_secrets = optional(list(string), [])
    image = optional(object({
      repository = optional(string, "")
      tag        = optional(string, "")
    }))
    helm_values = optional(string, "")
  })
}
