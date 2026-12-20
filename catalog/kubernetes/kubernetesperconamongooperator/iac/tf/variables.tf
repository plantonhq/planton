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
    resources = optional(object({
      # `limits` describes the maximum amount of compute resources allowed. More
      # info:
      # https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
      limits = optional(map(string), {})

      # `requests` describes the minimum amount of compute resources required. If
      # Requests is omitted for a container, it defaults to Limits if that is
      # explicitly specified, otherwise to an implementation-defined value.
      # Requests cannot exceed Limits. More info:
      # https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
      requests = optional(map(string), {})

      # `claims` lists the names of resources, defined in spec.resourceClaims, that
      # are used by this container.
      #
      # This field depends on the DynamicResourceAllocation feature gate.
      #
      # This field is immutable. It can only be set for containers.
      claims = optional(list(object({
        # `name` must match the name of one entry in pod.spec.resourceClaims of the
        # Pod where this field is used. It makes that resource available inside a
        # container.
        name = string

        # `request` is the name chosen for a request in the referenced claim. If
        # empty, everything from the claim is made available, otherwise only the
        # result of this request.
        request = optional(string, "")
      })), [])
    }))

    # Node selector for the operator pod.
    node_selector = optional(map(string), {})

    # Tolerations for the operator pod, in Kubernetes' own shape.
    tolerations = optional(list(object({
      # `key` is the taint key that the toleration applies to. Empty means match
      # all taint keys. If the key is empty, operator must be Exists; this
      # combination means to match all values and all keys.
      key = optional(string, "")

      # `operator` represents a key's relationship to the value. Valid operators
      # are Exists, Equal, Lt, and Gt. Defaults to Equal. Exists is equivalent to
      # wildcard for value, so that a pod can tolerate all taints of a particular
      # category. Lt and Gt perform numeric comparisons (requires feature gate
      # TaintTolerationComparisonOperators).
      operator = optional(string)

      # `value` is the taint value the toleration matches to. If the operator is
      # Exists, the value should be empty, otherwise just a regular string.
      value = optional(string, "")

      # `effect` indicates the taint effect to match. Empty means match all taint
      # effects. When specified, allowed values are NoSchedule, PreferNoSchedule
      # and NoExecute.
      effect = optional(string)

      # `tolerationSeconds` represents the period of time the toleration (which
      # must be of effect NoExecute, otherwise this field is ignored) tolerates the
      # taint. By default, it is not set, which means tolerate the taint forever
      # (do not evict). Zero and negative values will be treated as 0 (evict
      # immediately) by the system.
      toleration_seconds = optional(number)
    })), [])

    # Image-pull secrets (in the installation namespace) for pulling the
    # operator image from a private mirror. Each names a KubernetesSecret,
    # or a literal name with `value:` for one Planton does not manage.
    image_pull_secrets = optional(list(object({
      # `name` of the referent. This field is effectively required, but due to
      # backwards compatibility is allowed to be empty. Instances of this type with
      # an empty value here are almost certainly wrong. More info:
      # https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
      #
      # Defaults to a KubernetesSecret reference (its secret_name output); pass the
      # literal name with `value:` for one Planton does not manage.
      # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
      name = string
    })), [])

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
    pod_security_context = optional(object({
      # The SELinux context to be applied to all containers. If unspecified, the
      # container runtime will allocate a random SELinux context for each
      # container.  May also be set in SecurityContext.  If set in both
      # SecurityContext and PodSecurityContext, the value specified in
      # SecurityContext takes precedence for that container. Note that this field
      # cannot be set when spec.os.name is windows.
      se_linux_options = optional(object({
        # `user` is a SELinux user label that applies to the container.
        user = optional(string, "")

        # `role` is a SELinux role label that applies to the container.
        role = optional(string, "")

        # `type` is a SELinux type label that applies to the container.
        type = optional(string, "")

        # `level` is SELinux level label that applies to the container.
        level = optional(string, "")
      }))

      # The Windows specific settings applied to all containers. If unspecified,
      # the options within a container's SecurityContext will be used. If set in
      # both SecurityContext and PodSecurityContext, the value specified in
      # SecurityContext takes precedence. Note that this field cannot be set when
      # spec.os.name is linux.
      windows_options = optional(object({
        # `gmsaCredentialSpecName` is the name of the GMSA credential spec to use.
        gmsa_credential_spec_name = optional(string)

        # `gmsaCredentialSpec` is where the GMSA admission webhook
        # (https://github.com/kubernetes-sigs/windows-gmsa) inlines the contents of
        # the GMSA credential spec named by the GMSACredentialSpecName field.
        gmsa_credential_spec = optional(string)

        # The UserName in Windows to run the entrypoint of the container process.
        # Defaults to the user specified in image metadata if unspecified. May also
        # be set in PodSecurityContext. If set in both SecurityContext and
        # PodSecurityContext, the value specified in SecurityContext takes
        # precedence.
        run_as_user_name = optional(string)

        # `hostProcess` determines if a container should be run as a 'Host Process'
        # container. All of a Pod's containers must have the same effective
        # HostProcess value (it is not allowed to have a mix of HostProcess
        # containers and non-HostProcess containers). In addition, if HostProcess is
        # true then HostNetwork must also be set to true.
        host_process = optional(bool)
      }))

      # The UID to run the entrypoint of the container process. Defaults to user
      # specified in image metadata if unspecified. May also be set in
      # SecurityContext.  If set in both SecurityContext and PodSecurityContext,
      # the value specified in SecurityContext takes precedence for that container.
      # Note that this field cannot be set when spec.os.name is windows.
      run_as_user = optional(number)

      # The GID to run the entrypoint of the container process. Uses runtime
      # default if unset. May also be set in SecurityContext.  If set in both
      # SecurityContext and PodSecurityContext, the value specified in
      # SecurityContext takes precedence for that container. Note that this field
      # cannot be set when spec.os.name is windows.
      run_as_group = optional(number)

      # Indicates that the container must run as a non-root user. If true, the
      # Kubelet will validate the image at runtime to ensure that it does not run
      # as UID 0 (root) and fail to start the container if it does. If unset or
      # false, no such validation will be performed. May also be set in
      # SecurityContext.  If set in both SecurityContext and PodSecurityContext,
      # the value specified in SecurityContext takes precedence.
      run_as_non_root = optional(bool)

      # A list of groups applied to the first process run in each container, in
      # addition to the container's primary GID and fsGroup (if specified).  If the
      # SupplementalGroupsPolicy feature is enabled, the supplementalGroupsPolicy
      # field determines whether these are in addition to or instead of any group
      # memberships defined in the container image. If unspecified, no additional
      # groups are added, though group memberships defined in the container image
      # may still be used, depending on the supplementalGroupsPolicy field. Note
      # that this field cannot be set when spec.os.name is windows.
      supplemental_groups = optional(list(number), [])

      # Defines how supplemental groups of the first container processes are
      # calculated. Valid values are "Merge" and "Strict". If not specified,
      # "Merge" is used. (Alpha) Using the field requires the
      # SupplementalGroupsPolicy feature gate to be enabled and the container
      # runtime must implement support for this feature. Note that this field
      # cannot be set when spec.os.name is windows.
      supplemental_groups_policy = optional(string)

      # A special supplemental group that applies to all containers in a pod. Some
      # volume types allow the Kubelet to change the ownership of that volume to be
      # owned by the pod:
      #
      # 1. The owning GID will be the FSGroup 2. The setgid bit is set (new files
      # created in the volume will be owned by FSGroup) 3. The permission bits are
      # OR'd with rw-rw----.
      #
      # If unset, the Kubelet will not modify the ownership and permissions of any
      # volume. Note that this field cannot be set when spec.os.name is windows.
      fs_group = optional(number)

      # `sysctls` hold a list of namespaced sysctls used for the pod. Pods with
      # unsupported sysctls (by the container runtime) might fail to launch. Note
      # that this field cannot be set when spec.os.name is windows.
      sysctls = optional(list(object({
        # `name` of a property to set.
        name = string

        # `value` of a property to set.
        value = string
      })), [])

      # fsGroupChangePolicy defines behavior of changing ownership and permission
      # of the volume before being exposed inside Pod. This field will only apply
      # to volume types which support fsGroup based ownership(and permissions). It
      # will have no effect on ephemeral volume types such as: secret, configmaps
      # and emptydir. Valid values are "OnRootMismatch" and "Always". If not
      # specified, "Always" is used. Note that this field cannot be set when
      # spec.os.name is windows.
      fs_group_change_policy = optional(string)

      # The seccomp options to use by the containers in this pod. Note that this
      # field cannot be set when spec.os.name is windows.
      seccomp_profile = optional(object({
        # type indicates which kind of seccomp profile will be applied. Valid options
        # are:
        #
        # Localhost - a profile defined in a file on the node should be used.
        # RuntimeDefault - the container runtime default profile should be used.
        # Unconfined - no profile should be applied.
        type = optional(string, "")

        # localhostProfile indicates a profile defined in a file on the node should
        # be used. The profile must be preconfigured on the node to work. Must be a
        # descending path, relative to the kubelet's configured seccomp profile
        # location. Must be set if type is "Localhost". Must NOT be set for any other
        # type.
        localhost_profile = optional(string)
      }))

      # appArmorProfile is the AppArmor options to use by the containers in this
      # pod. Note that this field cannot be set when spec.os.name is windows.
      app_armor_profile = optional(object({
        # type indicates which kind of AppArmor profile will be applied. Valid
        # options are: Localhost - a profile pre-loaded on the node. RuntimeDefault -
        # the container runtime's default profile. Unconfined - no AppArmor
        # enforcement.
        type = optional(string, "")

        # localhostProfile indicates a profile loaded on the node that should be
        # used. The profile must be preconfigured on the node to work. Must match the
        # loaded name of the profile. Must be set if and only if type is "Localhost".
        localhost_profile = optional(string)
      }))

      # seLinuxChangePolicy defines how the container's SELinux label is applied to
      # all volumes used by the Pod. It has no effect on nodes that do not support
      # SELinux or to volumes does not support SELinux. Valid values are
      # "MountOption" and "Recursive".
      #
      # "Recursive" means relabeling of all files on all Pod volumes by the
      # container runtime. This may be slow for large volumes, but allows mixing
      # privileged and unprivileged Pods sharing the same volume on the same node.
      #
      # "MountOption" mounts all eligible Pod volumes with `-o context` mount
      # option. This requires all Pods that share the same volume to use the same
      # SELinux label. It is not possible to share the same volume among privileged
      # and unprivileged Pods. Eligible volumes are in-tree FibreChannel and iSCSI
      # volumes, and all CSI volumes whose CSI driver announces SELinux support by
      # setting spec.seLinuxMount: true in their CSIDriver instance. Other volumes
      # are always re-labelled recursively.
      #
      # If not specified, "MountOption" is used.
      #
      # This field affects only Pods that have SELinux label set, either in
      # PodSecurityContext or in SecurityContext of all containers.
      #
      # All Pods that use the same volume should use the same seLinuxChangePolicy,
      # otherwise some pods can get stuck in ContainerCreating state. Note that
      # this field cannot be set when spec.os.name is windows.
      #
      # Requires the SELinuxChangePolicy feature gate on the cluster; a cluster
      # without it drops this field from the pod.
      se_linux_change_policy = optional(string)
    }))

    # Security context for the operator container, in Kubernetes' own
    # shape. Empty = the chart's (none).
    security_context = optional(object({
      # The capabilities to add/drop when running containers. Defaults to the
      # default set of capabilities granted by the container runtime. Note that
      # this field cannot be set when spec.os.name is windows.
      capabilities = optional(object({
        # Added capabilities.
        add = optional(list(string), [])

        # Removed capabilities.
        drop = optional(list(string), [])
      }))

      # Run container in privileged mode. Processes in privileged containers are
      # essentially equivalent to root on the host. Defaults to false. Note that
      # this field cannot be set when spec.os.name is windows.
      privileged = optional(bool)

      # The SELinux context to be applied to the container. If unspecified, the
      # container runtime will allocate a random SELinux context for each
      # container.  May also be set in PodSecurityContext.  If set in both
      # SecurityContext and PodSecurityContext, the value specified in
      # SecurityContext takes precedence. Note that this field cannot be set when
      # spec.os.name is windows.
      se_linux_options = optional(object({
        # `user` is a SELinux user label that applies to the container.
        user = optional(string, "")

        # `role` is a SELinux role label that applies to the container.
        role = optional(string, "")

        # `type` is a SELinux type label that applies to the container.
        type = optional(string, "")

        # `level` is SELinux level label that applies to the container.
        level = optional(string, "")
      }))

      # The Windows specific settings applied to all containers. If unspecified,
      # the options from the PodSecurityContext will be used. If set in both
      # SecurityContext and PodSecurityContext, the value specified in
      # SecurityContext takes precedence. Note that this field cannot be set when
      # spec.os.name is linux.
      windows_options = optional(object({
        # `gmsaCredentialSpecName` is the name of the GMSA credential spec to use.
        gmsa_credential_spec_name = optional(string)

        # `gmsaCredentialSpec` is where the GMSA admission webhook
        # (https://github.com/kubernetes-sigs/windows-gmsa) inlines the contents of
        # the GMSA credential spec named by the GMSACredentialSpecName field.
        gmsa_credential_spec = optional(string)

        # The UserName in Windows to run the entrypoint of the container process.
        # Defaults to the user specified in image metadata if unspecified. May also
        # be set in PodSecurityContext. If set in both SecurityContext and
        # PodSecurityContext, the value specified in SecurityContext takes
        # precedence.
        run_as_user_name = optional(string)

        # `hostProcess` determines if a container should be run as a 'Host Process'
        # container. All of a Pod's containers must have the same effective
        # HostProcess value (it is not allowed to have a mix of HostProcess
        # containers and non-HostProcess containers). In addition, if HostProcess is
        # true then HostNetwork must also be set to true.
        host_process = optional(bool)
      }))

      # The UID to run the entrypoint of the container process. Defaults to user
      # specified in image metadata if unspecified. May also be set in
      # PodSecurityContext.  If set in both SecurityContext and PodSecurityContext,
      # the value specified in SecurityContext takes precedence. Note that this
      # field cannot be set when spec.os.name is windows.
      run_as_user = optional(number)

      # The GID to run the entrypoint of the container process. Uses runtime
      # default if unset. May also be set in PodSecurityContext.  If set in both
      # SecurityContext and PodSecurityContext, the value specified in
      # SecurityContext takes precedence. Note that this field cannot be set when
      # spec.os.name is windows.
      run_as_group = optional(number)

      # Indicates that the container must run as a non-root user. If true, the
      # Kubelet will validate the image at runtime to ensure that it does not run
      # as UID 0 (root) and fail to start the container if it does. If unset or
      # false, no such validation will be performed. May also be set in
      # PodSecurityContext.  If set in both SecurityContext and PodSecurityContext,
      # the value specified in SecurityContext takes precedence.
      run_as_non_root = optional(bool)

      # Whether this container has a read-only root filesystem. Default is false.
      # Note that this field cannot be set when spec.os.name is windows.
      read_only_root_filesystem = optional(bool)

      # `allowPrivilegeEscalation` controls whether a process can gain more
      # privileges than its parent process. This bool directly controls if the
      # no_new_privs flag will be set on the container process.
      # AllowPrivilegeEscalation is true always when the container is: 1) run as
      # Privileged 2) has CAP_SYS_ADMIN Note that this field cannot be set when
      # spec.os.name is windows.
      allow_privilege_escalation = optional(bool)

      # procMount denotes the type of proc mount to use for the containers. The
      # default value is Default which uses the container runtime defaults for
      # readonly paths and masked paths. Note that this field cannot be set when
      # spec.os.name is windows.
      proc_mount = optional(string)

      # The seccomp options to use by this container. If seccomp options are
      # provided at both the pod & container level, the container options override
      # the pod options. Note that this field cannot be set when spec.os.name is
      # windows.
      seccomp_profile = optional(object({
        # type indicates which kind of seccomp profile will be applied. Valid options
        # are:
        #
        # Localhost - a profile defined in a file on the node should be used.
        # RuntimeDefault - the container runtime default profile should be used.
        # Unconfined - no profile should be applied.
        type = optional(string, "")

        # localhostProfile indicates a profile defined in a file on the node should
        # be used. The profile must be preconfigured on the node to work. Must be a
        # descending path, relative to the kubelet's configured seccomp profile
        # location. Must be set if type is "Localhost". Must NOT be set for any other
        # type.
        localhost_profile = optional(string)
      }))

      # appArmorProfile is the AppArmor options to use by this container. If set,
      # this profile overrides the pod's appArmorProfile. Note that this field
      # cannot be set when spec.os.name is windows.
      app_armor_profile = optional(object({
        # type indicates which kind of AppArmor profile will be applied. Valid
        # options are: Localhost - a profile pre-loaded on the node. RuntimeDefault -
        # the container runtime's default profile. Unconfined - no AppArmor
        # enforcement.
        type = optional(string, "")

        # localhostProfile indicates a profile loaded on the node that should be
        # used. The profile must be preconfigured on the node to work. Must match the
        # loaded name of the profile. Must be set if and only if type is "Localhost".
        localhost_profile = optional(string)
      }))
    }))

    # Scheduling affinity for the operator pod, in Kubernetes' own shape.
    affinity = optional(object({
      # Describes node affinity scheduling rules for the pod.
      node_affinity = optional(object({
        # If the affinity requirements specified by this field are not met at
        # scheduling time, the pod will not be scheduled onto the node. If the
        # affinity requirements specified by this field cease to be met at some point
        # during pod execution (e.g. due to an update), the system may or may not try
        # to eventually evict the pod from its node.
        required_during_scheduling_ignored_during_execution = optional(object({
          # Required. A list of node selector terms. The terms are ORed.
          node_selector_terms = list(object({
            # A list of node selector requirements by node's labels.
            match_expressions = optional(list(object({
              # The label key that the selector applies to.
              key = string

              # Represents a key's relationship to a set of values. Valid operators are In,
              # NotIn, Exists, DoesNotExist. Gt, and Lt.
              operator = optional(string, "")

              # An array of string values. If the operator is In or NotIn, the values array
              # must be non-empty. If the operator is Exists or DoesNotExist, the values
              # array must be empty. If the operator is Gt or Lt, the values array must
              # have a single element, which will be interpreted as an integer. This array
              # is replaced during a strategic merge patch.
              values = optional(list(string), [])
            })), [])

            # A list of node selector requirements by node's fields.
            match_fields = optional(list(object({
              # The label key that the selector applies to.
              key = string

              # Represents a key's relationship to a set of values. Valid operators are In,
              # NotIn, Exists, DoesNotExist. Gt, and Lt.
              operator = optional(string, "")

              # An array of string values. If the operator is In or NotIn, the values array
              # must be non-empty. If the operator is Exists or DoesNotExist, the values
              # array must be empty. If the operator is Gt or Lt, the values array must
              # have a single element, which will be interpreted as an integer. This array
              # is replaced during a strategic merge patch.
              values = optional(list(string), [])
            })), [])
          }))
        }))

        # The scheduler will prefer to schedule pods to nodes that satisfy the
        # affinity expressions specified by this field, but it may choose a node that
        # violates one or more of the expressions. The node that is most preferred is
        # the one with the greatest sum of weights, i.e. for each node that meets all
        # of the scheduling requirements (resource request, requiredDuringScheduling
        # affinity expressions, etc.), compute a sum by iterating through the
        # elements of this field and adding "weight" to the sum if the node matches
        # the corresponding matchExpressions; the node(s) with the highest sum are
        # the most preferred.
        preferred_during_scheduling_ignored_during_execution = optional(list(object({
          # `weight` associated with matching the corresponding nodeSelectorTerm, in
          # the range 1-100.
          weight = number

          # A node selector term, associated with the corresponding weight.
          preference = object({
            # A list of node selector requirements by node's labels.
            match_expressions = optional(list(object({
              # The label key that the selector applies to.
              key = string

              # Represents a key's relationship to a set of values. Valid operators are In,
              # NotIn, Exists, DoesNotExist. Gt, and Lt.
              operator = optional(string, "")

              # An array of string values. If the operator is In or NotIn, the values array
              # must be non-empty. If the operator is Exists or DoesNotExist, the values
              # array must be empty. If the operator is Gt or Lt, the values array must
              # have a single element, which will be interpreted as an integer. This array
              # is replaced during a strategic merge patch.
              values = optional(list(string), [])
            })), [])

            # A list of node selector requirements by node's fields.
            match_fields = optional(list(object({
              # The label key that the selector applies to.
              key = string

              # Represents a key's relationship to a set of values. Valid operators are In,
              # NotIn, Exists, DoesNotExist. Gt, and Lt.
              operator = optional(string, "")

              # An array of string values. If the operator is In or NotIn, the values array
              # must be non-empty. If the operator is Exists or DoesNotExist, the values
              # array must be empty. If the operator is Gt or Lt, the values array must
              # have a single element, which will be interpreted as an integer. This array
              # is replaced during a strategic merge patch.
              values = optional(list(string), [])
            })), [])
          })
        })), [])
      }))

      # Describes pod affinity scheduling rules (e.g. co-locate this pod in the
      # same node, zone, etc. as some other pod(s)).
      pod_affinity = optional(object({
        # If the affinity requirements specified by this field are not met at
        # scheduling time, the pod will not be scheduled onto the node. If the
        # affinity requirements specified by this field cease to be met at some point
        # during pod execution (e.g. due to a pod label update), the system may or
        # may not try to eventually evict the pod from its node. When there are
        # multiple elements, the lists of nodes corresponding to each podAffinityTerm
        # are intersected, i.e. all terms must be satisfied.
        required_during_scheduling_ignored_during_execution = optional(list(object({
          # A label query over a set of resources, in this case pods. If it's null,
          # this PodAffinityTerm matches with no Pods.
          label_selector = optional(object({
            # matchLabels is a map of {key,value} pairs. A single {key,value} in the
            # matchLabels map is equivalent to an element of matchExpressions, whose key
            # field is "key", the operator is "In", and the values array contains only
            # "value". The requirements are ANDed.
            match_labels = optional(map(string), {})

            # matchExpressions is a list of label selector requirements. The requirements
            # are ANDed.
            match_expressions = optional(list(object({
              # key is the label key that the selector applies to.
              key = string

              # operator represents a key's relationship to a set of values. Valid
              # operators are In, NotIn, Exists and DoesNotExist.
              operator = string

              # values is an array of string values. If the operator is In or NotIn, the
              # values array must be non-empty. If the operator is Exists or DoesNotExist,
              # the values array must be empty. This array is replaced during a strategic
              # merge patch.
              values = optional(list(string), [])
            })), [])
          }))

          # namespaces specifies a static list of namespace names that the term applies
          # to. The term is applied to the union of the namespaces listed in this field
          # and the ones selected by namespaceSelector. null or empty namespaces list
          # and null namespaceSelector means "this pod's namespace".
          namespaces = optional(list(string), [])

          # This pod should be co-located (affinity) or not co-located (anti-affinity)
          # with the pods matching the labelSelector in the specified namespaces, where
          # co-located is defined as running on a node whose value of the label with
          # key topologyKey matches that of any node on which any of the selected pods
          # is running. Empty topologyKey is not allowed.
          topology_key = string

          # A label query over the set of namespaces that the term applies to. The term
          # is applied to the union of the namespaces selected by this field and the
          # ones listed in the namespaces field. null selector and null or empty
          # namespaces list means "this pod's namespace". An empty selector ({})
          # matches all namespaces.
          namespace_selector = optional(object({
            # matchLabels is a map of {key,value} pairs. A single {key,value} in the
            # matchLabels map is equivalent to an element of matchExpressions, whose key
            # field is "key", the operator is "In", and the values array contains only
            # "value". The requirements are ANDed.
            match_labels = optional(map(string), {})

            # matchExpressions is a list of label selector requirements. The requirements
            # are ANDed.
            match_expressions = optional(list(object({
              # key is the label key that the selector applies to.
              key = string

              # operator represents a key's relationship to a set of values. Valid
              # operators are In, NotIn, Exists and DoesNotExist.
              operator = string

              # values is an array of string values. If the operator is In or NotIn, the
              # values array must be non-empty. If the operator is Exists or DoesNotExist,
              # the values array must be empty. This array is replaced during a strategic
              # merge patch.
              values = optional(list(string), [])
            })), [])
          }))

          # `matchLabelKeys` is a set of pod label keys to select which pods will be
          # taken into consideration. The keys are used to lookup values from the
          # incoming pod labels, those key-value labels are merged with `labelSelector`
          # as `key in (value)` to select the group of existing pods which pods will be
          # taken into consideration for the incoming pod's pod (anti) affinity. Keys
          # that don't exist in the incoming pod labels will be ignored. The default
          # value is empty. The same key is forbidden to exist in both matchLabelKeys
          # and labelSelector. Also, matchLabelKeys cannot be set when labelSelector
          # isn't set.
          match_label_keys = optional(list(string), [])

          # `mismatchLabelKeys` is a set of pod label keys to select which pods will be
          # taken into consideration. The keys are used to lookup values from the
          # incoming pod labels, those key-value labels are merged with `labelSelector`
          # as `key notin (value)` to select the group of existing pods which pods will
          # be taken into consideration for the incoming pod's pod (anti) affinity.
          # Keys that don't exist in the incoming pod labels will be ignored. The
          # default value is empty. The same key is forbidden to exist in both
          # mismatchLabelKeys and labelSelector. Also, mismatchLabelKeys cannot be set
          # when labelSelector isn't set.
          mismatch_label_keys = optional(list(string), [])
        })), [])

        # The scheduler will prefer to schedule pods to nodes that satisfy the
        # affinity expressions specified by this field, but it may choose a node that
        # violates one or more of the expressions. The node that is most preferred is
        # the one with the greatest sum of weights, i.e. for each node that meets all
        # of the scheduling requirements (resource request, requiredDuringScheduling
        # affinity expressions, etc.), compute a sum by iterating through the
        # elements of this field and adding "weight" to the sum if the node has pods
        # which matches the corresponding podAffinityTerm; the node(s) with the
        # highest sum are the most preferred.
        preferred_during_scheduling_ignored_during_execution = optional(list(object({
          # weight associated with matching the corresponding podAffinityTerm, in the
          # range 1-100.
          weight = number

          # Required. A pod affinity term, associated with the corresponding weight.
          pod_affinity_term = object({
            # A label query over a set of resources, in this case pods. If it's null,
            # this PodAffinityTerm matches with no Pods.
            label_selector = optional(object({
              # matchLabels is a map of {key,value} pairs. A single {key,value} in the
              # matchLabels map is equivalent to an element of matchExpressions, whose key
              # field is "key", the operator is "In", and the values array contains only
              # "value". The requirements are ANDed.
              match_labels = optional(map(string), {})

              # matchExpressions is a list of label selector requirements. The requirements
              # are ANDed.
              match_expressions = optional(list(object({
                # key is the label key that the selector applies to.
                key = string

                # operator represents a key's relationship to a set of values. Valid
                # operators are In, NotIn, Exists and DoesNotExist.
                operator = string

                # values is an array of string values. If the operator is In or NotIn, the
                # values array must be non-empty. If the operator is Exists or DoesNotExist,
                # the values array must be empty. This array is replaced during a strategic
                # merge patch.
                values = optional(list(string), [])
              })), [])
            }))

            # namespaces specifies a static list of namespace names that the term applies
            # to. The term is applied to the union of the namespaces listed in this field
            # and the ones selected by namespaceSelector. null or empty namespaces list
            # and null namespaceSelector means "this pod's namespace".
            namespaces = optional(list(string), [])

            # This pod should be co-located (affinity) or not co-located (anti-affinity)
            # with the pods matching the labelSelector in the specified namespaces, where
            # co-located is defined as running on a node whose value of the label with
            # key topologyKey matches that of any node on which any of the selected pods
            # is running. Empty topologyKey is not allowed.
            topology_key = string

            # A label query over the set of namespaces that the term applies to. The term
            # is applied to the union of the namespaces selected by this field and the
            # ones listed in the namespaces field. null selector and null or empty
            # namespaces list means "this pod's namespace". An empty selector ({})
            # matches all namespaces.
            namespace_selector = optional(object({
              # matchLabels is a map of {key,value} pairs. A single {key,value} in the
              # matchLabels map is equivalent to an element of matchExpressions, whose key
              # field is "key", the operator is "In", and the values array contains only
              # "value". The requirements are ANDed.
              match_labels = optional(map(string), {})

              # matchExpressions is a list of label selector requirements. The requirements
              # are ANDed.
              match_expressions = optional(list(object({
                # key is the label key that the selector applies to.
                key = string

                # operator represents a key's relationship to a set of values. Valid
                # operators are In, NotIn, Exists and DoesNotExist.
                operator = string

                # values is an array of string values. If the operator is In or NotIn, the
                # values array must be non-empty. If the operator is Exists or DoesNotExist,
                # the values array must be empty. This array is replaced during a strategic
                # merge patch.
                values = optional(list(string), [])
              })), [])
            }))

            # `matchLabelKeys` is a set of pod label keys to select which pods will be
            # taken into consideration. The keys are used to lookup values from the
            # incoming pod labels, those key-value labels are merged with `labelSelector`
            # as `key in (value)` to select the group of existing pods which pods will be
            # taken into consideration for the incoming pod's pod (anti) affinity. Keys
            # that don't exist in the incoming pod labels will be ignored. The default
            # value is empty. The same key is forbidden to exist in both matchLabelKeys
            # and labelSelector. Also, matchLabelKeys cannot be set when labelSelector
            # isn't set.
            match_label_keys = optional(list(string), [])

            # `mismatchLabelKeys` is a set of pod label keys to select which pods will be
            # taken into consideration. The keys are used to lookup values from the
            # incoming pod labels, those key-value labels are merged with `labelSelector`
            # as `key notin (value)` to select the group of existing pods which pods will
            # be taken into consideration for the incoming pod's pod (anti) affinity.
            # Keys that don't exist in the incoming pod labels will be ignored. The
            # default value is empty. The same key is forbidden to exist in both
            # mismatchLabelKeys and labelSelector. Also, mismatchLabelKeys cannot be set
            # when labelSelector isn't set.
            mismatch_label_keys = optional(list(string), [])
          })
        })), [])
      }))

      # Describes pod anti-affinity scheduling rules (e.g. avoid putting this pod
      # in the same node, zone, etc. as some other pod(s)).
      pod_anti_affinity = optional(object({
        # If the anti-affinity requirements specified by this field are not met at
        # scheduling time, the pod will not be scheduled onto the node. If the
        # anti-affinity requirements specified by this field cease to be met at some
        # point during pod execution (e.g. due to a pod label update), the system may
        # or may not try to eventually evict the pod from its node. When there are
        # multiple elements, the lists of nodes corresponding to each podAffinityTerm
        # are intersected, i.e. all terms must be satisfied.
        required_during_scheduling_ignored_during_execution = optional(list(object({
          # A label query over a set of resources, in this case pods. If it's null,
          # this PodAffinityTerm matches with no Pods.
          label_selector = optional(object({
            # matchLabels is a map of {key,value} pairs. A single {key,value} in the
            # matchLabels map is equivalent to an element of matchExpressions, whose key
            # field is "key", the operator is "In", and the values array contains only
            # "value". The requirements are ANDed.
            match_labels = optional(map(string), {})

            # matchExpressions is a list of label selector requirements. The requirements
            # are ANDed.
            match_expressions = optional(list(object({
              # key is the label key that the selector applies to.
              key = string

              # operator represents a key's relationship to a set of values. Valid
              # operators are In, NotIn, Exists and DoesNotExist.
              operator = string

              # values is an array of string values. If the operator is In or NotIn, the
              # values array must be non-empty. If the operator is Exists or DoesNotExist,
              # the values array must be empty. This array is replaced during a strategic
              # merge patch.
              values = optional(list(string), [])
            })), [])
          }))

          # namespaces specifies a static list of namespace names that the term applies
          # to. The term is applied to the union of the namespaces listed in this field
          # and the ones selected by namespaceSelector. null or empty namespaces list
          # and null namespaceSelector means "this pod's namespace".
          namespaces = optional(list(string), [])

          # This pod should be co-located (affinity) or not co-located (anti-affinity)
          # with the pods matching the labelSelector in the specified namespaces, where
          # co-located is defined as running on a node whose value of the label with
          # key topologyKey matches that of any node on which any of the selected pods
          # is running. Empty topologyKey is not allowed.
          topology_key = string

          # A label query over the set of namespaces that the term applies to. The term
          # is applied to the union of the namespaces selected by this field and the
          # ones listed in the namespaces field. null selector and null or empty
          # namespaces list means "this pod's namespace". An empty selector ({})
          # matches all namespaces.
          namespace_selector = optional(object({
            # matchLabels is a map of {key,value} pairs. A single {key,value} in the
            # matchLabels map is equivalent to an element of matchExpressions, whose key
            # field is "key", the operator is "In", and the values array contains only
            # "value". The requirements are ANDed.
            match_labels = optional(map(string), {})

            # matchExpressions is a list of label selector requirements. The requirements
            # are ANDed.
            match_expressions = optional(list(object({
              # key is the label key that the selector applies to.
              key = string

              # operator represents a key's relationship to a set of values. Valid
              # operators are In, NotIn, Exists and DoesNotExist.
              operator = string

              # values is an array of string values. If the operator is In or NotIn, the
              # values array must be non-empty. If the operator is Exists or DoesNotExist,
              # the values array must be empty. This array is replaced during a strategic
              # merge patch.
              values = optional(list(string), [])
            })), [])
          }))

          # `matchLabelKeys` is a set of pod label keys to select which pods will be
          # taken into consideration. The keys are used to lookup values from the
          # incoming pod labels, those key-value labels are merged with `labelSelector`
          # as `key in (value)` to select the group of existing pods which pods will be
          # taken into consideration for the incoming pod's pod (anti) affinity. Keys
          # that don't exist in the incoming pod labels will be ignored. The default
          # value is empty. The same key is forbidden to exist in both matchLabelKeys
          # and labelSelector. Also, matchLabelKeys cannot be set when labelSelector
          # isn't set.
          match_label_keys = optional(list(string), [])

          # `mismatchLabelKeys` is a set of pod label keys to select which pods will be
          # taken into consideration. The keys are used to lookup values from the
          # incoming pod labels, those key-value labels are merged with `labelSelector`
          # as `key notin (value)` to select the group of existing pods which pods will
          # be taken into consideration for the incoming pod's pod (anti) affinity.
          # Keys that don't exist in the incoming pod labels will be ignored. The
          # default value is empty. The same key is forbidden to exist in both
          # mismatchLabelKeys and labelSelector. Also, mismatchLabelKeys cannot be set
          # when labelSelector isn't set.
          mismatch_label_keys = optional(list(string), [])
        })), [])

        # The scheduler will prefer to schedule pods to nodes that satisfy the
        # anti-affinity expressions specified by this field, but it may choose a node
        # that violates one or more of the expressions. The node that is most
        # preferred is the one with the greatest sum of weights, i.e. for each node
        # that meets all of the scheduling requirements (resource request,
        # requiredDuringScheduling anti-affinity expressions, etc.), compute a sum by
        # iterating through the elements of this field and subtracting "weight" from
        # the sum if the node has pods which matches the corresponding
        # podAffinityTerm; the node(s) with the highest sum are the most preferred.
        preferred_during_scheduling_ignored_during_execution = optional(list(object({
          # weight associated with matching the corresponding podAffinityTerm, in the
          # range 1-100.
          weight = number

          # Required. A pod affinity term, associated with the corresponding weight.
          pod_affinity_term = object({
            # A label query over a set of resources, in this case pods. If it's null,
            # this PodAffinityTerm matches with no Pods.
            label_selector = optional(object({
              # matchLabels is a map of {key,value} pairs. A single {key,value} in the
              # matchLabels map is equivalent to an element of matchExpressions, whose key
              # field is "key", the operator is "In", and the values array contains only
              # "value". The requirements are ANDed.
              match_labels = optional(map(string), {})

              # matchExpressions is a list of label selector requirements. The requirements
              # are ANDed.
              match_expressions = optional(list(object({
                # key is the label key that the selector applies to.
                key = string

                # operator represents a key's relationship to a set of values. Valid
                # operators are In, NotIn, Exists and DoesNotExist.
                operator = string

                # values is an array of string values. If the operator is In or NotIn, the
                # values array must be non-empty. If the operator is Exists or DoesNotExist,
                # the values array must be empty. This array is replaced during a strategic
                # merge patch.
                values = optional(list(string), [])
              })), [])
            }))

            # namespaces specifies a static list of namespace names that the term applies
            # to. The term is applied to the union of the namespaces listed in this field
            # and the ones selected by namespaceSelector. null or empty namespaces list
            # and null namespaceSelector means "this pod's namespace".
            namespaces = optional(list(string), [])

            # This pod should be co-located (affinity) or not co-located (anti-affinity)
            # with the pods matching the labelSelector in the specified namespaces, where
            # co-located is defined as running on a node whose value of the label with
            # key topologyKey matches that of any node on which any of the selected pods
            # is running. Empty topologyKey is not allowed.
            topology_key = string

            # A label query over the set of namespaces that the term applies to. The term
            # is applied to the union of the namespaces selected by this field and the
            # ones listed in the namespaces field. null selector and null or empty
            # namespaces list means "this pod's namespace". An empty selector ({})
            # matches all namespaces.
            namespace_selector = optional(object({
              # matchLabels is a map of {key,value} pairs. A single {key,value} in the
              # matchLabels map is equivalent to an element of matchExpressions, whose key
              # field is "key", the operator is "In", and the values array contains only
              # "value". The requirements are ANDed.
              match_labels = optional(map(string), {})

              # matchExpressions is a list of label selector requirements. The requirements
              # are ANDed.
              match_expressions = optional(list(object({
                # key is the label key that the selector applies to.
                key = string

                # operator represents a key's relationship to a set of values. Valid
                # operators are In, NotIn, Exists and DoesNotExist.
                operator = string

                # values is an array of string values. If the operator is In or NotIn, the
                # values array must be non-empty. If the operator is Exists or DoesNotExist,
                # the values array must be empty. This array is replaced during a strategic
                # merge patch.
                values = optional(list(string), [])
              })), [])
            }))

            # `matchLabelKeys` is a set of pod label keys to select which pods will be
            # taken into consideration. The keys are used to lookup values from the
            # incoming pod labels, those key-value labels are merged with `labelSelector`
            # as `key in (value)` to select the group of existing pods which pods will be
            # taken into consideration for the incoming pod's pod (anti) affinity. Keys
            # that don't exist in the incoming pod labels will be ignored. The default
            # value is empty. The same key is forbidden to exist in both matchLabelKeys
            # and labelSelector. Also, matchLabelKeys cannot be set when labelSelector
            # isn't set.
            match_label_keys = optional(list(string), [])

            # `mismatchLabelKeys` is a set of pod label keys to select which pods will be
            # taken into consideration. The keys are used to lookup values from the
            # incoming pod labels, those key-value labels are merged with `labelSelector`
            # as `key notin (value)` to select the group of existing pods which pods will
            # be taken into consideration for the incoming pod's pod (anti) affinity.
            # Keys that don't exist in the incoming pod labels will be ignored. The
            # default value is empty. The same key is forbidden to exist in both
            # mismatchLabelKeys and labelSelector. Also, mismatchLabelKeys cannot be set
            # when labelSelector isn't set.
            mismatch_label_keys = optional(list(string), [])
          })
        })), [])
      }))
    }))

    # Extra /etc/hosts entries for the operator pod, in Kubernetes' own
    # shape. Use them when cluster DNS does not resolve a private
    # S3-compatible endpoint: the operator itself contacts backup storage
    # (to verify and delete backups), and a name it cannot resolve leaves
    # backup deletion stuck.
    host_aliases = optional(list(object({
      # `ip` address of the host file entry.
      ip = string

      # `hostnames` for the above IP address.
      hostnames = optional(list(string), [])
    })), [])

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
