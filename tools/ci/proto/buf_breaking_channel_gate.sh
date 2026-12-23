#!/usr/bin/env bash
# =============================================================================
# Channel-aware breaking-change gate for the proto contract.
#
# Runs `buf breaking` against a baseline and classifies every finding by the
# maturity channel its file path declares. The version directory name IS the
# channel (v1alpha1 / v1beta1 / v1), so the policy is data-driven:
#
#   alpha    (v<N>alpha<M>)  -- ADVISORY. Alpha may break in place; the break
#                               must be visible, never blocking.
#   beta     (v<N>beta<M>)   -- BLOCKING. Beta owes conversions; breaking
#                               shape requires a NEW version, never in-place.
#   stable   (v<N>)          -- BLOCKING. Stable is frozen.
#   internal (qa/, iac/, finops/) -- ADVISORY. Internal
#                               tooling formats, not API resources on the
#                               maturity ladder.
#   provider root (catalog/<provider>/<file>.proto, no version folder) --
#                               the provider's building blocks (a pod model,
#                               a resources type, an option). Such a file is
#                               only ever embedded by that provider's kinds,
#                               so it takes the STRICTEST channel among the
#                               versioned files that import it, transitively,
#                               in either the baseline or the working tree
#                               (read from `buf build` of both). A file
#                               nothing imports takes the strictest channel
#                               of its provider's kinds. While every kind
#                               that embeds a building block is alpha, the
#                               block breaks as alpha does: visibly, never
#                               blocking; the day a beta or stable kind
#                               imports it, its breaks block by themselves.
#   shared   (everything else, e.g. shared/) -- BLOCKING.
#                               Shared types are embedded in every kind's
#                               contract; breaking them breaks everything at
#                               once, so it must be a deliberate, reviewed
#                               act (change this script's policy in the same
#                               change if the break is intended).
#
# Where it runs: the release recipe runs this gate against the previous
# release tag before every tag; that run is the gate. CI's lint.protos lane
# runs it on pull requests only.
#
# Usage:
#   tools/ci/proto/buf_breaking_channel_gate.sh [<against-ref>]
#       against-ref defaults to '.git#branch=main' (run from the repo root)
#   tools/ci/proto/buf_breaking_channel_gate.sh --self-test
#       verifies the classifier against fixture paths; used by CI lint.
# =============================================================================
set -uo pipefail

# The channel of every provider-root file, computed once from the import
# graph of the trees `buf build` describes (FileDescriptorSet JSON documents
# on stdin, one per tree): the strictest channel among the versioned files
# that import it, transitively, else the strictest among its provider's
# versioned files. Prints one "<path> <channel>" line per provider-root file.
PROVIDER_ROOT_JQ='
def rank: if test("/v[0-9]+alpha[0-9]+/") then 1
  elif test("/v[0-9]+beta[0-9]+/") then 2
  elif test("/v[0-9]+/") then 3 else 0 end;
def channel: if . == 1 then "alpha" elif . == 2 then "beta" else "stable" end;
def closure($edges; $set):
  ([$edges[] | select(.to as $t | $set | index($t)) | .from] + $set | unique) as $u
  | if ($u | length) == ($set | length) then $set else closure($edges; $u) end;
