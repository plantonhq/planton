# The planton CLI — Lookups and Pipeline Diagnosis

The `planton` CLI is your window into the user's Planton: what exists, what
deployed, what failed and why. **This reference is complete for your work —
never explore with `planton help` or guess command names; every command your
duties need is written here exactly as it resolves.** Reach for a command's
own `--help` only when a command FROM THIS PAGE fails, and treat that as a
finding to report, not a license to wander. Everything here is read-only
unless marked otherwise. `chart build` has its own contract
(`infra.build-contract.md`); schema grounding has `catalog.kind-grounding.md`.
Machine-readable output: most snapshot commands take `-o json` (protobuf
field names) or `-o yaml`.
On the platform-tools arm (no CLI — see SKILL.md, "Know your instruments")
every lookup below has a platform tool twin (`list_*`/`get_*` on charts,
Infra Stacks, pipelines, Infra Jobs, connections): same questions, same
diagnosis order, tool-for-command.

The infra commands live under one umbrella: `planton infra <noun> <verb>`
(`infra chart`, `infra stack`, `infra cluster`, `infra pipeline`,
`infra job`, `infra component`). `planton chart …` is the one sanctioned shorthand
(same commands as `infra chart`); this page writes chart commands in the
short form and everything else canonically.

## Context — whose organization am I in?

```
planton context get              # the organization commands act in
planton context set --org <org>  # change it (a mutation — confirm first)
```

The context is the organization. On local desktop instances it resolves to
the seeded organization, so commands work with zero setup. A command that
acts in an environment takes it from `--env` (`-e`) on the command itself;
name it every time, never rely on a default. `--org` also works inline for
one-off scoping.

## Grounding lookups (session start, before proposing architecture)

```
planton chart list                        # the organization's charts, each with its version
planton infra stack list -o json        # the org's Infra Stacks (what has been deployed)
planton infra stack get <id-or-name> --env <env>  # one stack, full record (its declaration and live revision);
                                                 # a name needs --env, an id does not
planton infra stack history <name> --env <env>  # its revisions: every plan applied, newest first
planton infra stack plan <name> --env <env>     # what applying would do now (writes nothing)
planton infra stack review <name> --env <env>   # the request waiting in a protected environment (writes nothing)
planton infra stack status <name>                # its environments line by line, stage by stage: what each
                                                 # runs, its chart version, how far behind or ahead, what is
                                                 # moving in
planton infra stack diff <name> --env <env> --against <env>   # two environments side by side, values first
                                                 # (or --revision N --against-revision M); exit 1 = they differ
planton env list                          # environments in the org
planton promotion-path list               # the order they move in: each Promotion Path's stages (siblings
                                          # in braces), where Promotion Only starts, where each shared
                                          # environment's lines meet, those on no path
planton service status <service>          # a service's environments line by line, stage by stage: the build each
                                          # runs, rollout, distance ("3 commits behind dev"), runs in
                                          # flight by number; -o json|yaml for the path itself
planton service runs [service]            # everything that ran, newest first: each run's number, status,
                                          # size and peak (one service, or the whole org)
planton service logs <service> <number>   # one run's build log, each earlier attempt marked
planton get <svcpipe_id> -o yaml          # one run's record: status.buildStage.attempts[] holds each
                                          # attempt's size, sizedBy, endCause, statusReason and usage
planton service usage [service] [--month YYYY-MM | --since YYYY-MM] [--by size|service|task]
                                          # where build minutes go by UTC month (default: this month,
                                          # by size): minutes, CPU and memory used against what each
                                          # size reserved, rebuilt and out of memory, peaks; on Planton's
                                          # machines, their value at GitHub Actions' rates beside $0
planton search connections                # provider connections (which clouds/clusters)
planton search infra-components -o json  # deployed infra components in every environment;
                                          # an answer with only indexFreshness means none
planton connection authorization list     # which connections which envs may use
planton secret list -o json               # managed secrets ("env" field = scope)
planton variable list -o json             # managed variables ("env" field = scope)
planton secret list --env <env> -o json   # what <env> can read: its own + the org's
planton infra state-backend list -o json  # state backends, with each one's ENCRYPTION (get <slug>
                                          # for one, its key and phase; exit 3 = none)
planton infra state-backend rekey <slug>  # change the key (--key-source ...), rotate
                                          # Planton's passphrase, or resume a change
planton infra state-backend verify <slug> # sign in and write/read/delete as a deploy would;
                                          # -f <manifest> verifies before create (exit 1 = unhealthy)
planton infra state-backend create <slug> --provisioner terraform --type s3 \
  --auth-mode connection --s3-connection <aws-connection> --s3-bucket <b> --s3-region <r> \
  --s3-use-lockfile                       # a bucket reached through a (keyless) connection:
                                          # nothing stored; --gcs-connection for Cloud Storage,
                                          # --azure-connection for an Azure Blob container;
                                          # share the connection with every env it serves
planton catalog search --server           # the catalog MINUS what the org rules out
                                          # (providers turned off, kinds the catalog
                                          # policy blocks; offline default shows all;
                                          # see catalog.availability.md)
```

The secret/variable lists ground `$var`/`$secret` references before you write
them (`infra.config-references.md`); `-o json` matters because the JSON records
carry each entry's `env`, which decides the reference form. A list is every
record (never cut off); only a typed `--env` narrows it, to that
environment's records plus the organization's. Creating one
(`planton secret set` / `planton variable set`) is a mutation — one
confirmation, same as any other.

