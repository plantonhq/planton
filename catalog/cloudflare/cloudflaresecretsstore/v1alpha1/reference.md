# CloudflareSecretsStore

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `cloudflare.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

CloudflareSecretsStoreSpec creates the account-level Secrets Store: the
vault that holds secrets consumed by Workers bindings, AI Gateway
authentication, and other Cloudflare surfaces. The store itself is just a
named container -- the secrets inside it are managed by
CloudflareSecretsStoreSecret resources referencing this store.

Three hard provider facts shape how this resource behaves:
  - EVERY field is create-only: changing the name, the account or force
    replaces the store. Replacing deletes the old store first, which
    Cloudflare refuses (409) while it holds secrets unless force was
    already in effect, and with force it takes every secret along. Treat
    the store as permanent infrastructure and name it accordingly.
  - Destroy of a store that still holds secrets is refused unless force is
    set; with force, destroy deletes every secret in it first.
  - Cloudflare currently allows ONE store per account ("default"-style
    deployments): creating a second store fails at the API. If the
    account already has a store (e.g. created from the dashboard), adopt
    it by import instead of creating a new one.

## Example

```yaml
# Complete example manifest for CloudflareSecretsStore. Creates the
# account-level Secrets Store -- the vault Worker bindings and AI Gateway
# authentication consume secrets from. Every field is create-only, and
# Cloudflare allows one store per account: adopt an existing store by import
# instead of creating a second. `force` is left out, so destroy is refused
# while the store holds secrets (set `force: true` at creation only for a
# disposable store).
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareSecretsStore
metadata:
  name: account-secrets
spec:
  account_id: "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d"
  name: account-secrets
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.accountId` | `string` | yes |  |  |
| `spec.name` | `string` | yes |  |  |
| `spec.force` | `bool` |  |  |  |

## Field Details

### spec.accountId

`string` · required

The Cloudflare account the store belongs to.

- rule: account_id must be a 32-character hex string
- rule: {"required":true}

### spec.name

`string` · required

The store's name. Create-only: renaming replaces the store, which fails
while it holds secrets unless force is in effect (and then deletes them).

- rule: {"required":true}

### spec.force

`bool` · optional (explicit presence)

Whether destroying the store first deletes every secret in it. Unset or
false: Cloudflare refuses (409) to delete a store that still holds
secrets, so destroy fails until they are removed. True: destroy, and any
replacement, cascade-deletes the secrets and then the store. Sent only
when set. Decide it at creation: changing it later replaces the store,
and that replacement deletes the store under the setting it was created
with, so it fails while the store holds secrets. An adopted store never
carries force, since Cloudflare does not return it.

## Outputs

Reference an output from another manifest as `valueFrom: {kind: CloudflareSecretsStore, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.store_id` | `string` | The store's ID -- what CloudflareSecretsStoreSecret resources, Worker secrets-store bindings, and AI Gateway authentication reference. |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| CloudflareAiGateway | `spec.storeId` | `status.outputs.store_id` |
| CloudflareSecretsStoreSecret | `spec.storeId` | `status.outputs.store_id` |

## See Also

- [Overview](../README.md)
