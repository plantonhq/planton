# Workers Logs turn on when observability does

**Area:** the CloudflareWorker kind's modules (OpenTofu and Pulumi)
**Who it is for:** anyone whose Worker turns observability on with no `logs` block, the way wrangler's `[observability] enabled = true` renders

A Worker deployed with observability off, and later turned on with `observability.enabled: true` and no `logs` block, kept Workers Logs off. Cloudflare read back observability off as well. The spec says `enabled` means "Enable Workers Logs", and Cloudflare's own docs say wrangler's `observability.enabled` is shorthand for `logs.enabled`. The module now says it outright.

- **With observability on and no `logs` block, both engines send `logs { enabled = true, invocation_logs = true }`.** Left out, the provider sends the logs Cloudflare last held. Measured live: a PUT of `enabled: true` with `logs.enabled: false` reads back both false, and the same PUT with logs on reads back both on.
- **A `logs` block you write is sent as written.** `logs.enabled: false` keeps observability on without Workers Logs.
- **Proven** by a new two-act live scenario on both engines (`e2e/scenarios/observability-defaults.yaml`):
  - deploy with no observability;
  - turn it on;
  - read Cloudflare back.

  The Worker verifier now holds every scenario's Workers Logs to what its manifest declares. Every earlier live scenario set a logs block from its first act, which is how this went unseen. A Worker created with observability already on gets logs from Cloudflare itself.

**What changes for an existing Worker:** a spec with `observability.enabled: true` and no `logs` block plans one update that turns Workers Logs on, as the spec always promised.

Workers Logs is billed by Cloudflare through its observability allowances (read 2026-12-28 from developers.cloudflare.com/observability/pricing):
- **Free:** 0.5 GB of ingestion a day, with no paid overage.
- **Paid:** 50 GB of ingestion and 10 GB-month of storage per billing cycle, then $0.25 per GB ingested and $0.10 per GB-month stored.

Set `logs.enabled: false` to keep them off.
