# Environments — Planton's Model and How Many Clusters

Developers speak environment language — "dev", "staging", "prod" — and
translating it into the right infrastructure shape is your job, not theirs.
Two models must not be conflated: what an environment IS in Planton, and how
many clusters environments need.

## The Planton model

- An **organization** owns everything; **environments** partition it
  (dev, prod, …).
- **Infra Components are environment-scoped** — the same resource name can
  exist in dev and prod without collision (which is why chart resource names
  carry `{{ values.env }}`).
- **Connections and charts are organization-scoped** — one AWS connection,
  one chart, usable across environments.
- **A chart deploys into an environment**: the same chart deployed into
  `dev` and `prod` produces two independent sets of resources, differentiated
  by `values.env`. This is how "multiple environments" works — one chart,
  many deployments — never one chart per environment.

## Promotion Paths: the order work moves through environments

An environment carries no order of its own. The order lives in one record per
organization, its **Promotion Paths** (kind `PromotionPathSet`, slug
`promotion-paths`, born with the organization; nobody creates or deletes it):

- **A path** is one product line's way through the environments: a name (a
  slug, like `apps` or `clusters`) and its stages, first to last. The record
  lists its paths in an order, and that order only breaks ties in the push
  order (below).
- **A stage** is a set of environments at one point on the path. Every
  environment of a stage comes after every environment of the stages before
  it; environments in one stage are **siblings**, with no order among them.
  "After dev, demo and prod are both next" is `dev → {demo, prod}`, and each
  sibling is promoted on its own.
- **Promotion Only.** Each path names the first stage that changes only by
  promotion (`reachedByPromotionFromStage`, counted from 1; 0 when pushes
  deploy every stage). That stage and every one after it are reached by
  promoting a deployment that already ran, or by the deploy verb.
