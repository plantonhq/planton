# The Cloudflare Pulumi Go SDK, one package per resource, generated from the
# provider's published schema by tools/pulumisdksplit. README.md says why.

# The pulumi-cloudflare provider every Cloudflare Pulumi module runs. Pulumi
# starts this plugin version for every resource the SDK registers.
cloudflare_provider_version=6.25.0

# The Pulumi CLI whose Go generator writes the SDK. Another version may write
# different code, so the generator refuses any other.
pulumi_version=3.267.0

import_base=github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk
repo_root=../../..

SHELL := /bin/bash

.PHONY: build
build:
	@test "$$(pulumi version)" = "v$(pulumi_version)" || { echo "the SDK is generated with Pulumi v$(pulumi_version); this pulumi is $$(pulumi version)" >&2; exit 1; }
	@set -euo pipefail; \
	work=$$(mktemp -d); trap 'rm -rf "$$work"' EXIT; \
	pulumi package get-schema cloudflare@$(cloudflare_provider_version) > "$$work/schema.json"; \
	cd $(repo_root) && go run ./tools/pulumisdksplit -schema "$$work/schema.json" -import-base $(import_base) -out pkg/cloudflare/cloudflaresdk
