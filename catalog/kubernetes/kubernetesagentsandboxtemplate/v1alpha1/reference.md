# KubernetesAgentSandboxTemplate

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

KubernetesAgentSandboxTemplateSpec defines an agent-sandbox SandboxTemplate:
the hardened blueprint of a sandbox -- the pod, its volumes, its network
fence, and what a claim may change -- from which warm pools keep sandboxes
ready and claims hand them out. A template runs nothing by itself; the
agent-sandbox controller (KubernetesAgentSandboxController, extensions on)
gives it a shared NetworkPolicy, and every sandbox a pool or a claim creates
from it runs its pod.

100% fidelity with the upstream SandboxTemplate custom resource
(extensions.agents.x-k8s.io/v1beta1), pinned to agent-sandbox v1.0.15 -- the
release KubernetesAgentSandboxController installs -- and held to its served
definition by the mirror test. The upstream spec follows the Planton envelope
directly: the blueprint a Sandbox shares (the pod template, the volume claim
templates and their retention, `service`, the failed-pod policy), the
network policy and how it is managed, and the two policies that govern
claims.

A template is the node a platform team owns and hardens once: the runtime
class that isolates every sandbox, the security context, the egress fence,
the resources. Products then claim from a KubernetesAgentSandboxWarmPool
that references it, and a change here rolls out to the pool's members.

When a sandbox comes from a template and the pod template leaves
`automountServiceAccountToken` unset, the controller sets it to false.

## Example

