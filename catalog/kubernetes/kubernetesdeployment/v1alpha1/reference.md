# KubernetesDeployment

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesDeploymentSpec** deploys a long-running, stateless application on a
Kubernetes cluster as an apps/v1 Deployment, fronted by a Kubernetes Service.
This is the workhorse kind for microservices: replicas are interchangeable,
updates roll out gradually, and scaling is horizontal. For workloads needing
stable identity or per-replica storage use KubernetesStatefulSet; for
run-to-completion work use KubernetesJob/KubernetesCronJob.

External exposure is composed, never embedded: this kind exports its Service
name and selector labels, and first-class exposure kinds (KubernetesIngress,
KubernetesHttpRoute and the other Gateway API route kinds, with certificates)
reference them — so every piece of exposure infrastructure is a visible node
in the resource graph.

DEPLOY-TARGET CONTRACT: this kind is a Service Hub deployment target. Deployment
pipelines inject the freshly built artifact through exactly two stable paths —
`spec.version` and `spec.container.app.image` (repo + tag). These paths are part of
the kind's public contract and must survive any future spec evolution.

## Example

```yaml
# Local development / offline-proof manifest exercising the full spec surface,
# including arms the live E2E scenarios exclude — the offline tofu plan and
# pulumi preview proofs run against this file.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesDeployment
metadata:
  name: hack-deployment
  id: hack-deployment-id
  org: hack-org
  env: hack-env
spec:
  namespace:
    value: hack-deployment-ns
  create_namespace: true
  version: main
  container:
    app:
      image:
        repo: nginx
        tag: "1.27-alpine"
      image_pull_policy: IfNotPresent
      working_dir: /usr/share/nginx/html
      resources:
        requests:
          cpu: "10m"
          memory: "32Mi"
        limits:
          cpu: "100m"
          memory: "64Mi"
      ports:
        - name: http
          container_port: 80
          protocol: TCP
          app_protocol: http
          service_port: 80
      env:
        variables:
          - name: LOG_LEVEL
            value: info
          - name: POD_NAME
            field_ref:
              field_path: metadata.name
          - name: CPU_LIMIT
            resource_field_ref:
              resource: limits.cpu
        secrets:
          - name: API_TOKEN
            value: hack-token
        env_from:
          - config_map_ref:
              name: hack-env-config
              optional: true
      liveness_probe:
        http_get:
          path: /
          port: "80"
        initial_delay_seconds: 5
        period_seconds: 10
      readiness_probe:
        tcp_socket:
          port: "80"
        period_seconds: 5
      startup_probe:
        http_get:
          path: /
          port: "80"
        failure_threshold: 30
        period_seconds: 2
      volume_mounts:
        - name: scratch
          mount_path: /scratch
          empty_dir:
            medium: Memory
            size_limit: 32Mi
        - name: host-logs
          mount_path: /host-logs
          read_only: true
          host_path:
            path: /var/log
            type: Directory
      lifecycle:
        post_start:
          exec:
            command: ["/bin/sh", "-c", "true"]
        pre_stop:
          exec:
            command: ["/bin/sleep", "5"]
      security_context:
        run_as_non_root: true
        read_only_root_filesystem: false
        allow_privilege_escalation: false
        capabilities:
          drop: ["ALL"]
          add: ["NET_BIND_SERVICE"]
        seccomp_profile:
          type: RuntimeDefault
    sidecars:
      - name: log-shipper
        image:
          repo: busybox
          tag: "1.36"
        command: ["/bin/sh", "-c", "sleep infinity"]
        resources:
          requests:
            cpu: "5m"
            memory: "16Mi"
          limits:
            cpu: "50m"
            memory: "32Mi"
        volume_mounts:
          - name: scratch
            mount_path: /scratch
  pod:
    service_account:
      value: hack-service-account
    automount_service_account_token: false
    image_pull_secrets:
      - value: hack-registry-secret
    # A login declared on the workload itself; the module materializes it into the
    # <workload>-image-pull Secret. A real manifest carries a $secret/ reference here
    # -- this offline-proof file uses a literal so the plan renders without a backend.
    image_registries:
      - server: ghcr.io
        username: hack-pull-bot
        password: hack-pull-token
    init_containers:
      - name: init-schema
        image:
          repo: busybox
          tag: "1.36"
        command: ["/bin/sh", "-c", "echo init done"]
    labels:
      team: hack
    annotations:
      example.org/owner: hack
    nodeSelector:
      kubernetes.io/os: linux
    tolerations:
      - key: dedicated
        operator: Equal
        value: hack
        effect: NoSchedule
    affinity:
      nodeAffinity:
        preferredDuringSchedulingIgnoredDuringExecution:
          - weight: 50
            preference:
              matchExpressions:
                - key: kubernetes.io/arch
                  operator: In
                  values: ["arm64", "amd64"]
      podAntiAffinity:
        preferredDuringSchedulingIgnoredDuringExecution:
          - weight: 100
            podAffinityTerm:
              labelSelector:
                matchLabels:
                  app: hack-deployment
              topologyKey: kubernetes.io/hostname
    topologySpreadConstraints:
      - maxSkew: 1
        topologyKey: topology.kubernetes.io/zone
        whenUnsatisfiable: ScheduleAnyway
        labelSelector:
          matchLabels:
            app: hack-deployment
    security_context:
      run_as_user: 101
      run_as_group: 101
      run_as_non_root: true
      fs_group: 101
      fs_group_change_policy: OnRootMismatch
      sysctls:
        - name: net.core.somaxconn
          value: "1024"
    termination_grace_period_seconds: 60
    dns_policy: ClusterFirst
    dns_config:
      options:
        - name: ndots
          value: "2"
    host_aliases:
      - ip: 203.0.113.10
        hostnames: ["legacy.internal.example"]
  availability:
    replicas: 2
    horizontal_pod_autoscaling:
      enabled: true
      max_replicas: 5
      target_cpu_utilization_percent: 60
      target_memory_utilization: 256Mi
    strategy:
      type: RollingUpdate
      max_unavailable: "0"
      max_surge: "1"
    pod_disruption_budget:
      enabled: true
      min_available: "1"
    min_ready_seconds: 5
    revision_history_limit: 5
    progress_deadline_seconds: 600
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.version` | `string` |  | `main` |  |
| `spec.container` | `KubernetesDeploymentContainer` | yes |  |  |
| `spec.container.app` | [`WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) | yes |  |  |
| `spec.container.sidecars` | [`[]WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) |  |  |  |
| `spec.pod` | [`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) |  |  |  |
| `spec.availability` | `KubernetesDeploymentAvailability` |  |  |  |
| `spec.availability.replicas` | `int32` |  |  |  |
| `spec.availability.horizontalPodAutoscaling` | `KubernetesDeploymentHpa` |  |  |  |
| `spec.availability.horizontalPodAutoscaling.enabled` | `bool` |  |  |  |
| `spec.availability.horizontalPodAutoscaling.maxReplicas` | `int32` |  |  |  |
| `spec.availability.horizontalPodAutoscaling.targetCpuUtilizationPercent` | `int32` |  |  |  |
| `spec.availability.horizontalPodAutoscaling.targetMemoryUtilization` | `string` |  |  |  |
| `spec.availability.strategy` | `KubernetesDeploymentStrategy` |  |  |  |
| `spec.availability.strategy.type` | `string` |  |  |  |
| `spec.availability.strategy.maxUnavailable` | `string` |  |  |  |
| `spec.availability.strategy.maxSurge` | `string` |  |  |  |
| `spec.availability.podDisruptionBudget` | `KubernetesDeploymentPodDisruptionBudget` |  |  |  |
| `spec.availability.podDisruptionBudget.enabled` | `bool` |  |  |  |
| `spec.availability.podDisruptionBudget.minAvailable` | `string` |  |  |  |
| `spec.availability.podDisruptionBudget.maxUnavailable` | `string` |  |  |  |
| `spec.availability.minReadySeconds` | `int32` |  |  |  |
| `spec.availability.revisionHistoryLimit` | `int32` |  |  |  |
| `spec.availability.progressDeadlineSeconds` | `int32` |  |  |  |
| `spec.availability.paused` | `bool` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

The namespace to deploy into. Accepts a literal namespace name or a reference to a
KubernetesNamespace resource, so an infra chart creates the namespace and the
workload in one run.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.createNamespace

`bool`

When true, the module creates the namespace if it does not exist. Leave false when
the namespace is owned by a KubernetesNamespace resource or pre-exists.

### spec.version

`string` · optional (explicit presence)

The deployment track of this workload — usually "main" for the primary line, or a
flattened branch name like "review-42" for preview deployments. Stamped as a pod
label so multiple tracks of one app coexist in a namespace with disjoint traffic.
Deployment pipelines set this from the git branch (deploy-target contract).

- default: `main`
- rule: Version must contain only lowercase letters, numbers, and hyphens, and must not end with a hyphen (e.g. "main", "review-42")
- rule: {"string":{"maxLen":"30"}}

### spec.container

`KubernetesDeploymentContainer` · required

The containers of every replica: one main application container and any sidecars.
All containers share the pod's network namespace and volumes. Deployment
pipelines inject the built image at `app.image` (the image-slot contract);
sidecars are never injected.

- rule: {"required":true}

### spec.container.app

[`WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) · required

