# KubernetesFlagd

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesFlagdSpec** runs flagd - the CNCF OpenFeature project's flag
evaluation daemon - as a central service: a Deployment and Service the
module owns end to end (flagd publishes no Helm chart; image
ghcr.io/open-feature/flagd). flagd reads flag definitions from one or
more sources and serves them over gRPC evaluation (8013), OFREP (8016)
and a sync stream in-process providers subscribe to (8015), with health
and Prometheus metrics on the management port (8014).

This component deploys the ENGINE. The flags themselves are DATA with
their own lifecycle: declare them as a KubernetesFlagdFlagFile (typed,
validated flags rendered into a ConfigMap) and add a `config_map` source,
or let flagd read flags over HTTP, gRPC, from object storage, or from the
OpenFeature Operator's FeatureFlag resources. A ConfigMap source is
mounted as a DIRECTORY (never a subPath mount, which would never see an
edit), so a flag flip reaches flagd when the kubelet syncs the volume -
typically one to two minutes - with no restart.

READINESS: flagd reports ready only after every source has synced once,
so a source that cannot be read keeps the pods unready and the apply
waiting.

SECRETS: HTTP authorization headers and credential-bearing headers are
written by the module into its own Secret, which holds flagd's source
configuration file; nothing credential-bearing renders into the
Deployment.

NOT MODELED, BY DESIGN (verified at flagd v0.17.0): the unix socket
listeners (`--socket-path`, `--sync-socket-path`) serve only a sidecar in
the same pod, never a Service; `--keep-alive-min-time` and
`--keep-alive-permit-without-stream` are no-ops kept for compatibility; the
HTTP source's OAuth `folder` and `reloadDelayS` re-read client credentials
from mounted files, where the module passes them directly;
the `file`, `fsnotify` and `fileinfo` providers are reached through
`config_map` sources (choose the watcher there); exposure is a Gateway API
route composed against the `service` output.

## Example

