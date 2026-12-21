# KubernetesIstioApiWorkloadSelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesIstioApiWorkloadSelector` -- described once here; every kind that holds it links to this page.

KubernetesIstioApiWorkloadSelector selects the workloads (pods/VMs) a policy applies to,
by label. Faithful to istio.io/api `istio.type.v1beta1.WorkloadSelector`. When multiple
labels are given, all must match. Label search is scoped to the resource's namespace.

Infra-chart composability: the selected workloads are not a typed cross-resource
reference; they are matched by label at runtime by istiod. No automatic DAG edge is
created.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `matchLabels` | `map<string, string>` |  |  |  |

## Field Details

### matchLabels

`map<string, string>`

One or more labels indicating the set of pods/VMs the policy applies to.
Faithful to istio.io/api `istio.type.v1beta1.WorkloadSelector.match_labels`,
whose upstream CRD constraints are: max 4096 entries; each value <= 63 chars;
label keys must be non-empty; and wildcards ('*') are not permitted in keys or
values. The size/length bounds are expressed via the standard `map` rule; the
non-empty-key and no-wildcard constraints map to upstream's CEL XValidation
rules and are expressed here as field-level CEL.

- rule: label selector keys must not be empty
- rule: wildcard ('*') is not allowed in label selector keys
- rule: wildcard ('*') is not allowed in label selector values
- rule: {"map":{"maxPairs":"4096","values":{"string":{"maxLen":"63"}}}}

## Used By

- KubernetesAuthorizationPolicy
- KubernetesDestinationRule
- KubernetesPeerAuthentication
- KubernetesRequestAuthentication
- KubernetesTelemetry
