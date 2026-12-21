# KubernetesAgentSandbox

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

KubernetesAgentSandboxSpec defines an agent-sandbox Sandbox: one isolated,
stateful pod with a stable name, its own volumes and, optionally, a headless
Service -- the unit an AI agent's code, a notebook or a dev environment runs
in. The agent-sandbox controller (KubernetesAgentSandboxController) creates
the pod, keeps it running, suspends it on request and tears it down when the
sandbox expires.

100% fidelity with the upstream Sandbox custom resource
(agents.x-k8s.io/v1beta1), pinned to agent-sandbox v1.0.15 -- the release
KubernetesAgentSandboxController installs -- and held to its served
definition by the mirror test. The upstream spec follows the Planton envelope
directly: the pod template, the volume claim templates and their retention,
`service` and the failed-pod policy (the blueprint a SandboxTemplate
shares), the lifecycle, and the operating mode.

Declare a Sandbox for a sandbox that should exist as long as the declaration
does: an always-on agent, a long-lived dev box, a service an agent hosts.
Sandboxes a product hands out on demand come from a warm pool through a
claim (KubernetesAgentSandboxWarmPool, KubernetesAgentSandboxClaim), usually
created at runtime by agent-sandbox's SDKs.

Isolation is the pod's: set `pod_template.spec.runtime_class_name` to a
sandboxing runtime the cluster offers (`gvisor` on GKE Sandbox nodes, a Kata
class such as `kata-qemu`) and schedule onto those nodes. Port-forwarding
does not reach a gVisor or Kata pod; callers reach it through the
controller's router or the headless Service.

The API server also refuses a Sandbox whose name is longer than 63
characters when `service` is true (the Service is named after it). That rule
reads the object's metadata, which no spec rule can see.

## Example

