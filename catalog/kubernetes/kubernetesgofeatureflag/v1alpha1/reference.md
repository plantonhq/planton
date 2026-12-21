# KubernetesGoFeatureFlag

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesGoFeatureFlagSpec** installs the GO Feature Flag relay proxy -
an OpenFeature-native feature flag server - from the official `relay-proxy`
chart (https://charts.gofeatureflag.org, chart 1.56.x = GO Feature Flag
v1.56). The relay reads flag files from one or more retrievers, evaluates
flags for any OpenFeature SDK (REST, OFREP, and the flag-configuration
endpoint in-process providers sync from), notifies on every flag change,
and exports evaluation events.

This component deploys the ENGINE. The flags themselves are DATA with
their own lifecycle: declare them as a KubernetesGoFeatureFlagFlagFile
(typed, validated flags rendered into a ConfigMap) and point a
`config_map` retriever at it, or let the relay read a flag file from Git,
HTTP, object storage, or a database. A flag flip then edits the flag file
only - the relay is never re-applied, and the relay picks the change up on
its next poll with no restart.

TWO MODES (the relay accepts exactly one): `flag_source` serves one flag
file set to every caller; `flag_sets` serves several isolated flag sets,
each selected by the API key the caller presents.

SECRETS: every token, password, webhook URL and API key is written by the
module into its own Secret and reaches the relay as an environment
variable. None is ever rendered into the chart's configuration ConfigMap.

NOT MODELED, BY DESIGN (verified at chart 1.56.0 / relay v1.56.0):
- exposure: compose a Gateway API route against the `service` output
  instead of the chart's ingress block;
- server modes `lambda` and `unixsocket` and the listen host: a
  Kubernetes Service reaches only an all-interfaces HTTP listener, so the
  module pins `server.mode: http` on 0.0.0.0;
- `persistentFlagConfigurationFile`, the `file` retriever, the `file`
  exporter and the HTTP retriever's client-certificate paths: each needs a
  file mounted into the container, and the chart mounts no volume besides
  its own configuration;
- the flag-set `environment` key, which the relay parses but never reads;
- the singular `retriever`/`exporter` keys, `openTelemetryOtlpEndpoint`
  (an alias of `otel.exporter.otlp.endpoint`) and the deprecated keys
  (`listen`, top-level `monitoringPort`, `enableSwagger`, `host`,
  `apiKeys`, `startAsAwsLambda`, `notifier`, `githubToken`,
  `slackWebhookUrl`): the lists and current keys below cover them.

## Example

