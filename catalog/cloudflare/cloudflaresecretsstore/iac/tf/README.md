# CloudflareSecretsStore Terraform Module

Terraform IaC module for the account-level Secrets Store.

## Architecture

```
provider.tf   — Cloudflare provider configuration (~> 5.23)
variables.tf  — Input variables mirroring CloudflareSecretsStoreSpec (generated)
main.tf       — cloudflare_secrets_store
outputs.tf    — store_id
```

## Behavior

Every argument is create-only at the API (the provider's Update is an empty stub; every field forces replacement). Cloudflare refuses (409) to delete a store that still holds secrets unless `force` is in effect; with `force`, destroy (or a replacement) deletes every secret first. `force` is sent only when set. Cloudflare allows one store per account: adopt an existing store by import (`{account_id}/{store_id}`) instead of creating a second.

## Outputs

| Name | Description |
|------|-------------|
| `store_id` | The store's ID -- what secrets, Worker bindings, and AI Gateway authentication reference |

## Provider Version

Uses `cloudflare/cloudflare ~> 5.23`.
