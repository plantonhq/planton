# KubernetesPlantonPlatform

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesPlantonPlatformSpec** declares a self-hosted Planton
platform — control plane, web console, identity server (Keycloak),
PostgreSQL (CloudNativePG), cache, workflow engine (Temporal), secrets
manager (OpenBAO), and an in-cluster deployment runner — as a
`PlantonPlatform` custom resource that the Planton operator reconciles.

PREREQUISITE: the Planton operator must be installed first (declare a
KubernetesPlantonOperator resource). One operator serves EVERY platform
on the cluster; each platform lives in its own namespace with its own
URL, identity server, and databases.

ZERO-CONFIG BY DESIGN: `version` is the only required choice. A
version-only platform serves console, API, and sign-in on one origin
through a built-in gateway reachable with a single `kubectl
port-forward` (the exact command is this resource's
`port_forward_command` output), and the console's first visitor becomes
the admin using a setup code read from a Secret (the
`setup_code_command` output). Everything else — a real hostname and
TLS, storage classes and sizes, workload identity for the runner —
is opt-in refinement of a working platform.

VERSION IS A DELIBERATE CHOICE, ALWAYS: the field is required and never
defaulted, because a default that moved with catalog updates would
silently upgrade a running platform — databases and all — on an
ordinary re-apply. Upgrades are a one-line edit of this field.

SPEC SURFACE AND OPERATOR VERSION: this spec models the PlantonPlatform
schema as of the catalog release. A newer operator may accept fields
this catalog does not model yet — reach them by updating the catalog,
or through the `planton` umbrella Helm chart, whose values pass the
platform spec through verbatim.

DESTROY BEHAVIOR: deleting the resource deletes the platform — every
workload, Service, Secret, and volume the operator created is
owner-referenced to this declaration and garbage-collected by
Kubernetes (so teardown completes even when the operator itself is
already gone), and the database layer removes its volumes and
credentials together — no orphaned volume holds a password a reinstall
cannot match. Two residues are known: build caches and workflow
volumes can survive in the namespace (deleting the namespace, automatic
when this resource owned it via create_namespace, sweeps them), and the
platform's namespace-qualified token-review ClusterRole/Binding
lingers inert (its subject ServiceAccount is deleted with the
platform) until an operator release adds the janitor. Cluster-shared
sub-operators (CloudNativePG, Tekton) deliberately stay — sibling
platforms may ride them.

## Example

