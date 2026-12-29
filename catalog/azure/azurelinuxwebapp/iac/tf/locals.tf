locals {
  # Identity tags -- the same keys and values the Pulumi module writes.
  # planton_dev_kind is the CatalogKind enum name lowercased, spelled as
  # that exact literal; planton_dev_id is added (id_tag below) only when the
  # resource has an id, never with the name as a stand-in.
  base_tags = {
    "planton_dev_kind" = "azurelinuxwebapp"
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

  # The plan's id in the provider's spelling. Azure prints a plan's type as
  # `serverfarms` (az, the portal's JSON view) and Resource Manager reads any
  # casing, but the provider parses only `Microsoft.Web/serverFarms`, so the
  # id is handed over spelled that way whatever casing the manifest holds.
  service_plan_id = replace(var.spec.service_plan_id, "/(?i)/providers/microsoft\\.web/serverfarms//", "/providers/Microsoft.Web/serverFarms/")

  # Merge Application Insights connection string into app settings --
  # the connection-string form is how the App Service agent discovers
  # the telemetry destination.
  ai_settings = var.spec.application_insights_connection_string != null ? {
    APPLICATIONINSIGHTS_CONNECTION_STRING = var.spec.application_insights_connection_string
  } : {}

  # Each app setting takes one source. A value_from_key_vault becomes an App
  # Service Key Vault reference, which App Service resolves with the app's
  # key_vault_reference_identity_id; a secret_value is written as the
  # setting's value and marked sensitive, which hides the whole settings map
  # in the plan (App Service takes the settings as one map); a value is
  # written as is.
  authored_app_settings = {
    for setting in var.spec.app_settings : setting.name => (
      setting.value_from_key_vault != null
      ? "@Microsoft.KeyVault(SecretUri=${setting.value_from_key_vault.key_vault_secret_id})"
      : (setting.secret_value != null && setting.secret_value != ""
        ? sensitive(setting.secret_value)
      : coalesce(setting.value, ""))
    )
  }

  merged_app_settings = merge(
    local.authored_app_settings,
    local.ai_settings,
  )

  # The container image is one reference (host/path:tag, host/path@digest,
  # or both); App Service takes it as a registry URL and an image name. A
  # reference whose first segment is not a host (no dot, no port, not
  # localhost) is a Docker Hub image. A digest, when present, is what runs:
  # the image name carries it in place of the tag.
  docker_image          = try(var.spec.site_config.application_stack.docker.image, null)
  docker_image_parts    = local.docker_image == null ? [] : split("@", local.docker_image)
  docker_image_named    = local.docker_image == null ? "" : local.docker_image_parts[0]
  docker_image_digest   = length(local.docker_image_parts) > 1 ? local.docker_image_parts[1] : ""
  docker_image_segments = split("/", local.docker_image_named)
  docker_image_has_host = (
    length(local.docker_image_segments) > 1
    && (can(regex("[.:]", local.docker_image_segments[0])) || local.docker_image_segments[0] == "localhost")
  )
  docker_registry_url = local.docker_image == null ? null : (
    local.docker_image_has_host ? "https://${local.docker_image_segments[0]}" : "https://index.docker.io"
  )
  docker_image_path = (
    local.docker_image_has_host
    ? join("/", slice(local.docker_image_segments, 1, length(local.docker_image_segments)))
    : local.docker_image_named
  )
  docker_image_name = local.docker_image == null ? null : (
    local.docker_image_digest != ""
    ? "${replace(local.docker_image_path, "/:[^:/]+$/", "")}@${local.docker_image_digest}"
    : local.docker_image_path
  )

  # Spec enum name strings -> Azure's wire values. Spelled out row by
  # row so the plan renders exact wire values and a vocabulary drift
  # fails loudly at plan time.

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

  ftps_state_map = {
    "ALL_ALLOWED" = "AllAllowed"
    "FTPS_ONLY"   = "FtpsOnly"
    "DISABLED"    = "Disabled"
  }
  ftps_state = local.ftps_state_map[coalesce(var.spec.site_config.ftps_state, "DISABLED")]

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

  java_server_map = {
    "JAVA_SE"  = "JAVA"
    "TOMCAT"   = "TOMCAT"
    "JBOSSEAP" = "JBOSSEAP"
  }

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

  storage_mount_type_map = {
    "AZURE_FILES" = "AzureFiles"
    "AZURE_BLOB"  = "AzureBlob"
  }

  log_level_map = {
    "OFF"         = "Off"
    "ERROR"       = "Error"
    "WARNING"     = "Warning"
    "INFORMATION" = "Information"
    "VERBOSE"     = "Verbose"
  }

  identity_type_map = {
    "SYSTEM_ASSIGNED"          = "SystemAssigned"
    "USER_ASSIGNED"            = "UserAssigned"
    "SYSTEM_AND_USER_ASSIGNED" = "SystemAssigned, UserAssigned"
  }

  backup_frequency_unit_map = {
    "DAY"  = "Day"
    "HOUR" = "Hour"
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
