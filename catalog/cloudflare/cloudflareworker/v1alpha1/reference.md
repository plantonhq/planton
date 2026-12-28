# CloudflareWorker

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `cloudflare.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

CloudflareWorkerSpec deploys a Cloudflare Worker the way Cloudflare models
one: the Worker itself (its name, workers.dev exposure, logs, tags and the
settings new Previews start from), an immutable version of its code and
bindings, and a deployment that says which versions serve and what share
of requests each takes. An apply uploads a new version only when the
version's own settings change (the code, a binding, the compatibility
settings, assets, limits, placement or annotations), and creates a
deployment only when the declared deployment or the uploaded version
changes. An apply that changes nothing makes no call, so a traffic split
made in the Cloudflare dashboard or with wrangler stays until the next
change; the next change then serves exactly what the manifest declares.

Bindings are grouped by type (the wrangler.toml authoring grain), and each
cross-resource binding accepts a literal value or a reference to the
producing resource, so a Worker composes as a real node in the resource
graph. Routing (custom domains, routes) and cron triggers are created after
the deployment, so none points at a Worker with nothing deployed.

## Example

```yaml
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareWorker
metadata:
  name: test-worker
spec:
  accountId: "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d"
  workerName: test-worker
  content: |
    export default {
      async fetch(request, env, ctx) {
        return new Response("ok");
      }
    };
  compatibilityDate: "2025-01-15"
  compatibilityFlags:
    - nodejs_compat
  vars:
    LOG_LEVEL: info
  workersDev:
    enabled: true
  observability:
    enabled: true
    headSamplingRate: 1
    # traces.propagationPolicy is offline-only here by design: setting it on
    # an account without the trace-propagation feature fails the deploy with
    # 403 code 100342 ("propagation_policy requires the trace propagation
    # feature to be enabled") -- measured live. The live scenario proves the
    # rest of the traces subtree.
    traces:
      enabled: true
      propagationPolicy: authenticated
    # agents is offline-only here too: Cloudflare refuses it on an account
    # without the observability agents feature (403, "observability.agents
    # requires the observability agents feature to be enabled") -- measured
    # live. The observability-redaction scenario proves the rest.
    agents:
      enabled: true
      headSamplingRate: 1
      persist: false
  cacheOptions:
    enabled: true
    crossVersionCache: false
  packageDependencies:
    - name: hono
      installedVersion: 4.6.3
      packageJsonVersion: ^4.6.0
  # Offline-only arms: a targeted placement (one target) and a Workers for
  # Platforms dispatch-namespace binding whose outbound Worker receives named
  # params. Dispatch namespaces are a paid add-on the test account lacks.
  placement:
    mode: targeted
    target:
      region: aws:us-east-1
  dispatchNamespaces:
    - name: DISPATCHER
      namespace: tenants
      outbound:
        params: [customer_id, plan]
        worker:
          service:
            value: outbound-filter
          entrypoint: TenantFilter
  # Offline-only bindings, each to something the test account does not hold:
  # an R2 bucket in the US jurisdiction, a Durable Object class another
  # Worker implements, a Messaging namespace, an Artifacts namespace, a K2
  # stream and a Flagship app.
  r2Buckets:
    - name: ARCHIVE
      bucketName:
        value: archive-us
      jurisdiction: us
  durableObjects:
    - name: ROOMS
      className: Room
      scriptName:
        value: rooms-service
  messaging:
    - name: MESSAGES
      namespace: orders
  artifacts:
    - name: BUILDS
      namespace: build-artifacts
  k2:
    - name: EVENTS
      stream: 5f0c7e2a9b8d4c1e
  flagship:
    - name: FLAGS
      appId: app-checkout
  # Worker Loader (Dynamic Workers) needs a paid Workers plan ("In order to
  # use Dynamic Workers, you must switch to a paid plan"); it runs live in
  # e2e/scenarios/worker-loader.yaml.
  workerLoaders:
    - name: LOADER
  # The Worker's own settings beside its version: tags, and the settings new
  # Previews start from.
  tags:
    - team:edge
  previewsBaseConfig:
    logpush: false
    env:
      CACHE:
        type: kv_namespace
    limits:
      cpuMs: 50
  # The version's annotations, a secret kept by name from the latest version,
  # and a per-entrypoint cache override.
  annotations:
    workersMessage: "a1b2c3d Ship the health check"
    workersTag: run-1
  inheritBindings:
    - name: API_TOKEN
  exports:
    default:
      type: worker
      cache:
        enabled: true
  # Offline-only: a 90/10 canary between an earlier version (an id only the
  # test account's history could hold) and the version this apply uploads.
  # The live canary is e2e/scenarios/canary.yaml.
  deployment:
    versions:
      - versionId: 91ebe1bd-09dd-4d1d-a855-b2db81a0eb3d
        percentage: 90
      - current: true
        percentage: 10
    annotations:
      workersMessage: "canary: 10% to the health check"
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.accountId` | `string` | yes |  |  |
| `spec.workerName` | `string` | yes |  |  |
| `spec.compatibilityDate` | `string` |  | `2025-01-15` |  |
| `spec.content` | `string` |  |  |  |
| `spec.r2Bundle` | `CloudflareWorkerScriptBundle` |  |  |  |
| `spec.r2Bundle.bucket` | `string \| valueFrom` | yes |  | CloudflareR2Bucket (`status.outputs.bucket_name`) |
| `spec.r2Bundle.path` | `string` | yes |  |  |
| `spec.mainModule` | `string` |  | `index.js` |  |
| `spec.compatibilityFlags` | `[]string` |  |  |  |
| `spec.vars` | `map<string, string>` |  |  |  |
| `spec.secrets` | `[]CloudflareWorkerSecretBinding` |  |  |  |
| `spec.secrets[].name` | `string` | yes |  |  |
| `spec.secrets[].value` | `string \| valueFrom` (sensitive) | yes |  |  |
| `spec.kvNamespaces` | `[]CloudflareWorkerKvBinding` |  |  |  |
| `spec.kvNamespaces[].name` | `string` | yes |  |  |
| `spec.kvNamespaces[].namespaceId` | `string \| valueFrom` | yes |  | CloudflareKvNamespace (`status.outputs.namespace_id`) |
| `spec.r2Buckets` | `[]CloudflareWorkerR2Binding` |  |  |  |
| `spec.r2Buckets[].name` | `string` | yes |  |  |
| `spec.r2Buckets[].bucketName` | `string \| valueFrom` | yes |  | CloudflareR2Bucket (`status.outputs.bucket_name`) |
| `spec.r2Buckets[].jurisdiction` | `string` |  |  |  |
| `spec.d1Databases` | `[]CloudflareWorkerD1Binding` |  |  |  |
| `spec.d1Databases[].name` | `string` | yes |  |  |
| `spec.d1Databases[].databaseId` | `string \| valueFrom` | yes |  | CloudflareD1Database (`status.outputs.database_id`) |
| `spec.hyperdriveConfigs` | `[]CloudflareWorkerHyperdriveBinding` |  |  |  |
| `spec.hyperdriveConfigs[].name` | `string` | yes |  |  |
| `spec.hyperdriveConfigs[].configId` | `string \| valueFrom` | yes |  | CloudflareHyperdriveConfig (`status.outputs.hyperdrive_id`) |
| `spec.services` | `[]CloudflareWorkerServiceBinding` |  |  |  |
| `spec.services[].name` | `string` | yes |  |  |
| `spec.services[].service` | `string \| valueFrom` | yes |  | CloudflareWorker (`status.outputs.script_name`) |
| `spec.services[].environment` | `string` |  |  |  |
| `spec.services[].entrypoint` | `string` |  |  |  |
| `spec.queues` | `[]CloudflareWorkerQueueBinding` |  |  |  |
| `spec.queues[].name` | `string` | yes |  |  |
| `spec.queues[].queueName` | `string \| valueFrom` | yes |  | CloudflareQueue (`status.outputs.queue_name`) |
| `spec.durableObjects` | `[]CloudflareWorkerDurableObjectBinding` |  |  |  |
| `spec.durableObjects[].name` | `string` | yes |  |  |
| `spec.durableObjects[].className` | `string` | yes |  |  |
| `spec.durableObjects[].scriptName` | `string \| valueFrom` |  |  | CloudflareWorker (`status.outputs.script_name`) |
| `spec.durableObjects[].environment` | `string` |  |  |  |
| `spec.durableObjects[].namespaceId` | `string` |  |  |  |
| `spec.durableObjects[].dispatchNamespace` | `string` |  |  |  |
| `spec.analyticsEngineDatasets` | `[]CloudflareWorkerAnalyticsEngineBinding` |  |  |  |
| `spec.analyticsEngineDatasets[].name` | `string` | yes |  |  |
| `spec.analyticsEngineDatasets[].dataset` | `string` | yes |  |  |
| `spec.vectorizeIndexes` | `[]CloudflareWorkerVectorizeBinding` |  |  |  |
| `spec.vectorizeIndexes[].name` | `string` | yes |  |  |
| `spec.vectorizeIndexes[].indexName` | `string` | yes |  |  |
| `spec.ai` | `[]CloudflareWorkerAiBinding` |  |  |  |
| `spec.ai[].name` | `string` | yes |  |  |
| `spec.versionMetadata` | `[]CloudflareWorkerVersionMetadataBinding` |  |  |  |
| `spec.versionMetadata[].name` | `string` | yes |  |  |
| `spec.workersDev` | `CloudflareWorkerWorkersDev` |  |  |  |
| `spec.workersDev.enabled` | `bool` |  |  |  |
| `spec.workersDev.previewsEnabled` | `bool` |  |  |  |
| `spec.customDomains` | `[]CloudflareWorkerCustomDomain` |  |  |  |
| `spec.customDomains[].hostname` | `string` | yes |  |  |
| `spec.customDomains[].zoneId` | `string \| valueFrom` |  |  | CloudflareDnsZone (`status.outputs.zone_id`) |
| `spec.customDomains[].enabled` | `bool` |  |  |  |
| `spec.customDomains[].previewsEnabled` | `bool` |  |  |  |
| `spec.routes` | `[]CloudflareWorkerRoute` |  |  |  |
| `spec.routes[].zoneId` | `string \| valueFrom` | yes |  | CloudflareDnsZone (`status.outputs.zone_id`) |
| `spec.routes[].pattern` | `string` | yes |  |  |
| `spec.schedules` | `[]string` |  |  |  |
| `spec.observability` | `CloudflareWorkerObservability` |  |  |  |
| `spec.observability.enabled` | `bool` |  |  |  |
| `spec.observability.headSamplingRate` | `double` |  |  |  |
| `spec.observability.logs` | `CloudflareWorkerObservabilityLogs` |  |  |  |
| `spec.observability.logs.enabled` | `bool` |  |  |  |
| `spec.observability.logs.invocationLogs` | `bool` |  |  |  |
| `spec.observability.logs.destinations` | `[]string` |  |  |  |
| `spec.observability.logs.headSamplingRate` | `double` |  |  |  |
| `spec.observability.logs.persist` | `bool` |  |  |  |
| `spec.observability.traces` | `CloudflareWorkerObservabilityTraces` |  |  |  |
| `spec.observability.traces.destinations` | `[]string` |  |  |  |
| `spec.observability.traces.enabled` | `bool` |  |  |  |
| `spec.observability.traces.headSamplingRate` | `double` |  |  |  |
| `spec.observability.traces.persist` | `bool` |  |  |  |
| `spec.observability.traces.propagationPolicy` | `string` |  |  |  |
| `spec.observability.agents` | `CloudflareWorkerObservabilityAgents` |  |  |  |
| `spec.observability.agents.enabled` | `bool` |  |  |  |
| `spec.observability.agents.headSamplingRate` | `double` |  |  |  |
| `spec.observability.agents.persist` | `bool` |  |  |  |
| `spec.observability.redactQueryString` | `bool` |  |  |  |
| `spec.observability.issues` | `CloudflareWorkerObservabilityIssues` |  |  |  |
| `spec.observability.issues.enabled` | `bool` |  |  |  |
| `spec.placement` | `CloudflareWorkerPlacement` |  |  |  |
| `spec.placement.mode` | `string` |  |  |  |
| `spec.placement.target` | `CloudflareWorkerPlacementTarget` |  |  |  |
| `spec.placement.target.region` | `string` |  |  |  |
| `spec.placement.target.hostname` | `string` |  |  |  |
| `spec.placement.target.host` | `string` |  |  |  |
| `spec.limits` | `CloudflareWorkerLimits` |  |  |  |
| `spec.limits.cpuMs` | `int64` |  |  |  |
| `spec.limits.subrequests` | `int64` |  |  |  |
| `spec.logpush` | `bool` |  |  |  |
| `spec.tailConsumers` | `[]CloudflareWorkerTailConsumer` |  |  |  |
| `spec.tailConsumers[].service` | `string \| valueFrom` | yes |  | CloudflareWorker (`status.outputs.script_name`) |
| `spec.assets` | `CloudflareWorkerAssets` |  |  |  |
| `spec.assets.directory` | `string` | yes |  |  |
| `spec.assets.r2` | `CloudflareWorkerAssetsR2Source` |  |  |  |
| `spec.assets.r2.bucket` | `string \| valueFrom` | yes |  | CloudflareR2Bucket (`status.outputs.bucket_name`) |
| `spec.assets.r2.prefix` | `string` | yes |  |  |
| `spec.assets.config` | `CloudflareWorkerAssetsConfig` |  |  |  |
| `spec.assets.config.htmlHandling` | `string` |  |  |  |
| `spec.assets.config.notFoundHandling` | `string` |  |  |  |
| `spec.assets.config.headers` | `string` |  |  |  |
| `spec.assets.config.redirects` | `string` |  |  |  |
| `spec.assets.config.runWorkerFirst` | `bool` |  |  |  |
| `spec.assets.config.runWorkerFirstRules` | `[]string` |  |  |  |
| `spec.assets.config.basePath` | `string` |  |  |  |
| `spec.assets.bindingName` | `string` |  |  |  |
| `spec.migrations` | `CloudflareWorkerMigrations` |  |  |  |
| `spec.migrations.deletedClasses` | `[]string` |  |  |  |
| `spec.migrations.newClasses` | `[]string` |  |  |  |
| `spec.migrations.newSqliteClasses` | `[]string` |  |  |  |
| `spec.migrations.newTag` | `string` |  |  |  |
| `spec.migrations.oldTag` | `string` |  |  |  |
| `spec.migrations.renamedClasses` | `[]CloudflareWorkerRenamedClass` |  |  |  |
| `spec.migrations.renamedClasses[].from` | `string` |  |  |  |
| `spec.migrations.renamedClasses[].to` | `string` |  |  |  |
| `spec.migrations.transferredClasses` | `[]CloudflareWorkerTransferredClass` |  |  |  |
| `spec.migrations.transferredClasses[].from` | `string` |  |  |  |
| `spec.migrations.transferredClasses[].fromScript` | `string \| valueFrom` |  |  | CloudflareWorker (`status.outputs.script_name`) |
| `spec.migrations.transferredClasses[].to` | `string` |  |  |  |
| `spec.migrations.steps` | `[]CloudflareWorkerMigrationStep` |  |  |  |
| `spec.migrations.steps[].deletedClasses` | `[]string` |  |  |  |
| `spec.migrations.steps[].newClasses` | `[]string` |  |  |  |
| `spec.migrations.steps[].newSqliteClasses` | `[]string` |  |  |  |
| `spec.migrations.steps[].renamedClasses` | `[]CloudflareWorkerRenamedClass` |  |  |  |
| `spec.migrations.steps[].renamedClasses[].from` | `string` |  |  |  |
| `spec.migrations.steps[].renamedClasses[].to` | `string` |  |  |  |
| `spec.migrations.steps[].transferredClasses` | `[]CloudflareWorkerTransferredClass` |  |  |  |
| `spec.migrations.steps[].transferredClasses[].from` | `string` |  |  |  |
| `spec.migrations.steps[].transferredClasses[].fromScript` | `string \| valueFrom` |  |  | CloudflareWorker (`status.outputs.script_name`) |
| `spec.migrations.steps[].transferredClasses[].to` | `string` |  |  |  |
| `spec.cacheOptions` | `CloudflareWorkerCacheOptions` |  |  |  |
| `spec.cacheOptions.enabled` | `bool` |  |  |  |
| `spec.cacheOptions.crossVersionCache` | `bool` |  |  |  |
| `spec.exports` | `map<string, CloudflareWorkerExport>` |  |  |  |
| `spec.exports.*.type` | `string` | yes |  |  |
| `spec.exports.*.cache` | `CloudflareWorkerExportCache` |  |  |  |
| `spec.exports.*.cache.enabled` | `bool` |  |  |  |
| `spec.exports.*.container` | `string` |  |  |  |
| `spec.exports.*.renamedTo` | `string` |  |  |  |
| `spec.exports.*.state` | `string` |  |  |  |
| `spec.exports.*.storage` | `string` |  |  |  |
| `spec.exports.*.transferFrom` | `string` |  |  |  |
| `spec.exports.*.transferredTo` | `string` |  |  |  |
| `spec.packageDependencies` | `[]CloudflareWorkerPackageDependency` |  |  |  |
| `spec.packageDependencies[].name` | `string` | yes |  |  |
| `spec.packageDependencies[].installedVersion` | `string` | yes |  |  |
| `spec.packageDependencies[].packageJsonVersion` | `string` | yes |  |  |
| `spec.annotations` | `CloudflareWorkerAnnotations` |  |  |  |
| `spec.annotations.workersMessage` | `string` |  |  |  |
| `spec.annotations.workersTag` | `string` |  |  |  |
| `spec.contentType` | `string` |  |  |  |
| `spec.mtlsCertificates` | `[]CloudflareWorkerMtlsCertificateBinding` |  |  |  |
| `spec.mtlsCertificates[].name` | `string` | yes |  |  |
| `spec.mtlsCertificates[].certificateId` | `string` | yes |  |  |
| `spec.dispatchNamespaces` | `[]CloudflareWorkerDispatchNamespaceBinding` |  |  |  |
| `spec.dispatchNamespaces[].name` | `string` | yes |  |  |
| `spec.dispatchNamespaces[].namespace` | `string` | yes |  |  |
| `spec.dispatchNamespaces[].outbound` | `CloudflareWorkerDispatchOutbound` |  |  |  |
| `spec.dispatchNamespaces[].outbound.params` | `[]string` |  |  |  |
| `spec.dispatchNamespaces[].outbound.worker` | `CloudflareWorkerDispatchOutboundWorker` |  |  |  |
| `spec.dispatchNamespaces[].outbound.worker.service` | `string \| valueFrom` |  |  | CloudflareWorker (`status.outputs.script_name`) |
| `spec.dispatchNamespaces[].outbound.worker.environment` | `string` |  |  |  |
| `spec.dispatchNamespaces[].outbound.worker.entrypoint` | `string` |  |  |  |
| `spec.rateLimits` | `[]CloudflareWorkerRateLimitBinding` |  |  |  |
| `spec.rateLimits[].name` | `string` | yes |  |  |
| `spec.rateLimits[].namespace` | `string` | yes |  |  |
| `spec.rateLimits[].simple` | `CloudflareWorkerRateLimitSimple` | yes |  |  |
| `spec.rateLimits[].simple.limit` | `double` | yes |  |  |
| `spec.rateLimits[].simple.period` | `int64` | yes |  |  |
| `spec.rateLimits[].simple.mitigationTimeout` | `int64` |  |  |  |
| `spec.sendEmail` | `[]CloudflareWorkerSendEmailBinding` |  |  |  |
| `spec.sendEmail[].name` | `string` | yes |  |  |
| `spec.sendEmail[].destinationAddress` | `string` |  |  |  |
| `spec.sendEmail[].allowedDestinationAddresses` | `[]string` |  |  |  |
| `spec.sendEmail[].allowedSenderAddresses` | `[]string` |  |  |  |
| `spec.secretsStoreSecrets` | `[]CloudflareWorkerSecretsStoreBinding` |  |  |  |
| `spec.secretsStoreSecrets[].name` | `string` | yes |  |  |
| `spec.secretsStoreSecrets[].storeId` | `string` | yes |  |  |
| `spec.secretsStoreSecrets[].secretName` | `string` | yes |  |  |
| `spec.secretKeys` | `[]CloudflareWorkerSecretKeyBinding` |  |  |  |
| `spec.secretKeys[].name` | `string` | yes |  |  |
| `spec.secretKeys[].algorithm` | `string` | yes |  |  |
| `spec.secretKeys[].format` | `string` | yes |  |  |
| `spec.secretKeys[].usages` | `[]string` |  |  |  |
| `spec.secretKeys[].keyBase64` | `string` (sensitive) |  |  |  |
| `spec.secretKeys[].keyJwk` | `string` (sensitive) |  |  |  |
| `spec.workflows` | `[]CloudflareWorkerWorkflowBinding` |  |  |  |
| `spec.workflows[].name` | `string` | yes |  |  |
| `spec.workflows[].workflowName` | `string` | yes |  |  |
| `spec.workflows[].className` | `string` |  |  |  |
| `spec.workflows[].scriptName` | `string \| valueFrom` |  |  | CloudflareWorker (`status.outputs.script_name`) |
| `spec.pipelines` | `[]CloudflareWorkerPipelineBinding` |  |  |  |
| `spec.pipelines[].name` | `string` | yes |  |  |
| `spec.pipelines[].pipeline` | `string` | yes |  |  |
| `spec.jsonBindings` | `[]CloudflareWorkerJsonBinding` |  |  |  |
| `spec.jsonBindings[].name` | `string` | yes |  |  |
| `spec.jsonBindings[].json` | `string` | yes |  |  |
| `spec.inheritBindings` | `[]CloudflareWorkerInheritBinding` |  |  |  |
| `spec.inheritBindings[].name` | `string` | yes |  |  |
| `spec.inheritBindings[].oldName` | `string` |  |  |  |
| `spec.inheritBindings[].versionId` | `string` |  |  |  |
| `spec.dataBlobs` | `[]CloudflareWorkerBlobBinding` |  |  |  |
| `spec.dataBlobs[].name` | `string` | yes |  |  |
| `spec.dataBlobs[].part` | `string` | yes |  |  |
| `spec.textBlobs` | `[]CloudflareWorkerBlobBinding` |  |  |  |
| `spec.textBlobs[].name` | `string` | yes |  |  |
| `spec.textBlobs[].part` | `string` | yes |  |  |
| `spec.browsers` | `[]CloudflareWorkerNamedBinding` |  |  |  |
| `spec.browsers[].name` | `string` | yes |  |  |
| `spec.aiSearch` | `[]CloudflareWorkerAiSearchBinding` |  |  |  |
| `spec.aiSearch[].name` | `string` | yes |  |  |
| `spec.aiSearch[].instanceName` | `string` | yes |  |  |
| `spec.aiSearch[].namespace` | `string` |  |  |  |
| `spec.aiSearchNamespaces` | `[]CloudflareWorkerAiSearchNamespaceBinding` |  |  |  |
| `spec.aiSearchNamespaces[].name` | `string` | yes |  |  |
| `spec.aiSearchNamespaces[].namespace` | `string` | yes |  |  |
| `spec.images` | `[]CloudflareWorkerNamedBinding` |  |  |  |
| `spec.images[].name` | `string` | yes |  |  |
| `spec.media` | `[]CloudflareWorkerNamedBinding` |  |  |  |
| `spec.media[].name` | `string` | yes |  |  |
| `spec.wasmModules` | `[]CloudflareWorkerBlobBinding` |  |  |  |
| `spec.wasmModules[].name` | `string` | yes |  |  |
| `spec.wasmModules[].part` | `string` | yes |  |  |
| `spec.vpcServices` | `[]CloudflareWorkerVpcServiceBinding` |  |  |  |
| `spec.vpcServices[].name` | `string` | yes |  |  |
| `spec.vpcServices[].serviceId` | `string` | yes |  |  |
| `spec.vpcNetworks` | `[]CloudflareWorkerVpcNetworkBinding` |  |  |  |
| `spec.vpcNetworks[].name` | `string` | yes |  |  |
| `spec.vpcNetworks[].networkId` | `string` |  |  |  |
| `spec.vpcNetworks[].tunnelId` | `string \| valueFrom` |  |  | CloudflareZeroTrustTunnel (`status.outputs.tunnel_id`) |
| `spec.vpcNetworks[].identity` | `string` |  |  |  |
| `spec.workerLoaders` | `[]CloudflareWorkerNamedBinding` |  |  |  |
| `spec.workerLoaders[].name` | `string` | yes |  |  |
| `spec.messaging` | `[]CloudflareWorkerMessagingBinding` |  |  |  |
| `spec.messaging[].name` | `string` | yes |  |  |
| `spec.messaging[].namespace` | `string` | yes |  |  |
| `spec.artifacts` | `[]CloudflareWorkerArtifactsBinding` |  |  |  |
| `spec.artifacts[].name` | `string` | yes |  |  |
| `spec.artifacts[].namespace` | `string` | yes |  |  |
| `spec.k2` | `[]CloudflareWorkerK2Binding` |  |  |  |
| `spec.k2[].name` | `string` | yes |  |  |
| `spec.k2[].stream` | `string` | yes |  |  |
| `spec.flagship` | `[]CloudflareWorkerFlagshipBinding` |  |  |  |
| `spec.flagship[].name` | `string` | yes |  |  |
| `spec.flagship[].appId` | `string` | yes |  |  |
| `spec.force` | `bool` |  |  |  |
| `spec.files` | `map<string, CloudflareWorkerFile>` |  |  |  |
| `spec.files.*.contentType` | `string` | yes |  |  |
| `spec.files.*.contentBase64` | `string` |  |  |  |
| `spec.files.*.r2` | `CloudflareWorkerScriptBundle` |  |  |  |
| `spec.files.*.r2.bucket` | `string \| valueFrom` | yes |  | CloudflareR2Bucket (`status.outputs.bucket_name`) |
| `spec.files.*.r2.path` | `string` | yes |  |  |
| `spec.tags` | `[]string` |  |  |  |
| `spec.previewsBaseConfig` | `CloudflareWorkerPreviewsBaseConfig` |  |  |  |
| `spec.previewsBaseConfig.cacheOptions` | `CloudflareWorkerCacheOptions` |  |  |  |
| `spec.previewsBaseConfig.cacheOptions.enabled` | `bool` |  |  |  |
| `spec.previewsBaseConfig.cacheOptions.crossVersionCache` | `bool` |  |  |  |
| `spec.previewsBaseConfig.env` | `map<string, CloudflareWorkerPreviewsBaseConfigEnv>` |  |  |  |
| `spec.previewsBaseConfig.env.*.type` | `string` | yes |  |  |
| `spec.previewsBaseConfig.limits` | `CloudflareWorkerLimits` |  |  |  |
| `spec.previewsBaseConfig.limits.cpuMs` | `int64` |  |  |  |
| `spec.previewsBaseConfig.limits.subrequests` | `int64` |  |  |  |
| `spec.previewsBaseConfig.logpush` | `bool` |  |  |  |
| `spec.previewsBaseConfig.observability` | `CloudflareWorkerObservability` |  |  |  |
| `spec.previewsBaseConfig.observability.enabled` | `bool` |  |  |  |
| `spec.previewsBaseConfig.observability.headSamplingRate` | `double` |  |  |  |
| `spec.previewsBaseConfig.observability.logs` | `CloudflareWorkerObservabilityLogs` |  |  |  |
| `spec.previewsBaseConfig.observability.logs.enabled` | `bool` |  |  |  |
| `spec.previewsBaseConfig.observability.logs.invocationLogs` | `bool` |  |  |  |
| `spec.previewsBaseConfig.observability.logs.destinations` | `[]string` |  |  |  |
| `spec.previewsBaseConfig.observability.logs.headSamplingRate` | `double` |  |  |  |
| `spec.previewsBaseConfig.observability.logs.persist` | `bool` |  |  |  |
| `spec.previewsBaseConfig.observability.traces` | `CloudflareWorkerObservabilityTraces` |  |  |  |
| `spec.previewsBaseConfig.observability.traces.destinations` | `[]string` |  |  |  |
| `spec.previewsBaseConfig.observability.traces.enabled` | `bool` |  |  |  |
| `spec.previewsBaseConfig.observability.traces.headSamplingRate` | `double` |  |  |  |
| `spec.previewsBaseConfig.observability.traces.persist` | `bool` |  |  |  |
| `spec.previewsBaseConfig.observability.traces.propagationPolicy` | `string` |  |  |  |
| `spec.previewsBaseConfig.observability.agents` | `CloudflareWorkerObservabilityAgents` |  |  |  |
| `spec.previewsBaseConfig.observability.agents.enabled` | `bool` |  |  |  |
| `spec.previewsBaseConfig.observability.agents.headSamplingRate` | `double` |  |  |  |
| `spec.previewsBaseConfig.observability.agents.persist` | `bool` |  |  |  |
| `spec.previewsBaseConfig.observability.redactQueryString` | `bool` |  |  |  |
| `spec.previewsBaseConfig.observability.issues` | `CloudflareWorkerObservabilityIssues` |  |  |  |
| `spec.previewsBaseConfig.observability.issues.enabled` | `bool` |  |  |  |
| `spec.previewsBaseConfig.placement` | `CloudflareWorkerPlacement` |  |  |  |
| `spec.previewsBaseConfig.placement.mode` | `string` |  |  |  |
| `spec.previewsBaseConfig.placement.target` | `CloudflareWorkerPlacementTarget` |  |  |  |
| `spec.previewsBaseConfig.placement.target.region` | `string` |  |  |  |
| `spec.previewsBaseConfig.placement.target.hostname` | `string` |  |  |  |
| `spec.previewsBaseConfig.placement.target.host` | `string` |  |  |  |
| `spec.previewsBaseConfig.tailConsumers` | `[]CloudflareWorkerTailConsumer` |  |  |  |
| `spec.previewsBaseConfig.tailConsumers[].service` | `string \| valueFrom` | yes |  | CloudflareWorker (`status.outputs.script_name`) |
| `spec.containers` | `[]CloudflareWorkerContainer` |  |  |  |
| `spec.containers[].className` | `string` | yes |  |  |
| `spec.deployment` | `CloudflareWorkerDeployment` |  |  |  |
| `spec.deployment.versions` | `[]CloudflareWorkerDeploymentVersion` |  |  |  |
| `spec.deployment.versions[].current` | `bool` |  |  |  |
| `spec.deployment.versions[].versionId` | `string` |  |  |  |
| `spec.deployment.versions[].percentage` | `double` |  |  |  |
| `spec.deployment.strategy` | `string` |  | `percentage` |  |
| `spec.deployment.annotations` | `CloudflareWorkerDeploymentAnnotations` |  |  |  |
| `spec.deployment.annotations.workersMessage` | `string` |  |  |  |
| `spec.deployment.codeUpdateStrategy` | `CloudflareWorkerCodeUpdateStrategy` |  |  |  |
| `spec.deployment.codeUpdateStrategy.mode` | `string` | yes |  |  |
| `spec.deployment.codeUpdateStrategy.maxDelay` | `double` |  |  |  |
| `spec.deployment.force` | `bool` |  |  |  |

## Field Details

### spec.accountId

`string` · required

The Cloudflare account ID in which to create the worker.

- rule: {"required":true,"string":{"len":"32","pattern":"^[0-9a-fA-F]{32}$"}}

### spec.workerName

`string` · required

The Worker's name, visible in the Cloudflare dashboard and used as the
target of service bindings, routes and custom domains. A Worker already
named this in the account (deployed with wrangler, in the dashboard or by
another tool) is adopted by the first apply, which then writes this
manifest onto it. Changing the name creates a new Worker and deletes the
old one.

- rule: {"required":true,"string":{"minLen":"1","maxLen":"63"}}

### spec.compatibilityDate

`string`

Compatibility date (YYYY-MM-DD) pinning the Workers runtime behavior of
the version. Both engines default it to "2025-01-15" when unset: a fixed
date, so an unchanged Worker plans no change from one day to the next.
Set it to opt into newer runtime behavior. Changing it uploads a new
version.

- default: `2025-01-15`
- rule: {"string":{"pattern":"^([0-9]{4}-[0-9]{2}-[0-9]{2})?$"}}

### spec.content

`string`

Inline script source. Convenient for small or generated scripts.

### spec.r2Bundle

`CloudflareWorkerScriptBundle`

A pre-built script bundle stored in an R2 bucket (the CI build-artifact
flow). The module reads the object's bytes and uploads them as the
main module.

### spec.r2Bundle.bucket

`string | valueFrom` · required

The R2 bucket that holds the object: a literal bucket name, or a
reference to a CloudflareR2Bucket so a Worker composes against a bucket
Planton manages.

- references: CloudflareR2Bucket (`status.outputs.bucket_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareR2Bucket, name: <that resource's name>, fieldPath: status.outputs.bucket_name}}

