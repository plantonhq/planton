# Computed values for the KubernetesPerconaMongoOperator module. Every
# resolution here has an exact twin in the Pulumi module's locals.go /
# values.go — keep them in lockstep. The cross-engine test
# (iac/pulumi/module/parity_test.go) plans this module and compares the
# release values it renders with the Pulumi module's, key by key.
#
# HCL DISCIPLINE (applies to every conditional object in this file):
# conditional entries are written as `key = cond ? value : null` inside ONE
# object literal, pruned with `{ for k, v in {...} : k => v if v != null }`.
# The two tempting alternatives are both broken: `cond ? {...} : {}`
# ternaries fail plan-time type unification when branches carry different
# attributes, and `merge(concat(cond ? [{...}] : [], ...)...)` silently
# UNIFIES primitive-only sibling objects into map(string) — numbers and
# booleans arrive in the chart values as strings. The null-prune form
# preserves every value's type.
#
# Optional nested blocks are read with try(): HCL's && does NOT
# short-circuit, so chained null checks still dereference the null.

locals {
  # Chart identity — must stay byte-identical with the Pulumi module's
  # vars: cross-engine chart drift deploys two different products from one
  # manifest. Percona publishes the operator charts for every database
  # product from this one repository.
  helm_chart_repo = "https://percona.github.io/percona-helm-charts"
  helm_chart_name = "psmdb-operator"

  # Release name = metadata.name. The chart derives every resource name
  # from the release (Deployment, ServiceAccount, RBAC through its
  # fullname helper), so distinct release names keep multiple
  # namespace-scoped installations from colliding.
  release_name = var.metadata.name

  # The chart's fullname helper, which names the operator's ServiceAccount
  # (and its Deployment and Role): the release name when it already
  # contains the chart name, otherwise "<release>-psmdb-operator"; cut to
  # 63 characters with a trailing "-" trimmed. The module never sets
  # fullnameOverride or nameOverride, so this is the whole rule. Twin of
  # the Pulumi module's serviceAccountName.
  service_account_name = trimsuffix(substr(
    strcontains(local.release_name, local.helm_chart_name) ? local.release_name : "${local.release_name}-${local.helm_chart_name}",
    0, 63
  ), "-")

  # Chart version resolved to the pinned default when unset, so both
  # engines install the same chart whether or not the platform's
  # defaulting middleware ran — mirror of the Pulumi module's
  # DefaultChartVersion. Chart and operator versions move TOGETHER for
  # this chart (chart 1.24.0 ships operator 1.24.0); the chart pin
  # governs.
  chart_version = coalesce(try(var.spec.chart_version, null), "1.24.0")

  namespace = var.spec.namespace

  # Resource-identity labels stamped on the namespace this module creates
  # (never injected into the chart's own resources — Helm owns those).
  labels = merge(
    {
      "planton.ai/resource"      = "true"
      "planton.ai/resource-name" = var.metadata.name
      "planton.ai/resource-kind" = "KubernetesPerconaMongoOperator"
    },
    var.metadata.id != null && var.metadata.id != "" ? { "planton.ai/resource-id" = var.metadata.id } : {},
    var.metadata.org != null && var.metadata.org != "" ? { "planton.ai/organization" = var.metadata.org } : {},
    var.metadata.env != null && var.metadata.env != "" ? { "planton.ai/environment" = var.metadata.env } : {}
  )

  # ---- module-owned CRDs (the derive-branch contract for helm_crds.tf) ----
  # The chart ships its CustomResourceDefinitions only in its Helm-native
  # crds/ directory, which Helm installs once and never upgrades, and it
  # has no value that switches them. The generated helm_crds.tf therefore
  # renders the pinned chart with the release's own values and NO render
  # override: with no override the crds/ surface is the module's (the
  # primitive's ownership rule), so every definition the chart carries is
  # stamped and applied kept, ahead of the release, which installs with
  # skip_crds = true. This object is helm_crds.tf's input; the twin of the
  # Pulumi module's keptcrds.Args, every key present.
  helm_crds_args = {
    # crds.install false is the bring-your-own-CRDs arm (the CRDs are owned
    # elsewhere, a GitOps-managed bundle); the release still skips CRDs.
    # crds.keep_on_uninstall false lets a destroy take the CRDs with it.
    install           = try(var.spec.crds.install, null) == null ? true : var.spec.crds.install
    keep_on_uninstall = try(var.spec.crds.keep_on_uninstall, null) == null ? true : var.spec.crds.keep_on_uninstall

    # A typed kind knows its chart carries CRDs: a render that yields none
    # is a failure (the chart stopped shipping them), never a silent no-op.
    expect_crds = true

    version                  = local.chart_version
    version_field            = "spec.chart_version"
    downgrade_judged_by_kind = false

    chart = {
      repository   = local.helm_chart_repo
      name         = local.helm_chart_name
      release_name = local.release_name
      namespace    = local.namespace
      values       = local.helm_release_values

      # No override: the chart has no CRD switch; its crds/ directory is
      # the whole CRD surface, and the release skips it (main.tf).
      render_override = ""

      # No template gates on a served API version.
      api_versions       = []
      allow_helm_managed = false

      # Public repository, no set-style overrides.
      repository_username = ""
      repository_password = ""
      set                 = []
      set_sensitive       = []
    }
    bundle = null
  }

  # ---- watch scope ------------------------------------------------------------
  # Both arms of the watch render cluster-scoped RBAC in the chart (a
  # ClusterRole and binding for a namespace list as well as for
  # cluster-wide); the default renders a namespaced Role.
  watch_namespaces = [for ns in try(var.spec.watch.namespaces, []) : ns if ns != ""]

  # ---- workload identity annotations -------------------------------------
  # The chart creates the operator ServiceAccount; the identity annotation
  # rides serviceAccount.annotations beside the spec's own. AKS
  # additionally needs the azure.workload.identity/use pod label. Twin of
  # the Pulumi module's workloadIdentityAnnotations.
  workload_identity_annotations = merge(
    try(var.spec.workload_identity.gke, null) != null ? {
      "iam.gke.io/gcp-service-account" = var.spec.workload_identity.gke.service_account_email
    } : {},
    try(var.spec.workload_identity.eks, null) != null ? {
      "eks.amazonaws.com/role-arn" = var.spec.workload_identity.eks.role_arn
    } : {},
    try(var.spec.workload_identity.aks, null) != null ? merge(
      { "azure.workload.identity/client-id" = var.spec.workload_identity.aks.client_id },
      try(var.spec.workload_identity.aks.tenant_id, null) != null ? {
        "azure.workload.identity/tenant-id" = var.spec.workload_identity.aks.tenant_id
      } : {}
    ) : {}
  )
  service_account_annotations = merge(try(var.spec.service_account.annotations, {}), local.workload_identity_annotations)
  pod_labels = merge(
    try(var.spec.pod_labels, {}),
    try(var.spec.workload_identity.aks, null) != null ? { "azure.workload.identity/use" = "true" } : {}
  )

  # ---- Kubernetes-typed values (the exact core/v1 shapes) ---------------------
  # The spec carries these as Kubernetes' own types (core_v1_api.proto),
  # whose keys this module receives in proto spelling; each block below
  # writes them back under Kubernetes' keys, dropping what is unset, the
  # way the Pulumi module's specprojection.JSONKeys projection does. An
  # empty string is unset for a plain proto string; an optional field is
  # unset only when null.

  # SELinuxOptions, WindowsSecurityContextOptions, SeccompProfile and
  # AppArmorProfile appear in both security contexts; each context below
  # spells them out, because HCL has no functions.
  pod_security_context = try(var.spec.pod_security_context, null) == null ? null : {
    for k, v in {
      seLinuxOptions = try(var.spec.pod_security_context.se_linux_options, null) == null ? null : {
        for sk, sv in {
          user  = var.spec.pod_security_context.se_linux_options.user
          role  = var.spec.pod_security_context.se_linux_options.role
          type  = var.spec.pod_security_context.se_linux_options.type
          level = var.spec.pod_security_context.se_linux_options.level
        } : sk => sv if sv != null && sv != ""
      }
      windowsOptions = try(var.spec.pod_security_context.windows_options, null) == null ? null : {
        for wk, wv in {
          gmsaCredentialSpecName = var.spec.pod_security_context.windows_options.gmsa_credential_spec_name
          gmsaCredentialSpec     = var.spec.pod_security_context.windows_options.gmsa_credential_spec
          runAsUserName          = var.spec.pod_security_context.windows_options.run_as_user_name
          hostProcess            = var.spec.pod_security_context.windows_options.host_process
        } : wk => wv if wv != null
      }
      runAsUser                = var.spec.pod_security_context.run_as_user
      runAsGroup               = var.spec.pod_security_context.run_as_group
      runAsNonRoot             = var.spec.pod_security_context.run_as_non_root
      supplementalGroups       = length(var.spec.pod_security_context.supplemental_groups) > 0 ? var.spec.pod_security_context.supplemental_groups : null
      supplementalGroupsPolicy = var.spec.pod_security_context.supplemental_groups_policy
      fsGroup                  = var.spec.pod_security_context.fs_group
      sysctls                  = length(var.spec.pod_security_context.sysctls) > 0 ? [for s in var.spec.pod_security_context.sysctls : { name = s.name, value = s.value }] : null
      fsGroupChangePolicy      = var.spec.pod_security_context.fs_group_change_policy
      seccompProfile = try(var.spec.pod_security_context.seccomp_profile, null) == null ? null : {
        for pk, pv in {
          type             = var.spec.pod_security_context.seccomp_profile.type != "" ? var.spec.pod_security_context.seccomp_profile.type : null
          localhostProfile = var.spec.pod_security_context.seccomp_profile.localhost_profile
        } : pk => pv if pv != null
      }
      appArmorProfile = try(var.spec.pod_security_context.app_armor_profile, null) == null ? null : {
        for pk, pv in {
          type             = var.spec.pod_security_context.app_armor_profile.type != "" ? var.spec.pod_security_context.app_armor_profile.type : null
          localhostProfile = var.spec.pod_security_context.app_armor_profile.localhost_profile
        } : pk => pv if pv != null
      }
      seLinuxChangePolicy = var.spec.pod_security_context.se_linux_change_policy
    } : k => v if v != null
  }

  container_security_context = try(var.spec.security_context, null) == null ? null : {
    for k, v in {
      capabilities = try(var.spec.security_context.capabilities, null) == null ? null : {
        for ck, cv in {
          add  = length(var.spec.security_context.capabilities.add) > 0 ? var.spec.security_context.capabilities.add : null
          drop = length(var.spec.security_context.capabilities.drop) > 0 ? var.spec.security_context.capabilities.drop : null
        } : ck => cv if cv != null
      }
      privileged = var.spec.security_context.privileged
      seLinuxOptions = try(var.spec.security_context.se_linux_options, null) == null ? null : {
        for sk, sv in {
          user  = var.spec.security_context.se_linux_options.user
          role  = var.spec.security_context.se_linux_options.role
          type  = var.spec.security_context.se_linux_options.type
          level = var.spec.security_context.se_linux_options.level
        } : sk => sv if sv != null && sv != ""
      }
      windowsOptions = try(var.spec.security_context.windows_options, null) == null ? null : {
        for wk, wv in {
          gmsaCredentialSpecName = var.spec.security_context.windows_options.gmsa_credential_spec_name
          gmsaCredentialSpec     = var.spec.security_context.windows_options.gmsa_credential_spec
          runAsUserName          = var.spec.security_context.windows_options.run_as_user_name
          hostProcess            = var.spec.security_context.windows_options.host_process
        } : wk => wv if wv != null
      }
      runAsUser                = var.spec.security_context.run_as_user
      runAsGroup               = var.spec.security_context.run_as_group
      runAsNonRoot             = var.spec.security_context.run_as_non_root
      readOnlyRootFilesystem   = var.spec.security_context.read_only_root_filesystem
      allowPrivilegeEscalation = var.spec.security_context.allow_privilege_escalation
      procMount                = var.spec.security_context.proc_mount
      seccompProfile = try(var.spec.security_context.seccomp_profile, null) == null ? null : {
        for pk, pv in {
          type             = var.spec.security_context.seccomp_profile.type != "" ? var.spec.security_context.seccomp_profile.type : null
          localhostProfile = var.spec.security_context.seccomp_profile.localhost_profile
        } : pk => pv if pv != null
      }
      appArmorProfile = try(var.spec.security_context.app_armor_profile, null) == null ? null : {
        for pk, pv in {
          type             = var.spec.security_context.app_armor_profile.type != "" ? var.spec.security_context.app_armor_profile.type : null
          localhostProfile = var.spec.security_context.app_armor_profile.localhost_profile
        } : pk => pv if pv != null
      }
    } : k => v if v != null
  }

  # Node affinity: a NodeSelectorTerm is written the same way under the
  # required selector and under each preferred term.
  node_affinity = try(var.spec.affinity.node_affinity, null) == null ? null : {
    for k, v in {
      requiredDuringSchedulingIgnoredDuringExecution = try(var.spec.affinity.node_affinity.required_during_scheduling_ignored_during_execution, null) == null ? null : {
        nodeSelectorTerms = [
          for term in var.spec.affinity.node_affinity.required_during_scheduling_ignored_during_execution.node_selector_terms : {
            for tk, tv in {
              matchExpressions = length(term.match_expressions) > 0 ? [for r in term.match_expressions : { for rk, rv in { key = r.key, operator = r.operator != "" ? r.operator : null, values = length(r.values) > 0 ? r.values : null } : rk => rv if rv != null }] : null
              matchFields      = length(term.match_fields) > 0 ? [for r in term.match_fields : { for rk, rv in { key = r.key, operator = r.operator != "" ? r.operator : null, values = length(r.values) > 0 ? r.values : null } : rk => rv if rv != null }] : null
            } : tk => tv if tv != null
          }
        ]
      }
      preferredDuringSchedulingIgnoredDuringExecution = length(var.spec.affinity.node_affinity.preferred_during_scheduling_ignored_during_execution) == 0 ? null : [
        for p in var.spec.affinity.node_affinity.preferred_during_scheduling_ignored_during_execution : {
          for pk, pv in {
            weight = p.weight
            preference = {
              for tk, tv in {
                matchExpressions = length(p.preference.match_expressions) > 0 ? [for r in p.preference.match_expressions : { for rk, rv in { key = r.key, operator = r.operator != "" ? r.operator : null, values = length(r.values) > 0 ? r.values : null } : rk => rv if rv != null }] : null
                matchFields      = length(p.preference.match_fields) > 0 ? [for r in p.preference.match_fields : { for rk, rv in { key = r.key, operator = r.operator != "" ? r.operator : null, values = length(r.values) > 0 ? r.values : null } : rk => rv if rv != null }] : null
              } : tk => tv if tv != null
            }
          } : pk => pv if pv != null
        }
      ]
    } : k => v if v != null
  }

  # Pod affinity and anti-affinity share one shape; the for over both keys
  # writes each PodAffinityTerm once. A LabelSelector (the term's
  # labelSelector and namespaceSelector) is written the same way twice.
  pod_affinities = {
    for kind, src in {
      podAffinity     = try(var.spec.affinity.pod_affinity, null)
      podAntiAffinity = try(var.spec.affinity.pod_anti_affinity, null)
      } : kind => {
      for k, v in {
        requiredDuringSchedulingIgnoredDuringExecution = length(src.required_during_scheduling_ignored_during_execution) == 0 ? null : [
          for term in src.required_during_scheduling_ignored_during_execution : {
            for tk, tv in {
              labelSelector = term.label_selector == null ? null : {
                for lk, lv in {
                  matchLabels      = length(term.label_selector.match_labels) > 0 ? term.label_selector.match_labels : null
                  matchExpressions = length(term.label_selector.match_expressions) > 0 ? [for r in term.label_selector.match_expressions : { for rk, rv in { key = r.key, operator = r.operator, values = length(r.values) > 0 ? r.values : null } : rk => rv if rv != null }] : null
                } : lk => lv if lv != null
              }
              namespaces  = length(term.namespaces) > 0 ? term.namespaces : null
              topologyKey = term.topology_key
              namespaceSelector = term.namespace_selector == null ? null : {
                for lk, lv in {
                  matchLabels      = length(term.namespace_selector.match_labels) > 0 ? term.namespace_selector.match_labels : null
                  matchExpressions = length(term.namespace_selector.match_expressions) > 0 ? [for r in term.namespace_selector.match_expressions : { for rk, rv in { key = r.key, operator = r.operator, values = length(r.values) > 0 ? r.values : null } : rk => rv if rv != null }] : null
                } : lk => lv if lv != null
              }
              matchLabelKeys    = length(term.match_label_keys) > 0 ? term.match_label_keys : null
              mismatchLabelKeys = length(term.mismatch_label_keys) > 0 ? term.mismatch_label_keys : null
            } : tk => tv if tv != null
          }
        ]
        preferredDuringSchedulingIgnoredDuringExecution = length(src.preferred_during_scheduling_ignored_during_execution) == 0 ? null : [
          for p in src.preferred_during_scheduling_ignored_during_execution : {
            weight = p.weight
            podAffinityTerm = {
              for tk, tv in {
                labelSelector = p.pod_affinity_term.label_selector == null ? null : {
                  for lk, lv in {
                    matchLabels      = length(p.pod_affinity_term.label_selector.match_labels) > 0 ? p.pod_affinity_term.label_selector.match_labels : null
                    matchExpressions = length(p.pod_affinity_term.label_selector.match_expressions) > 0 ? [for r in p.pod_affinity_term.label_selector.match_expressions : { for rk, rv in { key = r.key, operator = r.operator, values = length(r.values) > 0 ? r.values : null } : rk => rv if rv != null }] : null
                  } : lk => lv if lv != null
                }
                namespaces  = length(p.pod_affinity_term.namespaces) > 0 ? p.pod_affinity_term.namespaces : null
                topologyKey = p.pod_affinity_term.topology_key
                namespaceSelector = p.pod_affinity_term.namespace_selector == null ? null : {
                  for lk, lv in {
                    matchLabels      = length(p.pod_affinity_term.namespace_selector.match_labels) > 0 ? p.pod_affinity_term.namespace_selector.match_labels : null
                    matchExpressions = length(p.pod_affinity_term.namespace_selector.match_expressions) > 0 ? [for r in p.pod_affinity_term.namespace_selector.match_expressions : { for rk, rv in { key = r.key, operator = r.operator, values = length(r.values) > 0 ? r.values : null } : rk => rv if rv != null }] : null
                  } : lk => lv if lv != null
                }
                matchLabelKeys    = length(p.pod_affinity_term.match_label_keys) > 0 ? p.pod_affinity_term.match_label_keys : null
                mismatchLabelKeys = length(p.pod_affinity_term.mismatch_label_keys) > 0 ? p.pod_affinity_term.mismatch_label_keys : null
              } : tk => tv if tv != null
            }
          }
        ]
      } : k => v if v != null
    } if src != null
  }

  affinity = try(var.spec.affinity, null) == null ? null : {
    for k, v in {
      nodeAffinity    = local.node_affinity
      podAffinity     = try(local.pod_affinities.podAffinity, null)
      podAntiAffinity = try(local.pod_affinities.podAntiAffinity, null)
    } : k => v if v != null
  }

  tolerations = length(try(var.spec.tolerations, [])) == 0 ? null : [
    for t in var.spec.tolerations : {
      for tk, tv in {
        key               = t.key != "" ? t.key : null
        operator          = t.operator
        value             = t.value != "" ? t.value : null
        effect            = t.effect
        tolerationSeconds = t.toleration_seconds
      } : tk => tv if tv != null
    }
  ]

  resources = try(var.spec.resources, null) == null ? null : {
    for k, v in {
      limits   = length(var.spec.resources.limits) > 0 ? var.spec.resources.limits : null
      requests = length(var.spec.resources.requests) > 0 ? var.spec.resources.requests : null
      claims = length(var.spec.resources.claims) > 0 ? [
        for c in var.spec.resources.claims : { for ck, cv in { name = c.name, request = c.request != "" ? c.request : null } : ck => cv if cv != null }
      ] : null
    } : k => v if v != null
  }

  host_aliases = length(try(var.spec.host_aliases, [])) == 0 ? null : [
    for h in var.spec.host_aliases : { for hk, hv in { ip = h.ip, hostnames = length(h.hostnames) > 0 ? h.hostnames : null } : hk => hv if hv != null }
  ]

  # ---- probe timing (merged by Helm over the chart's httpGet probe) ----------
  liveness_probe = try(var.spec.liveness_probe, null) == null ? null : {
    for k, v in {
      initialDelaySeconds           = var.spec.liveness_probe.initial_delay_seconds
      periodSeconds                 = var.spec.liveness_probe.period_seconds
      timeoutSeconds                = var.spec.liveness_probe.timeout_seconds
      successThreshold              = var.spec.liveness_probe.success_threshold
      failureThreshold              = var.spec.liveness_probe.failure_threshold
      terminationGracePeriodSeconds = var.spec.liveness_probe.termination_grace_period_seconds
    } : k => v if v != null
  }
  readiness_probe = try(var.spec.readiness_probe, null) == null ? null : {
    for k, v in {
      initialDelaySeconds           = var.spec.readiness_probe.initial_delay_seconds
      periodSeconds                 = var.spec.readiness_probe.period_seconds
      timeoutSeconds                = var.spec.readiness_probe.timeout_seconds
      successThreshold              = var.spec.readiness_probe.success_threshold
      failureThreshold              = var.spec.readiness_probe.failure_threshold
      terminationGracePeriodSeconds = var.spec.readiness_probe.termination_grace_period_seconds
    } : k => v if v != null
  }

  env_values = try(var.spec.env, null) == null ? null : {
    for k, v in {
      resyncPeriod             = var.spec.env.resync_period
      reconcileInterval        = var.spec.env.reconcile_interval
      backupReconcileInterval  = var.spec.env.backup_reconcile_interval
      restoreReconcileInterval = var.spec.env.restore_reconcile_interval
    } : k => v if v != ""
  }

  # The chart writes minAvailable / maxUnavailable unquoted, so "1" renders
  # as the number 1 and "50%" as a percentage.
  pod_disruption_budget = try(var.spec.pod_disruption_budget, null) == null ? null : {
    for k, v in {
      enabled        = var.spec.pod_disruption_budget.enabled ? true : null
      minAvailable   = var.spec.pod_disruption_budget.min_available != "" ? var.spec.pod_disruption_budget.min_available : null
      maxUnavailable = var.spec.pod_disruption_budget.max_unavailable != "" ? var.spec.pod_disruption_budget.max_unavailable : null
    } : k => v if v != null
  }

  # ---- image ------------------------------------------------------------------
  # The image override renders only the halves that are set — the chart
  # composes "<repository>:<tag>" itself, so an unset half keeps the
  # chart's default for it (repository
  # percona/percona-server-mongodb-operator; tag = the chart version).
  image_values = {
    for k, v in {
      repository = try(var.spec.image.repository, "") != "" ? var.spec.image.repository : null
      tag        = try(var.spec.image.tag, "") != "" ? var.spec.image.tag : null
      pullPolicy = try(var.spec.image.pull_policy, "") != "" ? var.spec.image.pull_policy : null
    } : k => v if v != null
  }

  service_account_values = {
    for k, v in {
      create      = try(var.spec.service_account.create, null)
      annotations = length(local.service_account_annotations) > 0 ? local.service_account_annotations : null
    } : k => v if v != null
  }

  # ---- typed chart values (twin of the Pulumi module's buildHelmValues) ------
  # Chart-default-matching values render only on divergence
  # (watchAllNamespaces, logStructured, disableTelemetry all default false
  # upstream), so the rendered values stay minimal on both engines.
  typed_values = {
    for k, v in {
      replicaCount         = try(var.spec.replicas, null)
      revisionHistoryLimit = try(var.spec.revision_history_limit, null)
      resources            = local.resources != null && length(local.resources) > 0 ? local.resources : null

      # Watch scope maps to two independent chart values: watchAllNamespaces
      # or a comma-joined namespace fence (watchNamespace). Spec CEL rules
      # make the two arms mutually exclusive, so at most one renders; both
      # unset means the operator watches its own namespace (the upstream
      # default). The chart's own createNamespace value (create the WATCHED
      # namespaces as kept objects nothing owns) is never rendered: watched
      # namespaces are KubernetesNamespace resources in the graph.
      watchAllNamespaces = try(var.spec.watch.cluster_wide, false) ? true : null
      watchNamespace     = length(local.watch_namespaces) > 0 ? join(",", local.watch_namespaces) : null

      # Rendered as a STRING to match the chart's own declared type (its
      # default is the string "1"); the deployment template quotes the
      # value into the MAX_CONCURRENT_RECONCILES environment variable
      # either way, and the string keeps both engines byte-identical with
      # the chart's values file.
      maxConcurrentReconciles = try(var.spec.max_concurrent_reconciles, null) != null ? tostring(var.spec.max_concurrent_reconciles) : null

      # logStructured matches the chart default (false) — rendered only
      # when on. logLevel renders whenever the spec carries a value.
      logStructured = try(var.spec.log.structured, false) ? true : null
      logLevel      = try(var.spec.log.level, null) != null && try(var.spec.log.level, "") != "" ? var.spec.log.level : null

      # Chart default false (telemetry on) — rendered only on explicit
      # opt-out.
      disableTelemetry = try(var.spec.disable_telemetry, false) ? true : null

      certManagerNamespace = try(var.spec.cert_manager_namespace, null)
      env                  = local.env_values != null && length(local.env_values) > 0 ? local.env_values : null

      serviceAccount = length(local.service_account_values) > 0 ? local.service_account_values : null
      rbac           = try(var.spec.rbac.create, null) != null ? { create = var.spec.rbac.create } : null

      annotations    = length(try(var.spec.annotations, {})) > 0 ? var.spec.annotations : null
      labels         = length(try(var.spec.labels, {})) > 0 ? var.spec.labels : null
      podAnnotations = length(try(var.spec.pod_annotations, {})) > 0 ? var.spec.pod_annotations : null
      podLabels      = length(local.pod_labels) > 0 ? local.pod_labels : null

      podSecurityContext = local.pod_security_context != null && length(local.pod_security_context) > 0 ? local.pod_security_context : null
      securityContext    = local.container_security_context != null && length(local.container_security_context) > 0 ? local.container_security_context : null

      nodeSelector = length(try(var.spec.node_selector, {})) > 0 ? var.spec.node_selector : null
      tolerations  = local.tolerations
      affinity     = local.affinity != null && length(local.affinity) > 0 ? local.affinity : null
      hostAliases  = local.host_aliases

      livenessProbe       = local.liveness_probe != null && length(local.liveness_probe) > 0 ? local.liveness_probe : null
      readinessProbe      = local.readiness_probe != null && length(local.readiness_probe) > 0 ? local.readiness_probe : null
      podDisruptionBudget = local.pod_disruption_budget != null && length(local.pod_disruption_budget) > 0 ? local.pod_disruption_budget : null

      # Pull secrets are the raw Kubernetes object list ([{name: ...}]) —
      # the chart pipes imagePullSecrets straight into the pod spec.
      imagePullSecrets = length(try(var.spec.image_pull_secrets, [])) > 0 ? [
        for s in var.spec.image_pull_secrets : { name = s.name }
      ] : null
      image = length(local.image_values) > 0 ? local.image_values : null
    } : k => v if v != null
  }

  # The values documents, merged in order by the provider (helm -f
  # semantics): the typed rendering first, the user's escape hatch last.
  # The release and the CRD render consume this one list.
  helm_release_values = concat(
    [yamlencode(local.typed_values)],
    try(var.spec.helm_values, "") != "" ? [var.spec.helm_values] : []
  )
}