```yaml
# Full-surface development manifest - every source kind (a ConfigMap mounted
# as a directory, HTTP with an authorization header, gRPC with TLS and a CA,
# an OpenFeature Operator FeatureFlag resource, and the three object stores),
# server TLS, evaluation context and CORS, the OFREP stream, sync settings,
# OpenTelemetry with TLS, request limits, HPA, PDB, the full scheduling block,
# security contexts, extra environment and the ServiceMonitor. Every secret
# below is a development literal; a real manifest holds managed-secret
# references ($secret/<slug>) in these fields.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesFlagd
metadata:
  name: flagd-dev
spec:
  namespace:
    value: flagd-dev
  createNamespace: true
  image:
    repository: ghcr.io/open-feature/flagd
    tag: v0.17.0
    pullPolicy: IfNotPresent
    pullSecretNames:
      - registry-mirror
  replicas: 2
  resources:
    limits:
      cpu: 500m
      memory: 256Mi
    requests:
      cpu: 50m
      memory: 64Mi
  hpa:
    enabled: true
    minReplicas: 2
    maxReplicas: 6
    targetCpuUtilizationPercent: 70
    targetMemoryUtilizationPercent: 80
  pdb:
    enabled: true
    maxUnavailable: "1"
  sources:
    - configMap:
        configMapName:
          value: flagd-dev-flags
        key:
          value: flags.flagd.json
        watcher: fsnotify
    - http:
        url: https://flags.example.com/flags.json
        authHeader: Bearer dev-http-token
        headers:
          Accept: application/json
        sensitiveHeaders:
          X-Api-Key: dev-http-api-key
        intervalSeconds: 30
        intervalSeed: flagd-dev
        timeoutSeconds: 10
    - http:
        url: https://flags.example.com/team-flags.json
        oauth:
          clientId: flagd-dev
          clientSecret: dev-oauth-client-secret
          tokenUrl: https://idp.example.com/oauth/token
    - grpc:
        target: flag-service.flags.svc.cluster.local:8015
        tls: true
        caCertSecret:
          name: flag-service-ca
          key: ca.crt
        providerId: flagd-dev
        maxMsgSize: 5242880
        headers:
          x-env: dev
        sensitiveHeaders:
          authorization: Bearer dev-grpc-token
        selector: flagSetId=web
    - featureFlag:
        namespace: apps
        name: web-flags
    - googleStorage:
        bucket: acme-flags
        object: flags.json
        intervalSeconds: 60
    - azureBlob:
        bucket: flags
        object: flags.json
    - s3:
        bucket: acme-flags
        object: flags.yaml
        intervalSeed: flagd-dev
  server:
    port: 8013
    managementPort: 8014
    syncPort: 8015
    ofrepPort: 8016
    tlsSecretName: flagd-dev-tls
    serviceType: ClusterIP
  evaluation:
    contextValues:
      env: dev
    contextFromHeader:
      X-Tenant: tenant
    corsOrigins:
      - https://app.example.com
  ofrepSse:
    enabled: true
    inactivityDelaySeconds: 120
    publicUrl: https://flags.example.com
  sync:
    httpEnabled: true
    streamDeadline: 1h30m
  log:
    format: json
  telemetry:
    otelCollectorUri: otel-collector.observability:4317
    otelCaCertSecret:
      name: otel-ca
      key: ca.crt
    otelClientTlsSecretName: otel-client-tls
    otelReloadInterval: 30m
  limits:
    maxRequestBodyBytes: 1000000
    maxRequestHeaderBytes: 1000000
  scheduling:
    nodeSelector:
      kubernetes.io/os: linux
    tolerations:
      - key: dedicated
        operator: Equal
        value: platform
        effect: NoSchedule
    topologySpreadConstraints:
      - maxSkew: 1
        topologyKey: topology.kubernetes.io/zone
        whenUnsatisfiable: ScheduleAnyway
        labelSelector:
          matchLabels:
            app.kubernetes.io/name: flagd
            app.kubernetes.io/instance: flagd-dev
  serviceAccount:
    annotations:
      eks.amazonaws.com/role-arn: arn:aws:iam::123456789012:role/flagd-dev
  podAnnotations:
    sidecar.istio.io/inject: "false"
  podLabels:
    team: platform
  podSecurityContext:
    runAsNonRoot: true
  containerSecurityContext:
    readOnlyRootFilesystem: true
    allowPrivilegeEscalation: false
    capabilities:
      drop:
        - ALL
  extraEnv:
    AWS_REGION: us-east-1
  extraEnvFromSecret:
    AZURE_STORAGE_KEY:
      name: azure-storage
      key: key
  metrics:
    serviceMonitorEnabled: true
    serviceMonitorLabels:
      release: kube-prometheus-stack
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.createNamespace` | `bool` |  |  |  |
| `spec.image` | `KubernetesFlagdImage` |  |  |  |
| `spec.image.repository` | `string` |  | `ghcr.io/open-feature/flagd` |  |
| `spec.image.tag` | `string` |  | `v0.17.0` |  |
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
| `spec.hpa` | `KubernetesFlagdHpa` |  |  |  |
| `spec.hpa.enabled` | `bool` |  |  |  |
| `spec.hpa.minReplicas` | `int32` |  | `1` |  |
| `spec.hpa.maxReplicas` | `int32` |  | `10` |  |
| `spec.hpa.targetCpuUtilizationPercent` | `int32` |  | `80` |  |
| `spec.hpa.targetMemoryUtilizationPercent` | `int32` |  |  |  |
| `spec.pdb` | `KubernetesFlagdPdb` |  |  |  |
| `spec.pdb.enabled` | `bool` |  |  |  |
| `spec.pdb.minAvailable` | `string` |  |  |  |
| `spec.pdb.maxUnavailable` | `string` |  |  |  |
| `spec.sources` | `[]KubernetesFlagdSource` | yes |  |  |
| `spec.sources[].configMap` | `KubernetesFlagdConfigMapSource` |  |  |  |
| `spec.sources[].configMap.configMapName` | `string \| valueFrom` | yes |  | KubernetesFlagdFlagFile (`status.outputs.config_map_name`) |
| `spec.sources[].configMap.key` | `string \| valueFrom` | yes |  | KubernetesFlagdFlagFile (`status.outputs.key`) |
| `spec.sources[].configMap.watcher` | `string` |  |  |  |
| `spec.sources[].http` | `KubernetesFlagdHttpSource` |  |  |  |
| `spec.sources[].http.url` | `string` | yes |  |  |
| `spec.sources[].http.authHeader` | `string` (sensitive) |  |  |  |
| `spec.sources[].http.headers` | `map<string, string>` |  |  |  |
| `spec.sources[].http.sensitiveHeaders` | `map<string, string>` (sensitive) |  |  |  |
| `spec.sources[].http.intervalSeconds` | `int32` |  |  |  |
| `spec.sources[].http.intervalSeed` | `string` |  |  |  |
| `spec.sources[].http.timeoutSeconds` | `int32` |  |  |  |
| `spec.sources[].http.oauth` | `KubernetesFlagdHttpOAuth` |  |  |  |
| `spec.sources[].http.oauth.clientId` | `string` | yes |  |  |
| `spec.sources[].http.oauth.clientSecret` | `string` (sensitive) | yes |  |  |
| `spec.sources[].http.oauth.tokenUrl` | `string` | yes |  |  |
| `spec.sources[].grpc` | `KubernetesFlagdGrpcSource` |  |  |  |
| `spec.sources[].grpc.target` | `string` | yes |  |  |
| `spec.sources[].grpc.tls` | `bool` |  |  |  |
| `spec.sources[].grpc.caCertSecret` | `KubernetesSecretKey` |  |  |  |
| `spec.sources[].grpc.caCertSecret.name` | `string` |  |  |  |
| `spec.sources[].grpc.caCertSecret.key` | `string` |  |  |  |
| `spec.sources[].grpc.providerId` | `string` |  |  |  |
| `spec.sources[].grpc.maxMsgSize` | `int32` |  |  |  |
| `spec.sources[].grpc.incrementalUpdates` | `bool` |  |  |  |
| `spec.sources[].grpc.headers` | `map<string, string>` |  |  |  |
| `spec.sources[].grpc.sensitiveHeaders` | `map<string, string>` (sensitive) |  |  |  |
| `spec.sources[].grpc.selector` | `string` |  |  |  |
| `spec.sources[].featureFlag` | `KubernetesFlagdFeatureFlagSource` |  |  |  |
| `spec.sources[].featureFlag.namespace` | `string` |  |  |  |
| `spec.sources[].featureFlag.name` | `string` | yes |  |  |
| `spec.sources[].googleStorage` | `KubernetesFlagdObjectSource` |  |  |  |
| `spec.sources[].googleStorage.bucket` | `string` | yes |  |  |
| `spec.sources[].googleStorage.object` | `string` | yes |  |  |
| `spec.sources[].googleStorage.intervalSeconds` | `int32` |  |  |  |
| `spec.sources[].googleStorage.intervalSeed` | `string` |  |  |  |
| `spec.sources[].azureBlob` | `KubernetesFlagdObjectSource` |  |  |  |
| `spec.sources[].azureBlob.bucket` | `string` | yes |  |  |
| `spec.sources[].azureBlob.object` | `string` | yes |  |  |
| `spec.sources[].azureBlob.intervalSeconds` | `int32` |  |  |  |
| `spec.sources[].azureBlob.intervalSeed` | `string` |  |  |  |
| `spec.sources[].s3` | `KubernetesFlagdObjectSource` |  |  |  |
| `spec.sources[].s3.bucket` | `string` | yes |  |  |
| `spec.sources[].s3.object` | `string` | yes |  |  |
| `spec.sources[].s3.intervalSeconds` | `int32` |  |  |  |
| `spec.sources[].s3.intervalSeed` | `string` |  |  |  |
| `spec.server` | `KubernetesFlagdServer` |  |  |  |
| `spec.server.port` | `int32` |  | `8013` |  |
| `spec.server.managementPort` | `int32` |  | `8014` |  |
| `spec.server.syncPort` | `int32` |  | `8015` |  |
| `spec.server.ofrepPort` | `int32` |  | `8016` |  |
| `spec.server.tlsSecretName` | `string` |  |  |  |
| `spec.server.serviceType` | `string` |  | `ClusterIP` |  |
| `spec.evaluation` | `KubernetesFlagdEvaluation` |  |  |  |
| `spec.evaluation.contextValues` | `map<string, string>` |  |  |  |
| `spec.evaluation.contextFromHeader` | `map<string, string>` |  |  |  |
| `spec.evaluation.corsOrigins` | `[]string` |  |  |  |
| `spec.ofrepSse` | `KubernetesFlagdOfrepSse` |  |  |  |
| `spec.ofrepSse.enabled` | `bool` |  | `true` |  |
| `spec.ofrepSse.inactivityDelaySeconds` | `int32` |  | `120` |  |
| `spec.ofrepSse.publicUrl` | `string` |  |  |  |
| `spec.sync` | `KubernetesFlagdSync` |  |  |  |
| `spec.sync.httpEnabled` | `bool` |  | `true` |  |
| `spec.sync.disableMetadata` | `bool` |  |  |  |
| `spec.sync.streamDeadline` | `string` |  |  |  |
| `spec.log` | `KubernetesFlagdLog` |  |  |  |
| `spec.log.format` | `string` |  | `json` |  |
| `spec.log.debug` | `bool` |  |  |  |
| `spec.telemetry` | `KubernetesFlagdTelemetry` |  |  |  |
| `spec.telemetry.metricsExporter` | `string` |  |  |  |
| `spec.telemetry.otelCollectorUri` | `string` |  |  |  |
| `spec.telemetry.otelCaCertSecret` | `KubernetesSecretKey` |  |  |  |
| `spec.telemetry.otelCaCertSecret.name` | `string` |  |  |  |
| `spec.telemetry.otelCaCertSecret.key` | `string` |  |  |  |
| `spec.telemetry.otelClientTlsSecretName` | `string` |  |  |  |
| `spec.telemetry.otelReloadInterval` | `string` |  |  |  |
| `spec.limits` | `KubernetesFlagdLimits` |  |  |  |
| `spec.limits.maxRequestBodyBytes` | `int64` |  | `1000000` |  |
| `spec.limits.maxRequestHeaderBytes` | `int64` |  | `1000000` |  |
| `spec.scheduling` | `KubernetesFlagdScheduling` |  |  |  |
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
| `spec.scheduling.topologySpreadConstraints` | `[]KubernetesCoreV1ApiTopologySpreadConstraint` |  |  |  |
| `spec.scheduling.topologySpreadConstraints[].maxSkew` | `int32` | yes |  |  |
| `spec.scheduling.topologySpreadConstraints[].topologyKey` | `string` | yes |  |  |
| `spec.scheduling.topologySpreadConstraints[].whenUnsatisfiable` | `string` |  |  |  |
| `spec.scheduling.topologySpreadConstraints[].labelSelector` | `KubernetesCoreV1ApiLabelSelector` |  |  |  |
| `spec.scheduling.topologySpreadConstraints[].labelSelector.matchLabels` | `map<string, string>` |  |  |  |
| `spec.scheduling.topologySpreadConstraints[].labelSelector.matchExpressions` | `[]KubernetesCoreV1ApiLabelSelectorRequirement` |  |  |  |
| `spec.scheduling.topologySpreadConstraints[].labelSelector.matchExpressions[].key` | `string` | yes |  |  |
| `spec.scheduling.topologySpreadConstraints[].labelSelector.matchExpressions[].operator` | `string` | yes |  |  |
| `spec.scheduling.topologySpreadConstraints[].labelSelector.matchExpressions[].values` | `[]string` |  |  |  |
| `spec.scheduling.topologySpreadConstraints[].minDomains` | `int32` |  |  |  |
| `spec.scheduling.topologySpreadConstraints[].nodeAffinityPolicy` | `string` |  |  |  |
| `spec.scheduling.topologySpreadConstraints[].nodeTaintsPolicy` | `string` |  |  |  |
| `spec.scheduling.topologySpreadConstraints[].matchLabelKeys` | `[]string` |  |  |  |
| `spec.scheduling.schedulerName` | `string` |  |  |  |
| `spec.serviceAccount` | `KubernetesFlagdServiceAccount` |  |  |  |
| `spec.serviceAccount.annotations` | `map<string, string>` |  |  |  |
| `spec.serviceAccount.existingName` | `string` |  |  |  |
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
| `spec.metrics` | `KubernetesFlagdMetrics` |  |  |  |
| `spec.metrics.serviceMonitorEnabled` | `bool` |  |  |  |
| `spec.metrics.serviceMonitorLabels` | `map<string, string>` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Namespace to install into. Accepts a literal namespace name or a
reference to a KubernetesNamespace resource. ConfigMap sources and
referenced Secrets must live in this same namespace (pod volumes cannot
cross namespaces).

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}} -- a bare string does not parse

