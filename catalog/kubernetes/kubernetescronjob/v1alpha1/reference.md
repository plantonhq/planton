# KubernetesCronJob

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesCronJobSpec** runs work on a recurring schedule on a Kubernetes
cluster as a batch/v1 CronJob: at each scheduled time the controller creates a
Job from `job_template`, and that Job runs pods to completion. This is the kind
for scheduled work — nightly backups, report generation, periodic cleanup. For
one-shot work use KubernetesJob; for always-on services use KubernetesDeployment.

The spec splits cleanly in two: scheduling controls (schedule, time zone,
concurrency, history retention) live at the top level, and everything about the
work itself lives in `job_template`, which mirrors KubernetesJobSpec's batch
controls.

DEPLOY-TARGET CONTRACT: this kind is a Service Hub deployment target for
scheduled workloads built from user code. Deployment pipelines inject the
freshly built artifact at `spec.job_template.container.app.image` (repo + tag).
This path is part of the kind's public contract and must survive any future
spec evolution.

## Example

```yaml
# Local development / offline-proof manifest exercising the full spec surface,
# including arms the live E2E scenarios exclude — the offline tofu plan and
# pulumi preview proofs run against this file.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesCronJob
metadata:
  name: hack-cronjob
  id: hack-cronjob-id
  org: hack-org
  env: hack-env
spec:
  namespace:
    value: hack-cronjob-ns
  create_namespace: true
  schedule: "*/15 * * * *"
  time_zone: America/New_York
  starting_deadline_seconds: 300
  concurrency_policy: Replace
  suspend: false
  successful_jobs_history_limit: 5
  failed_jobs_history_limit: 2
  job_template:
    container:
      app:
        image:
          repo: busybox
          tag: "1.36"
        image_pull_policy: IfNotPresent
        working_dir: /work
        command: ["/bin/sh", "-c"]
        args: ["echo run index $JOB_COMPLETION_INDEX && cat /work/marker.txt && echo done"]
        resources:
          requests:
            cpu: "10m"
            memory: "32Mi"
          limits:
            cpu: "100m"
            memory: "64Mi"
        env:
          variables:
            - name: SYNC_TARGET
              value: hack-target
            - name: POD_NAME
              field_ref:
                field_path: metadata.name
            - name: MEM_LIMIT
              resource_field_ref:
                resource: limits.memory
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
        # Sidecars in a run's pod must exit for the Job to complete; this one does.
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
                    app: hack-cronjob
                topologyKey: kubernetes.io/hostname
      topologySpreadConstraints:
        - maxSkew: 1
          topologyKey: topology.kubernetes.io/zone
          whenUnsatisfiable: ScheduleAnyway
          labelSelector:
            matchLabels:
              app: hack-cronjob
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
| `spec.schedule` | `string` | yes |  |  |
| `spec.timeZone` | `string` |  |  |  |
| `spec.startingDeadlineSeconds` | `int64` |  |  |  |
| `spec.concurrencyPolicy` | `string` |  | `Forbid` |  |
| `spec.suspend` | `bool` |  |  |  |
| `spec.successfulJobsHistoryLimit` | `int32` |  | `3` |  |
| `spec.failedJobsHistoryLimit` | `int32` |  | `1` |  |
| `spec.jobTemplate` | `KubernetesCronJobJobTemplate` | yes |  |  |
| `spec.jobTemplate.container` | `KubernetesCronJobContainer` | yes |  |  |
| `spec.jobTemplate.container.app` | [`WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) | yes |  |  |
| `spec.jobTemplate.container.sidecars` | [`[]WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) |  |  |  |
| `spec.jobTemplate.pod` | [`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) |  |  |  |
| `spec.jobTemplate.parallelism` | `int32` |  | `1` |  |
| `spec.jobTemplate.completions` | `int32` |  | `1` |  |
| `spec.jobTemplate.completionMode` | `string` |  | `NonIndexed` |  |
| `spec.jobTemplate.backoffLimit` | `int32` |  | `6` |  |
| `spec.jobTemplate.backoffLimitPerIndex` | `uint32` |  |  |  |
| `spec.jobTemplate.maxFailedIndexes` | `uint32` |  |  |  |
| `spec.jobTemplate.activeDeadlineSeconds` | `int64` |  |  |  |
| `spec.jobTemplate.ttlSecondsAfterFinished` | `int32` |  |  |  |
| `spec.jobTemplate.restartPolicy` | `string` |  | `Never` |  |
| `spec.jobTemplate.podFailurePolicy` | `KubernetesCronJobPodFailurePolicy` |  |  |  |
| `spec.jobTemplate.podFailurePolicy.rules` | `[]KubernetesCronJobPodFailurePolicyRule` | yes |  |  |
| `spec.jobTemplate.podFailurePolicy.rules[].action` | `string` | yes |  |  |
| `spec.jobTemplate.podFailurePolicy.rules[].onExitCodes` | `KubernetesCronJobPodFailurePolicyOnExitCodes` |  |  |  |
| `spec.jobTemplate.podFailurePolicy.rules[].onExitCodes.containerName` | `string` |  |  |  |
| `spec.jobTemplate.podFailurePolicy.rules[].onExitCodes.operator` | `string` | yes |  |  |
| `spec.jobTemplate.podFailurePolicy.rules[].onExitCodes.values` | `[]int32` | yes |  |  |
| `spec.jobTemplate.podFailurePolicy.rules[].onPodConditions` | `[]KubernetesCronJobPodFailurePolicyOnPodCondition` |  |  |  |
| `spec.jobTemplate.podFailurePolicy.rules[].onPodConditions[].type` | `string` | yes |  |  |
| `spec.jobTemplate.podFailurePolicy.rules[].onPodConditions[].status` | `string` |  | `True` |  |
| `spec.jobTemplate.successPolicy` | `KubernetesCronJobSuccessPolicy` |  |  |  |
| `spec.jobTemplate.successPolicy.rules` | `[]KubernetesCronJobSuccessPolicyRule` | yes |  |  |
| `spec.jobTemplate.successPolicy.rules[].succeededIndexes` | `string` |  |  |  |
| `spec.jobTemplate.successPolicy.rules[].succeededCount` | `int32` |  |  |  |
| `spec.jobTemplate.managedBy` | `string` |  |  |  |
| `spec.jobTemplate.podReplacementPolicy` | `string` |  |  |  |
| `spec.jobTemplate.scheduling` | `KubernetesCronJobSchedulingConfiguration` |  |  |  |
| `spec.jobTemplate.scheduling.disruptionMode` | `KubernetesCronJobPodGroupDisruptionMode` |  |  |  |
| `spec.jobTemplate.scheduling.disruptionMode.all` | `KubernetesCronJobPodGroupAllDisruptionMode` |  |  |  |
| `spec.jobTemplate.scheduling.disruptionMode.single` | `KubernetesCronJobPodGroupSingleDisruptionMode` |  |  |  |
| `spec.jobTemplate.scheduling.resourceClaims` | `[]KubernetesCronJobPodGroupResourceClaim` |  |  |  |
| `spec.jobTemplate.scheduling.resourceClaims[].name` | `string` | yes |  |  |
| `spec.jobTemplate.scheduling.resourceClaims[].resourceClaimName` | `string` |  |  |  |
| `spec.jobTemplate.scheduling.resourceClaims[].resourceClaimTemplateName` | `string` |  |  |  |
| `spec.jobTemplate.scheduling.schedulingConstraints` | `KubernetesCronJobPodGroupSchedulingConstraints` |  |  |  |
| `spec.jobTemplate.scheduling.schedulingConstraints.topology` | `[]KubernetesCronJobTopologyConstraint` |  |  |  |
| `spec.jobTemplate.scheduling.schedulingConstraints.topology[].key` | `string` | yes |  |  |
| `spec.jobTemplate.scheduling.schedulingPolicy` | `KubernetesCronJobPodGroupSchedulingPolicy` |  |  |  |
| `spec.jobTemplate.scheduling.schedulingPolicy.basic` | `KubernetesCronJobPodGroupBasicSchedulingPolicy` |  |  |  |
| `spec.jobTemplate.scheduling.schedulingPolicy.gang` | `KubernetesCronJobPodGroupGangSchedulingPolicy` |  |  |  |
| `spec.jobTemplate.scheduling.schedulingPolicy.gang.minCount` | `int32` |  |  |  |
| `spec.jobTemplate.suspend` | `bool` |  |  |  |
| `spec.jobTemplate.labels` | `map<string, string>` |  |  |  |
| `spec.jobTemplate.annotations` | `map<string, string>` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

