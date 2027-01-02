#!/usr/bin/env bash
# SETUP-phase seed for the package scenario (see planton.dev/e2e-setup-script
# in package.yaml and the SETUP section of e2e/README.md).
#
# Lays the committed fixtures/package/ app out the way Flex runs it without a
# remote build -- host.json at the root, production node_modules beside it --
# and pushes it, zipped, into the fixture ECR repository (package-repo.yaml,
# named by the lane's run id) as a single-layer artifact: what
# `oras push <repository>:<tag> app.zip` writes. A second push adds one file,
# so the second act deploys a different digest. Publishes PACKAGE_REPOSITORY,
# PACKAGE_DIGEST and PACKAGE_DIGEST_V2; both artifacts die with the repository
# at DEPENDENCIES-DOWN (forceDelete).
set -euo pipefail

work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT
cp -R catalog/azure/azurefunctionappflexconsumption/e2e/fixtures/package/. "${work}/app"
(cd "${work}/app" && npm install --omit=dev --no-package-lock --no-audit --no-fund --loglevel=error)

push() {
  go run ./e2e/framework/ociregistry/cmd/ocipush \
    --region us-west-2 \
    --repository-name "planton-oss-e2e/azflex-${E2E_RUN_ID}" \
    --dir "${work}/app" \
    --tag "$1" \
    --variable-suffix "$2" \
    --output "${E2E_SETUP_OUTPUT}"
}

push e2e-1 ""
echo "2" > "${work}/app/release.txt"
push e2e-2 "_V2"
