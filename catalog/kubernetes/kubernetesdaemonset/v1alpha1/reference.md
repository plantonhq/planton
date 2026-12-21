# KubernetesDaemonSet

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**KubernetesDaemonSetSpec** deploys a node agent on a Kubernetes cluster as an
apps/v1 DaemonSet: exactly one pod runs on every node that matches the pod's
scheduling rules, and pods are added or garbage-collected as nodes join and leave.
This is the kind for log shippers, node monitors, storage daemons, and CNI
components. There is no replica count — node membership IS the replica count —
and no Service or ingress: clients that must reach an agent do so on its node via
per-container `host_port` or `pod.host_network`.

Which nodes run the agent is controlled under `pod.scheduling`: `node_selector`
and `node_affinity` narrow the node set, and `tolerations` unlock tainted nodes
(e.g. control-plane nodes). Node-level access composes from the shared building
blocks — `pod.host_network`/`pod.host_pid` for host namespaces, per-container
`host_port` for node-IP exposure, and the container `security_context` for
privileged operation. Identity and permissions are composed, not bundled:
`pod.service_account` references a KubernetesServiceAccount, and API permissions
come from KubernetesRbac grants targeting that identity.

## Example

```yaml
# Local development / offline-proof manifest exercising the full spec surface,
# including arms the live E2E scenarios exclude — the offline tofu plan and
# pulumi preview proofs run against this file.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesDaemonSet
metadata:
  name: hack-daemonset
  id: hack-daemonset-id
  org: hack-org
  env: hack-env
spec:
  namespace:
    value: hack-daemonset-ns
  create_namespace: true
  container:
    app:
      image:
        repo: busybox
        tag: "1.36"
      image_pull_policy: IfNotPresent
      working_dir: /
      command: ["/bin/sh", "-c"]
      args: ["while true; do ls /host/var/log >/dev/null 2>&1; sleep 30; done"]
      resources:
        requests:
          cpu: "10m"
          memory: "32Mi"
        limits:
          cpu: "100m"
          memory: "64Mi"
      ports:
        - name: metrics
          container_port: 9100
          protocol: TCP
          host_port: 9100
      env:
        variables:
          - name: LOG_LEVEL
            value: info
          - name: NODE_NAME
            field_ref:
              field_path: spec.nodeName
          - name: CPU_LIMIT
            resource_field_ref:
              resource: limits.cpu
        secrets:
          - name: AGENT_TOKEN
            value: hack-token
        env_from:
          - config_map_ref:
              name: hack-env-config
              optional: true
      liveness_probe:
        exec:
          command: ["/bin/sh", "-c", "true"]
        initial_delay_seconds: 5
        period_seconds: 10
      readiness_probe:
        exec:
          command: ["/bin/sh", "-c", "true"]
        period_seconds: 5
      startup_probe:
        exec:
          command: ["/bin/sh", "-c", "true"]
        failure_threshold: 30
        period_seconds: 2
      volume_mounts:
        - name: varlog
          mount_path: /host/var/log
          read_only: true
          host_path:
            path: /var/log
            type: Directory
        - name: runtime-sock
          mount_path: /run/containerd/containerd.sock
          read_only: true
          host_path:
            path: /run/containerd/containerd.sock
            type: Socket
        - name: scratch
          mount_path: /scratch
          empty_dir:
            medium: Memory
            size_limit: 32Mi
      lifecycle:
        post_start:
          exec:
            command: ["/bin/sh", "-c", "true"]
        pre_stop:
          exec:
            command: ["/bin/sleep", "5"]
      security_context:
        run_as_non_root: false
        read_only_root_filesystem: true
        allow_privilege_escalation: false
        capabilities:
          drop: ["ALL"]
          add: ["SYS_PTRACE"]
        seccomp_profile:
          type: RuntimeDefault
    sidecars:
      - name: buffer-shipper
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
      - name: init-hostcheck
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
      - key: node-role.kubernetes.io/control-plane
        operator: Exists
        effect: NoSchedule
      - key: dedicated
        operator: Equal
        value: hack
        effect: NoExecute
        tolerationSeconds: 300
    affinity:
      nodeAffinity:
        requiredDuringSchedulingIgnoredDuringExecution:
          nodeSelectorTerms:
            - matchExpressions:
                - key: kubernetes.io/arch
                  operator: In
                  values: ["arm64", "amd64"]
    security_context:
      run_as_user: 0
      fs_group: 0
      sysctls:
        - name: net.core.somaxconn
          value: "1024"
    termination_grace_period_seconds: 60
    dns_policy: ClusterFirstWithHostNet
    dns_config:
      options:
        - name: ndots
          value: "2"
    host_aliases:
      - ip: 203.0.113.10
        hostnames: ["legacy.internal.example"]
    host_network: true
    host_pid: true
  update_strategy:
    type: RollingUpdate
    max_unavailable: "1"
  min_ready_seconds: 5
  revision_history_limit: 5
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.container` | `KubernetesDaemonSetContainer` | yes |  |  |
| `spec.container.app` | [`WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) | yes |  |  |
| `spec.container.sidecars` | [`[]WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) |  |  |  |
| `spec.pod` | [`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) |  |  |  |
| `spec.updateStrategy` | `KubernetesDaemonSetUpdateStrategy` |  |  |  |
| `spec.updateStrategy.type` | `string` |  |  |  |
| `spec.updateStrategy.maxUnavailable` | `string` |  |  |  |
| `spec.updateStrategy.maxSurge` | `string` |  |  |  |
| `spec.minReadySeconds` | `int32` |  |  |  |
| `spec.revisionHistoryLimit` | `int32` |  |  |  |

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

### spec.container

`KubernetesDaemonSetContainer` · required

The containers of the per-node pod: one main agent container and any sidecars.
DaemonSet containers commonly need HostPath volume mounts (node logs, the
container runtime socket) and an elevated `security_context` — both are
per-container settings on WorkloadContainer.

- rule: {"required":true}

### spec.container.app

[`WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) · required

