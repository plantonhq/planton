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

Beyond Kubernetes, Cloud Ops lists the Compute Engine VMs and Azure VMs in a cloud account, and opens the EC2 instances, Auto Scaling groups, Azure virtual machines and scale sets, Amazon S3 buckets, Cloud Storage buckets and Azure storage accounts Planton deployed — all from the Planton CLI, through the runner's secure connection, without handing out cloud console credentials.

## Why It Matters

Infrastructure administrators typically need to check resource state across multiple cloud accounts and providers — a quick look at which Compute Engine VMs are running, how many storage buckets exist, or whether Azure VMs are healthy. Without Cloud Ops, this means switching between three cloud consoles, each with their own credentials and IAM policies.

Cloud Ops collapses this into a single CLI interface. The credentials stay in customer infrastructure (on the Planton Runner), and the administrator's access is controlled through Planton's connection authorization model rather than per-provider IAM.

<!-- SCREENSHOT: Resource browser CLI output
  Page: Terminal / CLI
  Action: Show the output of planton gcp compute instances list --project acme-prod in table format
  Focus: The Name, Zone, Machine Type, Status, Internal IP and External IP columns
  Alt: CLI output of planton gcp compute instances list showing Compute Engine instances in a table
-->

## AWS Operations

### Amazon EC2 Instances and Auto Scaling Groups

An EC2 instance or Auto Scaling group Planton deployed opens from the **More** menu of its component's page with **Open in Amazon EC2**, and from the terminal:

```bash
planton aws ec2 status ledger-sync --env staging
planton aws ec2 system-log ledger-sync --env staging
planton aws ec2 reboot ledger-sync --env staging
# An Auto Scaling group's scaling activity, with AWS's cause
planton aws ec2 activity -r AwsAutoScalingGroup/ledger-workers --env staging --cause
```

Looking at an instance or a group, and reading an instance's system log, take AWS EC2 Viewer or more. Stopping, starting, rebooting and opening a shell take AWS EC2 Operator. Both are granted in the environment of the component that deploys it. Each act is recorded in your organization's Access Log before it runs. See [EC2 Operations](/docs/operations/ec2-operations) for the full reference.

### Amazon S3 Buckets

A bucket Planton deployed opens from its component's page with **Open in Amazon S3**, and from the terminal:

```bash
planton aws s3 ls s3://acme-logs-dev/invocations/
planton aws s3 cp s3://acme-logs-dev/invocations/log.json.gz ./log.json.gz
planton aws s3 rm s3://acme-logs-dev/fixtures/sample.json
```

Looking at a bucket needs AWS S3 Viewer; reading an object needs AWS S3 Reader; uploading and deleting need AWS S3 Editor, in the bucket's environment. Each act is recorded in your organization's Access Log before it runs. An account's other buckets are listed with the account inventory.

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
planton gcp gcs ls gs://acme-uploads-staging/price-lists/
planton gcp gcs cp gs://acme-uploads-staging/price-lists/menu.pdf ./menu.pdf
planton gcp gcs rm gs://acme-uploads-staging/drafts/old-menu.pdf
planton gcp gcs restore gs://acme-uploads-staging/drafts/old-menu.pdf#1766812345678901
planton gcp gcs access gs://acme-uploads-staging
```

Looking at a bucket needs GCP Cloud Storage Viewer; reading an object needs GCP Cloud Storage Reader; uploading, deleting and restoring need GCP Cloud Storage Editor, in the bucket's environment. Each act is recorded in your organization's Access Log before it runs. Buckets Planton didn't deploy aren't listed.

## Azure Operations

The Azure commands use `planton azure` (or the alias `planton az`).

### Azure Virtual Machines and Scale Sets

A virtual machine or scale set Planton deployed opens from its component's page with **Open in Virtual Machines**, and from the terminal:

```bash
planton azure vm show invoice-renderer --env staging
planton azure vm boot-log invoice-renderer --env staging --follow
planton azure vm ssh invoice-renderer --env staging
planton azure vm deallocate invoice-renderer --env staging
planton azure vm instances invoice-workers --env staging
planton azure vm activity invoice-workers --env staging
```

Looking at a VM or a scale set, or reading a VM's boot diagnostics, needs Azure VM Viewer; starting, restarting and stopping a VM and opening a shell on it need Azure VM Operator, in the component's environment. Each act is recorded in your organization's Access Log before Azure is asked. Nobody needs an Azure login. A shell goes through the Azure Bastion host that serves the VM's network. To list every VM in a subscription, Planton deployed or not, use `planton azure vm list` below. See [Azure Virtual Machines](/docs/operations/azure-vm-operations) for the full reference.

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
planton azure blob list https://acmequotesdev.blob.core.windows.net/quote-documents/2026/12/
planton azure blob download https://acmequotesdev.blob.core.windows.net/quote-documents/2026/12/Q-1001/quote.pdf ./quote.pdf
planton azure blob upload ./quote.pdf https://acmequotesdev.blob.core.windows.net/quote-documents/2026/12/Q-1001/quote.pdf
planton azure blob delete https://acmequotesdev.blob.core.windows.net/quote-documents/drafts/old-quote.pdf
planton azure blob undelete https://acmequotesdev.blob.core.windows.net/quote-documents/drafts/old-quote.pdf
planton azure blob access https://acmequotesdev.blob.core.windows.net
```

Looking at an account needs Azure Blob Storage Viewer; reading a blob needs Azure Blob Storage Reader; uploading, deleting and undeleting need Azure Blob Storage Editor, in the account's environment. Each act is recorded in your organization's Access Log before it runs. Planton reads with Microsoft Entra ID and never uses the account's keys. Storage accounts Planton didn't deploy aren't listed.

## Connection Resolution

All resource browser commands follow the same connection resolution pattern. When you run a command, Cloud Ops determines which credential to use:

1. **Explicit connection** — If `--connection` is provided, use that credential directly
2. **Environment default** — If `--connection` is empty but `--env` is provided, look up the default connection for that environment and provider
3. **Organization default** — If neither is provided, look up the organization-level default connection for the provider

This means you can skip the `--connection` flag entirely if you have [default connections](/docs/connections/default-connections) configured:

```bash
# Uses the org-level default GCP connection
planton gcp compute instances list --project acme-prod

# Uses the environment-level default GCP connection for prod
planton gcp compute instances list --env prod --project acme-prod
```

## Current Scope

The listings on this page cover Compute Engine VMs and Azure VMs, for administrators who name a connection. What Planton deployed opens on a page of its own, where each person acts by their role in its environment: [EC2 instances and Auto Scaling groups](/docs/operations/ec2-operations), [Compute Engine VMs](/docs/operations/compute-engine-operations), [Azure virtual machines and scale sets](/docs/operations/azure-vm-operations), [Amazon S3 buckets](/docs/operations/s3-operations), and the rest the [Operations overview](/docs/operations#supported-providers) lists. Kubernetes has the full operation set — pod management, log streaming, exec, resource editing, and deletion.

## Related Documentation

- [Operations Overview](/docs/operations) — What Cloud Ops is, dual access modes, how the tunnel works
- [Kubernetes Operations](/docs/operations/kubernetes-operations) — Full Kubernetes operations reference
- [Connections > Cloud Providers](/docs/connections/cloud-providers) — How AWS, GCP, and Azure credentials are managed
- [Connections > Default Connections](/docs/connections/default-connections) — How default connection resolution works
