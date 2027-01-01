---
title: Shipping a Cloudflare Worker from Its Own Wrangler Config
description: A Cloudflare Worker as a Service Hub service, built and deployed from the repository's own wrangler.toml / wrangler.jsonc, and read live afterwards. Covers build.wrangler and deploy.wrangler, which Wrangler section each environment deploys, where bundles are stored, Worker secrets, taking over a Worker that already runs, what the deploy keeps on the Worker, versions and gradual deployments on the CloudflareWorker kind, looking at a Worker with planton cloudflare workers and the MCP tools, and every refusal with its fix. Read when someone wants to ship a Worker through Planton, registers a repository with a Wrangler config, asks why a Worker run is Blocked or refused, or asks what happens to a Worker they already deploy with wrangler deploy.
---

# Shipping a Cloudflare Worker from Its Own Wrangler Config

A team that already ships with `wrangler deploy` keeps its Wrangler config as the Worker's only description. Planton never asks for a second description of the Worker. The service record holds only what Planton adds: where builds are stored, which Planton environment deploys which part of the config, where each secret comes from, and which already-running Workers the person agreed to take over.

## What the person gets

One push builds once. Staging updates; a protected production waits for its approver in the same run and ships the bundle built for production in that same build. Each environment deploys as an ordinary infra job applying the catalog's `CloudflareWorker`, so the plan, the gate, drift checks, rollback, redeploy and removals work exactly as for every other target. The run shows each environment's main module, every file uploaded with it, and the Worker's workers.dev address.

## The record

```yaml
spec:
  build:
    wrangler:
      command: npm run build          # optional, runs after install
      artifacts:
        connection: cloudflare-acme   # its r2 keys store the bundles; each Worker deploys through it too
        account: 0123456789abcdef0123456789abcdef
        bucket: acme-builds
  deploy:
    wrangler:
      environments: { production: prod }   # only where a section is named differently
      secrets:
        production:
          refs: { MAILER_TOKEN: "$secret/@production/site/MAILER_TOKEN" }
      takeOver: [acme-site]                # only to replace a Worker that already runs
```

`build.wrangler` and `deploy.wrangler` always come together. Detection proposes both when the repository has a Wrangler config at the project root (`references/service.detection-first-registration.md`); bundle storage is the person's choice, so ask for the Cloudflare connection, account and bucket. That connection is also the one every Worker deploys through (no environment default is consulted), so its API token must be able to edit Workers as well as hold the R2 keys.

## Which part of the config each environment deploys

For each Planton environment, in order:

1. the `[env.<name>]` section with the environment's own name;
2. else the section `deploy.wrangler.environments` maps it to;
3. else the top-level config: the environment mapped to it (`production: ""`), or else the only environment left without a section. Environments still left without a section are skipped; two or more left over with no mapping are refused, naming them, because which one deploys the top level is the person's choice.

A section deploys as the Worker Wrangler names for it, `<top-level name>-<section>`, unless the section sets its own `name`; the top level deploys under the top-level name. The common layout is top-level production beside `[env.staging]`. Never guess a mapping for a differently named section: ask which section an environment should deploy.

When the repository also has a kustomize tree, each environment's Worker is placed in its base and `overlays/<env>` is applied on top, so an overlay can patch the Worker or add resources beside it.

The Worker deploys to `artifacts.account` unless the config names `account_id`, which must then be the same account: the deploy reads the bundle from the Worker's own account.

## Builds and where bundles live

The build installs from the lockfile (npm, pnpm, yarn or bun), runs the optional command, then runs the project's own Wrangler in dry-run mode once per environment, so each bundle is exactly what `wrangler deploy --env <section>` would upload: the main module and every module uploaded with it (Wasm, text and data modules, modules `find_additional_modules` keeps separate, source maps under `upload_source_maps`), typed as Wrangler types them. Each environment's bundle and static assets are stored write-once in the bucket under `services/<service>/<commit>/<run>/<env>/`. Only the upload step holds the R2 keys, and it runs none of the repository's code. The bucket's own lifecycle rule decides how long builds are kept; a rollback needs the build it returns to.

## Secrets

`secrets.required` in the config names what each environment's Worker needs (it is per environment; the top level's list is not inherited). For each name, an environment's secret is one of:

- **Set in Planton**: mapped under `deploy.wrangler.secrets`; resolved on the runner at deploy, never logged.
- **Kept on the Worker**: a Worker that already runs holds it; the deploy keeps every secret Planton doesn't set (Cloudflare's versioned upload keeps only what it names, so each deploy names the Worker's live secrets as inherited bindings). With `keep_vars = true` in the config, variables set in Cloudflare's dashboard are kept the same way.
- **Set nowhere**: the environment is held back. At a protected gate the run reads **Blocked** and the approval is refused until it is set; without a gate the environment is refused before anything runs. The fix is setting it: create the Planton secret and map it, or `wrangler secret put` on the Worker.

