# KubernetesPerconaMongodbApiReplsetSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiReplsetSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiReplsetSpec is a replica set: its members, their
storage and resources, how they are exposed, and its optional arbiter,
hidden and non-voting members. Faithful to upstream ReplsetSpec. Used for
each `spec.replsets` entry and for the config servers.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `affinity` | [`KubernetesPerconaMongodbApiPodAffinity`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md) |  |  |  |
| `topologySpreadConstraints` | [`[]KubernetesCoreV1ApiTopologySpreadConstraint`](dev.planton.kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint.md) |  |  |  |
| `nodeSelector` | `map<string, string>` |  |  |  |
| `tolerations` | [`[]KubernetesCoreV1ApiToleration`](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) |  |  |  |
| `priorityClassName` | `string \| valueFrom` |  |  | KubernetesPriorityClass (`status.outputs.priority_class_name`) |
| `serviceAccountName` | `string \| valueFrom` |  |  | KubernetesServiceAccount (`status.outputs.service_account_name`) |
| `annotations` | `map<string, string>` |  |  |  |
| `labels` | `map<string, string>` |  |  |  |
| `podDisruptionBudget` | [`KubernetesPerconaMongodbApiPodDisruptionBudgetSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodDisruptionBudgetSpec.md) |  |  |  |
| `terminationGracePeriodSeconds` | `int64` |  |  |  |
| `runtimeClassName` | `string` |  |  |  |
| `hookScript` | [`KubernetesPerconaMongodbApiHookScriptSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiHookScriptSpec.md) |  |  |  |
| `resources` | [`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `sidecars` | [`[]KubernetesCoreV1ApiContainer`](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md) |  |  |  |
| `sidecarVolumes` | [`[]KubernetesCoreV1ApiVolume`](dev.planton.kubernetes.KubernetesCoreV1ApiVolume.md) |  |  |  |
| `sidecarPVCs` | [`[]KubernetesCoreV1ApiPersistentVolumeClaim`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaim.md) |  |  |  |
| `name` | `string` |  |  |  |
| `size` | `int32` | yes |  |  |
| `clusterRole` | `string` |  |  |  |
| `arbiter` | [`KubernetesPerconaMongodbApiArbiter`](dev.planton.kubernetes.KubernetesPerconaMongodbApiArbiter.md) |  |  |  |
| `expose` | [`KubernetesPerconaMongodbApiExposeTogglable`](dev.planton.kubernetes.KubernetesPerconaMongodbApiExposeTogglable.md) |  |  |  |
| `volumeSpec` | [`KubernetesPerconaMongodbApiVolumeSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiVolumeSpec.md) | yes |  |  |
| `readinessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `livenessProbe` | [`KubernetesPerconaMongodbApiLivenessProbeExtended`](dev.planton.kubernetes.KubernetesPerconaMongodbApiLivenessProbeExtended.md) |  |  |  |
| `startupProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `podSecurityContext` | [`KubernetesCoreV1ApiPodSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) |  |  |  |
| `containerSecurityContext` | [`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `storage` | [`KubernetesPerconaMongodbApiMongodSpecStorage`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecStorage.md) |  |  |  |
| `configuration` | `string` |  |  |  |
| `externalNodes` | [`[]KubernetesPerconaMongodbApiExternalNode`](dev.planton.kubernetes.KubernetesPerconaMongodbApiExternalNode.md) |  |  |  |
| `nonvoting` | [`KubernetesPerconaMongodbApiNonVotingSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiNonVotingSpec.md) |  |  |  |
| `hidden` | [`KubernetesPerconaMongodbApiHiddenSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiHiddenSpec.md) |  |  |  |
| `hostAliases` | [`[]KubernetesCoreV1ApiHostAlias`](dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md) |  |  |  |
| `splitHorizons` | [`map<string, KubernetesPerconaMongodbApiSplitHorizon>`](dev.planton.kubernetes.KubernetesPerconaMongodbApiSplitHorizon.md) |  |  |  |
| `replsetOverrides` | [`map<string, KubernetesPerconaMongodbApiReplsetOverride>`](dev.planton.kubernetes.KubernetesPerconaMongodbApiReplsetOverride.md) |  |  |  |
| `primaryPreferTagSelector` | `map<string, string>` |  |  |  |
| `env` | [`[]KubernetesCoreV1ApiEnvVar`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md) |  |  |  |
| `envFrom` | [`[]KubernetesCoreV1ApiEnvFromSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md) |  |  |  |
| `vpa` | [`KubernetesPerconaMongodbApiComponentVPASpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiComponentVPASpec.md) |  |  |  |
| `search` | [`KubernetesPerconaMongodbApiSearchReplsetOverride`](dev.planton.kubernetes.KubernetesPerconaMongodbApiSearchReplsetOverride.md) |  |  |  |
| `journalStorage` | [`KubernetesPerconaMongodbApiStorageSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiStorageSpec.md) |  |  |  |
| `logStorage` | [`KubernetesPerconaMongodbApiStorageSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiStorageSpec.md) |  |  |  |

## Field Details

### affinity

[`KubernetesPerconaMongodbApiPodAffinity`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md)

Where the group's pods may run. `antiAffinityTopologyKey` spreads members
across a topology (the operator's default is `kubernetes.io/hostname`,
one member per node; `topology.kubernetes.io/zone` spreads them across
zones; `none` turns spreading off). `advanced` takes a full Kubernetes
affinity and replaces the key when set.

Its fields are described once, on the [KubernetesPerconaMongodbApiPodAffinity](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md) page.

- rule: antiAffinityTopologyKey must be none, kubernetes.io/hostname, topology.kubernetes.io/zone or topology.kubernetes.io/region; use advanced for any other affinity.

### topologySpreadConstraints

[`[]KubernetesCoreV1ApiTopologySpreadConstraint`](dev.planton.kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint.md)

Kubernetes topology spread constraints for the group's pods, beside or
instead of `affinity`.

Its fields are described once, on the [[]KubernetesCoreV1ApiTopologySpreadConstraint](dev.planton.kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint.md) page.

### nodeSelector

`map<string, string>`

Node labels the group's pods must match.

### tolerations

[`[]KubernetesCoreV1ApiToleration`](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md)

Taints the group's pods tolerate.

Its fields are described once, on the [[]KubernetesCoreV1ApiToleration](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) page.

- rule: A toleration with operator Exists matches any value, so it takes no value

### priorityClassName

`string | valueFrom`

The PriorityClass of the group's pods. A KubernetesPriorityClass by
default.

- references: KubernetesPriorityClass (`status.outputs.priority_class_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesPriorityClass, name: <that resource's name>, fieldPath: status.outputs.priority_class_name}}

### serviceAccountName

`string | valueFrom`

The ServiceAccount the group's pods run as. A KubernetesServiceAccount by
default. This is how a pod group gets a cloud identity: on GKE, EKS or
AKS the ServiceAccount's workload identity is what the backup agent uses
for a keyless storage.

- references: KubernetesServiceAccount (`status.outputs.service_account_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}}

