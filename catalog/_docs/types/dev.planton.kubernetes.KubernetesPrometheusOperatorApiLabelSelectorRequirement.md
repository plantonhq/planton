# KubernetesPrometheusOperatorApiLabelSelectorRequirement

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiLabelSelectorRequirement` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiLabelSelectorRequirement is one set-based
label requirement. Faithful to upstream LabelSelectorRequirement.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `key` | `string` | yes |  |  |
| `operator` | `string` |  |  |  |
| `values` | `[]string` |  |  |  |

## Field Details

### key

`string` · required

The label key the requirement applies to.

- rule: {"string":{"minLen":"1"}}

### operator

`string`

How the key relates to the values: "In", "NotIn", "Exists" or
"DoesNotExist".

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist"]}}

### values

`[]string`

The values for In and NotIn; empty for Exists and DoesNotExist.

## Validation Rules

- `label_selector_requirement.values_by_operator`: In and NotIn need at least one value; Exists and DoesNotExist take none

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
