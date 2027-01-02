# Working in a Kubernetes Cluster Through Planton

A person asks how a cluster is doing, why a pod crashes, what a namespace runs, to scale or restart something, or who did what in production. Planton answers all of it without a kubeconfig: through `planton kubectl` on the CLI arm, through the platform's Kubernetes tools on the platform-tools arm. Each read and act is judged where it happens and written to the organization's cluster access log before it reaches the cluster. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every act here obeys.

## Name where, once

Every `planton kubectl` command names its place one of two ways:

- `-r` names an infra component (`acme/prod/KubernetesDeployment/checkout`, `KubernetesDeployment/checkout`, or its id). The short `Kind/slug` takes the environment the component lives in; when that slug lives in several, the CLI asks which (or, without a terminal, stops and names them), so in a script write the whole `org/env/Kind/slug`. `planton kubectl` has no `--env`. Planton finds the cluster and namespace, the same place every Planton screen opens it at. With no object, `logs`, `describe`, `edit`, `scale`, `rollout` and `exec` act on the component's own workload. `-n` names another namespace of the same cluster.
- `--connection <slug>` names the cluster behind a Kubernetes connection; add `-n` for anything that lives in a namespace. `find_kubernetes_clusters` (or the console's Kubernetes page) lists the clusters the person may open.

Prefer `-r` when the person names a service or component. On the platform-tools arm, `locate_kubernetes_component` turns a component into its cluster and namespace.

Either way, what anyone may do in a namespace depends on the environment that namespace belongs to. An act is one kind of thing done in a cluster, each its own permission: look, logs, change, delete, shell. Anyone who holds an act in an environment may use `--connection`: they reach that environment's namespaces of the cluster. The whole cluster (every namespace, those in no environment included, and node usage) takes the act across the organization plus the right to change the connection. A namespace a Planton stack created belongs to that stack's environment. Any other belongs to an environment only once a person placed it there (`planton kubectl place`). A namespace in no environment is open only to someone who may manage the whole cluster, so a refusal there means "place it", not "grant a bigger role".

## Start with the Overview

For "is it healthy?" or "where do I look?", read the Overview first, then drill into what it names:

```bash
planton kubectl overview --connection prod-eks
planton kubectl overview --connection prod-eks -n payments
planton kubectl overview -r KubernetesDeployment/checkout -o json
```

The tool is `get_kubernetes_cluster_overview` (`org`, `connection`, optional `namespace`). It answers pod counts by health, Deployments, StatefulSets and DaemonSets ready and not, the failing pods (the ones restarting most first) and the pending ones, the last hour's Warning events, and, only for someone who sees the whole cluster, each node's readiness and use. Each list is capped and says how many more there are. It is cut to what the caller may see: a namespace viewer gets their namespaces and no node usage. Then read what it names with `logs`, `describe` or `get_kubernetes_object`.

## Read objects, logs and how things connect

```bash
planton kubectl get pods -A -o wide --connection prod-eks
planton kubectl get deploy checkout -n payments --connection prod-eks -o yaml
planton kubectl describe deployment checkout -n payments --connection prod-eks
planton kubectl get namespaces --connection prod-eks
planton kubectl get pods -n payments --connection prod-eks -w
planton kubectl get all -o graph -n payments --connection prod-eks
planton kubectl get all -o dot -n payments --connection prod-eks
```

- `get` lists any kind the cluster serves, custom resources included (`list_kubernetes_objects`, `get_kubernetes_object`); `-w` keeps the table open and prints each change. `get namespaces` names the environment each belongs to (`list_kubernetes_namespace_placements`).
- `describe` says what manages an object (a Planton service, a stack, or another tool such as Helm) and its last change. A pod's origin is checked against its namespace, cluster and environment; copied labels name nothing.
- `get all -o graph` draws one namespace's objects and which owns, selects or mounts which, through Graphviz, into a page that opens in the browser. `-o dot` prints the graph as DOT text; use it when there is no browser or no Graphviz.
- `logs` (`read_kubernetes_logs`) reads one pod, every pod a workload or Service picks, or every pod a `-l` selector matches, merged by time. A crashed container shows the end of the run that ended, then `── <pod> ended: OOMKilled, exit 137`, then its next run. `--grep` runs next to the cluster, so a long `--since` sends back only what matched. Reading logs is its own permission, separate from looking. Every line is masked on Planton's runner before it reaches anyone, the search included: by the names of the variables the container takes from a Secret one by one (a Secret loaded whole with `envFrom` names none, so its values are masked only by shape), and by secrets' shapes (a `pak_` key, a private key, a bearer token, a password in a URL, a `…_PASSWORD=` assignment). Each masked value reads `[redacted]`. A secret with an innocent name and no known shape, printed alone, can't be recognised; relay lines as they come and never guess what was masked.
- A Secret shows its key names and `<hidden>`, never values.

## Charts come from the cluster's own Prometheus

The console's Overview and object panels chart CPU, memory, network and restarts from a Prometheus running in the cluster, found by a Service labelled `operated-prometheus=true` or `app.kubernetes.io/name=prometheus`, and read through the Kubernetes API. Planton keeps no metrics. When a person asks why charts are empty:

- "No Prometheus Found": install one that carries those labels (`helm install kube-prometheus-stack kube-prometheus-stack --repo https://prometheus-community.github.io/helm-charts --namespace monitoring --create-namespace`); the charts fill in within a minute. `cloud.kubernetes-observability.md` is the craft for monitoring done properly.
- "Apply Team Access Again to Show Charts": the cluster uses Team Access, and its file was applied before this Prometheus existed. Print the file again (`planton kubectl team-access --connection <slug> > team-access.yaml`, a file written only on the person's ask) and have it applied (`kubectl apply -f team-access.yaml`) by someone who may change RBAC in that cluster with their own cluster access: usually the cluster's owner, once. Everyone else still needs no kubeconfig. The charts fill in within a minute of applying it.
- "Prometheus Refused This Connection": without Team Access, the connection's own identity reads Prometheus and may not; it needs `get` on `services/proxy` for the Prometheus Service, in that Service's namespace.

## Changing what runs

Use Planton's verbs, never a raw `kubectl` write, so every change is judged where it happens and recorded. Every one of these changes the cluster: say what it will do and get the person's yes first (`cloud.exploration.md`).

```bash
planton kubectl scale deployment checkout --replicas 4 -r acme/staging/KubernetesDeployment/checkout
planton kubectl rollout restart deployment checkout -r KubernetesDeployment/checkout
planton kubectl rollout resume deployment checkout -r KubernetesDeployment/checkout
planton kubectl delete pod checkout-7d9f6c5b8-x2k4p -r KubernetesDeployment/checkout
planton kubectl edit deployment checkout -r KubernetesDeployment/checkout
```

Through MCP: `scale_kubernetes_workload`, `restart_kubernetes_workload`, `resume_kubernetes_workload`, `update_kubernetes_object`, `delete_kubernetes_object`.

Of these, only `delete` asks for a yes itself (pass `--yes` once the person said yes, or without a terminal); scale, restart, resume and edit act at once, so your own ask before running them is the only stop.

- **What you may do depends on the namespace's environment.** A key made for an agent may change things outside protected environments. It never deletes, except a pod its owner recreates, and never opens a shell. In a protected environment, ask the person to act themselves, signed in as themselves. Do not look for another way in.
- **Prefer a restart to deleting pods one by one.** `rollout restart` replaces pods one at a time, as a rollout does. Deleting a pod only restarts it when an owner brings it back.
- **A paused Deployment refuses a restart.** Someone paused it (`kubectl rollout pause`) to hold a rollout back, often while bisecting an image. Resume it only when the person asks: resuming rolls its pod template out at once.
- **A scale or edit is temporary** when Planton owns the object (`describe`, or the console's Planton tab). The next deploy sets it back, and a HorizontalPodAutoscaler or Argo CD may set it back sooner. For a lasting change, change it where Planton declares it, so its plan and approvals run: a service's workload in the service's configuration (`references/service.configuring-deployments.md`), anything else in its infra component (`planton get <id>`, then apply it).
- **"changed since it was read" means nothing was saved.** Read the object again, then edit that.
- **"This cluster's runner is older than Scale"** means the runner needs an upgrade, never a workaround.

## Shells are the person's

An agent never opens a shell. When a person wants one, give them the command: `planton kubectl exec -it <pod> -c <container> -r <component> -- sh`. A protected environment asks why (`--reason`). Every session is recorded (what the terminal showed, never keystrokes), and Organization Owners can replay one with `planton kubectl access-log replay <entry>`.

## Namespaces belong to environments, and deploys obey them

- **A deploy into another environment's namespace is refused before anything runs,** whatever connection it goes through. The run ends with "Nothing ran: the namespace payments belongs to production, …, and a deploy from staging can't change it." followed by what to do: deploy from the environment that holds it, give the resource a namespace its own environment holds or nobody does, or move the namespace (only when it was placed by a person, in the cluster's Access view). Relay that sentence; never work around it by renaming or by deploying through another connection. Destroying what a stack already deployed is never refused.
- **The guard judges the namespace a component deploys into**, and every namespace a `KubernetesManifest`'s documents name. It doesn't judge objects that belong to the whole cluster, or what a Helm chart or operator creates by itself.
- **Placing is the person's.** `planton kubectl place <namespace> --env <env> --connection <slug>` takes the right to change every connection that reaches the cluster and to manage access in the environment; a coding agent can't place a namespace. Before placing or moving, it says how many infra components of other environments already deploy there, and their next deploy will be refused. Say that to the person before they confirm.

## Who did what

```bash
planton kubectl access-log --act shell --since 24h
planton kubectl access-log --connection prod-eks --person kofi@acme.example
planton kubectl access-log --env production --since 2026-12-01
```

The tool is `list_kubernetes_access_entries`. Each line says who acted and with which agent, the act (look, logs, change, delete, shell, replay), where, when, how it ended, and the identity the cluster saw. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own, and the answer says so. Only Organization Owners replay a shell; others who read the line see it without the recording. A line's id (`ace_…`, older ones `kae_…`) is what `replay` takes and what a cluster's audit log names as `planton.dev/entry`. The console has the same log under Kubernetes, Access Log. Planton's staff never reach it. A line never holds an object's content or a Secret's value.

## Team Access: the cluster checks every act

Without Team Access, Planton acts in a cluster as the connection's own identity and decides alone what each person may do. With it, Planton acts as one identity per act (`planton:look`, `planton:logs`, `planton:change`, `planton:delete`, `planton:shell`, `planton:reveal`), and the cluster's own audit log names the person, the agent and the access log's line (`planton.dev/person`, `planton.dev/agent`, `planton.dev/entry`). It is one file of plain RBAC with no secret:

```bash
planton kubectl team-access --connection prod-eks > team-access.yaml
kubectl apply -f team-access.yaml
planton kubectl team-access --connection prod-eks --turn-on
```

Turning it on takes the right to change the connection, and checks the cluster first. The file grants what the cluster holds when printed: a new API group, or a Prometheus that arrived later, needs it printed and applied again; the check names which.

## A managed cluster's cloud side

For the cluster itself rather than what runs in it (why pods wait for nodes, add-on health, who can reach the cluster through the cloud, upgrades), read `planton kubectl cloud overview|nodes|add-ons|access|upgrades --connection <slug>` or `get_kubernetes_cluster_cloud`, as `cloud.exploration.md` teaches. A GKE or AKS connection that doesn't name its cluster is found by Planton: from the component that built it, else by the cluster whose API server answers at the connection's address among those its Google Cloud project or Azure subscription holds. When none or several match, the answer says what was searched and asks to "Name the Cluster" on the connection's page. Tell the person exactly that; trying again changes nothing until someone names it.

## A self-hosted install with a second runner

On a self-hosted install (or the local instance Planton Desktop runs), live operations (Verify, listings, and everything in a cluster) go only through the install's own runner, because the install has no secure tunnel to a runner in another network. "Runner 'X' can't carry live cloud operations here: this installation reaches only its own runner, 'Y'" means the connection, or the organization's default, names another runner; that runner still carries deploys. The sentence names the install's runner (`Y`; `planton runner list` shows it too). Prefer naming it on just the connection that needs live operations: its `spec.runner` set to that slug, applied the way the connection was made (`references/infra.connecting-clouds.md`); that connection's deploys then run on it too. `planton runner set-default Y` also moves the deploys of every connection that names no runner onto it: say so before the person chooses it. A cluster only a remote runner can reach can be deployed to but not opened live.

## When the person is wary

- **"Will your agent change things in production?"** Not on its own. An agent key looks and reads logs; it changes things only outside protected environments, never deletes (except a pod its owner recreates), never opens a shell. And you change nothing without the person's yes.
- **"Does everyone need a kubeconfig now?"** No. The cluster is reached through the Kubernetes connection the organization made, by the runner that connection names; people and agents never get a kubeconfig from Planton, and every act passes Planton's checks and its record.
- **"Can we see what an agent did?"** Every act, and every refusal, is a line in the cluster access log naming the person and the agent. With Team Access, the cluster's own audit log carries the same line number.
- **"Can Planton's staff look inside our cluster?"** No. Staff access is closed to what runs in the clusters and to the access log, whatever role a staff member asks for.