`planton env list` includes pull-request PREVIEW environments
(`{service}-pr-{n}`, marked as previews in the KIND column). They come and go
with pull requests, refuse direct deletes, and never sit on a Promotion Path —
never propose architecture that depends on one. Their story lives in
`references/service.preview-environments.md`.

Read `infra stack list` results with an eye on `env` — a stack in env
`dev` means that chart's Infra Components exist in dev. Caveat: the list rides the search index, so a
stack created seconds ago may briefly be missing; `infra stack get`
by id/name is the direct read.

## Changing a deployed stack (mutations)

Every change to a stack is a plan you show first, then apply on the user's
yes for THAT plan (or under their word to carry on without asking, then say
exactly what was destroyed or replaced); none of these runs uninvited:

```
planton infra stack apply <name> [folder] --env <env> -m "<why>" --plan-digest <d>
                              # applies exactly the plan shown and follows its run;
                              # the digest or --yes consents to its destroys and replaces;
                              # --keep / --adopt Kind/name name choices
planton infra stack reconcile <name> --env <env>      # plans putting back what drifted; applies
                              # like apply (-m, --plan-digest; --dry-run stops at the plan)
planton infra stack withdraw <name> --env <env>       # takes a waiting request back
planton infra stack promote <name> --from <env> [--to <env>]   # left out, --to is the next stage on its lines
planton infra stack rollback <name> --env <env> [--to-revision N]
planton infra stack upgrade <name> --env <env>
```

A request waiting in a protected environment is decided by a PERSON who
read its review: you carry out the decision they stated, or approve under
their word to carry on without asking -- never a run your own person
started (the platform refuses it). Approving approves every Destroy and
Replace the review shows; at a terminal it asks, and `--yes` alone approves
the current review:

```
planton infra stack approve <name> --env <env> --review-digest <d>
planton infra stack reject <name> --env <env> --review-digest <d> --reason "<their words>"
```

`references/infra.deployed-stacks.md` carries the plan rows, consent,
requests, drift and Reconcile; `references/infra.stack-promotion.md`
carries promote, roll back, upgrade and the CI flow.

## A production Kubernetes cluster (mutations, except the reads marked)

A cluster Planton builds is one `KubernetesCluster` file in its cloud's words;
every change is a plan you show first, then apply on the person's yes for
THAT plan:

```
planton infra cluster plan -f <file>                 # read-only: what applying would do
planton infra cluster status <name> [-w]             # read-only: where it stands, its steps, the kubectl command
planton infra cluster apply (-f <file> | <name>) -m "<why>" --plan-digest <d>
                              # applies exactly the plan shown and follows it to Ready;
                              # --yes or the digest consents; --keep / --adopt Kind/name
planton infra cluster update <name> --to-latest      # Planton's newest chart for its cloud
planton infra cluster reconcile <name>               # put back what changed outside Planton
planton infra cluster destroy <name>                 # out of the cloud; the record stays
planton infra cluster delete <name>                  # remove the record once nothing runs
planton infra cluster let-go <name>                  # the stack becomes the team's own
planton infra cluster retry <name>                   # rerun a failed run from what failed
```

`update`, `reconcile` and `destroy` plan, show, ask once and apply;
`--dry-run` stops at the plan. `--env` names the environment for a cluster
by name; a file names its own. `planton apply -f <file>` applies a
cluster's file in one call only when nothing is destroyed and the
environment isn't protected. The whole loop -- what to ask, the manifest
per cloud, the worries -- is `infra.kubernetes-clusters.md`.

## Delivering a service (mutations, except the reads marked)

```
planton service status <service>                        # read: each environment, line by line and stage by stage
planton service promote <service> --from <env> [--to <env>] --dry-run   # what the run would do
planton service promote <service> --from <env> [--to <env>]   # or --deployment <svcdepl_id> --to <env>;
                                                        # left out, --to is the next stage on its lines
planton service rollback <service> --env <env> [--to-deployment <svcdepl_id>]
planton service redeploy <service> --env <env>          # what runs, applied again (puts drift back)
planton service deploy <service> --env <env> --image <ref>
planton service drift check <service> --env <env>       # read: compares the cloud, writes nothing
planton service drift show <service> --env <env>        # read: the latest verdicts
```

Each delivery verb takes `--dry-run` (what the run would apply, whether it
waits at a gate, and every removal; nothing saved, no run number taken),
`--reapply-all` and `--follow`; each answers with a run ("Run #129") to
follow. A run removes what the service no longer declares once everything
declared applied. In an unprotected environment a push destroys it unasked;
the other verbs name it and ask at a terminal (`--yes` answers ahead). A
protected environment's gate decides every removal it shows (each is
destroyed unless kept), and a removal that appears after the approval
asks on its own:

```
planton service removal destroy <service> <number> <env> <Kind/name>   # asks; --yes answers ahead
planton service removal keep <service> <number> <env> <Kind/name>      # keeps it on its provider
planton service resolve-env-manual-gate <service> <number> <env> approve --keep <Kind/name>   # the rest is destroyed
```

These decisions are a person's: relay the question and the command, and
answer only on their word (never on a run your own person started), then
say exactly what was destroyed. `references/service.delivery-verbs.md` carries the verbs, the
removals and drift; `references/service.reading-a-run.md` the gates.

## An ECS service Planton deployed (reads, except the acts marked)

