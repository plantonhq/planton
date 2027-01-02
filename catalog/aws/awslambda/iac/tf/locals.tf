locals {
  # The function name is metadata.name -- create-time immutable in AWS,
  # and the basis both engines share so a manifest deploys identically
  # on either.
  function_name = var.metadata.name

  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsLambda"
    "planton.dev/id"   = var.metadata.id
  }

  # Zip vs container image decides package_type and which code
  # arguments are sent (CEL guarantees exactly one source is set).
  is_image = var.spec.image_uri != ""

  # A package is the zip the deploy machine staged from its OCI registry
  # before the engine ran (pkg/iac/stagedassets), at the path
  # stagedpath.PackagePath spells: the digest is in the name, so a new
  # package is a new path. It is uploaded directly, or, with
  # package_upload_bucket, to that bucket first (past Lambda's 50 MB
  # direct-upload limit). A destroy stages nothing, so the file's hash
  # is read only when the file is there. Mirrors the Pulumi module's
  # packageCode.
  has_package         = var.spec.package != null
  package_digest_hex  = local.has_package ? trimprefix(var.spec.package.digest, "sha256:") : ""
  package_path        = local.has_package ? "./.planton-assets/package-${local.package_digest_hex}.zip" : null
  package_upload      = local.has_package && coalesce(var.spec.package_upload_bucket, "") != ""
  package_source_hash = local.has_package && fileexists(coalesce(local.package_path, "-")) ? filebase64sha256(local.package_path) : null
  source_code_hash    = var.spec.source_code_hash != "" ? var.spec.source_code_hash : local.package_source_hash

  # Secret variables carry a Secrets Manager ARN, never a value: a
  # secret that already exists by its ARN, or a kept copy of
  # secret_value (secrets.tf). They share Lambda's one variables map
  # with environment (CEL keeps the names apart).
  secret_variables_by_reference = {
    for s in coalesce(var.spec.secrets, []) : s.name => s.value_from_secrets_manager.secret
    if s.value_from_secrets_manager != null
  }
  kept_secret_values = {
    for s in coalesce(var.spec.secrets, []) : s.name => s.secret_value
    if s.value_from_secrets_manager == null
  }
  environment_variables = merge(
    coalesce(var.spec.environment, {}),
    local.secret_variables_by_reference,
    { for name, secret in aws_secretsmanager_secret.kept : name => secret.arn },
  )

  # The log group the function writes to: the custom group from
  # logging_config, or the AWS-default "/aws/lambda/<name>" that Lambda
  # creates on first invocation. Exported so log-consuming resources
  # (subscription filters, dashboards) can compose either way.
  custom_log_group = var.spec.logging_config != null ? var.spec.logging_config.log_group : ""
  log_group_name   = local.custom_log_group != "" && local.custom_log_group != null ? local.custom_log_group : "/aws/lambda/${local.function_name}"

  # Aliases keyed by name so each materializes as its own resource and
  # list edits update in place. CEL enforces name uniqueness.
  aliases = { for a in coalesce(var.spec.aliases, []) : a.name => a }

  # Each alias's additional-version weights (see aws_lambda_alias.this).
  alias_weights = {
    for name, a in local.aliases : name => {
      for version, weight in coalesce(a.routing_additional_version_weights, {}) : version => weight
      if !(coalesce(a.current, false) && version == aws_lambda_function.this.version)
    }
  }

  # A satellite's qualifier: an alias the spec declares is read from its
  # resource, so the satellite waits for the alias to exist (AWS refuses
  # a grant or config on an alias it has not created yet); a version
  # number stays a plain string.
  alias_names = { for name, a in aws_lambda_alias.this : name => a.name }

  # Aliases that also pin provisioned concurrency (pre-warmed
  # execution environments keyed by the alias qualifier).
  provisioned_aliases = {
    for name, a in local.aliases : name => a
    if a.provisioned_concurrent_executions != null
  }

  # Invoke permissions keyed by statement_id (CEL enforces uniqueness).
  invoke_permissions = { for p in coalesce(var.spec.invoke_permissions, []) : p.statement_id => p }

  # Per-qualifier scaling configs keyed by qualifier (CEL enforces
  # uniqueness). Keys like "$LATEST.PUBLISHED" are valid map keys.
  scaling_configs = { for s in coalesce(var.spec.scaling_configs, []) : s.qualifier => s }
}