[.[] | .file[]? | {n: .name, d: (.dependency // [])}] as $files
| [$files[] | .n as $n | .d[] | {from: $n, to: .}] | unique as $edges
| [$files[].n] | unique as $names
| $names[] | select(test("^catalog/[^/]+/[^/]+\\.proto$")) as $root
| ($root | capture("^catalog/(?<p>[^/]+)/").p) as $provider
| ([closure($edges; [$root])[] | rank] | max) as $imported
| (if $imported > 0 then $imported
   else ([$names[] | select(startswith("catalog/" + $provider + "/")) | rank] | max // 0) end) as $r
| "\($root) \(if $r > 0 then ($r | channel) else "shared" end)"
'

is_provider_root() {
  echo "$1" | grep -qE '^catalog/[^/]+/[^/]+\.proto$'
}

provider_root_channel() {
  local found
  found=$(echo "${PROVIDER_ROOT_CHANNELS:-}" | awk -v p="$1" '$1 == p { print $2; exit }')
  echo "${found:-shared}"
}

classify() {
  # classify <path> -> prints alpha|beta|stable|internal|shared
  local path="$1" vdir
  case "$path" in
    qa/*|iac/*|finops/*)
      echo internal
      return
      ;;
  esac
  vdir=$(echo "$path" | grep -oE '/v[0-9]+((alpha|beta)[0-9]+)?/' | head -1 | tr -d '/')
  if [ -z "$vdir" ]; then
    if is_provider_root "$path"; then
      provider_root_channel "$path"
      return
    fi
    echo shared
    return
  fi
  case "$vdir" in
    *alpha*) echo alpha ;;
    *beta*) echo beta ;;
    *) echo stable ;;
  esac
}

deleted_path_from_message() {
  # File-deletion findings (FILE_NO_DELETE) carry NO path field -- the file
  # no longer exists in the input, so buf names it only inside the message:
  #   Previously present file "catalog/.../foo.proto" was deleted.
  # Extract that path so deletions classify like every other finding; a
  # deletion the gate cannot classify would otherwise be dropped SILENTLY,
  # letting a stable/shared file deletion pass unblocked.
  echo "$1" | sed -n 's/^Previously present file "\([^"]*\)" was deleted\.$/\1/p'
}

if [ "${1:-}" = "--self-test" ]; then
  fail=0
  check() {
    local got
    got=$(classify "$1")
    if [ "$got" != "$2" ]; then
      echo "SELF-TEST FAIL: classify($1) = ${got}, want $2"
      fail=1
    fi
  }
  check "catalog/aws/awsvpc/v1alpha1/spec.proto" alpha
  check "catalog/aws/awsvpc/v1beta1/spec.proto" beta
  check "catalog/aws/awsvpc/v1/spec.proto" stable
  check "catalog/aws/awsvpc/v2/spec.proto" stable
  check "catalog/_test/testcatalogkindgeneric/v1alpha1/api.proto" alpha
  check "shared/foreignkey/v1/options.proto" stable
  check "shared/catalogkind/catalog_kind.proto" shared
  check "qa/catalogkinde2eprofile/v1/api.proto" internal
  check "iac/catalogkindimportmap/v1/api.proto" internal
  check "finops/pricebook/v1/spec.proto" internal
  # Provider-root files take the strictest channel of their importers,
  # through other provider-root files and across both trees.
  PROVIDER_ROOT_CHANNELS=$(jq -rs "$PROVIDER_ROOT_JQ" <<'FIXTURE'
{"file":[
 {"name":"catalog/kubernetes/core.proto"},
 {"name":"catalog/kubernetes/pod.proto","dependency":["catalog/kubernetes/core.proto"]},
 {"name":"catalog/kubernetes/kubernetesdeployment/v1alpha1/spec.proto","dependency":["catalog/kubernetes/pod.proto"]},
 {"name":"catalog/kubernetes/probe.proto"},
 {"name":"catalog/kubernetes/kubernetesjob/v1alpha1/spec.proto","dependency":["catalog/kubernetes/probe.proto"]},
 {"name":"catalog/aws/network.proto"},
 {"name":"catalog/aws/awsvpc/v1alpha1/spec.proto"},
 {"name":"catalog/aws/awssubnet/v1beta1/spec.proto","dependency":["catalog/aws/network.proto"]},
 {"name":"catalog/gcp/orphan.proto"},
 {"name":"catalog/gcp/gcpvpc/v1/spec.proto"}
]}
{"file":[
 {"name":"catalog/kubernetes/core.proto"},
 {"name":"catalog/kubernetes/lonely.proto"},
 {"name":"catalog/kubernetes/kubernetesdeployment/v1alpha1/spec.proto"}
]}
FIXTURE
)
  check "catalog/kubernetes/core.proto" alpha     # imported only through pod.proto
  check "catalog/kubernetes/probe.proto" alpha    # deleted: its importers live in the baseline
  check "catalog/kubernetes/lonely.proto" alpha   # no importer: the provider's strictest kind
  check "catalog/aws/network.proto" beta          # a beta kind imports it: blocking
  check "catalog/gcp/orphan.proto" stable         # no importer, a stable kind beside it
  check "catalog/kubernetes/unknown.proto" shared # not in either tree: never guessed
  PROVIDER_ROOT_CHANNELS=""
  check_deleted() {
    local got
    got=$(deleted_path_from_message "$1")
    if [ "$got" != "$2" ]; then
      echo "SELF-TEST FAIL: deleted_path_from_message($1) = '${got}', want '$2'"
      fail=1
    fi
  }
  check_deleted 'Previously present file "catalog/aws/awsvpc/v1alpha1/input.proto" was deleted.' \
    "catalog/aws/awsvpc/v1alpha1/input.proto"
  check_deleted 'Previously present file "shared/metadata.proto" was deleted.' \
    "shared/metadata.proto"
  check_deleted 'Field "1" with name "x" on message "Y" moved from outside to inside a oneof.' ""
  if [ $fail -eq 0 ]; then
    echo "self-test: all classifications correct"
  fi
  exit $fail
fi

AGAINST="${1:-.git#branch=main}"

if ! command -v jq >/dev/null 2>&1; then
  echo "ERROR: jq is required to classify buf breaking findings." >&2
  exit 2
fi

# The import graph of both trees, for the provider-root files' channels.
if ! PROVIDER_ROOT_CHANNELS=$( { buf build "$AGAINST" -o -#format=json && buf build -o -#format=json; } | jq -rs "$PROVIDER_ROOT_JQ"); then
  echo "ERROR: could not read the import graph of both trees (buf build)." >&2
  exit 2
fi

BUF_STDERR=$(mktemp)
FINDINGS_JSON=$(buf breaking --against "$AGAINST" --error-format=json 2>"$BUF_STDERR")
BUF_EXIT=$?

if [ $BUF_EXIT -eq 0 ] && [ -z "$FINDINGS_JSON" ]; then
  rm -f "$BUF_STDERR"
  echo "buf breaking: no findings."
  exit 0
fi

# A nonzero exit WITHOUT findings means buf itself failed (bad baseline ref,
# compile error, network) -- that must fail the gate loudly, never pass as
# "zero findings".
if [ -z "$FINDINGS_JSON" ]; then
  echo "ERROR: buf breaking failed (exit ${BUF_EXIT}) without producing findings:" >&2
  cat "$BUF_STDERR" >&2
  rm -f "$BUF_STDERR"
  exit 2
fi
rm -f "$BUF_STDERR"

advisory=0
blocking=0

# buf emits one JSON object per line: {"path": "...", "type": "...", "message": "..."}
while IFS= read -r line; do
  [ -z "$line" ] && continue
  path=$(echo "$line" | jq -r '.path // empty')
  msg=$(echo "$line" | jq -r '.message // empty')
  if [ -z "$path" ]; then
    path=$(deleted_path_from_message "$msg")
  fi
  if [ -z "$path" ]; then
    # A finding the gate cannot attribute to a file must never vanish
    # silently -- treat it as blocking so a human looks at it.
    blocking=$((blocking + 1))
    echo "BLOCKING  [unattributable] ${msg}"
    continue
  fi

  channel=$(classify "$path")
  case "$channel" in
    alpha|internal)
      advisory=$((advisory + 1))
      echo "ADVISORY  [${channel}] ${path}: ${msg}"
      ;;
    *)
      blocking=$((blocking + 1))
      echo "BLOCKING  [${channel}] ${path}: ${msg}"
      ;;
  esac
done <<< "$FINDINGS_JSON"

echo ""
echo "buf breaking summary: ${advisory} advisory (alpha/internal), ${blocking} blocking (beta/stable/shared)"

if [ $blocking -gt 0 ]; then
  echo ""
  echo "Breaking changes were detected in beta, stable, or shared packages."
  echo "Those channels forbid in-place breaks: ship the change as a NEW api"
  echo "version with a total conversion spec, or -- for shared packages --"
  echo "make the deliberate policy call in review."
  exit 1
fi
exit 0
