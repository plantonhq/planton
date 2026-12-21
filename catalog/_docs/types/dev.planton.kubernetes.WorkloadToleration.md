# WorkloadToleration

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.WorkloadToleration` -- described once here; every kind that holds it links to this page.

**WorkloadToleration** permits scheduling onto nodes carrying a matching taint.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `key` | `string` |  |  |  |
| `operator` | `string` |  |  |  |
| `value` | `string` |  |  |  |
| `effect` | `string` |  |  |  |
| `tolerationSeconds` | `int64` |  |  |  |

## Field Details

### key

`string`

Taint key to tolerate. Empty key with operator "Exists" tolerates every taint.

### operator

`string`

How key/value match: "Equal" (default — value must match too) or "Exists"
(key presence alone matches).

- rule: Toleration operator must be either "Equal" or "Exists"

### value

`string`

Taint value to match when operator is "Equal".

### effect

`string`

Which taint effect is tolerated: "NoSchedule", "PreferNoSchedule", or
"NoExecute". Empty tolerates all effects for the key.

- rule: Toleration effect must be one of "NoSchedule", "PreferNoSchedule", or "NoExecute"

### tolerationSeconds

`int64` · optional (explicit presence)

For "NoExecute" taints only: how many seconds already-running pods stay bound
after the taint appears. Unset means tolerate forever.

## Used By

- KubernetesAgentSandboxController
- KubernetesAgentSubstrate
- KubernetesAirflow
- KubernetesAltinityOperator
- KubernetesArgoWorkflows
- KubernetesArgocd
- KubernetesCertManager
- KubernetesClickHouse
- KubernetesCloudNativePgOperator
- KubernetesClusterAutoscaler
- KubernetesCnpgBarmanCloudPlugin
- KubernetesExternalDns
- KubernetesExternalSecretsOperator
- KubernetesFlinkDeployment
- KubernetesFlinkOperator
- KubernetesGatekeeper
- KubernetesGhaRunnerScaleSetController
- KubernetesGrafana
- KubernetesHarbor
- KubernetesIngressNginx
- KubernetesIstio
- KubernetesKafka
- KubernetesKafkaConnect
- KubernetesKafkaMirrorMaker2
- KubernetesKafkaUi
- KubernetesKarapace
- KubernetesKarpenter
- KubernetesKeda
- KubernetesKeycloak
- KubernetesKeycloakOperator
- KubernetesKubePrometheusStack
- KubernetesKyverno
- KubernetesLocust
- KubernetesLoki
- KubernetesMetricsServer
- KubernetesMlflow
- KubernetesMysql
- KubernetesNats
- KubernetesNeo4j
- KubernetesOpenBao
- KubernetesOpenFga
- KubernetesOpenSearch
- KubernetesOpenSearchOperator
- KubernetesOtelOperator
- KubernetesPerconaMysqlOperator
- KubernetesPlantonOperator
- KubernetesPlantonPlatform
- KubernetesPlantonRunner
- KubernetesPostgres
- KubernetesQdrant
- KubernetesRabbitMq
- KubernetesRabbitMqOperator
- KubernetesRayCluster
- KubernetesSignoz
- KubernetesSolr
- KubernetesSolrOperator
- KubernetesSparkOperator
- KubernetesStrimziKafkaOperator
- KubernetesSuperset
- KubernetesTekton
- KubernetesTektonOperator
- KubernetesTempo
- KubernetesTemporal
- KubernetesTrino
- KubernetesValkey
- KubernetesVelero
