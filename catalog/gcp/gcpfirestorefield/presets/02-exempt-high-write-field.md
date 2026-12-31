# Exempt a High-Write Field from Single-Field Indexing

Removes Firestore's automatic single-field indexes from one field of a collection group. Every write then stops paying for that field's index entries, and a value that only ever increases (a timestamp, a counter) stops concentrating writes on one range of the index.

## When to Use

- A collection written at a high, steady rate whose documents carry a `createdAt` or sequence number nobody queries on its own
- A large value (a long text, a big map, an embedding stored as an array) that no query filters on
- Firestore's index-hotspot guidance names a field in your monitoring

## Key Configuration Choices

- `indexConfig: {exempt: true}` keeps no single-field index for the field. Leaving `indexConfig` out keeps the inherited indexes instead.
- A query that filters or orders on an exempt field needs a composite index (`GcpFirestoreIndex`) that includes it.
- To keep some indexes rather than none, list them in `indexConfig.indexes` instead (for example one `order: DESCENDING` index, or `queryScope: COLLECTION_GROUP` for collection-group queries).
- Standard-edition databases only; an Enterprise-edition database declares single-field indexes as `GcpFirestoreIndex` resources.

## Placeholders to Replace

| Placeholder | Description | Where to Find |
|---|---|---|
| `my-firestore-db` | The `GcpFirestoreDatabase` resource the field lives in | Your Infra Chart or the database component's name |
| `events` | The collection group ID | The last segment of your collection's path |
| `createdAt` | The field to stop indexing | Your application's document schema |

## Related Presets

- `01-ttl-timestamp-field` turns on TTL for a timestamp field, the other common setting declared on a single field.
