# StrimziKafkaClientPasswordSecret

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.StrimziKafkaClientPasswordSecret` -- described once here; every kind that holds it links to this page.

A SASL password source — one key within a Secret.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `secretName` | `string \| valueFrom` | yes |  | KubernetesKafkaUser (`status.outputs.secret_name`) |
| `password` | `string` |  | `password` |  |

## Field Details

### secretName

`string | valueFrom` · required

Name of the Secret (in the consuming resource's namespace)
holding the password. Accepts a literal Secret name or a
reference to a KubernetesKafkaUser resource, which resolves to
that user's operator-generated credential Secret.

- references: KubernetesKafkaUser (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesKafkaUser, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### password

`string` · optional (explicit presence)

The key within the Secret whose value is the password.
KubernetesKafkaUser credential Secrets carry it under
"password".

- default: `password`

## Used By

- KubernetesKafkaConnect
- KubernetesKafkaMirrorMaker2
