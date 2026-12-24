---
title: "Importing Resources"
description: "Bring existing cloud infrastructure under Planton management without recreating it — import resources from any provider into IaC state."
icon: guide
order: 55
tags:
  - Infrastructure
  - Import
  - Infra Components
---

# Importing Resources

Importing brings an existing provider resource — a DNS zone, a database, a VPC — under Planton management without recreating it. The import operation reads the resource from the cloud provider and writes it into the Infra Component's IaC state file. The actual infrastructure is never modified. No resources are created, changed, or destroyed. After import, the resource is tracked through Planton's standard lifecycle — updates, refreshes, and teardown all work as if the resource had been created through the platform from the start.

## Why Import Exists

Not all infrastructure starts inside Planton. Cloud providers auto-create resources as side effects of other operations — purchase a domain and the registrar provisions a DNS zone automatically. Teams adopt Planton after years of manually provisioned infrastructure that already runs in production. And sometimes an Infra Component is created in Planton, but the provider resource it describes already exists — the initial Infra Job fails because it tries to create something that is already there.

In each case, the infrastructure exists on the provider but Planton's IaC state does not know about it. Without import, the only path forward is to destroy the existing resource and recreate it through the platform — a disruptive, risky operation for production infrastructure. Import eliminates that risk by adding the resource to state directly, leaving the actual infrastructure untouched.

## How Import Works

Every import operation runs as an [Infra Job](/docs/infrastructure/infra-jobs) with four stages:

1. **Initialize** — Set up the IaC module, download providers, and configure the state backend. This is the same initialization step that runs for every Infra Job.
2. **Import** — Read the resource from the cloud provider using the identifiers you provide and write it into the IaC state file. Each resource is imported individually. If any import fails, the operation stops — no partial state corruption occurs.
3. **Refresh** — Synchronize the state file with the resource's current configuration on the provider. This confirms that the imported state accurately reflects what exists in the cloud.
4. **Preview** — Compare the imported resource with your configuration and show what a deploy would change. Nothing is applied.

An import never applies anything. It writes to state only, and the preview at the end is there for you to read before you deploy.

```mermaid
sequenceDiagram
    participant You as You
    participant Platform as Planton
    participant Runner as Runner
    participant Cloud as Cloud Provider
    participant State as State Backend

    You->>Platform: Start import (console or CLI)
    Platform->>Runner: Infra Job created
    Runner->>Runner: Initialize workspace
    Runner->>Cloud: Read resource by ID
    Runner->>State: Write to state file
    Runner->>Cloud: Refresh (confirm state)
    Runner->>Runner: Preview (nothing is applied)
    Runner-->>Platform: Progress events
    Platform-->>You: Import succeeded
```

