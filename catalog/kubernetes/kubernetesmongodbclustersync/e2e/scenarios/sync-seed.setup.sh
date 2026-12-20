#!/usr/bin/env bash
# SETUP for the sync proof: writes the marker the verifier reads back on the
# target, into the source cluster (already deployed and ready) with the
# source's operator-managed databaseAdmin, over localhost on its member pod.
# Idempotent: the marker upserts.
set -euo pipefail

ns="e2e-mdb-sync"
cluster="e2e-mdb-sync-source"

secret_key() {
  kubectl get secret "${cluster}-secrets" -n "${ns}" -o "jsonpath={.data.$1}" | base64 -d
}
user="$(secret_key MONGODB_DATABASE_ADMIN_USER)"
password="$(secret_key MONGODB_DATABASE_ADMIN_PASSWORD)"

kubectl exec -n "${ns}" "${cluster}-rs0-0" -c mongod -- \
  mongosh --quiet "mongodb://${user}:${password}@localhost:27017/admin?directConnection=true" \
  --eval "db.getSiblingDB('e2e').sync_markers.updateOne({_id: 'sync-marker'}, {\$set: {written_at: new Date()}}, {upsert: true, writeConcern: {w: 'majority'}});" >/dev/null
echo "  [seed] sync marker written into ${cluster}"
