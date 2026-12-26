---
title: "Self-Hosting"
description: "Run the entire Planton platform on your own Kubernetes cluster — two helm installs or two manifests through OpenTofu or Pulumi; batteries included, no external services, no configuration required"
icon: server
order: 70
tags:
  - Self-Hosting
  - Kubernetes
  - Helm
  - Operator
---

# Self-Hosting Planton

Planton runs entirely on your own Kubernetes cluster: the control plane, the web console, the identity server, the secrets manager, the databases, and an in-cluster runner — installed with two Helm commands (or one Planton CLI command), managed by a Kubernetes operator, reachable in minutes.

## Why self-host

Your infrastructure manifests, deployment history, secrets, and cloud credentials never leave your cluster. Self-hosting fits teams with data-residency requirements, air-gap-adjacent environments, or a platform team that wants Planton inside the same trust boundary as the infrastructure it manages.

## Install

Two commands install everything — the operator first, then the platform at the release you name:

```bash
helm install planton-operator oci://ghcr.io/plantonhq/charts/planton-operator \
  --namespace planton --create-namespace

helm install planton oci://ghcr.io/plantonhq/charts/planton \
  --namespace planton \
  --set platform.spec.version=<release>
```

The first chart installs the Planton operator together with the `PlantonPlatform` definition it serves. The second creates one `PlantonPlatform` resource, and the operator reconciles the whole stack from that single resource: PostgreSQL, the workflow engine, the control plane, the console, the identity server, the secrets manager (OpenBAO, initialized automatically, storing in the platform's own database so one backup carries records and secrets together), and the in-cluster runner. No license key, no admin account, no database, and no values file are required — the one value is the platform release, because the chart pins none of its own. The published releases are the [control-plane image's tags](https://github.com/orgs/plantonhq/packages/container/package/planton%2Fcontrol-plane); an operator runs releases from a floor upward and refuses an older one on the resource with the floor named. The Planton desktop's guided install does the same two steps for you — operator chart, then the platform declared directly — preselecting the release the desktop shipped with, and hands you the manifest and commands to keep.

Watch it converge (typically 7–11 minutes):

```bash
kubectl get plantonplatform -n planton -w
```

Every component reports its own plain-language status on the resource — a stuck component names the problem and the fix in `kubectl describe plantonplatform`.

## Install through infrastructure as code

The same two steps exist as catalog resources, so an agent or a pipeline installs Planton the way it installs everything else: two manifests, applied in order, through OpenTofu or Pulumi. The operator kind installs the operator chart (and the `PlantonPlatform` definition it owns); the platform kind declares one platform against it.

```yaml
# planton-operator.yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesPlantonOperator
metadata:
  name: planton-operator
  annotations:
    planton.dev/provisioner: tofu      # or pulumi
spec:
  namespace:
    value: planton-operator
  createNamespace: true
---
# planton.yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesPlantonPlatform
metadata:
  name: planton
  annotations:
    planton.dev/provisioner: tofu      # or pulumi
spec:
  namespace:
    value: planton
  createNamespace: true
  version: <release>
```

```bash
planton apply -f planton-operator.yaml
planton apply -f planton.yaml
```

The CLI downloads each kind's published module for its own release and runs the engine the annotation names; with `KUBECONFIG` pointing at the cluster, nothing else is configured for OpenTofu, and Pulumi additionally takes its state backend from the `pulumi.planton.dev/backend.url` annotation (with `pulumi.planton.dev/stack.fqdn` naming the stack) and its passphrase from `PULUMI_CONFIG_PASSPHRASE`. The operator and platform state these two applies write is yours to encrypt, as with the engines alone: `TF_ENCRYPTION` for OpenTofu, a real passphrase you keep for Pulumi. The operator kind's chart version and the platform kind's `version` are the two upgrade levers: change one and re-apply. The operator kind's two `crds` dials (`install`, `keep_on_uninstall`) govern whether the operator release installs the definitions and whether they survive its removal, both on by default. Field-by-field reference: the two kinds' pages in the open-source catalog, [KubernetesPlantonOperator](https://github.com/plantonhq/planton/tree/main/catalog/kubernetes/kubernetesplantonoperator) and [KubernetesPlantonPlatform](https://github.com/plantonhq/planton/tree/main/catalog/kubernetes/kubernetesplantonplatform), or the same kinds in the console's catalog-kinds store.

## First sign-in

The install's `NOTES` print the exact commands. In short:

```bash
kubectl -n planton port-forward svc/planton-gateway 8080:80
```

Open `http://localhost:8080`. The first person to open the console becomes the administrator: enter your email plus the cluster setup code (the `NOTES` print the `kubectl` command that reads it — holding cluster access IS the admin proof). The console then shows the administrator's password once, on screen: copy it before you leave the page, because nothing is emailed.

## Publish at your own URL

The built-in port-forward front door works on every cluster with zero configuration. Going public is a ladder of one field at a time on the `PlantonPlatform` resource:

```yaml
spec:
  ingress:
    enabled: true                      # auto-derives a working URL from your ingress controller
    hostname: planton.example.com      # or serve your own domain
    tls:
      issuer: {name: letsencrypt, kind: ClusterIssuer}   # cert-manager HTTPS
```

If you put your own proxy in front of Planton, let it pass WebSocket upgrades on every path under `/rpc/`: a shell in the console travels over one. The front doors Planton renders (the built-in gateway, the Ingress and the Gateway API route) already do. A proxy that drops the upgrade stops shells from opening while everything else works. A shell sends a message every 15 seconds, so a proxy that closes connections idle for less than that drops open shells, which then reconnect.

With `enabled: true` alone, the operator derives a magic-DNS hostname from your ingress controller's published address — a working URL with zero DNS setup, unique to the platform's name and namespace. The desktop app offers this whole journey as a guided experience: pick a cluster from your kubeconfig, preflight it, choose the front door, and watch the install converge — driving the exact same chart underneath.

## One GitHub App for the whole install

Out of the box, each team connects GitHub with an App of its own. To let every organization on the install connect in one click, register one GitHub App for the install and declare it on the `PlantonPlatform` resource. In the App's GitHub settings, set the Callback URL to `https://planton.example.com/oauth/callbacks/github-install` and the Webhook URL to `https://planton.example.com/webhooks/github`, then generate a private key and a client secret.

Create the App's Secret in the platform's namespace before you declare it:

```bash
kubectl -n planton create secret generic planton-github-app \
  --from-file=private-key.pem=./app.private-key.pem \
  --from-literal=webhook-secret="$GITHUB_WEBHOOK_SECRET" \
  --from-literal=client-secret="$GITHUB_CLIENT_SECRET"
```

```yaml
spec:
  github:
    hosts:
      - host: github.com
        app:
          clientId: Iv23liExampleClientId
          privateKeySecretRef: {name: planton-github-app, key: private-key.pem}
          webhookSecretRef:    {name: planton-github-app, key: webhook-secret}
          clientSecretRef:     {name: planton-github-app, key: client-secret}
```

Each key has its own job:

- The private key signs the App's tokens.
- The webhook secret proves that a push came from your App.
- The client secret lets a team link an installation. GitHub names the person linking only through the App's own sign-in, and that sign-in needs the client secret.

```mermaid
sequenceDiagram
    actor Person as Team member
    participant Console as Planton console
    participant GitHub
    Person->>Console: Link a GitHub installation
    Console->>GitHub: Sign in with the install's App
    GitHub->>Console: Return to the Callback URL
    Console->>Person: The installations they may link
    Person->>Console: Pick one, and it is linked
```

Without the client secret, connections that already exist keep working, but linking a new installation is refused, and the console's link step says why under "This Platform Can't Confirm GitHub Sign-Ins".

The operator checks the Secret and mounts its values as files, so a rotated key is live on the next token, with no restart. Where GitHub can't reach the install's address, set the host's `webhooks: unreachable`. Planton then checks GitHub for pushes, and linking still works, because the sign-in runs in the person's browser.

A GitHub Enterprise Server is one more host with its own App, and hosts are offered in the order you list them. Through the catalog kind, the keys are the same in snake_case (`client_secret_ref`).

## Runners outside the cluster

Every install runs one runner inside its own cluster, and that runner is enough when everything you deploy to is reachable from there. Turn on remote runners when some work has to run somewhere else: a laptop that can reach a private network, or a runner inside another cloud account or site.

A remote runner speaks native gRPC, which only a Gateway API front door carries. Attach the platform to a Gateway your cluster already runs (Istio, Envoy Gateway, Cilium, or a cloud Gateway) and turn the capability on:

```yaml
spec:
  ingress:
    enabled: true
    hostname: planton.example.com
    gatewayRef: {name: public, namespace: gateway-system}
  remoteRunners:
    enabled: true
```

**What this opens.** Nothing of the deploy queue, which never leaves the cluster. The control plane answers a remote runner's work calls on the queue's behalf. It checks the runner's own key on every call and admits it only to its own queues, the work dispatched to it, and the tasks it polled. Any other caller, and any other call, is refused with a sentence saying why.

**How a runner joins.** Create a runner token once (Organization Settings, then Runner Tokens, or `planton runner token create <token-name>`), then start the runner pointed at your front door:

```bash
helm install laptop-runner oci://ghcr.io/plantonhq/charts/planton-runner \
  --namespace planton-runner --create-namespace \
  --set enrollment.token=prt_... \
  --set enrollment.endpoint=planton.example.com:443
```

The runner enrolls itself and appears in your organization's Runners list the moment it joins. The token only admits runners; each runner gets its own identity, revocable on its own ([how enrollment works](/docs/runner/deployment)).

**A remote runner carries deploys only.** Live cloud operations (a connection's Verify, resource listing, and everything in a Kubernetes cluster: tables, logs, shells and changes) go only through the install's own runner, the one inside its cluster, named after the platform (`planton-runner` for a platform named `planton`; `planton runner list` shows it). A connection that names a remote runner, or an organization whose default is one, has its live operations refused, and nothing is sent to either runner:

> Runner 'laptop-runner' can't carry live cloud operations here: this installation reaches only its own runner, 'planton-runner', and has no secure tunnel to a runner in another network. Nothing was sent to either runner. Runner 'laptop-runner' still carries deploys. For live cloud operations, name 'planton-runner' on the connection, or make it the organization's default with 'planton runner set-default planton-runner'.

Follow the first fix only where the install's own runner can reach the cluster: name it on just the connections that need live operations, in the connection's `runner` (`spec.runner`) ([where your work runs](/docs/runner/planton-hosted-runners#where-your-work-runs)). That connection's deploys then run on the install's runner too. If only the remote runner can reach the cluster, don't name the install's runner on that connection: it would move deploys onto a runner that can't reach the cluster. Making it the organization's default also moves the deploys of every connection that names no runner onto it. Such a cluster is deploy-only through Planton: it is still listed under Kubernetes, and opening it answers with the refusal above.

**When a runner is refused.** With remote runners off, a runner that tries to join from outside is told:

> this instance advertises no endpoint a remote runner could poll for work, so it cannot admit one -- ask the instance operator to enable remote runners

With remote runners on but the platform served through an Ingress or the built-in port-forward gateway, the capability stays closed, and the platform's ingress status says why:

> Remote runners are not served through this front door: a runner speaks native gRPC, which only a Gateway API front door carries. Attach the platform to a Gateway (ingress.gatewayRef) to open it, or leave remoteRunners off.

## Several Plantons, one cluster

Platforms are namespaced, and one operator serves the whole cluster — it watches every namespace. Teams can run separate Planton platforms side by side (staging and production, or one per team), each fully confined to its own namespace:

```bash
# The operator is already on the cluster; every platform is one more release.
helm install planton oci://ghcr.io/plantonhq/charts/planton \
  --namespace planton-team-b --create-namespace
```

Never install two operators (the operator itself refuses to start beside another and says so), and give each platform its own namespace. Two cluster-level facts are shared by design: build events (the CI event stream Tekton delivers) can feed only one platform per cluster, and all platforms ride the one installed operator version — each platform still pins its own `spec.version`.

## Pull from Google Artifact Registry

Every Planton release is published to ghcr.io and copied, byte for byte, to Google Artifact Registry in `asia-south1`, at the same path after the host. Both are public and need no credentials.

| On ghcr.io | On Google Artifact Registry |
|---|---|
| `ghcr.io/plantonhq/planton/<image>` | `us-central1-docker.pkg.dev/plantonhq/planton/<image>` |
| `oci://ghcr.io/plantonhq/charts/<chart>` | `oci://us-central1-docker.pkg.dev/plantonhq/charts/<chart>` |

Use it when your cluster's route to ghcr.io is slow, or when you'd rather pull from Google. Clusters on Google Cloud in particular pull from it in seconds. One value on the platform, `spec.imageRegistry`, moves the control plane, the console, and the runner together:

```bash
helm install planton-operator oci://us-central1-docker.pkg.dev/plantonhq/charts/planton-operator \
  --namespace planton --create-namespace \
  --set image.repository=us-central1-docker.pkg.dev/plantonhq/planton/operator

helm install planton oci://us-central1-docker.pkg.dev/plantonhq/charts/planton \
  --namespace planton \
  --set platform.spec.version=<release> \
  --set platform.spec.imageRegistry=us-central1-docker.pkg.dev/plantonhq/planton
```

The operator pulls each Planton image from `<imageRegistry>/<image>`. A component's own `image.repository`, when set, still wins. The same value points at a mirror of your own: copy the images keeping the path after the host, and set `spec.imageRegistry` to your root. The setting needs operator 0.22.0 or newer. The catalog kinds carry the same choice: `image_registry` on `KubernetesPlantonPlatform`, and `chart_repository` on `KubernetesPlantonOperator` and `KubernetesPlantonRunner`.

To confirm the two registries hold the same image, compare digests:

```bash
crane digest ghcr.io/plantonhq/planton/control-plane:v0.0.75
crane digest us-central1-docker.pkg.dev/plantonhq/planton/control-plane:v0.0.75
```

The components the operator bundles (PostgreSQL, Temporal, OpenFGA, OpenBao, Valkey) still pull from their own registries.

## Watch it

The control plane and the runner always serve Prometheus metrics on their Services' port named `metrics`, inside the cluster, and every log line is JSON carrying its trace's id. One setting, `spec.observability.otlpHttpEndpoint`, sends every request's trace to your collector. See [Watch Your Planton](/docs/self-hosting/observability).

Every member of an organization on the install can see it without cluster access. Settings → Installation in the console, and `planton instance describe` in a terminal, show the release and every version behind it, each component's live state, what the install is set up with, and the `PlantonPlatform` declaration as applied, with the license key reading `<hidden>`. The page is read-only: it names the tool that keeps the declaration (Helm, OpenTofu, Pulumi or kubectl) and how to change it there. For this the operator lets the control plane read its own `PlantonPlatform`, and nothing else.

## Upgrades and uninstall

Config changes are edits to the `PlantonPlatform` resource; the operator reconciles them. The platform version is `spec.version` on that resource — `helm upgrade planton --set platform.spec.version=<version>` rolls the platform with its data intact. The install's runner rolls one pod at a time: the old runner takes no new work and finishes the infrastructure operations it is running, up to an hour, before the new one starts, so an upgrade during a long apply waits for that apply. The operator upgrades through its own chart, and that chart carries the `PlantonPlatform` definition with it, so the schema always matches the operator that reads it. An operator runs platform releases from a floor upward: declare a version older than the oldest it supports and the resource goes to phase `Error` with the reason in its `MESSAGE` column, nothing is created, and a platform already running is left as it is — move the version, or install an operator release built for it.

`helm uninstall` removes the platform's workloads; data volumes deliberately survive. To remove everything including data, delete the namespace. The cluster-scoped badge-verification grant (`<namespace>-<name>-control-plane-token-reviewer`) is the one manual cleanup step of a full teardown.

## Requirements

- Kubernetes 1.24+, amd64 nodes (arm64 works only under emulation, e.g. local Docker Desktop)
- A default StorageClass whose storage driver is actually installed (or pin one via `spec.storage.storageClassName`)
- Memory: the platform's own workloads request about 4 GiB at their defaults (about 6 GiB with the optional graph database), and the control plane bursts toward its 6 GiB limit under parallel deploys, so 8 GiB allocatable is comfortable (10 GiB with the graph database). Smaller evaluation clusters work with smaller sizes set per component
- Every component runs a size the operator measured. To change one, set that component's `resources` (e.g. `spec.controlPlane.resources.limits.memory: 8Gi`): each quantity you set replaces only its own default, and `status.components.<name>.sizing` shows what each workload runs with. A size no workload can run with (a request above its limit) is refused before anything changes, naming the field
- Linking through the install's GitHub App needs operator chart 0.30.0 or newer, whose definition knows `clientSecretRef`, and platform release v0.0.165 or newer. With an older operator, the Helm install drops the field with a warning and linking stays refused, and the catalog kind refuses the declaration outright. Upgrade the operator first
