# KubernetesMongodbClusterSync

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

KubernetesMongodbClusterSyncSpec copies a live MongoDB into a Percona
Server for MongoDB cluster and keeps it in sync: the psmdb.percona.com/v1
PerconaServerMongoDBClusterSync custom resource, field for field. The
operator runs Percona ClusterSync for MongoDB (PCSM) against the target.

The resource existing is what runs the sync. The operator creates the
`clustersync-<name>` user on the target, starts PCSM, and copies the
source's data, then follows its changes. Set `mode: paused` to hold it (for
example during a cutover window) and `mode: finalized` to build the indexes
and end it; finalizing is one-way. Deleting the resource stops the sync and
releases the target: the data copied so far stays on the target (without
the indexes only finalizing builds), the source is untouched, the
`clustersync-<name>` user stays on the target, and creating it again starts
a fresh copy.

A sync starts or resumes only while no backup or restore runs on the
target, and backups wait while a sync holds the target. PCSM's TLS to the
target, its probes and its default spreading need the target at crVersion
1.24.0.

## Example

```yaml
# Full-surface manifest for the offline module proofs: a two-instance sync
# (active and standby, with its disruption budget) from a MongoDB outside the
# catalog, excluding two namespaces, with PCSM's logging, pod placement,
# hardened contexts, probes and an extra PCSM setting through env.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodbClusterSync
metadata:
  name: test-sync
spec:
  namespace:
    value: test-mongodb-ns
  clusterName:
    value: test-mongodb
  source:
    uri:
      value: mongodb://legacy-mongo-0.legacy.example.com:27017,legacy-mongo-1.legacy.example.com:27017/?replicaSet=rs0
    credentialsSecret:
      value: legacy-mongo-sync-user
  mode: running
  size: 2
  podDisruptionBudget:
    maxUnavailable: "1"
  excludeNamespaces:
    - admin.system
    - analytics.scratch
  pcsmConfig:
    logLevel: info
    logJSON: true
  imagePullPolicy: IfNotPresent
  resources:
    requests:
      cpu: 500m
      memory: 1Gi
    limits:
      cpu: "2"
      memory: 4Gi
  affinity:
    antiAffinityTopologyKey: kubernetes.io/hostname
  nodeSelector:
    workload: migration
  tolerations:
    - key: dedicated
      operator: Equal
      value: migration
      effect: NoSchedule
  podSecurityContext:
    runAsNonRoot: true
  containerSecurityContext:
    allowPrivilegeEscalation: false
  livenessProbe:
    periodSeconds: 30
  env:
    - name: PCSM_CLONE_NUM_PARALLEL_COLLECTIONS
      value: "4"
  labels:
    team: platform
```

## Essential Settings

The settings most deployments decide. Every other setting is listed under Spec Fields, typed and validated the same way.