```yaml
# Full-surface hack manifest for the offline plan/preview proofs — every
# typed field exercised with realistic values. DELIBERATELY NOT a live
# scenario: this shape declares a real cluster's fittings (a `gp3`
# StorageClass, an nginx IngressClass, a Let's Encrypt ClusterIssuer, a
# license Secret), none of which exist on the lane's single-node kind
# cluster, so a live run here could only fail for reasons that say nothing
# about the platform. The zero-config `scenarios/minimal.yaml` is the live
# install proof; the full surface earns its live proof on a cluster that
# has these fittings.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesPlantonPlatform
metadata:
  name: planton
spec:
  namespace:
    value: planton
  create_namespace: true
  version: v0.0.140
  license:
    secret_key_ref:
      name: planton-license
      key: key
  storage:
    storage_class_name: gp3
    size: 20Gi
  database:
    postgresql:
      replicas: 2
      storage_size: 20Gi
      # The platform's own database archives to a Cloudflare R2 bucket. The
      # values here are placeholders in the right shape (an offline plan
      # cannot resolve a reference); the real declaration is BY REFERENCE
      # to the bucket and token resources — see presets/06-backups-to-r2.yaml.
      backup:
        object_store:
          destination_path: s3://planton-backups/planton
          r2:
            account_id:
              value: 0123456789abcdef0123456789abcdef
            jurisdiction:
              value: default
            credentials:
              access_key_id:
                value: replace-with-the-token-id
              secret_access_key:
                value: replace-with-the-token-secret
        retention_policy: 30d
        schedule: "0 0 2 * * *"
      # A limit raised alone keeps the operator's default requests.
      resources:
        limits:
          memory: 4Gi
    redis:
      storage_size: 2Gi
      # The dataset ceiling stays under the store's raised limit.
      max_memory: 1536mb
      resources:
        limits:
          memory: 2Gi
  ingress:
    enabled: true
    hostname: planton.example.com
    ingress_class_name: nginx
    annotations:
      nginx.ingress.kubernetes.io/proxy-body-size: 64m
    tls:
      issuer:
        name: letsencrypt
        kind: ClusterIssuer
    reachability: public
  gateway:
    local_port: 8080
  email:
    from:
      address: no-reply@planton.example.com
      name: Planton
    reply_to: it-help@example.com
    smtp:
      host: smtp.office365.com
      port: 587
      security: starttls
      credentials_secret_name: planton-email
      ca_bundle_secret_ref:
        name: corp-ca
        key: ca.crt
  identity:
    realm: planton
    admin_email: admin@example.com
  bootstrap:
    organization:
      slug: acme
      name: Acme Corp
    environment:
      slug: production
      name: Production
    admins:
      - platform-team@example.com
    secret_backend:
      type: platform
  runner:
    enabled: true
    storage_size: 4Gi
    service_account_annotations:
      eks.amazonaws.com/role-arn: arn:aws:iam::123456789012:role/planton-runner
  build:
    enabled: true
  vault:
    enabled: true
    # The vault's data rides the database backup above; what opens the
    # restored vault is declared here. On EKS the seal is an AWS KMS key
    # reached keyless through IRSA on the vault's own ServiceAccount
    # (`planton-openbao`), and the keys Secret is one you own, so a
    # platform destroy leaves the break-glass standing.
    auto_unseal:
      aws_kms:
        region: us-east-1
        kms_key_id: alias/planton-vault-unseal
    init_secret_name: planton-vault-keys
    service_account_annotations:
      eks.amazonaws.com/role-arn: arn:aws:iam::123456789012:role/planton-vault-unseal
  components:
    graph:
      enabled: true
      storage_size: 10Gi
  prerequisites:
    postgres_operator: auto
    tekton_pipelines: auto
    postgres_backup_plugin: auto
  control_plane:
    resources:
      limits:
        memory: 8Gi
    replicas: 1
  console:
    replicas: 1
  temporal:
    history:
      resources:
        requests:
          cpu: 250m
          memory: 512Mi
  # The company's enterprise server first, with one App for the whole
  # install and all three of its Secret key references; github.com second,
  # where teams bring their own App. host_login lets connections use a
  # token in the control plane's own environment.
  github:
    hosts:
      - host: github.example.com
        app:
          client_id: Iv1.8a61f9b3a7aba766
          private_key_secret_ref:
            name: planton-github-app
            key: private-key.pem
          webhook_secret_ref:
            name: planton-github-app
            key: webhook-secret
          client_secret_ref:
            name: planton-github-app
            key: client-secret
        webhooks: reachable
      - host: github.com
    host_login: true
  observability:
    otlp_http_endpoint:
      value: http://cluster-traces-collector.observability.svc.cluster.local:4318
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.version` | `string` | yes |  |  |
| `spec.license` | `KubernetesPlantonPlatformLicense` |  |  |  |
| `spec.license.key` | `string` (sensitive) |  |  |  |
| `spec.license.secretKeyRef` | `KubernetesPlantonPlatformSecretKeyRef` |  |  |  |
| `spec.license.secretKeyRef.name` | `string` | yes |  |  |
| `spec.license.secretKeyRef.key` | `string` | yes |  |  |
| `spec.storage` | `KubernetesPlantonPlatformStorage` |  |  |  |
| `spec.storage.storageClassName` | `string` |  |  |  |
| `spec.storage.size` | `string` |  |  |  |
| `spec.database` | `KubernetesPlantonPlatformDatabase` |  |  |  |
| `spec.database.postgresql` | `KubernetesPlantonPlatformPostgresql` |  |  |  |
| `spec.database.postgresql.replicas` | `int32` |  | `1` |  |
| `spec.database.postgresql.storageSize` | `string` |  |  |  |
| `spec.database.postgresql.storageClassName` | `string` |  |  |  |
| `spec.database.postgresql.backup` | `KubernetesPlantonPlatformPostgresqlBackup` |  |  |  |
| `spec.database.postgresql.backup.objectStore` | `KubernetesPlantonPlatformObjectStore` | yes |  |  |
| `spec.database.postgresql.backup.objectStore.destinationPath` | `string` | yes |  |  |
| `spec.database.postgresql.backup.objectStore.s3` | `KubernetesPlantonPlatformS3ObjectStore` |  |  |  |
| `spec.database.postgresql.backup.objectStore.s3.region` | `string` |  |  |  |
| `spec.database.postgresql.backup.objectStore.s3.endpointUrl` | `string` |  |  |  |
| `spec.database.postgresql.backup.objectStore.s3.endpointCaPem` | `string` |  |  |  |
| `spec.database.postgresql.backup.objectStore.s3.keyless` | `bool` |  |  |  |
| `spec.database.postgresql.backup.objectStore.s3.accessKeys` | `KubernetesPlantonPlatformS3AccessKeys` |  |  |  |
| `spec.database.postgresql.backup.objectStore.s3.accessKeys.accessKeyId` | `string` | yes |  |  |
| `spec.database.postgresql.backup.objectStore.s3.accessKeys.secretAccessKey` | `string` (sensitive) | yes |  |  |
| `spec.database.postgresql.backup.objectStore.gcs` | `KubernetesPlantonPlatformGcsObjectStore` |  |  |  |
| `spec.database.postgresql.backup.objectStore.gcs.keyless` | `bool` |  |  |  |
| `spec.database.postgresql.backup.objectStore.gcs.serviceAccountKeyJson` | `string` (sensitive) |  |  |  |
| `spec.database.postgresql.backup.objectStore.azureBlob` | `KubernetesPlantonPlatformAzureBlobObjectStore` |  |  |  |
| `spec.database.postgresql.backup.objectStore.azureBlob.storageAccount` | `string` | yes |  |  |
| `spec.database.postgresql.backup.objectStore.azureBlob.keyless` | `bool` |  |  |  |
| `spec.database.postgresql.backup.objectStore.azureBlob.connectionString` | `string` (sensitive) |  |  |  |
| `spec.database.postgresql.backup.objectStore.r2` | `KubernetesPlantonPlatformR2ObjectStore` |  |  |  |
| `spec.database.postgresql.backup.objectStore.r2.accountId` | `string \| valueFrom` | yes |  | CloudflareR2Bucket (`status.outputs.account_id`) |
| `spec.database.postgresql.backup.objectStore.r2.jurisdiction` | `string \| valueFrom` |  |  | CloudflareR2Bucket (`status.outputs.jurisdiction`) |
| `spec.database.postgresql.backup.objectStore.r2.credentials` | `KubernetesPlantonPlatformR2Credentials` | yes |  |  |
| `spec.database.postgresql.backup.objectStore.r2.credentials.accessKeyId` | `string \| valueFrom` | yes |  | CloudflareAccountApiToken (`status.outputs.r2_access_key_id`) |
| `spec.database.postgresql.backup.objectStore.r2.credentials.secretAccessKey` | `string \| valueFrom` (sensitive) | yes |  | CloudflareAccountApiToken (`status.outputs.r2_secret_access_key`) |
| `spec.database.postgresql.backup.retentionPolicy` | `string` |  | `30d` |  |
| `spec.database.postgresql.backup.schedule` | `string` |  | `0 0 2 * * *` |  |
| `spec.database.postgresql.backup.serviceAccountAnnotations` | `map<string, string>` |  |  |  |
| `spec.database.postgresql.recoverFrom` | `KubernetesPlantonPlatformPostgresqlRecoverFrom` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore` | `KubernetesPlantonPlatformObjectStore` | yes |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.destinationPath` | `string` | yes |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.s3` | `KubernetesPlantonPlatformS3ObjectStore` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.s3.region` | `string` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.s3.endpointUrl` | `string` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.s3.endpointCaPem` | `string` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.s3.keyless` | `bool` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.s3.accessKeys` | `KubernetesPlantonPlatformS3AccessKeys` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.s3.accessKeys.accessKeyId` | `string` | yes |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.s3.accessKeys.secretAccessKey` | `string` (sensitive) | yes |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.gcs` | `KubernetesPlantonPlatformGcsObjectStore` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.gcs.keyless` | `bool` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.gcs.serviceAccountKeyJson` | `string` (sensitive) |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.azureBlob` | `KubernetesPlantonPlatformAzureBlobObjectStore` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.azureBlob.storageAccount` | `string` | yes |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.azureBlob.keyless` | `bool` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.azureBlob.connectionString` | `string` (sensitive) |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.r2` | `KubernetesPlantonPlatformR2ObjectStore` |  |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.r2.accountId` | `string \| valueFrom` | yes |  | CloudflareR2Bucket (`status.outputs.account_id`) |
| `spec.database.postgresql.recoverFrom.objectStore.r2.jurisdiction` | `string \| valueFrom` |  |  | CloudflareR2Bucket (`status.outputs.jurisdiction`) |
| `spec.database.postgresql.recoverFrom.objectStore.r2.credentials` | `KubernetesPlantonPlatformR2Credentials` | yes |  |  |
| `spec.database.postgresql.recoverFrom.objectStore.r2.credentials.accessKeyId` | `string \| valueFrom` | yes |  | CloudflareAccountApiToken (`status.outputs.r2_access_key_id`) |
| `spec.database.postgresql.recoverFrom.objectStore.r2.credentials.secretAccessKey` | `string \| valueFrom` (sensitive) | yes |  | CloudflareAccountApiToken (`status.outputs.r2_secret_access_key`) |
| `spec.database.postgresql.recoverFrom.serverName` | `string` | yes |  |  |
| `spec.database.postgresql.recoverFrom.targetTime` | `string` |  |  |  |
| `spec.database.postgresql.resources` | `ContainerResources` |  |  |  |
| `spec.database.postgresql.resources.limits` | `CpuMemory` |  |  |  |
| `spec.database.postgresql.resources.limits.cpu` | `string` |  |  |  |
| `spec.database.postgresql.resources.limits.memory` | `string` |  |  |  |
| `spec.database.postgresql.resources.requests` | `CpuMemory` |  |  |  |
| `spec.database.postgresql.resources.requests.cpu` | `string` |  |  |  |
| `spec.database.postgresql.resources.requests.memory` | `string` |  |  |  |
| `spec.database.redis` | `KubernetesPlantonPlatformRedis` |  |  |  |
| `spec.database.redis.storageSize` | `string` |  |  |  |
| `spec.database.redis.storageClassName` | `string` |  |  |  |
| `spec.database.redis.resources` | `ContainerResources` |  |  |  |
| `spec.database.redis.resources.limits` | `CpuMemory` |  |  |  |
| `spec.database.redis.resources.limits.cpu` | `string` |  |  |  |
| `spec.database.redis.resources.limits.memory` | `string` |  |  |  |
| `spec.database.redis.resources.requests` | `CpuMemory` |  |  |  |
| `spec.database.redis.resources.requests.cpu` | `string` |  |  |  |
| `spec.database.redis.resources.requests.memory` | `string` |  |  |  |
| `spec.database.redis.maxMemory` | `string` |  |  |  |
| `spec.ingress` | `KubernetesPlantonPlatformIngress` |  |  |  |
| `spec.ingress.enabled` | `bool` |  |  |  |
| `spec.ingress.hostname` | `string` |  |  |  |
| `spec.ingress.ingressClassName` | `string` |  |  |  |
| `spec.ingress.annotations` | `map<string, string>` |  |  |  |
| `spec.ingress.tls` | `KubernetesPlantonPlatformIngressTls` |  |  |  |
| `spec.ingress.tls.secretName` | `string` |  |  |  |
| `spec.ingress.tls.issuer` | `KubernetesPlantonPlatformCertManagerIssuer` |  |  |  |
| `spec.ingress.tls.issuer.name` | `string` | yes |  |  |
| `spec.ingress.tls.issuer.kind` | `string` |  | `Issuer` |  |
| `spec.ingress.gatewayRef` | `KubernetesPlantonPlatformGatewayRef` |  |  |  |
| `spec.ingress.gatewayRef.name` | `string \| valueFrom` | yes |  | KubernetesGateway (`status.outputs.gateway_name`) |
| `spec.ingress.gatewayRef.namespace` | `string \| valueFrom` |  |  | KubernetesGateway (`status.outputs.namespace`) |
| `spec.ingress.gatewayRef.sectionName` | `string` |  |  |  |
| `spec.ingress.reachability` | `string` |  | `auto` |  |
| `spec.gateway` | `KubernetesPlantonPlatformGateway` |  |  |  |
| `spec.gateway.localPort` | `int32` |  | `8080` |  |
| `spec.gateway.resources` | `ContainerResources` |  |  |  |
| `spec.gateway.resources.limits` | `CpuMemory` |  |  |  |
| `spec.gateway.resources.limits.cpu` | `string` |  |  |  |
| `spec.gateway.resources.limits.memory` | `string` |  |  |  |
| `spec.gateway.resources.requests` | `CpuMemory` |  |  |  |
| `spec.gateway.resources.requests.cpu` | `string` |  |  |  |
| `spec.gateway.resources.requests.memory` | `string` |  |  |  |
| `spec.identity` | `KubernetesPlantonPlatformIdentity` |  |  |  |
| `spec.identity.realm` | `string` |  | `planton` |  |
| `spec.identity.adminEmail` | `string` |  |  |  |
| `spec.identity.resources` | `ContainerResources` |  |  |  |
| `spec.identity.resources.limits` | `CpuMemory` |  |  |  |
| `spec.identity.resources.limits.cpu` | `string` |  |  |  |
| `spec.identity.resources.limits.memory` | `string` |  |  |  |
| `spec.identity.resources.requests` | `CpuMemory` |  |  |  |
| `spec.identity.resources.requests.cpu` | `string` |  |  |  |
| `spec.identity.resources.requests.memory` | `string` |  |  |  |
| `spec.bootstrap` | `KubernetesPlantonPlatformBootstrap` |  |  |  |
| `spec.bootstrap.organization` | `KubernetesPlantonPlatformBootstrapOrg` |  |  |  |
| `spec.bootstrap.organization.slug` | `string` |  | `default` |  |
| `spec.bootstrap.organization.name` | `string` |  |  |  |
| `spec.bootstrap.environment` | `KubernetesPlantonPlatformBootstrapEnv` |  |  |  |
| `spec.bootstrap.environment.slug` | `string` |  | `default` |  |
| `spec.bootstrap.environment.name` | `string` |  |  |  |
| `spec.bootstrap.admins` | `[]string` |  |  |  |
| `spec.bootstrap.secretBackend` | `KubernetesPlantonPlatformSecretBackend` |  |  |  |
| `spec.bootstrap.secretBackend.type` | `string` | yes |  |  |
| `spec.bootstrap.secretBackend.awsSecretsManager` | `KubernetesPlantonPlatformAwsSecretsManager` |  |  |  |
| `spec.bootstrap.secretBackend.awsSecretsManager.region` | `string` | yes |  |  |
| `spec.runner` | `KubernetesPlantonPlatformRunner` |  |  |  |
| `spec.runner.enabled` | `bool` |  | `true` |  |
| `spec.runner.storageSize` | `string` |  |  |  |
| `spec.runner.storageClassName` | `string` |  |  |  |
| `spec.runner.serviceAccountAnnotations` | `map<string, string>` |  |  |  |
| `spec.runner.cloudCredentialsSecretName` | `string` |  |  |  |
| `spec.runner.image` | `KubernetesPlantonPlatformImage` |  |  |  |
| `spec.runner.image.repository` | `string` |  |  |  |
| `spec.runner.image.tag` | `string` |  |  |  |
| `spec.runner.resources` | `ContainerResources` |  |  |  |
| `spec.runner.resources.limits` | `CpuMemory` |  |  |  |
| `spec.runner.resources.limits.cpu` | `string` |  |  |  |
| `spec.runner.resources.limits.memory` | `string` |  |  |  |
| `spec.runner.resources.requests` | `CpuMemory` |  |  |  |
| `spec.runner.resources.requests.cpu` | `string` |  |  |  |
| `spec.runner.resources.requests.memory` | `string` |  |  |  |
| `spec.build` | `KubernetesPlantonPlatformBuild` |  |  |  |
| `spec.build.enabled` | `bool` |  | `true` |  |
| `spec.build.scheduling` | `KubernetesPlantonPlatformBuildScheduling` |  |  |  |
| `spec.build.scheduling.nodeSelector` | `map<string, string>` |  |  |  |
| `spec.build.scheduling.tolerations` | `[]WorkloadToleration` |  |  |  |
| `spec.build.scheduling.tolerations[].key` | `string` |  |  |  |
| `spec.build.scheduling.tolerations[].operator` | `string` |  |  |  |
| `spec.build.scheduling.tolerations[].value` | `string` |  |  |  |
| `spec.build.scheduling.tolerations[].effect` | `string` |  |  |  |
| `spec.build.scheduling.tolerations[].tolerationSeconds` | `int64` |  |  |  |
| `spec.build.allowPrivilegedSteps` | `bool` |  |  |  |
| `spec.build.largestSize` | `string` |  |  |  |
| `spec.vault` | `KubernetesPlantonPlatformVault` |  |  |  |
| `spec.vault.enabled` | `bool` |  | `true` |  |
| `spec.vault.autoUnseal` | `KubernetesPlantonPlatformVaultAutoUnseal` |  |  |  |
| `spec.vault.autoUnseal.awsKms` | `KubernetesPlantonPlatformVaultAwsKmsSeal` |  |  |  |
| `spec.vault.autoUnseal.awsKms.region` | `string` | yes |  |  |
| `spec.vault.autoUnseal.awsKms.kmsKeyId` | `string` | yes |  |  |
| `spec.vault.autoUnseal.awsKms.accessKeyId` | `string` |  |  |  |
| `spec.vault.autoUnseal.awsKms.secretAccessKey` | `string` (sensitive) |  |  |  |
| `spec.vault.autoUnseal.gcpKms` | `KubernetesPlantonPlatformVaultGcpKmsSeal` |  |  |  |
| `spec.vault.autoUnseal.gcpKms.project` | `string \| valueFrom` | yes |  | GcpProject (`status.outputs.project_id`) |
| `spec.vault.autoUnseal.gcpKms.region` | `string` | yes |  |  |
| `spec.vault.autoUnseal.gcpKms.keyRing` | `string \| valueFrom` | yes |  | GcpKmsKeyRing (`status.outputs.key_ring_name`) |
| `spec.vault.autoUnseal.gcpKms.cryptoKey` | `string \| valueFrom` | yes |  | GcpKmsKey (`status.outputs.key_name`) |
| `spec.vault.autoUnseal.gcpKms.workloadIdentityServiceAccount` | `string \| valueFrom` |  |  | GcpServiceAccount (`status.outputs.email`) |
| `spec.vault.autoUnseal.azureKeyVault` | `KubernetesPlantonPlatformVaultAzureKeyVaultSeal` |  |  |  |
| `spec.vault.autoUnseal.azureKeyVault.vaultName` | `string` | yes |  |  |
| `spec.vault.autoUnseal.azureKeyVault.keyName` | `string` | yes |  |  |
| `spec.vault.autoUnseal.azureKeyVault.tenantId` | `string` | yes |  |  |
| `spec.vault.autoUnseal.azureKeyVault.clientId` | `string` |  |  |  |
| `spec.vault.autoUnseal.azureKeyVault.clientSecret` | `string` (sensitive) |  |  |  |
| `spec.vault.autoUnseal.transit` | `KubernetesPlantonPlatformVaultTransitSeal` |  |  |  |
| `spec.vault.autoUnseal.transit.address` | `string` | yes |  |  |
| `spec.vault.autoUnseal.transit.keyName` | `string` | yes |  |  |
| `spec.vault.autoUnseal.transit.mountPath` | `string` |  | `transit/` |  |
| `spec.vault.autoUnseal.transit.token` | `string` (sensitive) |  |  |  |
| `spec.vault.initSecretName` | `string` |  |  |  |
| `spec.vault.serviceAccountAnnotations` | `map<string, string>` |  |  |  |
| `spec.vault.resources` | `ContainerResources` |  |  |  |
| `spec.vault.resources.limits` | `CpuMemory` |  |  |  |
| `spec.vault.resources.limits.cpu` | `string` |  |  |  |
| `spec.vault.resources.limits.memory` | `string` |  |  |  |
| `spec.vault.resources.requests` | `CpuMemory` |  |  |  |
| `spec.vault.resources.requests.cpu` | `string` |  |  |  |
| `spec.vault.resources.requests.memory` | `string` |  |  |  |
| `spec.components` | `KubernetesPlantonPlatformComponents` |  |  |  |
| `spec.components.graph` | `KubernetesPlantonPlatformGraph` |  |  |  |
| `spec.components.graph.enabled` | `bool` |  |  |  |
| `spec.components.graph.storageSize` | `string` |  |  |  |
| `spec.components.graph.storageClassName` | `string` |  |  |  |
| `spec.components.graph.resources` | `ContainerResources` |  |  |  |
| `spec.components.graph.resources.limits` | `CpuMemory` |  |  |  |
| `spec.components.graph.resources.limits.cpu` | `string` |  |  |  |
| `spec.components.graph.resources.limits.memory` | `string` |  |  |  |
| `spec.components.graph.resources.requests` | `CpuMemory` |  |  |  |
| `spec.components.graph.resources.requests.cpu` | `string` |  |  |  |
| `spec.components.graph.resources.requests.memory` | `string` |  |  |  |
| `spec.prerequisites` | `KubernetesPlantonPlatformPrerequisites` |  |  |  |
| `spec.prerequisites.postgresOperator` | `string` |  | `auto` |  |
| `spec.prerequisites.tektonPipelines` | `string` |  | `auto` |  |
| `spec.prerequisites.postgresBackupPlugin` | `string` |  | `auto` |  |
| `spec.controlPlane` | `KubernetesPlantonPlatformControlPlane` |  |  |  |
| `spec.controlPlane.image` | `KubernetesPlantonPlatformImage` |  |  |  |
| `spec.controlPlane.image.repository` | `string` |  |  |  |
| `spec.controlPlane.image.tag` | `string` |  |  |  |
| `spec.controlPlane.replicas` | `int32` |  | `1` |  |
| `spec.controlPlane.externalConfigSecretName` | `string` |  |  |  |
| `spec.controlPlane.serviceAccountAnnotations` | `map<string, string>` |  |  |  |
| `spec.controlPlane.iacModulesVersion` | `string` |  |  |  |
| `spec.controlPlane.resources` | `ContainerResources` |  |  |  |
| `spec.controlPlane.resources.limits` | `CpuMemory` |  |  |  |
| `spec.controlPlane.resources.limits.cpu` | `string` |  |  |  |
| `spec.controlPlane.resources.limits.memory` | `string` |  |  |  |
| `spec.controlPlane.resources.requests` | `CpuMemory` |  |  |  |
| `spec.controlPlane.resources.requests.cpu` | `string` |  |  |  |
| `spec.controlPlane.resources.requests.memory` | `string` |  |  |  |
| `spec.controlPlane.secretsKeySecretName` | `string` |  |  |  |
| `spec.console` | `KubernetesPlantonPlatformConsole` |  |  |  |
| `spec.console.image` | `KubernetesPlantonPlatformImage` |  |  |  |
| `spec.console.image.repository` | `string` |  |  |  |
| `spec.console.image.tag` | `string` |  |  |  |
| `spec.console.replicas` | `int32` |  | `1` |  |
| `spec.console.externalConfigSecretName` | `string` |  |  |  |
| `spec.console.resources` | `ContainerResources` |  |  |  |
| `spec.console.resources.limits` | `CpuMemory` |  |  |  |
| `spec.console.resources.limits.cpu` | `string` |  |  |  |
| `spec.console.resources.limits.memory` | `string` |  |  |  |
| `spec.console.resources.requests` | `CpuMemory` |  |  |  |
| `spec.console.resources.requests.cpu` | `string` |  |  |  |
| `spec.console.resources.requests.memory` | `string` |  |  |  |
| `spec.remoteRunners` | `KubernetesPlantonPlatformRemoteRunners` |  |  |  |
| `spec.remoteRunners.enabled` | `bool` |  | `false` |  |
| `spec.email` | `KubernetesPlantonPlatformEmail` |  |  |  |
| `spec.email.from` | `KubernetesPlantonPlatformEmailFrom` | yes |  |  |
| `spec.email.from.address` | `string` | yes |  |  |
| `spec.email.from.name` | `string` |  | `Planton` |  |
| `spec.email.replyTo` | `string` |  |  |  |
| `spec.email.smtp` | `KubernetesPlantonPlatformEmailSmtp` |  |  |  |
| `spec.email.smtp.host` | `string` | yes |  |  |
| `spec.email.smtp.port` | `int32` |  | `587` |  |
| `spec.email.smtp.security` | `string` |  | `starttls` |  |
| `spec.email.smtp.credentialsSecretName` | `string` |  |  |  |
| `spec.email.smtp.oauth2` | `KubernetesPlantonPlatformEmailSmtpOauth2` |  |  |  |
| `spec.email.smtp.oauth2.user` | `string` | yes |  |  |
| `spec.email.smtp.oauth2.tokenUrl` | `string` | yes |  |  |
| `spec.email.smtp.oauth2.scope` | `string` | yes |  |  |
| `spec.email.smtp.oauth2.clientId` | `string` | yes |  |  |
| `spec.email.smtp.oauth2.clientSecretRef` | `KubernetesPlantonPlatformSecretKeyRef` | yes |  |  |
| `spec.email.smtp.oauth2.clientSecretRef.name` | `string` | yes |  |  |
| `spec.email.smtp.oauth2.clientSecretRef.key` | `string` | yes |  |  |
| `spec.email.smtp.caBundleSecretRef` | `KubernetesPlantonPlatformSecretKeyRef` |  |  |  |
| `spec.email.smtp.caBundleSecretRef.name` | `string` | yes |  |  |
| `spec.email.smtp.caBundleSecretRef.key` | `string` | yes |  |  |
| `spec.email.resend` | `KubernetesPlantonPlatformEmailResend` |  |  |  |
| `spec.email.resend.apiKeySecretRef` | `KubernetesPlantonPlatformSecretKeyRef` | yes |  |  |
| `spec.email.resend.apiKeySecretRef.name` | `string` | yes |  |  |
| `spec.email.resend.apiKeySecretRef.key` | `string` | yes |  |  |
| `spec.imageRegistry` | `string` |  |  |  |
| `spec.temporal` | `KubernetesPlantonPlatformTemporal` |  |  |  |
| `spec.temporal.frontend` | `KubernetesPlantonPlatformTemporalService` |  |  |  |
| `spec.temporal.frontend.resources` | `ContainerResources` |  |  |  |
| `spec.temporal.frontend.resources.limits` | `CpuMemory` |  |  |  |
| `spec.temporal.frontend.resources.limits.cpu` | `string` |  |  |  |
| `spec.temporal.frontend.resources.limits.memory` | `string` |  |  |  |
| `spec.temporal.frontend.resources.requests` | `CpuMemory` |  |  |  |
| `spec.temporal.frontend.resources.requests.cpu` | `string` |  |  |  |
| `spec.temporal.frontend.resources.requests.memory` | `string` |  |  |  |
| `spec.temporal.history` | `KubernetesPlantonPlatformTemporalService` |  |  |  |
| `spec.temporal.history.resources` | `ContainerResources` |  |  |  |
| `spec.temporal.history.resources.limits` | `CpuMemory` |  |  |  |
| `spec.temporal.history.resources.limits.cpu` | `string` |  |  |  |
| `spec.temporal.history.resources.limits.memory` | `string` |  |  |  |
| `spec.temporal.history.resources.requests` | `CpuMemory` |  |  |  |
| `spec.temporal.history.resources.requests.cpu` | `string` |  |  |  |
| `spec.temporal.history.resources.requests.memory` | `string` |  |  |  |
| `spec.temporal.matching` | `KubernetesPlantonPlatformTemporalService` |  |  |  |
| `spec.temporal.matching.resources` | `ContainerResources` |  |  |  |
| `spec.temporal.matching.resources.limits` | `CpuMemory` |  |  |  |
| `spec.temporal.matching.resources.limits.cpu` | `string` |  |  |  |
| `spec.temporal.matching.resources.limits.memory` | `string` |  |  |  |
| `spec.temporal.matching.resources.requests` | `CpuMemory` |  |  |  |
| `spec.temporal.matching.resources.requests.cpu` | `string` |  |  |  |
| `spec.temporal.matching.resources.requests.memory` | `string` |  |  |  |
| `spec.temporal.worker` | `KubernetesPlantonPlatformTemporalService` |  |  |  |
| `spec.temporal.worker.resources` | `ContainerResources` |  |  |  |
| `spec.temporal.worker.resources.limits` | `CpuMemory` |  |  |  |
| `spec.temporal.worker.resources.limits.cpu` | `string` |  |  |  |
| `spec.temporal.worker.resources.limits.memory` | `string` |  |  |  |
| `spec.temporal.worker.resources.requests` | `CpuMemory` |  |  |  |
| `spec.temporal.worker.resources.requests.cpu` | `string` |  |  |  |
| `spec.temporal.worker.resources.requests.memory` | `string` |  |  |  |
| `spec.openfga` | `KubernetesPlantonPlatformOpenFga` |  |  |  |
| `spec.openfga.resources` | `ContainerResources` |  |  |  |
| `spec.openfga.resources.limits` | `CpuMemory` |  |  |  |
| `spec.openfga.resources.limits.cpu` | `string` |  |  |  |
| `spec.openfga.resources.limits.memory` | `string` |  |  |  |
| `spec.openfga.resources.requests` | `CpuMemory` |  |  |  |
| `spec.openfga.resources.requests.cpu` | `string` |  |  |  |
| `spec.openfga.resources.requests.memory` | `string` |  |  |  |
| `spec.github` | `KubernetesPlantonPlatformGithub` |  |  |  |
| `spec.github.hosts` | `[]KubernetesPlantonPlatformGithubHost` |  |  |  |
| `spec.github.hosts[].host` | `string` | yes |  |  |
| `spec.github.hosts[].app` | `KubernetesPlantonPlatformGithubApp` |  |  |  |
| `spec.github.hosts[].app.clientId` | `string` | yes |  |  |
| `spec.github.hosts[].app.privateKeySecretRef` | `KubernetesPlantonPlatformSecretKeyRef` | yes |  |  |
| `spec.github.hosts[].app.privateKeySecretRef.name` | `string` | yes |  |  |
| `spec.github.hosts[].app.privateKeySecretRef.key` | `string` | yes |  |  |
| `spec.github.hosts[].app.webhookSecretRef` | `KubernetesPlantonPlatformSecretKeyRef` |  |  |  |
| `spec.github.hosts[].app.webhookSecretRef.name` | `string` | yes |  |  |
| `spec.github.hosts[].app.webhookSecretRef.key` | `string` | yes |  |  |
| `spec.github.hosts[].app.clientSecretRef` | `KubernetesPlantonPlatformSecretKeyRef` |  |  |  |
| `spec.github.hosts[].app.clientSecretRef.name` | `string` | yes |  |  |
| `spec.github.hosts[].app.clientSecretRef.key` | `string` | yes |  |  |
| `spec.github.hosts[].webhooks` | `string` |  | `auto` |  |
| `spec.github.hostLogin` | `bool` |  |  |  |
| `spec.observability` | `KubernetesPlantonPlatformObservability` |  |  |  |
| `spec.observability.otlpHttpEndpoint` | `string \| valueFrom` |  |  | KubernetesOtelCollector (`status.outputs.otlp_http_endpoint`), KubernetesTempo (`status.outputs.otlp_http_endpoint`), KubernetesSignoz (`status.outputs.otlp_http_endpoint`) |

## Field Details

### spec.namespace

`string | valueFrom` · required

The namespace the platform lives in. Accepts a literal namespace name
or a reference to a KubernetesNamespace resource. Every platform
workload, Service, Secret, and volume is created here, named from
this resource's metadata.name.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}} -- a bare string does not parse

### spec.createNamespace

`bool`

When true, the namespace is created (with the standard Planton
governance labels) before the platform is declared, and deleted with
the resource. When false, the namespace must already exist.

### spec.version

`string` · required

The Planton platform version to deploy (e.g.
"v0.0.45") — pins the control plane, console, and
runner images as one coherent line. REQUIRED, never defaulted:
changing it is how a platform upgrades, and upgrades of a system
holding your data must always be a deliberate act.

- rule: {"string":{"minLen":"1"}}

### spec.license

`KubernetesPlantonPlatformLicense`

License activation. Without one the platform runs the Community
feature set. Set AT MOST one of key or secret_key_ref.

- rule: set at most one of key or secret_key_ref — one license, one delivery form

### spec.license.key

`string` · sensitive

The license key, inline. This is a secret: supply it as a
managed-secret reference, never inline plaintext.

### spec.license.secretKeyRef

`KubernetesPlantonPlatformSecretKeyRef`

Read the license key from an existing Kubernetes Secret in the
platform's namespace instead.

### spec.license.secretKeyRef.name

`string` · required

Secret name (in the platform's namespace).

- rule: {"string":{"minLen":"1"}}

### spec.license.secretKeyRef.key

`string` · required

Key within the Secret holding the value.

- rule: {"string":{"minLen":"1"}}

### spec.storage

`KubernetesPlantonPlatformStorage`

Platform-wide storage defaults: every persistent volume the platform
creates (databases, cache, workflow engine, secrets manager, runner
state) uses these unless its component overrides them.
Unset means the cluster's default StorageClass and each component's
built-in size.

### spec.storage.storageClassName

`string`

StorageClass for every platform volume unless a component overrides
it. Unset = the cluster's default class (the operator verifies the
default class can actually provision before deploying).

### spec.storage.size

`string`

Size for every platform volume unless a component overrides it
(e.g. "10Gi"). Useful when the storage backend enforces a minimum
volume size — one value lifts every volume above the floor.

- rule: size must be a Kubernetes quantity like "10Gi" or "800Gi"
- rule: {"ignore":"IGNORE_IF_ZERO_VALUE"}

### spec.database

`KubernetesPlantonPlatformDatabase`

The platform's own data stores (PostgreSQL and the Redis-protocol
cache). Sizing and placement only — the stores themselves are always
deployed; the platform cannot run without them.

### spec.database.postgresql

`KubernetesPlantonPlatformPostgresql`

PostgreSQL (CloudNativePG-managed).

### spec.database.postgresql.replicas

`int32` · optional (explicit presence)

PostgreSQL instances: 1 is a single primary; 2+ grows the SAME
database into a streaming-replication pair with automatic failover —
a LIVE edit, no reinstall.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.database.postgresql.storageSize

`string`

Volume size per instance (e.g. "10Gi"). Falls back to
spec.storage.size, then the platform default.

- rule: storage_size must be a Kubernetes quantity like "10Gi"
- rule: {"ignore":"IGNORE_IF_ZERO_VALUE"}

### spec.database.postgresql.storageClassName

`string`

StorageClass override for the database volumes.

### spec.database.postgresql.backup

`KubernetesPlantonPlatformPostgresqlBackup`

Where the platform's own database is backed up, and how. Declaring it
turns on continuous WAL archiving to the store, a base backup on the
schedule (the first one the moment backups are declared — WAL alone
restores nothing), and a retention the store enforces; the operator
installs the Barman Cloud plugin, CloudNativePG's backup engine, if
the cluster does not have it yet (see prerequisites.postgres_backup_plugin).

Absent means no backup: the database lives on one volume in this
cluster and nothing copies it anywhere. The `BACKUP` column of
`kubectl get plantonplatform` says which — `NotConfigured`,
`Deploying`, `Healthy`, `Failing` (in the plugin's own words), or
`Unavailable` — and `status.backup` carries the archive's server name,
the first recoverability point, and the last successful base backup.
A failing backup never takes a working platform out of Ready.

The archive carries the bundled vault too: the secrets manager stores
its data in this same database, so every connection credential,
managed secret, and signing key rides the WAL stream with the records
— `status.backup.vault` says so, and names the Secret whose keys open
the restored vault. A backup therefore needs the vault's keys to
outlive the platform: `vault.auto_unseal` (a cloud key opens it) or
`vault.init_secret_name` (a Secret you own holds the keys); the spec
refuses a backup with neither.

The module creates the credential Secret this store needs BEFORE the
platform resource, in the same apply, so the database is born
archiving whichever order the declaration's parts are read in.

### spec.database.postgresql.backup.objectStore

`KubernetesPlantonPlatformObjectStore` · required

The object store the backups go to and how the database's pods
authenticate to it. WAL archiving into it starts as soon as the
database is healthy; the schedule adds the base backups a
point-in-time recovery replays WAL onto.

- rule: {"required":true}
- rule: the s3 backend stores at an s3:// destination path (also for S3-compatible stores like MinIO)
- rule: the gcs backend stores at a gs:// destination path
- rule: the azure_blob backend stores at an https:// destination path (https://<account>.blob.core.windows.net/<container>/<path>)
- rule: the r2 backend stores at an s3:// destination path (s3://<bucket>/<path> — R2 is addressed through its S3 API; the bucket name is the CloudflareR2Bucket's bucket_name)

### spec.database.postgresql.backup.objectStore.destinationPath

`string` · required

Where in the store the archive lives — the backend's native URI form:
`s3://bucket/path` for S3, Cloudflare R2, and every S3-compatible
store, `gs://bucket/path` for GCS, and
`https://<account>.blob.core.windows.net/<container>/<path>` for
Azure Blob. Base backups and WAL are filed beneath it under this
platform's server name, so several platforms can share one path
without ever touching each other's archive.