The namespace to run the CronJob in. Accepts a literal namespace name or a
reference to a KubernetesNamespace resource, so an infra chart creates the
namespace and the CronJob in one run.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.createNamespace

`bool`

When true, the module creates the namespace if it does not exist. Leave false
when the namespace is owned by a KubernetesNamespace resource or pre-exists.

### spec.schedule

`string` · required

When to run, as a standard 5-field cron expression: minute (0-59),
hour (0-23), day of month (1-31), month (1-12), day of week (0-6, Sunday=0).
E.g. "0 3 * * *" is daily at 03:00, "0,15,30,45 * * * *" is every 15
minutes, "0 9 * * 1-5" is weekdays at 09:00. Use standard cron only —
@-style macros like "@daily" are not portable across controller versions.

- rule: Schedule must be a standard 5-field cron expression: minute hour day-of-month month day-of-week (e.g. "0 3 * * *" for daily at 03:00, "*/15 * * * *" for every 15 minutes)
- rule: {"required":true}

### spec.timeZone

`string` · optional (explicit presence)

IANA time zone name the schedule is evaluated in, e.g. "America/New_York"
or "Asia/Kolkata". Unset means the schedule runs in the local time zone of
the cluster's kube-controller-manager — usually UTC, but not guaranteed, so
set this whenever the wall-clock time matters.

