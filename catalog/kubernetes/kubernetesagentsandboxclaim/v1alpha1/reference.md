# KubernetesAgentSandboxClaim

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

KubernetesAgentSandboxClaimSpec defines an agent-sandbox SandboxClaim: a
request for one sandbox from a KubernetesAgentSandboxWarmPool. The
agent-sandbox controller (KubernetesAgentSandboxController, extensions on)
hands the claim a ready member of the pool (a warm start, in about the time
it takes to update an object), or starts a fresh sandbox from the pool's
template when none is ready or the claim asks for something a running pod
cannot take. The claimed sandbox then belongs to the claim, and goes with it.

100% fidelity with the upstream SandboxClaim custom resource
(extensions.agents.x-k8s.io/v1beta1), pinned to agent-sandbox v1.0.15 -- the
release KubernetesAgentSandboxController installs -- and held to its served
definition by the mirror test. The upstream spec follows the Planton envelope
directly: the pool, the lifecycle, the pod metadata, and the environment
variables and volumes the claim adds.

Products usually create claims at runtime through agent-sandbox's SDKs.
Declare one here when a sandbox from a pool should exist as long as the
declaration does: a standing sandbox for a named user or team, a demo
environment, a canary that proves the pool hands out working sandboxes.
The claimed sandbox's name is in the claim's status (`sandbox.name`), which
is what a caller sends to the router.

## Example

```yaml
# The full surface of a KubernetesAgentSandboxClaim, offline: every key of the
# SandboxClaim spec. The served-schema test renders it and holds it to the
# pinned definition. The live lanes run e2e/scenarios/.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesAgentSandboxClaim
metadata:
  name: alice-workbench
spec:
  namespace:
    value: agents
  labels:
    team: agents
  annotations:
    example.com/owner: platform
  warmPoolRef:
    name:
      value: coding-agent-pool
  lifecycle:
    shutdownTime: "2099-01-01T00:00:00Z"
    ttlSecondsAfterFinished: 3600
    shutdownPolicy: DeleteForeground
  additionalPodMetadata:
    labels:
      sandbox.users.io/user: alice
    annotations:
      cluster-autoscaler.kubernetes.io/safe-to-evict: "false"
  env:
    - name: TASK_ID
      value: task-4217
      containerName: agent
    - name: MODEL
      value: frontier-large
  volumeClaimTemplates:
    - metadata:
        name: workspace
        labels:
          example.com/user: alice
        annotations:
          example.com/backup: daily
      spec:
        accessModes: ["ReadWriteOnce"]
        storageClassName:
          value: standard-rwo
        resources:
          requests:
            storage: 50Gi
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.labels` | `map<string, string>` |  |  |  |
| `spec.annotations` | `map<string, string>` |  |  |  |
| `spec.warmPoolRef` | `KubernetesAgentSandboxClaimWarmPoolRef` | yes |  |  |
| `spec.warmPoolRef.name` | `string \| valueFrom` | yes |  | KubernetesAgentSandboxWarmPool (`status.outputs.sandbox_warm_pool_name`) |
| `spec.lifecycle` | `KubernetesAgentSandboxClaimLifecycle` |  |  |  |
| `spec.lifecycle.shutdownTime` | `string` |  |  |  |
| `spec.lifecycle.ttlSecondsAfterFinished` | `int32` |  |  |  |
| `spec.lifecycle.shutdownPolicy` | `string` |  |  |  |
| `spec.additionalPodMetadata` | [`KubernetesAgentSandboxApiPodMetadata`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPodMetadata.md) |  |  |  |
| `spec.env` | `[]KubernetesAgentSandboxClaimEnvVar` |  |  |  |
| `spec.env[].name` | `string` | yes |  |  |
| `spec.env[].value` | `string` | yes |  |  |
| `spec.env[].containerName` | `string` |  |  |  |
| `spec.volumeClaimTemplates` | [`[]KubernetesAgentSandboxApiPersistentVolumeClaimTemplate`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimTemplate.md) |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Kubernetes namespace the SandboxClaim is created in. A claim draws from a
pool in its own namespace, and its sandbox lives there. Typically a
reference to a KubernetesNamespace resource's `spec.name`.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.labels

`map<string, string>`

Labels on the SandboxClaim object itself (its metadata.labels), merged
under Planton's identity labels (a key in both keeps the identity value).
Labels for the sandbox's pod are `additional_pod_metadata.labels`.

- rule: {"map":{"keys":{"string":{"minLen":"1","maxLen":"317","pattern":"^([a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/)?[A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?$"}},"values":{"string":{"maxLen":"63","pattern":"^([A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?)?$"}}}}

### spec.annotations

`map<string, string>`

Annotations on the SandboxClaim object itself (its metadata.annotations).

### spec.warmPoolRef

`KubernetesAgentSandboxClaimWarmPoolRef` · required

The warm pool to take a sandbox from, in the claim's namespace. Upstream
reaches a template only through a pool, so this is how a claim chooses
what its sandbox runs.

- rule: {"required":true}

### spec.warmPoolRef.name

`string | valueFrom` · required

Name of the SandboxWarmPool, in the claim's namespace. Defaults to a
KubernetesAgentSandboxWarmPool reference (its sandbox_warm_pool_name
output), so the pool is created first; pass the literal name with
`value:` for a pool Planton does not manage.