- rule: {"required":true}

### spec.database.postgresql.backup.objectStore.s3

`KubernetesPlantonPlatformS3ObjectStore`

AWS S3 — or ANY S3-compatible store (MinIO, Ceph RGW, DigitalOcean
Spaces, ...) via the endpoint_url override. Cloudflare R2 has its own
arm (`r2`) that composes the catalog's Cloudflare kinds.

- rule: keyless and access_keys are alternative credential postures — set exactly one
- rule: an S3-compatible endpoint (endpoint_url) authenticates with access_keys — the keyless posture only mints AWS credentials

### spec.database.postgresql.backup.objectStore.s3.region

`string`

AWS region of the bucket. Required for real S3; for S3-compatible
stores use the store's expected value (MinIO accepts any).

### spec.database.postgresql.backup.objectStore.s3.endpointUrl

`string`

S3-COMPATIBLE ARM: endpoint URL of the store (e.g.
http://minio.minio-system.svc:9000 for in-cluster MinIO). Empty = real
AWS S3. For Cloudflare R2 prefer the `r2` arm, which composes the
endpoint from the bucket's account and jurisdiction.

- rule: endpoint_url must be an http(s) URL (e.g. http://minio.minio-system.svc:9000)

### spec.database.postgresql.backup.objectStore.s3.endpointCaPem

`string`

PEM CA bundle for verifying a self-signed endpoint_url TLS certificate
(materialized as a Secret the plugin reads).

### spec.database.postgresql.backup.objectStore.s3.keyless

`bool`

Keyless posture: the database pods' AWS identity (IRSA through
backup.service_account_annotations, EKS Pod Identity, or the node's
instance profile) authenticates to S3 — no stored keys. Mutually
exclusive with access_keys.

### spec.database.postgresql.backup.objectStore.s3.accessKeys

`KubernetesPlantonPlatformS3AccessKeys`

Static access keys, materialized as a Kubernetes Secret the plugin
reads. The declared-credential arm — for S3-compatible stores and
clusters without IRSA.

### spec.database.postgresql.backup.objectStore.s3.accessKeys.accessKeyId

`string` · required

Access key ID — the public identifier of the key pair, not a secret;
only the paired secret access key is a credential. For MinIO this is
the access key / username.

- rule: {"required":true}

### spec.database.postgresql.backup.objectStore.s3.accessKeys.secretAccessKey

`string` · required · sensitive

Secret access key (for MinIO: the secret key / password).

- rule: {"required":true}

### spec.database.postgresql.backup.objectStore.gcs

`KubernetesPlantonPlatformGcsObjectStore`

Google Cloud Storage.

- rule: keyless and service_account_key_json are alternative credential postures — set exactly one

### spec.database.postgresql.backup.objectStore.gcs.keyless

`bool`

Keyless posture: the database pods' GCP identity (GKE Workload
Identity through backup.service_account_annotations) authenticates to
GCS — no stored key. Mutually exclusive with service_account_key_json.

