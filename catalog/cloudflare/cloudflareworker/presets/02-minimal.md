# Minimal Worker

The smallest deployable Worker: an inline script exposed on a workers.dev
subdomain. No external bindings or custom domains.

## When to use

- A quick edge endpoint, a webhook receiver, or a starting point you will grow.
- Trying out the platform without first uploading a build artifact to R2.

## Key choices

- `content`: the inline ES-module source. For larger or CI-built workers, use the
  `r2_bundle` source instead (see the full-featured preset).
- `workersDev.enabled`: exposes the Worker at
  `<name>.<account-subdomain>.workers.dev`.
- No `deployment`: each apply that changes the code uploads a new version and
  serves it to every request. An apply that changes nothing makes no call.

## Rolling back

Every upload is a version Cloudflare keeps (the 100 newest, older ones for 30
days). To serve an earlier one again without uploading anything, add:

```yaml
  deployment:
    versions:
      - versionId: <earlier version id>   # status.outputs.version_id of that apply
        percentage: 100
```

## Placeholders

| Placeholder | Description |
|---|---|
| `0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d` | 32-character Cloudflare account ID |