### spec.startingDeadlineSeconds

`int64` · optional (explicit presence)

How many seconds late a run may start when its scheduled time was missed
(controller downtime, unschedulable cluster) before it counts as failed and
is skipped. Unset means no deadline — late runs start whenever possible.
Regardless of this setting, the controller gives up and stops scheduling
after 100 consecutive missed runs, so very frequent schedules benefit from
an explicit deadline to keep that counter bounded.

- rule: {"int64":{"gte":"1"}}

### spec.concurrencyPolicy

`string` · optional (explicit presence)

What happens when the next run comes due while the previous run is still
going. "Forbid" (default here): skip the new run — the previous one keeps
going. "Allow": run them concurrently. "Replace": cancel the running job
and start the new one. This default is deliberately safer than upstream
(Kubernetes defaults to Allow): overlapping cron runs are the classic
scheduled-workload incident — two backups writing the same target, two
migrations racing — so overlap is opt-in here.

- default: `Forbid`
- rule: Concurrency policy must be one of "Allow", "Forbid", or "Replace"

### spec.suspend

`bool`

When true, the controller stops scheduling future runs. Jobs already
running are unaffected — this pauses the schedule, it does not stop work
in flight.

### spec.successfulJobsHistoryLimit

`int32` · optional (explicit presence)

How many completed successful Jobs are retained (for logs and status
inspection). Kubernetes defaults to 3; 0 deletes each successful Job as
soon as it finishes.

- default: `3`
- rule: {"int32":{"gte":0}}

### spec.failedJobsHistoryLimit

`int32` · optional (explicit presence)

How many failed Jobs are retained. Kubernetes defaults to 1; keep at least
one so failure logs survive for post-mortems.

- default: `1`
- rule: {"int32":{"gte":0}}

### spec.jobTemplate

`KubernetesCronJobJobTemplate` · required

The Job created at each scheduled run: its containers, pod configuration,
and batch controls (parallelism, retries, deadlines, failure and success
policies).

- rule: {"required":true}
- rule: With pod.secretDelivery.externalSecret, external-secrets reads each secret from the store, so each one names where it lives: a remoteRef, or on Planton a $secret/ reference. A literal value or a valueFrom output would land in the ExternalSecret in plain text -- deliver those as a Kubernetes Secret, or keep them in your own vault
- rule: A secret's remoteRef names where it lives in an external-secrets store, so the pod needs pod.secretDelivery.externalSecret naming that store