| Path | Type | Default | What it is |
|---|---|---|---|
| `spec.clusterName` | `string \| valueFrom` |  | The target cluster the data is copied into. |
| `spec.source` | `KubernetesPerconaMongodbApiClusterSyncSource` |  | The MongoDB to copy from. |
| `spec.source.uri` | `string \| valueFrom` |  | The source's connection string, without credentials (`mongodb://host1:27017,host2:27017/?replicaSet=rs0`). |
| `spec.source.credentialsSecret` | `string \| valueFrom` |  | A Secret in the sync's namespace holding the source user's `username` and `password`. |
| `spec.mode` | `string` |  | `running` (the default: copy and follow changes), `paused` (hold, for a cutover window) or `finalized` (build the indexes and end the sync; one-way). |

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`), KubernetesMongodb (`status.outputs.namespace`) |
| `spec.clusterName` | `string \| valueFrom` | yes |  | KubernetesMongodb (`status.outputs.cluster_name`) |
| `spec.image` | `string` |  | `percona/percona-clustersync-mongodb:1.1.1` |  |
| `spec.size` | `int32` |  |  |  |
| `spec.imagePullPolicy` | `string` |  |  |  |
| `spec.imagePullSecrets` | `[]KubernetesCoreV1ApiLocalObjectReference` |  |  |  |
| `spec.imagePullSecrets[].name` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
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
| `spec.affinity` | `KubernetesPerconaMongodbApiPodAffinity` |  |  |  |
| `spec.affinity.antiAffinityTopologyKey` | `string` |  |  |  |
| `spec.affinity.advanced` | `KubernetesCoreV1ApiAffinity` |  |  |  |
| `spec.affinity.advanced.nodeAffinity` | `KubernetesCoreV1ApiNodeAffinity` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution` | `KubernetesCoreV1ApiNodeSelector` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms` | `[]KubernetesCoreV1ApiNodeSelectorTerm` | yes |  |  |
| `spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].operator` | `string` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].operator` | `string` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiPreferredSchedulingTerm` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight` | `int32` | yes |  |  |
| `spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference` | `KubernetesCoreV1ApiNodeSelectorTerm` | yes |  |  |
| `spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].operator` | `string` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].operator` | `string` |  |  |  |
| `spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAffinity` | `KubernetesCoreV1ApiPodAffinity` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiPodAffinityTerm` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey` | `string` | yes |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiWeightedPodAffinityTerm` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight` | `int32` | yes |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm` | `KubernetesCoreV1ApiPodAffinityTerm` | yes |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey` | `string` | yes |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity` | `KubernetesCoreV1ApiPodAntiAffinity` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiPodAffinityTerm` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey` | `string` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiWeightedPodAffinityTerm` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight` | `int32` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm` | `KubernetesCoreV1ApiPodAffinityTerm` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey` | `string` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys` | `[]string` |  |  |  |
| `spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.annotations` | `map<string, string>` |  |  |  |
| `spec.labels` | `map<string, string>` |  |  |  |
| `spec.runtimeClassName` | `string` |  |  |  |
| `spec.containerSecurityContext` | `KubernetesCoreV1ApiSecurityContext` |  |  |  |
| `spec.containerSecurityContext.capabilities` | `KubernetesCoreV1ApiCapabilities` |  |  |  |
| `spec.containerSecurityContext.capabilities.add` | `[]string` |  |  |  |
| `spec.containerSecurityContext.capabilities.drop` | `[]string` |  |  |  |
| `spec.containerSecurityContext.privileged` | `bool` |  |  |  |
| `spec.containerSecurityContext.seLinuxOptions` | `KubernetesCoreV1ApiSELinuxOptions` |  |  |  |
| `spec.containerSecurityContext.seLinuxOptions.user` | `string` |  |  |  |
| `spec.containerSecurityContext.seLinuxOptions.role` | `string` |  |  |  |
| `spec.containerSecurityContext.seLinuxOptions.type` | `string` |  |  |  |
| `spec.containerSecurityContext.seLinuxOptions.level` | `string` |  |  |  |
| `spec.containerSecurityContext.windowsOptions` | `KubernetesCoreV1ApiWindowsSecurityContextOptions` |  |  |  |
| `spec.containerSecurityContext.windowsOptions.gmsaCredentialSpecName` | `string` |  |  |  |
| `spec.containerSecurityContext.windowsOptions.gmsaCredentialSpec` | `string` |  |  |  |
| `spec.containerSecurityContext.windowsOptions.runAsUserName` | `string` |  |  |  |
| `spec.containerSecurityContext.windowsOptions.hostProcess` | `bool` |  |  |  |
| `spec.containerSecurityContext.runAsUser` | `int64` |  |  |  |
| `spec.containerSecurityContext.runAsGroup` | `int64` |  |  |  |
| `spec.containerSecurityContext.runAsNonRoot` | `bool` |  |  |  |
| `spec.containerSecurityContext.readOnlyRootFilesystem` | `bool` |  |  |  |
| `spec.containerSecurityContext.allowPrivilegeEscalation` | `bool` |  |  |  |
| `spec.containerSecurityContext.procMount` | `string` |  |  |  |
| `spec.containerSecurityContext.seccompProfile` | `KubernetesCoreV1ApiSeccompProfile` |  |  |  |
| `spec.containerSecurityContext.seccompProfile.type` | `string` |  |  |  |
| `spec.containerSecurityContext.seccompProfile.localhostProfile` | `string` |  |  |  |
| `spec.containerSecurityContext.appArmorProfile` | `KubernetesCoreV1ApiAppArmorProfile` |  |  |  |
| `spec.containerSecurityContext.appArmorProfile.type` | `string` |  |  |  |
| `spec.containerSecurityContext.appArmorProfile.localhostProfile` | `string` |  |  |  |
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
| `spec.livenessProbe` | `KubernetesCoreV1ApiProbe` |  |  |  |
| `spec.livenessProbe.exec` | `KubernetesCoreV1ApiExecAction` |  |  |  |
| `spec.livenessProbe.exec.command` | `[]string` |  |  |  |
| `spec.livenessProbe.httpGet` | `KubernetesCoreV1ApiHTTPGetAction` |  |  |  |
| `spec.livenessProbe.httpGet.path` | `string` |  |  |  |
| `spec.livenessProbe.httpGet.port` | `string` | yes |  |  |
| `spec.livenessProbe.httpGet.host` | `string` |  |  |  |
| `spec.livenessProbe.httpGet.scheme` | `string` |  |  |  |
| `spec.livenessProbe.httpGet.httpHeaders` | `[]KubernetesCoreV1ApiHTTPHeader` |  |  |  |
| `spec.livenessProbe.httpGet.httpHeaders[].name` | `string` | yes |  |  |
| `spec.livenessProbe.httpGet.httpHeaders[].value` | `string` | yes |  |  |
| `spec.livenessProbe.httpGet.protocol` | `string` |  |  |  |
| `spec.livenessProbe.tcpSocket` | `KubernetesCoreV1ApiTCPSocketAction` |  |  |  |
| `spec.livenessProbe.tcpSocket.port` | `string` | yes |  |  |
| `spec.livenessProbe.tcpSocket.host` | `string` |  |  |  |
| `spec.livenessProbe.grpc` | `KubernetesCoreV1ApiGRPCAction` |  |  |  |
| `spec.livenessProbe.grpc.port` | `int32` | yes |  |  |
| `spec.livenessProbe.grpc.service` | `string` |  |  |  |
| `spec.livenessProbe.grpc.mode` | `string` |  |  |  |
| `spec.livenessProbe.initialDelaySeconds` | `int32` |  |  |  |
| `spec.livenessProbe.timeoutSeconds` | `int32` |  |  |  |
| `spec.livenessProbe.periodSeconds` | `int32` |  |  |  |
| `spec.livenessProbe.successThreshold` | `int32` |  |  |  |
| `spec.livenessProbe.failureThreshold` | `int32` |  |  |  |
| `spec.livenessProbe.terminationGracePeriodSeconds` | `int64` |  |  |  |
| `spec.readinessProbe` | `KubernetesCoreV1ApiProbe` |  |  |  |
| `spec.readinessProbe.exec` | `KubernetesCoreV1ApiExecAction` |  |  |  |
| `spec.readinessProbe.exec.command` | `[]string` |  |  |  |
| `spec.readinessProbe.httpGet` | `KubernetesCoreV1ApiHTTPGetAction` |  |  |  |
| `spec.readinessProbe.httpGet.path` | `string` |  |  |  |
| `spec.readinessProbe.httpGet.port` | `string` | yes |  |  |
| `spec.readinessProbe.httpGet.host` | `string` |  |  |  |
| `spec.readinessProbe.httpGet.scheme` | `string` |  |  |  |
| `spec.readinessProbe.httpGet.httpHeaders` | `[]KubernetesCoreV1ApiHTTPHeader` |  |  |  |
| `spec.readinessProbe.httpGet.httpHeaders[].name` | `string` | yes |  |  |
| `spec.readinessProbe.httpGet.httpHeaders[].value` | `string` | yes |  |  |
| `spec.readinessProbe.httpGet.protocol` | `string` |  |  |  |
| `spec.readinessProbe.tcpSocket` | `KubernetesCoreV1ApiTCPSocketAction` |  |  |  |
| `spec.readinessProbe.tcpSocket.port` | `string` | yes |  |  |
| `spec.readinessProbe.tcpSocket.host` | `string` |  |  |  |
| `spec.readinessProbe.grpc` | `KubernetesCoreV1ApiGRPCAction` |  |  |  |
| `spec.readinessProbe.grpc.port` | `int32` | yes |  |  |
| `spec.readinessProbe.grpc.service` | `string` |  |  |  |
| `spec.readinessProbe.grpc.mode` | `string` |  |  |  |
| `spec.readinessProbe.initialDelaySeconds` | `int32` |  |  |  |
| `spec.readinessProbe.timeoutSeconds` | `int32` |  |  |  |
| `spec.readinessProbe.periodSeconds` | `int32` |  |  |  |
| `spec.readinessProbe.successThreshold` | `int32` |  |  |  |
| `spec.readinessProbe.failureThreshold` | `int32` |  |  |  |
| `spec.readinessProbe.terminationGracePeriodSeconds` | `int64` |  |  |  |
| `spec.podDisruptionBudget` | `KubernetesPerconaMongodbApiPodDisruptionBudgetSpec` |  |  |  |
| `spec.podDisruptionBudget.minAvailable` | `string` |  |  |  |
| `spec.podDisruptionBudget.maxUnavailable` | `string` |  |  |  |
| `spec.source` | `KubernetesPerconaMongodbApiClusterSyncSource` | yes |  |  |
| `spec.source.uri` | `string \| valueFrom` | yes |  | KubernetesMongodb (`status.outputs.connection_uri`) |
| `spec.source.credentialsSecret` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.excludeNamespaces` | `[]string` |  |  |  |
| `spec.mode` | `string` |  |  |  |
| `spec.pcsmConfig` | `KubernetesPerconaMongodbApiClusterSyncPCSMConfig` |  |  |  |
| `spec.pcsmConfig.logLevel` | `string` |  |  |  |
| `spec.pcsmConfig.logJSON` | `bool` |  |  |  |
| `spec.env` | `[]KubernetesCoreV1ApiEnvVar` |  |  |  |
| `spec.env[].name` | `string` | yes |  |  |
| `spec.env[].value` | `string` |  |  |  |
| `spec.env[].valueFrom` | `KubernetesCoreV1ApiEnvVarSource` |  |  |  |
| `spec.env[].valueFrom.fieldRef` | `KubernetesCoreV1ApiObjectFieldSelector` |  |  |  |
| `spec.env[].valueFrom.fieldRef.apiVersion` | `string` |  |  |  |
| `spec.env[].valueFrom.fieldRef.fieldPath` | `string` | yes |  |  |
| `spec.env[].valueFrom.resourceFieldRef` | `KubernetesCoreV1ApiResourceFieldSelector` |  |  |  |
| `spec.env[].valueFrom.resourceFieldRef.containerName` | `string` |  |  |  |
| `spec.env[].valueFrom.resourceFieldRef.resource` | `string` | yes |  |  |
| `spec.env[].valueFrom.resourceFieldRef.divisor` | `string` |  |  |  |
| `spec.env[].valueFrom.configMapKeyRef` | `KubernetesCoreV1ApiConfigMapKeySelector` |  |  |  |
| `spec.env[].valueFrom.configMapKeyRef.name` | `string \| valueFrom` | yes |  | KubernetesConfigMap (`status.outputs.configmap_name`) |
| `spec.env[].valueFrom.configMapKeyRef.key` | `string` | yes |  |  |
| `spec.env[].valueFrom.configMapKeyRef.optional` | `bool` |  |  |  |
| `spec.env[].valueFrom.secretKeyRef` | `KubernetesCoreV1ApiSecretKeySelector` |  |  |  |
| `spec.env[].valueFrom.secretKeyRef.name` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.env[].valueFrom.secretKeyRef.key` | `string` | yes |  |  |
| `spec.env[].valueFrom.secretKeyRef.optional` | `bool` |  |  |  |
| `spec.env[].valueFrom.fileKeyRef` | `KubernetesCoreV1ApiFileKeySelector` |  |  |  |
| `spec.env[].valueFrom.fileKeyRef.volumeName` | `string` | yes |  |  |
| `spec.env[].valueFrom.fileKeyRef.path` | `string` | yes |  |  |
| `spec.env[].valueFrom.fileKeyRef.key` | `string` | yes |  |  |
| `spec.env[].valueFrom.fileKeyRef.optional` | `bool` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

The namespace the sync runs in: the target cluster's, which the operator
requires. A KubernetesNamespace by default; reference the
KubernetesMongodb (its `namespace` output) to put the sync beside its
cluster by construction.

- references: KubernetesNamespace (`spec.name`), KubernetesMongodb (`status.outputs.namespace`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.clusterName

`string | valueFrom` · required

The target cluster the data is copied into. A KubernetesMongodb by
default (its `cluster_name`).

- references: KubernetesMongodb (`status.outputs.cluster_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesMongodb, name: <that resource's name>, fieldPath: status.outputs.cluster_name}}

