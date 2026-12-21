# KubernetesPerconaMongodbApiComponentVPASpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiComponentVPASpec` -- described once here; every kind that holds it links to this page.

ComponentVPASpec provides per-component VPA configuration that overrides
the cluster-wide VPASpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `objectName` | `string` |  |  |  |
| `minAllowed` | `map<string, string>` |  |  |  |
| `maxAllowed` | `map<string, string>` |  |  |  |
| `stabilizationWindow` | `string` |  |  |  |

## Field Details

### objectName

`string`

ObjectName is the name of the VPA object to read recommendations from.
When omitted the operator uses the convention
"<cluster>-<component>-vpa".

### minAllowed

`map<string, string>`

MinAllowed overrides spec.vpa.minAllowed for this component.

### maxAllowed

`map<string, string>`

MaxAllowed overrides spec.vpa.maxAllowed for this component.

### stabilizationWindow

`string` · optional (explicit presence)

StabilizationWindow overrides spec.vpa.stabilizationWindow for this
component.

## Used By

- KubernetesMongodb
