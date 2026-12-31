# GCP Firestore Field

Declares the settings Firestore keeps for one field of a collection group: its single-field indexes and its time-to-live policy. A TTL policy turns a timestamp field into each document's expiry date, and Firestore deletes expired documents in the background with no cleanup job of your own. An index override narrows the automatic single-field indexes, adds collection-group indexes, or exempts a field from indexing altogether, which removes the write cost and hotspots that large or ever-increasing values cause.

## What Gets Created

When you deploy this Infra Component, the IaC module configures:

- **Firestore field settings**: the index configuration and TTL policy of one field (`fields/{field}` under a collection group) in the target database
- **TTL policy**: present when `ttlConfig` is declared; Firestore then works through existing documents in the background (`CREATING`) and covers every document once it finishes (`ACTIVE`)
- **Single-field index override**: present when `indexConfig` is declared; the field keeps exactly the listed indexes, or none with `exempt: true`
- **Firestore API enablement**: `firestore.googleapis.com` enabled in the target project (never disabled on destroy)

Firestore never creates or deletes a field. Destroying this component resets the field: it returns to its inherited indexes and its TTL policy is turned off. Documents are never touched.

## Before You Deploy

### Planton Setup

- **GCP Provider Connection**: an active connection in the Connect module with credentials for the target GCP project. Map it as the default for your environment, or specify it explicitly when creating the Infra Component.
- **Planton Runner**: required when using Runner-based credential delivery. Not needed for inline credentials or browser OAuth authentication modes.

### GCP Project

- **A Firestore database** in the target project. Leave `database` empty to target the project's `"(default)"` database, or reference a `GcpFirestoreDatabase` Infra Component.

## Deploy

### Console

Open the deployment store, find **GCP Firestore Field**, and click **Deploy**. The creation wizard walks you through preset selection, environment and connection configuration, and spec fields. Start from the **TTL on a Timestamp Field** preset in the [Presets](#presets) tab to expire documents automatically.

### CLI

Create a manifest and apply it:

```yaml
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpFirestoreField
metadata:
  name: sessions-expires-at
  org: acme-corp
  env: prod
spec:
  collection: sessions
  field: expiresAt
  ttlConfig: {}
```

```shell
planton apply -f firestore-field.yaml
```

This turns on TTL for the `expiresAt` field of every `sessions` collection in the default database: each session document is deleted after the moment its `expiresAt` holds. An Infra Job tracks the change in real time.

### InfraChart

When deploying as part of a multi-resource environment, use references to wire the field to a Firestore database deployed in the same InfraPipeline:

```yaml
spec:
  database:
    valueFrom:
      kind: GcpFirestoreDatabase
      name: app-database
      fieldPath: status.outputs.database_name
  collection: sessions
  field: expiresAt
  ttlConfig: {}
```

The InfraPipeline resolves the dependency graph, deploys the database first, then configures its fields.

## Key Configuration

These are the most important decisions when configuring a Firestore field. Explore the full field reference in the [API Explorer](#api-explorer) tab.

**TTL policy** - Declaring `ttlConfig` makes the field the collection group's TTL field. A document expires at the timestamp its field holds, plus `expirationOffset` when set (`"2592000s"` keeps documents 30 days past a `createdAt`). A document whose value is missing or not a timestamp never expires. Deletion is typically within 24 hours after expiry, not instant, and queries return expired documents until then, so filter on the timestamp where that matters. One TTL field per collection group. TTL works on every edition.

**Clones and restores** - A database cloned or restored from a backup does not carry its TTL policies. Declare this component again against the new database, or the restored data never expires.

**Index exemption** - `indexConfig: {exempt: true}` keeps no single-field index for the field. Exempt a large value nobody filters on, or a timestamp or counter written at a high rate, whose index would become a write hotspot. A TTL timestamp is often both, so the two settings are commonly declared together. A query that filters or orders on an exempt field then needs a composite index (`GcpFirestoreIndex`).

**Explicit indexes** - `indexConfig.indexes` replaces the inherited indexes with exactly the listed ones: an `order` (`ASCENDING`/`DESCENDING`) or `arrayConfig: CONTAINS` per entry, at `COLLECTION` (the default) or `COLLECTION_GROUP` scope. Firestore never creates collection-group single-field indexes on its own, so a collection-group query on one field needs one declared here. The `*` field sets the collection group's default indexes for every field without an override. Single-field index settings apply to Standard-edition databases; an Enterprise-edition database declares them as `GcpFirestoreIndex` components.

**Changes** - Index changes and turning TTL on or off update the field in place. Changing the project, database, collection, field, or the TTL offset replaces the component: the old settings are reset, then the new ones are written.

**Lifecycle controls** - `skipWait` returns as soon as Google accepts a change instead of waiting for the index build or TTL rollout. `deletionPolicy: PREVENT` makes a destroy fail, protecting a TTL policy or exemption a workload depends on; `ABANDON` stops managing the field and leaves its settings live.

## Outputs and Dependencies

### What This Kind Consumes

| Dependency | Field | Reference Path |
|------------|-------|-------------------|
| **GCP Project** (optional) | `projectId` | `status.outputs.project_id` |
| **GCP Firestore Database** (optional) | `database` | `status.outputs.database_name` |

### What This Kind Provides

After provisioning, `status.outputs` contains values that downstream Infra Components can reference:

| Output | Description | Common Downstream Use |
|--------|-------------|----------------------|
| `name` | Full field resource name (`projects/{project}/databases/{database}/collectionGroups/{collection}/fields/{field}`) | Firestore Admin API calls addressing the field |

## Common Patterns

Browse the [Presets](#presets) tab for ready-to-deploy configurations.

**TTL on a Timestamp Field** - Expire sessions, one-time codes, carts, or event logs at a time each document carries, with Firestore doing the deletes. Start from the **TTL on a Timestamp Field** preset.

**Exempt a High-Write Field** - Stop indexing a `createdAt` or sequence field written at a high rate, or a large value nobody filters on. Start from the **Exempt a High-Write Field from Single-Field Indexing** preset.

## Works With

- [**GCP Firestore Database**](/infra/catalog/gcp/firestore-database) - provides the database the field belongs to
- [**GCP Firestore Index**](/infra/catalog/gcp/firestore-index) - the composite indexes a query on an exempt field needs, and an Enterprise database's single-field indexes
- [**GCP Project**](/infra/catalog/gcp/project) - provides the GCP project when it differs from the connection default
