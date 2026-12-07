locals {
  # The component's name IS the service's name in ECS (and so part of its
  # ARN); changing it replaces the service and its address.
  service_name = var.metadata.name

  # Resource-identity tags, matching the Pulumi module key-for-key.
  aws_tags = {
    "Name"                     = local.service_name
    "planton.ai/resource"      = "true"
    "planton.ai/organization"  = var.metadata.org
    "planton.ai/environment"   = var.metadata.env
    "planton.ai/resource-kind" = "AwsEcsExpressGatewayService"
    "planton.ai/resource-id"   = var.metadata.id
  }

  # Foreign-key fields are already flattened to primitive strings by the tofu
  # generator (the orchestrator resolves any value_from before the module
  # runs), so refs are consumed directly.

  container = var.spec.primary_container

  # The spec's defaults are AWS's own (read live): the platform fills them
  # before the module runs, and the coalesces keep a hand-written tfvars
  # that leaves them unset deploying the same service. AWS takes cpu and
  # memory as strings.
  cpu               = tostring(coalesce(var.spec.cpu, 1024))
  memory            = tostring(coalesce(var.spec.memory, 2048))
  health_check_path = coalesce(var.spec.health_check_path, "/")
  container_port    = coalesce(local.container.container_port, 80)

  task_role_arn = var.spec.task_role != "" ? var.spec.task_role : null
  cluster       = var.spec.cluster != "" ? var.spec.cluster : null

  # Literal variables go to the container's environment; an empty value is
  # still a variable the container sees.
  literal_environment = [
    for variable in local.container.environment : {
      name  = variable.name
      value = variable.value
    }
    if variable.secret_value == "" && variable.value_from_secrets_manager == null && variable.value_from_parameter_store == null
  ]

  # A Secrets Manager source becomes ECS's valueFrom grammar,
  # "<arn>:<json-key>:<version-stage>:<version-id>", the bare ARN when none
  # of the three is set (the whole secret string, current version).
  secrets_manager_secrets = [
    for variable in local.container.environment : {
      name = variable.name
      value_from = (
        variable.value_from_secrets_manager.json_key == "" && variable.value_from_secrets_manager.version_stage == "" && variable.value_from_secrets_manager.version_id == ""
        ? variable.value_from_secrets_manager.secret
        : "${variable.value_from_secrets_manager.secret}:${variable.value_from_secrets_manager.json_key}:${variable.value_from_secrets_manager.version_stage}:${variable.value_from_secrets_manager.version_id}"
      )
    }
    if variable.value_from_secrets_manager != null
  ]

  parameter_store_secrets = [
    for variable in local.container.environment : {
      name       = variable.name
      value_from = variable.value_from_parameter_store.parameter
    }
    if variable.value_from_parameter_store != null
  ]

  # Every secret the container reads, in the order its variables were
  # written: values this module keeps (secrets.tf), then the team's own.
  secrets = concat(local.kept_secrets, local.secrets_manager_secrets, local.parameter_store_secrets)
}
