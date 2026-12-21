# KubernetesPerconaMongoOperator

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesPerconaMongoOperatorSpec** installs the Percona Operator
for MongoDB from the official `psmdb-operator` Helm chart
(https://percona.github.io/percona-helm-charts). The operator
reconciles `PerconaServerMongoDB` custom resources into highly
available MongoDB deployments: replica sets with automated failover,
sharded clusters (mongos + config servers), scheduled logical,
physical, and incremental backups with point-in-time recovery via
Percona Backup for MongoDB, TLS, and user management.

This component installs and configures the ENGINE. The databases
themselves are declared with KubernetesMongodb resources — one per
MongoDB cluster — which the operator reconciles.

WATCH SCOPE: by default the operator watches ITS OWN namespace only
(the upstream default — databases live beside their operator). Set
`watch.cluster_wide` for one operator managing databases in every
namespace, or `watch.namespaces` for a fenced set.

CRD LIFECYCLE: the module owns the operator's custom resource
definitions (PerconaServerMongoDB, its backups and restores, and
ClusterSync). It derives them from the pinned chart's `crds/` directory
on every apply and applies them ahead of the operator, so raising
`chart_version` moves the definitions and the operator together — the
operator never runs against an older schema than its own. A lower
`chart_version` than the definitions on the cluster is refused before
anything changes (a downgrade would strip fields live databases use).
The definitions are KEPT when this resource is destroyed (`crds`), so
uninstalling the operator never cascade-deletes a database.

Every value the chart offers is a typed field below. Fields that are
Kubernetes' own types (affinity, the security contexts, tolerations,
resources, host aliases) take the exact Kubernetes shape, keyed as
Kubernetes documents them. `helm_values` remains as the escape hatch,
merged last — a safety valve, never the primary interface.

## Example

