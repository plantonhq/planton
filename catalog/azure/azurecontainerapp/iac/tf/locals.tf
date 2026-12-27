locals {
  # Identity tags -- the same keys and values the Pulumi module writes.
  # planton_dev_kind is the CatalogKind enum name lowercased, spelled as
  # that exact literal; planton_dev_id is added (id_tag below) only when the
  # resource has an id, never with the name as a stand-in.
  base_tags = {
    "planton_dev_kind" = "azurecontainerapp"
    "planton_dev_name" = var.metadata.name
  }

  org_tag = var.metadata.org != null ? { "planton_dev_org" = var.metadata.org } : {}
  env_tag = var.metadata.env != null ? { "planton_dev_env" = var.metadata.env } : {}

  id_tag = (
    var.metadata.id != null && var.metadata.id != ""
  ) ? { "planton_dev_id" = var.metadata.id } : {}

  # The user's spec tags first, then Planton's identity tags over them: the
  # identity keys always win, since Planton finds and attributes the
  # resource by them. Every other key (cost center, owner) is the user's.
  final_tags = merge(var.spec.tags, local.base_tags, local.org_tag, local.env_tag, local.id_tag)

  # Revision mode wire value; absent deploys Single.
  revision_mode_map = {
    "SINGLE"   = "Single"
    "MULTIPLE" = "Multiple"
  }
  revision_mode = var.spec.revision_mode != null ? local.revision_mode_map[var.spec.revision_mode] : "Single"

  # Probe transport wire values (Azure validates these case-sensitively).
  probe_transport_map = {
    "TCP_SOCKET" = "TCP"
    "HTTP_GET"   = "HTTP"
    "HTTPS_GET"  = "HTTPS"
  }

  # Ingress transport wire values; absent deploys auto.
  ingress_transport_map = {
    "AUTO"  = "auto"
    "HTTP"  = "http"
    "HTTP2" = "http2"
    "TCP"   = "tcp"
  }

  # mTLS client-certificate mode wire values; absent is never sent.
  # ARM's wire vocabulary here is lowercase (accept/require/ignore) --
  # unlike most ARM enums; the SDK's Go identifiers are capitalized but
  # the string constants are not.
  client_certificate_mode_map = {
    "ACCEPT"  = "accept"
    "REQUIRE" = "require"
    "IGNORE"  = "ignore"
  }

  # IP restriction action wire values.
  ip_restriction_action_map = {
    "ALLOW" = "Allow"
    "DENY"  = "Deny"
  }

  # Volume storage-type wire values; absent deploys EmptyDir.
  volume_storage_type_map = {
    "EMPTY_DIR"      = "EmptyDir"
    "AZURE_FILE"     = "AzureFile"
    "NFS_AZURE_FILE" = "NfsAzureFile"
    "SECRET"         = "Secret"
  }

  # Dapr app-protocol wire values; absent deploys http.
  dapr_protocol_map = {
    "DAPR_HTTP" = "http"
    "DAPR_GRPC" = "grpc"
  }

  # Managed-identity type wire values.
  identity_type_map = {
    "SYSTEM_ASSIGNED"          = "SystemAssigned"
    "USER_ASSIGNED"            = "UserAssigned"
    "SYSTEM_AND_USER_ASSIGNED" = "SystemAssigned, UserAssigned"
  }

  # A variable's own secret -- its secret_value, or the Key Vault secret its
  # value_from_key_vault names -- is written as one of the app's secrets,
  # named env-<container>-<variable>-<hash>, the same law the Pulumi
  # module's env_secrets.go renders: each name lowercased with every run of
  # other characters made one hyphen (the variable's part capped at 190),
  # and the first 8 hex digits of the SHA-256 of "<container>/<variable>"
  # over the exact names, so two variables never share a secret.
  env_var_secret_sources = flatten([
    for container in concat(var.spec.containers, var.spec.init_containers) : [
      for env in container.env : {
        key                  = "${container.name}/${env.name}"
        container            = container.name
        variable             = env.name
        secret_value         = env.secret_value
        value_from_key_vault = env.value_from_key_vault
        } if(env.secret_name == null || env.secret_name == "") && (
        env.value_from_key_vault != null || (env.secret_value != null && env.secret_value != "")
      )
    ]
  ])

  env_var_secret_names = {
    for source in local.env_var_secret_sources : source.key => join("-", [
      "env",
      trim(replace(lower(source.container), "/[^a-z0-9]+/", "-"), "-"),
      replace(substr(trim(replace(lower(source.variable), "/[^a-z0-9]+/", "-"), "-"), 0, 190), "/-+$/", ""),
      substr(sha256(source.key), 0, 8),
    ])
  }

  env_var_secrets = [
    for source in local.env_var_secret_sources : {
      name                = local.env_var_secret_names[source.key]
      value               = source.value_from_key_vault == null ? source.secret_value : null
      key_vault_secret_id = source.value_from_key_vault != null ? source.value_from_key_vault.key_vault_secret_id : null
      identity            = source.value_from_key_vault != null ? source.value_from_key_vault.identity : null
    }
  ]
}