### spec.createNamespace

`bool`

When true, the namespace is created (with the standard Planton
governance labels) before installing and deleted with the resource.
When false, the namespace must already exist.

### spec.image

`KubernetesFlagdImage`

flagd container image.

### spec.image.repository

`string` · optional (explicit presence)

Image repository.

- default: `ghcr.io/open-feature/flagd`

### spec.image.tag

`string` · optional (explicit presence)

Image tag (a flagd release, e.g. "v0.17.0").

- default: `v0.17.0`

### spec.image.fips

`bool`

Run the FIPS 140-3 build (the module appends `-fips` to the tag).

### spec.image.pullPolicy

`string` · optional (explicit presence)

Image pull policy: Always, IfNotPresent or Never.

- default: `IfNotPresent`
- rule: Image pull policy must be one of: Always, IfNotPresent, Never.

### spec.image.pullSecretNames

`[]string`

Names of existing image pull Secrets in flagd's namespace.

### spec.replicas

`int32` · optional (explicit presence)

flagd replicas. flagd is stateless (every replica reads the same
sources), so replicas add availability and evaluation throughput.
Ignored when hpa is enabled.

- default: `1`
- rule: {"int32":{"lte":50,"gte":1}}

### spec.resources

`ContainerResources`

CPU and memory for the flagd container. flagd holds every flag in
memory; these defaults suit hundreds of flags at moderate traffic.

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