### spec.jobTemplate.container

`KubernetesCronJobContainer` · required

The containers of every run's pods: one main application container that
performs the work and any sidecars. All containers share the pod's network
namespace and volumes.

- rule: {"required":true}

### spec.jobTemplate.container.app

[`WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) · required

The main application container — the process that performs the scheduled
work and whose exit code decides the pod's success or failure. Its image is
the pipeline injection point.

Its fields are described once, on the [WorkloadContainer](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) page.

- rule: {"required":true}

### spec.jobTemplate.container.sidecars

[`[]WorkloadContainer`](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md)

Sidecar containers running alongside the app in every run's pods — log
shippers, proxies. Sidecars are full containers: probes, mounts, security
context, and lifecycle hooks all apply. Each sidecar must be named.
WARNING: a Job pod only completes when ALL its containers exit — a sidecar
that never exits keeps every run from completing (and with
concurrency_policy "Forbid", blocks all future runs). Use
termination-aware sidecars, or have the app signal them to shut down when
its work is done.

Its fields are described once, on the [[]WorkloadContainer](../../../_docs/types/dev.planton.kubernetes.WorkloadContainer.md) page.

- rule: Every sidecar container must have a name

### spec.jobTemplate.pod

[`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md)

Pod-level configuration shared by every run's pods: identity
(ServiceAccount reference), init containers, scheduling, security
hardening, DNS, and termination behavior.

Its fields are described once, on the [WorkloadPod](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) page.

### spec.jobTemplate.parallelism

`int32` · optional (explicit presence)

Maximum number of pods running at any one time within a run. The controller
runs fewer when the remaining work is smaller (completions minus
successes). Defaults to 1 — sequential execution; raise it to fan out
parallel batch work.

- default: `1`
- rule: {"int32":{"gte":0}}

### spec.jobTemplate.completions

`int32` · optional (explicit presence)

Number of successful pod completions required for each run's Job to
succeed. Defaults to 1. In Indexed mode this is also the number of
indexes — each pod is assigned an index from 0 to completions-1 and the Job
completes when every index has one successful pod.

- default: `1`
- rule: {"int32":{"gte":0}}

### spec.jobTemplate.completionMode

`string` · optional (explicit presence)

How pod completions are tracked. "NonIndexed" (default): pods are
interchangeable and the Job completes after `completions` successes.
"Indexed": each pod receives a completion index (0 to completions-1,
exposed via the batch.kubernetes.io/job-completion-index annotation and the
pod hostname), so each pod can claim its own partition of the work — the
mode for parallel processing of partitioned data.

- default: `NonIndexed`
- rule: Completion mode must be either "NonIndexed" or "Indexed"

### spec.jobTemplate.backoffLimit

`int32` · optional (explicit presence)

Number of pod-failure retries before a run's Job is marked failed.
Kubernetes defaults to 6, with exponential back-off between retries. Note:
when backoff_limit_per_index is set, upstream stops counting failures
globally and this limit is effectively unlimited unless set explicitly.

- default: `6`
- rule: {"int32":{"gte":0}}

### spec.jobTemplate.backoffLimitPerIndex

`uint32` · optional (explicit presence)

Retry budget per completion index instead of per Job — one flaky partition
exhausts only its own retries rather than the whole run's. Indexed mode
only, and requires restart_policy "Never". Unset keeps the global
backoff_limit behavior.

### spec.jobTemplate.maxFailedIndexes

`uint32` · optional (explicit presence)

Maximum number of indexes that may fail (exhaust their per-index retries)
before the run's Job is marked failed and terminated. Requires
backoff_limit_per_index. Unset lets every index run to its own outcome and
the Job completes with whatever mix of succeeded and failed indexes
results.

### spec.jobTemplate.activeDeadlineSeconds

`int64` · optional (explicit presence)

Hard wall-clock limit in seconds for each run's Job, counted from its
start time. When exceeded, all running pods are killed and the Job is
marked failed — regardless of remaining retries. Unset means no deadline.
Especially valuable on CronJobs with concurrency_policy "Forbid", where a
hung run silently blocks every subsequent run.

- rule: {"int64":{"gte":"1"}}

### spec.jobTemplate.ttlSecondsAfterFinished

`int32` · optional (explicit presence)

Seconds after a run's Job finishes (success or failure) before the Job and
its pods are automatically deleted. 0 deletes immediately on finish; unset
leaves cleanup to the CronJob's history limits — the usual choice here,
since the history limits already bound retention.

- rule: {"int32":{"gte":0}}

### spec.jobTemplate.restartPolicy

`string` · optional (explicit presence)

What the kubelet does when a container in a run's pod exits non-zero:
"Never" (default) leaves the pod failed and lets the Job controller create
a replacement pod, keeping one pod per attempt for debugging; "OnFailure"
restarts the container in place, reusing the pod. "Always" is invalid for
Jobs — it would restart even successfully completed containers, so the Job
could never finish.

- default: `Never`
- rule: Restart policy must be either "Never" or "OnFailure" — "Always" would restart completed containers and the Job could never finish

### spec.jobTemplate.podFailurePolicy

`KubernetesCronJobPodFailurePolicy`

Fine-grained handling of pod failures based on container exit codes or pod
conditions — e.g. fail a run immediately on a "misconfiguration" exit code,
or ignore failures caused by node disruption so they don't burn the retry
budget. Omit for the default behavior (every failure counts toward
backoff_limit).

### spec.jobTemplate.podFailurePolicy.rules

`[]KubernetesCronJobPodFailurePolicyRule` · required

Ordered rules; the first rule matching a pod failure decides its handling.

- rule: {"repeated":{"minItems":"1"}}
- rule: Set exactly one of on_exit_codes or on_pod_conditions per rule

### spec.jobTemplate.podFailurePolicy.rules[].action

`string` · required

What happens when the rule matches. "FailJob": the run's Job is marked
failed immediately and all running pods are terminated, ignoring
backoff_limit — for unrecoverable errors like misconfiguration. "Ignore":
the failure does not count toward backoff_limit and a replacement pod is
created — for infrastructure-caused failures like node disruption.
"Count": the default handling, the failure counts toward backoff_limit.
"FailIndex": only the pod's completion index is marked failed and not
retried — Indexed mode only, and requires backoff_limit_per_index.

- rule: Action must be one of "FailJob", "Ignore", "Count", or "FailIndex"
- rule: {"required":true}

### spec.jobTemplate.podFailurePolicy.rules[].onExitCodes

`KubernetesCronJobPodFailurePolicyOnExitCodes`

Trigger on container exit codes — e.g. exit code 42 meaning "bad input,
do not retry".

### spec.jobTemplate.podFailurePolicy.rules[].onExitCodes.containerName

`string`

Restricts the exit-code check to the named container (app, sidecar, or
init container). Empty matches any container in the pod.

### spec.jobTemplate.podFailurePolicy.rules[].onExitCodes.operator

`string` · required

How exit codes relate to `values`: "In" matches when a failed container's
exit code is in the set; "NotIn" matches when it is not.

- rule: Operator must be either "In" or "NotIn"
- rule: {"required":true}

### spec.jobTemplate.podFailurePolicy.rules[].onExitCodes.values

`[]int32` · required

The exit codes checked against the operator. Must not contain duplicates,
and cannot contain 0 for the "In" operator — exit code 0 is success and is
excluded from the check.

- rule: {"repeated":{"minItems":"1"}}

### spec.jobTemplate.podFailurePolicy.rules[].onPodConditions

`[]KubernetesCronJobPodFailurePolicyOnPodCondition`

Trigger on pod conditions — e.g. type "DisruptionTarget" to recognize
pods killed by node drains or preemption. The rule matches when at least
one pattern matches an actual pod condition.

### spec.jobTemplate.podFailurePolicy.rules[].onPodConditions[].type

`string` · required

The pod condition type to match, e.g. "DisruptionTarget" (pod terminated
by node drain, preemption, or taint eviction).

- rule: {"required":true}

### spec.jobTemplate.podFailurePolicy.rules[].onPodConditions[].status

`string` · optional (explicit presence)

The condition status that must be present for the match. Defaults to
"True" — the overwhelmingly common intent.

