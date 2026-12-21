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
  description = "KubernetesOtelCollector specification"
  type = object({
    # Namespace to deploy into. Accepts a literal namespace name or a
    # reference to a KubernetesNamespace resource.
    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    namespace = string

    # When true, the namespace is created (with the standard Planton
    # governance labels) before deploying and deleted with the resource.
    # When false, the namespace must already exist.
    create_namespace = optional(bool, false)

    # How the collector runs. Empty = deployment.
    mode = optional(string)

    # The collector configuration document (YAML): receivers,
    # processors, exporters, connectors, extensions and the service
    # pipelines wiring them together. Validated for shape by the
    # operator's admission webhook at apply time. See the SECRETS note
    # above — credentials ride environment variables, never this
    # document.
    config_yaml = string

    # Number of collector replicas. Deployment/statefulset modes only —
    # daemonset runs one per node and sidecar runs inside the target
    # pods. Ignored when `autoscaler` is set.
    replicas = optional(number)

    # Horizontal autoscaling (the operator manages an HPA for the
    # collector). Deployment/statefulset modes only.
    autoscaler = optional(object({
      # Minimum replicas.
      min_replicas = optional(number)

      # Maximum replicas.
      max_replicas = optional(number, 0)

      # Target average CPU utilization percent across replicas.
      target_cpu_utilization = optional(number)

      # Target average memory utilization percent across replicas. Empty =
      # CPU-only scaling.
      target_memory_utilization = optional(number)
    }))

    # Collector image. Empty = the operator's default (the
    # opentelemetry-collector-k8s distribution at the operator's paired
    # version — override fleet-wide via the operator kind's
    # `default_collector_image`). Set for a custom distribution with
    # extra components (e.g. a builder image carrying a vendor
    # exporter).
    image = optional(string, "")

    # Existing ServiceAccount to run as. Empty = the operator creates a
    # default one. Set when the pipeline reads cluster state (see the
    # PERMISSIONS note above).
    service_account = optional(string, "")

    # Plain environment variables for the collector container
    # (referenced in config as `${env:NAME}`).
    env = optional(map(string), {})

    # Names of existing Secrets loaded WHOLE as environment variables
    # (each key becomes a variable) — the credential path for exporters;
    # see the SECRETS note above.
    env_from_secrets = optional(list(string), [])

    # Volumes mounted into the collector container. The daemonset
    # log-collection pattern mounts /var/log/pods (hostPath, read-only);
    # checkpoint state for the filelog receiver rides a hostPath or
    # emptyDir.
    volumes = optional(any, [])

    # Extra Service ports beyond the ones the operator derives from the
    # declared receivers (it knows the standard components' ports —
    # OTLP, jaeger, zipkin, prometheus). Needed only for receivers the
    # operator cannot infer.
    additional_ports = optional(list(object({
      # Port name (lowercase RFC-1123 label, e.g. "syslog").
      name = string

      # Port number.
      port = optional(number, 0)

      # Protocol: "TCP" (default) or "UDP".
      protocol = optional(string)
    })), [])

    # CPU and memory for the collector container. Empty = no
    # requests/limits. Size memory with the memory_limiter processor's
    # limit — the collector sheds load instead of OOMing when they
    # agree.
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

    # Scheduling for the collector pods (deployment/daemonset/
    # statefulset modes). In sidecar mode the collector runs inside the
    # TARGET pods, whose scheduling this CR does not control —
    # tolerations and priority_class_name are rejected there (mirrored
    # from the CRD's own admission rules; see the message-level CEL).
    scheduling = optional(object({
      # Node selector for the collector pods.
      node_selector = optional(map(string), {})

      # Tolerations for the collector pods. A daemonset that reads every
      # node's logs tolerates every NoSchedule taint (`operator: Exists`,
      # `effect: NoSchedule`, no key): control-plane nodes and tainted pools
      # alike (build or GPU pools keep other pods off with a taint), so no
      # node's logs are skipped. A control-plane-only toleration silently
      # misses every other tainted node.
      tolerations = optional(any, [])

      # Priority class name for the collector pods.
      priority_class_name = optional(string, "")
    }))

    # Pod-level security context for the collector pods. The daemonset
    # log-collection pattern typically needs `run_as_user: 0` —
    # container runtimes write pod log files readable only by root, and
    # the default collector image runs as a non-root user that cannot
    # open them (the filelog receiver then reports permission errors
    # instead of shipping logs).
    pod_security_context = optional(any)

    # When true, the operator creates a monitor for the collector's own
    # metrics, so Prometheus sees what the collector is doing: records
    # accepted and sent, sends that failed, and how full its sending queue
    # is (the first sign that a backend is refusing or away). A
    # ServiceMonitor on the collector's monitoring Service (port 8888) in
    # deployment, daemonset and statefulset modes; a PodMonitor in sidecar
    # mode. The collector serves these metrics either way; this only tells
    # Prometheus to read them. Needs the Prometheus operator's CRDs on the
    # cluster when the OTel operator starts: it looks for them once, at
    # start, so install the monitoring stack first (KubernetesOtelOperator
    # `depends_on` the KubernetesKubePrometheusStack). Default false.
    service_monitor_enabled = optional(bool, false)
  })
}
