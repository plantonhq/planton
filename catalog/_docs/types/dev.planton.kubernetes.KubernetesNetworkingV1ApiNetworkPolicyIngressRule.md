# KubernetesNetworkingV1ApiNetworkPolicyIngressRule

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyIngressRule` -- described once here; every kind that holds it links to this page.

KubernetesNetworkingV1ApiNetworkPolicyIngressRule describes a particular set
of traffic that is allowed to the pods matched by a NetworkPolicySpec's
podSelector. The traffic must match both ports and from.

Faithful to upstream networking/v1 NetworkPolicyIngressRule.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `ports` | [`[]KubernetesNetworkingV1ApiNetworkPolicyPort`](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPort.md) |  |  |  |
| `from` | [`[]KubernetesNetworkingV1ApiNetworkPolicyPeer`](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPeer.md) |  |  |  |

## Field Details

### ports

[`[]KubernetesNetworkingV1ApiNetworkPolicyPort`](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPort.md)

ports is a list of ports which should be made accessible on the pods
selected for this rule. Each item in this list is combined using a logical
OR. If this field is empty or missing, this rule matches all ports (traffic
not restricted by port). If this field is present and contains at least one
item, then this rule allows traffic only if the traffic matches at least
one port in the list.

Its fields are described once, on the [[]KubernetesNetworkingV1ApiNetworkPolicyPort](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPort.md) page.

- rule: endPort needs a numeric port, and must be at least that port

### from

[`[]KubernetesNetworkingV1ApiNetworkPolicyPeer`](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPeer.md)

from is a list of sources which should be able to access the pods selected
for this rule. Items in this list are combined using a logical OR
operation. If this field is empty or missing, this rule matches all sources
(traffic not restricted by source). If this field is present and contains
at least one item, this rule allows traffic only if the traffic matches at
least one item in the from list.

Its fields are described once, on the [[]KubernetesNetworkingV1ApiNetworkPolicyPeer](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPeer.md) page.

- rule: An ipBlock peer stands alone: it cannot be combined with podSelector or namespaceSelector

## Used By

- KubernetesAgentSandboxTemplate
