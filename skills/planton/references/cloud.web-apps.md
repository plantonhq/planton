---
title: Reading an Azure Web App Through Planton
description: An Azure App Service web app (an AzureLinuxWebApp component) Planton deployed, read without an Azure login. Covers whether it serves and the one reason why, judged from App Service's last container start and its health check (never the site's Running state), the last start in App Service's own steps and its error in App Service's words, At Deploy, the App Service plan and its instances, the configuration and app settings as Planton declared them with each Key Vault reference's status, the activity log and who caused each entry, Azure Monitor's requests, server errors and response time with the failed starts beside them, the Access Log, the MCP tools, who may look, and what a refusal means. Read when someone asks whether a web app serves, why it shows Running but doesn't answer, why a deploy's container never started, which port App Service probes, how many instances it runs on, who stopped or changed it, or why its requests failed.
---

# Reading an Azure Web App Through Planton

A person asks whether an Azure web app serves, why it reads Running but doesn't answer, why a deploy's container never started, who stopped it, or why its requests failed. Planton answers without an Azure login: through `planton webapp` on the CLI arm, through the platform's web app tools on the platform-tools arm. Each read is judged in the environment of the component that deploys the app and written to the organization's Access Log before Azure is asked. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name the web app once

A web app is named by the AzureLinuxWebApp infra component that deploys it.

- `<slug> --env <env>`, or `-r AzureLinuxWebApp/<slug> --env <env>`.
- The whole `-r <org>/<env>/AzureLinuxWebApp/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_web_apps` lists the web apps; `get_web_app` takes `org`, `env` and `slug`, and `part` (overview, instances or activity, with `range` 1d, 7d or 30d for activity); `get_web_app_metrics` reads the charts; and `list_web_app_access_entries` reads the Access Log.

A component not deployed yet or torn down is said so, and Azure isn't asked. An app deleted or made again outside Planton is said so too: the app is shown only when it is the one the component deployed.

## Look: does it serve?

```bash
planton webapp show quote-api --env dev
planton webapp show -r acme/dev/AzureLinuxWebApp/quote-api -o json
```

- **Trust the status line, not the site's state.** App Service's site reads Running through a day of failed container starts. Planton judges whether the app serves from App Service's own account of its last container start and from its health check, and says the one reason: "Serving · 1 of 1 instance healthy", "Not serving · App Service stopped the site after failed starts and waits for a request", "Starting · waiting for the startup probe, 40s so far", "Stopped · visitors see Azure's 403 page". On the platform-tools arm the same verdict is `serving` (verdict and reason); the site's own `state` is beside it, never the answer.
- **The last start** is told in App Service's own steps (Networks, Pulling Image, Creating Container, Startup Probe) with how long each took, how it ended, and App Service's error in its own words, such as `ContainerTimeout`: "Container did not respond to startup probe on port 9090". After two failed starts App Service blocks the site for about a minute and tries once more; when that fails too, it stops the site and starts nothing until a request arrives. A start that recovered from earlier failures says how many failed in the log read.
- **The log is bounded.** Planton reads the newest stretch of App Service's container log, and says which. A start older than that stretch is unknown, never absent. Raw log lines never reach you: App Service writes every app setting into the command it starts the container with, so Planton masks and parses them where they are read.
- **At Deploy** is what Planton's rollout check recorded when the environment's current deployment ran, beside the live state and never over it: "Verified · Run #14 · 6h ago", or "Failed · Run #5" with the check's words.
- **Configuration** is what decides a start: the port App Service probes (`WEBSITES_PORT`), the start time limit (230 seconds unless declared), the health check path, Always On, HTTPS only and how the image is pulled. The app settings are listed as Planton declared them, each by its name and where its value comes from: a plain value, a Planton secret, or a Key Vault reference with its vault, secret and App Service's status for it (Resolved, or why not). No value is ever read from Azure; only App Service's own start settings (`WEBSITES_PORT`, `WEBSITES_CONTAINER_START_TIME_LIMIT`, `WEBSITE_HEALTHCHECK_MAXPINGFAILURES`) show theirs.
- **A start that never answers on its port** is the commonest failure: the probe port differs from the port the container listens on. The fix is the port in the service's configuration for that environment, then a deploy. Tell your person that; nothing here changes the app.

Planton stores none of it: each answer is read live. `-o json` writes the answers whole.

## Instances and the plan

```bash
planton webapp list-instances quote-api --env dev
```

- The app runs on the workers of its App Service plan, and every app on the plan shares them, so the app scales with the plan. The plan's name, tier and size, and how many web apps share it, head the list.
- Each instance has its zone, what the health check found for it, and Azure's worker state, labelled as Azure's: it says the worker runs, never that the container serves. An instance's own health and machine name are shown only where Azure Monitor provably names it (an app on one instance); otherwise the health check's overall percent across the instances closes the list.

## Activity: who did what to it?

```bash
planton webapp activity quote-api --env dev --range 7d
```

The app's activity log (`--range 1d|7d|30d`, 1d by default), newest first, as the portal lists it: each entry's time, what happened (Stop Web App, Restart Web App, Update website), Azure's status, and who caused it: "Through Planton · meera · ij_…" (a Planton run applying the app's component then, by the person who made the change), "Through Planton" (Planton's identity outside a run), "Automatic" (Azure on its own, or Azure Policy), or "Outside Planton · james" (someone in Azure, by their username; an application reads as "an Azure application", its id in `-o json`). A Planton run is matched by time: the apply that ran at that moment.

## Metrics: why did requests fail?

```bash
planton webapp metrics quote-api --env dev --range 1d
```

- `--range 1h|6h|12h|1d|7d|30d` (1h by default). The view leads with the range's totals: requests, server errors (5xx), how many of those fell inside a failed start or the wait after it until the next start that started, and how many starts failed, counted from where the log read begins.
- Then Requests, 5xx, 4xx, Response Time and Health Check; the app's own CPU Time and Memory Working Set; and the plan's CPU and Memory Percentage, which count every app on the plan's workers. Each line has its value now, its low and high over the range, and its trend.
- Requests include Kudu traffic and Always On's pings, which App Service answers without the container, so requests during a failed start aren't proof the app answered.
- The container starts App Service logged in the range follow, and Planton's changes, to read against the lines.

## Who may look

Looking at a web app (its overview, instances, activity and charts) is one permission, held in an environment, and a protected environment doesn't stop it: Web App Viewer, Developer, Organization Owner, Infrastructure Admin, Auditor and Release Approver all look. A key made for a coding agent looks wherever its holder may. Granting the role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant web-app-viewer --to priya@acme.com --env staging
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton webapp access-log quote-api --env dev --since 168h
```

Every look is a line in the organization's Access Log before Azure is asked, with who (and whether a coding agent acted), the app, its subscription and resource group, and how it ended; a read whose line can't be written doesn't happen. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. On the platform-tools arm, `list_web_app_access_entries` reads the same lines.

## When Azure refuses

"Azure refused … Microsoft.Web/sites/Read" (or another action the answer names: `Microsoft.Web/sites/config/Read` for the configuration and Key Vault references, `Microsoft.Web/sites/containerlogs/action` for the container log, `Microsoft.Web/sites/instances/read`, the plan's `Microsoft.Web/serverfarms/Read`, `Microsoft.Insights/Metrics/Read`, `Microsoft.Insights/eventtypes/values/Read` for the activity log) means the connection's grant lacks Web Apps Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Azure refused on its own is named while the rest still reads. A resource provider the subscription hasn't registered is said in Azure's words; the subscription's owner registers it once, and Planton never registers a provider. Azure throttling the subscription's reads is said; ask again shortly.