### spec.r2Bundle.path

`string` · required

The object key (path) within the bucket.

- rule: {"required":true}

### spec.mainModule

`string`

The name the script is uploaded under, and the module Cloudflare runs
(the one that exports the fetch handler). Both engines default it to
"index.js" when a script source is set. An ES-module script imports the
modules in files by their names relative to it.

- default: `index.js`

### spec.compatibilityFlags

`[]string`

Runtime compatibility flags (e.g. "nodejs_compat"). See the Cloudflare
compatibility-flags docs for the set valid on a given
compatibility_date. Changing them uploads a new version.

- rule: {"repeated":{"unique":true}}

### spec.vars

`map<string, string>`

Plain-text variable bindings: non-secret configuration exposed to the Worker
as env vars. Map key is the JS binding name, value is the literal string.

### spec.secrets

`[]CloudflareWorkerSecretBinding`

Secret bindings: sensitive values exposed to the Worker as env vars. Provide
each as a managed-secret reference; resolved just-in-time at deploy. A
secret set outside the manifest (with `wrangler secret put` or in the
dashboard) is kept across an upload only when inherit_bindings names it.

### spec.secrets[].name

`string` · required

The JS binding (variable) name the Worker reads the secret through.

- rule: {"required":true}

### spec.secrets[].value

