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
  description = "AwsEcsExpressGatewayService specification"
  type = object({
    region = string

    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    infrastructure_role = string

    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    execution_role = string

    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    task_role = optional(string, "")

    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    cluster = optional(string, "")

    primary_container = object({
      image          = string
      container_port = optional(number)
      command        = optional(list(string), [])
      environment = optional(list(object({
        name         = string
        value        = optional(string, "")
        secret_value = optional(string, "")
        value_from_secrets_manager = optional(object({
          # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
          secret = string

          json_key      = optional(string, "")
          version_stage = optional(string, "")
          version_id    = optional(string, "")
        }))
        value_from_parameter_store = optional(object({
          # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
          parameter = string
        }))
      })), [])

      # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
      repository_credentials = optional(string, "")

      aws_logs_configuration = optional(object({
        # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
        log_group = string

        log_stream_prefix = optional(string)
      }))
    })
    cpu               = optional(number)
    memory            = optional(number)
    health_check_path = optional(string)
    network = optional(object({
      # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
      subnets = optional(list(string), [])

      # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
      security_groups = optional(list(string), [])
    }))
    scaling_target = optional(object({
      auto_scaling_metric       = optional(string)
      auto_scaling_target_value = optional(number)
      min_task_count            = optional(number)
      max_task_count            = optional(number)
    }))
  })
}
