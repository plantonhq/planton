# GcpFirestoreField

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `gcp.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

GcpFirestoreFieldSpec declares the settings Firestore keeps for one field
of one collection group: its single-field indexes and its time-to-live
(TTL) policy.

Firestore indexes every field of every document automatically (an
ascending and a descending index, plus an array-contains index for
arrays). A field override replaces those automatic indexes for one field:
it narrows them, adds a collection-group scope, or exempts the field from
single-field indexing altogether. A TTL policy names a timestamp field
whose value is the moment a document expires; Firestore then deletes
expired documents in the background.

Behaviors a reader should know before declaring one:

  - A field is never created or deleted in Firestore. Deploying this
    resource writes the field's settings; destroying it resets them: the
    field goes back to the database's automatic indexes and its TTL
    policy is turned off. Documents are never touched.
  - TTL works on every edition. Single-field index settings apply to
    Standard-edition databases; on an Enterprise-edition database,
    single-field indexes are declared as GcpFirestoreIndex resources
    instead.
  - A collection group has at most one TTL field.
  - Expired documents are typically deleted within 24 hours after their
    expiry, not at the instant they expire. Queries still return an
    expired document until it is deleted, so filter on the timestamp when
    an expired document must never be read.
  - A clone or a restore of a database does not carry its TTL policies:
    declare this resource again against the new database.
  - Changing project_id, database, collection, field, or
    ttl_config.expiration_offset (setting one included) replaces the
    resource: the old settings are reset, then the new ones are written.
    A change to index_config, or turning TTL on or off without an offset,
    updates the field in place.

## Example

```yaml
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpFirestoreField
metadata:
  name: sessions-expires-at
spec:
  # GCP project owning the database. Replace with your project ID.
  projectId:
    value: my-gcp-project-123

  # Firestore database -- empty would fall back to "(default)".
  database:
    value: my-firestore-db

  # The collection group and the timestamp field each document expires by.
  collection: sessions
  field: expiresAt

  # TTL on: each session document is deleted in the background, typically
  # within 24 hours after the moment its expiresAt holds.
  ttlConfig: {}

  # A TTL timestamp is a write hotspot when indexed and nobody filters on
  # it: exempt it from single-field indexing.
  indexConfig:
    exempt: true
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.projectId` | `string \| valueFrom` |  |  | GcpProject (`status.outputs.project_id`) |
| `spec.database` | `string \| valueFrom` |  |  | GcpFirestoreDatabase (`status.outputs.database_name`) |
| `spec.collection` | `string` | yes |  |  |
| `spec.field` | `string` | yes |  |  |
| `spec.indexConfig` | `GcpFirestoreFieldIndexConfig` |  |  |  |
| `spec.indexConfig.indexes` | `[]GcpFirestoreFieldIndex` |  |  |  |
| `spec.indexConfig.indexes[].order` | `string` |  |  |  |
| `spec.indexConfig.indexes[].arrayConfig` | `string` |  |  |  |
| `spec.indexConfig.indexes[].queryScope` | `string` |  |  |  |
| `spec.indexConfig.exempt` | `bool` |  |  |  |
| `spec.ttlConfig` | `GcpFirestoreFieldTtlConfig` |  |  |  |
| `spec.ttlConfig.enabled` | `bool` |  | `true` |  |
| `spec.ttlConfig.expirationOffset` | `string` |  |  |  |
| `spec.skipWait` | `bool` |  |  |  |
| `spec.deletionPolicy` | `string` |  |  |  |

## Field Details

### spec.projectId

`string | valueFrom`

GCP project owning the database. Can be a literal project ID or a
reference to a GcpProject resource. If omitted, the provider's default
project is used. Changing it replaces the resource.

- references: GcpProject (`status.outputs.project_id`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: GcpProject, name: <that resource's name>, fieldPath: status.outputs.project_id}}

### spec.database

`string | valueFrom`

The Firestore database the field belongs to: the database name (a
GcpFirestoreDatabase reference resolves to it). Empty falls back to the
project's "(default)" database. Changing it replaces the resource.

- references: GcpFirestoreDatabase (`status.outputs.database_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: GcpFirestoreDatabase, name: <that resource's name>, fieldPath: status.outputs.database_name}}

### spec.collection

`string` · required

The collection group the field belongs to: the collection ID shared by
every collection with that ID anywhere in the database (e.g.
"sessions"). In a Datastore-mode database this is the kind. Changing it
replaces the resource.

- rule: collection is a collection group ID such as "sessions", not a path: drop every "/" and keep the last segment
- rule: {"required":true}

### spec.field

`string` · required

The field path within each document, dot-separated for a nested map
field (e.g. "expiresAt" or "audit.updatedAt"); a segment holding
characters other than letters, digits and underscores is quoted in
backticks as Firestore field paths require. "*" names the collection
group's wildcard field: index_config there sets the default
single-field indexes for every field of the group that has no override
of its own. Changing it replaces the resource.

- rule: {"required":true}

### spec.indexConfig

`GcpFirestoreFieldIndexConfig`

