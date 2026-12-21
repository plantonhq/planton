# ClusterTrustBundleVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ClusterTrustBundleVolumeSource` -- described once here; every kind that holds it links to this page.

ClusterTrustBundleVolumeSource projects the CA certificates of one or more
ClusterTrustBundles into the container as a single PEM file. The volume is
always mounted read-only.

Select every bundle of a signer by signer_name and a label selector, or
one bundle by name; exactly one of name or signer_name. Prefer the signer:
a kubelet keeps serving a by-name projection the first content it read, so
when the bundle is replaced (a reinstall of what publishes it) a pod
mounting it by name keeps the old roots, while a signer projection follows
at once.

Example - the Agent Substrate API's trust bundle, by its signer (the
KubernetesAgentSubstrate api_trust_bundle_signer output) and the label
upstream's controller puts on the bundle it serves:
  volumeMounts:
    - name: substrate-ca
      mountPath: /var/run/substrate
      readOnly: true
      clusterTrustBundle:
        signerName: servicedns.podcert.ate.dev/identity
        labelSelector:
          matchLabels:
            podcert.ate.dev/canarying: live
        path: ca.crt

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` |  |  | KubernetesAgentSubstrate (`status.outputs.api_trust_bundle_name`) |
| `signerName` | `string` |  |  |  |
| `labelSelector` | [`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) |  |  |  |
| `optional` | `bool` |  |  |  |
| `path` | `string` |  |  |  |

## Field Details

### name

`string | valueFrom`

The ClusterTrustBundle to project, by object name. A literal name, or a
reference to the KubernetesAgentSubstrate whose API trust bundle this is
(status.outputs.api_trust_bundle_name). Mutually exclusive with
signer_name. A by-name projection keeps the content the kubelet first
read, so for a bundle that a reinstall replaces, use signer_name.

- references: KubernetesAgentSubstrate (`status.outputs.api_trust_bundle_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesAgentSubstrate, name: <that resource's name>, fieldPath: status.outputs.api_trust_bundle_name}}

### signerName

`string`

Project every ClusterTrustBundle of this signer, deduplicated into one
file (e.g. "servicedns.podcert.ate.dev/identity"). Mutually exclusive
with name.

### labelSelector

[`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md)

Narrows the signer's bundles to those matching the selector. Applies only
with signer_name. Unset matches NOTHING; set but empty matches every
bundle of the signer -- upstream's own semantics.

Its fields are described once, on the [KubernetesCoreV1ApiLabelSelector](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) page.

### optional

`bool`

When true, the pod starts even if no bundle matches (the file is then
absent); when false the pod waits for the bundle.

### path

`string`

File name for the PEM bundle relative to the mount path.
Defaults to "ca.crt".

## Validation Rules

- `cluster_trust_bundle.name_xor_signer`: set exactly one of name or signerName
- `cluster_trust_bundle.label_selector_needs_signer`: labelSelector applies only with signerName

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesOtelCollector
- KubernetesStatefulSet
