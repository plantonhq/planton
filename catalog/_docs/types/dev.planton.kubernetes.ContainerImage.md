# ContainerImage

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ContainerImage` -- described once here; every kind that holds it links to this page.

**ContainerImage** represents the container image information.
It includes the repository, tag, and optional image pull secret for private registries.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `repo` | `string` |  |  |  |
| `tag` | `string` |  |  |  |
| `pullSecretName` | `string` |  |  |  |

## Field Details

### repo

`string`

The repository of the image (e.g., "gcr.io/project/image").

### tag

`string`

The tag of the image (e.g., "latest" or "1.0.0").

### pullSecretName

`string`

The name of the image pull secret for private image repositories.

## Used By

- KubernetesAgentSandboxController
- KubernetesAltinityOperator
- KubernetesClickHouse
- KubernetesGatekeeper
- KubernetesGhaRunnerScaleSetController
- KubernetesGrafana
- KubernetesNats
- KubernetesOpenBao
- KubernetesOpenSearch
- KubernetesRabbitMq
- KubernetesRabbitMqOperator
- KubernetesTektonOperator
- KubernetesTemporal
