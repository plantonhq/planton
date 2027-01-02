---
title: Working in an Azure Web App Through Planton
description: An Azure App Service web app (an AzureLinuxWebApp component) Planton deployed, read and run without an Azure login. Covers whether it serves and the one reason why, judged from App Service's last container start and its health check (never the site's Running state), the last start in App Service's own steps and its error in App Service's words, At Deploy, the App Service plan and its instances, the configuration and app settings as Planton declared them with each Key Vault reference's status, the activity log and who caused each entry, Azure Monitor's requests, server errors and response time with the failed starts beside them, its logs live and over a range with container logging and the log setting Service Hub writes, a person's console in its container, restarting, stopping, starting and waking it, the Access Log, the MCP tools, who may do what (Azure Web App Viewer, Azure Web App Operator, Developer, the protected edge, the agent rule) and what a refusal means (Web Apps Operations or Web Apps Console). Read when someone asks whether a web app serves, why it shows Running but doesn't answer, why a deploy's container never started, what it logged, how to get a shell in it, how to restart it after a secret rotated, why it stays stopped after a fix, who stopped or changed it, or who may do what on one.
---

# Working in an Azure Web App Through Planton

A person asks whether an Azure web app serves, why it reads Running but doesn't answer, why a deploy's container never started, what it logged, who stopped it, or why its requests failed; or wants a shell in it, or to restart it. Planton answers without an Azure login: through `planton azure webapp` on the CLI arm, through the platform's web app tools on the platform-tools arm. Each read is judged in the environment of the component that deploys the app and written to the organization's Access Log before Azure is asked. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name the web app once

A web app is named by the AzureLinuxWebApp infra component that deploys it.

- `<slug> --env <env>`, or `-r AzureLinuxWebApp/<slug> --env <env>`.
- The whole `-r <org>/<env>/AzureLinuxWebApp/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_azure_web_apps` lists the web apps; `get_azure_web_app` takes `org`, `env` and `slug`, and `part` (overview, instances or activity, with `range` 1d, 7d or 30d for activity); `get_azure_web_app_metrics` reads the charts; `read_azure_web_app_logs` reads the logs; `restart_azure_web_app` restarts it; and `list_azure_web_app_access_entries` reads the Access Log.

A component not deployed yet or torn down is said so, and Azure isn't asked. An app deleted or made again outside Planton is said so too: the app is shown only when it is the one the component deployed.

## Look: does it serve?

```bash
planton azure webapp show quote-api --env dev
planton azure webapp show -r acme/dev/AzureLinuxWebApp/quote-api -o json
```

- **Trust the status line, not the site's state.** App Service's site reads Running through a day of failed container starts. Planton judges whether the app serves from App Service's own account of its last container start and from its health check, and says the one reason: "Serving · 1 of 1 instance healthy", "Not serving · App Service stopped the site after failed starts and waits for a request", "Starting · waiting for the startup probe, 40s so far", "Stopped · visitors see Azure's 403 page". On the platform-tools arm the same verdict is `serving` (verdict and reason); the site's own `state` is beside it, never the answer.
- **The last start** is told in App Service's own steps (Networks, Pulling Image, Creating Container, Startup Probe) with how long each took, how it ended, and App Service's error in its own words, such as `ContainerTimeout`: "Container did not respond to startup probe on port 9090". After two failed starts App Service blocks the site for about a minute and tries once more; when that fails too, it stops the site and starts nothing until a request arrives. A start that recovered from earlier failures says how many failed in the log read.
- **The log is bounded.** Planton reads the newest stretch of App Service's container log, and says which. A start older than that stretch is unknown, never absent. App Service writes every app setting into the command it starts the container with, so Planton masks every line where it is read, and only masked lines leave the runner; the Overview parses them, and `planton azure webapp logs` shows them.
- **At Deploy** is what Planton's rollout check recorded when the environment's current deployment ran, beside the live state and never over it: "Verified · Run #14 · 6h ago", or "Failed · Run #5" with the check's words.
- **Configuration** is what decides a start: the port App Service probes (`WEBSITES_PORT`), the start time limit (230 seconds unless declared), the health check path, Always On, HTTPS only and how the image is pulled. The app settings are listed as Planton declared them, each by its name and where its value comes from: a plain value, a Planton secret, or a Key Vault reference with its vault, secret and App Service's status for it (Resolved, or why not). No value is ever read from Azure; only App Service's own start settings (`WEBSITES_PORT`, `WEBSITES_CONTAINER_START_TIME_LIMIT`, `WEBSITE_HEALTHCHECK_MAXPINGFAILURES`) show theirs.
- **A start that never answers on its port** is the commonest failure: the probe port differs from the port the container listens on. The fix is the port in the service's configuration for that environment, then a deploy. Tell your person that; a restart starts the same container the same way, and the Overview says so: "Restart · Shut · A restart starts the same container on port 9090. Fix the port first." (`caller_may.restart_shut`).
- **Wake** shows when App Service stopped the site after failed starts and waits for a request (`caller_may.wake_offered`). After the fix deploys, the site still stays stopped until a request arrives; Planton never sends one on its own.