```
planton aws ecs status <service> --env <env>          # read: did the latest deployment finish and hold
planton aws ecs tasks <service> --env <env> [--stopped|--all|<task>]   # read: tasks, and why they stopped
planton aws ecs events <service> --env <env>          # read: ECS's events, 7 days kept by Planton
planton aws ecs describe <service> --env <env>        # read: everything in one view
planton aws ecs metrics <service> --env <env> --range 1h|6h|1d|7d   # read: CPU, memory (Express: requests, response time)
planton aws ecs logs <service> --env <env> [--task <id>] [--container <name>] [--since 30m] [-f]   # read
planton aws ecs access-log [--act look|logs|change|shell|replay] [--since 168h]   # read: who did what through Planton
planton aws ecs access-log replay <line>              # Organization Owners: play a shell's recording
planton aws ecs force-new-deployment <service> --env <env>   # act: new tasks of the release that runs now
planton aws ecs stop-task <service> --env <env> --task <id>  # act: ECS starts a replacement
planton aws ecs scale <service> --env <env> --min <n> --max <n>   # act: through the Planton service, no build
planton aws ecs turn-on-shell <service> --env <env>   # act: an Express service's ECS Exec, with a new deployment
planton aws ecs exec <service> --env <env>            # a person's shell; an agent never runs it
```

`-r <env>/<Kind>/<slug>` names the infra component instead (`-r staging/AwsEcsExpressGatewayService/quotes-staging`; the kind is AwsEcsService or AwsEcsExpressGatewayService). Every act asks first (`--yes` answers ahead); the whole craft, the roles and `planton grant aws-ecs-operator --to <who> --env <env>` are `cloud.ecs-services.md`.

## An Azure container app Planton deployed (reads, except the acts marked)

```bash
planton azure containerapp show <service> --env <env>            # read: serving, scaled to zero, or why not
planton azure containerapp revision list <service> --env <env>     # read: revisions, traffic, the run behind each
planton azure containerapp logs <service> --env <env> --since 2h   # read: the app's output and Azure's events
planton azure containerapp ingress traffic set <service> --env <env> --revision-weight 0000002=90 latest=10   # act: through the Planton service
planton azure containerapp revision restart <service> --env <env> --revision <suffix>   # act
planton azure containerapp job start <job> --env <env>           # act: Run Now
planton azure containerapp access-log <service> --env <env>        # read: who did what
planton azure containerapp exec <service> --env <env>              # a person's console; an agent never runs it
```

Every act asks first (`--yes` answers ahead), asks why in a protected environment, and an agent acts only where the environment isn't protected; the whole craft, the roles and `planton grant azure-container-apps-responder --to <who> --env <env>` are `cloud.container-apps.md`.


## An Azure web app Planton deployed (reads only)

```bash
planton azure webapp show <slug> --env <env>                  # whether it serves and why, the last start in App Service's steps
planton azure webapp list-instances <slug> --env <env>        # the workers it runs on, under its App Service plan
planton azure webapp activity <slug> --env <env> --range 7d   # what was done to it and who caused it
planton azure webapp metrics <slug> --env <env> --range 1d    # requests, server errors, response time, failed starts
planton azure webapp access-log <slug> --env <env>            # who looked through Planton
```

The whole craft and who may look are `cloud.web-apps.md`.

## Amazon SES Planton deployed

```bash
planton aws ses account -r AwsSesEmailIdentity/<slug> --env <env>             # sandbox or production, health, quota used, send rate
planton aws ses identities -r AwsSesEmailIdentity/<slug> --env <env>          # the identities Planton deployed, and whether each can send
planton aws ses identity -r AwsSesEmailIdentity/<slug> --env <env>            # verification, DKIM, MAIL FROM, and every DNS record's state
planton aws ses configuration-sets -r AwsSesConfigurationSet/<slug> --env <env>  # where each set's events go
planton aws ses metrics -r AwsSesEmailIdentity/<slug> --env <env> --range 7d  # sends, bounces, complaints, reputation
planton aws ses access-log -r AwsSesEmailIdentity/<slug> --env <env>          # who looked or acted through Planton
planton aws ses check-recipient <address> -r AwsSesEmailIdentity/<slug> --env <env>  # why someone didn't get mail: reach, suppression, events
planton aws ses suppression-list -r AwsSesEmailIdentity/<slug> --env <env> --address <address>  # one address on the suppression list
planton aws ses suppression-list remove <address> -r AwsSesEmailIdentity/<slug> --env <env>     # the person's act: SES sends to it again
planton aws ses send-test-email -r AwsSesEmailIdentity/<slug> --env <env> --to bounce --subject "<words>"  # simulator or a verified address
```

Any SES component opens the same account and region. Removing an address is the person's act, never an agent's, and an agent sends only to the simulator. The whole craft and who may do what are `cloud.ses.md`.

## Amazon EventBridge Planton deployed

```bash
planton aws eventbridge buses -r AwsEventBridgeBus/<slug> --env <env>        # every rule, and whether each target accepts their events
planton aws eventbridge rules -r AwsEventBridgeRule/<slug> --env <env>       # one rule whole: pattern, state, targets, retries, dead-letter queue
planton aws eventbridge schedules -r AwsEventBridgeScheduler/<slug> --env <env>  # next runs in its own zone, and whether its role can deliver
planton aws eventbridge test-pattern -r AwsEventBridgeRule/<slug> --env <env> --event ./event.json  # Matches or Doesn't Match; nothing is sent
planton aws eventbridge metrics -r AwsEventBridgeRule/<slug> --env <env> --range 1d  # MatchedEvents, Invocations, FailedInvocations
planton aws eventbridge logs -r AwsEventBridgeBus/<slug> --env <env> --failures      # the bus log's failures, never a payload
planton aws eventbridge access-log -r AwsEventBridgeBus/<slug> --env <env>   # who looked, read or sent through Planton
planton aws eventbridge send -r AwsEventBridgeBus/<slug> --env <env> --source <source> --detail-type <type> --detail ./detail.json  # the person's act
```