`KubernetesFlagdHpa`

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

Maximum replicas.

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
drive scaling.

- rule: {"int32":{"lte":100,"gte":1}}

### spec.pdb

`KubernetesFlagdPdb`

PodDisruptionBudget for voluntary disruptions.

- rule: A PodDisruptionBudget takes either min_available or max_unavailable, not both.

### spec.pdb.enabled

`bool`

Create the PodDisruptionBudget. It only protects availability when
more than one replica runs.

### spec.pdb.minAvailable

`string`

Minimum pods that must stay available: an integer ("1") or a
percentage ("50%"). Empty with max_unavailable also empty = 1 - which
with a single replica blocks every voluntary eviction (node drains
wait), so pair the budget with two or more replicas.

- rule: min_available must be a non-negative integer or a percentage up to 100%, such as 50%.

### spec.pdb.maxUnavailable

`string`

Maximum pods that may be unavailable: an integer or a percentage.
Mutually exclusive with min_available.

- rule: max_unavailable must be a non-negative integer or a percentage up to 100%, such as 25%.

### spec.sources

`[]KubernetesFlagdSource` · required

Where flag definitions come from. When several sources define the same
flag key, the source listed later wins.

- rule: {"repeated":{"minItems":"1"}}

### spec.sources[].configMap

`KubernetesFlagdConfigMapSource`

A key of a ConfigMap in flagd's namespace, mounted as a directory -
the way to serve a KubernetesFlagdFlagFile.

### spec.sources[].configMap.configMapName

`string | valueFrom` · required

ConfigMap name, in flagd's namespace. Accepts a literal or a reference
to a KubernetesFlagdFlagFile (its rendered ConfigMap). The ConfigMap
must exist: a missing one keeps the pods from starting.

