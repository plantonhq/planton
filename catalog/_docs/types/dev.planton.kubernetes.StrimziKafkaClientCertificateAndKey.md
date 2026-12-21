# StrimziKafkaClientCertificateAndKey

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.StrimziKafkaClientCertificateAndKey` -- described once here; every kind that holds it links to this page.

A client certificate/key pair within a Secret.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `secretName` | `string \| valueFrom` | yes |  | KubernetesKafkaUser (`status.outputs.secret_name`) |
| `certificate` | `string` |  | `user.crt` |  |
| `key` | `string` |  | `user.key` |  |

## Field Details

### secretName

`string | valueFrom` · required

Name of the Secret (in the consuming resource's namespace)
holding the client certificate and key. Accepts a literal Secret
name or a reference to a KubernetesKafkaUser resource, which
resolves to that user's operator-generated credential Secret.

- references: KubernetesKafkaUser (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesKafkaUser, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### certificate

`string` · optional (explicit presence)

Certificate file name within the Secret. KubernetesKafkaUser
credential Secrets carry "user.crt"; cert-manager Secrets carry
"tls.crt".

- default: `user.crt`

### key

`string` · optional (explicit presence)

Private-key file name within the Secret. KubernetesKafkaUser
credential Secrets carry "user.key"; cert-manager Secrets carry
"tls.key".

- default: `user.key`

## Used By

- KubernetesKafkaConnect
- KubernetesKafkaMirrorMaker2
