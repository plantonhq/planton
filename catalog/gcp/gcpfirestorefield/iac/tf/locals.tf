locals {
  # Honor the spec contract: an empty project_id falls back to the provider's
  # default project. Passing null (instead of "") lets the google provider
  # resolve its own project from configuration or the GOOGLE_PROJECT /
  # GOOGLE_CLOUD_PROJECT environment chain.
  project_id = var.spec.project_id != "" ? var.spec.project_id : null

  # Empty database falls back to the project's "(default)" database -- the
  # provider's own default, spelled out so the plan shows it.
  database = var.spec.database != "" ? var.spec.database : "(default)"

  # TTL is on when ttl_config is declared and not switched off. An unset
  # enabled means on: the spec defaults it to true, and a variable file
  # built straight from a manifest carries it as null.
  ttl_enabled = var.spec.ttl_config != null ? try(var.spec.ttl_config.enabled, null) != false : false
}
