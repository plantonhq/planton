# KubernetesAgentSandboxApiPodMetadata

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesAgentSandboxApiPodMetadata` -- described once here; every kind that holds it links to this page.

KubernetesAgentSandboxApiPodMetadata is the metadata a sandbox's pod carries:
labels and annotations, nothing else. Faithful to upstream PodMetadata.

Keys under `agents.x-k8s.io/` and `extensions.agents.x-k8s.io/` belong to
the controller, which stamps its own (the sandbox's name hash, whether it
launched warm or cold) and strips any you set there.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `labels` | `map<string, string>` |  |  |  |
| `annotations` | `map<string, string>` |  |  |  |

## Field Details

### labels

`map<string, string>`

Labels on the pod, which Services, NetworkPolicies and monitors select it
by. More info:
https://kubernetes.io/docs/concepts/overview/working-with-objects/labels

- rule: {"map":{"keys":{"string":{"minLen":"1","maxLen":"317","pattern":"^([a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/)?[A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?$"}},"values":{"string":{"maxLen":"63","pattern":"^([A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?)?$"}}}}

### annotations

`map<string, string>`

Annotations on the pod: metadata for tools, such as a service mesh's
sidecar switch or a scrape hint. More info:
https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxClaim
- KubernetesAgentSandboxTemplate