- default: `True`
- rule: Condition status must be one of "True", "False", or "Unknown"

### spec.jobTemplate.successPolicy

`KubernetesCronJobSuccessPolicy`

Early-success criteria for Indexed runs — declare the Job succeeded once
the leading indexes (or enough indexes) finish, without waiting for every
index. Omit for the default behavior (success requires `completions`
successful pods).

### spec.jobTemplate.successPolicy.rules

`[]KubernetesCronJobSuccessPolicyRule` · required

Alternative success rules; the Job succeeds when any one of them is met.

- rule: {"repeated":{"minItems":"1"}}
- rule: Each success rule must set at least one of succeeded_indexes or succeeded_count

### spec.jobTemplate.successPolicy.rules[].succeededIndexes

`string`

Indexes that must succeed, as comma-separated integers or ranges within
0 to completions-1 — e.g. "0" (leader only) or "0-2,4".

- rule: Succeeded indexes must be comma-separated integers or ranges (e.g. "0", "0-2,4")

### spec.jobTemplate.successPolicy.rules[].succeededCount

`int32` · optional (explicit presence)

Minimum number of succeeded indexes. When combined with succeeded_indexes,
only successes within that set are counted.

- rule: {"int32":{"gte":1}}

### spec.jobTemplate.managedBy

`string` · optional (explicit presence)

The controller that manages this Job. Kubernetes' Job controller
reconciles a Job with no value or the reserved
"kubernetes.io/job-controller", and skips any other value, so a
multi-cluster dispatcher (Kueue's MultiKueue, for example) can own the
Job. A domain-prefixed path ("acme.io/foo"), at most 63 characters.
Immutable.

- rule: {"string":{"maxLen":"63"}}

### spec.jobTemplate.podReplacementPolicy

`string` · optional (explicit presence)

When to create replacement pods: "TerminatingOrFailed" recreates a pod as
soon as it is terminating or failed; "Failed" waits until it has fully
terminated. With `pod_failure_policy` set, only "Failed" is allowed.
Kubernetes' default depends on that: "Failed" with a pod failure policy,
"TerminatingOrFailed" without one.

- rule: {"string":{"in":["TerminatingOrFailed","Failed"]}}

### spec.jobTemplate.scheduling

`KubernetesCronJobSchedulingConfiguration`

Workload-aware scheduling for the Job's pods (alpha; the WorkloadWithJob
feature gate). Omit for standard pod-by-pod scheduling.

### spec.jobTemplate.scheduling.disruptionMode

`KubernetesCronJobPodGroupDisruptionMode`

How the Job's pods may be disrupted: all together, or one at a time.
Immutable after creation.

- rule: set exactly one disruption mode: all or single

### spec.jobTemplate.scheduling.disruptionMode.all

`KubernetesCronJobPodGroupAllDisruptionMode`

All of the group's pods are disrupted together.

### spec.jobTemplate.scheduling.disruptionMode.single

`KubernetesCronJobPodGroupSingleDisruptionMode`

Each pod may be disrupted independently.

### spec.jobTemplate.scheduling.resourceClaims

`[]KubernetesCronJobPodGroupResourceClaim`

Resource claims the Job's pods share (at most 4). A pod consumes a shared
claim by declaring, in its own `resourceClaims`, a claim with the same
name that refers to the same ResourceClaim or ResourceClaimTemplate.
Immutable after creation.

- rule: {"repeated":{"maxItems":"4"}}

### spec.jobTemplate.scheduling.resourceClaims[].name

`string` · required

Uniquely identifies this claim inside the group. A DNS label.

- rule: {"required":true,"string":{"pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?$"}}

### spec.jobTemplate.scheduling.resourceClaims[].resourceClaimName

`string`

The name of a ResourceClaim in the same namespace.

### spec.jobTemplate.scheduling.resourceClaims[].resourceClaimTemplateName

`string`

The name of a ResourceClaimTemplate in the same namespace.

### spec.jobTemplate.scheduling.schedulingConstraints

`KubernetesCronJobPodGroupSchedulingConstraints`

Scheduling constraints (such as topology) for the Job's pods. Immutable
after creation.

