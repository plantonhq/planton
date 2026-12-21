# KubernetesNetworkingV1ApiNetworkPolicyEgressRule

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyEgressRule` -- described once here; every kind that holds it links to this page.

KubernetesNetworkingV1ApiNetworkPolicyEgressRule describes a particular set
of traffic that is allowed out of pods matched by a NetworkPolicySpec's
podSelector. The traffic must match both ports and to. This type is
beta-level in 1.8.

Faithful to upstream networking/v1 NetworkPolicyEgressRule.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `ports` | [`[]KubernetesNetworkingV1ApiNetworkPolicyPort`](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPort.md) |  |  |  |
| `to` | [`[]KubernetesNetworkingV1ApiNetworkPolicyPeer`](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPeer.md) |  |  |  |

## Field Details

### ports

[`[]KubernetesNetworkingV1ApiNetworkPolicyPort`](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPort.md)

ports is a list of destination ports for outgoing traffic. Each item in
this list is combined using a logical OR. If this field is empty or
missing, this rule matches all ports (traffic not restricted by port). If
this field is present and contains at least one item, then this rule allows
traffic only if the traffic matches at least one port in the list.

Its fields are described once, on the [[]KubernetesNetworkingV1ApiNetworkPolicyPort](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPort.md) page.

- rule: endPort needs a numeric port, and must be at least that port

### to

[`[]KubernetesNetworkingV1ApiNetworkPolicyPeer`](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPeer.md)

to is a list of destinations for outgoing traffic of pods selected for this
rule. Items in this list are combined using a logical OR operation. If this
field is empty or missing, this rule matches all destinations (traffic not
restricted by destination). If this field is present and contains at least
one item, this rule allows traffic only if the traffic matches at least one
item in the to list.

Its fields are described once, on the [[]KubernetesNetworkingV1ApiNetworkPolicyPeer](dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPeer.md) page.

- rule: An ipBlock peer stands alone: it cannot be combined with podSelector or namespaceSelector

## Used By

- KubernetesAgentSandboxTemplate