The same [preflight essentials](/docs/infrastructure/infra-jobs#what-gets-resolved-before-execution) apply — the IaC module, provider credentials and state backend must all be resolvable before the Infra Job starts. If any are missing, the preflight check fails with a clear report.

## Provisioner-Specific Identifiers

Import requires different identifiers depending on which IaC provisioner manages the Infra Component. Planton supports three provisioners: Pulumi, Terraform, and OpenTofu. Terraform and OpenTofu both execute HCL modules — existing Terraform modules work with either provisioner without modification.

| Provisioner | Identifiers Required | Example |
|-------------|---------------------|---------|
| Pulumi | Resource type, logical name, provider ID | `cloudflare:index/zone:Zone`, `main`, `abc123` |
| Terraform | Resource address, provider ID | `cloudflare_zone.main`, `abc123` |
| OpenTofu | Resource address, provider ID | `cloudflare_zone.main`, `abc123` |

**Resource type** (Pulumi) follows the `provider:module/resource:Resource` format defined by the Pulumi provider. You can find the type for any resource in the provider's API documentation.

**Resource address** (Terraform and OpenTofu) combines the resource type and the logical name from the HCL module — for example, `cloudflare_zone.main` where `cloudflare_zone` is the resource type and `main` is the name defined in the module.

**Provider ID** is the cloud provider's unique identifier for the resource — the value you would see in the provider's console or API. For a Cloudflare DNS zone, this is the zone ID. For an AWS VPC, it is the VPC ID.

On Google Cloud, use your project's **ID** in a provider ID, not its number. Google often shows names with the number in them, such as `projects/123456789012/secrets/api-key/versions/1`. Imported that way, some resources look like they belong to another project, and the next preview plans to replace them. When the wizard works out the ID for you, it already uses the project's ID.

## Using the Web Console

The import wizard works out as much as it can and asks you only for the rest.

1. **Introduction** — Explains what import does and which state backend will be written to, so you can check the target before you go on.
2. **Discovery** — A read-only preview lists every resource your configuration defines that is not in the state yet. Planton then works out each provider ID from what you already wrote: the resource's name and its settings. If a value can't be worked out, the wizard asks for it and says where to find it. For AWS you can paste the resource's ARN instead.
3. **Confirmation** — Shows the resources and the IDs they will be imported by, along with the Infra Component and state backend. **View Import Commands** shows the commands themselves.

Discovery needs an import recipe: Planton's record of how a kind's resources are identified on their provider. If a kind has no recipe, the wizard shows a form for the resource address and provider ID, or, for Pulumi, the resource type, logical name and provider ID. The same form is there if discovery can't run.

To start an import, open the Infra Component's **IaC** tab and click **Import** on the **Import Resources** row of its **State** section. An Infra Component that no job has run for yet also shows a **Not Deployed Yet** callout whose **Import Existing** opens the same wizard.

<!-- SCREENSHOT: Import wizard introduction step
  Page: /[org]/infra-component/[env]/[resourceKind]/[resourceName]/import
  Action: Show the introduction step with the state backend callout visible
  Focus: The state backend indicator and the three safety points
  Alt: Import wizard introduction step showing which state backend will be written to and explaining that import only updates state
-->

<!-- SCREENSHOT: Import wizard discovery step
  Page: /[org]/infra-component/[env]/[resourceKind]/[resourceName]/import
  Action: Show the discovery step with every resource listed and its ID worked out
  Focus: The discovered resources and the ID each one is imported by
  Alt: Import wizard discovery step listing each resource and the provider ID it will be imported by
-->

## Using the CLI

Each provisioner has its own import command. One command imports one resource:

```bash
# Pulumi: resource type, logical name and provider ID
planton pulumi state import AwsS3Bucket my-data-bucket \
  --type "aws:s3/bucket:Bucket" --name "data" --id "my-data-bucket"

# Terraform: resource address and provider ID
planton terraform state import AwsS3Bucket my-data-bucket \
  --address "aws_s3_bucket.data" --id "my-data-bucket"

# OpenTofu: same flags as Terraform
planton tofu state import AwsS3Bucket my-data-bucket \
  --address "aws_s3_bucket.data" --id "my-data-bucket"
```

Name the Infra Component by its kind and name, as above, or by its ID. To use a manifest file instead, pass it with `-f`.

### Dry run

Add `--dry-run` to print the equivalent native command without creating an Infra Job. Use it to check your arguments first:

```bash
planton tofu state import AwsS3Bucket my-data-bucket \
  --address "aws_s3_bucket.data" --id "my-data-bucket" --dry-run
```

### Provisioner Mismatch Warning

If you run a provisioner-specific command that does not match the Infra Component's actual provisioner — for example, `planton terraform state import` on a Pulumi-provisioned resource — the CLI displays a warning. This is a warning, not an error. The platform determines the actual provisioner from the Infra Component's configuration, not the CLI command path.

## After Import

A successful import means the resource is in the IaC state file. Your configuration may still differ from the resource's real settings. The preview at the end of the import shows each difference. Change your configuration to match the resource, or run an **Update** to change the resource.

Read that preview before you update. If it says a resource will be **replaced**, stop: an update would delete the resource you imported and create a new one. The preview names the setting that causes it. Usually the configuration differs from the real resource and you can correct it. Sometimes the provider never returns a setting, such as a certificate's private key, and it can't be imported cleanly.

Import is the bridge between "this resource exists on a provider" and "Planton manages this resource." The full [Infra Component lifecycle](/docs/infrastructure/infra-components) — updates, refreshes, flow control, and teardown — applies from this point forward.

## Which kinds have a proven import

Planton tests imports against real cloud accounts. A test deploys a kind and removes it from the state. It then imports it using only what a person can read in their cloud, and checks that the next plan changes nothing. `planton catalog get GcpFirewallRule` shows the result for a kind:

| Result | What it means |
|--------|---------------|
| Verified | The import passed that test. |
| Verified, but changed since | It passed, and the module or the recipe has changed after the test. |
| Recipe not proven | A recipe exists, but no test has passed with it yet. When a reason is given, it says why. |
| No recipe | You supply the identifiers yourself. |

These tests run on OpenTofu. You can import a kind whatever its result; the preview shows what you get.

## Error Safety

Import failures do not corrupt state. Every error scenario leaves the state file unchanged:

| Scenario | What Happens |
|----------|--------------|
| Wrong resource type or address | Import fails with a clear error. State unchanged. |
| Wrong provider ID | The provider returns "not found." State unchanged. |
| Resource already in state | Import reports the resource is already managed. No change. |
| State backend inaccessible | Initialize fails before import is attempted. State unchanged. |
| Network interruption during import | Partial import does not persist. Retry is safe. |

Import failure is always safe to retry. The Infra Job records the exact error for troubleshooting.

Import is also how you bring in a resource Pulumi created but could not record. When a Pulumi deploy cannot save its state, every step it saved is kept, and a resource whose create was still in flight is recorded as a pending operation. The next run warns about it. Import that resource here; Planton does not import it automatically.

## Related Documentation

- [Infra Components](/docs/infrastructure/infra-components) — The infrastructure lifecycle that import extends
- [Infra Jobs](/docs/infrastructure/infra-jobs) — The execution model behind every import operation
- [State Backends](/docs/connections/state-backends) — Where import writes the IaC state file
- [Connections](/docs/connections) — How provider credentials are resolved for import