THE IDENTITY NEEDS TWO ROLES ON THE BUCKET, not one: Barman Cloud
verifies the archive destination with a bucket-level read
(`storage.buckets.get`) before every WAL archive, and
`roles/storage.objectAdmin` does not carry it — an identity granted
objectAdmin alone fails every archive with "does not have
storage.buckets.get access" while the database reports healthy. Grant
`roles/storage.objectAdmin` AND `roles/storage.legacyBucketReader` (a
GcpGcsBucket's `iam_members`, one entry each).

### spec.database.postgresql.backup.objectStore.gcs.serviceAccountKeyJson

`string` · sensitive

GCP service-account key (the JSON key file's content), materialized as
a Kubernetes Secret the plugin reads. The declared-credential arm for
non-GKE clusters backing up to GCS.

### spec.database.postgresql.backup.objectStore.azureBlob

`KubernetesPlantonPlatformAzureBlobObjectStore`

Azure Blob Storage.

- rule: keyless and connection_string are alternative credential postures — set exactly one

### spec.database.postgresql.backup.objectStore.azureBlob.storageAccount

`string` · required

Storage-account name. Always required: it identifies the storage
endpoint under either posture.

- rule: {"required":true}

### spec.database.postgresql.backup.objectStore.azureBlob.keyless

`bool`

Keyless posture: the database pods' Azure identity (AKS Workload
Identity through backup.service_account_annotations, or a managed
identity) authenticates to Blob Storage — no stored secret. Mutually
exclusive with connection_string.

### spec.database.postgresql.backup.objectStore.azureBlob.connectionString

`string` · sensitive

Storage-account connection string — the all-in-one declared
credential, materialized as a Kubernetes Secret the plugin reads.

### spec.database.postgresql.backup.objectStore.r2

`KubernetesPlantonPlatformR2ObjectStore`

Cloudflare R2, in R2's own vocabulary: the owning account, the
bucket's jurisdiction, and a Cloudflare credential — each a reference
onto the catalog's CloudflareR2Bucket and CloudflareAccountApiToken by
default. The operator performs the S3 translation R2 needs (the
jurisdiction's endpoint host, region `auto`); nothing S3-shaped is
typed here.

### spec.database.postgresql.backup.objectStore.r2.accountId

`string | valueFrom` · required

The Cloudflare account that owns the bucket (32 hex characters). By
reference to the bucket resource's `account_id` output, so the arm
follows the bucket; a literal names an account outside the catalog.

- references: CloudflareR2Bucket (`status.outputs.account_id`)
- rule: account_id is the 32-hex-character Cloudflare account id
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: CloudflareR2Bucket, name: <that resource's name>, fieldPath: status.outputs.account_id}} -- a bare string does not parse

### spec.database.postgresql.backup.objectStore.r2.jurisdiction

`string | valueFrom`

The bucket's data-residency jurisdiction: `default` (or empty), `eu`,
`fedramp`, or `us`. It selects the S3 host the operator composes — a
bucket created in a jurisdiction is unreachable through any other
host — so it must match the bucket exactly; by reference to the bucket
resource's `jurisdiction` output it cannot drift.

- references: CloudflareR2Bucket (`status.outputs.jurisdiction`)
- rule: jurisdiction must be one of "default", "eu", "fedramp", "us" (or empty for default)
- rule: write as {value: <literal>} or {valueFrom: {kind: CloudflareR2Bucket, name: <that resource's name>, fieldPath: status.outputs.jurisdiction}} -- a bare string does not parse

### spec.database.postgresql.backup.objectStore.r2.credentials

`KubernetesPlantonPlatformR2Credentials` · required

The Cloudflare credential, as the S3 key pair R2's S3 API
authenticates. Materialized as a Kubernetes Secret the plugin reads;
never plaintext in the rendered resource.

- rule: {"required":true}

### spec.database.postgresql.backup.objectStore.r2.credentials.accessKeyId

`string | valueFrom` · required

The S3 access key id: the API token's id. By reference to the token
resource's `r2_access_key_id` output.

- references: CloudflareAccountApiToken (`status.outputs.r2_access_key_id`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: CloudflareAccountApiToken, name: <that resource's name>, fieldPath: status.outputs.r2_access_key_id}} -- a bare string does not parse

### spec.database.postgresql.backup.objectStore.r2.credentials.secretAccessKey

`string | valueFrom` · required · sensitive

The S3 secret access key: the SHA-256 of the API token's value. By
reference to the token resource's `r2_secret_access_key` output.
Rotates with the token: a rotated token is a new key pair, and the
Secret this arm materializes follows the reference on the next apply.

- references: CloudflareAccountApiToken (`status.outputs.r2_secret_access_key`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: CloudflareAccountApiToken, name: <that resource's name>, fieldPath: status.outputs.r2_secret_access_key}} -- a bare string does not parse

### spec.database.postgresql.backup.retentionPolicy

`string` · optional (explicit presence)

How long the store keeps base backups and the WAL that goes with
them, as `<n>d|w|m` (days, weeks, months). Enforced by the plugin
after each backup.

- default: `30d`
- rule: retention_policy must be a positive number of days, weeks, or months — e.g. '30d', '8w', or '6m'

### spec.database.postgresql.backup.schedule

`string` · optional (explicit presence)

When base backups run: a cron expression WITH SECONDS — six fields,
not the five Kubernetes CronJobs use ("0 0 2 * * *" is daily at
02:00 UTC, the default). The first base backup always runs the moment
backups are declared, whatever this says.

- default: `0 0 2 * * *`
- rule: schedule is a SIX-field cron expression (seconds first) — e.g. '0 0 2 * * *' for daily at 02:00; the five-field Kubernetes form is missing the seconds field

### spec.database.postgresql.backup.serviceAccountAnnotations

`map<string, string>`

Annotations for the ServiceAccount the database's own pods run as
(CloudNativePG names it after the database: `<platform>-postgres`).
This is where a keyless posture binds a cloud identity: EKS IRSA
(`eks.amazonaws.com/role-arn`), GKE Workload Identity
(`iam.gke.io/gcp-service-account`), AKS Workload Identity
(`azure.workload.identity/client-id`). Distinct from
runner.service_account_annotations — the runner deploys infrastructure
with its identity; the database's identity only writes backups. R2 has
no keyless posture and never needs this.

### spec.database.postgresql.recoverFrom

`KubernetesPlantonPlatformPostgresqlRecoverFrom`

Restore this platform's database from another platform's archive
instead of creating it empty. Honored only when the database is first
created — a running platform keeps its database as it is and the
status names the procedure (delete the platform, declare it again
with recover_from). Nothing here ever destroys data to honor a
declaration.

A restored platform archives its OWN backups under a new server name
(every platform files its archive under its name plus a unique
suffix), so it never writes over the source it restored from; declare
`backup` beside `recover_from` and the two can share one bucket and
one path.

WHAT COMES BACK: every record the control plane keeps — organizations,
environments, connections, Infra Stacks, pipeline history, members, and
the identity realm with its users, so existing passwords sign in —
AND the secrets manager's contents, because the vault stores in this
same database: every connection credential, every managed secret, the
license signing key, and the OIDC issuer's signing key, so keyless
connections keep verifying against the same key. The restored vault
opens itself under a cloud seal (`vault.auto_unseal`, declared the
same as the source's), or with the keys Secret the source named in
`vault.init_secret_name` — recreate that Secret in the new cluster
before declaring the restore. WHAT DOES NOT: the root token and
recovery keys of an init Secret that was lost with the old cluster
(the vault's break-glass), unless you kept a copy; the platform runs
without them.

### spec.database.postgresql.recoverFrom.objectStore

`KubernetesPlantonPlatformObjectStore` · required

The store the source platform archived to. Recovery only READS from
it; this platform's own backups go to `backup`. The same bucket and
path as the source's `backup` are fine — server names keep the two
archives apart.

- rule: {"required":true}
- rule: the s3 backend stores at an s3:// destination path (also for S3-compatible stores like MinIO)
- rule: the gcs backend stores at a gs:// destination path
- rule: the azure_blob backend stores at an https:// destination path (https://<account>.blob.core.windows.net/<container>/<path>)
- rule: the r2 backend stores at an s3:// destination path (s3://<bucket>/<path> — R2 is addressed through its S3 API; the bucket name is the CloudflareR2Bucket's bucket_name)

### spec.database.postgresql.recoverFrom.objectStore.destinationPath

`string` · required

Where in the store the archive lives — the backend's native URI form:
`s3://bucket/path` for S3, Cloudflare R2, and every S3-compatible
store, `gs://bucket/path` for GCS, and
`https://<account>.blob.core.windows.net/<container>/<path>` for
Azure Blob. Base backups and WAL are filed beneath it under this
platform's server name, so several platforms can share one path
without ever touching each other's archive.

- rule: {"required":true}

### spec.database.postgresql.recoverFrom.objectStore.s3

`KubernetesPlantonPlatformS3ObjectStore`

AWS S3 — or ANY S3-compatible store (MinIO, Ceph RGW, DigitalOcean
Spaces, ...) via the endpoint_url override. Cloudflare R2 has its own
arm (`r2`) that composes the catalog's Cloudflare kinds.

- rule: keyless and access_keys are alternative credential postures — set exactly one
- rule: an S3-compatible endpoint (endpoint_url) authenticates with access_keys — the keyless posture only mints AWS credentials

### spec.database.postgresql.recoverFrom.objectStore.s3.region

`string`

AWS region of the bucket. Required for real S3; for S3-compatible
stores use the store's expected value (MinIO accepts any).

### spec.database.postgresql.recoverFrom.objectStore.s3.endpointUrl

`string`

S3-COMPATIBLE ARM: endpoint URL of the store (e.g.
http://minio.minio-system.svc:9000 for in-cluster MinIO). Empty = real
AWS S3. For Cloudflare R2 prefer the `r2` arm, which composes the
endpoint from the bucket's account and jurisdiction.

- rule: endpoint_url must be an http(s) URL (e.g. http://minio.minio-system.svc:9000)

### spec.database.postgresql.recoverFrom.objectStore.s3.endpointCaPem

`string`

PEM CA bundle for verifying a self-signed endpoint_url TLS certificate
(materialized as a Secret the plugin reads).

### spec.database.postgresql.recoverFrom.objectStore.s3.keyless

`bool`

Keyless posture: the database pods' AWS identity (IRSA through
backup.service_account_annotations, EKS Pod Identity, or the node's
instance profile) authenticates to S3 — no stored keys. Mutually
exclusive with access_keys.

### spec.database.postgresql.recoverFrom.objectStore.s3.accessKeys

`KubernetesPlantonPlatformS3AccessKeys`

Static access keys, materialized as a Kubernetes Secret the plugin
reads. The declared-credential arm — for S3-compatible stores and
clusters without IRSA.

### spec.database.postgresql.recoverFrom.objectStore.s3.accessKeys.accessKeyId

`string` · required

Access key ID — the public identifier of the key pair, not a secret;
only the paired secret access key is a credential. For MinIO this is
the access key / username.

- rule: {"required":true}

### spec.database.postgresql.recoverFrom.objectStore.s3.accessKeys.secretAccessKey

`string` · required · sensitive

Secret access key (for MinIO: the secret key / password).

- rule: {"required":true}

### spec.database.postgresql.recoverFrom.objectStore.gcs

`KubernetesPlantonPlatformGcsObjectStore`

Google Cloud Storage.

- rule: keyless and service_account_key_json are alternative credential postures — set exactly one

### spec.database.postgresql.recoverFrom.objectStore.gcs.keyless

`bool`

Keyless posture: the database pods' GCP identity (GKE Workload
Identity through backup.service_account_annotations) authenticates to
GCS — no stored key. Mutually exclusive with service_account_key_json.

THE IDENTITY NEEDS TWO ROLES ON THE BUCKET, not one: Barman Cloud
verifies the archive destination with a bucket-level read
(`storage.buckets.get`) before every WAL archive, and
`roles/storage.objectAdmin` does not carry it — an identity granted
objectAdmin alone fails every archive with "does not have
storage.buckets.get access" while the database reports healthy. Grant
`roles/storage.objectAdmin` AND `roles/storage.legacyBucketReader` (a
GcpGcsBucket's `iam_members`, one entry each).

### spec.database.postgresql.recoverFrom.objectStore.gcs.serviceAccountKeyJson

`string` · sensitive

GCP service-account key (the JSON key file's content), materialized as
a Kubernetes Secret the plugin reads. The declared-credential arm for
non-GKE clusters backing up to GCS.

### spec.database.postgresql.recoverFrom.objectStore.azureBlob

`KubernetesPlantonPlatformAzureBlobObjectStore`

Azure Blob Storage.

- rule: keyless and connection_string are alternative credential postures — set exactly one

### spec.database.postgresql.recoverFrom.objectStore.azureBlob.storageAccount

`string` · required

Storage-account name. Always required: it identifies the storage
endpoint under either posture.

- rule: {"required":true}

### spec.database.postgresql.recoverFrom.objectStore.azureBlob.keyless

`bool`

Keyless posture: the database pods' Azure identity (AKS Workload
Identity through backup.service_account_annotations, or a managed
identity) authenticates to Blob Storage — no stored secret. Mutually
exclusive with connection_string.

### spec.database.postgresql.recoverFrom.objectStore.azureBlob.connectionString

`string` · sensitive

Storage-account connection string — the all-in-one declared
credential, materialized as a Kubernetes Secret the plugin reads.

### spec.database.postgresql.recoverFrom.objectStore.r2

`KubernetesPlantonPlatformR2ObjectStore`

Cloudflare R2, in R2's own vocabulary: the owning account, the
bucket's jurisdiction, and a Cloudflare credential — each a reference
onto the catalog's CloudflareR2Bucket and CloudflareAccountApiToken by
default. The operator performs the S3 translation R2 needs (the
jurisdiction's endpoint host, region `auto`); nothing S3-shaped is
typed here.

### spec.database.postgresql.recoverFrom.objectStore.r2.accountId

`string | valueFrom` · required

The Cloudflare account that owns the bucket (32 hex characters). By
reference to the bucket resource's `account_id` output, so the arm
follows the bucket; a literal names an account outside the catalog.

- references: CloudflareR2Bucket (`status.outputs.account_id`)
- rule: account_id is the 32-hex-character Cloudflare account id
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: CloudflareR2Bucket, name: <that resource's name>, fieldPath: status.outputs.account_id}} -- a bare string does not parse

### spec.database.postgresql.recoverFrom.objectStore.r2.jurisdiction

`string | valueFrom`

The bucket's data-residency jurisdiction: `default` (or empty), `eu`,
`fedramp`, or `us`. It selects the S3 host the operator composes — a
bucket created in a jurisdiction is unreachable through any other
host — so it must match the bucket exactly; by reference to the bucket
resource's `jurisdiction` output it cannot drift.

- references: CloudflareR2Bucket (`status.outputs.jurisdiction`)
- rule: jurisdiction must be one of "default", "eu", "fedramp", "us" (or empty for default)
- rule: write as {value: <literal>} or {valueFrom: {kind: CloudflareR2Bucket, name: <that resource's name>, fieldPath: status.outputs.jurisdiction}} -- a bare string does not parse

### spec.database.postgresql.recoverFrom.objectStore.r2.credentials

`KubernetesPlantonPlatformR2Credentials` · required

The Cloudflare credential, as the S3 key pair R2's S3 API
authenticates. Materialized as a Kubernetes Secret the plugin reads;
never plaintext in the rendered resource.

- rule: {"required":true}

### spec.database.postgresql.recoverFrom.objectStore.r2.credentials.accessKeyId

`string | valueFrom` · required

The S3 access key id: the API token's id. By reference to the token
resource's `r2_access_key_id` output.

- references: CloudflareAccountApiToken (`status.outputs.r2_access_key_id`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: CloudflareAccountApiToken, name: <that resource's name>, fieldPath: status.outputs.r2_access_key_id}} -- a bare string does not parse

### spec.database.postgresql.recoverFrom.objectStore.r2.credentials.secretAccessKey

`string | valueFrom` · required · sensitive

The S3 secret access key: the SHA-256 of the API token's value. By
reference to the token resource's `r2_secret_access_key` output.
Rotates with the token: a rotated token is a new key pair, and the
Secret this arm materializes follows the reference on the next apply.

- references: CloudflareAccountApiToken (`status.outputs.r2_secret_access_key`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: CloudflareAccountApiToken, name: <that resource's name>, fieldPath: status.outputs.r2_secret_access_key}} -- a bare string does not parse

### spec.database.postgresql.recoverFrom.serverName

`string` · required

The name the source's archive is filed under: `status.backup.serverName`
on the source platform, or the folder name in the bucket's own listing
under the destination path when the source is gone. Every platform
archives under its own name plus a unique suffix, so this names one
archive exactly.

- rule: {"required":true}

### spec.database.postgresql.recoverFrom.targetTime

`string`

Recover to a point in time, as an RFC 3339 timestamp
("2026-09-13T20:30:00Z"). Empty recovers to the end of the archive —
every WAL segment the source shipped.

- rule: target_time is an RFC 3339 timestamp — e.g. '2026-09-13T20:30:00Z' or '2026-09-13T20:30:00+05:30'

### spec.database.postgresql.resources

`ContainerResources`

The platform database (each instance)'s CPU and memory. Unset, it runs the operator's measured
default: 250m CPU and 512Mi memory requested, a 2Gi memory limit, no
CPU limit (a limit throttles cold starts, so the operator never sets one;
set one if your cluster's policy requires it).
With one instance, a change restarts the only database: the platform is
unavailable for about a minute. With replicas, CloudNativePG switches
over.
Every quantity is merged on its own with the operator's default: a
quantity set here wins, one left unset keeps the default, so raising one
limit never means restating the numbers beside it. A request above its
limit is refused before anything changes, naming the field. The sizes in
effect are reported in the platform's status.components.<component>.sizing.
Changing it rolls the component's pods. Requires a planton-operator chart
>= 0.23.0: an older operator's definition drops the field without a word,
which the status's sizing then shows as the default.

### spec.database.postgresql.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.database.postgresql.resources.limits.cpu

`string`

### spec.database.postgresql.resources.limits.memory

`string`

### spec.database.postgresql.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.database.postgresql.resources.requests.cpu

`string`

### spec.database.postgresql.resources.requests.memory

`string`

### spec.database.redis

`KubernetesPlantonPlatformRedis`

The Redis-protocol cache (Valkey).

### spec.database.redis.storageSize

`string`

Volume size (e.g. "1Gi"). Falls back to spec.storage.size, then the
platform default.

- rule: storage_size must be a Kubernetes quantity like "1Gi"
- rule: {"ignore":"IGNORE_IF_ZERO_VALUE"}

### spec.database.redis.storageClassName

`string`

StorageClass override for the cache volume.

### spec.database.redis.resources

`ContainerResources`

The redis-protocol store (Valkey)'s CPU and memory. Unset, it runs the operator's measured
default: 100m CPU and 256Mi memory requested, a 1Gi memory limit, no
CPU limit (a limit throttles cold starts, so the operator never sets one;
set one if your cluster's policy requires it).
Its memory limit must stay above max_memory, the dataset ceiling:
Valkey needs headroom for its append-only rewrite and client buffers.
Every quantity is merged on its own with the operator's default: a
quantity set here wins, one left unset keeps the default, so raising one
limit never means restating the numbers beside it. A request above its
limit is refused before anything changes, naming the field. The sizes in
effect are reported in the platform's status.components.<component>.sizing.
Changing it rolls the component's pods. Requires a planton-operator chart
>= 0.23.0: an older operator's definition drops the field without a word,
which the status's sizing then shows as the default.

### spec.database.redis.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.database.redis.resources.limits.cpu

`string`

### spec.database.redis.resources.limits.memory

`string`

### spec.database.redis.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.database.redis.resources.requests.cpu

`string`

### spec.database.redis.resources.requests.memory

`string`

### spec.database.redis.maxMemory

`string`

The store's dataset ceiling, in Valkey's own units ("768mb", "2gb";
k, m and g are powers of 1000, kb, mb and gb powers of 1024). Unset, the
operator uses 768mb under the default 1Gi limit. Raise it together with
resources.limits.memory: a ceiling at or above the limit is refused
before anything changes. Requires a planton-operator chart >= 0.23.0.

- rule: max_memory is a Valkey size like "768mb" or "2gb"
- rule: {"ignore":"IGNORE_IF_ZERO_VALUE"}

### spec.ingress

`KubernetesPlantonPlatformIngress`

Expose the platform at a real URL through the cluster's existing
front door — an Ingress controller, or a Gateway API Gateway
(`gateway_ref`). Off by default — the built-in gateway plus
port-forward is the zero-config door. `hostname` serves your own
domain; `tls` adds HTTPS (bring a certificate Secret or name a
cert-manager issuer).

- rule: tls requires hostname: a certificate cannot be brought or issued for an auto-derived hostname
- rule: gateway_ref and ingress_class_name name two different front doors; set one — gateway_ref attaches to a Gateway API Gateway, ingress_class_name renders an Ingress
- rule: with gateway_ref the Gateway's HTTPS listener owns the certificate: attach to a listener that already serves the hostname, or set tls.issuer to have a certificate issued for the listener to reference
- rule: reachability: public declares an address the internet reaches, but with enabled: false the platform is reached only through kubectl port-forward from the machine running it; set enabled: true, or leave reachability at auto

### spec.ingress.enabled

`bool`

Expose the platform through the cluster's front door. With no
hostname, the operator derives a working URL from the front door's
published address (magic DNS) — the Ingress controller's, or the
Gateway's.

### spec.ingress.hostname

`string`

The platform's hostname (e.g. "planton.example.com"). One hostname
serves console AND API. The identity server bakes this URL into its
realm at first boot — set it before the first sign-in.

### spec.ingress.ingressClassName

`string`

IngressClass to use. Unset = the cluster's default. Names one front
door; never combined with gateway_ref.

### spec.ingress.annotations

`map<string, string>`

Extra annotations on the Ingress (controller-specific tuning —
ALB schemes, proxy budgets). Ignored with gateway_ref: the Gateway
API expresses behavior in typed fields, not annotations.

### spec.ingress.tls

`KubernetesPlantonPlatformIngressTls`

HTTPS. Requires hostname. Exactly one of secret_name (bring your own
certificate) or issuer (cert-manager issues one) — except with
gateway_ref, where the route attaches to whichever listener matches
the hostname and HTTPS is inferred from that listener; only issuer
applies there.

- rule: exactly one of secret_name or issuer must be set — bring a certificate or have cert-manager issue one, never both

### spec.ingress.tls.secretName

`string`

An existing kubernetes.io/tls Secret in the platform's namespace.

### spec.ingress.tls.issuer

`KubernetesPlantonPlatformCertManagerIssuer`

A cert-manager issuer to obtain the certificate from. Requires
cert-manager on the cluster.

### spec.ingress.tls.issuer.name

`string` · required

Issuer name.

- rule: {"string":{"minLen":"1"}}

### spec.ingress.tls.issuer.kind

`string` · optional (explicit presence)

Issuer kind.

- default: `Issuer`
- rule: {"string":{"in":["","Issuer","ClusterIssuer"]}}

### spec.ingress.gatewayRef

`KubernetesPlantonPlatformGatewayRef`

Serve Planton through a Gateway API Gateway the cluster already runs
(Istio, Envoy Gateway, Cilium, a cloud Gateway) instead of an Ingress
controller: the operator attaches an HTTPRoute for the hostname to
that Gateway. The Gateway is the cluster team's object and is never
modified — its listeners decide which hostnames are admitted, which
namespaces may attach routes, and how HTTPS is terminated; the
operator reads those facts and explains any mismatch in the
platform's status. Requires a planton-operator chart that knows this
field (0.9.0 or newer); an older definition refuses the declaration.

### spec.ingress.gatewayRef.name

`string | valueFrom` · required

Name of the Gateway. Defaults to a KubernetesGateway foreign key
(`status.outputs.gateway_name`): `valueFrom` for a Planton-managed
Gateway, `value:` for one created outside Planton.

- references: KubernetesGateway (`status.outputs.gateway_name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesGateway, name: <that resource's name>, fieldPath: status.outputs.gateway_name}} -- a bare string does not parse

### spec.ingress.gatewayRef.namespace

`string | valueFrom`

Namespace of the Gateway. Defaults to the platform's own namespace when
omitted. A Gateway in another namespace must allow routes from this one
(spec.listeners[].allowedRoutes.namespaces). Defaults to the same
KubernetesGateway foreign key as `name` (`status.outputs.namespace`), so
one resource wires both; a Gateway created outside Planton takes the
literal namespace with `value:`.

- references: KubernetesGateway (`status.outputs.namespace`)
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesGateway, name: <that resource's name>, fieldPath: status.outputs.namespace}} -- a bare string does not parse

### spec.ingress.gatewayRef.sectionName

`string`

Pins the route to one named listener of the Gateway. When empty, the
route attaches to every listener whose hostname admits the
platform's hostname.

### spec.ingress.reachability

`string` · optional (explicit presence)

Whether the public internet can reach this front door — the one fact
about the door the operator cannot observe from inside the cluster.
The capabilities that need an inbound path from the internet (keyless
cloud connections, where the cloud fetches the issuer's discovery
document; GitHub webhook delivery) are offered only where the door is
public. `auto` (default) resolves from the door's shape: a hostname
served over HTTPS is public, anything else private. Declare `private`
for an HTTPS door only your network reaches (split DNS, a corporate
CA, an internal load balancer); declare `public` to affirm it. Only
`public` is refused when enabled is false — a port-forward door is
never reached from the internet — while `private` there is simply
true. Requires a planton-operator chart that knows this field (0.11.0
or newer); an older definition refuses the declaration.

- default: `auto`
- rule: {"string":{"in":["","auto","public","private"]}}

### spec.gateway

`KubernetesPlantonPlatformGateway`

The built-in front-door gateway: console, API, and sign-in on one
origin over a single `kubectl port-forward`. Always deployed; the
local_port here is baked into the identity server's issuer and the
console's callbacks at first boot, so pick it before the first visit.

### spec.gateway.localPort

`int32` · optional (explicit presence)

The local port the port-forward door advertises
(`kubectl port-forward ... {local_port}:80`). Baked into the identity
server's issuer and the console's callbacks at first boot — pick it
before the first visit; two port-forward platforms on one machine
need distinct ports.

- default: `8080`
- rule: {"int32":{"lte":65535,"gte":1}}

### spec.gateway.resources

`ContainerResources`

The front-door gateway's CPU and memory. Unset, it runs the operator's measured
default: 50m CPU and 64Mi memory requested, a 256Mi memory limit, no
CPU limit (a limit throttles cold starts, so the operator never sets one;
set one if your cluster's policy requires it).
Every quantity is merged on its own with the operator's default: a
quantity set here wins, one left unset keeps the default, so raising one
limit never means restating the numbers beside it. A request above its
limit is refused before anything changes, naming the field. The sizes in
effect are reported in the platform's status.components.<component>.sizing.
Changing it rolls the component's pods. Requires a planton-operator chart
>= 0.23.0: an older operator's definition drops the field without a word,
which the status's sizing then shows as the default.

### spec.gateway.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.gateway.resources.limits.cpu

`string`

### spec.gateway.resources.limits.memory

`string`

### spec.gateway.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.gateway.resources.requests.cpu

`string`

### spec.gateway.resources.requests.memory

`string`

### spec.identity

`KubernetesPlantonPlatformIdentity`

The platform's identity server (Keycloak, operator-deployed).
Everything defaults: the realm is "planton" and the first console
visitor becomes the admin through the setup-code page. Set
admin_email only to pre-seed a known admin instead.

### spec.identity.realm

`string` · optional (explicit presence)

The Keycloak realm name.

- default: `planton`

### spec.identity.adminEmail

`string`

Pre-seed a known admin account instead of the first-visitor setup
page: the operator creates this user and writes a one-time password
into the platform's admin-user Secret. Unset (the default) leaves
the setup-code flow — the first console visitor becomes the admin.

- rule: admin_email must be an email address like "admin@example.com"
- rule: {"ignore":"IGNORE_IF_ZERO_VALUE"}

### spec.identity.resources

`ContainerResources`

The identity server's CPU and memory. Unset, it runs the operator's measured
default: 250m CPU and 512Mi memory requested, a 1536Mi memory limit, no
CPU limit (a limit throttles cold starts, so the operator never sets one;
set one if your cluster's policy requires it).
A JVM whose first boot imports the realm; its recovery job takes the
same size.
Every quantity is merged on its own with the operator's default: a
quantity set here wins, one left unset keeps the default, so raising one
limit never means restating the numbers beside it. A request above its
limit is refused before anything changes, naming the field. The sizes in
effect are reported in the platform's status.components.<component>.sizing.
Changing it rolls the component's pods. Requires a planton-operator chart
>= 0.23.0: an older operator's definition drops the field without a word,
which the status's sizing then shows as the default.

### spec.identity.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.identity.resources.limits.cpu

`string`

### spec.identity.resources.limits.memory

`string`

### spec.identity.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.identity.resources.requests.cpu

`string`

### spec.identity.resources.requests.memory

`string`

### spec.bootstrap

`KubernetesPlantonPlatformBootstrap`

First-boot seeding: the initial organization and environment, extra
admins, and where the platform's managed secrets live.

### spec.bootstrap.organization

`KubernetesPlantonPlatformBootstrapOrg`

The initial organization.

### spec.bootstrap.organization.slug

`string` · optional (explicit presence)

Organization slug.

- default: `default`

### spec.bootstrap.organization.name

`string`

Display name. Defaults to the slug.

### spec.bootstrap.environment

`KubernetesPlantonPlatformBootstrapEnv`

The initial environment.

### spec.bootstrap.environment.slug

`string` · optional (explicit presence)

Environment slug.

- default: `default`

### spec.bootstrap.environment.name

`string`

Display name. Defaults to the slug.

### spec.bootstrap.admins

`[]string`

Additional admin emails granted org ownership and platform-operator
rights at boot (the identity.admin_email, when set, is always
included).

### spec.bootstrap.secretBackend

`KubernetesPlantonPlatformSecretBackend`

The bootstrap organization's declared default secret backend: the
bundled secrets manager ("platform") or a cloud backend. Unset, the
platform picks the one it can serve — the bundled vault when it runs,
otherwise its own database under the secrets key.

- rule: awsSecretsManager needs its configuration block: aws_secrets_manager.region is required

### spec.bootstrap.secretBackend.type

`string` · required

Backend type: "platform" (the bundled OpenBAO) or
"awsSecretsManager".

- rule: {"required":true,"string":{"in":["platform","awsSecretsManager"]}}

### spec.bootstrap.secretBackend.awsSecretsManager

`KubernetesPlantonPlatformAwsSecretsManager`

AWS Secrets Manager configuration (required when type is
awsSecretsManager). The control plane reaches AWS through its own
workload identity — see control_plane.service_account_annotations.

### spec.bootstrap.secretBackend.awsSecretsManager.region

`string` · required

AWS region (e.g. "us-east-1").

- rule: {"string":{"minLen":"1"}}

### spec.runner

`KubernetesPlantonPlatformRunner`

The in-cluster deployment runner — how this platform deploys real
infrastructure. ON by default; disabling it leaves a platform that
can model but not deploy. Cloud identity comes from workload-identity
annotations OR a customer-owned credentials Secret — the platform
stores no cloud credentials itself.

### spec.runner.enabled

`bool` · optional (explicit presence)

Deploy the runner. Platform default: true. Explicit false leaves a
platform that can model infrastructure but not deploy it.

- default: `true`

### spec.runner.storageSize

`string`

Runner state volume size (e.g. "2Gi"). Falls back to
spec.storage.size, then the platform default.

- rule: storage_size must be a Kubernetes quantity like "2Gi"
- rule: {"ignore":"IGNORE_IF_ZERO_VALUE"}

### spec.runner.storageClassName

`string`

StorageClass override for the runner state volume.

### spec.runner.serviceAccountAnnotations

`map<string, string>`

Workload-identity annotations on the runner's ServiceAccount — the
keyless way the runner reaches your cloud (EKS:
"eks.amazonaws.com/role-arn"; GKE: "iam.gke.io/gcp-service-account";
AKS: "azure.workload.identity/client-id").

### spec.runner.cloudCredentialsSecretName

`string`

Name of a customer-owned Secret (in the platform's namespace) whose
keys are injected into the runner as environment variables — the
static-credentials way the runner reaches your cloud. The platform
stores nothing: rotate by updating YOUR Secret.

### spec.runner.image

`KubernetesPlantonPlatformImage`

Runner image override (registry mirrors, custom builds). Empty = the
image under spec.image_registry at spec.version.

### spec.runner.image.repository

`string`

Full image repository (e.g.
"my-mirror.example.com/planton/control-plane").

### spec.runner.image.tag

`string`

Image tag. Empty = spec.version.

### spec.runner.resources

`ContainerResources`

The in-cluster runner's CPU and memory. Unset, it runs the operator's measured
default: 100m CPU and 2Gi memory requested, a 2Gi memory limit, no
CPU limit (a limit throttles cold starts, so the operator never sets one;
set one if your cluster's policy requires it).
The OpenTofu and Pulumi engines it runs count against its memory, and the
runner starts an IaC operation only when its memory limit still holds it,
so the memory request equals the limit: the node then reserves everything
the runner admits work against. Resize it by setting requests.memory and
limits.memory together; a limit lowered alone below the 2Gi request, or a
request raised alone above the 2Gi limit, is refused.
Every quantity is merged on its own with the operator's default: a
quantity set here wins, one left unset keeps the default, so raising one
limit never means restating the numbers beside it. A request above its
limit is refused before anything changes, naming the field. The sizes in
effect are reported in the platform's status.components.<component>.sizing.
Changing it rolls the component's pods. Requires a planton-operator chart
>= 0.23.0: an older operator's definition drops the field without a word,
which the status's sizing then shows as the default.

### spec.runner.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.runner.resources.limits.cpu

`string`

### spec.runner.resources.limits.memory

`string`

### spec.runner.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.runner.resources.requests.cpu

`string`

### spec.runner.resources.requests.memory

`string`

### spec.build

`KubernetesPlantonPlatformBuild`

Container-image build pipelines (Tekton). ON by default; follows the
runner off when the runner is disabled. NOTE: Tekton allows exactly
one cluster-wide build-events sink, so builds can feed only ONE
build-enabled platform per cluster — disable this on all but one when
several platforms share a cluster.

- rule: build.scheduling places build pods, so it cannot be set with build.enabled: false; without builds it would do nothing
- rule: build.allow_privileged_steps lets build steps run privileged, so it cannot be set with build.enabled: false; without builds it would do nothing
- rule: build.largest_size describes the machines builds run on, so it cannot be set with build.enabled: false; without builds it would do nothing

### spec.build.enabled

`bool` · optional (explicit presence)

Enable Tekton-backed build pipelines. Platform default: true
(follows the runner off when the runner is disabled). One
build-enabled platform per cluster — Tekton's build-events sink is
cluster-wide.

- default: `true`

### spec.build.scheduling

`KubernetesPlantonPlatformBuildScheduling`

Which nodes build pods may use. The platform's runner puts this on every
PipelineRun's pod template, so every task pod, and the helper pod Tekton
uses to keep a run's pods together, lands only there. The usual shape is
a dedicated, tainted build node pool, so a burst of builds can never
starve the control plane, console and database on the nodes they share.
Unset keeps builds wherever the scheduler puts them, which is right for a
single-node cluster. Needs operator 0.25.0 or newer; an older operator's
definition drops the field without a word.

### spec.build.scheduling.nodeSelector

`map<string, string>`

Every listed label must match the node (e.g.
`planton.ai/workload: build`).

### spec.build.scheduling.tolerations

`[]WorkloadToleration`

Tolerations that let build pods onto tainted nodes. A toleration only
permits; pair it with `node_selector` so builds go nowhere else.

### spec.build.scheduling.tolerations[].key

`string`

Taint key to tolerate. Empty key with operator "Exists" tolerates every taint.

### spec.build.scheduling.tolerations[].operator

`string`

How key/value match: "Equal" (default — value must match too) or "Exists"
(key presence alone matches).

- rule: Toleration operator must be either "Equal" or "Exists"

### spec.build.scheduling.tolerations[].value

`string`

Taint value to match when operator is "Equal".

### spec.build.scheduling.tolerations[].effect

`string`

Which taint effect is tolerated: "NoSchedule", "PreferNoSchedule", or
"NoExecute". Empty tolerates all effects for the key.

- rule: Toleration effect must be one of "NoSchedule", "PreferNoSchedule", or "NoExecute"

### spec.build.scheduling.tolerations[].tolerationSeconds

`int64` · optional (explicit presence)

For "NoExecute" taints only: how many seconds already-running pods stay bound
after the taint appears. Unset means tolerate forever.

### spec.build.allowPrivilegedSteps

`bool`

Lets build steps on this installation run privileged. Off by default: a
step, step template or sidecar that asks for anything Kubernetes'
baseline Pod Security level forbids -- `privileged: true`, an added
capability beyond the baseline set, a `hostPath` volume or `hostPort`,
an unmasked `/proc`, a custom SELinux type, or an Unconfined seccomp or
AppArmor profile on a step that does not name a non-root user -- is
refused when the pipeline is compiled, with a sentence naming the step.
Turn it on only when this installation's builds need it
(Docker-in-Docker, a privileged BuildKit). A privileged step's processes
can leave its pod, so its memory is outside the build's size, and the
build's log says so. Needs operator 0.31.0 or newer; an older operator's
definition drops the field without a word.

### spec.build.largestSize

`string`

The largest build size this installation's build machines can hold:
`small` (2 CPUs, 8 GiB), `medium` (4, 16), `large` (8, 32) or `xlarge`
(16, 64). A size fits a machine only when the machine's allocatable CPU
and memory exceed it, so an 8-CPU, 32 GiB machine holds `medium`, not
`large`. Planton then never grows an Automatic build past it, says so
when a build runs out of memory there, and refuses at once a service
pinned to a larger size instead of letting it wait for a machine that
never comes. Unset, Planton does not know: Automatic grows up to `large`
and nothing is refused. Declared rather than read from the machines
because build pools that scale from zero have no machine to read. Needs
operator 0.32.0 or newer; an older operator's definition drops the field
without a word.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["small","medium","large","xlarge"]}}

### spec.vault

`KubernetesPlantonPlatformVault`

The bundled secrets manager (OpenBAO). ON by default — a
version-only platform stores connection secrets with zero
configuration. Explicit `enabled: false` is the deliberate opt-out:
the platform then keeps its secrets in its own database under a
secrets key the operator mints (control_plane.secrets_key_secret_name
names a Secret you own for it). The vault stores its data in the platform's own PostgreSQL,
so `database.postgresql.backup` archives it with the records; what
opens the restored vault is declared here — a cloud key (`auto_unseal`)
or a keys Secret you own (`init_secret_name`).

- rule: vault.enabled: false opts out of the bundled secrets manager — remove auto_unseal, init_secret_name, and service_account_annotations, or re-enable the vault

### spec.vault.enabled

`bool` · optional (explicit presence)

Deploy the bundled secrets manager (OpenBAO). Platform default:
true. Explicit false is the deliberate opt-out: the platform keeps its
secrets in its own database under an operator-held secrets key, and
keyless connections (whose signing key is in the vault) go away.
Decide it before installing — switching it on a running platform
strands the secrets already stored.

- default: `true`

### spec.vault.autoUnseal

`KubernetesPlantonPlatformVaultAutoUnseal`

Auto-unseal: delegate master-key protection to a key in your cloud
(or a central OpenBao/Vault's transit engine) so the vault unseals
itself on every start — including the start after a restore, on a
cluster that has never seen it. Unset, the vault uses the built-in
key shares and the operator unseals it with the shares it wrote to
the init Secret; a restore then needs that Secret present (see
init_secret_name). Exactly one seal backend may be declared, and its
key and grants must exist BEFORE the platform: the seal is checked at
server start, not at init, so a missing key or role crash-loops the
vault before anything else can happen.

VERSION HORIZON (verified at OpenBao v2.6.1): the cloud KMS seal
mechanisms (awskms, gcpckms, azurekeyvault) are built in but
DEPRECATED — upstream moves them to external KMS plugins in v2.7.0.
The operator renders the seal stanza for the pinned 2.6.x line;
expect the rendering to gain a plugin declaration when its chart pin
crosses 2.7.

### spec.vault.autoUnseal.awsKms

`KubernetesPlantonPlatformVaultAwsKmsSeal`

AWS KMS. Natural on EKS (IRSA for keyless auth).

### spec.vault.autoUnseal.awsKms.region

`string` · required

AWS region of the KMS key (e.g. "us-west-2").

- rule: {"string":{"minLen":"1"}}

### spec.vault.autoUnseal.awsKms.kmsKeyId

`string` · required

KMS key ID or full ARN of a SYMMETRIC encrypt/decrypt key.

- rule: {"string":{"minLen":"1"}}

### spec.vault.autoUnseal.awsKms.accessKeyId

`string`

Static credentials — only when keyless (IRSA / instance profile)
is unavailable. The module materializes them into a Secret
(`<platform>-openbao-seal-creds`) delivered as environment variables;
nothing credential-bearing lands in the config ConfigMap.

### spec.vault.autoUnseal.awsKms.secretAccessKey

`string` · sensitive

The secret access key paired with access_key_id.

### spec.vault.autoUnseal.gcpKms

`KubernetesPlantonPlatformVaultGcpKmsSeal`

GCP Cloud KMS. Natural on GKE (Workload Identity).

### spec.vault.autoUnseal.gcpKms.project

`string | valueFrom` · required

GCP project containing the KMS key ring.

containment_exempt: names where the unseal key lives — the server
runs in the cluster, not the project.

- references: GcpProject (`status.outputs.project_id`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: GcpProject, name: <that resource's name>, fieldPath: status.outputs.project_id}} -- a bare string does not parse

### spec.vault.autoUnseal.gcpKms.region

`string` · required

KMS key ring region (e.g. "global", "us-central1").

- rule: {"string":{"minLen":"1"}}

### spec.vault.autoUnseal.gcpKms.keyRing

`string | valueFrom` · required

Key ring name.

containment_exempt: an unseal-key source the server calls out to —
access, never placement.

- references: GcpKmsKeyRing (`status.outputs.key_ring_name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: GcpKmsKeyRing, name: <that resource's name>, fieldPath: status.outputs.key_ring_name}} -- a bare string does not parse

### spec.vault.autoUnseal.gcpKms.cryptoKey

`string | valueFrom` · required

Crypto key (symmetric encrypt/decrypt) used to wrap the master
key. The identity running OpenBao needs TWO roles on it:
roles/cloudkms.cryptoKeyEncrypterDecrypter to wrap on init and
unwrap on every unseal, AND roles/cloudkms.viewer — the server reads
the key's metadata when it configures the seal at start (a
key-existence check), and the encrypter-decrypter role does not
carry cloudkms.cryptoKeys.get. With only the first role the pod
crash-loops with "Error configuring seal \"gcpckms\": ... Permission
'cloudkms.cryptoKeys.get' denied" and init never opens. Two
GcpKmsKeyIamMember resources, one per role, scoped to the key.

- references: GcpKmsKey (`status.outputs.key_name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: GcpKmsKey, name: <that resource's name>, fieldPath: status.outputs.key_name}} -- a bare string does not parse

### spec.vault.autoUnseal.gcpKms.workloadIdentityServiceAccount

`string | valueFrom`

GKE Workload Identity: the GCP service account email to annotate
the vault's ServiceAccount with (iam.gke.io/gcp-service-account) —
by reference to the GcpServiceAccount the seal grants were written
for, so the annotation follows the identity. Leave empty to rely on
node/ambient credentials. The cluster-side half is a
GcpGkeWorkloadIdentityBinding for `<platform>-openbao` in the
platform's namespace.

- references: GcpServiceAccount (`status.outputs.email`)
- rule: write as {value: <literal>} or {valueFrom: {kind: GcpServiceAccount, name: <that resource's name>, fieldPath: status.outputs.email}} -- a bare string does not parse

### spec.vault.autoUnseal.azureKeyVault

`KubernetesPlantonPlatformVaultAzureKeyVaultSeal`

Azure Key Vault. Natural on AKS (Workload Identity / MSI).

### spec.vault.autoUnseal.azureKeyVault.vaultName

`string` · required

Key Vault name (the vault, not the key).

- rule: {"string":{"minLen":"1"}}

### spec.vault.autoUnseal.azureKeyVault.keyName

`string` · required

Name of the key inside the vault.

- rule: {"string":{"minLen":"1"}}

### spec.vault.autoUnseal.azureKeyVault.tenantId

`string` · required

Entra (Azure AD) tenant ID.

- rule: {"string":{"minLen":"1"}}

### spec.vault.autoUnseal.azureKeyVault.clientId

`string`

Service-principal client ID — only when keyless (AKS Workload
Identity / Managed Identity) is unavailable.

### spec.vault.autoUnseal.azureKeyVault.clientSecret

`string` · sensitive

Service-principal client secret paired with client_id. Delivered
as environment variables from a module-owned Secret; never lands
in the config ConfigMap.

### spec.vault.autoUnseal.transit

`KubernetesPlantonPlatformVaultTransitSeal`

Transit engine of another OpenBao/Vault instance.

### spec.vault.autoUnseal.transit.address

`string` · required

Address of the central instance (e.g. "https://bao.example.com:8200").
The satellite depends on the central instance being reachable
and unsealed at every startup.

- rule: {"string":{"minLen":"1"}}

### spec.vault.autoUnseal.transit.keyName

`string` · required

Transit key name used to wrap the master key. The key need not exist
beforehand: the transit engine creates a key on its first encrypt
(the server's own startup test-encrypt does it) — the ENGINE must
exist, the key may be born there.

- rule: {"string":{"minLen":"1"}}

### spec.vault.autoUnseal.transit.mountPath

`string` · optional (explicit presence)

Transit engine mount path. The engine must be enabled on the central
instance before this satellite starts (`bao secrets enable
-path=transit transit` there); a satellite whose seal finds no engine
exits at startup with "Error configuring seal" and crash-loops until
the engine exists.

- default: `transit/`

### spec.vault.autoUnseal.transit.token

`string` · sensitive

Token authorized for encrypt/decrypt on the transit key.
Delivered as environment variables from a module-owned Secret;
never lands in the config ConfigMap.

### spec.vault.initSecretName

`string`

Name of a Secret YOU own, in the platform's namespace, where the
operator writes the vault's keys at initialization: the unseal keys
(recovery keys under auto_unseal) and the root token. The operator
creates it WITHOUT an owner reference and never deletes it, so deleting
the PlantonPlatform leaves it standing -- but a namespace this resource
owns (create_namespace: true) is deleted with the resource and takes
every Secret in it, so a destroy through Planton does not. On a restore
the operator reads the shares from it to unseal a built-in-seal vault,
and under any seal it is the vault's break-glass (the root token; the
recovery quorum). Keep a copy of it outside the cluster, or place the
platform in a namespace you own — it is the one object a lost cluster
takes with it that no archive brings back. Unset, the operator keeps the
keys in a Secret it owns (`<platform>-openbao-init`), deleted with the
platform.

### spec.vault.serviceAccountAnnotations

`map<string, string>`

Annotations for the ServiceAccount the vault's pods run as (the
operator names it `<platform>-openbao`). This is where a keyless seal
identity binds: EKS IRSA (`eks.amazonaws.com/role-arn`) for an AWS KMS
seal, AKS Workload Identity (`azure.workload.identity/client-id`) for
a Key Vault seal, GKE Workload Identity
(`iam.gke.io/gcp-service-account`) for a Cloud KMS seal — the GCP
arm's `workload_identity_service_account` writes that last annotation
for you by reference; an explicit entry here wins on conflict.
Distinct from the runner's, the control plane's, and the database
backup's identities: this one only reaches the seal key.

### spec.vault.resources

`ContainerResources`

The vault (OpenBAO)'s CPU and memory. Unset, it runs the operator's measured
default: 50m CPU and 128Mi memory requested, a 512Mi memory limit, no
CPU limit (a limit throttles cold starts, so the operator never sets one;
set one if your cluster's policy requires it).
A restart seals it; the operator unseals it again, so a change is a
brief gap for secret reads.
Every quantity is merged on its own with the operator's default: a
quantity set here wins, one left unset keeps the default, so raising one
limit never means restating the numbers beside it. A request above its
limit is refused before anything changes, naming the field. The sizes in
effect are reported in the platform's status.components.<component>.sizing.
Changing it rolls the component's pods. Requires a planton-operator chart
>= 0.23.0: an older operator's definition drops the field without a word,
which the status's sizing then shows as the default.

### spec.vault.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.vault.resources.limits.cpu

`string`

### spec.vault.resources.limits.memory

`string`

### spec.vault.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.vault.resources.requests.cpu

`string`

### spec.vault.resources.requests.memory

`string`

### spec.components

`KubernetesPlantonPlatformComponents`

Opt-in platform components, off by default: the graph explorer
(Neo4j).

### spec.components.graph

`KubernetesPlantonPlatformGraph`

The graph explorer (Neo4j).

### spec.components.graph.enabled

`bool`

Enable the graph explorer.

### spec.components.graph.storageSize

`string`

Volume size (e.g. "10Gi"). Falls back to spec.storage.size, then the
platform default.

- rule: storage_size must be a Kubernetes quantity like "10Gi"
- rule: {"ignore":"IGNORE_IF_ZERO_VALUE"}

### spec.components.graph.storageClassName

`string`

StorageClass override for the graph volume.

### spec.components.graph.resources

`ContainerResources`

The graph database (Neo4j)'s CPU and memory. Unset, it runs the operator's measured
default: 1000m CPU and 2Gi memory requested, a 2Gi memory limit, no
CPU limit (a limit throttles cold starts, so the operator never sets one;
set one if your cluster's policy requires it).
Its chart refuses requests under 500m CPU or 2Gi memory; the operator
refuses them first, naming the field.
Every quantity is merged on its own with the operator's default: a
quantity set here wins, one left unset keeps the default, so raising one
limit never means restating the numbers beside it. A request above its
limit is refused before anything changes, naming the field. The sizes in
effect are reported in the platform's status.components.<component>.sizing.
Changing it rolls the component's pods. Requires a planton-operator chart
>= 0.23.0: an older operator's definition drops the field without a word,
which the status's sizing then shows as the default.

### spec.components.graph.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.components.graph.resources.limits.cpu

`string`

### spec.components.graph.resources.limits.memory

`string`

### spec.components.graph.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.components.graph.resources.requests.cpu

`string`

### spec.components.graph.resources.requests.memory

`string`

### spec.prerequisites

`KubernetesPlantonPlatformPrerequisites`

Cluster-shared sub-operators the platform rides (CloudNativePG,
Tekton Pipelines). "auto" (the default) installs each one only when
no installation exists on the cluster; "skip" declares that something
else manages it.

### spec.prerequisites.postgresOperator

`string` · optional (explicit presence)

CloudNativePG: "auto" installs it only when absent; "skip" declares
it externally managed (a helm/GitOps CloudNativePG is respected
automatically either way).

- default: `auto`
- rule: {"string":{"in":["","auto","skip"]}}

### spec.prerequisites.tektonPipelines

`string` · optional (explicit presence)

Tekton Pipelines (build pipelines). The build-events sink is wired
even on "skip".

- default: `auto`
- rule: {"string":{"in":["","auto","skip"]}}

### spec.prerequisites.postgresBackupPlugin

`string` · optional (explicit presence)

The Barman Cloud plugin, CloudNativePG's backup engine, which serves
every PostgreSQL on the cluster — the platform's own database and any
database deployed through Planton. "auto" installs it whenever the
operator installed CloudNativePG itself and cert-manager is on the
cluster (the plugin needs it for the TLS between operator and plugin),
or whenever database.postgresql.backup is declared; a plugin installed
by any other means is detected and respected. "skip" declares it
externally managed (or unwanted) and installs nothing.

- default: `auto`
- rule: {"string":{"in":["","auto","skip"]}}

### spec.controlPlane

`KubernetesPlantonPlatformControlPlane`

The platform's control-plane deployment (the API monolith). Sizing,
image mirrors, extra environment through a Secret, and the
platform's OWN cloud identity (for cloud secret backends and KMS) —
distinct from the runner's deploy-time identity.

### spec.controlPlane.image

`KubernetesPlantonPlatformImage`

Image override (air-gapped mirrors of the SAME version).

### spec.controlPlane.image.repository

`string`

Full image repository (e.g.
"my-mirror.example.com/planton/control-plane").

### spec.controlPlane.image.tag

`string`

Image tag. Empty = spec.version.

### spec.controlPlane.replicas

`int32` · optional (explicit presence)

Control-plane replicas.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.controlPlane.externalConfigSecretName

`string`

Name of a Secret (in the platform's namespace) whose keys are all
injected into the control plane as environment variables — the
escape hatch for configuration the spec does not model.

### spec.controlPlane.serviceAccountAnnotations

`map<string, string>`

Workload-identity annotations on the control plane's ServiceAccount
— the platform's OWN cloud identity (cloud secret backends).
Distinct from runner.service_account_annotations, which is the
DEPLOY-TIME identity.

### spec.controlPlane.iacModulesVersion

`string`

Override of the release the platform downloads platform IaC module
artifacts from (vX.Y.Z; both engines ride one tag). Leave it unset:
the platform resolves modules at its own catalog release — the same
pin its schemas and chart bundle come from — so a kind it accepts
always has its module published. Set it only to route around a
retracted artifact set; it selects among published releases and
controls nothing else (not the platform version, not the charts).

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"pattern":"^v\\d+\\.\\d+\\.\\d+$"}}

### spec.controlPlane.resources

`ContainerResources`

The control plane's CPU and memory. Unset, it runs the operator's measured
default: 250m CPU and 1Gi memory requested, a 6Gi memory limit (the
heaviest parallel-deploy wave measured, 4.52Gi, plus 25%), no CPU limit (a
limit throttles cold starts, so the operator never sets one; set one if
your cluster's policy requires it).
The control plane is a JVM whose heap is 60% of this memory limit, so
raising the limit raises the heap; parallel deploys are what grow it.
Every quantity is merged on its own with the operator's default: a
quantity set here wins, one left unset keeps the default, so raising one
limit never means restating the numbers beside it. A request above its
limit is refused before anything changes, naming the field. The sizes in
effect are reported in the platform's status.components.<component>.sizing.
Changing it rolls the component's pods. Requires a planton-operator chart
>= 0.23.0: an older operator's definition drops the field without a word,
which the status's sizing then shows as the default.

### spec.controlPlane.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.controlPlane.resources.limits.cpu

`string`

### spec.controlPlane.resources.limits.memory

`string`

### spec.controlPlane.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.controlPlane.resources.requests.cpu

`string`

### spec.controlPlane.resources.requests.memory

`string`

### spec.controlPlane.secretsKeySecretName

`string`

A Secret you own, in the platform's namespace, holding the platform's
secrets key: the key that seals every secret the platform keeps in its
own database when the vault is off. The operator mints the key into it
when it holds none and never deletes it; keep a copy outside the
cluster — it is what opens a restored database's secrets. Required with
the vault off once the database is backed up or restored. Unset, the
operator keeps the key in a Secret it owns, deleted with the platform.
Requires a planton-operator chart >= 0.28.0.

### spec.console

`KubernetesPlantonPlatformConsole`

The web console deployment. Sizing, image mirrors, and extra
environment through a Secret.

### spec.console.image

`KubernetesPlantonPlatformImage`

Image override (air-gapped mirrors of the SAME version).

### spec.console.image.repository

`string`

Full image repository (e.g.
"my-mirror.example.com/planton/control-plane").

### spec.console.image.tag

`string`

Image tag. Empty = spec.version.

### spec.console.replicas

`int32` · optional (explicit presence)

Console replicas.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.console.externalConfigSecretName

`string`

Name of a Secret (in the platform's namespace) whose keys are all
injected into the console as environment variables.

### spec.console.resources

`ContainerResources`

The web console's CPU and memory. Unset, it runs the operator's measured
default: 250m CPU and 512Mi memory requested, a 2Gi memory limit, no
CPU limit (a limit throttles cold starts, so the operator never sets one;
set one if your cluster's policy requires it).
Every quantity is merged on its own with the operator's default: a
quantity set here wins, one left unset keeps the default, so raising one
limit never means restating the numbers beside it. A request above its
limit is refused before anything changes, naming the field. The sizes in
effect are reported in the platform's status.components.<component>.sizing.
Changing it rolls the component's pods. Requires a planton-operator chart
>= 0.23.0: an older operator's definition drops the field without a word,
which the status's sizing then shows as the default.

### spec.console.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.console.resources.limits.cpu

`string`

### spec.console.resources.limits.memory

`string`

### spec.console.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.console.resources.requests.cpu

`string`

### spec.console.resources.requests.memory

`string`

### spec.remoteRunners

`KubernetesPlantonPlatformRemoteRunners`

Runners outside this cluster — a developer's laptop deploying with the
cloud sign-in already on it, an appliance in another network — pulling
this platform's deploy work. OFF by default. Rides the front door:
such a runner reaches its work through the control plane on the
platform hostname's native gRPC address, so it needs a Gateway API front
door (ingress with a gateway_ref); on any other door the capability
stays closed and the platform's status says why. The in-cluster runner
is unaffected.

### spec.remoteRunners.enabled

`bool` · optional (explicit presence)

Admit runners outside the cluster and advertise the front door's address
to them. Platform default: false — an install that has not chosen this
admits only its in-cluster runner, and a runner asking to enroll from
outside is refused with the reason, never handed an address it cannot
reach. What is exposed: nothing of the deploy queue itself, which never
leaves the cluster. The control plane answers a remote runner's work
calls on the queue's behalf, authenticating the runner's own key on
every call and admitting it only to its own two queues, the work
dispatched to it, and the tasks it polled; any other caller, and any
other queue method, is refused with one sentence saying why.

- default: `false`

### spec.email

`KubernetesPlantonPlatformEmail`

The one mail provider every sender on the install uses: the control
plane (invitations, alerts, license mail) and the identity server
(password resets) both send through it, so one declaration is the
whole configuration. Absent, the install sends no email: invitations
are shared as links and the sign-in page offers no "Forgot password?".
Exactly one provider arm is set — an SMTP relay or a Resend account.
Credentials are never inline: they are Secrets in the platform's
namespace, named here, and reach the control plane as mounted files so
a rotated password is live on the next send. The operator delivers the
declaration and preflights every Secret it names; the control plane
checks the relay on demand from the console's Email settings and
reports each failure in the relay's own words. Requires a
planton-operator chart that knows this field (0.14.1 or newer); an
older definition refuses the declaration.

- rule: email declares exactly one provider: set spec.email.smtp for a relay or spec.email.resend for a Resend account, never both, never neither

### spec.email.from

`KubernetesPlantonPlatformEmailFrom` · required

The identity every email carries: the address the install sends as
and the display name beside it. The relay must permit sending as this
address (a mailbox's own address, or one it has Send As rights to);
SPF and DKIM for the domain are the domain owner's job.

- rule: {"required":true}

### spec.email.from.address

`string` · required

The address the install sends as, e.g. no-reply@planton.acme.com.
Required whenever email is declared: there is no default address,
because a default would name somebody else's domain.

- rule: {"string":{"minLen":"1"}}

### spec.email.from.name

`string` · optional (explicit presence)

The name shown beside the address in mail clients. Platform default:
Planton.

- default: `Planton`

### spec.email.replyTo

`string`

Where a person's reply lands — a help desk or a shared mailbox — when
the sending address is a no-reply one. Empty, replies go to
from.address.

### spec.email.smtp

`KubernetesPlantonPlatformEmailSmtp`

Send through any SMTP relay: a workplace mail system (Exchange Online,
Google Workspace, an internal smart host) or a transactional vendor's
SMTP endpoint (SES, SendGrid, Postmark, Mailgun, Resend).

- rule: smtp authenticates one way: set credentials_secret_name for a username and password, or oauth2 for a token, not both
- rule: security: none would send credentials in the clear; keep security at starttls or tls, or drop credentials_secret_name and oauth2 for a relay that admits this cluster's address without them

### spec.email.smtp.host

`string` · required

Host of the relay, e.g. smtp.office365.com or
smtp-relay.corp.acme.com.

- rule: {"string":{"minLen":"1"}}

### spec.email.smtp.port

`int32` · optional (explicit presence)

Port the relay listens on. 587 is the submission port most relays use
with STARTTLS; implicit-TLS relays (security: tls) usually listen on
465; an internal plaintext relay on 25. Platform default: 587.

- default: `587`
- rule: {"int32":{"lte":65535,"gte":1}}

### spec.email.smtp.security

`string` · optional (explicit presence)

How the connection to the relay is protected: starttls (connect in the
clear and REQUIRE the upgrade before anything is sent — a relay that
does not offer it is a failed connection, never a silent fallback; the
default), tls (implicit TLS from the first byte), or none (plaintext
end to end, for credential-free internal relays only; credentials are
refused on it). Platform default: starttls.

- default: `starttls`
- rule: {"string":{"in":["","starttls","tls","none"]}}

### spec.email.smtp.credentialsSecretName

`string`

Name of a kubernetes.io/basic-auth Secret in the platform's namespace
whose username and password keys sign in to the relay:

  kubectl -n <namespace> create secret generic planton-email \
    --type=kubernetes.io/basic-auth \
    --from-literal=username=... --from-literal=password=...

Omit it for a relay that admits this cluster by network address. The
values reach the control plane as mounted files, so a rotated password
is live on the next send with no restart.

### spec.email.smtp.oauth2

`KubernetesPlantonPlatformEmailSmtpOauth2`

Sign in with a token from an OAuth2 client-credentials grant (SASL
XOAUTH2) instead of a password. Exchange Online: token_url
https://login.microsoftonline.com/<tenant>/oauth2/v2.0/token, scope
https://outlook.office365.com/.default, the app registration's client
id and secret, and user = the mailbox the app may send as.

### spec.email.smtp.oauth2.user

`string` · required

The mailbox the token sends as — the account the app registration has
been permitted to use.

- rule: {"string":{"minLen":"1"}}

### spec.email.smtp.oauth2.tokenUrl

`string` · required

The provider's OAuth2 token endpoint. Must be an https:// URL.

- rule: token_url must be an https:// URL
- rule: {"string":{"minLen":"1"}}

### spec.email.smtp.oauth2.scope

`string` · required

The scope requested for the token.

- rule: {"string":{"minLen":"1"}}

### spec.email.smtp.oauth2.clientId

`string` · required

The app registration's client id.

- rule: {"string":{"minLen":"1"}}

### spec.email.smtp.oauth2.clientSecretRef

`KubernetesPlantonPlatformSecretKeyRef` · required

The app registration's client secret, by reference: the secret is
never inline.

- rule: {"required":true}

### spec.email.smtp.oauth2.clientSecretRef.name

`string` · required

Secret name (in the platform's namespace).

- rule: {"string":{"minLen":"1"}}

### spec.email.smtp.oauth2.clientSecretRef.key

`string` · required

Key within the Secret holding the value.

- rule: {"string":{"minLen":"1"}}

### spec.email.smtp.caBundleSecretRef

`KubernetesPlantonPlatformSecretKeyRef`

A PEM CA bundle for verifying the relay's TLS certificate — the
private-CA case, the classic enterprise blocker. Omit it when the
relay's certificate chains to a public root.

### spec.email.smtp.caBundleSecretRef.name

`string` · required

Secret name (in the platform's namespace).

- rule: {"string":{"minLen":"1"}}

### spec.email.smtp.caBundleSecretRef.key

`string` · required

Key within the Secret holding the value.

- rule: {"string":{"minLen":"1"}}

### spec.email.resend

`KubernetesPlantonPlatformEmailResend`

Send through Resend's API with an API key.

### spec.email.resend.apiKeySecretRef

`KubernetesPlantonPlatformSecretKeyRef` · required

The Resend API key, by reference: the key is never inline. Reaches the
control plane as a mounted file, so a rotated key is live on the next
send with no restart.

- rule: {"required":true}

### spec.email.resend.apiKeySecretRef.name

`string` · required

Secret name (in the platform's namespace).

- rule: {"string":{"minLen":"1"}}

### spec.email.resend.apiKeySecretRef.key

`string` · required

Key within the Secret holding the value.

- rule: {"string":{"minLen":"1"}}

### spec.imageRegistry

`string`

The registry root the control plane, console, and runner images are
pulled from, as <image_registry>/<image> (control-plane,
client-apps/web, runner). Empty = the operator's default,
ghcr.io/plantonhq/planton. Every release is also published, byte for
byte, to Google Artifact Registry at
us-central1-docker.pkg.dev/plantonhq/planton; set that to pull from
Google, or name a mirror of your own. A component's image.repository,
when set, wins over this root. Requires a planton-operator chart that
knows this field (0.22.0 or newer); an older definition refuses the
declaration.

- rule: image_registry is a registry root such as "us-central1-docker.pkg.dev/plantonhq/planton": no scheme and no trailing slash
- rule: {"ignore":"IGNORE_IF_ZERO_VALUE"}

### spec.temporal

`KubernetesPlantonPlatformTemporal`

Sizes Temporal, the platform's job engine, one server service at a time.
History holds workflow state and is the one that grows. Requires a
planton-operator chart >= 0.23.0.

### spec.temporal.frontend

`KubernetesPlantonPlatformTemporalService`

The gateway clients and workers connect to.

### spec.temporal.frontend.resources

`ContainerResources`

The service's CPU and memory; its default is on the service's field in
KubernetesPlantonPlatformTemporal. Every quantity is merged on its own
with that default: a quantity set here wins, one left unset keeps the
default. A request above its limit is refused before anything changes.
Changing it rolls the service's pods. Requires a planton-operator chart
>= 0.23.0.

### spec.temporal.frontend.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.temporal.frontend.resources.limits.cpu

`string`

### spec.temporal.frontend.resources.limits.memory

`string`

### spec.temporal.frontend.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.temporal.frontend.resources.requests.cpu

`string`

### spec.temporal.frontend.resources.requests.memory

`string`

### spec.temporal.history

`KubernetesPlantonPlatformTemporalService`

Owns workflow state and its caches: the service that grows.

### spec.temporal.history.resources

`ContainerResources`

The service's CPU and memory; its default is on the service's field in
KubernetesPlantonPlatformTemporal. Every quantity is merged on its own
with that default: a quantity set here wins, one left unset keeps the
default. A request above its limit is refused before anything changes.
Changing it rolls the service's pods. Requires a planton-operator chart
>= 0.23.0.

### spec.temporal.history.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.temporal.history.resources.limits.cpu

`string`

### spec.temporal.history.resources.limits.memory

`string`

### spec.temporal.history.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.temporal.history.resources.requests.cpu

`string`

### spec.temporal.history.resources.requests.memory

`string`

### spec.temporal.matching

`KubernetesPlantonPlatformTemporalService`

Manages task queues and dispatches work.

### spec.temporal.matching.resources

`ContainerResources`

The service's CPU and memory; its default is on the service's field in
KubernetesPlantonPlatformTemporal. Every quantity is merged on its own
with that default: a quantity set here wins, one left unset keeps the
default. A request above its limit is refused before anything changes.
Changing it rolls the service's pods. Requires a planton-operator chart
>= 0.23.0.

### spec.temporal.matching.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.temporal.matching.resources.limits.cpu

`string`

### spec.temporal.matching.resources.limits.memory

`string`

### spec.temporal.matching.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.temporal.matching.resources.requests.cpu

`string`

### spec.temporal.matching.resources.requests.memory

`string`

### spec.temporal.worker

`KubernetesPlantonPlatformTemporalService`

Runs Temporal's own system workflows.

### spec.temporal.worker.resources

`ContainerResources`

The service's CPU and memory; its default is on the service's field in
KubernetesPlantonPlatformTemporal. Every quantity is merged on its own
with that default: a quantity set here wins, one left unset keeps the
default. A request above its limit is refused before anything changes.
Changing it rolls the service's pods. Requires a planton-operator chart
>= 0.23.0.

### spec.temporal.worker.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.temporal.worker.resources.limits.cpu

`string`

### spec.temporal.worker.resources.limits.memory

`string`

### spec.temporal.worker.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.temporal.worker.resources.requests.cpu

`string`

### spec.temporal.worker.resources.requests.memory

`string`

### spec.openfga

`KubernetesPlantonPlatformOpenFga`

Sizes OpenFGA, the platform's authorization engine. Requires a
planton-operator chart >= 0.23.0.

### spec.openfga.resources

`ContainerResources`

The authorization engine (OpenFGA)'s CPU and memory. Unset, it runs the operator's measured
default: 50m CPU and 64Mi memory requested, a 256Mi memory limit, no
CPU limit (a limit throttles cold starts, so the operator never sets one;
set one if your cluster's policy requires it).
Every quantity is merged on its own with the operator's default: a
quantity set here wins, one left unset keeps the default, so raising one
limit never means restating the numbers beside it. A request above its
limit is refused before anything changes, naming the field. The sizes in
effect are reported in the platform's status.components.<component>.sizing.
Changing it rolls the component's pods. Requires a planton-operator chart
>= 0.23.0: an older operator's definition drops the field without a word,
which the status's sizing then shows as the default.

### spec.openfga.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.openfga.resources.limits.cpu

`string`

### spec.openfga.resources.limits.memory

`string`

### spec.openfga.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.openfga.resources.requests.cpu

`string`

### spec.openfga.resources.requests.memory

`string`

### spec.github

`KubernetesPlantonPlatformGithub`

The GitHub hosts this install works with, the GitHub App registered for
the whole install on each, and whether each host can deliver webhooks
to the install. With an App declared, every organization connects in
one click: the control plane signs installation tokens with the App's
key and verifies its deliveries with the App's webhook secret, both
read from Secrets in the platform's namespace as mounted files, so a
rotated key is live on the next token. Absent, the install offers
github.com with "bring your own App" and judges webhooks by the front
door, the right posture for an adopter on github.com who has declared
nothing. Requires a planton-operator chart that knows this field
(0.14.1 or newer) and a platform version whose control plane reads it.

- rule: each GitHub host is declared once: two entries name the same host

### spec.github.hosts

`[]KubernetesPlantonPlatformGithubHost`

The GitHub hosts, in the order the connection wizard offers them.
Declare github.com to give it an App or to say it explicitly; declare a
GitHub Enterprise Server to make it the first choice. A host left out
can still be typed by hand in a connection, without an install App.

- rule: {"repeated":{"maxItems":"8"}}

### spec.github.hosts[].host

`string` · required

The hostname as people type it in a browser: github.com, or a GitHub
Enterprise Server such as github.example.com. A hostname, never a URL;
the control plane derives the API address.

- rule: {"string":{"minLen":"1","maxLen":"253","pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)+$"}}

### spec.github.hosts[].app

`KubernetesPlantonPlatformGithubApp`

A GitHub App registered on this host for the whole install. With it,
every organization connects in one click and gets webhooks and check
runs; without it, teams bring their own App. The App must be
registered on this host: an App on github.com cannot sign for an
enterprise server.

### spec.github.hosts[].app.clientId

`string` · required

The App's Client ID, from its settings page. Not a secret.

- rule: {"string":{"minLen":"1"}}

### spec.github.hosts[].app.privateKeySecretRef

`KubernetesPlantonPlatformSecretKeyRef` · required

The Secret key holding the App's private key as GitHub generated it:
the PEM text, unencoded.

- rule: {"required":true}

### spec.github.hosts[].app.privateKeySecretRef.name

`string` · required

Secret name (in the platform's namespace).

- rule: {"string":{"minLen":"1"}}

### spec.github.hosts[].app.privateKeySecretRef.key

`string` · required

Key within the Secret holding the value.

- rule: {"string":{"minLen":"1"}}

### spec.github.hosts[].app.webhookSecretRef

`KubernetesPlantonPlatformSecretKeyRef`

The Secret key holding the webhook secret set on the App, so its
deliveries are verified as the App's own. Leave it out only on a host
that cannot deliver webhooks at all.

### spec.github.hosts[].app.webhookSecretRef.name

`string` · required

Secret name (in the platform's namespace).

- rule: {"string":{"minLen":"1"}}

### spec.github.hosts[].app.webhookSecretRef.key

`string` · required

Key within the Secret holding the value.

- rule: {"string":{"minLen":"1"}}

### spec.github.hosts[].app.clientSecretRef

`KubernetesPlantonPlatformSecretKeyRef`

The Secret key holding one of the App's client secrets (generated on
its settings page), the text exactly as GitHub showed it. GitHub tells
the platform who a person is only through the App's own sign-in, which
needs this secret: it is how a team links an installation of the App,
and how a GitHub owner approves one. Without it the App still mints
tokens, but linking an installation is refused and the connection
wizard says why.

### spec.github.hosts[].app.clientSecretRef.name

`string` · required

Secret name (in the platform's namespace).

- rule: {"string":{"minLen":"1"}}

### spec.github.hosts[].app.clientSecretRef.key

`string` · required

Key within the Secret holding the value.

- rule: {"string":{"minLen":"1"}}

### spec.github.hosts[].webhooks

`string` · optional (explicit presence)

Whether this host can deliver webhooks to the install: auto (judge by
the front door, reachable when it is on the public internet),
reachable (an enterprise server on the install's private network), or
unreachable (a public host that cannot reach a door public only inside
a corporate perimeter). Where webhooks cannot arrive, Planton checks
GitHub for pushes and every team is told so. Platform default: auto.

- default: `auto`
- rule: {"string":{"in":["","auto","reachable","unreachable"]}}

### spec.github.hostLogin

`bool`

Let connections use a GitHub sign-in the control plane's own process
carries (a GITHUB_TOKEN in its environment). Off by default on a
shared install, because that token would act for everyone.

### spec.observability

`KubernetesPlantonPlatformObservability`

Where the platform's traces go. Metrics need no setting: the control
plane and the runner always serve Prometheus metrics, inside the cluster
only, on their Services' port named `metrics` (9464; the control plane
at `/actuator/prometheus`, the runner at `/metrics`), and logs are one
JSON object per line on stdout, each carrying its trace_id. Absent,
nothing is traced. Requires a planton-operator chart that knows this
field (0.27.0 or newer).

### spec.observability.otlpHttpEndpoint

`string | valueFrom`

The OTLP/HTTP base address of the trace store, such as
`http://cluster-traces-collector.observability.svc.cluster.local:4318`.
Set, every API request is traced there, and the console relays its
browser spans to the same store, so a page load and the calls it made
are one trace; the platform appends `/v1/traces` itself. By reference to
the collector (or Tempo, or SigNoz) the address follows that resource's
`otlp_http_endpoint` output. Setting it is the switch: there is no
separate enabled flag to disagree with it.

- references: KubernetesOtelCollector (`status.outputs.otlp_http_endpoint`), KubernetesTempo (`status.outputs.otlp_http_endpoint`), KubernetesSignoz (`status.outputs.otlp_http_endpoint`)
- rule: otlp_http_endpoint is the trace store's OTLP/HTTP base address, such as http://cluster-traces-collector.observability.svc.cluster.local:4318: http:// or https://, no trailing slash, and no /v1/ signal path (the platform adds /v1/traces itself)
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesOtelCollector, name: <that resource's name>, fieldPath: status.outputs.otlp_http_endpoint}} -- a bare string does not parse

## Validation Rules

- `spec.vault.backup_needs_surviving_keys`: a backup carries the vault's data, but under the built-in seal the vault's keys live in a Secret that is deleted with the platform — set vault.init_secret_name to a Secret you own (and keep a copy outside the cluster), or declare vault.auto_unseal so a restored vault opens from your cloud key
- `spec.vault.off_keeps_its_secrets_key_for_backups`: with the vault off, the platform's secrets are sealed with its secrets key, which lives in a Secret deleted with the platform — to back up or restore the database, set control_plane.secrets_key_secret_name to a Secret you own (and keep a copy outside the cluster)
- `spec.bootstrap.secret_backend.platform_needs_vault`: bootstrap.secret_backend.type 'platform' stores secrets in the bundled vault, which vault.enabled: false has opted out of — re-enable the vault or use type awsSecretsManager

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesPlantonPlatform, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | Namespace the platform lives in. |
| `status.outputs.platform_name` | `string` | The platform name (the PlantonPlatform CR name — the prefix of every object the operator creates for this platform). |
| `status.outputs.gateway_service` | `string` | The built-in front-door gateway Service ("{platform_name}-gateway") — console, API, and sign-in on one origin. |
| `status.outputs.setup_code_secret` | `string` | The Secret holding the first-run setup code ("{platform_name}-identity-setup-code") — the console's setup page asks for this code when the first visitor becomes the admin. |
| `status.outputs.port_forward_command` | `string` | The exact command that opens the platform's door on this machine. |
| `status.outputs.setup_code_command` | `string` | The exact command that reads the first-run setup code. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.database.postgresql.backup.objectStore.r2.accountId` | CloudflareR2Bucket | `status.outputs.account_id` |
| `spec.database.postgresql.backup.objectStore.r2.jurisdiction` | CloudflareR2Bucket | `status.outputs.jurisdiction` |
| `spec.database.postgresql.backup.objectStore.r2.credentials.accessKeyId` | CloudflareAccountApiToken | `status.outputs.r2_access_key_id` |
| `spec.database.postgresql.backup.objectStore.r2.credentials.secretAccessKey` | CloudflareAccountApiToken | `status.outputs.r2_secret_access_key` |
| `spec.database.postgresql.recoverFrom.objectStore.r2.accountId` | CloudflareR2Bucket | `status.outputs.account_id` |
| `spec.database.postgresql.recoverFrom.objectStore.r2.jurisdiction` | CloudflareR2Bucket | `status.outputs.jurisdiction` |
| `spec.database.postgresql.recoverFrom.objectStore.r2.credentials.accessKeyId` | CloudflareAccountApiToken | `status.outputs.r2_access_key_id` |
| `spec.database.postgresql.recoverFrom.objectStore.r2.credentials.secretAccessKey` | CloudflareAccountApiToken | `status.outputs.r2_secret_access_key` |
| `spec.ingress.gatewayRef.name` | KubernetesGateway | `status.outputs.gateway_name` |
| `spec.ingress.gatewayRef.namespace` | KubernetesGateway | `status.outputs.namespace` |
| `spec.vault.autoUnseal.gcpKms.project` | GcpProject | `status.outputs.project_id` |
| `spec.vault.autoUnseal.gcpKms.keyRing` | GcpKmsKeyRing | `status.outputs.key_ring_name` |
| `spec.vault.autoUnseal.gcpKms.cryptoKey` | GcpKmsKey | `status.outputs.key_name` |
| `spec.vault.autoUnseal.gcpKms.workloadIdentityServiceAccount` | GcpServiceAccount | `status.outputs.email` |
| `spec.observability.otlpHttpEndpoint` | KubernetesOtelCollector | `status.outputs.otlp_http_endpoint` |
| `spec.observability.otlpHttpEndpoint` | KubernetesTempo | `status.outputs.otlp_http_endpoint` |
| `spec.observability.otlpHttpEndpoint` | KubernetesSignoz | `status.outputs.otlp_http_endpoint` |

## See Also

- [Overview](../README.md)
