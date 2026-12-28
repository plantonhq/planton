locals {
  # Honor the spec contract: an empty project_id falls back to the
  # provider's default project (null lets the google provider resolve its
  # own project from configuration or the GOOGLE_PROJECT /
  # GOOGLE_CLOUD_PROJECT environment chain).
  project_id = var.spec.project_id != "" ? var.spec.project_id : null

  # instance_name falls back to metadata.name — explicit conditional, so
  # both engines derive the identical cloud-side name.
  instance_name = var.spec.instance_name != "" ? var.spec.instance_name : var.metadata.name

  # Empty optional strings become null so the provider applies its own
  # defaults instead of receiving an empty string it would reject.
  hostname                    = var.spec.hostname != "" ? var.spec.hostname : null
  min_cpu_platform            = var.spec.min_cpu_platform != "" ? var.spec.min_cpu_platform : null
  desired_status              = var.spec.desired_status != "" ? var.spec.desired_status : null
  key_revocation_action_type  = var.spec.key_revocation_action_type != "" ? var.spec.key_revocation_action_type : null
  total_egress_bandwidth_tier = var.spec.total_egress_bandwidth_tier != "" ? var.spec.total_egress_bandwidth_tier : null

  base_labels = {
    "planton_dev_name" = local.instance_name
    "planton_dev_kind" = "gcpcomputeinstance"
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

  # SSH keys fold into the metadata "ssh-keys" key (newline-joined) and the
  # startup script into the "startup-script" key, byte-identical to the
  # Pulumi module's folds. The guest agent runs "startup-script" on every
  # boot. The provider's metadata_startup_script attribute writes the same
  # key but replaces the VM whenever it changes, so the module never sends
  # it: a script edit updates the metadata in place and the next boot runs
  # it.
  ssh_keys_metadata = (
    length(var.spec.ssh_keys) > 0
    ? { "ssh-keys" = join("\n", var.spec.ssh_keys) }
    : {}
  )
  startup_script_metadata = (
    var.spec.startup_script != ""
    ? { "startup-script" = var.spec.startup_script }
    : {}
  )

  final_metadata = merge(var.spec.metadata, local.ssh_keys_metadata, local.startup_script_metadata)

  # The boot disk's guest OS features as the spec declares them, for the
  # tracker that replaces the VM when they change (main.tf). Never null
  # ("unset" when none are declared): a null input is no change to compare.
  declared_guest_os_features = (
    length(var.spec.boot_disk.guest_os_features) > 0
    ? join(",", var.spec.boot_disk.guest_os_features)
    : "unset"
  )

  # Spot semantics: SPOT requires the API's legacy preemptible flag and
  # forbids automatic restart. Deriving both here (identically in the
  # Pulumi module) keeps the spec's single provisioning_model switch
  # honest.
  is_spot = var.spec.scheduling != null && var.spec.scheduling.provisioning_model == "SPOT"

  automatic_restart = (
    local.is_spot
    ? false
    : (var.spec.scheduling != null && var.spec.scheduling.automatic_restart != null ? var.spec.scheduling.automatic_restart : true)
  )
}
