# shellcheck shell=bash
#
# What Planton's GitHub Actions share, written once: installing the CLI,
# letting it sign itself in from the job, and reading its answer. The
# deploy, request-approval and follow actions source this file from their
# own steps (`source "${GITHUB_ACTION_PATH}/../_shared/planton.sh"`); GitHub
# fetches the whole repository for an action, so the file is always beside
# them at the same commit.

# planton_error MESSAGE: one error annotation. GitHub reads a workflow
# command up to the end of its line, so a reason that spans lines is encoded
# the way GitHub documents, not cut short.
planton_error() {
  local message="$1" percent='%' cr=$'\r' lf=$'\n'
  message="${message//"${percent}"/%25}"
  message="${message//"${cr}"/%0D}"
  message="${message//"${lf}"/%0A}"
  echo "::error::${message}"
}

# planton_install VERSION: install the CLI release named (or the latest) for
# this runner, and put it on PATH for the job's later steps. The release's
# checksums are the integrity contract: a binary that does not match is never
# executed.
planton_install() {
  local version="$1" os arch bin dir expected actual
  if [ -z "${version}" ] || [ "${version}" = "latest" ]; then
    version="$(curl -fsSL https://downloads.planton.ai/client-apps/planton/cli/latest/version.txt | tr -d '[:space:]')"
  fi
  case "${RUNNER_OS}" in
    Linux) os=linux ;;
    macOS) os=darwin ;;
    *) planton_error "unsupported runner OS '${RUNNER_OS}' — use a Linux or macOS runner" ; return 1 ;;
  esac
  case "${RUNNER_ARCH}" in
    X64) arch=amd64 ;;
    ARM64) arch=arm64 ;;
    *) planton_error "unsupported runner architecture '${RUNNER_ARCH}'" ; return 1 ;;
  esac
  bin="planton-${version}-${os}-${arch}"
  dir="${RUNNER_TEMP}/planton-cli"
  mkdir -p "${dir}"
  curl -fsSL -o "${dir}/${bin}" "https://downloads.planton.ai/client-apps/planton/cli/${version}/${bin}"
  curl -fsSL -o "${dir}/checksums.txt" "https://downloads.planton.ai/client-apps/planton/cli/${version}/checksums.txt"
  expected="$(grep -E "  ?${bin}\$" "${dir}/checksums.txt" | awk '{print $1}')"
  if [ -z "${expected}" ]; then
    planton_error "release ${version} publishes no checksum for ${bin}" ; return 1
  fi
  if command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "${dir}/${bin}" | awk '{print $1}')"
  else
    actual="$(shasum -a 256 "${dir}/${bin}" | awk '{print $1}')"
  fi
  if [ "${expected}" != "${actual}" ]; then
    planton_error "checksum mismatch for ${bin} (expected ${expected}, got ${actual})" ; return 1
  fi
  mv "${dir}/${bin}" "${dir}/planton"
  chmod +x "${dir}/planton"
  echo "${dir}" >> "${GITHUB_PATH}"
  echo "installed planton ${version} (${os}/${arch})"
}

# planton_sign_in ORG AUDIENCE: let the CLI sign itself in for the rest of
# the job. It asks GitHub for this job's OIDC token with the audience, trades
# it with Planton for a short-lived credential scoped to this repository's
# service, and trades again before that credential expires, so a long deploy
# never outlives its sign-in. No key is stored anywhere.
planton_sign_in() {
  local org="$1" audience="$2"
  if [ -z "${ACTIONS_ID_TOKEN_REQUEST_URL:-}" ]; then
    planton_error "this job cannot ask GitHub for its OIDC token — add 'permissions: id-token: write' to the job"
    return 1
  fi
  {
    echo "PLANTON_FEDERATION_ORG=${org}"
    echo "PLANTON_FEDERATION_AUDIENCE=${audience}"
  } >> "${GITHUB_ENV}"
}

# planton_answer FILE: read the CLI's answer (the one JSON object a followed
# command prints on stdout) and write it to the step's outputs: state, run,
# run-number, environment and reason. Fails when there is no answer: the CLI
# stopped before a run existed, and its own words are already in the log.
planton_answer() {
  local file="$1"
  if ! command -v jq >/dev/null 2>&1; then
    planton_error "this runner has no jq, which reads Planton's answer — install it before this step"
    return 1
  fi
  if [ ! -s "${file}" ] || ! jq -e 'type == "object"' "${file}" >/dev/null 2>&1; then
    return 1
  fi
  {
    echo "state=$(jq -r '.state // ""' "${file}")"
    echo "run=$(jq -r '.run // ""' "${file}")"
    echo "run-number=$(jq -r '.run_number // ""' "${file}")"
    echo "environment=$(jq -r '.environment // ""' "${file}")"
    # A reason is a person's words and may span lines.
    echo "reason<<PLANTON_REASON_END"
    jq -r '.reason // ""' "${file}"
    echo "PLANTON_REASON_END"
  } >> "${GITHUB_OUTPUT}"
}

# planton_field FILE KEY: one field of the CLI's answer, empty when absent.
planton_field() {
  jq -r --arg key "$2" '.[$key] // "" | tostring' "$1"
}
