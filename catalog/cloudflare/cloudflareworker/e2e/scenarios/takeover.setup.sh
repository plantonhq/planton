#!/usr/bin/env bash
# The takeover scenario's SETUP: upload, outside Planton, the Worker the
# scenario then adopts -- what a team that deployed with wrangler holds before
# Planton deploys to the same Worker. The Worker carries a secret Planton never
# set, which the manifest keeps by name through inherit_bindings.
#
# The upload is Cloudflare's own script upload (PUT, an upsert), so a rerun of
# the setup in the same lane changes nothing. The Worker is the object under
# test, not a fixture: the lane's deploy adopts it and its destroy deletes it.
#
# Needs CLOUDFLARE_API_TOKEN and PLANTON_E2E_CLOUDFLARE_ACCOUNT_ID, as every
# Cloudflare lane does. The token is sent as a header and never printed.
set -euo pipefail

: "${CLOUDFLARE_API_TOKEN:?the takeover setup needs CLOUDFLARE_API_TOKEN}"
: "${PLANTON_E2E_CLOUDFLARE_ACCOUNT_ID:?the takeover setup needs PLANTON_E2E_CLOUDFLARE_ACCOUNT_ID}"
: "${E2E_RUN_ID:?the runner sets E2E_RUN_ID}"

name="e2e-cfw-tko-${E2E_RUN_ID}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

cat > "$work/index.js" <<'JS'
export default {
  async fetch(request, env) {
    return new Response("deployed outside Planton");
  }
};
JS

cat > "$work/metadata.json" <<'JSON'
{
  "main_module": "index.js",
  "compatibility_date": "2025-01-15",
  "bindings": [
    {"type": "secret_text", "name": "OUTSIDE_TOKEN", "text": "set-outside-planton"}
  ]
}
JSON

status="$(curl --silent --show-error --output "$work/response.json" --write-out '%{http_code}' \
  --request PUT \
  --header "Authorization: Bearer ${CLOUDFLARE_API_TOKEN}" \
  --form "metadata=@${work}/metadata.json;type=application/json" \
  --form "index.js=@${work}/index.js;filename=index.js;type=application/javascript+module" \
  "https://api.cloudflare.com/client/v4/accounts/${PLANTON_E2E_CLOUDFLARE_ACCOUNT_ID}/workers/scripts/${name}")"

if [ "$status" != "200" ]; then
  echo "uploading ${name} outside Planton failed with HTTP ${status}:" >&2
  cat "$work/response.json" >&2
  exit 1
fi
echo "uploaded ${name} outside Planton, with the secret OUTSIDE_TOKEN"
