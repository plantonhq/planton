# KubernetesStatefulSet

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesStatefulSetSpec** deploys a stateful application on a Kubernetes
cluster as an apps/v1 StatefulSet: every replica gets a stable name
(<name>-0, <name>-1, ...), stable per-replica DNS through a headless Service the
module derives from the resource name, and its own PersistentVolumeClaim stamped
from `volume_claim_templates`. This is the kind for databases, message brokers,
and consensus systems — anything where replicas are NOT interchangeable. For
stateless services use KubernetesDeployment; for run-to-completion work use
KubernetesJob/KubernetesCronJob.

External exposure is composed, never embedded: this kind exports its governing
Service and selector labels, and first-class exposure kinds (KubernetesIngress,
KubernetesHttpRoute and the other Gateway API route kinds, with certificates)
reference them — so every piece of exposure infrastructure is a visible node
in the resource graph.

DEPLOY-TARGET CONTRACT: this kind is a Service Hub deployment target. Deployment
pipelines inject the freshly built artifact at exactly one stable path —
`spec.container.app.image` (repo + tag). That path is part of the kind's public
contract and must survive any future spec evolution.

## Example

```yaml
# Local development / offline-proof manifest exercising the full spec surface,
# including arms the live E2E scenarios exclude — the offline tofu plan and
# pulumi preview proofs run against this file.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesStatefulSet
metadata:
  name: hack-statefulset
  id: hack-statefulset-id
  org: hack-org
  env: hack-env
spec:
  namespace:
    value: hack-statefulset-ns
  create_namespace: true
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
        - name: metrics
          container_port: 9113
          protocol: TCP
          service_port: 9113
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
          - name: DB_PASSWORD
            value: hack-password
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
        - name: data
          mount_path: /var/lib/data
          pvc:
            claim_name: data
        - name: wal
          mount_path: /var/lib/wal
          pvc:
            claim_name: wal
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
        run_as_non_root: true
        read_only_root_filesystem: false
        allow_privilege_escalation: false
        capabilities:
          drop: ["ALL"]
          add: ["NET_BIND_SERVICE"]
        seccomp_profile:
          type: RuntimeDefault
    sidecars:
      - name: metrics-exporter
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
          - name: data
            mount_path: /data
            read_only: true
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
      - name: init-datadir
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
        requiredDuringSchedulingIgnoredDuringExecution:
          - labelSelector:
              matchLabels:
                app: hack-statefulset
            topologyKey: kubernetes.io/hostname
    topologySpreadConstraints:
      - maxSkew: 1
        topologyKey: topology.kubernetes.io/zone
        whenUnsatisfiable: ScheduleAnyway
        labelSelector:
          matchLabels:
            app: hack-statefulset
    security_context:
      run_as_user: 101
      run_as_group: 101
      run_as_non_root: true
      fs_group: 101
      fs_group_change_policy: OnRootMismatch
      sysctls:
        - name: net.core.somaxconn
          value: "1024"
    termination_grace_period_seconds: 120
    dns_policy: ClusterFirst
    dns_config:
      options:
        - name: ndots
          value: "2"
    host_aliases:
      - ip: 203.0.113.10
        hostnames: ["legacy.internal.example"]
  availability:
    replicas: 3
    pod_disruption_budget:
      enabled: true
      min_available: "2"
    min_ready_seconds: 5
    revision_history_limit: 5
  volume_claim_templates:
    - metadata:
        name: data
      spec:
        accessModes:
          - ReadWriteOnce
        storageClassName:
          value: standard
        resources:
          requests:
            storage: "1Gi"
        volumeMode: Filesystem
    - metadata:
        name: wal
      spec:
        accessModes:
          - ReadWriteOnce
        resources:
          requests:
            storage: "500Mi"
  update_strategy:
    type: RollingUpdate
    partition: 1
  pod_management_policy: Parallel
  pvc_retention_policy:
    when_deleted: Delete
    when_scaled: Retain
  ordinals:
    start: 1
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.container` | `KubernetesStatefulSetContainer` | yes |  |  |
| `spec.container.app` | [`WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) | yes |  |  |
| `spec.container.sidecars` | [`[]WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) |  |  |  |
| `spec.pod` | [`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) |  |  |  |
| `spec.availability` | `KubernetesStatefulSetAvailability` |  |  |  |
| `spec.availability.replicas` | `int32` |  |  |  |
| `spec.availability.podDisruptionBudget` | `KubernetesStatefulSetPodDisruptionBudget` |  |  |  |
| `spec.availability.podDisruptionBudget.enabled` | `bool` |  |  |  |
| `spec.availability.podDisruptionBudget.minAvailable` | `string` |  |  |  |
| `spec.availability.podDisruptionBudget.maxUnavailable` | `string` |  |  |  |
| `spec.availability.minReadySeconds` | `int32` |  |  |  |
| `spec.availability.revisionHistoryLimit` | `int32` |  |  |  |
| `spec.volumeClaimTemplates` | `[]KubernetesStatefulSetVolumeClaimTemplate` |  |  |  |
| `spec.volumeClaimTemplates[].metadata` | `KubernetesStatefulSetVolumeClaimTemplateMetadata` | yes |  |  |
| `spec.volumeClaimTemplates[].metadata.name` | `string` | yes |  |  |
| `spec.volumeClaimTemplates[].metadata.labels` | `map<string, string>` |  |  |  |
| `spec.volumeClaimTemplates[].metadata.annotations` | `map<string, string>` |  |  |  |
| `spec.volumeClaimTemplates[].spec` | [`KubernetesCoreV1ApiPersistentVolumeClaimSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) | yes |  |  |
| `spec.updateStrategy` | `KubernetesStatefulSetUpdateStrategy` |  |  |  |
| `spec.updateStrategy.type` | `string` |  |  |  |
| `spec.updateStrategy.partition` | `int32` |  |  |  |
| `spec.updateStrategy.maxUnavailable` | `string` |  |  |  |
| `spec.podManagementPolicy` | `string` |  |  |  |
| `spec.pvcRetentionPolicy` | `KubernetesStatefulSetPvcRetentionPolicy` |  |  |  |
| `spec.pvcRetentionPolicy.whenDeleted` | `string` |  |  |  |
| `spec.pvcRetentionPolicy.whenScaled` | `string` |  |  |  |
| `spec.ordinals` | `KubernetesStatefulSetOrdinals` |  |  |  |
| `spec.ordinals.start` | `int32` |  |  |  |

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