### spec.image

`string`

The PCSM image.

- default: `percona/percona-clustersync-mongodb:1.1.1`

### spec.size

`int32`

PCSM instances. More than one forms an active and standby group that
elects a leader through a lease on the target.

### spec.imagePullPolicy

`string`

When the kubelet pulls the image.

### spec.imagePullSecrets

`[]KubernetesCoreV1ApiLocalObjectReference`

Secrets used to pull the image.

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
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.resources

`KubernetesCoreV1ApiResourceRequirements`

The PCSM container's CPU and memory.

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

Node labels the PCSM pods must match.

### spec.tolerations

`[]KubernetesCoreV1ApiToleration`

Taints the PCSM pods tolerate.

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

### spec.affinity

`KubernetesPerconaMongodbApiPodAffinity`

Where the PCSM pods may run.

- rule: antiAffinityTopologyKey must be none, kubernetes.io/hostname, topology.kubernetes.io/zone or topology.kubernetes.io/region; use advanced for any other affinity.

### spec.affinity.antiAffinityTopologyKey

`string` · optional (explicit presence)

Spreads the group's pods across this topology: `kubernetes.io/hostname`
(the default, one per node), `topology.kubernetes.io/zone`,
`topology.kubernetes.io/region`, or `none` to turn spreading off.

### spec.affinity.advanced

`KubernetesCoreV1ApiAffinity`

A full Kubernetes affinity, which replaces `antiAffinityTopologyKey` when
set.