The main application container. Its ports drive the workload's Service, and its
image is the pipeline injection point.

Its fields are described once, on the [WorkloadContainer](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) page.

- rule: {"required":true}

### spec.container.sidecars

[`[]WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md)

Sidecar containers running alongside the app in every replica — log shippers,
proxies, cache warmers. Sidecars are full containers: probes, mounts, security
context, and lifecycle hooks all apply. Each sidecar must be named.

Its fields are described once, on the [[]WorkloadContainer](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) page.

- rule: Every sidecar container must have a name

### spec.pod

[`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md)

Pod-level configuration shared by all replicas: identity (ServiceAccount
reference), init containers, scheduling, security hardening, DNS, and termination
behavior.

Its fields are described once, on the [WorkloadPod](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) page.

### spec.availability

`KubernetesDeploymentAvailability`

Availability configuration: replica count, autoscaling, rollout strategy, and
disruption budget. Omit for a single-replica deployment with Kubernetes-default
rolling updates.

### spec.availability.replicas

`int32` · optional (explicit presence)

Desired replica count. Set, it is the size every apply holds the Deployment to.
With `horizontal_pod_autoscaling` enabled, it is the autoscaler's floor instead
(1 when unset): the HPA owns the live count and an apply never resets it.
Unset without the inline autoscaler, the size is left to Kubernetes or to an
external autoscaler (a KubernetesHorizontalPodAutoscaler or a KEDA ScaledObject
targeting this Deployment): it starts with 1 pod, and an apply never changes the
live count. Leave it unset whenever another controller sizes this Deployment.