```yaml
# Full-surface development manifest - exercises every module-rendered arm so
# the offline plan/preview proofs cover what the kind-cluster lanes exclude:
# every retriever, notifier and exporter kind (their secrets riding the
# module-owned env Secret), authorized keys, telemetry, Swagger, the runtime
# switches, HPA, PDB, scheduling, security contexts, extra environment, the
# ServiceMonitor, and the helm_values escape hatch with its fullnameOverride
# re-pin. Every secret below is a development literal; a real manifest holds
# managed-secret references ($secret/<slug>) in these fields.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesGoFeatureFlag
metadata:
  name: goff-dev
spec:
  namespace:
    value: goff-dev
  createNamespace: true
  chartVersion: 1.56.0
  image:
    repository: gofeatureflag/go-feature-flag
    tag: v1.56.0
    pullPolicy: IfNotPresent
    pullSecretNames:
      - registry-mirror
  replicas: 2
  resources:
    limits:
      cpu: 1000m
      memory: 512Mi
    requests:
      cpu: 100m
      memory: 128Mi
  hpa:
    enabled: true
    minReplicas: 2
    maxReplicas: 6
    targetCpuUtilizationPercent: 70
  pdb:
    enabled: true
    minAvailable: "1"
  server:
    port: 1031
    monitoringPort: 1032
    serviceType: ClusterIP
  log:
    level: info
    format: json
  authorizedKeys:
    admin:
      - dev-admin-key
    evaluation:
      - dev-evaluation-key
  flagSource:
    retrievers:
      - configMap:
          configMapName:
            value: goff-dev-flags
          key:
            value: flags.goff.yaml
      - http:
          url: https://flags.example.com/flags.yaml
          method: GET
          headers:
            Accept: application/yaml
          sensitiveHeaders:
            Authorization: Bearer dev-http-token
          timeoutMs: 5000
      - github:
          repositorySlug: acme/flags
          path: flags/release.goff.yaml
          branch: main
          token: dev-github-token
      - gitlab:
          repositorySlug: acme/platform/flags
          path: flags.goff.yaml
          baseUrl: https://gitlab.example.com
          token: dev-gitlab-token
      - bitbucket:
          repositorySlug: acme/flags
          path: flags.goff.yaml
          token: dev-bitbucket-token
      - s3:
          bucket: acme-flags
          item: flags.goff.yaml
      - googleStorage:
          bucket: acme-flags
          object: flags.goff.yaml
      - azureBlobStorage:
          accountName: acmeflags
          accountKey: dev-azure-key
          container: flags
          object: flags.goff.yaml
      - mongodb:
          uri: mongodb://flags:dev-mongo-password@mongo:27017
          database: flags
          collection: flags
      - redis:
          options:
            addr: redis:6379
            password: dev-redis-password
            db: 2
            tlsEnabled: true
            poolSize: 20
          prefix: "goff:"
      - postgresql:
          uri: postgres://flags:dev-pg-password@postgres:5432/flags?sslmode=require
          table: flags
          columns:
            flag_name: name
    notifiers:
      - slack:
          webhookUrl: https://hooks.slack.com/services/dev/slack
      - microsoftTeams:
          webhookUrl: https://acme.webhook.office.com/dev/teams
      - discord:
          webhookUrl: https://discord.com/api/webhooks/dev/discord
      - webhook:
          endpointUrl: https://ops.example.com/flag-changes
          secret: dev-webhook-signing-secret
          meta:
            environment: dev
          headers:
            X-Source: goff-dev
          sensitiveHeaders:
            X-Api-Key: dev-webhook-api-key
    exporters:
      - log:
          logFormat: '[{{ .FormattedDate}}] {{ .Key}}={{ .Value}}'
        eventType: feature
      - webhook:
          endpointUrl: https://events.example.com/goff
          secret: dev-exporter-signing-secret
        flushIntervalMs: 10000
        maxEventInMemory: 5000
      - s3:
          bucket: acme-flag-events
          path: goff/
          file:
            format: Parquet
            parquetCompressionCodec: ZSTD
      - googleStorage:
          bucket: acme-flag-events
          file:
            format: CSV
            csvTemplate: "{{ .Key}};{{ .Value}}\n"
      - azureBlobStorage:
          accountName: acmeevents
          accountKey: dev-azure-events-key
          container: events
      - sqs:
          queueUrl: https://sqs.us-east-1.amazonaws.com/123456789012/flag-events
      - kinesis:
          streamName: flag-events
      - pubsub:
          projectId: acme-dev
          topic: flag-events
      - bigquery:
          projectId: acme-dev
          datasetId: flags
          tableName: events
          googleCredentials: '{"type":"service_account"}'
          autoMigrate: true
      - kafka:
          topic: flag-events
          addresses:
            - kafka:9092
          config:
            Net:
              SASL:
                Enable: true
                Mechanism: SCRAM-SHA-512
                User: goff
          saslPassword: dev-kafka-password
      - opentelemetry:
          tracerName: goff-dev
    fileFormat: yaml
    pollingIntervalMs: 15000
    startWithRetrieverError: true
    enablePollingJitter: true
    disableNotifierOnInit: true
    evaluationContextEnrichment:
      region: us-east-1
      tier: 2
  ofrepEventStream:
    baseUrl: https://flags.example.com
    inactivityDelaySec: 120
  telemetry:
    otlpEndpoint: http://otel-collector:4318
    otlpProtocol: http/protobuf
    serviceName: goff-dev
    tracesSampler: jaeger_remote
    resourceAttributes:
      deployment.environment: dev
    jaegerSampler:
      managerHostPort: http://jaeger:5778
      refreshInterval: 1m
      maxOperations: 100
  swagger:
    enabled: true
    host: flags.example.com
  runtime:
    hideBanner: true
    enableBulkMetricFlagNames: true
    exporterCleanQueueInterval: 1m
    envVariablePrefix: GOFFRELAY_
  metrics:
    serviceMonitorEnabled: true
    serviceMonitorLabels:
      release: kube-prometheus-stack
  scheduling:
    nodeSelector:
      kubernetes.io/os: linux
    tolerations:
      - key: dedicated
        operator: Equal
        value: platform
        effect: NoSchedule
    affinity:
      podAntiAffinity:
        preferredDuringSchedulingIgnoredDuringExecution:
          - weight: 100
            podAffinityTerm:
              labelSelector:
                matchLabels:
                  app.kubernetes.io/name: relay-proxy
              topologyKey: kubernetes.io/hostname
  serviceAccount:
    annotations:
      iam.gke.io/gcp-service-account: goff-dev@acme-dev.iam.gserviceaccount.com
  podAnnotations:
    sidecar.istio.io/inject: "false"
  podLabels:
    team: platform
  commonLabels:
    app.kubernetes.io/part-of: feature-flags
  podSecurityContext:
    runAsNonRoot: true
    runAsUser: 65532
  containerSecurityContext:
    readOnlyRootFilesystem: true
    allowPrivilegeEscalation: false
    capabilities:
      drop:
        - ALL
  extraEnv:
    AWS_REGION: us-east-1
  extraEnvFromSecret:
    AWS_ACCESS_KEY_ID:
      name: aws-credentials
      key: access-key-id
  helmValues: |
    extraManifests: []
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.chartVersion` | `string` |  | `1.56.0` |  |
| `spec.image` | `KubernetesGoFeatureFlagImage` |  |  |  |
| `spec.image.repository` | `string` |  | `gofeatureflag/go-feature-flag` |  |
| `spec.image.tag` | `string` |  |  |  |
| `spec.image.fips` | `bool` |  |  |  |
| `spec.image.pullPolicy` | `string` |  | `IfNotPresent` |  |
| `spec.image.pullSecretNames` | `[]string` |  |  |  |
| `spec.replicas` | `int32` |  | `1` |  |
| `spec.resources` | `ContainerResources` |  |  |  |
| `spec.resources.limits` | `CpuMemory` |  |  |  |
| `spec.resources.limits.cpu` | `string` |  |  |  |
| `spec.resources.limits.memory` | `string` |  |  |  |
| `spec.resources.requests` | `CpuMemory` |  |  |  |
| `spec.resources.requests.cpu` | `string` |  |  |  |
| `spec.resources.requests.memory` | `string` |  |  |  |
| `spec.hpa` | `KubernetesGoFeatureFlagHpa` |  |  |  |
| `spec.hpa.enabled` | `bool` |  |  |  |
| `spec.hpa.minReplicas` | `int32` |  | `1` |  |
| `spec.hpa.maxReplicas` | `int32` |  | `10` |  |
| `spec.hpa.targetCpuUtilizationPercent` | `int32` |  | `80` |  |
| `spec.hpa.targetMemoryUtilizationPercent` | `int32` |  |  |  |
| `spec.pdb` | `KubernetesGoFeatureFlagPdb` |  |  |  |
| `spec.pdb.enabled` | `bool` |  |  |  |
| `spec.pdb.minAvailable` | `string` |  |  |  |
| `spec.pdb.maxUnavailable` | `string` |  |  |  |
| `spec.server` | `KubernetesGoFeatureFlagServer` |  |  |  |
| `spec.server.port` | `int32` |  | `1031` |  |
| `spec.server.monitoringPort` | `int32` |  | `1032` |  |
| `spec.server.serviceType` | `string` |  | `ClusterIP` |  |
| `spec.log` | `KubernetesGoFeatureFlagLog` |  |  |  |
| `spec.log.level` | `string` |  | `info` |  |
| `spec.log.format` | `string` |  | `json` |  |
| `spec.authorizedKeys` | `KubernetesGoFeatureFlagAuthorizedKeys` |  |  |  |
| `spec.authorizedKeys.admin` | `[]string` (sensitive) |  |  |  |
| `spec.authorizedKeys.evaluation` | `[]string` (sensitive) |  |  |  |
| `spec.flagSource` | `KubernetesGoFeatureFlagFlagSource` |  |  |  |
| `spec.flagSource.retrievers` | `[]KubernetesGoFeatureFlagRetriever` | yes |  |  |
| `spec.flagSource.retrievers[].configMap` | `KubernetesGoFeatureFlagConfigMapRetriever` |  |  |  |
| `spec.flagSource.retrievers[].configMap.configMapName` | `string \| valueFrom` | yes |  | KubernetesGoFeatureFlagFlagFile (`status.outputs.config_map_name`) |
| `spec.flagSource.retrievers[].configMap.key` | `string \| valueFrom` | yes |  | KubernetesGoFeatureFlagFlagFile (`status.outputs.key`) |
| `spec.flagSource.retrievers[].configMap.namespace` | `string \| valueFrom` |  |  | KubernetesNamespace (`spec.name`) |
| `spec.flagSource.retrievers[].http` | `KubernetesGoFeatureFlagHttpRetriever` |  |  |  |
| `spec.flagSource.retrievers[].http.url` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].http.method` | `string` |  |  |  |
| `spec.flagSource.retrievers[].http.body` | `string` |  |  |  |
| `spec.flagSource.retrievers[].http.headers` | `map<string, string>` |  |  |  |
| `spec.flagSource.retrievers[].http.sensitiveHeaders` | `map<string, string>` (sensitive) |  |  |  |
| `spec.flagSource.retrievers[].http.timeoutMs` | `int32` |  |  |  |
| `spec.flagSource.retrievers[].github` | `KubernetesGoFeatureFlagGitRetriever` |  |  |  |
| `spec.flagSource.retrievers[].github.repositorySlug` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].github.path` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].github.branch` | `string` |  |  |  |
| `spec.flagSource.retrievers[].github.token` | `string` (sensitive) |  |  |  |
| `spec.flagSource.retrievers[].github.baseUrl` | `string` |  |  |  |
| `spec.flagSource.retrievers[].github.timeoutMs` | `int32` |  |  |  |
| `spec.flagSource.retrievers[].gitlab` | `KubernetesGoFeatureFlagGitRetriever` |  |  |  |
| `spec.flagSource.retrievers[].gitlab.repositorySlug` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].gitlab.path` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].gitlab.branch` | `string` |  |  |  |
| `spec.flagSource.retrievers[].gitlab.token` | `string` (sensitive) |  |  |  |
| `spec.flagSource.retrievers[].gitlab.baseUrl` | `string` |  |  |  |
| `spec.flagSource.retrievers[].gitlab.timeoutMs` | `int32` |  |  |  |
| `spec.flagSource.retrievers[].bitbucket` | `KubernetesGoFeatureFlagGitRetriever` |  |  |  |
| `spec.flagSource.retrievers[].bitbucket.repositorySlug` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].bitbucket.path` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].bitbucket.branch` | `string` |  |  |  |
| `spec.flagSource.retrievers[].bitbucket.token` | `string` (sensitive) |  |  |  |
| `spec.flagSource.retrievers[].bitbucket.baseUrl` | `string` |  |  |  |
| `spec.flagSource.retrievers[].bitbucket.timeoutMs` | `int32` |  |  |  |
| `spec.flagSource.retrievers[].s3` | `KubernetesGoFeatureFlagS3Retriever` |  |  |  |
| `spec.flagSource.retrievers[].s3.bucket` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].s3.item` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].googleStorage` | `KubernetesGoFeatureFlagGcsRetriever` |  |  |  |
| `spec.flagSource.retrievers[].googleStorage.bucket` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].googleStorage.object` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].azureBlobStorage` | `KubernetesGoFeatureFlagAzureBlobRetriever` |  |  |  |
| `spec.flagSource.retrievers[].azureBlobStorage.accountName` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].azureBlobStorage.accountKey` | `string` (sensitive) |  |  |  |
| `spec.flagSource.retrievers[].azureBlobStorage.container` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].azureBlobStorage.object` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].mongodb` | `KubernetesGoFeatureFlagMongoDbRetriever` |  |  |  |
| `spec.flagSource.retrievers[].mongodb.uri` | `string` (sensitive) | yes |  |  |
| `spec.flagSource.retrievers[].mongodb.database` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].mongodb.collection` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].redis` | `KubernetesGoFeatureFlagRedisRetriever` |  |  |  |
| `spec.flagSource.retrievers[].redis.options` | `KubernetesGoFeatureFlagRedisOptions` | yes |  |  |
| `spec.flagSource.retrievers[].redis.options.addr` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].redis.options.network` | `string` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.username` | `string` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.password` | `string` (sensitive) |  |  |  |
| `spec.flagSource.retrievers[].redis.options.db` | `int32` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.tlsEnabled` | `bool` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.protocol` | `int32` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.clientName` | `string` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.identitySuffix` | `string` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.disableIdentity` | `bool` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.maxRetries` | `int32` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.minRetryBackoffMs` | `int64` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.maxRetryBackoffMs` | `int64` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.dialTimeoutMs` | `int64` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.readTimeoutMs` | `int64` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.writeTimeoutMs` | `int64` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.contextTimeoutEnabled` | `bool` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.poolFifo` | `bool` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.poolSize` | `int32` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.poolTimeoutMs` | `int64` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.minIdleConns` | `int32` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.maxIdleConns` | `int32` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.connMaxIdleTimeMs` | `int64` |  |  |  |
| `spec.flagSource.retrievers[].redis.options.connMaxLifetimeMs` | `int64` |  |  |  |
| `spec.flagSource.retrievers[].redis.prefix` | `string` |  |  |  |
| `spec.flagSource.retrievers[].postgresql` | `KubernetesGoFeatureFlagPostgresRetriever` |  |  |  |
| `spec.flagSource.retrievers[].postgresql.uri` | `string` (sensitive) | yes |  |  |
| `spec.flagSource.retrievers[].postgresql.table` | `string` | yes |  |  |
| `spec.flagSource.retrievers[].postgresql.columns` | `map<string, string>` |  |  |  |
| `spec.flagSource.notifiers` | `[]KubernetesGoFeatureFlagNotifier` |  |  |  |
| `spec.flagSource.notifiers[].slack` | `KubernetesGoFeatureFlagWebhookUrlNotifier` |  |  |  |
| `spec.flagSource.notifiers[].slack.webhookUrl` | `string` (sensitive) | yes |  |  |
| `spec.flagSource.notifiers[].microsoftTeams` | `KubernetesGoFeatureFlagWebhookUrlNotifier` |  |  |  |
| `spec.flagSource.notifiers[].microsoftTeams.webhookUrl` | `string` (sensitive) | yes |  |  |
| `spec.flagSource.notifiers[].discord` | `KubernetesGoFeatureFlagWebhookUrlNotifier` |  |  |  |
| `spec.flagSource.notifiers[].discord.webhookUrl` | `string` (sensitive) | yes |  |  |
| `spec.flagSource.notifiers[].webhook` | `KubernetesGoFeatureFlagWebhookNotifier` |  |  |  |
| `spec.flagSource.notifiers[].webhook.endpointUrl` | `string` | yes |  |  |
| `spec.flagSource.notifiers[].webhook.secret` | `string` (sensitive) |  |  |  |
| `spec.flagSource.notifiers[].webhook.meta` | `map<string, string>` |  |  |  |
| `spec.flagSource.notifiers[].webhook.headers` | `map<string, string>` |  |  |  |
| `spec.flagSource.notifiers[].webhook.sensitiveHeaders` | `map<string, string>` (sensitive) |  |  |  |
| `spec.flagSource.exporters` | `[]KubernetesGoFeatureFlagExporter` |  |  |  |
| `spec.flagSource.exporters[].webhook` | `KubernetesGoFeatureFlagWebhookExporter` |  |  |  |
| `spec.flagSource.exporters[].webhook.endpointUrl` | `string` | yes |  |  |
| `spec.flagSource.exporters[].webhook.secret` | `string` (sensitive) |  |  |  |
| `spec.flagSource.exporters[].webhook.meta` | `map<string, string>` |  |  |  |
| `spec.flagSource.exporters[].webhook.headers` | `map<string, string>` |  |  |  |
| `spec.flagSource.exporters[].webhook.sensitiveHeaders` | `map<string, string>` (sensitive) |  |  |  |
| `spec.flagSource.exporters[].log` | `KubernetesGoFeatureFlagLogExporter` |  |  |  |
| `spec.flagSource.exporters[].log.logFormat` | `string` |  |  |  |
| `spec.flagSource.exporters[].s3` | `KubernetesGoFeatureFlagS3Exporter` |  |  |  |
| `spec.flagSource.exporters[].s3.bucket` | `string` | yes |  |  |
| `spec.flagSource.exporters[].s3.path` | `string` |  |  |  |
| `spec.flagSource.exporters[].s3.file` | `KubernetesGoFeatureFlagEventFileFormat` |  |  |  |
| `spec.flagSource.exporters[].s3.file.format` | `string` |  |  |  |
| `spec.flagSource.exporters[].s3.file.filename` | `string` |  |  |  |
| `spec.flagSource.exporters[].s3.file.csvTemplate` | `string` |  |  |  |
| `spec.flagSource.exporters[].s3.file.parquetCompressionCodec` | `string` |  |  |  |
| `spec.flagSource.exporters[].googleStorage` | `KubernetesGoFeatureFlagGcsExporter` |  |  |  |
| `spec.flagSource.exporters[].googleStorage.bucket` | `string` | yes |  |  |
| `spec.flagSource.exporters[].googleStorage.path` | `string` |  |  |  |
| `spec.flagSource.exporters[].googleStorage.file` | `KubernetesGoFeatureFlagEventFileFormat` |  |  |  |
| `spec.flagSource.exporters[].googleStorage.file.format` | `string` |  |  |  |
| `spec.flagSource.exporters[].googleStorage.file.filename` | `string` |  |  |  |
| `spec.flagSource.exporters[].googleStorage.file.csvTemplate` | `string` |  |  |  |
| `spec.flagSource.exporters[].googleStorage.file.parquetCompressionCodec` | `string` |  |  |  |
| `spec.flagSource.exporters[].azureBlobStorage` | `KubernetesGoFeatureFlagAzureBlobExporter` |  |  |  |
| `spec.flagSource.exporters[].azureBlobStorage.accountName` | `string` | yes |  |  |
| `spec.flagSource.exporters[].azureBlobStorage.accountKey` | `string` (sensitive) |  |  |  |
| `spec.flagSource.exporters[].azureBlobStorage.container` | `string` | yes |  |  |
| `spec.flagSource.exporters[].azureBlobStorage.path` | `string` |  |  |  |
| `spec.flagSource.exporters[].azureBlobStorage.file` | `KubernetesGoFeatureFlagEventFileFormat` |  |  |  |
| `spec.flagSource.exporters[].azureBlobStorage.file.format` | `string` |  |  |  |
| `spec.flagSource.exporters[].azureBlobStorage.file.filename` | `string` |  |  |  |
| `spec.flagSource.exporters[].azureBlobStorage.file.csvTemplate` | `string` |  |  |  |
| `spec.flagSource.exporters[].azureBlobStorage.file.parquetCompressionCodec` | `string` |  |  |  |
| `spec.flagSource.exporters[].sqs` | `KubernetesGoFeatureFlagSqsExporter` |  |  |  |
| `spec.flagSource.exporters[].sqs.queueUrl` | `string` | yes |  |  |
| `spec.flagSource.exporters[].kinesis` | `KubernetesGoFeatureFlagKinesisExporter` |  |  |  |
| `spec.flagSource.exporters[].kinesis.streamArn` | `string` |  |  |  |
| `spec.flagSource.exporters[].kinesis.streamName` | `string` |  |  |  |
| `spec.flagSource.exporters[].kinesis.format` | `string` |  |  |  |
| `spec.flagSource.exporters[].pubsub` | `KubernetesGoFeatureFlagPubSubExporter` |  |  |  |
| `spec.flagSource.exporters[].pubsub.projectId` | `string` | yes |  |  |
| `spec.flagSource.exporters[].pubsub.topic` | `string` | yes |  |  |
| `spec.flagSource.exporters[].bigquery` | `KubernetesGoFeatureFlagBigQueryExporter` |  |  |  |
| `spec.flagSource.exporters[].bigquery.projectId` | `string` | yes |  |  |
| `spec.flagSource.exporters[].bigquery.datasetId` | `string` | yes |  |  |
| `spec.flagSource.exporters[].bigquery.tableName` | `string` |  |  |  |
| `spec.flagSource.exporters[].bigquery.googleCredentials` | `string` (sensitive) |  |  |  |
| `spec.flagSource.exporters[].bigquery.autoMigrate` | `bool` |  |  |  |
| `spec.flagSource.exporters[].kafka` | `KubernetesGoFeatureFlagKafkaExporter` |  |  |  |
| `spec.flagSource.exporters[].kafka.topic` | `string` | yes |  |  |
| `spec.flagSource.exporters[].kafka.addresses` | `[]string` | yes |  |  |
| `spec.flagSource.exporters[].kafka.config` | `object` |  |  |  |
| `spec.flagSource.exporters[].kafka.saslPassword` | `string` (sensitive) |  |  |  |
| `spec.flagSource.exporters[].opentelemetry` | `KubernetesGoFeatureFlagOpenTelemetryExporter` |  |  |  |
| `spec.flagSource.exporters[].opentelemetry.tracerName` | `string` |  |  |  |
| `spec.flagSource.exporters[].flushIntervalMs` | `int64` |  |  |  |
| `spec.flagSource.exporters[].maxEventInMemory` | `int64` |  |  |  |
| `spec.flagSource.exporters[].eventType` | `string` |  |  |  |
| `spec.flagSource.fileFormat` | `string` |  |  |  |
| `spec.flagSource.pollingIntervalMs` | `int32` |  |  |  |
| `spec.flagSource.startWithRetrieverError` | `bool` |  |  |  |
| `spec.flagSource.enablePollingJitter` | `bool` |  |  |  |
| `spec.flagSource.disableNotifierOnInit` | `bool` |  |  |  |
| `spec.flagSource.evaluationContextEnrichment` | `object` |  |  |  |
| `spec.flagSets` | `KubernetesGoFeatureFlagFlagSets` |  |  |  |
| `spec.flagSets.items` | `[]KubernetesGoFeatureFlagFlagSet` | yes |  |  |
| `spec.flagSets.items[].name` | `string` |  |  |  |
| `spec.flagSets.items[].apiKeys` | `[]string` (sensitive) | yes |  |  |
| `spec.flagSets.items[].source` | `KubernetesGoFeatureFlagFlagSource` | yes |  |  |
| `spec.flagSets.items[].source.retrievers` | `[]KubernetesGoFeatureFlagRetriever` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].configMap` | `KubernetesGoFeatureFlagConfigMapRetriever` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].configMap.configMapName` | `string \| valueFrom` | yes |  | KubernetesGoFeatureFlagFlagFile (`status.outputs.config_map_name`) |
| `spec.flagSets.items[].source.retrievers[].configMap.key` | `string \| valueFrom` | yes |  | KubernetesGoFeatureFlagFlagFile (`status.outputs.key`) |
| `spec.flagSets.items[].source.retrievers[].configMap.namespace` | `string \| valueFrom` |  |  | KubernetesNamespace (`spec.name`) |
| `spec.flagSets.items[].source.retrievers[].http` | `KubernetesGoFeatureFlagHttpRetriever` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].http.url` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].http.method` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].http.body` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].http.headers` | `map<string, string>` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].http.sensitiveHeaders` | `map<string, string>` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.retrievers[].http.timeoutMs` | `int32` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].github` | `KubernetesGoFeatureFlagGitRetriever` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].github.repositorySlug` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].github.path` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].github.branch` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].github.token` | `string` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.retrievers[].github.baseUrl` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].github.timeoutMs` | `int32` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].gitlab` | `KubernetesGoFeatureFlagGitRetriever` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].gitlab.repositorySlug` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].gitlab.path` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].gitlab.branch` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].gitlab.token` | `string` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.retrievers[].gitlab.baseUrl` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].gitlab.timeoutMs` | `int32` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].bitbucket` | `KubernetesGoFeatureFlagGitRetriever` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].bitbucket.repositorySlug` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].bitbucket.path` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].bitbucket.branch` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].bitbucket.token` | `string` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.retrievers[].bitbucket.baseUrl` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].bitbucket.timeoutMs` | `int32` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].s3` | `KubernetesGoFeatureFlagS3Retriever` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].s3.bucket` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].s3.item` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].googleStorage` | `KubernetesGoFeatureFlagGcsRetriever` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].googleStorage.bucket` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].googleStorage.object` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].azureBlobStorage` | `KubernetesGoFeatureFlagAzureBlobRetriever` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].azureBlobStorage.accountName` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].azureBlobStorage.accountKey` | `string` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.retrievers[].azureBlobStorage.container` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].azureBlobStorage.object` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].mongodb` | `KubernetesGoFeatureFlagMongoDbRetriever` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].mongodb.uri` | `string` (sensitive) | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].mongodb.database` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].mongodb.collection` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].redis` | `KubernetesGoFeatureFlagRedisRetriever` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options` | `KubernetesGoFeatureFlagRedisOptions` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.addr` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.network` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.username` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.password` | `string` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.db` | `int32` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.tlsEnabled` | `bool` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.protocol` | `int32` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.clientName` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.identitySuffix` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.disableIdentity` | `bool` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.maxRetries` | `int32` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.minRetryBackoffMs` | `int64` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.maxRetryBackoffMs` | `int64` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.dialTimeoutMs` | `int64` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.readTimeoutMs` | `int64` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.writeTimeoutMs` | `int64` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.contextTimeoutEnabled` | `bool` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.poolFifo` | `bool` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.poolSize` | `int32` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.poolTimeoutMs` | `int64` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.minIdleConns` | `int32` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.maxIdleConns` | `int32` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.connMaxIdleTimeMs` | `int64` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.options.connMaxLifetimeMs` | `int64` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].redis.prefix` | `string` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].postgresql` | `KubernetesGoFeatureFlagPostgresRetriever` |  |  |  |
| `spec.flagSets.items[].source.retrievers[].postgresql.uri` | `string` (sensitive) | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].postgresql.table` | `string` | yes |  |  |
| `spec.flagSets.items[].source.retrievers[].postgresql.columns` | `map<string, string>` |  |  |  |
| `spec.flagSets.items[].source.notifiers` | `[]KubernetesGoFeatureFlagNotifier` |  |  |  |
| `spec.flagSets.items[].source.notifiers[].slack` | `KubernetesGoFeatureFlagWebhookUrlNotifier` |  |  |  |
| `spec.flagSets.items[].source.notifiers[].slack.webhookUrl` | `string` (sensitive) | yes |  |  |
| `spec.flagSets.items[].source.notifiers[].microsoftTeams` | `KubernetesGoFeatureFlagWebhookUrlNotifier` |  |  |  |
| `spec.flagSets.items[].source.notifiers[].microsoftTeams.webhookUrl` | `string` (sensitive) | yes |  |  |
| `spec.flagSets.items[].source.notifiers[].discord` | `KubernetesGoFeatureFlagWebhookUrlNotifier` |  |  |  |
| `spec.flagSets.items[].source.notifiers[].discord.webhookUrl` | `string` (sensitive) | yes |  |  |
| `spec.flagSets.items[].source.notifiers[].webhook` | `KubernetesGoFeatureFlagWebhookNotifier` |  |  |  |
| `spec.flagSets.items[].source.notifiers[].webhook.endpointUrl` | `string` | yes |  |  |
| `spec.flagSets.items[].source.notifiers[].webhook.secret` | `string` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.notifiers[].webhook.meta` | `map<string, string>` |  |  |  |
| `spec.flagSets.items[].source.notifiers[].webhook.headers` | `map<string, string>` |  |  |  |
| `spec.flagSets.items[].source.notifiers[].webhook.sensitiveHeaders` | `map<string, string>` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.exporters` | `[]KubernetesGoFeatureFlagExporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].webhook` | `KubernetesGoFeatureFlagWebhookExporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].webhook.endpointUrl` | `string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].webhook.secret` | `string` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.exporters[].webhook.meta` | `map<string, string>` |  |  |  |
| `spec.flagSets.items[].source.exporters[].webhook.headers` | `map<string, string>` |  |  |  |
| `spec.flagSets.items[].source.exporters[].webhook.sensitiveHeaders` | `map<string, string>` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.exporters[].log` | `KubernetesGoFeatureFlagLogExporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].log.logFormat` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].s3` | `KubernetesGoFeatureFlagS3Exporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].s3.bucket` | `string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].s3.path` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].s3.file` | `KubernetesGoFeatureFlagEventFileFormat` |  |  |  |
| `spec.flagSets.items[].source.exporters[].s3.file.format` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].s3.file.filename` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].s3.file.csvTemplate` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].s3.file.parquetCompressionCodec` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].googleStorage` | `KubernetesGoFeatureFlagGcsExporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].googleStorage.bucket` | `string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].googleStorage.path` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].googleStorage.file` | `KubernetesGoFeatureFlagEventFileFormat` |  |  |  |
| `spec.flagSets.items[].source.exporters[].googleStorage.file.format` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].googleStorage.file.filename` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].googleStorage.file.csvTemplate` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].googleStorage.file.parquetCompressionCodec` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].azureBlobStorage` | `KubernetesGoFeatureFlagAzureBlobExporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].azureBlobStorage.accountName` | `string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].azureBlobStorage.accountKey` | `string` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.exporters[].azureBlobStorage.container` | `string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].azureBlobStorage.path` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].azureBlobStorage.file` | `KubernetesGoFeatureFlagEventFileFormat` |  |  |  |
| `spec.flagSets.items[].source.exporters[].azureBlobStorage.file.format` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].azureBlobStorage.file.filename` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].azureBlobStorage.file.csvTemplate` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].azureBlobStorage.file.parquetCompressionCodec` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].sqs` | `KubernetesGoFeatureFlagSqsExporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].sqs.queueUrl` | `string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].kinesis` | `KubernetesGoFeatureFlagKinesisExporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].kinesis.streamArn` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].kinesis.streamName` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].kinesis.format` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].pubsub` | `KubernetesGoFeatureFlagPubSubExporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].pubsub.projectId` | `string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].pubsub.topic` | `string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].bigquery` | `KubernetesGoFeatureFlagBigQueryExporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].bigquery.projectId` | `string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].bigquery.datasetId` | `string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].bigquery.tableName` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].bigquery.googleCredentials` | `string` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.exporters[].bigquery.autoMigrate` | `bool` |  |  |  |
| `spec.flagSets.items[].source.exporters[].kafka` | `KubernetesGoFeatureFlagKafkaExporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].kafka.topic` | `string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].kafka.addresses` | `[]string` | yes |  |  |
| `spec.flagSets.items[].source.exporters[].kafka.config` | `object` |  |  |  |
| `spec.flagSets.items[].source.exporters[].kafka.saslPassword` | `string` (sensitive) |  |  |  |
| `spec.flagSets.items[].source.exporters[].opentelemetry` | `KubernetesGoFeatureFlagOpenTelemetryExporter` |  |  |  |
| `spec.flagSets.items[].source.exporters[].opentelemetry.tracerName` | `string` |  |  |  |
| `spec.flagSets.items[].source.exporters[].flushIntervalMs` | `int64` |  |  |  |
| `spec.flagSets.items[].source.exporters[].maxEventInMemory` | `int64` |  |  |  |
| `spec.flagSets.items[].source.exporters[].eventType` | `string` |  |  |  |
| `spec.flagSets.items[].source.fileFormat` | `string` |  |  |  |
| `spec.flagSets.items[].source.pollingIntervalMs` | `int32` |  |  |  |
| `spec.flagSets.items[].source.startWithRetrieverError` | `bool` |  |  |  |
| `spec.flagSets.items[].source.enablePollingJitter` | `bool` |  |  |  |
| `spec.flagSets.items[].source.disableNotifierOnInit` | `bool` |  |  |  |
| `spec.flagSets.items[].source.evaluationContextEnrichment` | `object` |  |  |  |
| `spec.ofrepEventStream` | `KubernetesGoFeatureFlagOfrepEventStream` |  |  |  |
| `spec.ofrepEventStream.baseUrl` | `string` |  |  |  |
| `spec.ofrepEventStream.inactivityDelaySec` | `int32` |  |  |  |
| `spec.telemetry` | `KubernetesGoFeatureFlagTelemetry` |  |  |  |
| `spec.telemetry.otlpEndpoint` | `string` |  |  |  |
| `spec.telemetry.otlpProtocol` | `string` |  |  |  |
| `spec.telemetry.sdkDisabled` | `bool` |  |  |  |
| `spec.telemetry.serviceName` | `string` |  |  |  |
| `spec.telemetry.tracesSampler` | `string` |  |  |  |
| `spec.telemetry.resourceAttributes` | `map<string, string>` |  |  |  |
| `spec.telemetry.jaegerSampler` | `KubernetesGoFeatureFlagJaegerSampler` |  |  |  |
| `spec.telemetry.jaegerSampler.managerHostPort` | `string` |  |  |  |
| `spec.telemetry.jaegerSampler.refreshInterval` | `string` |  |  |  |
| `spec.telemetry.jaegerSampler.maxOperations` | `int32` |  |  |  |
| `spec.telemetry.tracesSamplerArg` | `string` |  |  |  |
| `spec.swagger` | `KubernetesGoFeatureFlagSwagger` |  |  |  |
| `spec.swagger.enabled` | `bool` |  |  |  |
| `spec.swagger.host` | `string` |  |  |  |
| `spec.runtime` | `KubernetesGoFeatureFlagRuntime` |  |  |  |
| `spec.runtime.hideBanner` | `bool` |  |  |  |
| `spec.runtime.enablePprof` | `bool` |  |  |  |
| `spec.runtime.disableVersionHeader` | `bool` |  |  |  |
| `spec.runtime.enableBulkMetricFlagNames` | `bool` |  |  |  |
| `spec.runtime.disableFlagDetailsInStream` | `bool` |  |  |  |
| `spec.runtime.exporterCleanQueueInterval` | `string` |  |  |  |
| `spec.runtime.envVariablePrefix` | `string` |  | `GOFFRELAY_` |  |
| `spec.metrics` | `KubernetesGoFeatureFlagMetrics` |  |  |  |
| `spec.metrics.serviceMonitorEnabled` | `bool` |  |  |  |
| `spec.metrics.serviceMonitorLabels` | `map<string, string>` |  |  |  |
| `spec.scheduling` | `KubernetesGoFeatureFlagScheduling` |  |  |  |
| `spec.scheduling.nodeSelector` | `map<string, string>` |  |  |  |
| `spec.scheduling.tolerations` | `[]KubernetesCoreV1ApiToleration` |  |  |  |
| `spec.scheduling.tolerations[].key` | `string` |  |  |  |
| `spec.scheduling.tolerations[].operator` | `string` |  |  |  |
| `spec.scheduling.tolerations[].value` | `string` |  |  |  |
| `spec.scheduling.tolerations[].effect` | `string` |  |  |  |
| `spec.scheduling.tolerations[].tolerationSeconds` | `int64` |  |  |  |
| `spec.scheduling.affinity` | `KubernetesCoreV1ApiAffinity` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity` | `KubernetesCoreV1ApiNodeAffinity` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution` | `KubernetesCoreV1ApiNodeSelector` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms` | `[]KubernetesCoreV1ApiNodeSelectorTerm` | yes |  |  |
| `spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].operator` | `string` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].operator` | `string` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiPreferredSchedulingTerm` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight` | `int32` | yes |  |  |
| `spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference` | `KubernetesCoreV1ApiNodeSelectorTerm` | yes |  |  |
| `spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].operator` | `string` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields` | `[]KubernetesCoreV1ApiNodeSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].operator` | `string` |  |  |  |
| `spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAffinity` | `KubernetesCoreV1ApiPodAffinity` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiPodAffinityTerm` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiWeightedPodAffinityTerm` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight` | `int32` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm` | `KubernetesCoreV1ApiPodAffinityTerm` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity` | `KubernetesCoreV1ApiPodAntiAffinity` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiPodAffinityTerm` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution` | `[]KubernetesCoreV1ApiWeightedPodAffinityTerm` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight` | `int32` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm` | `KubernetesCoreV1ApiPodAffinityTerm` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys` | `[]string` |  |  |  |
| `spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys` | `[]string` |  |  |  |
| `spec.serviceAccount` | `KubernetesGoFeatureFlagServiceAccount` |  |  |  |
| `spec.serviceAccount.annotations` | `map<string, string>` |  |  |  |
| `spec.serviceAccount.existingName` | `string` |  |  |  |
| `spec.podAnnotations` | `map<string, string>` |  |  |  |
| `spec.podLabels` | `map<string, string>` |  |  |  |
| `spec.commonLabels` | `map<string, string>` |  |  |  |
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
| `spec.extraEnv` | `map<string, string>` |  |  |  |
| `spec.extraEnvFromSecret` | `map<string, KubernetesSecretKey>` |  |  |  |
| `spec.extraEnvFromSecret.*.name` | `string` |  |  |  |
| `spec.extraEnvFromSecret.*.key` | `string` |  |  |  |
| `spec.helmValues` | `string` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Namespace to install into. Accepts a literal namespace name or a
reference to a KubernetesNamespace resource. Secrets the relay reads
through `extra_env_from_secret` must live in this same namespace.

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

Helm chart version to install (e.g. "1.56.0" = GO Feature Flag
v1.56.0; the chart version and the relay version move together).
Versions must exist in the SERVED index at
https://charts.gofeatureflag.org.

- default: `1.56.0`

### spec.image

`KubernetesGoFeatureFlagImage`

Relay container image. Empty fields keep the chart's image, at the tag
matching chart_version.

### spec.image.repository

`string` · optional (explicit presence)

Image repository. The same images are mirrored at
ghcr.io/go-feature-flag/go-feature-flag (tags after v1.55.1).

- default: `gofeatureflag/go-feature-flag`

### spec.image.tag

`string`

Image tag. Empty = the tag matching chart_version (the chart's
appVersion). Set it only to run a relay version other than the
chart's.

### spec.image.fips

`bool`

Run the FIPS 140 build (the module appends `-fips` to the tag).

### spec.image.pullPolicy

`string` · optional (explicit presence)

Image pull policy: Always, IfNotPresent or Never.

- default: `IfNotPresent`
- rule: Image pull policy must be one of: Always, IfNotPresent, Never.

### spec.image.pullSecretNames

`[]string`

Names of existing image pull Secrets in the relay's namespace (for a
private mirror).

### spec.replicas

`int32` · optional (explicit presence)

Relay replicas. The relay is stateless (every replica polls the same
retrievers), so replicas add availability and evaluation throughput.
Ignored when hpa is enabled (the autoscaler owns the count).

- default: `1`
- rule: {"int32":{"lte":50,"gte":1}}

### spec.resources

`ContainerResources`

CPU and memory for the relay container. The relay holds every flag in
memory and evaluates in-process; these defaults suit hundreds of flags
at moderate traffic - raise memory for very large flag files and CPU
for heavy evaluation volume.

### spec.resources.limits

`CpuMemory`

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

### spec.resources.limits.cpu

`string`

### spec.resources.limits.memory

`string`

### spec.resources.requests

`CpuMemory`

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

### spec.resources.requests.cpu

`string`

### spec.resources.requests.memory

`string`

### spec.hpa

`KubernetesGoFeatureFlagHpa`

Horizontal pod autoscaling on CPU and memory utilization.

- rule: The autoscaler's minimum replica count cannot exceed its maximum.

### spec.hpa.enabled

`bool`

Enable the HorizontalPodAutoscaler (replicas then belongs to the
autoscaler).

### spec.hpa.minReplicas

`int32` · optional (explicit presence)

Minimum replicas.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.hpa.maxReplicas

`int32` · optional (explicit presence)

Maximum replicas. The platform default is 10 (the chart's own default
is 100).

- default: `10`
- rule: {"int32":{"gte":1}}

### spec.hpa.targetCpuUtilizationPercent

`int32` · optional (explicit presence)

Target average CPU utilization percent.

- default: `80`
- rule: {"int32":{"lte":100,"gte":1}}

### spec.hpa.targetMemoryUtilizationPercent

`int32` · optional (explicit presence)

Target average memory utilization percent. Empty = memory does not
drive scaling (CPU alone does).

- rule: {"int32":{"lte":100,"gte":1}}

### spec.pdb

`KubernetesGoFeatureFlagPdb`

PodDisruptionBudget for voluntary disruptions (node drains, upgrades).

- rule: A PodDisruptionBudget takes either min_available or max_unavailable, not both.

### spec.pdb.enabled

`bool`

Create the PodDisruptionBudget. It only protects availability when
more than one replica runs.

### spec.pdb.minAvailable

`string`

Minimum pods that must stay available during a voluntary disruption:
an integer ("1") or a percentage ("50%"). Empty with max_unavailable
also empty = 1.

- rule: min_available must be a positive integer or a percentage up to 100%, such as 50% (the chart reads 0 as unset and renders 1).

### spec.pdb.maxUnavailable

`string`

Maximum pods that may be unavailable during a voluntary disruption: an
integer or a percentage. Mutually exclusive with min_available.

- rule: max_unavailable must be a non-negative integer or a percentage up to 100%, such as 25%.

### spec.server

`KubernetesGoFeatureFlagServer`

HTTP listener, monitoring listener and Service shape.

- rule: The evaluation port and the monitoring port must differ.

### spec.server.port

`int32` · optional (explicit presence)

Port of the evaluation API: REST evaluation, OFREP, and the flag
configuration endpoint in-process providers sync from. Also the
Service port.

- default: `1031`
- rule: {"int32":{"lte":65535,"gt":0}}

### spec.server.monitoringPort

`int32` · optional (explicit presence)

Separate port for /health, /info and /metrics, so probes and scraping
never share the evaluation listener. The Service exposes it as the
`monitoring` port.

- default: `1032`
- rule: {"int32":{"lte":65535,"gt":0}}

### spec.server.serviceType

`string` · optional (explicit presence)

Service type: ClusterIP, NodePort or LoadBalancer. Keep ClusterIP and
compose a Gateway API route for external access.

- default: `ClusterIP`
- rule: Service type must be one of: ClusterIP, NodePort, LoadBalancer.

### spec.log

`KubernetesGoFeatureFlagLog`

Relay log settings.

### spec.log.level

`string` · optional (explicit presence)

Log level: debug, info, warn, error, dpanic, panic or fatal.

- default: `info`
- rule: Log level must be one of: debug, info, warn, error, dpanic, panic, fatal.

### spec.log.format

`string` · optional (explicit presence)

Log format: json or logfmt.

- default: `json`
- rule: Log format must be either "json" or "logfmt".

### spec.authorizedKeys

`KubernetesGoFeatureFlagAuthorizedKeys`

API keys guarding the relay's endpoints. Unset = NO authentication -
anyone who can reach the Service can evaluate every flag and read the
full flag configuration. Fine on a lab cluster, never in production.
In `flag_sets` mode each flag set carries its own evaluation keys;
`admin` keys here still guard the admin endpoints.

### spec.authorizedKeys.admin

`[]string` · sensitive

Keys allowed to call the admin endpoints (forcing a flag refresh,
reading the full configuration). Admin keys can also evaluate.

### spec.authorizedKeys.evaluation

`[]string` · sensitive

Keys allowed to evaluate flags and read the flag configuration (what
OpenFeature SDKs and in-process providers present).

### spec.flagSource

`KubernetesGoFeatureFlagFlagSource`

One flag source served to every caller: its retrievers, change
notifiers and evaluation exporters.

### spec.flagSource.retrievers

`[]KubernetesGoFeatureFlagRetriever` · required

Retrievers the flag files are read from. When several are listed, the
relay merges their flags and a later retriever wins on a flag both
define.

- rule: {"repeated":{"minItems":"1"}}

### spec.flagSource.retrievers[].configMap

`KubernetesGoFeatureFlagConfigMapRetriever`

A key of a ConfigMap, read through the Kubernetes API on every poll -
the way to serve a KubernetesGoFeatureFlagFlagFile. The module grants
the relay `get` on exactly this ConfigMap.

### spec.flagSource.retrievers[].configMap.configMapName

`string | valueFrom` · required

ConfigMap name. Accepts a literal or a reference to a
KubernetesGoFeatureFlagFlagFile (its rendered ConfigMap); any ConfigMap
holding a GO Feature Flag flag file works.

- references: KubernetesGoFeatureFlagFlagFile (`status.outputs.config_map_name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesGoFeatureFlagFlagFile, name: <that resource's name>, fieldPath: status.outputs.config_map_name}} -- a bare string does not parse

