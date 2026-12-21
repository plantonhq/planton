# ContainerResources

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ContainerResources` -- described once here; every kind that holds it links to this page.

**ContainerResources** specifies the CPU and memory resources for a container.
It allows you to define resource limits and requests to manage resource allocation and ensure optimal performance.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `limits` | [`CpuMemory`](dev.planton.kubernetes.CpuMemory.md) |  |  |  |
| `requests` | [`CpuMemory`](dev.planton.kubernetes.CpuMemory.md) |  |  |  |

## Field Details

### limits

[`CpuMemory`](dev.planton.kubernetes.CpuMemory.md)

The resource limits for the container.
Specify the maximum amount of CPU and memory that the container can use.

Its fields are described once, on the [CpuMemory](dev.planton.kubernetes.CpuMemory.md) page.

### requests

[`CpuMemory`](dev.planton.kubernetes.CpuMemory.md)

The resource requests for the container.
Specify the minimum amount of CPU and memory that the container is guaranteed.

Its fields are described once, on the [CpuMemory](dev.planton.kubernetes.CpuMemory.md) page.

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
