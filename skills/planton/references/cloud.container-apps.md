---
title: Working in an Azure Container App Through Planton
description: An Azure container app (an AzureContainerApp component) or Container Apps job (an AzureContainerAppJob) Planton deployed, read without an Azure login. Covers whether an app serves or is scaled to zero, a failing revision's cause in Azure's words, revisions and their traffic, replicas and restarts, Azure Monitor's metrics, logs live and over a range, a person's console and Azure's debug console, splitting traffic and the revision mode, restarting, activating and deactivating a revision, a job's executions, its logs, Run Now and Stop, the Access Log, the MCP tools, who may do what (Azure Container Apps Viewer, Azure Container Apps Responder, Developer, the protected edge, the agent rule, granting a role), and what a refusal means. Read when someone asks whether a container app is up or asleep, why a revision fails, what it printed, how busy it is, how to get a console in it, how to move traffic between revisions, why a job failed or how to run it now, who did what to an app, or who may do what on one.
---

# Working in an Azure Container App Through Planton

A person asks whether their container app is serving or only asleep, why a revision won't start, what it printed, how busy it is, how to move traffic back to a healthy revision, or why a job failed. Planton answers without an Azure login, in Container Apps' own words: through `planton azure containerapp` on the CLI arm (its verbs are `az containerapp`'s), through the platform's Container Apps tools on the platform-tools arm. Every look, read and act is judged in the environment of the component that deploys the app and written to the organization's Access Log before Azure is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every read here obeys.

## Name the app once

An app is named by the AzureContainerApp infra component that deploys it, a job by its AzureContainerAppJob component: `planton azure containerapp show <service> --env <env>` takes the Planton service that deploys it, `-r AzureContainerApp/<slug> --env <env>` the component, or the whole `-r <org>/<env>/AzureContainerApp/<slug>` (there is no three-part form). On the platform-tools arm, `find_azure_container_apps` returns each app's and job's `kind`, `env`, `slug` and the service that deploys it.

## Is it serving?

`planton azure containerapp show` (the tool `get_azure_container_app`, `part` overview) answers first whether the app serves, is scaled to zero (when it last woke and how long its replica took to start, from Azure's own events), or isn't serving and why. A failing revision leads with Azure's cause (a Key Vault secret it can't read, naming the identity, the vault and the missing action; a container that keeps exiting, with its exit code) and what to do. Then At Deploy (what Planton's deploy check recorded, never the live state), the Application URL, the revision mode, the active revisions with their traffic and the Planton run behind each, and what Azure runs (each variable by name and source, never a value).

- **Scaled to zero is asleep, not down.** Planton never sends a request to wake it, and neither should you unless asked.
- **A Warning in `reasons` is a revision's cause only while no matching success is newer;** Azure's events may be minutes behind.
- `planton azure containerapp revision list` (`--all` for inactive ones), `replica list` (`--revision <suffix>`: each replica's containers and restarts) and `metrics` (`--range 1h|12h|1d|7d`, `--revision`) read the rest; the tool's `part` is overview, revisions, events or metrics.
- **A component not deployed yet, torn down, or whose app was deleted or made again outside Planton** is said so, and nothing in Azure is read for it. An app that carries no Planton mark, or another component's, is said so with the redeploy that marks it.

## What did it say: logs

`planton azure containerapp logs` prints what the app's containers write and what Azure records, each line marked App or Azure: live from Azure's own log stream by default (each stream's newest lines, at most 300, `-f` to keep following), or a range from the environment's Log Analytics workspace with `--since 2h` or `--from`/`--to` (at most 5,000 lines). `--type console|system` picks one source, `--revision`, `--replica` and `-c` narrow it, and `--match` (with `--regex`, RE2, and `--match-case`) searches. A scaled-to-zero app has no app output and says so; Azure's lines still come. An environment that keeps no log has no range. The tool is `read_azure_container_app_logs` (history or the newest lines only, never following). Every line is masked on Planton's runner before it reaches anyone, the search included: by the names of the variables the app or job takes from its secrets, and by secrets' shapes (a `pak_` key, a private key, a bearer token, a password in a URL, a `…_PASSWORD=` assignment). Each masked value reads `[redacted]`. A secret with an innocent name and no known shape, printed alone, can't be recognised; relay lines as they come and never guess what was masked.

## A console is the person's

`planton azure containerapp exec` opens a console in one replica's container for a person: `--revision`, `--replica` and `-c` default from `replica list`; `--command` names one program with no arguments (bash, else sh, by default); `--debug-console` opens Azure's debug container beside a distroless image, as root, where `switch-user` (Azure's command) takes on the app's user and the app's files are then at `/proc/1/root/`; `--reason` where a protected environment asks. Every session is recorded and replayable in the Access Log. **You never open a console:** say so, and give the person the command.

## Traffic and revision mode

Traffic and the revision mode are settings the environment holds, changed through the app's Planton service (Apply Settings), so every later deploy, promotion and rollback keeps them:

```bash
planton azure containerapp ingress traffic set vehicle-lookup-api --env dev --revision-weight 0000002=90 latest=10
planton azure containerapp revision set-mode vehicle-lookup-api --env dev --mode multiple
```

The weights total 100 (az's grammar); the tool is `update_azure_container_app_traffic`. Single mode serves only the latest revision, so a split, or traffic sent to an older revision, needs multiple first; Planton refuses it before any run, in those words. The run makes no new revision and waits at a protected environment's gate (give `--description`). `latest` follows every new revision a later deploy makes; the change's line names the revision it is when the change is made ("10% to the latest (0000003)"), so the approver knows what moves now. Each of these commands is its own run. A service whose repository writes its configuration is refused, naming the file to change; an app no service owns changes through its component.

## Acts on revisions and jobs

- **Revisions:** `planton azure containerapp revision restart|activate|deactivate <service> --env <env> --revision <suffix>`. Restart is the remedy after a Key Vault secret changes (its replicas read their secrets again); activate brings an old revision back so traffic can be sent to it (multiple mode only); deactivate retires one, and is refused while the service's declared traffic still names it, because the next deploy would send it traffic.
- **Jobs** (an AzureContainerAppJob Planton deployed): `planton azure containerapp job show <job> --env <env>` (its trigger, its schedule in UTC with the next run, its timeout and retries, its newest executions), `job execution list` (Azure's status verbatim; a failed one leads with Azure's newest warning for it, since Azure keeps no reason on the execution itself) and `job logs <job> --env <env> [--execution <name>] [-f]` (a finished execution's output is read as a range with `--since`; live follows a running execution's console only, since Azure streams no system log for a job). `job start <job>` runs it now with the template it declares, and `job stop <job> --execution <name>` stops one that runs. Azure records no starter for an execution, so only Planton's own Run Now names who started it.
- The tools are `get_azure_container_app_job`, `read_azure_container_app_job_logs`, `restart_azure_container_app_revision` and `start_azure_container_app_job`; activating, deactivating and stopping are the CLI's.
- **Every act asks consent** (`--yes` is the person's yes given ahead), asks why in a protected environment (`--reason`) without waiting for an approver, and is a line in the Access Log before Azure is asked. Azure's own Activity Log keeps the act under the line's id, as its correlation id. In a protected environment you never act: give the person the command.

## Who may do what

Each act is its own permission on Container Apps (on `container_app_resource`), held in an environment, for apps and jobs alike: **look** (whether it serves, its revisions and traffic, its replicas, Azure's events, its metrics), **logs**, **console** and **change** (restart, activate or deactivate a revision, Run Now, stop an execution).

| Role | Look | Logs | Console | Change |
|---|---|---|---|---|
| Azure Container Apps Viewer | Yes | Yes | | |
| Azure Container Apps Responder | Yes | Yes | Yes | Yes |
| Developer | Yes | Yes | Yes | Yes |
| Organization Owner | Yes | Yes | Yes | Yes |
| Infrastructure Admin, Auditor, Release Approver | Yes | | | |

- **A protected environment stops organization-wide consoles and changes.** A role granted on the organization still looks and reads logs there, but opens a console or acts only when it is granted on that environment itself, and the person is asked why.
- **A coding agent** looks and reads logs wherever its person may, acts only in an environment that isn't protected, and never opens a console. A refusal says so in those words; do not look for another way in.
- **Traffic and the revision mode** ask what any change to the service asks (Apply Settings through the service), not a Container Apps role.
- **Ask before you try:** `planton can-i update container_app_resource --env production` answers for you, in the agent rule's own words when it is the rule that says no.
- **Granting a role** is the person's (an Access Admin or an Organization Owner). Give them the command, which shows the role's rules and asks before it saves:

  ```bash
  planton grant azure-container-apps-viewer --to priya@acme.com --env staging
  planton grant azure-container-apps-responder --to team/integrations --env staging
  ```

  Without `--env` the grant covers the whole organization, which a protected environment stops for consoles and changes. In the console, a person grants these roles from Grant Access on the app's Access view, the environment's Access tab or a member's page.

## Who did what: the Access Log

```bash
planton azure containerapp access-log vehicle-lookup-api --env dev --act change
planton azure containerapp access-log vehicle-lookup-api --env dev --act console
```

Every look, read, console and act is a line in the organization's Access Log before Azure is asked; a person reading one app's page is one line for ten minutes, and a refusal is a line too. A console's line replays the session. An act's line names the id Azure's Activity Log keeps it under. On the platform-tools arm, `list_azure_container_app_access_entries` reads the same lines. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When Azure refuses

"Azure refused … Microsoft.App/containerApps/read" (or a `refused` part naming Log Analytics actions, `Microsoft.Insights/logs/*/read` or a workspace) means the connection's grant lacks Container Apps Operations: an Owner or Infrastructure Admin applies the connection's grant again. No Planton role fixes it. Azure refusing an act names what the grant lacks the same way. "Azure is throttling reads" means the subscription's own read limits are spent; ask again shortly. A refusal by Planton names who can grant the role there; say it in those words and stop.
