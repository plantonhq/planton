# Kubernetes Kinds Run the kubectl Provider 3.0.3

**Date**: December 6, 2026
**Type**: Fix (provider upgrade; state upgrades one way)
**Components**: the 77 OpenTofu modules that require `alekc/kubectl`, `catalog/_providers/.terraform.lock.hcl`, `pkg/iac/tofu/generators` (the module generator for manifest-projection kinds)

## Summary

**Every OpenTofu module that applies Kubernetes objects through `kubectl_manifest` now runs alekc/kubectl 3.0.3,** and its constraint moves from `>= 2.0` to `>= 3.0.3, < 4.0`. An instance whose state was written by kubectl 3.x can deploy again, and state written by 2.x upgrades in place on its next apply.

## Why

The catalog's lock pinned 2.4.1 while the modules allowed `>= 2.0`. A run that does not read the lock (an older platform runner, the Terraform engine, a custom module) resolved the newest provider, 3.x, and wrote `kubectl_manifest` state at schema version 2. A run under the lock then refused that state: "Resource instance managed by newer provider version". That stopped every Kubernetes deploy through one Planton instance whose earlier release ran modules without their locks.

## What changed

- **The constraint** in all 77 `provider.tf` files and in the module generator is `>= 3.0.3, < 4.0`, the same shape as the `hashicorp/kubernetes` move to 3.x. The upper bound matters most for the Terraform engine, whose init does not read the lock: a future 4.x can't be picked up by default.
- **The lock** (`make lock-providers upgrade=kubectl`) records 3.0.3 for all five platforms, and every module's projection follows.
- **No module changed.** Every argument the catalog uses (`yaml_body`, `server_side_apply`, `force_conflicts`, always paired with server-side apply, `wait`, `wait_for_rollout`, `apply_only`, `delete_cascade`, `force_new`, `override_namespace`, `timeouts`) is unchanged in 3.x. None uses `yaml_incluster` or `live_manifest_incluster`, which 3.0.0 removed.

## Compatibility

- **State upgrades one way.** On the next apply under 3.0.3, `kubectl_manifest` state moves from schema version 1 to version 2. A 2.x provider can't read it afterwards, so an instance that has applied under this release can't go back to an earlier one for its Kubernetes kinds.
- **Proven on a kind cluster:**
  - a state written by 2.4.1 under the previous lock, and a state written by 3.0.0 with no lock, each plan "No changes" under 3.0.3, with no drift in a refresh-only plan;
  - one apply moves the state to version 2;
  - `tofu import` takes the ID format the import map declares (`{api_version}//{kind}//{name}[//{namespace}]`);
  - the OpenTofu lanes of KubernetesManifest, KubernetesHttpRoute, KubernetesGatewayApiCrds, KubernetesClusterIssuer and KubernetesTektonOperator pass.
