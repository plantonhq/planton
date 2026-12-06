#!/usr/bin/env bash
# =============================================================================
# Store a module artifact once, at the address its own bytes name, and print
# its sha256.
#
# Module artifacts (a Pulumi module's gzipped binary, an OpenTofu module's
# module.zip) are stored by checksum at modules/blobs/sha256/<sha256>, never
# under a release tag. A release names its artifacts by checksum in its module
# manifests, so bytes that did not change since an earlier release are already
# stored and nothing is uploaded: a release that changes no module stores only
# its manifests. The key is the checksum, so the same key always holds the
# same bytes, and publish_once.sh's first-write-wins upload (with its retries
# and its sha256 metadata) is exactly right for it.
#
# Usage:
#   publish_blob.sh <local-file> <content-type>
#
# Prints the sha256 on stdout; everything else goes to stderr. Reads what
# publish_once.sh reads (R2_BUCKET, AWS_ENDPOINT_URL and the AWS credentials).
# pkg/downloads (ModuleBlobPrefix, BuildModuleBlobURL) owns the address shape;
# the two must change together.
# =============================================================================
set -euo pipefail

file="$1"
content_type="$2"
here="$(cd "$(dirname "$0")" && pwd)"

if command -v sha256sum >/dev/null 2>&1; then
  sha="$(sha256sum "${file}" | cut -d' ' -f1)"
else
  sha="$(shasum -a 256 "${file}" | cut -d' ' -f1)"
fi

"${here}/publish_once.sh" "${file}" "modules/blobs/sha256/${sha}" \
  --content-type "${content_type}" --cache-control "public, max-age=31536000, immutable"
