# TTL on a Timestamp Field

Turns on Firestore's time-to-live policy for one timestamp field of a collection group. Each document expires at the moment its field holds, and Firestore deletes expired documents in the background, typically within 24 hours after expiry, with no job of your own to run.

## When to Use

- Sessions, one-time codes, carts, caches, or event logs that should disappear after a while
- A collection that grows forever today and is cleaned up by a scheduled script
- Data a retention rule says must not be kept past a date the document itself knows

## Key Configuration Choices

- `ttlConfig: {}` turns TTL on. The field itself carries each document's expiry; a document whose value is missing or is not a timestamp never expires.
- `ttlConfig.expirationOffset` (optional) adds a fixed time to every document's timestamp, such as `"2592000s"` to keep documents 30 days past a `createdAt` value. Changing it later replaces the resource.
- One TTL field per collection group. Expired documents still appear in queries until they are deleted, so filter on the timestamp when an expired document must never be read.

## Placeholders to Replace

| Placeholder | Description | Where to Find |
|---|---|---|
| `my-firestore-db` | The `GcpFirestoreDatabase` resource the field lives in | Your Infra Chart or the database component's name |
| `sessions` | The collection group ID | The last segment of your collection's path |
| `expiresAt` | The timestamp field each document expires by | Your application's document schema |

## Related Presets

- `02-exempt-high-write-field` exempts a field from single-field indexing. A TTL timestamp is often written on every document and never filtered on; add `indexConfig: {exempt: true}` here to drop its index too.