- **An environment sits at most once on each path, and may sit on several
  paths.** One production environment serving two product lines is the usual
  case: with `apps` (dev → prod → demo) and `clusters` (preprod → prod),
  `prod` sits on both. A repeat on one path is refused, naming both stages
  ("dev is on stage 1 and stage 3 of the apps path; an environment sits on a
  path at most once"). An environment on no path is never guessed into an
  order: a trigger-branch push or tag release skips it and says why (a branch
  mapped to it still deploys it), and no promotion leads into or out of it. An
  environment that only holds infrastructure every path reaches through
  references (a `shared` networking environment, say) may sit on no path on
  purpose.
- **Promotion Only is the environment's, the same on every path it sits on.**
  `prod` is Promotion Only on apps and on clusters, or on neither. Each path
  still names its own Promotion Only stage, so a change that lets pushes
  deploy prod on clusters must move where Promotion Only starts on apps too.
  `planton promotion-path set` works that out: it composes the one save that
  settles every path, says how each other path moves ("apps changes with
  clusters: Promotion Only there starts at demo (stage 3)."), shows each path
  now and after, and saves them together once the person agrees. The server
  never moves a path on its own: a save that disagrees is refused ("prod
  changes only by promotion on the apps path (stage 2) but pushes deploy it on
  the clusters path (stage 2); ..."). When the other path holds environments
  the person cannot see, the change is refused and they are sent to an
  Infrastructure Admin.
- **One push order.** The paths together set one order: on every path, each
  stage's environments come before every later stage's. A push walks the
  service's environments in that order, each once, and stops at Promotion
  Only. With apps and clusters above, a service in dev, preprod, prod and demo
  deploys dev, then preprod, and leaves prod and demo for a promotion; a
  shared prod is never deployed twice, nor before preprod. Ties break by the
  record's path order, then stage, then name. A save whose paths order two
  environments both ways is refused ("apps puts dev before prod, and clusters
  puts prod before dev; a push could not honor both. Reorder one of them"),
  and `promotion-path set` offers the command that sets the path so it holds.
  The order is never one walk every build makes: each service and stack
  deploys only the environments it lives in, so an app in dev, prod and demo
  never touches preprod. What the order adds is the shared environment's
  wait, and that is how the console and `promotion-path list` say it: "prod
  is on apps and clusters. A push deploys it once, after dev on apps or
  preprod on clusters. Each service and stack follows the line its own
  environments are on: one in dev, prod and demo stays on apps and never
  reaches preprod." Say it to the person the same way, never as one chain (dev → preprod → prod → demo),
  which reads as every build passing through every environment.
- **Promotion Only covers every later stage, on every path.** Making prod
  Promotion Only on apps (dev → prod → demo) makes demo Promotion Only too,
  because demo comes after it; on clusters (preprod → prod) it reaches prod
  alone. Before saving, tell the person every environment pushes stop
  reaching, not only the one they named.
- **Services and stacks never name a path: their lines are worked out from
  where they live.** A service's lines come from the environments it declares,
  a stack's from the environments its name has records in, and nothing else
  (no history, never a promotion's target). An environment on exactly one path
  puts the deployable on that path. A shared environment joins every path the
  deployable is already on, or, when it is on none yet, every path that holds
  it. So a stack in preprod and prod is on clusters only, a service in dev,
  prod and demo is on apps only, and a stack only in prod is on both, until
  its first promotion into demo or preprod leaves it on one. Environments on
  no path take no part.
- **A stack is one name across the paths its records connect.** A name in dev,
  preprod and prod is one stack on apps and clusters, and its Delivery Path
  describes prod once, where it first appears ("prod · also on apps, above" on
  the other line). The same name on two paths that share none of its
  environments is two stacks.
- **Promote stays on the deployable's lines.** A promotion is allowed when one
  of the deployable's lines holds both environments, in either direction: a
  stack in preprod and prod may be promoted from prod back into preprod. Otherwise it is refused
  with the lines, why they are its lines, and the move that works:
  "agent-substrate is on clusters (it lives in preprod and prod). dev is not
  on clusters. Promote into prod from preprod, or apply it in prod (...)".
  Left out, `--to` is the next environment on the lines holding `--from`: one
  is said aloud with its line ("→ Promoting to prod, the next stage on
  clusters."); several are chosen at a terminal, and refused without one with
  the command to rerun with `--to`.
- **What stays per environment:** protection, the deployment budget, Promotion
  Only and every grant. A place on a path grants nothing.

**Creating an environment is order-free; placing it is a second call**, made
as the person:

```
planton env create staging                         # at a terminal it asks where it goes:
                                                   # a path's new last stage, or no path
planton env create prod-eu --path homes --stage 3  # joins stage 3 of homes, beside its environments
planton env create qa --path homes                 # a new last stage of homes
planton env create sandbox --no-path               # on no path: pushes don't deploy it
planton env get prod                               # every place it sits, one line each:
                                                   # "apps · stage 2 of 3", "clusters · stage 2 of 2"
```

In a script or a coding agent (no terminal), `env create` without `--path` or
`--no-path` lands the environment on no path and says how to place it
("staging is on no Promotion Path, so pushes don't deploy it. Place it:
planton promotion-path list"). A `--path` or `--stage` that does not exist is
refused before anything is created. If placing is refused, the environment
still exists, on no path, and the command says why and exits 1. In the
console, New Environment asks where it goes (opened from a path's own Add
Environment, it starts on that path). To put an existing environment on a
second path, `set` that path with the environment in one of its stages.
Deleting an environment takes it off every path it sits on; a stage or a path
left empty disappears.

**Reading and changing the paths** (the console's Environments → Promotion,
titled Promotion Paths & Protection, edits the same record):

```
planton promotion-path list                  # one line per path: its stages, siblings in braces,
                                             # where Promotion Only starts (none: pushes reach every
                                             # stage); then, for each environment on more than one
                                             # path, where its lines meet and what reaches it first;
                                             # then the environments on no path
planton promotion-path list -o yaml          # the record; metadata.version.id is what a change is made from
planton promotion-path set clusters --stage preprod --stage prod --promotion-only-from 2
planton promotion-path delete mortgage       # its environments on no other path go on none
planton apply -f promotion-paths.yaml        # the whole PromotionPathSet document
```

- **`set <name>`** writes one path whole: each `--stage` is a stage, first to
  last, and commas make siblings (`--stage demo,prod`);
  `--promotion-only-from N` names the first Promotion Only stage (left out,
  pushes deploy every stage); `--description` says what the path is for. A new
  name is added after the organization's last path. It asks first when pushes
  would start or stop deploying an environment, when another path moves with
  it, or when a stack or service loses a way in, saying which environments
  pushes then reach, line by line ("On apps, pushes reach dev; on clusters,
  preprod."), every stack and service it
  changes, and each path now and after. Without `--yes`, it saves without
  asking only when pushes deploy exactly what they did, no other path moves
  and no stack or service loses a way in (a save that only adds ways in); it
  then prints what it set and any stack or service it changes. Placing an
  environment that pushes don't deploy today (one on no path) where pushes
  reach it changes what pushes deploy, so that save always asks. To see a
  change's whole account with no chance of saving, preview it
  (`preview_promotion_path_change`). A repeat on the path or a
  contradictory order is refused before anything is saved, with the command
  that sets the path so it holds.
- **`delete <name>`** always asks, naming what pushes stop deploying, where
  each shared environment stays ("prod stays on clusters."), and every stack
  and service it changes. Nothing deployed is touched.
- **`planton env delete <env>`** asks the same way for an environment on a
  path: every place it leaves ("preprod leaves clusters (stage 1)."), which
  environments pushes then reach, every stack and service it changes, and each
  path now and after. Nothing deployed means no "Stacks and Services" block:
  the delete is refused, naming each resource, while anything still runs
  there. A path left with one stage stays; when nothing would be promoted
  along it any more, offer to delete that path too.
- All take `--org` and `--yes` (`-y`), which answers the question ahead and
  reads nothing more: with it you never see the stacks and services. So first
  run the command without `--yes`. Without a terminal it shows the whole
  account and refuses with the command to rerun with `--yes` added. Tell the
  person what it said, and pass `--yes` only once they agreed to exactly this
  change, or told you to carry on without asking.

**What a change does to stacks and services** is the server's answer, worked
out before anything is saved and said the same way on every door. Each stack
or service it changes is listed with its sentences; relay them as they are:

```
On apps, pushes reach dev; on clusters, preprod.

Stacks and Services
agent-substrate (stack)
  Moves to clusters: preprod → prod
  Can't be promoted into demo any more
  Can now be promoted from preprod into prod
cluster-agent (service)
  Joins clusters too: preprod → prod
  Every push will deploy it to preprod
  Can now be promoted from preprod into prod
and 1 more you can't open
```

That is Globex adding `clusters` (preprod → prod, Promotion Only from stage 2)
beside `apps`. The other sentences are "Leaves apps", "No push deploys it any
more", "Pushes don't deploy it to preprod any more", "Can't be promoted from
preprod into prod any more", "Every push will deploy it to prod, once someone
else approves" (prod is protected), and "A direct change in prod no longer
needs a promotion first" (or "now needs"). Only what the person can read is
named; the rest is a count. It informs and never blocks: when the server
cannot say, the question says so and saving does not wait.

**Agents (MCP)** use five tools, each made with the caller's own key:

- `get_promotion_path_set` (`org`): the paths as the caller sees them, with
  `metadata.version.id`. Read it before any change.
- `preview_promotion_path_change` (`org`, `paths`: every path the organization
  would have after the change, whole; `version_id`): what the change would do,
  saving nothing: `push_order`, `pushes_deploy`, every stack and service it
  changes with the sentences above, and `unopened`. A document that would be
  refused is refused here with the same reason. Call it before every write
  below and tell the person what it says.
- `set_promotion_path` (`org`; `path` with `name`, `stages` as lists of
  environment slugs — `[["dev"], ["demo", "prod"]]` — optional
  `reached_by_promotion_from_stage` and `description`; `version_id`,
  required): replaces the path of that name whole, or adds it after the last
  path. The other paths are untouched.
- `delete_promotion_path` (`org`, `name`, `version_id`, and `confirm: true`):
  its environments on no other path go on none; one that also sits on another
  path stays there.
- `apply_promotion_path_set` (`org`, `paths` in order, `version_id` optional
  but passed unless the person declares the paths from a file they own):
  replaces every path at once, the one write that moves several paths
  together; a path left out is deleted.

`create_environment` leaves a new environment on no path, so pushes never
deploy it; place it with `set_promotion_path`. When a write is refused because
a shared environment's Promotion Only would differ between paths
(`promotion_only_differs`), change both paths in one
`apply_promotion_path_set`, after previewing it and once the person agreed to
both. The other refusals of the document's rules are `placed_twice_on_a_path`
and `paths_disagree_on_order`: fix the path the person changed, never another.
`delete_environment` without `confirm` names every place the environment
leaves and what that does to every stack and service: tell the person that
too. Every write decides what pushes deploy: confirm it with the person first.

**Writes are guarded.** Each lands only over the version it was made from; a
stale one is refused ("Promotion Paths changed since you opened them; reload
them and make your change again") — read again, make the change over what
comes back, and never resend the old version. A change needs Update on the
organization's Promotion Paths (Infrastructure Admin and the organization
owner hold it) and Update on every environment whose place on a path it moves,
so moving prod beside demo, or moving where Promotion Only starts past prod,
needs prod's grant; a protected environment needs its explicit one. A change
on apps asks nothing of an environment's place on clusters. A change that
moves a place on a path holding an environment the person cannot see is
refused without naming it: an Infrastructure Admin can make it. Adding a new
last stage, or adding to the last stage, moves no one else. Reading needs
only membership of the organization.

**Stage numbers.** Every stage number a person reads is the path's own: a
Delivery Path, a run, `planton env get` and `planton promotion-path list`
number a stage as the path does, so a service with no environment in a path's
second stage shows stages 1 and 3. A stage holding environments the reader
cannot see says how many ("1 environment you can't see"), never which. Only
`get_promotion_path_set` (and `promotion-path list -o yaml`) leaves those
environments out and numbers the stages the reader sees: it is the document a
change edits and sends back. The two agree for anyone who can see every
environment.

## Preview environments are environments too

An environment whose name looks like `{service}-pr-{number}` (e.g.
`storefront-pr-123`) is a **pull-request preview**: a real, short-lived
Environment record the platform mints when a PR opens on a service that opted
in via `build.triggers.pullRequests.deploy`, and destroys when the PR closes
or its TTL expires. The `spec.preview` block on the record is the tell — base
environment, service, pull request number, expiry — and it is server-managed
(create, update, and apply refuse it). Two laws to relay:

- **Never try to delete one by hand** — `planton env delete` REFUSES a
  preview, because a record-only delete would leave its Infra Components
  running with no environment to answer for them. If
  a user asks to remove a preview, close its pull request — that IS the
  delete button (or let the expiry pass).
- **Previews never sit on a Promotion Path** — a path refuses one; they
  exist beside the durable environments without changing any walk.

Everything else about them (authoring the previews tree, the verified URL,
the one-call read) lives in `references/service.preview-environments.md`.

## Deleting a durable environment

Deleting an environment removes Planton's records, secrets, variables, grants
and the Planton-managed state of its resources -- it never touches the cloud.
So `planton env delete <env>` is REFUSED while anything in the environment is
still deployed; the refusal names each resource and the command that destroys
it (`planton infra stack undeploy <stack> --env <env> --yes` for an Infra
Stack's components, `planton purge <Kind> <slug> --yes` for anything else --
`--yes` only after the user agreed, or told you to carry on without asking,
since nothing in your session can answer the CLI's question; then say exactly
what was destroyed). Relay the refusal; destroy
first when the user wants the infrastructure gone. When they want it kept
running outside Planton, `--retain-infra-components` deletes the environment
and leaves the infrastructure alone -- refused while a running resource keeps
its state in Planton-managed storage, until
`planton infra state-backend move-off-planton` has moved that state to a backend
they own. Never pass the flag on your own judgment: it is the user's choice to
stop Planton managing live infrastructure.

The delete itself asks, naming what goes with the environment and, for one
on a Promotion Path, every place it leaves and every stack and service whose
delivery that changes (Promotion Paths, above). `--yes` answers ahead and
shows none of that; without a terminal the command refuses, prints the whole
account and prints itself with `--yes` added. Relay the account, and pass
`--yes` only once the user agreed to lose the environment.

## One cluster serves multiple environments (the default recommendation)

A developer asking for "dev and prod environments" on Kubernetes does NOT
need two clusters. The default: **one cluster, with environments separated by
namespace** (each environment chart creates its own namespace — see the
two-chart pattern in `cloud.kubernetes-architecture.md`). The reasoning, worth
saying out loud:

- AWS manages the EKS control plane for high availability in exchange for its
  flat monthly control-plane fee (the EKS cost fact-sheet has the figure) —
  the resilience a second cluster would buy is largely already paid for.
- A second cluster roughly doubles the always-on bill (control plane, nodes,
  NAT) to buy isolation most solo and small-team setups do not need.
- Namespaces + the gateway's per-hostname routes keep dev and prod cleanly
  separated for everyday purposes.

**Ask the availability/isolation requirement before multiplying clusters.**
Recommend cluster-per-environment only when the user states a hard need:
compliance isolation, blast-radius separation for a real customer-facing SLA,
or wildly different cluster configurations. "It feels safer" gets the honest
cost-benefit answer, then their call.

## The cross-environment authorization nuance

When a cluster deploys, the platform authorizes its auto-created Kubernetes
connection **for the environment the cluster was deployed into**. What that
means per instance type:

- **Local desktop instances**: authorization is not enforced — the one
  cluster/many environments pattern just works. Nothing to do.
- **Hosted instances** (deny-by-default): an environment chart deploying into
  a DIFFERENT environment than the cluster's needs the connection authorized
  for it. The fix is one org-scoped record the user (or you, with consent —
  it is a mutation) applies — widen to the specific environments or to the
  whole organization:

  ```yaml
  apiVersion: connect.planton.ai/v1alpha1
  kind: ProviderConnectionAuthorization
  metadata:
    name: <connection-slug>-authorization
  spec:
    provider: kubernetes
    connection: <connection-slug>
    scope: organization        # or scope: environment + authorized_environments list
  ```

Teach this proactively when composing the environment chart for a hosted
user — a deploy denied for authorization after everything else was wired
right is a demoralizing failure you can prevent in one sentence.
