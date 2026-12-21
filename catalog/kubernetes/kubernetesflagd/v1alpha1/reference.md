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
# OpenTelemetry with TLS, request limits, the container's own Kubernetes
# settings (resources with ephemeral storage, security context, env from a
# ConfigMap and a Secret, an extra mount, a startup probe), the pod's
# (pull secrets, priority, scheduling, a labelled ephemeral volume, an init
# container), the rollout and disruption settings, and the ServiceMonitor.
# Every secret below is a development literal; a real manifest holds
# managed-secret references ($secret/<slug>) in these fields.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesFlagd
metadata:
  name: flagd-dev
spec:
  namespace:
    value: flagd-dev
  createNamespace: true
  container:
    image:
      repository: ghcr.io/open-feature/flagd
      tag: v0.17.0
    imagePullPolicy: IfNotPresent
    resources:
      limits:
        cpu: 500m
        memory: 256Mi
        ephemeral-storage: 1Gi
      requests:
        cpu: 50m
        memory: 64Mi
    securityContext:
      readOnlyRootFilesystem: true
      allowPrivilegeEscalation: false
      capabilities:
        drop:
          - ALL
    env:
      variables:
        - name: AWS_REGION
          value: us-east-1
        - name: FLAG_REGION
          configMapKeyRef:
            name: flagd-region
            key: region
      secrets:
        - name: AZURE_STORAGE_KEY
          secretRef:
            name: azure-storage
            key: key
    volumeMounts:
      - name: scratch
        mountPath: /tmp/scratch
        emptyDir: {}
    startupProbe:
      httpGet:
        path: /readyz
        port: management
      failureThreshold: 30
      periodSeconds: 2
  pod:
    imagePullSecrets:
      - registry-mirror
    priorityClassName: system-cluster-critical
    annotations:
      sidecar.istio.io/inject: "false"
    labels:
      team: platform
    securityContext:
      runAsNonRoot: true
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
    volumes:
      - name: cache
        ephemeral:
          volumeClaimTemplate:
            metadata:
              labels:
                cost-center: platform
            spec:
              accessModes:
                - ReadWriteOnce
              resources:
                requests:
                  storage: 1Gi
    initContainers:
      - name: wait-for-dns
        image:
          repo: busybox
          tag: "1.37"
        command:
          - sh
          - -c
          - nslookup kubernetes.default.svc.cluster.local
  availability:
    replicas: 2
    horizontalPodAutoscaling:
      enabled: true
      maxReplicas: 6
      targetCpuUtilizationPercent: 70
      targetMemoryUtilization: 200Mi
    strategy:
      type: RollingUpdate
      maxUnavailable: 0
      maxSurge: 1
    podDisruptionBudget:
      enabled: true
      maxUnavailable: 1
    minReadySeconds: 5
    revisionHistoryLimit: 5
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
  serviceAccount:
    annotations:
      eks.amazonaws.com/role-arn: arn:aws:iam::123456789012:role/flagd-dev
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
| `spec.container` | `KubernetesFlagdContainer` |  |  |  |
| `spec.container.image` | `KubernetesFlagdImage` |  |  |  |
| `spec.container.image.repository` | `string` |  | `ghcr.io/open-feature/flagd` |  |
| `spec.container.image.tag` | `string` |  | `v0.17.0` |  |
| `spec.container.image.fips` | `bool` |  |  |  |
| `spec.container.imagePullPolicy` | `string` |  |  |  |
| `spec.container.workingDir` | `string` |  |  |  |
| `spec.container.env` | [`ContainerEnv`](../../../_docs/types/dev.planton.kubernetes.ContainerEnv.md) |  |  |  |
| `spec.container.resources` | [`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `spec.container.resizePolicy` | [`[]KubernetesCoreV1ApiContainerResizePolicy`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiContainerResizePolicy.md) |  |  |  |
| `spec.container.restartPolicy` | `string` |  |  |  |
| `spec.container.restartPolicyRules` | [`[]KubernetesCoreV1ApiContainerRestartRule`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRule.md) |  |  |  |
| `spec.container.volumeMounts` | [`[]VolumeMount`](../../../_docs/types/dev.planton.kubernetes.VolumeMount.md) |  |  |  |
| `spec.container.volumeDevices` | [`[]KubernetesCoreV1ApiVolumeDevice`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiVolumeDevice.md) |  |  |  |
| `spec.container.livenessProbe` | [`KubernetesCoreV1ApiProbe`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `spec.container.readinessProbe` | [`KubernetesCoreV1ApiProbe`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `spec.container.startupProbe` | [`KubernetesCoreV1ApiProbe`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `spec.container.lifecycle` | [`KubernetesCoreV1ApiLifecycle`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLifecycle.md) |  |  |  |
| `spec.container.terminationMessagePath` | `string` |  |  |  |
| `spec.container.terminationMessagePolicy` | `string` |  |  |  |
| `spec.container.securityContext` | [`KubernetesCoreV1ApiSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `spec.container.stdin` | `bool` |  |  |  |
| `spec.container.stdinOnce` | `bool` |  |  |  |
| `spec.container.tty` | `bool` |  |  |  |
| `spec.pod` | [`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) |  |  |  |
| `spec.availability` | `KubernetesFlagdAvailability` |  |  |  |
| `spec.availability.replicas` | `int32` |  |  |  |
| `spec.availability.horizontalPodAutoscaling` | `KubernetesFlagdHpa` |  |  |  |
| `spec.availability.horizontalPodAutoscaling.enabled` | `bool` |  |  |  |
| `spec.availability.horizontalPodAutoscaling.maxReplicas` | `int32` |  |  |  |
| `spec.availability.horizontalPodAutoscaling.targetCpuUtilizationPercent` | `int32` |  |  |  |
| `spec.availability.horizontalPodAutoscaling.targetMemoryUtilization` | `string` |  |  |  |
| `spec.availability.strategy` | `KubernetesFlagdStrategy` |  |  |  |
| `spec.availability.strategy.type` | `string` |  |  |  |
| `spec.availability.strategy.maxUnavailable` | `string` |  |  |  |
| `spec.availability.strategy.maxSurge` | `string` |  |  |  |
| `spec.availability.podDisruptionBudget` | `KubernetesFlagdPodDisruptionBudget` |  |  |  |
| `spec.availability.podDisruptionBudget.enabled` | `bool` |  |  |  |
| `spec.availability.podDisruptionBudget.minAvailable` | `string` |  |  |  |
| `spec.availability.podDisruptionBudget.maxUnavailable` | `string` |  |  |  |
| `spec.availability.minReadySeconds` | `int32` |  |  |  |
| `spec.availability.revisionHistoryLimit` | `int32` |  |  |  |
| `spec.availability.progressDeadlineSeconds` | `int32` |  |  |  |
| `spec.availability.paused` | `bool` |  |  |  |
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
| `spec.sources[].grpc.caCertSecret` | [`KubernetesSecretKey`](../../../_docs/types/dev.planton.kubernetes.KubernetesSecretKey.md) |  |  |  |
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
| `spec.telemetry.otelCaCertSecret` | [`KubernetesSecretKey`](../../../_docs/types/dev.planton.kubernetes.KubernetesSecretKey.md) |  |  |  |
| `spec.telemetry.otelClientTlsSecretName` | `string` |  |  |  |
| `spec.telemetry.otelReloadInterval` | `string` |  |  |  |
| `spec.limits` | `KubernetesFlagdLimits` |  |  |  |
| `spec.limits.maxRequestBodyBytes` | `int64` |  | `1000000` |  |
| `spec.limits.maxRequestHeaderBytes` | `int64` |  | `1000000` |  |
| `spec.serviceAccount` | `KubernetesFlagdServiceAccount` |  |  |  |
| `spec.serviceAccount.annotations` | `map<string, string>` |  |  |  |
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
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.createNamespace

`bool`

When true, the namespace is created (with the standard Planton
governance labels) before installing and deleted with the resource.
When false, the namespace must already exist.

### spec.container

`KubernetesFlagdContainer`

The flagd container: flagd's image, and every Kubernetes Container
setting at Kubernetes' own key. flagd's name, arguments and ports are the
module's, built from the settings below.

### spec.container.image

`KubernetesFlagdImage`

flagd's image. Unset, Planton's pinned flagd release runs.

### spec.container.image.repository

`string` · optional (explicit presence)

Image repository.

- default: `ghcr.io/open-feature/flagd`

### spec.container.image.tag

`string` · optional (explicit presence)

Image tag (a flagd release, e.g. "v0.17.0").

- default: `v0.17.0`

### spec.container.image.fips

`bool`

Run the FIPS 140-3 build (the module appends `-fips` to the tag).

### spec.container.imagePullPolicy

`string` · optional (explicit presence)

Image pull policy. One of Always, Never, IfNotPresent. Defaults to Always
if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated.
More info:
https://kubernetes.io/docs/concepts/containers/images#updating-images

- rule: {"string":{"in":["Always","Never","IfNotPresent"]}}

### spec.container.workingDir

`string`

Container's working directory. If not specified, the container runtime's
default will be used, which might be configured in the container image.
Cannot be updated.

### spec.container.env

[`ContainerEnv`](../../../_docs/types/dev.planton.kubernetes.ContainerEnv.md)

Variables named FLAGD_* override flagd's own settings and are refused
here (use the typed fields). An S3 source reads AWS_REGION and its
credentials from here; an Azure Blob source needs AZURE_STORAGE_ACCOUNT,
or flagd fails to start.

Its fields are described once, on the [ContainerEnv](../../../_docs/types/dev.planton.kubernetes.ContainerEnv.md) page.

- rule: FLAGD_* variables override flagd's own settings; use the typed fields instead.

### spec.container.resources

[`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

Compute Resources required by this container. Cannot be updated. More info:
https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/

Unset, flagd runs with the sizing this field declares (requests 50m CPU
and 64Mi memory, limits 500m and 256Mi): flagd holds every flag in memory,
and these suit hundreds of flags at moderate traffic.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### spec.container.resizePolicy

[`[]KubernetesCoreV1ApiContainerResizePolicy`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiContainerResizePolicy.md)

Resources resize policy for the container. This field cannot be set on
ephemeral containers.

Requires the InPlacePodVerticalScaling feature gate on the cluster; a
cluster without it drops this field from the pod.

Its fields are described once, on the [[]KubernetesCoreV1ApiContainerResizePolicy](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiContainerResizePolicy.md) page.

### spec.container.restartPolicy

`string` · optional (explicit presence)

`restartPolicy` defines the restart behavior of individual containers in a
pod. This overrides the pod-level restart policy. When this field is not
specified, the restart behavior is defined by the Pod's restart policy and
the container type. Additionally, setting the RestartPolicy as "Always" for
the init container will have the following effect: this init container will
be continually restarted on exit until all regular containers have
terminated. Once all regular containers have completed, all init containers
with restartPolicy "Always" will be shut down. This lifecycle differs from
normal init containers and is often referred to as a "sidecar" container.
Although this init container still starts in the init container sequence,
it does not wait for the container to complete before proceeding to the
next init container. Instead, the next init container starts immediately
after this init container is started, or after any startupProbe has
successfully completed.

- rule: {"string":{"in":["Always","Never","OnFailure"]}}

### spec.container.restartPolicyRules

[`[]KubernetesCoreV1ApiContainerRestartRule`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRule.md)

Represents a list of rules to be checked to determine if the container
should be restarted on exit. The rules are evaluated in order. Once a rule
matches a container exit condition, the remaining rules are ignored. If no
rule matches the container exit condition, the Container-level restart
policy determines the whether the container is restarted or not.
Constraints on the rules: - At most 20 rules are allowed. - Rules can have
the same action. - Identical rules are not forbidden in validations. When
rules are specified, container MUST set RestartPolicy explicitly even it if
matches the Pod's RestartPolicy.

Requires the ContainerRestartRules feature gate on the cluster; a cluster
without it drops this field from the pod.

Its fields are described once, on the [[]KubernetesCoreV1ApiContainerRestartRule](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRule.md) page.

### spec.container.volumeMounts

[`[]VolumeMount`](../../../_docs/types/dev.planton.kubernetes.VolumeMount.md)

flagd mounts its own sources, CA certificates and TLS Secrets under the
volume names `source-<n>`, `grpc-ca-<n>`, `server-tls`, `otel-ca` and
`otel-tls`; a mount here takes any other name.

Its fields are described once, on the [[]VolumeMount](../../../_docs/types/dev.planton.kubernetes.VolumeMount.md) page.

- rule: flagd mounts its own volumes as source-<n>, grpc-ca-<n>, server-tls, otel-ca and otel-tls; give this mount another name.
- rule: a volume mount takes at most one source (configMap, secret, hostPath, emptyDir, pvc, serviceAccountToken, clusterTrustBundle or podCertificate)

### spec.container.volumeDevices

[`[]KubernetesCoreV1ApiVolumeDevice`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiVolumeDevice.md)

volumeDevices is the list of block devices to be used by the container.

Its fields are described once, on the [[]KubernetesCoreV1ApiVolumeDevice](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiVolumeDevice.md) page.

### spec.container.livenessProbe

[`KubernetesCoreV1ApiProbe`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Periodic probe of container liveness. Container will be restarted if the
probe fails. Cannot be updated. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

Unset, flagd's own check runs: GET /healthz on the management port.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### spec.container.readinessProbe

[`KubernetesCoreV1ApiProbe`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Periodic probe of container service readiness. Container will be removed
from service endpoints if the probe fails. Cannot be updated. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

Unset, flagd's own check runs: GET /readyz on the management port, which
answers ready only once every source has synced.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### spec.container.startupProbe

[`KubernetesCoreV1ApiProbe`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

`startupProbe` indicates that the Pod has successfully initialized. If
specified, no other probes are executed until this completes successfully.
If this probe fails, the Pod will be restarted, just as if the
livenessProbe failed. This can be used to provide different probe
parameters at the beginning of a Pod's lifecycle, when it might take a long
time to load data or warm a cache, than during steady-state operation. This
cannot be updated. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

Its fields are described once, on the [KubernetesCoreV1ApiProbe](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### spec.container.lifecycle

[`KubernetesCoreV1ApiLifecycle`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLifecycle.md)

Actions that the management system should take in response to container
lifecycle events. Cannot be updated.

Its fields are described once, on the [KubernetesCoreV1ApiLifecycle](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLifecycle.md) page.

### spec.container.terminationMessagePath

`string`

Optional: Path at which the file to which the container's termination
message will be written is mounted into the container's filesystem. Message
written is intended to be brief final status, such as an assertion failure
message. Will be truncated by the node if greater than 4096 bytes. The
total message length across all containers will be limited to 12kb.
Defaults to /dev/termination-log. Cannot be updated.

### spec.container.terminationMessagePolicy

`string` · optional (explicit presence)

Indicate how the termination message should be populated. File will use the
contents of terminationMessagePath to populate the container status message
on both success and failure. FallbackToLogsOnError will use the last chunk
of container log output if the termination message file is empty and the
container exited with an error. The log output is limited to 2048 bytes or
80 lines, whichever is smaller. Defaults to File. Cannot be updated.

- rule: {"string":{"in":["File","FallbackToLogsOnError"]}}

### spec.container.securityContext

[`KubernetesCoreV1ApiSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

`securityContext` defines the security options the container should be run
with. If set, the fields of SecurityContext override the equivalent fields
of PodSecurityContext. More info:
https://kubernetes.io/docs/tasks/configure-pod-container/security-context/

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### spec.container.stdin

`bool`

Whether this container should allocate a buffer for stdin in the container
runtime. If this is not set, reads from stdin in the container will always
result in EOF. Default is false.

### spec.container.stdinOnce

`bool`

Whether the container runtime should close the stdin channel after it has
been opened by a single attach. When stdin is true the stdin stream will
remain open across multiple attach sessions. If stdinOnce is set to true,
stdin is opened on container start, is empty until the first client
attaches to stdin, and then remains open and accepts data until the client
disconnects, at which time stdin is closed and remains closed until the
container is restarted. If this flag is false, a container processes that
reads from stdin will never receive an EOF. Default is false.

### spec.container.tty

`bool`

Whether this container should allocate a TTY for itself, also requires
'stdin' to be true. Default is false.

### spec.pod

[`WorkloadPod`](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md)

flagd's pod: Kubernetes' own PodSpec under its own keys (scheduling,
security context, priority, DNS, init containers, extra volumes and the
rest), with the workload kinds' envelope: `serviceAccount` (an existing
account to run as; unset, the module creates flagd's own, see
`service_account`), `imagePullSecrets`, `imageRegistries`,
`secretDelivery`, and the pod's `labels` and `annotations`. The same
message a KubernetesDeployment's pod is, so a pod written for one pastes
into the other.

Its fields are described once, on the [WorkloadPod](../../../_docs/types/dev.planton.kubernetes.WorkloadPod.md) page.

- rule: flagd mounts its own volumes as source-<n>, grpc-ca-<n>, server-tls, otel-ca and otel-tls; give this volume another name.

### spec.availability

`KubernetesFlagdAvailability`

How many flagd pods run, how they scale, how updates roll out, and how
many must survive disruptions. flagd is stateless (every replica reads
the same sources), so replicas add availability and evaluation
throughput.

### spec.availability.replicas

`int32` · optional (explicit presence)

Desired replica count. Set, it is the size every apply holds the
Deployment to. With `horizontal_pod_autoscaling` enabled, it is the
autoscaler's floor instead (1 when unset): the HPA owns the live count
and an apply never resets it. Unset without the inline autoscaler, the
size is left to Kubernetes or to an external autoscaler: it starts with
1 pod, and an apply never changes the live count.

- rule: {"int32":{"lte":50,"gte":0}}

### spec.availability.horizontalPodAutoscaling

`KubernetesFlagdHpa`

Horizontal pod autoscaling on CPU and/or memory utilization. When
enabled, the module manages an HPA with `replicas` as the floor and
`max_replicas` as the ceiling.

- rule: When autoscaling is enabled, set max_replicas and at least one of target_cpu_utilization_percent or target_memory_utilization

### spec.availability.horizontalPodAutoscaling.enabled

`bool`

Enables the autoscaler.

### spec.availability.horizontalPodAutoscaling.maxReplicas

`int32`

Maximum replicas the autoscaler may scale to. Required when enabled;
must be at least the availability replica floor.

### spec.availability.horizontalPodAutoscaling.targetCpuUtilizationPercent

`int32` · optional (explicit presence)

Target average CPU utilization percentage across replicas (e.g. 80).

- rule: {"int32":{"lte":100,"gte":1}}

### spec.availability.horizontalPodAutoscaling.targetMemoryUtilization

`string`

Target average memory utilization as an absolute quantity per pod (e.g.
"200Mi").

- rule: Target memory utilization must be a Kubernetes quantity (e.g. "200Mi")

### spec.availability.strategy

`KubernetesFlagdStrategy`

How updates replace pods. Omit for the Kubernetes default
(RollingUpdate, 25% surge / 25% unavailable).

- rule: max_unavailable and max_surge cannot both be 0; the rollout would be unable to make progress

### spec.availability.strategy.type

`string`

"RollingUpdate" (default) replaces pods gradually per
max_surge/max_unavailable; "Recreate" kills every old pod before
starting new ones.

- rule: Strategy type must be either "RollingUpdate" or "Recreate"

### spec.availability.strategy.maxUnavailable

`string`

Maximum pods below the desired count during a rolling update: a number
(0) or a percentage ("25%"). Ignored for Recreate.

### spec.availability.strategy.maxSurge

`string`

Maximum pods above the desired count during a rolling update: a number
(1) or a percentage ("25%"). Ignored for Recreate.

### spec.availability.podDisruptionBudget

`KubernetesFlagdPodDisruptionBudget`

PodDisruptionBudget guarding availability during voluntary disruptions
(node drains, cluster upgrades). It only protects availability when
more than one replica runs.

- rule: A PodDisruptionBudget takes either min_available or max_unavailable, not both.

### spec.availability.podDisruptionBudget.enabled

`bool`

Enables PDB creation.

### spec.availability.podDisruptionBudget.minAvailable

`string`

Minimum pods that must stay available: a number (1) or a percentage
("50%"). With max_unavailable also empty the budget keeps 1, which with
a single replica blocks every voluntary eviction (node drains wait), so
pair the budget with two or more replicas.

- rule: min_available must be a non-negative integer or a percentage up to 100%, such as 50%.

### spec.availability.podDisruptionBudget.maxUnavailable

`string`

Maximum pods that may be unavailable: a number or a percentage.
Mutually exclusive with min_available.

- rule: max_unavailable must be a non-negative integer or a percentage up to 100%, such as 25%.

### spec.availability.minReadySeconds

`int32` · optional (explicit presence)

Seconds a new pod must stay ready before it counts as available during
rollouts.

- rule: {"int32":{"gte":0}}

### spec.availability.revisionHistoryLimit

`int32` · optional (explicit presence)

How many old ReplicaSets are retained for rollback. Kubernetes defaults
to 10; 0 disables rollback entirely.

- rule: {"int32":{"gte":0}}

### spec.availability.progressDeadlineSeconds

`int32` · optional (explicit presence)

Seconds a rollout may make no progress before it is marked failed.
Kubernetes defaults to 600.

- rule: {"int32":{"gte":1}}

### spec.availability.paused

`bool`

Pauses rollouts: spec changes accumulate without creating new pods
until unpaused.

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
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesFlagdFlagFile, name: <that resource's name>, fieldPath: status.outputs.config_map_name}}

### spec.sources[].configMap.key

`string | valueFrom` · required

ConfigMap data key holding the flag definitions; it must end in .json,
.yaml or .yml (flagd picks the parser from the extension). Accepts a
literal or a reference to the same KubernetesFlagdFlagFile (its
rendered key, `flags.flagd.json` unless the flag file says otherwise).

- references: KubernetesFlagdFlagFile (`status.outputs.key`)
- rule: The key must end in .json, .yaml or .yml.
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesFlagdFlagFile, name: <that resource's name>, fieldPath: status.outputs.key}}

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

[`KubernetesSecretKey`](../../../_docs/types/dev.planton.kubernetes.KubernetesSecretKey.md)

CA certificate for the TLS connection, read from an existing Secret in
flagd's namespace (mounted into the pod). Empty = the system trust
store.

Its fields are described once, on the [KubernetesSecretKey](../../../_docs/types/dev.planton.kubernetes.KubernetesSecretKey.md) page.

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

[`KubernetesSecretKey`](../../../_docs/types/dev.planton.kubernetes.KubernetesSecretKey.md)

CA certificate the collector's TLS certificate is verified against,
read from an existing Secret in flagd's namespace (mounted into the
pod). Empty = the system trust store.

Its fields are described once, on the [KubernetesSecretKey](../../../_docs/types/dev.planton.kubernetes.KubernetesSecretKey.md) page.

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

### spec.serviceAccount

`KubernetesFlagdServiceAccount`

The ServiceAccount the module creates for flagd when `pod.serviceAccount`
names none. flagd runs as its own account, never `default`, because a
`feature_flag` source reads FeatureFlag resources through a Role bound to
it; with `pod.serviceAccount` set, that Role binds to the named account
instead.

### spec.serviceAccount.annotations

`map<string, string>`

Annotations on the ServiceAccount the module creates - the cloud
workload-identity seam for the GCS, S3 and Azure Blob sources.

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

- `spec.service_account.annotations_only_when_created`: service_account.annotations apply to the account the module creates; with pod.serviceAccount set, annotate that account instead.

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
| `spec.container.volumeMounts[].clusterTrustBundle.name` | KubernetesAgentSubstrate | `status.outputs.api_trust_bundle_name` |
| `spec.pod.serviceAccount` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.pod.imagePullSecrets` | KubernetesSecret | `spec.name` |
| `spec.pod.secretDelivery.externalSecret.store.secretStore.name` | KubernetesSecretStore | `status.outputs.store_name` |
| `spec.pod.secretDelivery.externalSecret.store.clusterSecretStore.name` | KubernetesClusterSecretStore | `status.outputs.store_name` |
| `spec.pod.initContainers[].volumeMounts[].clusterTrustBundle.name` | KubernetesAgentSubstrate | `status.outputs.api_trust_bundle_name` |
| `spec.pod.volumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.pod.volumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.pod.volumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.pod.volumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.pod.volumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.pod.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |
| `spec.sources[].configMap.configMapName` | KubernetesFlagdFlagFile | `status.outputs.config_map_name` |
| `spec.sources[].configMap.key` | KubernetesFlagdFlagFile | `status.outputs.key` |

## See Also

- [Overview](../README.md)