`string | valueFrom` · required · sensitive

The secret value. Provide a managed-secret reference; the platform resolves
it just-in-time at deploy and never stores plaintext.

- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: <Kind>, name: <that resource's name>, fieldPath: status.outputs.<output>}}

### spec.kvNamespaces

`[]CloudflareWorkerKvBinding`

KV namespace bindings. Each binds a CloudflareKvNamespace (by id or
reference) to a JS variable the Worker uses for edge key-value access.

### spec.kvNamespaces[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.kvNamespaces[].namespaceId

`string | valueFrom` · required

The KV namespace ID, or a reference to a CloudflareKvNamespace resource.

- references: CloudflareKvNamespace (`status.outputs.namespace_id`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareKvNamespace, name: <that resource's name>, fieldPath: status.outputs.namespace_id}}

### spec.r2Buckets

`[]CloudflareWorkerR2Binding`

R2 bucket bindings. Each binds a CloudflareR2Bucket (by name or reference)
for object storage access from the Worker.

### spec.r2Buckets[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.r2Buckets[].bucketName

`string | valueFrom` · required

The R2 bucket name, or a reference to a CloudflareR2Bucket resource.

- references: CloudflareR2Bucket (`status.outputs.bucket_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareR2Bucket, name: <that resource's name>, fieldPath: status.outputs.bucket_name}}

### spec.r2Buckets[].jurisdiction

`string`

Optional data-residency jurisdiction of the bucket. One of "eu",
"fedramp", "fedramp-high", or "us"; leave empty for a bucket in the
default jurisdiction. It must match the jurisdiction the bucket was
created in. (This binding vocabulary is the provider's own and
differs from the R2 BUCKET kind's jurisdiction set -- "default", "eu",
"fedramp", "us".)

- rule: jurisdiction must be one of "eu", "fedramp", "fedramp-high", "us"

### spec.d1Databases

`[]CloudflareWorkerD1Binding`

D1 database bindings. Each binds a CloudflareD1Database (by id or reference)
for serverless SQL access from the Worker.

### spec.d1Databases[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.d1Databases[].databaseId

`string | valueFrom` · required

The D1 database ID, or a reference to a CloudflareD1Database resource.

- references: CloudflareD1Database (`status.outputs.database_id`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareD1Database, name: <that resource's name>, fieldPath: status.outputs.database_id}}

### spec.hyperdriveConfigs

`[]CloudflareWorkerHyperdriveBinding`

Hyperdrive bindings. Each binds a CloudflareHyperdriveConfig (by id or
reference) for pooled, cached access to a regional SQL database.

### spec.hyperdriveConfigs[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.hyperdriveConfigs[].configId

`string | valueFrom` · required

The Hyperdrive config ID, or a reference to a CloudflareHyperdriveConfig resource.

- references: CloudflareHyperdriveConfig (`status.outputs.hyperdrive_id`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareHyperdriveConfig, name: <that resource's name>, fieldPath: status.outputs.hyperdrive_id}}

### spec.services

`[]CloudflareWorkerServiceBinding`

Service bindings: bind another Worker (by name or reference) for direct
worker-to-worker calls without going over the public internet.

### spec.services[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.services[].service

`string | valueFrom` · required

The target Worker's script name, or a reference to a CloudflareWorker resource.

- references: CloudflareWorker (`status.outputs.script_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareWorker, name: <that resource's name>, fieldPath: status.outputs.script_name}}

### spec.services[].environment

`string`

Optional environment of the target Worker to bind to.

### spec.services[].entrypoint

`string`

Optional named entrypoint (WorkerEntrypoint) to invoke on the target Worker.

### spec.queues

`[]CloudflareWorkerQueueBinding`

Queue producer bindings: let the Worker enqueue messages to a Cloudflare
Queue by name.

### spec.queues[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.queues[].queueName

`string | valueFrom` · required

The Cloudflare Queue name to produce to, or a reference to a CloudflareQueue resource.

- references: CloudflareQueue (`status.outputs.queue_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareQueue, name: <that resource's name>, fieldPath: status.outputs.queue_name}}

### spec.durableObjects

`[]CloudflareWorkerDurableObjectBinding`

Durable Object bindings: bind a Durable Object namespace (a class) for
strongly-consistent, stateful coordination.

### spec.durableObjects[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.durableObjects[].className

`string` · required

The Durable Object class name that implements the namespace.

- rule: {"required":true}

### spec.durableObjects[].scriptName

`string | valueFrom`

Script that defines the class, when it lives in a different Worker. Leave
empty when the class is defined in this Worker. Widened to a Worker FK so
a Durable Object defined in another Planton Worker composes as a graph edge.

- references: CloudflareWorker (`status.outputs.script_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareWorker, name: <that resource's name>, fieldPath: status.outputs.script_name}}

### spec.durableObjects[].environment

`string`

Optional environment of the defining script.

### spec.durableObjects[].namespaceId

`string`

Durable Object namespace identifier. Optional alternative to class_name
when binding an already-created namespace by id.

### spec.durableObjects[].dispatchNamespace

`string`

Dispatch namespace the Durable Object script belongs to (Workers for Platforms).

### spec.analyticsEngineDatasets

`[]CloudflareWorkerAnalyticsEngineBinding`

Analytics Engine bindings: bind a dataset the Worker writes analytics data points to.

### spec.analyticsEngineDatasets[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.analyticsEngineDatasets[].dataset

`string` · required

The Analytics Engine dataset the Worker writes data points to.

- rule: {"required":true}

### spec.vectorizeIndexes

`[]CloudflareWorkerVectorizeBinding`

Vectorize bindings: bind a vector-search index for AI/embedding workloads.

### spec.vectorizeIndexes[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.vectorizeIndexes[].indexName

`string` · required

The Vectorize index name.

- rule: {"required":true}

### spec.ai

`[]CloudflareWorkerAiBinding`

Workers AI bindings: bind the account's AI inference gateway. Each entry is
just the JS variable name the Worker calls models through.

### spec.ai[].name

`string` · required

The JS binding (variable) name the Worker calls AI models through.

- rule: {"required":true}

### spec.versionMetadata

`[]CloudflareWorkerVersionMetadataBinding`

Version-metadata bindings: expose the serving version's id and tag to the
Worker at runtime via the named binding.

### spec.versionMetadata[].name

`string` · required

The JS binding (variable) name exposing the version id/tag.

- rule: {"required":true}

### spec.workersDev

`CloudflareWorkerWorkersDev`

workers.dev exposure (<name>.<account subdomain>.workers.dev) and preview
URLs. Always written to the Worker: leaving it out turns both off.

### spec.workersDev.enabled

`bool`

Serve the Worker at <name>.<account subdomain>.workers.dev. The account
must have claimed its workers.dev subdomain (a one-time choice in the
dashboard under Workers & Pages).

### spec.workersDev.previewsEnabled

`bool`

Serve preview URLs on workers.dev: each version at
<version prefix>-<name>.<account subdomain>.workers.dev, and Previews
at their own prefixes.

### spec.customDomains

`[]CloudflareWorkerCustomDomain`

Custom domains that route directly to this Worker (a managed hostname with
automatic TLS), distinct from pattern-based routes.

- rule: a custom domain must route its hostname or its previews: enabled and previews_enabled cannot both be false

### spec.customDomains[].hostname

`string` · required

The fully qualified hostname to route to the Worker (e.g. "api.example.com").
Cloudflare provisions and manages TLS for it automatically.

- rule: {"required":true}

### spec.customDomains[].zoneId

`string | valueFrom`

The Cloudflare Zone ID hosting the hostname, or a reference to a
CloudflareDnsZone. Optional — Cloudflare can infer the zone from the hostname.

- references: CloudflareDnsZone (`status.outputs.zone_id`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareDnsZone, name: <that resource's name>, fieldPath: status.outputs.zone_id}}

### spec.customDomains[].enabled

`bool` · optional (explicit presence)

Whether requests to the hostname reach the Worker. Unset means
Cloudflare's default, true, and a value set in the dashboard is reset
to it on the next apply. False keeps the domain but routes only preview
subdomains, so previews_enabled must then be true. Changing the value
replaces the custom domain: the hostname is detached and attached
again.

### spec.customDomains[].previewsEnabled

`bool` · optional (explicit presence)

Whether preview URLs are served as subdomains of the hostname: with
hostname app.example.com, my-feature.app.example.com reaches the preview
with the slug my-feature, when one exists. Unset means Cloudflare's
default, false, and a value set in the dashboard is reset to it on the
next apply. Changing the value replaces the custom domain: the hostname
is detached and attached again.

### spec.routes

`[]CloudflareWorkerRoute`

Route patterns within a zone that map matching requests to this Worker.

### spec.routes[].zoneId

`string | valueFrom` · required

The Cloudflare Zone ID the route belongs to, or a reference to a CloudflareDnsZone.

- references: CloudflareDnsZone (`status.outputs.zone_id`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareDnsZone, name: <that resource's name>, fieldPath: status.outputs.zone_id}}

### spec.routes[].pattern

`string` · required

The route pattern (e.g. "api.example.com/webhooks/*").

- rule: {"required":true}

### spec.schedules

`[]string`

Cron schedules that invoke the Worker's scheduled handler. Each entry is a
cron expression (e.g. "0 * * * *").

### spec.observability

`CloudflareWorkerObservability`

Observability (Workers Logs and traces) of the Worker. A setting of the
Worker, not of a version: changing it uploads nothing.

### spec.observability.enabled

`bool`

Enable Workers Logs (structured logs visible in the dashboard / queryable).

### spec.observability.headSamplingRate

`double`

Fraction of requests sampled for logging, 0.0–1.0. Leave 0 for the default
(1.0 = sample all) when enabled.

- rule: head_sampling_rate must be between 0 and 1

### spec.observability.logs

`CloudflareWorkerObservabilityLogs`

Nested log export / persistence settings. Distinct from the top-level
enabled + head_sampling_rate pair — Cloudflare lets you turn logs on
independently of the overall observability switch. Left unset while
enabled is true, Workers Logs is on with invocation logs, as wrangler's
`[observability] enabled = true` means.

### spec.observability.logs.enabled

`bool`

### spec.observability.logs.invocationLogs

`bool`

### spec.observability.logs.destinations

`[]string`

### spec.observability.logs.headSamplingRate

`double`

- rule: head_sampling_rate must be between 0 and 1

### spec.observability.logs.persist

`bool` · optional (explicit presence)

Keep the logs in Cloudflare (Workers Logs). Unset means Cloudflare's
default, true; set false to stop persisting them, for example when they
are only exported to destinations.

### spec.observability.traces

`CloudflareWorkerObservabilityTraces`

Nested trace export / persistence settings.

### spec.observability.traces.destinations

`[]string`

### spec.observability.traces.enabled

`bool`

### spec.observability.traces.headSamplingRate

`double`

- rule: head_sampling_rate must be between 0 and 1

### spec.observability.traces.persist

`bool` · optional (explicit presence)

Keep the traces in Cloudflare. Unset means Cloudflare's default, true;
set false to stop persisting them, for example when they are only
exported to destinations.

### spec.observability.traces.propagationPolicy

`string`

How inbound traceparent/tracestate headers are handled: "authenticated"
(default) or "accept".
Requires the account's trace-propagation feature: without it Cloudflare
rejects the whole script upload with 403 code 100342 ("propagation_policy
requires the trace propagation feature to be enabled") -- measured live.
Leave unset unless the account carries the feature.

- rule: propagation_policy must be "authenticated" or "accept"

### spec.observability.agents

`CloudflareWorkerObservabilityAgents`

Agents observability: telemetry for the Agents SDK running in this
Worker.

### spec.observability.agents.enabled

`bool`

Turn Agents observability on or off.

### spec.observability.agents.headSamplingRate

`double`

Fraction of Agents activity sampled, 0.0–1.0. Leave 0 to use the
Worker's head_sampling_rate.

- rule: head_sampling_rate must be between 0 and 1

### spec.observability.agents.persist

`bool` · optional (explicit presence)

Keep Agents observability data in Cloudflare. Unset means Cloudflare's
default, true; set false to stop persisting it.

### spec.observability.redactQueryString

`bool`

Remove query strings from request URLs in logs and traces. Off by
default; the value is always sent, so a setting changed in the
dashboard is reset to the manifest's on the next apply.

### spec.observability.issues

`CloudflareWorkerObservabilityIssues`

Real-time Issues: errors grouped and tracked as they happen.

### spec.observability.issues.enabled

`bool` · optional (explicit presence)

Turn real-time Issues on (true) or off (false). Unset leaves it to
Cloudflare.

### spec.placement

`CloudflareWorkerPlacement`

Where the version runs: near the user (unset), near the backends it calls
(Smart Placement), or near one named backend. Changing it uploads a new
version.

- rule: placement mode "targeted" requires a target, and a target requires mode "targeted"

### spec.placement.mode

`string`

Placement mode. "smart" lets Cloudflare run the Worker near the backends it
calls (Smart Placement). "targeted" runs it near the one backend named in
target. Leave empty to keep the default (run near the user).

- rule: placement mode must be "smart" or "targeted"

### spec.placement.target

`CloudflareWorkerPlacementTarget`

The backend a targeted Worker runs near. Required when mode is "targeted",
and refused otherwise.

- rule: set exactly one of region, hostname, or host

### spec.placement.target.region

`string`

A cloud region written provider:region, such as "aws:us-east-1" or
"gcp:us-central1": the Worker runs in the Cloudflare location closest to
that region.

- rule: region must be written provider:region, such as aws:us-east-1

### spec.placement.target.hostname

`string`

An HTTP hostname the Worker calls, such as "api.example.com": the Worker
runs near where that hostname is served from.

### spec.placement.target.host

`string`

A TCP host the Worker connects to, written host:port, such as
"db.example.com:5432".

- rule: host must be written host:port, such as db.example.com:5432

### spec.limits

`CloudflareWorkerLimits`

Per-invocation resource limits of the version.

### spec.limits.cpuMs

`int64`

CPU time limit in milliseconds per invocation. Leave 0 for the plan default.

- rule: cpu_ms must be 0 (default) or positive

### spec.limits.subrequests

`int64`

Maximum number of subrequests the Worker may make per invocation. Leave 0
for the plan default.

- rule: subrequests must be 0 (default) or positive

### spec.logpush

`bool`

Enable Logpush for the Worker's logs (push to a configured Logpush job).

### spec.tailConsumers

`[]CloudflareWorkerTailConsumer`

Tail consumers: other Workers that receive this Worker's tail (trace)
events. Removing the last one leaves the Worker's live list as it is;
clear it in the dashboard.

### spec.tailConsumers[].service

`string | valueFrom` · required

The consuming Worker's name, or a reference to a CloudflareWorker, so
tail consumers compose as graph edges.

- references: CloudflareWorker (`status.outputs.script_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareWorker, name: <that resource's name>, fieldPath: status.outputs.script_name}}

### spec.assets

`CloudflareWorkerAssets`

Static assets served by this Worker (Cloudflare Workers Static Assets). Point
it at a built site folder (on the deploy machine, or in R2) to host a static
site or single-page app at the edge; combine it with a script source above to run a full-stack app whose
code handles dynamic routes while everything else is served as a static
asset. When assets are set without a script source, the Worker is a pure
static site. This is Cloudflare's converged successor to Pages for the
"build-and-upload" hosting model. Each version carries its own asset
manifest; Cloudflare uploads only the files it does not already hold.

- rule: set where the site's files come from: assets.directory (a folder on the deploy machine) or assets.r2 (a folder in an R2 bucket)

### spec.assets.directory

`string` · required

Filesystem path to the folder of built assets to upload, read on the
machine that runs the deploy: point it at your build output (e.g. "dist"
or "build") when you deploy from the checkout that built it. When the
build ran somewhere else (a CI job), upload its output to R2 and use `r2`.

- rule: {"string":{"minLen":"1"}}

### spec.assets.r2

`CloudflareWorkerAssetsR2Source`

A folder in an R2 bucket that holds the built site (the CI build-artifact
flow, the static-asset twin of r2_bundle). Planton reads the folder with
the same R2 credentials as r2_bundle (the Cloudflare connection's R2 key
pair, which needs Object Read on the bucket) and places its files on the
deploy machine before the IaC engine runs, so the engine uploads them
exactly as it would a local directory and plans stay stable: unchanged
files plan no change. A prefix that holds no objects stops the deploy
with an error naming the bucket and prefix.

### spec.assets.r2.bucket

`string | valueFrom` · required

The R2 bucket that holds the site's files, or a reference to a
CloudflareR2Bucket.

- references: CloudflareR2Bucket (`status.outputs.bucket_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareR2Bucket, name: <that resource's name>, fieldPath: status.outputs.bucket_name}}

### spec.assets.r2.prefix

`string` · required

The key prefix of the folder (e.g. "builds/web/3f2a9c1"). It is read as a
folder, with or without a trailing "/": every object under it is one of the
site's files, served at its key relative to the folder, so
"builds/web/3f2a9c1/index.html" becomes "/index.html" and
"builds/web/3f2a9c1/assets/app.js" becomes "/assets/app.js", while a
sibling such as "builds/web/3f2a9c1-old/" is never included. A prefix per
build keeps every deploy reproducible; the folder must still hold the files
whenever the Worker is deployed again (a lifecycle rule that expires old
builds makes a later redeploy of that build fail with the empty-prefix
error).

- rule: {"required":true}

### spec.assets.config

`CloudflareWorkerAssetsConfig`

Behavior for serving the assets (header injection, redirects, HTML routing,
SPA handling). Optional; sensible Cloudflare defaults apply when omitted.

- rule: set run_worker_first (apply to all paths) or run_worker_first_rules (per-path), not both

### spec.assets.config.htmlHandling

`string`

Trailing-slash and rewrite behavior for HTML requests. One of
"auto-trailing-slash", "force-trailing-slash", "drop-trailing-slash", or
"none". Empty uses Cloudflare's default.

- rule: html_handling must be one of "auto-trailing-slash", "force-trailing-slash", "drop-trailing-slash", "none"

### spec.assets.config.notFoundHandling

`string`

Response when a request matches no static asset and no Worker script handles
it. One of "none", "404-page" (serve /404.html), or "single-page-application"
(serve /index.html — the SPA fallback). Empty uses Cloudflare's default.

- rule: not_found_handling must be one of "none", "404-page", "single-page-application"

### spec.assets.config.headers

`string`

The contents of a `_headers` file: rules that attach custom headers to asset
responses. See Cloudflare's _headers syntax. Uploaded as the version's
`_headers` module (text/plain).

### spec.assets.config.redirects

`string`

The contents of a `_redirects` file: redirect/rewrite rules applied ahead of
asset serving. See Cloudflare's _redirects syntax. Uploaded as the
version's `_redirects` module (text/plain).

### spec.assets.config.runWorkerFirst

`bool`

Invoke the Worker script before attempting to serve any asset (applies to all
paths). Use this when the script must run on every request. Mutually
exclusive with run_worker_first_rules. When neither is set, Cloudflare serves
a matching asset first and falls back to the script.

### spec.assets.config.runWorkerFirstRules

`[]string`

Per-path control over whether the Worker runs before asset serving. Each
entry is a path rule; "/api/*" routes through the script, "!/api/docs/*"
(negative, higher precedence) excludes a subtree. Mutually exclusive with
run_worker_first.

### spec.assets.config.basePath

`string`

The public URL path prefix the site is served under, such as "/docs/".
Empty means "/", Cloudflare's default: the site is served from the root,
and a prefix set in the dashboard is reset to it on the next apply. A
Worker rolled out gradually must use the same prefix in every version it
serves, so deploy a change of prefix at 100% first.

- rule: base_path must start with "/", such as "/docs/"

### spec.assets.bindingName

`string`

When set, exposes the asset namespace to the Worker script as a binding of
this JS variable name (so code can call e.g. env.ASSETS.fetch(request)).
Leave empty for a pure static site that has no script. Only meaningful when
a script source is also provided.

### spec.migrations

`CloudflareWorkerMigrations`

Durable Object migrations carried by the uploaded version. Cloudflare
applies them when the version is deployed, and rejects a second
migration with the same tag, so this is a one-shot plan. A Worker that
migrates serves one version at a time (deployment.versions holds one
entry). Mutually exclusive with exports.

### spec.migrations.deletedClasses

`[]string`

### spec.migrations.newClasses

`[]string`

### spec.migrations.newSqliteClasses

`[]string`

### spec.migrations.newTag

`string`

### spec.migrations.oldTag

`string`

### spec.migrations.renamedClasses

`[]CloudflareWorkerRenamedClass`

### spec.migrations.renamedClasses[].from

`string`

### spec.migrations.renamedClasses[].to

`string`

### spec.migrations.transferredClasses

`[]CloudflareWorkerTransferredClass`

### spec.migrations.transferredClasses[].from

`string`

### spec.migrations.transferredClasses[].fromScript

`string | valueFrom`

Source Worker that currently owns the class. A CloudflareWorker FK so a
transfer composes as a graph edge.

- references: CloudflareWorker (`status.outputs.script_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareWorker, name: <that resource's name>, fieldPath: status.outputs.script_name}}

### spec.migrations.transferredClasses[].to

`string`

### spec.migrations.steps

`[]CloudflareWorkerMigrationStep`

### spec.migrations.steps[].deletedClasses

`[]string`

### spec.migrations.steps[].newClasses

`[]string`

### spec.migrations.steps[].newSqliteClasses

`[]string`

### spec.migrations.steps[].renamedClasses

`[]CloudflareWorkerRenamedClass`

### spec.migrations.steps[].renamedClasses[].from

`string`

### spec.migrations.steps[].renamedClasses[].to

`string`

### spec.migrations.steps[].transferredClasses

`[]CloudflareWorkerTransferredClass`

### spec.migrations.steps[].transferredClasses[].from

`string`

### spec.migrations.steps[].transferredClasses[].fromScript

`string | valueFrom`

Source Worker that currently owns the class. A CloudflareWorker FK so a
transfer composes as a graph edge.

- references: CloudflareWorker (`status.outputs.script_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareWorker, name: <that resource's name>, fieldPath: status.outputs.script_name}}

### spec.migrations.steps[].transferredClasses[].to

`string`

### spec.cacheOptions

`CloudflareWorkerCacheOptions`

Global cache settings of the version. When caching is on, Cloudflare
provisions a cloudflare.app zone for the Worker; an entry in exports can
override it for one entrypoint.

### spec.cacheOptions.enabled

`bool`

Turn caching on for the Worker's responses.

### spec.cacheOptions.crossVersionCache

`bool`

Share cached responses across versions instead of keeping a cache per
version.

### spec.exports

`map<string, CloudflareWorkerExport>`

Declarative exports of the version: named Worker entrypoints and the
Durable Object classes the Worker implements, with each class's storage
and lifecycle. Map key is the export (class or entrypoint) name.
Mutually exclusive with migrations.

- rule: renamed_to is set exactly when state is "renamed"
- rule: transferred_to is set exactly when state is "transferred"
- rule: transfer_from is set exactly when state is "expecting-transfer"

### spec.exports.*.type

`string` · required

What the export is: "worker" (a named Worker entrypoint) or
"durable-object" (a Durable Object class).

- rule: {"required":true}

### spec.exports.*.cache

`CloudflareWorkerExportCache`

For a "worker" entrypoint: overrides cache_options.enabled for this
entrypoint only.

### spec.exports.*.cache.enabled

`bool`

Cache this entrypoint's responses.

### spec.exports.*.container

`string`

For a live or expecting-transfer Durable Object class: the name of the
container (one of containers) that backs it, which makes the namespace
container-enabled.

### spec.exports.*.renamedTo

`string`

For state "renamed": the class this one is renamed to, which must be a
live ("created") entry of the same map.

### spec.exports.*.state

`string`

The export's lifecycle: "created" (live; the default), "deleted" (deletes
the class's namespace), "renamed", "transferred" (moves the namespace to
another Worker), or "expecting-transfer" (the receiving side of a
transfer). Empty means "created".

- rule: state must be one of "created", "deleted", "renamed", "transferred", "expecting-transfer"

### spec.exports.*.storage

`string`

For a Durable Object class: its storage backend, "sqlite" (the backend
for every new namespace) or "legacy-kv" (only for a namespace that
already exists as KV-backed).

- rule: storage must be "sqlite" or "legacy-kv"

### spec.exports.*.transferFrom

`string`

For state "expecting-transfer": the Worker the namespace is received
from, in the same account.

### spec.exports.*.transferredTo

`string`

For state "transferred": the Worker the namespace moves to, in the same
account.

### spec.packageDependencies

`[]CloudflareWorkerPackageDependency`

npm packages installed and used when this version was built, recorded on
the version.

### spec.packageDependencies[].name

`string` · required

- rule: {"required":true}

### spec.packageDependencies[].installedVersion

`string` · required

- rule: {"required":true}

### spec.packageDependencies[].packageJsonVersion

`string` · required

- rule: {"required":true}

### spec.annotations

`CloudflareWorkerAnnotations`

Annotations of the version this apply uploads: a message (for example
the commit that built it) and a tag (for example the build that made
it). Cloudflare shows both beside the version in its dashboard and
wrangler. Changing either uploads a new version.

### spec.annotations.workersMessage

`string`

A human-readable note on the version, for example the commit that
built it.

### spec.annotations.workersTag

`string`

A short tag for the version, for example the build that made it, at
most 100 bytes.

- rule: {"string":{"maxBytes":"100"}}

### spec.contentType

`string`

Content type of the main module. Empty is
"application/javascript+module", an ES-module script. Set
"application/javascript" (or "text/javascript") for a service-worker
syntax script, the syntax data_blobs, text_blobs and wasm_modules
bindings need, and "text/x-python" for a Python Worker.

- rule: content_type must be one of the five Cloudflare Worker MIME types

### spec.mtlsCertificates

`[]CloudflareWorkerMtlsCertificateBinding`

mTLS certificate bindings. certificate_id is a literal — Planton has no
Cloudflare mTLS kind yet.

### spec.mtlsCertificates[].name

`string` · required

- rule: {"required":true}

### spec.mtlsCertificates[].certificateId

`string` · required

Literal certificate id — Planton has no mTLS kind yet.

- rule: {"required":true}

### spec.dispatchNamespaces

`[]CloudflareWorkerDispatchNamespaceBinding`

Dispatch-namespace bindings (Workers for Platforms). The outbound worker
service is a CloudflareWorker FK when set.

### spec.dispatchNamespaces[].name

`string` · required

- rule: {"required":true}

### spec.dispatchNamespaces[].namespace

`string` · required

- rule: {"required":true}

### spec.dispatchNamespaces[].outbound

`CloudflareWorkerDispatchOutbound`

### spec.dispatchNamespaces[].outbound.params

`[]string`

Names of the parameters the dispatch namespace passes to the outbound
Worker. The modules send each as the provider's {name} object.

### spec.dispatchNamespaces[].outbound.worker

`CloudflareWorkerDispatchOutboundWorker`

### spec.dispatchNamespaces[].outbound.worker.service

`string | valueFrom`

Outbound Worker name, or a reference to a CloudflareWorker.

- references: CloudflareWorker (`status.outputs.script_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareWorker, name: <that resource's name>, fieldPath: status.outputs.script_name}}

### spec.dispatchNamespaces[].outbound.worker.environment

`string`

### spec.dispatchNamespaces[].outbound.worker.entrypoint

`string`

Named entrypoint (a WorkerEntrypoint class) to invoke on the outbound
Worker. Empty invokes its default export.

### spec.rateLimits

`[]CloudflareWorkerRateLimitBinding`

Rate-limit bindings (the Workers rate-limiting API).

### spec.rateLimits[].name

`string` · required

- rule: {"required":true}

### spec.rateLimits[].namespace

`string` · required

Rate-limit namespace id (a Cloudflare-side identifier, not a Planton kind).

- rule: {"required":true}

### spec.rateLimits[].simple

`CloudflareWorkerRateLimitSimple` · required

- rule: {"required":true}

### spec.rateLimits[].simple.limit

`double` · required

- rule: {"required":true}

### spec.rateLimits[].simple.period

`int64` · required

- rule: {"required":true}

### spec.rateLimits[].simple.mitigationTimeout

`int64`

### spec.sendEmail

`[]CloudflareWorkerSendEmailBinding`

send_email bindings: let the Worker send email through Email Routing.

### spec.sendEmail[].name

`string` · required

- rule: {"required":true}

### spec.sendEmail[].destinationAddress

`string`

### spec.sendEmail[].allowedDestinationAddresses

`[]string`

### spec.sendEmail[].allowedSenderAddresses

`[]string`

### spec.secretsStoreSecrets

`[]CloudflareWorkerSecretsStoreBinding`

Secrets Store bindings. store_id and secret_name are literals — Planton
has no Secrets Store kind yet.

### spec.secretsStoreSecrets[].name

`string` · required

- rule: {"required":true}

### spec.secretsStoreSecrets[].storeId

`string` · required

- rule: {"required":true}

### spec.secretsStoreSecrets[].secretName

`string` · required

- rule: {"required":true}

### spec.secretKeys

`[]CloudflareWorkerSecretKeyBinding`

SubtleCrypto secret-key bindings. Material fields are sensitive; the
wrapper list is exempt like `secrets`.

### spec.secretKeys[].name

`string` · required

- rule: {"required":true}

### spec.secretKeys[].algorithm

`string` · required

- rule: {"required":true}

### spec.secretKeys[].format

`string` · required

- rule: format must be one of "raw", "pkcs8", "spki", "jwk"
- rule: {"required":true}

### spec.secretKeys[].usages

`[]string`

### spec.secretKeys[].keyBase64

`string` · sensitive

### spec.secretKeys[].keyJwk

`string` · sensitive

### spec.workflows

`[]CloudflareWorkerWorkflowBinding`

Workflow bindings. workflow_name is a literal — Planton has no Workflows kind yet.

### spec.workflows[].name

`string` · required

- rule: {"required":true}

### spec.workflows[].workflowName

`string` · required

- rule: {"required":true}

### spec.workflows[].className

`string`

The Workflow's class name. Set it only when this Worker defines the
Workflow.

### spec.workflows[].scriptName

`string | valueFrom`

The Worker that defines the Workflow, or a reference to a
CloudflareWorker. Unset means this Worker.

- references: CloudflareWorker (`status.outputs.script_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareWorker, name: <that resource's name>, fieldPath: status.outputs.script_name}}

### spec.pipelines

`[]CloudflareWorkerPipelineBinding`

Pipeline bindings. pipeline is a literal — Planton has no Pipelines kind yet.

### spec.pipelines[].name

`string` · required

- rule: {"required":true}

### spec.pipelines[].pipeline

`string` · required

- rule: {"required":true}

### spec.jsonBindings

`[]CloudflareWorkerJsonBinding`

JSON bindings: structured config exposed to the Worker as a parsed object.

### spec.jsonBindings[].name

`string` · required

- rule: {"required":true}

### spec.jsonBindings[].json

`string` · required

- rule: {"required":true}

### spec.inheritBindings

`[]CloudflareWorkerInheritBinding`

Bindings the uploaded version keeps from an earlier version, by name.
Cloudflare's versioned upload keeps only the bindings it names, so a
secret set outside the manifest (with `wrangler secret put` or in the
dashboard) survives an upload only when it is listed here. Each entry
may rename the binding (old_name) and name the version to take it from
(version_id; the most recently uploaded version when unset).

### spec.inheritBindings[].name

`string` · required

The binding's name on the uploaded version.

- rule: {"required":true}

### spec.inheritBindings[].oldName

`string`

The binding's name on the earlier version, when it is renamed. Unset
keeps the name.

### spec.inheritBindings[].versionId

`string`

The version to take the binding from: a version id (a UUID), or
"latest", the most recently uploaded version, which may not be the one
serving. Unset means "latest".

- rule: version_id must be a version id (a UUID) or "latest"

### spec.dataBlobs

`[]CloudflareWorkerBlobBinding`

data_blob bindings (service-worker syntax): binary data exposed as an
ArrayBuffer. `part` names the module in `files` that holds it.

### spec.dataBlobs[].name

`string` · required

- rule: {"required":true}

### spec.dataBlobs[].part

`string` · required

- rule: {"required":true}

### spec.textBlobs

`[]CloudflareWorkerBlobBinding`

text_blob bindings (service-worker syntax): text exposed as a string.
`part` names the module in `files` that holds it.

### spec.textBlobs[].name

`string` · required

- rule: {"required":true}

### spec.textBlobs[].part

`string` · required

- rule: {"required":true}

### spec.browsers

`[]CloudflareWorkerNamedBinding`

Browser Rendering bindings. Each entry is just the JS variable name.

### spec.browsers[].name

`string` · required

- rule: {"required":true}

### spec.aiSearch

`[]CloudflareWorkerAiSearchBinding`

AI Search instance bindings. instance_name is a literal — Planton has no
AI Search kind yet.

### spec.aiSearch[].name

`string` · required

- rule: {"required":true}

### spec.aiSearch[].instanceName

`string` · required

- rule: {"required":true}

### spec.aiSearch[].namespace

`string`

Namespace the instance belongs to. Cloudflare defaults this to "default".

### spec.aiSearchNamespaces

`[]CloudflareWorkerAiSearchNamespaceBinding`

AI Search namespace bindings.

### spec.aiSearchNamespaces[].name

`string` · required

- rule: {"required":true}

### spec.aiSearchNamespaces[].namespace

`string` · required

- rule: {"required":true}

### spec.images

`[]CloudflareWorkerNamedBinding`

Images bindings. Each entry is just the JS variable name.

### spec.images[].name

`string` · required

- rule: {"required":true}

### spec.media

`[]CloudflareWorkerNamedBinding`

Media bindings. Each entry is just the JS variable name.

### spec.media[].name

`string` · required

- rule: {"required":true}

### spec.wasmModules

`[]CloudflareWorkerBlobBinding`

wasm_module bindings (service-worker syntax): a compiled WebAssembly
module. `part` names the module in `files` that holds it.

### spec.wasmModules[].name

`string` · required

- rule: {"required":true}

### spec.wasmModules[].part

`string` · required

- rule: {"required":true}

### spec.vpcServices

`[]CloudflareWorkerVpcServiceBinding`

VPC service bindings. service_id is a literal — Planton has no VPC-service kind yet.

### spec.vpcServices[].name

`string` · required

- rule: {"required":true}

### spec.vpcServices[].serviceId

`string` · required

- rule: {"required":true}

### spec.vpcNetworks

`[]CloudflareWorkerVpcNetworkBinding`

VPC network bindings. network_id is a literal ("cf1:network" or
"cf1:vnet:<UUID>"); tunnel_id is a CloudflareZeroTrustTunnel FK. The two
are mutually exclusive.

- rule: set network_id or tunnel_id, not both
- rule: identity needs network_id "cf1:network" and no tunnel_id

### spec.vpcNetworks[].name

`string` · required

- rule: {"required":true}

### spec.vpcNetworks[].networkId

`string`

Literal network id: "cf1:network" selects the account's default virtual
network at runtime, and "cf1:vnet:<UUID>" an explicit virtual network in
the Worker's account.

### spec.vpcNetworks[].tunnelId

`string | valueFrom`

Cloudflare Tunnel to bind, or a reference to a CloudflareZeroTrustTunnel.

- references: CloudflareZeroTrustTunnel (`status.outputs.tunnel_id`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareZeroTrustTunnel, name: <that resource's name>, fieldPath: status.outputs.tunnel_id}}

### spec.vpcNetworks[].identity

`string`

Turn on Gateway identity for the binding: "runtime-email-alpha".
Needs network_id "cf1:network" and no tunnel_id.

- rule: identity must be "runtime-email-alpha"

### spec.workerLoaders

`[]CloudflareWorkerNamedBinding`

Worker Loader bindings: let the Worker load and run other Worker code
at runtime (dynamic Workers). Each entry is just the JS variable name.

### spec.workerLoaders[].name

`string` · required

- rule: {"required":true}

### spec.messaging

`[]CloudflareWorkerMessagingBinding`

Messaging bindings: bind a Messaging namespace by name.

### spec.messaging[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.messaging[].namespace

`string` · required

The Messaging namespace to bind. A literal: Planton has no Messaging
kind yet.

- rule: {"required":true}

### spec.artifacts

`[]CloudflareWorkerArtifactsBinding`

Artifacts bindings: bind an Artifacts namespace in the Worker's account
by name. The namespace does not need to exist before it is bound.

### spec.artifacts[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.artifacts[].namespace

`string` · required

The Artifacts namespace: 2 to 63 characters, starting with a letter or
digit, made of letters, digits, dots, underscores and hyphens, and not
ending with a hyphen. It does not need to exist before it is bound.

- rule: namespace must be 2 to 63 characters: letters, digits, dots, underscores and hyphens, starting with a letter or digit and not ending with a hyphen
- rule: {"required":true}

### spec.k2

`[]CloudflareWorkerK2Binding`

K2 bindings: bind a K2 stream owned by the Worker's account by its id.

### spec.k2[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.k2[].stream

`string` · required

The id of a K2 stream owned by the Worker's account. A literal: Planton
has no K2 kind yet.

- rule: {"required":true}

### spec.flagship

`[]CloudflareWorkerFlagshipBinding`

Flagship bindings: bind a Flagship app for feature-flag evaluation by
its app id.

### spec.flagship[].name

`string` · required

The JS binding (variable) name.

- rule: {"required":true}

### spec.flagship[].appId

`string` · required

The id of the Flagship app the Worker evaluates flags against. A
literal: Planton has no Flagship kind yet.

- rule: {"required":true}

### spec.force

`bool` · optional (explicit presence)

Delete the Worker even when other Workers still reference it. Without
it, Cloudflare refuses to delete a Worker that another Worker's service
binding or Durable Object binding still points at. With it, those
bindings may be left broken, and the Durable Object namespaces this
Worker implements are deleted even when other Workers reference them.
It is fixed when the apply creates the Worker and takes effect at
destroy: a later edit does nothing, because Cloudflare never stores it and
its provider cannot apply a change to it alone. A Worker the apply adopted
(one that already existed under this name) keeps it unset. To delete a
Worker that others still reference without it, remove their bindings
first. Omit to keep Cloudflare's refusal. (deployment.force is a
different setting: it lets a deployment through.)

### spec.files

`map<string, CloudflareWorkerFile>`

Extra modules uploaded with the script: ES modules it imports, Wasm
modules, text and binary data. The map key is the module name, which a
module import or a data_blobs, text_blobs or wasm_modules binding's
`part` refers to; it cannot be the main module's name. Each module's
content comes inline (base64) or from an R2 object, read with the same
R2 key pair as r2_bundle. The bytes are uploaded exactly as given, so
binary modules such as Wasm survive. Changing a module uploads a new
version.

- rule: {"map":{"keys":{"string":{"minLen":"1","pattern":"^[^\\r\\n]+$"}}}}
- rule: set where the module's bytes come from: content_base64 (inline) or r2 (an object in an R2 bucket)

### spec.files.*.contentType

`string` · required

The module's content type, which tells Cloudflare what the module is,
for example "application/javascript+module" (an ES module),
"application/wasm" (a WebAssembly module), "text/plain" (text),
"application/octet-stream" (binary data) or "application/source-map"
(a source map). Cloudflare echoes it back when it reads the version, so
write it the way Cloudflare does to keep plans clean after an import.

- rule: {"string":{"minLen":"1"}}

### spec.files.*.contentBase64

`string`

The module's bytes, base64-encoded (standard alphabet, with padding).
Fits small modules written into the manifest.

- rule: content_base64 must be standard base64 (A-Z, a-z, 0-9, +, /, with = padding)

### spec.files.*.r2

`CloudflareWorkerScriptBundle`

An object in an R2 bucket that holds the module's bytes, typically one a
CI build uploaded beside r2_bundle.

### spec.files.*.r2.bucket

`string | valueFrom` · required

The R2 bucket that holds the object: a literal bucket name, or a
reference to a CloudflareR2Bucket so a Worker composes against a bucket
Planton manages.

- references: CloudflareR2Bucket (`status.outputs.bucket_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareR2Bucket, name: <that resource's name>, fieldPath: status.outputs.bucket_name}}

### spec.files.*.r2.path

`string` · required

The object key (path) within the bucket.

- rule: {"required":true}

### spec.tags

`[]string`

Tags on the Worker, for finding and grouping Workers in the dashboard
and the API.

- rule: {"repeated":{"unique":true}}

### spec.previewsBaseConfig

`CloudflareWorkerPreviewsBaseConfig`

The settings new Previews of this Worker start from: Previews are the
preview deployments Cloudflare makes for a branch or pull request.
Changing them changes only Previews created afterwards.

### spec.previewsBaseConfig.cacheOptions

`CloudflareWorkerCacheOptions`

Cache settings new Previews start with.

### spec.previewsBaseConfig.cacheOptions.enabled

`bool`

Turn caching on for the Worker's responses.

### spec.previewsBaseConfig.cacheOptions.crossVersionCache

`bool`

Share cached responses across versions instead of keeping a cache per
version.

### spec.previewsBaseConfig.env

`map<string, CloudflareWorkerPreviewsBaseConfigEnv>`

Bindings new Previews start with, keyed by the JS binding name. Each
names the binding's type, for example "kv_namespace" or "secret_text".

### spec.previewsBaseConfig.env.*.type

`string` · required

The binding's type, in Cloudflare's binding vocabulary (for example
"kv_namespace", "d1", "secret_text" or "plain_text").

- rule: {"required":true}

### spec.previewsBaseConfig.limits

`CloudflareWorkerLimits`

Per-invocation limits new Previews start with.

### spec.previewsBaseConfig.limits.cpuMs

`int64`

CPU time limit in milliseconds per invocation. Leave 0 for the plan default.

- rule: cpu_ms must be 0 (default) or positive

### spec.previewsBaseConfig.limits.subrequests

`int64`

Maximum number of subrequests the Worker may make per invocation. Leave 0
for the plan default.

- rule: subrequests must be 0 (default) or positive

### spec.previewsBaseConfig.logpush

`bool` · optional (explicit presence)

Whether new Previews push their logs through Logpush. Unset keeps
Cloudflare's value.

### spec.previewsBaseConfig.observability

`CloudflareWorkerObservability`

Observability settings new Previews start with.

### spec.previewsBaseConfig.observability.enabled

`bool`

Enable Workers Logs (structured logs visible in the dashboard / queryable).

### spec.previewsBaseConfig.observability.headSamplingRate

`double`

Fraction of requests sampled for logging, 0.0–1.0. Leave 0 for the default
(1.0 = sample all) when enabled.

- rule: head_sampling_rate must be between 0 and 1

### spec.previewsBaseConfig.observability.logs

`CloudflareWorkerObservabilityLogs`

Nested log export / persistence settings. Distinct from the top-level
enabled + head_sampling_rate pair — Cloudflare lets you turn logs on
independently of the overall observability switch. Left unset while
enabled is true, Workers Logs is on with invocation logs, as wrangler's
`[observability] enabled = true` means.

### spec.previewsBaseConfig.observability.logs.enabled

`bool`

### spec.previewsBaseConfig.observability.logs.invocationLogs

`bool`

### spec.previewsBaseConfig.observability.logs.destinations

`[]string`

### spec.previewsBaseConfig.observability.logs.headSamplingRate

`double`

- rule: head_sampling_rate must be between 0 and 1

### spec.previewsBaseConfig.observability.logs.persist

`bool` · optional (explicit presence)

Keep the logs in Cloudflare (Workers Logs). Unset means Cloudflare's
default, true; set false to stop persisting them, for example when they
are only exported to destinations.

### spec.previewsBaseConfig.observability.traces

`CloudflareWorkerObservabilityTraces`

Nested trace export / persistence settings.

### spec.previewsBaseConfig.observability.traces.destinations

`[]string`

### spec.previewsBaseConfig.observability.traces.enabled

`bool`

### spec.previewsBaseConfig.observability.traces.headSamplingRate

`double`

- rule: head_sampling_rate must be between 0 and 1

### spec.previewsBaseConfig.observability.traces.persist

`bool` · optional (explicit presence)

Keep the traces in Cloudflare. Unset means Cloudflare's default, true;
set false to stop persisting them, for example when they are only
exported to destinations.

### spec.previewsBaseConfig.observability.traces.propagationPolicy

`string`

How inbound traceparent/tracestate headers are handled: "authenticated"
(default) or "accept".
Requires the account's trace-propagation feature: without it Cloudflare
rejects the whole script upload with 403 code 100342 ("propagation_policy
requires the trace propagation feature to be enabled") -- measured live.
Leave unset unless the account carries the feature.

- rule: propagation_policy must be "authenticated" or "accept"

### spec.previewsBaseConfig.observability.agents

`CloudflareWorkerObservabilityAgents`

Agents observability: telemetry for the Agents SDK running in this
Worker.

### spec.previewsBaseConfig.observability.agents.enabled

`bool`

Turn Agents observability on or off.

### spec.previewsBaseConfig.observability.agents.headSamplingRate

`double`

Fraction of Agents activity sampled, 0.0–1.0. Leave 0 to use the
Worker's head_sampling_rate.

- rule: head_sampling_rate must be between 0 and 1

### spec.previewsBaseConfig.observability.agents.persist

`bool` · optional (explicit presence)

Keep Agents observability data in Cloudflare. Unset means Cloudflare's
default, true; set false to stop persisting it.

### spec.previewsBaseConfig.observability.redactQueryString

`bool`

Remove query strings from request URLs in logs and traces. Off by
default; the value is always sent, so a setting changed in the
dashboard is reset to the manifest's on the next apply.

### spec.previewsBaseConfig.observability.issues

`CloudflareWorkerObservabilityIssues`

Real-time Issues: errors grouped and tracked as they happen.

### spec.previewsBaseConfig.observability.issues.enabled

`bool` · optional (explicit presence)

Turn real-time Issues on (true) or off (false). Unset leaves it to
Cloudflare.

### spec.previewsBaseConfig.placement

`CloudflareWorkerPlacement`

Placement new Previews start with.

- rule: placement mode "targeted" requires a target, and a target requires mode "targeted"

### spec.previewsBaseConfig.placement.mode

`string`

Placement mode. "smart" lets Cloudflare run the Worker near the backends it
calls (Smart Placement). "targeted" runs it near the one backend named in
target. Leave empty to keep the default (run near the user).

- rule: placement mode must be "smart" or "targeted"

### spec.previewsBaseConfig.placement.target

`CloudflareWorkerPlacementTarget`

The backend a targeted Worker runs near. Required when mode is "targeted",
and refused otherwise.

- rule: set exactly one of region, hostname, or host

### spec.previewsBaseConfig.placement.target.region

`string`

A cloud region written provider:region, such as "aws:us-east-1" or
"gcp:us-central1": the Worker runs in the Cloudflare location closest to
that region.

- rule: region must be written provider:region, such as aws:us-east-1

### spec.previewsBaseConfig.placement.target.hostname

`string`

An HTTP hostname the Worker calls, such as "api.example.com": the Worker
runs near where that hostname is served from.

### spec.previewsBaseConfig.placement.target.host

`string`

A TCP host the Worker connects to, written host:port, such as
"db.example.com:5432".

- rule: host must be written host:port, such as db.example.com:5432

### spec.previewsBaseConfig.tailConsumers

`[]CloudflareWorkerTailConsumer`

Workers that consume the tail events of new Previews.

### spec.previewsBaseConfig.tailConsumers[].service

`string | valueFrom` · required

The consuming Worker's name, or a reference to a CloudflareWorker, so
tail consumers compose as graph edges.

- references: CloudflareWorker (`status.outputs.script_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: CloudflareWorker, name: <that resource's name>, fieldPath: status.outputs.script_name}}

### spec.containers

`[]CloudflareWorkerContainer`

Containers attached to Durable Object classes this Worker implements.
Each names the class whose instances get a container; the container
image and its settings are managed with wrangler.

### spec.containers[].className

`string` · required

The Durable Object class, implemented by this Worker, whose instances
get the container.

- rule: {"required":true}

### spec.deployment

`CloudflareWorkerDeployment`

Which versions serve and what share of requests each takes. Unset
means the version this apply uploads serves all requests
([{current: true, percentage: 100}]). A canary sends a share to the
new version: [{version_id: "<serving version>", percentage: 90},
{current: true, percentage: 10}]. A rollback serves an earlier version
again, with no upload: [{version_id: "<earlier version>", percentage:
100}]. Cloudflare keeps the 100 newest versions, older ones for 30
days, and every version a deployment serves.

- rule: the percentages of deployment.versions must add up to 100
- rule: at most one entry of deployment.versions can be current: there is one version this apply uploads
- rule: the two entries of deployment.versions must name different versions

### spec.deployment.versions

`[]CloudflareWorkerDeploymentVersion`

The versions that serve, one or two (a gradual deployment splits
requests between two). Empty means the uploaded version at 100.

- rule: {"repeated":{"maxItems":"2"}}

### spec.deployment.versions[].current

`bool`

The version this apply uploads (the manifest's own code and
bindings). Set it to true; leave it out to name a version_id.

- rule: {"bool":{"const":true}}

### spec.deployment.versions[].versionId

`string`

An earlier version of this Worker, by its Cloudflare version id (a
UUID): the status.outputs.version_id of an earlier apply, or a row of
`wrangler versions list`.

- rule: {"string":{"uuid":true}}

### spec.deployment.versions[].percentage

`double`

The share of requests the version serves, 0 to 100.

- rule: {"double":{"lte":100,"gte":0}}

### spec.deployment.strategy

`string` · optional (explicit presence)

How requests are split between the versions. "percentage", Cloudflare's
only strategy, sends each version its share of requests.

- default: `percentage`
- rule: strategy must be "percentage", Cloudflare's only deployment strategy

### spec.deployment.annotations

`CloudflareWorkerDeploymentAnnotations`

The deployment's own annotation, shown beside it in the dashboard and
in `wrangler deployments list`.

### spec.deployment.annotations.workersMessage

`string`

A human-readable note on the deployment, for example why traffic moved.

### spec.deployment.codeUpdateStrategy

`CloudflareWorkerCodeUpdateStrategy`

When the Durable Objects this Worker implements pick up the deployed
code. Omit to keep Cloudflare's default strategy. It is set when a
deployment is created and Cloudflare never reports it back, so changing it
alone deploys nothing: it takes effect with the next deployment (new code,
or a changed split).

### spec.deployment.codeUpdateStrategy.mode

`string` · required

"immediate" applies a Durable Object code update right away.
"deferred" defers it, for at most max_delay seconds, after which the
update is forced.

- rule: mode must be "immediate" or "deferred"
- rule: {"required":true}

### spec.deployment.codeUpdateStrategy.maxDelay

`double` · optional (explicit presence)

The longest a deferred update waits before it is forced, in seconds,
0 to 86400 (fractions allowed). Unset keeps Cloudflare's default
maximum delay.

- rule: {"double":{"lte":86400,"gte":0}}

### spec.deployment.force

`bool` · optional (explicit presence)

Create the deployment even when Cloudflare would block it, as when
rolling back to a version older than a secret change. It applies to the
deployment an apply creates (the next change of versions or code);
changing only force creates nothing. (spec.force is a different
setting: it lets the Worker be deleted.)

## Validation Rules

- `spec.code_or_assets_required`: provide a script source (content or r2_bundle) and/or static assets (assets)
- `spec.files_main_module_reserved`: files cannot hold a module with the main module's name (main_module, or index.js when it is unset): the script itself is uploaded under that name
- `spec.files_headers_reserved`: files cannot hold a module named _headers while assets.config.headers is set: the headers rules are uploaded as that module
- `spec.files_redirects_reserved`: files cannot hold a module named _redirects while assets.config.redirects is set: the redirect rules are uploaded as that module
- `spec.data_blobs_part_uploaded`: every data_blobs[].part must name a module in files, which uploads it with the version
- `spec.text_blobs_part_uploaded`: every text_blobs[].part must name a module in files, which uploads it with the version
- `spec.wasm_modules_part_uploaded`: every wasm_modules[].part must name a module in files, which uploads it with the version
- `spec.exports_xor_migrations`: set exports or migrations, not both: Cloudflare takes one way of declaring Durable Object classes per upload
- `spec.deployment_split_with_migrations`: a Worker with Durable Object migrations deploys one version at a time: Cloudflare runs one version of each Durable Object, so give deployment.versions a single entry at 100

## Outputs

Reference an output from another manifest as `valueFrom: {kind: CloudflareWorker, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.script_name` | `string` | The Worker's name: the target a service binding, route or custom domain references. |
| `status.outputs.custom_domain_hostnames` | `[]string` | The custom-domain hostnames attached to this Worker. |
| `status.outputs.route_patterns` | `[]string` | The route patterns mapped to this Worker. |
| `status.outputs.custom_domain_ids` | `map<string, string>` | Cloudflare-assigned custom-domain ids, keyed by hostname (the for_each key). Needed so import can address cloudflare_workers_custom_domain as {account_id}/{domain_id}. |
| `status.outputs.route_ids` | `map<string, string>` | Cloudflare-assigned route ids, keyed by the same index key the module uses for for_each (the list index as a string). Needed so import can address cloudflare_workers_route as {zone_id}/{route_id}. |
| `status.outputs.route_zone_ids` | `map<string, string>` | Zone id of each route, keyed the same way as route_ids. Import needs both halves of {zone_id}/{route_id}. |
| `status.outputs.workers_dev_url` | `string` | The Worker's public address on Cloudflare's workers.dev domain, https://<script_name>.<account subdomain>.workers.dev (for example "https://api.acme.workers.dev"), as Cloudflare reports it for this Worker. Set only when spec.workers_dev.enabled is true, and empty otherwise; also empty when the account has not yet claimed its workers.dev subdomain (a one-time choice in the Cloudflare dashboard under Workers & Pages). Use it to reach or smoke-test a Worker that has no custom domain or route. |
| `status.outputs.account_id` | `string` | The Cloudflare account the Worker lives in, for reading the Worker's versions, deployments and analytics through Cloudflare's API. |
| `status.outputs.worker_id` | `string` | The Worker's immutable Cloudflare id. Unlike its name, it changes when a Worker is deleted and created again under the same name, so it tells the Worker this apply made from a look-alike. |
| `status.outputs.version_id` | `string` | The id of the version this apply uploaded (a UUID): the version a later deployment names to serve it again, as in a canary or a rollback. |
| `status.outputs.version_number` | `int64` | The uploaded version's number, counting up from 1 per Worker, as the dashboard and wrangler show it. |
| `status.outputs.deployment_id` | `string` | The id of the deployment this apply made: the latest deployment Planton declared. |
| `status.outputs.deployment_versions` | `[]CloudflareWorkerDeployedVersion` | The versions that deployment serves and their shares, with "current" resolved to the uploaded version's id. |
| `status.outputs.deployment_versions[].version_id` | `string` | The version's id (a UUID). |
| `status.outputs.deployment_versions[].percentage` | `double` | The share of requests it serves, 0 to 100. |
| `status.outputs.script_id` | `string` | The Worker script's id, which in Cloudflare's v5 API equals its name (the same value as script_name). |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.r2Bundle.bucket` | CloudflareR2Bucket | `status.outputs.bucket_name` |
| `spec.kvNamespaces[].namespaceId` | CloudflareKvNamespace | `status.outputs.namespace_id` |
| `spec.r2Buckets[].bucketName` | CloudflareR2Bucket | `status.outputs.bucket_name` |
| `spec.d1Databases[].databaseId` | CloudflareD1Database | `status.outputs.database_id` |
| `spec.hyperdriveConfigs[].configId` | CloudflareHyperdriveConfig | `status.outputs.hyperdrive_id` |
| `spec.services[].service` | CloudflareWorker | `status.outputs.script_name` |
| `spec.queues[].queueName` | CloudflareQueue | `status.outputs.queue_name` |
| `spec.durableObjects[].scriptName` | CloudflareWorker | `status.outputs.script_name` |
| `spec.customDomains[].zoneId` | CloudflareDnsZone | `status.outputs.zone_id` |
| `spec.routes[].zoneId` | CloudflareDnsZone | `status.outputs.zone_id` |
| `spec.tailConsumers[].service` | CloudflareWorker | `status.outputs.script_name` |
| `spec.assets.r2.bucket` | CloudflareR2Bucket | `status.outputs.bucket_name` |
| `spec.migrations.transferredClasses[].fromScript` | CloudflareWorker | `status.outputs.script_name` |
| `spec.migrations.steps[].transferredClasses[].fromScript` | CloudflareWorker | `status.outputs.script_name` |
| `spec.dispatchNamespaces[].outbound.worker.service` | CloudflareWorker | `status.outputs.script_name` |
| `spec.workflows[].scriptName` | CloudflareWorker | `status.outputs.script_name` |
| `spec.vpcNetworks[].tunnelId` | CloudflareZeroTrustTunnel | `status.outputs.tunnel_id` |
| `spec.files.*.r2.bucket` | CloudflareR2Bucket | `status.outputs.bucket_name` |
| `spec.previewsBaseConfig.tailConsumers[].service` | CloudflareWorker | `status.outputs.script_name` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| CloudflareEmailRoutingRule | `spec.actions[].worker` | `status.outputs.script_name` |
| CloudflareEmailRoutingZone | `spec.catchAll.actions[].worker` | `status.outputs.script_name` |
| CloudflarePagesProject | `spec.deploymentConfigs.preview.services[].service` | `status.outputs.script_name` |
| CloudflarePagesProject | `spec.deploymentConfigs.production.services[].service` | `status.outputs.script_name` |
| CloudflareQueue | `spec.consumer.scriptName` | `status.outputs.script_name` |
| CloudflareWorker | `spec.services[].service` | `status.outputs.script_name` |
| CloudflareWorker | `spec.durableObjects[].scriptName` | `status.outputs.script_name` |
| CloudflareWorker | `spec.tailConsumers[].service` | `status.outputs.script_name` |
| CloudflareWorker | `spec.migrations.transferredClasses[].fromScript` | `status.outputs.script_name` |
| CloudflareWorker | `spec.migrations.steps[].transferredClasses[].fromScript` | `status.outputs.script_name` |
| CloudflareWorker | `spec.dispatchNamespaces[].outbound.worker.service` | `status.outputs.script_name` |
| CloudflareWorker | `spec.workflows[].scriptName` | `status.outputs.script_name` |
| CloudflareWorker | `spec.previewsBaseConfig.tailConsumers[].service` | `status.outputs.script_name` |
| CloudflareWorkflow | `spec.scriptName` | `status.outputs.script_name` |

## See Also

- [Overview](../README.md)