### spec.affinity.advanced.nodeAffinity

`KubernetesCoreV1ApiNodeAffinity`

Describes node affinity scheduling rules for the pod.

### spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution

`KubernetesCoreV1ApiNodeSelector`

If the affinity requirements specified by this field are not met at
scheduling time, the pod will not be scheduled onto the node. If the
affinity requirements specified by this field cease to be met at some point
during pod execution (e.g. due to an update), the system may or may not try
to eventually evict the pod from its node.

### spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms

`[]KubernetesCoreV1ApiNodeSelectorTerm` · required

Required. A list of node selector terms. The terms are ORed.

- rule: {"repeated":{"minItems":"1"}}

### spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's labels.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's fields.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.affinity.advanced.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution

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

### spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight

`int32` · required · optional (explicit presence)

`weight` associated with matching the corresponding nodeSelectorTerm, in
the range 1-100.

- rule: {"required":true,"int32":{"lte":100,"gte":1}}

### spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference

`KubernetesCoreV1ApiNodeSelectorTerm` · required

A node selector term, associated with the corresponding weight.

- rule: {"required":true}

### spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's labels.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's fields.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.affinity.advanced.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.affinity.advanced.podAffinity

`KubernetesCoreV1ApiPodAffinity`

Describes pod affinity scheduling rules (e.g. co-locate this pod in the
same node, zone, etc. as some other pod(s)).

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution

`[]KubernetesCoreV1ApiPodAffinityTerm`

If the affinity requirements specified by this field are not met at
scheduling time, the pod will not be scheduled onto the node. If the
affinity requirements specified by this field cease to be met at some point
during pod execution (e.g. due to a pod label update), the system may or
may not try to eventually evict the pod from its node. When there are
multiple elements, the lists of nodes corresponding to each podAffinityTerm
are intersected, i.e. all terms must be satisfied.

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys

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

### spec.affinity.advanced.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys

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

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution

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

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight

`int32` · required · optional (explicit presence)

weight associated with matching the corresponding podAffinityTerm, in the
range 1-100.

- rule: {"required":true,"int32":{"lte":100,"gte":1}}

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm

`KubernetesCoreV1ApiPodAffinityTerm` · required

Required. A pod affinity term, associated with the corresponding weight.

- rule: {"required":true}

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys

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

### spec.affinity.advanced.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys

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

### spec.affinity.advanced.podAntiAffinity

`KubernetesCoreV1ApiPodAntiAffinity`

Describes pod anti-affinity scheduling rules (e.g. avoid putting this pod
in the same node, zone, etc. as some other pod(s)).

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution

`[]KubernetesCoreV1ApiPodAffinityTerm`

If the anti-affinity requirements specified by this field are not met at
scheduling time, the pod will not be scheduled onto the node. If the
anti-affinity requirements specified by this field cease to be met at some
point during pod execution (e.g. due to a pod label update), the system may
or may not try to eventually evict the pod from its node. When there are
multiple elements, the lists of nodes corresponding to each podAffinityTerm
are intersected, i.e. all terms must be satisfied.

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys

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

### spec.affinity.advanced.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys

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

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution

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

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight

`int32` · required · optional (explicit presence)

weight associated with matching the corresponding podAffinityTerm, in the
range 1-100.

- rule: {"required":true,"int32":{"lte":100,"gte":1}}

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm

`KubernetesCoreV1ApiPodAffinityTerm` · required

Required. A pod affinity term, associated with the corresponding weight.

- rule: {"required":true}

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys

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

### spec.affinity.advanced.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys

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

### spec.annotations

`map<string, string>`

Annotations on the PCSM pods.

### spec.labels

`map<string, string>`

Labels on the PCSM pods.

### spec.runtimeClassName

`string` · optional (explicit presence)

The PCSM pods' RuntimeClass.

### spec.containerSecurityContext

`KubernetesCoreV1ApiSecurityContext`

The PCSM container's security context.

### spec.containerSecurityContext.capabilities

`KubernetesCoreV1ApiCapabilities`

The capabilities to add/drop when running containers. Defaults to the
default set of capabilities granted by the container runtime. Note that
this field cannot be set when spec.os.name is windows.

### spec.containerSecurityContext.capabilities.add

`[]string`

Added capabilities.

### spec.containerSecurityContext.capabilities.drop

`[]string`

Removed capabilities.

### spec.containerSecurityContext.privileged

`bool` · optional (explicit presence)

Run container in privileged mode. Processes in privileged containers are
essentially equivalent to root on the host. Defaults to false. Note that
this field cannot be set when spec.os.name is windows.

### spec.containerSecurityContext.seLinuxOptions

`KubernetesCoreV1ApiSELinuxOptions`

The SELinux context to be applied to the container. If unspecified, the
container runtime will allocate a random SELinux context for each
container.  May also be set in PodSecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is windows.

### spec.containerSecurityContext.seLinuxOptions.user

`string`

`user` is a SELinux user label that applies to the container.

### spec.containerSecurityContext.seLinuxOptions.role

`string`

`role` is a SELinux role label that applies to the container.

### spec.containerSecurityContext.seLinuxOptions.type

`string`

`type` is a SELinux type label that applies to the container.

### spec.containerSecurityContext.seLinuxOptions.level

`string`

`level` is SELinux level label that applies to the container.

### spec.containerSecurityContext.windowsOptions

`KubernetesCoreV1ApiWindowsSecurityContextOptions`

The Windows specific settings applied to all containers. If unspecified,
the options from the PodSecurityContext will be used. If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is linux.

### spec.containerSecurityContext.windowsOptions.gmsaCredentialSpecName

`string` · optional (explicit presence)

`gmsaCredentialSpecName` is the name of the GMSA credential spec to use.

### spec.containerSecurityContext.windowsOptions.gmsaCredentialSpec

`string` · optional (explicit presence)

