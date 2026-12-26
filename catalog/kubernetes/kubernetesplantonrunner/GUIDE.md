# KubernetesPlantonRunner Guide

The judgment this guide carries: the module wraps Planton's
`planton-runner` chart instead of re-modeling its resources -- the chart
is the one source of truth for the enrollment mechanics; the runner
token only gates JOINING and is only read at join; and the runner is
the last thing you tear down.

## Why a chart wrap, not raw resources

The enrollment mechanics are load-bearing and easy to get subtly wrong:
replicas pinned to 1 with a Recreate strategy (one pod at a time: the
old pod finishes its running infra jobs on its own identity, within the
chart's stop grace, before the new one starts and re-joins), the ephemeral identity
volume the runner persists its minted identity into (container restarts
reuse it; pod recreation re-joins with the token), and the health
endpoints. Planton's chart already encodes all of it, so the module
installs the chart as a real Helm release -- a runner deployed through
this kind is byte-identical to a hand-installed one -- and confines
itself to the satellites: the optional namespace and the `<name>-token`
Secret. The corollary is the version floor: charts below 0.4.0 silently
ignore the enrollment values (the runner would deploy with no way to
join, and nothing downstream would name the cause), so both engines
refuse them with an explicit error instead.

One resource is ONE runner -- its own enrollment, its own release.
Scaling execution capacity means more resources of this kind, never
more replicas of this one; each renders as its own node on the
architecture diagram, which is exactly how the fleet should read.

## The escape hatch never carries the token

`helmValues` merges over the rendered values with Helm `-f` semantics
(maps deep-merge with your overrides winning, lists replace) -- use it
for chart knobs the spec does not model (nodeSelector, tolerations,
extra env). The one deliberate exception to its last-word contract: the
enrollment block is re-pinned AFTER the merge. Rendered values land in
Helm's release Secret, readable by anyone with release-history read
access, so the chart only ever receives the token Secret's NAME (its
existingSecret form) -- an override that moved the token inline would
break that discipline, and the module does not allow it.

## Rotating the token

The token is only read at join. Applying a new token value updates the
`<name>-token` Secret; running pods keep serving on their minted
identity, and the next pod recreation joins with the new value.
Revoking the old token never touches runners it already admitted --
identities are revoked individually, not through the token.

## The build worker needs Tekton first

`build.enabled: true` registers the runner as a build worker executing
container-image build pipelines through Tekton on this cluster. Tekton
Pipelines must already be installed -- this module does not install it,
and `build.tektonNamespace` only picks where the pipelines run
(defaulting to the runner's own namespace).

## Keep builds on their own nodes

A build is the heaviest thing most clusters run, and a burst of them can starve everything else on the nodes they share. On any cluster that also runs workloads you care about, give builds a node pool of their own -- tainted so nothing else lands there, scaling from zero -- and point `build.scheduling` at it:

```yaml
build:
  enabled: true
  scheduling:
    nodeSelector:
      planton.dev/workload: build
    tolerations:
      - key: planton.dev/workload
        operator: Equal
        value: build
        effect: NoSchedule
```

The runner puts both on every PipelineRun's pod template, so every task pod, and the helper pod Tekton uses to keep a run's pods together, lands only on that pool. Each image build step also declares what it uses, so the pool adds nodes as builds arrive and queues builds beyond its ceiling. Leave `build.scheduling` unset on a single-node cluster, where there is nowhere else to go.

## Privileged build steps are refused unless you allow them

Every build step runs unprivileged by default. A step, step template or sidecar that asks for anything Kubernetes' baseline Pod Security level forbids is refused when its pipeline is compiled, with a sentence naming the step: `privileged: true`, an added capability beyond the baseline set, a `hostPath` volume or `hostPort`, an unmasked `/proc`, a custom SELinux type, or an Unconfined seccomp or AppArmor profile on a step that does not name a non-root user (`runAsUser` other than 0, or `runAsNonRoot: true`). Rootless BuildKit, the shape the platform's own image builds use, passes.

When builds on a cluster you own genuinely need privileges (Docker-in-Docker, a privileged BuildKit), allow them:

```yaml
build:
  enabled: true
  allowPrivilegedSteps: true
```

A privileged step's processes can leave its pod, so its memory is outside the build's size, and the build's log names every step that ran privileged. Planton's hosted build machines never allow privileged steps.


## Say the largest build size your machines hold

Every build runs at a size: `small` (2 CPUs, 8 GiB), `medium` (4, 16), `large` (8, 32) or `xlarge` (16, 64). Tell Planton the largest one this cluster's build machines can hold:

```yaml
build:
  enabled: true
  largestSize: medium
```

A size fits a machine only when the machine's allocatable CPU and memory exceed it, so an 8-CPU, 32 GiB machine holds `medium`, not `large`. With it set, an Automatic build never grows past it, a build that runs out of memory there says it reached this cluster's largest size, and a service pinned to a larger size is refused at once with "No build machine on this build cluster can hold XLarge; the largest is Medium. Lower the service's Build Size." instead of waiting an hour for a machine that never comes. Unset, Planton does not know: Automatic grows up to `large` and nothing is refused. It describes the cluster the runner runs in; a build connection that names another cluster gets no largest size. It is declared rather than read from the machines because a build pool that scales from zero has no machine to read.

## In-cluster runner vs the hosted fleet

Deploy this kind when the targets are reachable only from inside the
cluster's network -- private services, internal endpoints, the cluster
itself. If every target is reachable by Planton's hosted runner fleet,
an in-cluster appliance buys nothing and adds a workload you operate.

## Teardown is ordered, and the runner goes last

The appliance is standing infrastructure, not a bootstrap step. Destroy
in-cluster workloads THROUGH the runner first; destroy the runner
itself last -- destroying it first strands everything only it can
reach. The module supports this posture by never gating on pod liveness
(no Helm wait): the runner's readiness contract is its work queue
(operations wait there until the worker polls), so a runner whose
control plane is momentarily unreachable still deploys and destroys
cleanly.

## Pairs well with

- KubernetesNamespace -- own the runner's namespace as a first-class
  resource and wire `namespace` through ValueFromRef
  ([namespace-ownership pattern](../../_patterns/namespace-ownership.md)).
