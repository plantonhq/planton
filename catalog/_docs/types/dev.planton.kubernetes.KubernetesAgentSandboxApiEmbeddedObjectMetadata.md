# KubernetesAgentSandboxApiEmbeddedObjectMetadata

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesAgentSandboxApiEmbeddedObjectMetadata` -- described once here; every kind that holds it links to this page.

KubernetesAgentSandboxApiEmbeddedObjectMetadata is the metadata of an object
the controller creates from a template. Faithful to upstream
EmbeddedObjectMetadata.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `labels` | `map<string, string>` |  |  |  |
| `annotations` | `map<string, string>` |  |  |  |

## Field Details

### name

`string` · required

The template's name: the pod's volume name (a `volumeMounts` entry names
it) and the first half of the claim's name. Upstream marks it optional,
but the controller names the pod volume and the claim after it, so a
template without one produces no usable volume; it is required here.

- rule: {"string":{"minLen":"1","maxLen":"63","pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?$"}}

### labels

`map<string, string>`

Labels on the claim. More info:
https://kubernetes.io/docs/concepts/overview/working-with-objects/labels

- rule: {"map":{"keys":{"string":{"minLen":"1","maxLen":"317","pattern":"^([a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/)?[A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?$"}},"values":{"string":{"maxLen":"63","pattern":"^([A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?)?$"}}}}

### annotations

`map<string, string>`

Annotations on the claim, such as a storage provisioner's options. More
info:
https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxClaim
- KubernetesAgentSandboxTemplate