`gmsaCredentialSpec` is where the GMSA admission webhook
(https://github.com/kubernetes-sigs/windows-gmsa) inlines the contents of
the GMSA credential spec named by the GMSACredentialSpecName field.

### spec.containerSecurityContext.windowsOptions.runAsUserName

`string` · optional (explicit presence)

The UserName in Windows to run the entrypoint of the container process.
Defaults to the user specified in image metadata if unspecified. May also
be set in PodSecurityContext. If set in both SecurityContext and
PodSecurityContext, the value specified in SecurityContext takes
precedence.

### spec.containerSecurityContext.windowsOptions.hostProcess

`bool` · optional (explicit presence)

`hostProcess` determines if a container should be run as a 'Host Process'
container. All of a Pod's containers must have the same effective
HostProcess value (it is not allowed to have a mix of HostProcess
containers and non-HostProcess containers). In addition, if HostProcess is
true then HostNetwork must also be set to true.

### spec.containerSecurityContext.runAsUser

`int64` · optional (explicit presence)

The UID to run the entrypoint of the container process. Defaults to user
specified in image metadata if unspecified. May also be set in
PodSecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence. Note that this
field cannot be set when spec.os.name is windows.

### spec.containerSecurityContext.runAsGroup

`int64` · optional (explicit presence)

The GID to run the entrypoint of the container process. Uses runtime
default if unset. May also be set in PodSecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is windows.

### spec.containerSecurityContext.runAsNonRoot

`bool` · optional (explicit presence)

Indicates that the container must run as a non-root user. If true, the
Kubelet will validate the image at runtime to ensure that it does not run
as UID 0 (root) and fail to start the container if it does. If unset or
false, no such validation will be performed. May also be set in
PodSecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence.

### spec.containerSecurityContext.readOnlyRootFilesystem

`bool` · optional (explicit presence)

Whether this container has a read-only root filesystem. Default is false.
Note that this field cannot be set when spec.os.name is windows.

### spec.containerSecurityContext.allowPrivilegeEscalation

`bool` · optional (explicit presence)

`allowPrivilegeEscalation` controls whether a process can gain more
privileges than its parent process. This bool directly controls if the
no_new_privs flag will be set on the container process.
AllowPrivilegeEscalation is true always when the container is: 1) run as
Privileged 2) has CAP_SYS_ADMIN Note that this field cannot be set when
spec.os.name is windows.

### spec.containerSecurityContext.procMount

`string` · optional (explicit presence)

procMount denotes the type of proc mount to use for the containers. The
default value is Default which uses the container runtime defaults for
readonly paths and masked paths. Note that this field cannot be set when
spec.os.name is windows.

- rule: {"string":{"in":["Default","Unmasked"]}}

### spec.containerSecurityContext.seccompProfile

`KubernetesCoreV1ApiSeccompProfile`

The seccomp options to use by this container. If seccomp options are
provided at both the pod & container level, the container options override
the pod options. Note that this field cannot be set when spec.os.name is
windows.

- rule: localhostProfile is required when type is Localhost, and must be unset for any other type

### spec.containerSecurityContext.seccompProfile.type

`string`

type indicates which kind of seccomp profile will be applied. Valid options
are:

Localhost - a profile defined in a file on the node should be used.
RuntimeDefault - the container runtime default profile should be used.
Unconfined - no profile should be applied.

- rule: {"string":{"in":["Unconfined","RuntimeDefault","Localhost"]}}

### spec.containerSecurityContext.seccompProfile.localhostProfile

`string` · optional (explicit presence)

localhostProfile indicates a profile defined in a file on the node should
be used. The profile must be preconfigured on the node to work. Must be a
descending path, relative to the kubelet's configured seccomp profile
location. Must be set if type is "Localhost". Must NOT be set for any other
type.

### spec.containerSecurityContext.appArmorProfile

`KubernetesCoreV1ApiAppArmorProfile`

appArmorProfile is the AppArmor options to use by this container. If set,
this profile overrides the pod's appArmorProfile. Note that this field
cannot be set when spec.os.name is windows.

### spec.containerSecurityContext.appArmorProfile.type

`string`

type indicates which kind of AppArmor profile will be applied. Valid
options are: Localhost - a profile pre-loaded on the node. RuntimeDefault -
the container runtime's default profile. Unconfined - no AppArmor
enforcement.

- rule: {"string":{"in":["Unconfined","RuntimeDefault","Localhost"]}}

### spec.containerSecurityContext.appArmorProfile.localhostProfile

`string` · optional (explicit presence)

localhostProfile indicates a profile loaded on the node that should be
used. The profile must be preconfigured on the node to work. Must match the
loaded name of the profile. Must be set if and only if type is "Localhost".

### spec.podSecurityContext

`KubernetesCoreV1ApiPodSecurityContext`

The PCSM pods' security context.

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

### spec.livenessProbe

`KubernetesCoreV1ApiProbe`

Overrides the PCSM container's liveness probe.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### spec.livenessProbe.exec

`KubernetesCoreV1ApiExecAction`

`exec` specifies a command to execute in the container.

### spec.livenessProbe.exec.command

`[]string`

`command` is the command line to execute inside the container, the working
directory for the command  is root ('/') in the container's filesystem. The
command is simply exec'd, it is not run inside a shell, so traditional
shell instructions ('|', etc) won't work. To use a shell, you need to
explicitly call out to that shell. Exit status of 0 is treated as
live/healthy and non-zero is unhealthy.

### spec.livenessProbe.httpGet

`KubernetesCoreV1ApiHTTPGetAction`

`httpGet` specifies an HTTP GET request to perform.

### spec.livenessProbe.httpGet.path

`string`

`path` to access on the HTTP server.

### spec.livenessProbe.httpGet.port

`string` · required

Name or number of the port to access on the container. Number must be in
the range 1 to 65535. Name must be an IANA_SVC_NAME.

- rule: port is a port number from 1 to 65535, or a port name (up to 15 lowercase letters, digits and hyphens, with at least one letter)
- rule: {"string":{"minLen":"1"}}

### spec.livenessProbe.httpGet.host

`string`

`host` name to connect to, defaults to the pod IP. You probably want to set
"Host" in httpHeaders instead.

### spec.livenessProbe.httpGet.scheme

`string` · optional (explicit presence)

`scheme` to use for connecting to the host. Defaults to HTTP.

- rule: {"string":{"in":["HTTP","HTTPS"]}}

### spec.livenessProbe.httpGet.httpHeaders

`[]KubernetesCoreV1ApiHTTPHeader`

Custom headers to set in the request. HTTP allows repeated headers.

