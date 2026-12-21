# KubernetesGatewayApiLabelSelectorRequirement

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiLabelSelectorRequirement` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiLabelSelectorRequirement is a single label selector
requirement (mirrors metav1.LabelSelectorRequirement).

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `key` | `string` | yes |  |  |
| `operator` | `string` | yes |  |  |
| `values` | `[]string` |  |  |  |

## Field Details

### key

`string` · required

Label key the requirement applies to.

- rule: {"required":true}

### operator

`string` · required

Relationship between the key and values: "In", "NotIn", "Exists", or
"DoesNotExist". For "Exists"/"DoesNotExist", values must be empty.

- rule: operator must be one of 'In', 'NotIn', 'Exists', or 'DoesNotExist'
- rule: {"required":true}

### values

`[]string`

Values for the requirement. Must be non-empty for "In"/"NotIn" and empty
for "Exists"/"DoesNotExist".

## Used By

- KubernetesGateway
- KubernetesListenerSet