`KubernetesStatefulSetContainer` · required

The containers of every replica: one main application container and any sidecars.
All containers share the pod's network namespace and volumes. Mount the
per-replica storage by declaring a volume mount whose PVC claim name matches a
`volume_claim_templates` entry.

- rule: {"required":true}

### spec.container.app

[`WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) · required

The main application container. Its ports drive the workload's Services (both the
headless governing Service and the client-facing one), and its image is the
pipeline injection point.

Its fields are described once, on the [WorkloadContainer](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) page.

- rule: {"required":true}

### spec.container.sidecars

[`[]WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md)

Sidecar containers running alongside the app in every replica — metrics
exporters, backup agents, connection poolers. Sidecars are full containers:
probes, mounts, security context, and lifecycle hooks all apply, and they may
mount the same volume claim templates as the app. Each sidecar must be named.

Its fields are described once, on the [[]WorkloadContainer](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) page.

- rule: Every sidecar container must have a name

### spec.pod

[`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md)

Pod-level configuration shared by all replicas: identity (ServiceAccount
reference), init containers, scheduling, security hardening, DNS, and termination
behavior. For clustered stateful systems, size
`termination_grace_period_seconds` to cover a clean member handoff.

Its fields are described once, on the [WorkloadPod](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) page.

### spec.availability

`KubernetesStatefulSetAvailability`

Availability configuration: replica count, disruption budget, and rollout
safeguards. Omit for a single-replica set with Kubernetes defaults. StatefulSets
deliberately have no inline autoscaling here — stateful members join and leave
through application-aware procedures; an external autoscaler sizes the set only
when `availability.replicas` is left unset.

### spec.availability.replicas

`int32` · optional (explicit presence)

Desired replica count. Set, it is the size every apply holds the StatefulSet to.
Unset, the size is left to Kubernetes or to an external autoscaler (a
KubernetesHorizontalPodAutoscaler or a KEDA ScaledObject targeting this
StatefulSet): it starts with 1 pod, and an apply never changes the live count.
Scaling a stateful system is not free: new members must sync data, and removed
members' PVCs follow `pvc_retention_policy.when_scaled`.

- rule: {"int32":{"gte":0}}

### spec.availability.podDisruptionBudget

`KubernetesStatefulSetPodDisruptionBudget`

PodDisruptionBudget guarding availability during voluntary disruptions (node
drains, cluster upgrades). Especially important for quorum-based systems — e.g.
a 3-member cluster typically sets min_available "2" so a drain can never break
quorum.

- rule: Set exactly one of min_available or max_unavailable (defaults to min_available: "1" when both are empty)

### spec.availability.podDisruptionBudget.enabled

`bool`

Enables PDB creation.

### spec.availability.podDisruptionBudget.minAvailable

`string`

Minimum pods that must stay available — absolute ("2") or percentage ("50%").
For a quorum system of N members, set the quorum size (e.g. "2" for a 3-member
cluster) so voluntary disruptions can never take availability below it.

### spec.availability.podDisruptionBudget.maxUnavailable

`string`

Maximum pods that may be down — absolute or percentage. Alternative to
min_available; do not set both.

### spec.availability.minReadySeconds

`int32` · optional (explicit presence)

Seconds a new pod must stay ready (no container crashes) before it counts as
available during rollouts. A cheap flap detector — 10–30s catches crash-on-first-
request regressions before the rollout proceeds to the next ordinal.

- rule: {"int32":{"gte":0}}

### spec.availability.revisionHistoryLimit

`int32` · optional (explicit presence)

How many old ControllerRevisions are retained for rollback. Kubernetes defaults
to 10; 0 disables rollback entirely.

- rule: {"int32":{"gte":0}}

### spec.volumeClaimTemplates

`[]KubernetesStatefulSetVolumeClaimTemplate`

PersistentVolumeClaim templates. Each replica gets its OWN PVC stamped from each
template, named <template-name>-<statefulset-name>-<ordinal>, and keeps it across
pod restarts and rescheduling — this is what makes the storage stateful. Mount a
template in a container via `volume_mounts` with a PVC source whose claim name is
the template's name.

- rule: A volume claim template needs at least one access mode in spec.accessModes (ReadWriteOnce suits per-replica storage)
- rule: A volume claim template needs its size in spec.resources.requests.storage (e.g. "10Gi")

### spec.volumeClaimTemplates[].metadata

`KubernetesStatefulSetVolumeClaimTemplateMetadata` · required

The claim's name, labels and annotations.

- rule: {"required":true}

### spec.volumeClaimTemplates[].metadata.name

`string` · required

The template's name: the claim name containers reference in their PVC
volume mounts. A lowercase DNS label.

- rule: Volume claim template name must be a lowercase DNS label (alphanumeric and hyphens, starting and ending with an alphanumeric character, e.g. "data")
- rule: {"required":true}

### spec.volumeClaimTemplates[].metadata.labels

`map<string, string>`

Labels on every claim stamped from the template.

### spec.volumeClaimTemplates[].metadata.annotations

`map<string, string>`

Annotations on every claim stamped from the template (a snapshot
policy's hint, for example).

### spec.volumeClaimTemplates[].spec

[`KubernetesCoreV1ApiPersistentVolumeClaimSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) · required

