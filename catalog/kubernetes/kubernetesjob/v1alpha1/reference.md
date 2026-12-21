# KubernetesJob

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**KubernetesJobSpec** runs work to completion on a Kubernetes cluster as a
batch/v1 Job: pods are created, execute until they succeed (or exhaust their
retry budget), and are never restarted once the Job finishes. This is the kind
for one-shot work — data migrations, backfills, report generation, parallel
batch processing. For work that runs on a schedule use KubernetesCronJob; for
always-on services use KubernetesDeployment.

The batch controls sit flat at the spec level, mirroring the upstream JobSpec
one-to-one: parallelism/completions shape how many pods run, backoff_limit and
pod_failure_policy shape how failures are handled, and completion_mode selects
between interchangeable pods (NonIndexed) and numbered partitions (Indexed).

## Example

```yaml
# Local development / offline-proof manifest exercising the full spec surface,
# including arms the live E2E scenarios exclude — the offline tofu plan and
# pulumi preview proofs run against this file.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesJob
metadata:
  name: hack-job
  id: hack-job-id
  org: hack-org
  env: hack-env
spec:
  namespace:
    value: hack-job-ns
  create_namespace: true
  container:
    app:
      image:
        repo: busybox
        tag: "1.36"
      image_pull_policy: IfNotPresent
      working_dir: /work
      command: ["/bin/sh", "-c"]
      args: ["echo processing index $JOB_COMPLETION_INDEX && cat /work/marker.txt && echo done"]
      resources:
        requests:
          cpu: "10m"
          memory: "32Mi"
        limits:
          cpu: "100m"
          memory: "64Mi"
      env:
        variables:
          - name: BATCH_SIZE
            value: "100"
          - name: POD_NAME
            field_ref:
              field_path: metadata.name
          - name: CPU_LIMIT
            resource_field_ref:
              resource: limits.cpu
        secrets:
          - name: API_TOKEN
            value: hack-token
          - name: DB_PASSWORD
            secret_ref:
              name: hack-existing-secret
              key: password
        env_from:
          - config_map_ref:
              name: hack-env-config
              optional: true
      volume_mounts:
        - name: work
          mount_path: /work
          empty_dir:
            size_limit: 32Mi
        - name: host-data
          mount_path: /host-data
          read_only: true
          host_path:
            path: /var/tmp
            type: Directory
      lifecycle:
        post_start:
          exec:
            command: ["/bin/sh", "-c", "true"]
      security_context:
        run_as_non_root: true
        read_only_root_filesystem: false
        allow_privilege_escalation: false
        capabilities:
          drop: ["ALL"]
        seccomp_profile:
          type: RuntimeDefault
    sidecars:
      # Sidecars in a Job must exit for the pod to complete; this one does.
      - name: log-flusher
        image:
          repo: busybox
          tag: "1.36"
        command: ["/bin/sh", "-c", "echo logs flushed"]
        resources:
          requests:
            cpu: "5m"
            memory: "16Mi"
          limits:
            cpu: "50m"
            memory: "32Mi"
        volume_mounts:
          - name: work
            mount_path: /work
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
      - name: init-marker
        image:
          repo: busybox
          tag: "1.36"
        command: ["/bin/sh", "-c", "echo prepared > /work/marker.txt"]
        volume_mounts:
          - name: work
            mount_path: /work
    labels:
      team: hack
    annotations:
      example.org/owner: hack
    nodeSelector:
      kubernetes.io/os: linux
    tolerations:
      - key: dedicated
        operator: Equal
        value: batch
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
                  app: hack-job
              topologyKey: kubernetes.io/hostname
    topologySpreadConstraints:
      - maxSkew: 1
        topologyKey: topology.kubernetes.io/zone
        whenUnsatisfiable: ScheduleAnyway
        labelSelector:
          matchLabels:
            app: hack-job
    security_context:
      run_as_user: 1000
      run_as_group: 1000
      run_as_non_root: true
      fs_group: 1000
      fs_group_change_policy: OnRootMismatch
    termination_grace_period_seconds: 30
    dns_policy: ClusterFirst
    dns_config:
      options:
        - name: ndots
          value: "2"
    host_aliases:
      - ip: 203.0.113.10
        hostnames: ["legacy.internal.example"]
  parallelism: 2
  completions: 4
  completion_mode: Indexed
  backoff_limit: 6
  backoff_limit_per_index: 2
  max_failed_indexes: 1
  active_deadline_seconds: 600
  ttl_seconds_after_finished: 3600
  suspend: false
  restart_policy: Never
  pod_failure_policy:
    rules:
      - action: FailJob
        on_exit_codes:
          container_name: ""
          operator: In
          values: [42]
      - action: FailIndex
        on_exit_codes:
          container_name: log-flusher
          operator: NotIn
          values: [1, 2]
      - action: Ignore
        on_pod_conditions:
          - type: DisruptionTarget
            status: "True"
      - action: Count
        on_pod_conditions:
          - type: ConfigIssue
            status: Unknown
  success_policy:
    rules:
      - succeeded_indexes: "0"
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.container` | `KubernetesJobContainer` | yes |  |  |
| `spec.container.app` | [`WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) | yes |  |  |
| `spec.container.sidecars` | [`[]WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) |  |  |  |
| `spec.pod` | [`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) |  |  |  |
| `spec.parallelism` | `int32` |  | `1` |  |
| `spec.completions` | `int32` |  | `1` |  |
| `spec.completionMode` | `string` |  | `NonIndexed` |  |
| `spec.backoffLimit` | `int32` |  | `6` |  |
| `spec.backoffLimitPerIndex` | `uint32` |  |  |  |
| `spec.maxFailedIndexes` | `uint32` |  |  |  |
| `spec.activeDeadlineSeconds` | `int64` |  |  |  |
| `spec.ttlSecondsAfterFinished` | `int32` |  |  |  |
| `spec.suspend` | `bool` |  |  |  |
| `spec.restartPolicy` | `string` |  | `Never` |  |
| `spec.podFailurePolicy` | `KubernetesJobPodFailurePolicy` |  |  |  |
| `spec.podFailurePolicy.rules` | `[]KubernetesJobPodFailurePolicyRule` | yes |  |  |
| `spec.podFailurePolicy.rules[].action` | `string` | yes |  |  |
| `spec.podFailurePolicy.rules[].onExitCodes` | `KubernetesJobPodFailurePolicyOnExitCodes` |  |  |  |
| `spec.podFailurePolicy.rules[].onExitCodes.containerName` | `string` |  |  |  |
| `spec.podFailurePolicy.rules[].onExitCodes.operator` | `string` | yes |  |  |
| `spec.podFailurePolicy.rules[].onExitCodes.values` | `[]int32` | yes |  |  |
| `spec.podFailurePolicy.rules[].onPodConditions` | `[]KubernetesJobPodFailurePolicyOnPodCondition` |  |  |  |
| `spec.podFailurePolicy.rules[].onPodConditions[].type` | `string` | yes |  |  |
| `spec.podFailurePolicy.rules[].onPodConditions[].status` | `string` |  | `True` |  |
| `spec.successPolicy` | `KubernetesJobSuccessPolicy` |  |  |  |
| `spec.successPolicy.rules` | `[]KubernetesJobSuccessPolicyRule` | yes |  |  |
| `spec.successPolicy.rules[].succeededIndexes` | `string` |  |  |  |
| `spec.successPolicy.rules[].succeededCount` | `int32` |  |  |  |
| `spec.managedBy` | `string` |  |  |  |
| `spec.podReplacementPolicy` | `string` |  |  |  |
| `spec.scheduling` | `KubernetesJobSchedulingConfiguration` |  |  |  |
| `spec.scheduling.disruptionMode` | `KubernetesJobPodGroupDisruptionMode` |  |  |  |
| `spec.scheduling.disruptionMode.all` | `KubernetesJobPodGroupAllDisruptionMode` |  |  |  |
| `spec.scheduling.disruptionMode.single` | `KubernetesJobPodGroupSingleDisruptionMode` |  |  |  |
| `spec.scheduling.resourceClaims` | `[]KubernetesJobPodGroupResourceClaim` |  |  |  |
| `spec.scheduling.resourceClaims[].name` | `string` | yes |  |  |
| `spec.scheduling.resourceClaims[].resourceClaimName` | `string` |  |  |  |
| `spec.scheduling.resourceClaims[].resourceClaimTemplateName` | `string` |  |  |  |
| `spec.scheduling.schedulingConstraints` | `KubernetesJobPodGroupSchedulingConstraints` |  |  |  |
| `spec.scheduling.schedulingConstraints.topology` | `[]KubernetesJobTopologyConstraint` |  |  |  |
| `spec.scheduling.schedulingConstraints.topology[].key` | `string` | yes |  |  |
| `spec.scheduling.schedulingPolicy` | `KubernetesJobPodGroupSchedulingPolicy` |  |  |  |
| `spec.scheduling.schedulingPolicy.basic` | `KubernetesJobPodGroupBasicSchedulingPolicy` |  |  |  |
| `spec.scheduling.schedulingPolicy.gang` | `KubernetesJobPodGroupGangSchedulingPolicy` |  |  |  |
| `spec.scheduling.schedulingPolicy.gang.minCount` | `int32` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

The namespace to run the Job in. Accepts a literal namespace name or a
reference to a KubernetesNamespace resource, so an infra chart creates the
namespace and the Job in one run.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.createNamespace

`bool`

When true, the module creates the namespace if it does not exist. Leave false
when the namespace is owned by a KubernetesNamespace resource or pre-exists.

### spec.container

`KubernetesJobContainer` · required

The containers of every Job pod: one main application container that performs
the work and any sidecars. All containers share the pod's network namespace
and volumes.

- rule: {"required":true}

### spec.container.app

[`WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) · required