```yaml
# The full surface of a KubernetesAgentSandboxTemplate, offline: every key of
# the SandboxTemplate spec, a hardened gVisor pod, a workspace claim template,
# and network rules exercising every peer and port shape (pod and namespace
# selectors with expressions, an IP block with exceptions, a port range). The
# served-schema test renders it and holds it to the pinned definition: nothing
# pruned, nothing refused. The live lanes run e2e/scenarios/.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesAgentSandboxTemplate
metadata:
  name: coding-agent
spec:
  namespace:
    value: agents
  labels:
    team: agents
  annotations:
    example.com/owner: platform
  podTemplate:
    metadata:
      labels:
        app: coding-agent
      annotations:
        example.com/purpose: claimable-sandbox
    spec:
      runtimeClassName: gvisor
      nodeSelector:
        sandbox.gke.io/runtime: gvisor
      tolerations:
        - key: sandbox.gke.io/runtime
          operator: Equal
          value: gvisor
          effect: NoSchedule
      automountServiceAccountToken: false
      serviceAccountName:
        value: coding-agent
      priorityClassName:
        value: agent-standard
      terminationGracePeriodSeconds: 10
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000
        seccompProfile:
          type: RuntimeDefault
      containers:
        - name: agent
          image: us-docker.pkg.dev/example/agents/coding-agent:2.3.0
          ports:
            - name: http
              containerPort: 8888
          env:
            - name: MODEL
              valueFrom:
                configMapKeyRef:
                  name:
                    value: agent-settings
                  key: model
          resources:
            requests:
              cpu: 500m
              memory: 1Gi
            limits:
              memory: 2Gi
          readinessProbe:
            httpGet:
              path: /healthz
              port: http
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: ["ALL"]
          volumeMounts:
            - name: workspace
              mountPath: /workspace
            - name: tmp
              mountPath: /tmp
      volumes:
        - name: tmp
          emptyDir:
            sizeLimit: 1Gi
  volumeClaimTemplates:
    - metadata:
        name: workspace
        labels:
          example.com/data: workspace
      spec:
        accessModes: ["ReadWriteOnce"]
        storageClassName:
          value: standard-rwo
        resources:
          requests:
            storage: 10Gi
  service: true
  networkPolicy:
    ingress:
      - from:
          - namespaceSelector:
              matchLabels:
                kubernetes.io/metadata.name: agent-sandbox-system
            podSelector:
              matchLabels:
                app: sandbox-router
          - namespaceSelector:
              matchExpressions:
                - key: example.com/tenant
                  operator: In
                  values: ["acme", "globex"]
        ports:
          - protocol: TCP
            port: http
    egress:
      - to:
          - namespaceSelector:
              matchLabels:
                kubernetes.io/metadata.name: kube-system
            podSelector:
              matchLabels:
                k8s-app: kube-dns
        ports:
          - protocol: UDP
            port: "53"
          - protocol: TCP
            port: "53"
      - to:
          - ipBlock:
              cidr: 0.0.0.0/0
              except: ["10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16"]
        ports:
          - protocol: TCP
            port: "443"
          - protocol: TCP
            port: "8000"
            endPort: 8100
  networkPolicyManagement: Managed
  envVarsInjectionPolicy: Overrides
  volumeClaimTemplatesPolicy: Allowed
  persistentVolumeClaimRetentionPolicy:
    whenDeleted: Retain
  failedPodPolicy: Recreate
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.labels` | `map<string, string>` |  |  |  |
| `spec.annotations` | `map<string, string>` |  |  |  |
| `spec.podTemplate` | [`KubernetesAgentSandboxApiPodTemplate`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPodTemplate.md) | yes |  |  |
| `spec.volumeClaimTemplates` | [`[]KubernetesAgentSandboxApiPersistentVolumeClaimTemplate`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimTemplate.md) |  |  |  |
| `spec.service` | `bool` |  |  |  |
| `spec.networkPolicy` | `KubernetesAgentSandboxTemplateNetworkPolicy` |  |  |  |
| `spec.networkPolicy.ingress` | [`[]KubernetesNetworkingV1ApiNetworkPolicyIngressRule`](../../../_docs/types/dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyIngressRule.md) |  |  |  |
| `spec.networkPolicy.egress` | [`[]KubernetesNetworkingV1ApiNetworkPolicyEgressRule`](../../../_docs/types/dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyEgressRule.md) |  |  |  |
| `spec.networkPolicyManagement` | `string` |  |  |  |
| `spec.envVarsInjectionPolicy` | `string` |  |  |  |
| `spec.volumeClaimTemplatesPolicy` | `string` |  |  |  |
| `spec.persistentVolumeClaimRetentionPolicy` | [`KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy.md) |  |  |  |
| `spec.failedPodPolicy` | `string` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Kubernetes namespace the SandboxTemplate is created in. Warm pools and
claims reference a template in their own namespace, so the template, its
pools, its claims and their sandboxes share it. Typically a reference to
a KubernetesNamespace resource's `spec.name`.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.labels

`map<string, string>`

Labels on the SandboxTemplate object itself (its metadata.labels), merged
under Planton's identity labels (a key in both keeps the identity value).
The sandboxes' pod labels are `pod_template.metadata.labels`.

- rule: {"map":{"keys":{"string":{"minLen":"1","maxLen":"317","pattern":"^([a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/)?[A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?$"}},"values":{"string":{"maxLen":"63","pattern":"^([A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?)?$"}}}}

### spec.annotations

`map<string, string>`

Annotations on the SandboxTemplate object itself (its
metadata.annotations).

### spec.podTemplate

[`KubernetesAgentSandboxApiPodTemplate`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPodTemplate.md) · required

The pod every sandbox from this template runs: Kubernetes' full pod
specification, and the labels and annotations the pod carries. A change
never edits an existing sandbox's pod spec: a warm pool rolls its
unclaimed members to it according to its update strategy ("Recreate"
replaces them, and also applies a change to the pod's labels and
annotations to them in place), and claimed sandboxes are never touched.

Its fields are described once, on the [KubernetesAgentSandboxApiPodTemplate](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPodTemplate.md) page.

- rule: {"required":true}

### spec.volumeClaimTemplates

[`[]KubernetesAgentSandboxApiPersistentVolumeClaimTemplate`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimTemplate.md)

Volumes every sandbox from this template owns: one PersistentVolumeClaim
per template, named `<template name>-<sandbox name>`, mounted by the
template's name and kept for the sandbox's life (suspended included).
Whether a claim may add or replace them is `volume_claim_templates_policy`.
At most 128.

Its fields are described once, on the [[]KubernetesAgentSandboxApiPersistentVolumeClaimTemplate](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimTemplate.md) page.

- rule: Each volume claim template needs a unique name: the pod mounts each claim by its template's name
- rule: {"repeated":{"maxItems":"128"}}

### spec.service

`bool` · optional (explicit presence)

Whether each sandbox from this template gets a headless Service named
after it (the stable DNS name `<sandbox>.<namespace>.svc`). True creates
it, false removes it, and unset keeps a Service that already exists
without creating one. A sandbox name longer than 63 characters cannot
have one; such a sandbox reports Ready=False.

### spec.networkPolicy

`KubernetesAgentSandboxTemplateNetworkPolicy`

The NetworkPolicy every sandbox from this template gets, when
`network_policy_management` is "Managed" (the default). The controller
keeps one shared policy per template, named
`<template name>-network-policy`, selecting the template's sandboxes; a
change here updates it for every existing and future sandbox.

Unset, the controller applies its secure default: ingress only from the
controller's router (pods labelled `app: sandbox-router` in
`agent-sandbox-system`), and egress to the public internet only (private
ranges, link-local and the metadata server blocked -- which also blocks
cluster DNS, so a sandbox resolves nothing in-cluster). Set, it replaces
that default with exactly these rules; an empty block denies everything
both ways.

The policy is default-deny for ingress: a sidecar that listens on its own
port (a mesh proxy, a monitoring agent) needs an ingress rule, or its
health checks fail.

### spec.networkPolicy.ingress

[`[]KubernetesNetworkingV1ApiNetworkPolicyIngressRule`](../../../_docs/types/dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyIngressRule.md)

Who may reach the sandboxes. Traffic is admitted when it matches at least
one rule; with no rules, nothing is admitted. To keep the router's access
(the way callers and the SDKs reach a sandbox), admit pods labelled
`app: sandbox-router` in namespaces labelled
`kubernetes.io/metadata.name: agent-sandbox-system`.

Its fields are described once, on the [[]KubernetesNetworkingV1ApiNetworkPolicyIngressRule](../../../_docs/types/dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyIngressRule.md) page.

### spec.networkPolicy.egress

[`[]KubernetesNetworkingV1ApiNetworkPolicyEgressRule`](../../../_docs/types/dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyEgressRule.md)

Where the sandboxes may connect. Traffic is let out when it matches at
least one rule; with no rules, nothing leaves. Remember cluster DNS (UDP
and TCP 53 to kube-system) when the sandboxes resolve names.

Its fields are described once, on the [[]KubernetesNetworkingV1ApiNetworkPolicyEgressRule](../../../_docs/types/dev.planton.kubernetes.KubernetesNetworkingV1ApiNetworkPolicyEgressRule.md) page.

### spec.networkPolicyManagement

`string` · optional (explicit presence)

Whether the controller manages the template's NetworkPolicy: "Managed"
keeps the shared policy (custom or the secure default), and "Unmanaged"
creates none and ignores `network_policy`, leaving the fence to another
system (Cilium policies, a mesh). Unset, the cluster writes "Managed".

- rule: {"string":{"in":["Managed","Unmanaged"]}}

### spec.envVarsInjectionPolicy

`string` · optional (explicit presence)

Whether a claim may set environment variables on its sandbox (the
claim's `env`): "Disallowed" refuses a claim that sets any, "Allowed"
lets it add names the template does not define, and "Overrides" also
lets it change the template's values. A claim that sets any variable
always starts a fresh, cold sandbox: variables are baked into a pod
before it starts, so a warm member cannot take them. Unset, the cluster
writes "Disallowed".

- rule: {"string":{"in":["Disallowed","Allowed","Overrides"]}}

### spec.volumeClaimTemplatesPolicy

`string` · optional (explicit presence)

Whether a claim may bring volume claim templates of its own (the claim's
`volume_claim_templates`): "Disallowed" refuses a claim that sets any,
"Allowed" lets it add new ones, and "Overrides" also lets it replace the
template's own by name. Like environment variables, a claim that sets
any starts a cold sandbox. Unset, the cluster writes "Disallowed".

- rule: {"string":{"in":["Disallowed","Allowed","Overrides"]}}

### spec.persistentVolumeClaimRetentionPolicy

[`KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy.md)

