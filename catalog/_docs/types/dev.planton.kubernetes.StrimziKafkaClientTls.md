# StrimziKafkaClientTls

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.StrimziKafkaClientTls` -- described once here; every kind that holds it links to this page.

TLS trust configuration for a client connection to Kafka. Presence
of this message enables TLS on the connection; the certificates
listed here are what the client TRUSTS when verifying the brokers.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `trustedCertificates` | [`[]StrimziKafkaClientTrustedCertificate`](dev.planton.kubernetes.StrimziKafkaClientTrustedCertificate.md) | yes |  |  |

## Field Details

### trustedCertificates

[`[]StrimziKafkaClientTrustedCertificate`](dev.planton.kubernetes.StrimziKafkaClientTrustedCertificate.md) · required

Certificates to trust. For a Strimzi-managed cluster, reference
the cluster's CA certificate Secret (the KubernetesKafka
resource's `cluster_ca_cert_secret_name` output — the default
wiring below); for external clusters, name any Secret in the
consumer's namespace holding the PEM certificate(s).

Its fields are described once, on the [[]StrimziKafkaClientTrustedCertificate](dev.planton.kubernetes.StrimziKafkaClientTrustedCertificate.md) page.

- rule: {"repeated":{"minItems":"1"}}
- rule: set exactly one of certificate (a single file name in the Secret, e.g. "ca.crt") or pattern (a glob over the Secret's files, e.g. "*.crt")

## Used By

- KubernetesKafkaConnect
- KubernetesKafkaMirrorMaker2
