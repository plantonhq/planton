---
title: Reading a Self-Hosted Platform — What the Operator Tells You Before You Touch Anything
description: How to read a self-hosted Planton (a PlantonPlatform reconciled by the Planton operator) from its own status, what each column and condition means, the three shapes a component reports, and the one law of changing it. Read when a person's Planton is self-hosted (deployment kind self_hosted, a PlantonPlatform in their cluster), when they ask why their platform is not Ready, what a status sentence means, or before proposing any change to the install.
---

# Reading a Self-Hosted Platform

Read this when the Planton you are helping with runs on the person's own cluster. You will know because `planton instance show` reads `deployment_kind: self_hosted`, or because they say "our Planton", "the operator", or "the platform resource". Installing it is documented for people at `site/public/docs/self-hosting/index.md` in the open-source repository (two Helm charts: `planton-operator` first, then `planton` declaring the platform; or the catalog kinds `KubernetesPlantonOperator` and `KubernetesPlantonPlatform` through the infrastructure craft this skill already has). This file is the agent's half: how to read what is there.

## The doctrine in one sentence

A self-hosted Planton is one declaration -- a `PlantonPlatform` resource -- that the operator converges everything from, so every fact about the install is on that resource, and every change to the install is an edit to that declaration, never to the objects the operator renders from it.

## Read the platform first, every time

```bash
kubectl get plantonplatform -A
kubectl -n <namespace> get plantonplatform <name> -o yaml
```

The columns are the platform's own words:

