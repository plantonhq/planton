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
  description = "KubernetesFlagd specification"
  type = object({
    # Namespace to install into. Accepts a literal namespace name or a
    # reference to a KubernetesNamespace resource. ConfigMap sources and
    # referenced Secrets must live in this same namespace (pod volumes cannot
    # cross namespaces).
    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    namespace = string

    # When true, the namespace is created (with the standard Planton
    # governance labels) before installing and deleted with the resource.
    # When false, the namespace must already exist.
    create_namespace = optional(bool, false)

    # The flagd container: flagd's image, and every Kubernetes Container
    # setting at Kubernetes' own key. flagd's name, arguments and ports are the
    # module's, built from the settings below.
    container = optional(object({
      # flagd's image. Unset, Planton's pinned flagd release runs.
      image = optional(object({
        # Image repository.
        repository = optional(string)

        # Image tag (a flagd release, e.g. "v0.17.0").
        tag = optional(string)

        # Run the FIPS 140-3 build (the module appends `-fips` to the tag).
        fips = optional(bool, false)
      }))

      # Image pull policy. One of Always, Never, IfNotPresent. Defaults to Always
      # if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated.
      # More info:
      # https://kubernetes.io/docs/concepts/containers/images#updating-images
      image_pull_policy = optional(string)

      # Container's working directory. If not specified, the container runtime's
      # default will be used, which might be configured in the container image.
      # Cannot be updated.
      working_dir = optional(string, "")

      # Variables named FLAGD_* override flagd's own settings and are refused
      # here (use the typed fields). An S3 source reads AWS_REGION and its
      # credentials from here; an Azure Blob source needs AZURE_STORAGE_ACCOUNT,
      # or flagd fails to start.
      env = optional(object({
        # Individual environment variables (non-sensitive). Their values are
        # written into the pod spec, where anyone who can read the workload sees
        # them; a secret belongs in `secrets`, which the module keeps in a
        # Kubernetes Secret the container reads by reference.
        variables = optional(any, [])

        # Individual secret environment variables (sensitive).
        secrets = optional(list(object({
          # The environment variable name.
          name = string

          # The secret's value: on Planton a `$secret/<slug>` reference, resolved at deploy; on a
          # deploy without the platform, the literal. The module writes it into a Kubernetes Secret
          # and the environment variable references that Secret.
          value = optional(string)

          # Reference to a key within an existing Kubernetes Secret.
          secret_ref = optional(object({
            # The namespace of the Kubernetes Secret.
            # If not specified, defaults to the namespace where the component is deployed.
            # Note: Cross-namespace secret references may not be supported by all Helm charts.
            namespace = optional(string, "")

            # The name of the Kubernetes Secret.
            name = string

            # The key within the Kubernetes Secret that contains the value.
            key = string

            # If true, the env var is silently skipped when the Secret or key does not exist
            # (instead of blocking pod startup).
            optional = optional(bool, false)
          }))

          # Where the value lives in the external-secrets store the pod reads from
          # (WorkloadPod.secret_delivery.external_secret): the store's key, and the
          # property within it. Only meaningful when secrets reach the pod through
          # external-secrets -- the operator reads the value from the store itself,
          # so it never passes through whoever deploys the workload. On Planton, a
          # `$secret/<slug>` value in that mode is resolved to this location, never
          # to the value.
          remote_ref = optional(object({
            # The key the store's backend holds the secret under (an Azure Key Vault
            # secret name, an AWS Secrets Manager or GCP Secret Manager secret name, a
            # Vault or OpenBao path). Key names may contain '/', so the property is
            # never folded into it.
            key = string

            # One property within a structured entry: a JSON key in an AWS or GCP
            # secret, a field of a Vault or OpenBao entry. Empty takes the whole value.
            property = optional(string, "")
          }))
        })), [])

        # Bulk import of environment variables from ConfigMaps or Secrets.
        env_from = optional(list(object({
          # Optional prefix prepended to each imported key name.
          # For example, prefix "APP_" with key "PORT" produces env var "APP_PORT".
          prefix = optional(string, "")

          # Import all keys from a ConfigMap.
          config_map_ref = optional(object({
            # Name of the ConfigMap.
            name = string

            # If true, the ConfigMap is allowed to not exist without blocking pod startup.
            optional = optional(bool, false)
          }))

          # Import all keys from a Secret.
          secret_ref = optional(object({
            # Name of the Secret.
            name = string

            # If true, the Secret is allowed to not exist without blocking pod startup.
            optional = optional(bool, false)
          }))
        })), [])
      }))

      # Compute Resources required by this container. Cannot be updated. More info:
      # https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
      #
      # Unset, flagd runs with the sizing this field declares (requests 50m CPU
      # and 64Mi memory, limits 500m and 256Mi): flagd holds every flag in memory,
      # and these suit hundreds of flags at moderate traffic.
      resources = optional(any)

      # Resources resize policy for the container. This field cannot be set on
      # ephemeral containers.
      #
      # Requires the InPlacePodVerticalScaling feature gate on the cluster; a
      # cluster without it drops this field from the pod.
      resize_policy = optional(any, [])

      # `restartPolicy` defines the restart behavior of individual containers in a
      # pod. This overrides the pod-level restart policy. When this field is not
      # specified, the restart behavior is defined by the Pod's restart policy and
      # the container type. Additionally, setting the RestartPolicy as "Always" for
      # the init container will have the following effect: this init container will
      # be continually restarted on exit until all regular containers have
      # terminated. Once all regular containers have completed, all init containers
      # with restartPolicy "Always" will be shut down. This lifecycle differs from
      # normal init containers and is often referred to as a "sidecar" container.
      # Although this init container still starts in the init container sequence,
      # it does not wait for the container to complete before proceeding to the
      # next init container. Instead, the next init container starts immediately
      # after this init container is started, or after any startupProbe has
      # successfully completed.
      restart_policy = optional(string)

      # Represents a list of rules to be checked to determine if the container
      # should be restarted on exit. The rules are evaluated in order. Once a rule
      # matches a container exit condition, the remaining rules are ignored. If no
      # rule matches the container exit condition, the Container-level restart
      # policy determines the whether the container is restarted or not.
      # Constraints on the rules: - At most 20 rules are allowed. - Rules can have
      # the same action. - Identical rules are not forbidden in validations. When
      # rules are specified, container MUST set RestartPolicy explicitly even it if
      # matches the Pod's RestartPolicy.
      #
      # Requires the ContainerRestartRules feature gate on the cluster; a cluster
      # without it drops this field from the pod.
      restart_policy_rules = optional(any, [])

      # flagd mounts its own sources, CA certificates and TLS Secrets under the
      # volume names `source-<n>`, `grpc-ca-<n>`, `server-tls`, `otel-ca` and
      # `otel-tls`; a mount here takes any other name.
      volume_mounts = optional(any, [])

      # volumeDevices is the list of block devices to be used by the container.
      volume_devices = optional(any, [])

      # Periodic probe of container liveness. Container will be restarted if the
      # probe fails. Cannot be updated. More info:
      # https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
      #
      # Unset, flagd's own check runs: GET /healthz on the management port.
      liveness_probe = optional(any)

      # Periodic probe of container service readiness. Container will be removed
      # from service endpoints if the probe fails. Cannot be updated. More info:
      # https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
      #
      # Unset, flagd's own check runs: GET /readyz on the management port, which
      # answers ready only once every source has synced.
      readiness_probe = optional(any)

      # `startupProbe` indicates that the Pod has successfully initialized. If
      # specified, no other probes are executed until this completes successfully.
      # If this probe fails, the Pod will be restarted, just as if the
      # livenessProbe failed. This can be used to provide different probe
      # parameters at the beginning of a Pod's lifecycle, when it might take a long
      # time to load data or warm a cache, than during steady-state operation. This
      # cannot be updated. More info:
      # https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
      startup_probe = optional(any)

      # Actions that the management system should take in response to container
      # lifecycle events. Cannot be updated.
      lifecycle = optional(any)

      # Optional: Path at which the file to which the container's termination
      # message will be written is mounted into the container's filesystem. Message
      # written is intended to be brief final status, such as an assertion failure
      # message. Will be truncated by the node if greater than 4096 bytes. The
      # total message length across all containers will be limited to 12kb.
      # Defaults to /dev/termination-log. Cannot be updated.
      termination_message_path = optional(string, "")

      # Indicate how the termination message should be populated. File will use the
      # contents of terminationMessagePath to populate the container status message
      # on both success and failure. FallbackToLogsOnError will use the last chunk
      # of container log output if the termination message file is empty and the
      # container exited with an error. The log output is limited to 2048 bytes or
      # 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
      termination_message_policy = optional(string)

      # `securityContext` defines the security options the container should be run
      # with. If set, the fields of SecurityContext override the equivalent fields
      # of PodSecurityContext. More info:
      # https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
      security_context = optional(any)

      # Whether this container should allocate a buffer for stdin in the container
      # runtime. If this is not set, reads from stdin in the container will always
      # result in EOF. Default is false.
      stdin = optional(bool, false)

      # Whether the container runtime should close the stdin channel after it has
      # been opened by a single attach. When stdin is true the stdin stream will
      # remain open across multiple attach sessions. If stdinOnce is set to true,
      # stdin is opened on container start, is empty until the first client
      # attaches to stdin, and then remains open and accepts data until the client
      # disconnects, at which time stdin is closed and remains closed until the
      # container is restarted. If this flag is false, a container processes that
      # reads from stdin will never receive an EOF. Default is false.
      stdin_once = optional(bool, false)

      # Whether this container should allocate a TTY for itself, also requires
      # 'stdin' to be true. Default is false.
      tty = optional(bool, false)
    }))

    # flagd's pod: Kubernetes' own PodSpec under its own keys (scheduling,
    # security context, priority, DNS, init containers, extra volumes and the
    # rest), with the workload kinds' envelope: `serviceAccount` (an existing
    # account to run as; unset, the module creates flagd's own, see
    # `service_account`), `imagePullSecrets`, `imageRegistries`,
    # `secretDelivery`, and the pod's `labels` and `annotations`. The same
    # message a KubernetesDeployment's pod is, so a pod written for one pastes
    # into the other.
    pod = optional(object({
      # The ServiceAccount pods run as. Accepts a literal ServiceAccount name or a
      # reference to a KubernetesServiceAccount resource, so an infra chart deploys the
      # identity (with its workload-identity binding and pull secrets) and the workload
      # in one run. When omitted, pods run as the namespace's `default` ServiceAccount.
      # Permissions attach to this identity through KubernetesRbac grants; cloud access
      # federates through the identity's own workload_identity configuration.
      # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
      service_account = optional(string, "")

      # Docker-registry Secrets, declared BESIDE this workload, that the kubelet pulls
      # its images with. Each entry is a literal Secret name or a reference: by default a
      # KubernetesSecret (its `docker_config_json` arm) resolved at `spec.name`; a
      # KubernetesExternalSecret fed from a cloud secrets manager is named with an
      # explicit `kind` and `fieldPath: status.outputs.secret_name` (the name the
      # operator materializes).
      #
      # Three ways a private image gets pulled, and when to use each:
      # - Nothing declared — the cluster's own identity reaches the registry (EKS nodes
      #   to ECR, GKE nodes to Artifact Registry, AKS kubelet identity to ACR, DOKS
      #   registry integration). No Secret, no field.
      # - `image_registries` — the login belongs to this workload alone; the module owns
      #   the Secret.
      # - `image_pull_secrets` — the login is a resource beside the workload: share one
      #   Secret across workloads, or attach it once on the KubernetesServiceAccount the
      #   pods run as (then no entry is needed here).
      # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
      image_pull_secrets = optional(list(string), [])

      # Image registries this workload pulls from that need a login, with the login,
      # declared on the workload itself. List a registry here ONLY when it needs one: a
      # registry the cluster's own identity reaches (EKS nodes to ECR, GKE nodes to
      # Artifact Registry, AKS kubelet identity to ACR, DOKS registry integration) is not
      # listed at all.
      #
      # The module materializes the logins into ONE docker-registry Secret named
      # `<workload>-image-pull` in the workload's namespace — the twin of the
      # `<workload>-env-secrets` Secret it builds from the containers' `env.secrets` —
      # and attaches it to the pod beside `image_pull_secrets`. The Secret is created,
      # rolled, and destroyed with the workload and follows it into preview
      # environments. Use this when the login belongs to this workload alone; when
      # several workloads share a registry, declare the credential once (a
      # KubernetesSecret or a KubernetesExternalSecret) and name it in
      # `image_pull_secrets` or on the shared KubernetesServiceAccount.
      #
      # Example (YAML):
      # ```yaml
      # imageRegistries:
      #   - server: ghcr.io
      #     username: acme-pull-bot
      #     password: $secret/ghcr-pull-token
      # ```
      image_registries = optional(list(object({
        # Registry host as it appears in the image reference — "ghcr.io", "quay.io",
        # "123456789012.dkr.ecr.us-east-1.amazonaws.com". Docker Hub's login is keyed by
        # "https://index.docker.io/v1/", the one exception to the bare-host rule.
        server = string

        # Registry username — for GitHub Container Registry, the GitHub login of the token's owner.
        username = string

        # Password or access token for `username`. Never plaintext in a manifest: only a
        # `$secret/<slug>` reference to an organization secret is accepted, and the
        # runner resolves it inside your infrastructure at deploy time before the module
        # writes the Secret. Prefer a scoped read-only token (GHCR `read:packages`) over an
        # account password.
        password = string

        # Optional email some registries record on the login; most ignore it.
        email = optional(string, "")
      })), [])

      # How the containers' `env.secrets` reach the pod. Unset is a Kubernetes Secret:
      # the module writes every value into the workload's `<workload>-env-secrets`
      # Secret and the containers read it. With `external_secret`, the External Secrets
      # Operator reads each value from the named store's backend into a
      # `<workload>-env-external` Secret instead, so a value never passes through
      # whoever deploys the workload: each secret names where it lives
      # (`remoteRef`), or, on Planton, is a `$secret/<slug>` reference that Planton
      # resolves to where it lives in the organization's own vault -- never to the
      # value. Secrets from an existing Kubernetes Secret (`secretRef`) are read as
      # they are in either mode.
      #
      # Example (YAML):
      # ```yaml
      # secretDelivery:
      #   externalSecret:
      #     store:
      #       clusterSecretStore:
      #         name: team-vault
      # ```
      secret_delivery = optional(object({
        # The module writes each value into the workload's own Kubernetes Secret
        # (`<workload>-env-secrets`). The default.
        kubernetes_secret = optional(object({}))

        # The External Secrets Operator syncs each value from a store's backend into
        # `<workload>-env-external`. Requires the operator on the cluster
        # (KubernetesExternalSecretsOperator) and a store
        # (KubernetesClusterSecretStore or KubernetesSecretStore).
        external_secret = optional(object({
          # The store the operator reads every secret of this workload from.
          store = object({
            # A namespaced SecretStore in this secret's namespace, by name.
            secret_store = optional(object({
              # SecretStore name. Accepts a literal name or a reference to a
              # KubernetesSecretStore resource.
              # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
              name = string
            }))

            # A cluster-scoped ClusterSecretStore, by name.
            cluster_secret_store = optional(object({
              # ClusterSecretStore name. Accepts a literal name or a reference to a
              # KubernetesClusterSecretStore resource.
              # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
              name = string
            }))
          })

          # How often the operator re-reads the values (Go duration). Upstream default:
          # "1h". A rotated value reaches the pod's Secret within this interval; pods
          # read it on their next start.
          refresh_interval = optional(string)
        }))
      }))

      # Init containers, run to completion in order before app containers start.
      # Standard uses: schema migrations, config templating, waiting on dependencies.
      # A failing init container blocks the pod per its restart policy.
      init_containers = optional(any, [])

      # Extra labels stamped on the POD TEMPLATE (and therefore every pod), merged with
      # the workload's own selector and governance labels. This is where cross-cutting
      # markers pods must carry go — e.g. `azure.workload.identity/use: "true"` for AKS
      # workload identity, or mesh sidecar-injection toggles. Keys here must not collide
      # with the selector labels the module derives.
      labels = optional(map(string), {})

      # Extra annotations stamped on the pod template — e.g. prometheus.io scrape hints
      # or mesh proxy tuning. Changing pod-template annotations rolls pods, which is
      # also the idiomatic config-reload lever.
      annotations = optional(map(string), {})

      # List of volumes that can be mounted by containers belonging to the pod.
      # More info: https://kubernetes.io/docs/concepts/storage/volumes
      volumes = optional(any, [])

      # Optional duration in seconds the pod needs to terminate gracefully. May be
      # decreased in delete request. Value must be non-negative integer. The value
      # zero indicates stop immediately via the kill signal (no opportunity to shut
      # down). If this value is nil, the default grace period will be used instead.
      # The grace period is the duration in seconds after the processes running in
      # the pod are sent a termination signal and the time when the processes are
      # forcibly halted with a kill signal. Set this value longer than the expected
      # cleanup time for your process. Defaults to 30 seconds.
      termination_grace_period_seconds = optional(number)

      # Optional duration in seconds the pod may be active on the node relative to
      # StartTime before the system will actively try to mark it failed and kill
      # associated containers. Value must be a positive integer.
      active_deadline_seconds = optional(number)

      # Set DNS policy for the pod. Defaults to "ClusterFirst". Valid values are
      # 'ClusterFirstWithHostNet', 'ClusterFirst', 'Default' or 'None'. DNS
      # parameters given in DNSConfig will be merged with the policy selected with
      # DNSPolicy. To have DNS options set along with hostNetwork, you have to
      # specify DNS policy explicitly to 'ClusterFirstWithHostNet'.
      dns_policy = optional(string)

      # `nodeSelector` is a selector which must be true for the pod to fit on a
      # node. Selector which must match a node's labels for the pod to be scheduled
      # on that node. More info:
      # https://kubernetes.io/docs/concepts/configuration/assign-pod-node/
      node_selector = optional(map(string), {})

      # `automountServiceAccountToken` indicates whether a service account token
      # should be automatically mounted.
      automount_service_account_token = optional(bool)

      # `nodeName` indicates in which node this pod is scheduled. If empty, this
      # pod is a candidate for scheduling by the scheduler defined in
      # schedulerName. Once this field is set, the kubelet for this node becomes
      # responsible for the lifecycle of this pod. This field should not be used to
      # express a desire for the pod to be scheduled on a specific node.
      # https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/#nodename
      node_name = optional(string, "")

      # Host networking requested for this pod. Use the host's network namespace.
      # When using HostNetwork you should specify ports so the scheduler is aware.
      # When `hostNetwork` is true, specified `hostPort` fields in port definitions
      # must match `containerPort`, and unspecified `hostPort` fields in port
      # definitions are defaulted to match `containerPort`. Default to false.
      host_network = optional(bool, false)

      # Use the host's pid namespace. Optional: Default to false.
      host_pid = optional(bool, false)

      # Use the host's ipc namespace. Optional: Default to false.
      host_ipc = optional(bool, false)

      # Share a single process namespace between all of the containers in a pod.
      # When this is set containers will be able to view and signal processes from
      # other containers in the same pod, and the first process in each container
      # will not be assigned PID 1. HostPID and ShareProcessNamespace cannot both
      # be set. Optional: Default to false.
      share_process_namespace = optional(bool)

      # `securityContext` holds pod-level security attributes and common container
      # settings. Optional: Defaults to empty.  See type description for default
      # values of each field.
      security_context = optional(any)

      # Specifies the hostname of the Pod If not specified, the pod's hostname will
      # be set to a system-defined value.
      hostname = optional(string, "")

      # If specified, the fully qualified Pod hostname will be
      # "<hostname>.<subdomain>.<pod namespace>.svc.<cluster domain>". If not
      # specified, the pod will not have a domainname at all.
      subdomain = optional(string, "")

      # If specified, the pod's scheduling constraints.
      affinity = optional(any)

      # If specified, the pod will be dispatched by specified scheduler. If not
      # specified, the pod will be dispatched by default scheduler.
      scheduler_name = optional(string, "")

      # If specified, the pod's tolerations.
      tolerations = optional(any, [])

      # `hostAliases` is an optional list of hosts and IPs that will be injected
      # into the pod's hosts file if specified.
      host_aliases = optional(any, [])

      # If specified, indicates the pod's priority. "system-node-critical" and
      # "system-cluster-critical" are two special keywords which indicate the
      # highest priorities with the former being the highest priority. Any other
      # name must be defined by creating a PriorityClass object with that name. If
      # not specified, the pod priority will be default or zero if there is no
      # default.
      #
      # Defaults to a KubernetesPriorityClass reference (its priority_class_name
      # output); pass the literal name with `value:` for one Planton does not
      # manage.
      # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
      priority_class_name = optional(string, "")

      # The priority value. Various system components use this field to find the
      # priority of the pod. When Priority Admission Controller is enabled, it
      # prevents users from setting this field. The admission controller populates
      # this field from PriorityClassName. The higher the value, the higher the
      # priority.
      priority = optional(number)

      # Specifies the DNS parameters of a pod. Parameters specified here will be
      # merged to the generated DNS configuration based on DNSPolicy.
      dns_config = optional(any)

      # If specified, all readiness gates will be evaluated for pod readiness. A
      # pod is ready when all its containers are ready AND all conditions specified
      # in the readiness gates have status equal to "True" More info:
      # https://git.k8s.io/enhancements/keps/sig-network/580-pod-readiness-gates
      readiness_gates = optional(any, [])

      # `runtimeClassName` refers to a RuntimeClass object in the node.k8s.io
      # group, which should be used to run this pod.  If no RuntimeClass resource
      # matches the named class, the pod will not be run. If unset or empty, the
      # "legacy" RuntimeClass will be used, which is an implicit class with an
      # empty definition that uses the default runtime handler. More info:
      # https://git.k8s.io/enhancements/keps/sig-node/585-runtime-class
      runtime_class_name = optional(string)

      # `enableServiceLinks` indicates whether information about services should be
      # injected into pod's environment variables, matching the syntax of Docker
      # links. Optional: Defaults to true.
      enable_service_links = optional(bool)

      # `preemptionPolicy` is the Policy for preempting pods with lower priority.
      # One of Never, PreemptLowerPriority. When Priority Admission Controller is
      # enabled, it prevents users from setting this field. The admission
      # controller populates this field from PriorityClassName. Defaults to
      # PreemptLowerPriority if unset.
      preemption_policy = optional(string)

      # `overhead` represents the resource overhead associated with running a pod
      # for a given RuntimeClass. This field will be autopopulated at admission
      # time by the RuntimeClass admission controller. If the RuntimeClass
      # admission controller is enabled, overhead must not be set in Pod create
      # requests. The RuntimeClass admission controller will reject Pod create
      # requests which have the overhead already set. If RuntimeClass is configured
      # and selected in the PodSpec, Overhead will be set to the value defined in
      # the corresponding RuntimeClass, otherwise it will remain unset and treated
      # as zero. More info:
      # https://git.k8s.io/enhancements/keps/sig-node/688-pod-overhead/README.md
      overhead = optional(map(string), {})

      # `topologySpreadConstraints` describes how a group of pods ought to spread
      # across topology domains. Scheduler will schedule pods in a way which abides
      # by the constraints. All topologySpreadConstraints are ANDed.
      topology_spread_constraints = optional(any, [])

      # If true the pod's hostname will be configured as the pod's FQDN, rather
      # than the leaf name (the default). In Linux containers, this means setting
      # the FQDN in the hostname field of the kernel (the nodename field of struct
      # utsname). In Windows containers, this means setting the registry value of
      # hostname for the registry key
      # HKEY_LOCAL_MACHINE\\SYSTEM\\CurrentControlSet\\Services\\Tcpip\\Parameters
      # to FQDN. If a pod does not have FQDN, this has no effect. Default to false.
      set_hostname_as_fqdn = optional(bool)

      # Specifies the OS of the containers in the pod. Some pod and container
      # fields are restricted if this is set.
      #
      # If the OS field is set to linux, the following fields must be unset:
      # -securityContext.windowsOptions.
      #
      # If the OS field is set to windows, following fields must be unset: -
      # spec.hostPID - spec.hostIPC - spec.hostUsers - spec.resources -
      # spec.securityContext.appArmorProfile - spec.securityContext.seLinuxOptions
      # - spec.securityContext.seccompProfile - spec.securityContext.fsGroup -
      # spec.securityContext.fsGroupChangePolicy - spec.securityContext.sysctls -
      # spec.shareProcessNamespace - spec.securityContext.runAsUser -
      # spec.securityContext.runAsGroup - spec.securityContext.supplementalGroups -
      # spec.securityContext.supplementalGroupsPolicy -
      # spec.containers[*].securityContext.appArmorProfile -
      # spec.containers[*].securityContext.seLinuxOptions -
      # spec.containers[*].securityContext.seccompProfile -
      # spec.containers[*].securityContext.capabilities -
      # spec.containers[*].securityContext.readOnlyRootFilesystem -
      # spec.containers[*].securityContext.privileged -
      # spec.containers[*].securityContext.allowPrivilegeEscalation -
      # spec.containers[*].securityContext.procMount -
      # spec.containers[*].securityContext.runAsUser -
      # spec.containers[*].securityContext.runAsGroup.
      os = optional(any)

      # Use the host's user namespace. Optional: Default to true. If set to true or
      # not present, the pod will be run in the host user namespace, useful for
      # when the pod needs a feature only available to the host user namespace,
      # such as loading a kernel module with CAP_SYS_MODULE. When set to false, a
      # new userns is created for the pod. Setting false is useful for mitigating
      # container breakout vulnerabilities even allowing users to run their
      # containers as root without actually having root privileges on the host.
      host_users = optional(bool)

      # `schedulingGates` is an opaque list of values that if specified will block
      # scheduling the pod. If schedulingGates is not empty, the pod will stay in
      # the SchedulingGated state and the scheduler will not attempt to schedule
      # the pod.
      #
      # SchedulingGates can only be set at pod creation time, and be removed only
      # afterwards.
      scheduling_gates = optional(any, [])

      # `resourceClaims` defines which ResourceClaims must be allocated and
      # reserved before the Pod is allowed to start. The resources will be made
      # available to those containers which consume them by name.
      #
      # This is a stable field but requires that the DynamicResourceAllocation
      # feature gate is enabled.
      #
      # This field is immutable.
      resource_claims = optional(any, [])

      # `resources` is the total amount of CPU and Memory resources required by all
      # containers in the pod. It supports specifying Requests and Limits for
      # "cpu", "memory" and "hugepages-" resource names only. ResourceClaims are
      # not supported.
      #
      # This field enables fine-grained control over resource allocation for the
      # entire pod, allowing resource sharing among containers in a pod.
      #
      # This is an alpha field and requires enabling the PodLevelResources feature
      # gate.
      resources = optional(any)

      # `hostnameOverride` specifies an explicit override for the pod's hostname as
      # perceived by the pod. This field only specifies the pod's hostname and does
      # not affect its DNS records. When this field is set to a non-empty string: -
      # It takes precedence over the values set in `hostname` and `subdomain`. -
      # The Pod's hostname will be set to this value. - `setHostnameAsFQDN` must be
      # nil or set to false. - `hostNetwork` must be set to false.
      #
      # This field must be a valid DNS subdomain as defined in RFC 1123 and contain
      # at most 64 characters.
      #
      # Requires the HostnameOverride feature gate on the cluster; a cluster
      # without it drops this field from the pod.
      hostname_override = optional(string)

      # `schedulingGroup` provides a reference to the immediate scheduling runtime
      # grouping object that this Pod belongs to. This field is used by the
      # scheduler to identify the group and apply the correct group scheduling
      # policies. The association with a group also impacts other lifecycle aspects
      # of a Pod that are relevant in a wider context of scheduling like
      # preemption, resource attachment, etc. If not specified, the Pod is treated
      # as a single unit in all of these aspects. The group object referenced by
      # this field may not exist at the time the Pod is created. This field is
      # immutable, but a group object with the same name may be recreated with
      # different policies. Doing this during pod scheduling may result in the
      # placement not conforming to the expected policies.
      #
      # Requires the GenericWorkload feature gate on the cluster; a cluster without
      # it drops this field from the pod.
      scheduling_group = optional(any)

      # evictionResponders reference responders that react to Evictions based on
      # EvictionRequests. Responders should observe and communicate through the
      # Eviction Resource API to help with the graceful termination of a pod. The
      # responders are selected sequentially, according to their specified
      # priority.
      #
      # Responders should periodically report on an eviction progress by updating
      # the .status.responders[].heartbeatTime field of the Eviction object. If
      # this field is not updated within the heartbeat deadline defined by the
      # Eviction API (currently 20 minutes), the eviction is passed over to the
      # next responder with a lower priority. If there is no other responder, the
      # last default imperative-eviction.k8s.io/evictor responder with a priority
      # of 100 will evict the pod using the imperative Eviction API
      # (pods/<name>/eviction subresource).
      #
      # The maximum length of the responders list is 10. Responders are not
      # supported when the pod is part of a PodGroup (.spec.schedulingGroup is
      # set). This field can only be set on creation and is immutable afterwards.
      #
      # Requires the EvictionRequestAPI feature gate on the cluster; a cluster
      # without it drops this field from the pod.
      eviction_responders = optional(any, [])
    }))

    # How many flagd pods run, how they scale, how updates roll out, and how
    # many must survive disruptions. flagd is stateless (every replica reads
    # the same sources), so replicas add availability and evaluation
    # throughput.
    availability = optional(object({
      # Desired replica count. Set, it is the size every apply holds the
      # Deployment to. With `horizontal_pod_autoscaling` enabled, it is the
      # autoscaler's floor instead (1 when unset): the HPA owns the live count
      # and an apply never resets it. Unset without the inline autoscaler, the
      # size is left to Kubernetes or to an external autoscaler: it starts with
      # 1 pod, and an apply never changes the live count.
      replicas = optional(number)

      # Horizontal pod autoscaling on CPU and/or memory utilization. When
      # enabled, the module manages an HPA with `replicas` as the floor and
      # `max_replicas` as the ceiling.
      horizontal_pod_autoscaling = optional(object({
        # Enables the autoscaler.
        enabled = optional(bool, false)

        # Maximum replicas the autoscaler may scale to. Required when enabled;
        # must be at least the availability replica floor.
        max_replicas = optional(number, 0)

        # Target average CPU utilization percentage across replicas (e.g. 80).
        target_cpu_utilization_percent = optional(number)

        # Target average memory utilization as an absolute quantity per pod (e.g.
        # "200Mi").
        target_memory_utilization = optional(string, "")
      }))

      # How updates replace pods. Omit for the Kubernetes default
      # (RollingUpdate, 25% surge / 25% unavailable).
      strategy = optional(object({
        # "RollingUpdate" (default) replaces pods gradually per
        # max_surge/max_unavailable; "Recreate" kills every old pod before
        # starting new ones.
        type = optional(string, "")

        # Maximum pods below the desired count during a rolling update: a number
        # (0) or a percentage ("25%"). Ignored for Recreate.
        max_unavailable = optional(string, "")

        # Maximum pods above the desired count during a rolling update: a number
        # (1) or a percentage ("25%"). Ignored for Recreate.
        max_surge = optional(string, "")
      }))

      # PodDisruptionBudget guarding availability during voluntary disruptions
      # (node drains, cluster upgrades). It only protects availability when
      # more than one replica runs.
      pod_disruption_budget = optional(object({
        # Enables PDB creation.
        enabled = optional(bool, false)

        # Minimum pods that must stay available: a number (1) or a percentage
        # ("50%"). With max_unavailable also empty the budget keeps 1, which with
        # a single replica blocks every voluntary eviction (node drains wait), so
        # pair the budget with two or more replicas.
        min_available = optional(string, "")

        # Maximum pods that may be unavailable: a number or a percentage.
        # Mutually exclusive with min_available.
        max_unavailable = optional(string, "")
      }))

      # Seconds a new pod must stay ready before it counts as available during
      # rollouts.
      min_ready_seconds = optional(number)

      # How many old ReplicaSets are retained for rollback. Kubernetes defaults
      # to 10; 0 disables rollback entirely.
      revision_history_limit = optional(number)

      # Seconds a rollout may make no progress before it is marked failed.
      # Kubernetes defaults to 600.
      progress_deadline_seconds = optional(number)

      # Pauses rollouts: spec changes accumulate without creating new pods
      # until unpaused.
      paused = optional(bool, false)
    }))

    # Where flag definitions come from. When several sources define the same
    # flag key, the source listed later wins.
    sources = list(object({
      # A key of a ConfigMap in flagd's namespace, mounted as a directory -
      # the way to serve a KubernetesFlagdFlagFile.
      config_map = optional(object({
        # ConfigMap name, in flagd's namespace. Accepts a literal or a reference
        # to a KubernetesFlagdFlagFile (its rendered ConfigMap). The ConfigMap
        # must exist: a missing one keeps the pods from starting.
        # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
        config_map_name = string

        # ConfigMap data key holding the flag definitions; it must end in .json,
        # .yaml or .yml (flagd picks the parser from the extension). Accepts a
        # literal or a reference to the same KubernetesFlagdFlagFile (its
        # rendered key, `flags.flagd.json` unless the flag file says otherwise).
        # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
        key = string

        # How flagd notices edits: fsnotify (file events - flagd's choice inside
        # Kubernetes) or fileinfo (polls the file's metadata). Empty = flagd
        # picks (fsnotify in Kubernetes).
        watcher = optional(string, "")
      }))

      # A flag definition document served over HTTP(S), polled.
      http = optional(object({
        # URL of the flag definition document.
        url = string

        # The full Authorization header value (e.g. "Bearer <token>" or
        # "Basic <base64>").
        auth_header = optional(string, "")

        # Plain request headers.
        headers = optional(map(string), {})

        # Request headers carrying credentials. They may not repeat a plain
        # header.
        sensitive_headers = optional(map(string), {})

        # Poll interval in seconds (maximum 86400). Empty = 5.
        interval_seconds = optional(number)

        # Seed that offsets this source's poll schedule within the interval, so
        # this flagd does not poll in lockstep with other flagd deployments
        # reading the same document (every replica of one deployment shares the
        # seed and polls together). Empty = no offset.
        interval_seed = optional(string, "")

        # Request timeout in seconds. Empty = flagd's default.
        timeout_seconds = optional(number)

        # OAuth 2.0 client credentials: flagd fetches a token from token_url and
        # sends it as the Authorization header. Mutually exclusive with
        # auth_header.
        oauth = optional(object({
          # OAuth client id.
          client_id = string

          # OAuth client secret.
          client_secret = string

          # Token endpoint URL.
          token_url = string
        }))
      }))

      # A gRPC server implementing flagd's sync protocol (another flagd, or
      # a custom flag service).
      grpc = optional(object({
        # Target address: host:port, or an envoy://, dns://, uds:// or xds://
        # target.
        target = string

        # Connect with TLS.
        tls = optional(bool, false)

        # CA certificate for the TLS connection, read from an existing Secret in
        # flagd's namespace (mounted into the pod). Empty = the system trust
        # store.
        ca_cert_secret = optional(object({
          # The name of the Kubernetes Secret.
          name = optional(string, "")

          # The key within the Kubernetes Secret.
          key = optional(string, "")
        }))

        # Provider id sent to the server (servers may use it to identify the
        # connecting flagd).
        provider_id = optional(string, "")

        # Maximum message size in bytes. Empty = 4194304 (4 MB).
        max_msg_size = optional(number)

        # Experimental: each update replaces only the flag sets in its payload,
        # so flags from other flag sets accumulate.
        incremental_updates = optional(bool, false)

        # Plain gRPC metadata.
        headers = optional(map(string), {})

        # gRPC metadata carrying credentials. It may not repeat a plain header.
        sensitive_headers = optional(map(string), {})

        # Selector the server filters the synced flags by (`flagSetId=<id>` or
        # `source=<name>`). Empty = every flag the server offers.
        selector = optional(string, "")
      }))

      # A FeatureFlag custom resource of the OpenFeature Operator (the
      # operator's CRDs must be installed). The module grants flagd read
      # access to FeatureFlag resources in the named namespace.
      feature_flag = optional(object({
        # Namespace of the FeatureFlag resource. Empty = flagd's namespace.
        namespace = optional(string, "")

        # Name of the FeatureFlag resource.
        name = string
      }))

      # An object in a Google Cloud Storage bucket, polled (credentials from
      # workload identity or GOOGLE_APPLICATION_CREDENTIALS).
      google_storage = optional(object({
        # Bucket (GCS, S3) or container (Azure Blob).
        bucket = string

        # Object or blob name of the flag definitions. flagd picks the parser by
        # the extension (.json, .yaml or .yml, any case); a name without an
        # extension is parsed by the object's content type (application/json or
        # application/yaml).
        object = string

        # Poll interval in seconds (maximum 86400). Empty = 5.
        interval_seconds = optional(number)

        # Seed that offsets this source's poll schedule within the interval,
        # against other flagd deployments reading the same object. Empty = no
        # offset.
        interval_seed = optional(string, "")
      }))

      # A blob in Azure Blob Storage, polled (account and credentials from
      # the AZURE_STORAGE_* environment).
      azure_blob = optional(object({
        # Bucket (GCS, S3) or container (Azure Blob).
        bucket = string

        # Object or blob name of the flag definitions. flagd picks the parser by
        # the extension (.json, .yaml or .yml, any case); a name without an
        # extension is parsed by the object's content type (application/json or
        # application/yaml).
        object = string

        # Poll interval in seconds (maximum 86400). Empty = 5.
        interval_seconds = optional(number)

        # Seed that offsets this source's poll schedule within the interval,
        # against other flagd deployments reading the same object. Empty = no
        # offset.
        interval_seed = optional(string, "")
      }))

      # An object in an S3 bucket, polled (credentials from the standard AWS
      # SDK chain).
      s3 = optional(object({
        # Bucket (GCS, S3) or container (Azure Blob).
        bucket = string

        # Object or blob name of the flag definitions. flagd picks the parser by
        # the extension (.json, .yaml or .yml, any case); a name without an
        # extension is parsed by the object's content type (application/json or
        # application/yaml).
        object = string

        # Poll interval in seconds (maximum 86400). Empty = 5.
        interval_seconds = optional(number)

        # Seed that offsets this source's poll schedule within the interval,
        # against other flagd deployments reading the same object. Empty = no
        # offset.
        interval_seed = optional(string, "")
      }))
    }))

    # Listener ports, TLS and the Service.
    server = optional(object({
      # gRPC evaluation port (also serves Connect over HTTP).
      port = optional(number)

      # Management port: /healthz, /readyz and /metrics.
      management_port = optional(number)

      # Flag sync service port (gRPC, gRPC-Web and Connect), for in-process
      # providers.
      sync_port = optional(number)

      # OFREP port (OpenFeature Remote Evaluation Protocol over HTTP).
      ofrep_port = optional(number)

      # Serve the evaluation and sync listeners over TLS, from an existing
      # kubernetes.io/tls Secret in flagd's namespace (keys tls.crt and
      # tls.key; e.g. one a cert-manager Certificate maintains). The OFREP and
      # management listeners stay plain HTTP - terminate TLS for them at a
      # gateway.
      tls_secret_name = optional(string, "")

      # Service type: ClusterIP, NodePort or LoadBalancer.
      service_type = optional(string)
    }))

    # Evaluation behavior: static context, header-to-context mapping, CORS.
    evaluation = optional(object({
      # Static key-value pairs added to every evaluation context (e.g. the
      # environment name, for targeting).
      context_values = optional(map(string), {})

      # Request headers copied into the evaluation context: header name ->
      # context key (e.g. X-Tenant -> tenant).
      context_from_header = optional(map(string), {})

      # Origins allowed to call flagd from a browser (CORS). Empty = ANY origin
      # (flagd always installs its CORS handler, and an empty list allows
      # every origin) - list the origins to restrict browser access.
      cors_origins = optional(list(string), [])
    }))

    # The OFREP flag-change event stream (server-sent events on the OFREP
    # port).
    ofrep_sse = optional(object({
      # Serve the change-notification stream at /ofrep/v1/sse/{channel}.
      enabled = optional(bool)

      # Seconds after which clients close an idle stream.
      inactivity_delay_seconds = optional(number)

      # Public origin (scheme://host) advertised for the stream, when clients
      # reach flagd through a proxy or gateway. Empty = clients resolve it
      # against the OFREP base URL.
      public_url = optional(string, "")
    }))

    # The flag sync service in-process providers subscribe to.
    sync = optional(object({
      # Serve the flag configuration document over HTTP at /v1/flags on the
      # sync port.
      http_enabled = optional(bool)

      # Disable the sync service's metadata endpoint.
      disable_metadata = optional(bool, false)

      # Server-side deadline for sync and event streams (Go duration, e.g.
      # "1h"). Empty = no deadline.
      stream_deadline = optional(string, "")
    }))

    # Logging.
    log = optional(object({
      # Log format: json or console.
      format = optional(string)

      # Verbose debug logging.
      debug = optional(bool, false)
    }))

    # Metrics and traces.
    telemetry = optional(object({
      # Metrics exporter: prometheus (served on the management port) or otel
      # (pushed to otel_collector_uri). Empty = prometheus.
      metrics_exporter = optional(string, "")

      # gRPC URI of an OpenTelemetry collector for traces (and metrics when
      # metrics_exporter is otel). Empty = traces are not exported.
      otel_collector_uri = optional(string, "")

      # CA certificate the collector's TLS certificate is verified against,
      # read from an existing Secret in flagd's namespace (mounted into the
      # pod). Empty = the system trust store.
      otel_ca_cert_secret = optional(object({
        # The name of the Kubernetes Secret.
        name = optional(string, "")

        # The key within the Kubernetes Secret.
        key = optional(string, "")
      }))

      # Client certificate for mutual TLS with the collector: an existing
      # kubernetes.io/tls Secret in flagd's namespace (keys tls.crt and
      # tls.key).
      otel_client_tls_secret_name = optional(string, "")

      # How often the collector TLS files are reloaded (Go duration). Empty =
      # 1h.
      otel_reload_interval = optional(string, "")
    }))

    # Request size limits.
    limits = optional(object({
      # Maximum request body in bytes (HTTP 413 / 429 above it). 0 disables
      # the limit, which exposes flagd to memory exhaustion.
      max_request_body_bytes = optional(number)

      # Maximum request header size in bytes (HTTP 431 above it). 0 = Go's
      # built-in default (1 MiB).
      max_request_header_bytes = optional(number)
    }))

    # The ServiceAccount the module creates for flagd when `pod.serviceAccount`
    # names none. flagd runs as its own account, never `default`, because a
    # `feature_flag` source reads FeatureFlag resources through a Role bound to
    # it; with `pod.serviceAccount` set, that Role binds to the named account
    # instead.
    service_account = optional(object({
      # Annotations on the ServiceAccount the module creates - the cloud
      # workload-identity seam for the GCS, S3 and Azure Blob sources.
      annotations = optional(map(string), {})
    }))

    # Prometheus scraping of the management port.
    metrics = optional(object({
      # Create a ServiceMonitor for the management port (requires the
      # Prometheus Operator CRDs on the cluster; the apply FAILS without
      # them).
      service_monitor_enabled = optional(bool, false)

      # Labels on the ServiceMonitor, to match a Prometheus instance's
      # serviceMonitorSelector.
      service_monitor_labels = optional(map(string), {})
    }))
  })
}

variable "workload_object" {
  description = "The apps/v1 Deployment object Planton renders from the spec, applied verbatim"
  type        = any
}
