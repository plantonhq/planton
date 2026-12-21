# KubernetesIstioApiNetworkingWorkloadSelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesIstioApiNetworkingWorkloadSelector` -- described once here; every kind that holds it links to this page.

KubernetesIstioApiNetworkingWorkloadSelector selects the workloads (pods/VMs) that a
networking resource (ServiceEntry, Sidecar, Gateway, EnvoyFilter, DestinationRule)
applies to, by label. Faithful to istio.io/api
`istio.networking.v1alpha3.WorkloadSelector` — DISTINCT from the policy selector
`KubernetesIstioApiWorkloadSelector` above: the networking selector's field is named
`labels` (JSON `labels`), whereas the security/policy selector uses `match_labels`
(JSON `matchLabels`). They are different upstream messages in different proto packages
(networking/v1alpha3 vs type/v1beta1) and must not be conflated. When multiple labels
are given, all must match; the search is scoped to the resource's namespace.

Consumers: ServiceEntry and EnvoyFilter — both use the networking/v1alpha3
WorkloadSelector (field `labels`). NOTE: DestinationRule does NOT use this selector —
its upstream `workload_selector` is the type/v1beta1 WorkloadSelector (field
`match_labels`), so it reuses `KubernetesIstioApiWorkloadSelector` above, not this one.
Each consumer must confirm its own CRD's selector field/constraints before reusing a
shared type.

Infra-chart composability: the selected workloads are not a typed cross-resource
reference; they are matched by label at runtime by istiod. No automatic DAG edge is
created.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `labels` | `map<string, string>` |  |  |  |

## Field Details

### labels

`map<string, string>`

One or more labels indicating the set of pods/VMs the resource applies to.
Faithful to istio.io/api `istio.networking.v1alpha3.WorkloadSelector.labels`,
whose ServiceEntry CRD constraints are: max 256 entries; each value <= 63 chars;
and wildcards ('*') are not permitted in values. NOTE: unlike the policy selector
(`match_labels` above), the ServiceEntry CRD does NOT enforce non-empty keys or
no-wildcard keys, so those two rules are deliberately omitted here — adding them would
reject configurations the CRD accepts (match the upstream validated outcome).

- rule: wildcard ('*') is not allowed in label selector values
- rule: {"map":{"maxPairs":"256","values":{"string":{"maxLen":"63"}}}}

## Used By

- KubernetesEnvoyFilter
- KubernetesServiceEntry
