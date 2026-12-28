---
title: "Resource Browser"
description: "Browse and list provider resources across AWS, GCP, and Azure from a single CLI without distributing cloud console credentials"
icon: cloud
order: 30
tags:
  - Cloud Ops
  - AWS
  - GCP
  - Azure
  - Multi-Cloud
---

# Resource Browser

Beyond Kubernetes, Cloud Ops provides resource listing operations across AWS, GCP, and Azure. List EC2 instances, Compute Engine VMs and Azure VMs, and open the Amazon S3 buckets, Cloud Storage buckets and Azure storage accounts Planton deployed — all from the Planton CLI, all routed through the secure tunnel without distributing cloud console credentials.

## Why It Matters

Infrastructure administrators typically need to check resource state across multiple cloud accounts and providers — a quick look at which EC2 instances are running, how many storage buckets exist, or whether Azure VMs are healthy. Without Cloud Ops, this means switching between three cloud consoles, each with their own credentials and IAM policies.

Cloud Ops collapses this into a single CLI interface. The credentials stay in customer infrastructure (on the Planton Runner), and the administrator's access is controlled through Planton's connection authorization model rather than per-provider IAM.

<!-- SCREENSHOT: Resource browser CLI output
  Page: Terminal / CLI
  Action: Show the output of a planton aws ec2 describe-instances command in table format
  Focus: The tabular output showing instance IDs, types, states, and regions
  Alt: CLI output of planton aws ec2 describe-instances showing EC2 instances in table format with status indicators
-->

## AWS Operations

### List EC2 Instances

List EC2 instances with optional filters:

```bash
planton aws ec2 describe-instances --connection aws-prod --region us-east-1
```

The `describe-instances` command (also aliased as `ls`) accepts the following flags:

| Flag | Required | Default | Description |
|------|----------|---------|-------------|
| `--region` | Yes | — | AWS region to query |
| `--connection` | No | — | AWS connection slug (uses default if empty) |
| `--env` | No | — | Environment slug for default connection resolution |
| `--instance-ids` | No | — | Specific instance IDs to describe |
| `--filters` | No | — | Filter expressions in `Name=value` format |
| `--output` | No | table | Output format: `table`, `json`, `yaml` |

Filter examples:

```bash
# List only running instances
planton aws ec2 ls --connection aws-prod --region us-east-1 \
  --filters "instance-state-name=running"

# Filter by instance type
planton aws ec2 ls --connection aws-prod --region us-west-2 \
  --filters "instance-type=t3.medium"
```

### Amazon S3 Buckets

A bucket Planton deployed opens from its component's page with **Open in Amazon S3**, and from the terminal:

```bash
planton s3 ls s3://acme-logs-dev/invocations/
planton s3 cp s3://acme-logs-dev/invocations/log.json.gz ./log.json.gz
planton s3 rm s3://acme-logs-dev/fixtures/sample.json
```

Looking at a bucket needs S3 Viewer; reading an object needs S3 Reader; uploading and deleting need S3 Editor, in the bucket's environment. Each act is recorded in your organization's Access Log before it runs. An account's other buckets are listed with the account inventory.

## GCP Operations

The GCP commands use `planton gcp` (or the alias `planton gcloud`).

### List Compute Engine Instances

List VM instances in a project:

```bash
planton gcp compute instances list --connection gcp-prod --project my-gcp-project
```

The `list` command (also aliased as `ls`) accepts the following flags:

| Flag | Required | Default | Description |
|------|----------|---------|-------------|
| `--project` | Yes | — | GCP project ID |
| `--connection` | No | — | GCP connection slug (uses default if empty) |
| `--env` | No | — | Environment slug for default connection resolution |
| `--zone` | No | - (all zones) | GCP zone to query |
| `--filter` | No | — | GCP filter expression |
| `--output` | No | table | Output format: `table`, `json`, `yaml` |

Filter examples:

```bash
# List only running instances
planton gcp compute instances ls --connection gcp-prod --project my-project \
  --filter "status=RUNNING"

# Filter by label
planton gcp compute instances ls --connection gcp-prod --project my-project \
  --filter "labels.env=production"
```

