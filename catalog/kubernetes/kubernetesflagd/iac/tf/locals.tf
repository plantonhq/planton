# Computed values for the objects this module still builds itself: the
# namespace, the sources Secret, the ServiceAccount and FeatureFlag reader
# RBAC, the Service, the HPA, the PDB and the ServiceMonitor. The flagd
# Deployment arrives whole in var.workload_object (deployment.tf), rendered in
# Go with its arguments, mounts and the sources checksum. The sources document
# here has an exact twin in the Pulumi module: keep them in lockstep.

locals {
  name      = var.metadata.name
  namespace = var.spec.namespace

  labels = merge(
    {
      "planton.ai/resource" = "true"
      "planton.ai/name"     = var.metadata.name
      "planton.ai/kind"     = "KubernetesFlagd"
    },
    try(var.metadata.id, "") != "" ? { "planton.ai/id" = var.metadata.id } : {},
    try(var.metadata.org, "") != "" ? { "planton.ai/organization" = var.metadata.org } : {},
    try(var.metadata.env, "") != "" ? { "planton.ai/environment" = var.metadata.env } : {}
  )
  selector_labels = {
    "app.kubernetes.io/name"     = "flagd"
    "app.kubernetes.io/instance" = var.metadata.name
  }
  create_service_account = try(var.spec.service_account.existing_name, "") == ""
  service_account_name   = local.create_service_account ? var.metadata.name : var.spec.service_account.existing_name

  port            = try(var.spec.server.port, null) != null ? var.spec.server.port : 8013
  management_port = try(var.spec.server.management_port, null) != null ? var.spec.server.management_port : 8014
  sync_port       = try(var.spec.server.sync_port, null) != null ? var.spec.server.sync_port : 8015
  ofrep_port      = try(var.spec.server.ofrep_port, null) != null ? var.spec.server.ofrep_port : 8016
  service_type    = try(var.spec.server.service_type, "") != "" && try(var.spec.server.service_type, null) != null ? var.spec.server.service_type : "ClusterIP"

  # ---- sources (Pulumi twin: buildFlagdConfig) ----------------------------------
  sources = [for i, s in var.spec.sources : { for k, v in {
    uri = (
      s.config_map != null ? "/etc/flagd/sources/${i}/${s.config_map.key}" :
      s.http != null ? s.http.url :
      s.grpc != null ? s.grpc.target :
      s.feature_flag != null ? "${try(s.feature_flag.namespace, "") != "" ? s.feature_flag.namespace : local.namespace}/${s.feature_flag.name}" :
      s.google_storage != null ? "gs://${s.google_storage.bucket}/${s.google_storage.object}" :
      s.azure_blob != null ? "azblob://${s.azure_blob.bucket}/${s.azure_blob.object}" :
      s.s3 != null ? "s3://${s.s3.bucket}/${s.s3.object}" : null
    )
    provider = (
      s.config_map != null ? (try(s.config_map.watcher, "") != "" ? s.config_map.watcher : "file") :
      s.http != null ? "http" :
      s.grpc != null ? "grpc" :
      s.feature_flag != null ? "kubernetes" :
      s.google_storage != null ? "gcs" :
      s.azure_blob != null ? "azblob" :
      s.s3 != null ? "s3" : null
    )
    authHeader = try(s.http.auth_header, "") != "" ? s.http.auth_header : null
    headers    = length(merge(try(s.http.headers, {}), try(s.http.sensitive_headers, {}), try(s.grpc.headers, {}), try(s.grpc.sensitive_headers, {}))) > 0 ? merge(try(s.http.headers, {}), try(s.http.sensitive_headers, {}), try(s.grpc.headers, {}), try(s.grpc.sensitive_headers, {})) : null
    interval   = try(s.http.interval_seconds, s.google_storage.interval_seconds, s.azure_blob.interval_seconds, s.s3.interval_seconds, null)
    timeoutS   = try(s.http.timeout_seconds, null)
    oauth = try(s.http.oauth, null) == null ? null : {
      clientID     = s.http.oauth.client_id
      clientSecret = s.http.oauth.client_secret
      tokenUrl     = s.http.oauth.token_url
    }
    intervalSeed       = try(s.http.interval_seed, s.google_storage.interval_seed, s.azure_blob.interval_seed, s.s3.interval_seed, "") != "" ? try(s.http.interval_seed, s.google_storage.interval_seed, s.azure_blob.interval_seed, s.s3.interval_seed, null) : null
    tls                = try(s.grpc.tls, false) == true ? true : null
    certPath           = try(s.grpc.ca_cert_secret, null) != null ? "/etc/flagd/grpc-ca/${i}/${s.grpc.ca_cert_secret.key}" : null
    providerID         = try(s.grpc.provider_id, "") != "" ? s.grpc.provider_id : null
    maxMsgSize         = try(s.grpc.max_msg_size, null)
    incrementalUpdates = try(s.grpc.incremental_updates, false) == true ? true : null
    selector           = try(s.grpc.selector, "") != "" ? s.grpc.selector : null
  } : k => v if v != null }]

  sources_json = jsonencode(local.sources)

  feature_flag_namespaces = toset([for s in var.spec.sources : (try(s.feature_flag.namespace, "") != "" ? s.feature_flag.namespace : local.namespace) if s.feature_flag != null])

  # A header declared plain and sensitive (Pulumi twin: mergeHeaders).
  header_conflicts = flatten([for s in var.spec.sources : concat(
    [for h in keys(try(s.http.sensitive_headers, {})) : h if contains([for x in keys(try(s.http.headers, {})) : lower(x)], lower(h))],
    [for h in keys(try(s.grpc.sensitive_headers, {})) : h if contains([for x in keys(try(s.grpc.headers, {})) : lower(x)], lower(h))]
  )])

  # The live replica count has exactly one owner. With the HPA off the module
  # owns it: spec.replicas, 1 when unset. With the HPA on, the HPA owns it
  # (created at Kubernetes' default and raised to the HPA's floor). Pulumi
  # twin: the workloadreplicas package.
  module_owns_size = try(var.spec.hpa.enabled, false) != true
  replicas         = try(var.spec.replicas, null) != null ? var.spec.replicas : 1
}
