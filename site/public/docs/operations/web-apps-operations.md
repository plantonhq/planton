---
title: "Web Apps Operations"
description: "Work with the Azure App Service web apps Planton deployed: whether they serve and why, instances, metrics, logs, a console, restart, stop, start and wake, who may do what and the Access Log"
icon: azure
order: 26
tags:
  - Cloud Ops
  - App Service
  - Web Apps
  - Logs
  - Console
  - Access Log
---

# Web Apps Operations

Your team runs the Azure App Service web apps Planton deployed from inside Planton, not from the Azure portal. Nobody needs an Azure login. Each person and each coding agent sees and does only what their role allows in their environments, and every act is written down before Azure is asked. The console and the `planton azure webapp` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> A[App Service, Log Analytics and Azure Monitor]
```

The [runner](/docs/runner) works inside your network, so your Azure credentials never leave it.

## Open a Web App

A web app opens from where you already are. On a service's page, each environment's tile has **Open in App Service**; so does each resource of a run, and the **More** menu of the AzureLinuxWebApp infra component that deploys it. If your role doesn't allow it, the button still shows, locked, and names the role you need.

Planton reaches Azure through your organization's [Azure connection](/docs/connections/keyless-cloud-connections#azure). A connection's grant is a set of Azure permissions, chosen in groups called uses. This page needs the **Web Apps Operations** use; live logs and the console also need **Web Apps Console** (see [Connection Uses](#connection-uses)). If your connection was set up before a use existed, Planton names each action Azure refuses until you run the connection's grant again.

<!-- SCREENSHOT: A web app's Overview
  Page: /{org}/azure/web-apps/{env}/{slug}
  Action: Open a web app whose last container start failed on its port
  Focus: The status line, the last start in App Service's steps with its error, the instances under their plan
  Alt: An Azure web app in Planton: whether it serves and the one reason why, its last container start step by step with App Service's error, and the instances it runs on
-->

## Is It Serving?

App Service's site reads Running through a day of failed container starts, so Planton never takes the site's state as the answer. It judges whether the app serves from App Service's own account of its last container start and from its health check, and says the one reason: "Serving · 1 of 1 instance healthy", "Not serving · App Service stopped the site after failed starts and waits for a request", or "Stopped · visitors see Azure's 403 page".

The **Overview** shows:

- **The last start,** in App Service's own steps (pulling the image, creating the container, the startup probe) with how long each took and App Service's error in its own words, such as a container that did not respond to its startup probe on its port.
- **At Deploy:** what Planton's rollout check recorded when the environment's current deployment ran, beside the live state and never over it.
- **Configuration** as Planton declared it: the port App Service probes, the health check path, Always On, and each app setting by its name and where its value comes from (a plain value, a Planton secret, or a Key Vault reference with App Service's status for it). No setting's value is read from Azure.
- **Instances** under their App Service plan: the plan's tier and size and how many web apps share its workers, and each instance's zone and health.
- **Activity:** the app's activity log, and who caused each entry: a Planton run, Planton outside a run, Azure on its own, or someone outside Planton.

**Metrics** shows Azure Monitor's charts: requests, health check, response time, the app's CPU and memory, and the plan's CPU and memory across its workers, with the failed starts and Planton's deploys marked on them.

```bash
planton azure webapp show quote-api --env dev
planton azure webapp list-instances quote-api --env dev
planton azure webapp activity quote-api --env dev --range 7d
planton azure webapp metrics quote-api --env dev --range 1d
```

A start that never answers on its port is the commonest failure: the port App Service probes differs from the port the container listens on. A restart starts the same container the same way, so **Restart** is turned off here, and the page says why. Fix the port in the service's configuration for that environment, then deploy.

When an app was deleted or made again outside Planton, Planton tells you, and reads nothing in Azure for it.

## Logs

**Logs** shows two sources, each line marked: **App Service** (what App Service records about the container: pulling the image, starting it, the startup probe, a failed start) and **Your App** (what the container writes). Every app setting's value is masked before a line leaves your network, Key Vault references included.

- **Live** (the default) reads the newest lines of each instance's log files through the app's Kudu site, and keeps following them. Following needs **Web Apps Console** on the connection. Without it, or while the container isn't running, App Service's newest lines are read once, and the page says why.
- **Past** reads a range from the Log Analytics workspace the app's diagnostic setting sends its logs to. Azure files each line there 3 to 10 minutes after the app writes it, so the newest lines show in Live first.

Two settings decide what there is to read. Both are in the **Logs** rows of the service's **Edit Configuration** for that environment:

- **Container Logging.** App Service keeps the app's own output only while it is on. Every web app Planton's services create has it on. Turned on for an existing app, App Service keeps 35 MB for 7 days, and restarts the app to apply it when the change ships, starting the new container before it stops the old one. Until then only App Service's lines come.
- **Log Analytics Workspace.** Named, the next deploy writes the app's diagnostic setting sending its logs there; emptied, the next deploy removes it. An app with no such setting has no past range to read.

```bash
planton azure webapp logs quote-api --env dev
planton azure webapp logs quote-api --env dev --source platform -f
planton azure webapp logs quote-api --env dev --since 24h --match "startup probe"
```

`--source app|platform` picks one source, `--machine` one instance, and `--regex` and `--match-case` refine `--match`.

## A Console in the Container

**Console** opens a shell in the app's own container on one instance, as the portal's SSH blade does, with no SSH server in the image. Planton tries `/bin/bash`, then `/bin/sh`, then `/busybox/sh`, and says which opened. An image with none of them (a distroless image) says so, with the two ways to add one: copy a static busybox to `/bin/sh`, or build from the base image's debug variant. App Service reports no exit code, so Planton can't show how the shell ended.

Every session is recorded and can be replayed from the Access Log. A coding agent never opens one.

```bash
planton azure webapp ssh quote-api --env dev
planton azure webapp ssh quote-api --env prod --instance-id 3f9c2a8d71b4 --reason "checking the Key Vault mount"
```

The console and live logs reach the app through its Kudu site, so your runner must reach the app's `scm` host. Kudu's access restrictions or a private endpoint can stop it; the refusal names the host.

## Restart, Stop, Start and Wake

- **Restart** stops the container and starts it again on each instance, the same as a Docker restart, so it reads its settings and Key Vault references again. It is the remedy after a Key Vault secret rotates. Requests may fail for a few seconds.
- **Stop** leaves visitors on Azure's page that says "Error 403 - This web app is stopped" until someone starts it. The App Service plan is still billed. A stopped app is never drift: the next deploy leaves it stopped.
- **Start** starts a stopped app with the same image and settings.
- **Wake** appears only when App Service gave up after failed starts: it stops trying and waits for the next request to try again. It sends that one request, to the health check path or `/`, and nothing else. Planton never sends it on its own. Fix what failed the starts first, or the start fails the same way.

None of them changes what the app declares (its image, settings, plan or health check path); those change through its service or component. In a [protected environment](/docs/security/authentication-and-authorization) each asks why.

```bash
planton azure webapp restart quote-api --env dev
planton azure webapp stop quote-api --env dev
planton azure webapp start quote-api --env dev
planton azure webapp wake quote-api --env dev
```

## Who May Do What

| Act | Who |
|---|---|
| Look | Azure Web App Viewer, Azure Web App Operator, Developer; Infrastructure Admins, Auditors and Release Approvers |
| Read logs | Azure Web App Viewer, Azure Web App Operator, Developer |
| Restart, stop, start or wake, open a console | Azure Web App Operator and Developer, in an environment nothing protects; in a protected one, only when the role is granted on that environment itself |

Grant a role by environment from the environment's **Access** tab, or from the command line:

```bash
planton grant azure-web-app-viewer --to priya@acme.com --env staging
planton grant azure-web-app-operator --to team/integrations --env production
```

**Access** in a web app page's header shows who can look, read logs, act and open a console there, and where production holds back a role granted across the organization.

A key made for a coding agent looks and reads logs wherever its holder may, restarts, stops, starts or wakes the app only where nothing is protected, and never opens a console.

## Coding Agents

A coding agent works through the same `planton azure webapp` commands, or through Planton's MCP tools: `find_azure_web_apps`, `get_azure_web_app`, `get_azure_web_app_metrics`, `read_azure_web_app_logs`, `restart_azure_web_app` and `list_azure_web_app_access_entries`. `read_azure_web_app_logs` reads a range or the newest lines, and never follows. `restart_azure_web_app` restarts only where nothing is protected. For a stop, a start, a wake or a console, the agent gives you the `planton azure webapp` command to run.

## Who Did What: the Access Log

Every look, log read, console and act you or a coding agent make through Planton is written down before Azure is asked. If Planton can't write it down, it doesn't do it. Refusals are written down too. A log read's line holds what was asked, never a line it read. An act's line names the id Azure's Activity Log keeps the same act under, as its correlation id, so the two records meet. Open **Access Log** in a web app page's header for that app's lines, or **Infrastructure → Access Log** for every runtime's. A finished act is also a card in your organization's activity.

```bash
planton azure webapp access-log quote-api --env production --act power
planton azure webapp access-log --env production --act console
```

Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## Connection Uses

| Use | What it holds | What Planton does with it |
|---|---|---|
| **Web Apps Operations** | `Microsoft.Web/sites/Read`, `sites/config/Read`, `sites/instances/read`, `serverfarms/Read` and `sites/containerlogs/action`; `Microsoft.Insights/Metrics/Read`, `eventtypes/values/Read`, `DiagnosticSettings/Read` and `logs/*/read`; `Microsoft.OperationalInsights/workspaces/read` and `workspaces/query/read`; `Microsoft.Web/sites/restart/Action`, `stop/Action` and `start/Action` | Every read and act on this page except live logs and the console |
| **Web Apps Console** | `Microsoft.Web/sites/publish/Action` | Following live logs and opening a console through the app's Kudu site |

Web Apps Operations never asks Azure for an app setting's value. Web Apps Console is a separate use you can leave off, because the one right Kudu takes is the same right that deploys code to the app, and Azure has nothing narrower. Planton only opens a shell and reads log files with it, on web apps it deployed, when a person who may asks; your Planton roles are the gate.

## When Azure Refuses

A refusal from Azure names the action the connection's grant lacks, and the use that holds it. Applying the connection's grant again fixes it; no Planton role does. A part Azure refused on its own is named while the rest still reads. When Azure throttles your subscription's reads, Planton tells you; ask again shortly.