### spec.flagSource.retrievers[].configMap.key

`string | valueFrom` · required

Key within the ConfigMap holding the flag file. Accepts a literal or a
reference to the same KubernetesGoFeatureFlagFlagFile (its rendered
key, `flags.goff.yaml` unless the flag file says otherwise).

- references: KubernetesGoFeatureFlagFlagFile (`status.outputs.key`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesGoFeatureFlagFlagFile, name: <that resource's name>, fieldPath: status.outputs.key}} -- a bare string does not parse

### spec.flagSource.retrievers[].configMap.namespace

`string | valueFrom`

Namespace of the ConfigMap. Empty = the relay's own namespace. The
module grants the read in whichever namespace this names.

- references: KubernetesNamespace (`spec.name`)
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}} -- a bare string does not parse

### spec.flagSource.retrievers[].http

`KubernetesGoFeatureFlagHttpRetriever`

A flag file served over HTTP(S).

### spec.flagSource.retrievers[].http.url

`string` · required

URL of the flag file.

- rule: {"required":true,"string":{"uri":true}}

### spec.flagSource.retrievers[].http.method

`string`

HTTP method, upper case (e.g. GET or POST). Empty = GET.

- rule: The HTTP method must be an upper-case token such as GET or POST.

### spec.flagSource.retrievers[].http.body