### annotations

`map<string, string>`

Annotations on the group's pods.

### labels

`map<string, string>`

Labels on the group's pods.

### podDisruptionBudget

[`KubernetesPerconaMongodbApiPodDisruptionBudgetSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodDisruptionBudgetSpec.md)

The PodDisruptionBudget the operator keeps for the group: at most one of
`minAvailable` or `maxUnavailable`.

Its fields are described once, on the [KubernetesPerconaMongodbApiPodDisruptionBudgetSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodDisruptionBudgetSpec.md) page.

- rule: Set minAvailable or maxUnavailable, not both.

### terminationGracePeriodSeconds

`int64` · optional (explicit presence)

Seconds the group's pods get to shut down cleanly. The operator defaults
it to 60 and refuses less than 30 unless
`unsafeFlags.terminationGracePeriod` is set.

### runtimeClassName

`string` · optional (explicit presence)

The RuntimeClass the group's pods run with.

### hookScript

[`KubernetesPerconaMongodbApiHookScriptSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiHookScriptSpec.md)

A script the operator runs in the group's containers before mongod or
mongos starts, inline or from a ConfigMap.

Its fields are described once, on the [KubernetesPerconaMongodbApiHookScriptSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiHookScriptSpec.md) page.

### resources

[`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

CPU and memory requests and limits for the group's database container.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### sidecars

[`[]KubernetesCoreV1ApiContainer`](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md)

Extra containers the operator adds to each of the group's pods. Each is a
full Kubernetes container.

Its fields are described once, on the [[]KubernetesCoreV1ApiContainer](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md) page.

### sidecarVolumes

[`[]KubernetesCoreV1ApiVolume`](dev.planton.kubernetes.KubernetesCoreV1ApiVolume.md)

Volumes the sidecars mount.

Its fields are described once, on the [[]KubernetesCoreV1ApiVolume](dev.planton.kubernetes.KubernetesCoreV1ApiVolume.md) page.

- rule: Set at most one of awsElasticBlockStore, azureDisk, azureFile, cephfs, cinder, configMap, csi, downwardAPI, emptyDir, ephemeral, fc, flexVolume, flocker, gcePersistentDisk, gitRepo, glusterfs, hostPath, image, iscsi, nfs, persistentVolumeClaim, photonPersistentDisk, portworxVolume, projected, quobyte, rbd, scaleIO, secret, storageos, vsphereVolume

### sidecarPVCs

[`[]KubernetesCoreV1ApiPersistentVolumeClaim`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaim.md)

Persistent volume claims for the sidecars: each becomes a claim per
member, which a sidecar mounts by the claim's name.

Its fields are described once, on the [[]KubernetesCoreV1ApiPersistentVolumeClaim](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaim.md) page.

### name

`string`

The replica set's name, which names its pods, Service and StatefulSet.
`rs0` by convention.

### size

`int32` · required · optional (explicit presence)

The number of voting data members. Keep it odd and at least 3 so the set
keeps a majority when one fails (or even and at least 4 with an arbiter).

- rule: {"required":true}

### clusterRole

`string`

Marks the config server replica set in a sharded cluster. The operator
sets it; leave it unset.

### arbiter

[`KubernetesPerconaMongodbApiArbiter`](dev.planton.kubernetes.KubernetesPerconaMongodbApiArbiter.md)

An arbiter: a voting member that holds no data, so an even number of data
members still has a majority.

Its fields are described once, on the [KubernetesPerconaMongodbApiArbiter](dev.planton.kubernetes.KubernetesPerconaMongodbApiArbiter.md) page.

### expose

[`KubernetesPerconaMongodbApiExposeTogglable`](dev.planton.kubernetes.KubernetesPerconaMongodbApiExposeTogglable.md)

Exposes each member with its own Service (ClusterIP, NodePort or
LoadBalancer) so clients outside the cluster can reach the replica set.

Its fields are described once, on the [KubernetesPerconaMongodbApiExposeTogglable](dev.planton.kubernetes.KubernetesPerconaMongodbApiExposeTogglable.md) page.

### volumeSpec

[`KubernetesPerconaMongodbApiVolumeSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiVolumeSpec.md) · required

