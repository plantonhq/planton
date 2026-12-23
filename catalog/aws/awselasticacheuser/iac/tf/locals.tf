locals {
  # The AWS user id is create-time immutable -- metadata.name is the naming
  # basis both engines share so a manifest deploys identically on either.
  user_id = var.metadata.name

  no_password_required = var.spec.authentication_mode.type == "no-password-required"

  # ElastiCache stores an access string with the Redis defaults written out, and the
  # provider compares the two as plain text, so the string is sent the way AWS
  # stores it. Measured against the live API (2026-12-24):
  #   - "resetchannels" comes before channel patterns, when any are named and
  #     they are not "&*". With no channel pattern, nothing is added.
  #   - "-@all" opens the command rules, unless they already open with "@all".
  # Only the measured shape is completed: a state, key patterns, channel
  # patterns, then command rules. Anything else is sent as written.
  # Twin of storedAccessString in the Pulumi module.
  access_string_parts = try(regex("^(on|off)((?: ~\\S+)+)((?: resetchannels)?)((?: &\\S+)*)((?: [+-]\\S+)+)$", var.spec.access_string), null)
  stored_access_string = local.access_string_parts == null ? var.spec.access_string : join("", [
    local.access_string_parts[0],
    local.access_string_parts[1],
    local.access_string_parts[2] == "" && !contains(["", " &*"], local.access_string_parts[3]) ? " resetchannels" : local.access_string_parts[2],
    local.access_string_parts[3],
    can(regex("^ [+-]@all( |$)", local.access_string_parts[4])) ? "" : " -@all",
    local.access_string_parts[4],
  ])

  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"                     = var.metadata.name
    "planton.ai/resource"      = "true"
    "planton.ai/organization"  = var.metadata.org
    "planton.ai/environment"   = var.metadata.env
    "planton.ai/resource-kind" = "AwsElasticacheUser"
    "planton.ai/resource-id"   = var.metadata.id
  }
}
