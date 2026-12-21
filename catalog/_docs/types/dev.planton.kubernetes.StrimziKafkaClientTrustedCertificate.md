# StrimziKafkaClientTrustedCertificate

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.StrimziKafkaClientTrustedCertificate` -- described once here; every kind that holds it links to this page.

One trusted certificate entry.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `secretName` | `string \| valueFrom` | yes |  | KubernetesKafka (`status.outputs.cluster_ca_cert_secret_name`) |
| `certificate` | `string` |  |  |  |
| `pattern` | `string` |  |  |  |

## Field Details

### secretName

`string | valueFrom` · required

Name of the Secret (in the consuming resource's namespace)
holding the certificate. Accepts a literal Secret name or a
reference to a KubernetesKafka resource, which resolves to that
cluster's CA certificate Secret — the common wiring when the
target is a Strimzi-managed cluster in the same namespace.

containment_exempt: trust material fetched FROM the cluster —
access, never placement.

- references: KubernetesKafka (`status.outputs.cluster_ca_cert_secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesKafka, name: <that resource's name>, fieldPath: status.outputs.cluster_ca_cert_secret_name}}

### certificate

`string`

The certificate file name within the Secret. Strimzi cluster CA
Secrets carry "ca.crt". Exactly one of certificate or pattern
must be set.

### pattern

`string`

Glob pattern selecting certificate files within the Secret (e.g.
"*.crt") — the multi-certificate alternative to naming one file.
Exactly one of certificate or pattern must be set.

## Validation Rules

- `strimzi.client.trusted_cert.certificate_xor_pattern`: set exactly one of certificate (a single file name in the Secret, e.g. "ca.crt") or pattern (a glob over the Secret's files, e.g. "*.crt")

## Used By

- KubernetesKafkaConnect
- KubernetesKafkaMirrorMaker2
