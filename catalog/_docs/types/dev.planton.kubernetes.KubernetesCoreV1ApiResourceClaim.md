# KubernetesCoreV1ApiResourceClaim

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiResourceClaim` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiResourceClaim references one entry in
PodSpec.ResourceClaims.

Faithful to upstream core/v1 ResourceClaim.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `request` | `string` |  |  |  |

## Field Details

### name

`string` · required

`name` must match the name of one entry in pod.spec.resourceClaims of the
Pod where this field is used. It makes that resource available inside a
container.

- rule: {"string":{"minLen":"1"}}

### request

`string`

`request` is the name chosen for a request in the referenced claim. If
empty, everything from the claim is made available, otherwise only the
result of this request.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxController
- KubernetesAgentSandboxTemplate
- KubernetesAgentSubstrate
- KubernetesAgentSubstrateWorkerPool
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
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesExternalDns
- KubernetesExternalSecretsOperator
- KubernetesFlagd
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
- KubernetesJob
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
- KubernetesMongodb
- KubernetesMongodbClusterSync
- KubernetesMysql
- KubernetesNats
- KubernetesNeo4j
- KubernetesOpenBao
- KubernetesOpenFga
- KubernetesOpenSearch
- KubernetesOpenSearchOperator
- KubernetesOtelCollector
- KubernetesOtelOperator
- KubernetesPerconaMongoOperator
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
- KubernetesStatefulSet
- KubernetesStigmer
- KubernetesStrimziKafkaOperator
- KubernetesSuperset
- KubernetesTektonOperator
- KubernetesTempo
- KubernetesTemporal
- KubernetesTrino
- KubernetesValkey
- KubernetesVelero
