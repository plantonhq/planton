# OciPackage

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.shared.ocipackage.v1.OciPackage` -- described once here; every kind that holds it links to this page.

OciPackage names a code package stored in an OCI registry: one file (a
function's zip) pushed as a single-layer artifact, addressed by its
repository and the digest of what was pushed. Every registry speaks it:
Amazon ECR, Google Artifact Registry, Azure Container Registry, GitHub
Container Registry, JFrog, Harbor. Push a zip with any OCI client, for
example `oras push ghcr.io/acme/quote-pricer:1.4.0 function.zip`, and copy
the digest the push prints.

The digest is required, so a package is immutable by construction: the
same manifest deploys the same bytes to every environment, and a new build
is a new digest.

A kind takes a package where its provider takes a local file (a Lambda
function's zip, a Function App's deployment zip). Before the IaC engine
runs, the deploy machine pulls the artifact with its own registry
credentials (`docker login`, a credential helper, or the platform's
registry connection) and places the file where the module reads it (the
planton repository's pkg/iac/stagedassets); the module hands that path to
the provider. A kind carries at most one package.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `repository` | `string` | yes |  |  |
| `digest` | `string` | yes |  |  |

## Field Details

### repository

`string` · required

The registry repository the package was pushed to, with no tag or
digest: the registry host, then the repository path.
Example: "123456789012.dkr.ecr.us-east-1.amazonaws.com/quote-pricer",
"ghcr.io/acme/quote-pricer", "localhost:5000/quote-pricer".

- rule: repository must be a registry host and a repository path with no tag or digest, for example ghcr.io/acme/quote-pricer: put the digest in digest
- rule: {"required":true}

### digest

`string` · required

The digest of the pushed artifact's manifest, as the push printed it:
"sha256:" followed by 64 lowercase hex characters.
Example: "sha256:9f2c6b0e8d1a4f3e7b5c2a9d8e6f4a1b3c5d7e9f0a2b4c6d8e0f1a3b5c7d9e1f".

- rule: digest must be sha256: followed by 64 lowercase hex characters, the digest the push printed
- rule: {"required":true}

## Used By

- AwsLambda
- AzureFunctionAppFlexConsumption
