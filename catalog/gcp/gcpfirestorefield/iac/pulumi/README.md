# GcpFirestoreField - Pulumi Module

This Pulumi (Go) module configures one Firestore field's settings (`firestore.Field`). It is the Pulumi-side implementation of the Planton `GcpFirestoreField` resource kind and has feature parity with the Terraform module.

## Overview

Firestore never creates or deletes a field: the module PATCHes the field's single-field index configuration and TTL policy, and destroy resets both. `index_config.exempt` renders as an index configuration with no indexes; `ttl_config` renders only while it is declared and not switched off. The resource is replaced delete-first (`DeleteBeforeReplace`), because a replacement is the same Firestore field and a create-first replacement would let the old resource's reset undo the new settings. The module enables the Firestore API so a fresh project works first try.

## Usage with Planton CLI

```shell
planton pulumi up --manifest ../../e2e/manifest.yaml --module-dir .
planton pulumi destroy --manifest ../../e2e/manifest.yaml --module-dir .
```

Credentials are provided via IaC input (by the CLI), not in the manifest `spec`. Manifest file: `../../e2e/manifest.yaml`.

## Module Layout

- `main.go`: entrypoint; loads the IaC input and calls the module
- `module/main.go`: provider setup and resource orchestration
- `module/locals.go`: resolved IaC input values
- `module/field.go`: API enablement and the field's settings
- `module/outputs.go`: output keys (must match `outputs.proto`)

## Outputs

| Name | Description |
|------|-------------|
| `name` | Fully qualified field resource name |
