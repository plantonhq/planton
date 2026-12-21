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

    # flagd container image.
    image = optional(object({
      # Image repository.
      repository = optional(string)

      # Image tag (a flagd release, e.g. "v0.17.0").
      tag = optional(string)

      # Run the FIPS 140-3 build (the module appends `-fips` to the tag).
      fips = optional(bool, false)

      # Image pull policy: Always, IfNotPresent or Never.
      pull_policy = optional(string)

      # Names of existing image pull Secrets in flagd's namespace.
      pull_secret_names = optional(list(string), [])
    }))

    # flagd replicas. flagd is stateless (every replica reads the same
    # sources), so replicas add availability and evaluation throughput.
    # Ignored when hpa is enabled.
    replicas = optional(number)

    # CPU and memory for the flagd container. flagd holds every flag in
    # memory; these defaults suit hundreds of flags at moderate traffic.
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

      # Maximum replicas.
      max_replicas = optional(number)

      # Target average CPU utilization percent.
      target_cpu_utilization_percent = optional(number)

      # Target average memory utilization percent. Empty = memory does not
      # drive scaling.
      target_memory_utilization_percent = optional(number)
    }))

    # PodDisruptionBudget for voluntary disruptions.
    pdb = optional(object({
      # Create the PodDisruptionBudget. It only protects availability when
      # more than one replica runs.
      enabled = optional(bool, false)

      # Minimum pods that must stay available: an integer ("1") or a
      # percentage ("50%"). Empty with max_unavailable also empty = 1 - which
      # with a single replica blocks every voluntary eviction (node drains
      # wait), so pair the budget with two or more replicas.
      min_available = optional(string, "")

      # Maximum pods that may be unavailable: an integer or a percentage.
      # Mutually exclusive with min_available.
      max_unavailable = optional(string, "")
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

    # Pod scheduling: node selection, tolerations, affinity and topology
    # spread.
    scheduling = optional(object({
      # Schedule onto nodes carrying these labels.
      node_selector = optional(map(string), {})

      # Tolerations for tainted nodes.
      tolerations = optional(any, [])

      # Node affinity, pod affinity and pod anti-affinity.
      affinity = optional(any)

      # How flagd's pods spread across zones and hosts.
      topology_spread_constraints = optional(any, [])

      # The scheduler that places the pods; empty uses the default scheduler.
      scheduler_name = optional(string, "")
    }))

    # flagd's ServiceAccount.
    service_account = optional(object({
      # Annotations on the ServiceAccount the module creates - the cloud
      # workload-identity seam for the GCS, S3 and Azure Blob sources.
      annotations = optional(map(string), {})

      # Run as an existing ServiceAccount instead of creating one (its
      # annotations are then yours to manage). The module binds FeatureFlag
      # reads to whichever account runs flagd.
      existing_name = optional(string, "")
    }))

    # Annotations added to the flagd pods.
    pod_annotations = optional(map(string), {})

    # Labels added to the flagd pods.
    pod_labels = optional(map(string), {})

    # Pod-level security context. The flagd image already runs as the
    # non-root user 65532.
    pod_security_context = optional(any)

    # Container-level security context for the flagd container.
    container_security_context = optional(any)

    # Extra plain environment variables - e.g. AWS_REGION for an S3 source,
    # or AZURE_STORAGE_ACCOUNT for an Azure Blob source (an Azure Blob source
    # needs the account set here or flagd fails to start). Variables named
    # FLAGD_* override flagd settings and are refused here (use the typed
    # fields).
    extra_env = optional(map(string), {})

    # Extra environment variables read from existing Secrets in flagd's
    # namespace, keyed by variable name - e.g. AWS_ACCESS_KEY_ID and
    # AWS_SECRET_ACCESS_KEY, or AZURE_STORAGE_KEY.
    extra_env_from_secret = optional(map(object({
      # The name of the Kubernetes Secret.
      name = optional(string, "")

      # The key within the Kubernetes Secret.
      key = optional(string, "")
    })), {})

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
