#!/usr/bin/env bash
# SETUP-phase seed for the restore scenario (see planton.dev/e2e-setup-script
# in restore.yaml and the SETUP section of e2e/README.md).
#
# A point-in-time restore names two facts that exist only once the source is
# live: the source's restorable account id (Azure mints an instance id for it
# at creation) and a moment inside its restore window that already holds the
# container. This script reads both and publishes them to the manifest. It
# only reads: nothing is created, so nothing outlives the fixture chain.
#
# Azure answers a container's latest restorable moment with
# `az cosmosdb sql retrieve-latest-backup-time`; continuous backup trails
# writes by a minute or two, so the script waits until that moment is past
# the time this script started (after the container was deployed) and
# restores to it.
set -euo pipefail

RESOURCE_GROUP="planton-oss-e2e-azure-fixture-rg"
ACCOUNT="pe2e-cosrs-${E2E_RUN_ID}"
LOCATION="westus3"
DATABASE="orders"
CONTAINER="orders"

started_epoch="$(date -u +%s)"

# The live source's restorable record. Earlier runs' deleted sources keep
# records of their own under other names; only one live record matches.
source_id=""
for attempt in $(seq 1 40); do
  source_id="$(az cosmosdb restorable-database-account list \
    --account-name "${ACCOUNT}" --location "${LOCATION}" \
    --query "[?deletionTime==null] | [0].id" -o tsv --only-show-errors 2>/dev/null || true)"
  if [ -n "${source_id}" ]; then
    break
  fi
  echo "[setup] no restorable record for ${ACCOUNT} yet (attempt ${attempt}); waiting 15 seconds"
  sleep 15
done
if [ -z "${source_id}" ]; then
  echo "[setup] Azure never listed a restorable record for ${ACCOUNT}" >&2
  exit 1
fi
echo "[setup] source restorable account: ${source_id}"

# The latest restorable moment, as RFC 3339 UTC. Azure's CLI writes it in
# more than one shape across versions (ISO 8601, or a US-style
# "1/1/2027 10:00:00 AM"), so one small parser reads either.
latest_epoch() {
  local raw
  raw="$(az cosmosdb sql retrieve-latest-backup-time \
    --resource-group "${RESOURCE_GROUP}" --account-name "${ACCOUNT}" \
    --database-name "${DATABASE}" --container-name "${CONTAINER}" \
    --location "${LOCATION}" \
    --query "continuousBackupInformation.latestRestorableTimestamp" -o tsv --only-show-errors 2>/dev/null || true)"
  [ -n "${raw}" ] || return 0
  python3 - "${raw}" <<'PY'
import sys
from datetime import datetime, timezone
raw = sys.argv[1].strip()
for fmt in ("%Y-%m-%dT%H:%M:%S.%f%z", "%Y-%m-%dT%H:%M:%S%z", "%m/%d/%Y %I:%M:%S %p"):
    try:
        t = datetime.strptime(raw.replace("Z", "+00:00"), fmt)
    except ValueError:
        continue
    if t.tzinfo is None:
        t = t.replace(tzinfo=timezone.utc)
    print(int(t.timestamp()))
    break
PY
}

restore_epoch=""
for attempt in $(seq 1 40); do
  latest="$(latest_epoch)"
  if [ -n "${latest}" ] && [ "${latest}" -ge $((started_epoch + 60)) ]; then
    restore_epoch="${latest}"
    break
  fi
  echo "[setup] latest restorable moment not past the container yet (attempt ${attempt}); waiting 30 seconds"
  sleep 30
done
if [ -z "${restore_epoch}" ]; then
  echo "[setup] the latest restorable moment never passed the container's creation" >&2
  exit 1
fi
restore_timestamp="$(python3 -c "import sys,datetime; print(datetime.datetime.fromtimestamp(int(sys.argv[1]), datetime.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ'))" "${restore_epoch}")"
echo "[setup] restoring to ${restore_timestamp}"

echo "RESTORE_SOURCE_ID=${source_id}" >> "${E2E_SETUP_OUTPUT}"
echo "RESTORE_TIMESTAMP=${restore_timestamp}" >> "${E2E_SETUP_OUTPUT}"
