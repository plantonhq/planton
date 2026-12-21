# ServiceAccountTokenVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ServiceAccountTokenVolumeSource` -- described once here; every kind that holds it links to this page.

ServiceAccountTokenVolumeSource mounts a projected ServiceAccount token.
The kubelet requests a token for the pod's ServiceAccount, bound to the
requested audience, writes it into the volume, and rotates it automatically
before expiry. The token also becomes invalid when the pod or the
ServiceAccount is deleted.

This is the standard way to give a workload a short-lived, audience-scoped
identity credential without storing any secret: the receiving service
verifies the token with the cluster (TokenReview) or against the cluster's
OIDC discovery documents.

The token is projected through the Kubernetes "projected" volume type and
is always mounted read-only.

Example:
  volumeMounts:
    - name: control-plane-identity
      mountPath: /var/run/secrets/tokens
      readOnly: true
      serviceAccountToken:
        audience: my-control-plane
        expirationSeconds: 3600
        path: token

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `audience` | `string` | yes |  |  |
| `expirationSeconds` | `int64` |  |  |  |
| `path` | `string` |  |  |  |

## Field Details

### audience

`string` · required

Intended audience of the token. The receiving service must identify
itself with this audience when verifying the token; a token minted for a
different audience is rejected. Required: an audience-less token would be
replayable against any service in the cluster.

- rule: {"required":true}

### expirationSeconds

`int64`

Requested lifetime of the token in seconds. The kubelet starts rotating
the token when it passes 80% of its lifetime or 24 hours, whichever is
shorter. Defaults to 3600 (1 hour). The Kubernetes API enforces a
minimum of 600 (10 minutes).

- rule: Expiration must be at least 600 seconds (the Kubernetes API minimum)

### path

`string`

Filename for the token relative to the mount path.
Defaults to "token".

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesOtelCollector
- KubernetesStatefulSet