The main application container — the process that performs the batch work
and whose exit code decides the pod's success or failure.

Its fields are described once, on the [WorkloadContainer](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) page.

- rule: {"required":true}

### spec.container.sidecars

[`[]WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md)

Sidecar containers running alongside the app in every Job pod — log
shippers, proxies. Sidecars are full containers: probes, mounts, security
context, and lifecycle hooks all apply. Each sidecar must be named.
WARNING: a Job pod only completes when ALL its containers exit — a sidecar
that never exits keeps the Job running forever. Use termination-aware
sidecars, or have the app signal them to shut down when its work is done.

Its fields are described once, on the [[]WorkloadContainer](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) page.

- rule: Every sidecar container must have a name

### spec.pod

[`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md)

Pod-level configuration shared by every Job pod: identity (ServiceAccount
reference), init containers, scheduling, security hardening, DNS, and
termination behavior.

Its fields are described once, on the [WorkloadPod](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) page.

### spec.parallelism

`int32` · optional (explicit presence)

Maximum number of pods running at any one time. The controller runs fewer
when the remaining work is smaller (completions minus successes). Defaults
to 1 — sequential execution; raise it to fan out parallel batch work.

- default: `1`
- rule: {"int32":{"gte":0}}

### spec.completions

`int32` · optional (explicit presence)

