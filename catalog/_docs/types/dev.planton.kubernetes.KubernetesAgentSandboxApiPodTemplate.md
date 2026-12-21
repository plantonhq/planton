# KubernetesAgentSandboxApiPodTemplate

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesAgentSandboxApiPodTemplate` -- described once here; every kind that holds it links to this page.

KubernetesAgentSandboxApiPodTemplate describes the pod the controller runs
for a sandbox: Kubernetes' full pod specification, and the labels and
annotations the pod carries. Faithful to upstream PodTemplate.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec` | [`KubernetesCoreV1ApiPodSpec`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSpec.md) | yes |  |  |
| `metadata` | [`KubernetesAgentSandboxApiPodMetadata`](dev.planton.kubernetes.KubernetesAgentSandboxApiPodMetadata.md) |  |  |  |

## Field Details

### spec

[`KubernetesCoreV1ApiPodSpec`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSpec.md) · required

The pod's specification: containers, volumes, security, scheduling, the
runtime class that isolates it (gVisor's `gvisor`, Kata's `kata-qemu`).

When the sandbox comes from a template (a warm pool member or a claimed
sandbox) and `automountServiceAccountToken` is unset, the controller sets
it to false, so a sandbox holds no Kubernetes credentials unless asked.
An agent's code rarely needs them; give it a ServiceAccount of its own
when it does.

Its fields are described once, on the [KubernetesCoreV1ApiPodSpec](dev.planton.kubernetes.KubernetesCoreV1ApiPodSpec.md) page.

- rule: {"required":true}

### metadata

[`KubernetesAgentSandboxApiPodMetadata`](dev.planton.kubernetes.KubernetesAgentSandboxApiPodMetadata.md)

The labels and annotations the pod carries. Only these two are used;
the controller names the pod after the sandbox.

Its fields are described once, on the [KubernetesAgentSandboxApiPodMetadata](dev.planton.kubernetes.KubernetesAgentSandboxApiPodMetadata.md) page.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
