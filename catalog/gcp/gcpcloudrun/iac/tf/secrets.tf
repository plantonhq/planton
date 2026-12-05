# Secret values the environment carries (env[].secret_value) are kept in
# Secret Manager, one secret per variable, so the revision references a
# secret the service owns and never holds the value. The naming, placement,
# and grant rules match the Pulumi module's shared envsecrets helper:
#   - id "run_<region>_<service>_<container>_<variable>" ('.' becomes '-',
#     an unnamed container is "c<index>");
#   - replicated only where the service serves (every multi-region region,
#     else its one region);
#   - secretAccessor on that secret alone for the runtime identity (the
#     spec's service_account, else the project's Compute Engine default).
# The variable reads the exact version, so a new value stamps a new revision.

locals {
  env_secret_regions = (
    var.spec.region == "global" && var.spec.multi_region_settings != null
  ) ? var.spec.multi_region_settings.regions : [var.spec.region]

  # Keyed "<container index>/<variable>" -- the address the env block below
  # looks each variable up by.
  env_secrets = merge([
    for container_index, container in var.spec.containers : {
      for env in container.env : "${container_index}/${env.name}" => {
        secret_id = join("_", [
          "run",
          var.spec.region,
          local.service_name,
          container.name != "" ? container.name : "c${container_index}",
          replace(env.name, ".", "-"),
        ])
        value = env.secret_value
      } if env.secret_value != ""
    }
  ]...)

  env_secret_ids = [for key, secret in local.env_secrets : secret.secret_id]

  # The Secret Manager secrets the author owns that a variable reads by name
  # (value_from_secret) and asked the module to grant
  # (grant_runtime_access): one binding per secret, however many variables
  # read it, so removing one variable never takes another's access away. A
  # short name lives in the service's project; a full name may live in another.
  # The Pulumi module's envsecrets.Reads applies the same rule.
  env_secret_reads = {
    for secret in distinct(flatten([
      for container in var.spec.containers : [
        for env in container.env : env.value_from_secret.secret
        if env.value_from_secret != null && env.value_from_secret.grant_runtime_access
      ]
    ])) :
    secret => {
      project   = can(regex("^projects/[^/]+/secrets/[^/]+$", secret)) ? split("/", secret)[1] : local.project_id
      secret_id = can(regex("^projects/[^/]+/secrets/[^/]+$", secret)) ? split("/", secret)[3] : secret
    }
  }

  env_secret_member = local.service_account != null ? "serviceAccount:${local.service_account}" : (
    length(data.google_project.env_secrets) > 0
    ? "serviceAccount:${data.google_project.env_secrets[0].number}-compute@developer.gserviceaccount.com"
    : null
  )
}

# The project number names the Compute Engine default service account, the
# identity Cloud Run runs as when the spec names none.
data "google_project" "env_secrets" {
  count      = length(local.env_secrets) + length(local.env_secret_reads) > 0 && local.service_account == null ? 1 : 0
  project_id = local.project_id
}

resource "google_project_service" "secretmanager_api" {
  count   = length(local.env_secrets) > 0 ? 1 : 0
  project = local.project_id
  service = "secretmanager.googleapis.com"

  disable_on_destroy = false
}

resource "google_secret_manager_secret" "env" {
  for_each = local.env_secrets

  project   = local.project_id
  secret_id = each.value.secret_id
  labels    = local.final_labels

  replication {
    user_managed {
      dynamic "replicas" {
        for_each = local.env_secret_regions
        content {
          location = replicas.value
        }
      }
    }
  }

  lifecycle {
    precondition {
      condition     = length(distinct(local.env_secret_ids)) == length(local.env_secret_ids)
      error_message = "Two variables in one container would be stored as the same Secret Manager secret (a '.' in a name becomes '-'): ${join(", ", local.env_secret_ids)} -- rename one of them."
    }
    precondition {
      condition     = length(each.value.secret_id) <= 255
      error_message = "The Secret Manager id ${each.value.secret_id} is over the 255 characters Secret Manager allows -- shorten the variable or container name."
    }
  }

  depends_on = [google_project_service.secretmanager_api]
}

resource "google_secret_manager_secret_version" "env" {
  for_each = local.env_secrets

  secret      = google_secret_manager_secret.env[each.key].id
  secret_data = each.value.value

  # A new value creates its version before the old one goes, so the running
  # revision keeps a readable version until the new revision exists.
  lifecycle {
    create_before_destroy = true
  }
}

resource "google_secret_manager_secret_iam_member" "env" {
  for_each = local.env_secrets

  project   = google_secret_manager_secret.env[each.key].project
  secret_id = google_secret_manager_secret.env[each.key].secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = local.env_secret_member
}

# Read access, for the runtime identity, to each secret the author owns that a
# variable reads by name with grant_runtime_access set. One member on that
# secret's own IAM policy; removed when the service is destroyed.
resource "google_secret_manager_secret_iam_member" "env_read" {
  for_each = local.env_secret_reads

  project   = each.value.project
  secret_id = each.value.secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = local.env_secret_member
}