The claim's spec: access modes, requested storage, the StorageClass, the
volume mode, a data source to populate it from, a selector for a
pre-provisioned volume, and the volume attributes class. Growing
`resources.requests.storage` later needs a StorageClass that allows volume
expansion.

Its fields are described once, on the [KubernetesCoreV1ApiPersistentVolumeClaimSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) page.

- rule: {"required":true}

### spec.updateStrategy

`KubernetesStatefulSetUpdateStrategy`

How pods are replaced when the spec changes. Omit for the Kubernetes default:
RollingUpdate, replacing pods one at a time from the highest ordinal down.

### spec.updateStrategy.type

`string`

"RollingUpdate" (default) replaces pods in reverse ordinal order, waiting for
each replacement to become ready; "OnDelete" only recreates a pod (with the new
template) when someone deletes it — full manual control, used when each member
needs operator-driven update steps.

- rule: Update strategy type must be either "RollingUpdate" or "OnDelete"

### spec.updateStrategy.partition

`int32` · optional (explicit presence)

Canary-by-ordinal: during a rolling update only pods with ordinal >= partition
are updated; pods below it keep the old template. E.g. with 5 replicas and
partition 4, only pod -4 gets the new version — validate it, then lower the
partition step by step (finally to 0) to roll the rest. Defaults to 0 (update
everything).

- rule: {"int32":{"gte":0}}

### spec.updateStrategy.maxUnavailable

`string`

