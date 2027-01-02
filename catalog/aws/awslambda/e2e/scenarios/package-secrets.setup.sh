#!/usr/bin/env bash
# SETUP-phase seed for the package-secrets scenario (see
# planton.dev/e2e-setup-script in package-secrets.yaml and the SETUP section
# of e2e/README.md).
#
# Pushes the committed fixtures/package/ folder, zipped, into the fixture ECR
# repository (fixtures/package-repo.yaml, named by the lane's run id) as a
# single-layer artifact -- what `oras push <repository>:<tag> function.zip`
# writes -- and publishes PACKAGE_REPOSITORY and PACKAGE_DIGEST for the
# manifest. The same files push the same digest, so a retry is idempotent,
# and the artifact dies with the repository at DEPENDENCIES-DOWN (forceDelete).
set -euo pipefail

go run ./e2e/framework/ociregistry/cmd/ocipush \
  --region us-west-2 \
  --repository-name "planton-oss-e2e/lambda-${E2E_RUN_ID}" \
  --dir catalog/aws/awslambda/e2e/fixtures/package \
  --output "${E2E_SETUP_OUTPUT}"