Number of successful pod completions required for the Job to succeed.
Defaults to 1. In Indexed mode this is also the number of indexes — each
pod is assigned an index from 0 to completions-1 and the Job completes when
every index has one successful pod.

- default: `1`
- rule: {"int32":{"gte":0}}

### spec.completionMode

`string` · optional (explicit presence)

How pod completions are tracked. "NonIndexed" (default): pods are
interchangeable and the Job completes after `completions` successes.
"Indexed": each pod receives a completion index (0 to completions-1, exposed
via the batch.kubernetes.io/job-completion-index annotation and the pod
hostname), so each pod can claim its own partition of the work — the mode
for parallel processing of partitioned data.

- default: `NonIndexed`
- rule: Completion mode must be either "NonIndexed" or "Indexed"

### spec.backoffLimit

`int32` · optional (explicit presence)

Number of pod-failure retries before the whole Job is marked failed.
Kubernetes defaults to 6, with exponential back-off between retries. Note:
when backoff_limit_per_index is set, upstream stops counting failures
globally and this limit is effectively unlimited unless set explicitly.

- default: `6`
- rule: {"int32":{"gte":0}}

### spec.backoffLimitPerIndex

`uint32` · optional (explicit presence)

Retry budget per completion index instead of per Job — one flaky partition
exhausts only its own retries rather than the whole Job's. Indexed mode
only, and requires restart_policy "Never". Unset keeps the global
backoff_limit behavior.

