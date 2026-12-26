locals {
  # The guardrail name is metadata.name -- the naming basis both engines
  # share so a manifest deploys identically on either. AWS allows 1-50
  # characters of alphanumeric plus - and _ (no spaces or dots).
  guardrail_name = var.metadata.name

  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsBedrockGuardrail"
    "planton.dev/id"   = var.metadata.id
  }

  # Policy families render only when the manifest declares them.
  has_content_policy              = var.spec.content_policy != null
  has_topic_policy                = var.spec.topic_policy != null
  has_word_policy                 = var.spec.word_policy != null
  has_sensitive_information       = var.spec.sensitive_information_policy != null
  has_contextual_grounding_policy = var.spec.contextual_grounding_policy != null
  has_cross_region                = var.spec.cross_region_profile != ""
  # The provider demands the profile ARN; a portable geography id in the
  # spec is composed into the caller's account-scoped ARN at plan time.
  compose_cross_region_arn = local.has_cross_region && !startswith(var.spec.cross_region_profile, "arn:")
  cross_region_identifier  = local.compose_cross_region_arn ? "arn:${data.aws_partition.current[0].partition}:bedrock:${var.spec.region}:${data.aws_caller_identity.current[0].account_id}:guardrail-profile/${var.spec.cross_region_profile}" : var.spec.cross_region_profile

  # Published versions keyed by their stable entry name (the for_each key
  # both engines share; AWS assigns the actual version number).
  versions = { for v in var.spec.versions : v.name => v }
}
