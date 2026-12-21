# GKE Workload Identity

The standard operator on GKE, with its own keyless identity for backup storage: what keyless MongoDB backups and restores on Cloud Storage need on the operator's side.

## When to Use

- KubernetesMongodb clusters on GKE back up to Cloud Storage with `keyless: true`.
- You restore those backups (the operator checks a backup in the bucket before a restore), or delete backups with `percona.com/delete-backup` (the operator deletes the data).

## How It Works

The chart's ServiceAccount carries the `iam.gke.io/gcp-service-account` annotation naming the `psmdb-operator` Google service account, so the operator reads the bucket through GKE Workload Identity with no key. The Google side needs two more resources around it:

- a `GcpGkeWorkloadIdentityBinding` whose `ksaNamespace` and `ksaName` reference this resource's `namespace` and `service_account_name` outputs, letting the operator's ServiceAccount act as the Google service account;
- each cluster's `GcpGcsBucket` granting that Google service account access, beside the grant to the database's own backup identity.

The operator serves every cluster it watches, so it has one identity of its own, granted on each cluster's bucket, rather than borrowing a database's.

## Key Configuration Choices

- **`workload_identity.gke` by reference.** The email comes from the `psmdb-operator` GcpServiceAccount, so a renamed identity follows through.
- **The rest is the standard preset:** own-namespace watch, the pinned chart, telemetry off, structured logs, explicit control-plane resources.

## Prerequisites

- A GKE cluster with Workload Identity enabled.
- A keyless `GcpServiceAccount` named `psmdb-operator`.

## Placeholders to Replace

None: rename `psmdb-operator` to your Google service account's resource name.