### spec.livenessProbe.httpGet.httpHeaders[].name

`string` · required

The header field name. This will be canonicalized upon output, so
case-variant names will be understood as the same header.

- rule: {"string":{"minLen":"1"}}

### spec.livenessProbe.httpGet.httpHeaders[].value

`string` · required

The header field value.

- rule: {"string":{"minLen":"1"}}

### spec.livenessProbe.httpGet.protocol

`string` · optional (explicit presence)

`protocol` selects the wire protocol for the probe connection. Nil defaults
to HTTP/1.1.

Requires the H2CContainerProbe feature gate on the cluster; a cluster
without it drops this field from the pod.

- rule: {"string":{"in":["HTTP1","HTTP2"]}}

### spec.livenessProbe.tcpSocket

`KubernetesCoreV1ApiTCPSocketAction`

`tcpSocket` specifies a connection to a TCP port.

### spec.livenessProbe.tcpSocket.port

`string` · required

Number or name of the port to access on the container. Number must be in
the range 1 to 65535. Name must be an IANA_SVC_NAME.

- rule: port is a port number from 1 to 65535, or a port name (up to 15 lowercase letters, digits and hyphens, with at least one letter)
- rule: {"string":{"minLen":"1"}}

### spec.livenessProbe.tcpSocket.host

`string`

Optional: Host name to connect to, defaults to the pod IP.

### spec.livenessProbe.grpc

`KubernetesCoreV1ApiGRPCAction`

`grpc` specifies a GRPC HealthCheckRequest.

### spec.livenessProbe.grpc.port

`int32` · required · optional (explicit presence)

`port` number of the gRPC service. Number must be in the range 1 to 65535.

- rule: {"required":true}

### spec.livenessProbe.grpc.service

`string` · optional (explicit presence)