```yaml
# The full surface of a KubernetesAgentSandbox, offline: every top-level key
# of the Sandbox spec and of the pod specification, every container setting,
# every probe and hook handler, and a volume of each common source -- including
# what kind cannot run (a gVisor runtime class, feature-gated fields). The
# served-schema test renders it and holds it to the pinned definition: nothing
# pruned, nothing refused. The live lanes run e2e/scenarios/.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesAgentSandbox
metadata:
  name: agent-workbench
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
        app: agent-workbench
      annotations:
        example.com/purpose: coding-agent
    spec:
      runtimeClassName: gvisor
      nodeSelector:
        sandbox.gke.io/runtime: gvisor
      tolerations:
        - key: sandbox.gke.io/runtime
          operator: Equal
          value: gvisor
          effect: NoSchedule
        - key: node.kubernetes.io/not-ready
          operator: Exists
          effect: NoExecute
          tolerationSeconds: 300
      affinity:
        nodeAffinity:
          requiredDuringSchedulingIgnoredDuringExecution:
            nodeSelectorTerms:
              - matchExpressions:
                  - key: kubernetes.io/arch
                    operator: In
                    values: ["amd64"]
                matchFields:
                  - key: metadata.name
                    operator: NotIn
                    values: ["drained-node"]
          preferredDuringSchedulingIgnoredDuringExecution:
            - weight: 50
              preference:
                matchExpressions:
                  - key: example.com/cpu-generation
                    operator: Gt
                    values: ["3"]
        podAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
            - weight: 20
              podAffinityTerm:
                topologyKey: topology.kubernetes.io/zone
                labelSelector:
                  matchLabels:
                    app: agent-cache
        podAntiAffinity:
          requiredDuringSchedulingIgnoredDuringExecution:
            - topologyKey: kubernetes.io/hostname
              labelSelector:
                matchExpressions:
                  - key: app
                    operator: In
                    values: ["agent-workbench"]
              namespaceSelector: {}
              matchLabelKeys: ["pod-template-hash"]
      topologySpreadConstraints:
        - maxSkew: 1
          minDomains: 2
          topologyKey: topology.kubernetes.io/zone
          whenUnsatisfiable: DoNotSchedule
          labelSelector:
            matchLabels:
              app: agent-workbench
          nodeAffinityPolicy: Honor
          nodeTaintsPolicy: Ignore
      priorityClassName:
        value: agent-standard
      priority: 1000
      preemptionPolicy: Never
      schedulerName: default-scheduler
      serviceAccountName:
        value: agent-workbench
      automountServiceAccountToken: false
      enableServiceLinks: false
      shareProcessNamespace: false
      hostname: workbench
      subdomain: agents
      setHostnameAsFQDN: false
      hostAliases:
        - ip: 10.0.0.10
          hostnames: ["internal-registry.example.com"]
      dnsPolicy: None
      dnsConfig:
        nameservers: ["10.96.0.10"]
        searches: ["agents.svc.cluster.local"]
        options:
          - name: ndots
            value: "2"
      imagePullSecrets:
        - name:
            value: registry-credentials
      restartPolicy: Always
      terminationGracePeriodSeconds: 30
      activeDeadlineSeconds: 86400
      readinessGates:
        - conditionType: example.com/agent-ready
      os:
        name: linux
      hostUsers: false
      resources:
        requests:
          cpu: "1"
          memory: 2Gi
        limits:
          memory: 4Gi
      overhead:
        cpu: 250m
        memory: 120Mi
      schedulingGates:
        - name: example.com/quota-approved
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        runAsGroup: 1000
        fsGroup: 1000
        fsGroupChangePolicy: OnRootMismatch
        supplementalGroups: [2000]
        supplementalGroupsPolicy: Strict
        seccompProfile:
          type: RuntimeDefault
        appArmorProfile:
          type: RuntimeDefault
        seLinuxChangePolicy: MountOption
        sysctls:
          - name: net.ipv4.ip_unprivileged_port_start
            value: "0"
      initContainers:
        - name: clone
          image: alpine/git:2.47.2
          args: ["clone", "--depth=1", "https://github.com/example/repo", "/workspace/repo"]
          volumeMounts:
            - name: workspace
              mountPath: /workspace
        - name: log-shipper
          image: fluent/fluent-bit:4.0.3
          restartPolicy: Always
          resources:
            requests:
              cpu: 50m
              memory: 64Mi
      containers:
        - name: agent
          image: us-docker.pkg.dev/example/agents/workbench:1.4.2
          imagePullPolicy: IfNotPresent
          command: ["/usr/local/bin/workbench"]
          args: ["serve", "--port=8888"]
          workingDir: /workspace
          ports:
            - name: http
              containerPort: 8888
              protocol: TCP
            - name: grpc
              containerPort: 9090
          env:
            - name: AGENT_MODE
              value: interactive
            - name: API_KEY
              valueFrom:
                secretKeyRef:
                  name:
                    value: agent-credentials
                  key: api-key
            - name: MODEL
              valueFrom:
                configMapKeyRef:
                  name:
                    value: agent-settings
                  key: model
                  optional: true
            - name: POD_IP
              valueFrom:
                fieldRef:
                  fieldPath: status.podIP
            - name: MEMORY_LIMIT
              valueFrom:
                resourceFieldRef:
                  containerName: agent
                  resource: limits.memory
                  divisor: 1Mi
          envFrom:
            - prefix: AGENT_
              configMapRef:
                name:
                  value: agent-settings
            - secretRef:
                name:
                  value: agent-credentials
                optional: true
          resources:
            requests:
              cpu: 500m
              memory: 1Gi
            limits:
              cpu: "2"
              memory: 3Gi
          resizePolicy:
            - resourceName: cpu
              restartPolicy: NotRequired
            - resourceName: memory
              restartPolicy: RestartContainer
          restartPolicy: Always
          restartPolicyRules:
            - action: Restart
              exitCodes:
                operator: In
                values: [42]
          volumeMounts:
            - name: workspace
              mountPath: /workspace
            - name: tmp
              mountPath: /tmp
            - name: settings
              mountPath: /etc/agent
              readOnly: true
              recursiveReadOnly: IfPossible
            - name: identity
              mountPath: /var/run/identity
              readOnly: true
            - name: tools
              mountPath: /opt/tools
              subPath: bin
              mountPropagation: None
          readinessProbe:
            httpGet:
              path: /healthz
              port: http
              scheme: HTTP
              httpHeaders:
                - name: X-Probe
                  value: readiness
            initialDelaySeconds: 2
            periodSeconds: 5
            timeoutSeconds: 2
            successThreshold: 1
            failureThreshold: 3
          livenessProbe:
            grpc:
              port: 9090
              service: workbench.v1.Health
            periodSeconds: 10
            terminationGracePeriodSeconds: 15
          startupProbe:
            tcpSocket:
              port: "8888"
            failureThreshold: 60
            periodSeconds: 2
          lifecycle:
            postStart:
              exec:
                command: ["/usr/local/bin/workbench", "warm-cache"]
            preStop:
              httpGet:
                path: /drain
                port: "8888"
            stopSignal: SIGTERM
          terminationMessagePath: /dev/termination-log
          terminationMessagePolicy: FallbackToLogsOnError
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            runAsNonRoot: true
            capabilities:
              drop: ["ALL"]
            seccompProfile:
              type: RuntimeDefault
            procMount: Default
          stdin: false
          tty: false
      volumes:
        - name: tmp
          emptyDir:
            medium: Memory
            sizeLimit: 256Mi
        - name: settings
          configMap:
            name:
              value: agent-settings
            defaultMode: 420
            items:
              - key: workbench.yaml
                path: workbench.yaml
        - name: credentials
          secret:
            secretName:
              value: agent-credentials
            defaultMode: 256
        - name: identity
          projected:
            defaultMode: 288
            sources:
              - serviceAccountToken:
                  audience: https://api.example.com
                  expirationSeconds: 3600
                  path: token
              - downwardAPI:
                  items:
                    - path: labels
                      fieldRef:
                        fieldPath: metadata.labels
              - configMap:
                  name:
                    value: agent-settings
                  items:
                    - key: ca.crt
                      path: ca.crt
              - secret:
                  name:
                    value: agent-credentials
                  items:
                    - key: api-key
                      path: api-key
        - name: tools
          image:
            reference: us-docker.pkg.dev/example/agents/tools:2.1.0
            pullPolicy: IfNotPresent
        - name: shared-cache
          persistentVolumeClaim:
            claimName:
              value: agent-cache
            readOnly: true
        - name: scratch
          ephemeral:
            volumeClaimTemplate:
              spec:
                accessModes: ["ReadWriteOnce"]
                storageClassName:
                  value: standard-rwo
                resources:
                  requests:
                    storage: 10Gi
        - name: secrets-store
          csi:
            driver: secrets-store.csi.k8s.io
            readOnly: true
            volumeAttributes:
              secretProviderClass: agent-secrets
        - name: pod-info
          downwardAPI:
            items:
              - path: annotations
                fieldRef:
                  fieldPath: metadata.annotations
  volumeClaimTemplates:
    - metadata:
        name: workspace
        labels:
          example.com/data: workspace
        annotations:
          example.com/backup: daily
      spec:
        accessModes: ["ReadWriteOnce"]
        storageClassName:
          value: standard-rwo
        volumeMode: Filesystem
        resources:
          requests:
            storage: 20Gi
  service: true
  shutdownTime: "2099-01-01T00:00:00Z"
  shutdownPolicy: Retain
  operatingMode: Running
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
| `spec.shutdownTime` | `string` |  |  |  |
| `spec.shutdownPolicy` | `string` |  |  |  |
| `spec.operatingMode` | `string` |  |  |  |
| `spec.persistentVolumeClaimRetentionPolicy` | [`KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy.md) |  |  |  |
| `spec.failedPodPolicy` | `string` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Kubernetes namespace the Sandbox is created in; its pod, Service and
claims live there too. Typically a reference to a KubernetesNamespace
resource's `spec.name`.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.labels

