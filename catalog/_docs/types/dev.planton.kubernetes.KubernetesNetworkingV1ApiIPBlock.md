# KubernetesNetworkingV1ApiIPBlock

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesNetworkingV1ApiIPBlock` -- described once here; every kind that holds it links to this page.

KubernetesNetworkingV1ApiIPBlock describes a particular CIDR (Ex.
"192.168.1.0/24","2001:db8::/64") that is allowed to the pods matched by a
NetworkPolicySpec's podSelector. The except entry describes CIDRs that should
not be included within this rule.

Faithful to upstream networking/v1 IPBlock.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `cidr` | `string` | yes |  |  |
| `except` | `[]string` |  |  |  |

## Field Details

### cidr

`string` · required

cidr is a string representing the IPBlock Valid examples are
"192.168.1.0/24" or "2001:db8::/64"

- rule: {"string":{"minLen":"1"}}

### except

`[]string`

except is a slice of CIDRs that should not be included within an IPBlock
Valid examples are "192.168.1.0/24" or "2001:db8::/64" Except values will
be rejected if they are outside the cidr range.

## Used By

- KubernetesAgentSandboxTemplate