Maximum pods that may be unavailable during a rolling update — absolute ("2") or
percentage ("10%"). Values above 1 update multiple ordinals in parallel. Requires
the MaxUnavailableStatefulSet feature gate, which is not enabled on every
cluster — leave empty for the universally supported one-at-a-time default, and
note it has little effect under the OrderedReady pod management policy.

### spec.podManagementPolicy

`string`

How pods are created and deleted during scale operations. "OrderedReady" (the
Kubernetes default) proceeds one pod at a time, waiting for each to be ready —
what most clustered systems need for safe bootstrap; "Parallel" launches and
deletes all pods at once — faster for systems that coordinate membership
themselves (e.g. Cassandra). Does not affect update ordering.

- rule: Pod management policy must be either "OrderedReady" or "Parallel"

### spec.pvcRetentionPolicy

`KubernetesStatefulSetPvcRetentionPolicy`

What happens to the PVCs stamped from `volume_claim_templates` when the
StatefulSet is deleted or scaled down. Omit for the Kubernetes default: retain
everything, requiring manual PVC cleanup.

### spec.pvcRetentionPolicy.whenDeleted

`string`

What happens to the PVCs when the StatefulSet itself is deleted. "Retain"
(default) keeps them — re-creating the StatefulSet with the same name re-adopts
the data; "Delete" removes them with the workload — irreversible data loss unless
the data is replicated or backed up elsewhere.

- rule: when_deleted must be either "Retain" or "Delete"

### spec.pvcRetentionPolicy.whenScaled

`string`

What happens to the PVCs of excess replicas when the StatefulSet is scaled down.
"Retain" (default) keeps them, so scaling back up rejoins members with their data
intact — the safe choice for databases; "Delete" removes them on scale-down, so a
later scale-up starts those members empty (they must re-sync from peers).

- rule: when_scaled must be either "Retain" or "Delete"

### spec.ordinals

`KubernetesStatefulSetOrdinals`

Replica ordinal numbering. Omit for the default 0-based ordinals
(<name>-0, <name>-1, ...).

### spec.ordinals.start

`int32` · optional (explicit presence)

The first replica's index. Defaults to 0 (pods <name>-0 through <name>-(N-1)).
Set to number replicas from an alternate base (e.g. 1-indexed to match an
existing convention) or to migrate replicas between StatefulSets by carving up
disjoint ordinal ranges.

- rule: {"int32":{"gte":0}}

## Validation Rules

- `pod.secret_delivery.external_secret.locations`: With pod.secretDelivery.externalSecret, external-secrets reads each secret from the store, so each one names where it lives: a remoteRef, or on Planton a $secret/ reference. A literal value or a valueFrom output would land in the ExternalSecret in plain text -- deliver those as a Kubernetes Secret, or keep them in your own vault
- `pod.secret_delivery.remote_ref.needs_external_secret`: A secret's remoteRef names where it lives in an external-secrets store, so the pod needs pod.secretDelivery.externalSecret naming that store

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesStatefulSet, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | The namespace the workload was deployed into. |
| `status.outputs.stateful_set_name` | `string` | The name of the StatefulSet object as created in the cluster. |
| `status.outputs.service` | `string` | The headless governing Service of the StatefulSet — the Service that gives each replica its stable per-pod DNS name. Load-balanced client access also goes through this name. |
| `status.outputs.selector_labels` | `string` | The pod selector labels as a "k=v,k=v" string — the exact labels the Service selects on, ready for NetworkPolicy podSelectors, `kubectl get pods -l`, and pod-affinity terms in sibling workloads. |
| `status.outputs.port_forward_command` | `string` | Ready-to-run port-forward command for reaching the workload from a developer machine without any external exposure. ex: kubectl port-forward -n my-ns service/my-db 5432:5432 |
| `status.outputs.kube_endpoint` | `string` | In-cluster DNS endpoint of the Service — the handle exposure kinds (KubernetesIngress, KubernetesHttpRoute and the other Gateway API route kinds) and sibling workloads connect to. ex: my-db.my-ns.svc.cluster.local |
| `status.outputs.pod_dns_template` | `string` | Template for each replica's stable DNS name: "<name>-<ordinal>.<service>.<namespace>.svc.cluster.local". Substitute the ordinal to address a specific member — e.g. replica 0 of a StatefulSet "my-db" in namespace "my-ns" is "my-db-0.my-db.my-ns.svc.cluster.local". This is how clustered clients build their member lists. |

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
| `spec.volumeClaimTemplates[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |

## See Also

- [Overview](../README.md)
