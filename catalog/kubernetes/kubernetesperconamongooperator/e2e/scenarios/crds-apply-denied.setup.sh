#!/usr/bin/env bash
# SETUP for the CRD-permission refusal: start from a cluster that holds none of
# the operator's definitions, so "no definition carries this lane's version"
# proves exactly that the denied deploy wrote nothing. Other lanes keep the
# definitions on purpose (the minimal lane, and every MongoDB kind's operator
# prerequisite, at the chart the catalog installs by default), and the
# percona-mongodb-crds exclusive class keeps those lanes from running beside
# this one. A definition still in use by an object is never removed: the lane
# fails, naming it, rather than delete someone's data.
set -euo pipefail

group="psmdb.percona.com"
for crd in $(kubectl get crd -o name | grep "\.${group}\$" || true); do
  plural="${crd#customresourcedefinition.apiextensions.k8s.io/}"
  plural="${plural%%.*}"
  in_use="$(kubectl get "${plural}.${group}" -A --no-headers 2>/dev/null | wc -l | tr -d ' ')"
  if [ "${in_use}" != "0" ]; then
    echo "  [setup] ${crd#*/} still has ${in_use} object(s); the refusal lane needs a cluster without the operator's definitions" >&2
    exit 1
  fi
  kubectl delete "${crd}" --wait=true >/dev/null
  echo "  [setup] removed the kept definition ${crd#*/}"
done
