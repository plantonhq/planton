# KubernetesCoreV1ApiPodDNSConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodDNSConfig` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodDNSConfig defines the DNS parameters of a pod in
addition to those generated from DNSPolicy.

Faithful to upstream core/v1 PodDNSConfig.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `nameservers` | `[]string` |  |  |  |
| `searches` | `[]string` |  |  |  |
| `options` | [`[]KubernetesCoreV1ApiPodDNSConfigOption`](dev.planton.kubernetes.KubernetesCoreV1ApiPodDNSConfigOption.md) |  |  |  |

## Field Details

### nameservers

`[]string`

A list of DNS name server IP addresses. This will be appended to the base
nameservers generated from DNSPolicy. Duplicated nameservers will be
removed.

### searches

`[]string`

A list of DNS search domains for host-name lookup. This will be appended to
the base search paths generated from DNSPolicy. Duplicated search paths
will be removed.

### options

[`[]KubernetesCoreV1ApiPodDNSConfigOption`](dev.planton.kubernetes.KubernetesCoreV1ApiPodDNSConfigOption.md)

A list of DNS resolver options. This will be merged with the base options
generated from DNSPolicy. Duplicated entries will be removed. Resolution
options given in Options will override those that appear in the base
DNSPolicy.

Its fields are described once, on the [[]KubernetesCoreV1ApiPodDNSConfigOption](dev.planton.kubernetes.KubernetesCoreV1ApiPodDNSConfigOption.md) page.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesStatefulSet
