# Release Tooling

Scripts and utilities for managing Planton releases (IaC modules, content
distribution zips, definitions, the operator, the Helm charts, and the third-party images Planton publishes).

## One rule for every release

Every release is a git tag named by what it releases and its version, cut by
a `make release-*` front door that pushes the tag. CI derives every
artifact's version from the tag; nothing in git changes because of a release.
Planton's own lines compute their next version; a third-party line's version
is upstream's own, declared once in a committed file.

| Tag | Releases | Front door |
|---|---|---|
| `vX.Y.Z` | the catalog: IaC modules, content zips, definitions (`release.yaml`) | `make release` |
| `operator/vX.Y.Z` | the operator image and the `planton-operator` Helm chart, one version line (`release.operator.yaml` -> `release.helm.yaml`) | `make release-operator` |
| `helm/<chart>/vX.Y.Z` | one Helm chart under `helm/` (`release.helm.yaml`) | `make release-helm chart=<chart>` |

## Quick Start

```bash
# Show what the next catalog version would be (defaults to patch bump)
make next-version
make next-version bump=minor

# Release the catalog (triggers release.yaml)
make release                   # patch bump: v0.5.26 -> v0.5.27
make release bump=minor        # minor bump
make release version=v1.0.0    # an explicit version

# Release the operator image + chart (triggers release.operator.yaml)
make release-operator                      # patch bump in the operator/ namespace
make release-operator version=v0.8.0       # an explicit version (the first tag of a namespace)

# Release one Helm chart (triggers release.helm.yaml)
make release-helm chart=planton            # patch bump in the helm/planton/ namespace
make release-helm chart=planton version=v0.4.0
```

A namespace with no tag yet auto-bumps to `v0.0.1`, so a line that must start
elsewhere (a chart that already has published versions from before it was
tagged) cuts its first tag with an explicit `version=`.

## Release Flow

When you run `make release`, here's what happens:

```
┌─────────────────────────────────────────────────────────────────────────────┐
│  Local (make release)                                                       │
│  ├── Calculate next version using tools/ci/release/next_version.py          │
│  ├── Create git tag (e.g., v1.0.0)                                          │
│  └── Push tag to origin                                                     │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│  GitHub Actions (.github/workflows/release.yaml)                            │
│  ├── Create the GitHub Release with auto-generated notes                    │
│  ├── Pulumi module binaries    -> R2, stored once each, by checksum         │
│  ├── Terraform module zips     -> R2, stored once each, by checksum         │
│  ├── Module manifest per engine (after its lane) -> Cloudflare R2           │
│  ├── Content distribution zips -> Cloudflare R2 (downloads.planton.ai)      │
│  └── Definitions               -> Cloudflare R2 (downloads.planton.ai)      │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Platform modules: how they are built, published and recognised

A platform that deploys Planton's platform IaC modules recognises each module by its **module digest**: sha256 over the `"<artifact> <sha256>"` lines, in name order, of every artifact a runner may execute for it (one gzipped Pulumi binary per platform, or the OpenTofu/Terraform `module.zip`). The digest is computed from the bytes a release actually published, so it is exact: two releases carry the same digest for a module only when they published byte-identical artifacts for it. A platform records the digest each resource was last applied with and re-runs a resource on a new release only when its module's digest moved; a runner refuses a download whose bytes are not the ones the release published.

Four pieces make that hold:

- **`tools/modulebuild` is the only place a module is built or packed.** The release lanes call it and upload what it produces. A `module.zip` holds the module directory's git-tracked files except Markdown (so a README edit never moves the digest), its provider lock file included, plus `LICENSE` and `NOTICE`. A Pulumi binary is compiled with the toolchain `go.mod` names, `GOWORK=off`, cgo off, default microarchitecture levels, `-trimpath -buildvcs=false -ldflags "-s -w -buildid="`, and gzipped with no file name or time. Archives are written by `pkg/detzip`: lexical entry order, no timestamps, stored entries. `modulebuild list` names the modules a release ships (every tracked `catalog/<provider>/<kind>/iac/{pulumi,tf}`, internal `_`-prefixed providers excluded).
- **Each artifact is stored once, at its checksum.** `publish_blob.sh` stores an artifact at `modules/blobs/sha256/<sha256>`, outside any release, and uploads nothing when those bytes are already stored. Most releases change few modules, so most of a release's artifacts are already there: a release that changes no module uploads no binaries at all. `source.zip`, the one per-release module file, stays at `releases/<tag>/modules/pulumi/<kind>/source.zip`: nothing executes it, and it is what a person ejects.
- **One module manifest per engine, the release's only record of its modules.** Each module leg records what it published -- module directory, artifact name, and sha256 -- and uploads that list as a workflow artifact named `module-part-<engine>-…`. The moment a module lane has finished, its own manifest job in `release.yaml` (`terraform-module-manifest`, `pulumi-module-manifest`) merges that lane's lists with `modulebuild manifest -engine <engine>` and publishes `releases/<tag>/modules/<engine>/manifest.json`. Neither waits for the other lane: OpenTofu's manifest lands minutes after the tag, Pulumi's once its binaries are built, so a platform that runs OpenTofu by default pins a release without waiting for the Pulumi build. Each refuses an incomplete engine (a module missing a platform, a module no leg recorded, another engine's module), and a checksum the bucket does not store (read from one listing of the bucket itself, never the CDN), so a manifest's presence means that engine's modules are complete and downloadable. A failed leg is fixed by rerunning it: `publish_blob.sh` uploads only what is missing, and the manifest job then publishes. A reader fetches the manifest, takes the artifact's checksum and downloads the blob at that checksum (`pkg/downloads/modulefetch`); the grammar is `pkg/downloads/modulemanifest`, format 3.
- **The platform collects what no kept release names.** Storage holds every blob some release named; planton-platform's nightly collector (`tools/prune_catalog_modules.py` there) deletes the module folders of releases it no longer keeps, then the blobs no remaining manifest names that are older than 14 days, and never runs while a release does.
- **Reproducibility gates.** `lint.reproducible-modules.yaml` builds representative modules twice, in two checkouts of one commit with empty build caches, and fails unless the bytes are identical (`check_reproducible_modules.sh`). Correctness never depends on it -- a module that rebuilt differently would only read as changed -- but it keeps a release from re-running resources whose modules it did not change.

What moves a module's digest, and so re-runs the resources built from it: any change to the files it ships (its lock file included), to `LICENSE` or `NOTICE`, and for a Pulumi module to anything compiled into its binary -- its own code, every package it imports (the kind registry included, so a release that adds a kind moves every Pulumi module), its dependencies' versions, and the Go toolchain.

## Scripts

### next_version.py

Calculates the next semantic version based on existing git tags, in one tag
namespace at a time.

```bash
# Usage
python3 tools/ci/release/next_version.py [patch|minor|major] [--prefix <namespace>/]