- rule: {"int32":{"gte":0}}

### spec.availability.horizontalPodAutoscaling

`KubernetesDeploymentHpa`

Horizontal pod autoscaling on CPU and/or memory utilization. When enabled, the
module manages an HPA with `replicas` as the floor and `max_replicas` as the
ceiling.

- rule: When autoscaling is enabled, set max_replicas and at least one of target_cpu_utilization_percent or target_memory_utilization

### spec.availability.horizontalPodAutoscaling.enabled

`bool`

Enables the autoscaler.

### spec.availability.horizontalPodAutoscaling.maxReplicas

`int32`

Maximum replicas the autoscaler may scale to. Required when enabled; must be at
least the availability replica floor.

### spec.availability.horizontalPodAutoscaling.targetCpuUtilizationPercent

`int32` · optional (explicit presence)

Target average CPU utilization percentage across replicas (e.g. 60). Scale-out
triggers above it, scale-in below.

- rule: {"int32":{"lte":100,"gte":1}}

### spec.availability.horizontalPodAutoscaling.targetMemoryUtilization

`string`

Target average memory utilization as an absolute quantity per pod (e.g. "1Gi").
Prefer CPU-based scaling for most services — memory rarely falls after scale-out,
which makes it a poor scale-in signal.

- rule: Target memory utilization must be a Kubernetes quantity (e.g. "512Mi", "1Gi")

### spec.availability.strategy

`KubernetesDeploymentStrategy`

How updates replace pods. Omit for the Kubernetes default (RollingUpdate,
25% surge / 25% unavailable).

- rule: max_unavailable and max_surge cannot both be 0 — the rollout would be unable to make progress

### spec.availability.strategy.type

`string`

"RollingUpdate" (default) replaces pods gradually per max_surge/max_unavailable;
"Recreate" kills every old pod before starting new ones — required when two
versions cannot coexist (exclusive volume locks, incompatible schemas), at the
cost of downtime.

- rule: Strategy type must be either "RollingUpdate" or "Recreate"

### spec.availability.strategy.maxUnavailable

`string`

Maximum pods below the desired count during a rolling update — absolute ("0") or
percentage ("25%"). Zero-downtime rollouts set 0 with max_surge >= 1. Ignored for
Recreate.

### spec.availability.strategy.maxSurge

`string`

Maximum pods above the desired count during a rolling update — absolute ("1") or
percentage ("25%"). Cannot be 0 when max_unavailable is 0. Ignored for Recreate.