`string`

Request body (for POST/PUT/PATCH endpoints).

### spec.flagSource.retrievers[].http.headers

`map<string, string>`

Plain request headers. Repeat a header by joining its values with
", " (equivalent on the wire).

### spec.flagSource.retrievers[].http.sensitiveHeaders

`map<string, string>` · sensitive

Request headers carrying credentials (e.g. Authorization). Header names
may not contain "_" and may not repeat a plain header; the module
checks both at deploy time.

### spec.flagSource.retrievers[].http.timeoutMs

`int32` · optional (explicit presence)

Request timeout in milliseconds. Empty = 10000.

- rule: {"int32":{"gt":0}}

### spec.flagSource.retrievers[].github

`KubernetesGoFeatureFlagGitRetriever`

A flag file in a GitHub repository.

### spec.flagSource.retrievers[].github.repositorySlug

`string` · required

Repository as `owner/name` (GitLab: the project path, groups
included).

- rule: {"required":true}

### spec.flagSource.retrievers[].github.path

`string` · required

Path of the flag file in the repository.

- rule: {"required":true}

### spec.flagSource.retrievers[].github.branch

`string`

Branch to read. Empty = main.

### spec.flagSource.retrievers[].github.token

`string` · sensitive

Access token. Required for private repositories; also lifts the
provider's anonymous rate limit, which a short polling interval
otherwise exhausts.

### spec.flagSource.retrievers[].github.baseUrl

`string`

API base URL for a self-hosted server (GitHub Enterprise, a GitLab or
Bitbucket instance). Empty = the public service.

- rule: base_url must be an absolute http(s) URL.

### spec.flagSource.retrievers[].github.timeoutMs

`int32` · optional (explicit presence)

Request timeout in milliseconds. Empty = 10000.

- rule: {"int32":{"gt":0}}

### spec.flagSource.retrievers[].gitlab

`KubernetesGoFeatureFlagGitRetriever`

A flag file in a GitLab repository.

### spec.flagSource.retrievers[].gitlab.repositorySlug

`string` · required

Repository as `owner/name` (GitLab: the project path, groups
included).

- rule: {"required":true}

### spec.flagSource.retrievers[].gitlab.path

`string` · required

Path of the flag file in the repository.

- rule: {"required":true}

### spec.flagSource.retrievers[].gitlab.branch

`string`

Branch to read. Empty = main.

### spec.flagSource.retrievers[].gitlab.token

`string` · sensitive

Access token. Required for private repositories; also lifts the
provider's anonymous rate limit, which a short polling interval
otherwise exhausts.

### spec.flagSource.retrievers[].gitlab.baseUrl

`string`

API base URL for a self-hosted server (GitHub Enterprise, a GitLab or
Bitbucket instance). Empty = the public service.

- rule: base_url must be an absolute http(s) URL.

### spec.flagSource.retrievers[].gitlab.timeoutMs

`int32` · optional (explicit presence)

Request timeout in milliseconds. Empty = 10000.

- rule: {"int32":{"gt":0}}

### spec.flagSource.retrievers[].bitbucket

`KubernetesGoFeatureFlagGitRetriever`

A flag file in a Bitbucket repository.

### spec.flagSource.retrievers[].bitbucket.repositorySlug

`string` · required

Repository as `owner/name` (GitLab: the project path, groups
included).

- rule: {"required":true}

### spec.flagSource.retrievers[].bitbucket.path

`string` · required

Path of the flag file in the repository.

- rule: {"required":true}

### spec.flagSource.retrievers[].bitbucket.branch

`string`

Branch to read. Empty = main.

### spec.flagSource.retrievers[].bitbucket.token

`string` · sensitive

Access token. Required for private repositories; also lifts the
provider's anonymous rate limit, which a short polling interval
otherwise exhausts.

### spec.flagSource.retrievers[].bitbucket.baseUrl

`string`

API base URL for a self-hosted server (GitHub Enterprise, a GitLab or
Bitbucket instance). Empty = the public service.

- rule: base_url must be an absolute http(s) URL.

### spec.flagSource.retrievers[].bitbucket.timeoutMs

`int32` · optional (explicit presence)

Request timeout in milliseconds. Empty = 10000.

- rule: {"int32":{"gt":0}}

### spec.flagSource.retrievers[].s3

`KubernetesGoFeatureFlagS3Retriever`

A flag file in an S3 bucket (credentials from the standard AWS SDK
chain: workload identity, or AWS_* variables).

### spec.flagSource.retrievers[].s3.bucket

`string` · required

Bucket name.

- rule: {"required":true}

### spec.flagSource.retrievers[].s3.item

`string` · required

Object key of the flag file.

- rule: {"required":true}

### spec.flagSource.retrievers[].googleStorage

`KubernetesGoFeatureFlagGcsRetriever`

A flag file in a Google Cloud Storage bucket (credentials from
workload identity or GOOGLE_APPLICATION_CREDENTIALS).

### spec.flagSource.retrievers[].googleStorage.bucket

`string` · required

Bucket name.

- rule: {"required":true}

### spec.flagSource.retrievers[].googleStorage.object

`string` · required

Object name of the flag file.

- rule: {"required":true}

### spec.flagSource.retrievers[].azureBlobStorage

`KubernetesGoFeatureFlagAzureBlobRetriever`

A flag file in Azure Blob Storage.

### spec.flagSource.retrievers[].azureBlobStorage.accountName

`string` · required

Storage account name.

- rule: {"required":true}

### spec.flagSource.retrievers[].azureBlobStorage.accountKey

`string` · sensitive

Storage account key. Empty = the Azure default credential chain
(workload identity or a managed identity).

### spec.flagSource.retrievers[].azureBlobStorage.container

`string` · required

Blob container.

- rule: {"required":true}

### spec.flagSource.retrievers[].azureBlobStorage.object

`string` · required

Blob name of the flag file.

- rule: {"required":true}

### spec.flagSource.retrievers[].mongodb

`KubernetesGoFeatureFlagMongoDbRetriever`

Flags stored as documents in a MongoDB collection.

### spec.flagSource.retrievers[].mongodb.uri

`string` · required · sensitive

Connection URI (credentials included).

- rule: {"required":true}

### spec.flagSource.retrievers[].mongodb.database

`string` · required

Database holding the flags collection.

- rule: {"required":true}

### spec.flagSource.retrievers[].mongodb.collection

`string` · required

Collection with one document per flag (the document's `flag` field
names the flag).

- rule: {"required":true}

### spec.flagSource.retrievers[].redis

`KubernetesGoFeatureFlagRedisRetriever`

Flags stored as Redis keys.

### spec.flagSource.retrievers[].redis.options

`KubernetesGoFeatureFlagRedisOptions` · required

Redis connection.

- rule: {"required":true}

### spec.flagSource.retrievers[].redis.options.addr

`string` · required

Server address as host:port.

- rule: {"required":true}

### spec.flagSource.retrievers[].redis.options.network

`string`

Network: tcp or unix. Empty = tcp.

- rule: Network must be tcp or unix.

### spec.flagSource.retrievers[].redis.options.username

`string`

Username (Redis 6 ACL).

### spec.flagSource.retrievers[].redis.options.password

`string` · sensitive

Password.

### spec.flagSource.retrievers[].redis.options.db

`int32`

Database number selected after connecting.

- rule: {"int32":{"gte":0}}

### spec.flagSource.retrievers[].redis.options.tlsEnabled

`bool`

Connect with TLS (minimum TLS 1.2).

### spec.flagSource.retrievers[].redis.options.protocol

`int32` · optional (explicit presence)

RESP protocol version: 2 or 3. Empty = 3.

- rule: RESP protocol must be 2 or 3.

### spec.flagSource.retrievers[].redis.options.clientName

`string`

Name set on every connection with CLIENT SETNAME.

### spec.flagSource.retrievers[].redis.options.identitySuffix

`string`

Suffix appended to the client library identity.

### spec.flagSource.retrievers[].redis.options.disableIdentity

`bool`

Do not send the client library identity (CLIENT SETINFO) on connect.

### spec.flagSource.retrievers[].redis.options.maxRetries

`int32` · optional (explicit presence)

Retries before giving up. -1 disables retries. Empty = 3.

- rule: {"int32":{"gte":-1}}

### spec.flagSource.retrievers[].redis.options.minRetryBackoffMs

`int64` · optional (explicit presence)

Minimum backoff between retries. -1 disables backoff. Empty = 8.

- rule: {"int64":{"gte":"-1"}}

### spec.flagSource.retrievers[].redis.options.maxRetryBackoffMs

`int64` · optional (explicit presence)

Maximum backoff between retries. -1 disables backoff. Empty = 512.

- rule: {"int64":{"gte":"-1"}}

### spec.flagSource.retrievers[].redis.options.dialTimeoutMs

`int64` · optional (explicit presence)

Timeout for establishing a connection. Empty = 5000.

- rule: {"int64":{"gt":"0"}}

### spec.flagSource.retrievers[].redis.options.readTimeoutMs

`int64` · optional (explicit presence)

Socket read timeout. -1 = no timeout, -2 = never set a read deadline.
Empty = 3000.

- rule: {"int64":{"gte":"-2"}}

### spec.flagSource.retrievers[].redis.options.writeTimeoutMs

`int64` · optional (explicit presence)

Socket write timeout. Empty = the read timeout.

- rule: {"int64":{"gte":"-2"}}

### spec.flagSource.retrievers[].redis.options.contextTimeoutEnabled

`bool`

Honor context deadlines on commands.

### spec.flagSource.retrievers[].redis.options.poolFifo

`bool`

Use FIFO instead of LIFO for the connection pool.

### spec.flagSource.retrievers[].redis.options.poolSize

`int32` · optional (explicit presence)