- references: KubernetesFlagdFlagFile (`status.outputs.config_map_name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesFlagdFlagFile, name: <that resource's name>, fieldPath: status.outputs.config_map_name}} -- a bare string does not parse

### spec.sources[].configMap.key

`string | valueFrom` · required

ConfigMap data key holding the flag definitions; it must end in .json,
.yaml or .yml (flagd picks the parser from the extension). Accepts a
literal or a reference to the same KubernetesFlagdFlagFile (its
rendered key, `flags.flagd.json` unless the flag file says otherwise).

- references: KubernetesFlagdFlagFile (`status.outputs.key`)
- rule: The key must end in .json, .yaml or .yml.
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesFlagdFlagFile, name: <that resource's name>, fieldPath: status.outputs.key}} -- a bare string does not parse

### spec.sources[].configMap.watcher

`string`

How flagd notices edits: fsnotify (file events - flagd's choice inside
Kubernetes) or fileinfo (polls the file's metadata). Empty = flagd
picks (fsnotify in Kubernetes).

- rule: Watcher must be fsnotify or fileinfo.

### spec.sources[].http

`KubernetesFlagdHttpSource`

A flag definition document served over HTTP(S), polled.

- rule: Authenticate an HTTP source one way: auth_header or oauth.

### spec.sources[].http.url

`string` · required

URL of the flag definition document.

- rule: The URL must be http(s).
- rule: {"required":true,"string":{"uri":true}}

### spec.sources[].http.authHeader

`string` · sensitive

The full Authorization header value (e.g. "Bearer <token>" or
"Basic <base64>").

### spec.sources[].http.headers

`map<string, string>`

Plain request headers.

### spec.sources[].http.sensitiveHeaders

`map<string, string>` · sensitive

Request headers carrying credentials. They may not repeat a plain
header.

### spec.sources[].http.intervalSeconds

`int32` · optional (explicit presence)

Poll interval in seconds (maximum 86400). Empty = 5.

- rule: {"int32":{"lte":86400,"gt":0}}

### spec.sources[].http.intervalSeed

`string`

Seed that offsets this source's poll schedule within the interval, so
this flagd does not poll in lockstep with other flagd deployments
reading the same document (every replica of one deployment shares the
seed and polls together). Empty = no offset.

### spec.sources[].http.timeoutSeconds

`int32` · optional (explicit presence)

Request timeout in seconds. Empty = flagd's default.

- rule: {"int32":{"gt":0}}

### spec.sources[].http.oauth

`KubernetesFlagdHttpOAuth`

OAuth 2.0 client credentials: flagd fetches a token from token_url and
sends it as the Authorization header. Mutually exclusive with
auth_header.

### spec.sources[].http.oauth.clientId

`string` · required

OAuth client id.

- rule: {"required":true}

### spec.sources[].http.oauth.clientSecret

`string` · required · sensitive

OAuth client secret.

- rule: {"required":true}

### spec.sources[].http.oauth.tokenUrl

`string` · required

Token endpoint URL.

- rule: token_url must be an absolute http(s) URL.
- rule: {"required":true}

### spec.sources[].grpc

`KubernetesFlagdGrpcSource`

A gRPC server implementing flagd's sync protocol (another flagd, or
a custom flag service).

- rule: A CA certificate only applies to a TLS connection - set tls: true.

### spec.sources[].grpc.target

`string` · required

Target address: host:port, or an envoy://, dns://, uds:// or xds://
target.

- rule: {"required":true}

### spec.sources[].grpc.tls

`bool`

Connect with TLS.

### spec.sources[].grpc.caCertSecret

`KubernetesSecretKey`

CA certificate for the TLS connection, read from an existing Secret in
flagd's namespace (mounted into the pod). Empty = the system trust
store.

### spec.sources[].grpc.caCertSecret.name

`string`

The name of the Kubernetes Secret.

### spec.sources[].grpc.caCertSecret.key

`string`

The key within the Kubernetes Secret.

### spec.sources[].grpc.providerId

`string`

Provider id sent to the server (servers may use it to identify the
connecting flagd).

### spec.sources[].grpc.maxMsgSize

`int32` · optional (explicit presence)

Maximum message size in bytes. Empty = 4194304 (4 MB).

- rule: {"int32":{"gt":0}}

### spec.sources[].grpc.incrementalUpdates

`bool`

Experimental: each update replaces only the flag sets in its payload,
so flags from other flag sets accumulate.

### spec.sources[].grpc.headers

`map<string, string>`

Plain gRPC metadata.

### spec.sources[].grpc.sensitiveHeaders

`map<string, string>` · sensitive

gRPC metadata carrying credentials. It may not repeat a plain header.

### spec.sources[].grpc.selector

`string`

Selector the server filters the synced flags by (`flagSetId=<id>` or
`source=<name>`). Empty = every flag the server offers.

### spec.sources[].featureFlag

`KubernetesFlagdFeatureFlagSource`

A FeatureFlag custom resource of the OpenFeature Operator (the
operator's CRDs must be installed). The module grants flagd read
access to FeatureFlag resources in the named namespace.

### spec.sources[].featureFlag.namespace

`string`

Namespace of the FeatureFlag resource. Empty = flagd's namespace.

### spec.sources[].featureFlag.name

`string` · required

Name of the FeatureFlag resource.

- rule: {"required":true}

### spec.sources[].googleStorage

`KubernetesFlagdObjectSource`

An object in a Google Cloud Storage bucket, polled (credentials from
workload identity or GOOGLE_APPLICATION_CREDENTIALS).

### spec.sources[].googleStorage.bucket

`string` · required

Bucket (GCS, S3) or container (Azure Blob).

- rule: {"required":true}

### spec.sources[].googleStorage.object

`string` · required

Object or blob name of the flag definitions. flagd picks the parser by
the extension (.json, .yaml or .yml, any case); a name without an
extension is parsed by the object's content type (application/json or
application/yaml).

- rule: An object's extension must be .json, .yaml or .yml (or none, parsed by its content type) - flagd picks the parser by it.
- rule: {"required":true}

### spec.sources[].googleStorage.intervalSeconds

`int32` · optional (explicit presence)

Poll interval in seconds (maximum 86400). Empty = 5.

- rule: {"int32":{"lte":86400,"gt":0}}

### spec.sources[].googleStorage.intervalSeed

`string`

Seed that offsets this source's poll schedule within the interval,
against other flagd deployments reading the same object. Empty = no
offset.

### spec.sources[].azureBlob

`KubernetesFlagdObjectSource`

A blob in Azure Blob Storage, polled (account and credentials from
the AZURE_STORAGE_* environment).

### spec.sources[].azureBlob.bucket

`string` · required

Bucket (GCS, S3) or container (Azure Blob).

- rule: {"required":true}

### spec.sources[].azureBlob.object

`string` · required

Object or blob name of the flag definitions. flagd picks the parser by
the extension (.json, .yaml or .yml, any case); a name without an
extension is parsed by the object's content type (application/json or
application/yaml).

- rule: An object's extension must be .json, .yaml or .yml (or none, parsed by its content type) - flagd picks the parser by it.
- rule: {"required":true}

### spec.sources[].azureBlob.intervalSeconds

`int32` · optional (explicit presence)

Poll interval in seconds (maximum 86400). Empty = 5.

- rule: {"int32":{"lte":86400,"gt":0}}

### spec.sources[].azureBlob.intervalSeed

`string`

Seed that offsets this source's poll schedule within the interval,
against other flagd deployments reading the same object. Empty = no
offset.

### spec.sources[].s3

`KubernetesFlagdObjectSource`

An object in an S3 bucket, polled (credentials from the standard AWS
SDK chain).

### spec.sources[].s3.bucket

`string` · required

Bucket (GCS, S3) or container (Azure Blob).

- rule: {"required":true}

### spec.sources[].s3.object

`string` · required

Object or blob name of the flag definitions. flagd picks the parser by
the extension (.json, .yaml or .yml, any case); a name without an
extension is parsed by the object's content type (application/json or
application/yaml).

- rule: An object's extension must be .json, .yaml or .yml (or none, parsed by its content type) - flagd picks the parser by it.
- rule: {"required":true}

### spec.sources[].s3.intervalSeconds

`int32` · optional (explicit presence)

Poll interval in seconds (maximum 86400). Empty = 5.

- rule: {"int32":{"lte":86400,"gt":0}}

### spec.sources[].s3.intervalSeed

`string`

Seed that offsets this source's poll schedule within the interval,
against other flagd deployments reading the same object. Empty = no
offset.

### spec.server

`KubernetesFlagdServer`

Listener ports, TLS and the Service.

- rule: flagd's four ports must all differ.

### spec.server.port

`int32` · optional (explicit presence)

gRPC evaluation port (also serves Connect over HTTP).

- default: `8013`
- rule: {"int32":{"lte":65535,"gt":0}}

### spec.server.managementPort

`int32` · optional (explicit presence)

Management port: /healthz, /readyz and /metrics.

- default: `8014`
- rule: {"int32":{"lte":65535,"gt":0}}

### spec.server.syncPort

`int32` · optional (explicit presence)

Flag sync service port (gRPC, gRPC-Web and Connect), for in-process
providers.

- default: `8015`
- rule: {"int32":{"lte":65535,"gt":0}}

### spec.server.ofrepPort

`int32` · optional (explicit presence)

OFREP port (OpenFeature Remote Evaluation Protocol over HTTP).

- default: `8016`
- rule: {"int32":{"lte":65535,"gt":0}}

### spec.server.tlsSecretName

`string`

Serve the evaluation and sync listeners over TLS, from an existing
kubernetes.io/tls Secret in flagd's namespace (keys tls.crt and
tls.key; e.g. one a cert-manager Certificate maintains). The OFREP and
management listeners stay plain HTTP - terminate TLS for them at a
gateway.

### spec.server.serviceType

`string` · optional (explicit presence)

Service type: ClusterIP, NodePort or LoadBalancer.

- default: `ClusterIP`
- rule: Service type must be one of: ClusterIP, NodePort, LoadBalancer.

### spec.evaluation

`KubernetesFlagdEvaluation`

Evaluation behavior: static context, header-to-context mapping, CORS.

### spec.evaluation.contextValues

`map<string, string>`

Static key-value pairs added to every evaluation context (e.g. the
environment name, for targeting).

- rule: Context keys and values may not contain ',', '=' or '"' (flagd parses the pairs as comma-separated key=value text).

### spec.evaluation.contextFromHeader

`map<string, string>`

Request headers copied into the evaluation context: header name ->
context key (e.g. X-Tenant -> tenant).

- rule: Header names and context keys may not contain ',', '=' or '"' (flagd parses the pairs as comma-separated key=value text).

### spec.evaluation.corsOrigins

`[]string`

Origins allowed to call flagd from a browser (CORS). Empty = ANY origin
(flagd always installs its CORS handler, and an empty list allows
every origin) - list the origins to restrict browser access.

### spec.ofrepSse

`KubernetesFlagdOfrepSse`

The OFREP flag-change event stream (server-sent events on the OFREP
port).

### spec.ofrepSse.enabled

`bool` · optional (explicit presence)

Serve the change-notification stream at /ofrep/v1/sse/{channel}.

- default: `true`

### spec.ofrepSse.inactivityDelaySeconds

`int32` · optional (explicit presence)

Seconds after which clients close an idle stream.

- default: `120`
- rule: {"int32":{"gt":0}}

### spec.ofrepSse.publicUrl

`string`

Public origin (scheme://host) advertised for the stream, when clients
reach flagd through a proxy or gateway. Empty = clients resolve it
against the OFREP base URL.

- rule: public_url must be an absolute http(s) origin.

### spec.sync

`KubernetesFlagdSync`

The flag sync service in-process providers subscribe to.

### spec.sync.httpEnabled

`bool` · optional (explicit presence)

Serve the flag configuration document over HTTP at /v1/flags on the
sync port.

- default: `true`

### spec.sync.disableMetadata

`bool`

Disable the sync service's metadata endpoint.

### spec.sync.streamDeadline

`string`

Server-side deadline for sync and event streams (Go duration, e.g.
"1h"). Empty = no deadline.

- rule: stream_deadline must be a Go duration such as 30m or 1h.

### spec.log

`KubernetesFlagdLog`

Logging.

### spec.log.format

`string` · optional (explicit presence)

Log format: json or console.

- default: `json`
- rule: Log format must be json or console.

### spec.log.debug

`bool`

Verbose debug logging.

### spec.telemetry

`KubernetesFlagdTelemetry`

Metrics and traces.

- rule: The otel metrics exporter pushes to a collector - set otel_collector_uri.

### spec.telemetry.metricsExporter

`string`

Metrics exporter: prometheus (served on the management port) or otel
(pushed to otel_collector_uri). Empty = prometheus.

- rule: metrics_exporter must be prometheus or otel.

### spec.telemetry.otelCollectorUri

`string`

gRPC URI of an OpenTelemetry collector for traces (and metrics when
metrics_exporter is otel). Empty = traces are not exported.

### spec.telemetry.otelCaCertSecret

`KubernetesSecretKey`

CA certificate the collector's TLS certificate is verified against,
read from an existing Secret in flagd's namespace (mounted into the
pod). Empty = the system trust store.

### spec.telemetry.otelCaCertSecret.name

`string`

The name of the Kubernetes Secret.

### spec.telemetry.otelCaCertSecret.key

`string`

The key within the Kubernetes Secret.

### spec.telemetry.otelClientTlsSecretName

`string`

Client certificate for mutual TLS with the collector: an existing
kubernetes.io/tls Secret in flagd's namespace (keys tls.crt and
tls.key).

### spec.telemetry.otelReloadInterval

`string`

How often the collector TLS files are reloaded (Go duration). Empty =
1h.

- rule: otel_reload_interval must be a Go duration such as 30m or 1h.

### spec.limits

`KubernetesFlagdLimits`

Request size limits.

### spec.limits.maxRequestBodyBytes

`int64` · optional (explicit presence)

Maximum request body in bytes (HTTP 413 / 429 above it). 0 disables
the limit, which exposes flagd to memory exhaustion.

- default: `1000000`
- rule: {"int64":{"gte":"0"}}

### spec.limits.maxRequestHeaderBytes

`int64` · optional (explicit presence)

Maximum request header size in bytes (HTTP 431 above it). 0 = Go's
built-in default (1 MiB).

- default: `1000000`
- rule: {"int64":{"gte":"0"}}

### spec.scheduling

`KubernetesFlagdScheduling`

Pod scheduling: node selection, tolerations, affinity and topology
spread.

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

Node affinity, pod affinity and pod anti-affinity.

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

### spec.scheduling.topologySpreadConstraints

`[]KubernetesCoreV1ApiTopologySpreadConstraint`

How flagd's pods spread across zones and hosts.

### spec.scheduling.topologySpreadConstraints[].maxSkew

`int32` · required · optional (explicit presence)

`maxSkew` describes the degree to which pods may be unevenly distributed.
When `whenUnsatisfiable=DoNotSchedule`, it is the maximum permitted
difference between the number of matching pods in the target topology and
the global minimum. The global minimum is the minimum number of matching
pods in an eligible domain or zero if the number of eligible domains is
less than MinDomains. For example, in a 3-zone cluster, MaxSkew is set to
1, and pods with the same labelSelector spread as 2/2/1: In this case, the
global minimum is 1. | zone1 | zone2 | zone3 | |  P P  |  P P  |   P   | -
if MaxSkew is 1, incoming pod can only be scheduled to zone3 to become
2/2/2; scheduling it onto zone1(zone2) would make the ActualSkew(3-1) on
zone1(zone2) violate MaxSkew(1). - if MaxSkew is 2, incoming pod can be
scheduled onto any zone. When `whenUnsatisfiable=ScheduleAnyway`, it is
used to give higher precedence to topologies that satisfy it. It's a
required field. Default value is 1 and 0 is not allowed.

- rule: {"required":true,"int32":{"gt":0}}

### spec.scheduling.topologySpreadConstraints[].topologyKey

`string` · required

`topologyKey` is the key of node labels. Nodes that have a label with this
key and identical values are considered to be in the same topology. We
consider each <key, value> as a "bucket", and try to put balanced number of
pods into each bucket. We define a domain as a particular instance of a
topology. Also, we define an eligible domain as a domain whose nodes meet
the requirements of nodeAffinityPolicy and nodeTaintsPolicy. e.g. If
TopologyKey is "kubernetes.io/hostname", each Node is a domain of that
topology. And, if TopologyKey is "topology.kubernetes.io/zone", each zone
is a domain of that topology. It's a required field.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.topologySpreadConstraints[].whenUnsatisfiable

`string`

`whenUnsatisfiable` indicates how to deal with a pod if it doesn't satisfy
the spread constraint. - DoNotSchedule (default) tells the scheduler not to
schedule it. - ScheduleAnyway tells the scheduler to schedule the pod in
any location, but giving higher precedence to topologies that would help
reduce the skew. A constraint is considered "Unsatisfiable" for an incoming
pod if and only if every possible node assignment for that pod would
violate "MaxSkew" on some topology. For example, in a 3-zone cluster,
MaxSkew is set to 1, and pods with the same labelSelector spread as 3/1/1:
| zone1 | zone2 | zone3 | | P P P |   P   |   P   | If WhenUnsatisfiable is
set to DoNotSchedule, incoming pod can only be scheduled to zone2(zone3) to
become 3/2/1(3/1/2) as ActualSkew(2-1) on zone2(zone3) satisfies
MaxSkew(1). In other words, the cluster can still be imbalanced, but
scheduler won't make it *more* imbalanced. It's a required field.

- rule: {"string":{"in":["DoNotSchedule","ScheduleAnyway"]}}

### spec.scheduling.topologySpreadConstraints[].labelSelector

`KubernetesCoreV1ApiLabelSelector`

`labelSelector` is used to find matching pods. Pods that match this label
selector are counted to determine the number of pods in their corresponding
topology domain.

### spec.scheduling.topologySpreadConstraints[].labelSelector.matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### spec.scheduling.topologySpreadConstraints[].labelSelector.matchExpressions

`[]KubernetesCoreV1ApiLabelSelectorRequirement`

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

### spec.scheduling.topologySpreadConstraints[].labelSelector.matchExpressions[].key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.topologySpreadConstraints[].labelSelector.matchExpressions[].operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### spec.scheduling.topologySpreadConstraints[].labelSelector.matchExpressions[].values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

### spec.scheduling.topologySpreadConstraints[].minDomains

`int32` · optional (explicit presence)

`minDomains` indicates a minimum number of eligible domains. When the
number of eligible domains with matching topology keys is less than
minDomains, Pod Topology Spread treats "global minimum" as 0, and then the
calculation of Skew is performed. And when the number of eligible domains
with matching topology keys equals or greater than minDomains, this value
has no effect on scheduling. As a result, when the number of eligible
domains is less than minDomains, scheduler won't schedule more than maxSkew
Pods to those domains. If value is nil, the constraint behaves as if
MinDomains is equal to 1. Valid values are integers greater than 0. When
value is not nil, WhenUnsatisfiable must be DoNotSchedule.

For example, in a 3-zone cluster, MaxSkew is set to 2, MinDomains is set to
5 and pods with the same labelSelector spread as 2/2/2: | zone1 | zone2 |
zone3 | |  P P  |  P P  |  P P  | The number of domains is less than
5(MinDomains), so "global minimum" is treated as 0. In this situation, new
pod with the same labelSelector cannot be scheduled, because computed skew
will be 3(3 - 0) if new Pod is scheduled to any of the three zones, it will
violate MaxSkew.

### spec.scheduling.topologySpreadConstraints[].nodeAffinityPolicy

`string` · optional (explicit presence)

`nodeAffinityPolicy` indicates how we will treat Pod's
nodeAffinity/nodeSelector when calculating pod topology spread skew.
Options are: - Honor: only nodes matching nodeAffinity/nodeSelector are
included in the calculations. - Ignore: nodeAffinity/nodeSelector are
ignored. All nodes are included in the calculations.

If this value is nil, the behavior is equivalent to the Honor policy.

- rule: {"string":{"in":["Ignore","Honor"]}}

### spec.scheduling.topologySpreadConstraints[].nodeTaintsPolicy

`string` · optional (explicit presence)

`nodeTaintsPolicy` indicates how we will treat node taints when calculating
pod topology spread skew. Options are: - Honor: nodes without taints, along
with tainted nodes for which the incoming pod has a toleration, are
included. - Ignore: node taints are ignored. All nodes are included.

If this value is nil, the behavior is equivalent to the Ignore policy.

- rule: {"string":{"in":["Ignore","Honor"]}}

### spec.scheduling.topologySpreadConstraints[].matchLabelKeys

`[]string`

`matchLabelKeys` is a set of pod label keys to select the pods over which
spreading will be calculated. The keys are used to lookup values from the
incoming pod labels, those key-value labels are ANDed with labelSelector to
select the group of existing pods over which spreading will be calculated
for the incoming pod. The same key is forbidden to exist in both
MatchLabelKeys and LabelSelector. MatchLabelKeys cannot be set when
LabelSelector isn't set. Keys that don't exist in the incoming pod labels
will be ignored. A null or empty list means only match against
labelSelector.

This is a beta field and requires the MatchLabelKeysInPodTopologySpread
feature gate to be enabled (enabled by default).

### spec.scheduling.schedulerName

`string`

The scheduler that places the pods; empty uses the default scheduler.

### spec.serviceAccount

`KubernetesFlagdServiceAccount`

flagd's ServiceAccount.

### spec.serviceAccount.annotations

`map<string, string>`

Annotations on the ServiceAccount the module creates - the cloud
workload-identity seam for the GCS, S3 and Azure Blob sources.

### spec.serviceAccount.existingName

`string`

Run as an existing ServiceAccount instead of creating one (its
annotations are then yours to manage). The module binds FeatureFlag
reads to whichever account runs flagd.

### spec.podAnnotations

`map<string, string>`

Annotations added to the flagd pods.

### spec.podLabels

`map<string, string>`

Labels added to the flagd pods.

### spec.podSecurityContext

`KubernetesCoreV1ApiPodSecurityContext`

Pod-level security context. The flagd image already runs as the
non-root user 65532.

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

Container-level security context for the flagd container.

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

Extra plain environment variables - e.g. AWS_REGION for an S3 source,
or AZURE_STORAGE_ACCOUNT for an Azure Blob source (an Azure Blob source
needs the account set here or flagd fails to start). Variables named
FLAGD_* override flagd settings and are refused here (use the typed
fields).

- rule: FLAGD_* variables override flagd's own settings; use the typed fields instead.

### spec.extraEnvFromSecret

`map<string, KubernetesSecretKey>`

Extra environment variables read from existing Secrets in flagd's
namespace, keyed by variable name - e.g. AWS_ACCESS_KEY_ID and
AWS_SECRET_ACCESS_KEY, or AZURE_STORAGE_KEY.

- rule: FLAGD_* variables override flagd's own settings; use the typed fields instead.

### spec.extraEnvFromSecret.*.name

`string`

The name of the Kubernetes Secret.

### spec.extraEnvFromSecret.*.key

`string`

The key within the Kubernetes Secret.

### spec.metrics

`KubernetesFlagdMetrics`

Prometheus scraping of the management port.

### spec.metrics.serviceMonitorEnabled

`bool`

Create a ServiceMonitor for the management port (requires the
Prometheus Operator CRDs on the cluster; the apply FAILS without
them).

### spec.metrics.serviceMonitorLabels

`map<string, string>`

Labels on the ServiceMonitor, to match a Prometheus instance's
serviceMonitorSelector.

## Validation Rules

- `spec.extra_env.unique_names`: A variable may be declared in extra_env or extra_env_from_secret, not both.

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesFlagd, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | Namespace flagd runs in. |
| `status.outputs.service` | `string` | The flagd Service name. |
| `status.outputs.evaluation_endpoint` | `string` | In-cluster gRPC evaluation endpoint host:port (e.g. "flagd.feature-flags.svc.cluster.local:8013"). |
| `status.outputs.sync_endpoint` | `string` | In-cluster sync endpoint host:port for in-process providers (e.g. "flagd.feature-flags.svc.cluster.local:8015"). |
| `status.outputs.ofrep_endpoint` | `string` | In-cluster OFREP base URL (e.g. "http://flagd.feature-flags.svc.cluster.local:8016"). |
| `status.outputs.management_endpoint` | `string` | In-cluster management endpoint serving /healthz, /readyz and /metrics (e.g. "http://flagd.feature-flags.svc.cluster.local:8014"). |
| `status.outputs.port_forward_command` | `string` | Copy-paste command for reaching the OFREP endpoint from a workstation. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.sources[].configMap.configMapName` | KubernetesFlagdFlagFile | `status.outputs.config_map_name` |
| `spec.sources[].configMap.key` | KubernetesFlagdFlagFile | `status.outputs.key` |

## See Also

- [Overview](../README.md)