`service` is the name of the service to place in the gRPC
HealthCheckRequest (see
https://github.com/grpc/grpc/blob/master/doc/health-checking.md).

If this is not specified, the default behavior is defined by gRPC.

### spec.livenessProbe.grpc.mode

`string` · optional (explicit presence)

mode specifies the connection mode for the gRPC health probe. Set to "TLS"
to use TLS without certificate verification. Set to "Plaintext" to use a
plaintext (insecure) connection explicitly. If not specified, the probe
uses a plaintext (insecure) connection.

Requires the GRPCContainerProbeTLS feature gate on the cluster; a cluster
without it drops this field from the pod.

- rule: {"string":{"in":["Plaintext","TLS"]}}

### spec.livenessProbe.initialDelaySeconds

`int32`

Number of seconds after the container has started before liveness probes
are initiated. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

### spec.livenessProbe.timeoutSeconds

`int32`

Number of seconds after which the probe times out. Defaults to 1 second.
Minimum value is 1. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

### spec.livenessProbe.periodSeconds

`int32`

How often (in seconds) to perform the probe. Default to 10 seconds. Minimum
value is 1.

### spec.livenessProbe.successThreshold

`int32`

Minimum consecutive successes for the probe to be considered successful
after having failed. Defaults to 1. Must be 1 for liveness and startup.
Minimum value is 1.

### spec.livenessProbe.failureThreshold

`int32`

Minimum consecutive failures for the probe to be considered failed after
having succeeded. Defaults to 3. Minimum value is 1.

### spec.livenessProbe.terminationGracePeriodSeconds

`int64` · optional (explicit presence)

Optional duration in seconds the pod needs to terminate gracefully upon
probe failure. The grace period is the duration in seconds after the
processes running in the pod are sent a termination signal and the time
when the processes are forcibly halted with a kill signal. Set this value
longer than the expected cleanup time for your process. If this value is
nil, the pod's terminationGracePeriodSeconds will be used. Otherwise, this
value overrides the value provided by the pod spec. Value must be
non-negative integer. The value zero indicates stop immediately via the
kill signal (no opportunity to shut down). This is a beta field and
requires enabling ProbeTerminationGracePeriod feature gate. Minimum value
is 1. spec.terminationGracePeriodSeconds is used if unset.

### spec.readinessProbe

`KubernetesCoreV1ApiProbe`

Overrides the PCSM container's readiness probe.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### spec.readinessProbe.exec

`KubernetesCoreV1ApiExecAction`

`exec` specifies a command to execute in the container.

### spec.readinessProbe.exec.command

`[]string`

`command` is the command line to execute inside the container, the working
directory for the command  is root ('/') in the container's filesystem. The
command is simply exec'd, it is not run inside a shell, so traditional
shell instructions ('|', etc) won't work. To use a shell, you need to
explicitly call out to that shell. Exit status of 0 is treated as
live/healthy and non-zero is unhealthy.

### spec.readinessProbe.httpGet

`KubernetesCoreV1ApiHTTPGetAction`

`httpGet` specifies an HTTP GET request to perform.

### spec.readinessProbe.httpGet.path

`string`

`path` to access on the HTTP server.

### spec.readinessProbe.httpGet.port

`string` · required

Name or number of the port to access on the container. Number must be in
the range 1 to 65535. Name must be an IANA_SVC_NAME.

- rule: port is a port number from 1 to 65535, or a port name (up to 15 lowercase letters, digits and hyphens, with at least one letter)
- rule: {"string":{"minLen":"1"}}

### spec.readinessProbe.httpGet.host

`string`

`host` name to connect to, defaults to the pod IP. You probably want to set
"Host" in httpHeaders instead.

### spec.readinessProbe.httpGet.scheme

`string` · optional (explicit presence)

`scheme` to use for connecting to the host. Defaults to HTTP.

- rule: {"string":{"in":["HTTP","HTTPS"]}}

### spec.readinessProbe.httpGet.httpHeaders

`[]KubernetesCoreV1ApiHTTPHeader`

Custom headers to set in the request. HTTP allows repeated headers.

### spec.readinessProbe.httpGet.httpHeaders[].name

`string` · required

The header field name. This will be canonicalized upon output, so
case-variant names will be understood as the same header.

- rule: {"string":{"minLen":"1"}}

### spec.readinessProbe.httpGet.httpHeaders[].value

`string` · required

The header field value.

- rule: {"string":{"minLen":"1"}}

### spec.readinessProbe.httpGet.protocol

`string` · optional (explicit presence)

`protocol` selects the wire protocol for the probe connection. Nil defaults
to HTTP/1.1.

Requires the H2CContainerProbe feature gate on the cluster; a cluster
without it drops this field from the pod.

- rule: {"string":{"in":["HTTP1","HTTP2"]}}

### spec.readinessProbe.tcpSocket

`KubernetesCoreV1ApiTCPSocketAction`

`tcpSocket` specifies a connection to a TCP port.

### spec.readinessProbe.tcpSocket.port

`string` · required

Number or name of the port to access on the container. Number must be in
the range 1 to 65535. Name must be an IANA_SVC_NAME.

- rule: port is a port number from 1 to 65535, or a port name (up to 15 lowercase letters, digits and hyphens, with at least one letter)
- rule: {"string":{"minLen":"1"}}

### spec.readinessProbe.tcpSocket.host

`string`

Optional: Host name to connect to, defaults to the pod IP.

### spec.readinessProbe.grpc

`KubernetesCoreV1ApiGRPCAction`

`grpc` specifies a GRPC HealthCheckRequest.

### spec.readinessProbe.grpc.port

`int32` · required · optional (explicit presence)

`port` number of the gRPC service. Number must be in the range 1 to 65535.

- rule: {"required":true}

### spec.readinessProbe.grpc.service

`string` · optional (explicit presence)

`service` is the name of the service to place in the gRPC
HealthCheckRequest (see
https://github.com/grpc/grpc/blob/master/doc/health-checking.md).

If this is not specified, the default behavior is defined by gRPC.

### spec.readinessProbe.grpc.mode

`string` · optional (explicit presence)

mode specifies the connection mode for the gRPC health probe. Set to "TLS"
to use TLS without certificate verification. Set to "Plaintext" to use a
plaintext (insecure) connection explicitly. If not specified, the probe
uses a plaintext (insecure) connection.

Requires the GRPCContainerProbeTLS feature gate on the cluster; a cluster
without it drops this field from the pod.

- rule: {"string":{"in":["Plaintext","TLS"]}}

### spec.readinessProbe.initialDelaySeconds

`int32`

Number of seconds after the container has started before liveness probes
are initiated. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

### spec.readinessProbe.timeoutSeconds

`int32`

Number of seconds after which the probe times out. Defaults to 1 second.
Minimum value is 1. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

### spec.readinessProbe.periodSeconds

`int32`

How often (in seconds) to perform the probe. Default to 10 seconds. Minimum
value is 1.

### spec.readinessProbe.successThreshold

`int32`

Minimum consecutive successes for the probe to be considered successful
after having failed. Defaults to 1. Must be 1 for liveness and startup.
Minimum value is 1.

### spec.readinessProbe.failureThreshold

`int32`

Minimum consecutive failures for the probe to be considered failed after
having succeeded. Defaults to 3. Minimum value is 1.

### spec.readinessProbe.terminationGracePeriodSeconds

`int64` · optional (explicit presence)

Optional duration in seconds the pod needs to terminate gracefully upon
probe failure. The grace period is the duration in seconds after the
processes running in the pod are sent a termination signal and the time
when the processes are forcibly halted with a kill signal. Set this value
longer than the expected cleanup time for your process. If this value is
nil, the pod's terminationGracePeriodSeconds will be used. Otherwise, this
value overrides the value provided by the pod spec. Value must be
non-negative integer. The value zero indicates stop immediately via the
kill signal (no opportunity to shut down). This is a beta field and
requires enabling ProbeTerminationGracePeriod feature gate. Minimum value
is 1. spec.terminationGracePeriodSeconds is used if unset.

### spec.podDisruptionBudget

`KubernetesPerconaMongodbApiPodDisruptionBudgetSpec`

PodDisruptionBudget is only applied when size > 1; it defaults to
maxUnavailable=1 so a drain cannot evict the whole group at once.

- rule: Set minAvailable or maxUnavailable, not both.

### spec.podDisruptionBudget.minAvailable

`string` · optional (explicit presence)

Pods that must stay available: a number (`2`) or a percentage (`50%`).

### spec.podDisruptionBudget.maxUnavailable

`string` · optional (explicit presence)

Pods that may be down at once: a number (`1`) or a percentage.

### spec.source

`KubernetesPerconaMongodbApiClusterSyncSource` · required

The MongoDB to copy from.

- rule: {"required":true}

### spec.source.uri

`string | valueFrom` · required

The source's connection string, without credentials
(`mongodb://host1:27017,host2:27017/?replicaSet=rs0`). A
KubernetesMongodb's `connection_uri` by default, or any MongoDB's URI as
a literal.

- references: KubernetesMongodb (`status.outputs.connection_uri`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesMongodb, name: <that resource's name>, fieldPath: status.outputs.connection_uri}}

### spec.source.credentialsSecret

`string | valueFrom` · required

A Secret in the sync's namespace holding the source user's `username` and
`password`. A KubernetesSecret by default. The operator percent-encodes
them into the URI.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.excludeNamespaces

`[]string`

MongoDB namespaces the sync skips, each a database (`analytics`) or a
collection (`orders.audit_log`). PCSM reads the list when the sync
starts, so a change to it reaches only a sync started after it.

### spec.mode

`string`

`running` (the default: copy and follow changes), `paused` (hold, for a
cutover window) or `finalized` (build the indexes and end the sync;
one-way).

The cutover: stop writes to the source, wait until the sync's
`status.lagTimeSeconds` reaches 0, set `finalized`, then point
applications at the target (a KubernetesMongodb's `connection_uri`).

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["paused","running","finalized"]}}

### spec.pcsmConfig

`KubernetesPerconaMongodbApiClusterSyncPCSMConfig`

PCSM's logging.

### spec.pcsmConfig.logLevel

`string`

`debug`, `info`, `warn` or `error`.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["debug","info","warn","error"]}}

### spec.pcsmConfig.logJSON

`bool` · optional (explicit presence)

Writes logs as JSON.

### spec.env

`[]KubernetesCoreV1ApiEnvVar`

Environment variables for the PCSM container: PCSM's `PCSM_*` settings
that have no field here.

### spec.env[].name

`string` · required

`name` of the environment variable. May consist of any printable ASCII
characters except '='.

