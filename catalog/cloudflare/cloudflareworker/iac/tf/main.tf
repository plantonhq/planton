# Fetch the pre-built worker bundle from R2 when spec.r2_bundle is set. Its bytes
# reach the version's main module still base64-encoded.
#
# download_body returns the object's bytes as body_base64 whatever its Content-Type.
# The plain body attribute is filled only for a short list of "readable" types, which
# excludes application/javascript -- the type many upload tools give a .js file -- so a
# bundle read through it can come back empty. The postcondition refuses an empty
# bundle here, naming the object, instead of letting Cloudflare receive a Worker with
# no code.
data "aws_s3_object" "bundle" {
  count         = local.use_bundle ? 1 : 0
  provider      = aws.r2
  bucket        = var.spec.r2_bundle.bucket
  key           = var.spec.r2_bundle.path
  download_body = true

  lifecycle {
    postcondition {
      condition     = try(self.body_base64, "") != ""
      error_message = "The Worker bundle r2://${var.spec.r2_bundle.bucket}/${var.spec.r2_bundle.path} is empty. Upload the built script to that key, or point spec.r2_bundle.path at the object that holds it."
    }
  }
}

# Fetch each extra module that spec.files reads from R2, as raw bytes
# (body_base64) whatever its Content-Type, exactly as the bundle is read. The
# postcondition refuses an empty object, naming it and its part.
data "aws_s3_object" "files" {
  for_each      = local.r2_files
  provider      = aws.r2
  bucket        = each.value.bucket
  key           = each.value.path
  download_body = true

  lifecycle {
    postcondition {
      condition     = try(self.body_base64, "") != ""
      error_message = "The Worker module \"${each.key}\", r2://${each.value.bucket}/${each.value.path}, is empty. Upload its content to that key, or point spec.files[\"${each.key}\"].r2.path at the object that holds it."
    }
  }
}

# The account's Workers, read on every plan to find one already named
# spec.worker_name. A Worker is named uniquely in its account, so an apply whose
# Worker already exists (uploaded with wrangler, in the dashboard, or by another
# tool) adopts it instead of failing to create a second one. Cloudflare lists up
# to 1000 Workers per read, the provider's default page.
data "cloudflare_workers" "account" {
  account_id = var.spec.account_id
}

# The adoption: a Worker of this name that is not yet in the state is imported
# as cloudflare_worker.main on the apply that first meets it, and the apply then
# writes the manifest's settings onto it. Once the Worker is in the state the
# import is skipped, so a Worker this module created, or one a failed apply
# already adopted, is never imported again.
import {
  for_each = local.adopted_worker_ids
  to       = cloudflare_worker.main
  id       = "${var.spec.account_id}/${each.value}"
}

# The Worker: the settings that belong to the Worker rather than to one version
# of its code (its name, workers.dev exposure, logs, tags, tail consumers and
# the settings new Previews start from). Changing them uploads nothing.
resource "cloudflare_worker" "main" {
  account_id = var.spec.account_id
  name       = local.script_name

  logpush       = var.spec.logpush
  observability = local.observability
  # workers.dev has one home: the Worker's subdomain block, written on every
  # apply so a value set in the dashboard is reset to the manifest's.
  subdomain = {
    enabled          = local.workers_dev_enabled
    previews_enabled = try(var.spec.workers_dev.previews_enabled, false)
  }
  tags                 = length(try(var.spec.tags, [])) > 0 ? var.spec.tags : null
  tail_consumers       = length(local.tail_consumers) > 0 ? local.tail_consumers : null
  previews_base_config = local.previews_base_config

  # A setting of the delete, never stored on the Worker: sent only when the
  # manifest sets it.
  force = var.spec.force

  lifecycle {
    # force is fixed when the Worker is created. Cloudflare never stores it,
    # and the provider cannot apply a change to it alone: its update of a
    # force-only change writes the Worker and fails with "Provider produced
    # inconsistent result after apply" on updated_on (cloudflare 5.30.0). An
    # adopted Worker keeps it unset, so its destroy keeps Cloudflare's refusal.
    ignore_changes = [force]
  }
}

