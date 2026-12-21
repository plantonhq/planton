# KubernetesAgentSandboxApiPersistentVolumeClaimTemplate

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimTemplate` -- described once here; every kind that holds it links to this page.

KubernetesAgentSandboxApiPersistentVolumeClaimTemplate is a volume a sandbox
owns: the controller creates one PersistentVolumeClaim per template, named
`<template name>-<sandbox name>`, and the pod mounts it by the template's
name. The claim survives the pod, so a suspended sandbox keeps its files;
whether it also survives the sandbox is the sandbox's
`persistent_volume_claim_retention_policy`. Faithful to upstream
PersistentVolumeClaimTemplate.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `metadata` | [`KubernetesAgentSandboxApiEmbeddedObjectMetadata`](dev.planton.kubernetes.KubernetesAgentSandboxApiEmbeddedObjectMetadata.md) | yes |  |  |
| `spec` | [`KubernetesCoreV1ApiPersistentVolumeClaimSpec`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) | yes |  |  |

## Field Details

### metadata

[`KubernetesAgentSandboxApiEmbeddedObjectMetadata`](dev.planton.kubernetes.KubernetesAgentSandboxApiEmbeddedObjectMetadata.md) · required

The claim's name, labels and annotations.

Its fields are described once, on the [KubernetesAgentSandboxApiEmbeddedObjectMetadata](dev.planton.kubernetes.KubernetesAgentSandboxApiEmbeddedObjectMetadata.md) page.

- rule: {"required":true}

### spec

[`KubernetesCoreV1ApiPersistentVolumeClaimSpec`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) · required

The claim's specification: access modes, size, storage class.

Its fields are described once, on the [KubernetesCoreV1ApiPersistentVolumeClaimSpec](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) page.

- rule: {"required":true}

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxClaim
- KubernetesAgentSandboxTemplate