```yaml
# Full-surface test manifest: exercises every typed field of the spec so the
# offline plan proofs (and the cross-engine parity test) cover what the live
# lanes may not. Not a realistic production shape -- see presets for those.
#
# watch.namespaces is set (and watch.clusterWide left false): the spec CEL
# rules make the two arms mutually exclusive, and the namespace fence
# exercises the comma-joined watchNamespace rendering and the namespaced
# cert-manager lookup -- the richer of the two mappings.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesPerconaMongoOperator
metadata:
  name: hack-psmdb-operator
spec:
  namespace:
    value: hack-psmdb-system
  createNamespace: true
  chartVersion: "1.24.0"
  replicas: 2
  watch:
    namespaces:
      - value: team-a
      - value: team-b
  maxConcurrentReconciles: 5
  log:
    structured: true
    level: DEBUG
  disableTelemetry: true
  resources:
    requests:
      cpu: 100m
      memory: 128Mi
    limits:
      cpu: "1"
      memory: 512Mi
    claims:
      - name: gpu
        request: small
  nodeSelector:
    kubernetes.io/os: linux
  tolerations:
    - key: node-role.kubernetes.io/control-plane
      operator: Exists
      effect: NoSchedule
    - key: dedicated
      operator: Equal
      value: databases
      effect: NoExecute
      tolerationSeconds: 300
  imagePullSecrets:
    - name:
        value: hack-registry-credentials
  image:
    repository: mirror.example.com/percona/percona-server-mongodb-operator
    tag: 1.24.0
    pullPolicy: Always
  crds:
    install: true
    keepOnUninstall: true
  workloadIdentity:
    gke:
      serviceAccountEmail:
        value: psmdb-operator@hack-project.iam.gserviceaccount.com
  serviceAccount:
    create: true
    annotations:
      hack.planton.dev/owner: platform
  rbac:
    create: true
  annotations:
    hack.planton.dev/owner: platform
  labels:
    hack.planton.dev/tier: operators
  podAnnotations:
    prometheus.io/scrape: "true"
  podLabels:
    hack.planton.dev/tier: operators
  podSecurityContext:
    seLinuxOptions:
      level: s0:c123,c456
    runAsUser: 2
    runAsGroup: 2
    runAsNonRoot: true
    supplementalGroups:
      - 4000
    supplementalGroupsPolicy: Merge
    fsGroup: 2000
    sysctls:
      - name: net.ipv4.ip_local_port_range
        value: 1024 65535
    fsGroupChangePolicy: OnRootMismatch
    seccompProfile:
      type: RuntimeDefault
    appArmorProfile:
      type: RuntimeDefault
    seLinuxChangePolicy: MountOption
  securityContext:
    capabilities:
      add:
        - NET_BIND_SERVICE
      drop:
        - ALL
    privileged: false
    runAsNonRoot: true
    readOnlyRootFilesystem: true
    allowPrivilegeEscalation: false
    procMount: Default
    seccompProfile:
      type: Localhost
      localhostProfile: profiles/operator.json
  affinity:
    nodeAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        nodeSelectorTerms:
          - matchExpressions:
              - key: kubernetes.io/arch
                operator: In
                values:
                  - amd64
                  - arm64
            matchFields:
              - key: metadata.name
                operator: NotIn
                values:
                  - hack-excluded-node
      preferredDuringSchedulingIgnoredDuringExecution:
        - weight: 10
          preference:
            matchExpressions:
              - key: node.kubernetes.io/instance-type
                operator: Exists
    podAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        - labelSelector:
            matchLabels:
              app.kubernetes.io/name: cert-manager
          namespaces:
            - cert-manager
          topologyKey: topology.kubernetes.io/zone
    podAntiAffinity:
      preferredDuringSchedulingIgnoredDuringExecution:
        - weight: 100
          podAffinityTerm:
            labelSelector:
              matchExpressions:
                - key: app.kubernetes.io/name
                  operator: In
                  values:
                    - psmdb-operator
            namespaceSelector:
              matchLabels:
                hack.planton.dev/tier: operators
            topologyKey: kubernetes.io/hostname
            matchLabelKeys:
              - pod-template-hash
  hostAliases:
    - ip: 10.10.0.2
      hostnames:
        - minio.hack.internal
        - s3.hack.internal
  livenessProbe:
    initialDelaySeconds: 10
    periodSeconds: 20
    timeoutSeconds: 5
    successThreshold: 1
    failureThreshold: 6
    terminationGracePeriodSeconds: 30
  readinessProbe:
    periodSeconds: 10
    failureThreshold: 3
  env:
    resyncPeriod: 10s
    reconcileInterval: 5s
    backupReconcileInterval: 1m30s
    restoreReconcileInterval: 500ms
  certManagerNamespace: cert-manager
  podDisruptionBudget:
    enabled: true
    minAvailable: 50%
  revisionHistoryLimit: 5
  helmValues: |
    podAnnotations:
      prometheus.io/port: "8080"
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.chartVersion` | `string` |  | `1.24.0` |  |
| `spec.replicas` | `int32` |  | `1` |  |
| `spec.watch` | `KubernetesPerconaMongoOperatorWatch` |  |  |  |
| `spec.watch.clusterWide` | `bool` |  |  |  |
| `spec.watch.namespaces` | `[]string \| valueFrom` |  |  | KubernetesNamespace (`spec.name`) |
| `spec.maxConcurrentReconciles` | `int32` |  | `1` |  |
| `spec.log` | `KubernetesPerconaMongoOperatorLog` |  |  |  |
| `spec.log.structured` | `bool` |  |  |  |
| `spec.log.level` | `string` |  | `INFO` |  |
| `spec.disableTelemetry` | `bool` |  |  |  |
| `spec.resources` | `KubernetesCoreV1ApiResourceRequirements` |  |  |  |
| `spec.resources.limits` | `map<string, string>` |  |  |  |
| `spec.resources.requests` | `map<string, string>` |  |  |  |
| `spec.resources.claims` | `[]KubernetesCoreV1ApiResourceClaim` |  |  |  |
| `spec.resources.claims[].name` | `string` | yes |  |  |
| `spec.resources.claims[].request` | `string` |  |  |  |
| `spec.nodeSelector` | `map<string, string>` |  |  |  |
| `spec.tolerations` | `[]KubernetesCoreV1ApiToleration` |  |  |  |
| `spec.tolerations[].key` | `string` |  |  |  |
| `spec.tolerations[].operator` | `string` |  |  |  |
| `spec.tolerations[].value` | `string` |  |  |  |
| `spec.tolerations[].effect` | `string` |  |  |  |
| `spec.tolerations[].tolerationSeconds` | `int64` |  |  |  |
| `spec.imagePullSecrets` | `[]KubernetesCoreV1ApiLocalObjectReference` |  |  |  |
| `spec.imagePullSecrets[].name` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.image` | `KubernetesPerconaMongoOperatorImage` |  |  |  |
| `spec.image.repository` | `string` |  |  |  |
| `spec.image.tag` | `string` |  |  |  |
| `spec.image.pullPolicy` | `string` |  |  |  |
| `spec.crds` | `KubernetesPerconaMongoOperatorCrds` |  |  |  |
| `spec.crds.install` | `bool` |  | `true` |  |
| `spec.crds.keepOnUninstall` | `bool` |  | `true` |  |
| `spec.workloadIdentity` | `KubernetesWorkloadIdentity` |  |  |  |
| `spec.workloadIdentity.gke` | `KubernetesWorkloadIdentityGke` |  |  |  |
| `spec.workloadIdentity.gke.serviceAccountEmail` | `string \| valueFrom` | yes |  | GcpServiceAccount (`status.outputs.email`) |
| `spec.workloadIdentity.eks` | `KubernetesWorkloadIdentityEksIrsa` |  |  |  |
| `spec.workloadIdentity.eks.roleArn` | `string \| valueFrom` | yes |  | AwsIamRole (`status.outputs.role_arn`) |
| `spec.workloadIdentity.aks` | `KubernetesWorkloadIdentityAks` |  |  |  |
| `spec.workloadIdentity.aks.clientId` | `string \| valueFrom` | yes |  | AzureUserAssignedIdentity (`status.outputs.client_id`) |
| `spec.workloadIdentity.aks.tenantId` | `string` |  |  |  |
| `spec.serviceAccount` | `KubernetesPerconaMongoOperatorServiceAccount` |  |  |  |
| `spec.serviceAccount.create` | `bool` |  | `true` |  |
| `spec.serviceAccount.annotations` | `map<string, string>` |  |  |  |
| `spec.rbac` | `KubernetesPerconaMongoOperatorRbac` |  |  |  |
| `spec.rbac.create` | `bool` |  | `true` |  |
| `spec.annotations` | `map<string, string>` |  |  |  |
| `spec.labels` | `map<string, string>` |  |  |  |
| `spec.podAnnotations` | `map<string, string>` |  |  |  |
| `spec.podLabels` | `map<string, string>` |  |  |  |
| `spec.podSecurityContext` | `KubernetesCoreV1ApiPodSecurityContext` |  |  |  |
| `spec.podSecurityContext.seLinuxOptions` | `KubernetesCoreV1ApiSELinuxOptions` |  |  |  |
| `spec.podSecurityContext.seLinuxOptions.user` | `string` |  |  |  |
| `spec.podSecurityContext.seLinuxOptions.role` | `string` |  |  |  |
| `spec.podSecurityContext.seLinuxOptions.type` | `string` |  |  |  |
| `spec.podSecurityContext.seLinuxOptions.level` | `string` |  |  |  |
| `spec.podSecurityContext.windowsOptions` | `KubernetesCoreV1ApiWindowsSecurityContextOptions` |  |  |  |
| `spec.podSecurityContext.windowsOptions.gmsaCredentialSpecName` | `string` |  |  |  |
| `spec.podSecurityContext.windowsOptions.gmsaCredentialSpec` | `string` |  |  |  |
| `spec.podSecurityContext.windowsOptions.runAsUserName` | `string` |  |  |  |
| `spec.podSecurityContext.windowsOptions.hostProcess` | `bool` |  |  |  |
| `spec.podSecurityContext.runAsUser` | `int64` |  |  |  |
| `spec.podSecurityContext.runAsGroup` | `int64` |  |  |  |
| `spec.podSecurityContext.runAsNonRoot` | `bool` |  |  |  |
| `spec.podSecurityContext.supplementalGroups` | `[]int64` |  |  |  |
| `spec.podSecurityContext.supplementalGroupsPolicy` | `string` |  |  |  |
| `spec.podSecurityContext.fsGroup` | `int64` |  |  |  |
| `spec.podSecurityContext.sysctls` | `[]KubernetesCoreV1ApiSysctl` |  |  |  |
| `spec.podSecurityContext.sysctls[].name` | `string` | yes |  |  |
| `spec.podSecurityContext.sysctls[].value` | `string` | yes |  |  |
| `spec.podSecurityContext.fsGroupChangePolicy` | `string` |  |  |  |
| `spec.podSecurityContext.seccompProfile` | `KubernetesCoreV1ApiSeccompProfile` |  |  |  |
| `spec.podSecurityContext.seccompProfile.type` | `string` |  |  |  |
| `spec.podSecurityContext.seccompProfile.localhostProfile` | `string` |  |  |  |
| `spec.podSecurityContext.appArmorProfile` | `KubernetesCoreV1ApiAppArmorProfile` |  |  |  |
| `spec.podSecurityContext.appArmorProfile.type` | `string` |  |  |  |
| `spec.podSecurityContext.appArmorProfile.localhostProfile` | `string` |  |  |  |
| `spec.podSecurityContext.seLinuxChangePolicy` | `string` |  |  |  |
| `spec.securityContext` | `KubernetesCoreV1ApiSecurityContext` |  |  |  |
| `spec.securityContext.capabilities` | `KubernetesCoreV1ApiCapabilities` |  |  |  |
| `spec.securityContext.capabilities.add` | `[]string` |  |  |  |
| `spec.securityContext.capabilities.drop` | `[]string` |  |  |  |
| `spec.securityContext.privileged` | `bool` |  |  |  |
| `spec.securityContext.seLinuxOptions` | `KubernetesCoreV1ApiSELinuxOptions` |  |  |  |
| `spec.securityContext.seLinuxOptions.user` | `string` |  |  |  |
| `spec.securityContext.seLinuxOptions.role` | `string` |  |  |  |
| `spec.securityContext.seLinuxOptions.type` | `string` |  |  |  |
| `spec.securityContext.seLinuxOptions.level` | `string` |  |  |  |
| `spec.securityContext.windowsOptions` | `KubernetesCoreV1ApiWindowsSecurityContextOptions` |  |  |  |
| `spec.securityContext.windowsOptions.gmsaCredentialSpecName` | `string` |  |  |  |
| `spec.securityContext.windowsOptions.gmsaCredentialSpec` | `string` |  |  |  |
| `spec.securityContext.windowsOptions.runAsUserName` | `string` |  |  |  |
| `spec.securityContext.windowsOptions.hostProcess` | `bool` |  |  |  |
| `spec.securityContext.runAsUser` | `int64` |  |  |  |
| `spec.securityContext.runAsGroup` | `int64` |  |  |  |
| `spec.securityContext.runAsNonRoot` | `bool` |  |  |  |
| `spec.securityContext.readOnlyRootFilesystem` | `bool` |  |  |  |
| `spec.securityContext.allowPrivilegeEscalation` | `bool` |  |  |  |
| `spec.securityContext.procMount` | `string` |  |  |  |
| `spec.securityContext.seccompProfile` | `KubernetesCoreV1ApiSeccompProfile` |  |  |  |
| `spec.securityContext.seccompProfile.type` | `string` |  |  |  |
| `spec.securityContext.seccompProfile.localhostProfile` | `string` |  |  |  |
| `spec.securityContext.appArmorProfile` | `KubernetesCoreV1ApiAppArmorProfile` |  |  |  |
| `spec.securityContext.appArmorProfile.type` | `string` |  |  |  |
| `spec.securityContext.appArmorProfile.localhostProfile` | `string` |  |  |  |
| `spec.affinity` | `KubernetesCoreV1ApiAffinity` |  |  |  |
| `spec.affinity.nodeAffinity` | `KubernetesCoreV1ApiNodeAffinity` |  |  |  |
| `spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution` | `KubernetesCoreV1ApiNodeSelector` |  |  |  |
| `spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms` | `[]KubernetesCoreV1ApiNodeSelectorTerm` | yes |  |  |
| `spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].operator` | `string` |  |  |  |
| `spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].key` | `string` | yes |  |  |
| `spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].operator` | `string` |  |  |  |
| `spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].values` | `[]string` |  |  |  |
| `spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiPreferredSchedulingTerm` |  |  |  |
| `spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight` | `int32` | yes |  |  |
| `spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference` | `KubernetesCoreV1ApiNodeSelectorTerm` | yes |  |  |
| `spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].operator` | `string` |  |  |  |
| `spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].key` | `string` | yes |  |  |
| `spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].operator` | `string` |  |  |  |
| `spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].values` | `[]string` |  |  |  |
| `spec.affinity.podAffinity` | `KubernetesCoreV1ApiPodAffinity` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiPodAffinityTerm` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces` | `[]string` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey` | `string` | yes |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiWeightedPodAffinityTerm` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight` | `int32` | yes |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm` | `KubernetesCoreV1ApiPodAffinityTerm` | yes |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces` | `[]string` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey` | `string` | yes |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.podAntiAffinity` | `KubernetesCoreV1ApiPodAntiAffinity` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiPodAffinityTerm` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces` | `[]string` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey` | `string` | yes |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiWeightedPodAffinityTerm` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight` | `int32` | yes |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm` | `KubernetesCoreV1ApiPodAffinityTerm` | yes |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces` | `[]string` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey` | `string` | yes |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.hostAliases` | `[]KubernetesCoreV1ApiHostAlias` |  |  |  |
| `spec.hostAliases[].ip` | `string` | yes |  |  |
| `spec.hostAliases[].hostnames` | `[]string` |  |  |  |
| `spec.livenessProbe` | `KubernetesPerconaMongoOperatorProbe` |  |  |  |
| `spec.livenessProbe.initialDelaySeconds` | `int32` |  |  |  |
| `spec.livenessProbe.periodSeconds` | `int32` |  |  |  |
| `spec.livenessProbe.timeoutSeconds` | `int32` |  |  |  |
| `spec.livenessProbe.successThreshold` | `int32` |  |  |  |
| `spec.livenessProbe.failureThreshold` | `int32` |  |  |  |
| `spec.livenessProbe.terminationGracePeriodSeconds` | `int64` |  |  |  |
| `spec.readinessProbe` | `KubernetesPerconaMongoOperatorProbe` |  |  |  |
| `spec.readinessProbe.initialDelaySeconds` | `int32` |  |  |  |
| `spec.readinessProbe.periodSeconds` | `int32` |  |  |  |
| `spec.readinessProbe.timeoutSeconds` | `int32` |  |  |  |
| `spec.readinessProbe.successThreshold` | `int32` |  |  |  |
| `spec.readinessProbe.failureThreshold` | `int32` |  |  |  |
| `spec.readinessProbe.terminationGracePeriodSeconds` | `int64` |  |  |  |
| `spec.env` | `KubernetesPerconaMongoOperatorEnv` |  |  |  |
| `spec.env.resyncPeriod` | `string` |  |  |  |
| `spec.env.reconcileInterval` | `string` |  |  |  |
| `spec.env.backupReconcileInterval` | `string` |  |  |  |
| `spec.env.restoreReconcileInterval` | `string` |  |  |  |
| `spec.certManagerNamespace` | `string` |  |  |  |
| `spec.podDisruptionBudget` | `KubernetesPerconaMongoOperatorPodDisruptionBudget` |  |  |  |
| `spec.podDisruptionBudget.enabled` | `bool` |  |  |  |
| `spec.podDisruptionBudget.minAvailable` | `string` |  |  |  |
| `spec.podDisruptionBudget.maxUnavailable` | `string` |  |  |  |
| `spec.revisionHistoryLimit` | `int32` |  |  |  |
| `spec.helmValues` | `string` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Namespace to install the operator into. Accepts a literal namespace
name or a reference to a KubernetesNamespace resource.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}} -- a bare string does not parse

### spec.createNamespace

`bool`

When true, the namespace is created (with the standard Planton
governance labels) before installing and deleted with the resource.
When false, the namespace must already exist.

### spec.chartVersion

`string` · optional (explicit presence)

Helm chart version to install (e.g. "1.24.0" — chart and operator
versions move together for this chart; the chart pin governs). Raising
it applies the new release's definitions before the new operator
starts; lowering it below the definitions already on the cluster is
refused.

- default: `1.24.0`

### spec.replicas

`int32` · optional (explicit presence)

Operator replica count. Chart default: 1. Extra replicas are
leader-elected warm standbys for the OPERATOR itself — they add no
reconciliation throughput.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.watch

`KubernetesPerconaMongoOperatorWatch`

What the operator watches. Omitted = its own namespace only (the
upstream default).

- rule: cluster_wide and namespaces are mutually exclusive — a cluster-wide operator already watches everything

### spec.watch.clusterWide

`bool`

Watch every namespace in the cluster. Chart default: false.

### spec.watch.namespaces

`[]string | valueFrom`

Watch exactly these namespaces. Each names a KubernetesNamespace, or a
literal name with `value:`; every one must exist before the operator
starts. Empty with cluster_wide false = the operator's own namespace
only.

- references: KubernetesNamespace (`spec.name`)
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}} -- a bare string does not parse

### spec.maxConcurrentReconciles

`int32` · optional (explicit presence)

Maximum number of PerconaServerMongoDB resources reconciled
concurrently. Chart default: 1. Raise on control planes managing
many databases.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.log

`KubernetesPerconaMongoOperatorLog`

Operator logging.

### spec.log.structured

`bool`

Emit structured (JSON) logs instead of the console encoder. Chart
default: false.

### spec.log.level

`string` · optional (explicit presence)

Log level: DEBUG, INFO (the chart default), or ERROR.

- default: `INFO`
- rule: log level must be DEBUG, INFO, or ERROR

### spec.disableTelemetry

`bool`

Disable Percona's anonymous telemetry (version and feature usage
pings to check.percona.com). Chart default: false (telemetry on).

### spec.resources

`KubernetesCoreV1ApiResourceRequirements`

Operator container resources, in Kubernetes' own shape (`limits`,
`requests`, `claims`). Empty = no requests or limits (the chart ships
none by default).

### spec.resources.limits

`map<string, string>`

`limits` describes the maximum amount of compute resources allowed. More
info:
https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/

- rule: {"map":{"values":{"string":{"pattern":"^(\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))(([KMGTPE]i)|[numkMGTPE]|([eE](\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))))?$"}}}}

### spec.resources.requests

`map<string, string>`

`requests` describes the minimum amount of compute resources required. If
Requests is omitted for a container, it defaults to Limits if that is
explicitly specified, otherwise to an implementation-defined value.
Requests cannot exceed Limits. More info:
https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/

- rule: {"map":{"values":{"string":{"pattern":"^(\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))(([KMGTPE]i)|[numkMGTPE]|([eE](\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))))?$"}}}}

### spec.resources.claims

`[]KubernetesCoreV1ApiResourceClaim`

`claims` lists the names of resources, defined in spec.resourceClaims, that
are used by this container.

This field depends on the DynamicResourceAllocation feature gate.

This field is immutable. It can only be set for containers.

### spec.resources.claims[].name

`string` · required

`name` must match the name of one entry in pod.spec.resourceClaims of the
Pod where this field is used. It makes that resource available inside a
container.

- rule: {"string":{"minLen":"1"}}

### spec.resources.claims[].request

`string`

`request` is the name chosen for a request in the referenced claim. If
empty, everything from the claim is made available, otherwise only the
result of this request.

### spec.nodeSelector

`map<string, string>`

Node selector for the operator pod.

### spec.tolerations

`[]KubernetesCoreV1ApiToleration`

Tolerations for the operator pod, in Kubernetes' own shape.

- rule: A toleration with operator Exists matches any value, so it takes no value

### spec.tolerations[].key

`string`

`key` is the taint key that the toleration applies to. Empty means match
all taint keys. If the key is empty, operator must be Exists; this
combination means to match all values and all keys.

### spec.tolerations[].operator

`string` · optional (explicit presence)

`operator` represents a key's relationship to the value. Valid operators
are Exists, Equal, Lt, and Gt. Defaults to Equal. Exists is equivalent to
wildcard for value, so that a pod can tolerate all taints of a particular
category. Lt and Gt perform numeric comparisons (requires feature gate
TaintTolerationComparisonOperators).

- rule: {"string":{"in":["Exists","Equal","Lt","Gt"]}}

### spec.tolerations[].value

`string`

`value` is the taint value the toleration matches to. If the operator is
Exists, the value should be empty, otherwise just a regular string.

### spec.tolerations[].effect

`string` · optional (explicit presence)

`effect` indicates the taint effect to match. Empty means match all taint
effects. When specified, allowed values are NoSchedule, PreferNoSchedule
and NoExecute.

- rule: {"string":{"in":["NoSchedule","PreferNoSchedule","NoExecute"]}}

### spec.tolerations[].tolerationSeconds

`int64` · optional (explicit presence)

`tolerationSeconds` represents the period of time the toleration (which
must be of effect NoExecute, otherwise this field is ignored) tolerates the
taint. By default, it is not set, which means tolerate the taint forever
(do not evict). Zero and negative values will be treated as 0 (evict
immediately) by the system.

### spec.imagePullSecrets

`[]KubernetesCoreV1ApiLocalObjectReference`

Image-pull secrets (in the installation namespace) for pulling the
operator image from a private mirror. Each names a KubernetesSecret,
or a literal name with `value:` for one Planton does not manage.

### spec.imagePullSecrets[].name

`string | valueFrom` · required

`name` of the referent. This field is effectively required, but due to
backwards compatibility is allowed to be empty. Instances of this type with
an empty value here are almost certainly wrong. More info:
https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names

Defaults to a KubernetesSecret reference (its secret_name output); pass the
literal name with `value:` for one Planton does not manage.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}} -- a bare string does not parse

### spec.image

`KubernetesPerconaMongoOperatorImage`

Override the operator image (registry mirrors, air-gapped
clusters). Empty = the chart default
(percona/percona-server-mongodb-operator at the chart version).

### spec.image.repository

`string`

Image repository (e.g.
"my-mirror.example.com/percona-server-mongodb-operator").

### spec.image.tag

`string`

Image tag. Empty = the chart version.

### spec.image.pullPolicy

`string`

When the kubelet pulls the image: Always, IfNotPresent (the chart
default) or Never.

- rule: pull_policy must be Always, IfNotPresent, or Never

### spec.crds

`KubernetesPerconaMongoOperatorCrds`

Lifecycle of the module-owned custom resource definitions. Omitted =
applied from the pinned chart and kept when this resource is
destroyed.

### spec.crds.install

`bool` · optional (explicit presence)

Derive and apply the definitions from the pinned chart ahead of the
operator. Default TRUE. Set false ONLY when the definitions are owned
elsewhere (a GitOps-managed bundle): the operator still installs with
the chart's definitions skipped, and with the definitions absent it
cannot start, so this is a bring-your-own-CRDs arm, never a lighter
install.

- default: `true`

### spec.crds.keepOnUninstall

`bool` · optional (explicit presence)

Keep the definitions (and therefore every MongoDB cluster, backup,
restore and sync declared through them) when this resource is
destroyed. Default TRUE: deleting the definitions deletes every
PerconaServerMongoDB and the databases it runs, a destructive act that
must be an explicit false. A later reinstall re-adopts kept
definitions.

- default: `true`

### spec.workloadIdentity

`KubernetesWorkloadIdentity`

A cloud identity for the operator's own ServiceAccount, for keyless
access to backup storage. The operator itself reads the backup bucket
(it checks a backup exists before restoring from it, and deletes
backups whose PerconaServerMongoDBBackup is deleted with storage
deletion on), so a keyless backup needs the operator bound as well as
the database pods. GKE: the `iam.gke.io/gcp-service-account`
annotation; EKS: `eks.amazonaws.com/role-arn`; AKS:
`azure.workload.identity/client-id` (plus the
`azure.workload.identity/use` pod label the module adds). The cloud
side binds the ServiceAccount named in this resource's
`service_account_name` output, in its `namespace` output. Requires the
chart to create the ServiceAccount (`service_account.create`).

### spec.workloadIdentity.gke

`KubernetesWorkloadIdentityGke`

GKE Workload Identity: annotate the ServiceAccount with a GCP service account email.

### spec.workloadIdentity.gke.serviceAccountEmail

`string | valueFrom` · required

GCP service account email, e.g. "dns-manager@my-project.iam.gserviceaccount.com".
Applied as the `iam.gke.io/gcp-service-account` annotation. Accepts a literal
email or a reference to a GcpServiceAccount resource's output.

- references: GcpServiceAccount (`status.outputs.email`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: GcpServiceAccount, name: <that resource's name>, fieldPath: status.outputs.email}} -- a bare string does not parse

### spec.workloadIdentity.eks

`KubernetesWorkloadIdentityEksIrsa`

EKS IRSA: annotate the ServiceAccount with an AWS IAM role ARN.

### spec.workloadIdentity.eks.roleArn

`string | valueFrom` · required

AWS IAM role ARN, e.g. "arn:aws:iam::123456789012:role/dns-manager".
Applied as the `eks.amazonaws.com/role-arn` annotation. Accepts a literal ARN
or a reference to an AwsIamRole resource's output.

- references: AwsIamRole (`status.outputs.role_arn`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: AwsIamRole, name: <that resource's name>, fieldPath: status.outputs.role_arn}} -- a bare string does not parse

### spec.workloadIdentity.aks

`KubernetesWorkloadIdentityAks`

Azure AD Workload Identity: annotate the ServiceAccount with an Entra application
(or user-assigned managed identity) client ID.

### spec.workloadIdentity.aks.clientId

`string | valueFrom` · required

Client ID (GUID) of the user-assigned managed identity or Entra application.
Applied as the `azure.workload.identity/client-id` annotation. Accepts a literal
GUID or a reference to an AzureUserAssignedIdentity resource's output.

- references: AzureUserAssignedIdentity (`status.outputs.client_id`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: AzureUserAssignedIdentity, name: <that resource's name>, fieldPath: status.outputs.client_id}} -- a bare string does not parse

### spec.workloadIdentity.aks.tenantId

`string` · optional (explicit presence)

Entra tenant ID (GUID). Optional: only needed for cross-tenant scenarios; when
omitted the azure-workload-identity webhook uses its default tenant. Applied as
the `azure.workload.identity/tenant-id` annotation when set. A secret store that
signs in as this ServiceAccount then leaves its own tenant empty: external-secrets
refuses a tenant named on both the store and the ServiceAccount.

- rule: {"string":{"uuid":true}}

### spec.serviceAccount

`KubernetesPerconaMongoOperatorServiceAccount`

The operator's ServiceAccount.

### spec.serviceAccount.create

`bool` · optional (explicit presence)

Create the ServiceAccount. Default TRUE. With false, a ServiceAccount
named as the `service_account_name` output must already exist in the
installation namespace (a KubernetesServiceAccount, which can carry
its own workload identity), or the operator pod is never created.

- default: `true`

### spec.serviceAccount.annotations

`map<string, string>`

Annotations on the created ServiceAccount. `workload_identity` adds
its cloud's annotation beside these.

### spec.rbac

`KubernetesPerconaMongoOperatorRbac`

The operator's RBAC.

### spec.rbac.create

`bool` · optional (explicit presence)

Create the Role (or ClusterRole, see `watch`) and its binding that the
operator needs. Default TRUE. With false, the operator's
ServiceAccount must be granted the chart's rules some other way, or
every reconcile fails with forbidden errors.

- default: `true`

### spec.annotations

`map<string, string>`

Annotations on the operator Deployment.

### spec.labels

`map<string, string>`

Labels on the operator Deployment, beside the chart's own.

### spec.podAnnotations

`map<string, string>`

Annotations on the operator pod.

### spec.podLabels

`map<string, string>`

Labels on the operator pod, beside the chart's own (the chart's
selector labels always win).

### spec.podSecurityContext

`KubernetesCoreV1ApiPodSecurityContext`

Pod-level security context for the operator pod, in Kubernetes' own
shape. Empty = the chart's (none).

### spec.podSecurityContext.seLinuxOptions

`KubernetesCoreV1ApiSELinuxOptions`

The SELinux context to be applied to all containers. If unspecified, the
container runtime will allocate a random SELinux context for each
container.  May also be set in SecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence for that container. Note that this field
cannot be set when spec.os.name is windows.

### spec.podSecurityContext.seLinuxOptions.user

`string`

`user` is a SELinux user label that applies to the container.

### spec.podSecurityContext.seLinuxOptions.role

`string`

`role` is a SELinux role label that applies to the container.

### spec.podSecurityContext.seLinuxOptions.type

`string`

`type` is a SELinux type label that applies to the container.

### spec.podSecurityContext.seLinuxOptions.level

`string`

`level` is SELinux level label that applies to the container.

### spec.podSecurityContext.windowsOptions

`KubernetesCoreV1ApiWindowsSecurityContextOptions`

The Windows specific settings applied to all containers. If unspecified,
the options within a container's SecurityContext will be used. If set in
both SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is linux.

### spec.podSecurityContext.windowsOptions.gmsaCredentialSpecName

`string` · optional (explicit presence)

`gmsaCredentialSpecName` is the name of the GMSA credential spec to use.

### spec.podSecurityContext.windowsOptions.gmsaCredentialSpec

`string` · optional (explicit presence)

`gmsaCredentialSpec` is where the GMSA admission webhook
(https://github.com/kubernetes-sigs/windows-gmsa) inlines the contents of
the GMSA credential spec named by the GMSACredentialSpecName field.

### spec.podSecurityContext.windowsOptions.runAsUserName

`string` · optional (explicit presence)

The UserName in Windows to run the entrypoint of the container process.
Defaults to the user specified in image metadata if unspecified. May also
be set in PodSecurityContext. If set in both SecurityContext and
PodSecurityContext, the value specified in SecurityContext takes
precedence.

### spec.podSecurityContext.windowsOptions.hostProcess

`bool` · optional (explicit presence)

`hostProcess` determines if a container should be run as a 'Host Process'
container. All of a Pod's containers must have the same effective
HostProcess value (it is not allowed to have a mix of HostProcess
containers and non-HostProcess containers). In addition, if HostProcess is
true then HostNetwork must also be set to true.

### spec.podSecurityContext.runAsUser

`int64` · optional (explicit presence)

The UID to run the entrypoint of the container process. Defaults to user
specified in image metadata if unspecified. May also be set in
SecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence for that container.
Note that this field cannot be set when spec.os.name is windows.

### spec.podSecurityContext.runAsGroup

`int64` · optional (explicit presence)

The GID to run the entrypoint of the container process. Uses runtime
default if unset. May also be set in SecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence for that container. Note that this field
cannot be set when spec.os.name is windows.

### spec.podSecurityContext.runAsNonRoot

`bool` · optional (explicit presence)

Indicates that the container must run as a non-root user. If true, the
Kubelet will validate the image at runtime to ensure that it does not run
as UID 0 (root) and fail to start the container if it does. If unset or
false, no such validation will be performed. May also be set in
SecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence.

### spec.podSecurityContext.supplementalGroups

`[]int64`

A list of groups applied to the first process run in each container, in
addition to the container's primary GID and fsGroup (if specified).  If the
SupplementalGroupsPolicy feature is enabled, the supplementalGroupsPolicy
field determines whether these are in addition to or instead of any group
memberships defined in the container image. If unspecified, no additional
groups are added, though group memberships defined in the container image
may still be used, depending on the supplementalGroupsPolicy field. Note
that this field cannot be set when spec.os.name is windows.

### spec.podSecurityContext.supplementalGroupsPolicy

`string` · optional (explicit presence)

Defines how supplemental groups of the first container processes are
calculated. Valid values are "Merge" and "Strict". If not specified,
"Merge" is used. (Alpha) Using the field requires the
SupplementalGroupsPolicy feature gate to be enabled and the container
runtime must implement support for this feature. Note that this field
cannot be set when spec.os.name is windows.

- rule: {"string":{"in":["Merge","Strict"]}}

### spec.podSecurityContext.fsGroup

`int64` · optional (explicit presence)

A special supplemental group that applies to all containers in a pod. Some
volume types allow the Kubelet to change the ownership of that volume to be
owned by the pod:

1. The owning GID will be the FSGroup 2. The setgid bit is set (new files
created in the volume will be owned by FSGroup) 3. The permission bits are
OR'd with rw-rw----.

If unset, the Kubelet will not modify the ownership and permissions of any
volume. Note that this field cannot be set when spec.os.name is windows.

### spec.podSecurityContext.sysctls

`[]KubernetesCoreV1ApiSysctl`

`sysctls` hold a list of namespaced sysctls used for the pod. Pods with
unsupported sysctls (by the container runtime) might fail to launch. Note
that this field cannot be set when spec.os.name is windows.

### spec.podSecurityContext.sysctls[].name

`string` · required

`name` of a property to set.

- rule: {"string":{"minLen":"1"}}

### spec.podSecurityContext.sysctls[].value

`string` · required

`value` of a property to set.

- rule: {"string":{"minLen":"1"}}

### spec.podSecurityContext.fsGroupChangePolicy

`string` · optional (explicit presence)

fsGroupChangePolicy defines behavior of changing ownership and permission
of the volume before being exposed inside Pod. This field will only apply
to volume types which support fsGroup based ownership(and permissions). It
will have no effect on ephemeral volume types such as: secret, configmaps
and emptydir. Valid values are "OnRootMismatch" and "Always". If not
specified, "Always" is used. Note that this field cannot be set when
spec.os.name is windows.

- rule: {"string":{"in":["OnRootMismatch","Always"]}}

### spec.podSecurityContext.seccompProfile

`KubernetesCoreV1ApiSeccompProfile`

The seccomp options to use by the containers in this pod. Note that this
field cannot be set when spec.os.name is windows.

- rule: localhostProfile is required when type is Localhost, and must be unset for any other type

### spec.podSecurityContext.seccompProfile.type

`string`

type indicates which kind of seccomp profile will be applied. Valid options
are:

Localhost - a profile defined in a file on the node should be used.
RuntimeDefault - the container runtime default profile should be used.
Unconfined - no profile should be applied.

- rule: {"string":{"in":["Unconfined","RuntimeDefault","Localhost"]}}

### spec.podSecurityContext.seccompProfile.localhostProfile

`string` · optional (explicit presence)

localhostProfile indicates a profile defined in a file on the node should
be used. The profile must be preconfigured on the node to work. Must be a
descending path, relative to the kubelet's configured seccomp profile
location. Must be set if type is "Localhost". Must NOT be set for any other
type.

### spec.podSecurityContext.appArmorProfile

`KubernetesCoreV1ApiAppArmorProfile`

appArmorProfile is the AppArmor options to use by the containers in this
pod. Note that this field cannot be set when spec.os.name is windows.

### spec.podSecurityContext.appArmorProfile.type

`string`

type indicates which kind of AppArmor profile will be applied. Valid
options are: Localhost - a profile pre-loaded on the node. RuntimeDefault -
the container runtime's default profile. Unconfined - no AppArmor
enforcement.

- rule: {"string":{"in":["Unconfined","RuntimeDefault","Localhost"]}}

### spec.podSecurityContext.appArmorProfile.localhostProfile

`string` · optional (explicit presence)

localhostProfile indicates a profile loaded on the node that should be
used. The profile must be preconfigured on the node to work. Must match the
loaded name of the profile. Must be set if and only if type is "Localhost".

### spec.podSecurityContext.seLinuxChangePolicy

`string` · optional (explicit presence)

seLinuxChangePolicy defines how the container's SELinux label is applied to
all volumes used by the Pod. It has no effect on nodes that do not support
SELinux or to volumes does not support SELinux. Valid values are
"MountOption" and "Recursive".

"Recursive" means relabeling of all files on all Pod volumes by the
container runtime. This may be slow for large volumes, but allows mixing
privileged and unprivileged Pods sharing the same volume on the same node.

"MountOption" mounts all eligible Pod volumes with `-o context` mount
option. This requires all Pods that share the same volume to use the same
SELinux label. It is not possible to share the same volume among privileged
and unprivileged Pods. Eligible volumes are in-tree FibreChannel and iSCSI
volumes, and all CSI volumes whose CSI driver announces SELinux support by
setting spec.seLinuxMount: true in their CSIDriver instance. Other volumes
are always re-labelled recursively.

If not specified, "MountOption" is used.

This field affects only Pods that have SELinux label set, either in
PodSecurityContext or in SecurityContext of all containers.

All Pods that use the same volume should use the same seLinuxChangePolicy,
otherwise some pods can get stuck in ContainerCreating state. Note that
this field cannot be set when spec.os.name is windows.

Requires the SELinuxChangePolicy feature gate on the cluster; a cluster
without it drops this field from the pod.

- rule: {"string":{"in":["Recursive","MountOption"]}}

### spec.securityContext

`KubernetesCoreV1ApiSecurityContext`

Security context for the operator container, in Kubernetes' own
shape. Empty = the chart's (none).

### spec.securityContext.capabilities

`KubernetesCoreV1ApiCapabilities`

The capabilities to add/drop when running containers. Defaults to the
default set of capabilities granted by the container runtime. Note that
this field cannot be set when spec.os.name is windows.

### spec.securityContext.capabilities.add

`[]string`

Added capabilities.

### spec.securityContext.capabilities.drop

`[]string`

Removed capabilities.

### spec.securityContext.privileged

`bool` · optional (explicit presence)

Run container in privileged mode. Processes in privileged containers are
essentially equivalent to root on the host. Defaults to false. Note that
this field cannot be set when spec.os.name is windows.

### spec.securityContext.seLinuxOptions

`KubernetesCoreV1ApiSELinuxOptions`

The SELinux context to be applied to the container. If unspecified, the
container runtime will allocate a random SELinux context for each
container.  May also be set in PodSecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is windows.

### spec.securityContext.seLinuxOptions.user

`string`

`user` is a SELinux user label that applies to the container.

### spec.securityContext.seLinuxOptions.role

`string`

`role` is a SELinux role label that applies to the container.

### spec.securityContext.seLinuxOptions.type

`string`

`type` is a SELinux type label that applies to the container.

### spec.securityContext.seLinuxOptions.level

`string`

`level` is SELinux level label that applies to the container.

### spec.securityContext.windowsOptions

`KubernetesCoreV1ApiWindowsSecurityContextOptions`

The Windows specific settings applied to all containers. If unspecified,
the options from the PodSecurityContext will be used. If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is linux.

### spec.securityContext.windowsOptions.gmsaCredentialSpecName

`string` · optional (explicit presence)

`gmsaCredentialSpecName` is the name of the GMSA credential spec to use.

### spec.securityContext.windowsOptions.gmsaCredentialSpec

`string` · optional (explicit presence)

`gmsaCredentialSpec` is where the GMSA admission webhook
(https://github.com/kubernetes-sigs/windows-gmsa) inlines the contents of
the GMSA credential spec named by the GMSACredentialSpecName field.

### spec.securityContext.windowsOptions.runAsUserName

`string` · optional (explicit presence)

The UserName in Windows to run the entrypoint of the container process.
Defaults to the user specified in image metadata if unspecified. May also
be set in PodSecurityContext. If set in both SecurityContext and
PodSecurityContext, the value specified in SecurityContext takes
precedence.

### spec.securityContext.windowsOptions.hostProcess

`bool` · optional (explicit presence)

`hostProcess` determines if a container should be run as a 'Host Process'
container. All of a Pod's containers must have the same effective
HostProcess value (it is not allowed to have a mix of HostProcess
containers and non-HostProcess containers). In addition, if HostProcess is
true then HostNetwork must also be set to true.

### spec.securityContext.runAsUser

`int64` · optional (explicit presence)

The UID to run the entrypoint of the container process. Defaults to user
specified in image metadata if unspecified. May also be set in
PodSecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence. Note that this
field cannot be set when spec.os.name is windows.

### spec.securityContext.runAsGroup

`int64` · optional (explicit presence)

The GID to run the entrypoint of the container process. Uses runtime
default if unset. May also be set in PodSecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is windows.

### spec.securityContext.runAsNonRoot

`bool` · optional (explicit presence)

Indicates that the container must run as a non-root user. If true, the
Kubelet will validate the image at runtime to ensure that it does not run
as UID 0 (root) and fail to start the container if it does. If unset or
false, no such validation will be performed. May also be set in
PodSecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence.

### spec.securityContext.readOnlyRootFilesystem

`bool` · optional (explicit presence)

Whether this container has a read-only root filesystem. Default is false.
Note that this field cannot be set when spec.os.name is windows.

### spec.securityContext.allowPrivilegeEscalation

`bool` · optional (explicit presence)

`allowPrivilegeEscalation` controls whether a process can gain more
privileges than its parent process. This bool directly controls if the
no_new_privs flag will be set on the container process.
AllowPrivilegeEscalation is true always when the container is: 1) run as
Privileged 2) has CAP_SYS_ADMIN Note that this field cannot be set when
spec.os.name is windows.

### spec.securityContext.procMount

`string` · optional (explicit presence)

procMount denotes the type of proc mount to use for the containers. The
default value is Default which uses the container runtime defaults for
readonly paths and masked paths. Note that this field cannot be set when
spec.os.name is windows.

- rule: {"string":{"in":["Default","Unmasked"]}}

### spec.securityContext.seccompProfile

`KubernetesCoreV1ApiSeccompProfile`

The seccomp options to use by this container. If seccomp options are
provided at both the pod & container level, the container options override
the pod options. Note that this field cannot be set when spec.os.name is
windows.

- rule: localhostProfile is required when type is Localhost, and must be unset for any other type

### spec.securityContext.seccompProfile.type

`string`

type indicates which kind of seccomp profile will be applied. Valid options
are:

Localhost - a profile defined in a file on the node should be used.
RuntimeDefault - the container runtime default profile should be used.
Unconfined - no profile should be applied.

- rule: {"string":{"in":["Unconfined","RuntimeDefault","Localhost"]}}

### spec.securityContext.seccompProfile.localhostProfile

`string` · optional (explicit presence)

localhostProfile indicates a profile defined in a file on the node should
be used. The profile must be preconfigured on the node to work. Must be a
descending path, relative to the kubelet's configured seccomp profile
location. Must be set if type is "Localhost". Must NOT be set for any other
type.

### spec.securityContext.appArmorProfile

`KubernetesCoreV1ApiAppArmorProfile`

appArmorProfile is the AppArmor options to use by this container. If set,
this profile overrides the pod's appArmorProfile. Note that this field
cannot be set when spec.os.name is windows.

### spec.securityContext.appArmorProfile.type

`string`

type indicates which kind of AppArmor profile will be applied. Valid
options are: Localhost - a profile pre-loaded on the node. RuntimeDefault -
the container runtime's default profile. Unconfined - no AppArmor
enforcement.

- rule: {"string":{"in":["Unconfined","RuntimeDefault","Localhost"]}}

### spec.securityContext.appArmorProfile.localhostProfile

`string` · optional (explicit presence)

localhostProfile indicates a profile loaded on the node that should be
used. The profile must be preconfigured on the node to work. Must match the
loaded name of the profile. Must be set if and only if type is "Localhost".

### spec.affinity

`KubernetesCoreV1ApiAffinity`

Scheduling affinity for the operator pod, in Kubernetes' own shape.

### spec.affinity.nodeAffinity

`KubernetesCoreV1ApiNodeAffinity`

Describes node affinity scheduling rules for the pod.

### spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution

`KubernetesCoreV1ApiNodeSelector`

If the affinity requirements specified by this field are not met at
scheduling time, the pod will not be scheduled onto the node. If the
affinity requirements specified by this field cease to be met at some point
during pod execution (e.g. due to an update), the system may or may not try
to eventually evict the pod from its node.

### spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms

`[]KubernetesCoreV1ApiNodeSelectorTerm` · required

Required. A list of node selector terms. The terms are ORed.

- rule: {"repeated":{"minItems":"1"}}

### spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's labels.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's fields.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution

`[]KubernetesCoreV1ApiPreferredSchedulingTerm`

The scheduler will prefer to schedule pods to nodes that satisfy the
affinity expressions specified by this field, but it may choose a node that
violates one or more of the expressions. The node that is most preferred is
the one with the greatest sum of weights, i.e. for each node that meets all
of the scheduling requirements (resource request, requiredDuringScheduling
affinity expressions, etc.), compute a sum by iterating through the
elements of this field and adding "weight" to the sum if the node matches
the corresponding matchExpressions; the node(s) with the highest sum are
the most preferred.

### spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight

`int32` · required · optional (explicit presence)

`weight` associated with matching the corresponding nodeSelectorTerm, in
the range 1-100.

- rule: {"required":true,"int32":{"lte":100,"gte":1}}

### spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference

`KubernetesCoreV1ApiNodeSelectorTerm` · required

A node selector term, associated with the corresponding weight.

- rule: {"required":true}

### spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's labels.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's fields.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.affinity.podAffinity

`KubernetesCoreV1ApiPodAffinity`

Describes pod affinity scheduling rules (e.g. co-locate this pod in the
same node, zone, etc. as some other pod(s)).

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution

`[]KubernetesCoreV1ApiPodAffinityTerm`

If the affinity requirements specified by this field are not met at
scheduling time, the pod will not be scheduled onto the node. If the
affinity requirements specified by this field cease to be met at some point
during pod execution (e.g. due to a pod label update), the system may or
may not try to eventually evict the pod from its node. When there are
multiple elements, the lists of nodes corresponding to each podAffinityTerm
are intersected, i.e. all terms must be satisfied.

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys

`[]string`

`matchLabelKeys` is a set of pod label keys to select which pods will be
taken into consideration. The keys are used to lookup values from the
incoming pod labels, those key-value labels are merged with `labelSelector`
as `key in (value)` to select the group of existing pods which pods will be
taken into consideration for the incoming pod's pod (anti) affinity. Keys
that don't exist in the incoming pod labels will be ignored. The default
value is empty. The same key is forbidden to exist in both matchLabelKeys
and labelSelector. Also, matchLabelKeys cannot be set when labelSelector
isn't set.

### spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys

`[]string`

`mismatchLabelKeys` is a set of pod label keys to select which pods will be
taken into consideration. The keys are used to lookup values from the
incoming pod labels, those key-value labels are merged with `labelSelector`
as `key notin (value)` to select the group of existing pods which pods will
be taken into consideration for the incoming pod's pod (anti) affinity.
Keys that don't exist in the incoming pod labels will be ignored. The
default value is empty. The same key is forbidden to exist in both
mismatchLabelKeys and labelSelector. Also, mismatchLabelKeys cannot be set
when labelSelector isn't set.

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution

`[]KubernetesCoreV1ApiWeightedPodAffinityTerm`

The scheduler will prefer to schedule pods to nodes that satisfy the
affinity expressions specified by this field, but it may choose a node that
violates one or more of the expressions. The node that is most preferred is
the one with the greatest sum of weights, i.e. for each node that meets all
of the scheduling requirements (resource request, requiredDuringScheduling
affinity expressions, etc.), compute a sum by iterating through the
elements of this field and adding "weight" to the sum if the node has pods
which matches the corresponding podAffinityTerm; the node(s) with the
highest sum are the most preferred.

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight

`int32` · required · optional (explicit presence)

weight associated with matching the corresponding podAffinityTerm, in the
range 1-100.

- rule: {"required":true,"int32":{"lte":100,"gte":1}}

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm

`KubernetesCoreV1ApiPodAffinityTerm` · required

Required. A pod affinity term, associated with the corresponding weight.

- rule: {"required":true}

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys

`[]string`

`matchLabelKeys` is a set of pod label keys to select which pods will be
taken into consideration. The keys are used to lookup values from the
incoming pod labels, those key-value labels are merged with `labelSelector`
as `key in (value)` to select the group of existing pods which pods will be
taken into consideration for the incoming pod's pod (anti) affinity. Keys
that don't exist in the incoming pod labels will be ignored. The default
value is empty. The same key is forbidden to exist in both matchLabelKeys
and labelSelector. Also, matchLabelKeys cannot be set when labelSelector
isn't set.

### spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys

`[]string`

`mismatchLabelKeys` is a set of pod label keys to select which pods will be
taken into consideration. The keys are used to lookup values from the
incoming pod labels, those key-value labels are merged with `labelSelector`
as `key notin (value)` to select the group of existing pods which pods will
be taken into consideration for the incoming pod's pod (anti) affinity.
Keys that don't exist in the incoming pod labels will be ignored. The
default value is empty. The same key is forbidden to exist in both
mismatchLabelKeys and labelSelector. Also, mismatchLabelKeys cannot be set
when labelSelector isn't set.

### spec.affinity.podAntiAffinity

`KubernetesCoreV1ApiPodAntiAffinity`

Describes pod anti-affinity scheduling rules (e.g. avoid putting this pod
in the same node, zone, etc. as some other pod(s)).

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution

`[]KubernetesCoreV1ApiPodAffinityTerm`

If the anti-affinity requirements specified by this field are not met at
scheduling time, the pod will not be scheduled onto the node. If the
anti-affinity requirements specified by this field cease to be met at some
point during pod execution (e.g. due to a pod label update), the system may
or may not try to eventually evict the pod from its node. When there are
multiple elements, the lists of nodes corresponding to each podAffinityTerm
are intersected, i.e. all terms must be satisfied.

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys

`[]string`

`matchLabelKeys` is a set of pod label keys to select which pods will be
taken into consideration. The keys are used to lookup values from the
incoming pod labels, those key-value labels are merged with `labelSelector`
as `key in (value)` to select the group of existing pods which pods will be
taken into consideration for the incoming pod's pod (anti) affinity. Keys
that don't exist in the incoming pod labels will be ignored. The default
value is empty. The same key is forbidden to exist in both matchLabelKeys
and labelSelector. Also, matchLabelKeys cannot be set when labelSelector
isn't set.

### spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys

`[]string`

`mismatchLabelKeys` is a set of pod label keys to select which pods will be
taken into consideration. The keys are used to lookup values from the
incoming pod labels, those key-value labels are merged with `labelSelector`
as `key notin (value)` to select the group of existing pods which pods will
be taken into consideration for the incoming pod's pod (anti) affinity.
Keys that don't exist in the incoming pod labels will be ignored. The
default value is empty. The same key is forbidden to exist in both
mismatchLabelKeys and labelSelector. Also, mismatchLabelKeys cannot be set
when labelSelector isn't set.

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution

`[]KubernetesCoreV1ApiWeightedPodAffinityTerm`

The scheduler will prefer to schedule pods to nodes that satisfy the
anti-affinity expressions specified by this field, but it may choose a node
that violates one or more of the expressions. The node that is most
preferred is the one with the greatest sum of weights, i.e. for each node
that meets all of the scheduling requirements (resource request,
requiredDuringScheduling anti-affinity expressions, etc.), compute a sum by
iterating through the elements of this field and subtracting "weight" from
the sum if the node has pods which matches the corresponding
podAffinityTerm; the node(s) with the highest sum are the most preferred.

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight

`int32` · required · optional (explicit presence)

weight associated with matching the corresponding podAffinityTerm, in the
range 1-100.

- rule: {"required":true,"int32":{"lte":100,"gte":1}}

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm

`KubernetesCoreV1ApiPodAffinityTerm` · required

Required. A pod affinity term, associated with the corresponding weight.

- rule: {"required":true}

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys

`[]string`

`matchLabelKeys` is a set of pod label keys to select which pods will be
taken into consideration. The keys are used to lookup values from the
incoming pod labels, those key-value labels are merged with `labelSelector`
as `key in (value)` to select the group of existing pods which pods will be
taken into consideration for the incoming pod's pod (anti) affinity. Keys
that don't exist in the incoming pod labels will be ignored. The default
value is empty. The same key is forbidden to exist in both matchLabelKeys
and labelSelector. Also, matchLabelKeys cannot be set when labelSelector
isn't set.

### spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys

`[]string`

`mismatchLabelKeys` is a set of pod label keys to select which pods will be
taken into consideration. The keys are used to lookup values from the
incoming pod labels, those key-value labels are merged with `labelSelector`
as `key notin (value)` to select the group of existing pods which pods will
be taken into consideration for the incoming pod's pod (anti) affinity.
Keys that don't exist in the incoming pod labels will be ignored. The
default value is empty. The same key is forbidden to exist in both
mismatchLabelKeys and labelSelector. Also, mismatchLabelKeys cannot be set
when labelSelector isn't set.

### spec.hostAliases

`[]KubernetesCoreV1ApiHostAlias`

Extra /etc/hosts entries for the operator pod, in Kubernetes' own
shape. Use them when cluster DNS does not resolve a private
S3-compatible endpoint: the operator itself contacts backup storage
(to verify and delete backups), and a name it cannot resolve leaves
backup deletion stuck.

- rule: {"repeated":{"maxItems":"32"}}

### spec.hostAliases[].ip

`string` · required

`ip` address of the host file entry.

- rule: {"string":{"minLen":"1","ip":true}}

### spec.hostAliases[].hostnames

`[]string`

`hostnames` for the above IP address.

### spec.livenessProbe

`KubernetesPerconaMongoOperatorProbe`

Timing of the operator's liveness probe. The probe itself (HTTP GET
/healthz on the container's `health` port) is the operator binary's
own endpoint and is not configurable; these fields tune only how
often and how patiently it is checked.

### spec.livenessProbe.initialDelaySeconds

`int32` · optional (explicit presence)

Seconds after the container starts before the first probe.
Kubernetes default: 0.

- rule: {"int32":{"gte":0}}

### spec.livenessProbe.periodSeconds

`int32` · optional (explicit presence)

Seconds between probes. Kubernetes default: 10.

- rule: {"int32":{"gte":1}}

### spec.livenessProbe.timeoutSeconds

`int32` · optional (explicit presence)

Seconds before a probe times out. Kubernetes default: 1.

- rule: {"int32":{"gte":1}}

### spec.livenessProbe.successThreshold

`int32` · optional (explicit presence)

Consecutive successes for the probe to pass after a failure.
Kubernetes default: 1; it must be 1 for a liveness probe.

- rule: {"int32":{"gte":1}}

### spec.livenessProbe.failureThreshold

`int32` · optional (explicit presence)

Consecutive failures before the probe fails. Chart default: 3.

- rule: {"int32":{"gte":1}}

### spec.livenessProbe.terminationGracePeriodSeconds

`int64` · optional (explicit presence)

Seconds the pod gets to stop after a failed liveness probe before it
is killed. Kubernetes default: the pod's grace period.

- rule: {"int64":{"gte":"1"}}

### spec.readinessProbe

`KubernetesPerconaMongoOperatorProbe`

Timing of the operator's readiness probe (HTTP GET /readyz on the
`health` port, fixed by the operator binary).

### spec.readinessProbe.initialDelaySeconds

`int32` · optional (explicit presence)

Seconds after the container starts before the first probe.
Kubernetes default: 0.

- rule: {"int32":{"gte":0}}

### spec.readinessProbe.periodSeconds

`int32` · optional (explicit presence)

Seconds between probes. Kubernetes default: 10.

- rule: {"int32":{"gte":1}}

### spec.readinessProbe.timeoutSeconds

`int32` · optional (explicit presence)

Seconds before a probe times out. Kubernetes default: 1.

- rule: {"int32":{"gte":1}}

### spec.readinessProbe.successThreshold

`int32` · optional (explicit presence)

Consecutive successes for the probe to pass after a failure.
Kubernetes default: 1; it must be 1 for a liveness probe.

- rule: {"int32":{"gte":1}}

### spec.readinessProbe.failureThreshold

`int32` · optional (explicit presence)

Consecutive failures before the probe fails. Chart default: 3.

- rule: {"int32":{"gte":1}}

### spec.readinessProbe.terminationGracePeriodSeconds

`int64` · optional (explicit presence)

Seconds the pod gets to stop after a failed liveness probe before it
is killed. Kubernetes default: the pod's grace period.

- rule: {"int64":{"gte":"1"}}

### spec.env

`KubernetesPerconaMongoOperatorEnv`

Operator reconcile timing.

### spec.env.resyncPeriod

`string`

How often the operator re-lists every watched resource.

- rule: resync_period must be a Go duration such as 5s or 1m30s

### spec.env.reconcileInterval

`string`

How often a PerconaServerMongoDB is reconciled without a change.

- rule: reconcile_interval must be a Go duration such as 5s or 1m30s

### spec.env.backupReconcileInterval

`string`

How often a running PerconaServerMongoDBBackup is reconciled.

- rule: backup_reconcile_interval must be a Go duration such as 5s or 1m30s

### spec.env.restoreReconcileInterval

`string`

How often a running PerconaServerMongoDBRestore is reconciled.

- rule: restore_reconcile_interval must be a Go duration such as 5s or 1m30s

### spec.certManagerNamespace

`string` · optional (explicit presence)

Namespace where cert-manager runs, for an operator that watches only
its own namespace or a namespace list (the operator issues database
TLS certificates through cert-manager when it is installed). Chart
default: "cert-manager". Not used by a cluster-wide operator, which
finds cert-manager itself, so it is refused beside
`watch.cluster_wide`.

- rule: {"string":{"maxLen":"63"}}

### spec.podDisruptionBudget

`KubernetesPerconaMongoOperatorPodDisruptionBudget`

A PodDisruptionBudget for the operator. Omitted = none (the chart
default).

- rule: set min_available or max_unavailable, not both — a PodDisruptionBudget takes one

### spec.podDisruptionBudget.enabled

`bool`

Create the budget.

### spec.podDisruptionBudget.minAvailable

`string`

Pods that must stay available: a count ("1") or a percentage
("50%").

- rule: min_available is a pod count such as 1 or a percentage such as 50%

### spec.podDisruptionBudget.maxUnavailable

`string`

Pods that may be unavailable: a count ("1") or a percentage ("50%").

- rule: max_unavailable is a pod count such as 1 or a percentage such as 50%

### spec.revisionHistoryLimit

`int32` · optional (explicit presence)

How many old ReplicaSets the operator Deployment keeps for rollback.
Kubernetes default: 10.

- rule: {"int32":{"gte":0}}

### spec.helmValues

`string`

Escape hatch: additional chart values as a YAML document, merged
LAST over everything the typed fields render (Helm `-f` semantics,
identical on both engines). For chart values a future chart adds
before this kind models them — never the substitute for a typed
field. Do not put secrets here.

## Validation Rules

- `spec.cert_manager_namespace_not_cluster_wide`: cert_manager_namespace has no effect on a cluster-wide operator (watch.cluster_wide), which finds cert-manager itself — remove it
- `spec.workload_identity_needs_created_service_account`: workload_identity is written onto the ServiceAccount the chart creates, and service_account.create is false — keep the chart's ServiceAccount, or bind the identity on a KubernetesServiceAccount named as this resource's service_account_name output

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesPerconaMongoOperator, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | Namespace the operator runs in. |
| `status.outputs.release_name` | `string` | Helm release name of the operator (`metadata.name`). |
| `status.outputs.service_account_name` | `string` | Name of the operator's ServiceAccount, in `namespace`: the subject a cloud identity binding names for keyless backup storage access (the operator reads and deletes backups itself). The chart's fullname: the release name when it already contains "psmdb-operator", otherwise "<release name>-psmdb-operator", cut to 63 characters. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.watch.namespaces` | KubernetesNamespace | `spec.name` |
| `spec.imagePullSecrets[].name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.workloadIdentity.gke.serviceAccountEmail` | GcpServiceAccount | `status.outputs.email` |
| `spec.workloadIdentity.eks.roleArn` | AwsIamRole | `status.outputs.role_arn` |
| `spec.workloadIdentity.aks.clientId` | AzureUserAssignedIdentity | `status.outputs.client_id` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| GcpGkeWorkloadIdentityBinding | `spec.ksaNamespace` | `status.outputs.namespace` |
| GcpGkeWorkloadIdentityBinding | `spec.ksaName` | `status.outputs.service_account_name` |

## See Also

- [Overview](../README.md)
