# KubernetesStigmer

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesStigmerSpec** installs Stigmer, the open-source AI agent
platform, on a Kubernetes cluster: the Stigmer operator (the
`stigmer-operator` Helm chart, oci://ghcr.io/stigmer/charts) and the one
`stigmer.ai/v1 Stigmer` resource it reconciles into a running install (the
server, the shared runner, Postgres through CloudNativePG, Temporal, the
front door, sign-in and per-session sandboxes, each only when declared).

WHY ONE KIND: Stigmer allows one operator and one Stigmer per cluster, and
the operator's version IS Stigmer's version (the resource has no version
field of its own). So the version is declared, upgraded and removed in the
one place the install is declared. A cluster already running Stigmer's
operator, or a Stigmer this kind did not declare, is refused before
anything is applied.

WHAT THE MODULES DO, in order: create the operator's namespace when asked;
install the chart; write the Secrets this spec gives values for (the model
key, the bucket's key pair, the database password, SMTP credentials, the
license, Temporal's key and certificates, extra secret settings) under the
exact key names the operator reads, and only the keys declared; check that
a restore has the encryption keys it needs; declare the Stigmer. Keys this
spec leaves unset are not rendered, so the operator's own defaults stay
authoritative.

DESTROY removes the Stigmer first, then waits, bounded, for the operator's
own cleanup (the bundled database and its volumes, the sandbox namespace,
and the prerequisites it installed: Agent Substrate, agent-sandbox, the
Barman Cloud plugin, CloudNativePG), then removes the Secrets and the
chart. If the operator cannot finish (no ready replica, or the wait runs
out), the destroy continues and prints what stays on the cluster and the
commands that remove it. The operator keeps three things on purpose: the
keys Secret `stigmer-keys` (so a backup stays restorable), the bucket's
archive, and an issued certificate. The chart keeps the `stigmers.stigmer.ai`
definition (`helm.sh/resource-policy: keep`).

KEEP THE KEYS: `stigmer-keys` holds the encryption key every stored secret
and every backup is sealed with. Deleting the Stigmer's namespace deletes
it, and with it the ability to read any backup. Save it outside the
cluster with `keys_export_command` (an output) before you delete the
namespace or the cluster.

Validated against Stigmer 0.3.2.

## Example

```yaml
# A complete install for the reference page and the e2e framework: the
# operator in its own namespace, files and backups in an S3-compatible
# bucket, a front door with a certificate cert-manager issues, the bundled
# sign-in with sign-up for one domain, and each session in a sandbox of its
# own. Every reference is written as a literal, as the e2e manifest must be.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesStigmer
metadata:
  name: stigmer
spec:
  namespace:
    value: stigmer
  version: 0.3.2
  operator:
    namespace:
      value: stigmer-system
    create_namespace: true
    resources:
      requests:
        cpu: 50m
        memory: 128Mi
      limits:
        memory: 512Mi
    log_level: info
  owner:
    email: owner@acme.example
    name: Priya
  server:
    resources:
      requests:
        cpu: 500m
        memory: 1Gi
    storage:
      size: 5Gi
    help:
      url: https://help.acme.example/stigmer
      label: Ask the platform team
    internal_accounts:
      - "*@acme.example"
  runner:
    model:
      keys:
        anthropic_api_key: sk-ant-example-not-a-real-key
  database:
    bundled:
      instances: 2
      storage:
        size: 20Gi
      backup:
        schedule: "0 0 2 * * *"
        retention: 30d
  object_store:
    s3:
      bucket:
        value: stigmer
      endpoint:
        value: http://seaweedfs-s3.storage.svc.cluster.local:8333
      credentials:
        access_key:
          access_key_id: stigmer
          secret_access_key: example-secret-access-key
  ingress:
    hostname: stigmer.acme.example
    class_name: nginx
    annotations:
      nginx.ingress.kubernetes.io/backend-protocol: GRPC
    tls:
      issuer:
        name:
          value: letsencrypt
        kind: ClusterIssuer
  identity:
    bundled:
      sign_up_email_domains:
        - acme.example
      smtp:
        host: smtp.acme.example
        from: stigmer@acme.example
        starttls: true
        credentials:
          login:
            username: stigmer
            password: example-smtp-password
  sandboxes:
    driver: agentSandbox
    idle_seconds: 300
    agent_sandbox:
      egress_allow_cidrs:
        - 10.20.0.0/16
  prerequisites:
    postgres_operator: auto
    postgres_backup_plugin: auto
    agent_sandbox: auto
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.version` | `string` | yes |  |  |
| `spec.operator` | `KubernetesStigmerOperator` | yes |  |  |
| `spec.operator.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.operator.createNamespace` | `bool` |  |  |  |
| `spec.operator.imageRepository` | `string` |  |  |  |
| `spec.operator.imagePullPolicy` | `string` |  |  |  |
| `spec.operator.imagePullSecrets` | `[]string` |  |  |  |
| `spec.operator.replicas` | `int32` |  |  |  |
| `spec.operator.resources` | [`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `spec.operator.logLevel` | `string` |  |  |  |
| `spec.operator.nodeSelector` | `map<string, string>` |  |  |  |
| `spec.operator.tolerations` | [`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) |  |  |  |
| `spec.image` | `KubernetesStigmerImage` |  |  |  |
| `spec.image.registry` | `string` |  |  |  |
| `spec.image.pullPolicy` | `string` |  |  |  |
| `spec.image.pullSecrets` | `[]string` |  |  |  |
| `spec.owner` | `KubernetesStigmerOwner` |  |  |  |
| `spec.owner.email` | `string` | yes |  |  |
| `spec.owner.name` | `string` |  |  |  |
| `spec.server` | `KubernetesStigmerServer` |  |  |  |
| `spec.server.resources` | [`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `spec.server.storage` | `KubernetesStigmerVolume` |  |  |  |
| `spec.server.storage.size` | `string` |  |  |  |
| `spec.server.storage.storageClassName` | `string` |  |  |  |
| `spec.server.artifacts` | `KubernetesStigmerVolume` |  |  |  |
| `spec.server.artifacts.size` | `string` |  |  |  |
| `spec.server.artifacts.storageClassName` | `string` |  |  |  |
| `spec.server.help` | `KubernetesStigmerHelp` |  |  |  |
| `spec.server.help.url` | `string` | yes |  |  |
| `spec.server.help.label` | `string` |  |  |  |
| `spec.server.internalAccounts` | `[]string` |  |  |  |
| `spec.server.allowUnauthenticatedExposure` | `bool` |  |  |  |
| `spec.server.egress` | `KubernetesStigmerServerEgress` |  |  |  |
| `spec.server.egress.fenced` | `bool` |  |  |  |
| `spec.server.egress.allowCidrs` | `[]string` |  |  |  |
| `spec.server.extraEnv` | [`ContainerEnv`](../../../_docs/types/dev.planton.kubernetes.ContainerEnv.md) |  |  |  |
| `spec.runner` | `KubernetesStigmerRunner` |  |  |  |
| `spec.runner.model` | `KubernetesStigmerModel` |  |  |  |
| `spec.runner.model.keys` | `KubernetesStigmerModelKeys` |  |  |  |
| `spec.runner.model.keys.anthropicApiKey` | `string` (sensitive) |  |  |  |
| `spec.runner.model.keys.anthropicBaseUrl` | `string` |  |  |  |
| `spec.runner.model.keys.openaiApiKey` | `string` (sensitive) |  |  |  |
| `spec.runner.model.keys.anthropicFoundryApiKey` | `string` (sensitive) |  |  |  |
| `spec.runner.model.keys.awsBearerTokenBedrock` | `string` (sensitive) |  |  |  |
| `spec.runner.model.existingSecretName` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.runner.resources` | [`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `spec.runner.storage` | `KubernetesStigmerVolume` |  |  |  |
| `spec.runner.storage.size` | `string` |  |  |  |
| `spec.runner.storage.storageClassName` | `string` |  |  |  |
| `spec.runner.extraEnv` | [`ContainerEnv`](../../../_docs/types/dev.planton.kubernetes.ContainerEnv.md) |  |  |  |
| `spec.database` | `KubernetesStigmerDatabase` |  |  |  |
| `spec.database.bundled` | `KubernetesStigmerBundledPostgres` |  |  |  |
| `spec.database.bundled.instances` | `int32` |  | `1` |  |
| `spec.database.bundled.storage` | `KubernetesStigmerVolume` |  |  |  |
| `spec.database.bundled.storage.size` | `string` |  |  |  |
| `spec.database.bundled.storage.storageClassName` | `string` |  |  |  |
| `spec.database.bundled.resources` | [`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `spec.database.bundled.backup` | `KubernetesStigmerPostgresBackup` |  |  |  |
| `spec.database.bundled.backup.schedule` | `string` |  |  |  |
| `spec.database.bundled.backup.retention` | `string` |  |  |  |
| `spec.database.bundled.recoverFrom` | `KubernetesStigmerRecoverFrom` |  |  |  |
| `spec.database.bundled.recoverFrom.serverName` | `string` | yes |  |  |
| `spec.database.bundled.recoverFrom.targetTime` | `string` |  |  |  |
| `spec.database.external` | `KubernetesStigmerExternalPostgres` |  |  |  |
| `spec.database.external.host` | `string \| valueFrom` | yes |  | KubernetesPostgres (`status.outputs.rw_service`) |
| `spec.database.external.port` | `int32` |  | `5432` |  |
| `spec.database.external.user` | `string` | yes |  |  |
| `spec.database.external.database` | `string` |  | `stigmer` |  |
| `spec.database.external.password` | `KubernetesStigmerPassword` | yes |  |  |
| `spec.database.external.password.value` | `string` (sensitive) |  |  |  |
| `spec.database.external.password.existingSecret` | `KubernetesStigmerPostgresPasswordSecret` |  |  |  |
| `spec.database.external.password.existingSecret.name` | `string \| valueFrom` | yes |  | KubernetesPostgres (`status.outputs.password_secret.name`) |
| `spec.database.external.password.existingSecret.key` | `string` |  | `password` |  |
| `spec.database.external.sslMode` | `string` |  |  |  |
| `spec.temporal` | `KubernetesStigmerTemporal` |  |  |  |
| `spec.temporal.bundled` | `KubernetesStigmerBundledTemporal` |  |  |  |
| `spec.temporal.bundled.resources` | [`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `spec.temporal.external` | `KubernetesStigmerExternalTemporal` |  |  |  |
| `spec.temporal.external.hostPort` | `string \| valueFrom` | yes |  | KubernetesTemporal (`status.outputs.frontend_endpoint`) |
| `spec.temporal.external.namespace` | `string` |  | `default` |  |
| `spec.temporal.external.tls` | `KubernetesStigmerTemporalTls` |  |  |  |
| `spec.temporal.external.tls.serverName` | `string` |  |  |  |
| `spec.temporal.external.tls.pem` | `KubernetesStigmerTemporalTlsPem` |  |  |  |
| `spec.temporal.external.tls.pem.caCertificate` | `string` |  |  |  |
| `spec.temporal.external.tls.pem.clientCertificate` | `string` |  |  |  |
| `spec.temporal.external.tls.pem.clientPrivateKey` | `string` (sensitive) |  |  |  |
| `spec.temporal.external.tls.existingSecret` | `KubernetesStigmerTemporalTlsSecret` |  |  |  |
| `spec.temporal.external.tls.existingSecret.name` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.temporal.external.tls.existingSecret.caKey` | `string` |  |  |  |
| `spec.temporal.external.tls.existingSecret.certificateKey` | `string` |  |  |  |
| `spec.temporal.external.tls.existingSecret.privateKeyKey` | `string` |  |  |  |
| `spec.temporal.external.apiKey` | `KubernetesStigmerSecretValue` |  |  |  |
| `spec.temporal.external.apiKey.value` | `string` (sensitive) |  |  |  |
| `spec.temporal.external.apiKey.existingSecret` | `KubernetesStigmerSecretKeyRef` |  |  |  |
| `spec.temporal.external.apiKey.existingSecret.name` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.temporal.external.apiKey.existingSecret.key` | `string` | yes |  |  |
| `spec.objectStore` | `KubernetesStigmerObjectStore` |  |  |  |
| `spec.objectStore.s3` | `KubernetesStigmerS3` | yes |  |  |
| `spec.objectStore.s3.bucket` | `string \| valueFrom` | yes |  | AwsS3Bucket (`status.outputs.bucket_id`) |
| `spec.objectStore.s3.region` | `string` |  | `us-east-1` |  |
| `spec.objectStore.s3.endpoint` | `string \| valueFrom` |  |  | KubernetesSeaweedFs (`status.outputs.s3_endpoint`) |
| `spec.objectStore.s3.credentials` | `KubernetesStigmerS3Credentials` | yes |  |  |
| `spec.objectStore.s3.credentials.accessKey` | `KubernetesStigmerS3AccessKey` |  |  |  |
| `spec.objectStore.s3.credentials.accessKey.accessKeyId` | `string` | yes |  |  |
| `spec.objectStore.s3.credentials.accessKey.secretAccessKey` | `string` (sensitive) | yes |  |  |
| `spec.objectStore.s3.credentials.existingSecretName` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.objectStore.s3.runnerEndpoint` | `string` |  |  |  |
| `spec.ingress` | `KubernetesStigmerIngress` |  |  |  |
| `spec.ingress.hostname` | `string` | yes |  |  |
| `spec.ingress.tls` | `KubernetesStigmerIngressTls` |  |  |  |
| `spec.ingress.tls.secretName` | `string` |  |  |  |
| `spec.ingress.tls.issuer` | `KubernetesStigmerIssuerRef` |  |  |  |
| `spec.ingress.tls.issuer.name` | `string \| valueFrom` | yes |  | KubernetesClusterIssuer (`status.outputs.cluster_issuer_name`) |
| `spec.ingress.tls.issuer.kind` | `string` |  |  |  |
| `spec.ingress.gateway` | `KubernetesStigmerGatewayRef` |  |  |  |
| `spec.ingress.gateway.name` | `string \| valueFrom` | yes |  | KubernetesGateway (`status.outputs.gateway_name`) |
| `spec.ingress.gateway.namespace` | `string \| valueFrom` |  |  | KubernetesGateway (`status.outputs.namespace`) |
| `spec.ingress.gateway.sectionName` | `string` |  |  |  |
| `spec.ingress.className` | `string` |  |  |  |
| `spec.ingress.annotations` | `map<string, string>` |  |  |  |
| `spec.ingress.serviceAnnotations` | `map<string, string>` |  |  |  |
| `spec.identity` | `KubernetesStigmerIdentity` |  |  |  |
| `spec.identity.bundled` | `KubernetesStigmerBundledIdentity` |  |  |  |
| `spec.identity.bundled.signUpEmailDomains` | `[]string` |  |  |  |
| `spec.identity.bundled.smtp` | `KubernetesStigmerSmtp` |  |  |  |
| `spec.identity.bundled.smtp.host` | `string` | yes |  |  |
| `spec.identity.bundled.smtp.port` | `int32` |  | `587` |  |
| `spec.identity.bundled.smtp.from` | `string` | yes |  |  |
| `spec.identity.bundled.smtp.starttls` | `bool` |  |  |  |
| `spec.identity.bundled.smtp.credentials` | `KubernetesStigmerSmtpCredentials` |  |  |  |
| `spec.identity.bundled.smtp.credentials.login` | `KubernetesStigmerSmtpLogin` |  |  |  |
| `spec.identity.bundled.smtp.credentials.login.username` | `string` | yes |  |  |
| `spec.identity.bundled.smtp.credentials.login.password` | `string` (sensitive) | yes |  |  |
| `spec.identity.bundled.smtp.credentials.existingSecretName` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.identity.oidc` | `KubernetesStigmerOidc` |  |  |  |
| `spec.identity.oidc.issuer` | `string` | yes |  |  |
| `spec.identity.oidc.audience` | `string` | yes |  |  |
| `spec.identity.oidc.consoleClientId` | `string` |  |  |  |
| `spec.identity.oidc.nativeClientId` | `string` |  |  |  |
| `spec.identity.oidc.discoveryUrl` | `string` |  |  |  |
| `spec.enterprise` | `KubernetesStigmerEnterprise` |  |  |  |
| `spec.enterprise.license` | `KubernetesStigmerSecretValue` | yes |  |  |
| `spec.enterprise.license.value` | `string` (sensitive) |  |  |  |
| `spec.enterprise.license.existingSecret` | `KubernetesStigmerSecretKeyRef` |  |  |  |
| `spec.enterprise.license.existingSecret.name` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.enterprise.license.existingSecret.key` | `string` | yes |  |  |
| `spec.enterprise.organizationCreators` | `[]string` |  |  |  |
| `spec.enterprise.accessHistoryRetentionDays` | `int32` |  |  |  |
| `spec.enterprise.outboundEgress` | `string` |  |  |  |
| `spec.sandboxes` | `KubernetesStigmerSandboxes` |  |  |  |
| `spec.sandboxes.driver` | `string` |  |  |  |
| `spec.sandboxes.idleSeconds` | `int32` |  |  |  |
| `spec.sandboxes.agentSandbox` | `KubernetesStigmerAgentSandbox` |  |  |  |
| `spec.sandboxes.agentSandbox.egressAllowCidrs` | `[]string` |  |  |  |
| `spec.sandboxes.substrate` | `KubernetesStigmerSubstrate` |  |  |  |
| `spec.sandboxes.substrate.workers` | `int32` |  | `1` |  |
| `spec.sandboxes.substrate.workerResources` | [`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `spec.sandboxes.substrate.workerNodeSelector` | `map<string, string>` |  |  |  |
| `spec.sandboxes.substrate.workerTolerations` | [`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) |  |  |  |
| `spec.sandboxes.substrate.sandboxCpuMillicores` | `int32` |  |  |  |
| `spec.sandboxes.substrate.sandboxMemoryMib` | `int32` |  |  |  |
| `spec.sandboxes.substrate.egressHttp` | `[]string` |  |  |  |
| `spec.prerequisites` | `KubernetesStigmerPrerequisites` |  |  |  |
| `spec.prerequisites.postgresOperator` | `string` |  |  |  |
| `spec.prerequisites.postgresBackupPlugin` | `string` |  |  |  |
| `spec.prerequisites.agentSandbox` | `string` |  |  |  |
| `spec.prerequisites.substrate` | `string` |  |  |  |
| `spec.upgradeWithoutBackupTo` | `string` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

The namespace the Stigmer lives in: its server, runner, database,
Temporal and Secrets, and the keys Secret the operator keeps. It must
already exist; this kind never creates or deletes it, because deleting it
would delete the encryption keys and make every backup unreadable. Give it
a KubernetesNamespace of its own, or name one you keep.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.version

`string` · required

The Stigmer version: the chart version, which is also the operator's and
the server's version (chart 0.3.2 runs Stigmer v0.3.2). Exact semver, at
0.3.1 or later: 0.3.0 was never published as a chart. There is no default
on purpose: a default that moved with catalog updates would upgrade a
running install on an ordinary re-apply. Moving it below the version the
server runs is refused before anything is applied, because Stigmer's
server refuses to start on a database a newer version migrated; go back by
restoring a backup instead. Released versions:
https://github.com/stigmer/stigmer/releases

- rule: version must be an exact Stigmer release such as "0.3.2": the chart, the operator and the server share it, and a range or a leading "v" names no chart
- rule: version must be 0.3.1 or later: Stigmer's operator chart starts at 0.3.1
- rule: {"required":true}

### spec.operator

`KubernetesStigmerOperator` · required

The operator: where it runs and how its chart is tuned.

- rule: {"required":true}

### spec.operator.namespace

`string | valueFrom` · required

The namespace the operator runs in ("stigmer-system" by convention).
Only the controller lives here; the Stigmer lives in `namespace`. To move
the operator to another namespace, destroy and re-create: an in-place
move is refused, because the release's cluster-wide objects and the kept
definition belong to the old one.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.operator.createNamespace

`bool`

When true, the operator's namespace is created before the chart is
installed and deleted with this resource. When false, it must already
exist (a KubernetesNamespace of its own, or one you keep for its quotas
and policies).

### spec.operator.imageRepository

`string`

The operator image repository, for a registry mirror. Empty = the
chart's own (ghcr.io/stigmer/stigmer-operator). The tag is always
`version`: the chart has no setting this kind exposes for it, because a
different tag would run a different Stigmer from the one declared.

### spec.operator.imagePullPolicy

`string`

When the kubelet pulls the operator image. Empty = the chart's own
(IfNotPresent).

- rule: {"string":{"in":["","Always","IfNotPresent","Never"]}}

### spec.operator.imagePullSecrets

`[]string`

Names of image-pull Secrets in the operator's namespace, for a private
mirror.

- rule: {"repeated":{"items":{"string":{"minLen":"1"}}}}

### spec.operator.replicas

`int32` · optional (explicit presence)

Operator replicas. Empty = the chart's own (1). More replicas are
leader-elected warm standbys that shorten the operator's own failover.

- rule: {"int32":{"gte":1}}

### spec.operator.resources

[`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

The operator container's requests and limits, by cpu, memory and
ephemeral-storage, the resources the operator chart sizes. Empty = the
chart's own (requests 50m and 128Mi, memory limit 512Mi).

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

- rule: operator.resources sizes the operator container by cpu, memory and ephemeral-storage, the resources its chart takes: remove any other name and any claims

### spec.operator.logLevel

`string`

The operator's log level. Empty = the chart's own (info).

- rule: {"string":{"in":["","info","debug"]}}

### spec.operator.nodeSelector

`map<string, string>`

Node selector for the operator pod.

### spec.operator.tolerations

[`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md)

Tolerations for the operator pod.

Its fields are described once, on the [[]KubernetesCoreV1ApiToleration](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) page.

- rule: A toleration with operator Exists matches any value, so it takes no value

### spec.image

`KubernetesStigmerImage`

Where Stigmer's own images (server, runner, sandboxes) are pulled from.
The tag is always `version`.

### spec.image.registry

`string`

The registry that holds every Stigmer image under its usual name.
Empty = Stigmer's own (ghcr.io/stigmer).

### spec.image.pullPolicy

`string`

When the kubelet pulls Stigmer's images. Empty = IfNotPresent.

- rule: {"string":{"in":["","Always","IfNotPresent","Never"]}}

### spec.image.pullSecrets

`[]string`

Names of image-pull Secrets in the Stigmer's namespace.

- rule: {"repeated":{"items":{"string":{"minLen":"1"}}}}

### spec.owner

`KubernetesStigmerOwner`

The person who runs this install. With sign-in on, they own the
organization (the bundled sign-in creates their account first); with it
off, every action is attributed to them. Required whenever the bundled
sign-in is on.

### spec.owner.email

`string` · required

The owner's sign-in address.

- rule: owner.email must be an email address
- rule: {"required":true}

### spec.owner.name

`string`

How the owner is shown.

### spec.server

`KubernetesStigmerServer`

The Stigmer server.

### spec.server.resources

[`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

The server container's requests and limits. Empty = the operator's
defaults. A request above its limit, or memory below what the server
needs, is refused by the operator in the install's status.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### spec.server.storage

`KubernetesStigmerVolume`

The server's own volume: the skill store and everything under its home
except artifacts. Empty = 5Gi on the cluster's default storage class.

### spec.server.storage.size

`string`

The claim's requested capacity, as a Kubernetes quantity (10Gi). Empty =
the operator's default for this volume.

- rule: size must be a Kubernetes quantity such as 10Gi

### spec.server.storage.storageClassName

`string`

The storage class the claim binds with. Empty = the cluster's default
class (some clusters, GKE 1.37 among them, have none: name one).

### spec.server.artifacts

`KubernetesStigmerVolume`

The volume the server writes artifacts to and the shared runner reads
them from, when no object_store is declared. Empty = 20Gi.

### spec.server.artifacts.size

`string`

The claim's requested capacity, as a Kubernetes quantity (10Gi). Empty =
the operator's default for this volume.

- rule: size must be a Kubernetes quantity such as 10Gi

### spec.server.artifacts.storageClassName

`string`

The storage class the claim binds with. Empty = the cluster's default
class (some clusters, GKE 1.37 among them, have none: name one).

### spec.server.help

`KubernetesStigmerHelp`

Where your people ask for help, shown in the console.

### spec.server.help.url

`string` · required

Where the link goes.

- rule: {"required":true}

### spec.server.help.label

`string`

The link's text.

### spec.server.internalAccounts

`[]string`

Your own team's sign-in addresses, each exact (sam@example.com) or with
one * (*@example.com), left out of the onboarding count.

### spec.server.allowUnauthenticatedExposure

`bool`

Says, on purpose, that an install with a front door signs nobody in:
everyone who reaches the hostname acts as the owner. Without it, a front
door brings the bundled sign-in.

### spec.server.egress

`KubernetesStigmerServerEgress`

Fences the server's own outbound calls. Off by default: a server reaches
an issuer or an MCP server on your private network, which a fence would
cut.

### spec.server.egress.fenced

`bool`

Lets the server reach only DNS, the Kubernetes API, what the install
runs (its database, Temporal, the bundled sign-in, Agent Substrate), the
bucket, the public internet and allow_cidrs.

### spec.server.egress.allowCidrs

`[]string`

Private ranges the fenced server may also reach, such as an external
database, Temporal, issuer or MCP server (10.20.0.0/16).

- rule: {"repeated":{"maxItems":"64","items":{"string":{"maxLen":"43","ipPrefix":true}}}}

### spec.server.extraEnv

[`ContainerEnv`](../../../_docs/types/dev.planton.kubernetes.ContainerEnv.md)

Extra settings for the server container. `variables` are written into
the server's spec; `secrets` are kept in a Secret this resource writes
(or read from your own) and reach the container by reference. A name the
operator sets itself is refused, so nothing here can silently undo the
declaration; `env_from` is not accepted, because Stigmer takes single
settings only.

Its fields are described once, on the [ContainerEnv](../../../_docs/types/dev.planton.kubernetes.ContainerEnv.md) page.

- rule: server.extra_env.env_from is not accepted: Stigmer takes single settings, so list each one under variables or secrets
- rule: server.extra_env.secrets cannot name where a value lives in your vault (remote_ref): Stigmer's extra settings are not delivered through external-secrets. Give the value or an organization secret ($secret/...), or a key of a Secret already on the cluster
- rule: a setting may be declared in server.extra_env.variables or server.extra_env.secrets, not both
- rule: server.extra_env names a setting Stigmer's operator sets from the declaration, and a second value would silently replace it: set it through its own field, or remove the entry. The operator sets ANTHROPIC_*, OPENAI_API_KEY, AWS_BEARER_TOKEN_BEDROCK, DATABASE_URL, PG*, S3_*, TEMPORAL_*, GRPC_PORT, ARTIFACT_*, SANDBOX_PROVISIONER_TYPE, SKILL_* and most STIGMER_* settings

### spec.runner

`KubernetesStigmerRunner`

The shared runner: the worker that runs agents beside the server, and
the model key agents call their model with.

### spec.runner.model

`KubernetesStigmerModel`

The key agents call their model with. Agents cannot run without one.

### spec.runner.model.keys

`KubernetesStigmerModelKeys`

The model provider's key, and optionally a gateway address.

- rule: runner.model.keys needs a key: anthropic_api_key, openai_api_key, anthropic_foundry_api_key or aws_bearer_token_bedrock (a gateway address alone signs no request)

### spec.runner.model.keys.anthropicApiKey

`string` · sensitive

An Anthropic API key (ANTHROPIC_API_KEY).

### spec.runner.model.keys.anthropicBaseUrl

`string`

A model gateway's address (ANTHROPIC_BASE_URL), for a proxy or gateway
that speaks Anthropic's API, such as http://models.ai.svc.cluster.local:8080.
It needs a key beside it.

- rule: anthropic_base_url must be an http or https URL

### spec.runner.model.keys.openaiApiKey

`string` · sensitive

An OpenAI API key (OPENAI_API_KEY).

### spec.runner.model.keys.anthropicFoundryApiKey

`string` · sensitive

An Anthropic-on-Microsoft-Foundry key (ANTHROPIC_FOUNDRY_API_KEY).

### spec.runner.model.keys.awsBearerTokenBedrock

`string` · sensitive

An Amazon Bedrock bearer token (AWS_BEARER_TOKEN_BEDROCK).

### spec.runner.model.existingSecretName

`string | valueFrom`

A Secret in the Stigmer's namespace holding the keys by Stigmer's own
names: ANTHROPIC_API_KEY, ANTHROPIC_BASE_URL, OPENAI_API_KEY,
ANTHROPIC_FOUNDRY_API_KEY or AWS_BEARER_TOKEN_BEDROCK.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.runner.resources

[`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

The runner container's requests and limits. Empty = the operator's
defaults. Only the shared runner has them: under a per-session sandbox
driver there is no shared runner, and they are refused.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### spec.runner.storage

`KubernetesStigmerVolume`

The runner's own volume: paused sessions, their approvals and agent
workspaces. Empty = 10Gi. Only the shared runner has one: under a
per-session sandbox driver it is refused.

### spec.runner.storage.size

`string`

The claim's requested capacity, as a Kubernetes quantity (10Gi). Empty =
the operator's default for this volume.

- rule: size must be a Kubernetes quantity such as 10Gi

### spec.runner.storage.storageClassName

`string`

The storage class the claim binds with. Empty = the cluster's default
class (some clusters, GKE 1.37 among them, have none: name one).

### spec.runner.extraEnv

[`ContainerEnv`](../../../_docs/types/dev.planton.kubernetes.ContainerEnv.md)

Extra settings for the runner container, as for the server. A name the
operator sets itself is refused; `env_from` is not accepted.

Its fields are described once, on the [ContainerEnv](../../../_docs/types/dev.planton.kubernetes.ContainerEnv.md) page.

- rule: runner.extra_env.env_from is not accepted: Stigmer takes single settings, so list each one under variables or secrets
- rule: runner.extra_env.secrets cannot name where a value lives in your vault (remote_ref): Stigmer's extra settings are not delivered through external-secrets. Give the value or an organization secret ($secret/...), or a key of a Secret already on the cluster
- rule: a setting may be declared in runner.extra_env.variables or runner.extra_env.secrets, not both
- rule: runner.extra_env names a setting Stigmer's operator sets from the declaration, and a second value would silently replace it: set it through its own field, or remove the entry. The operator sets ANTHROPIC_*, OPENAI_API_KEY, AWS_BEARER_TOKEN_BEDROCK, ARTIFACT_STORAGE_TYPE, LOCAL_ARTIFACT_PATH, MODE, TEMPORAL_NAMESPACE, TEMPORAL_SERVICE_ADDRESS, WORKSPACE_ROOT_DIR and the runner's STIGMER_* settings

### spec.database

`KubernetesStigmerDatabase`

Where Stigmer keeps its records. Unset: the operator runs Postgres for
you (through CloudNativePG, which it installs when missing).

### spec.database.bundled

`KubernetesStigmerBundledPostgres`

The Postgres the operator runs, through CloudNativePG.

### spec.database.bundled.instances

`int32` · optional (explicit presence)

Postgres instances: one primary, the rest standbys.

- default: `1`
- rule: {"int32":{"lte":5,"gte":1}}

### spec.database.bundled.storage

`KubernetesStigmerVolume`

Each instance's volume. Empty = 10Gi.

### spec.database.bundled.storage.size

`string`

The claim's requested capacity, as a Kubernetes quantity (10Gi). Empty =
the operator's default for this volume.

- rule: size must be a Kubernetes quantity such as 10Gi

### spec.database.bundled.storage.storageClassName

`string`

The storage class the claim binds with. Empty = the cluster's default
class (some clusters, GKE 1.37 among them, have none: name one).

### spec.database.bundled.resources

[`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

Each instance's requests and limits. Empty = the operator's defaults.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### spec.database.bundled.backup

`KubernetesStigmerPostgresBackup`

Backups. With object_store declared, the database archives every change
to the bucket from its first minute and takes a full backup on this
schedule; these settings tune that. Needs object_store, and cert-manager
on the cluster (the backup plugin needs it; nothing here installs it).

### spec.database.bundled.backup.schedule

`string`

When a full backup is taken: a six-field cron with seconds first, in
UTC. Empty = daily at 02:00 ("0 0 2 * * *").

- rule: backup.schedule is a six-field cron with seconds first, such as "0 0 2 * * *"

### spec.database.bundled.backup.retention

`string`

How long backups and the archive are kept: a number and d, w or m.
Empty = 30d.

- rule: backup.retention is a number and d, w or m, such as 30d

### spec.database.bundled.recoverFrom

`KubernetesStigmerRecoverFrom`

Creates the database from an archive in the bucket instead of empty.
Honored only when the database is created; on a running install it
changes nothing. A restore also needs the source install's keys Secret
in this namespace (see keys_export_command): without it the encryption
key would be minted fresh and the restored records unreadable, so this
resource refuses to declare the Stigmer until the keys are there.

### spec.database.bundled.recoverFrom.serverName

`string` · required

The archive's name in the bucket: the source install's backup server
name (its status.backup.serverName).

- rule: {"required":true}

### spec.database.bundled.recoverFrom.targetTime

`string`

The moment to restore to, in RFC 3339 (2026-11-20T08:00:00Z). Empty =
the newest moment the archive holds.

- rule: recover_from.target_time must be an RFC 3339 time such as 2026-11-20T08:00:00Z

### spec.database.external

`KubernetesStigmerExternalPostgres`

A Postgres you run. It needs your own Temporal (temporal.external) and
your own sign-in issuer when the install has a front door.

### spec.database.external.host

`string | valueFrom` · required

The server's address. Composes a KubernetesPostgres's read-write
Service; any reachable Postgres works as a literal.

- references: KubernetesPostgres (`status.outputs.rw_service`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesPostgres, name: <that resource's name>, fieldPath: status.outputs.rw_service}}

### spec.database.external.port

`int32` · optional (explicit presence)

The server's port.

- default: `5432`
- rule: {"int32":{"lte":65535,"gte":1}}

### spec.database.external.user

`string` · required

The role Stigmer signs in as. It must own `database`, where Stigmer
creates its schemas.

- rule: {"required":true}

### spec.database.external.database

`string` · optional (explicit presence)

The database Stigmer uses.

- default: `stigmer`

### spec.database.external.password

`KubernetesStigmerPassword` · required

The role's password: given here (this resource writes it into a Secret),
or read from a Secret in the Stigmer's namespace.

- rule: {"required":true}

### spec.database.external.password.value

`string` · sensitive

The password. This resource writes it into a Secret in the Stigmer's
namespace.

### spec.database.external.password.existingSecret

`KubernetesStigmerPostgresPasswordSecret`

A Secret in the Stigmer's namespace that holds it. Composes a
KubernetesPostgres's application credential Secret when the database
runs in the same namespace.

### spec.database.external.password.existingSecret.name

`string | valueFrom` · required

The Secret's name.

- references: KubernetesPostgres (`status.outputs.password_secret.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesPostgres, name: <that resource's name>, fieldPath: status.outputs.password_secret.name}}

### spec.database.external.password.existingSecret.key

`string` · optional (explicit presence)

The key holding the password.

- default: `password`

### spec.database.external.sslMode

`string`

libpq's sslmode for the connection. Empty = libpq's default (prefer).

- rule: {"string":{"in":["","disable","allow","prefer","require","verify-ca","verify-full"]}}

### spec.temporal

`KubernetesStigmerTemporal`

The workflow engine Stigmer's runs execute on. Unset: the operator runs
Temporal for you on the bundled database.

### spec.temporal.bundled

`KubernetesStigmerBundledTemporal`

The Temporal the operator runs on the bundled database.

### spec.temporal.bundled.resources

[`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

Requests and limits for each Temporal service (frontend, history,
matching, worker). Empty = the operator's defaults.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### spec.temporal.external

`KubernetesStigmerExternalTemporal`

A Temporal frontend you run.

### spec.temporal.external.hostPort

`string | valueFrom` · required

The frontend's gRPC address, host:port (an IPv6 address in brackets).
Composes a KubernetesTemporal's frontend endpoint.

- references: KubernetesTemporal (`status.outputs.frontend_endpoint`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesTemporal, name: <that resource's name>, fieldPath: status.outputs.frontend_endpoint}}

### spec.temporal.external.namespace

`string` · optional (explicit presence)

The Temporal namespace Stigmer's runs use.

- default: `default`

### spec.temporal.external.tls

`KubernetesStigmerTemporalTls`

TLS to the frontend. Without certificates named, the frontend's
certificate is checked against the system's trusted roots.

### spec.temporal.external.tls.serverName

`string`

The name the frontend's certificate is checked against, when it differs
from the host.

### spec.temporal.external.tls.pem

`KubernetesStigmerTemporalTlsPem`

The certificates, given here as PEM. This resource writes them into a
Secret in the Stigmer's namespace.

- rule: temporal.external.tls.pem: client_certificate and client_private_key go together; mutual TLS needs the certificate and its key

### spec.temporal.external.tls.pem.caCertificate

`string`

The CA that signed the frontend's certificate. Empty = the system's
trusted roots.

### spec.temporal.external.tls.pem.clientCertificate

`string`

The client certificate, for mutual TLS.

### spec.temporal.external.tls.pem.clientPrivateKey

`string` · sensitive

The client certificate's private key.

### spec.temporal.external.tls.existingSecret

`KubernetesStigmerTemporalTlsSecret`

A Secret in the Stigmer's namespace holding the certificates as PEM,
read by key.

- rule: temporal.external.tls.existing_secret: certificate_key and private_key_key go together; mutual TLS needs the certificate and its key

### spec.temporal.external.tls.existingSecret.name

`string | valueFrom` · required

The Secret's name.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.temporal.external.tls.existingSecret.caKey

`string`

The key of the CA that signed the frontend's certificate.

### spec.temporal.external.tls.existingSecret.certificateKey

`string`

The key of the client certificate, for mutual TLS.

### spec.temporal.external.tls.existingSecret.privateKeyKey

`string`

The key of the client certificate's private key.

### spec.temporal.external.apiKey

`KubernetesStigmerSecretValue`

The frontend's API key (Temporal Cloud, or a frontend with a JWT
authorizer). An API key implies TLS.

### spec.temporal.external.apiKey.value

`string` · sensitive

The value.

### spec.temporal.external.apiKey.existingSecret

`KubernetesStigmerSecretKeyRef`

A key in an existing Secret in the Stigmer's namespace.

### spec.temporal.external.apiKey.existingSecret.name

`string | valueFrom` · required

The Secret's name.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.temporal.external.apiKey.existingSecret.key

`string` · required

The key within the Secret.

- rule: {"required":true}

### spec.objectStore

`KubernetesStigmerObjectStore`

The bucket Stigmer keeps its files in: what a run stores beside its
record, Skills, and the database's archive. Declared, the server and the
runner share no disk, runners read and write files through short-lived
URLs without ever holding the bucket's keys, and the bundled database
archives to the bucket from its first minute. Unset: files live on a
volume the server and the shared runner share. Backups, restores and
per-session sandboxes all need it.

### spec.objectStore.s3

`KubernetesStigmerS3` · required

Any S3-compatible bucket: AWS S3, Cloudflare R2, SeaweedFS, MinIO, or
Google Cloud Storage through its S3 API (Agent Substrate's snapshots
need a store other than Cloud Storage, whose S3 API refuses them).

- rule: {"required":true}

### spec.objectStore.s3.bucket

`string | valueFrom` · required

The bucket's name (3 to 63 characters). Composes an AwsS3Bucket.

- references: AwsS3Bucket (`status.outputs.bucket_id`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: AwsS3Bucket, name: <that resource's name>, fieldPath: status.outputs.bucket_id}}

### spec.objectStore.s3.region

`string` · optional (explicit presence)

The bucket's region; R2 also accepts us-east-1.

- default: `us-east-1`

### spec.objectStore.s3.endpoint

`string | valueFrom`

The store's URL, such as https://<account>.r2.cloudflarestorage.com or
http://seaweedfs-s3.storage.svc.cluster.local:8333. Empty = AWS S3
itself. Composes a KubernetesSeaweedFs's S3 endpoint.

- references: KubernetesSeaweedFs (`status.outputs.s3_endpoint`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSeaweedFs, name: <that resource's name>, fieldPath: status.outputs.s3_endpoint}}

### spec.objectStore.s3.credentials

`KubernetesStigmerS3Credentials` · required

The bucket's access key, which the server and the database's backups
use; no runner ever holds it.

- rule: {"required":true}

### spec.objectStore.s3.credentials.accessKey

`KubernetesStigmerS3AccessKey`

The key pair. This resource writes it into a Secret under the names
Stigmer reads (ACCESS_KEY_ID, SECRET_ACCESS_KEY).

### spec.objectStore.s3.credentials.accessKey.accessKeyId

`string` · required

The access key id.

- rule: {"required":true}

### spec.objectStore.s3.credentials.accessKey.secretAccessKey

`string` · required · sensitive

The secret access key.

- rule: {"required":true}

### spec.objectStore.s3.credentials.existingSecretName

`string | valueFrom`

A Secret in the Stigmer's namespace that already holds the pair as
ACCESS_KEY_ID and SECRET_ACCESS_KEY.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.objectStore.s3.runnerEndpoint

`string`

The address runners reach the store at, when it is not `endpoint`: URLs
handed to runners are signed for it, since a signed URL's host is part
of its signature.

- rule: object_store.s3.runner_endpoint must be an http or https URL

### spec.ingress

`KubernetesStigmerIngress`

The front door: the one hostname people reach Stigmer at, for the
console, the API, sign-in and files. Unset: the install is reached by
port-forward (`port_forward_command`).

### spec.ingress.hostname

`string` · required

The one name people reach Stigmer at, on port 443 (the CLI and the
desktop app speak TLS to a server on 443).

- rule: {"required":true,"string":{"pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)+$"}}

### spec.ingress.tls

`KubernetesStigmerIngressTls`

An Ingress the cluster's controller serves, with its certificate.

### spec.ingress.tls.secretName

`string`

A TLS Secret in the Stigmer's namespace that you keep current.

### spec.ingress.tls.issuer

`KubernetesStigmerIssuerRef`

A cert-manager issuer that issues the certificate. cert-manager must
run on the cluster.

### spec.ingress.tls.issuer.name

`string | valueFrom` · required

The issuer's name. Composes a KubernetesClusterIssuer.

- references: KubernetesClusterIssuer (`status.outputs.cluster_issuer_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesClusterIssuer, name: <that resource's name>, fieldPath: status.outputs.cluster_issuer_name}}

### spec.ingress.tls.issuer.kind

`string`

ClusterIssuer (the default) or Issuer (in the Stigmer's namespace).

- rule: {"string":{"in":["","ClusterIssuer","Issuer"]}}

### spec.ingress.gateway

`KubernetesStigmerGatewayRef`

Routes on a Gateway the cluster runs, whose HTTPS listener for the
hostname holds the certificate. Stigmer never edits the Gateway.

### spec.ingress.gateway.name

`string | valueFrom` · required

The Gateway's name. Composes a KubernetesGateway.

- references: KubernetesGateway (`status.outputs.gateway_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesGateway, name: <that resource's name>, fieldPath: status.outputs.gateway_name}}

### spec.ingress.gateway.namespace

`string | valueFrom`

The Gateway's namespace. Empty = the Stigmer's namespace.

- references: KubernetesGateway (`status.outputs.namespace`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesGateway, name: <that resource's name>, fieldPath: status.outputs.namespace}}

### spec.ingress.gateway.sectionName

`string`

The listener the routes attach to.

### spec.ingress.className

`string`

The IngressClass that serves the front door (with `tls`).

### spec.ingress.annotations

`map<string, string>`

Annotations on the Ingress, for a controller that needs a hint to speak
gRPC to the server.

### spec.ingress.serviceAnnotations

`map<string, string>`

Annotations on the server's Service, for a controller that reads its
gRPC hint there (Traefik's
traefik.ingress.kubernetes.io/service.serversscheme: h2c).

### spec.identity

`KubernetesStigmerIdentity`

How people sign in. Unset on an install with a front door: the operator
runs the bundled sign-in. Unset on one without: the server signs nobody
in and every caller acts as the owner, which is safe only while the
install is reachable from inside the cluster.

### spec.identity.bundled

`KubernetesStigmerBundledIdentity`

The sign-in the operator runs beside Stigmer, at <hostname>/idp. The
owner's account is created with a one-time password
(`owner_password_command`).

- rule: sign-up for your email domains needs mail: without a verification email anyone could claim an address in the domain. Set identity.bundled.smtp

### spec.identity.bundled.signUpEmailDomains

`[]string`

The domains whose addresses may sign up once the owner has signed in,
such as acme.dev. Empty = only the owner signs in. Needs smtp, because
without a verification email anyone could claim an address.

- rule: {"repeated":{"items":{"string":{"pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)+$"}}}}

### spec.identity.bundled.smtp

`KubernetesStigmerSmtp`

The mail server the sign-in sends verification and password mail
through.

### spec.identity.bundled.smtp.host

`string` · required

The mail server's address.

- rule: {"required":true}

### spec.identity.bundled.smtp.port

`int32` · optional (explicit presence)

The mail server's port.

- default: `587`
- rule: {"int32":{"lte":65535,"gte":1}}

### spec.identity.bundled.smtp.from

`string` · required

The address mail is sent from.

- rule: identity.bundled.smtp.from must be an email address
- rule: {"required":true}

### spec.identity.bundled.smtp.starttls

`bool`

Upgrade the connection to TLS.

### spec.identity.bundled.smtp.credentials

`KubernetesStigmerSmtpCredentials`

The user name and password, when the mail server asks for them.

### spec.identity.bundled.smtp.credentials.login

`KubernetesStigmerSmtpLogin`

The user name and password. This resource writes them into a Secret
under the names Stigmer reads (username, password).

### spec.identity.bundled.smtp.credentials.login.username

`string` · required

The user name.

- rule: {"required":true}

### spec.identity.bundled.smtp.credentials.login.password

`string` · required · sensitive

The password.

- rule: {"required":true}

### spec.identity.bundled.smtp.credentials.existingSecretName

`string | valueFrom`

A Secret in the Stigmer's namespace with the keys username and
password.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.identity.oidc

`KubernetesStigmerOidc`

Your own OpenID Connect issuer. Its realm or tenant, the console and
native clients, the audience, the owner's account and sign-up are
yours to set up.

### spec.identity.oidc.issuer

`string` · required

The issuer's URL, exactly as its discovery document names it: https, or
plain http only for a loopback issuer.

- rule: identity.oidc.issuer must be an https URL (plain http is allowed only for a loopback issuer)
- rule: {"required":true}

### spec.identity.oidc.audience

`string` · required

The audience the issuer puts in Stigmer's tokens.

- rule: {"required":true}

### spec.identity.oidc.consoleClientId

`string`

The web console's client.

### spec.identity.oidc.nativeClientId

`string`

The desktop app's and the CLI's client.

### spec.identity.oidc.discoveryUrl

`string`

Where the server fetches the issuer's discovery document when it cannot
reach the issuer's public name from inside the cluster. The document
must still name `issuer`.

### spec.enterprise

`KubernetesStigmerEnterprise`

Stigmer Enterprise, under a license.

### spec.enterprise.license

`KubernetesStigmerSecretValue` · required

The license key you were sent. The server runs the Enterprise image and
verifies it at boot.

- rule: {"required":true}

### spec.enterprise.license.value

`string` · sensitive

The value.

### spec.enterprise.license.existingSecret

`KubernetesStigmerSecretKeyRef`

A key in an existing Secret in the Stigmer's namespace.

### spec.enterprise.license.existingSecret.name

`string | valueFrom` · required

The Secret's name.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.enterprise.license.existingSecret.key

`string` · required

The key within the Secret.

- rule: {"required":true}

### spec.enterprise.organizationCreators

`[]string`

The account ids (ida_ and 26 characters, as `stigmer auth whoami`
prints them) who may create an organization. Empty = anyone signed in.

### spec.enterprise.accessHistoryRetentionDays

`int32` · optional (explicit presence)

How long the access history is kept, in days. Empty = every entry is
kept.

- rule: {"int32":{"gte":1}}

### spec.enterprise.outboundEgress

`string`

Which addresses the server dials when it reaches a URL a person wrote.
Empty = strict.

- rule: {"string":{"in":["","strict","relaxed"]}}

### spec.sandboxes

`KubernetesStigmerSandboxes`

Where engineers' agents run: on the shared runner beside the server, or
each session in a sandbox of its own.

- rule: sandboxes.agent_sandbox tunes the agentSandbox driver: set sandboxes.driver to agentSandbox, or remove it
- rule: sandboxes.substrate tunes the substrate driver: set sandboxes.driver to substrate, or remove it

### spec.sandboxes.driver

`string`

Where each session runs: shared (every session on the shared runner
beside the server, one pod and one disk), agentSandbox (each session in a
pod of its own through agent-sandbox, agents.x-k8s.io) or substrate (each
session in an Agent Substrate actor, a gVisor sandbox on a pool of
workers, snapshotted to the bucket while it sleeps). Empty = shared. Both
per-session drivers need object_store, and the operator installs what
they run on.

- rule: {"string":{"in":["","shared","agentSandbox","substrate"]}}

### spec.sandboxes.idleSeconds

`int32` · optional (explicit presence)

How long a quiet sandbox stays awake before it sleeps; it wakes with its
files on the session's next message. Empty = the driver's own default.

- rule: {"int32":{"gte":30}}

### spec.sandboxes.agentSandbox

`KubernetesStigmerAgentSandbox`

Tunes the agentSandbox driver.

### spec.sandboxes.agentSandbox.egressAllowCidrs

`[]string`

Private ranges a sandbox may reach besides the server and the bucket,
such as a model gateway or an MCP server on your network. Sandboxes
always reach the server, the bucket, DNS and the public internet.

- rule: {"repeated":{"maxItems":"64","items":{"string":{"maxLen":"43","ipPrefix":true}}}}

### spec.sandboxes.substrate

`KubernetesStigmerSubstrate`

Tunes the substrate driver.

### spec.sandboxes.substrate.workers

`int32` · optional (explicit presence)

How many gVisor workers the pool keeps. Sessions beyond what they hold
wait for a free seat.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.sandboxes.substrate.workerResources

[`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

Each worker pod's requests and limits; the limits are the room every
sandbox on it shares.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### spec.sandboxes.substrate.workerNodeSelector

`map<string, string>`

Places the workers on matching nodes.

### spec.sandboxes.substrate.workerTolerations

[`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md)

Lets the workers run on tainted nodes.

Its fields are described once, on the [[]KubernetesCoreV1ApiToleration](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) page.

- rule: A toleration with operator Exists matches any value, so it takes no value

### spec.sandboxes.substrate.sandboxCpuMillicores

`int32` · optional (explicit presence)

Each sandbox's processor ceiling, in millicores. Empty = 2000.

- rule: {"int32":{"lte":999999,"gte":1}}

### spec.sandboxes.substrate.sandboxMemoryMib

`int32` · optional (explicit presence)

Each sandbox's memory ceiling, in MiB. Empty = 2048.

- rule: {"int32":{"gte":1}}

### spec.sandboxes.substrate.egressHttp

`[]string`

host:port addresses a sandbox may reach over plain HTTP, such as an
in-cluster model gateway (models.ai.svc.cluster.local:8080). Each host is
a DNS name of two or more labels, never an address. The server and the
bucket are added by the operator.

- rule: sandboxes.substrate.egress_http holds host:port addresses whose host is a DNS name of two or more labels, such as models.ai.svc.cluster.local:8080
- rule: {"repeated":{"maxItems":"64","items":{"string":{"maxLen":"259"}}}}

### spec.prerequisites

`KubernetesStigmerPrerequisites`

Which cluster-level operators Stigmer's operator may install when they
are missing. A copy someone else installed is always left alone.

### spec.prerequisites.postgresOperator

`string`

CloudNativePG, which runs the bundled Postgres.

- rule: {"string":{"in":["","auto","skip"]}}

### spec.prerequisites.postgresBackupPlugin

`string`

CloudNativePG's Barman Cloud plugin, which backs the bundled Postgres up
to the bucket. It needs cert-manager, which nothing here installs.

- rule: {"string":{"in":["","auto","skip"]}}

### spec.prerequisites.agentSandbox

`string`

agent-sandbox's controller, which runs the agentSandbox driver's pods.

- rule: {"string":{"in":["","auto","skip"]}}

### spec.prerequisites.substrate

`string`

Agent Substrate's control plane, which runs the substrate driver's
actors.

- rule: {"string":{"in":["","auto","skip"]}}

### spec.upgradeWithoutBackupTo

`string`

Lets one upgrade proceed without the backup the operator takes first.
With backups on, the operator backs the database up before it rolls the
server to a new version, and holds the upgrade while that backup fails.
Set this to the same value as `version` to release that one held upgrade
without a backup (it becomes the `stigmer.ai/upgrade-without-backup`
annotation). It must equal `version`: remove it after the upgrade, so the
next upgrade is backed up again.

- rule: upgrade_without_backup_to must be an exact Stigmer release such as "0.3.2"

## Validation Rules

- `spec.upgrade_without_backup_to.matches_version`: upgrade_without_backup_to releases the upgrade to version without a backup, so it must equal version; remove it once the upgrade is done, so the next one is backed up
- `spec.operator_namespace.not_created_in_stigmer_namespace`: operator.create_namespace creates operator.namespace and deletes it on destroy, and namespace names the same namespace, where the encryption keys live: deleting it would make every backup unreadable. Install the operator in a namespace of its own (stigmer-system by convention), or turn operator.create_namespace off
- `spec.database.external_needs_temporal_external`: database.external names your own Postgres, and Stigmer's operator does not create Temporal's databases on a Postgres it does not run: bring your own Temporal too (temporal.external), or let the operator run the database
- `spec.enterprise.needs_oidc`: Stigmer Enterprise signs every caller in, and a licensed server refuses to boot without sign-in: set identity.oidc
- `spec.enterprise.temporal_must_authenticate`: under a Stigmer Enterprise license, temporal.external must authenticate: whoever reaches a plaintext Temporal can start work on the runner's queue, and a licensed install serves many organizations. Set temporal.external.tls or temporal.external.api_key
- `spec.enterprise.needs_per_session_sandboxes`: a licensed Stigmer runs each session in a sandbox of its own, and refuses to run sessions side by side on the shared runner: set sandboxes.driver to agentSandbox or substrate
- `spec.database.backup_needs_object_store`: the database's backups and restores live in the bucket: declare object_store to use database.bundled.backup or database.bundled.recover_from
- `spec.server.artifacts_without_object_store`: server.artifacts sizes the artifacts volume, and an install with object_store keeps its artifacts in the bucket instead: remove server.artifacts
- `spec.identity.bundled_needs_ingress`: the bundled sign-in serves people's browsers at the front door: declare ingress with the hostname they reach Stigmer at
- `spec.owner.required_with_bundled_sign_in`: the bundled sign-in creates the owner's account first, so an exposed install needs owner.email; or name your own issuer in identity.oidc
- `spec.database.external_without_bundled_sign_in`: the bundled sign-in keeps its accounts on the bundled database, and database.external names your own: sign people in with your own issuer (identity.oidc), or let the operator run the database
- `spec.server.unauthenticated_exposure_without_identity`: server.allow_unauthenticated_exposure exposes the install with sign-in off, and identity turns sign-in on: keep one
- `spec.sandboxes.per_session_needs_object_store`: a sandbox on any node reads and writes a run's files through the bucket, never through a shared disk: declare object_store to run agents in per-session sandboxes
- `spec.runner.sizes_need_the_shared_runner`: runner.resources and runner.storage size the shared runner, and a per-session sandbox driver runs every session in a sandbox of its own, with no shared runner: remove them

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesStigmer, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | The namespace the Stigmer lives in. |
| `status.outputs.operator_namespace` | `string` | The namespace the operator runs in. |
| `status.outputs.operator_release` | `string` | The operator's Helm release ("stigmer-operator"). |
| `status.outputs.server_endpoint` | `string` | The server's in-cluster gRPC and console address, http://stigmer.<namespace>.svc.cluster.local:7234: what an in-cluster client or a gateway points at. |
| `status.outputs.artifacts_endpoint` | `string` | The server's in-cluster files address (port 7235), for artifacts kept on a volume. |
| `status.outputs.url` | `string` | Where people open Stigmer: https://<hostname> with a front door, or http://localhost:7234 through port_forward_command without one. |
| `status.outputs.port_forward_command` | `string` | The command that opens the server on this machine (ports 7234 and 7235). |
| `status.outputs.status_command` | `string` | The command that shows the install's phase, version and the one sentence that explains it. |
| `status.outputs.owner_password_command` | `string` | The command that reads the owner's one-time password, when the bundled sign-in is on; empty otherwise. |
| `status.outputs.keys_secret` | `string` | The Secret holding the install's encryption keys ("stigmer-keys"). Every backup is sealed with them; the operator keeps the Secret when the Stigmer is deleted. |
| `status.outputs.keys_export_command` | `string` | The command that saves the keys Secret to a file. Keep that file outside the cluster: a restore into a new cluster applies it before the Stigmer is declared. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.operator.namespace` | KubernetesNamespace | `spec.name` |
| `spec.runner.model.existingSecretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.database.external.host` | KubernetesPostgres | `status.outputs.rw_service` |
| `spec.database.external.password.existingSecret.name` | KubernetesPostgres | `status.outputs.password_secret.name` |
| `spec.temporal.external.hostPort` | KubernetesTemporal | `status.outputs.frontend_endpoint` |
| `spec.temporal.external.tls.existingSecret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.temporal.external.apiKey.existingSecret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.objectStore.s3.bucket` | AwsS3Bucket | `status.outputs.bucket_id` |
| `spec.objectStore.s3.endpoint` | KubernetesSeaweedFs | `status.outputs.s3_endpoint` |
| `spec.objectStore.s3.credentials.existingSecretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.ingress.tls.issuer.name` | KubernetesClusterIssuer | `status.outputs.cluster_issuer_name` |
| `spec.ingress.gateway.name` | KubernetesGateway | `status.outputs.gateway_name` |
| `spec.ingress.gateway.namespace` | KubernetesGateway | `status.outputs.namespace` |
| `spec.identity.bundled.smtp.credentials.existingSecretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.enterprise.license.existingSecret.name` | KubernetesSecret | `status.outputs.secret_name` |

## See Also

- [Overview](../README.md)
