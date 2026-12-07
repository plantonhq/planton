#!/usr/bin/env bash
set -euo pipefail

# Runs the Go tests of every catalog kind a change touches.
#
# A kind's own tests hold it to what it describes: its CEL rules, its module,
# and the defaults it states for something else to honour. The platform kind's
# sizing test holds every component's stated default to the operator's sizing
# registry; it failed for two months, because nothing ran it, while the console
# offered a runner default the operator had already raised. This guard is what
# runs those tests, scoped to the change.
#
# Input, one of:
#   --base <commit>   the paths changed between <commit> and HEAD; a base that
#                     is empty, all zeros or not a commit here (a new branch, a
#                     forced history, a dispatch) means every kind
#   --all             every kind
#   (neither)         the changed paths, one per line on stdin
# Output:
#   (default)         runs `go test` on the selected packages
#   --list            prints the selected packages and tests nothing
#   --providers       prints the providers that have selected packages, as a
#                     JSON array, so CI can test one provider per job
#   --provider <p>    keeps only provider <p>'s packages (with any of the above)
#
#   catalog/<provider>/<kind>/...    the kind's packages, when the folder still
#                                    exists and holds a versioned contract (v1*/)
#   catalog/<provider>/<file>        the provider's own package (not recursive),
#                                    for its shared protos and tests
#   operator/api/v1/component_sizing.json, operator/config/crd/bases/...
#                                    the platform kind, whose tests read both
#
# Folders that are not kinds never count: catalog/_* (pricing, providers, test
# fixtures, docs) and catalog/<provider>/aa_* (e2e verifiers, import and eval
# harnesses, which their own lanes own). A change that touches no kind tests
# nothing and says so.
#
# Run: bash hack/guards/ensure_changed_kinds_pass_their_tests.sh --base <commit> [--provider <p>]
# Test: bash hack/guards/ensure_changed_kinds_pass_their_tests_test.sh

repo_root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$repo_root_dir"

platform_kind="catalog/kubernetes/kubernetesplantonplatform"

all=false
list=false
providers_json=false
base_given=false
base=""
only_provider=""
while [ $# -gt 0 ]; do
  case "$1" in
    --all) all=true ;;
    --list) list=true ;;
    --providers) providers_json=true ;;
    --base) base_given=true; base="${2-}"; shift ;;
    --provider) only_provider="${2-}"; shift ;;
    *) echo "unknown argument: $1 (expected --base <commit>, --all, --list, --providers or --provider <p>)" >&2; exit 2 ;;
  esac
  shift
done

if $base_given && ! $all; then
  if [ -z "$base" ] || [ "$base" = "0000000000000000000000000000000000000000" ] || ! git cat-file -e "${base}^{commit}" 2>/dev/null; then
    echo "No comparable base commit; selecting every kind." >&2
    all=true
  fi
fi

is_kind() {
  local dir="$1" base
  base="$(basename "$dir")"
  case "$dir" in catalog/_*) return 1 ;; esac
  case "$base" in _*|aa_*) return 1 ;; esac
  [ -d "$dir" ] || return 1
  compgen -G "${dir}/v1*/" >/dev/null
}

targets=()
add() {
  local t
  for t in "${targets[@]+"${targets[@]}"}"; do [ "$t" = "$1" ] && return 0; done
  targets+=("$1")
}

if $all; then
  for provider in catalog/*/; do
    provider="${provider%/}"
    case "$provider" in catalog/_*) continue ;; esac
    if compgen -G "${provider}/*.go" >/dev/null; then add "./${provider}"; fi
  done
  for dir in catalog/*/*/; do
    dir="${dir%/}"
    if is_kind "$dir"; then add "./${dir}/..."; fi
  done
else
  if $base_given; then
    changed="$(git diff --name-only "$base" HEAD)"
  else
    changed="$(cat)"
  fi
  while IFS= read -r path; do
    [ -n "$path" ] || continue
    case "$path" in
      operator/api/v1/component_sizing.json|operator/config/crd/bases/*)
        add "./${platform_kind}/..." ;;
      catalog/*/*/*)
        provider_kind="$(cut -d/ -f1-3 <<<"$path")"
        if is_kind "$provider_kind"; then add "./${provider_kind}/..."; fi ;;
      catalog/*/*)
        provider="$(cut -d/ -f1-2 <<<"$path")"
        case "$provider" in catalog/_*) continue ;; esac
        case "$path" in *.go|*.proto) ;; *) continue ;; esac
        if compgen -G "${provider}/*.go" >/dev/null; then add "./${provider}"; fi ;;
    esac
  done <<<"$changed"
fi

if [ -n "$only_provider" ]; then
  kept=()
  for t in "${targets[@]+"${targets[@]}"}"; do
    case "$t" in "./catalog/${only_provider}"|"./catalog/${only_provider}/"*) kept+=("$t") ;; esac
  done
  targets=("${kept[@]+"${kept[@]}"}")
fi

if $providers_json; then
  printf '%s\n' "${targets[@]+"${targets[@]}"}" | sed -nE 's#^\./catalog/([^/]+).*#\1#p' | sort -u \
    | awk 'BEGIN { printf "[" } { printf "%s\"%s\"", (NR > 1 ? "," : ""), $0 } END { print "]" }'
  exit 0
fi

if [ "${#targets[@]}" -eq 0 ]; then
  echo "No catalog kind changed; nothing to test."
  exit 0
fi

if $list; then
  printf '%s\n' "${targets[@]}"
  exit 0
fi

echo "Testing ${#targets[@]} package pattern(s):"
printf '  %s\n' "${targets[@]}"
go test "${targets[@]}"
