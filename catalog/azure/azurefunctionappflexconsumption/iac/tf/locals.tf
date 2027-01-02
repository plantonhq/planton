locals {
  # Identity tags -- the same keys and values the Pulumi module writes.
  # planton_dev_kind is the CatalogKind enum name lowercased, spelled as
  # that exact literal; planton_dev_id is added (id_tag below) only when the
  # resource has an id, never with the name as a stand-in.
  base_tags = {
    "planton_dev_kind" = "azurefunctionappflexconsumption"
    "planton_dev_name" = var.metadata.name
  }

  org_tag = (
    var.metadata.org != null && var.metadata.org != ""
  ) ? { "planton_dev_org" = var.metadata.org } : {}

  env_tag = (
    var.metadata.env != null && var.metadata.env != ""
  ) ? { "planton_dev_env" = var.metadata.env } : {}

  id_tag = (
    var.metadata.id != null && var.metadata.id != ""
  ) ? { "planton_dev_id" = var.metadata.id } : {}

  # The user's spec tags first, then Planton's identity tags over them: the
  # identity keys always win, since Planton finds and attributes the
  # resource by them. Every other key (cost center, owner) is the user's.
  final_tags = merge(var.spec.tags, local.base_tags, local.org_tag, local.env_tag, local.id_tag)

  # Spec enum name strings -> Azure's wire values. Spelled out row by
  # row so the plan renders exact wire values and a vocabulary drift
  # fails loudly at plan time.

  storage_authentication_type_map = {
    "STORAGE_ACCOUNT_CONNECTION_STRING" = "StorageAccountConnectionString"
    "SYSTEM_ASSIGNED_IDENTITY"          = "SystemAssignedIdentity"
    "USER_ASSIGNED_IDENTITY"            = "UserAssignedIdentity"
  }
  storage_authentication_type = local.storage_authentication_type_map[var.spec.storage_authentication_type]

  # The deployment container's URL, joined from the account's own blob
  # endpoint and the container's name (the container kind exports no URL:
  # only the account knows its real endpoint).
  storage_blob_endpoint      = trimsuffix(var.spec.storage_blob_endpoint, "/")
  storage_container_endpoint = "${local.storage_blob_endpoint}/${var.spec.storage_container_name}"

  # The Functions host's own storage. With a connection string the provider
  # writes AzureWebJobsStorage from the key; with an identity it writes
  # nothing, so the module writes the host's connection by identity, as
  # Azure's portal does: the account's blob, queue and table services (the
  # blob endpoint's host with its service swapped, which holds for
  # partitioned-DNS and sovereign accounts too), the managed-identity
  # credential, and the user-assigned identity when it is one. The provider
  # reads these back as ordinary settings, so a refresh stays clean.
  storage_uses_identity = var.spec.storage_authentication_type != "STORAGE_ACCOUNT_CONNECTION_STRING"
  host_storage_settings = local.storage_uses_identity ? merge(
    {
      "AzureWebJobsStorage__blobServiceUri"  = local.storage_blob_endpoint
      "AzureWebJobsStorage__queueServiceUri" = replace(local.storage_blob_endpoint, ".blob.", ".queue.")
      "AzureWebJobsStorage__tableServiceUri" = replace(local.storage_blob_endpoint, ".blob.", ".table.")
      "AzureWebJobsStorage__credential"      = "managedidentity"
    },
    var.spec.storage_authentication_type == "USER_ASSIGNED_IDENTITY" ? {
      "AzureWebJobsStorage__managedIdentityResourceId" = var.spec.storage_user_assigned_identity_id
    } : {},
  ) : {}

  # Each app setting takes one source. A value_from_key_vault becomes an App
  # Service Key Vault reference, which a Flex app resolves with its
  # system-assigned identity; a secret_value is written as the setting's
  # value and marked sensitive, which hides the whole settings map in the
  # plan (App Service takes the settings as one map); a value is written as
  # is. The host's storage settings join last (the spec refuses their
  # names).
  authored_app_settings = {
    for setting in var.spec.app_settings : setting.name => (
      setting.value_from_key_vault != null
      ? "@Microsoft.KeyVault(SecretUri=${setting.value_from_key_vault.key_vault_secret_id})"
      : (setting.secret_value != null && setting.secret_value != ""
        ? sensitive(setting.secret_value)
      : coalesce(setting.value, ""))
    )
  }
  merged_app_settings = merge(local.authored_app_settings, local.host_storage_settings)

  # A Flex app reads every Key Vault reference with its system-assigned
  # identity (the provider can't point the reads at another one), so a
  # setting that reads Key Vault turns that identity on: no identity block
  # becomes SystemAssigned, and UserAssigned gains it.
  reads_key_vault = anytrue([for setting in var.spec.app_settings : setting.value_from_key_vault != null])
  identity_type = (
    var.spec.identity == null
    ? (local.reads_key_vault ? "SYSTEM_ASSIGNED" : null)
    : (local.reads_key_vault && var.spec.identity.type == "USER_ASSIGNED" ? "SYSTEM_AND_USER_ASSIGNED" : var.spec.identity.type)
  )
  identity_ids = var.spec.identity != null ? var.spec.identity.identity_ids : []

  # The code package: the zip the deploy machine staged from its OCI
  # registry before the engine ran, at the path stagedpath.PackagePath
  # spells. The digest is in the name, so a new package is a new path, and
  # the provider publishes exactly when zip_deploy_file's value changes.
  package_path = var.spec.package != null ? "./.planton-assets/package-${trimprefix(var.spec.package.digest, "sha256:")}.zip" : null

  runtime_name_map = {
    "NODE"            = "node"
    "DOTNET_ISOLATED" = "dotnet-isolated"
    "JAVA"            = "java"
    "POWERSHELL"      = "powershell"
    "PYTHON"          = "python"
    "CUSTOM_HANDLER"  = "custom"
  }
  runtime_name = local.runtime_name_map[var.spec.runtime_name]

  client_certificate_mode_map = {
    "REQUIRED"                  = "Required"
    "OPTIONAL"                  = "Optional"
    "OPTIONAL_INTERACTIVE_USER" = "OptionalInteractiveUser"
  }
  client_certificate_mode = local.client_certificate_mode_map[coalesce(var.spec.client_certificate_mode, "OPTIONAL")]

  tls_version_map = {
    "TLS_1_0" = "1.0"
    "TLS_1_1" = "1.1"
    "TLS_1_2" = "1.2"
    "TLS_1_3" = "1.3"
  }
  minimum_tls_version     = local.tls_version_map[coalesce(var.spec.site_config.minimum_tls_version, "TLS_1_2")]
  scm_minimum_tls_version = local.tls_version_map[coalesce(var.spec.site_config.scm_minimum_tls_version, "TLS_1_2")]

  load_balancing_mode_map = {
    "LEAST_REQUESTS"         = "LeastRequests"
    "WEIGHTED_ROUND_ROBIN"   = "WeightedRoundRobin"
    "LEAST_RESPONSE_TIME"    = "LeastResponseTime"
    "WEIGHTED_TOTAL_TRAFFIC" = "WeightedTotalTraffic"
    "REQUEST_HASH"           = "RequestHash"
    "PER_SITE_ROUND_ROBIN"   = "PerSiteRoundRobin"
  }
  load_balancing_mode = local.load_balancing_mode_map[coalesce(var.spec.site_config.load_balancing_mode, "LEAST_REQUESTS")]

  managed_pipeline_mode_map = {
    "INTEGRATED" = "Integrated"
    "CLASSIC"    = "Classic"
  }
  managed_pipeline_mode = local.managed_pipeline_mode_map[coalesce(var.spec.site_config.managed_pipeline_mode, "INTEGRATED")]

  ip_restriction_action_map = {
    "ALLOW" = "Allow"
    "DENY"  = "Deny"
  }
  ip_restriction_default_action     = local.ip_restriction_action_map[coalesce(var.spec.site_config.ip_restriction_default_action, "ALLOW")]
  scm_ip_restriction_default_action = local.ip_restriction_action_map[coalesce(var.spec.site_config.scm_ip_restriction_default_action, "ALLOW")]

  connection_string_type_map = {
    "MYSQL"            = "MySQL"
    "SQL_SERVER"       = "SQLServer"
    "SQL_AZURE"        = "SQLAzure"
    "CUSTOM"           = "Custom"
    "NOTIFICATION_HUB" = "NotificationHub"
    "SERVICE_BUS"      = "ServiceBus"
    "EVENT_HUB"        = "EventHub"
    "API_HUB"          = "APIHub"
    "DOC_DB"           = "DocDb"
    "REDIS_CACHE"      = "RedisCache"
    "POSTGRESQL"       = "PostgreSQL"
  }

  identity_type_map = {
    "SYSTEM_ASSIGNED"          = "SystemAssigned"
    "USER_ASSIGNED"            = "UserAssigned"
    "SYSTEM_AND_USER_ASSIGNED" = "SystemAssigned, UserAssigned"
  }

  unauthenticated_action_map = {
    "REDIRECT_TO_LOGIN_PAGE" = "RedirectToLoginPage"
    "ALLOW_ANONYMOUS"        = "AllowAnonymous"
    "RETURN_401"             = "Return401"
    "RETURN_403"             = "Return403"
  }

  forward_proxy_convention_map = {
    "FORWARD_PROXY_NO_PROXY" = "NoProxy"
    "FORWARD_PROXY_STANDARD" = "Standard"
    "FORWARD_PROXY_CUSTOM"   = "Custom"
  }

  cookie_expiration_convention_map = {
    "FIXED_TIME"                = "FixedTime"
    "IDENTITY_PROVIDER_DERIVED" = "IdentityProviderDerived"
  }
}
