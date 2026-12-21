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
  description = "KubernetesCronJob specification"
  type = object({
    # The namespace to run the CronJob in. Accepts a literal namespace name or a
    # reference to a KubernetesNamespace resource, so an infra chart creates the
    # namespace and the CronJob in one run.
    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    namespace = string

    # When true, the module creates the namespace if it does not exist. Leave false
    # when the namespace is owned by a KubernetesNamespace resource or pre-exists.
    create_namespace = optional(bool, false)

    # When to run, as a standard 5-field cron expression: minute (0-59),
    # hour (0-23), day of month (1-31), month (1-12), day of week (0-6, Sunday=0).
    # E.g. "0 3 * * *" is daily at 03:00, "0,15,30,45 * * * *" is every 15
    # minutes, "0 9 * * 1-5" is weekdays at 09:00. Use standard cron only —
    # @-style macros like "@daily" are not portable across controller versions.
    schedule = string

    # IANA time zone name the schedule is evaluated in, e.g. "America/New_York"
    # or "Asia/Kolkata". Unset means the schedule runs in the local time zone of
    # the cluster's kube-controller-manager — usually UTC, but not guaranteed, so
    # set this whenever the wall-clock time matters.
    time_zone = optional(string)

    # How many seconds late a run may start when its scheduled time was missed
    # (controller downtime, unschedulable cluster) before it counts as failed and
    # is skipped. Unset means no deadline — late runs start whenever possible.
    # Regardless of this setting, the controller gives up and stops scheduling
    # after 100 consecutive missed runs, so very frequent schedules benefit from
    # an explicit deadline to keep that counter bounded.
    starting_deadline_seconds = optional(number)

    # What happens when the next run comes due while the previous run is still
    # going. "Forbid" (default here): skip the new run — the previous one keeps
    # going. "Allow": run them concurrently. "Replace": cancel the running job
    # and start the new one. This default is deliberately safer than upstream
    # (Kubernetes defaults to Allow): overlapping cron runs are the classic
    # scheduled-workload incident — two backups writing the same target, two
    # migrations racing — so overlap is opt-in here.
    concurrency_policy = optional(string)

    # When true, the controller stops scheduling future runs. Jobs already
    # running are unaffected — this pauses the schedule, it does not stop work
    # in flight.
    suspend = optional(bool, false)

    # How many completed successful Jobs are retained (for logs and status
    # inspection). Kubernetes defaults to 3; 0 deletes each successful Job as
    # soon as it finishes.
    successful_jobs_history_limit = optional(number)

    # How many failed Jobs are retained. Kubernetes defaults to 1; keep at least
    # one so failure logs survive for post-mortems.
    failed_jobs_history_limit = optional(number)

    # The Job created at each scheduled run: its containers, pod configuration,
    # and batch controls (parallelism, retries, deadlines, failure and success
    # policies).
    job_template = object({
      # The containers of every run's pods: one main application container that
      # performs the work and any sidecars. All containers share the pod's network
      # namespace and volumes.
      container = object({
        # The main application container — the process that performs the scheduled
        # work and whose exit code decides the pod's success or failure. Its image is
        # the pipeline injection point.
        app = object({
          # The container's name, unique within the pod. Required for sidecars and init
          # containers (Kubernetes rejects unnamed containers); for the main app container the
          # module defaults it when omitted, so minimal manifests stay minimal. Must be a valid
          # DNS label: lowercase alphanumeric and hyphens, starting and ending alphanumeric.
          name = optional(string, "")

          # The container image, split into repository and tag so deployment pipelines can
          # inject a freshly built tag without rewriting the whole reference. A container
          # carries no pull credential of its own: the kubelet pulls every image in a pod
          # with the pod's pull secrets, so a private registry's login is declared once,
          # pod-wide — on `pod.image_registries` (the login itself) or `pod.image_pull_secrets`
          # (a Secret declared beside the workload), or on the ServiceAccount the pod runs as.
          image = object({
            # The repository of the image (e.g. "nginx" or "ghcr.io/acme/checkout").
            repo = optional(string, "")

            # The tag of the image (e.g. "1.27.1"). Pin a version; "latest" cannot be rolled back.
            tag = optional(string, "")

            # The image's content digest ("sha256:" and 64 lowercase hex characters), when
            # the container runs one exact build. Kubernetes pulls by the digest and ignores
            # the tag; to run a different tag, clear the digest. A build Planton runs
            # stamps it, so a deployment runs the image the build produced.
            digest = optional(string, "")
          })

          # Image pull policy. One of Always, Never, IfNotPresent. Defaults to Always
          # if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated.
          # More info:
          # https://kubernetes.io/docs/concepts/containers/images#updating-images
          image_pull_policy = optional(string)

          # Entrypoint array. Not executed within a shell. The container image's
          # ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME)
          # are expanded using the container's environment. If a variable cannot be
          # resolved, the reference in the input string will be unchanged. Double $$
          # are reduced to a single $, which allows for escaping the $(VAR_NAME)
          # syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)".
          # Escaped references will never be expanded, regardless of whether the
          # variable exists or not. Cannot be updated. More info:
          # https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
          command = optional(list(string), [])

          # Arguments to the entrypoint. The container image's CMD is used if this is
          # not provided. Variable references $(VAR_NAME) are expanded using the
          # container's environment. If a variable cannot be resolved, the reference in
          # the input string will be unchanged. Double $$ are reduced to a single $,
          # which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will
          # produce the string literal "$(VAR_NAME)". Escaped references will never be
          # expanded, regardless of whether the variable exists or not. Cannot be
          # updated. More info:
          # https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
          args = optional(list(string), [])

          # Container's working directory. If not specified, the container runtime's
          # default will be used, which might be configured in the container image.
          # Cannot be updated.
          working_dir = optional(string, "")

          # Network ports this container exposes. Purely informational to Kubernetes for plain
          # pod-to-pod traffic, but load-bearing here: named ports are referenced by probes,
          # and `service_port` drives the Service wiring on kinds that create one
          # (Deployment, StatefulSet).
          ports = optional(list(object({
            # Port name, e.g. "http", "grpc", "metrics". Must be a lowercase DNS label that
            # starts and ends alphanumeric. Named ports are referenced by probes and become the
            # Service port names on service-fronted kinds.
            name = string

            # The port number the container listens on (1–65535).
            container_port = number

            # `protocol` for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
            #
            # Unset, the cluster writes "TCP".
            protocol = optional(string)

            # Exposes the container port directly on the node's IP (hostPort). Chiefly a
            # DaemonSet pattern (node-level agents that must be reachable on every node);
            # on other kinds it constrains scheduling to one pod per node per port — prefer
            # a Service unless node-local reachability is the point.
            host_port = optional(number, 0)

            # What host IP to bind the external port to.
            host_ip = optional(string, "")

            # Application protocol hint (e.g. "http", "grpc", "https"). Propagated to the
            # Service port's appProtocol on service-fronted kinds, where meshes and L7 load
            # balancers use it to pick the right protocol handling.
            app_protocol = optional(string, "")

            # The port the workload's Kubernetes Service exposes for this container port.
            # Only meaningful on kinds that create a Service (Deployment, StatefulSet); other
            # kinds ignore it. E.g. containerPort 8080 with servicePort 80 serves the app on
            # the conventional port while the process binds an unprivileged one. External
            # exposure is composed separately with first-class ingress kinds referencing the
            # workload's exported Service handle — workloads never create ingress themselves.
            service_port = optional(number, 0)
          })), [])

          # Environment configuration: plain variables (with Kubernetes-native value sources
          # and Planton cross-resource references), secret variables (materialized into a
          # managed Kubernetes Secret), and bulk envFrom imports.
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

          # Volume mounts for this container. Each entry both declares the mount path and
          # carries its volume source (ConfigMap, Secret, HostPath, EmptyDir, or PVC); the
          # module derives the pod-level volume list from the union of all containers'
          # mounts, de-duplicating by name — so two containers sharing an EmptyDir simply
          # declare the same mount name and source.
          volume_mounts = optional(any, [])

          # volumeDevices is the list of block devices to be used by the container.
          volume_devices = optional(any, [])

          # Periodic probe of container liveness. Container will be restarted if the
          # probe fails. Cannot be updated. More info:
          # https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
          liveness_probe = optional(any)

          # Periodic probe of container service readiness. Container will be removed
          # from service endpoints if the probe fails. Cannot be updated. More info:
          # https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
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
        })

        # Sidecar containers running alongside the app in every run's pods — log
        # shippers, proxies. Sidecars are full containers: probes, mounts, security
        # context, and lifecycle hooks all apply. Each sidecar must be named.
        # WARNING: a Job pod only completes when ALL its containers exit — a sidecar
        # that never exits keeps every run from completing (and with
        # concurrency_policy "Forbid", blocks all future runs). Use
        # termination-aware sidecars, or have the app signal them to shut down when
        # its work is done.
        sidecars = optional(any, [])
      })

      # Pod-level configuration shared by every run's pods: identity
      # (ServiceAccount reference), init containers, scheduling, security
      # hardening, DNS, and termination behavior.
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

      # Maximum number of pods running at any one time within a run. The controller
      # runs fewer when the remaining work is smaller (completions minus
      # successes). Defaults to 1 — sequential execution; raise it to fan out
      # parallel batch work.
      parallelism = optional(number)

      # Number of successful pod completions required for each run's Job to
      # succeed. Defaults to 1. In Indexed mode this is also the number of
      # indexes — each pod is assigned an index from 0 to completions-1 and the Job
      # completes when every index has one successful pod.
      completions = optional(number)

      # How pod completions are tracked. "NonIndexed" (default): pods are
      # interchangeable and the Job completes after `completions` successes.
      # "Indexed": each pod receives a completion index (0 to completions-1,
      # exposed via the batch.kubernetes.io/job-completion-index annotation and the
      # pod hostname), so each pod can claim its own partition of the work — the
      # mode for parallel processing of partitioned data.
      completion_mode = optional(string)

      # Number of pod-failure retries before a run's Job is marked failed.
      # Kubernetes defaults to 6, with exponential back-off between retries. Note:
      # when backoff_limit_per_index is set, upstream stops counting failures
      # globally and this limit is effectively unlimited unless set explicitly.
      backoff_limit = optional(number)

      # Retry budget per completion index instead of per Job — one flaky partition
      # exhausts only its own retries rather than the whole run's. Indexed mode
      # only, and requires restart_policy "Never". Unset keeps the global
      # backoff_limit behavior.
      backoff_limit_per_index = optional(number)

      # Maximum number of indexes that may fail (exhaust their per-index retries)
      # before the run's Job is marked failed and terminated. Requires
      # backoff_limit_per_index. Unset lets every index run to its own outcome and
      # the Job completes with whatever mix of succeeded and failed indexes
      # results.
      max_failed_indexes = optional(number)

      # Hard wall-clock limit in seconds for each run's Job, counted from its
      # start time. When exceeded, all running pods are killed and the Job is
      # marked failed — regardless of remaining retries. Unset means no deadline.
      # Especially valuable on CronJobs with concurrency_policy "Forbid", where a
      # hung run silently blocks every subsequent run.
      active_deadline_seconds = optional(number)

      # Seconds after a run's Job finishes (success or failure) before the Job and
      # its pods are automatically deleted. 0 deletes immediately on finish; unset
      # leaves cleanup to the CronJob's history limits — the usual choice here,
      # since the history limits already bound retention.
      ttl_seconds_after_finished = optional(number)

      # What the kubelet does when a container in a run's pod exits non-zero:
      # "Never" (default) leaves the pod failed and lets the Job controller create
      # a replacement pod, keeping one pod per attempt for debugging; "OnFailure"
      # restarts the container in place, reusing the pod. "Always" is invalid for
      # Jobs — it would restart even successfully completed containers, so the Job
      # could never finish.
      restart_policy = optional(string)

      # Fine-grained handling of pod failures based on container exit codes or pod
      # conditions — e.g. fail a run immediately on a "misconfiguration" exit code,
      # or ignore failures caused by node disruption so they don't burn the retry
      # budget. Omit for the default behavior (every failure counts toward
      # backoff_limit).
      pod_failure_policy = optional(object({
        # Ordered rules; the first rule matching a pod failure decides its handling.
        rules = list(object({
          # What happens when the rule matches. "FailJob": the run's Job is marked
          # failed immediately and all running pods are terminated, ignoring
          # backoff_limit — for unrecoverable errors like misconfiguration. "Ignore":
          # the failure does not count toward backoff_limit and a replacement pod is
          # created — for infrastructure-caused failures like node disruption.
          # "Count": the default handling, the failure counts toward backoff_limit.
          # "FailIndex": only the pod's completion index is marked failed and not
          # retried — Indexed mode only, and requires backoff_limit_per_index.
          action = string

          # Trigger on container exit codes — e.g. exit code 42 meaning "bad input,
          # do not retry".
          on_exit_codes = optional(object({
            # Restricts the exit-code check to the named container (app, sidecar, or
            # init container). Empty matches any container in the pod.
            container_name = optional(string, "")

            # How exit codes relate to `values`: "In" matches when a failed container's
            # exit code is in the set; "NotIn" matches when it is not.
            operator = string

            # The exit codes checked against the operator. Must not contain duplicates,
            # and cannot contain 0 for the "In" operator — exit code 0 is success and is
            # excluded from the check.
            values = list(number)
          }))

          # Trigger on pod conditions — e.g. type "DisruptionTarget" to recognize
          # pods killed by node drains or preemption. The rule matches when at least
          # one pattern matches an actual pod condition.
          on_pod_conditions = optional(list(object({
            # The pod condition type to match, e.g. "DisruptionTarget" (pod terminated
            # by node drain, preemption, or taint eviction).
            type = string

            # The condition status that must be present for the match. Defaults to
            # "True" — the overwhelmingly common intent.
            status = optional(string)
          })), [])
        }))
      }))

      # Early-success criteria for Indexed runs — declare the Job succeeded once
      # the leading indexes (or enough indexes) finish, without waiting for every
      # index. Omit for the default behavior (success requires `completions`
      # successful pods).
      success_policy = optional(object({
        # Alternative success rules; the Job succeeds when any one of them is met.
        rules = list(object({
          # Indexes that must succeed, as comma-separated integers or ranges within
          # 0 to completions-1 — e.g. "0" (leader only) or "0-2,4".
          succeeded_indexes = optional(string, "")

          # Minimum number of succeeded indexes. When combined with succeeded_indexes,
          # only successes within that set are counted.
          succeeded_count = optional(number)
        }))
      }))

      # The controller that manages this Job. Kubernetes' Job controller
      # reconciles a Job with no value or the reserved
      # "kubernetes.io/job-controller", and skips any other value, so a
      # multi-cluster dispatcher (Kueue's MultiKueue, for example) can own the
      # Job. A domain-prefixed path ("acme.io/foo"), at most 63 characters.
      # Immutable.
      managed_by = optional(string)

      # When to create replacement pods: "TerminatingOrFailed" recreates a pod as
      # soon as it is terminating or failed; "Failed" waits until it has fully
      # terminated. With `pod_failure_policy` set, only "Failed" is allowed.
      # Kubernetes' default depends on that: "Failed" with a pod failure policy,
      # "TerminatingOrFailed" without one.
      pod_replacement_policy = optional(string)

      # Workload-aware scheduling for the Job's pods (alpha; the WorkloadWithJob
      # feature gate). Omit for standard pod-by-pod scheduling.
      scheduling = optional(object({
        # How the Job's pods may be disrupted: all together, or one at a time.
        # Immutable after creation.
        disruption_mode = optional(object({
          # All of the group's pods are disrupted together.
          all = optional(object({}))

          # Each pod may be disrupted independently.
          single = optional(object({}))
        }))

        # Resource claims the Job's pods share (at most 4). A pod consumes a shared
        # claim by declaring, in its own `resourceClaims`, a claim with the same
        # name that refers to the same ResourceClaim or ResourceClaimTemplate.
        # Immutable after creation.
        resource_claims = optional(list(object({
          # Uniquely identifies this claim inside the group. A DNS label.
          name = string

          # The name of a ResourceClaim in the same namespace.
          resource_claim_name = optional(string, "")

          # The name of a ResourceClaimTemplate in the same namespace.
          resource_claim_template_name = optional(string, "")
        })), [])

        # Scheduling constraints (such as topology) for the Job's pods. Immutable
        # after creation.
        scheduling_constraints = optional(object({
          # Topological placements for all of the group's pods. Unset requests none.
          topology = optional(list(object({
            # The node label naming the topology domain; every pod of the group lands
            # in the same domain instance (e.g. "topology.kubernetes.io/rack").
            key = string
          })), [])
        }))

        # The scheduling policy: exactly one of `basic` or `gang`. Immutable after
        # creation, except `gang.minCount`.
        scheduling_policy = optional(object({
          # Standard pod-by-pod scheduling.
          basic = optional(object({}))

          # All-or-nothing scheduling.
          gang = optional(object({
            # The minimum number of pods that must be scheduled together for the
            # scheduler to admit the group. Unset, the Job controller uses the Job's
            # parallelism.
            min_count = optional(number)
          }))
        }))
      }))

      # When true, each run's Job is created suspended: the Job controller creates
      # no pods until something sets it false (a queue controller such as Kueue
      # admitting it). Suspending a running Job deletes its active pods and resets
      # its start time, and with it the active_deadline_seconds timer. Not the
      # CronJob's own `suspend`, which stops new runs from being scheduled at all.
      suspend = optional(bool, false)

      # Extra labels stamped on each run's Job, merged under the workload's own
      # labels (a key in both keeps the workload's value). Where a label every Job
      # must carry goes, such as a Kueue queue name
      # (`kueue.x-k8s.io/queue-name`). Labels for the pods go in `pod.labels`.
      labels = optional(map(string), {})

      # Extra annotations stamped on each run's Job. Annotations for the pods go
      # in `pod.annotations`.
      annotations = optional(map(string), {})
    })
  })
}

variable "workload_object" {
  description = "The batch/v1 CronJob object Planton renders from the spec, applied verbatim"
  type        = any
}