The field's single-field index settings. Leave it unset and the field
keeps the indexes it inherits (the database's automatic indexes, or
the collection group's "*" override). Declare it and the field's
indexes become exactly what it lists: either the indexes in `indexes`,
or none at all with `exempt: true`.

Standard-edition databases only: Enterprise-edition databases declare
single-field indexes as GcpFirestoreIndex resources. Updates in place;
Firestore rebuilds the field's indexes in the background.

- rule: exempt: true removes every single-field index from the field, so it cannot be set beside indexes: keep exempt or the list of indexes, not both
- rule: index_config must say what the field's indexes become: list at least one index, or set exempt: true to remove them all (leave index_config out to keep the inherited indexes)
- rule: each index may appear only once: two entries name the same order or array_config at the same query_scope (an empty query_scope is COLLECTION)

### spec.indexConfig.indexes

`[]GcpFirestoreFieldIndex`

The single-field indexes the field keeps, replacing the inherited
ones. Each index is one ordering (ASCENDING or DESCENDING) or the
array-contains index, at collection or collection-group scope. List
every index the field's queries need: an inherited index not listed
here is dropped.

- rule: each index sets exactly one of order (ASCENDING or DESCENDING) or array_config (CONTAINS)

### spec.indexConfig.indexes[].order

`string`

An ordered index serving equality, range (<, <=, >, >=), != and
orderBy queries on the field: ASCENDING or DESCENDING.

- rule: order must be ASCENDING or DESCENDING

### spec.indexConfig.indexes[].arrayConfig

`string`

CONTAINS declares the array-contains index, serving array-contains
and array-contains-any queries on an array field.

- rule: array_config must be CONTAINS

### spec.indexConfig.indexes[].queryScope

`string`

Which queries the index serves.
COLLECTION: queries against one collection at a time (the default
  when empty).
COLLECTION_GROUP: collection-group queries across every collection
  with this ID anywhere in the database. Firestore never creates these
  automatically, so a collection-group query on the field needs one
  declared here.

- rule: query_scope must be COLLECTION or COLLECTION_GROUP

### spec.indexConfig.exempt

`bool` · optional (explicit presence)

Exempts the field from single-field indexing: Firestore keeps no
single-field index for it. The usual reasons are a large value (a
long string or a big map) nobody filters on, which every write would
otherwise index, and a monotonically increasing value (a timestamp,
a counter) whose index becomes a write hotspot at high write rates. A
TTL timestamp field is often both. A query that filters or orders on
an exempt field then needs a composite index. Set it instead of
indexes, never beside them.

### spec.ttlConfig

`GcpFirestoreFieldTtlConfig`

The field's time-to-live policy. Declare it and the field becomes the
collection group's TTL field: a document whose value for this field is
a timestamp expires at that moment (plus expiration_offset, when set)
and Firestore deletes it in the background, typically within 24 hours
after expiry. A document whose value is missing or is not a timestamp
never expires. Leave it unset and the field carries no TTL policy (an
existing one is turned off).

Works on every edition. A collection group has at most one TTL field,
and the "*" wildcard field cannot carry one. Turning TTL on or off
updates the field in place; Google then works through existing
documents in the background (Google reports the policy CREATING
until it finishes, then ACTIVE).

- rule: expiration_offset only applies while TTL is on: remove it, or remove enabled: false

### spec.ttlConfig.enabled

`bool` · optional (explicit presence)

Whether the TTL policy is on. Unset means on: declaring ttl_config
turns TTL on, and this switch lets a manifest keep the block while
saying the policy is off.

- default: `true`

### spec.ttlConfig.expirationOffset

`string`

Time added to the field's timestamp to get the document's expiry, as
whole seconds followed by "s", from "1s" to "2147483647s" (about 68
years); for example "2592000s" keeps each document 30 days past the
timestamp it carries. Empty means no offset: the timestamp itself is
the expiry.

Changing it replaces the resource (the field's settings are reset,
then written again). Once an offset is live, removing it from the
manifest keeps the live offset, because the provider reads it back
and treats an empty value as "keep what is there"; to clear it,
apply once with TTL off (enabled: false), then turn TTL back on
without an offset.

- rule: expiration_offset is whole seconds followed by "s", between "1s" and "2147483647s" (for example "2592000s" for 30 days)

### spec.skipWait

`bool`

If true, the deploy returns as soon as Google accepts the change
instead of waiting for the operation that applies it (an index build
or a TTL rollout over existing documents can take a while on a large
collection). The settings take effect only once that operation
finishes; use it when the caller tracks readiness itself.

### spec.deletionPolicy

`string`

Deletion policy - what happens when this resource is destroyed:
  ""        -- same as "DELETE" (provider default)
  "DELETE"  -- the field's settings are reset: it returns to the
               inherited indexes and its TTL policy is turned off
  "PREVENT" -- destroy FAILS; protects a TTL policy or an index
               exemption that a production workload depends on
  "ABANDON" -- the resource is removed from management and the field
               keeps its settings in GCP

- rule: deletion_policy must be one of: DELETE, PREVENT, ABANDON

## Validation Rules

- `wildcard_field_has_no_ttl`: the "*" wildcard field sets a collection group's default indexes and cannot carry a TTL policy: declare ttl_config on the timestamp field itself

## Outputs

Reference an output from another manifest as `valueFrom: {kind: GcpFirestoreField, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.name` | `string` | The field's resource name, projects/{project}/databases/{database}/collectionGroups/{collection}/fields/{field}: the identifier Firestore Admin API calls address the field by. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.projectId` | GcpProject | `status.outputs.project_id` |
| `spec.database` | GcpFirestoreDatabase | `status.outputs.database_name` |

## See Also

- [Overview](../README.md)