### spec.availability.podDisruptionBudget

`KubernetesDeploymentPodDisruptionBudget`

PodDisruptionBudget guarding availability during voluntary disruptions (node
drains, cluster upgrades).

- rule: Set exactly one of min_available or max_unavailable (defaults to min_available: "1" when both are empty)

### spec.availability.podDisruptionBudget.enabled

`bool`

Enables PDB creation.

### spec.availability.podDisruptionBudget.minAvailable

`string`

Minimum pods that must stay available — absolute ("1") or percentage ("50%").
For an N-replica service, "N-1 as a number" allows one disruption at a time.

### spec.availability.podDisruptionBudget.maxUnavailable

`string`

Maximum pods that may be down — absolute or percentage. Alternative to
min_available; do not set both.

### spec.availability.minReadySeconds

`int32` · optional (explicit presence)

Seconds a new pod must stay ready (no container crashes) before it counts as
available during rollouts. A cheap flap detector — 10–30s catches crash-on-first-
request regressions before they replace the whole fleet.

- rule: {"int32":{"gte":0}}

### spec.availability.revisionHistoryLimit

`int32` · optional (explicit presence)

How many old ReplicaSets are retained for rollback. Kubernetes defaults to 10;
0 disables rollback entirely.

- rule: {"int32":{"gte":0}}

### spec.availability.progressDeadlineSeconds

`int32` · optional (explicit presence)

Seconds a rollout may make no progress before it is marked failed (surfaced in
the Deployment's conditions). Kubernetes defaults to 600.

- rule: {"int32":{"gte":1}}

### spec.availability.paused

`bool`

Pauses rollouts: spec changes accumulate without creating new pods until
unpaused. The lever for batching several changes into one rollout.

## Validation Rules

- `pod.secret_delivery.external_secret.locations`: With pod.secretDelivery.externalSecret, external-secrets reads each secret from the store, so each one names where it lives: a remoteRef, or on Planton a $secret/ reference. A literal value or a valueFrom output would land in the ExternalSecret in plain text -- deliver those as a Kubernetes Secret, or keep them in your own vault
- `pod.secret_delivery.remote_ref.needs_external_secret`: A secret's remoteRef names where it lives in an external-secrets store, so the pod needs pod.secretDelivery.externalSecret naming that store

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesDeployment, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | The namespace the workload was deployed into. |
| `status.outputs.deployment_name` | `string` | The name of the Deployment object as created in the cluster. |
| `status.outputs.service` | `string` | The Kubernetes Service fronting the replicas. Empty when the app container exposes no ports (no Service is created). |
| `status.outputs.selector_labels` | `string` | The pod selector labels as a "k=v,k=v" string — the exact labels the Service selects on, ready for NetworkPolicy podSelectors, `kubectl get pods -l`, and pod-affinity terms in sibling workloads. |
| `status.outputs.port_forward_command` | `string` | Ready-to-run port-forward command for reaching the workload from a developer machine without any external exposure. ex: kubectl port-forward -n my-ns service/my-app 8080:8080 |
| `status.outputs.kube_endpoint` | `string` | In-cluster DNS endpoint of the Service — the handle exposure kinds (KubernetesIngress, KubernetesHttpRoute and the other Gateway API route kinds) and sibling workloads connect to. ex: my-app.my-ns.svc.cluster.local |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.container.app.volumeMounts[].clusterTrustBundle.name` | KubernetesAgentSubstrate | `status.outputs.api_trust_bundle_name` |
| `spec.container.sidecars[].volumeMounts[].clusterTrustBundle.name` | KubernetesAgentSubstrate | `status.outputs.api_trust_bundle_name` |
| `spec.pod.serviceAccount` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.pod.imagePullSecrets` | KubernetesSecret | `spec.name` |
| `spec.pod.secretDelivery.externalSecret.store.secretStore.name` | KubernetesSecretStore | `status.outputs.store_name` |
| `spec.pod.secretDelivery.externalSecret.store.clusterSecretStore.name` | KubernetesClusterSecretStore | `status.outputs.store_name` |
| `spec.pod.initContainers[].volumeMounts[].clusterTrustBundle.name` | KubernetesAgentSubstrate | `status.outputs.api_trust_bundle_name` |
| `spec.pod.volumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.pod.volumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.pod.volumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.pod.volumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.pod.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| KubernetesHorizontalPodAutoscaler | `spec.scaleTarget.name` | `status.outputs.deployment_name` |

## See Also

- [Overview](../README.md)