The data volume of each member. Use a persistent volume claim for
anything but a throwaway cluster.

Its fields are described once, on the [KubernetesPerconaMongodbApiVolumeSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiVolumeSpec.md) page.

- rule: {"required":true}

### readinessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Overrides the readiness probe of the group's database container.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### livenessProbe

[`KubernetesPerconaMongodbApiLivenessProbeExtended`](dev.planton.kubernetes.KubernetesPerconaMongodbApiLivenessProbeExtended.md)

Overrides the timing of the liveness probe of the group's database
container.

Its fields are described once, on the [KubernetesPerconaMongodbApiLivenessProbeExtended](dev.planton.kubernetes.KubernetesPerconaMongodbApiLivenessProbeExtended.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### startupProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Overrides the startup probe of the group's database container.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### podSecurityContext

[`KubernetesCoreV1ApiPodSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md)

The pod security context of the group's pods.

Its fields are described once, on the [KubernetesCoreV1ApiPodSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) page.

### containerSecurityContext

[`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

The security context of the group's database container.

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### storage

[`KubernetesPerconaMongodbApiMongodSpecStorage`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecStorage.md)

Storage engine settings for mongod (WiredTiger cache, compression,
in-memory).

Its fields are described once, on the [KubernetesPerconaMongodbApiMongodSpecStorage](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecStorage.md) page.

### configuration

`string`

Raw configuration for this group's mongod, as the YAML body of a MongoDB
configuration file, which the operator merges into the file it generates.
TLS is set by `spec.tls.mode`, never here: the operator refuses a
`net.tls.mode` in this block.

### externalNodes

[`[]KubernetesPerconaMongodbApiExternalNode`](dev.planton.kubernetes.KubernetesPerconaMongodbApiExternalNode.md)

Members that run outside this cluster (another Kubernetes cluster or
VMs), added to this replica set's configuration.

Its fields are described once, on the [[]KubernetesPerconaMongodbApiExternalNode](dev.planton.kubernetes.KubernetesPerconaMongodbApiExternalNode.md) page.

### nonvoting

[`KubernetesPerconaMongodbApiNonVotingSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiNonVotingSpec.md)

Non-voting members: they hold data and serve reads but never vote or
become primary.

Its fields are described once, on the [KubernetesPerconaMongodbApiNonVotingSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiNonVotingSpec.md) page.

### hidden

[`KubernetesPerconaMongodbApiHiddenSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiHiddenSpec.md)

Hidden members: they hold data and vote but are invisible to clients, for
backups or analytics.

Its fields are described once, on the [KubernetesPerconaMongodbApiHiddenSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiHiddenSpec.md) page.

### hostAliases

[`[]KubernetesCoreV1ApiHostAlias`](dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md)

Extra /etc/hosts entries for the group's pods.

Its fields are described once, on the [[]KubernetesCoreV1ApiHostAlias](dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md) page.

### splitHorizons

[`map<string, KubernetesPerconaMongodbApiSplitHorizon>`](dev.planton.kubernetes.KubernetesPerconaMongodbApiSplitHorizon.md)

Split-horizon DNS: per member (`<cluster>-<replset>-<n>`), horizon name
to the `host:port` clients on that horizon use. Needs TLS certificates
that cover those hosts.

Its fields are described once, on the [map<string, KubernetesPerconaMongodbApiSplitHorizon>](dev.planton.kubernetes.KubernetesPerconaMongodbApiSplitHorizon.md) page.

### replsetOverrides

[`map<string, KubernetesPerconaMongodbApiReplsetOverride>`](dev.planton.kubernetes.KubernetesPerconaMongodbApiReplsetOverride.md)

Per member (`<cluster>-<replset>-<n>`), overrides of the host, priority,
tags and horizons in the replica set configuration.

Its fields are described once, on the [map<string, KubernetesPerconaMongodbApiReplsetOverride>](dev.planton.kubernetes.KubernetesPerconaMongodbApiReplsetOverride.md) page.

### primaryPreferTagSelector

`map<string, string>`

Member tags that mark the members preferred as primary.

### env

[`[]KubernetesCoreV1ApiEnvVar`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md)

Environment variables for the group's database container.

Its fields are described once, on the [[]KubernetesCoreV1ApiEnvVar](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md) page.

### envFrom

[`[]KubernetesCoreV1ApiEnvFromSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md)

ConfigMaps or Secrets whose keys become environment variables of the
group's database container.

Its fields are described once, on the [[]KubernetesCoreV1ApiEnvFromSource](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md) page.

- rule: Set exactly one of configMapRef, secretRef

### vpa

[`KubernetesPerconaMongodbApiComponentVPASpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiComponentVPASpec.md)

Overrides, for this group, the cluster-wide VPA settings under
`spec.vpa`.

Its fields are described once, on the [KubernetesPerconaMongodbApiComponentVPASpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiComponentVPASpec.md) page.

### search

[`KubernetesPerconaMongodbApiSearchReplsetOverride`](dev.planton.kubernetes.KubernetesPerconaMongodbApiSearchReplsetOverride.md)

Tech preview upstream. Overrides, for this replica set's mongot, the
cluster-wide `spec.search` settings.

Its fields are described once, on the [KubernetesPerconaMongodbApiSearchReplsetOverride](dev.planton.kubernetes.KubernetesPerconaMongodbApiSearchReplsetOverride.md) page.

### journalStorage

[`KubernetesPerconaMongodbApiStorageSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiStorageSpec.md)

Moves the WiredTiger journal to its own claim at `/data/db/journal`.
Turning it on for running members needs `updateStrategy: SmartUpdate` and
rolls them one at a time; it cannot be turned off, and only its size can
change later. Needs crVersion 1.24.0.

Its fields are described once, on the [KubernetesPerconaMongodbApiStorageSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiStorageSpec.md) page.

- rule: A dedicated volume's claim needs its size: set persistentVolumeClaim.resources.requests.storage.

### logStorage

[`KubernetesPerconaMongodbApiStorageSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiStorageSpec.md)

Moves mongod's logs to their own claim at `/data/db/logs`. Needs the log
collector. Turning it on or off for running members needs
`updateStrategy: SmartUpdate` and recreates the StatefulSet; data claims
are kept. Needs crVersion 1.24.0.

Its fields are described once, on the [KubernetesPerconaMongodbApiStorageSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiStorageSpec.md) page.

- rule: A dedicated volume's claim needs its size: set persistentVolumeClaim.resources.requests.storage.

## Used By

- KubernetesMongodb