`map<string, string>`

Labels on the Sandbox object itself (its metadata.labels), merged under
Planton's identity labels (a key in both keeps the identity value). The
pod's labels are `pod_template.metadata.labels`.

- rule: {"map":{"keys":{"string":{"minLen":"1","maxLen":"317","pattern":"^([a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/)?[A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?$"}},"values":{"string":{"maxLen":"63","pattern":"^([A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?)?$"}}}}

### spec.annotations

`map<string, string>`

Annotations on the Sandbox object itself (its metadata.annotations).

### spec.podTemplate

[`KubernetesAgentSandboxApiPodTemplate`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPodTemplate.md) · required

The pod the sandbox runs: Kubernetes' full pod specification, and the
labels and annotations the pod carries. The controller names the pod
after the sandbox and recreates it if it is deleted while the sandbox is
Running. A change to the pod's labels and annotations reaches the running
pod; any other change takes effect the next time the controller creates
the pod (after it is deleted, or when a suspended sandbox resumes).

Its fields are described once, on the [KubernetesAgentSandboxApiPodTemplate](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPodTemplate.md) page.

- rule: {"required":true}

### spec.volumeClaimTemplates

[`[]KubernetesAgentSandboxApiPersistentVolumeClaimTemplate`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimTemplate.md)

Volumes the sandbox owns. The controller creates one
PersistentVolumeClaim per template, named `<template name>-<sandbox
name>`, and the pod mounts it by the template's name (a volume with that
name is added to the pod; mount it with a `volumeMounts` entry). The
claims outlive the pod, so a suspended or restarted sandbox keeps its
files; when the sandbox is deleted they go with it, unless
`persistent_volume_claim_retention_policy` retains them. At most 128.

