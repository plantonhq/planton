# CloudflareKvNamespace guide

Operational judgment for Workers KV namespaces. The README covers what each field is; this covers how the pieces interact.

## Titles are account-unique identity

The namespace title doubles as its human identity: creating a second namespace with the same title in the account fails. Name namespaces for their purpose (`app-config-prod`), not their consumer — several Workers can bind one namespace.

## KV is eventually consistent, by design

In a classic namespace, a written value can take up to ~60 seconds to be visible from every edge location. KV suits read-heavy configuration and content; it is the wrong store for counters, locks, or anything needing read-after-write consistency (use Durable Objects or D1 for those).

## Jurisdiction and mode are decided at birth

Both are create-time choices, and both replace the namespace when changed, which deletes every entry it holds. Pick them before the namespace carries anything real.

- `jurisdiction` (`eu`, `us`, `fedramp`) keeps the data durably stored inside that boundary. Leave it empty when no residency rule applies.
- `mode: instant` makes a KV Instant namespace. Writes reach every edge location in well under a second, so the eventual-consistency caveat below mostly falls away. The price is tight limits: no per-key metadata (a `CloudflareWorkersKvPair` with `metadata` fails against it), keys up to 300 bytes, about 1 MB and 10,000 keys in the whole namespace, and one write per second. It also has its own price list, with writes billed per operation. KV Instant is in private beta, so the account must be enrolled before a create succeeds. Leave `mode` empty for a classic namespace.

## Deleting the namespace deletes every entry

Destroy is total and immediate — there is no recycle bin. Entries seeded through `CloudflareWorkersKvPair` are recorded in IaC and can be re-created; runtime-written data is simply gone. Treat a namespace holding runtime data as a stateful resource when planning teardown.

## Seed configuration here, write data at runtime

The clean split: infrastructure seeds slow-changing entries (feature flags, per-environment endpoints) as `CloudflareWorkersKvPair` resources, and the application writes high-churn data through its KV binding. IaC-managing hot data guarantees perpetual drift.
