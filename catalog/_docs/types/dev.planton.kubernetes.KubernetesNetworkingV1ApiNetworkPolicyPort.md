# KubernetesNetworkingV1ApiNetworkPolicyPort

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyPort` -- described once here; every kind that holds it links to this page.

KubernetesNetworkingV1ApiNetworkPolicyPort describes a port to allow traffic
on.

Faithful to upstream networking/v1 NetworkPolicyPort.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `protocol` | `string` |  |  |  |
| `port` | `string` |  |  |  |
| `endPort` | `int32` |  |  |  |

## Field Details

### protocol

`string` · optional (explicit presence)

protocol represents the protocol (TCP, UDP, or SCTP) which traffic must
match. If not specified, this field defaults to TCP.

- rule: {"string":{"in":["TCP","UDP","SCTP"]}}

### port

`string` · optional (explicit presence)

port represents the port on the given protocol. This can either be a
numerical or named port on a pod. If this field is not provided, this
matches all port names and numbers. If present, only traffic on the
specified protocol AND port will be matched.

- rule: port is a port number from 1 to 65535, or a port name (up to 15 lowercase letters, digits and hyphens, with at least one letter)

### endPort

`int32` · optional (explicit presence)

endPort indicates that the range of ports from port to endPort if set,
inclusive, should be allowed by the policy. This field cannot be defined if
the port field is not defined or if the port field is defined as a named
(string) port. The endPort must be equal or greater than port.

## Validation Rules

- `network_policy_port.end_port_range`: endPort needs a numeric port, and must be at least that port

## Used By

- KubernetesAgentSandboxTemplate