Planton stores none of it: each answer is read live. `-o json` writes the answers whole.

## Instances and the plan

```bash
planton azure webapp list-instances quote-api --env dev
```

- The app runs on the workers of its App Service plan, and every app on the plan shares them, so the app scales with the plan. The plan's name, tier and size, and how many web apps share it, head the list.
- Each instance has its zone, what the health check found for it, and Azure's worker state, labelled as Azure's: it says the worker runs, never that the container serves. An instance's own health and machine name are shown only where Azure Monitor provably names it (an app on one instance); otherwise the health check's overall percent across the instances closes the list.

## Activity: who did what to it?

```bash
planton azure webapp activity quote-api --env dev --range 7d
```

The app's activity log (`--range 1d|7d|30d`, 1d by default), newest first, as the portal lists it: each entry's time, what happened (Stop Web App, Restart Web App, Update website), Azure's status, and who caused it: "Through Planton · meera · ij_…" (a Planton run applying the app's component then, by the person who made the change), "Through Planton" (Planton's identity outside a run), "Automatic" (Azure on its own, or Azure Policy), or "Outside Planton · james" (someone in Azure, by their username; an application reads as "an Azure application", its id in `-o json`). A Planton run is matched by time: the apply that ran at that moment.

## Metrics: why did requests fail?

```bash
planton azure webapp metrics quote-api --env dev --range 1d
```

- `--range 1h|6h|12h|1d|7d|30d` (1h by default). The view leads with the range's totals: requests, server errors (5xx), how many of those fell inside a failed start or the wait after it until the next start that started, and how many starts failed, counted from where the log read begins.
- Then Requests, 5xx, 4xx, Response Time and Health Check; the app's own CPU Time and Memory Working Set; and the plan's CPU and Memory Percentage, which count every app on the plan's workers. Each line has its value now, its low and high over the range, and its trend.
- Requests include Kudu traffic and Always On's pings, which App Service answers without the container, so requests during a failed start aren't proof the app answered.
- The container starts App Service logged in the range follow, and Planton's changes, to read against the lines.

## What did it say: logs

```bash
planton azure webapp logs quote-api --env dev
planton azure webapp logs quote-api --env dev --source platform -f
planton azure webapp logs quote-api --env dev --since 24h --match "startup probe"
```

- Each line is marked **App Service** (what App Service records about the container: pulling the image, the `docker run` line, the startup probe, a failed start) or **Your App** (what the container writes), with its time and, when the read covers more than one, the instance's machine name. Every app setting's value is masked on Planton's runner before a line leaves it, Key Vault references included, so `-e NAME=[redacted]` is expected.
- **Live** (the default) reads the newest lines of each instance's two log files through the app's Kudu site (at most 300, `--tail`), and `-f` keeps following. Following takes **Web Apps Console** on the connection. Without it, while the container isn't running, or when the runner can't reach the app's `scm` host (Kudu's access restrictions or a private endpoint; the refusal names the host), Planton reads App Service's newest lines once from Azure, never polled (each such read is an entry in the subscription's Activity Log), and says why.
- **Past** (`--since 2h`, or `--from` and `--to`) reads a range from the Log Analytics workspace the app's diagnostic setting sends its logs to (at most 5,000 lines). An app with no such setting has no range, and the read says how to turn it on: name a workspace in the environment's Web App configuration on the service. A Service Hub environment that names a Log Analytics workspace writes that setting on its next deploy, named `<service>-<env>`; a hand-made setting already sending the same categories to the same workspace makes Azure refuse the deploy's, in its own words.
- **Container logging.** App Service keeps the app's own output only while its container logging (file-system application logging) is on. Every web app Service Hub creates keeps it; for an existing environment it is turned on in the service's configuration (its Logs rows), and App Service may restart the app once to apply it. Until then only App Service's lines come, and the read says "Your app's output isn't kept".
- `--source app|platform` picks one source, `--machine` one instance, and `--match` (with `--regex`, RE2, and `--match-case`) searches. `-o json` prints the lines as data.
- The tool is `read_azure_web_app_logs` (history or the newest lines, never following; at most 300 live and 1,000 in a range). Its notes say how the lines came.

## A console is the person's

```bash
planton azure webapp ssh quote-api --env dev
```

