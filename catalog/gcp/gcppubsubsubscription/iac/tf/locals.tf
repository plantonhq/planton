locals {
  # Honor the spec contract: an empty project_id falls back to the provider's
  # default project. Passing null (instead of "") lets the google provider
  # resolve its own project from configuration or the GOOGLE_PROJECT /
  # GOOGLE_CLOUD_PROJECT environment chain.
  project_id = var.spec.project_id != "" ? var.spec.project_id : null

  subscription_name = var.spec.subscription_name
  topic             = var.spec.topic

  # push_config.include_topic_in_path: push to the endpoint followed by the
  # topic's full path, which Google's Functions Framework reads a
  # CloudEvent's source from. The topic as written when it is already a full
  # name (what a GcpPubSubTopic reference resolves to), else the topic in the
  # spec's project or the provider's default project.
  push_topic_in_path     = var.spec.push_config != null ? var.spec.push_config.include_topic_in_path : false
  topic_is_full_name     = startswith(var.spec.topic, "projects/")
  needs_default_project  = local.push_topic_in_path && !local.topic_is_full_name && var.spec.project_id == ""
  push_topic_project     = var.spec.project_id != "" ? var.spec.project_id : (local.needs_default_project ? data.google_client_config.this[0].project : "")
  push_topic_path        = local.topic_is_full_name ? var.spec.topic : "projects/${local.push_topic_project}/topics/${var.spec.topic}"
  push_endpoint_resolved = var.spec.push_config != null ? var.spec.push_config.push_endpoint : ""
  push_endpoint = (
    local.push_topic_in_path
    ? "${trimsuffix(local.push_endpoint_resolved, "/")}/${local.push_topic_path}"
    : local.push_endpoint_resolved
  )

  ack_deadline_seconds       = var.spec.ack_deadline_seconds > 0 ? var.spec.ack_deadline_seconds : null
  message_retention_duration = var.spec.message_retention_duration != "" ? var.spec.message_retention_duration : null
  filter                     = var.spec.filter != "" ? var.spec.filter : null

  base_labels = {
    "planton_dev_name" = var.spec.subscription_name
    "planton_dev_kind" = "gcppubsubsubscription"
  }

  org_label = (
    var.metadata.org != null && var.metadata.org != ""
  ) ? { "planton_dev_org" = var.metadata.org } : {}

  env_label = (
    var.metadata.env != null && var.metadata.env != ""
  ) ? { "planton_dev_env" = var.metadata.env } : {}

  id_label = (
    var.metadata.id != null && var.metadata.id != ""
  ) ? { "planton_dev_id" = var.metadata.id } : {}

  # User labels first so platform attribution labels win on key conflicts —
  # identical merge order to the Pulumi module.
  final_labels = merge(
    var.spec.labels,
    local.base_labels,
    local.org_label,
    local.env_label,
    local.id_label,
  )
}
