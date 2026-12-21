# KubernetesPrometheusOperatorApiNamespaceSelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiNamespaceSelector` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiNamespaceSelector chooses the namespaces a
monitor discovers its targets in. Faithful to upstream NamespaceSelector.
Unset (or empty), only the monitor's own namespace is searched.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `any` | `bool` |  |  |  |
| `matchNames` | `[]string \| valueFrom` |  |  | KubernetesNamespace (`spec.name`) |

## Field Details

### any

`bool`

Search every namespace. Takes precedence over match_names.

### matchNames

`[]string | valueFrom`

Search exactly these namespaces. Each is typically a reference to a
KubernetesNamespace resource's `spec.name`; pass a literal with `value:`
for a namespace Planton does not manage.

containment_exempt: these are the namespaces the monitor WATCHES, not the
namespace it lives in (that is the kind's own `namespace`), so a diagram
never nests the monitor inside them.

- references: KubernetesNamespace (`spec.name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