`planton azure webapp ssh` opens a shell in the app's own container on one instance, as the portal's SSH blade does, with no SSH server in the image: `--instance-id` names the instance as `list-instances` prints it (the first, by default), and `--reason` answers a protected environment. Planton opens `/bin/bash`, else `/bin/sh`, else `/busybox/sh`, and says which; a distroless image has none, and the console says so with the two ways to add one (copy a static busybox to `/bin/sh`, or build that environment from the base image's debug variant). App Service reports no exit code. It needs Web Apps Console on the connection, and the runner must reach the app's `scm` host (Kudu's access restrictions or a private endpoint stop it; the refusal names the host). Every session is recorded and replayable in the Access Log. **You never open a console:** say so, and give the person the command.

## Restart, stop, start and wake

```bash
planton azure webapp restart quote-api --env dev
planton azure webapp stop quote-api --env dev
planton azure webapp start quote-api --env dev
planton azure webapp wake quote-api --env dev
```

- **Restart** is the same as a Docker restart: App Service stops the container and starts it again on each instance, so it reads its settings and Key Vault references again. It is the remedy after a Key Vault secret rotates; requests may fail for a few seconds.
- **Stop** leaves visitors on Azure's page that says "Error 403 - This web app is stopped" until someone starts it, and the App Service plan is still billed, since its workers run every other app on it. A stopped site is never drift: the next deploy leaves it stopped.
- **Start** starts a stopped site with the same image and settings. **Wake** sends the one request App Service waits for after failed starts, to the health check path or `/`, and nothing else; it is refused at any other time.
- None changes what the app declares (its image, settings, plan, health check path): those change through its service or component.
- **Every act asks consent** (`--yes` is the person's yes given ahead), asks why in a protected environment (`--reason`), and is a line in the Access Log before Azure is asked. Azure's Activity Log keeps it under the line's id, as its correlation id.
- **You restart with `restart_azure_web_app`, only outside a protected environment.** Read `get_azure_web_app` first: when `caller_may.restart_shut` is set, tell the person its sentence instead. You never stop, start or wake a web app: give the person the command. In a protected environment you never act: give the person the command, which asks them why.

## Who may do what

Each act is its own permission on Web Apps (on `azure_web_app_resource`), held in an environment: **look** (the Overview, instances, activity and charts), **logs**, **power** (restart, stop, start, wake) and **console**.

| Role | Look | Logs | Power | Console |
|---|---|---|---|---|
| Azure Web App Viewer | Yes | Yes | | |
| Azure Web App Operator | Yes | Yes | Yes | Yes |
| Developer | Yes | Yes | Yes | Yes |
| Organization Owner | Yes | Yes | Yes | Yes |
| Infrastructure Admin, Auditor, Release Approver | Yes | | | |

- **A protected environment stops organization-wide power and consoles.** A role granted on the organization still looks and reads logs there, but acts or opens a console only when it is granted on that environment itself, and the person is asked why. That holds for a Developer seat too: held on the organization, it acts and opens a console only outside protected environments; granted on a protected environment, it does both there, with a reason.
- **A coding agent** looks and reads logs wherever its person may, acts only in an environment that isn't protected, and never opens a console. A refusal says so in those words; do not look for another way in.
- **Ask before you try:** `planton can-i update azure_web_app_resource --env prod` answers for you, in the agent rule's own words when it is the rule that says no.
- **Granting a role** is the person's (an Access Admin or an Organization Owner). Give them the command, which shows the role's rules and asks before it saves:

  ```bash
  planton grant azure-web-app-viewer --to priya@acme.com --env staging
  planton grant azure-web-app-operator --to james@acme.com --env prod
  ```

  Without `--env` the grant covers the whole organization, which a protected environment stops for power and consoles.

## Who did what: the Access Log

```bash
planton azure webapp access-log quote-api --env dev --since 168h
planton azure webapp access-log quote-api --env dev --act power
planton azure webapp access-log replay ace_01jh8x
```

Every look, logs read, console and act is a line in the organization's Access Log before Azure is asked, with who (and whether a coding agent acted), the app, its subscription and resource group, what was asked (a logs read's sources, instance and range, never a line; a console's instance; a power act, its reason and Azure's correlation id) and how it ended; an act whose line can't be written doesn't happen. A console's line replays the session. `--act` narrows to look, logs, console, replay or power. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. On the platform-tools arm, `list_azure_web_app_access_entries` reads the same lines.

## When Azure refuses

"Azure refused … Microsoft.Web/sites/Read" (or another action the answer names: `Microsoft.Web/sites/config/Read` for the configuration and Key Vault references, `Microsoft.Web/sites/containerlogs/action` for the container log, `Microsoft.Web/sites/instances/read`, the plan's `Microsoft.Web/serverfarms/Read`, `Microsoft.Insights/Metrics/Read`, `Microsoft.Insights/eventtypes/values/Read` for the activity log) means the connection's grant lacks Web Apps Operations, as do Log Analytics actions for past logs and `Microsoft.Web/sites/restart/Action`, `stop/Action` and `start/Action` for the acts: an Owner or Infrastructure Admin updates the connection's grant. `Microsoft.Web/sites/publish/Action` (live logs and the console) is **Web Apps Console**'s alone. It is the one right Kudu takes, the same right that deploys code (Azure has nothing narrower), so it stands on the grant as its own use; Planton only opens a shell and reads log files with it. No Planton role fixes either. A part Azure refused on its own is named while the rest still reads. A resource provider the subscription hasn't registered is said in Azure's words; the subscription's owner registers it once, and Planton never registers a provider. Azure throttling the subscription's reads is said; ask again shortly.
