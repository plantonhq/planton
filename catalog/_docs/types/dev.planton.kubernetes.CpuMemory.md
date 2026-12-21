# CpuMemory

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CpuMemory` -- described once here; every kind that holds it links to this page.

**CpuMemory** defines CPU and memory resource quantities for a container.
It is used to specify the limits and requests for CPU and memory resources.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `cpu` | `string` |  |  |  |
| `memory` | `string` |  |  |  |

## Field Details

### cpu

`string`

### memory

`string`

## Used By

- KubernetesAgentSandboxController
- KubernetesAgentSubstrate
- KubernetesAirflow
- KubernetesAltinityOperator
- KubernetesArgoWorkflows
- KubernetesArgocd
- KubernetesCertManager
- KubernetesCilium
- KubernetesClickHouse
- KubernetesCloudNativePgOperator
- KubernetesClusterAutoscaler
- KubernetesCnpgBarmanCloudPlugin
- KubernetesExternalDns
- KubernetesExternalSecretsOperator
- KubernetesFlinkDeployment
- KubernetesFlinkOperator
- KubernetesGatekeeper
- KubernetesGhaRunnerScaleSet
- KubernetesGhaRunnerScaleSetController
- KubernetesGoFeatureFlag
- KubernetesGrafana
- KubernetesHarbor
- KubernetesIngressNginx
- KubernetesIstio
- KubernetesJenkins
- KubernetesJupyterHub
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
- KubernetesKubeRayOperator
- KubernetesKyverno
- KubernetesLangfuse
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
- KubernetesOtelCollector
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
- KubernetesSeaweedFs
- KubernetesSignoz
- KubernetesSolr
- KubernetesSolrOperator
- KubernetesSparkOperator
- KubernetesStrimziKafkaOperator
- KubernetesSuperset
- KubernetesTektonOperator
- KubernetesTempo
- KubernetesTemporal
- KubernetesTrino
- KubernetesValkey
- KubernetesVelero
