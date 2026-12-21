# WorkloadContainerImage

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.WorkloadContainerImage` -- described once here; every kind that holds it links to this page.

**WorkloadContainerImage** is a workload container's image reference, split into
repository, tag, and digest. A tag names a build; a digest is the build itself:
when both are set, Kubernetes pulls exactly the digest and the tag stays as the
readable name of what was built (`repo:tag@sha256:…`), so re-pushing the tag
never changes what a running workload pulls. (The DigitalOcean app image keeps
the two mutually exclusive because App Platform demands it; Kubernetes does
not.) It deliberately has no per-container pull-secret leaf: in
Kubernetes, pull secrets belong to the pod (`imagePullSecrets` on the PodSpec) and
apply to every container in it, so a private registry's login lives on
`WorkloadPod` — `image_registries` or `image_pull_secrets` — never on one container.
Kinds that render a chart's or operator's per-image pull secret use the shared
`ContainerImage` message instead; that leaf is that message's, not this one's.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `repo` | `string` |  |  |  |
| `tag` | `string` |  |  |  |
| `digest` | `string` |  |  |  |

## Field Details

### repo

`string`

The repository of the image (e.g. "nginx" or "ghcr.io/acme/checkout").

### tag

`string`

The tag of the image (e.g. "1.27.1"). Pin a version; "latest" cannot be rolled back.

### digest

`string`

The image's content digest ("sha256:" and 64 lowercase hex characters), when
the container runs one exact build. Kubernetes pulls by the digest and ignores
the tag; to run a different tag, clear the digest. A build Planton runs
stamps it, so a deployment runs the image the build produced.

- rule: Image digest must be "sha256:" followed by 64 lowercase hex characters

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
