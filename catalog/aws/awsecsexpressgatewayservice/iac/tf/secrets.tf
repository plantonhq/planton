# secret_value variables are kept in AWS Secrets Manager, one secret per
# variable named "<service>/<variable>", so the service's configuration
# carries the secret's ARN and never the value. Matches the Pulumi module:
#   - the resource policy lets only the execution role read the secret (the
#     ECS agent fetches it as that role when a task starts), so the author's
#     role needs no edit;
#   - the recovery window is zero: the copy is derived from whoever supplied
#     the value, and a scheduled deletion would reserve the name and fail the
#     next deploy of a service with the same name;
#   - valueFrom pins the version id ("<arn>:::<version-id>"), so a changed
#     value changes the service's configuration and rolls a new deployment.

locals {
  kept_environment = {
    for variable in local.container.environment : variable.name => {
      secret_name = "${local.service_name}/${variable.name}"
      value       = variable.secret_value
    }
    if variable.secret_value != ""
  }

  # In the order the variables were written, as the Pulumi module renders
  # them (a map's own order is its keys').
  # An import brings the secrets in one at a time, so a variable whose secret
  # isn't in the state yet is left out until it is.
  kept_secrets = [
    for variable in local.container.environment : {
      name       = variable.name
      value_from = "${aws_secretsmanager_secret.env[variable.name].arn}:::${aws_secretsmanager_secret_version.env[variable.name].version_id}"
    }
    if variable.secret_value != "" && contains(keys(aws_secretsmanager_secret.env), variable.name) && contains(keys(aws_secretsmanager_secret_version.env), variable.name)
  ]
}

resource "aws_secretsmanager_secret" "env" {
  for_each = local.kept_environment

  name                    = each.value.secret_name
  description             = "Value of ${each.key} for ECS Express service ${local.service_name}"
  recovery_window_in_days = 0
  tags                    = local.aws_tags

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = "ExecutionRoleReadsAtTaskStart"
      Effect    = "Allow"
      Principal = { AWS = var.spec.execution_role }
      Action    = "secretsmanager:GetSecretValue"
      Resource  = "*"
    }]
  })

  lifecycle {
    precondition {
      condition     = can(regex("^[A-Za-z0-9/_+=.@-]{1,512}$", each.value.secret_name))
      error_message = "secret_value variable ${each.key} cannot be stored: Secrets Manager secret ${each.value.secret_name} may hold only letters, digits and /_+=.@- and at most 512 characters -- rename the variable."
    }
  }
}

resource "aws_secretsmanager_secret_version" "env" {
  for_each = local.kept_environment

  secret_id     = aws_secretsmanager_secret.env[each.key].id
  secret_string = each.value.value
}