`vars` are plain text: a secret reference in `vars` is refused at build.

## Taking over a Worker that already runs

When a Worker already runs under a name an environment deploys, Planton's first deploy replaces its code and the settings the config declares. Secrets Planton doesn't set, and routes and custom domains the config doesn't declare, stay as they are. Say exactly that before the person agrees, and name what deploys it today when Planton reports it (Wrangler, the dashboard, or Cloudflare's Git integration, which must then be disconnected, or the two writers overwrite each other).

The agreement is recorded as `deploy.wrangler.takeOver`. Without it the deploy refuses that environment before anything runs, naming the Worker. At a protected gate the approval must acknowledge the take-over: the console asks in Approve's confirmation, and the CLI asks before approving (`--yes` acknowledges). Approve only on the person's own word, never on their behalf.

## Versions, and what serves

Every deploy uploads a new Worker version named for the commit and run that built it (`<sha7> <subject> · Run #N`, tagged `run-N`), so Cloudflare's own dashboard and `wrangler deployments list` say which Planton change each version is. The deploy then makes that version serve 100%. The deploy check passes only when what Cloudflare serves is what the run deployed.

Which versions serve is a setting the environment holds, never the repository's: a Wrangler config has no word for it. Change it through the service that deploys the Worker, with nothing rebuilt or uploaded:

- **Roll back:** `planton cloudflare workers rollback -r CloudflareWorker/<slug> --to <version|run-6>` (MCP `rollback_cloudflare_worker`) serves a version Cloudflare still holds (the newest 100, and any up to 30 days old) to all traffic. The next push replaces it, as `wrangler deploy` does, and a Redeploy keeps it.
- **Split:** `planton cloudflare workers split -r CloudflareWorker/<slug> --version run-7=90 --version e0eda817=10` (MCP `split_cloudflare_worker_traffic`), at most two versions adding up to 100. A split that gives the running build a share follows every push: each push replaces that share with its new build. One between two earlier versions ends at the next push. One version at 100 ends a split.
- **Who may:** rolling back or splitting is deploying the service, so it takes a role that deploys there: a Developer seat in that environment, or the Owner. Cloudflare Workers Viewer looks and reads logs but never changes which versions serve, and neither does any other Workers grant.
- **A protected environment** waits for an approver other than the person who asked, and needs a reason (`--reason`), which Cloudflare also shows beside the deployment.
- **Cloudflare refuses a version older than a secret change** (its code 10220): the run fails naming the secrets. Roll back anyway (`--force`, MCP `force`) only on the person's word: the version then runs with today's secrets.
- **Promote refuses** to ship from an environment that is rolled back: its last build isn't what serves there.