Maximum socket connections. Empty = 10 per available CPU.

- rule: {"int32":{"gt":0}}

### spec.flagSource.retrievers[].redis.options.poolTimeoutMs

`int64` · optional (explicit presence)

How long to wait for a pooled connection when all are busy. Empty =
the read timeout plus one second.

- rule: {"int64":{"gt":"0"}}

### spec.flagSource.retrievers[].redis.options.minIdleConns

`int32`

Minimum idle connections kept open.

- rule: {"int32":{"gte":0}}

### spec.flagSource.retrievers[].redis.options.maxIdleConns

`int32`

Maximum idle connections. 0 = unlimited.

- rule: {"int32":{"gte":0}}

### spec.flagSource.retrievers[].redis.options.connMaxIdleTimeMs

`int64` · optional (explicit presence)

Maximum idle time of a connection. -1 disables the check. Empty =
1800000 (30 minutes).

- rule: {"int64":{"gte":"-1"}}

### spec.flagSource.retrievers[].redis.options.connMaxLifetimeMs

`int64` · optional (explicit presence)

Maximum lifetime of a connection. Empty = connections are never
retired for age.

- rule: {"int64":{"gt":"0"}}

### spec.flagSource.retrievers[].redis.prefix

`string`

Key prefix: every key starting with it holds one flag (the rest of the
key is the flag name). Empty = every key.

### spec.flagSource.retrievers[].postgresql

`KubernetesGoFeatureFlagPostgresRetriever`

Flags stored as rows in a PostgreSQL table.

### spec.flagSource.retrievers[].postgresql.uri

`string` · required · sensitive

Connection URI (credentials included), e.g.
postgres://user:password@host:5432/db?sslmode=require.

- rule: {"required":true}

### spec.flagSource.retrievers[].postgresql.table

`string` · required

Table holding one row per flag.

- rule: {"required":true}

### spec.flagSource.retrievers[].postgresql.columns

`map<string, string>`

Column mapping, from the relay's field name (`flag_name`, `flagset`,
`config`) to the column that holds it. Empty = those same names.

- rule: Column mappings may only name the relay's fields: flag_name, flagset, config.

### spec.flagSource.notifiers

`[]KubernetesGoFeatureFlagNotifier`

Notifiers told about every flag change (created, updated, deleted).

### spec.flagSource.notifiers[].slack

`KubernetesGoFeatureFlagWebhookUrlNotifier`

A Slack incoming webhook.

### spec.flagSource.notifiers[].slack.webhookUrl

`string` · required · sensitive

