# The Lambda function itself. Create-time immutable in AWS: the
# function name and the package type (zip vs container image).
# Everything else -- code, memory, timeout, VPC attachment, layers,
# logging -- edits in place (code changes roll the function without
# replacing it).
resource "aws_lambda_function" "this" {
  function_name = local.function_name
  role          = var.spec.role_arn
  description   = var.spec.description != "" ? var.spec.description : null
  tags          = local.aws_tags

  # Zip vs container image is a create-time fork (CEL guarantees
  # exactly one source): package_type cannot change on a live function.
  package_type = local.is_image ? "Image" : "Zip"

  image_uri         = local.is_image ? var.spec.image_uri : null
  filename          = local.has_package && !local.package_upload ? local.package_path : null
  s3_bucket         = local.package_upload ? aws_s3_object.package[0].bucket : (var.spec.s3 != null ? var.spec.s3.bucket : null)
  s3_key            = local.package_upload ? aws_s3_object.package[0].key : (var.spec.s3 != null ? var.spec.s3.key : null)
  s3_object_version = var.spec.s3 == null ? null : (var.spec.s3.object_version != "" ? var.spec.s3.object_version : null)

  # The hash is what makes code rolls declarative: a new value rolls
  # the function even when the S3 key is rewritten in place; an
  # unchanged value is a no-op. A staged package's hash is its file's
  # own, unless the spec names one.
  source_code_hash = local.source_code_hash

  # The deploy-side digest (what GetFunction reports) -- detects and
  # rolls out-of-band code changes when only the deployed artifact's
  # digest is known.
  code_sha256 = var.spec.code_sha256 != "" ? var.spec.code_sha256 : null

  # BYOK for the deployment package itself -- distinct from
  # kms_key_arn, which encrypts environment variables.
  source_kms_key_arn = var.spec.source_kms_key_arn != "" ? var.spec.source_kms_key_arn : null

  # Runtime/handler drive zip execution; images carry their own (CEL
  # keeps them empty in image mode).
  runtime = var.spec.runtime != "" ? var.spec.runtime : null
  handler = var.spec.handler != "" ? var.spec.handler : null

  # The provider models architecture as a single-element list. Empty
  # keeps the AWS default (x86_64).
  architectures = var.spec.architecture != "" ? [var.spec.architecture] : null

  # 0 keeps the AWS defaults (128 MB / 3 s) -- the provider then sends
  # its own defaults, which match.
  memory_size = var.spec.memory_size_mb != 0 ? var.spec.memory_size_mb : null
  timeout     = var.spec.timeout_seconds != 0 ? var.spec.timeout_seconds : null

  # null in the spec means "draw from the unreserved account pool",
  # which the provider expresses as -1; 0 is the explicit kill switch.
  reserved_concurrent_executions = var.spec.reserved_concurrent_executions != null ? var.spec.reserved_concurrent_executions : -1

  publish = var.spec.publish

  # Maintain the $LATEST.PUBLISHED head pointer (the qualifier
  # scaling configs and qualified invocations pin without naming
  # version numbers).
  publish_to = var.spec.publish_to != "" ? var.spec.publish_to : null

  kms_key_arn = var.spec.kms_key_arn != "" ? var.spec.kms_key_arn : null

  code_signing_config_arn = var.spec.code_signing_config_arn != "" ? var.spec.code_signing_config_arn : null

  layers = length(coalesce(var.spec.layer_arns, [])) > 0 ? var.spec.layer_arns : null

  dynamic "ephemeral_storage" {
    for_each = var.spec.ephemeral_storage_mb != 0 ? [1] : []
    content {
      size = var.spec.ephemeral_storage_mb
    }
  }

  # Plain variables and the secret variables (each a Secrets Manager
  # ARN) share Lambda's one variables map.
  dynamic "environment" {
    for_each = length(coalesce(var.spec.environment, {})) + length(coalesce(var.spec.secrets, [])) > 0 ? [1] : []
    content {
      variables = local.environment_variables
    }
  }

  # VPC attachment travels as a set (CEL): subnets + security groups
  # together, IPv6 egress only on top of them.
  dynamic "vpc_config" {
    for_each = length(coalesce(var.spec.subnet_ids, [])) > 0 ? [1] : []
    content {
      subnet_ids                  = var.spec.subnet_ids
      security_group_ids          = var.spec.security_group_ids
      ipv6_allowed_for_dual_stack = var.spec.ipv6_allowed_for_dual_stack
    }
  }

  dynamic "dead_letter_config" {
    for_each = var.spec.dead_letter_target_arn != "" ? [1] : []
    content {
      target_arn = var.spec.dead_letter_target_arn
    }
  }

  dynamic "tracing_config" {
    for_each = var.spec.tracing_mode != "" ? [1] : []
    content {
      mode = var.spec.tracing_mode
    }
  }

  # EFS mounts require the VPC attachment to reach the file system's
  # mount targets (CEL enforces the coupling).
  dynamic "file_system_config" {
    for_each = var.spec.file_system_config != null ? [1] : []
    content {
      arn              = var.spec.file_system_config.access_point_arn
      local_mount_path = var.spec.file_system_config.local_mount_path
    }
  }

  dynamic "image_config" {
    for_each = var.spec.image_config != null ? [1] : []
    content {
      entry_point       = length(coalesce(var.spec.image_config.entry_point, [])) > 0 ? var.spec.image_config.entry_point : null
      command           = length(coalesce(var.spec.image_config.command, [])) > 0 ? var.spec.image_config.command : null
      working_directory = var.spec.image_config.working_directory != "" ? var.spec.image_config.working_directory : null
    }
  }

  # SnapStart snapshots published versions only (CEL couples it to
  # publish) -- "None" is the provider's off state, so the block is
  # only rendered when enabled.
  dynamic "snap_start" {
    for_each = var.spec.snap_start ? [1] : []
    content {
      apply_on = "PublishedVersions"
    }
  }

  dynamic "logging_config" {
    for_each = var.spec.logging_config != null ? [1] : []
    content {
      # The provider requires log_format whenever the block is present;
      # "Text" is the AWS default.
      log_format            = var.spec.logging_config.log_format != "" ? var.spec.logging_config.log_format : "Text"
      application_log_level = var.spec.logging_config.application_log_level != "" ? var.spec.logging_config.application_log_level : null
      system_log_level      = var.spec.logging_config.system_log_level != "" ? var.spec.logging_config.system_log_level : null
      log_group             = var.spec.logging_config.log_group != "" ? var.spec.logging_config.log_group : null
    }
  }

  # Lambda Managed Instances: run on a dedicated capacity provider
  # instead of the on-demand fleet. The provider double-nests the
  # config under a required single-entry wrapper; the spec flattens it.
  dynamic "capacity_provider_config" {
    for_each = var.spec.managed_instances != null ? [1] : []
    content {
      lambda_managed_instances_capacity_provider_config {
        capacity_provider_arn                     = var.spec.managed_instances.capacity_provider_arn
        execution_environment_memory_gib_per_vcpu = var.spec.managed_instances.memory_gib_per_vcpu != 0 ? var.spec.managed_instances.memory_gib_per_vcpu : null
        per_execution_environment_max_concurrency = var.spec.managed_instances.max_concurrency_per_environment != 0 ? var.spec.managed_instances.max_concurrency_per_environment : null
      }
    }
  }

  # Durable execution. ADDING or REMOVING this block replaces the
  # function (provider ForceNew on the block); the values inside
  # update in place.
  dynamic "durable_config" {
    for_each = var.spec.durable_config != null ? [1] : []
    content {
      execution_timeout = var.spec.durable_config.execution_timeout_seconds
      retention_period  = var.spec.durable_config.retention_period_days != 0 ? var.spec.durable_config.retention_period_days : null
    }
  }

  # Per-tenant execution-environment isolation. Create-time immutable:
  # changing it replaces the function.
  dynamic "tenancy_config" {
    for_each = var.spec.tenant_isolation_mode != "" ? [1] : []
    content {
      tenant_isolation_mode = var.spec.tenant_isolation_mode
    }
  }
}

# The package, uploaded to package_upload_bucket before the function
# reads it from S3, keyed <function-name>/<digest>.zip so a new package
# is a new object.
resource "aws_s3_object" "package" {
  count = local.package_upload ? 1 : 0

  bucket      = var.spec.package_upload_bucket
  key         = "${local.function_name}/${local.package_digest_hex}.zip"
  source      = local.package_path
  source_hash = local.package_source_hash
  tags        = local.aws_tags
}