- references: KubernetesAgentSandboxWarmPool (`status.outputs.sandbox_warm_pool_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesAgentSandboxWarmPool, name: <that resource's name>, fieldPath: status.outputs.sandbox_warm_pool_name}}

### spec.lifecycle

`KubernetesAgentSandboxClaimLifecycle`

When the claim expires and what happens then. Unset, the claim never
expires.

### spec.lifecycle.shutdownTime

`string` · optional (explicit presence)

When the claim expires, as an RFC 3339 time ("2026-12-31T18:00:00Z"). At
that moment the controller deletes the claim's sandbox (pod, Service and
claims) and applies `shutdown_policy` to the claim. The time is the
claim's own and is not copied to the sandbox. Unset, the claim expires at
no set time, though `ttl_seconds_after_finished` can still expire it.

- rule: {"string":{"pattern":"^[0-9]{4}-[0-9]{2}-[0-9]{2}[Tt][0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?([Zz]|[+-][0-9]{2}:[0-9]{2})$"}}

### spec.lifecycle.ttlSecondsAfterFinished

`int32` · optional (explicit presence)

How long after its sandbox's pod finishes (succeeds or fails) the claim
expires, in seconds -- for sandboxes that run a task to completion. On
expiry the sandbox is deleted, and `shutdown_policy` decides what happens
to the claim. Whichever of this and `shutdown_time` comes first expires
the claim. Unset, a finished claim does not expire.

- rule: {"int32":{"gte":0}}

### spec.lifecycle.shutdownPolicy

`string` · optional (explicit presence)

What happens to the claim when it expires (its sandbox is deleted
either way): "Retain" keeps the claim, with a Ready=False condition
whose reason is ClaimExpired; "Delete" deletes it; "DeleteForeground"
deletes it but keeps it visible, with a deletion timestamp, until its
sandbox and pod are gone, so a watcher can follow the shutdown. Unset, the cluster writes "Retain". "Delete" and
"DeleteForeground" remove an object Planton still declares, so the next
apply recreates it; keep "Retain" for a declared claim.

- rule: {"string":{"in":["Delete","DeleteForeground","Retain"]}}

### spec.additionalPodMetadata

[`KubernetesAgentSandboxApiPodMetadata`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPodMetadata.md)

Labels and annotations added to the claimed sandbox's pod, on top of the
template's. The controller refuses a label whose key lacks one of its
allowed label domains (`sandbox.users.io` and its subdomains unless the
controller's `extensions.allowed_label_domains` says otherwise), and an
annotation in a restricted system domain (except
`cluster-autoscaler.kubernetes.io/safe-to-evict`); the claim then
reports Ready=False with reason InvalidMetadata. A warm member takes
these without a restart.

Its fields are described once, on the [KubernetesAgentSandboxApiPodMetadata](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPodMetadata.md) page.

### spec.env

`[]KubernetesAgentSandboxClaimEnvVar`

Environment variables added to the sandbox's pod. Any variable forces a
cold start (a warm member's pod is already running), and the pool's
template must allow it: its `env_vars_injection_policy` must be
"Allowed" (new names only) or "Overrides". Under "Disallowed" the claim
reports Ready=False with reason EnvVarsInjectionRejected. The values land
in the custom resource as written; keep secrets in the template's
`secretKeyRef` variables instead.

- rule: Each environment variable needs a unique name within its container

### spec.env[].name

`string` · required

Name of the environment variable: any printable characters except "=",
as Kubernetes accepts.

- rule: {"string":{"minLen":"1","pattern":"^[ -<>-~]+$"}}

### spec.env[].value

`string` · required

Value of the environment variable, as a literal. It cannot be empty
(upstream requires a value); leave the variable out instead.

- rule: {"string":{"minLen":"1"}}

### spec.env[].containerName

`string`

The container that receives the variable. Unset, the first container of
the pool's template.

### spec.volumeClaimTemplates

[`[]KubernetesAgentSandboxApiPersistentVolumeClaimTemplate`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimTemplate.md)

Volumes the claim's sandbox owns in addition to (or, with "Overrides",
instead of) the template's: one PersistentVolumeClaim per template,
named `<template name>-<sandbox name>`. Any template forces a cold start,
and the pool's template must allow it through its
`volume_claim_templates_policy`; otherwise the claim reports Ready=False
with reason VolumeClaimTemplatesError. At most 128.

Its fields are described once, on the [[]KubernetesAgentSandboxApiPersistentVolumeClaimTemplate](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimTemplate.md) page.

- rule: Each volume claim template needs a unique name: the pod mounts each claim by its template's name
- rule: {"repeated":{"maxItems":"128"}}

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesAgentSandboxClaim, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.sandbox_claim_name` | `string` | Name of the created SandboxClaim (equals metadata.name). |
| `status.outputs.namespace` | `string` | Namespace the SandboxClaim was created in (the resolved spec.namespace); its sandbox lives here. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.warmPoolRef.name` | KubernetesAgentSandboxWarmPool | `status.outputs.sandbox_warm_pool_name` |
| `spec.volumeClaimTemplates[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |

## See Also

- [Overview](../README.md)
