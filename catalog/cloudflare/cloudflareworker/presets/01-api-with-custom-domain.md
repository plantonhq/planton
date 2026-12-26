---
display_name: API With Custom Domain
---

# Edge API with Custom Domain

A production-shaped Worker: deployed from a CI-built bundle in R2, wired to KV and
D1 by reference, exposed on a managed custom domain, with observability on.

## When to use

- A real edge API or backend with configuration (KV), data (D1), and secrets.
- A CI/CD flow that builds the worker bundle and uploads it to an R2 bucket; the
  deploy then references that artifact.

## Key choices

- `r2Bundle`: points at the pre-built bundle object in R2. For small or inline
  scripts use `content` instead.
- `kvNamespaces` / `d1Databases`: bind other resources by reference so the graph
  expresses the dependency and ids resolve from upstream outputs.
- `secrets`: provide each value as a managed-secret reference; resolved
  just-in-time at deploy.
- `customDomains`: Cloudflare provisions and manages TLS and infers the zone from
  the hostname.
- `deployment`: a canary. The apply uploads the new bundle as a new version and
  sends it 10% of requests, while the version serving now keeps 90%. Its id is
  the `status.outputs.version_id` of the apply that made it, or a row of
  `wrangler versions list`. To finish, set the new version to 100 (or remove
  the block). To roll back, name only the earlier version at 100; nothing is
  uploaded again.

## Placeholders

| Placeholder | Description |
|---|---|
| `0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d` | 32-character Cloudflare account ID |
| `<build-artifacts-bucket>` | R2 bucket holding the built worker bundle |
| `<path/to/worker-bundle.js>` | Object key of the bundle in that bucket |
| `<managed-secret-reference>` | Managed-secret reference for API_KEY |
| `<kv-namespace-name>` | CloudflareKvNamespace to bind as CONFIG |
| `<d1-database-name>` | CloudflareD1Database to bind as DB |
| `<api.example.com>` | Custom hostname to route to the Worker |
| `91ebe1bd-09dd-4d1d-a855-b2db81a0eb3d` | Id of the version serving now, which keeps 90% |