# The version: an immutable snapshot of the code, bindings and runtime
# settings. Any change to them replaces this resource, which uploads a new
# version; the provider never deletes a version, so the old one stays at
# Cloudflare for a rollback. deploy is never set: it would deploy every upload
# at 100%, and the deployment below decides what serves. Every empty list is
# sent as null, never [], so an unchanged Worker plans no new version.
resource "cloudflare_worker_version" "main" {
  account_id = var.spec.account_id
  worker_id  = cloudflare_worker.main.id

  main_module = local.main_module
  modules     = length(local.modules) > 0 ? local.modules : null

  compatibility_date  = local.compatibility_date
  compatibility_flags = length(var.spec.compatibility_flags) > 0 ? var.spec.compatibility_flags : null

  bindings = length(local.bindings) > 0 ? local.bindings : null

  # Workers Static Assets (built site directory served from the edge).
  assets = local.assets

  migrations           = local.migrations
  placement            = local.placement
  limits               = local.limits
  cache_options        = local.cache_options
  exports              = local.exports
  package_dependencies = local.package_dependencies
  annotations          = local.annotations
  containers           = length(try(var.spec.containers, [])) > 0 ? [for c in var.spec.containers : { class_name = c.class_name }] : null
}

# The deployment: which versions serve and their shares. Every argument
# replaces it, so a new deployment is created exactly when the declared
# deployment or the uploaded version changes; an apply that changes neither
# makes no call, and a split made in the dashboard or with wrangler stays.
# The provider never deletes a deployment (they are history at Cloudflare).
resource "cloudflare_workers_deployment" "main" {
  account_id  = var.spec.account_id
  script_name = cloudflare_worker.main.name
  strategy    = local.deployment_strategy

  # "current" is the version this apply uploaded.
  versions = [for v in local.deployment_versions : {
    version_id = v.current ? cloudflare_worker_version.main.id : v.version_id
    percentage = v.percentage
  }]

  annotations          = local.deployment_annotations
  code_update_strategy = local.code_update_strategy
  force                = try(var.spec.deployment.force, null)

  lifecycle {
    # force and code_update_strategy are sent when a deployment is created and
    # never read back. They apply to the deployment an apply creates; on their
    # own they must not replace the serving deployment (nor plan one after an
    # import). A changed strategy takes effect with the next deployment.
    ignore_changes = [force, code_update_strategy]
  }
}

# Managed custom domains routed directly to the Worker. Each waits for the
# deployment, so it never points at a Worker with nothing deployed.
# environment is deprecated on workers_custom_domain and is omitted — Cloudflare
# defaults the hostname to the production environment.
resource "cloudflare_workers_custom_domain" "main" {
  for_each = local.custom_domains_map

  account_id = var.spec.account_id
  hostname   = each.value.hostname
  service    = cloudflare_worker.main.name
  # Zone is optional — Cloudflare infers it from the hostname when omitted.
  zone_id = each.value.zone_id != "" ? each.value.zone_id : null
  # Unset toggles keep Cloudflare's defaults (hostname routed, previews off);
  # a set one is sent as written, and a change replaces the domain.
  enabled          = each.value.enabled
  previews_enabled = each.value.previews_enabled

  depends_on = [cloudflare_workers_deployment.main]
}

# Pattern-based routes mapping zone requests to the Worker, created after the
# deployment.
resource "cloudflare_workers_route" "main" {
  for_each = local.routes_map

  zone_id = each.value.zone_id
  pattern = each.value.pattern
  script  = cloudflare_worker.main.name

  depends_on = [cloudflare_workers_deployment.main]
}

# Cron-triggered invocations of the Worker's scheduled handler, created after
# the deployment.
resource "cloudflare_workers_cron_trigger" "main" {
  count = length(var.spec.schedules) > 0 ? 1 : 0

  account_id  = var.spec.account_id
  script_name = cloudflare_worker.main.name
  schedules   = [for s in var.spec.schedules : { cron = s }]

  depends_on = [cloudflare_workers_deployment.main]
}
