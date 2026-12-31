# GCP Firestore Field

Declares one Firestore field's settings (`google_firestore_field`): its single-field indexes and its time-to-live (TTL) policy, on a collection group of an existing Firestore database.

## What Gets Created

When you deploy a GcpFirestoreField resource, Planton configures:

- **Field settings**: a `google_firestore_field` on the specified collection group and field, carrying the declared single-field index configuration and TTL policy; the Firestore API is enabled automatically

Firestore never creates or deletes a field. Deploying writes the field's settings; destroying resets them (the field returns to its inherited indexes and its TTL policy is turned off). Documents are never touched.

## Prerequisites

- **GCP credentials** configured via environment variables or Planton provider config
- **An existing Firestore database** (deploy via GcpFirestoreDatabase first)
- **IAM permissions**: see [`iac/permissions.yaml`](iac/permissions.yaml) for the least-privilege permission set the deploying principal needs

## Quick Start

Create a file `field.yaml`:

```yaml
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpFirestoreField
metadata:
  name: sessions-expires-at
spec:
  database:
    valueFrom:
      kind: GcpFirestoreDatabase
      name: prod-firestore
      fieldPath: status.outputs.database_name
  collection: sessions
  field: expiresAt
  ttlConfig: {}
  indexConfig:
    exempt: true
```

Deploy:

```shell
planton apply -f field.yaml
```

## Configuration Reference

### Required Fields

| Field | Type | Description | Validation |
|-------|------|-------------|------------|
| `collection` | `string` | Collection group ID (in Datastore mode, the kind). Replaces on change. | Required, no `/` |
| `field` | `string` | Field path (`expiresAt`, `audit.updatedAt`, or `*` for the group's default indexes). Replaces on change. | Required |

### Index Configuration (`indexConfig`, Standard edition)

| Field | Type | Description |
|-------|------|-------------|
| `indexConfig.exempt` | `bool` | `true` keeps no single-field index for the field. Never beside `indexes`. |
| `indexConfig.indexes[].order` | `string` | `ASCENDING` or `DESCENDING`. |
| `indexConfig.indexes[].arrayConfig` | `string` | `CONTAINS` for array-contains queries. Exactly one of `order` / `arrayConfig` per index. |
| `indexConfig.indexes[].queryScope` | `string` | `COLLECTION` (default) or `COLLECTION_GROUP`. |

Leave `indexConfig` out to keep the inherited indexes.

### TTL Policy (`ttlConfig`, every edition)

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `ttlConfig` | `object` | unset (TTL off) | Declaring it turns TTL on for this field. |
| `ttlConfig.enabled` | `bool` | `true` | `false` keeps the block while turning TTL off. |
| `ttlConfig.expirationOffset` | `string` | none | Seconds added to the timestamp, `"1s"` to `"2147483647s"`. Replaces on change. |

### Optional Fields

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `projectId` | `StringValueOrRef` | provider default | GCP project owning the database. |
| `database` | `StringValueOrRef` | `(default)` | Database name. Replaces on change. |
| `skipWait` | `bool` | `false` | Return once Google accepts the change instead of waiting for the operation that applies it. |
| `deletionPolicy` | `string` | `DELETE` | `PREVENT` fails destroys; `ABANDON` unmanages the field and leaves its settings live. |

## Outputs

| Output | Type | Description |
|--------|------|-------------|
| `name` | `string` | Fully qualified field resource name |

## Important Notes

- **Expiry is not instant**: expired documents are typically deleted within 24 hours after expiry, and queries return them until then.
- **One TTL field per collection group**; the `*` wildcard field cannot carry one.
- **Clones and restores do not carry TTL policies**: declare this resource again against the new database.
- **Enterprise edition**: TTL works there; single-field indexes are declared as GcpFirestoreIndex resources instead of `indexConfig`.
- **No labels surface**: Firestore fields do not support GCP labels; both engines skip labels identically.

## Related Kinds

- [GcpFirestoreDatabase](/docs/catalog/gcp/gcpfirestoredatabase): the database the field belongs to
- [GcpFirestoreIndex](/docs/catalog/gcp/gcpfirestoreindex): composite indexes, the ones a query on an exempt field needs
- [GcpProject](/docs/catalog/gcp/gcpproject): the project the database lives in

## Deployment Methods

### Pulumi (Go)

See [`iac/pulumi/README.md`](iac/pulumi/README.md).

### Terraform

See [`iac/tf/README.md`](iac/tf/README.md).

For copy-paste ready manifests, see the [presets](presets/).

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
