# StrimziKafkaClientAuthentication

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.StrimziKafkaClientAuthentication` -- described once here; every kind that holds it links to this page.

Client authentication for a connection to Kafka. The type must
match what the target listener accepts: a scram-sha-512 listener
authenticates scram-sha-512 clients, a tls (mutual TLS) listener
authenticates certificate-bearing clients.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `type` | `string` | yes |  |  |
| `certificateAndKey` | [`StrimziKafkaClientCertificateAndKey`](dev.planton.kubernetes.StrimziKafkaClientCertificateAndKey.md) |  |  |  |
| `username` | `string` |  |  |  |
| `passwordSecret` | [`StrimziKafkaClientPasswordSecret`](dev.planton.kubernetes.StrimziKafkaClientPasswordSecret.md) |  |  |  |
| `sasl` | `bool` |  |  |  |
| `config` | `map<string, string>` |  |  |  |

## Field Details

### type

`string` · required

Authentication type:
"tls" (mutual TLS — the client presents the certificate in
`certificate_and_key`; pairs with tls-auth listeners),
"scram-sha-512" / "scram-sha-256" (SASL username/password from
`username` + `password_secret`; Strimzi-managed clusters use
scram-sha-512),
"plain" (SASL PLAIN — username/password in the clear inside the
TLS session; for external clusters that only offer PLAIN), or
"custom" (bring-your-own SASL mechanism via `sasl` + `config`).

- rule: authentication type must be one of tls, scram-sha-512, scram-sha-256, plain, custom
- rule: {"required":true}

### certificateAndKey

[`StrimziKafkaClientCertificateAndKey`](dev.planton.kubernetes.StrimziKafkaClientCertificateAndKey.md)

tls type only: the client certificate and key the workload
presents. Reference a KubernetesKafkaUser resource (tls
authentication) to use its operator-generated credential Secret
— the default wiring below.

Its fields are described once, on the [StrimziKafkaClientCertificateAndKey](dev.planton.kubernetes.StrimziKafkaClientCertificateAndKey.md) page.

### username

`string`

SASL username (scram-sha-512, scram-sha-256, plain).

### passwordSecret

[`StrimziKafkaClientPasswordSecret`](dev.planton.kubernetes.StrimziKafkaClientPasswordSecret.md)

SASL password source (scram-sha-512, scram-sha-256, plain) — a
key within a Secret. Reference a KubernetesKafkaUser resource
(scram-sha-512 authentication) to use its operator-generated
Secret, whose password lives under the "password" key.

Its fields are described once, on the [StrimziKafkaClientPasswordSecret](dev.planton.kubernetes.StrimziKafkaClientPasswordSecret.md) page.

### sasl

`bool`

custom type only: enable SASL for the custom mechanism.

### config

`map<string, string>`

custom type only: the mechanism's client configuration entries
(sasl.mechanism, sasl.jaas.config references, callback handlers).
Values are Kafka configuration strings — write numbers and
booleans as strings.

## Validation Rules

- `strimzi.client.auth.tls_requires_cert`: tls authentication requires certificate_and_key (the client certificate the workload presents — reference a KubernetesKafkaUser with tls authentication)
- `strimzi.client.auth.sasl_requires_credentials`: scram-sha-512, scram-sha-256 and plain authentication require username and password_secret (reference a KubernetesKafkaUser with scram-sha-512 authentication for Strimzi-managed clusters)
- `strimzi.client.auth.cert_only_for_tls`: certificate_and_key is only used with tls authentication

## Used By

- KubernetesKafkaConnect
- KubernetesKafkaMirrorMaker2
