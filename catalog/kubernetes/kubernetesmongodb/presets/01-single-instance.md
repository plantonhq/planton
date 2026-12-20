# Single Instance

One MongoDB member with a 5Gi volume, for development, previews and CI. The smallest cluster the operator runs: no failover, no backups.

## When to Use

- A developer's database, a preview environment, an integration test.
- Data you can lose: a single member has no copy to fail over to.

## Key Configuration Choices

- **`unsafeFlags.replsetSize: true`.** The operator refuses a replica set smaller than 3 members unless this flag says the shape is deliberate. Never set it for production.
- **Small resources.** 100m CPU and 256Mi requested, 512Mi limit. WiredTiger sizes its cache from the memory limit.
- **Defaults everywhere else.** TLS stays on (`preferTLS`), the images are the ones operator 1.24.0 ships, and the operator generates the system users' passwords into `dev-mongo-secrets`.

## Placeholders to Replace

None. Rename `metadata.name` per database; every object the operator creates follows it.
