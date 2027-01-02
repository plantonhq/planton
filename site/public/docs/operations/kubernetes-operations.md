---
title: "Kubernetes Operations"
description: "Work in your Kubernetes clusters from Planton: the Overview, live objects, logs, shells and changes, who may do what, and a record of every act"
icon: kubernetes
order: 20
tags:
  - Cloud Ops
  - Kubernetes
  - Pods
  - Logs
  - Shell
  - Access Log
---

# Kubernetes Operations

Your team works in its Kubernetes clusters from Planton instead of a separate Kubernetes dashboard. Nobody working in a cluster needs a kubeconfig. Each person and each coding agent sees and does only what their role allows in the namespaces of their environments, and every act is written down before it reaches the cluster. The console and the `planton kubectl` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> K[Your cluster's API]
```

## Open a Cluster

Open **Kubernetes** in the menu. **Clusters** lists every cluster you may open, and **Access Log** sits beside it ([below](#who-did-what-the-cluster-access-log)). A cluster opens on its [Overview](#the-overview). A cluster is listed once your organization has a [Kubernetes connection](/docs/connections/kubernetes-clusters) to it. Opening it needs a runner that reaches it; on a self-hosted install, only [the install's own runner](/docs/self-hosting#runners-outside-the-cluster) opens clusters live, and any other answers with a refusal naming both runners; an EKS, GKE or AKS cluster Planton creates gets its connection on its own.

The header names the cluster, where it runs and its Kubernetes version. It holds the namespace picker, **Access Log**, **Access** and a switcher to your other clusters. Down the side are the cluster's Overview, then every kind the cluster serves, custom resources included, grouped the way Lens and Headlamp group them. Every table is live: rows appear, change and leave as the cluster changes.

Click a row and the object opens in a panel beside the table, with the tabs it has: **Overview**, **Logs**, **Shell**, **Planton**, **Events** and **YAML**. The address follows what you open, so a link opens on the kind, namespace and object its sender saw.

<!-- SCREENSHOT: A cluster's page with a pod open
  Page: /{org}/kubernetes/{cluster}?kind=pods
  Action: Show the Pods table with one pod's panel open on its Overview
  Focus: The header's controls, the side list's kinds, and the panel's tabs
  Alt: A cluster's page in Planton: a live Pods table, the kinds down the side, and one pod's panel open beside the table
-->

You can also start from what Planton deployed:

- An infra component's **More** menu has **Open in Kubernetes**. It opens the component's own object, live, on its cluster's page. On an EKS, GKE or AKS cluster component, it opens the whole cluster.
- Every environment on a service's page and every Kubernetes resource on a run has **Open in Kubernetes** too.

You see the whole cluster, or only the namespaces that belong to environments where you may look ([Share One Cluster Between Teams](#share-one-cluster-between-teams)). Anyone who may look in a namespace of a cluster also sees its Nodes table, so they can tell when pods wait for capacity; each node's CPU and memory use on the Overview is for people who see the whole cluster. [Who May Do What](#who-may-do-what) lists each role's acts.

## The Overview

The Overview answers "is this cluster all right, and where do I look?", live:

- **Needs Attention** comes first: each pod that is failing or can't start, as a sentence with its evidence. When nothing needs you, it says so in one line.
- Then the pods by health and the workloads that are ready and not.
- The Warning events of the last hour that Needs Attention doesn't already tell.
- Charts of CPU, memory, network and restarts, from [your own Prometheus](#charts-from-your-own-prometheus).
- For someone who sees the whole cluster, each node with the CPU and memory it uses, and its pods.

If you see only some namespaces, the Overview is about those namespaces, and it says what it counts. The namespace picker narrows it to one.

Coding agents and scripts read the same picture once:

```bash
# How a cluster is doing
planton kubectl overview --connection prod-eks

# One namespace
planton kubectl overview --connection prod-eks -n payments

# Where a component runs
planton kubectl overview -r KubernetesDeployment/checkout

# Every pod, its node and its health, for a script
planton kubectl overview --connection prod-eks -o json
```

Each list shows ten rows and says how many more there are, with the command that lists them all. Through MCP, the tool is `get_kubernetes_cluster_overview`. Nothing in the cluster changes, and each read is a line in the cluster access log.

## Charts From Your Own Prometheus

The Overview and an object's panel draw charts from the Prometheus running in your cluster, read through the Kubernetes API. Planton keeps no metrics of its own.

| Where | Charts |
|---|---|
| The cluster's Overview | CPU, Memory, Network, Restarts |
| A node | CPU and Memory against what the node holds for pods, Network |
| A pod | CPU and Memory against its containers' limits, Network, Restarts |
| A workload | The same, with its pods added together ("CPU, All Pods") |

Pick **15 Minutes**, **1 Hour** or **24 Hours**. You see charts for what you may look at: someone who sees some namespaces gets those namespaces.

Planton looks in every namespace for a Service carrying either of these labels:

```text
operated-prometheus=true
app.kubernetes.io/name=prometheus
```

kube-prometheus-stack makes one, and collects what the charts read: the kubelet's container metrics and kube-state-metrics. Your own Prometheus works too once its Service carries one of these labels and it collects those two. When Planton finds none, the Overview says so and gives the install command. Install it, and the charts fill in on their own within a minute:

```bash
helm install kube-prometheus-stack kube-prometheus-stack \
  --repo https://prometheus-community.github.io/helm-charts \
  --namespace monitoring --create-namespace
```

A Prometheus without either label, or one outside the cluster, isn't found. When several match, the charts read one: the Prometheus Operator's first, else the first by namespace and name. A found Prometheus that doesn't collect a metric gets no chart for it, and when it holds nothing at all for the range, the charts say "Prometheus holds nothing for this" for that range.

If your cluster uses [Team Access](#let-the-cluster-check-every-act-team-access), reading Prometheus is one of `planton:look`'s rights, granted for exactly that Prometheus Service in its own namespace. A Prometheus that arrived after you applied the Team Access file needs the file applied again: the charts say **Apply Team Access Again to Show Charts**, and Team Access's check (in the cluster's **Access** view, or `planton kubectl team-access --connection prod-eks`) names the Prometheus it can't read yet. The charts fill in within a minute of applying it. Without Team Access, the connection's own identity reads Prometheus. If it may not, the charts say **Prometheus Refused This Connection**: give that identity `get` on `services/proxy` for the Prometheus Service, in the Service's namespace.

## Browse and Inspect Objects

Every kind the cluster serves is in the side list. From the command line, `get` lists them as `kubectl get` does, with the columns the cluster prints for the kind:

```bash
# The component's pods
planton kubectl get pods -r KubernetesDeployment/checkout

# Every pod you may see in a cluster, with their nodes and addresses
planton kubectl get pods -A -o wide --connection prod-eks

# Pods by label, kept open
planton kubectl get pods -l app=checkout -n payments --connection prod-eks -w

# One Deployment, whole
planton kubectl get deploy checkout -n payments --connection prod-eks -o yaml

# Which environment each namespace belongs to
planton kubectl get namespaces --connection prod-eks

# What manages an object, and its last change
planton kubectl describe deployment checkout -n payments --connection prod-eks
```

`get all` lists pods, services, daemonsets, deployments, replicasets, statefulsets, horizontalpodautoscalers, cronjobs and jobs. `get all -o graph` draws one namespace's objects and how they connect (which owns, selects or mounts which). Graphviz, installed on your machine, draws it into a page that opens in your browser; `-o dot` prints the graph as DOT text instead and needs nothing installed:

```bash
planton kubectl get all -o graph -n payments --connection prod-eks
planton kubectl get all -o dot -n payments --connection prod-eks > payments.dot
```

| Flag | Description |
|------|-------------|
| `-o, --output-format` | `table` (the default), `wide`, `name`, `yaml`, `json`; `graph` and `dot` with `get all` |
| `-A, --all-namespaces` | Every namespace you may see |
| `-l, --selector` | Only objects whose labels match |
| `--field-selector` | Only objects whose fields match |
| `-w, --watch` | Keep the table open and print each object that changes |

A Secret's values are never shown in a table, a panel or YAML: a Secret shows its key names and `<hidden>`. On a cluster with Team Access, a Secrets table also hides Secrets' names unless the file was printed with `--secret-names`.

## Logs

### In the Web Console

Open a pod, or anything that runs pods: a Deployment, StatefulSet, DaemonSet, ReplicaSet, Job or Service. Its **Logs** tab shows the logs of every one of its pods at once, merged by the time each line was written, and keeps following new lines as they arrive. Pods that start during a rollout join the view, and pods that are deleted keep their lines.

- **The container that just crashed.** When a container has restarted, Logs shows the end of the run that crashed, then a line saying how it ended (for example `OOMKilled · exit code 137`), then the new run.
- **Find** highlights matches in what is loaded, as plain text or a regular expression, and can show only the matching lines. **Search All** asks the cluster for every match in the chosen time range.
- **Time.** Choose Latest, the last 15 minutes, 1, 6 or 24 hours, Everything Kubernetes Keeps, or your own range. Scrolling up pauses following until you jump back to the latest line.
- **Pods and Containers** pickers narrow the view. Init containers and sidecars are listed apart.
- **Full Screen**, **Wrap**, **Download**, and **Copy Link** to a line.

<!-- SCREENSHOT: A Deployment's Logs tab
  Page: /{org}/kubernetes/{cluster}?kind=deployments&object={namespace}/{name}&tab=logs
  Action: Show the Logs tab following three pods, with one container's crash line visible
  Focus: The merged lines, the crash line, and the Pods, Containers and time pickers
  Alt: The Logs tab of a Deployment, merging three pods' lines by time, with a line saying a container was OOMKilled
-->

Logs come from your cluster as it keeps them: each container's current run and the run before it, from the node's newest log file. Planton stores no logs.

### Using the CLI

```bash
# The component's workload, the last 15 minutes
planton kubectl logs -r KubernetesDeployment/checkout --since 15m

# One pod, following new lines
planton kubectl logs checkout-7d9f6c5b8-x2k4p -f -r KubernetesDeployment/checkout

# A Deployment's pods through a connection, only errors
planton kubectl logs deploy/checkout --connection prod-eks -n payments --grep 'ERROR|panic'

# Every pod a selector matches, one container
planton kubectl logs -l app=checkout -c app --connection prod-eks -n payments
```

`logs` reads one pod, every pod a workload or Service picks, or every pod a selector matches (at most 20 at once), merged by time, each line beginning with its pod's name. A crashed container shows the same crash line as the console.

| Flag | Default | Description |
|------|---------|-------------|
| `-l, --selector` | | Read every pod whose labels match |
| `-f, --follow` | | Keep printing new lines |
| `--since` | | Lines newer than this, such as `15m` or `2h` |
| `--since-time` | | Lines from this time, such as `2026-12-25T10:00:00Z` |
| `--tail` | 1,000 | The newest lines of each container, up to 10,000 |
| `-c, --container` | every container | Read only this container (repeat for more) |
| `--grep` | | Only lines matching this regular expression; the search runs next to the cluster |

You read logs where your role allows it. Reading logs is its own permission, separate from looking at a cluster. Every read is a line in the cluster access log, and on a cluster with Team Access, the cluster checks each read itself.

## Open a Shell

### In the Web Console

Open a pod and choose **Shell**. You are in the container's shell (`bash` where the image has it, otherwise `sh`) in a real terminal: Tab completes, Ctrl-C interrupts, `vim` and `htop` work, and the terminal resizes with the panel or Full Screen. A pod with several containers has a **Container** picker.

- **It survives a lost connection.** If your network drops, your laptop sleeps or Planton updates itself, the shell keeps running for five minutes, and the screen catches up when you're back. Leaving the tab or closing the panel keeps it too. **End Session** ends it.
- **The keyboard is the shell's** while the terminal has focus, Escape included. Copy and paste with ⌘C and ⌘V (Ctrl+Shift+C and Ctrl+Shift+V on Windows and Linux), find with ⌘F, and press Ctrl+` to move focus out of the terminal.
- **A container without a shell** (a distroless image, for example) says so. Its logs and events still show what it's doing.

### Using the CLI

`planton kubectl exec` takes kubectl's flags:

```bash
# An interactive shell
planton kubectl exec -it payments-api-7d8f9c6b4d-x2k9m -c app --connection prod-eks -n payments -- bash

# One command; the CLI exits with the command's exit code
planton kubectl exec payments-api-7d8f9c6b4d-x2k9m --connection prod-eks -n payments -- cat /etc/config/app.yaml

# From an infra component
planton kubectl exec -it payments-api-7d8f9c6b4d-x2k9m -r acme/prod/KubernetesDeployment/payments-api -- sh
```

| Flag | Description |
|------|-------------|
| `-i, --stdin` | Pass your input to the command |
| `-t, --tty` | Give the command a terminal (an interactive shell) |
| `-c, --container` | The container; defaults to the pod's default container |
| `--reason` | Why you're opening it; a protected environment asks for it |

### Who May Open a Shell, and What Is Recorded

Opening a shell is its own permission, **Shell & Secret Values**, held in an environment ([who holds it](#who-may-do-what)). A grant across the organization stops at a [protected environment](/docs/ci-cd/deployment-targets#approval-gates), and a shell there asks why you're opening it. A coding agent never opens a shell, on a key made for it or whenever it says it is acting ([Give a Coding Agent Its Own Key](#give-a-coding-agent-its-own-key)); an agent that doesn't say so, on a person's own sign-in or ordinary key, is to Planton that person. Access is checked again every minute, so a shell closes within a minute of your access ending.

Every session is a line in the cluster access log: who, which pod and container, the command, when it started and ended, and its exit code. What the terminal showed is recorded too, never your keystrokes: what you type appears in the recording only where the terminal echoed it back, so a password typed at a prompt that hides it isn't kept. Organization Owners can replay a session: open its line in the [Access Log](#who-did-what-the-cluster-access-log) and click **Replay**, or from the command line:

```bash
# Watch a session at twice its speed, pauses no longer than 2 seconds
planton kubectl access-log replay ace_01kd9x7g2mf3n4p5q6r7s8t9v0 --speed 2 --idle-limit 2s

# Save it for any asciinema player
planton kubectl access-log replay ace_01kd9x7g2mf3n4p5q6r7s8t9v0 -o cast > session.cast
```

A session can be replayed once it has ended, and every replay is a line of its own. Infrastructure Admins and Auditors read the session's line, but its Replay stays locked for them; replaying takes a permission on the access log that only Organization Owners hold. On a cluster with Team Access, the cluster sees each shell as `planton:shell` and checks it itself.

## Change What Runs: Edit, Scale, Restart, Delete

Open any object. Its panel's **More** holds what you may do to it, and the **YAML** tab has **Edit**:

- **Edit** turns the YAML into an editor. **Save** replaces the object with what you wrote. If someone changed the object after you opened it, nothing is saved: the tab says so, and **Reload** shows the latest before you edit again. A Secret's values show as `<hidden>`, and a save that still holds `<hidden>` is refused, so a value is never erased.
- **Scale…** sets how many pods a Deployment, StatefulSet or ReplicaSet runs. The table shows new pods as they start.
- **Restart** replaces every pod of a Deployment, StatefulSet or DaemonSet one at a time, as `kubectl rollout restart` does.
- **Resume** rolls a paused Deployment out again, as `kubectl rollout resume` does. A paused Deployment's Overview says so first, and how many pods resuming would replace, and with what. A paused Deployment refuses a restart until it is resumed.
- **Restart Pod** removes one pod its owner brings back. Its ReplicaSet, StatefulSet or DaemonSet starts a new one in its place.
- **Delete** removes the object, after a confirmation that says what goes with it.

An act you may not take stays in the menu, locked, with what it takes and **Request Access**. Every act is a line in the cluster access log before it reaches the cluster.

Using the CLI:

```bash
planton kubectl edit deployment payments-api -r acme/prod/KubernetesDeployment/payments-api
planton kubectl scale deployment payments-api --replicas 4 -r acme/prod/KubernetesDeployment/payments-api
planton kubectl rollout restart deployment payments-api -r acme/prod/KubernetesDeployment/payments-api
planton kubectl rollout resume deployment payments-api -r acme/prod/KubernetesDeployment/payments-api
planton kubectl delete pod payments-api-7d8f9c6b4d-x2k9m -r acme/prod/KubernetesDeployment/payments-api
```

Coding agents get the same acts through MCP (`update_kubernetes_object`, `scale_kubernetes_workload`, `restart_kubernetes_workload`, `resume_kubernetes_workload`, `delete_kubernetes_object`), with the roles of the key they use. Every call through MCP says an agent is acting, so the agent's limits hold whatever the key: it changes things only outside protected environments, and never deletes, except a pod its owner brings back.

A change made here takes effect at once, and the next deploy sets it back to what Planton declares. A HorizontalPodAutoscaler or a GitOps tool such as Argo CD may set a scale or an edit back sooner. Make a lasting change where Planton declares it, so its plan and approvals run: the service's configuration for a service's workload (the pod's **Planton** tab has **Edit in Configuration**), or the Infra Component for anything else.

## From a Service to Its Pods, and Back

Every workload Planton deploys knows where it came from. Open a pod and its Overview says what manages it: the service and environment, the stack, or, for something Planton didn't deploy, the tool that did, such as Helm.

When a pod is crashing, Planton puts the last change beside the crash: which run changed it, how long ago, who made it (and the coding agent they worked with), and what that run changed. The pod's **Planton** tab holds the whole story:

- the run and its commit, who approved it, and how it ended. If its rollout didn't finish, Planton says which version still serves;
- what the run changed, setting by setting, secrets named but never shown;
- the environment variables the pod runs with, and where each one comes from;
- the way back: **Roll Back in Deployments** and **Edit in Configuration**.

Planton states what changed. It never claims that the change caused the crash.

Labels are claims. Before naming an owner, Planton checks that the pod sits in the namespace, on the cluster and in the environment its labels name. A pod whose labels were copied somewhere else is said not to match, and names nothing.

## Who May Do What

Each act in a cluster is its own permission, held in an environment. The built-in roles hold these (the cluster's **Access** view shows the same columns for each environment, with who holds them):

| Role | Look | Logs | Change | Delete | Shell | The whole cluster |
|------|------|------|--------|--------|-------|-------------------|
| Organization Owner (a protected environment needs a grant there) | Yes | Yes | Yes | Yes | Yes | Yes |
| Infrastructure Admin | Yes | | | | | Yes, for looking |
| Kubernetes Cluster Operator | Yes | Yes | Yes | Yes | Yes | |
| Developer | Yes | Yes | Yes | | Yes | |
| Kubernetes Cluster Viewer | Yes | Yes | | | | |
| Auditor, Release Approver | Yes | | | | | |

- **Where.** A role granted on one environment reaches the namespaces that belong to it. A role granted on the organization reaches the namespaces of every environment, except that a change, a delete or a shell stops at a [protected environment](/docs/ci-cd/deployment-targets#approval-gates) unless it is granted there too. Organization Owners are stopped the same way: an Owner's Yes in the table holds outside protected environments, and inside one only where the Organization Owner role is granted there.
- **The whole cluster** (every namespace, those in no environment such as `kube-system` or `argocd` included, and each node's use) takes the act across the organization plus the right to change the cluster's connection. Roles add up: Infrastructure Admin holds that right but only looks, so it sees the whole cluster and changes nothing. To read logs, change or open shells in namespaces that belong to no environment, a person needs Infrastructure Admin and Kubernetes Cluster Operator together on the organization (or Organization Owner), or the namespace placed in an environment where they hold those acts.
- **Shell** is the permission the console calls **Shell & Secret Values**, because a shell can read any Secret mounted into its pod. Change includes scale, restart, resume, edit and removing a pod its owner brings back.
- **Placing a namespace** takes two rights together: changing every connection that reaches the cluster, and managing access in the environment. Among the built-in roles, Organization Owners hold both; otherwise it takes Infrastructure Admin and Access Admin together.
- **A coding agent** is held to at most look, logs and changes outside protected environments, whatever its holder's roles, when its key was made for an agent or it says it is acting ([Give a Coding Agent Its Own Key](#give-a-coding-agent-its-own-key)). An agent that doesn't say so, on a person's own sign-in or ordinary key, acts as that person.

## Share One Cluster Between Teams

Planton lets people into a cluster by environment, not by team: a team gets in by holding a role in an environment. Someone with Kubernetes Cluster Viewer in `staging` sees the namespaces that belong to `staging`, and no others. Everyone who holds a role in the same environment shares its namespaces: two teams that both deploy to `staging` see each other's namespaces there and, with the right role, change them. When teams must not reach each other's namespaces, give each its own environments (for example `payments-staging` and `checkout-staging`). An environment also carries its own deploy approvals, protection and default connections, so splitting one splits those too. A role can be granted to a person, a team or a service account. A namespace that a Planton stack (a set of Infra Components deployed together into one environment) created belongs to that stack's environment on its own. Any other namespace, one that Helm, Argo CD or a person made, belongs to no environment until you place it. Until then, only people who may manage the whole cluster reach it.

To place a namespace, open the cluster and click **Access**. **Namespaces** lists every namespace by environment, then the ones in no environment. Click **Place**, choose the environment, and that environment's people and coding agents can work in it. **Move** changes its environment, and **Remove** takes it out of its environment. Move and Remove are offered for a namespace a person placed; a namespace a stack created follows its stack.

Before you place or move a namespace, the dialog says how many infra components from other environments already deploy into it, and names the ones you may see: "3 Components from staging Already Deploy into argocd". Once the namespace belongs to the environment you chose, each one's next deploy is refused (next section). Nothing they already deployed changes.

Placing a namespace gives an environment's people power in it, so it takes two rights together: changing every connection that reaches the cluster, and managing access in the environment ([who holds them](#who-may-do-what)). A coding agent can't place a namespace. Placing or moving one needs nothing re-applied in the cluster, Team Access included.

From the command line:

```bash
# Place a namespace in an environment
planton kubectl place argocd --env platform-tools --connection shared-eks

# Take it out again
planton kubectl unplace argocd --connection shared-eks

# See which environment each namespace belongs to
planton kubectl get namespaces --connection shared-eks
```

`place` gives the same warning about components already deploying there, and asks before it moves a namespace placed elsewhere (`--yes` skips the question). A placement belongs to the cluster itself, not to one connection, so a second connection to the same cluster sees the same environments.

The Access view's **Who Can Do What** shows who can look, read logs, change, delete or open a shell in each environment, with **Grant Access** one click away.

### Deploys Stay in Their Own Environment's Namespaces

A namespace that belongs to one environment is closed to deploys from every other, whatever connection the deploy goes through. A deploy from `staging` into a namespace that belongs to `prod` is refused before anything runs. The run ends with one sentence naming the namespace, its environment, how it got there, and what to do:

> Nothing ran: the namespace payments belongs to prod, placed there by a person (placement knp_01kda3…), and a deploy from staging can't change it. Deploy this resource from prod, or move the namespace to staging in the cluster's Access view, then run the job again.

A namespace a stack created names that stack instead, and the way out is a namespace that your environment holds or that nobody does. A deploy may always go into a namespace that belongs to no environment. A `KubernetesManifest` is judged by every namespace its documents name.

The guard judges the namespace a component deploys into. It doesn't judge objects that belong to the whole cluster (custom resource definitions, cluster roles), or what a Helm chart or an operator creates by itself once it runs. Destroying what a stack already deployed is never refused, so nothing is stranded when a namespace moves.

## Give a Coding Agent Its Own Key

When you make a key for a coding agent, your own or a service account's, choose **A Coding Agent** under "Who will use this key?" (or pass `--for-agent`). The key can then do at most what its holder's roles allow, and in clusters never more than this: look and read logs, change things outside protected environments, and never delete (except a pod its owner brings back), open a shell or reveal a Secret's value.

Every other runtime Planton opens live holds the key to the same rule: it looks wherever its holder may, changes things only in an environment that isn't protected (in some runtimes not at all), and never opens a shell or a console, or uploads, deletes or restores anything. What that means in each runtime with a page here:

| Runtime | Wherever its holder may | Only in an environment that isn't protected | Left to a person |
|---|---|---|---|
| [Cloud Run](/docs/operations/cloud-run-operations#who-may-do-what) | Look, read logs | Execute a job | — |
| [Compute Engine](/docs/operations/compute-engine-operations#who-may-do-what) | Look, read the serial port and screenshot | — | Start, stop, suspend, resume or reset; open a shell |
| [Cloud Tasks](/docs/operations/cloud-tasks-operations#who-may-do-what) | Look, read a task's data (through the CLI) | — | Run, delete or purge tasks |
| [Amazon ECS](/docs/operations/ecs-operations#give-a-coding-agent-its-own-key) | Look, read logs | Start a new deployment, stop a task | Open a shell |
| [Amazon EC2](/docs/operations/ec2-operations#give-a-coding-agent-its-own-key) | Look, read the system log and screenshot | — | Stop, start or reboot; open a shell |
| [Amazon RDS](/docs/operations/rds-operations#give-a-coding-agent-its-own-key) | Look | Read SQL text and logs; reboot, fail over, take a snapshot | — |
| [Amazon S3](/docs/operations/s3-operations#who-may-do-what) | Look, read objects | — | Upload, make a folder, delete |
| [Amazon SES](/docs/operations/ses-operations#who-may-do-what) | Look | Check a recipient, read the suppression list, send a test email to the mailbox simulator (only where no environment sharing the account is protected) | Remove an address from the suppression list |
| [Amazon SNS](/docs/operations/sns-operations#who-may-do-what) | Look, read a subscription's whole address or an endpoint's reply | — | Publish to a topic, resend a confirmation |
| [Amazon EventBridge](/docs/operations/eventbridge-operations#who-may-do-what) | Look, test a pattern, read what a target is sent and a log line's payload | — | Send a test event |
| [Cloudflare R2](/docs/operations/r2-operations#coding-agents) | Look, read objects | — | Upload, make a folder, delete |
| [Cloudflare D1](/docs/operations/d1-operations#who-may-do-what) | Look | Read statements with their values, and rows | Restore, or undo a restore |
| [Cloudflare Workers KV](/docs/operations/kv-operations#coding-agents) | Look, read values | — | Change or delete keys |
| [Azure Container Apps](/docs/operations/container-apps-operations#who-may-do-what) | Look, read logs | Restart, activate or deactivate a revision; run or stop a job | Open a console |
| [Azure App Service](/docs/operations/web-apps-operations#coding-agents) | Look, read logs | Restart, stop, start or wake a web app | Open a console |
| [Azure virtual machines](/docs/operations/azure-vm-operations#give-a-coding-agent-its-own-key) | Look, read boot diagnostics | — | Start, restart or stop; open a shell |
| [Azure PostgreSQL](/docs/operations/azure-postgresql-operations#coding-agents) and [Azure MySQL](/docs/operations/azure-mysql-operations#coding-agents) | Look | Read SQL text and logs; restart, fail over, stop, start, back up, move maintenance | — |
| [Azure Cosmos DB](/docs/operations/azure-cosmos-db-operations#coding-agents) | Look | Read items (through the CLI) | Create, replace or delete items |
| [Azure Service Bus](/docs/operations/azure-service-bus-operations#coding-agents) | Look, peek at messages (through the CLI) | — | Send, resubmit or purge messages |

The same limits hold whenever a coding agent says it is acting, whatever key or sign-in it uses. The `planton` CLI says so by itself inside Claude Code, Cursor or Codex, or wherever `PLANTON_AGENT` names an agent, and Planton's MCP tools say so on every call. A key not made for an agent, used where no agent says so, acts with its holder's roles everywhere, clusters included. The Agent column of `planton api-key list` and `planton sa key list` shows which keys are an agent's.

## Who Did What: the Cluster Access Log

Every look, log read, change, delete and shell you or a coding agent do in a cluster through Planton is written down before it reaches the cluster, and finished when it ends. If Planton can't write it down, it doesn't do it. Refusals are written down too.

Open **Kubernetes**, then **Access Log**, or **Access Log** in a cluster's header to see that cluster's lines. Narrow it by cluster, person, act, environment and time; a narrowed view is a link you can send. Each line says who acted (and the coding agent, when Planton knows one acted for them), what they did to what, when it began and ended, and how it ended: **Done**, **Refused by Planton**, **Refused by the Cluster**, **Failed**, or **Ended: Access Removed**. Open a line to see where it happened, the identity the cluster saw, and the reason given. A shell's line has **Replay**.

<!-- SCREENSHOT: The Cluster Access Log
  Page: /{org}/kubernetes?view=access-log
  Action: Show a day of lines with one shell line open
  Focus: The filter bar, the lines grouped by day, and the open line's Replay
  Alt: The Cluster Access Log listing who looked, changed and opened shells in which cluster, with one shell's line open
-->

Organization Owners, Infrastructure Admins and Auditors read every line; everyone else reads their own, and the page says so. Planton's staff can't read the log, even with a role a second Planton engineer approved ([Security: Planton's Staff](/docs/security#plantons-staff)). A line never holds an object's content or a Secret's value.

A shell, a change and a delete also show in the organization's activity feed, to the same people who read every line: "ana opened a shell in api-7d9f", "ana changed Deployment api", with the environment beside it. The card opens the line in the Access Log.

From the command line:

```bash
# Every shell opened in the last day
planton kubectl access-log --act shell --since 24h

# One person's acts on one cluster
planton kubectl access-log --connection prod-eks --person kofi@acme.example

# One environment's acts since a date
planton kubectl access-log --env prod --since 2026-12-01
```

In the CLI's table, the **Line** column holds each line's id (`ace_…`), the one `replay` takes and the one a cluster's audit log names as `planton.dev/entry`. Through MCP, the tool is `list_kubernetes_access_entries`.

## Let the Cluster Check Every Act: Team Access

By default, everything Planton does in a cluster runs as the connection's own identity, and Planton alone decides what each person may do. With Team Access, the cluster checks which of the six acts each request is, and its audit log names who acted:

- Planton acts as one identity per act, through Kubernetes impersonation: `planton:look`, `planton:logs`, `planton:change`, `planton:delete`, `planton:shell` and `planton:reveal`, each holding only that act's rights, across the cluster. So the cluster refuses a delete sent as a look, but which namespaces a person may reach is still Planton's decision, by environment.
- The cluster's own audit log names the person (`planton.dev/person`), the agent (`planton.dev/agent`) and the access log's line (`planton.dev/entry`) beside each request, so one act is found by the same number in both records.

Team Access is one file of plain Kubernetes RBAC that Planton writes for your cluster. It holds no secret. It includes the binding that lets the connection's own identity, as your cluster sees it, act as these identities, so nothing else needs writing. Whoever applies it needs the right to change RBAC in the cluster with their own access, usually the cluster's owner, each time the file changes (below). Set it up from the console: open the cluster, click **Access**, then **Set Up Team Access**. It shows the file, the one `kubectl apply` line, and **Turn On**, which checks the cluster and says in the cluster's own words if anything is missing. Or from the command line:

```bash
planton kubectl team-access --connection prod-eks > team-access.yaml
kubectl apply -f team-access.yaml
planton kubectl team-access --connection prod-eks --turn-on
```

Turning it on checks that the connection may act as each identity and that each holds its rights, and names anything missing. The same check shows in the Access view, and `planton kubectl team-access --connection prod-eks` prints it to the terminal (the file itself goes to standard output, the check to standard error). Once it is on, Planton never acts as the connection's own identity for what people and agents do in that cluster (tables, logs, shells, changes): if the file is removed or narrowed, the cluster refuses, in its own words. Deploys are not part of Team Access; they still run as the connection's own identity. Turn it off with **Turn Off** in the Access view or `--turn-off`; Planton then acts as the connection again. Add `--secret-names` when printing the file to let Secrets tables show Secrets' names. Know what that grants: the extra identity `planton:secret-names` may list Secrets across the cluster, and a Kubernetes list returns their values too. Planton drops the values before anything leaves the runner, so no screen or command shows them, but the cluster has granted the read.

For the cluster to stop a mistake in Planton itself, give the connection's identity nothing but the right to act as these identities (Kubernetes impersonation). Deploys through that connection then fail, because they run as its own identity. Team Access belongs to one connection, and live operations through an infra component use that component's own connection. So deploying to such a cluster needs another connection, and opening those components' objects goes through that other connection, without Team Access unless you set it up there too. Each connection is its own row on the Clusters page, so the cluster is listed once per connection, each with its own Team Access; seeing the whole cluster takes the right to change the connection in use. Namespace placements belong to the cluster, so both rows share them. A connection that also deploys keeps its own role, and can still do anything that role allows; then Team Access guards against Planton's mistakes, not against Planton.

The file grants what the cluster holds when it is printed. Print it and apply it again when the cluster gains:

- a kind in an API group it didn't serve before, which is refused under Team Access until then;
- a Prometheus for [charts](#charts-from-your-own-prometheus). Team Access's check says "re-apply Team Access for charts" and names the Prometheus.

A new namespace needs nothing: each identity's rights already cover every namespace.

## Your Cluster's Cloud Side: EKS, GKE and AKS

A managed cluster has two halves: what runs inside it, and what its cloud keeps about it. For an Amazon EKS, Google GKE or Azure AKS cluster, the cluster's side list has a group named for the cloud, after the cluster's own Overview, and each part speaks that cloud's language:

| | Amazon EKS | Google GKE | Azure AKS |
|---|---|---|---|
| Nodes | **Node Groups**, Fargate profiles, Auto Mode | **Node Pools** | **Node Pools** |
| Add-ons | **Add-ons**, with health and the newest version offered | **Features** | **Add-ons** |
| Who gets in | **Access**: authentication mode and access entries | **Security**: identity settings and authorized networks | **Authentication and Authorization**: Entra, Azure RBAC, role assignments |
| Upgrades | Support dates, versions you can move to, EKS upgrade insights | Release channel, target versions, end of support, maintenance windows | Available upgrades, upgrade channels, maintenance windows |

Each part is read live from your cloud through the cluster's own cloud connection, the one Planton already signs in to the cluster with, from inside your network. Nothing is copied or stored.

```mermaid
flowchart LR
  P[You] --> PL[Planton]
  PL -->|secure connection| R[Runner in your network]
  R -->|the cluster's cloud connection| C[EKS, GKE or AKS API]
```

**Changes go through Planton.** Everything Planton built (a node group, an add-on, an access entry, the cluster itself) names the Planton component behind it, with **Change in Planton**: the change runs through its stack, with its plan and approvals, like every other. Anything Planton didn't build opens in your cloud's own console. The section itself never changes your cloud.

**Who sees what.** Anyone who may look in a cluster sees its node pools and their health, enough to know when pods wait for capacity. The rest (add-ons, who gets in, upgrades) shows to people who may see the whole cluster. Every read is a line in the cluster access log.

**What your cloud connection needs.** The reads are a connection use of their own, **Managed Clusters**, part of every "everything" grant. A connection made before it existed lists Managed Clusters in its Verify until you update the grant, and each part names the permission that is missing.

**How Planton knows which cluster it is.** An EKS connection names its cluster and region. A GKE or AKS connection may leave its cluster's project, location and name (or resource group) empty, and Planton finds them itself:

1. A connection a Planton cluster component made takes them from that component.
2. Otherwise Planton lists the clusters its cloud connection can see (the Google Cloud connection's project, or the Azure connection's subscription) and picks the one whose API server answers at the connection's address, public or private.

When exactly one matches, Planton writes its names on the connection. A name you gave is never replaced. When none or several match, the section says what it searched, and **Name the Cluster** opens the connection's page, where its Cluster section takes the names.

A node in the dashboard names its node group or pool, and a pool lists its nodes, so you move between the two halves in one click. Coding agents and scripts read the same parts:

```bash
planton kubectl cloud overview --connection prod-eks
planton kubectl cloud nodes --connection prod-eks
planton kubectl cloud upgrades --connection prod-eks
```

Through MCP, the tool is `get_kubernetes_cluster_cloud`.

## CLI Reference

Every `planton kubectl` command names where it works one of two ways:

| Flag | Description |
|------|-------------|
| `-r, --resource` | An infra component: `org/env/Kind/slug`, `Kind/slug`, or its id. Planton finds its cluster and namespace, the same place every Planton screen opens it at. With no object, `logs`, `describe`, `edit`, `scale`, `rollout` and `exec` act on the component's own workload. |
| `--connection` | The cluster behind a Kubernetes connection, by its slug |
| `-n, --namespace` | The namespace: required with `--connection` for anything that lives in one; with `-r`, another namespace of the same cluster |

Either way, what you may do in a namespace depends on the environment it belongs to. A namespace in no environment is open only to someone who may manage the whole cluster.

### Command Summary

| Command | Arguments | Description |
|---------|-----------|-------------|
| `kubectl overview` | | How a cluster is doing: pods, workloads, nodes and warnings |
| `kubectl get` | `<kind> [<name>]`, `all`, `namespaces` | List objects of a kind, or print one; `get all -o graph` draws a namespace |
| `kubectl describe` | `<kind> <name>` | An object, who manages it, and its last change |
| `kubectl logs` | `<pod>`, `<kind>/<name>`, or `-l <selector>` | Several pods' logs merged by time, with the crash line |
| `kubectl exec` | `<pod> [-- command]` | Open a shell, or run a command, in a container |
| `kubectl edit` | `<kind> <name>` | Edit an object in your editor |
| `kubectl scale` | `<kind> <name> --replicas <count>` | Set how many pods a Deployment, StatefulSet or ReplicaSet runs |
| `kubectl rollout restart` | `<kind> <name>` | Replace a workload's pods one at a time |
| `kubectl rollout resume` | `deployment <name>` | Roll a paused Deployment out again |
| `kubectl delete` | `<kind> <name>` | Delete an object |
| `kubectl place` | `<namespace> --env <env>` | Place a namespace in an environment |
| `kubectl unplace` | `<namespace>` | Take a namespace out of its environment |
| `kubectl access-log` | | Who did what in your clusters through Planton |
| `kubectl access-log replay` | `<entry>` | Play a shell session's recording |
| `kubectl team-access` | `--connection <slug>` | Print the Team Access file; turn Team Access on or off |
| `kubectl cloud` | `overview`, `nodes`, `add-ons`, `access`, `upgrades` | Read an EKS, GKE or AKS cluster's cloud side |

## Best Practices

### Name the Component When You Can

`-r` takes you where the component runs, and opens its own workload when you name no object. You don't need to know the cluster or the namespace, and you land where every Planton screen opens it.

### Make Lasting Changes in the Component

A scale or an edit takes effect at once, and the next deploy sets the object back to what Planton declares. For a change that lasts, change the service's configuration (for a service's workload) or the Infra Component, so its plan and approvals run.

### Place Every Namespace Planton Didn't Create

Until a namespace belongs to an environment, only people who manage the whole cluster reach it, and any environment may deploy into it. Placing it opens it to the right team and closes it to other environments' deploys.

### Give Coding Agents Their Own Keys

A key made for an agent is held, whatever its holder's roles, to what an agent may do in a cluster: look, read logs and change things outside protected environments. It never deletes (except a pod its owner brings back) or opens a shell.

## Related Documentation

- [Operations Overview](/docs/operations) — What Cloud Ops is and which clouds it reads
- [Resource Browser](/docs/operations/resource-browser) — Multi-cloud listing of provider resources in AWS, GCP, and Azure
- [ECS Operations](/docs/operations/ecs-operations) — The same for the Amazon ECS services Planton deployed
- [Runner](/docs/runner) — The secure execution agent that carries every operation into your network
- [Connections > Kubernetes Clusters](/docs/connections/kubernetes-clusters) — How Kubernetes cluster connections are made
- [Security](/docs/security) — Roles, audit trails, and what Planton's staff can reach