Fixed once the sandbox exists: the API server refuses any change to this
list (add, remove or edit), so changing a sandbox's volumes means
replacing the sandbox.

Its fields are described once, on the [[]KubernetesAgentSandboxApiPersistentVolumeClaimTemplate](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimTemplate.md) page.

- rule: Each volume claim template needs a unique name: the pod mounts each claim by its template's name
- rule: {"repeated":{"maxItems":"128"}}

### spec.service

`bool` · optional (explicit presence)

Whether the controller keeps a headless Service named after the sandbox,
which gives the pod the stable DNS name `<sandbox>.<namespace>.svc` (the
router falls back to it when it has no pod IP cached). True creates it,
false removes it, and unset keeps a Service that already exists without
creating one.

### spec.shutdownTime

`string` · optional (explicit presence)

When the sandbox expires, as an RFC 3339 time ("2026-12-31T18:00:00Z").
At that moment the controller deletes the pod and the Service and then
applies `shutdown_policy` to the Sandbox object. Unset, the sandbox never
expires. The time is absolute: a declaration whose time has passed
creates a sandbox that is torn down at once.

- rule: {"string":{"pattern":"^[0-9]{4}-[0-9]{2}-[0-9]{2}[Tt][0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?([Zz]|[+-][0-9]{2}:[0-9]{2})$"}}

### spec.shutdownPolicy

`string` · optional (explicit presence)

What happens to the Sandbox object when it expires (the pod and Service
are deleted either way): "Retain" keeps the object, with a Ready=False
condition whose reason is SandboxExpired, and "Delete" deletes it. Unset,
the cluster writes "Retain". "Delete" removes an object Planton still
declares, so the next apply recreates it; pair it with a sandbox created
for a bounded job.

- rule: {"string":{"in":["Delete","Retain"]}}

### spec.operatingMode

`string` · optional (explicit presence)

The state the sandbox should be in: "Running" keeps its pod running, and
"Suspended" deletes the pod while keeping the Sandbox object, its claims
(and so its files) and its Service, so a later "Running" brings it back
where it left off. Resuming creates a new pod from the current
`pod_template`, which mounts the same claims. The Ready and Suspended
conditions report what the controller has reached. Unset, the cluster
writes "Running".

- rule: {"string":{"in":["Running","Suspended"]}}

### spec.persistentVolumeClaimRetentionPolicy

[`KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy`](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy.md)

What happens to the claims `volume_claim_templates` created when the
sandbox is deleted: deleted with it, or kept with their data. Unset, they
are deleted with it.

Its fields are described once, on the [KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy](../../../_docs/types/dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy.md) page.

### spec.failedPodPolicy

`string` · optional (explicit presence)

What happens when the sandbox's pod fails (its phase becomes Failed):
"Retain" leaves the failed pod in place and reports Finished=True, and
"Recreate" deletes it so the controller starts a new one, keeping the
sandbox's name and its claims. A pod that keeps failing is recreated with
a growing wait (5 seconds, doubling up to 5 minutes, reset once a pod has
run for 10 minutes), so a crash loop cannot flood the API server. Unset,
the cluster writes "Retain".

- rule: {"string":{"in":["Retain","Recreate"]}}

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesAgentSandbox, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.sandbox_name` | `string` | Name of the created Sandbox (equals metadata.name); its pod and headless Service carry the same name. |
| `status.outputs.namespace` | `string` | Namespace the Sandbox was created in (the resolved spec.namespace). |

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

## See Also

- [Overview](../README.md)
