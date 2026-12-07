# The Platform Kind States the Runner's Real Default, and a Kind's Tests Run in CI

**Date**: December 7, 2026
**Type**: Fix (KubernetesPlantonPlatform's stated default) and a new CI lane
**Components**: `catalog/kubernetes/kubernetesplantonplatform/v1alpha1/spec.proto`, `.github/workflows/lint.catalog-kind-tests.yaml`, `hack/guards/ensure_changed_kinds_pass_their_tests{,_test}.sh`

## Summary

**KubernetesPlantonPlatform now states the runner's real default: 100m CPU and 2Gi memory requested, with a 2Gi memory limit.** The operator raised the runner's request to equal its limit on 2026-10-07, because the runner starts an IaC operation only when its memory holds it, and its node must reserve all of that memory. The kind kept stating 512Mi. Its modules never sent that default (they send only what a person sets, so the operator always ran 2Gi), but the console's sizing step, its detail page, its limit check and the reference page all read the stated default. So the console offered 512Mi, and it accepted a runner limit between 512Mi and 2Gi that the operator then refused.

**A new lane runs every catalog kind's own Go tests when a change touches it.** The kind's sizing test had caught this drift from the start, but no CI job ran any kind's tests.

## What changed

- **The runner's `default_container_resources`** reads 2Gi requested. Its comment says why the request equals the limit, and to resize both together, since a limit lowered alone below 2Gi, or a request raised alone above it, is refused.
- **`lint.catalog-kind-tests`** runs `go test` on:
  - each kind folder a change touches;
  - a provider's own package when its shared protos or Go files move;
  - the platform kind when the operator's sizing registry or definition moves, because its tests read both.

  Folders that are not kinds (`catalog/_*`, `aa_*`) never count. A change list that can't be computed tests every kind, and a dispatch tests the whole catalog.
- **The selection** is `hack/guards/ensure_changed_kinds_pass_their_tests.sh`, with its own test of the change lists, the base-commit rule, the provider filter and `--all` (all 849 kinds and no other folder).
- **One test job per provider.** The first whole-catalog run built every kind's test binaries in one job, outlived its 60 minutes and kept no log. So a selection job names the providers with kinds to test, and each provider runs as its own job, with its own log and its own failure.

## Verification

- `go test ./catalog/kubernetes/kubernetesplantonplatform/...` passes, including `TestEveryOperatorSizedComponentIsSizableHereAtTheOperatorsDefault`, which had failed since October.
- `go test ./pkg/explain/...` passes, so the reference has no drift.
- The guard's test passes, and `actionlint` accepts the workflow.
- Against three past commits, the selection is right:
  - `56b7de7d1e` selects its two kinds;
  - a pricing-only commit selects nothing;
  - the catalog-wide `400989516c` selects 834 kinds and no non-kind folder.