### spec.maxFailedIndexes

`uint32` · optional (explicit presence)

Maximum number of indexes that may fail (exhaust their per-index retries)
before the entire Job is marked failed and terminated. Requires
backoff_limit_per_index. Unset lets every index run to its own outcome and
the Job completes with whatever mix of succeeded and failed indexes results.

### spec.activeDeadlineSeconds

`int64` · optional (explicit presence)

Hard wall-clock limit in seconds for the whole Job, counted from its start
time. When exceeded, all running pods are killed and the Job is marked
failed — regardless of remaining retries. Unset means no deadline. The
standard guard against runaway batch work; note that suspending the Job
resets this timer.

- rule: {"int64":{"gte":"1"}}

### spec.ttlSecondsAfterFinished

`int32` · optional (explicit presence)

Seconds after the Job finishes (success or failure) before the Job and its
pods are automatically deleted. 0 deletes immediately on finish; unset means
the Job persists until deleted manually — keep some retention if you rely on
`kubectl logs` for post-mortems.

- rule: {"int32":{"gte":0}}

### spec.suspend

`bool`

When true, the controller creates no pods for this Job. Suspending a running
Job deletes its active pods (design the workload to tolerate that) and
resets the start time — and with it the active_deadline_seconds timer.

### spec.restartPolicy

`string` · optional (explicit presence)

What the kubelet does when a container in a Job pod exits non-zero: "Never"
(default) leaves the pod failed and lets the Job controller create a
replacement pod, keeping one pod per attempt for debugging; "OnFailure"
restarts the container in place, reusing the pod. "Always" is invalid for
Jobs — it would restart even successfully completed containers, so the Job
could never finish.

- default: `Never`
- rule: Restart policy must be either "Never" or "OnFailure" — "Always" would restart completed containers and the Job could never finish

### spec.podFailurePolicy

`KubernetesJobPodFailurePolicy`

Fine-grained handling of pod failures based on container exit codes or pod
conditions — e.g. fail the whole Job immediately on a "misconfiguration"
exit code, or ignore failures caused by node disruption so they don't burn
the retry budget. Omit for the default behavior (every failure counts
toward backoff_limit).

### spec.podFailurePolicy.rules

`[]KubernetesJobPodFailurePolicyRule` · required

Ordered rules; the first rule matching a pod failure decides its handling.

- rule: {"repeated":{"minItems":"1"}}
- rule: Set exactly one of on_exit_codes or on_pod_conditions per rule

### spec.podFailurePolicy.rules[].action

`string` · required

What happens when the rule matches. "FailJob": the whole Job is marked
failed immediately and all running pods are terminated, ignoring
backoff_limit — for unrecoverable errors like misconfiguration. "Ignore":
the failure does not count toward backoff_limit and a replacement pod is
created — for infrastructure-caused failures like node disruption.
"Count": the default handling, the failure counts toward backoff_limit.
"FailIndex": only the pod's completion index is marked failed and not
retried — Indexed mode only, and requires backoff_limit_per_index.