### Cloud Storage Buckets

A bucket Planton deployed opens from its component's page with **Open in Cloud Storage**, and from the terminal:

```bash
planton gcs ls gs://acme-uploads-staging/price-lists/
planton gcs cp gs://acme-uploads-staging/price-lists/menu.pdf ./menu.pdf
planton gcs rm gs://acme-uploads-staging/drafts/old-menu.pdf
planton gcs restore gs://acme-uploads-staging/drafts/old-menu.pdf#1766812345678901
planton gcs access gs://acme-uploads-staging
```

Looking at a bucket needs Cloud Storage Viewer; reading an object needs Cloud Storage Reader; uploading, deleting and restoring need Cloud Storage Editor, in the bucket's environment. Each act is recorded in your organization's Access Log before it runs. Buckets Planton didn't deploy aren't listed.

## Azure Operations

The Azure commands use `planton azure` (or the alias `planton az`).

### List Virtual Machines

List VMs in an Azure subscription:

```bash
planton azure vm list --connection azure-prod --subscription my-subscription-id
```

The `list` command (also aliased as `ls`) accepts the following flags:

| Flag | Required | Default | Description |
|------|----------|---------|-------------|
| `--subscription` | Yes | — | Azure subscription ID |
| `--connection` | No | — | Azure connection slug (uses default if empty) |
| `--env` | No | — | Environment slug for default connection resolution |
| `-g, --resource-group` | No | — | Filter VMs to a specific resource group |
| `--output` | No | table | Output format: `table`, `json`, `yaml` |

### Azure Blob Storage

A storage account Planton deployed opens from its component's page with **Open in Blob Storage**, and from the terminal:

```bash
planton blob list https://acmequotesdev.blob.core.windows.net/quote-documents/2026/12/
planton blob download https://acmequotesdev.blob.core.windows.net/quote-documents/2026/12/Q-1001/quote.pdf ./quote.pdf
planton blob upload ./quote.pdf https://acmequotesdev.blob.core.windows.net/quote-documents/2026/12/Q-1001/quote.pdf
planton blob delete https://acmequotesdev.blob.core.windows.net/quote-documents/drafts/old-quote.pdf
planton blob undelete https://acmequotesdev.blob.core.windows.net/quote-documents/drafts/old-quote.pdf
planton blob access https://acmequotesdev.blob.core.windows.net
```

Looking at an account needs Blob Storage Viewer; reading a blob needs Blob Storage Reader; uploading, deleting and undeleting need Blob Storage Editor, in the account's environment. Each act is recorded in your organization's Access Log before it runs. Planton reads with Microsoft Entra ID and never uses the account's keys. Storage accounts Planton didn't deploy aren't listed.

## Connection Resolution

All resource browser commands follow the same connection resolution pattern. When you run a command, Cloud Ops determines which credential to use:

1. **Explicit connection** — If `--connection` is provided, use that credential directly
2. **Environment default** — If `--connection` is empty but `--env` is provided, look up the default connection for that environment and provider
3. **Organization default** — If neither is provided, look up the organization-level default connection for the provider

This means you can skip the `--connection` flag entirely if you have [default connections](/docs/connections/default-connections) configured:

```bash
# Uses the org-level default AWS connection
planton aws ec2 ls --region us-east-1

# Uses the environment-level default AWS connection for prod
planton aws ec2 ls --env prod --region us-east-1
```

## Current Scope

AWS, GCP, and Azure operations currently support resource listing. Kubernetes has the full operation set — pod management, log streaming, exec, resource editing, and deletion.

The Cloud Ops architecture is provider-extensible. The same tunnel routing, connection resolution, and authorization model applies across all providers. Richer operation sets for non-Kubernetes providers will be added based on demand.

## Related Documentation

- [Operations Overview](/docs/operations) — What Cloud Ops is, dual access modes, how the tunnel works
- [Kubernetes Operations](/docs/operations/kubernetes-operations) — Full Kubernetes operations reference
- [Connections > Cloud Providers](/docs/connections/cloud-providers) — How AWS, GCP, and Azure credentials are managed
- [Connections > Default Connections](/docs/connections/default-connections) — How default connection resolution works
