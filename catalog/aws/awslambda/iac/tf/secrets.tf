# Secret variables carry a Secrets Manager ARN, never a value: Lambda has
# no way to put a secret's value in a variable without showing it in the
# function's configuration, so the function reads the value at runtime,
# as its execution role.
#
# A secret_value is kept in a secret of the module's own, named
# "<function>/<variable>", whose resource policy lets only the execution
# role read it (so the author's role needs no edit). Its recovery window
# is zero: the copy is derived -- whoever supplied the value holds it --
# and a scheduled deletion would reserve the name, so recreating a
# function of the same name would fail. A changed value stores a new
# version under the same ARN, which the function reads on its next
# fetch; the variable, and so the function's configuration, is
# unchanged. A value_from_secrets_manager secret already exists; the
# variable carries its ARN, and the module grants nothing. The Pulumi
# module's secrets.go makes the same choices.
resource "aws_secretsmanager_secret" "kept" {
  for_each = local.kept_secret_values

  name                    = "${local.function_name}/${each.key}"
  description             = "Value of ${each.key} for Lambda function ${local.function_name}"
  recovery_window_in_days = 0
  tags                    = local.aws_tags
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = "ExecutionRoleReads"
      Effect    = "Allow"
      Principal = { AWS = var.spec.role_arn }
      Action    = "secretsmanager:GetSecretValue"
      Resource  = "*"
    }]
  })
}

resource "aws_secretsmanager_secret_version" "kept" {
  for_each = local.kept_secret_values

  secret_id     = aws_secretsmanager_secret.kept[each.key].id
  secret_string = each.value
}
