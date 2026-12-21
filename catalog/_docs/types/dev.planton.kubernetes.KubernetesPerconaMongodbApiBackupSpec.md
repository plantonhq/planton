# KubernetesPerconaMongodbApiBackupSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupSpec is the cluster's backups through
Percona Backup for MongoDB (PBM): where they go, when they run, and
point-in-time recovery. A backup agent (pbm-agent) runs beside every member
that holds data. Faithful to upstream BackupSpec.

Taking one backup now is a PerconaServerMongoDBBackup; restoring is a
KubernetesMongodbRestore.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` | yes |  |  |
| `annotations` | `map<string, string>` |  |  |  |
| `labels` | `map<string, string>` |  |  |  |
| `storages` | [`map<string, KubernetesPerconaMongodbApiBackupStorageSpec>`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageSpec.md) |  |  |  |
| `image` | `string` |  | `percona/percona-backup-mongodb:2.17.1` |  |
| `tasks` | [`[]KubernetesPerconaMongodbApiBackupTaskSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTaskSpec.md) |  |  |  |
| `serviceAccountName` | `string` |  |  |  |
| `podSecurityContext` | [`KubernetesCoreV1ApiPodSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) |  |  |  |
| `containerSecurityContext` | [`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `resources` | [`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `runtimeClassName` | `string` |  |  |  |
| `pitr` | [`KubernetesPerconaMongodbApiPITRSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPITRSpec.md) |  |  |  |
| `configuration` | [`KubernetesPerconaMongodbApiBackupConfig`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupConfig.md) |  |  |  |
| `volumeMounts` | [`[]KubernetesCoreV1ApiVolumeMount`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeMount.md) |  |  |  |
| `startingDeadlineSeconds` | `int64` |  |  |  |
| `hookScript` | [`KubernetesPerconaMongodbApiHookScriptSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiHookScriptSpec.md) |  |  |  |
| `livenessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `readinessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |

## Field Details

### enabled

`bool` · required · optional (explicit presence)

Runs the backup agents. Storages and tasks have no effect without it.

- rule: {"required":true}

### annotations

`map<string, string>`

Annotations on the backup jobs' pods.

### labels

`map<string, string>`

Labels on the backup jobs' pods.

### storages

[`map<string, KubernetesPerconaMongodbApiBackupStorageSpec>`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageSpec.md)

The storages backups go to, by name (the name tasks and restores use).
With more than one, mark exactly one `main`. At most 64.

Its fields are described once, on the [map<string, KubernetesPerconaMongodbApiBackupStorageSpec>](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageSpec.md) page.

- rule: A storage's type names the block it uses: set the s3, gcs, azure, minio, oss, oci or filesystem block that matches type, and no other.
- rule: The operator refuses an s3 storage on storage.googleapis.com. Use type gcs instead: with keyless: true on GKE Workload Identity, or a credentialsSecret holding a service account key.

### image

`string`

The Percona Backup for MongoDB image. Operator 1.24.0 ships with PBM
2.17.1.

- default: `percona/percona-backup-mongodb:2.17.1`

### tasks

[`[]KubernetesPerconaMongodbApiBackupTaskSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTaskSpec.md)

Scheduled backups: each a cron schedule, a storage and a type.

Its fields are described once, on the [[]KubernetesPerconaMongodbApiBackupTaskSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTaskSpec.md) page.

### serviceAccountName

`string`

Unused from crVersion 1.15.0: the backup agent runs in the member's pod,
as the pod group's ServiceAccount (each group's `serviceAccountName`).
Kept so a manifest written for an older crVersion still applies.

### podSecurityContext

[`KubernetesCoreV1ApiPodSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md)

The pod security context of the backup jobs' pods.

Its fields are described once, on the [KubernetesCoreV1ApiPodSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) page.

### containerSecurityContext

[`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

The security context of the backup agent container.

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### resources

[`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

CPU and memory requests and limits for the backup agent container.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### runtimeClassName

`string` · optional (explicit presence)

The RuntimeClass of the backup jobs' pods.

### pitr

[`KubernetesPerconaMongodbApiPITRSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPITRSpec.md)

Point-in-time recovery: the agents stream the oplog to the main storage
between backups, so a restore can stop at any second.

Its fields are described once, on the [KubernetesPerconaMongodbApiPITRSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiPITRSpec.md) page.

### configuration

[`KubernetesPerconaMongodbApiBackupConfig`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupConfig.md)

PBM's own tuning for backups and restores.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupConfig](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupConfig.md) page.

### volumeMounts

[`[]KubernetesCoreV1ApiVolumeMount`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeMount.md)

Extra volume mounts for the backup agent container, from the member pod's
volumes.

Its fields are described once, on the [[]KubernetesCoreV1ApiVolumeMount](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeMount.md) page.

### startingDeadlineSeconds

`int64` · optional (explicit presence)

Seconds a scheduled backup may wait to start before it is marked failed.

### hookScript

[`KubernetesPerconaMongodbApiHookScriptSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiHookScriptSpec.md)

A script the operator runs in the backup agent container before it
starts.

Its fields are described once, on the [KubernetesPerconaMongodbApiHookScriptSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiHookScriptSpec.md) page.

### livenessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

LivenessProbe overrides the default liveness probe of the backup-agent
container. When not set the backup-agent container has no liveness probe.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### readinessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

ReadinessProbe sets a readiness probe for the backup-agent container.
When not set the backup-agent container has no readiness probe.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

## Used By

- KubernetesMongodb
