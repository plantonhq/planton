# KubernetesCoreV1ApiToleration

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiToleration` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiToleration: The pod this Toleration is attached to
tolerates any taint that matches the triple <key,value,effect> using the
matching operator <operator>.

Faithful to upstream core/v1 Toleration.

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

`key` is the taint key that the toleration applies to. Empty means match
all taint keys. If the key is empty, operator must be Exists; this
combination means to match all values and all keys.

### operator

`string` · optional (explicit presence)

`operator` represents a key's relationship to the value. Valid operators
are Exists, Equal, Lt, and Gt. Defaults to Equal. Exists is equivalent to
wildcard for value, so that a pod can tolerate all taints of a particular
category. Lt and Gt perform numeric comparisons (requires feature gate
TaintTolerationComparisonOperators).

- rule: {"string":{"in":["Exists","Equal","Lt","Gt"]}}

### value

`string`

`value` is the taint value the toleration matches to. If the operator is
Exists, the value should be empty, otherwise just a regular string.

### effect

`string` · optional (explicit presence)

`effect` indicates the taint effect to match. Empty means match all taint
effects. When specified, allowed values are NoSchedule, PreferNoSchedule
and NoExecute.

- rule: {"string":{"in":["NoSchedule","PreferNoSchedule","NoExecute"]}}

### tolerationSeconds

`int64` · optional (explicit presence)

`tolerationSeconds` represents the period of time the toleration (which
must be of effect NoExecute, otherwise this field is ignored) tolerates the
taint. By default, it is not set, which means tolerate the taint forever
(do not evict). Zero and negative values will be treated as 0 (evict
immediately) by the system.

## Validation Rules

- `toleration.exists_takes_no_value`: A toleration with operator Exists matches any value, so it takes no value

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
- KubernetesFlinkDeployment
- KubernetesFlinkOperator
- KubernetesGatekeeper
- KubernetesGhaRunnerScaleSetController
- KubernetesGoFeatureFlag
- KubernetesGrafana
- KubernetesHarbor
- KubernetesIngressNginx
- KubernetesIstio
- KubernetesJob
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
- KubernetesSignoz
- KubernetesSolr
- KubernetesSolrOperator
- KubernetesSparkOperator
- KubernetesStatefulSet
- KubernetesStigmer
- KubernetesStrimziKafkaOperator
- KubernetesSuperset
- KubernetesTekton
- KubernetesTektonOperator
- KubernetesTempo
- KubernetesTemporal
- KubernetesTrino
- KubernetesValkey
- KubernetesVelero
