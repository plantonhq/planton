# KubernetesGatewayApiListenerTlsConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiListenerTlsConfig` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiListenerTlsConfig describes the TLS behavior of a
listener. Shared by KubernetesGateway listeners and KubernetesListenerSet
listener entries — upstream uses one ListenerTLSConfig type for both, so
sharing the message here makes drift between the two kinds structurally
impossible.

Upstream: ListenerTLSConfig in apis/v1/gateway_types.go

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `mode` | `string` |  |  |  |
| `certificateRefs` | [`[]KubernetesGatewayApiSecretObjectReference`](dev.planton.kubernetes.KubernetesGatewayApiSecretObjectReference.md) |  |  |  |
| `options` | `map<string, string>` |  |  |  |

## Field Details

### mode

`string` · optional (explicit presence)

How the listener handles the client's TLS session. "Terminate" (default)
decrypts at the Gateway and requires a certificate. "Passthrough" forwards
the encrypted stream untouched (TLSRoute only) and ignores certificate_refs.

Upstream default: "Terminate". Closed enum: Terminate | Passthrough.

- rule: tls mode must be either 'Terminate' or 'Passthrough'

### certificateRefs

[`[]KubernetesGatewayApiSecretObjectReference`](dev.planton.kubernetes.KubernetesGatewayApiSecretObjectReference.md)

References to Kubernetes Secrets holding the TLS certificate/key used to
terminate the listener. A single reference to a kubernetes.io/tls Secret
has Core support; multiple references are implementation-specific.

Each reference's name is a KubernetesSecret foreign key; the Secret is
typically produced by a KubernetesCertificate (cert-manager) — wire
valueFrom against the Certificate's status.outputs.secret_name so the
listener terminates with the issued certificate. See
KubernetesGatewayApiSecretObjectReference.

Its fields are described once, on the [[]KubernetesGatewayApiSecretObjectReference](dev.planton.kubernetes.KubernetesGatewayApiSecretObjectReference.md) page.

- rule: {"repeated":{"maxItems":"64"}}

### options

`map<string, string>`

Implementation-specific TLS options (for example minimum TLS version or
cipher suites). Keys should be domain-prefixed to avoid ambiguity.

Upstream key/value: Gateway API AnnotationKey (1-253) / AnnotationValue
(0-4096).

- rule: {"map":{"maxPairs":"16","keys":{"string":{"minLen":"1","maxLen":"253","pattern":"^([a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/)?([A-Za-z0-9][-A-Za-z0-9_.]{0,61})?[A-Za-z0-9]$"}},"values":{"string":{"maxLen":"4096"}}}}

## Validation Rules

- `listener_tls.terminate_requires_cert_or_options`: certificate_refs or options must be provided when tls mode is Terminate (the default)

## Used By

- KubernetesGateway
- KubernetesListenerSet