- **`PHASE`** -- `Pending`, `Deploying`, `Ready`, or `Error`. `Ready` means every component's rollout has finished on the current template; a version change never reads `Ready` while the previous release still serves.
- **`MESSAGE`** -- the `Ready` condition's message. It speaks for the worst-off component in that component's own words, prefixed by the component's key (`controlPlane: Waiting for dependency: openfga`). Relay it; it already names the object and the cause.
- **`VERSION`**, **`URL`**, **`REACHABILITY`** -- the release the platform runs, the public origin it serves at, and whether the operator concluded the public internet reaches that front door (`public` | `private`; `auto` while it decides). The URL is the identity issuer's origin too, which is why a front door is never changed casually (`self-hosted.front-doors-and-the-cli.md`).
- **`LICENSE`**, **`EMAIL`**, **`GITHUB`**, **`BACKUP`** -- configuration echoes, never delivery verdicts. `LICENSE` says how a key is delivered (`Community`, `InlineKey`, `SecretRef`), not whether it verified -- the live license state is the control plane's own entitlements, read by the console's License page. `EMAIL` says which provider arm is declared (`NotConfigured` | `SMTP` | `Resend`), not whether mail arrives. `GITHUB` lists the declared hosts, with `(App)` where an install-wide App is registered. `BACKUP` reads the archive's own state (`NotConfigured`, `Deploying`, `Unavailable`, `Healthy`, `Failing`).
- **`VersionSupported`** (a condition) -- whether `spec.version` names a release this operator runs. The operator runs releases from a floor upward; its first log line (`Platform version floor`) names the floor. A version below it is refused before anything is created, in words: *"spec.version vX is older than the oldest platform release this operator runs (vY); the settings and images this operator expects belong to vY and newer. Nothing running was changed. Set spec.version to vY or newer …"*. A platform already running is left exactly as it was.
- **`ResourcesValid`** (a condition) -- whether every declared size can run. A request above its limit (the half left unset counts as the operator's default), Neo4j under its chart's floor, or Valkey's dataset ceiling at or above its memory limit is refused whole before any component changes, in a sentence naming the field and the fix: *"spec.controlPlane.resources.limits.memory 512Mi is below 1Gi, the request the operator uses by default; set requests.memory too, or raise the limit"*. The running platform is left as it was.

`spec.version` is a contract: it names the release whose settings and images the operator expects. To run a custom build, keep `spec.version` at a release and set `image.tag` on the component -- the version names the contract, the tag names the bytes.

## The three shapes a component reports

Every component under `status.components` carries a phase, a one-word `reason`, the `object` the reason is about, a sentence, when the condition began, and `sizing`: the CPU and memory each of its workloads runs with and the spec path that sets them. Read them as three shapes:

1. **Ready** -- the rollout finished; the sentence is what the component offers (the identity component's says where the first admin's credentials are, or that a restored realm keeps its existing users).
2. **Not ready, explained** -- `Pending` or `Deploying` with a reason such as `WaitingForDependency`, a pull failure, a missing Secret key, a crash loop, an unprovisionable volume claim, or the calm "running, not yet answering its health check". The operator read the pods, the claims, the workload conditions, and the namespace Events and classified them in order of certainty; you do not need to repeat that read to explain it.
3. **Refused** -- the declaration cannot be honored as written (a seal whose Secret lacks its key, a contradictory `spec.email` block, a missing referenced Secret). Nothing deploys until the named field changes. This is never an outage; it is a sentence to relay with the field it names.

Failure reasons become a Warning Event on the platform when a component enters them, once, and a Normal Event when it recovers -- `kubectl -n <ns> get events --field-selector involvedObject.kind=PlantonPlatform` is the timeline when the person asks "when did this start".

## What it reports beyond its status

The platform's status says whether each component runs. How well it serves is
in its own telemetry, which every operator-run platform publishes:

- **Metrics** on the control plane's and the runner's Services' port named
  `metrics` (9464): `planton_api_requests_total` by outcome (`ok`,
  `caller_error`, `server_fault`; only the last is the platform failing),
  `planton_deployment_start_latency_seconds`, and
  `planton_runner_job_attempts_total`. Read them from the person's
  Prometheus when they have one, or for a one-off read with
  `kubectl -n <ns> port-forward svc/<name>-control-plane 9464` and
  `curl -s localhost:9464/actuator/prometheus` (the runner's is
  `svc/<name>-runner` at `/metrics`). Both are read-only.
- **Traces**, only when `spec.observability.otlpHttpEndpoint` names a trace
  store: every request is a trace there, and each control-plane log line
  carries its `trace_id`. When the person asks why one call failed, find its
  log line, take its `trace_id`, and open the trace: the failed step and its
  error code are on it.
- **Logs** are one JSON object per line: `kubectl -n <ns> logs
  deploy/<name>-control-plane | jq 'select(.level=="ERROR")'`.

## What the console already shows

Settings pages on the self-hosted console render the same facts as sentences: License (the entitlements and seats), Email (the declaration or the two setup hints when nothing is declared), Directory (the identity manifest's verdicts and the live checks, `self-hosted.identity-connecting.md`). When the person is looking at the console, read the page they are on before reading the cluster; the words match.

Settings → Installation is this file's first section in the console, for everyone in the organization, cluster access or not: the release declared and running, the operator and the oldest one the release needs, the open-source catalog and IaC modules releases, the Kubernetes version, every component in its tier with its phase, reason and sentence (verbatim from `status.components`), what the installation is set up with, and the declaration as applied, with `spec.license.key` reading `<hidden>`. From a terminal, `planton instance describe` prints the same answer, `--declaration` prints only the declaration's YAML (to diff against the person's Git tree), and `-o yaml` gives the whole answer to read programmatically; it asks through the organization in the current context, or `--org`. Reach for it when the person has no kubectl to this cluster, or is a member rather than the installer. The page and the command read; neither changes the install. A copy of the declaration taken from them is read-only: its license key is `<hidden>`, which the cluster refuses as a key, so applying it means putting the key back or moving it to `secretKeyRef` first.

## Features in early release

A self-hosted Planton has no flag source, by design, so a feature Planton still ships in early release stays off there. The control plane decides per organization which early-release features an organization sees, and fails closed: with no source, the answer is "none" for every organization. The console shows no trace of such a feature, and the server refuses every way it acts, in one sentence that names the feature.

- **Nothing is misconfigured, and nothing is to be changed.** The instance health page's **Feature Flags** row (also `planton instance check`) reads "this deployment has no flag source (planton.feature-flags.endpoint is unset), so every unreleased feature stays off". That is the healthy reading for a self-hosted install, never a finding.
- **Never point the control plane at a flag server** to "turn a feature on". The early-release state is Planton's to end. The feature reaches a self-hosted install with the release that makes it generally available, and an upgrade (`self-hosted.upgrading.md`) brings it.
- **When an admin asks where an early-release feature is,** say exactly that: it is in early release on Planton's hosted product, and it arrives on their install with the release that makes it generally available. Never promise a date.

Flags for the person's OWN services are a different thing, built from the catalog: `cloud.kubernetes-feature-flags.md`.

## Changing the install

Every change is an edit to the declaration -- `spec.version`, `spec.ingress`, `spec.email`, `spec.database.postgresql.backup`, `spec.vault`, `spec.github`, a component's `resources`, the `PlantonIdentityProvider` beside it -- applied with `kubectl apply` (or through the `planton` Helm chart's values, or the catalog kind, whichever installed it). The operator reconciles within a pass (about thirty seconds) and reports each component again. An apply is a mutation under the protocol in `cloud.exploration.md`: the exact command and its blast radius in one sentence, one clear yes, then the report of what happened.

**A component that is OOM-killed** reports `OutOfMemory` with the field to raise (`spec.controlPlane.resources.limits.memory`, `spec.temporal.history.resources.limits.memory`). It reports it while `Ready` too: a component serving again after the kill keeps `OutOfMemory`, with when it happened and "is serving again", until a new pod replaces the one that was killed. Read that as the warning before an outage, not as healthy. Propose raising exactly that quantity. Every quantity left out keeps the operator's measured default, so never restate the others. The control plane's heap is 60% of its memory limit, so the raise reaches the heap. A resize rolls that component's pods: say so, and for a single-instance database say that the platform is unavailable for about a minute. After the roll, `status.components.<name>.sizing` confirms the size in effect; a size missing there means the installed operator's definition predates the field (chart 0.23.0 and newer carry it).

Before a change, the reading above is the ground: never propose an edit to a platform you have not read, and never guess a reason the status already names.

## What never to do

- **Never scale, edit, or delete an operator-rendered object** -- a Deployment, Service, ConfigMap, or Secret the operator owns. The operator restores it within a pass (a console scaled to zero came back in thirty seconds, observed live); the change you meant belongs on the declaration.
- **Never change realm state in the identity server's admin console** for anything the operator owns (clients, mappers, the federation component, the directory group mirror, the browser flow's redirector). It converges them back; state an admin created outside that owned set is left alone, which is why the distinction matters.
- **Never touch a Secret the operator wrote** (the bootstrap admin, the vault's init Secret, the setup code) except to read it when a journey needs the value.
- **Never trust a green pod over a red status.** A running pod that the platform reports not ready is not ready; the status knows about rollouts, health checks, and dependencies the pod list does not show.
