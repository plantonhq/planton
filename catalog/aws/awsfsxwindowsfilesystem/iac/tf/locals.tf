locals {
  # FSx file systems have no cloud name argument — the console name is the
  # Name tag. metadata.name is the same basis the Pulumi module pins, keeping
  # the two engines' physical identity converged.
  resource_name = var.metadata.name

  # Resource-identity tags match the Pulumi module key-for-key (the canonical
  # six-key identity map -- user labels never merge into cloud tags).
  aws_tags = {
    "Name"             = local.resource_name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsFsxWindowsFileSystem"
    "planton.dev/id"   = var.metadata.id
  }

  # Empty strings become null so unset stays indistinguishable from the AWS
  # defaults; empty-string arguments would otherwise fail provider validation
  # (ARN/format checks) or create phantom diffs.
  kms_key_id          = var.spec.kms_key_id != "" ? var.spec.kms_key_id : null
  backup_id           = var.spec.backup_id != "" ? var.spec.backup_id : null
  active_directory_id = var.spec.active_directory_id != "" ? var.spec.active_directory_id : null
  preferred_subnet_id = var.spec.preferred_subnet_id != "" ? var.spec.preferred_subnet_id : null

  daily_automatic_backup_start_time = var.spec.daily_automatic_backup_start_time != "" ? var.spec.daily_automatic_backup_start_time : null
  weekly_maintenance_start_time     = var.spec.weekly_maintenance_start_time != "" ? var.spec.weekly_maintenance_start_time : null

  # Empty security_group_ids means "let AWS attach the VPC default SG" —
  # pass null so the provider omits the argument entirely (it is ForceNew;
  # an empty set and an omitted argument are different plans).
  security_group_ids = length(var.spec.security_group_ids) > 0 ? var.spec.security_group_ids : null
  aliases            = length(var.spec.aliases) > 0 ? var.spec.aliases : null

  # final_backup_tags only matter when a final backup is actually taken.
  final_backup_tags = length(var.spec.final_backup_tags) > 0 ? var.spec.final_backup_tags : null
}