Testing a pattern sends nothing. Sending a test event is the person's act, never an agent's: test it on the bus first and hand them the command. The whole craft and who may do what are `cloud.eventbridge.md`.

## Amazon SQS Planton deployed

```bash
planton aws sqs ls                                             # the queues Planton deployed, by environment
planton aws sqs get <queue> --env <env>                        # the verdict, counts, oldest message, its dead-letter queue
planton aws sqs consumers <queue> --env <env>                  # Lambda triggers and pipes, AWS's checks, the Planton producers
planton aws sqs metrics <queue> --env <env> --range 1d         # sent, received, deleted, age of oldest; the consumers' Lambda lines
planton aws sqs settings <queue> --env <env>                   # each setting beside Planton's record
planton aws sqs policies <queue> --env <env>                   # the queue policy's statements in words
planton aws sqs inspect <dead-letter-queue> --env <env>        # read up to 50 messages of a queue nothing consumes; every one given back
planton aws sqs redrive history <dead-letter-queue> --env <env>  # whether failures still arrive, the last 10 redrives and who started each
planton aws sqs access-log <queue> --env <env>                 # who looked or acted through Planton
planton aws sqs poll <queue> --env <env> --max 3               # the person's act: holds messages for 60 seconds to return or delete
planton aws sqs send <queue> --env <env> --body-file ./order.json  # the person's act
planton aws sqs purge <queue> --env <env>                      # the person's act: deletes every message
planton aws sqs redrive start <dead-letter-queue> --env <env> [--to <queue>]  # the person's act: to one Planton-deployed queue
```

An agent looks, inspects and reads redrive history; polling, sending, purging and redriving are the person's, never an agent's. The whole craft and who may do what are `cloud.sqs-queues.md`.

## Amazon SNS topics Planton deployed

```bash
planton aws sns topic <topic-arn>                                    # the topic: type, encryption, SNS's subscription counts
planton aws sns subscriptions -r AwsSnsTopic/<slug> --env <env>      # every subscription, and whether each will get its messages
planton aws sns test-filter -r AwsSnsTopic/<slug> --env <env> --attribute <name>=String:<value>  # Reaches or Filtered out; nothing is sent
planton aws sns metrics -r AwsSnsTopic/<slug> --env <env> --range 1d  # published, delivered, filtered out, failed
planton aws sns delivery-logs -r AwsSnsTopic/<slug> --env <env> --range 3h  # whether it can log, then each delivery in AWS's words
planton aws sns access-policy -r AwsSnsTopic/<slug> --env <env>      # who may publish and subscribe, in sentences
planton aws sns settings -r AwsSnsTopic/<slug> --env <env>           # each setting beside Planton's record
planton aws sns endpoint -r AwsSnsSubscription/<slug> --env <env>    # one whole endpoint: a recorded read
planton aws sns access-log -r AwsSnsTopic/<slug> --env <env> --act publish  # who looked, read or published through Planton
planton aws sns publish -r AwsSnsTopic/<slug> --env <env> --message-file ./message.json  # the person's act
planton aws sns request-confirmation -r AwsSnsSubscription/<slug> --env <env>  # the person's act
```

Testing a filter sends nothing. Publishing and resending a confirmation are the person's acts, never an agent's: test the message first and hand them the command. The whole craft and who may do what are `cloud.sns-topics.md`.

## Checking out real files (charts and deployed stacks)

What already exists on the platform is checked out, never re-typed:

```
planton chart checkout <slug> --output-dir <dir>            # one of the organization's
                                                            # charts, ready to build/customize
planton infra stack checkout <id-or-name> --env <env> --output-dir <dir>
                                                            # a deployed stack's WORKING COPY,
                                                            # binding included
```

Both default the directory to `./<slug>` when the flag is omitted; in your
workspace, always pass `--output-dir <subfolder>` so the checkout lands as
its own top-level subfolder, never at the workspace root. A stack checkout
follows `references/infra.deployed-stacks.md` from the moment it lands (the
folder carries the hidden binding); re-running it against the same folder
refreshes the managed files from server truth and leaves yours alone.

## The deployment chain — ids you will meet

`InfraChart → InfraStack (infstk_…) → InfraPipeline (infpipe_…) → per-node
InfraComponent (ic_…) → InfraJob (ij_…)`. Diagnosis walks this chain downward
(the model is explained in `infra.deployment-model.md`).

## Diagnosing a failed deploy (the four-step workflow)

```
# 1. Which pipeline? (newest first)
planton infra pipeline list <stack-id-or-name>
#    or skip the lookup: planton infra stack last-pipeline <stack-id>

# 2. What happened? One-shot snapshot, per-node results:
planton infra pipeline status <infpipe_id>
#    → table: NODE | KIND | STATUS | RESULT | INFRA_JOB | REASON
#    -o json for the full record (every node's execution, Infra Job ids)

# 3. Why did the node fail? Engine logs, one hop:
planton infra pipeline logs <infpipe_id>              # auto-targets the failed node
planton infra pipeline logs <infpipe_id> --node <slug> # a specific node (slug from status)

# 3b. A passing failure (a timeout, a quota)? Run it again, as it was reviewed:
planton infra pipeline rerun <infpipe_id>              # same revision; asks when it destroys or replaces (--yes)

# 4. Deeper: the Infra Job record carries the full error detail:
planton infra job list <infra-component-id> -o json
planton get infra-job <ij_id> -o json
planton infra job stream-progress-events <ij_id>   # tail the engine output directly
```