The incoming-webhook URL (it embeds the channel's credential).

- rule: {"required":true}

### spec.flagSource.notifiers[].microsoftTeams

`KubernetesGoFeatureFlagWebhookUrlNotifier`

A Microsoft Teams incoming webhook.

### spec.flagSource.notifiers[].microsoftTeams.webhookUrl

`string` · required · sensitive

The incoming-webhook URL (it embeds the channel's credential).

- rule: {"required":true}

### spec.flagSource.notifiers[].discord

`KubernetesGoFeatureFlagWebhookUrlNotifier`

A Discord webhook.

### spec.flagSource.notifiers[].discord.webhookUrl

`string` · required · sensitive

The incoming-webhook URL (it embeds the channel's credential).

- rule: {"required":true}

### spec.flagSource.notifiers[].webhook

`KubernetesGoFeatureFlagWebhookNotifier`

Any HTTP endpoint, with an optional HMAC signature.

### spec.flagSource.notifiers[].webhook.endpointUrl

`string` · required

Endpoint receiving a POST with the change payload.

- rule: {"required":true,"string":{"uri":true}}

### spec.flagSource.notifiers[].webhook.secret

`string` · sensitive

Secret used to sign each payload (HMAC-SHA256 in the
X-Hub-Signature-256 header), so the receiver can verify it.

### spec.flagSource.notifiers[].webhook.meta

`map<string, string>`

Static fields added to every payload's `meta` (e.g. the environment).

### spec.flagSource.notifiers[].webhook.headers

`map<string, string>`

Plain request headers.

### spec.flagSource.notifiers[].webhook.sensitiveHeaders

`map<string, string>` · sensitive

Request headers carrying credentials. Names may not contain "_" and
may not repeat a plain header (checked at deploy time).

### spec.flagSource.exporters

`[]KubernetesGoFeatureFlagExporter`

Exporters that receive evaluation events.

### spec.flagSource.exporters[].webhook

`KubernetesGoFeatureFlagWebhookExporter`

POST batches of events to an HTTP endpoint.

### spec.flagSource.exporters[].webhook.endpointUrl

`string` · required

Endpoint receiving a POST per batch.

- rule: {"required":true,"string":{"uri":true}}

### spec.flagSource.exporters[].webhook.secret

`string` · sensitive

Secret used to sign each batch (HMAC-SHA256 in X-Hub-Signature-256).

### spec.flagSource.exporters[].webhook.meta

`map<string, string>`

Static fields added to every batch's `meta`.

### spec.flagSource.exporters[].webhook.headers

`map<string, string>`

Plain request headers.

### spec.flagSource.exporters[].webhook.sensitiveHeaders

`map<string, string>` · sensitive

Request headers carrying credentials. Names may not contain "_" and
may not repeat a plain header (checked at deploy time).

### spec.flagSource.exporters[].log

`KubernetesGoFeatureFlagLogExporter`

Write one log line per event to the relay's log.

### spec.flagSource.exporters[].log.logFormat

`string`

Go template for each line. Empty =
`[{{ .FormattedDate}}] user="{{ .UserKey}}", flag="{{ .Key}}", value="{{ .Value}}"`.

### spec.flagSource.exporters[].s3

`KubernetesGoFeatureFlagS3Exporter`

Write event files to an S3 bucket.

### spec.flagSource.exporters[].s3.bucket

`string` · required

Bucket name.

- rule: {"required":true}

### spec.flagSource.exporters[].s3.path

`string`

Key prefix (folder) for the files. Empty = the bucket root.

### spec.flagSource.exporters[].s3.file

`KubernetesGoFeatureFlagEventFileFormat`

File format and naming.

### spec.flagSource.exporters[].s3.file.format

`string`

File format: JSON, CSV or Parquet. Empty = JSON.

- rule: File format must be JSON, CSV or Parquet (any case).

### spec.flagSource.exporters[].s3.file.filename

`string`

Go template for each file name. Empty =
`flag-variation-{{ .Hostname}}-{{ .Timestamp}}.{{ .Format}}`.

### spec.flagSource.exporters[].s3.file.csvTemplate

`string`

Go template for each CSV line (CSV format only). Empty = every event
field, separated by ";".

### spec.flagSource.exporters[].s3.file.parquetCompressionCodec

`string`

Parquet compression codec (Parquet format only): UNCOMPRESSED, SNAPPY,
GZIP, LZO, BROTLI, LZ4, ZSTD or LZ4_RAW. Empty = SNAPPY.

- rule: Parquet codec must be one of: UNCOMPRESSED, SNAPPY, GZIP, LZO, BROTLI, LZ4, ZSTD, LZ4_RAW.

### spec.flagSource.exporters[].googleStorage

`KubernetesGoFeatureFlagGcsExporter`

Write event files to a Google Cloud Storage bucket.

### spec.flagSource.exporters[].googleStorage.bucket

`string` · required

Bucket name.

- rule: {"required":true}

### spec.flagSource.exporters[].googleStorage.path

`string`

Object prefix (folder) for the files. Empty = the bucket root.

### spec.flagSource.exporters[].googleStorage.file

`KubernetesGoFeatureFlagEventFileFormat`

File format and naming.

### spec.flagSource.exporters[].googleStorage.file.format

`string`

File format: JSON, CSV or Parquet. Empty = JSON.

- rule: File format must be JSON, CSV or Parquet (any case).

### spec.flagSource.exporters[].googleStorage.file.filename

`string`

Go template for each file name. Empty =
`flag-variation-{{ .Hostname}}-{{ .Timestamp}}.{{ .Format}}`.

### spec.flagSource.exporters[].googleStorage.file.csvTemplate

`string`

Go template for each CSV line (CSV format only). Empty = every event
field, separated by ";".

### spec.flagSource.exporters[].googleStorage.file.parquetCompressionCodec

`string`

Parquet compression codec (Parquet format only): UNCOMPRESSED, SNAPPY,
GZIP, LZO, BROTLI, LZ4, ZSTD or LZ4_RAW. Empty = SNAPPY.

- rule: Parquet codec must be one of: UNCOMPRESSED, SNAPPY, GZIP, LZO, BROTLI, LZ4, ZSTD, LZ4_RAW.

### spec.flagSource.exporters[].azureBlobStorage

`KubernetesGoFeatureFlagAzureBlobExporter`

Write event files to Azure Blob Storage.

### spec.flagSource.exporters[].azureBlobStorage.accountName

`string` · required

Storage account name.

- rule: {"required":true}

### spec.flagSource.exporters[].azureBlobStorage.accountKey

`string` · sensitive

Storage account key. Empty = the Azure default credential chain.

### spec.flagSource.exporters[].azureBlobStorage.container

`string` · required

Blob container.

- rule: {"required":true}

### spec.flagSource.exporters[].azureBlobStorage.path

`string`

Blob prefix (folder) for the files. Empty = the container root.

### spec.flagSource.exporters[].azureBlobStorage.file

`KubernetesGoFeatureFlagEventFileFormat`

File format and naming.

### spec.flagSource.exporters[].azureBlobStorage.file.format

`string`

File format: JSON, CSV or Parquet. Empty = JSON.

- rule: File format must be JSON, CSV or Parquet (any case).

### spec.flagSource.exporters[].azureBlobStorage.file.filename

`string`

Go template for each file name. Empty =
`flag-variation-{{ .Hostname}}-{{ .Timestamp}}.{{ .Format}}`.

### spec.flagSource.exporters[].azureBlobStorage.file.csvTemplate

`string`

Go template for each CSV line (CSV format only). Empty = every event
field, separated by ";".

### spec.flagSource.exporters[].azureBlobStorage.file.parquetCompressionCodec

`string`

Parquet compression codec (Parquet format only): UNCOMPRESSED, SNAPPY,
GZIP, LZO, BROTLI, LZ4, ZSTD or LZ4_RAW. Empty = SNAPPY.

- rule: Parquet codec must be one of: UNCOMPRESSED, SNAPPY, GZIP, LZO, BROTLI, LZ4, ZSTD, LZ4_RAW.

### spec.flagSource.exporters[].sqs

`KubernetesGoFeatureFlagSqsExporter`

Send events to an SQS queue.

### spec.flagSource.exporters[].sqs.queueUrl

`string` · required

Queue URL.

- rule: {"required":true,"string":{"uri":true}}

### spec.flagSource.exporters[].kinesis

`KubernetesGoFeatureFlagKinesisExporter`

Send events to a Kinesis data stream.

- rule: Name the Kinesis stream by stream_arn or stream_name.

### spec.flagSource.exporters[].kinesis.streamArn

`string`

Stream ARN. Give the ARN or the name.

### spec.flagSource.exporters[].kinesis.streamName

`string`

Stream name. Give the ARN or the name.

### spec.flagSource.exporters[].kinesis.format

`string`

Record format. Empty = JSON (the only format the relay produces for
streams).

### spec.flagSource.exporters[].pubsub

`KubernetesGoFeatureFlagPubSubExporter`

Publish events to a Google Cloud Pub/Sub topic.

### spec.flagSource.exporters[].pubsub.projectId

`string` · required

Google Cloud project holding the topic.

- rule: {"required":true}

### spec.flagSource.exporters[].pubsub.topic

`string` · required

Topic name.

- rule: {"required":true}

### spec.flagSource.exporters[].bigquery

`KubernetesGoFeatureFlagBigQueryExporter`

Stream events into a BigQuery table.

### spec.flagSource.exporters[].bigquery.projectId

`string` · required

Google Cloud project holding the dataset.

- rule: {"required":true}

### spec.flagSource.exporters[].bigquery.datasetId

`string` · required

Dataset holding the table.

- rule: {"required":true}

### spec.flagSource.exporters[].bigquery.tableName

`string`

Table name. Empty = the relay's default table name.

### spec.flagSource.exporters[].bigquery.googleCredentials

`string` · sensitive

Service account key JSON. Empty = workload identity or
GOOGLE_APPLICATION_CREDENTIALS.

### spec.flagSource.exporters[].bigquery.autoMigrate

`bool`

Create or update the table schema automatically.

### spec.flagSource.exporters[].kafka

`KubernetesGoFeatureFlagKafkaExporter`

Produce events to a Kafka topic.

### spec.flagSource.exporters[].kafka.topic

`string` · required

Topic events are produced to.

- rule: {"required":true}

### spec.flagSource.exporters[].kafka.addresses

`[]string` · required

Bootstrap broker addresses (host:port).

- rule: {"repeated":{"minItems":"1"}}

### spec.flagSource.exporters[].kafka.config

`object`

Producer tuning: a Sarama client configuration object
(https://pkg.go.dev/github.com/IBM/sarama#Config), merged over Sarama's
defaults - e.g. {"net": {"sasl": {"enable": true, "mechanism":
"SCRAM-SHA-512", "user": "events"}, "tls": {"enable": true}}}. Keys are
matched case-insensitively. Put the SASL password in sasl_password,
never here.

### spec.flagSource.exporters[].kafka.saslPassword

`string` · sensitive

SASL password, merged into config as net.sasl.password.

### spec.flagSource.exporters[].opentelemetry

`KubernetesGoFeatureFlagOpenTelemetryExporter`

Record events as OpenTelemetry span events on the relay's traces.

### spec.flagSource.exporters[].opentelemetry.tracerName

`string`

Tracer name the span events are recorded under. Empty = the relay's
default tracer.

### spec.flagSource.exporters[].flushIntervalMs

`int64` · optional (explicit presence)

How often a batch is flushed, in milliseconds. Empty = 60000.

- rule: {"int64":{"gt":"0"}}

### spec.flagSource.exporters[].maxEventInMemory

`int64` · optional (explicit presence)

Events buffered before a forced flush. Empty = 100000.

- rule: {"int64":{"gt":"0"}}

### spec.flagSource.exporters[].eventType

`string`

Which events this exporter receives: feature (flag evaluations) or
tracking (custom tracking events). Empty = feature.

- rule: event_type must be feature or tracking.

### spec.flagSource.fileFormat

`string`

Format of the flag files: yaml, json or toml. Empty = yaml (what a
KubernetesGoFeatureFlagFlagFile renders).

- rule: File format must be one of: yaml, json, toml.

### spec.flagSource.pollingIntervalMs

`int32` · optional (explicit presence)

How often the retrievers are re-read, in milliseconds (minimum 1000).
A negative value disables polling (flags load once at startup). Empty =
60000. A flag flip reaches evaluations within one interval.

- rule: The polling interval must be at least 1000 ms, or negative to disable polling.

### spec.flagSource.startWithRetrieverError

`bool` · optional (explicit presence)

Start serving even when a retriever fails at startup (flags then load
on the first successful poll). Empty = false: a retriever that cannot
be read keeps the relay from starting. Set true when the flag file is
deployed alongside the relay, so install order never matters.

### spec.flagSource.enablePollingJitter

`bool`

Add up to +-10% random jitter to every poll, so many replicas never hit
the retrievers at the same instant.

### spec.flagSource.disableNotifierOnInit

`bool`

Do not notify for the initial load at startup (only for later changes).

### spec.flagSource.evaluationContextEnrichment

`object`

Attributes merged into every evaluation context (a field here
overrides the same field sent by the caller) - e.g. the environment
name or a region, so targeting rules can use them.

### spec.flagSets

`KubernetesGoFeatureFlagFlagSets`

Several isolated flag sets, each selected by the API key the caller
presents, each with its own retrievers, notifiers and exporters
(there is no inheritance between flag sets).

- rule: Flag set names must be unique (the relay keys flag sets by name, so a second set with the same name takes over the first set's keys).
- rule: "default" is reserved by the relay; name the flag set something else.

### spec.flagSets.items

`[]KubernetesGoFeatureFlagFlagSet` · required

The flag sets. Every caller's API key selects exactly one of them.

- rule: {"repeated":{"minItems":"1"}}

### spec.flagSets.items[].name

`string`

Flag set name, shown in notifications and exported events. Unique across
the flag sets; "default" is reserved. Empty = the relay generates one.

### spec.flagSets.items[].apiKeys

`[]string` · required · sensitive

API keys that select this flag set. At least one.

- rule: {"repeated":{"minItems":"1"}}

### spec.flagSets.items[].source

`KubernetesGoFeatureFlagFlagSource` · required

This flag set's retrievers, notifiers and exporters.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers

`[]KubernetesGoFeatureFlagRetriever` · required

Retrievers the flag files are read from. When several are listed, the
relay merges their flags and a later retriever wins on a flag both
define.

- rule: {"repeated":{"minItems":"1"}}

### spec.flagSets.items[].source.retrievers[].configMap

`KubernetesGoFeatureFlagConfigMapRetriever`

A key of a ConfigMap, read through the Kubernetes API on every poll -
the way to serve a KubernetesGoFeatureFlagFlagFile. The module grants
the relay `get` on exactly this ConfigMap.

### spec.flagSets.items[].source.retrievers[].configMap.configMapName

`string | valueFrom` · required

ConfigMap name. Accepts a literal or a reference to a
KubernetesGoFeatureFlagFlagFile (its rendered ConfigMap); any ConfigMap
holding a GO Feature Flag flag file works.

- references: KubernetesGoFeatureFlagFlagFile (`status.outputs.config_map_name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesGoFeatureFlagFlagFile, name: <that resource's name>, fieldPath: status.outputs.config_map_name}} -- a bare string does not parse

### spec.flagSets.items[].source.retrievers[].configMap.key

`string | valueFrom` · required

Key within the ConfigMap holding the flag file. Accepts a literal or a
reference to the same KubernetesGoFeatureFlagFlagFile (its rendered
key, `flags.goff.yaml` unless the flag file says otherwise).

- references: KubernetesGoFeatureFlagFlagFile (`status.outputs.key`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesGoFeatureFlagFlagFile, name: <that resource's name>, fieldPath: status.outputs.key}} -- a bare string does not parse

### spec.flagSets.items[].source.retrievers[].configMap.namespace

`string | valueFrom`

Namespace of the ConfigMap. Empty = the relay's own namespace. The
module grants the read in whichever namespace this names.

- references: KubernetesNamespace (`spec.name`)
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}} -- a bare string does not parse

### spec.flagSets.items[].source.retrievers[].http

`KubernetesGoFeatureFlagHttpRetriever`

A flag file served over HTTP(S).

### spec.flagSets.items[].source.retrievers[].http.url

`string` · required

URL of the flag file.

- rule: {"required":true,"string":{"uri":true}}

### spec.flagSets.items[].source.retrievers[].http.method

`string`

HTTP method, upper case (e.g. GET or POST). Empty = GET.

- rule: The HTTP method must be an upper-case token such as GET or POST.

### spec.flagSets.items[].source.retrievers[].http.body

`string`

Request body (for POST/PUT/PATCH endpoints).

### spec.flagSets.items[].source.retrievers[].http.headers

`map<string, string>`

Plain request headers. Repeat a header by joining its values with
", " (equivalent on the wire).

### spec.flagSets.items[].source.retrievers[].http.sensitiveHeaders

`map<string, string>` · sensitive

Request headers carrying credentials (e.g. Authorization). Header names
may not contain "_" and may not repeat a plain header; the module
checks both at deploy time.

### spec.flagSets.items[].source.retrievers[].http.timeoutMs

`int32` · optional (explicit presence)

Request timeout in milliseconds. Empty = 10000.

- rule: {"int32":{"gt":0}}

### spec.flagSets.items[].source.retrievers[].github

`KubernetesGoFeatureFlagGitRetriever`

A flag file in a GitHub repository.

### spec.flagSets.items[].source.retrievers[].github.repositorySlug

`string` · required

Repository as `owner/name` (GitLab: the project path, groups
included).

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].github.path

`string` · required

Path of the flag file in the repository.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].github.branch

`string`

Branch to read. Empty = main.

### spec.flagSets.items[].source.retrievers[].github.token

`string` · sensitive

Access token. Required for private repositories; also lifts the
provider's anonymous rate limit, which a short polling interval
otherwise exhausts.

### spec.flagSets.items[].source.retrievers[].github.baseUrl

`string`

API base URL for a self-hosted server (GitHub Enterprise, a GitLab or
Bitbucket instance). Empty = the public service.

- rule: base_url must be an absolute http(s) URL.

### spec.flagSets.items[].source.retrievers[].github.timeoutMs

`int32` · optional (explicit presence)

Request timeout in milliseconds. Empty = 10000.

- rule: {"int32":{"gt":0}}

### spec.flagSets.items[].source.retrievers[].gitlab

`KubernetesGoFeatureFlagGitRetriever`

A flag file in a GitLab repository.

### spec.flagSets.items[].source.retrievers[].gitlab.repositorySlug

`string` · required

Repository as `owner/name` (GitLab: the project path, groups
included).

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].gitlab.path

`string` · required

Path of the flag file in the repository.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].gitlab.branch

`string`

Branch to read. Empty = main.

### spec.flagSets.items[].source.retrievers[].gitlab.token

`string` · sensitive

Access token. Required for private repositories; also lifts the
provider's anonymous rate limit, which a short polling interval
otherwise exhausts.

### spec.flagSets.items[].source.retrievers[].gitlab.baseUrl

`string`

API base URL for a self-hosted server (GitHub Enterprise, a GitLab or
Bitbucket instance). Empty = the public service.

- rule: base_url must be an absolute http(s) URL.

### spec.flagSets.items[].source.retrievers[].gitlab.timeoutMs

`int32` · optional (explicit presence)

Request timeout in milliseconds. Empty = 10000.

- rule: {"int32":{"gt":0}}

### spec.flagSets.items[].source.retrievers[].bitbucket

`KubernetesGoFeatureFlagGitRetriever`

A flag file in a Bitbucket repository.

### spec.flagSets.items[].source.retrievers[].bitbucket.repositorySlug

`string` · required

Repository as `owner/name` (GitLab: the project path, groups
included).

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].bitbucket.path

`string` · required

Path of the flag file in the repository.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].bitbucket.branch

`string`

Branch to read. Empty = main.

### spec.flagSets.items[].source.retrievers[].bitbucket.token

`string` · sensitive

Access token. Required for private repositories; also lifts the
provider's anonymous rate limit, which a short polling interval
otherwise exhausts.

### spec.flagSets.items[].source.retrievers[].bitbucket.baseUrl

`string`

API base URL for a self-hosted server (GitHub Enterprise, a GitLab or
Bitbucket instance). Empty = the public service.

- rule: base_url must be an absolute http(s) URL.

### spec.flagSets.items[].source.retrievers[].bitbucket.timeoutMs

`int32` · optional (explicit presence)

Request timeout in milliseconds. Empty = 10000.

- rule: {"int32":{"gt":0}}

### spec.flagSets.items[].source.retrievers[].s3

`KubernetesGoFeatureFlagS3Retriever`

A flag file in an S3 bucket (credentials from the standard AWS SDK
chain: workload identity, or AWS_* variables).

### spec.flagSets.items[].source.retrievers[].s3.bucket

`string` · required

Bucket name.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].s3.item

`string` · required

Object key of the flag file.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].googleStorage

`KubernetesGoFeatureFlagGcsRetriever`

A flag file in a Google Cloud Storage bucket (credentials from
workload identity or GOOGLE_APPLICATION_CREDENTIALS).

### spec.flagSets.items[].source.retrievers[].googleStorage.bucket

`string` · required

Bucket name.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].googleStorage.object

`string` · required

Object name of the flag file.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].azureBlobStorage

`KubernetesGoFeatureFlagAzureBlobRetriever`

A flag file in Azure Blob Storage.

### spec.flagSets.items[].source.retrievers[].azureBlobStorage.accountName

`string` · required

Storage account name.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].azureBlobStorage.accountKey

`string` · sensitive

Storage account key. Empty = the Azure default credential chain
(workload identity or a managed identity).

### spec.flagSets.items[].source.retrievers[].azureBlobStorage.container

`string` · required

Blob container.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].azureBlobStorage.object

`string` · required

Blob name of the flag file.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].mongodb

`KubernetesGoFeatureFlagMongoDbRetriever`

Flags stored as documents in a MongoDB collection.

### spec.flagSets.items[].source.retrievers[].mongodb.uri

`string` · required · sensitive

Connection URI (credentials included).

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].mongodb.database

`string` · required

Database holding the flags collection.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].mongodb.collection

`string` · required

Collection with one document per flag (the document's `flag` field
names the flag).

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].redis

`KubernetesGoFeatureFlagRedisRetriever`

Flags stored as Redis keys.

### spec.flagSets.items[].source.retrievers[].redis.options

`KubernetesGoFeatureFlagRedisOptions` · required

Redis connection.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].redis.options.addr

`string` · required

Server address as host:port.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].redis.options.network

`string`

Network: tcp or unix. Empty = tcp.

- rule: Network must be tcp or unix.

### spec.flagSets.items[].source.retrievers[].redis.options.username

`string`

Username (Redis 6 ACL).

### spec.flagSets.items[].source.retrievers[].redis.options.password

`string` · sensitive

Password.

### spec.flagSets.items[].source.retrievers[].redis.options.db

`int32`

Database number selected after connecting.

- rule: {"int32":{"gte":0}}

### spec.flagSets.items[].source.retrievers[].redis.options.tlsEnabled

`bool`

Connect with TLS (minimum TLS 1.2).

### spec.flagSets.items[].source.retrievers[].redis.options.protocol

`int32` · optional (explicit presence)

RESP protocol version: 2 or 3. Empty = 3.

- rule: RESP protocol must be 2 or 3.

### spec.flagSets.items[].source.retrievers[].redis.options.clientName

`string`

Name set on every connection with CLIENT SETNAME.

### spec.flagSets.items[].source.retrievers[].redis.options.identitySuffix

`string`

Suffix appended to the client library identity.

### spec.flagSets.items[].source.retrievers[].redis.options.disableIdentity

`bool`

Do not send the client library identity (CLIENT SETINFO) on connect.

### spec.flagSets.items[].source.retrievers[].redis.options.maxRetries

`int32` · optional (explicit presence)

Retries before giving up. -1 disables retries. Empty = 3.

- rule: {"int32":{"gte":-1}}

### spec.flagSets.items[].source.retrievers[].redis.options.minRetryBackoffMs

`int64` · optional (explicit presence)

Minimum backoff between retries. -1 disables backoff. Empty = 8.

- rule: {"int64":{"gte":"-1"}}

### spec.flagSets.items[].source.retrievers[].redis.options.maxRetryBackoffMs

`int64` · optional (explicit presence)

Maximum backoff between retries. -1 disables backoff. Empty = 512.

- rule: {"int64":{"gte":"-1"}}

### spec.flagSets.items[].source.retrievers[].redis.options.dialTimeoutMs

`int64` · optional (explicit presence)

Timeout for establishing a connection. Empty = 5000.

- rule: {"int64":{"gt":"0"}}

### spec.flagSets.items[].source.retrievers[].redis.options.readTimeoutMs

`int64` · optional (explicit presence)

Socket read timeout. -1 = no timeout, -2 = never set a read deadline.
Empty = 3000.

- rule: {"int64":{"gte":"-2"}}

### spec.flagSets.items[].source.retrievers[].redis.options.writeTimeoutMs

`int64` · optional (explicit presence)

Socket write timeout. Empty = the read timeout.

- rule: {"int64":{"gte":"-2"}}

### spec.flagSets.items[].source.retrievers[].redis.options.contextTimeoutEnabled

`bool`

Honor context deadlines on commands.

### spec.flagSets.items[].source.retrievers[].redis.options.poolFifo

`bool`

Use FIFO instead of LIFO for the connection pool.

### spec.flagSets.items[].source.retrievers[].redis.options.poolSize

`int32` · optional (explicit presence)

Maximum socket connections. Empty = 10 per available CPU.

- rule: {"int32":{"gt":0}}

### spec.flagSets.items[].source.retrievers[].redis.options.poolTimeoutMs

`int64` · optional (explicit presence)

How long to wait for a pooled connection when all are busy. Empty =
the read timeout plus one second.

- rule: {"int64":{"gt":"0"}}

### spec.flagSets.items[].source.retrievers[].redis.options.minIdleConns

`int32`

Minimum idle connections kept open.

- rule: {"int32":{"gte":0}}

### spec.flagSets.items[].source.retrievers[].redis.options.maxIdleConns

`int32`

Maximum idle connections. 0 = unlimited.

- rule: {"int32":{"gte":0}}

### spec.flagSets.items[].source.retrievers[].redis.options.connMaxIdleTimeMs

`int64` · optional (explicit presence)

Maximum idle time of a connection. -1 disables the check. Empty =
1800000 (30 minutes).

- rule: {"int64":{"gte":"-1"}}

### spec.flagSets.items[].source.retrievers[].redis.options.connMaxLifetimeMs

`int64` · optional (explicit presence)

Maximum lifetime of a connection. Empty = connections are never
retired for age.

- rule: {"int64":{"gt":"0"}}

### spec.flagSets.items[].source.retrievers[].redis.prefix

`string`

Key prefix: every key starting with it holds one flag (the rest of the
key is the flag name). Empty = every key.

### spec.flagSets.items[].source.retrievers[].postgresql

`KubernetesGoFeatureFlagPostgresRetriever`

Flags stored as rows in a PostgreSQL table.

### spec.flagSets.items[].source.retrievers[].postgresql.uri

`string` · required · sensitive

Connection URI (credentials included), e.g.
postgres://user:password@host:5432/db?sslmode=require.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].postgresql.table

`string` · required

Table holding one row per flag.

- rule: {"required":true}

### spec.flagSets.items[].source.retrievers[].postgresql.columns

`map<string, string>`

Column mapping, from the relay's field name (`flag_name`, `flagset`,
`config`) to the column that holds it. Empty = those same names.

- rule: Column mappings may only name the relay's fields: flag_name, flagset, config.

### spec.flagSets.items[].source.notifiers

`[]KubernetesGoFeatureFlagNotifier`

Notifiers told about every flag change (created, updated, deleted).

### spec.flagSets.items[].source.notifiers[].slack

`KubernetesGoFeatureFlagWebhookUrlNotifier`

A Slack incoming webhook.

### spec.flagSets.items[].source.notifiers[].slack.webhookUrl

`string` · required · sensitive

The incoming-webhook URL (it embeds the channel's credential).

- rule: {"required":true}

### spec.flagSets.items[].source.notifiers[].microsoftTeams

`KubernetesGoFeatureFlagWebhookUrlNotifier`

A Microsoft Teams incoming webhook.

### spec.flagSets.items[].source.notifiers[].microsoftTeams.webhookUrl

`string` · required · sensitive

The incoming-webhook URL (it embeds the channel's credential).

- rule: {"required":true}

### spec.flagSets.items[].source.notifiers[].discord

`KubernetesGoFeatureFlagWebhookUrlNotifier`

A Discord webhook.

### spec.flagSets.items[].source.notifiers[].discord.webhookUrl

`string` · required · sensitive

The incoming-webhook URL (it embeds the channel's credential).

- rule: {"required":true}

### spec.flagSets.items[].source.notifiers[].webhook

`KubernetesGoFeatureFlagWebhookNotifier`

Any HTTP endpoint, with an optional HMAC signature.

### spec.flagSets.items[].source.notifiers[].webhook.endpointUrl

`string` · required

Endpoint receiving a POST with the change payload.

- rule: {"required":true,"string":{"uri":true}}

### spec.flagSets.items[].source.notifiers[].webhook.secret

`string` · sensitive

Secret used to sign each payload (HMAC-SHA256 in the
X-Hub-Signature-256 header), so the receiver can verify it.

### spec.flagSets.items[].source.notifiers[].webhook.meta

`map<string, string>`

Static fields added to every payload's `meta` (e.g. the environment).

### spec.flagSets.items[].source.notifiers[].webhook.headers

`map<string, string>`

Plain request headers.

### spec.flagSets.items[].source.notifiers[].webhook.sensitiveHeaders

`map<string, string>` · sensitive

Request headers carrying credentials. Names may not contain "_" and
may not repeat a plain header (checked at deploy time).

### spec.flagSets.items[].source.exporters

`[]KubernetesGoFeatureFlagExporter`

Exporters that receive evaluation events.

### spec.flagSets.items[].source.exporters[].webhook

`KubernetesGoFeatureFlagWebhookExporter`

POST batches of events to an HTTP endpoint.

### spec.flagSets.items[].source.exporters[].webhook.endpointUrl

`string` · required

Endpoint receiving a POST per batch.

- rule: {"required":true,"string":{"uri":true}}

### spec.flagSets.items[].source.exporters[].webhook.secret

`string` · sensitive

Secret used to sign each batch (HMAC-SHA256 in X-Hub-Signature-256).

### spec.flagSets.items[].source.exporters[].webhook.meta

`map<string, string>`

Static fields added to every batch's `meta`.

### spec.flagSets.items[].source.exporters[].webhook.headers

`map<string, string>`

Plain request headers.

### spec.flagSets.items[].source.exporters[].webhook.sensitiveHeaders

`map<string, string>` · sensitive

Request headers carrying credentials. Names may not contain "_" and
may not repeat a plain header (checked at deploy time).

### spec.flagSets.items[].source.exporters[].log

`KubernetesGoFeatureFlagLogExporter`

Write one log line per event to the relay's log.

### spec.flagSets.items[].source.exporters[].log.logFormat

`string`

Go template for each line. Empty =
`[{{ .FormattedDate}}] user="{{ .UserKey}}", flag="{{ .Key}}", value="{{ .Value}}"`.

### spec.flagSets.items[].source.exporters[].s3

`KubernetesGoFeatureFlagS3Exporter`

Write event files to an S3 bucket.

### spec.flagSets.items[].source.exporters[].s3.bucket

`string` · required

Bucket name.

- rule: {"required":true}

### spec.flagSets.items[].source.exporters[].s3.path

`string`

Key prefix (folder) for the files. Empty = the bucket root.

### spec.flagSets.items[].source.exporters[].s3.file

`KubernetesGoFeatureFlagEventFileFormat`

File format and naming.

### spec.flagSets.items[].source.exporters[].s3.file.format

`string`

File format: JSON, CSV or Parquet. Empty = JSON.

- rule: File format must be JSON, CSV or Parquet (any case).

### spec.flagSets.items[].source.exporters[].s3.file.filename

`string`

Go template for each file name. Empty =
`flag-variation-{{ .Hostname}}-{{ .Timestamp}}.{{ .Format}}`.

### spec.flagSets.items[].source.exporters[].s3.file.csvTemplate

`string`

Go template for each CSV line (CSV format only). Empty = every event
field, separated by ";".

### spec.flagSets.items[].source.exporters[].s3.file.parquetCompressionCodec

`string`

Parquet compression codec (Parquet format only): UNCOMPRESSED, SNAPPY,
GZIP, LZO, BROTLI, LZ4, ZSTD or LZ4_RAW. Empty = SNAPPY.

- rule: Parquet codec must be one of: UNCOMPRESSED, SNAPPY, GZIP, LZO, BROTLI, LZ4, ZSTD, LZ4_RAW.

### spec.flagSets.items[].source.exporters[].googleStorage

`KubernetesGoFeatureFlagGcsExporter`

Write event files to a Google Cloud Storage bucket.

### spec.flagSets.items[].source.exporters[].googleStorage.bucket

`string` · required

Bucket name.

- rule: {"required":true}

### spec.flagSets.items[].source.exporters[].googleStorage.path

`string`

Object prefix (folder) for the files. Empty = the bucket root.

### spec.flagSets.items[].source.exporters[].googleStorage.file

`KubernetesGoFeatureFlagEventFileFormat`

File format and naming.

### spec.flagSets.items[].source.exporters[].googleStorage.file.format

`string`

File format: JSON, CSV or Parquet. Empty = JSON.

- rule: File format must be JSON, CSV or Parquet (any case).

### spec.flagSets.items[].source.exporters[].googleStorage.file.filename

`string`

Go template for each file name. Empty =
`flag-variation-{{ .Hostname}}-{{ .Timestamp}}.{{ .Format}}`.

### spec.flagSets.items[].source.exporters[].googleStorage.file.csvTemplate

`string`

Go template for each CSV line (CSV format only). Empty = every event
field, separated by ";".

### spec.flagSets.items[].source.exporters[].googleStorage.file.parquetCompressionCodec

`string`

Parquet compression codec (Parquet format only): UNCOMPRESSED, SNAPPY,
GZIP, LZO, BROTLI, LZ4, ZSTD or LZ4_RAW. Empty = SNAPPY.

- rule: Parquet codec must be one of: UNCOMPRESSED, SNAPPY, GZIP, LZO, BROTLI, LZ4, ZSTD, LZ4_RAW.

### spec.flagSets.items[].source.exporters[].azureBlobStorage

`KubernetesGoFeatureFlagAzureBlobExporter`

Write event files to Azure Blob Storage.

### spec.flagSets.items[].source.exporters[].azureBlobStorage.accountName

`string` · required

Storage account name.

- rule: {"required":true}

### spec.flagSets.items[].source.exporters[].azureBlobStorage.accountKey

`string` · sensitive

Storage account key. Empty = the Azure default credential chain.

### spec.flagSets.items[].source.exporters[].azureBlobStorage.container

`string` · required

Blob container.

- rule: {"required":true}

### spec.flagSets.items[].source.exporters[].azureBlobStorage.path

`string`

Blob prefix (folder) for the files. Empty = the container root.

### spec.flagSets.items[].source.exporters[].azureBlobStorage.file

`KubernetesGoFeatureFlagEventFileFormat`

File format and naming.

### spec.flagSets.items[].source.exporters[].azureBlobStorage.file.format

`string`

File format: JSON, CSV or Parquet. Empty = JSON.

- rule: File format must be JSON, CSV or Parquet (any case).

### spec.flagSets.items[].source.exporters[].azureBlobStorage.file.filename

`string`

Go template for each file name. Empty =
`flag-variation-{{ .Hostname}}-{{ .Timestamp}}.{{ .Format}}`.

### spec.flagSets.items[].source.exporters[].azureBlobStorage.file.csvTemplate

`string`

Go template for each CSV line (CSV format only). Empty = every event
field, separated by ";".

### spec.flagSets.items[].source.exporters[].azureBlobStorage.file.parquetCompressionCodec

`string`

Parquet compression codec (Parquet format only): UNCOMPRESSED, SNAPPY,
GZIP, LZO, BROTLI, LZ4, ZSTD or LZ4_RAW. Empty = SNAPPY.

- rule: Parquet codec must be one of: UNCOMPRESSED, SNAPPY, GZIP, LZO, BROTLI, LZ4, ZSTD, LZ4_RAW.

### spec.flagSets.items[].source.exporters[].sqs

`KubernetesGoFeatureFlagSqsExporter`

Send events to an SQS queue.

### spec.flagSets.items[].source.exporters[].sqs.queueUrl

`string` · required

Queue URL.

- rule: {"required":true,"string":{"uri":true}}

### spec.flagSets.items[].source.exporters[].kinesis

`KubernetesGoFeatureFlagKinesisExporter`

Send events to a Kinesis data stream.

- rule: Name the Kinesis stream by stream_arn or stream_name.

### spec.flagSets.items[].source.exporters[].kinesis.streamArn

`string`

Stream ARN. Give the ARN or the name.

### spec.flagSets.items[].source.exporters[].kinesis.streamName

`string`

Stream name. Give the ARN or the name.

### spec.flagSets.items[].source.exporters[].kinesis.format

`string`

Record format. Empty = JSON (the only format the relay produces for
streams).

### spec.flagSets.items[].source.exporters[].pubsub

`KubernetesGoFeatureFlagPubSubExporter`

Publish events to a Google Cloud Pub/Sub topic.

### spec.flagSets.items[].source.exporters[].pubsub.projectId

`string` · required

Google Cloud project holding the topic.

- rule: {"required":true}

### spec.flagSets.items[].source.exporters[].pubsub.topic

`string` · required

Topic name.

- rule: {"required":true}

### spec.flagSets.items[].source.exporters[].bigquery

`KubernetesGoFeatureFlagBigQueryExporter`

Stream events into a BigQuery table.

### spec.flagSets.items[].source.exporters[].bigquery.projectId

`string` · required

Google Cloud project holding the dataset.

- rule: {"required":true}

### spec.flagSets.items[].source.exporters[].bigquery.datasetId

`string` · required

Dataset holding the table.

- rule: {"required":true}

### spec.flagSets.items[].source.exporters[].bigquery.tableName

`string`

Table name. Empty = the relay's default table name.

### spec.flagSets.items[].source.exporters[].bigquery.googleCredentials

`string` · sensitive

Service account key JSON. Empty = workload identity or
GOOGLE_APPLICATION_CREDENTIALS.

### spec.flagSets.items[].source.exporters[].bigquery.autoMigrate

`bool`

Create or update the table schema automatically.

### spec.flagSets.items[].source.exporters[].kafka

`KubernetesGoFeatureFlagKafkaExporter`

Produce events to a Kafka topic.

### spec.flagSets.items[].source.exporters[].kafka.topic

`string` · required

Topic events are produced to.

- rule: {"required":true}

### spec.flagSets.items[].source.exporters[].kafka.addresses

`[]string` · required

Bootstrap broker addresses (host:port).

- rule: {"repeated":{"minItems":"1"}}

### spec.flagSets.items[].source.exporters[].kafka.config

`object`

Producer tuning: a Sarama client configuration object
(https://pkg.go.dev/github.com/IBM/sarama#Config), merged over Sarama's
defaults - e.g. {"net": {"sasl": {"enable": true, "mechanism":
"SCRAM-SHA-512", "user": "events"}, "tls": {"enable": true}}}. Keys are
matched case-insensitively. Put the SASL password in sasl_password,
never here.

### spec.flagSets.items[].source.exporters[].kafka.saslPassword

`string` · sensitive

SASL password, merged into config as net.sasl.password.

### spec.flagSets.items[].source.exporters[].opentelemetry

`KubernetesGoFeatureFlagOpenTelemetryExporter`

Record events as OpenTelemetry span events on the relay's traces.

### spec.flagSets.items[].source.exporters[].opentelemetry.tracerName

`string`

Tracer name the span events are recorded under. Empty = the relay's
default tracer.

### spec.flagSets.items[].source.exporters[].flushIntervalMs

`int64` · optional (explicit presence)

How often a batch is flushed, in milliseconds. Empty = 60000.

- rule: {"int64":{"gt":"0"}}

### spec.flagSets.items[].source.exporters[].maxEventInMemory

`int64` · optional (explicit presence)

Events buffered before a forced flush. Empty = 100000.

- rule: {"int64":{"gt":"0"}}

### spec.flagSets.items[].source.exporters[].eventType

`string`

Which events this exporter receives: feature (flag evaluations) or
tracking (custom tracking events). Empty = feature.

- rule: event_type must be feature or tracking.

### spec.flagSets.items[].source.fileFormat

`string`

Format of the flag files: yaml, json or toml. Empty = yaml (what a
KubernetesGoFeatureFlagFlagFile renders).

- rule: File format must be one of: yaml, json, toml.

### spec.flagSets.items[].source.pollingIntervalMs

`int32` · optional (explicit presence)

How often the retrievers are re-read, in milliseconds (minimum 1000).
A negative value disables polling (flags load once at startup). Empty =
60000. A flag flip reaches evaluations within one interval.

- rule: The polling interval must be at least 1000 ms, or negative to disable polling.

### spec.flagSets.items[].source.startWithRetrieverError

`bool` · optional (explicit presence)

Start serving even when a retriever fails at startup (flags then load
on the first successful poll). Empty = false: a retriever that cannot
be read keeps the relay from starting. Set true when the flag file is
deployed alongside the relay, so install order never matters.

### spec.flagSets.items[].source.enablePollingJitter

`bool`

Add up to +-10% random jitter to every poll, so many replicas never hit
the retrievers at the same instant.

### spec.flagSets.items[].source.disableNotifierOnInit

`bool`

Do not notify for the initial load at startup (only for later changes).

### spec.flagSets.items[].source.evaluationContextEnrichment

`object`

Attributes merged into every evaluation context (a field here
overrides the same field sent by the caller) - e.g. the environment
name or a region, so targeting rules can use them.

### spec.ofrepEventStream

`KubernetesGoFeatureFlagOfrepEventStream`

The OFREP flag-change event stream advertised to clients.

### spec.ofrepEventStream.baseUrl

`string`

Public base URL clients use to reach the relay (e.g.
https://flags.example.com); the stream path is appended. Empty = no
event stream is advertised.

- rule: base_url must be an absolute http(s) URL.

### spec.ofrepEventStream.inactivityDelaySec

`int32`

Seconds after which a client treats a silent stream as inactive. Empty
= not advertised.

- rule: {"int32":{"gte":0}}

### spec.telemetry

`KubernetesGoFeatureFlagTelemetry`

OpenTelemetry traces and Jaeger remote sampling.

- rule: jaeger_sampler is read only when traces_sampler is jaeger_remote.
- rule: traces_sampler_arg applies to the traceidratio and parentbased_traceidratio samplers.

### spec.telemetry.otlpEndpoint

`string`

OTLP collector endpoint for the relay's traces (e.g.
http://otel-collector:4318).

### spec.telemetry.otlpProtocol

`string`

OTLP protocol: grpc or http/protobuf (the two the relay's exporter
supports). Empty = http/protobuf.

- rule: OTLP protocol must be grpc or http/protobuf.

### spec.telemetry.sdkDisabled

`bool`

Disable the OpenTelemetry SDK entirely.

### spec.telemetry.serviceName

`string`

Service name reported on traces. Empty = the relay's own name.

### spec.telemetry.tracesSampler

`string`

Trace sampler: an OpenTelemetry sampler name (always_on, always_off,
traceidratio, parentbased_always_on, parentbased_always_off,
parentbased_traceidratio) or jaeger_remote (sampling strategies served
by a Jaeger sampling manager - configure jaeger_sampler). Empty = every
trace is sampled.

- rule: traces_sampler must be one of: always_on, always_off, traceidratio, parentbased_always_on, parentbased_always_off, parentbased_traceidratio, jaeger_remote.

### spec.telemetry.resourceAttributes

`map<string, string>`

Resource attributes added to every span.

### spec.telemetry.jaegerSampler

`KubernetesGoFeatureFlagJaegerSampler`

Jaeger remote sampling (only with traces_sampler jaeger_remote).

### spec.telemetry.jaegerSampler.managerHostPort

`string`

Sampling manager URL (e.g. http://jaeger:5778/sampling).

- rule: manager_host_port must be an absolute http(s) URL of the sampling manager.

### spec.telemetry.jaegerSampler.refreshInterval

`string`

How often the sampling strategy is refreshed (Go duration, e.g. "1m").

- rule: refresh_interval must be a Go duration such as 30s or 1m.

### spec.telemetry.jaegerSampler.maxOperations

`int32`

Maximum operations the sampler tracks.

- rule: {"int32":{"gte":0}}

### spec.telemetry.tracesSamplerArg

`string`

Argument of the ratio samplers: the fraction of traces sampled, 0 to 1
(e.g. "0.25").

- rule: traces_sampler_arg must be a number between 0 and 1.

### spec.swagger

`KubernetesGoFeatureFlagSwagger`

The relay's built-in Swagger UI.

### spec.swagger.enabled

`bool`

Serve the Swagger UI and OpenAPI document on the evaluation port.

### spec.swagger.host

`string`

Host name the Swagger document advertises (the public host clients
use). Empty = localhost.

### spec.runtime

`KubernetesGoFeatureFlagRuntime`

Less common relay switches.

### spec.runtime.hideBanner

`bool`

Do not print the startup banner.

### spec.runtime.enablePprof

`bool`

Serve Go pprof profiling endpoints on the monitoring port.

### spec.runtime.disableVersionHeader

`bool`

Omit the relay version response header.

### spec.runtime.enableBulkMetricFlagNames

`bool`

Label bulk-evaluation metrics with each flag name (higher cardinality).

### spec.runtime.disableFlagDetailsInStream

`bool`

Send only flag names, not flag definitions, in WebSocket change
messages.

### spec.runtime.exporterCleanQueueInterval

`string`

How often exporter queues are cleaned (Go duration, e.g. "1m"). Empty =
the relay default.

- rule: exporter_clean_queue_interval must be a Go duration such as 30s or 1m.

### spec.runtime.envVariablePrefix

`string` · optional (explicit presence)

Prefix the relay requires on the environment variables it reads as
configuration. A prefix keeps the relay from reading the service-link
variables Kubernetes injects for every Service in the namespace (a
Service named `server` injects SERVER_PORT=tcp://..., which an
unprefixed relay reads as its own port and then fails to start). The
module prefixes the variables it generates for secret values to match.

- default: `GOFFRELAY_`
- rule: env_variable_prefix may contain only upper-case letters, digits and underscores.

### spec.metrics

`KubernetesGoFeatureFlagMetrics`

Prometheus scraping. The relay always serves /metrics on the
monitoring port.

### spec.metrics.serviceMonitorEnabled

`bool`

Create a ServiceMonitor for the monitoring port (requires the
Prometheus Operator CRDs on the cluster; the apply FAILS without
them).

### spec.metrics.serviceMonitorLabels

`map<string, string>`

Labels on the ServiceMonitor, to match a Prometheus instance's
serviceMonitorSelector (e.g. release: kube-prometheus-stack).

### spec.scheduling

`KubernetesGoFeatureFlagScheduling`

Pod scheduling constraints.

### spec.scheduling.nodeSelector

`map<string, string>`

Schedule onto nodes carrying these labels.

### spec.scheduling.tolerations

`[]KubernetesCoreV1ApiToleration`

Tolerations for tainted nodes.

- rule: A toleration with operator Exists matches any value, so it takes no value

### spec.scheduling.tolerations[].key

`string`

`key` is the taint key that the toleration applies to. Empty means match
all taint keys. If the key is empty, operator must be Exists; this
combination means to match all values and all keys.

### spec.scheduling.tolerations[].operator

`string` · optional (explicit presence)

`operator` represents a key's relationship to the value. Valid operators
are Exists, Equal, Lt, and Gt. Defaults to Equal. Exists is equivalent to
wildcard for value, so that a pod can tolerate all taints of a particular
category. Lt and Gt perform numeric comparisons (requires feature gate
TaintTolerationComparisonOperators).

- rule: {"string":{"in":["Exists","Equal","Lt","Gt"]}}

### spec.scheduling.tolerations[].value

`string`

`value` is the taint value the toleration matches to. If the operator is
Exists, the value should be empty, otherwise just a regular string.

### spec.scheduling.tolerations[].effect

`string` · optional (explicit presence)

`effect` indicates the taint effect to match. Empty means match all taint
effects. When specified, allowed values are NoSchedule, PreferNoSchedule
and NoExecute.

- rule: {"string":{"in":["NoSchedule","PreferNoSchedule","NoExecute"]}}

### spec.scheduling.tolerations[].tolerationSeconds

`int64` · optional (explicit presence)

`tolerationSeconds` represents the period of time the toleration (which
must be of effect NoExecute, otherwise this field is ignored) tolerates the
taint. By default, it is not set, which means tolerate the taint forever
(do not evict). Zero and negative values will be treated as 0 (evict
immediately) by the system.

### spec.scheduling.affinity

`KubernetesCoreV1ApiAffinity`

Affinity, as Kubernetes writes it: node affinity (hard requirements and
weighted preferences), pod affinity toward pods already running
elsewhere, and pod anti-affinity to spread replicas across nodes or
zones.

### spec.scheduling.affinity.nodeAffinity

`KubernetesCoreV1ApiNodeAffinity`

Describes node affinity scheduling rules for the pod.

### spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution

`KubernetesCoreV1ApiNodeSelector`

If the affinity requirements specified by this field are not met at
scheduling time, the pod will not be scheduled onto the node. If the
affinity requirements specified by this field cease to be met at some point
during pod execution (e.g. due to an update), the system may or may not try
to eventually evict the pod from its node.

### spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms

`[]KubernetesCoreV1ApiNodeSelectorTerm` · required

Required. A list of node selector terms. The terms are ORed.

- rule: {"repeated":{"minItems":"1"}}

### spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's labels.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchExpressions[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's fields.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.scheduling.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[].matchFields[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution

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

### spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight

`int32` · required · optional (explicit presence)

`weight` associated with matching the corresponding nodeSelectorTerm, in
the range 1-100.

- rule: {"required":true,"int32":{"lte":100,"gte":1}}

### spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference

`KubernetesCoreV1ApiNodeSelectorTerm` · required

A node selector term, associated with the corresponding weight.

- rule: {"required":true}

### spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's labels.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchExpressions[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields

`[]KubernetesCoreV1ApiNodeSelectorRequirement`

A list of node selector requirements by node's fields.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### spec.scheduling.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[].preference.matchFields[].values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

### spec.scheduling.affinity.podAffinity

`KubernetesCoreV1ApiPodAffinity`

Describes pod affinity scheduling rules (e.g. co-locate this pod in the
same node, zone, etc. as some other pod(s)).

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution

`[]KubernetesCoreV1ApiPodAffinityTerm`

If the affinity requirements specified by this field are not met at
scheduling time, the pod will not be scheduled onto the node. If the
affinity requirements specified by this field cease to be met at some point
during pod execution (e.g. due to a pod label update), the system may or
may not try to eventually evict the pod from its node. When there are
multiple elements, the lists of nodes corresponding to each podAffinityTerm
are intersected, i.e. all terms must be satisfied.

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys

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

### spec.scheduling.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys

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

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution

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

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight

`int32` · required · optional (explicit presence)

weight associated with matching the corresponding podAffinityTerm, in the
range 1-100.

- rule: {"required":true,"int32":{"lte":100,"gte":1}}

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm

`KubernetesCoreV1ApiPodAffinityTerm` · required

Required. A pod affinity term, associated with the corresponding weight.

- rule: {"required":true}

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys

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

### spec.scheduling.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys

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

### spec.scheduling.affinity.podAntiAffinity

`KubernetesCoreV1ApiPodAntiAffinity`

Describes pod anti-affinity scheduling rules (e.g. avoid putting this pod
in the same node, zone, etc. as some other pod(s)).

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution

`[]KubernetesCoreV1ApiPodAffinityTerm`

If the anti-affinity requirements specified by this field are not met at
scheduling time, the pod will not be scheduled onto the node. If the
anti-affinity requirements specified by this field cease to be met at some
point during pod execution (e.g. due to a pod label update), the system may
or may not try to eventually evict the pod from its node. When there are
multiple elements, the lists of nodes corresponding to each podAffinityTerm
are intersected, i.e. all terms must be satisfied.

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].matchLabelKeys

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

### spec.scheduling.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[].mismatchLabelKeys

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

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution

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

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].weight

`int32` · required · optional (explicit presence)

weight associated with matching the corresponding podAffinityTerm, in the
range 1-100.

- rule: {"required":true,"int32":{"lte":100,"gte":1}}

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm

`KubernetesCoreV1ApiPodAffinityTerm` · required

Required. A pod affinity term, associated with the corresponding weight.

- rule: {"required":true}

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector

`KubernetesCoreV1ApiLabelSelector`

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.namespaceSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.matchLabelKeys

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

### spec.scheduling.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[].podAffinityTerm.mismatchLabelKeys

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

### spec.serviceAccount

`KubernetesGoFeatureFlagServiceAccount`

The relay's ServiceAccount.

### spec.serviceAccount.annotations

`map<string, string>`

Annotations on the ServiceAccount the chart creates - the cloud
workload-identity seam (e.g. eks.amazonaws.com/role-arn,
iam.gke.io/gcp-service-account) for the S3, GCS, SQS, Kinesis,
Pub/Sub and BigQuery integrations.

### spec.serviceAccount.existingName

`string`

Run as an existing ServiceAccount instead of creating one (its
annotations are then yours to manage, and `annotations` is ignored).
The module binds the ConfigMap reads to whichever account runs the
relay.

### spec.podAnnotations

`map<string, string>`

Annotations added to the relay pods (e.g. a service mesh or a log
shipper's settings). Values may not contain Helm template syntax.

- rule: Pod annotation values may not contain Helm template syntax ({{).

### spec.podLabels

`map<string, string>`

Labels added to the relay pods only.

### spec.commonLabels

`map<string, string>`

Labels added to every object the chart renders.

### spec.podSecurityContext

`KubernetesCoreV1ApiPodSecurityContext`

Pod-level security context.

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

### spec.containerSecurityContext

`KubernetesCoreV1ApiSecurityContext`

Container-level security context for the relay container.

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

### spec.extraEnv

`map<string, string>`

Extra plain environment variables for the relay container - e.g.
AWS_REGION for the S3, SQS and Kinesis integrations, which read the
standard AWS SDK environment. Names may not collide with the
variables the module generates for secret values.

### spec.extraEnvFromSecret

`map<string, KubernetesSecretKey>`

Extra environment variables read from existing Secrets in the relay's
namespace, keyed by variable name - e.g. AWS_ACCESS_KEY_ID and
AWS_SECRET_ACCESS_KEY when the cluster has no workload identity.

### spec.extraEnvFromSecret.*.name

`string`

The name of the Kubernetes Secret.

### spec.extraEnvFromSecret.*.key

`string`

The key within the Kubernetes Secret.

### spec.helmValues

`string`

Advanced escape hatch: raw Helm values merged LAST (Helm `-f`
semantics) over everything this spec renders - later keys win. Use it
for chart keys this spec does not type (`extraManifests`). The module
re-pins `fullnameOverride` after the merge. Overriding
`relayproxy.config` here replaces the whole rendered relay
configuration. YAML document as a string.

## Validation Rules

- `spec.extra_env.unique_names`: A variable may be declared in extra_env or extra_env_from_secret, not both.

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesGoFeatureFlag, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | Namespace the relay runs in. |
| `status.outputs.service` | `string` | The relay Service name. |
| `status.outputs.api_endpoint` | `string` | In-cluster evaluation endpoint (e.g. "http://flags.feature-flags.svc.cluster.local:1031") - the base URL for the GO Feature Flag OpenFeature providers (remote and in-process), OFREP clients (`/ofrep/v1/...`) and the REST API. |
| `status.outputs.monitoring_endpoint` | `string` | In-cluster monitoring endpoint serving /health, /info and /metrics (e.g. "http://flags.feature-flags.svc.cluster.local:1032"). |
| `status.outputs.port_forward_command` | `string` | Copy-paste command for reaching the evaluation API from a workstation. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.flagSource.retrievers[].configMap.configMapName` | KubernetesGoFeatureFlagFlagFile | `status.outputs.config_map_name` |
| `spec.flagSource.retrievers[].configMap.key` | KubernetesGoFeatureFlagFlagFile | `status.outputs.key` |
| `spec.flagSource.retrievers[].configMap.namespace` | KubernetesNamespace | `spec.name` |
| `spec.flagSets.items[].source.retrievers[].configMap.configMapName` | KubernetesGoFeatureFlagFlagFile | `status.outputs.config_map_name` |
| `spec.flagSets.items[].source.retrievers[].configMap.key` | KubernetesGoFeatureFlagFlagFile | `status.outputs.key` |
| `spec.flagSets.items[].source.retrievers[].configMap.namespace` | KubernetesNamespace | `spec.name` |

## See Also

- [Overview](../README.md)
