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
  description = "KubernetesGoFeatureFlag specification"
  type = object({
    # Namespace to install into. Accepts a literal namespace name or a
    # reference to a KubernetesNamespace resource. Secrets the relay reads
    # through `extra_env_from_secret` must live in this same namespace.
    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    namespace = string

    # When true, the namespace is created (with the standard Planton
    # governance labels) before installing and deleted with the resource.
    # When false, the namespace must already exist.
    create_namespace = optional(bool, false)

    # Helm chart version to install (e.g. "1.56.0" = GO Feature Flag
    # v1.56.0; the chart version and the relay version move together).
    # Versions must exist in the SERVED index at
    # https://charts.gofeatureflag.org.
    chart_version = optional(string)

    # Relay container image. Empty fields keep the chart's image, at the tag
    # matching chart_version.
    image = optional(object({
      # Image repository. The same images are mirrored at
      # ghcr.io/go-feature-flag/go-feature-flag (tags after v1.55.1).
      repository = optional(string)

      # Image tag. Empty = the tag matching chart_version (the chart's
      # appVersion). Set it only to run a relay version other than the
      # chart's.
      tag = optional(string, "")

      # Run the FIPS 140 build (the module appends `-fips` to the tag).
      fips = optional(bool, false)

      # Image pull policy: Always, IfNotPresent or Never.
      pull_policy = optional(string)

      # Names of existing image pull Secrets in the relay's namespace (for a
      # private mirror).
      pull_secret_names = optional(list(string), [])
    }))

    # Relay replicas. The relay is stateless (every replica polls the same
    # retrievers), so replicas add availability and evaluation throughput.
    # Ignored when hpa is enabled (the autoscaler owns the count).
    replicas = optional(number)

    # CPU and memory for the relay container. The relay holds every flag in
    # memory and evaluates in-process; these defaults suit hundreds of flags
    # at moderate traffic - raise memory for very large flag files and CPU
    # for heavy evaluation volume.
    resources = optional(object({
      # The resource limits for the container.
      # Specify the maximum amount of CPU and memory that the container can use.
      limits = optional(object({
        cpu    = optional(string, "")
        memory = optional(string, "")
      }))

      # The resource requests for the container.
      # Specify the minimum amount of CPU and memory that the container is guaranteed.
      requests = optional(object({
        cpu    = optional(string, "")
        memory = optional(string, "")
      }))
    }))

    # Horizontal pod autoscaling on CPU and memory utilization.
    hpa = optional(object({
      # Enable the HorizontalPodAutoscaler (replicas then belongs to the
      # autoscaler).
      enabled = optional(bool, false)

      # Minimum replicas.
      min_replicas = optional(number)

      # Maximum replicas. The platform default is 10 (the chart's own default
      # is 100).
      max_replicas = optional(number)

      # Target average CPU utilization percent.
      target_cpu_utilization_percent = optional(number)

      # Target average memory utilization percent. Empty = memory does not
      # drive scaling (CPU alone does).
      target_memory_utilization_percent = optional(number)
    }))

    # PodDisruptionBudget for voluntary disruptions (node drains, upgrades).
    pdb = optional(object({
      # Create the PodDisruptionBudget. It only protects availability when
      # more than one replica runs.
      enabled = optional(bool, false)

      # Minimum pods that must stay available during a voluntary disruption:
      # an integer ("1") or a percentage ("50%"). Empty with max_unavailable
      # also empty = 1.
      min_available = optional(string, "")

      # Maximum pods that may be unavailable during a voluntary disruption: an
      # integer or a percentage. Mutually exclusive with min_available.
      max_unavailable = optional(string, "")
    }))

    # HTTP listener, monitoring listener and Service shape.
    server = optional(object({
      # Port of the evaluation API: REST evaluation, OFREP, and the flag
      # configuration endpoint in-process providers sync from. Also the
      # Service port.
      port = optional(number)

      # Separate port for /health, /info and /metrics, so probes and scraping
      # never share the evaluation listener. The Service exposes it as the
      # `monitoring` port.
      monitoring_port = optional(number)

      # Service type: ClusterIP, NodePort or LoadBalancer. Keep ClusterIP and
      # compose a Gateway API route for external access.
      service_type = optional(string)
    }))

    # Relay log settings.
    log = optional(object({
      # Log level: debug, info, warn, error, dpanic, panic or fatal.
      level = optional(string)

      # Log format: json or logfmt.
      format = optional(string)
    }))

    # API keys guarding the relay's endpoints. Unset = NO authentication -
    # anyone who can reach the Service can evaluate every flag and read the
    # full flag configuration. Fine on a lab cluster, never in production.
    # In `flag_sets` mode each flag set carries its own evaluation keys;
    # `admin` keys here still guard the admin endpoints.
    authorized_keys = optional(object({
      # Keys allowed to call the admin endpoints (forcing a flag refresh,
      # reading the full configuration). Admin keys can also evaluate.
      admin = optional(list(string), [])

      # Keys allowed to evaluate flags and read the flag configuration (what
      # OpenFeature SDKs and in-process providers present).
      evaluation = optional(list(string), [])
    }))

    # One flag source served to every caller: its retrievers, change
    # notifiers and evaluation exporters.
    flag_source = optional(object({
      # Retrievers the flag files are read from. When several are listed, the
      # relay merges their flags and a later retriever wins on a flag both
      # define.
      retrievers = list(object({
        # A key of a ConfigMap, read through the Kubernetes API on every poll -
        # the way to serve a KubernetesGoFeatureFlagFlagFile. The module grants
        # the relay `get` on exactly this ConfigMap.
        config_map = optional(object({
          # ConfigMap name. Accepts a literal or a reference to a
          # KubernetesGoFeatureFlagFlagFile (its rendered ConfigMap); any ConfigMap
          # holding a GO Feature Flag flag file works.
          # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
          config_map_name = string

          # Key within the ConfigMap holding the flag file. Accepts a literal or a
          # reference to the same KubernetesGoFeatureFlagFlagFile (its rendered
          # key, `flags.goff.yaml` unless the flag file says otherwise).
          # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
          key = string

          # Namespace of the ConfigMap. Empty = the relay's own namespace. The
          # module grants the read in whichever namespace this names.
          # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
          namespace = optional(string, "")
        }))

        # A flag file served over HTTP(S).
        http = optional(object({
          # URL of the flag file.
          url = string

          # HTTP method, upper case (e.g. GET or POST). Empty = GET.
          method = optional(string, "")

          # Request body (for POST/PUT/PATCH endpoints).
          body = optional(string, "")

          # Plain request headers. Repeat a header by joining its values with
          # ", " (equivalent on the wire).
          headers = optional(map(string), {})

          # Request headers carrying credentials (e.g. Authorization). Header names
          # may not contain "_" and may not repeat a plain header; the module
          # checks both at deploy time.
          sensitive_headers = optional(map(string), {})

          # Request timeout in milliseconds. Empty = 10000.
          timeout_ms = optional(number)
        }))

        # A flag file in a GitHub repository.
        github = optional(object({
          # Repository as `owner/name` (GitLab: the project path, groups
          # included).
          repository_slug = string

          # Path of the flag file in the repository.
          path = string

          # Branch to read. Empty = main.
          branch = optional(string, "")

          # Access token. Required for private repositories; also lifts the
          # provider's anonymous rate limit, which a short polling interval
          # otherwise exhausts.
          token = optional(string, "")

          # API base URL for a self-hosted server (GitHub Enterprise, a GitLab or
          # Bitbucket instance). Empty = the public service.
          base_url = optional(string, "")

          # Request timeout in milliseconds. Empty = 10000.
          timeout_ms = optional(number)
        }))

        # A flag file in a GitLab repository.
        gitlab = optional(object({
          # Repository as `owner/name` (GitLab: the project path, groups
          # included).
          repository_slug = string

          # Path of the flag file in the repository.
          path = string

          # Branch to read. Empty = main.
          branch = optional(string, "")

          # Access token. Required for private repositories; also lifts the
          # provider's anonymous rate limit, which a short polling interval
          # otherwise exhausts.
          token = optional(string, "")

          # API base URL for a self-hosted server (GitHub Enterprise, a GitLab or
          # Bitbucket instance). Empty = the public service.
          base_url = optional(string, "")

          # Request timeout in milliseconds. Empty = 10000.
          timeout_ms = optional(number)
        }))

        # A flag file in a Bitbucket repository.
        bitbucket = optional(object({
          # Repository as `owner/name` (GitLab: the project path, groups
          # included).
          repository_slug = string

          # Path of the flag file in the repository.
          path = string

          # Branch to read. Empty = main.
          branch = optional(string, "")

          # Access token. Required for private repositories; also lifts the
          # provider's anonymous rate limit, which a short polling interval
          # otherwise exhausts.
          token = optional(string, "")

          # API base URL for a self-hosted server (GitHub Enterprise, a GitLab or
          # Bitbucket instance). Empty = the public service.
          base_url = optional(string, "")

          # Request timeout in milliseconds. Empty = 10000.
          timeout_ms = optional(number)
        }))

        # A flag file in an S3 bucket (credentials from the standard AWS SDK
        # chain: workload identity, or AWS_* variables).
        s3 = optional(object({
          # Bucket name.
          bucket = string

          # Object key of the flag file.
          item = string
        }))

        # A flag file in a Google Cloud Storage bucket (credentials from
        # workload identity or GOOGLE_APPLICATION_CREDENTIALS).
        google_storage = optional(object({
          # Bucket name.
          bucket = string

          # Object name of the flag file.
          object = string
        }))

        # A flag file in Azure Blob Storage.
        azure_blob_storage = optional(object({
          # Storage account name.
          account_name = string

          # Storage account key. Empty = the Azure default credential chain
          # (workload identity or a managed identity).
          account_key = optional(string, "")

          # Blob container.
          container = string

          # Blob name of the flag file.
          object = string
        }))

        # Flags stored as documents in a MongoDB collection.
        mongodb = optional(object({
          # Connection URI (credentials included).
          uri = string

          # Database holding the flags collection.
          database = string

          # Collection with one document per flag (the document's `flag` field
          # names the flag).
          collection = string
        }))

        # Flags stored as Redis keys.
        redis = optional(object({
          # Redis connection.
          options = object({
            # Server address as host:port.
            addr = string

            # Network: tcp or unix. Empty = tcp.
            network = optional(string, "")

            # Username (Redis 6 ACL).
            username = optional(string, "")

            # Password.
            password = optional(string, "")

            # Database number selected after connecting.
            db = optional(number, 0)

            # Connect with TLS (minimum TLS 1.2).
            tls_enabled = optional(bool, false)

            # RESP protocol version: 2 or 3. Empty = 3.
            protocol = optional(number)

            # Name set on every connection with CLIENT SETNAME.
            client_name = optional(string, "")

            # Suffix appended to the client library identity.
            identity_suffix = optional(string, "")

            # Do not send the client library identity (CLIENT SETINFO) on connect.
            disable_identity = optional(bool, false)

            # Retries before giving up. -1 disables retries. Empty = 3.
            max_retries = optional(number)

            # Minimum backoff between retries. -1 disables backoff. Empty = 8.
            min_retry_backoff_ms = optional(number)

            # Maximum backoff between retries. -1 disables backoff. Empty = 512.
            max_retry_backoff_ms = optional(number)

            # Timeout for establishing a connection. Empty = 5000.
            dial_timeout_ms = optional(number)

            # Socket read timeout. -1 = no timeout, -2 = never set a read deadline.
            # Empty = 3000.
            read_timeout_ms = optional(number)

            # Socket write timeout. Empty = the read timeout.
            write_timeout_ms = optional(number)

            # Honor context deadlines on commands.
            context_timeout_enabled = optional(bool, false)

            # Use FIFO instead of LIFO for the connection pool.
            pool_fifo = optional(bool, false)

            # Maximum socket connections. Empty = 10 per available CPU.
            pool_size = optional(number)

            # How long to wait for a pooled connection when all are busy. Empty =
            # the read timeout plus one second.
            pool_timeout_ms = optional(number)

            # Minimum idle connections kept open.
            min_idle_conns = optional(number, 0)

            # Maximum idle connections. 0 = unlimited.
            max_idle_conns = optional(number, 0)

            # Maximum idle time of a connection. -1 disables the check. Empty =
            # 1800000 (30 minutes).
            conn_max_idle_time_ms = optional(number)

            # Maximum lifetime of a connection. Empty = connections are never
            # retired for age.
            conn_max_lifetime_ms = optional(number)
          })

          # Key prefix: every key starting with it holds one flag (the rest of the
          # key is the flag name). Empty = every key.
          prefix = optional(string, "")
        }))

        # Flags stored as rows in a PostgreSQL table.
        postgresql = optional(object({
          # Connection URI (credentials included), e.g.
          # postgres://user:password@host:5432/db?sslmode=require.
          uri = string

          # Table holding one row per flag.
          table = string

          # Column mapping, from the relay's field name (`flag_name`, `flagset`,
          # `config`) to the column that holds it. Empty = those same names.
          columns = optional(map(string), {})
        }))
      }))

      # Notifiers told about every flag change (created, updated, deleted).
      notifiers = optional(list(object({
        # A Slack incoming webhook.
        slack = optional(object({
          # The incoming-webhook URL (it embeds the channel's credential).
          webhook_url = string
        }))

        # A Microsoft Teams incoming webhook.
        microsoft_teams = optional(object({
          # The incoming-webhook URL (it embeds the channel's credential).
          webhook_url = string
        }))

        # A Discord webhook.
        discord = optional(object({
          # The incoming-webhook URL (it embeds the channel's credential).
          webhook_url = string
        }))

        # Any HTTP endpoint, with an optional HMAC signature.
        webhook = optional(object({
          # Endpoint receiving a POST with the change payload.
          endpoint_url = string

          # Secret used to sign each payload (HMAC-SHA256 in the
          # X-Hub-Signature-256 header), so the receiver can verify it.
          secret = optional(string, "")

          # Static fields added to every payload's `meta` (e.g. the environment).
          meta = optional(map(string), {})

          # Plain request headers.
          headers = optional(map(string), {})

          # Request headers carrying credentials. Names may not contain "_" and
          # may not repeat a plain header (checked at deploy time).
          sensitive_headers = optional(map(string), {})
        }))
      })), [])

      # Exporters that receive evaluation events.
      exporters = optional(any, [])

      # Format of the flag files: yaml, json or toml. Empty = yaml (what a
      # KubernetesGoFeatureFlagFlagFile renders).
      file_format = optional(string, "")

      # How often the retrievers are re-read, in milliseconds (minimum 1000).
      # A negative value disables polling (flags load once at startup). Empty =
      # 60000. A flag flip reaches evaluations within one interval.
      polling_interval_ms = optional(number)

      # Start serving even when a retriever fails at startup (flags then load
      # on the first successful poll). Empty = false: a retriever that cannot
      # be read keeps the relay from starting. Set true when the flag file is
      # deployed alongside the relay, so install order never matters.
      start_with_retriever_error = optional(bool)

      # Add up to +-10% random jitter to every poll, so many replicas never hit
      # the retrievers at the same instant.
      enable_polling_jitter = optional(bool, false)

      # Do not notify for the initial load at startup (only for later changes).
      disable_notifier_on_init = optional(bool, false)

      # Attributes merged into every evaluation context (a field here
      # overrides the same field sent by the caller) - e.g. the environment
      # name or a region, so targeting rules can use them.
      evaluation_context_enrichment = optional(any)
    }))

    # Several isolated flag sets, each selected by the API key the caller
    # presents, each with its own retrievers, notifiers and exporters
    # (there is no inheritance between flag sets).
    flag_sets = optional(object({
      # The flag sets. Every caller's API key selects exactly one of them.
      items = any
    }))

    # The OFREP flag-change event stream advertised to clients.
    ofrep_event_stream = optional(object({
      # Public base URL clients use to reach the relay (e.g.
      # https://flags.example.com); the stream path is appended. Empty = no
      # event stream is advertised.
      base_url = optional(string, "")

      # Seconds after which a client treats a silent stream as inactive. Empty
      # = not advertised.
      inactivity_delay_sec = optional(number, 0)
    }))

    # OpenTelemetry traces and Jaeger remote sampling.
    telemetry = optional(object({
      # OTLP collector endpoint for the relay's traces (e.g.
      # http://otel-collector:4318).
      otlp_endpoint = optional(string, "")

      # OTLP protocol: grpc or http/protobuf (the two the relay's exporter
      # supports). Empty = http/protobuf.
      otlp_protocol = optional(string, "")

      # Disable the OpenTelemetry SDK entirely.
      sdk_disabled = optional(bool, false)

      # Service name reported on traces. Empty = the relay's own name.
      service_name = optional(string, "")

      # Trace sampler: an OpenTelemetry sampler name (always_on, always_off,
      # traceidratio, parentbased_always_on, parentbased_always_off,
      # parentbased_traceidratio) or jaeger_remote (sampling strategies served
      # by a Jaeger sampling manager - configure jaeger_sampler). Empty = every
      # trace is sampled.
      traces_sampler = optional(string, "")

      # Resource attributes added to every span.
      resource_attributes = optional(map(string), {})

      # Jaeger remote sampling (only with traces_sampler jaeger_remote).
      jaeger_sampler = optional(object({
        # Sampling manager URL (e.g. http://jaeger:5778/sampling).
        manager_host_port = optional(string, "")

        # How often the sampling strategy is refreshed (Go duration, e.g. "1m").
        refresh_interval = optional(string, "")

        # Maximum operations the sampler tracks.
        max_operations = optional(number, 0)
      }))

      # Argument of the ratio samplers: the fraction of traces sampled, 0 to 1
      # (e.g. "0.25").
      traces_sampler_arg = optional(string, "")
    }))

    # The relay's built-in Swagger UI.
    swagger = optional(object({
      # Serve the Swagger UI and OpenAPI document on the evaluation port.
      enabled = optional(bool, false)

      # Host name the Swagger document advertises (the public host clients
      # use). Empty = localhost.
      host = optional(string, "")
    }))

    # Less common relay switches.
    runtime = optional(object({
      # Do not print the startup banner.
      hide_banner = optional(bool, false)

      # Serve Go pprof profiling endpoints on the monitoring port.
      enable_pprof = optional(bool, false)

      # Omit the relay version response header.
      disable_version_header = optional(bool, false)

      # Label bulk-evaluation metrics with each flag name (higher cardinality).
      enable_bulk_metric_flag_names = optional(bool, false)

      # Send only flag names, not flag definitions, in WebSocket change
      # messages.
      disable_flag_details_in_stream = optional(bool, false)

      # How often exporter queues are cleaned (Go duration, e.g. "1m"). Empty =
      # the relay default.
      exporter_clean_queue_interval = optional(string, "")

      # Prefix the relay requires on the environment variables it reads as
      # configuration. A prefix keeps the relay from reading the service-link
      # variables Kubernetes injects for every Service in the namespace (a
      # Service named `server` injects SERVER_PORT=tcp://..., which an
      # unprefixed relay reads as its own port and then fails to start). The
      # module prefixes the variables it generates for secret values to match.
      env_variable_prefix = optional(string)
    }))

    # Prometheus scraping. The relay always serves /metrics on the
    # monitoring port.
    metrics = optional(object({
      # Create a ServiceMonitor for the monitoring port (requires the
      # Prometheus Operator CRDs on the cluster; the apply FAILS without
      # them).
      service_monitor_enabled = optional(bool, false)

      # Labels on the ServiceMonitor, to match a Prometheus instance's
      # serviceMonitorSelector (e.g. release: kube-prometheus-stack).
      service_monitor_labels = optional(map(string), {})
    }))

    # Pod scheduling constraints.
    scheduling = optional(object({
      # Schedule onto nodes carrying these labels.
      node_selector = optional(map(string), {})

      # Tolerations for tainted nodes.
      tolerations = optional(any, [])

      # Affinity, as Kubernetes writes it: node affinity (hard requirements and
      # weighted preferences), pod affinity toward pods already running
      # elsewhere, and pod anti-affinity to spread replicas across nodes or
      # zones.
      affinity = optional(any)
    }))

    # The relay's ServiceAccount.
    service_account = optional(object({
      # Annotations on the ServiceAccount the chart creates - the cloud
      # workload-identity seam (e.g. eks.amazonaws.com/role-arn,
      # iam.gke.io/gcp-service-account) for the S3, GCS, SQS, Kinesis,
      # Pub/Sub and BigQuery integrations.
      annotations = optional(map(string), {})

      # Run as an existing ServiceAccount instead of creating one (its
      # annotations are then yours to manage, and `annotations` is ignored).
      # The module binds the ConfigMap reads to whichever account runs the
      # relay.
      existing_name = optional(string, "")
    }))

    # Annotations added to the relay pods (e.g. a service mesh or a log
    # shipper's settings). Values may not contain Helm template syntax.
    pod_annotations = optional(map(string), {})

    # Labels added to the relay pods only.
    pod_labels = optional(map(string), {})

    # Labels added to every object the chart renders.
    common_labels = optional(map(string), {})

    # Pod-level security context.
    pod_security_context = optional(any)

    # Container-level security context for the relay container.
    container_security_context = optional(any)

    # Extra plain environment variables for the relay container - e.g.
    # AWS_REGION for the S3, SQS and Kinesis integrations, which read the
    # standard AWS SDK environment. Names may not collide with the
    # variables the module generates for secret values.
    extra_env = optional(map(string), {})

    # Extra environment variables read from existing Secrets in the relay's
    # namespace, keyed by variable name - e.g. AWS_ACCESS_KEY_ID and
    # AWS_SECRET_ACCESS_KEY when the cluster has no workload identity.
    extra_env_from_secret = optional(map(object({
      # The name of the Kubernetes Secret.
      name = optional(string, "")

      # The key within the Kubernetes Secret.
      key = optional(string, "")
    })), {})

    # Advanced escape hatch: raw Helm values merged LAST (Helm `-f`
    # semantics) over everything this spec renders - later keys win. Use it
    # for chart keys this spec does not type (`extraManifests`). The module
    # re-pins `fullnameOverride` after the merge. Overriding
    # `relayproxy.config` here replaces the whole rendered relay
    # configuration. YAML document as a string.
    helm_values = optional(string, "")
  })
}
