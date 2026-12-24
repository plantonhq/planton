# KubernetesKeycloakOperator

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesKeycloakOperatorSpec** installs the official Keycloak
Operator from the keycloak-k8s-resources release manifests
(https://github.com/keycloak/keycloak-k8s-resources — Keycloak
ships NO official Helm chart; the operator IS the first-party
Kubernetes distribution). The operator reconciles Keycloak
declarations (KubernetesKeycloak resources) into running Keycloak
StatefulSets.

THE BUNDLE: 16 plain-YAML documents (ServiceAccount, RBAC, Service,
the operator Deployment) plus 4 CRDs — no admission webhooks, no
cert-manager dependency, no install hooks. The module fetches the
release manifests tag-pinned, stamps the target namespace onto
every namespaced document (upstream expects kustomize to do this),
and applies them as ordered groups so creation and teardown order
correctly by construction.

CRDS ALREADY ON THE CLUSTER are taken over, on both engines.
Destroying the operator deletes the four CRDs, including ones that
were there before, and with them every Keycloak, KeycloakRealmImport,
KeycloakOidcClient and KeycloakSamlClient on the cluster.

EVERY RESOURCE IS FIXED-NAME (`keycloak-operator` etc. — upstream's
own names, not derived from this resource's name), so exactly ONE
operator install fits per namespace. Installing the operator alone
deploys no Keycloak server.

NO VERSION FIELD by design: the KubernetesKeycloak declaration
kind's CR rendering is built against the CRD schema this bundle
installs — a selectable operator version would drift the schema
away from what the declaration kind renders. The module pins the
release; upgrades arrive as module updates.

## Example

```yaml
# Full-surface hack manifest for the offline plan/preview proofs: every
# typed field rendered at once (cluster-wide watch scope, both image
# overrides, resources, scheduling).
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesKeycloakOperator
metadata:
  name: keycloak-operator-full
spec:
  namespace:
    value: keycloak-op-hack
  createNamespace: true
  clusterWide: true
  operatorImage: mirror.example.com/keycloak/keycloak-operator:26.7.0
  defaultKeycloakImage: mirror.example.com/keycloak/keycloak:26.7.0
  resources:
    requests:
      cpu: 100m
      memory: 256Mi
    limits:
      cpu: "1"
      memory: 512Mi
  scheduling:
    nodeSelector:
      role: platform
    tolerations:
      - key: platform
        operator: Exists
        effect: NoSchedule
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.clusterWide` | `bool` |  |  |  |
| `spec.operatorImage` | `string` |  |  |  |
| `spec.defaultKeycloakImage` | `string` |  |  |  |
| `spec.resources` | [`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `spec.scheduling` | `KubernetesKeycloakOperatorScheduling` |  |  |  |
| `spec.scheduling.nodeSelector` | `map<string, string>` |  |  |  |
| `spec.scheduling.tolerations` | [`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Namespace to install the operator into (conventionally
"keycloak"). Accepts a literal namespace name or a reference to
a KubernetesNamespace resource.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.createNamespace

`bool`

When true, the namespace is created (with the standard Planton
governance labels) before installing and deleted with the
resource. When false, the namespace must already exist.

### spec.clusterWide

`bool`

Watch scope. False (default): the operator watches ONLY its own
namespace — KubernetesKeycloak resources must live beside it,
and several teams can run isolated operator+Keycloak stacks in
separate namespaces. True: the operator watches ALL namespaces
(upstream's cluster-wide variant — per-controller
ClusterRoleBindings and JOSDK_ALL_NAMESPACES); run at most one
cluster-wide operator per cluster. KNOW THIS (an upstream
constraint): in cluster-wide mode the operator refuses custom
ServiceAccounts on Keycloak pod templates.

### spec.operatorImage

`string`

Override the operator image
(default: quay.io/keycloak/keycloak-operator at the pinned
release). Air-gapped clusters point this at their mirror; the
tag must stay at the pinned release or the CRD schema drifts.

### spec.defaultKeycloakImage

`string`

Override the DEFAULT Keycloak server image the operator stamps
into Keycloak StatefulSets whose declaration sets no image
(the bundle's RELATED_IMAGE_KEYCLOAK, default:
quay.io/keycloak/keycloak at the pinned release).

### spec.resources

[`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

Resources for the operator container: cpu and memory, plus any
other resource Kubernetes takes (ephemeral-storage, an extended
resource). Defaults are upstream's own (requests 300m/450Mi,
limits 700m/450Mi).

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### spec.scheduling

`KubernetesKeycloakOperatorScheduling`

Pod scheduling constraints for the operator pod (upstream ships
none; the module patches them onto the Deployment).

### spec.scheduling.nodeSelector

`map<string, string>`

Schedule onto nodes carrying these labels.

### spec.scheduling.tolerations

[`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md)

Tolerations for tainted nodes.

Its fields are described once, on the [[]KubernetesCoreV1ApiToleration](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) page.

- rule: A toleration with operator Exists matches any value, so it takes no value

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesKeycloakOperator, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | Namespace the operator runs in (where namespaced-watch Keycloak declarations must also live). |
| `status.outputs.deployment` | `string` | The operator Deployment name (upstream-fixed: "keycloak-operator"). |
| `status.outputs.service` | `string` | The operator's metrics/health Service name (upstream-fixed: "keycloak-operator", port 80 → 8080). |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |

## See Also

- [Overview](../README.md)