- rule: Action must be one of "FailJob", "Ignore", "Count", or "FailIndex"
- rule: {"required":true}

### spec.podFailurePolicy.rules[].onExitCodes

`KubernetesJobPodFailurePolicyOnExitCodes`

Trigger on container exit codes — e.g. exit code 42 meaning "bad input,
do not retry".

### spec.podFailurePolicy.rules[].onExitCodes.containerName

`string`

Restricts the exit-code check to the named container (app, sidecar, or
init container). Empty matches any container in the pod.

### spec.podFailurePolicy.rules[].onExitCodes.operator

`string` · required

How exit codes relate to `values`: "In" matches when a failed container's
exit code is in the set; "NotIn" matches when it is not.

- rule: Operator must be either "In" or "NotIn"
- rule: {"required":true}

### spec.podFailurePolicy.rules[].onExitCodes.values

`[]int32` · required

The exit codes checked against the operator. Must not contain duplicates,
and cannot contain 0 for the "In" operator — exit code 0 is success and is
excluded from the check.

- rule: {"repeated":{"minItems":"1"}}

### spec.podFailurePolicy.rules[].onPodConditions

`[]KubernetesJobPodFailurePolicyOnPodCondition`

Trigger on pod conditions — e.g. type "DisruptionTarget" to recognize
pods killed by node drains or preemption. The rule matches when at least
one pattern matches an actual pod condition.

### spec.podFailurePolicy.rules[].onPodConditions[].type

`string` · required

The pod condition type to match, e.g. "DisruptionTarget" (pod terminated
by node drain, preemption, or taint eviction).

- rule: {"required":true}

### spec.podFailurePolicy.rules[].onPodConditions[].status

`string` · optional (explicit presence)

The condition status that must be present for the match. Defaults to
"True" — the overwhelmingly common intent.

- default: `True`
- rule: Condition status must be one of "True", "False", or "Unknown"

### spec.successPolicy

`KubernetesJobSuccessPolicy`

Early-success criteria for Indexed Jobs — declare the Job succeeded once
the leading indexes (or enough indexes) finish, without waiting for every
index. Omit for the default behavior (success requires `completions`
successful pods).

### spec.successPolicy.rules

`[]KubernetesJobSuccessPolicyRule` · required

Alternative success rules; the Job succeeds when any one of them is met.

- rule: {"repeated":{"minItems":"1"}}
- rule: Each success rule must set at least one of succeeded_indexes or succeeded_count

### spec.successPolicy.rules[].succeededIndexes

`string`

Indexes that must succeed, as comma-separated integers or ranges within
0 to completions-1 — e.g. "0" (leader only) or "0-2,4".

- rule: Succeeded indexes must be comma-separated integers or ranges (e.g. "0", "0-2,4")

### spec.successPolicy.rules[].succeededCount

`int32` · optional (explicit presence)

Minimum number of succeeded indexes. When combined with succeeded_indexes,
only successes within that set are counted.

- rule: {"int32":{"gte":1}}

### spec.managedBy

`string` · optional (explicit presence)

The controller that manages this Job. Kubernetes' Job controller
reconciles a Job with no value or the reserved
"kubernetes.io/job-controller", and skips any other value, so a
multi-cluster dispatcher (Kueue's MultiKueue, for example) can own the
Job. A domain-prefixed path ("acme.io/foo"), at most 63 characters.
Immutable.

- rule: {"string":{"maxLen":"63"}}

### spec.podReplacementPolicy

`string` · optional (explicit presence)

When to create replacement pods: "TerminatingOrFailed" recreates a pod as
soon as it is terminating or failed; "Failed" waits until it has fully
terminated. With `pod_failure_policy` set, only "Failed" is allowed.
Kubernetes' default depends on that: "Failed" with a pod failure policy,
"TerminatingOrFailed" without one.

- rule: {"string":{"in":["TerminatingOrFailed","Failed"]}}

### spec.scheduling

`KubernetesJobSchedulingConfiguration`

Workload-aware scheduling for the Job's pods (alpha; the WorkloadWithJob
feature gate). Omit for standard pod-by-pod scheduling.

