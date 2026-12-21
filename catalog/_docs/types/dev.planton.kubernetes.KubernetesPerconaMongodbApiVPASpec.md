# KubernetesPerconaMongodbApiVPASpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiVPASpec` -- described once here; every kind that holds it links to this page.

VPASpec configures how the operator reads and applies VPA recommendations
cluster-wide. The operator never creates or modifies VPA objects — an
external tool (e.g. VPA Recommender,
Goldilocks) must create and populate them. The operator only reads
status.recommendation.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` | yes |  |  |
| `updateMode` | `string` |  |  |  |
| `controlledValues` | `string` |  |  |  |
| `minAllowed` | `map<string, string>` |  |  |  |
| `maxAllowed` | `map<string, string>` |  |  |  |
| `stabilizationWindow` | `string` |  |  |  |
| `inPlaceResize` | `bool` |  |  |  |

## Field Details

### enabled

`bool` · required · optional (explicit presence)

Enabled activates VPA recommendation reading. Defaults to false.

- rule: {"required":true}

### updateMode

`string`

UpdateMode controls whether recommendations are applied (Auto) or only
observed (Off). Defaults to Off.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["Off","Auto"]}}

### controlledValues

`string`

ControlledValues selects which resource fields are updated.
Defaults to RequestsOnly.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["RequestsOnly","RequestsAndLimits"]}}

### minAllowed

`map<string, string>`

MinAllowed sets a floor for recommendations across all components.
Per-component MinAllowed takes precedence when both are set.

### maxAllowed

`map<string, string>`

MaxAllowed sets a ceiling for recommendations across all components.
Per-component MaxAllowed takes precedence when both are set.

### stabilizationWindow

`string`

StabilizationWindow is the minimum time between adopting new
recommendations. Prevents thrashing when recommendations change
frequently.

### inPlaceResize

`bool`

InPlaceResize applies committed resources by resizing running pods in
place instead of recreating them, and falls back to recreating a pod when
the resize is not possible. It requires Kubernetes 1.33+ and
updateStrategy SmartUpdate, and only takes effect with updateMode Auto.

Enabling or disabling it changes how the WiredTiger cache size is passed
to mongod, which causes one rolling restart. While it is enabled, applies
no longer restart pods, so stabilizationWindow can be lowered.

The VerticalPodAutoscaler objects must keep updatePolicy.updateMode Off,
otherwise the VPA updater evicts or resizes pods as well.

## Used By

- KubernetesMongodb
