#!/usr/bin/env bash
# SETUP for the restore-by-reference scenario: waits for the referenced
# KubernetesMongodbBackup (the scenario's fixture, applied before this
# script) to be ready, then writes a marker into the cluster the backup
# cannot hold. A restore of that backup takes the cluster back to it, so the
# verifier asserts the marker is gone. Everything lands inside the
# fixture-owned cluster and namespace, so DEPENDENCIES-DOWN removes it.
# Idempotent: the marker upserts.
set -euo pipefail

ns="e2e-mdb-backup"
cluster="e2e-mdb-backup-src"
backup="e2e-mdb-restore-ref-backup"

for i in $(seq 1 96); do
  state="$(kubectl get psmdb-backup "${backup}" -n "${ns}" -o jsonpath='{.status.state}' 2>/dev/null || true)"
  case "${state}" in
    ready) break ;;
    error|canceled) echo "  [seed] backup ${backup} is ${state}: $(kubectl get psmdb-backup "${backup}" -n "${ns}" -o jsonpath='{.status.error}')" >&2; exit 1 ;;
  esac
  sleep 5
done
[ "${state}" = "ready" ] || { echo "  [seed] backup ${backup} never reached ready (last state: ${state:-none})" >&2; exit 1; }
echo "  [seed] backup ${backup} ready -> $(kubectl get psmdb-backup "${backup}" -n "${ns}" -o jsonpath='{.status.destination}')"

secret_key() {
  kubectl get secret "${cluster}-secrets" -n "${ns}" -o "jsonpath={.data.$1}" | base64 -d
}
user="$(secret_key MONGODB_DATABASE_ADMIN_USER)"
password="$(secret_key MONGODB_DATABASE_ADMIN_PASSWORD)"

kubectl exec -n "${ns}" "${cluster}-rs0-0" -c mongod -- \
  mongosh --quiet "mongodb://${user}:${password}@localhost:27017/admin?directConnection=true" \
  --eval "db.getSiblingDB('e2e').dr_markers.updateOne({_id: 'marker-after-backup'}, {\$set: {written_at: new Date()}}, {upsert: true, writeConcern: {w: 'majority'}});" >/dev/null
echo "  [seed] marker-after-backup written: the restore must take it away"