`planton service rollback` is a different act: it re-applies the previous build, which uploads its code again as a new version. A deployment made outside Planton (wrangler, the dashboard) survives an apply that changes nothing, and the drift check reports it; the next deploy ends it unless someone keeps it in Planton (the Workers page's Keep This Split, or `planton cloudflare workers split` with its versions).

A Worker no service deploys declares its versions on its `CloudflareWorker` component, in Cloudflare's own words:

```yaml
spec:
  deployment:
    versions:
      - versionId: 0e0d00f1-9ead-4883-926f-b303366c5dd0   # an earlier version
        percentage: 90
      - current: true                                      # the version this apply uploads
        percentage: 10
```

## Looking at a Worker

Read a Worker Planton deployed without a Cloudflare login: which version serves and the run behind it, the deployment history with changes made outside Planton marked, the versions, settings, bindings, domains and routes, and Cloudflare's analytics (invocations, errors, CPU time, subrequests).

```bash
planton cloudflare workers status -r CloudflareWorker/acme-site-staging --env staging
planton cloudflare workers deployments -r CloudflareWorker/acme-site-staging
planton cloudflare workers versions -r CloudflareWorker/acme-site-staging
planton cloudflare workers describe -r CloudflareWorker/acme-site-staging
planton cloudflare workers metrics -r CloudflareWorker/acme-site-staging --range 7d
```

MCP: `find_cloudflare_workers` lists the organization's Workers by their components; `get_cloudflare_worker` reads one (its env and slug) with its last day of health. Both only read.

## Reading a Worker's logs

To find the line that explains a failure, read the Worker's logs, never the code first. Two ways, as Cloudflare's dashboard has them:

```bash
# Each invocation as it happens: outcome, status, request, the run behind the version, CPU, then its console lines and exceptions. Runs until Ctrl-C; nothing is kept.
planton cloudflare workers tail -r CloudflareWorker/acme-site-staging --env staging --outcome error
planton cloudflare workers tail -r CloudflareWorker/acme-site-staging --method POST --search "enquiry"

# A search of Workers Logs, Cloudflare's stored logs, newest first (up to 7 days back).
planton cloudflare workers logs -r CloudflareWorker/acme-site-staging --search "enquiry reference" --since 1h
planton cloudflare workers logs -r CloudflareWorker/acme-site-staging --level error --since 24h --limit 200
planton cloudflare workers logs -r CloudflareWorker/acme-site-staging --request <request-id>   # one invocation's lines
```

MCP: `read_cloudflare_worker_logs` searches Workers Logs by default (`since`, `search`, `levels`, `request_id`); with `listen_seconds` (at most 30) it reads the live tail instead, for a Worker whose Workers Logs is off or while a failure is reproduced. Outcomes are Cloudflare's words: Ok means the Worker ran to the end, whatever status it answered; a thrown error is "Uncaught exception".

- **Workers Logs off:** the search says so and names the lines to add to the Worker's wrangler.toml (`[observability]` with `enabled = true`); they ship with the next push. The tail works without it. Planton never turns it on in Cloudflare, since the next push would undo a switch flipped there.
- **Sampling:** a busy Worker's tail is sampled by Cloudflare, and the answer says so; filter by outcome or method to keep more of what matters, or search Workers Logs.
- **Ten viewers:** Cloudflare lets ten people or tools tail one Worker at once, its dashboard and wrangler included. Everyone watching through Planton shares one.
- **Who may read:** reading logs is its own act, `read_logs` on Cloudflare Workers in the component's environment: Cloudflare Workers Viewer or a Developer seat there. Infrastructure Admin, Auditor and Release Approver only look. Every read is an Access Log line naming what was asked, never what came back.
- **Cloudflare refusing:** the connection's token lacks Workers Tail Read (the tail) or Workers Observability Read (the search). Add the group in Cloudflare and run Verify on the connection.
- **Who did what:** `planton cloudflare workers access-log -r CloudflareWorker/<slug> --env production --act logs --since 24h` (MCP `list_cloudflare_worker_access_entries`; `--person` narrows to one person, and without `-r` it reads every Worker's lines) lists every look at a Worker and every log read through Planton, with every one Planton refused: who (and the agent acting with them), the Worker, what a log read asked, and how it ended. Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. A rollback or a split is a run of the service, read with `planton service runs`, never an Access Log line.
- Logs hold what visitors sent and whatever the code printed: quote what explains the failure, not whole payloads. Each read is judged in the component's environment (Cloudflare Workers Viewer, a Developer seat there, or a role that reads everything there) and is a line in the organization's Access Log; an agent may look wherever its person may. When Cloudflare refuses a part, the answer names the token permission group to add (Workers Scripts Read, Workers Routes Read, Account Analytics Read): the connection's token lacks it; add it in Cloudflare and run Verify on the connection. No Planton role changes that.

## Refusals and their fixes

| The person reads | Fix |
|---|---|
| build.wrangler and deploy.wrangler come together | add the missing half |
| the connection has no R2 keys | set the Cloudflare connection's `r2` section (an R2 API token's key pair) |
| two environments would deploy the top-level config | map one of them to a section in `deploy.wrangler.environments` |
| a setting the Worker can't express, naming the key | remove the key or file a platform gap (`references/craft.filing-platform-gaps.md`) |
| a service-worker-syntax Worker (`addEventListener("fetch", ...)`) | move it to ES modules: export a default object with a `fetch` handler |
| a Python Worker | not deployable through Planton yet; deploy it with Wrangler |
| an empty module, naming the file | give the file content, or drop its import |
| a live Worker the service doesn't take over | confirm the take-over with the person, then add it to `takeOver` |
| Blocked: a secret is set nowhere | set the secret, then approve |
| `planton service deploy --image` refused for a Worker | a Worker is built from its config on each push: push, or redeploy a build with `planton service redeploy <service> --env <env>` |

## What it does not do

Preview deployments per pull request (previews deploy from a kustomize tree), a bundle built in the team's own CI, private npm packages at install, service-worker-syntax and Python Workers, and Durable Object migrations after a Worker's first deploy. Planton's local-dev environment doesn't serve a Worker: `wrangler dev` is the tool.
