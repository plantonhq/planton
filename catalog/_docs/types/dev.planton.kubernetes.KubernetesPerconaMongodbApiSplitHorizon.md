# KubernetesPerconaMongodbApiSplitHorizon

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiSplitHorizon` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiSplitHorizon is one member's horizons: horizon
name to the `host:port` clients on that horizon reach the member at. A
wrapper, because a proto map value cannot be a map; the projection writes the
bare map.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `entries` | `map<string, string>` |  |  |  |

## Field Details

### entries

`map<string, string>`

Horizon name to `host:port`.

## Used By

- KubernetesMongodb
