# KubernetesIstioBaseCrds

Installs the **Istio CRDs** (the `istio/base` Custom Resource Definitions) on a target
Kubernetes cluster — **CRDs only, no istiod and no controller**.

## When NOT to Use This

**If you want a running mesh, use KubernetesIstio instead.** That component installs the
same CRDs itself, so a cluster needs only one of the two.

## When to Use This

This is the lightweight prerequisite for the typed Istio API kinds on clusters that
use the Istio policy/config APIs **without running a mesh**:

- `KubernetesDestinationRule`
- `KubernetesServiceEntry`
- `KubernetesPeerAuthentication`
- `KubernetesRequestAuthentication`
- `KubernetesAuthorizationPolicy`
- `KubernetesTelemetry`
- `KubernetesEnvoyFilter`

Those kinds only need the CRDs present so their objects can be applied and server-side
validated — they do not need a control plane. Each declares this kind as its
prerequisite. It is the Istio analog of `KubernetesGatewayApiCrds` for the Gateway API
family.

## Upgrade Path to a Full Mesh

When a mesh is later wanted on a CRDs-only cluster:

1. Deploy `KubernetesIstio`. It takes over the CRDs that are already there, on both
   engines, and owns them from then on.
2. Destroy this component. Its CRDs stay on the cluster, so the mesh keeps running.

Don't redeploy this component while a newer mesh runs: it would put the CRDs back to its
own pinned version.

If you destroy the mesh, its CRDs go with it. A cluster that still needs them needs this
component deployed again.

## Destroying Keeps the CRDs

Destroying this component leaves the CRDs on the cluster. Deleting a CRD deletes every
object of that kind in the whole cluster, whoever created it. When you are sure nothing
uses them, remove them by hand:

```sh
kubectl get crd -o name | grep 'istio\.io$' | xargs kubectl delete
```

## Why There Is No `version` Field

The installed CRD schema is **pinned** to the Istio version the typed SDK was generated
against. The typed custom resources are frozen to that schema, so a user-selectable CRD
version would be incoherent — a mismatched CRD set would silently prune or reject
fields. The pin is a build-time constant in both IaC modules, moved in lockstep with the
SDK pin.

The pin is always an exact release **tag** (e.g. `1.30.3`), never a release branch: a
branch ref moves as patches land, so the same deployed resource would install different
CRD schemas at different times — tag pinning keeps installs reproducible and exactly
matched to the generated SDK.

## Example

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesIstioBaseCrds
metadata:
  name: my-istio-base-crds
spec: {}
```

## What Gets Installed

The upstream `istio/base` `crd-all.gen.yaml` bundle at the pinned tag, containing the
`networking.istio.io`, `security.istio.io`, and `telemetry.istio.io` (and related)
CustomResourceDefinitions.

## IaC

- **Pulumi**: applies the bundle via `yaml.NewConfigFile`, taking over CRDs that already
  exist and keeping them on destroy.
- **Terraform**: fetches the bundle via `http` and applies it with `kubectl_manifest`
  (server-side apply), with the same behavior.

Outputs: `installed_release`, `installed_manifest_url`.

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
