# Module Artifacts Are Stored Once, by Checksum

**Date**: December 6, 2026
**Type**: Breaking change (release layout and module manifest format 3)
**Components**: `pkg/downloads`, `pkg/downloads/modulemanifest`, `pkg/downloads/modulefetch` (new), `pkg/iac/pulumi/pulumibinary`, `pkg/iac/tofu/tofuzip`, `pkg/setdeploy`, `tools/modulebuild`, `tools/ci/release`, the release workflows, `auto-tag.yaml`
**Issue**: plantonhq/planton#647

## Summary

**A release stores only the module files it changed.** Every Pulumi binary and OpenTofu `module.zip` is stored once, at `modules/blobs/sha256/<sha256>`, and shared by every release that ships the same bytes. A release's module manifest (`releases/<tag>/modules/<engine>/manifest.json`, now format 3) is its only record of its modules: it lists each artifact's sha256, which is also where the artifact is stored.

Readers resolve the manifest, then download the blob and keep it only if it hashes to the checksum. That now includes the open-source CLI, which used to run whatever bytes the per-tag URL served.

## Why

Every tag used to upload all of its roughly 4,165 Pulumi binaries (about 15 MB each, about 60 GB a tag) under its own key, even when the bytes had not changed. Measured on 2026-12-06 across the 21 kept releases with Pulumi manifests: 79,110 files stored, 21,795 distinct, so 72% were duplicates. Five of the last sixteen releases changed no Pulumi binary at all.

## What changed

- **`publish_blob.sh`** stores an artifact at its checksum through `publish_once.sh`. Bytes an earlier release stored are not uploaded again.
- **The manifest job checks the bucket.** `modulebuild manifest` now takes `-stored <listing>`, one paginated listing of `modules/blobs/sha256/` read from the bucket itself, and refuses a manifest naming a checksum the bucket does not hold.
- **Format 3.** The shape is unchanged from format 2; the number says where the artifacts live. `modulemanifest.Parse` returns a typed `*FormatError` (with `Older()`), so a reader tells a release from before this change from a broken manifest, and it refuses a checksum that is not 64 lowercase hex characters, because each checksum becomes a URL path.
- **`pkg/downloads/modulefetch`**, one verified reader: the manifest fetch (memoized per process, never caching a 404), the checksum-verified gzip and zip downloads with retries, and typed errors (`NotFoundError`, `ChecksumMismatchError`, `InvalidManifestError`). The CLI uses it now; the platform's runner adopts it with its next pin.
- **`pkg/downloads`**: `Host`, `ModuleBlobPrefix` and `BuildModuleBlobURL(sha256)` are new; `BuildPulumiDownloadURL` and `BuildTerraformDownloadURL` are gone, since nothing addresses a module file by tag any more. `source.zip` stays at `releases/<tag>/modules/pulumi/<kind>/source.zip`.
- **The CLI** (`pulumibinary`, `tofuzip`) downloads through the manifest. A release without a format-3 manifest takes the existing git-staging path. A checksum mismatch is an error, never a silent fallback. The deploy preflight's module probe asks the manifest instead of sending a HEAD to a per-tag URL.
- **`catalogkindreflect.ModuleDir(kind, engineDir)`** names a kind's module directory, the manifest's key.
- **Deleted:** the per-kind module release lanes (`auto-release.pulumi-modules.yaml`, `auto-release.terraform-modules.yaml`), `auto-tag.yaml`'s module tags and dispatch inputs, and `detect_module_dirs.sh`. They published no manifest, so nothing could read their files, and they had not run since 2026-09-04. `auto-tag.yaml` now tags skills only.

## Compatibility

Readers built from this change read only format-3 releases. An older CLI keeps reading its own release, which keeps its per-tag files until the platform's collector removes them. Release candidates follow the same layout.
