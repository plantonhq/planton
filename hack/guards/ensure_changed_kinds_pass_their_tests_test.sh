#!/usr/bin/env bash
set -euo pipefail

# Test for ensure_changed_kinds_pass_their_tests.sh: which Go packages a change
# list selects (--list mode, so nothing is tested). Each case is a change list
# shaped like a real commit's, against the repository's own catalog: a kind's
# file, a provider's shared proto, the operator's sizing registry and
# definition, and the folders that are not kinds (pricing, verifiers, a kind
# deleted in the change).
#
# Run: bash hack/guards/ensure_changed_kinds_pass_their_tests_test.sh

repo_root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
guard="${repo_root_dir}/hack/guards/ensure_changed_kinds_pass_their_tests.sh"

failed=0
fail() { echo "FAIL: $*" >&2; failed=1; }

# expect <name> <expected output> <change list...>
expect() {
  local name="$1" want="$2"; shift 2
  local got
  got="$(printf '%s\n' "$@" | bash "$guard" --list)"
  if [ "$got" != "$want" ]; then
    fail "${name}: want
${want}
got
${got}"
  fi
}

none="No catalog kind changed; nothing to test."

expect "a kind's file selects that kind" \
  "./catalog/kubernetes/kubernetesplantonoperator/..." \
  catalog/kubernetes/kubernetesplantonoperator/README.md \
  catalog/kubernetes/kubernetesplantonoperator/v1alpha1/spec.proto

expect "two kinds, each once" \
  "./catalog/kubernetes/kubernetesplantonoperator/...
./catalog/kubernetes/kubernetesplantonplatform/..." \
  catalog/kubernetes/kubernetesplantonoperator/iac/tf/locals.tf \
  catalog/kubernetes/kubernetesplantonplatform/GUIDE.md \
  catalog/kubernetes/kubernetesplantonoperator/presets/01-standard.yaml

expect "the operator's sizing registry selects the platform kind" \
  "./catalog/kubernetes/kubernetesplantonplatform/..." \
  operator/api/v1/component_sizing.json

expect "the operator's definition selects the platform kind" \
  "./catalog/kubernetes/kubernetesplantonplatform/..." \
  operator/config/crd/bases/planton.ai_plantonplatforms.yaml

expect "a provider's shared proto selects the provider's own package" \
  "./catalog/kubernetes" \
  catalog/kubernetes/container_env.proto

expect "a provider's non-code file selects nothing" \
  "$none" \
  catalog/kubernetes/README.md

expect "pricing, verifiers and harnesses are not kinds" \
  "$none" \
  catalog/_pricing/estimates/kubernetesdeployment.yaml \
  catalog/aws/aa_e2e/verify/verifier.go \
  catalog/_providers/.terraform.lock.hcl

expect "a kind deleted in the change selects nothing" \
  "$none" \
  catalog/aws/awsnosuchkind/v1/spec.proto

expect "other paths select nothing" \
  "$none" \
  site/public/docs/self-hosting/index.md \
  operator/internal/resources/sizing.go

# expect_out <name> <expected output> <guard arguments...> (stdin: the change list)
expect_out() {
  local name="$1" want="$2"; shift 2
  local got
  got="$(bash "$guard" "$@" 2>/dev/null)"
  if [ "$got" != "$want" ]; then
    fail "${name}: want
${want}
got
${got}"
  fi
}

expect_out "--providers names each provider with selected packages once" \
  '["kubernetes","stripe"]' --providers < <(printf '%s\n' \
    catalog/stripe/stripebillingmeter/README.md \
    catalog/kubernetes/kubernetesplantonplatform/GUIDE.md \
    operator/api/v1/component_sizing.json)

expect_out "--providers with nothing selected is an empty array" \
  '[]' --providers < <(printf '%s\n' catalog/_pricing/estimates/kubernetesdeployment.yaml)

expect_out "--provider keeps only that provider's packages" \
  "./catalog/stripe/stripebillingmeter/..." --provider stripe --list < <(printf '%s\n' \
    catalog/stripe/stripebillingmeter/README.md \
    catalog/kubernetes/kubernetesplantonplatform/GUIDE.md)

expect_out "a base that is not a commit here selects every provider" \
  '["auth0","aws","azure","cloudflare","digitalocean","gcp","kubernetes","openfga","stripe"]' \
  --base 0000000000000000000000000000000000000000 --providers < /dev/null

expect_out "--base HEAD selects nothing" \
  "$none" --base HEAD --list < /dev/null

all_kinds="$(bash "$guard" --all --list | grep -c '/\.\.\.$')"
kind_dirs="$(cd "$repo_root_dir" && for d in catalog/*/*/; do d="${d%/}"; case "$d" in catalog/_*|*/aa_*|*/_*) continue ;; esac; compgen -G "${d}/v1*/" >/dev/null && echo "$d"; done | wc -l | tr -d ' ')"
if [ "$all_kinds" != "$kind_dirs" ] || [ "$all_kinds" -lt 800 ]; then
  fail "--all: selected ${all_kinds} kinds, the catalog holds ${kind_dirs}"
fi
if bash "$guard" --all --list | grep -q -E '/(_|aa_)'; then
  fail "--all selected a folder that is not a kind"
fi

if [ "$failed" -ne 0 ]; then exit 1; fi
echo "ok: the change lists select exactly the kinds they touch (${all_kinds} kinds under --all)"
