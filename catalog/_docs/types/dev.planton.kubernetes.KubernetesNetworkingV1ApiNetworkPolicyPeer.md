# KubernetesNetworkingV1ApiNetworkPolicyPeer

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPeer` -- described once here; every kind that holds it links to this page.

KubernetesNetworkingV1ApiNetworkPolicyPeer describes a peer to allow traffic
to/from. Only certain combinations of fields are allowed.

Faithful to upstream networking/v1 NetworkPolicyPeer.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `podSelector` | [`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) |  |  |  |
| `namespaceSelector` | [`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) |  |  |  |
| `ipBlock` | [`KubernetesNetworkingV1ApiIPBlock`](dev.planton.kubernetes.KubernetesNetworkingV1ApiIPBlock.md) |  |  |  |

## Field Details

### podSelector

[`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md)

podSelector is a label selector which selects pods. This field follows
standard label selector semantics; if present but empty, it selects all
pods.

If namespaceSelector is also set, then the NetworkPolicyPeer as a whole
selects the pods matching podSelector in the Namespaces selected by
NamespaceSelector. Otherwise it selects the pods matching podSelector in
the policy's own namespace.

Its fields are described once, on the [KubernetesCoreV1ApiLabelSelector](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) page.

### namespaceSelector

[`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md)

namespaceSelector selects namespaces using cluster-scoped labels. This
field follows standard label selector semantics; if present but empty, it
selects all namespaces.

If podSelector is also set, then the NetworkPolicyPeer as a whole selects
the pods matching podSelector in the namespaces selected by
namespaceSelector. Otherwise it selects all pods in the namespaces selected
by namespaceSelector.

Its fields are described once, on the [KubernetesCoreV1ApiLabelSelector](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) page.

### ipBlock

[`KubernetesNetworkingV1ApiIPBlock`](dev.planton.kubernetes.KubernetesNetworkingV1ApiIPBlock.md)

ipBlock defines policy on a particular IPBlock. If this field is set then
neither of the other fields can be.

Its fields are described once, on the [KubernetesNetworkingV1ApiIPBlock](dev.planton.kubernetes.KubernetesNetworkingV1ApiIPBlock.md) page.

## Validation Rules

- `network_policy_peer.ip_block_alone`: An ipBlock peer stands alone: it cannot be combined with podSelector or namespaceSelector

## Used By

- KubernetesAgentSandboxTemplate
