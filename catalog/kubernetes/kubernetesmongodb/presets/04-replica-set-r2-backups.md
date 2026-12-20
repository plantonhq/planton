# Replica Set with Cloudflare R2 Backups

The production replica set, on any Kubernetes cluster, backed up nightly to Cloudflare R2 over its S3 API with point-in-time recovery. R2 charges no egress, so restoring into another cloud costs nothing to read.

## When to Use

- Clusters outside a cloud with keyless object storage, or a team standardized on R2.
- Backups that may be restored in another provider.

## How It Works

The `s3` storage points at R2's S3 endpoint for the account, with path-style addressing. Its keys come from a KubernetesSecret holding an R2 API token's S3 keys under the names Percona Backup for MongoDB reads.

## Key Configuration Choices

- **`region: auto` and `forcePathStyle: true`.** What R2's S3 API expects.
- **`credentialsSecret` by reference.** The keys never appear in this manifest: the KubernetesSecret takes them from managed secrets (`$secret/...`).
- **`type: logical`.** A portable dump, restorable into any MongoDB version the backup's format supports.

## Prerequisites

- An R2 bucket and an R2 API token with object read and write on it.
- A `KubernetesSecret` named `prod-mongo-r2-keys` in `prod-mongo`, with `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` from the token's S3 keys.

## Placeholders to Replace

| Placeholder | Description |
|---|---|
| `<r2-bucket>` | The R2 bucket the backups go to. |
| `<cloudflare-account-id>` | The Cloudflare account that owns the bucket. |
