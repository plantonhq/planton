# KubernetesIstioApiPolicyTargetReference

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesIstioApiPolicyTargetReference` -- described once here; every kind that holds it links to this page.

KubernetesIstioApiPolicyTargetReference attaches a policy to a specific resource
(rather than selecting workloads by label). Faithful to istio.io/api
`istio.type.v1beta1.PolicyTargetReference`. Consumers: RequestAuthentication,
AuthorizationPolicy, and Telemetry.

Infra-chart composability: `name` is a foreign key. The dominant target for these
policies is a Gateway (ingress authn/authz/telemetry), so the name defaults to a
KubernetesGateway reference — wiring it with valueFrom gives the chart a real
dependency edge from the policy to the gateway it protects. When the target is a
Service, a ServiceEntry, or any resource not managed as a Planton kind, pass the
literal name with `value:` (istiod resolves group/kind/name against the cluster at
runtime either way).

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `group` | `string` |  |  |  |
| `kind` | `string` | yes |  |  |
| `name` | `string \| valueFrom` | yes |  | KubernetesGateway (`status.outputs.gateway_name`) |
| `namespace` | `string` |  |  |  |

## Field Details

### group

`string`

Group of the target resource. Empty for the core API group (Services). Faithful
to the upstream pattern (empty, or a DNS-1123 subdomain).

- rule: {"string":{"maxLen":"253","pattern":"^$|^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"}}

### kind

`string` · required

Kind of the target resource (e.g. Gateway, Service, ServiceEntry). Required.

- rule: {"required":true,"string":{"minLen":"1","maxLen":"63","pattern":"^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$"}}

### name

`string | valueFrom` · required

Name of the target resource. Required. Defaults to a KubernetesGateway foreign
key (the policy attaches to a Gateway API Gateway) — in an infra chart, wire it
with valueFrom so the policy deploys after its gateway. For other target kinds,
pass the literal name with `value:`. Upstream bounds the name at 253 characters;
the API server enforces that at apply (a StringValueOrRef carries no bound).

- references: KubernetesGateway (`status.outputs.gateway_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesGateway, name: <that resource's name>, fieldPath: status.outputs.gateway_name}}

### namespace

`string`

Namespace of the target resource. Cross-namespace attachment is not supported
upstream in the 1.30 line, so this must be empty (the target is resolved in the
policy's own namespace). Mirrors the upstream XValidation rule
"cross namespace referencing is not currently supported".

- rule: cross-namespace target references are not supported; leave namespace empty

## Used By

- KubernetesAuthorizationPolicy
- KubernetesEnvoyFilter
- KubernetesRequestAuthentication
- KubernetesTelemetry