Typical reading of `status` output: a `REASON` starting "Nothing ran:
environment <env> may not use the <provider> connection <slug>" is a missing
connection authorization — no Infra Job started and nothing in the cloud
changed (the follow says "Refused before any resource ran"); the sentence
carries the `planton connection auth create …` fix, a mutation to confirm.
A node with result `failed` and a
`REASON` mentioning "No provider connection available" or
"kubernetes-provider-connection … not found" is the wiring class — fix per
`infra.kubernetes-on-cluster.md` / `infra.issue-catalog.md`. A failure naming cloud
concepts (subnets, IAM, quotas) is an infrastructure class — the engine logs
from step 3 carry the provider's own error, and `infra.deployment-model.md`
explains how to map it back to the module and spec field.

A cloud refusing a permission is its own class. The job's sentence leads its
errors ("AWS refused rds:AddTagsToResource. …"), and the Infra Job record
(`planton get infra-job <ij_id> -o json` spells it `status.permission_refusal`;
`get_infra_job` over MCP spells it `status.permissionRefusal`) carries the
facts: the cloud, the permission, the kind, the engine, the connection and whose
refusal it is (`refusal_class`, `refusalClass` over MCP), decided by Planton
when the job failed. The failed step carries the same refusal under
`status.iac_operations.<step>`:

| `refusal_class` | Whose it is | What to do |
|---|---|---|
| `catalog_gap` | Planton's: the kind's permission list lacks it | tell the person, and offer to report it (`craft.filing-platform-gaps.md`) |
| `outside_grant` | the connection's grant doesn't cover it (the kind isn't picked, or it needs Organization Access the grant leaves out) | Update the Grant on the connection (its Permissions section), then rerun |
| `grant_not_applied` | the grant covers it, the identity doesn't hold it | wait a minute after a change; still refused, `planton connect <cloud> verify <slug>` and follow its `blockedFix` (the command or page that applies the grant again), then rerun |
| `own_identity` | the connection signs in as the company's own identity | whoever owns that identity grants it the permission; rerun |
| `denied_by_policy` | a policy in the account refuses it | whoever owns the account's policies allows it; granting alone changes nothing |
| `unnamed` | the cloud didn't say which permission | compare the kind's `iac/permissions.yaml` with what Verify says the connection holds |

Azure also checks what a resource points at, not only the resource itself: a
flow log needs write on the network it logs, and a private endpoint needs
connection approval on the service it reaches. When Azure says `LinkedAuthorizationFailed`, or `Unable to verify
access to resource` with no permission named, look at the resource in that
message: the identity lacks access there, often because it sits in another
resource group or subscription than the connection covers.

Read the class; never guess it from the sentence. A job without
`permission_refusal` ran before Planton classified refusals: read the engine's
error and reason the same way. A failure saying a
resource **already exists** is the unrecorded-resource class (an earlier run
created it, then died before recording it in state) — repair by importing,
never by delete-and-retry: read `infra.state-import.md`.

## Large records are files, not pipes

Pipeline, Infra Job, and full-resource records run long. Fetch a big record
ONCE into a hidden scratch file inside the folder you were given, then read
and search the FILE with your file tools:

```
mkdir -p .scratch
planton infra pipeline status <infpipe_id> -o yaml > .scratch/pipeline.yaml
planton get infra-job <ij_id> -o yaml > .scratch/infra-job.yaml
```

Never pipe a record through improvised scripts to slice it, and never
re-fetch the same record to look at a different part — the file already has
every part. `.scratch/` is a hidden path, so it stays out of the user's
canvas and file tree; it lives inside your folder, so it is inside your
filesystem boundary. Clean it up when the diagnosis ends if the user asked
for tidy folders; otherwise it is harmless working memory.

## Reading back and comparing a manifest

```
planton get <Kind> <name> -o yaml            # an Infra Component AS ITS MANIFEST: kind, metadata
                                             # (id included), spec, status.outputs; camelCase keys
planton get <Kind> <name> -o yaml --envelope # the stored InfraComponent wrapper instead
planton service get <slug> [-o json]         # the service's stored record (the service.yaml shape)
planton diff -f <manifest>                   # the local file vs what is stored for it
planton validate -f <manifest>               # offline check; every document in the file
```

`get -o yaml` uses the manifest dialect (camelCase: `status.outputs.vpcId`);
`-o json` uses proto field names (`status.outputs.vpc_id`). Read a key by
the name the chosen format prints. A secret output reads as its `$secret/`
reference, never the value.

`diff -f` takes one manifest per file, leaves status and platform stamps out,
and answers by exit code: 0 applying would change nothing, 1 they differ (a
unified diff; `-o json` gives `differs` and `changes[]`), 3 "Nothing Stored
Yet". It is read-only — the check before proposing an apply.

Two refusal banners, two owners: **Manifest Isn't Valid** is the CLI's own
offline check (`apply`, `service register`, `validate`) refusing a file
before sending it — fix the field it names (`validate` on a multi-document
file names the document: "document 2 of 2 (name): …"); **Request Refused** is the server
refusing a request as invalid, nothing changed — relay its reason.

## What would a deploy change? A plan that can never apply

```
planton tofu plan <Kind> <name>              # an OpenTofu component; `terraform plan` likewise
planton pulumi preview <Kind> <name>         # a Pulumi component
planton tofu plan <Kind> <name> --destroy    # what a teardown would remove
```

Each starts a plan-only Infra Job: it reads the live cloud inside the plan,
writes nothing (not the recorded state, not the resource), prints the diff,
and ends. It has no apply step and never waits for approval, so nothing can
make it change infrastructure: run it freely to verify a takeover or show
the person a change before they deploy. A plan answers "what would a
deploy change?"; "was anything changed outside Planton?" is a drift check
(below). It exits 1 when the job fails (so does every command that follows
its job: `apply`, `destroy`, `refresh`), so a burst of plans in a script can
trust the exit code. The plan stays on the job: `planton get infra-job <ij_id>
-o json` carries it under `status.iac_operations.update_preview.snapshot`
(`destroy_preview` for a teardown) -- `summary` counts creates, updates,
deletes and replacements, `resource_diffs` holds each resource's diff.
Platform-tools twin: `plan_infra_component` (`destroy: true` for the
teardown), then `get_infra_job` on the returned id.

Not to be confused with `planton tofu apply --pause-for-approval`: that is a
DEPLOY that plans, then waits for someone to approve before applying -- a
mutation, and its approval is a person's decision, never yours.

## Was anything changed outside Planton? A drift check

```
planton infra component drift check <ic_id>                      # or: <Kind> <name>, as tofu plan takes
planton infra component drift show <ic_id>                       # its latest verdict, without checking again
planton infra stack drift check <stack> --env <env>              # every resource the stack holds
planton infra stack drift show <stack> --env <env>
planton service drift check <service> --env <env>               # every resource the service runs there
planton service drift show <service> --env <env>
```

A drift check compares what Planton recorded when it last applied a
resource with what is really in the cloud, setting by setting, and writes
nothing. It never waits for approval, so run it freely; it is the answer
when the user asks whether the cloud still matches, or suspects someone
edited a resource by hand. A resource check follows its job; a stack check
follows until every resource has its verdict. Each verdict is In Sync,
Drifted (with each change: the setting, the value Planton applied, the
value in the cloud now, a secret only as "Hidden value changed", a
resource deleted by hand as "Deleted Outside Planton"), or Couldn't Check
with its reason. Only settings count: a value the cloud computes for itself
(a timestamp, a resource version, a machine's running state) is never
drift, because no manifest sets it and no deploy could put it back. `-o json` and `-o markdown` carry the same. Exit codes:
`0` checked, `1` a resource could not be checked, `2` the check could not
run; `--detailed-exitcode` adds `4` for drift found. A resource Planton
never deployed is refused: there is nothing to compare with.

Drift found means the next plan or deploy that reaches the resource puts
the declaration back, with the reason "Drifted: 3 changes made outside
Planton". Putting it back on purpose is, for a stack's resource,
`planton infra stack reconcile <stack> --env <env>` (a plan you show and
the user approves; read `references/infra.deployed-stacks.md`),
`planton service redeploy <service> --env <env>` for a service's resource
(read `references/service.delivery-verbs.md`), or a fresh deploy for a
resource deployed on its own. Keeping the cloud's change means carrying the
value into the template, the service's configuration or the manifest. Which
one is the user's call. Platform-tools twins: `check_infra_component_drift`,
`get_infra_component_drift`, `check_infra_stack_drift`,
`get_infra_stack_drift`, `check_service_drift`, `get_service_drift`,
`redeploy_service`.

A refresh is different: `planton tofu refresh` writes what it reads into
the recorded state, a platform mutation. Never use it to look for drift.

**A rename is not cosmetic.** `planton rename <Kind> <id> -n <name>` (and
`rename_infra_component`) changes the name the component's IaC module is
given at its next deploy, and most kinds use it as the resource name in the provider:
the next deploy replaces that resource unless the kind's spec has an
explicit cloud-name field holding the current name. Read the kind's schema
for such a field before proposing a rename of anything deployed, and plan
after it.

## What shipped, counted

```
planton shipped yesterday --tz Asia/Kolkata -o json          # yesterday in that zone
planton shipped 2026-12-01..2026-12-07 --tz America/New_York # a range of days
planton shipped today --env prod                             # today so far, prod's deployments and infrastructure
```

`shipped` counts what shipped over whole days in a time zone, exactly, from
the records: pushes received and what each did, runs by trigger and
outcome, deployment attempts by environment and outcome, CI runs, and
infrastructure changes with their monthly cost change. `--tz` takes a region
name or `UTC` (without it, the machine's own zone); days are `today`,
`yesterday`, a date, or `<from>..<to>`, at most 92. `-o json` is the shape
the MCP tool `get_delivery_facts` returns. Read
`references/craft.organization-activity.md` ("Count What Shipped") before
reporting it.

## What changed, and who changed it

```
planton activity --since 24h -o json            # the organization's feed, newest first
planton activity --env prod --failures --read-state unread -o json # failures not inspected
planton activity decisions -o json            # current decisions; org-wide, omit --env
planton activity --mine --since 7d -o json      # the person's own changes
planton activity <Kind> <name> -o json          # one resource's activity
planton activity --this-session -o json         # everything this agent session changed
planton activity --agent codex --since 7d      # what one coding agent changed (or --agent any)
planton history <Kind> <name>                   # one resource's field-by-field versions
planton history <version-id> -o json           # the exact saved version and introduced diff
planton diff <version-a> <version-b> -o json    # compare two saved versions
planton activity mark-read <activity-id>       # MUTATION: mark its current failure inspected
planton activity mark-unread <activity-id>     # MUTATION: mark its current failure uninspected
```

`activity` is the answer to "what changed", "what broke" and "who touched
it": one card per change a person or their CI made, by hand or through a
coding agent, with who, what, when, and how its run ended.
Platform housekeeping never appears,
and every card is trimmed to what the signed-in person may open, so an empty
page is "nothing you may see in this view", never a refusal. It covers the
whole organization; `--env` narrows only when passed. Windows (`--since`,
`--until`) take `24h`, `7d`, `30d`, any `<n>h` or `<n>d`, or an RFC 3339
moment; `--area` takes `infrastructure`, `services_pipelines`,
`connections_credentials`, `configuration_secrets` or
`organization_members`. Each card's `spec.source` names the run behind it:
read a failed service run's logs or an Infra Job from there, and a
configuration change's diff with `history <version-id>`. For briefing and
review semantics, read `references/craft.organization-activity.md`: decisions,
unread failures and changes use different scopes. Read-state writes require
explicit intent; the CLI fetches a current observation, not an earlier
reviewed snapshot. Listing never marks anything Read.

When you run `planton` from inside a coding agent, every change you make is
recorded as the person **and** you ("Priya Rao and Claude Code"), with your
session. Before you report work as done, run `planton activity
--this-session -o json` and check that what you changed is exactly what you
meant to change; name anything unexpected. `--session <id>` reads another
session's changes (each card carries `spec.actor.agent.session_id`), and
`--agent` takes `claude`, `cursor`, `codex`, `planton-assistant`, `other`, or
`any`; declared aliases such as `claude-code` also work.
`--this-session` refuses in a terminal that runs inside no agent session.
Use the activity reference's capability checks when a command or server
operation is unavailable; an installed skill does not update the CLI or
backend. Authentication and partial-response failures are not empty history.

## Watching a running deploy (humans; agents prefer snapshots)

```
planton follow <run-id> --plain             # any run, its kind read from the id's prefix
planton infra pipeline stream-status <id>   # status lines until terminal
planton service follow <service> <number>   # a service run by its handle ("Run #128"),
                                            # or by its id; logs, rerun, cancel and both
                                            # gate resolvers take the same two forms
```

Streams block until the pipeline finishes — in a session, prefer polling
`status` between other work over holding a stream open. `planton follow`
reads the id's prefix (`ij_`, `infpipe_`, `svcpipe_`; an `extrun_` run is
GitHub's, so it names `planton service logs` instead) and answers by exit
code: `0` the run is done, `1` it failed or was cancelled (or the id names
no run), `3` it waits for a person, and the line before says who runs
what. Branch on the code, never on the words. A command that files a
request instead of applying (an apply, rerun or undeploy into a protected
environment) ends `0` with the review lines: the filed request is its
outcome, and deciding it is a person's act. `3` is a run already in
flight that stopped for a person. `planton destroy` and `planton purge`
of a component end the same way: in a protected environment the
teardown stops before changing anything, exits `3` and names
`planton infra job resume <id>`, which is an approver's decision, never
yours. A purge deletes the record only after that teardown is done.

## Running something again: `planton rerun`

```
planton rerun <run-id>                      # any run; follows it to the end
planton rerun <run-id> --no-follow          # starts it and returns
```

`planton follow`, `planton cancel` and `planton rerun` take any run's id
and read its kind from the prefix: `ij_` an Infra Job, `infpipe_` a stack
run, `svcpipe_` a service run, `extrun_` an external CI run. Any other id
exits 1 naming the four. A rerun is a platform mutation: say what it runs
again and confirm first. When the rerun still destroys or replaces
something it asks; `--yes` answers, once the user agreed (or told you to
carry on without asking). `--failed-only`, `--job` and
`--debug-logging` work only for an external CI run and are refused
elsewhere. Exit codes: `0` done, or a request is waiting for its approver
(relay the review link); `1` it failed or was refused; `3` a person must
decide. The noun-scoped forms (`planton infra pipeline rerun`,
`planton service rerun`) behave the same.

## Reading a value in a script

A lookup that finds nothing is an answer with its own exit code, and its
sentence goes to stderr, so stdout carries only a value that exists:

```
v=$(planton variable get db-host -o plain)   # exit 0 found, 3 not found, 1 could not ask
planton secret get db-password --reveal -o plain   # same contract; so do env get and planton get <Kind> <id>
```

Branch on 3 for "not declared" (create it, or fall back) and treat 1 as a
failure to reach or ask the instance -- never parse the banner's words.

Not found also covers what you are not allowed to know about. A record in an organization you are not part of answers exactly like a record that does not exist: the same exit 3 and the same sentence, whether you named it by id or by organization and slug. So exit 3 against another organization never proves a name is free there; check the instance and organization first (`planton context get`). Inside an organization you belong to, a record you may not read is a refusal, not a miss: the Access Needed banner names the roles that could and who can grant them, and the command exits 1.

## On a self-hosted instance

`planton instance show` reads `deployment_kind: self_hosted`; the same CLI
talks to it, plus the administration verbs. Read freely:

```
planton instance show | list | path          # the manifest, the roster, the credentials directory
planton whoami                               # who the token says you are
planton can-i <action> [--env <env>]         # exit 0 allowed, 2 denied, 1 error; a denial names the role classes
planton access [--for <email>]               # who has access here, or what one principal holds
planton explain-access …                     # why an access holds, path by path
planton directory groups | preview | mappings   # the directory's groups, a rule's blast radius, the rules with sync health
```

Verbs that change access -- `grant`, `invite`, `team`, `service-account`,
`api-key`, `directory map` / `unmap` -- are mutations (confirm, `--yes` only
non-interactively). The craft around them is the `self-hosted.*` references:
front doors and `login --local` (`self-hosted.front-doors-and-the-cli.md`,
`self-hosted.identity-primary-and-break-glass.md`), mapping
(`self-hosted.identity-mapping.md`).

## The company's logo

```
planton branding show                                       # the logo shown, its served addresses, who set it
planton branding set-logo logo.png [--dark-theme light.png] # one change sets both versions
planton branding clear-logo [--dark-theme]                  # back to Planton's mark, or drop only the dark-theme version
```

The scope follows the instance: on a self-hosted install one logo covers the
whole installation (installation administration access; `--org` is refused),
and on planton.ai each organization carries its own (`--org` or the current
context; Owner or Infrastructure Admin; the console's Settings → General →
Logo). `set-logo` and `clear-logo` are mutations: confirm first. When a logo
would be hard to see on the dark theme, `set-logo` and `show` say so and print
the `--dark-theme` command to run. The craft is
`self-hosted.branding.md`.

## Connecting a cloud

```
planton connect gcp --project <project> -o json      # the plan; writes nothing ("written": false)
planton connect gcp --project <project> --print-documents   # the exact setup script and every permission
planton connect gcp verify <slug> -o json            # what a connection can deploy, and the trust it presents
planton connect gcp cleanup <slug> -o json           # what deleting it leaves in the cloud, and the removal script
planton connect aws --profile <profile> -o json      # AWS: the account the profile signs in to
planton connect azure --subscription <id-or-name> -o json   # Azure
planton connect digitalocean --print-documents       # the token's scopes; the token comes from DIGITALOCEAN_TOKEN or stdin
planton connect cloudflare --print-documents         # the same for CLOUDFLARE_API_TOKEN
planton connect gcp detect                           # deploy with this machine's sign-in instead (Runner Identity)
planton delete GcpProviderConnection <slug>          # delete (AwsProviderConnection, AzureProviderConnection, DigitalOceanProviderConnection, CloudflareProviderConnection)
```

The bare `connect` verbs and `delete` are mutations; `verify`, `cleanup` and every `-o json` without `--yes` are read-only. `aws` and `azure` take the same `--print-documents`, `verify`, `cleanup` and `-o json` as `gcp`. The whole journey -- what to explain, the plan, the yes, the verdict, every refusal -- is `infra.connecting-clouds.md`.

## The organization's custom domain

```
planton custom-domain get                       # the organization's domain and its state (exit 3: none)
planton custom-domain set <name> --no-wait      # set it; prints the one record to add
planton custom-domain prompt -o json            # the setup guide: the record, the DNS host, its command
planton custom-domain verify --wait --timeout 8m -o json  # Check Now until Live (exit 0) or a diagnosis (exit 2)
planton custom-domain delete --yes              # remove it
```

Team plan, hosted Planton only; `--org` names the organization. `set` and
`delete` are mutations: confirm first. The whole loop, every state's fix and
the DNS change are `organization.custom-domain.md`.

## An organization's agents

```
planton agent list                              # each agent: standing, last run, sponsor
planton agent get <agent>                       # its schedule (on/off), next run, events, deliveries, skills, tools, page
planton agent runs <agent>                      # its runs, newest first: kind, end, cost, key revoked
planton agent run <agent> --test                # a test: the whole job, delivered nowhere (a run spends)
planton agent run <agent> --note "<info>"       # a real run now (mutation: its work is delivered)
planton agent run follow <agent> <number>       # follow one still working, then print what it wrote
planton agent run cancel <agent> <number>       # stop one (mutation: confirm first)
planton skill list                              # the skills an agent can be given, by name
planton whoami                                  # your own account id (ida_...), for a delivery to you
```

An agent is made and changed with `planton apply -f agent.yaml`; `apply`
prints only that it applied, so read `planton agent get` after it for the
standing and the page. Pass `--org` on every command when `planton context
get` says no context is set. `planton agent` is offered only where agents
are: when the CLI says it has no such command, use the MCP tools or say
agents aren't here. The loop, the rules and every refusal are
`organization.agents.md`.

## An organization's webhooks

```
planton get Webhook <name>                                # what was saved: events, environments, the secret holding the address
planton webhook test <webhook>                            # send webhook.test now: the endpoint's status, latency and answer
planton webhook deliveries <webhook> [--state failed] [--since 6h]   # how it delivers (Never Sent included), then each delivery
planton webhook deliveries <webhook> <whd_...>            # one delivery: every attempt and the body sent
planton webhook redeliver <webhook> --failed-since 6h     # send again what failed or was withheld (mutation)
planton webhook pause <webhook> --yes                     # stop delivering (mutation: confirm first)
planton webhook resume <webhook> --yes                    # start again; a stopped one sends a test first (mutation)
planton webhook rotate-secret <webhook> --yes             # a new signing secret; the old one signs 24 hours more (mutation)
```

A webhook is made with its address in a secret, piped in
(`printf '%s' "$URL" | planton secret set <webhook>-webhook-url --string`),
then `planton apply -f webhook.yaml` with a `name` and a `slug`. Pass `--org`
on every command when `planton context get` says no context is set. The
signing secret is the person's to reveal (`planton webhook reveal-secret
<webhook> --reveal` in their own terminal), never an agent's. The loop, the
rules and every failure are `organization.webhooks.md`.

## Generic escape hatches

Any resource, any kind: `planton get <kind> <id> -o json` (e.g.
`get infra-pipeline`, `get infra-component`, `get infra-job`) and
`planton search [text] --kind <kind>` (a platform kind: `service`,
`variable`, `infra_component`, …) for kinds without a noun-scoped list. The
noun-scoped verbs above are the preferred, discoverable path. The search text
also matches a kind's name: `planton search "cloudflare worker"` (or
`CloudflareWorker`) lists every Cloudflare Worker, whatever each is called.
