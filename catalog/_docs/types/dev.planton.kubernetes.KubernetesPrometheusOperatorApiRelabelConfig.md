# KubernetesPrometheusOperatorApiRelabelConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiRelabelConfig` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiRelabelConfig is one Prometheus relabeling
step. Faithful to upstream RelabelConfig; see
https://prometheus.io/docs/prometheus/latest/configuration/configuration/#relabel_config.

A step reads `source_labels`, joins their values with `separator`, matches
the result against `regex`, and then does `action`. The rules below are the
ones the operator enforces when it selects the monitor -- a step that breaks
one makes the operator skip the whole monitor.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `sourceLabels` | `[]string` |  |  |  |
| `separator` | `string` |  |  |  |
| `targetLabel` | `string` |  |  |  |
| `regex` | `string` |  |  |  |
| `modulus` | `uint32` |  |  |  |
| `replacement` | `string` |  |  |  |
| `action` | `string` |  |  |  |

## Field Details

### sourceLabels

`[]string`

The labels whose values are joined (with `separator`) and matched against
`regex`. Target-side relabelings read discovery labels such as
`__meta_kubernetes_pod_label_app`; metric relabelings read the scraped
series' labels, including `__name__`.

### separator

`string` · optional (explicit presence)

The string joining the source labels' values. Unset, ";".

### targetLabel

`string`

The label a replace, hashmod, lowercase, uppercase, keepequal or dropequal
step writes or compares. Regex capture groups are available ("${1}").

### regex

`string`

The RE2 expression the joined source value must match (anchored at both
ends). Empty, "(.*)".

### modulus

`uint32` · optional (explicit presence)

The modulus a hashmod step takes of the hash of the source value; with a
`keep` step on the result it shards targets across Prometheus replicas.
hashmod only, and required there.

### replacement

`string` · optional (explicit presence)

The value a replace step writes, with regex capture groups ("$1",
"${1}-suffix"); a labelmap step's label-name template. Unset, "$1".

### action

`string`

What the step does, case-insensitive: "replace" (the default), "keep",
"drop", "hashmod", "labelmap", "labeldrop", "labelkeep", "lowercase",
"uppercase" (Prometheus >= 2.36), "keepequal" or "dropequal" (Prometheus
>= 2.41). keep and drop filter targets or series; labeldrop and labelkeep
filter label names by regex.

- rule: {"string":{"in":["","replace","Replace","keep","Keep","drop","Drop","hashmod","HashMod","labelmap","LabelMap","labeldrop","LabelDrop","labelkeep","LabelKeep","lowercase","Lowercase","uppercase","Uppercase","keepequal","KeepEqual","dropequal","DropEqual"]}}

## Validation Rules

- `relabel_config.target_label_required`: replace (the default action), hashmod, lowercase, uppercase, keepequal and dropequal write a label, so they need target_label
- `relabel_config.hashmod_modulus`: hashmod needs a non-zero modulus
- `relabel_config.no_replacement`: lowercase, uppercase, keepequal and dropequal take no replacement
- `relabel_config.equal_actions_fields`: keepequal and dropequal take only source_labels and target_label
- `relabel_config.label_drop_keep_fields`: labeldrop and labelkeep take only regex

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
