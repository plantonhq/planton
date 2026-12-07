# A Self-Hosted Install Links GitHub Through Its Own App

**Date**: December 7, 2026
**Type**: Default change and docs (KubernetesPlantonOperator, KubernetesPlantonPlatform)
**Components**: `catalog/kubernetes/kubernetesplantonoperator`, `catalog/kubernetes/kubernetesplantonplatform`, `helm/planton-operator/README.md`, `site/public/docs/self-hosting`, `site/public/docs/connections/git-providers.md`, the customer skill

## Summary

**A self-hosted install on the catalog's defaults can now give its GitHub App a client secret, and the docs say how.** Linking an installation of an install's own App needs three things: an operator that mounts the client secret (chart 0.30.0), a control plane that reads it (platform release v0.0.165), and the App's Callback URL set to the console's `/oauth/callbacks/github-install`. Until now the operator kind installed chart 0.29.0, whose definition refuses `clientSecretRef`, and no public page named the client secret or the Callback URL.

## What changed

- **KubernetesPlantonOperator installs chart 0.30.0 by default:** the spec's default, both modules, the README, both presets and `controls.yaml`. Its e2e proof moves with it: the full-surface manifest and `full-surface.yaml` pin 0.30.0, and the upgrade lane installs 0.29.0 and moves to 0.30.0.
- **The GitHub App preset** declares release v0.0.165, the first that links through the App's client secret. Its prerequisites name operator chart 0.30.0 and the Callback URL.
- **KubernetesPlantonPlatform's guide, README and catalog page** name the client secret, the Callback URL and both minimums. The guide's requirement line takes the observability line's form: the modules apply the platform server-side, so an older definition refuses the declaration.
- **The kind's full-surface manifest** gains `github`, with an enterprise host whose App carries all three Secret key references and github.com after it.
- **The operator chart's README** names the Callback URL and the minimums beside `clientSecretRef`.
- **The self-hosting docs** gain "One GitHub App for the whole install", with the Secret, the YAML, what each key does, the link as a sequence diagram, and a Requirements line. Git Providers points self-hosters there.
- **The customer skill** says what an administrator sets when an instance can't link, and an eval question pins it.

## Verification

- Both kinds' unit tests pass, except `TestEveryOperatorSizedComponentIsSizableHereAtTheOperatorsDefault`, which already failed on `main` (the platform kind's runner memory default, filed in the platform repository).
- The operator kind's Pulumi module builds, and its OpenTofu module validates.
- The operator kind's live lane passes on both engines on its own kind cluster: full-surface, least-privilege, version-not-published, and minimal, which installs chart 0.29.0, upgrades it in place to 0.30.0 (the manager rolls out at `v0.30.0`), then destroys and reinstalls over the kept definitions.
- `go test ./pkg/catalogbundle/...`, `go test ./skills/...` and the skills pack lint pass.
- The site builds, and its internal link gate resolves the new anchor from Git Providers.