What happens to a sandbox's claims (from `volume_claim_templates`) when
the sandbox is deleted: deleted with it, or kept with their data. A warm
pool's members carry no policy while they wait, so the claims of a member
the pool removes before any claim takes it are deleted. A member a
SandboxClaim takes gets this policy at handover ("Retain" if the template
cannot be read then); a later change here never reaches a claimed
sandbox. Unset, the claims are deleted with their sandbox.

Its fields are described once, on the [KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy.md) page.

### spec.failedPodPolicy

`string` · optional (explicit presence)

What happens when a sandbox's pod fails (its phase becomes Failed):
"Retain" leaves the failed pod in place and reports Finished=True, and
"Recreate" deletes it so the controller starts a new one, keeping the
sandbox's name and its claims. A pod that keeps failing is recreated with
a growing wait (5 seconds, doubling up to 5 minutes, reset once a pod has
run for 10 minutes), so a crash loop cannot flood the API server. Unset,
the cluster writes "Retain".

- rule: {"string":{"in":["Retain","Recreate"]}}

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesAgentSandboxTemplate, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.sandbox_template_name` | `string` | Name of the created SandboxTemplate (equals metadata.name); a KubernetesAgentSandboxWarmPool's `sandbox_template_ref.name` references it. |
| `status.outputs.namespace` | `string` | Namespace the SandboxTemplate was created in (the resolved spec.namespace). |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.podTemplate.spec.volumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.volumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.volumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.podTemplate.spec.volumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.volumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.volumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.volumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.volumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.volumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.podTemplate.spec.volumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.volumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.podTemplate.spec.volumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.volumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.volumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.volumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.podTemplate.spec.initContainers[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.podTemplate.spec.initContainers[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.initContainers[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.podTemplate.spec.initContainers[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.containers[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.podTemplate.spec.containers[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.containers[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.podTemplate.spec.containers[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.ephemeralContainers[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.podTemplate.spec.ephemeralContainers[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.ephemeralContainers[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.podTemplate.spec.ephemeralContainers[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.podTemplate.spec.imagePullSecrets[].name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.podTemplate.spec.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |
| `spec.volumeClaimTemplates[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| KubernetesAgentSandboxWarmPool | `spec.sandboxTemplateRef.name` | `status.outputs.sandbox_template_name` |

## See Also

- [Overview](../README.md)