# Examples
python3 tools/ci/release/next_version.py                          # catalog, patch bump (default)
python3 tools/ci/release/next_version.py minor                    # catalog, minor bump
python3 tools/ci/release/next_version.py --prefix operator/       # operator, patch bump
python3 tools/ci/release/next_version.py --prefix helm/planton/   # planton chart, patch bump
```

The script:
- Finds the newest tag matching `<prefix>vX.Y.Z` (strict semver after the prefix; pre-release and metadata tags never match)
- Defaults to `v0.0.0` if the namespace has no tag
- Prints the bare next version (`vX.Y.Z`); the caller prepends the prefix when it tags

Tests: `cd tools/ci/release && python3 -m unittest next_version_test.py`.

### publish_once.sh

Uploads an artifact under its key exactly once (a published key's bytes never change: a rerun keeps what is published) and prints on stdout the sha256 of the bytes the key holds. Every upload records its sha256 as object metadata; a kept object without one is hashed. A rebuild that differs from a kept object is a warning, because the published bytes stand. Tests: `cd tools/ci/release && python3 -m unittest publish_once_test.py`.

### publish_blob.sh

Stores a module artifact at `modules/blobs/sha256/<sha256>` through `publish_once.sh`, so bytes an earlier release stored are not uploaded again, and prints the sha256. `pkg/downloads` (`ModuleBlobPrefix`, `BuildModuleBlobURL`) owns the address; the two change together. Tested through `publish_pulumi_module_test.py`, including a later release with the same bytes uploading nothing.

### check_reproducible_modules.sh

The reproducibility gate above, runnable by hand: `bash tools/ci/release/check_reproducible_modules.sh`.

### package_content.sh

Packages the content distribution zips (presets, IaC source, catalog pages,
proto source, the kind reference pack) for the release's R2 upload.

## Releasing without GitHub Actions

When Actions cannot run (a billing lock, an outage), a release is still cut by
its front door, and `make release-without-actions tag=<tag>` runs the lanes
that tag would have triggered, from any machine with the credentials
(`release_without_actions.sh`). It clones the pushed tag into a clean scratch
tree, so it publishes the tag's tree with the tag's own lane scripts, the same
ones the workflows run:

| Tag | Lanes run, in order |
|---|---|
| `vX.Y.Z`, `vX.Y.Z-rc.N` | the GitHub Release (`create_github_release.sh`), the BSR labels (`push_buf_labels.sh`), the content artifacts (`publish_content.sh`), the stub SDKs (`publish_stub_sdks.sh`), the OpenTofu modules one provider at a time in parallel (`publish_terraform_modules.sh`) and their manifest (`publish_module_manifest.sh`) |

Those are every lane a platform pin reads. The Pulumi modules and their
manifest (about 4,200 Go builds), the definitions, the `plantonhq/skills`
distribution and the Stigmer skills are left to the tag's own release run:
re-run it once Actions can run, and it keeps everything already published.
Every per-tag artifact goes through `publish_once.sh`, every module artifact
through `publish_blob.sh`, and the stub SDKs are sealed by their manifest, so
either path, in either order, publishes one set of bytes per tag.

It needs the R2 key pair in `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY`, the
endpoint in `AWS_ENDPOINT_URL`, gh and buf signed in, and Go, git, curl, jq,
zip, python3 and the aws CLI. The scripts default the region to R2's `auto`.

## Required GitHub Secrets

The module/content/definitions release workflows upload to Cloudflare R2 and need `CLOUDFLARE_R2_ACCESS_KEY_ID`,
`CLOUDFLARE_R2_SECRET_ACCESS_KEY`, and `CLOUDFLARE_R2_ENDPOINT`. The GitHub
Release itself and every ghcr.io push need only
the automatically provided `GITHUB_TOKEN`.

## Troubleshooting

### Release workflow failed

Check the GitHub Actions logs at:
https://github.com/plantonhq/planton/actions

### Version not incrementing correctly

The script only recognizes strict `vX.Y.Z` tags. Tags with suffixes (like `v1.0.0-beta`) are ignored.

```bash
# Check what tag will be used as base
git tag --list 'v*' --sort=-v:refname | head -5
```
