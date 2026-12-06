#!/usr/bin/env bash
set -euo pipefail

# Guard: the module artifact URLs the CLI and runners compose must resolve
# (HTTP 200) against the live R2 layout.
#
# WHY THIS EXISTS
# The URL builders (pkg/downloads) and the release lanes
# (release.terraform-modules.yaml, release.pulumi-modules.yaml) each own half
# of one contract: the R2 key shapes
#   releases/{tag}/modules/{terraform,pulumi}/manifest.json
#   modules/blobs/sha256/{sha256}     (every artifact a manifest lists)
#   releases/{tag}/modules/pulumi/{kind}/source.zip
# When the two halves drift, nothing fails loudly until a download. Unit tests
# in pkg/downloads pin the reader's half and a post-upload probe in the
# release lanes pins the CI half; this guard is the end-to-end check that a
# given release tag serves what a reader will request: each manifest, then
# every artifact it lists for the probed kinds, through the public URL.
#
# SCOPE
# NETWORK-DEPENDENT and therefore NOT a PR gate (unlike the sibling offline
# grep guards). Run it on demand — after a release, or when investigating a
# module-download failure:
#   ./hack/guards/ensure_release_artifact_urls.sh [release-tag]
# Without an argument it probes the newest plain v* tag known to this clone.

repo_root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$repo_root_dir"

host="https://downloads.planton.ai"
base_url="${host}/releases"

tag="${1:-}"
if [ -z "$tag" ]; then
  tag=$(git tag --sort=-creatordate | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | head -1)
  if [ -z "$tag" ]; then
    echo "ERROR: no plain v* release tag found in this clone; pass one explicitly." >&2
    exit 1
  fi
fi

# Representative kinds, one per major provider family. The version
# segment is read from the kind's directory in the working tree — the
# same source the release lanes discover from — so the probe follows a kind
# through version graduations without edits here.
probe_kinds=(
  "aws/awss3bucket"
  "gcp/gcpgcsbucket"
)

failures=0

probe() {
  local url="$1" what="${2:-}"
  local code
  code=$(curl -s -o /dev/null -w "%{http_code}" -I "$url")
  if [ "$code" = "200" ]; then
    echo "  200  $url  ${what}"
  else
    echo "  $code  $url  ${what}  <-- EXPECTED 200"
    failures=$((failures + 1))
  fi
}

echo "Probing release artifact URLs at tag: $tag"

manifest_dir="$(mktemp -d)"
trap 'rm -rf "$manifest_dir"' EXIT
for engine in terraform pulumi; do
  url="${base_url}/${tag}/modules/${engine}/manifest.json"
  if ! curl -sf -o "${manifest_dir}/${engine}.json" "$url"; then
    echo "ERROR: the ${engine} module manifest does not serve: $url" >&2
    exit 1
  fi
done

for entry in "${probe_kinds[@]}"; do
  provider="${entry%%/*}"
  kind="${entry##*/}"
  kind_path="catalog/${provider}/${kind}"

  if [ ! -d "$kind_path" ]; then
    echo "ERROR: kind directory not found: $kind_path (update probe_kinds)" >&2
    exit 1
  fi
  if [ ! -d "$kind_path/iac" ]; then
    echo "ERROR: no iac/ module set under $kind_path (modules live at the kind root)" >&2
    exit 1
  fi

  # The manifest names each artifact by checksum; every one must serve at
  # its blob address. These shapes are pinned by pkg/downloads' tests and
  # written by the release lanes -- three homes, one contract.
  echo ""
  echo "${kind}:"
  for engine in terraform pulumi; do
    module_dir="${kind_path}/iac/$([ "$engine" = terraform ] && echo tf || echo pulumi)"
    sums=$(python3 -c '
import json, sys
m = json.load(sys.stdin)
for name, s in sorted(m["modules"].get(sys.argv[1], {}).get("artifacts", {}).items()):
    print(name, s)' "$module_dir" < "${manifest_dir}/${engine}.json")
    if [ -z "$sums" ]; then
      echo "  ---  ${module_dir}  <-- not listed in the ${engine} manifest"
      failures=$((failures + 1))
      continue
    fi
    while read -r name sum; do
      probe "${host}/modules/blobs/sha256/${sum}" "${engine} ${name}"
    done <<< "$sums"
  done
  probe "${base_url}/${tag}/modules/pulumi/${kind}/source.zip" "source"
done

echo ""
if [ $failures -gt 0 ]; then
  echo "FAIL: ${failures} artifact URL(s) did not resolve at ${tag} — readers of this release fail to download these modules."
  exit 1
fi
echo "PASS: every probed artifact URL resolves at ${tag}."
