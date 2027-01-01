---
title: "Container Apps Operations"
description: "Work with the Azure container apps and jobs Planton deployed: serving, logs, console, traffic, Run Now, who may do what and the Access Log"
icon: azure
order: 23
tags:
  - Cloud Ops
  - Container Apps
  - Logs
  - Traffic
  - Jobs
  - Access Log
---

# Container Apps Operations

Your team works with the Azure container apps and Container Apps jobs Planton deployed from Planton, instead of the Azure portal. Nobody needs an Azure login. Each person and each coding agent sees and does only what their role allows in their environments, and every act is written down before Azure is asked. The console and the `planton azure containerapp` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> A[Container Apps, Log Analytics and Azure Monitor]
```

## Open an App or a Job

Container Apps opens from where you already are. On a service's page, each environment's tile has **Open in Container Apps**; so does each resource of a run, and the **More** menu of the infra component that deploys it. A door you may not open stays in place, locked, with the role it takes.

Planton reads through your organization's Azure connection, which needs the **Container Apps Operations** use. A connection made before it existed, or before the use last grew, names what Azure refused until its grant is applied again.

<!-- SCREENSHOT: A container app's page
  Page: /{org}/azure/container-apps/app/{env}/{slug}
  Action: Open an app scaled to zero, with one revision serving
  Focus: The status line, the Application URL, the active revisions with their traffic
  Alt: An Azure container app in Planton: whether it serves or is scaled to zero, its address, and its revisions with the share of traffic each takes
-->

## Is It Serving?

An app's page answers it at any time, not only after a deploy: whether it serves, or is scaled to zero (with when it last woke and how long its replica took to start), or isn't serving and why. A failing revision leads with Azure's cause in Planton's words, such as a Key Vault secret Azure can't read, naming the identity, the vault and the action it lacks. The page shows the Application URL, the revision mode, the active revisions with their traffic and the Planton run behind each, and **Revisions and Replicas** shows each replica's containers and restarts. **Metrics** shows Azure Monitor's charts: requests by status, replicas, restarts, CPU and memory.

```bash
planton azure containerapp show vehicle-lookup-api --env dev
planton azure containerapp replica list vehicle-lookup-api --env dev
```

An app Planton didn't deploy, or one deleted or made again outside Planton, is said so, and nothing in Azure is read for it.

## Logs

**Logs** shows what the app's containers write beside Azure's own events for it: live from Azure's log stream, or a range from the environment's Log Analytics workspace, for the app, one revision, one replica or one container, with search.

```bash
planton azure containerapp logs vehicle-lookup-api --env dev --since 2h --type console
planton azure containerapp logs vehicle-lookup-api --env dev -f
```

## A Console in a Container

**Console** opens a shell in one replica's container. An image with no shell (a distroless image) says so, and **Open Debug Console** opens Azure's debug console beside it. Every session is recorded and can be replayed from the Access Log. A coding agent never opens one.

```bash
planton azure containerapp exec vehicle-lookup-api --env dev
planton azure containerapp exec vehicle-lookup-api --env dev --debug-console
```

## Move Traffic

A Container Apps user rolls back by sending traffic to a healthy revision. In Planton that is **Send All Traffic to This Revision** on a revision, or **Split Traffic** for a split between revisions, with the revision mode (Single or Multiple) in the same change. Both change what the service's environment holds: the move applies with no build and no new revision, and every later deploy keeps it. In a protected environment the move is a request, with your reason, that waits for an approver.

```bash
planton azure containerapp revision set-mode vehicle-lookup-api --env dev --mode multiple
planton azure containerapp ingress traffic set vehicle-lookup-api --env dev --revision-weight 0000002=90 latest=10
```

A revision can be restarted (its replicas read their secrets again, the remedy after a Key Vault secret changes), activated or deactivated. A revision the service's traffic still names is never deactivated.

## Run a Job Now

A job's page shows its trigger, its schedule in UTC with the next run in your time, and its executions: who started each through Planton, or "Scheduled", Azure's status, and why a failed one failed, in Azure's words. **Run Now** starts an execution with the template the job declares, and **Stop Execution** stops one that runs. In a protected environment each asks why.

```bash
planton azure containerapp job show nightly-reconcile --env dev
planton azure containerapp job start nightly-reconcile --env dev
```

## Who May Do What

| Act | Who |
|---|---|
| Look | Azure Container Apps Viewer, Azure Container Apps Responder, Developer; Infrastructure Admins, Auditors and Release Approvers |
| Read logs | Azure Container Apps Viewer, Azure Container Apps Responder, Developer |
| Open a console, restart or activate or deactivate a revision, run or stop a job | Azure Container Apps Responder and Developer, in an environment nothing protects; in a protected one, only when the role is granted on that environment itself |

Grant a role by environment from the environment's **Access** tab, or from the command line:

```bash
planton grant azure-container-apps-viewer --to arjun@acme.com --env production
planton grant azure-container-apps-responder --to team/integrations --env staging
```

**Access** in a Container Apps page's header shows who can look, read logs, open a console and act there, and where production holds back a role granted across the organization.

A key made for a coding agent looks and reads logs wherever its holder may, restarts a revision or runs a job only where nothing is protected, and never opens a console. It may ask for a traffic change, which waits at a protected environment's gate like anyone's, and it never approves one.

## Who Did What: the Access Log

Every look, log read, console and act you or a coding agent make through Planton is written down before Azure is asked. If Planton can't write it down, it doesn't do it. Refusals are written down too. An act's line names the id Azure's Activity Log keeps the same act under, so the two records meet. Open **Access Log** in a Container Apps page's header for that app's lines, or **Infrastructure → Access Log** for every runtime's. A finished act is also a card in your organization's activity.

```bash
planton azure containerapp access-log vehicle-lookup-api --env production --act change
```

## When Azure Refuses

A refusal from Azure names the action the connection's grant lacks. Applying the connection's grant again fixes it; no Planton role does. Azure throttling your subscription's reads is said as such; the page keeps what it last read and asks again shortly.
