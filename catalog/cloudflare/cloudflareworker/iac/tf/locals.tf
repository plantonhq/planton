locals {
  script_name = var.spec.worker_name

  # The id of a Worker already named script_name in the account (at most one:
  # names are unique per account), which the apply adopts. Empty when none
  # exists.
  adopted_worker_ids = toset([for w in data.cloudflare_workers.account.result : w.id if w.name == local.script_name])

  # Script source: inline content (base64-encoded here), else the R2 bundle's
  # bytes, which the storage read already returns base64-encoded. A worker may
  # instead be a pure static site (assets only, no script): it then has no
  # main module.
  use_bundle            = var.spec.r2_bundle != null
  has_script            = var.spec.content != "" || local.use_bundle
  script_content_base64 = local.has_script ? (var.spec.content != "" ? base64encode(var.spec.content) : data.aws_s3_object.bundle[0].body_base64) : null

  # The script is the module named main_module (index.js when unset). Its
  # content type defaults to an ES module; content_type marks service-worker
  # syntax or Python.
  main_module         = local.has_script ? (var.spec.main_module != "" ? var.spec.main_module : "index.js") : null
  main_module_content = try(var.spec.content_type, "") != "" ? var.spec.content_type : "application/javascript+module"

  # Extra modules (spec.files). The modules read from R2 are fetched by
  # data.aws_s3_object.files; every module's bytes reach the provider still
  # base64-encoded, never decoded to text, so a binary module such as Wasm is
  # uploaded intact.
  r2_files = { for name, f in var.spec.files : name => f.r2 if f.r2 != null }

  # Every module of the version: the script, the extra modules, and the
  # assets' _headers and _redirects rules, which Cloudflare takes as text/plain
  # modules of those names.
  modules = concat(
    local.has_script ? [{ name = local.main_module, content_type = local.main_module_content, content_base64 = local.script_content_base64 }] : [],
    [for name, f in var.spec.files : {
      name           = name
      content_type   = f.content_type
      content_base64 = f.r2 != null ? data.aws_s3_object.files[name].body_base64 : f.content_base64
    }],
    try(var.spec.assets.config.headers, "") != "" ? [{ name = "_headers", content_type = "text/plain", content_base64 = base64encode(var.spec.assets.config.headers) }] : [],
    try(var.spec.assets.config.redirects, "") != "" ? [{ name = "_redirects", content_type = "text/plain", content_base64 = base64encode(var.spec.assets.config.redirects) }] : [],
  )

  # The storage provider signs with the connection's R2 pair whenever the module
  # reads anything from R2: the script bundle or an extra part.
  use_r2 = local.use_bundle || length(local.r2_files) > 0

  # The R2 S3-compatible endpoint the R2 reads sign against: the connection's
  # override when it carries one, else the endpoint of the Worker's own account.
  r2_endpoint = coalesce(var.r2_endpoint, "https://${var.spec.account_id}.r2.cloudflarestorage.com")

  # The compatibility date defaults to the spec's recommended date when unset
  # (the Pulumi module defaults to the same one). It is fixed, never today: a
  # date that moves with the clock would plan a change on every run of an
  # unchanged Worker.
  compatibility_date = var.spec.compatibility_date != "" ? var.spec.compatibility_date : "2025-01-15"

  # Every flattened binding object carries the same attribute set (unused ones
  # null) so the provider's bindings list has a single, uniform object type.
  # Nested objects (outbound, simple) stay null on types that don't use them.
  null_attrs = {
    namespace_id                  = null
    bucket_name                   = null
    jurisdiction                  = null
    id                            = null
    text                          = null
    service                       = null
    environment                   = null
    entrypoint                    = null
    queue_name                    = null
    class_name                    = null
    script_name                   = null
    dataset                       = null
    index_name                    = null
    namespace                     = null
    outbound                      = null
    certificate_id                = null
    json                          = null
    pipeline                      = null
    simple                        = null
    secret_name                   = null
    store_id                      = null
    algorithm                     = null
    format                        = null
    usages                        = null
    key_base64                    = null
    key_jwk                       = null
    workflow_name                 = null
    part                          = null
    old_name                      = null
    version_id                    = null
    allowed_destination_addresses = null
    allowed_sender_addresses      = null
    destination_address           = null
    dispatch_namespace            = null
    service_id                    = null
    network_id                    = null
    tunnel_id                     = null
    instance_name                 = null
    database_id                   = null
    app_id                        = null
    stream                        = null
    identity                      = null
  }

  bindings = concat(
    [for k, v in var.spec.vars : merge(local.null_attrs, { name = k, type = "plain_text", text = v })],
    [for b in var.spec.secrets : merge(local.null_attrs, { name = b.name, type = "secret_text", text = b.value })],
    [for b in var.spec.kv_namespaces : merge(local.null_attrs, { name = b.name, type = "kv_namespace", namespace_id = b.namespace_id })],
    [for b in var.spec.r2_buckets : merge(local.null_attrs, { name = b.name, type = "r2_bucket", bucket_name = b.bucket_name, jurisdiction = b.jurisdiction != "" ? b.jurisdiction : null })],
    [for b in var.spec.d1_databases : merge(local.null_attrs, { name = b.name, type = "d1", id = b.database_id })],
    [for b in var.spec.hyperdrive_configs : merge(local.null_attrs, { name = b.name, type = "hyperdrive", id = b.config_id })],
    [for b in var.spec.services : merge(local.null_attrs, { name = b.name, type = "service", service = b.service, environment = b.environment != "" ? b.environment : null, entrypoint = b.entrypoint != "" ? b.entrypoint : null })],
    [for b in var.spec.queues : merge(local.null_attrs, { name = b.name, type = "queue", queue_name = b.queue_name })],
    [for b in var.spec.durable_objects : merge(local.null_attrs, { name = b.name, type = "durable_object_namespace", class_name = b.class_name, script_name = try(b.script_name, "") != "" ? b.script_name : null, environment = try(b.environment, "") != "" ? b.environment : null, namespace_id = try(b.namespace_id, "") != "" ? b.namespace_id : null, dispatch_namespace = try(b.dispatch_namespace, "") != "" ? b.dispatch_namespace : null, })],
    [for b in var.spec.analytics_engine_datasets : merge(local.null_attrs, { name = b.name, type = "analytics_engine", dataset = b.dataset })],
    [for b in var.spec.vectorize_indexes : merge(local.null_attrs, { name = b.name, type = "vectorize", index_name = b.index_name })],
    [for b in var.spec.ai : merge(local.null_attrs, { name = b.name, type = "ai" })],
    [for b in var.spec.version_metadata : merge(local.null_attrs, { name = b.name, type = "version_metadata" })],
    [for b in try(var.spec.mtls_certificates, []) : merge(local.null_attrs, { name = b.name, type = "mtls_certificate", certificate_id = b.certificate_id })],
    [for b in try(var.spec.dispatch_namespaces, []) : merge(local.null_attrs, { name = b.name, type = "dispatch_namespace", namespace = b.namespace, outbound = try(b.outbound, null) != null ? { params = length(try(b.outbound.params, [])) > 0 ? [for p in b.outbound.params : { name = p }] : null, worker = try(b.outbound.worker, null) != null ? { service = try(b.outbound.worker.service, "") != "" ? b.outbound.worker.service : null, environment = try(b.outbound.worker.environment, "") != "" ? b.outbound.worker.environment : null, entrypoint = try(b.outbound.worker.entrypoint, "") != "" ? b.outbound.worker.entrypoint : null } : null } : null })],
    [for b in try(var.spec.rate_limits, []) : merge(local.null_attrs, { name = b.name, type = "ratelimit", namespace_id = b.namespace, simple = { limit = b.simple.limit, period = b.simple.period, mitigation_timeout = try(b.simple.mitigation_timeout, 0) > 0 ? b.simple.mitigation_timeout : null } })],
    [for b in try(var.spec.send_email, []) : merge(local.null_attrs, { name = b.name, type = "send_email", destination_address = try(b.destination_address, "") != "" ? b.destination_address : null, allowed_destination_addresses = length(try(b.allowed_destination_addresses, [])) > 0 ? b.allowed_destination_addresses : null, allowed_sender_addresses = length(try(b.allowed_sender_addresses, [])) > 0 ? b.allowed_sender_addresses : null })],
    [for b in try(var.spec.secrets_store_secrets, []) : merge(local.null_attrs, { name = b.name, type = "secrets_store_secret", store_id = b.store_id, secret_name = b.secret_name })],
    [for b in try(var.spec.secret_keys, []) : merge(local.null_attrs, { name = b.name, type = "secret_key", algorithm = b.algorithm, format = b.format, usages = length(try(b.usages, [])) > 0 ? b.usages : null, key_base64 = try(b.key_base64, "") != "" ? b.key_base64 : null, key_jwk = try(b.key_jwk, "") != "" ? b.key_jwk : null })],
    [for b in try(var.spec.workflows, []) : merge(local.null_attrs, { name = b.name, type = "workflow", workflow_name = b.workflow_name, class_name = try(b.class_name, "") != "" ? b.class_name : null, script_name = try(b.script_name, "") != "" ? b.script_name : null })],
    [for b in try(var.spec.pipelines, []) : merge(local.null_attrs, { name = b.name, type = "pipelines", pipeline = b.pipeline })],
    [for b in try(var.spec.json_bindings, []) : merge(local.null_attrs, { name = b.name, type = "json", json = b.json })],
    [for b in try(var.spec.inherit_bindings, []) : merge(local.null_attrs, { name = b.name, type = "inherit", old_name = try(b.old_name, "") != "" ? b.old_name : null, version_id = try(b.version_id, "") != "" ? b.version_id : null })],
    [for b in try(var.spec.data_blobs, []) : merge(local.null_attrs, { name = b.name, type = "data_blob", part = b.part })],
    [for b in try(var.spec.text_blobs, []) : merge(local.null_attrs, { name = b.name, type = "text_blob", part = b.part })],
    [for b in try(var.spec.browsers, []) : merge(local.null_attrs, { name = b.name, type = "browser" })],
    [for b in try(var.spec.ai_search, []) : merge(local.null_attrs, { name = b.name, type = "ai_search", instance_name = b.instance_name, namespace = try(b.namespace, "") != "" ? b.namespace : null })],
    [for b in try(var.spec.ai_search_namespaces, []) : merge(local.null_attrs, { name = b.name, type = "ai_search_namespace", namespace = b.namespace })],
    [for b in try(var.spec.images, []) : merge(local.null_attrs, { name = b.name, type = "images" })],
    [for b in try(var.spec.media, []) : merge(local.null_attrs, { name = b.name, type = "media" })],
    [for b in try(var.spec.wasm_modules, []) : merge(local.null_attrs, { name = b.name, type = "wasm_module", part = b.part })],
    [for b in try(var.spec.vpc_services, []) : merge(local.null_attrs, { name = b.name, type = "vpc_service", service_id = b.service_id })],
    [for b in try(var.spec.vpc_networks, []) : merge(local.null_attrs, { name = b.name, type = "vpc_network", network_id = try(b.network_id, "") != "" ? b.network_id : null, tunnel_id = try(b.tunnel_id, "") != "" ? b.tunnel_id : null, identity = try(b.identity, "") != "" ? b.identity : null })],
    [for b in try(var.spec.worker_loaders, []) : merge(local.null_attrs, { name = b.name, type = "worker_loader" })],
    [for b in try(var.spec.messaging, []) : merge(local.null_attrs, { name = b.name, type = "messaging", namespace = b.namespace })],
    [for b in try(var.spec.artifacts, []) : merge(local.null_attrs, { name = b.name, type = "artifacts", namespace = b.namespace })],
    [for b in try(var.spec.k2, []) : merge(local.null_attrs, { name = b.name, type = "k2", stream = b.stream })],
    [for b in try(var.spec.flagship, []) : merge(local.null_attrs, { name = b.name, type = "flagship", app_id = b.app_id })],
    # Assets binding (env.<NAME>) when a full-stack worker wants programmatic access.
    (try(var.spec.assets.binding_name, "") != "") ? [merge(local.null_attrs, { name = var.spec.assets.binding_name, type = "assets" })] : [],
  )

  # Workers Static Assets configuration. The provider's run_worker_first is a
  # DYNAMIC field that accepts either a bool (apply to all paths) or a list of
  # path rules. HCL conditionals must unify to one type, so we cannot write a
  # `rules : bool` ternary directly — instead we encode the chosen value to JSON
  # (always a string) and decode it, which defers the bool-or-list typing to
  # runtime and lets us feed the dynamic attribute. null means "not configured".
  #
  # The site's files come from spec.assets.directory as written, or, when the
  # spec names an R2 folder (spec.assets.r2), from the folder Planton fills from
  # that R2 prefix before the engine runs (pkg/iac/stagedassets, which owns the
  # folder name). The engine runs in this module's directory, so the relative
  # path resolves there, and the stored path is the same string on every plan
  # and apply: only a change in the files themselves plans an assets change.
  assets_directory = try(var.spec.assets.r2, null) != null ? "./.planton-assets" : try(var.spec.assets.directory, null)

  # The _headers and _redirects rules travel as modules (local.modules).
  assets = try(var.spec.assets, null) != null ? {
    directory = local.assets_directory
    config = try(var.spec.assets.config, null) != null ? {
      html_handling      = var.spec.assets.config.html_handling != "" ? var.spec.assets.config.html_handling : null
      not_found_handling = var.spec.assets.config.not_found_handling != "" ? var.spec.assets.config.not_found_handling : null
      run_worker_first = jsondecode(
        length(var.spec.assets.config.run_worker_first_rules) > 0
        ? jsonencode(var.spec.assets.config.run_worker_first_rules)
        : (var.spec.assets.config.run_worker_first ? "true" : "null")
      )
      # Empty leaves base_path to Cloudflare's default, "/".
      base_path = var.spec.assets.config.base_path != "" ? var.spec.assets.config.base_path : null
    } : null
  } : null

  observability = try(var.spec.observability, null) != null ? {
    enabled            = try(var.spec.observability.enabled, false)
    head_sampling_rate = try(var.spec.observability.head_sampling_rate, 0) > 0 ? var.spec.observability.head_sampling_rate : null
    logs = try(var.spec.observability.logs, null) != null ? {
      enabled            = var.spec.observability.logs.enabled
      invocation_logs    = var.spec.observability.logs.invocation_logs
      destinations       = length(try(var.spec.observability.logs.destinations, [])) > 0 ? var.spec.observability.logs.destinations : null
      head_sampling_rate = try(var.spec.observability.logs.head_sampling_rate, 0) > 0 ? var.spec.observability.logs.head_sampling_rate : null
      # persist is sent only when the manifest sets it: null keeps
      # Cloudflare's default (true), and an explicit false is honored.
      persist = try(var.spec.observability.logs.persist, null)
      } : try(var.spec.observability.enabled, false) ? {
      # Observability on with no logs block means Workers Logs on: the spec's
      # own word for enabled, and wrangler's `[observability] enabled = true`.
      # Left out, the provider sends the logs Cloudflare last held, and
      # Cloudflare keeps a Worker whose logs are off entirely off, observability
      # included, when only enabled flips (measured live: a PUT of enabled true
      # with logs.enabled false reads back both false). Sending logs on says it.
      enabled            = true
      invocation_logs    = true
      destinations       = null
      head_sampling_rate = null
      persist            = null
    } : null
    traces = try(var.spec.observability.traces, null) != null ? {
      destinations       = length(try(var.spec.observability.traces.destinations, [])) > 0 ? var.spec.observability.traces.destinations : null
      enabled            = try(var.spec.observability.traces.enabled, false)
      head_sampling_rate = try(var.spec.observability.traces.head_sampling_rate, 0) > 0 ? var.spec.observability.traces.head_sampling_rate : null
      persist            = try(var.spec.observability.traces.persist, null)
      propagation_policy = try(var.spec.observability.traces.propagation_policy, "") != "" ? var.spec.observability.traces.propagation_policy : null
    } : null
    agents = try(var.spec.observability.agents, null) != null ? {
      enabled = try(var.spec.observability.agents.enabled, false)
      # 0 inherits the Worker's head_sampling_rate.
      head_sampling_rate = try(var.spec.observability.agents.head_sampling_rate, 0) > 0 ? var.spec.observability.agents.head_sampling_rate : null
      persist            = try(var.spec.observability.agents.persist, null)
    } : null
    # The provider resets redact_query_string to false whenever it is left
    # out, so it is always sent with the block.
    redact_query_string = try(var.spec.observability.redact_query_string, false)
    issues = try(var.spec.observability.issues.enabled, null) != null ? {
      enabled = var.spec.observability.issues.enabled
    } : null
  } : null

  # The declared deployment. Unset (or an empty versions list) is the version
  # this apply uploads at 100%. strategy has one value at Cloudflare.
  deployment_versions = length(try(var.spec.deployment.versions, [])) > 0 ? [for v in var.spec.deployment.versions : {
    current    = try(v.current, null) == true
    version_id = try(v.version_id, null)
    percentage = v.percentage
  }] : [{ current = true, version_id = null, percentage = 100 }]
  deployment_strategy    = try(var.spec.deployment.strategy, null) != null && try(var.spec.deployment.strategy, "") != "" ? var.spec.deployment.strategy : "percentage"
  deployment_annotations = try(var.spec.deployment.annotations.workers_message, "") != "" ? { workers_message = var.spec.deployment.annotations.workers_message } : null

  code_update_strategy = try(var.spec.deployment.code_update_strategy, null) != null ? {
    mode      = var.spec.deployment.code_update_strategy.mode
    max_delay = try(var.spec.deployment.code_update_strategy.max_delay, null)
  } : null

  # A targeted Worker carries its one target as the provider's one-item list.
  placement = (try(var.spec.placement.mode, "") != "") ? {
    mode = var.spec.placement.mode
    target = try(var.spec.placement.target, null) != null ? [{
      region   = var.spec.placement.target.region != "" ? var.spec.placement.target.region : null
      hostname = var.spec.placement.target.hostname != "" ? var.spec.placement.target.hostname : null
      host     = var.spec.placement.target.host != "" ? var.spec.placement.target.host : null
    }] : null
  } : null

  limits = (try(var.spec.limits.cpu_ms, 0) > 0 || try(var.spec.limits.subrequests, 0) > 0) ? {
    cpu_ms      = try(var.spec.limits.cpu_ms, 0) > 0 ? var.spec.limits.cpu_ms : null
    subrequests = try(var.spec.limits.subrequests, 0) > 0 ? var.spec.limits.subrequests : null
  } : null

  migrations = try(var.spec.migrations, null) != null ? {
    deleted_classes    = length(try(var.spec.migrations.deleted_classes, [])) > 0 ? var.spec.migrations.deleted_classes : null
    new_classes        = length(try(var.spec.migrations.new_classes, [])) > 0 ? var.spec.migrations.new_classes : null
    new_sqlite_classes = length(try(var.spec.migrations.new_sqlite_classes, [])) > 0 ? var.spec.migrations.new_sqlite_classes : null
    new_tag            = try(var.spec.migrations.new_tag, "") != "" ? var.spec.migrations.new_tag : null
    old_tag            = try(var.spec.migrations.old_tag, "") != "" ? var.spec.migrations.old_tag : null
    renamed_classes    = length(try(var.spec.migrations.renamed_classes, [])) > 0 ? var.spec.migrations.renamed_classes : null
    transferred_classes = length(try(var.spec.migrations.transferred_classes, [])) > 0 ? [for t in var.spec.migrations.transferred_classes : {
      from        = try(t.from, "") != "" ? t.from : null
      from_script = try(t.from_script, "") != "" ? t.from_script : null
      to          = try(t.to, "") != "" ? t.to : null
    }] : null
    steps = length(try(var.spec.migrations.steps, [])) > 0 ? [for s in var.spec.migrations.steps : {
      deleted_classes    = length(try(s.deleted_classes, [])) > 0 ? s.deleted_classes : null
      new_classes        = length(try(s.new_classes, [])) > 0 ? s.new_classes : null
      new_sqlite_classes = length(try(s.new_sqlite_classes, [])) > 0 ? s.new_sqlite_classes : null
      renamed_classes    = length(try(s.renamed_classes, [])) > 0 ? s.renamed_classes : null
      transferred_classes = length(try(s.transferred_classes, [])) > 0 ? [for t in s.transferred_classes : {
        from        = try(t.from, "") != "" ? t.from : null
        from_script = try(t.from_script, "") != "" ? t.from_script : null
        to          = try(t.to, "") != "" ? t.to : null
      }] : null
    }] : null
  } : null

  cache_options = try(var.spec.cache_options, null) != null ? {
    enabled             = try(var.spec.cache_options.enabled, false)
    cross_version_cache = try(var.spec.cache_options.cross_version_cache, false)
  } : null

  exports = try(var.spec.exports, null) != null && length(try(var.spec.exports, {})) > 0 ? {
    for k, v in var.spec.exports : k => {
      type           = v.type
      cache          = try(v.cache, null) != null ? { enabled = v.cache.enabled } : null
      container      = try(v.container, "") != "" ? v.container : null
      renamed_to     = try(v.renamed_to, "") != "" ? v.renamed_to : null
      state          = try(v.state, "") != "" ? v.state : null
      storage        = try(v.storage, "") != "" ? v.storage : null
      transfer_from  = try(v.transfer_from, "") != "" ? v.transfer_from : null
      transferred_to = try(v.transferred_to, "") != "" ? v.transferred_to : null
    }
  } : null

  package_dependencies = length(try(var.spec.package_dependencies, [])) > 0 ? [for p in var.spec.package_dependencies : {
    name                 = p.name
    installed_version    = p.installed_version
    package_json_version = p.package_json_version
  }] : null

  annotations = try(var.spec.annotations, null) != null ? {
    workers_message = try(var.spec.annotations.workers_message, "") != "" ? var.spec.annotations.workers_message : null
    workers_tag     = try(var.spec.annotations.workers_tag, "") != "" ? var.spec.annotations.workers_tag : null
  } : null

  workers_dev_enabled = try(var.spec.workers_dev.enabled, false)

  # The workers.dev address, read from the Worker's own record, "" when
  # workers.dev is off or the account has not claimed its workers.dev subdomain
  # (Cloudflare then reports no url). The scheme is added when Cloudflare
  # reports a bare host, so the output is always a full https:// address. The
  # Pulumi module normalizes the same way.
  workers_dev_reported_url = local.workers_dev_enabled ? try(coalesce(cloudflare_worker.main.subdomain.url, ""), "") : ""
  workers_dev_url = (
    local.workers_dev_reported_url == "" ? "" :
    startswith(local.workers_dev_reported_url, "https://") || startswith(local.workers_dev_reported_url, "http://") ? local.workers_dev_reported_url :
    "https://${local.workers_dev_reported_url}"
  )

  custom_domains_map = { for cd in var.spec.custom_domains : cd.hostname => cd }
  routes_map         = { for idx, r in var.spec.routes : tostring(idx) => r }

  tail_consumers = [for t in var.spec.tail_consumers : { name = t.service }]

  # The settings new Previews start from. Each block is sent only when the
  # manifest sets it, so an unset one keeps Cloudflare's value.
  pbc = try(var.spec.previews_base_config, null)
  previews_base_config = local.pbc != null ? {
    cache_options = try(local.pbc.cache_options, null) != null ? {
      enabled             = try(local.pbc.cache_options.enabled, false)
      cross_version_cache = try(local.pbc.cache_options.cross_version_cache, false)
    } : null
    env = length(try(local.pbc.env, {})) > 0 ? { for k, v in local.pbc.env : k => { type = v.type } } : null
    limits = (try(local.pbc.limits.cpu_ms, 0) > 0 || try(local.pbc.limits.subrequests, 0) > 0) ? {
      cpu_ms      = try(local.pbc.limits.cpu_ms, 0) > 0 ? local.pbc.limits.cpu_ms : null
      subrequests = try(local.pbc.limits.subrequests, 0) > 0 ? local.pbc.limits.subrequests : null
    } : null
    logpush = try(local.pbc.logpush, null)
    observability = try(local.pbc.observability, null) != null ? {
      enabled            = try(local.pbc.observability.enabled, false)
      head_sampling_rate = try(local.pbc.observability.head_sampling_rate, 0) > 0 ? local.pbc.observability.head_sampling_rate : null
      logs = try(local.pbc.observability.logs, null) != null ? {
        enabled            = local.pbc.observability.logs.enabled
        invocation_logs    = local.pbc.observability.logs.invocation_logs
        destinations       = length(try(local.pbc.observability.logs.destinations, [])) > 0 ? local.pbc.observability.logs.destinations : null
        head_sampling_rate = try(local.pbc.observability.logs.head_sampling_rate, 0) > 0 ? local.pbc.observability.logs.head_sampling_rate : null
        persist            = try(local.pbc.observability.logs.persist, null)
      } : null
      traces = try(local.pbc.observability.traces, null) != null ? {
        destinations       = length(try(local.pbc.observability.traces.destinations, [])) > 0 ? local.pbc.observability.traces.destinations : null
        enabled            = try(local.pbc.observability.traces.enabled, false)
        head_sampling_rate = try(local.pbc.observability.traces.head_sampling_rate, 0) > 0 ? local.pbc.observability.traces.head_sampling_rate : null
        persist            = try(local.pbc.observability.traces.persist, null)
        propagation_policy = try(local.pbc.observability.traces.propagation_policy, "") != "" ? local.pbc.observability.traces.propagation_policy : null
      } : null
      agents = try(local.pbc.observability.agents, null) != null ? {
        enabled            = try(local.pbc.observability.agents.enabled, false)
        head_sampling_rate = try(local.pbc.observability.agents.head_sampling_rate, 0) > 0 ? local.pbc.observability.agents.head_sampling_rate : null
        persist            = try(local.pbc.observability.agents.persist, null)
      } : null
      redact_query_string = try(local.pbc.observability.redact_query_string, false)
      issues = try(local.pbc.observability.issues.enabled, null) != null ? {
        enabled = local.pbc.observability.issues.enabled
      } : null
    } : null
    placement = (try(local.pbc.placement.mode, "") != "") ? {
      mode = local.pbc.placement.mode
      target = try(local.pbc.placement.target, null) != null ? [{
        region   = local.pbc.placement.target.region != "" ? local.pbc.placement.target.region : null
        hostname = local.pbc.placement.target.hostname != "" ? local.pbc.placement.target.hostname : null
        host     = local.pbc.placement.target.host != "" ? local.pbc.placement.target.host : null
      }] : null
    } : null
    tail_consumers = length(try(local.pbc.tail_consumers, [])) > 0 ? [for t in local.pbc.tail_consumers : { name = t.service }] : null
  } : null
}
