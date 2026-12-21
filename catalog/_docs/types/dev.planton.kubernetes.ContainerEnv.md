# ContainerEnv

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ContainerEnv` -- described once here; every kind that holds it links to this page.

**ContainerEnv** groups all environment configuration for a container.

Environment variables are separated into non-sensitive `variables`, written into the pod
spec, and sensitive `secrets`, which the module keeps in a Kubernetes Secret the container
reads by reference and which on Planton hold only managed secret references. The `env_from`
field supports bulk import of all keys from ConfigMaps or Secrets.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `variables` | [`[]EnvVar`](dev.planton.kubernetes.EnvVar.md) (no secrets: use `secrets`) |  |  |  |
| `secrets` | [`[]SecretEnvVar`](dev.planton.kubernetes.SecretEnvVar.md) |  |  |  |
| `envFrom` | [`[]EnvFromSource`](dev.planton.kubernetes.EnvFromSource.md) |  |  |  |

## Field Details

### variables

[`[]EnvVar`](dev.planton.kubernetes.EnvVar.md) · no secrets

Individual environment variables (non-sensitive). Their values are
written into the pod spec, where anyone who can read the workload sees
them; a secret belongs in `secrets`, which the module keeps in a
Kubernetes Secret the container reads by reference.

Its fields are described once, on the [[]EnvVar](dev.planton.kubernetes.EnvVar.md) page.

- secrets: this value is stored where anyone who can view the resource reads it, so a secret reference (`$secret/...`) here is refused -- put a secret in `secrets`, which keeps it in a secret store the workload reads by reference
### secrets

[`[]SecretEnvVar`](dev.planton.kubernetes.SecretEnvVar.md)

Individual secret environment variables (sensitive).

Its fields are described once, on the [[]SecretEnvVar](dev.planton.kubernetes.SecretEnvVar.md) page.

### envFrom

[`[]EnvFromSource`](dev.planton.kubernetes.EnvFromSource.md)

Bulk import of environment variables from ConfigMaps or Secrets.

Its fields are described once, on the [[]EnvFromSource](dev.planton.kubernetes.EnvFromSource.md) page.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
- KubernetesStigmer