The main agent container. Expose node-local endpoints (metrics, health) through
each port's `host_port` — DaemonSets have no Service.

Its fields are described once, on the [WorkloadContainer](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) page.

- rule: {"required":true}

### spec.container.sidecars

[`[]WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md)

Sidecar containers running alongside the agent on every node. Sidecars are full
containers: probes, mounts, security context, and lifecycle hooks all apply.
Each sidecar must be named.

Its fields are described once, on the [[]WorkloadContainer](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) page.

- rule: Every sidecar container must have a name

### spec.pod

[`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md)

Pod-level configuration shared by every node's pod: identity (ServiceAccount
reference), init containers, scheduling (which nodes run the agent —
node_selector, tolerations, affinity), host namespaces (host_network, host_pid),
security hardening, DNS, and termination behavior. Host-network agents that
resolve cluster services should also set `dns_policy: ClusterFirstWithHostNet`.

Its fields are described once, on the [WorkloadPod](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) page.

### spec.updateStrategy

`KubernetesDaemonSetUpdateStrategy`

How pods are replaced when the spec changes. Omit for the Kubernetes default:
RollingUpdate, at most 1 node's pod unavailable at a time.

- rule: max_unavailable and max_surge cannot both be 0 — the rollout would be unable to make progress

### spec.updateStrategy.type

`string`

"RollingUpdate" (default) replaces pods node by node within the
max_unavailable/max_surge bounds; "OnDelete" only recreates a pod (with the new
template) when someone deletes it — full manual control per node, used when
agent restarts must be coordinated with node maintenance.

- rule: Update strategy type must be either "RollingUpdate" or "OnDelete"

### spec.updateStrategy.maxUnavailable

`string`

Maximum nodes whose pod may be unavailable during a rolling update — absolute
("2") or percentage ("10%"). Kubernetes defaults to 1: one node's agent down at
a time. Raise it to speed rollouts across large fleets when a brief per-node
agent gap is acceptable. Ignored for OnDelete.

### spec.updateStrategy.maxSurge

`string`

Maximum nodes that may run BOTH the old and new pod during a rolling update —
absolute ("1") or percentage ("10%"). Kubernetes defaults to 0. Surging gives
gapless updates for agents that must never miss data (log shippers), at the cost
of doubled per-node resource usage during the update — and it requires the old
and new pods to coexist, so it cannot be combined with exclusive host ports.
Cannot be 0 when max_unavailable is 0. Ignored for OnDelete.

### spec.minReadySeconds

`int32` · optional (explicit presence)

Seconds a new pod must stay ready (no container crashes) before it counts as
available during rollouts. A cheap flap detector — 10–30s catches a crashing
agent build before the rollout replaces it on every node.

- rule: {"int32":{"gte":0}}

### spec.revisionHistoryLimit

`int32` · optional (explicit presence)

How many old ControllerRevisions are retained for rollback. Kubernetes defaults
to 10; 0 disables rollback entirely.

- rule: {"int32":{"gte":0}}

## Validation Rules

- `pod.secret_delivery.external_secret.locations`: With pod.secretDelivery.externalSecret, external-secrets reads each secret from the store, so each one names where it lives: a remoteRef, or on Planton a $secret/ reference. A literal value or a valueFrom output would land in the ExternalSecret in plain text -- deliver those as a Kubernetes Secret, or keep them in your own vault
- `pod.secret_delivery.remote_ref.needs_external_secret`: A secret's remoteRef names where it lives in an external-secrets store, so the pod needs pod.secretDelivery.externalSecret naming that store

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesDaemonSet, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | The namespace the workload was deployed into. |
| `status.outputs.daemon_set_name` | `string` | The name of the DaemonSet object as created in the cluster. |
| `status.outputs.selector_labels` | `string` | The pod selector labels as a "k=v,k=v" string — the exact labels the DaemonSet selects on, ready for NetworkPolicy podSelectors, `kubectl get pods -l`, and pod-affinity terms in sibling workloads. |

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

## See Also

- [Overview](../README.md)
