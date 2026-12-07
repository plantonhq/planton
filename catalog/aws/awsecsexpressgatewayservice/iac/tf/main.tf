# AWS ECS Express Gateway Service Terraform Module
#
# One resource: AWS provisions and owns everything around the container (the
# shared HTTPS load balancer, its certificate, security groups, autoscaling,
# the log group and the deployment alarm), so the module declares the
# service and, for secret_value variables, the Secrets Manager secrets it
# keeps (secrets.tf). It never creates the roles, the cluster or the network
# it references.

resource "aws_ecs_express_gateway_service" "this" {
  service_name            = local.service_name
  infrastructure_role_arn = var.spec.infrastructure_role
  execution_role_arn      = var.spec.execution_role
  task_role_arn           = local.task_role_arn
  cluster                 = local.cluster
  cpu                     = local.cpu
  memory                  = local.memory
  health_check_path       = local.health_check_path
  tags                    = local.aws_tags

  primary_container {
    image          = local.container.image
    container_port = local.container_port
    command        = length(local.container.command) > 0 ? local.container.command : null

    dynamic "environment" {
      for_each = local.literal_environment
      content {
        name  = environment.value.name
        value = environment.value.value
      }
    }

    dynamic "secret" {
      for_each = local.secrets
      content {
        name       = secret.value.name
        value_from = secret.value.value_from
      }
    }

    dynamic "repository_credentials" {
      for_each = local.container.repository_credentials != "" ? [local.container.repository_credentials] : []
      content {
        credentials_parameter = repository_credentials.value
      }
    }

    # Unset, AWS creates "/aws/ecs/<cluster>/<service>-<suffix>" with the
    # stream prefix "ecs"; the attribute is computed, so leaving it out
    # never shows as drift.
    aws_logs_configuration = local.container.aws_logs_configuration == null ? null : [{
      log_group         = local.container.aws_logs_configuration.log_group
      log_stream_prefix = coalesce(local.container.aws_logs_configuration.log_stream_prefix, "ecs")
    }]
  }

  # Unset network places the tasks in the default VPC's subnets with a
  # security group AWS creates; the attribute is computed, so leaving it
  # out never shows as drift.
  network_configuration = var.spec.network == null ? null : [{
    subnets         = var.spec.network.subnets
    security_groups = var.spec.network.security_groups
  }]

  # Unset scaling keeps AWS's defaults (AVERAGE_CPU at 60, 1 to 20 tasks),
  # the same values the coalesces spell when the block is set partially.
  scaling_target = var.spec.scaling_target == null ? null : [{
    auto_scaling_metric       = coalesce(var.spec.scaling_target.auto_scaling_metric, "AVERAGE_CPU")
    auto_scaling_target_value = coalesce(var.spec.scaling_target.auto_scaling_target_value, 60)
    min_task_count            = coalesce(var.spec.scaling_target.min_task_count, 1)
    max_task_count            = coalesce(var.spec.scaling_target.max_task_count, 20)
  }]
}