- rule: {"string":{"minLen":"1"}}

### spec.env[].value

`string`

Variable references $(VAR_NAME) are expanded using the previously defined
environment variables in the container and any service environment
variables. If a variable cannot be resolved, the reference in the input
string will be unchanged. Double $$ are reduced to a single $, which allows
for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the
string literal "$(VAR_NAME)". Escaped references will never be expanded,
regardless of whether the variable exists or not. Defaults to "".

### spec.env[].valueFrom

`KubernetesCoreV1ApiEnvVarSource`

Source for the environment variable's value. Cannot be used if value is not
empty.

- rule: Set exactly one of configMapKeyRef, fieldRef, fileKeyRef, resourceFieldRef, secretKeyRef

### spec.env[].valueFrom.fieldRef

`KubernetesCoreV1ApiObjectFieldSelector`

Selects a field of the pod: supports metadata.name, metadata.namespace,
`metadata.labels['<KEY>']`, `metadata.annotations['<KEY>']`, spec.nodeName,
spec.serviceAccountName, status.hostIP, status.podIP, status.podIPs.

### spec.env[].valueFrom.fieldRef.apiVersion

`string`

Version of the schema the FieldPath is written in terms of, defaults to
"v1".

### spec.env[].valueFrom.fieldRef.fieldPath

`string` · required

Path of the field to select in the specified API version.

- rule: {"string":{"minLen":"1"}}

### spec.env[].valueFrom.resourceFieldRef

`KubernetesCoreV1ApiResourceFieldSelector`

Selects a resource of the container: only resources limits and requests
(limits.cpu, limits.memory, limits.ephemeral-storage, requests.cpu,
requests.memory and requests.ephemeral-storage) are currently supported.

### spec.env[].valueFrom.resourceFieldRef.containerName

`string`

Container name: required for volumes, optional for env vars.

### spec.env[].valueFrom.resourceFieldRef.resource

`string` · required

Required: resource to select.

- rule: {"string":{"minLen":"1"}}

### spec.env[].valueFrom.resourceFieldRef.divisor

`string` · optional (explicit presence)

Specifies the output format of the exposed resources, defaults to "1"

- rule: {"string":{"pattern":"^(\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))(([KMGTPE]i)|[numkMGTPE]|([eE](\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))))?$"}}

### spec.env[].valueFrom.configMapKeyRef

`KubernetesCoreV1ApiConfigMapKeySelector`

Selects a key of a ConfigMap.

### spec.env[].valueFrom.configMapKeyRef.name

`string | valueFrom` · required

`name` of the referent. This field is effectively required, but due to
backwards compatibility is allowed to be empty. Instances of this type with
an empty value here are almost certainly wrong. More info:
https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names

Defaults to a KubernetesConfigMap reference (its configmap_name output);
pass the literal name with `value:` for one Planton does not manage.

- references: KubernetesConfigMap (`status.outputs.configmap_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesConfigMap, name: <that resource's name>, fieldPath: status.outputs.configmap_name}}

### spec.env[].valueFrom.configMapKeyRef.key

`string` · required

The key to select from the ConfigMap's Data field. Keys in the BinaryData
field are not currently propagated to container env vars.

- rule: {"string":{"minLen":"1"}}

### spec.env[].valueFrom.configMapKeyRef.optional

`bool` · optional (explicit presence)

Specify whether the ConfigMap or its key must be defined.

### spec.env[].valueFrom.secretKeyRef

`KubernetesCoreV1ApiSecretKeySelector`

Selects a key of a secret in the pod's namespace.

### spec.env[].valueFrom.secretKeyRef.name

`string | valueFrom` · required

`name` of the referent. This field is effectively required, but due to
backwards compatibility is allowed to be empty. Instances of this type with
an empty value here are almost certainly wrong. More info:
https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names

Defaults to a KubernetesSecret reference (its secret_name output); pass the
literal name with `value:` for one Planton does not manage.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.env[].valueFrom.secretKeyRef.key

`string` · required

The key of the secret to select from.  Must be a valid secret key.

- rule: {"string":{"minLen":"1"}}

### spec.env[].valueFrom.secretKeyRef.optional

`bool` · optional (explicit presence)

Specify whether the Secret or its key must be defined.

### spec.env[].valueFrom.fileKeyRef

`KubernetesCoreV1ApiFileKeySelector`

`fileKeyRef` selects a key of the env file. Requires the EnvFiles feature
gate to be enabled.

### spec.env[].valueFrom.fileKeyRef.volumeName

`string` · required

The name of the volume mount containing the env file.

- rule: {"string":{"minLen":"1"}}

### spec.env[].valueFrom.fileKeyRef.path

`string` · required

The path within the volume from which to select the file. Must be relative
and may not contain the '..' path or start with '..'.

- rule: {"string":{"minLen":"1"}}

### spec.env[].valueFrom.fileKeyRef.key

`string` · required

The key within the env file. An invalid key will prevent the pod from
starting. The keys defined within a source may consist of any printable
ASCII characters except '='. During Alpha stage of the EnvFiles feature
gate, the key size is limited to 128 characters.

- rule: {"string":{"minLen":"1"}}

### spec.env[].valueFrom.fileKeyRef.optional

`bool` · optional (explicit presence)

Specify whether the file or its key must be defined. If the file or key
does not exist, then the env var is not published. If optional is set to
true and the specified key does not exist, the environment variable will
not be set in the Pod's containers.

If optional is set to false and the specified key does not exist, an error
will be returned during Pod creation.

Unset, the cluster writes false.

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesMongodbClusterSync, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | The namespace the sync runs in: the target cluster's. |
| `status.outputs.cluster_sync_name` | `string` | The PerconaServerMongoDBClusterSync object (its metadata.name). Its status reports the state, the lag and the initial copy's progress: `kubectl get perconaservermongodbclustersync <this> -n <namespace>`. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.namespace` | KubernetesMongodb | `status.outputs.namespace` |
| `spec.clusterName` | KubernetesMongodb | `status.outputs.cluster_name` |
| `spec.imagePullSecrets[].name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.source.uri` | KubernetesMongodb | `status.outputs.connection_uri` |
| `spec.source.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |

## See Also

- [Overview](../README.md)
