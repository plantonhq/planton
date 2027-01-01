---
title: "Cloudflare Workers"
description: "Ship a Cloudflare Worker from its own wrangler.toml: one build per push, staging then a gated production, Worker secrets from Planton, and a Worker you already run taken over only when you say so."
icon: cloud
order: 42
tags:
  - Cloudflare Workers
  - Wrangler
  - Service Hub
---

# Cloudflare Workers

Service Hub ships a Cloudflare Worker from the configuration you already have: your `wrangler.toml` (or `wrangler.json` / `wrangler.jsonc`) stays the only description of the Worker. Planton adds what `wrangler deploy` from a laptop doesn't give you: one build per push, a staging deploy, a production deploy that waits for its approver in the same run, secrets from Planton's secret store, and the plan, drift check and rollback every Service Hub target has.

```mermaid
flowchart LR
    Push["git push"] --> Bundle["Wrangler bundles<br/>each environment"]
    Bundle --> Store["Bundles stored<br/>in your R2 bucket"]
    Store --> Staging["staging deploys"]
    Staging --> Gate{"production<br/>approver"}
    Gate -->|Approve| Production["production deploys<br/>its own bundle"]
```

## What you write

Your repository doesn't change. The service records only Planton's part:

```yaml
apiVersion: service-hub.planton.ai/v1alpha1
kind: Service
metadata:
  name: site
spec:
  gitRepo:
    gitConnection: github-acme
    ownerName: acme
    name: site
  build:
    wrangler:
      command: npm run build
      artifacts:
        connection: cloudflare-acme
        account: 0123456789abcdef0123456789abcdef
        bucket: acme-builds
  deploy:
    wrangler:
      secrets:
        production:
          refs:
            MAILER_TOKEN: "$secret/@production/site/MAILER_TOKEN"
```

- `build.wrangler.command` runs after your dependencies install (from your lockfile: npm, pnpm, yarn or bun). Wrangler's own `[build]` section still runs.
- `build.wrangler.artifacts` is where each build's bundles are stored: an R2 bucket in your Cloudflare account, written with the R2 keys of a Cloudflare connection (its R2 section). The Worker deploys to this account unless your config names its own `account_id`, which must be the same account. Each Worker deploys through this same connection, so its API token must be able to edit Workers too; no default Cloudflare connection is needed.
- `deploy.wrangler.secrets` maps each secret your Worker reads to a secret in Planton, per environment.

Registering from the console reads your Wrangler config and fills all of this in: the environments it found, the secrets they need, and any Worker that already runs under those names.

## Which part of your config each environment deploys

| Your config has | Planton's environment deploys |
|---|---|
| `[env.staging]`, and a Planton environment named `staging` | that section, as the Worker Wrangler names it (`site-staging`) |
| A section named differently, like `[env.prod]` for `production` | that section, once you map it: `deploy.wrangler.environments: { production: prod }` |
| No section for the environment | the top-level config, under the top-level name, when it's the only environment left without a section, or when you map it: `production: ""`. Any other environment without a section is skipped |

The common layout, top-level production beside `[env.staging]`, needs no mapping at all.

If your repository also has a `_kustomize/` tree, each environment's Worker is placed in its base and `overlays/<environment>` is applied on top. An overlay can patch the Worker or add resources beside it, such as a KV namespace or a DNS record.

## One build, every environment

Each push runs your project's own Wrangler in dry-run mode once per environment, so every bundle is exactly what `wrangler deploy --env <section>` would upload: the main module and every other module it uploads with it (Wasm, text and data modules, modules `find_additional_modules` keeps separate, and source maps when `upload_source_maps` is on), each typed as Wrangler types it, your own `rules` included. Each environment's bundle and static assets are stored once, under `services/<service>/<commit>/<run>/<environment>/` in your bucket. Production ships the bundle built for production in the same build, so a later promotion or rollback deploys exactly what was built. Only the upload step holds your R2 keys, and it runs none of your repository's code. Your bucket's lifecycle rule decides how long builds are kept; a rollback needs the build it returns to.

The run shows each environment's main module with its sha256, every file uploaded with it, its static assets, and the Worker's workers.dev address once it deploys.

