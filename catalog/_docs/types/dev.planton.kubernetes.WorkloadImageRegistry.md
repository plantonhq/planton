# WorkloadImageRegistry

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.WorkloadImageRegistry` -- described once here; every kind that holds it links to this page.

**WorkloadImageRegistry** is one image registry a workload pulls from and how it
logs in. Every entry lands in the same `<workload>-image-pull` Secret as one
docker-config `auths` record, keyed by `server` — which is why a server may appear
only once per workload. The kubelet matches an image reference to a login by that
server, so a pod may pull from several private registries with several entries.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `server` | `string` | yes |  |  |
| `username` | `string` | yes |  |  |
| `password` | `string` (sensitive) | yes |  |  |
| `email` | `string` |  |  |  |

## Field Details

### server

`string` · required

Registry host as it appears in the image reference — "ghcr.io", "quay.io",
"123456789012.dkr.ecr.us-east-1.amazonaws.com". Docker Hub's login is keyed by
"https://index.docker.io/v1/", the one exception to the bare-host rule.

- rule: {"required":true,"string":{"minLen":"1"}}

### username

`string` · required

Registry username — for GitHub Container Registry, the GitHub login of the token's owner.

- rule: {"required":true,"string":{"minLen":"1"}}

### password

`string` · required · sensitive

Password or access token for `username`. Never plaintext in a manifest: only a
`$secret/<slug>` reference to an organization secret is accepted, and the
runner resolves it inside your infrastructure at deploy time before the module
writes the Secret. Prefer a scoped read-only token (GHCR `read:packages`) over an
account password.

- rule: {"required":true,"string":{"minLen":"1"}}

### email

`string`

Optional email some registries record on the login; most ignore it.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