### spec.scheduling.disruptionMode

`KubernetesJobPodGroupDisruptionMode`

How the Job's pods may be disrupted: all together, or one at a time.
Immutable after creation.

- rule: set exactly one disruption mode: all or single

### spec.scheduling.disruptionMode.all

`KubernetesJobPodGroupAllDisruptionMode`

All of the group's pods are disrupted together.

### spec.scheduling.disruptionMode.single

`KubernetesJobPodGroupSingleDisruptionMode`

Each pod may be disrupted independently.

### spec.scheduling.resourceClaims

`[]KubernetesJobPodGroupResourceClaim`

Resource claims the Job's pods share (at most 4). A pod consumes a shared
claim by declaring, in its own `resourceClaims`, a claim with the same
name that refers to the same ResourceClaim or ResourceClaimTemplate.
Immutable after creation.

- rule: {"repeated":{"maxItems":"4"}}

### spec.scheduling.resourceClaims[].name

`string` · required

Uniquely identifies this claim inside the group. A DNS label.

- rule: {"required":true,"string":{"pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?$"}}

### spec.scheduling.resourceClaims[].resourceClaimName

`string`

The name of a ResourceClaim in the same namespace.

### spec.scheduling.resourceClaims[].resourceClaimTemplateName

`string`

The name of a ResourceClaimTemplate in the same namespace.

### spec.scheduling.schedulingConstraints

`KubernetesJobPodGroupSchedulingConstraints`

Scheduling constraints (such as topology) for the Job's pods. Immutable
after creation.

### spec.scheduling.schedulingConstraints.topology

`[]KubernetesJobTopologyConstraint`

Topological placements for all of the group's pods. Unset requests none.

### spec.scheduling.schedulingConstraints.topology[].key

`string` · required

The node label naming the topology domain; every pod of the group lands
in the same domain instance (e.g. "topology.kubernetes.io/rack").

- rule: {"required":true}

### spec.scheduling.schedulingPolicy

`KubernetesJobPodGroupSchedulingPolicy`

The scheduling policy: exactly one of `basic` or `gang`. Immutable after
creation, except `gang.minCount`.

- rule: set exactly one scheduling policy: basic or gang

### spec.scheduling.schedulingPolicy.basic

`KubernetesJobPodGroupBasicSchedulingPolicy`

Standard pod-by-pod scheduling.

### spec.scheduling.schedulingPolicy.gang

`KubernetesJobPodGroupGangSchedulingPolicy`

All-or-nothing scheduling.

### spec.scheduling.schedulingPolicy.gang.minCount

`int32` · optional (explicit presence)

The minimum number of pods that must be scheduled together for the
scheduler to admit the group. Unset, the Job controller uses the Job's
parallelism.

- rule: {"int32":{"gt":0}}

## Validation Rules

- `pod.secret_delivery.external_secret.locations`: With pod.secretDelivery.externalSecret, external-secrets reads each secret from the store, so each one names where it lives: a remoteRef, or on Planton a $secret/ reference. A literal value or a valueFrom output would land in the ExternalSecret in plain text -- deliver those as a Kubernetes Secret, or keep them in your own vault
- `pod.secret_delivery.remote_ref.needs_external_secret`: A secret's remoteRef names where it lives in an external-secrets store, so the pod needs pod.secretDelivery.externalSecret naming that store

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesJob, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | The namespace the Job was created in. |
| `status.outputs.job_name` | `string` | The name of the Job object as created in the cluster. |
| `status.outputs.selector_labels` | `string` | The controller-generated job-name label selector as a "k=v,k=v" string — ready for locating this Job's pods with `kubectl get pods -l` or `kubectl logs -l` for post-run inspection. |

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