## Secrets

Declare the secrets each environment needs with `secrets.required` in your Wrangler config. For every required secret, in every environment, Planton reports one of three answers:

- **Set in Planton**: mapped in `deploy.wrangler.secrets`, resolved on the runner at deploy, and never logged.
- **Kept on the Worker**: the Worker already holds it. A deploy keeps every secret Planton doesn't set.
- **Set nowhere**: the environment is held back. At a protected gate the run reads **Blocked** and approval waits until the secret is set; without a gate, the environment stops before anything deploys.

`vars` are plain text, so a secret reference in `vars` stops the build.

## A Worker you already run

If a Worker already runs under a name an environment deploys, Planton says so before anything happens, and names what deploys it today: Wrangler, the dashboard, or Cloudflare's Git integration. If it's Cloudflare's Git integration, disconnect it, or the two will overwrite each other. Planton's first deploy replaces the Worker's code and the settings your config declares. Secrets Planton doesn't set stay, and so do routes and custom domains your config doesn't declare.

You agree to it once, when you register, and it's recorded in the service as `deploy.wrangler.takeOver: [<worker>]`. A deploy that would replace a live Worker that isn't listed there stops before it runs. At a protected gate, approving asks you to confirm the replacement.

## Your Worker in Planton

Open in Cloudflare Workers, on the service's environment, on a run's resource row or on the Worker's infra component, opens the Worker as Cloudflare's dashboard shows it, with no Cloudflare login. The tabs keep Cloudflare's order and words:

- **Overview:** which version serves and at what share, with the commit and run that shipped it; invocations, errors and CPU time over the last 24 hours; bindings, domains and routes.
- **Metrics:** Cloudflare's charts, with every deployment marked on them.
- **Deployments:** the active deployment, the versions Cloudflare holds, and who made each deployment and through what. A deployment made outside Planton is flagged, with what will end it.
- **Logs:** Real-Time shows each invocation as it happens, from Cloudflare's live tail. Search Workers Logs searches Cloudflare's stored logs, up to 7 days back, once Workers Logs is on (`[observability] enabled = true` in your `wrangler.toml`).
- **Settings:** read only. A secret shows by its name, never its value.

Planton reads all of it live from Cloudflare and stores none of it. The connection's token needs Workers Scripts Read for the Worker, Account Analytics Read for its figures, Workers Tail Read for Real-Time, and Workers Observability Read for the search. A part the token can't read says which group to add.

Looking at a Worker and reading its logs are separate grants: logs hold what visitors sent. Cloudflare Workers Viewer, or a Developer seat in that environment, reads them. Every look and every log read is recorded, and **Access Log** on the Worker's page shows who did what. From the command line, `planton cloudflare workers status`, `tail`, `logs` and `access-log` read the same.

## Rolling back and splitting traffic

Which versions of your Worker serve belongs to the environment, not to your repository: Wrangler's config has no word for it. Change it from the Worker's page in Planton, or from the command line, with nothing rebuilt or uploaded:

- `planton cloudflare workers rollback -r CloudflareWorker/<worker> --to run-6` serves a version Cloudflare still holds to all traffic, as `wrangler rollback` does. A redeploy keeps it, and your next push replaces it.
- `planton cloudflare workers split -r CloudflareWorker/<worker> --version run-7=90 --version run-6=10` splits traffic between two versions, as `wrangler versions deploy` does. A split that gives your newest build a share follows every push.

In a protected environment, a rollback waits for an approver who isn't you, and needs a reason, which Cloudflare also shows beside the deployment. Rolling back takes a role that deploys in that environment; Cloudflare Workers Viewer looks and reads logs, and never changes which versions serve.

## What's not included

- Preview deployments for pull requests. Previews deploy from a kustomize tree.
- Bundles built in your own CI.
- Private npm packages during install.
- Workers written in service-worker syntax (`addEventListener("fetch", ...)`) and Python Workers. The build stops and says so; an ES-module Worker ships.
- An empty module file (an empty `.txt` or `.html` import). The build stops and names it.
- Durable Object migrations after a Worker's first deploy.