### spec.jobTemplate.scheduling.schedulingConstraints.topology

`[]KubernetesCronJobTopologyConstraint`

Topological placements for all of the group's pods. Unset requests none.

### spec.jobTemplate.scheduling.schedulingConstraints.topology[].key

`string` · required

The node label naming the topology domain; every pod of the group lands
in the same domain instance (e.g. "topology.kubernetes.io/rack").

- rule: {"required":true}

### spec.jobTemplate.scheduling.schedulingPolicy

`KubernetesCronJobPodGroupSchedulingPolicy`

The scheduling policy: exactly one of `basic` or `gang`. Immutable after
creation, except `gang.minCount`.

- rule: set exactly one scheduling policy: basic or gang

### spec.jobTemplate.scheduling.schedulingPolicy.basic

`KubernetesCronJobPodGroupBasicSchedulingPolicy`

Standard pod-by-pod scheduling.

### spec.jobTemplate.scheduling.schedulingPolicy.gang

`KubernetesCronJobPodGroupGangSchedulingPolicy`

All-or-nothing scheduling.

### spec.jobTemplate.scheduling.schedulingPolicy.gang.minCount

`int32` · optional (explicit presence)

The minimum number of pods that must be scheduled together for the
scheduler to admit the group. Unset, the Job controller uses the Job's
parallelism.

- rule: {"int32":{"gt":0}}

### spec.jobTemplate.suspend

`bool`

When true, each run's Job is created suspended: the Job controller creates
no pods until something sets it false (a queue controller such as Kueue
admitting it). Suspending a running Job deletes its active pods and resets
its start time, and with it the active_deadline_seconds timer. Not the
CronJob's own `suspend`, which stops new runs from being scheduled at all.

### spec.jobTemplate.labels

`map<string, string>`

Extra labels stamped on each run's Job, merged under the workload's own
labels (a key in both keeps the workload's value). Where a label every Job
must carry goes, such as a Kueue queue name
(`kueue.x-k8s.io/queue-name`). Labels for the pods go in `pod.labels`.

### spec.jobTemplate.annotations

`map<string, string>`

Extra annotations stamped on each run's Job. Annotations for the pods go
in `pod.annotations`.

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesCronJob, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | The namespace the CronJob was created in. |
| `status.outputs.cron_job_name` | `string` | The name of the CronJob object as created in the cluster. |
| `status.outputs.schedule` | `string` | The effective cron expression the CronJob runs on. Exported so dependents and audits read the schedule from outputs — the deployed truth — rather than from the spec. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.jobTemplate.container.app.volumeMounts[].clusterTrustBundle.name` | KubernetesAgentSubstrate | `status.outputs.api_trust_bundle_name` |
| `spec.jobTemplate.container.sidecars[].volumeMounts[].clusterTrustBundle.name` | KubernetesAgentSubstrate | `status.outputs.api_trust_bundle_name` |
| `spec.jobTemplate.pod.serviceAccount` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.jobTemplate.pod.imagePullSecrets` | KubernetesSecret | `spec.name` |
| `spec.jobTemplate.pod.secretDelivery.externalSecret.store.secretStore.name` | KubernetesSecretStore | `status.outputs.store_name` |
| `spec.jobTemplate.pod.secretDelivery.externalSecret.store.clusterSecretStore.name` | KubernetesClusterSecretStore | `status.outputs.store_name` |
| `spec.jobTemplate.pod.initContainers[].volumeMounts[].clusterTrustBundle.name` | KubernetesAgentSubstrate | `status.outputs.api_trust_bundle_name` |
| `spec.jobTemplate.pod.volumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.jobTemplate.pod.volumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.jobTemplate.pod.volumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.jobTemplate.pod.volumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.jobTemplate.pod.volumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.jobTemplate.pod.volumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.jobTemplate.pod.volumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.jobTemplate.pod.volumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.jobTemplate.pod.volumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.jobTemplate.pod.volumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.jobTemplate.pod.volumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.jobTemplate.pod.volumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.jobTemplate.pod.volumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.jobTemplate.pod.volumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.jobTemplate.pod.volumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.jobTemplate.pod.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |

## See Also

- [Overview](../README.md)
