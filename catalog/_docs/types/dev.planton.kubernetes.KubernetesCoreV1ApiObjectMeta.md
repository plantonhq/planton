# KubernetesCoreV1ApiObjectMeta

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiObjectMeta` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiObjectMeta is metadata that all persisted resources must
have, which includes all objects users must create.

Faithful to upstream apimachinery meta/v1 ObjectMeta.

The served definition declares this object with no properties, so the API
server prunes anything set inside it; it is modeled empty, exactly as served.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesMongodb
