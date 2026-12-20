variable "metadata" {
  description = "Catalog object metadata"
  type = object({
    name        = string
    id          = optional(string, "")
    org         = optional(string, "")
    env         = optional(string, "")
    labels      = optional(map(string), {})
    annotations = optional(map(string), {})
    tags        = optional(list(string), [])
  })
}

variable "spec" {
  description = "KubernetesPerconaMongoOperator specification"
  type = object({
    # Namespace to install the operator into. Accepts a literal namespace
    # name or a reference to a KubernetesNamespace resource.
    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    namespace = string

    # When true, the namespace is created (with the standard Planton
    # governance labels) before installing and deleted with the resource.
    # When false, the namespace must already exist.
    create_namespace = optional(bool, false)

    # Helm chart version to install (e.g. "1.24.0" — chart and operator
    # versions move together for this chart; the chart pin governs). Raising
    # it applies the new release's definitions before the new operator
    # starts; lowering it below the definitions already on the cluster is
    # refused.
    chart_version = optional(string)

    # Operator replica count. Chart default: 1. Extra replicas are
    # leader-elected warm standbys for the OPERATOR itself — they add no
    # reconciliation throughput.
    replicas = optional(number)

    # What the operator watches. Omitted = its own namespace only (the
    # upstream default).
    watch = optional(object({
      # Watch every namespace in the cluster. Chart default: false.
      cluster_wide = optional(bool, false)

      # Watch exactly these namespaces. Each names a KubernetesNamespace, or a
      # literal name with `value:`; every one must exist before the operator
      # starts. Empty with cluster_wide false = the operator's own namespace
      # only.
      # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
      namespaces = optional(list(string), [])
    }))

    # Maximum number of PerconaServerMongoDB resources reconciled
    # concurrently. Chart default: 1. Raise on control planes managing
    # many databases.
    max_concurrent_reconciles = optional(number)

    # Operator logging.
    log = optional(object({
      # Emit structured (JSON) logs instead of the console encoder. Chart
      # default: false.
      structured = optional(bool, false)

      # Log level: DEBUG, INFO (the chart default), or ERROR.
      level = optional(string)
    }))

    # Disable Percona's anonymous telemetry (version and feature usage
    # pings to check.percona.com). Chart default: false (telemetry on).
    disable_telemetry = optional(bool, false)

    # Operator container resources, in Kubernetes' own shape (`limits`,
    # `requests`, `claims`). Empty = no requests or limits (the chart ships
    # none by default).
    resources = optional(any)

    # Node selector for the operator pod.
    node_selector = optional(map(string), {})

    # Tolerations for the operator pod, in Kubernetes' own shape.
    tolerations = optional(any, [])

    # Image-pull secrets (in the installation namespace) for pulling the
    # operator image from a private mirror. Each names a KubernetesSecret,
    # or a literal name with `value:` for one Planton does not manage.
    image_pull_secrets = optional(any, [])

    # Override the operator image (registry mirrors, air-gapped
    # clusters). Empty = the chart default
    # (percona/percona-server-mongodb-operator at the chart version).
    image = optional(object({
      # Image repository (e.g.
      # "my-mirror.example.com/percona-server-mongodb-operator").
      repository = optional(string, "")

      # Image tag. Empty = the chart version.
      tag = optional(string, "")

      # When the kubelet pulls the image: Always, IfNotPresent (the chart
      # default) or Never.
      pull_policy = optional(string, "")
    }))

    # Lifecycle of the module-owned custom resource definitions. Omitted =
    # applied from the pinned chart and kept when this resource is
    # destroyed.
    crds = optional(object({
      # Derive and apply the definitions from the pinned chart ahead of the
      # operator. Default TRUE. Set false ONLY when the definitions are owned
      # elsewhere (a GitOps-managed bundle): the operator still installs with
      # the chart's definitions skipped, and with the definitions absent it
      # cannot start, so this is a bring-your-own-CRDs arm, never a lighter
      # install.
      install = optional(bool)

      # Keep the definitions (and therefore every MongoDB cluster, backup,
      # restore and sync declared through them) when this resource is
      # destroyed. Default TRUE: deleting the definitions deletes every
      # PerconaServerMongoDB and the databases it runs, a destructive act that
      # must be an explicit false. A later reinstall re-adopts kept
      # definitions.
      keep_on_uninstall = optional(bool)
    }))

    # A cloud identity for the operator's own ServiceAccount, for keyless
    # access to backup storage. The operator itself reads the backup bucket
    # (it checks a backup exists before restoring from it, and deletes
    # backups whose PerconaServerMongoDBBackup is deleted with storage
    # deletion on), so a keyless backup needs the operator bound as well as
    # the database pods. GKE: the `iam.gke.io/gcp-service-account`
    # annotation; EKS: `eks.amazonaws.com/role-arn`; AKS:
    # `azure.workload.identity/client-id` (plus the
    # `azure.workload.identity/use` pod label the module adds). The cloud
    # side binds the ServiceAccount named in this resource's
    # `service_account_name` output, in its `namespace` output. Requires the
    # chart to create the ServiceAccount (`service_account.create`).
    workload_identity = optional(object({
      # GKE Workload Identity: annotate the ServiceAccount with a GCP service account email.
      gke = optional(object({
        # GCP service account email, e.g. "dns-manager@my-project.iam.gserviceaccount.com".
        # Applied as the `iam.gke.io/gcp-service-account` annotation. Accepts a literal
        # email or a reference to a GcpServiceAccount resource's output.
        # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
        service_account_email = string
      }))

      # EKS IRSA: annotate the ServiceAccount with an AWS IAM role ARN.
      eks = optional(object({
        # AWS IAM role ARN, e.g. "arn:aws:iam::123456789012:role/dns-manager".
        # Applied as the `eks.amazonaws.com/role-arn` annotation. Accepts a literal ARN
        # or a reference to an AwsIamRole resource's output.
        # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
        role_arn = string
      }))

      # Azure AD Workload Identity: annotate the ServiceAccount with an Entra application
      # (or user-assigned managed identity) client ID.
      aks = optional(object({
        # Client ID (GUID) of the user-assigned managed identity or Entra application.
        # Applied as the `azure.workload.identity/client-id` annotation. Accepts a literal
        # GUID or a reference to an AzureUserAssignedIdentity resource's output.
        # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
        client_id = string

        # Entra tenant ID (GUID). Optional: only needed for cross-tenant scenarios; when
        # omitted the azure-workload-identity webhook uses its default tenant. Applied as
        # the `azure.workload.identity/tenant-id` annotation when set. A secret store that
        # signs in as this ServiceAccount then leaves its own tenant empty: external-secrets
        # refuses a tenant named on both the store and the ServiceAccount.
        tenant_id = optional(string)
      }))
    }))

    # The operator's ServiceAccount.
    service_account = optional(object({
      # Create the ServiceAccount. Default TRUE. With false, a ServiceAccount
      # named as the `service_account_name` output must already exist in the
      # installation namespace (a KubernetesServiceAccount, which can carry
      # its own workload identity), or the operator pod is never created.
      create = optional(bool)

      # Annotations on the created ServiceAccount. `workload_identity` adds
      # its cloud's annotation beside these.
      annotations = optional(map(string), {})
    }))

    # The operator's RBAC.
    rbac = optional(object({
      # Create the Role (or ClusterRole, see `watch`) and its binding that the
      # operator needs. Default TRUE. With false, the operator's
      # ServiceAccount must be granted the chart's rules some other way, or
      # every reconcile fails with forbidden errors.
      create = optional(bool)
    }))

    # Annotations on the operator Deployment.
    annotations = optional(map(string), {})

    # Labels on the operator Deployment, beside the chart's own.
    labels = optional(map(string), {})

    # Annotations on the operator pod.
    pod_annotations = optional(map(string), {})

    # Labels on the operator pod, beside the chart's own (the chart's
    # selector labels always win).
    pod_labels = optional(map(string), {})

    # Pod-level security context for the operator pod, in Kubernetes' own
    # shape. Empty = the chart's (none).
    pod_security_context = optional(any)

    # Security context for the operator container, in Kubernetes' own
    # shape. Empty = the chart's (none).
    security_context = optional(any)

    # Scheduling affinity for the operator pod, in Kubernetes' own shape.
    affinity = optional(any)

    # Extra /etc/hosts entries for the operator pod, in Kubernetes' own
    # shape. Use them when cluster DNS does not resolve a private
    # S3-compatible endpoint: the operator itself contacts backup storage
    # (to verify and delete backups), and a name it cannot resolve leaves
    # backup deletion stuck.
    host_aliases = optional(any, [])

    # Timing of the operator's liveness probe. The probe itself (HTTP GET
    # /healthz on the container's `health` port) is the operator binary's
    # own endpoint and is not configurable; these fields tune only how
    # often and how patiently it is checked.
    liveness_probe = optional(object({
      # Seconds after the container starts before the first probe.
      # Kubernetes default: 0.
      initial_delay_seconds = optional(number)

      # Seconds between probes. Kubernetes default: 10.
      period_seconds = optional(number)

      # Seconds before a probe times out. Kubernetes default: 1.
      timeout_seconds = optional(number)

      # Consecutive successes for the probe to pass after a failure.
      # Kubernetes default: 1; it must be 1 for a liveness probe.
      success_threshold = optional(number)

      # Consecutive failures before the probe fails. Chart default: 3.
      failure_threshold = optional(number)

      # Seconds the pod gets to stop after a failed liveness probe before it
      # is killed. Kubernetes default: the pod's grace period.
      termination_grace_period_seconds = optional(number)
    }))

    # Timing of the operator's readiness probe (HTTP GET /readyz on the
    # `health` port, fixed by the operator binary).
    readiness_probe = optional(object({
      # Seconds after the container starts before the first probe.
      # Kubernetes default: 0.
      initial_delay_seconds = optional(number)

      # Seconds between probes. Kubernetes default: 10.
      period_seconds = optional(number)

      # Seconds before a probe times out. Kubernetes default: 1.
      timeout_seconds = optional(number)

      # Consecutive successes for the probe to pass after a failure.
      # Kubernetes default: 1; it must be 1 for a liveness probe.
      success_threshold = optional(number)

      # Consecutive failures before the probe fails. Chart default: 3.
      failure_threshold = optional(number)

      # Seconds the pod gets to stop after a failed liveness probe before it
      # is killed. Kubernetes default: the pod's grace period.
      termination_grace_period_seconds = optional(number)
    }))

    # Operator reconcile timing.
    env = optional(object({
      # How often the operator re-lists every watched resource.
      resync_period = optional(string, "")

      # How often a PerconaServerMongoDB is reconciled without a change.
      reconcile_interval = optional(string, "")

      # How often a running PerconaServerMongoDBBackup is reconciled.
      backup_reconcile_interval = optional(string, "")

      # How often a running PerconaServerMongoDBRestore is reconciled.
      restore_reconcile_interval = optional(string, "")
    }))

    # Namespace where cert-manager runs, for an operator that watches only
    # its own namespace or a namespace list (the operator issues database
    # TLS certificates through cert-manager when it is installed). Chart
    # default: "cert-manager". Not used by a cluster-wide operator, which
    # finds cert-manager itself, so it is refused beside
    # `watch.cluster_wide`.
    cert_manager_namespace = optional(string)

    # A PodDisruptionBudget for the operator. Omitted = none (the chart
    # default).
    pod_disruption_budget = optional(object({
      # Create the budget.
      enabled = optional(bool, false)

      # Pods that must stay available: a count ("1") or a percentage
      # ("50%").
      min_available = optional(string, "")

      # Pods that may be unavailable: a count ("1") or a percentage ("50%").
      max_unavailable = optional(string, "")
    }))

    # How many old ReplicaSets the operator Deployment keeps for rollback.
    # Kubernetes default: 10.
    revision_history_limit = optional(number)

    # Escape hatch: additional chart values as a YAML document, merged
    # LAST over everything the typed fields render (Helm `-f` semantics,
    # identical on both engines). For chart values a future chart adds
    # before this kind models them — never the substitute for a typed
    # field. Do not put secrets here.
    helm_values = optional(string, "")
  })
}
