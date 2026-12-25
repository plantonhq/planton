locals {
  # The workgroup's cloud name is the resource's metadata.name. Athena
  # workgroup names are create-time-immutable (changing the name replaces the
  # workgroup), which is why the name is not spec surface. Same basis as the
  # Pulumi module.
  workgroup_name = var.metadata.name

  # Canonical six-key resource-identity map, matching the Pulumi module
  # key-for-key (Name + the planton.ai identity keys). Identity tagging is
  # the only tagging surface this module manages; user-defined custom tags
  # are a platform-wide concern, not per-kind spec surface.
  tags = {
    "Name"                     = var.metadata.name
    "planton.ai/resource"      = "true"
    "planton.ai/organization"  = var.metadata.org
    "planton.ai/environment"   = var.metadata.env
    "planton.ai/resource-kind" = "AwsAthenaWorkgroup"
    "planton.ai/resource-id"   = var.metadata.id
  }

  # Block-presence switches. The spec enables each optional feature by the
  # presence of its message, so the module's only job is translating presence
  # into the provider's nested blocks (and, where AWS requires an explicit
  # `enabled` flag inside the block, asserting it -- an absent block IS the
  # disabled state, per the provider's own diff-suppression semantics).
  has_result_config      = var.spec.result_configuration != null
  has_encryption         = local.has_result_config && var.spec.result_configuration.encryption_option != ""
  has_acl                = local.has_result_config && var.spec.result_configuration.s3_acl_option != ""
  has_managed_results    = var.spec.managed_query_results != null
  has_content_encryption = var.spec.customer_content_encryption_kms_key != ""
  has_identity_center    = var.spec.identity_center != null
  has_access_grants      = var.spec.s3_access_grants != null
  has_monitoring         = var.spec.monitoring != null
  has_cw_logging         = local.has_monitoring && var.spec.monitoring.cloud_watch_logging != null
  has_managed_logging    = local.has_monitoring && var.spec.monitoring.managed_logging != null
  has_s3_logging         = local.has_monitoring && var.spec.monitoring.s3_logging != null

  # AUTO is AWS's own default, so an omitted version deploys the same
  # workgroup an explicit AUTO would.
  selected_engine_version = var.spec.selected_engine_version != "" ? var.spec.selected_engine_version : "AUTO"

  # The engine family, fixed when the workgroup is created: AWS refuses to
  # move a workgroup between Apache Spark, PySpark and SQL engines in place.
  # A version change within one family updates in place; a change of family
  # replaces the workgroup through terraform_data.engine_family.
  engine_family = (
    startswith(local.selected_engine_version, "Apache Spark") ? "apache-spark" :
    startswith(local.selected_engine_version, "PySpark") ? "pyspark" :
    "sql"
  )

  # AWS keeps monitoring only on Apache Spark engines (the spec refuses it
  # elsewhere), and turns managed logging on when such a workgroup is
  # created. So every Spark workgroup sends its monitoring block with managed
  # logging stated, on unless the manifest turns it off; leaving it out would
  # show AWS's own setting as a change on every plan.
  is_spark                = startswith(local.selected_engine_version, "Apache Spark")
  send_monitoring         = local.has_monitoring || local.is_spark
  managed_logging_enabled = local.has_managed_logging ? coalesce(var.spec.monitoring.managed_logging.enabled, true) : true
  managed_logging_kms_key = local.has_managed_logging ? var.spec.monitoring.managed_logging.kms_key : ""

  # With no log types named, AWS delivers the driver's two streams and reads
  # back an empty executor entry beside them, which would show as a change.
  # Naming the driver's streams is what AWS keeps, so that is the default.
  cw_log_types = local.has_cw_logging ? (
    length(var.spec.monitoring.cloud_watch_logging.log_types) > 0
    ? var.spec.monitoring.cloud_watch_logging.log_types
    : [{ key = "SPARK_DRIVER", values = ["STDERR", "STDOUT"] }]
  ) : []

  # The spec defaults state to ENABLED; an omitted value must deploy the same
  # workgroup an explicit ENABLED would.
  workgroup_state = var.spec.state != null && var.spec.state != "" ? var.spec.state : "ENABLED"
}
