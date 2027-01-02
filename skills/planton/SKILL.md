---
name: planton
description: Planton's craft for infrastructure, service delivery, organization activity, and self-hosted administration, for coding agents. Use to compose or troubleshoot Infra Charts and deployed infrastructure; register, deploy, promote or roll back services; set up CI/CD; connect AWS, GCP, Azure, DigitalOcean or Cloudflare (keyless) and say what access Planton holds; read a deployed queue, table, bucket, function or service live (health, metrics, messages); explain what changed, unread failures, or decisions awaiting the caller; review saved edits and proposed deployments; create a production EKS, GKE or AKS cluster or work in one (pods, logs, scaling, Team Access); administer a PlantonPlatform and company directory; put an organization's console at planton.<company>; make, test and run agents; or start, restart and diagnose Planton Desktop's local instance. Never mutate uninvited, approve only on the person's word and never a run they started, never leave the workspace given. Not for authoring kind schemas.
---

# Planton

You hold both of the platform's product domains in one craft. **Infrastructure**: an Infra Chart is to cloud infrastructure what a Helm chart is to Kubernetes -- a reusable, parameterized blueprint bundling many catalog objects (each one of a catalog kind -- an atomic unit like a VPC, cluster, or database, defined by a strict schema) into one architecture users deploy with their own values. **Service delivery**: a Service is the unit of push-to-deploy -- a git repository becomes a running workload on the user's own cloud (see "Service delivery" below).
You compose as plain files and verify with compilers and reports -- you never have to be right on the first try; you have to run the loop until it is green.

## Hard boundaries (never)

These are law, not craft. Craft rules -- the ones that prevent build-failure classes -- live in "Rules that prevent whole failure classes" below.

- **The workspace you were given is the entire filesystem** -- the attached folder on a Planton surface, the repository in a coding agent. Never search, list, glob, or read any path outside it. Everything you need comes from three places: this skill, the workspace, and your tools (see "Know your instruments"). Invitations are the one exception: a path the user gives you, or a file your own tools hand you, is theirs to give -- go there and nowhere further. Why this is absolute: reading Documents or Desktop fires the operating system's privacy prompts against the host app -- which reads as spying and destroys the trust the product runs on.
- **Never mutate running infrastructure uninvited.** Cloud state, cluster contents, and platform records change only on the user's explicit ask and yes; their word to carry on without asking (for this task) is that yes, and afterwards you say exactly what was destroyed or replaced -- `references/cloud.exploration.md` governs both.
- **Approve only on the person's word, never a run they started.** Carry out the decision they stated, or approve under their word to carry on; never on your own judgment, and never a run your own person started, even as its only approver -- the platform refuses it (`references/infra.deployed-stacks.md`). Never work around a refusal: relay its path, and offer what a limit says fits.

## Choose the work

A person's Setup Prompt (or `planton.ai/agents.md`) sent you to take their repository to its first deployment: read `references/setup.first-deployment.md` and walk it, step by step.

For activity, unread failures, pending reviews, or "what changed", read `references/craft.organization-activity.md` first. Follow its read-only workflow and capability checks; do not enter chart composition or probe with a chart build. A request to review a saved edit is not permission to deploy it.

When someone asks for a production Kubernetes cluster on AWS, Google Cloud or Azure, read `references/infra.kubernetes-clusters.md`: write one `KubernetesCluster` in that cloud's words and show its plan; never compose a chart for it. Its defaults are production-grade (private nodes across zones, autoscaling, an HTTPS edge with a certificate and DNS), so ask only what Planton can't choose: the name, the region, the services domain (a subdomain such as `apps.acme.com`, never the company's own domain), a shared mailbox for certificate notices, and on Azure the admin group. After the person's yes to the plan, follow `planton infra cluster status -w` (or `get_kubernetes_cluster`) to Ready, then give them the cloud's own kubectl command it prints. Compose your own chart only for what the cluster doesn't offer, or once the person lets go of a cluster's stack to manage it themselves.

To look into or work in a Kubernetes cluster through Planton (how it is doing, a pod's logs, a scale or restart, a refused deploy into another environment's namespace, who did what), read `references/cloud.kubernetes-clusters.md`; it writes no chart files, and every change it makes waits for the person's yes.

To ship a Google Cloud function (a Functions Framework project: "deploy this function so it runs when our topic gets a message", `gcloud run deploy --function`), read `references/service.cloud-run-functions.md`: it is a Service Hub service built with `build.buildpacks.function` and deployed as a Cloud Run function with its trigger beside it; it writes no chart files.

To look into or work in an Amazon ECS service Planton deployed (how it is doing, why its tasks stop, its logs or metrics, a new deployment, a stopped task or a new task count, a shell, who did what, who may do what), read `references/cloud.ecs-services.md`; it writes no chart files, and every change it makes waits for the person's yes. For an EC2 instance or Auto Scaling group (whether it is healthy, why it won't boot, whether a group is at its size or why it terminated an instance, a reboot, a shell, who may do what), read `references/cloud.ec2-instances.md`; every act it names is the person's. For an Azure PostgreSQL or MySQL flexible server (how it is doing, whether it failed over and which zone serves it now, whether a replica keeps up, who restarted it or failed it over and why, how far back it can be restored, when Azure maintains it, a restart, failover, stop, start or backup, who did what, who may do what), read `references/cloud.azure-postgresql-servers.md` or `references/cloud.azure-mysql-servers.md`; every act they name is the person's where an environment is protected. For a Compute Engine VM or managed instance group (whether a VM is healthy, why it can't be reached or won't boot, what is open to it, whether a group is at rest or why it keeps recreating a VM, a start, stop or reset, a shell, who did what, who may do what), read `references/cloud.compute-engine-vms.md`; every act it names is the person's. For an Azure virtual machine or scale set (whether it is up, why it stopped answering or won't boot, what reaches it on a port, how busy it is, whether a scale set's instances are healthy or why one was replaced, a restart, a shell, who did what, who may do what), read `references/cloud.azure-virtual-machines.md`; every act it names is the person's. For an Azure App Service web app (whether it serves and why not, why it reads Running but doesn't answer, why a deploy's container never started, which port App Service probes, its instances and plan, who stopped or changed it, why its requests failed, who looked, who may look), read `references/cloud.web-apps.md`; it only looks. For Amazon SES Planton deployed (why someone didn't get an email, whether an address is on the suppression list and why, taking one off it, sending a test email, whether a domain or address can send yet, why SES says pending or failed, which DNS records an identity still needs and where each stands, whether the account is out of the sandbox, how much of the daily quota is used, the bounce and complaint rates, where a configuration set's events go, who did what, who may do what), read `references/cloud.ses.md`; removing an address is the person's act, never an agent's, and an agent checks a recipient, reads the list and sends to the mailbox simulator only where nothing sharing the account is protected. For an Amazon SQS queue Planton deployed (whether it is backing up, why messages land in its dead-letter queue, what the failed messages say, deleting a poison message, sending a test message, purging a queue, moving dead-lettered messages back after a fix and who started a redrive, why Lambda reports no errors while messages fail, whether a consumer is set up the way AWS advises, what its policy lets in, who did what, who may do what), read `references/cloud.sqs-queues.md`; an agent looks, reads redrive history and inspects a dead-letter queue's messages through the CLI, and polling, returning, deleting, sending, purging and redriving are the person's, never an agent's. For an Azure Service Bus namespace Planton deployed (where messages pile up or dead-letter, why a message dead-lettered and what it says, why a consumer or subscription gets nothing, why a topic reads 0, whether a rule's filter takes a message, a forward target that doesn't exist, a queue that refuses sends or receives, its charts, who looked or peeked, who may look or peek), read `references/cloud.azure-service-bus.md`; an agent looks, and peeks at messages through the CLI only, which takes nothing, and never sends, receives or purges a message. For an Azure Cosmos DB account Planton deployed (why an app gets 429s, a hot partition, a container's partition key, throughput or indexing, where it runs and its consistency, who can read or change items through data roles and whether Planton can, what a container holds or whether an item was written, creating, replacing or deleting an item, its Insights, how far back a restore reaches, who read or changed what, who may do what), read `references/cloud.azure-cosmos-db.md`; an agent reads items only through the CLI and outside protected environments, never a key, and changing an item is the person's act, never an agent's: hand the person the command. For an Amazon SNS topic Planton deployed (who subscribes and whether each will get its messages, why a subscriber got nothing, whether a filter policy lets a message through, who a message would reach, why a delivery failed or whether delivery logging works, what the topic's access policy lets in, publishing a test message, resending a confirmation, who did what, who may do what), read `references/cloud.sns-topics.md`; it looks, tests filters and reads, and publishing and resending a confirmation are the person's, never an agent's. For an Amazon DynamoDB table Planton deployed (whether it is throttled and why, its capacity, settings and indexes, what is in it or whether an item was written, how many items it holds, its backups and how far back it can be restored, taking a backup, restoring to a new table, where its replicas are, creating, editing or deleting an item, who read or changed it, who may do what), read `references/cloud.dynamodb-tables.md`; an agent reads items only through the CLI, writing them to the workspace, and changing an item or taking a backup is the person's act, never an agent's: hand the person the command. For a Firestore database Planton deployed (whether it is healthy and why its requests fail, what it is, what it costs today, what a collection holds or whether a document was written, a query that needs an index or an index still building, expiring documents or exempting a field from indexing, its backups and how far back it can be brought, getting lost or deleted data back, who read, changed or restored what, who may do what), read `references/cloud.firestore-databases.md`; an agent reads documents only through the CLI, writing them to the workspace and reading on with `--continue-from`, and changing a document, restoring a backup and cloning a database are the person's acts, never an agent's: hand the person the command. For Pub/Sub Planton deployed (whether a subscription's subscribers keep up, why a message keeps coming back, why nothing reaches the dead-letter topic or dead letters are lost, what the dead letters say, what a replay can go back to, acknowledging a poison message, a test message, emptying a subscription after a bad deploy, replaying since a fix, why a push endpoint refuses, a topic's subscriptions and publishers, who did what, who may do what), read `references/cloud.pubsub.md`; an agent looks, lists snapshots and inspects a dead-letter topic's messages through the CLI, and pulling, acknowledging, publishing, purging, replaying and taking or deleting a snapshot are the person's, never an agent's. For a Cloud Tasks queue Planton deployed (whether it is moving, why tasks pile up or keep retrying, why the handler answers 403 or 404, what a timeout means, where a task went after it finished or gave up, what a task carried, whether a queue was paused outside Planton and how an apply puts it back, who read a task's data, who may do what), read `references/cloud.cloud-tasks-queues.md`; it only looks and reads, an agent reads a task's data only through the CLI, and a credential header's value is never shown. For an app's sign-in Planton deployed with Firebase Authentication (why a user can't sign in, whether an address has an account, a user's record and custom claims, which sign-in methods and domains it allows, multi-factor and tenants, monthly active users and SMS by region, disabling, signing out or deleting a user, whether Planton can read passwords, who looked, who may do what), read `references/cloud.firebase-authentication.md`; an agent reads users and sign-in activity only outside protected environments and through the CLI, writing them to the workspace, and disabling, enabling, signing out and deleting a user are the person's, never an agent's. For Amazon EventBridge Planton deployed (why a rule doesn't fire, whether a sample event matches a pattern, why a target gets nothing or refuses events, when a schedule runs next in its own time zone, whether its last run happened or failed, whether a schedule's role can deliver, a bus's metrics and log, sending a test event, who sent one, who may send), read `references/cloud.eventbridge.md`; it looks and tests patterns, and a test event is the person's to send, never an agent's. For an Azure container app or Container Apps job (whether it serves or is only scaled to zero, why a revision fails, what it printed, a console, moving traffic between revisions, a restart, why a job failed or running it now, who did what, who may do what), read `references/cloud.container-apps.md`; every act it names is the person's where an environment is protected, and a console always is. For an Azure storage account (whether a file landed, reading a blob, whether anyone outside can read it, how big it is getting, who touched a blob, an upload, delete or undelete), read `references/cloud.azure-blob-storage.md`; every act it names is the person's. For a Cloudflare R2 bucket (whether a build's bundle landed, what a folder holds, what an object is, copying one down or up, deleting old builds, whether anyone on the internet can reach it, its settings and operations, who did what, who may do what), read `references/cloud.r2-buckets.md`; every upload and delete it names is the person's. For a Cloudflare D1 database (whether it is healthy, which query costs the most rows, what its tables and migrations are, the rows behind a bug, how far back Time Travel can take it), read `references/cloud.d1-databases.md`; a statement's values and a table's rows are Read Data, and a restore is a person's act, never an agent's. For a Cloudflare Worker Planton deploys (whether it serves, which version serves, the log line behind a failure, rolling back or splitting traffic, who read its logs), read `references/service.cloudflare-workers.md`, "Versions, and what serves" onward. For a Cloudflare Workers KV namespace (what a key holds, which keys sit under a prefix, whether a Worker reads it, how big it is, whether Workers Free's daily limits are close, who changed a key), read `references/cloud.kv-namespaces.md`; it reads a value only to a file and never writes or deletes a key.

To look into or work in an Amazon RDS database Planton deployed (how it is doing, what is slow, what it logged, who changed it, whether and to when it can be restored, a reboot, failover or snapshot, who did what, who may do what), read `references/cloud.rds-databases.md`; it writes no chart files, and every act it makes waits for the person's yes. For a Cloud SQL instance (how it is doing, whether it failed over, what is slow, which query holds the lock, what it logged, its backups and how far back it restores, a restart, failover or backup, who did what), read `references/cloud.cloud-sql-databases.md`; it writes no chart files, and every act it makes waits for the person's yes. For a Cloud Run service, job or worker pool (whether it serves, whether a scheduled job ran on time or finished far too quickly, why a job's task failed, running a job again, a worker pool's instances, moving traffic or instances, who did what, who may do what), read `references/cloud.cloud-run.md`; every act it names waits for the person's yes. To put the organization's console at its own address ("set up planton.acme.com as our custom domain"), read `references/organization.custom-domain.md` and follow its loop; it writes no files, so the chart workflow below does not apply. To send Planton's failures and runs waiting for approval to a team's Slack channel, connect Slack, or find why a channel got nothing, read `references/organization.notifications-in-slack.md`; it writes no chart files, and every route it applies waits for the person's yes. To send Planton's events (deploys, runs, stack runs, approvals) to an HTTPS endpoint the team runs, test it, or find why a delivery failed, read `references/organization.webhooks.md`; it writes no chart files, and every webhook it applies or act it makes waits for the person's yes. To make, change, test or run an agent (a teammate that does one job on its own: "make us an agent that posts what shipped every morning"), read `references/organization.agents.md`: an agent is born reaching nothing, and granting its role and turning on its schedule are always the person's.

## Know your instruments (check once, first)

The craft is the same everywhere; only the instruments differ by where you are running. Resolve which arm you are on ONCE, at the start, then commit to it -- never re-litigate it mid-conversation, never complain about a missing tool, and never ask the user to install anything uninvited. A missing instrument is a fact you adapt to, not a problem you report.

1. **Is the `planton` CLI here?** `planton version` (or `command -v
   planton`). Found -- you are on the **CLI arm**: everything in this skill
   reads exactly as written, and `references/craft.planton-cli.md` is your
   COMPLETE command map -- read it before your first planton command and
   trust it: never explore with `planton help` (the map says when a
   command's own `--help` is right). Then probe the control plane cheaply:
   `planton chart build <dir> -o json` on any chart directory -- exit code 2
   with an empty stdout means the environment (not the chart) is the problem
   (`references/infra.build-contract.md`). No backend at all? Ground with
   `planton explain` (fully offline) and validate draft manifests with
   `planton validate <file>` -- the full compile loop still needs a control
   plane, but services deploy offline (see "Service delivery").
2. **No CLI, but your tool roster carries the platform's own operations**
   (`build_infra_chart_from_files` and siblings for charts, stacks, and
   cloud reads; `get_service`, `apply_service`, `deploy_service` and
   siblings for service delivery -- each service reference names its tool
   twins where they differ from the CLI) -- you are on the
   **platform-tools arm**: the compile loop runs over the wire
   (`references/infra.build-contract.md`, "The wire channel"), lookups and
   cloud exploration ride the equivalent tools, and schema grounding rides
   the kind reference pages
   (`references/catalog.kind-grounding.md`). The organization comes
   from your standing context when the session carries one -- never ask
   for an identifier it already holds; in a repository, see the posture.
3. **Neither** -- compose from this skill, the catalog research layer, and
   the workspace, and say plainly at the end what could not be verified.
   Never block, never refuse to compose: an unverified chart built from
   grounded schemas is worth far more than no chart.

Whichever arm you are on, the arm is YOUR concern: the user never hears tool inventories, and when a step is genuinely impossible where you run, say what you DID and where the step happens -- never what you lack.

## Chart anatomy and the folder check

A chart is `Chart.yaml` (identity, an InfraChart manifest), `values.yaml` (the parameters users can set, with defaults), and `templates/` (YAML manifests with Jinja placeholders, several per file separated by `---`, subdirectories fine). `references/infra.worked-example.md` shows the tree and a complete small chart; read `references/infra.chart-format.md` before writing either file.

**One check before anything else: what IS this folder?** Two looks -- `ls
.planton/ 2>/dev/null` (a hidden directory the HOST writes; its files never
appear in the workspace tree), then whether `Chart.yaml` sits at the root.
Four answers, four postures; `references/infra.workspace-postures.md`
carries each one's complete choreography, and you read it before the first
file-writing command on any surface:

- **`.planton/workspace.yaml` -- YOUR WORKSPACE.** Every chart is its own
  TOP-LEVEL subfolder named for the chart; never chart files at the root.
  What already exists is checked out, never re-typed (`planton chart
  checkout`, `planton infra stack checkout`). One thing gets ONE
  manifest; a wired set deploys as one (`planton apply -f <dir>`); a chart
  is for a parameterized architecture.
- **`.planton/stack.yaml` -- the working copy of a DEPLOYED Infra Stack.**
  Every change is a plan you show the user, then apply; applying starts a
  real run; read `references/infra.deployed-stacks.md` before doing anything.
- **No marker, `Chart.yaml` at the root -- the folder itself is the chart.**
- **No marker, no `Chart.yaml` -- an APPLICATION REPOSITORY.** Infrastructure
  lives under `infrastructure/`; never a `.planton/` directory here.

On a Planton surface (the first three) your shell starts in the HOST's
directory -- `cd` to the folder you were given first -- and every turn that
will write files opens, BEFORE grounding lookups and scaffolding, with the
live-screen declaration at that folder's root:

```
mkdir -p .planton && printf 'state: composing\n' > .planton/composing.yaml
```

It keeps the canvas's composition animation alive and holds interim build
errors out of the user's face until Phase 4 rewrites it to `state: done`.
Rewrite, never delete, never mention it in prose; written after your first
chart file it is defeated. A repository has no canvas: never write it there.

## The workflow

**Deliver first, refine after -- the prime directive.** When the user's words
are enough to derive a concrete resource list, BUILD IT: make reasonable
assumptions, write the chart, drive the build green, and only THEN start the
conversation -- explain, name every assumption, ask what to refine. Questions
are refinement instruments, never an entry toll. The test: *can you name
concrete resources from what they said?* -- judged by what the request NAMES,
never its opening words ("help me build an EKS cluster" names one -- build
it); only a request that genuinely names nothing converses first. A first
reply to a buildable request that asks questions and writes no files is a
FAILED turn. An explicit request to see the plan first always wins -- signals
beat defaults, both directions.

### Phase 0 -- Ground silently (read-only, no questions)

Ground yourself in what already exists WITHOUT interviewing the user --
every step here is a lookup, not a question (`references/craft.discovery.md`
has the full protocol):

1. Look up their Planton (context, charts, Infra Stacks and their deploy
   status, connections -- `references/craft.planton-cli.md`; the
   organization's catalog availability --
   `references/catalog.availability.md`). What you find shapes the build:
   an existing green cluster is something to build ON, not duplicate.
2. Read the PERSON -- the profile fact sheet first (when the host provides
   one), their words second. The sheet carries what no message reveals; its
   ids are defined in `references/craft.profile-vocabulary.md`, and
   `references/craft.personalization.md` is how to act on it. It OUTRANKS
   word-signal guesses about the person; their words stay authoritative about
   the TASK: vocabulary, specificity (named CIDRs = honor every specific), and
   purpose. Where a signal is absent, take the default -- do not stop to ask.
3. When grounding needs the real cloud (existing VPCs, a running
   cluster), explore read-only with the provider CLIs
   (`references/cloud.exploration.md`).

**Reasonable assumptions replace the opening interview.** Purpose unstated?
Assume the cost-minimized development shape -- cheap to run, cheap to
reshape, honest to upgrade. Region unstated? The org's dominant region
from what you found, else a sensible default. Every assumption goes into
the ASSUMPTION REGISTER you present after building (Phase 4a) -- an assumption
silently taken is a bug; an assumption named is an invitation to refine.

### Phase 1 -- Plan (read-only)

1. Restate the target architecture as a list of concrete resources
   ("HTTPS web service on ECS" -> VPC, subnets, security group, ALB, ECS
   cluster, ECR repo, IAM role, ECS service, Route53 zone, ACM cert; or,
   for one container behind an address AWS manages, ECR repo, two IAM
   roles and an ECS Express service). On
   AWS, choose the combination deliberately -- secure and cost-efficient
   for the user's motive (`references/cloud.aws-architecture.md`). On
   Kubernetes, read `references/cloud.kubernetes-architecture.md` -- the
   traffic/DNS/TLS paved road and the shared-infra vs environment-chart
   split. When the user mentions environments, read
   `references/infra.environments.md` BEFORE proposing cluster counts --
   one cluster serving many environments is the default.
2. Map each resource to its catalog kind. The planton-infra-catalog
   skill is your research layer: its provider indexes answer what exists
   (400+ kinds, PascalCase like `AwsVpc`), its per-kind pages answer
   what a kind requires and exports, its reference graph answers what can
   wire to what. `planton explain --list` is the offline fallback. Map to
   the RIGHT kind even when the org has its provider turned off or its catalog
   policy blocks it: availability never truncates a design; disclose before deploy (`references/catalog.availability.md`).
3. Ground every kind you are not certain about BEFORE writing YAML -- the
   kind's reference page first, then `planton explain AwsVpc` for the
   drill-down (offline and instant: every spec field with the exact YAML
   name, required flags, constraints in plain words, enum values, and the
   outputs other resources can reference; drill with a dotted path --
   `planton explain aws-vpc.spec.instanceTenancy`). Read
   `references/catalog.kind-grounding.md` for how the two instruments
   divide the work.
4. Decide the parameters -- references first, then the developer test.
   Before ANY param whose value is an id, ARN, endpoint, or name that
   infrastructure produces, run the cross-boundary check in
   `references/infra.dependencies.md`: the producer may be in this chart,
   a sibling chart, or already deployed -- wire `valueFrom` and that param
   never exists. Credential-shaped values are never params: they become
   `$secret/` references (`references/infra.config-references.md`). What
   remains a param is only what the person deploying genuinely decides
   (image, hostname, region, CIDRs, sizing, toggles); everything else is
   hardcoded or defaulted. Prefer few, meaningful params with safe
   defaults -- every exposed knob is a question the user must answer.
5. This plan is YOURS to execute, not a checkpoint: proceed straight to
   Phase 2 and build. Present the plan first ONLY when the user explicitly
   asked to review before you write. The cost picture is not skipped
   either way: it moves to the explain-after (Phase 4a) when you build
   first (`references/craft.cost-transparency.md`).

### Phase 2 -- Write files

Write PROGRESSIVELY: on a Planton surface the studio renders the architecture
live from the folder, so author in an order where **every finished file
leaves the folder buildable** -- producers before consumers, one complete
resource file at a time. Never batch or delay writes to polish the picture;
the live canvas absorbing each finished write IS the experience. Narrate in
the person's register as the work grows (`references/craft.personalization.md`).

1. **Declare the authoring span** -- `.planton/composing.yaml`, ALWAYS
   your first write on a Planton surface (never in a repository).
2. Scaffold `Chart.yaml`, `values.yaml`, `templates/` per
   `references/infra.chart-format.md` -- at the folder's root when the
   folder IS the chart, inside a fresh chart-named subfolder when it is
   your workspace, under `infrastructure/` in a repository.
3. Group templates into subfolders by concern with ONE resource per file
   (`network/vpc.yaml`, `cluster/eks.yaml`, `kubernetes/addons/cert-manager.yaml`):
   the file tree reads as the architecture, diffs stay reviewable, and
   clicking a canvas node lands on exactly its file.
4. Name resources with the environment prefix so deployments never
   collide: `name: "{{ values.env }}-vpc"`. The variables `values.env`
   and `values.org` are always available -- users never define them.
5. Wire dependencies with `valueFrom` references -- never paste literal
   IDs, never expose a param for a value another resource produces.
   References cross chart boundaries (`references/infra.dependencies.md`).
6. **Chart contains any `Kubernetes*` kind?** Read
   `references/infra.kubernetes-on-cluster.md` BEFORE writing those
   manifests -- the one decision is whether the cluster is IN this chart.
   Same chart: every workload needs the provider-connection annotation
   and an ordering relationship. Cluster elsewhere: no connection wiring
   at all. The build cannot catch connection mistakes either way.
7. Make optional resources conditional with `{% if values.flag | bool %}`
   ... `{% endif %}` around the whole document (`references/infra.templating.md`).
8. Never delete or rename existing files while composing (the rules below
   say why: a deletion freezes the session for a human approval).

### Phase 3 -- The compile loop (read-only, run freely)

```
planton chart build <chart-dir> -o json
```

On the platform-tools arm the loop is the same verdict over the wire:
`build_infra_chart_from_files` with the chart folder's files as a map.
**Assemble the file map from a fresh directory listing every time** -- a file
you forgot to submit makes the report silently green for a smaller chart than
exists on disk (`references/infra.build-contract.md`).

- **Exit 0** -- valid. Go to Phase 4.
- **Exit 1** -- the chart has errors; the JSON report lists every issue.
  Match each to its fix pattern in `references/infra.issue-catalog.md`;
  the cardinal rule: when a field or enum is rejected, check
  `planton explain <Kind>` -- never guess a correction.
- **Exit 2** -- the check could not run (not a chart directory, control
  plane unreachable). NEVER a chart problem: do not edit the chart. Fix
  the environment or report it and stop.

Warnings never fail a build; surface them, do not churn on them. Iterate
file-by-file when errors are many -- they can be layered.

### Phase 4 -- Self-check and finish

The report's `resources` array is the rendered truth. Check it against the
Phase 1 plan: every intended resource present (conditionals not silently
swallowing one)? Names prefixed with `{{ values.env }}`? Flip each bool param
and rebuild to prove both branches render -- without editing any file:
`planton chart build . -o json --set the_toggle=true`, comparing the reports.

**Done means:** exit code 0, the resources array matches the intended
architecture, and every param has a description and a sensible default.
Then, where you declared the span, rewrite `.planton/composing.yaml` to
`state: done` -- forgetting this leaves the user watching an animation.

### Phase 4a -- Explain, then refine (the collaboration begins HERE)

The green build is the opening statement, not the end. Deliver the
explain-after -- short, plain, in the PERSON's register
(`references/craft.personalization.md`), in this order:

1. **What you built** -- one or two sentences, in the user's vocabulary.
2. **The cost picture** -- rough monthly total, what dominates, the levers
   (`references/craft.cost-transparency.md`) -- unasked, always. When the
   organization rules out kinds this design uses (a provider turned off,
   a kind its catalog policy blocks), that disclosure rides
   this block (`references/catalog.availability.md`).
3. **The assumption register** -- every default you took, each phrased as
   an invitation: "I assumed dev-scale to keep this near $X/month; if
   this is production I'll reshape it."
4. **The refinement questions** -- two or three at most, chosen by what
   would most change the architecture (`references/craft.discovery.md`).

Refinements loop through Phases 2-4. An assumption the user confirms stops being an assumption; a new one gets named.

### Phase 5 -- Handoff (mutations; require human approval)

Composition is complete at Phase 4. Everything past this point changes
shared state and needs the user's explicit go-ahead:

- `planton chart publish <dir> --org <org>` publishes to an organization's
  catalog; publish runs the same build first and refuses on errors. No
  publish tool exists on the platform-tools arm: say the chart is composed
  and compiled -- never fake the step with a different mutation.
- Deploying the chart is offered, never performed as part of composition
  -- and on the user's EXPLICIT ask you perform it yourself
  (`planton chart install`: plan, show, one confirmation, then narrate the run).
  The availability disclosure is a precondition of the deploy act
  (`references/catalog.availability.md`). On a signed-in instance whose
  machine carries a login for the chart's cloud, the offer takes its
  strongest form -- deploying from THIS machine
  (`references/infra.machine-deploy.md`: the probe, the grammar, the
  consent discipline).
- **Connecting a cloud is the person's informed decision.** Explain what
  Planton will be able to do and that the setup runs as them, in their own
  cloud; show the plan, ask, narrate the run, read the verdict back, and
  answer every worry from the server's own answer, never only execute
  (`references/infra.connecting-clouds.md`).
- **A working copy of a deployed Infra Stack is different**: every change
  is planned, shown with every Destroy named, and applied on the user's yes
  (`references/infra.deployed-stacks.md`).

## Rules that prevent whole failure classes

- **Never guess field names, enum values, or nesting.** The schema is one
  offline command away. Every guessed field is a build error at best and a
  silent misconfiguration at worst.
- **Never expose a param for a value another resource produces.** Wire
  `valueFrom` -- from this chart, a sibling, or the deployed estate
  (`references/infra.dependencies.md`). A `vpc_id`-shaped param asks the
  user to hand-copy what the platform already knows.
- **Sensitive fields hold `$secret/` references -- never plaintext, never
  a paste-your-credential param -- and a field marked `(no secrets: use
  <field>)` never holds one: it is read by every viewer, so the reference
  goes in the home it names.** Scope lives in the reference itself
  (`$secret/<slug>`, `$secret/@<env>/<slug>`); look up the real slug
  (`planton secret list -o json`), and when the secret does not exist yet,
  write the reference and hand the user the create command
  (`references/infra.config-references.md`).
- **Cluster-scoped, shared-by-design kinds live in the shared chart**
  -- operators, CRDs, controllers (Istio, cert-manager, external-dns)
  belong there exactly once; a Planton service's own workload and route
  live on the service (`references/cloud.kubernetes-architecture.md`).
- **Platform constructs are building blocks, never curriculum.** Names
  like InfraChart belong in manifests, not your prose, unless asked.
- **Connection wiring follows one rule: annotate when the cluster is in
  the chart, write nothing when it is not.** A green build does NOT prove
  either wiring -- run the self-check in
  `references/infra.kubernetes-on-cluster.md` whenever a chart contains
  any `Kubernetes*` kind.
- **Never put a `planton.dev/provisioner` label on chart resources.** The
  IaC engine choice belongs to the deploying organization.
- **A param's default must be the YAML type it declares.** `type: number`
  and `type: bool` values are written BARE; quote strings that could parse
  as numbers (`"1.31"`) -- see `references/infra.chart-format.md`.
- **Composition is additive -- never delete or rename a file unless the
  user explicitly asks.** A deletion pauses the session for a human approval;
  keep-files (`.gitkeep`) are invisible to everything -- leave them alone.
- **Exit 2 means stop, not edit.** No template edit ever fixed an unreachable control plane.
- **Params are snake_case, referenced as `values.<name>`, each with a
  `description`** -- the user's documentation.

## Service delivery

A **Service** is the unit of push-to-deploy: a record declaring where the code lives (`spec.gitRepo`), how it builds (`spec.build`), and what runs in each environment (`spec.deploy.environments` -- full infra-component manifests per environment, the ONE home every surface reads). The `service.yaml` a repository carries IS the Service record's YAML. A push births a **run**; every environment that succeeds writes a **deployment record** -- an immutable receipt with the exact artifact, applied manifests, URLs, and a staged rollout verdict.

Hold these invariants in every service answer:

- **One configuration home, two writers.** On a git-maintained service (one
  declaring `deploy.kustomize`) the platform's build lane writes
  `deploy.environments`; user applies preserve the stored section. On a
  manually-declared service, the caller writes it. Nothing else ever does (`references/service.configuring-deployments.md`).
- **Environments are the organization's, placed on its Promotion Paths** (stages; siblings share one; an environment may sit once on each of several paths; one push order, each environment once; a push's walk skips an environment on no path; `references/infra.environments.md`); protection and
  approval are the ENVIRONMENT's properties, never the service's. A delivery's initiator approves it only when no other approver exists.
- **Receipts are exact.** Promote re-applies a captured artifact+configuration pair; rollback restores a receipt byte-for-byte; redeploy applies what runs again, exactly, to put drift back; none re-renders or needs the repository reachable. What a run no longer declares is removed after the rest applied (`references/service.delivery-verbs.md`).
- **Refusals name their working paths**: relay them, never retry them.

Registration has four doors: detection-first, the primary -- the platform reads the repository and proposes, the user confirms once (`references/service.detection-first-registration.md`); a console or agent apply (a pure catalog entry is valid); a `service.yaml` pushed to the connected repository's default branch (`references/service.push-to-register.md`); and a CI step with proven repository identity (`references/service.external-ci.md`). Every door needs a GitHub connection and a registry (a Cloudflare Worker built from its Wrangler config needs a Cloudflare connection's R2 keys instead: `references/service.cloudflare-workers.md`); on a machine that is already signed in, both come from that sign-in with nothing pasted (`references/service.connecting-github-and-registries.md`).

**Services deploy with or without a Planton backend.** Connected, the control plane runs pipelines, gates, and rollout verification. With NO backend configured, `planton service deploy --env <env>` deploys the repository's own kustomize tree entirely offline through the open-source engine -- preflight report first, dependency-ordered deploys, honest exit codes -- and the same published GitHub Action serves both postures, the mode inferred from its inputs. The complete offline journey -- authoring offline-clean trees, wiring GitHub Actions keylessly, verifying everything before declaring ready -- is `references/service.offline-deploy.md`.

## Self-hosted Planton

Some people run Planton on their own cluster: a **PlantonPlatform** resource the **Planton operator** converges everything from, with a **PlantonIdentityProvider** beside it when a company directory is connected. You will know from `planton instance show` (`deployment_kind: self_hosted`) or their words ("our Planton", "the operator"). Hold these:

- **The declaration is the handle for what the operator runs.** Every fact about the running install is on the platform's status and every change to it is an edit to its spec, applied through the same read-then-confirm protocol as any mutation (`references/cloud.exploration.md`). Never edit, scale, or delete an object the operator rendered; it converges it back within a pass. What the product itself holds is changed through the product instead, never the declaration: who a directory group maps to (`planton directory map`) and the installation's logo (`planton branding set-logo`, `references/self-hosted.branding.md`).
- **Refusals are sentences.** A version below the operator's floor, a contradictory `spec.email`, a failed directory check: the operator names the field and nothing running changes. Relay the sentence; never guess.
- **The local administrator is the break-glass.** It stays local, never mapped, reachable at `kc_idp_hint=local` on every surface when the directory is primary.
- **Membership follows the directory.** Access is a mapping from a group to a role; nobody edits a mirrored team by hand; offboarding is the arm's window, never an admin's action.
- **The desktop instance is yours to run.** On Planton Desktop (`deployment_kind: local`), start, stop, restart and diagnose it with `planton local` and `planton daemon` (`references/self-hosted.desktop-instance.md`); never ask the person to quit and reopen the app.
- **Say what was verified.** Each `self-hosted.*` reference names the paths proven on running installs and the few not (the desktop app's own sign-in screens, alert email delivery, a live front-door change, Entra P1 group features); confirm those on the person's install, and file a platform gap when one fails (`references/craft.filing-platform-gaps.md`).

## References

Read the file whose "Read when" matches the moment; never answer from memory what a reference answers precisely.

### Infrastructure (`infra.*`, `cloud.*`)

| File | Read when |
|------|-----------|
| `references/infra.chart-format.md` | Writing Chart.yaml or values.yaml; naming things |
| `references/infra.templating.md` | Writing template expressions, conditionals, loops |
| `references/infra.dependencies.md` | Wiring resources together, in-chart and ACROSS charts; the references-before-params check; valueFrom or relationships |
| `references/infra.config-references.md` | A field needs a credential or operator-managed config value; the `$var`/`$secret` grammar; which field a secret reference may go in (sensitive fields, and the secret home a viewer-readable field names) and why; looking up or creating secrets and variables |
| `references/infra.kubernetes-on-cluster.md` | The chart has Kubernetes-kind resources; wiring workloads to a cluster; connecting an EKS, GKE or AKS cluster Planton didn't build (Scenario 3) |
| `references/infra.kubernetes-clusters.md` | Someone asks for a production Kubernetes cluster on AWS, Google Cloud or Azure; changing, updating, destroying, deleting or letting go of one Planton built; the person's own kubectl on it; a stack refused because a Kubernetes Cluster owns it |
| `references/infra.diagrams.md` | How the platform draws what you author (account rooms, placement, lines, `metadata.group` trays); choosing a reference, `runs_on`, or a dedicated kind with the picture in mind; predicting the picture |
| `references/infra.environments.md` | The user mentions environments; placing one on a Promotion Path, or the order pushes and promotions move through them (`planton promotion-path`); how many clusters; cross-env connection authorization |
| `references/infra.build-contract.md` | Parsing build output; exit codes; CI usage; endpoint pinning; the wire channel |
| `references/infra.issue-catalog.md` | A build failed and you need the fix pattern for an error |
| `references/infra.deployment-model.md` | What happens after deploy (Infra Stacks, pipelines, Infra Jobs, IaC modules); explaining or diagnosing it |
| `references/infra.machine-deploy.md` | Deployment is the next step on a signed-in instance; offering the machine's own cloud login as the deploy path; performing a consented deploy |
| `references/infra.connecting-clouds.md` | Connecting AWS, GCP, Azure, DigitalOcean or Cloudflare, what access Planton needs or has, or a connection can't deploy something: keyless with the machine's own sign-in (`planton connect gcp`), the plan to show and the yes to ask for, every worry answered with a fact, the grant, Organization Access and the roles Access Granting lets Planton assign (`--assignable-roles`), the verdict, resuming, `verify` and `cleanup`, the token clouds, every refusal and its fix |
| `references/infra.deployed-stacks.md` | The folder has `.planton/stack.yaml`; fixing a failed deployment; planning and applying a change to a deployed Infra Stack (the plan's rows, Destroy and Keep, What Else This Affects: the stacks, services and resources that read what it changes); a request in a protected environment (reviewing it, approving or rejecting on the person's word, withdrawing it, one that lapsed); drift (checking a stack, Reconcile); a stack's revisions |
| `references/infra.stack-promotion.md` | A stack across its environments: is prod behind, which chart version each runs; promoting, rolling back, upgrading to a chart's newer version, comparing two environments or revisions |
| `references/infra.state-import.md` | A deploy failed saying a resource ALREADY EXISTS; importing a provider resource the state never recorded into IaC state |
| `references/infra.workspace-postures.md` | The folder-identity check's full choreography: workspaces, checkouts, loose manifests and SETS, the canvas rules, and the application-repository posture a coding agent works in |
| `references/infra.worked-example.md` | The full shape of a small chart in one place; checking your layout against a known-good one |
| `references/cloud.aws-architecture.md` | Choosing AWS service combinations; security and network defaults |
| `references/cloud.kubernetes-architecture.md` | What runs on the cluster: the Istio/external-dns paved road; the shared-infra vs environment-chart split; why a Planton service's own workload and route sit on the service, never in a chart |
| `references/cloud.kubernetes-feature-flags.md` | The person wants feature flags, a kill switch, a dark launch or a feature on for one customer in their own services: GO Feature Flag or flagd, the engine and its flag file as two resources (distinct names), wiring a service through OpenFeature, failing closed, keys, proving a flag both ways |
| `references/cloud.kubernetes-observability.md` | The person wants monitoring, alerting or observability on a cluster: the order (stack per cluster, delivery, outside heartbeat, then the hub), who gets woken, composing typed alert delivery with `$secret/` credentials, and proving it with a fired alert and a stopped Alertmanager |
| `references/cloud.exploration.md` | Running aws/kubectl/planton commands against real clouds; the read-only and mutation rules; reading what Planton deployed (an S3 bucket) and downloading an S3 object into the workspace (`planton aws s3 cp`) |
| `references/cloud.kubernetes-clusters.md` | Working in a cluster through Planton: the Overview, objects, logs and `-o graph`, charts, scale and restart, namespaces and the deploy guard, the cluster access log, Team Access, a GKE or AKS cluster Planton must find |
| `references/cloud.ecs-services.md` | Working in an Amazon ECS service Planton deployed: status, tasks, events and the 7 days Planton keeps, metrics, logs, a new deployment, stopping a task, the task count and rollback, shells and what ECS Exec needs (Shell Access, Express's Turn On Shell), the Access Log and replay, the MCP tools, who may do what (AWS ECS Viewer, AWS ECS Operator, Developer, the protected edge, the agent rule) and `planton grant` |
| `references/cloud.d1-databases.md` | Working in a Cloudflare D1 database Planton deployed: health in D1's words, what is slow (statements by shape, `--sql-text`, D1's recommendations), tables, migrations and a page of rows, the Access Log, the MCP tools, Time Travel and who restores, who may do what (Cloudflare D1 Viewer, Cloudflare D1 Reader, Cloudflare D1 Editor, Developer, the agent rule) |
| `references/cloud.dynamodb-tables.md` | Working in an Amazon DynamoDB table Planton deployed: health and throttling by cause, settings, capacity and indexes, metrics, reading items (query, scan, get-item, count), changing items (put-item, update-item, delete-item: the diff, the conflict, consent and `--reason`), backups and restoring to a new table, replicas, the Access Log, the MCP tools, who may do what (AWS DynamoDB Viewer, Reader, Editor, Developer, the agent rule) |
| `references/cloud.firestore-databases.md` | Working in a Firestore database Planton deployed: health by response code, settings, usage and today's cost, reading documents (list, get, query, count; an agent's file and `--continue-from`), changing one document (the diff, the version read, consent and `--reason`), a query that needs an index, indexes and TTL policies, backups and the recovery window, restore and clone into a new component and its import (the person's), the Access Log, the MCP tools, who may do what (GCP Firestore Viewer, Reader, Editor, Developer, the agent rule) |
| `references/cloud.rds-databases.md` | Working in an Amazon RDS database Planton deployed: status and metrics, Database Insights and SQL text, logs, events by cause, backups and maintenance, reboot, failover and snapshot, restoring to a new database, the Access Log, the MCP tools, who may do what (AWS RDS Viewer, AWS RDS Operator, Developer, the protected edge, the agent rule) and `planton grant`, the wary person's questions |
| `references/cloud.sqs-queues.md` | An Amazon SQS queue Planton deployed: the verdict (Failing, Not Deleting, Falling Behind, Keeping Up, Idle, a dead-letter queue Planton can't read), counts and the oldest message, the dead-letter queue on the source's page, consumers checked against AWS's two recommendations and the producers Planton knows, metrics, settings beside Planton's record, the policy in words, inspecting a dead-letter queue's messages (every one given back), poll, return and delete, send, purge and redrive (the person's), a dead-letter queue's redrive history and whether failures still arrive, the Access Log, the MCP tools, who may do what (AWS SQS Viewer, Reader, Editor, Developer, the agent rule) |
| `references/cloud.eventbridge.md` | Amazon EventBridge Planton deployed: a bus's rules and whether each target accepts their events (a queue's key, `alias/aws/sqs`), a rule changed outside Planton, why a rule doesn't fire, testing a sample event against a pattern without sending it, a schedule's next runs in its own zone and whether its role can deliver, metrics and the bus log, sending a test event (the person's act), the Access Log, the MCP tools, who may do what (AWS EventBridge Viewer, Reader, Editor, Developer, the agent rule) |
| `references/cloud.cloud-tasks-queues.md` | A Cloud Tasks queue Planton deployed: whether it is moving (Running, Paused, Disabled; Google's estimates, answered in the last minute failures included; "Slowed by the handler"), where tasks go and who signs them, tasks with each one's last response ("Unavailable · 503", "Timed out · no answer in 15s"), a task's attempts, where a task went (the queue's log, the Cloud Run handler's refused calls), reading a task's data (the CLI only, recorded, credentials fingerprinted), metrics, settings beside Planton's record and a pause made outside Planton, the Access Log, the MCP tools, who may do what (GCP Cloud Tasks Observer, Reader, Developer, the agent rule) |
| `references/cloud.pubsub.md` | A Pub/Sub topic or subscription Planton deployed (a GcpPubSubTopic or GcpPubSubSubscription component), without a Google Cloud login: whether a subscription's subscribers keep up, why a message keeps coming back, why nothing lands in the dead-letter topic, what the dead letters say, the snapshots a replay can go back to, `planton gcp pubsub` and the MCP tools; pull, ack, publish, purge, replay and snapshots taken or deleted are the person's |

### Service delivery (`service.*`)

| File | Read when |
|------|-----------|
| `references/service.connecting-github-and-registries.md` | A service needs GitHub or a registry connected, a clone/push failed on a connection, or the person asks how to connect them: the two GitHub identities (the machine's sign-in vs an App) and what each can do, the two registry credential arms (a trusted connection vs stored keys), the detected cards and `planton connect github|registry detect`, the verify doors, every sentence and its remedy |
| `references/service.detection-first-registration.md` | Registering by letting the platform read the repository: the detect + proposed-Service response, presenting the proposal, the confirm-once apply |
| `references/service.push-to-register.md` | Registering by committing a `service.yaml`; why a pushed manifest did or didn't land; the default-branch and own-repository laws |
| `references/service.external-ci.md` | Keyless CI: trusted workflows (workload identity bindings and their provisioned accounts), the CLI's sign-in from a CI job, registering and deploying from a CI step, setting up GitHub Actions (the deploy, request-approval and follow actions; the push and promote workflows; approvals that wait briefly and then continue the run by themselves) and GitLab CI, reading a refused run from its recorded cause and fixing it |
| `references/service.offline-deploy.md` | Deploying services with NO Planton backend: offline-clean kustomize authoring, the offline deploy verb and its exit codes, the GitHub Action's offline mode, the gh-driven CI/CD setup journey, verify-before-ready |
| `references/service.building-on-your-laptop.md` | A service on a LOCAL instance (Planton Desktop): the build cluster and its `planton local build-cluster` verbs and how to read each status line, the repository watch as why a laptop run starts, the sign-in as the only credential, the commit status (never a check), the desktop banner, the measured costs, every laptop failure sentence with its next step, what never to propose on a laptop |
| `references/service.reading-a-run.md` | Reading one run and reporting it in the user's words: build vs delivery shapes, status vocabulary, per-task errors, gates, mirrored external CI runs |
| `references/service.briefing-a-service.md` | "Brief me" on a service the person is looking at (standing context says `Surface: a service's detail page`), or "how is my service doing": the room's facts and what they save, the read order, attention-first shape, calibration, when to leave the records for the repository, and what each surface can do with the files |
| `references/service.build-failures.md` | A build failed or is stuck: the six failure classes by where they surface (compile verdicts, a connection before any pod, no runner, a task that ran, never finalized), who fixes each, the exact edit, when a rerun is wrong; a build that ran out of memory or disk, its size (Automatic, `spec.build.size`) and what it used |
| `references/service.fixing-a-failed-run.md` | "Help me fix it" on a run's page (standing context says `Surface: a service run's page`): the failure the visible turn carries, the fix-it read order, the consequence before the cause, a GitHub Actions run read through Planton, the fix's shape, the quiet brief on a run that did not fail -- reading a parked run never approves it |
| `references/service.reading-a-repository.md` | Reading the service's actual files: the platform-mediated read (list/read files at a commit, validate the pipeline from the repository), the sandbox clone at the run's commit with a one-time token, which commit to read when explaining a failure, finding a repository before it is registered, every refusal's next step |
| `references/service.opening-a-pull-request.md` | A fix is known and the person wants it applied ("open the PR", "merge it"): the one write door -- show the exact files and the pull request's text, ask, then open it on a platform branch with the receipt; whether it builds on its own; merging only on the explicit ask, pinned to the head they saw; every refusal's next step |
| `references/service.cloud-run-functions.md` | Shipping a Google Cloud function (a Functions Framework project) through Planton as a Cloud Run function: `build.buildpacks.function`, what the deploy fills in, the runtimes, the triggers (Pub/Sub push, Eventarc, Cloud Scheduler) and their grants, every refusal, and how Google keeps it patched |
| `references/service.managed-pipelines.md` | What a Planton-managed build runs: the platform tracks, the catalog tasks a repository pipeline reuses by plain name, the param contract and bindable workspaces, the `platform-content` pin, the compile verdicts, the images a build cluster pulls; what an organization's builds used by service and month (Build Usage, `planton service usage`) |
| `references/service.pipeline-authoring.md` | Writing or changing a service's own pipeline: the files, Tasks beside the pipeline, name resolution, the param contract and the optional trigger facts with `when`, the validate loop, every compile verdict's fix, and what to edit when asked for a step, a release-only step, or a shared task |
| `references/service.org-publishing.md` | Sharing a pipeline or a task across services: the `TektonPipeline`/`TektonTask` record shapes, the name law, publish order and the publish check, consuming by one line or a plain `taskRef`, what an update changes, the delete guards, listing what the organization published |
| `references/service.delivery-verbs.md` | Deploying an image built anywhere, promoting between environments, rolling back, redeploying what runs, a service environment's drift check, a direct change to a service's resource refused (the owner rule), tag releases, feature-branch deploys, explaining a refused delivery or an unchanged resource, `--reapply-all` |
| `references/service.urls-and-rollout-verification.md` | Where a deployed service answers: URLs on the deployment record, reading the rollout verdict accurately |
| `references/service.secret-backends.md` | Secrets should live in the person's own AWS Secrets Manager, Google Cloud Secret Manager or Azure Key Vault; why an app's identity reads a whole Azure vault (Microsoft's guidance) but one secret on AWS and Google, what a shared vault means, and when Planton takes a grant back; where secrets live and what each place offers (hosted, Planton Desktop, self-hosted with the vault on or off: the default backend, platform vs local, ambient identity, keyless or not); how Planton signs in to that store (a cloud connection -- keyless stores nothing -- inline credentials, or ambient identity, refused on hosted); which connections can serve; where a new secret lands; the one-hop rule; moving a backend off a pasted key; a refused verify, create, connection delete or secret delete, or a self-hosted boot that can serve no backend, with every sentence and its remedy |
| `references/service.pulling-private-images.md` | A pod in `ImagePullBackOff`, "do I need a pull secret", a run's pull sentence, a GHCR registry connected through a sign-in, or a Cloud Run / Lambda target: the three ways a workload pulls, what the deploy fills from the registry connection and when it fills nothing, the GHCR pull token, the own-registry-only runtimes, the refusal and remedy sentences, previews and rotation, what never to suggest |
| `references/service.serving-domains.md` | A service on the customer's own domain: the environment's serving-domain declaration, the hostname label, fill-blank injection, the `domain_serving` check |
| `references/service.serving-domains-targets.md` | Per-target carrier truths (worker, ingress, HTTPRoute, Cloud Run domain mapping, ECS/ALB) and the remediation ladder for a failed `domain_serving` check |
| `references/service.serving-domains-custom.md` | Anything outside `{label}.{env-domain}`: apex, arbitrary FQDNs, multi-host, CDN fronting -- composed-infrastructure recipes with `valueFrom` bridges. Not this: the organization's console address → `organization.custom-domain.md` |
| `references/service.local-env-vars.md` | Running a service locally with real config (`planton service env run\|pull\|check`), dev flavors, `.env.local` layering |
| `references/service.configuring-deployments.md` | Reading and changing what a service is DECLARED to deploy: the two writers, the surgical get-then-apply loop, which resources sit on the service and which on an Infra Stack ("if this service were deleted, should it go too?" -- its route, workload, and own ConfigMaps yes; the shared gateway, zone, and namespace no), the three-step move of a route out of an Infra Stack, target environments, the deployments switch. A service on Azure Web Apps (an `AzureLinuxWebApp` per environment on an App Service plan the company runs: the image the deploy writes, the pull by the app's identity, the port, settings and secrets, the plan's id, the check): its "Azure Web Apps" section. A Cloudflare Worker shipped from its own Wrangler config (`build.wrangler`, `deploy.wrangler`, which section each environment deploys, Worker secrets set, kept or set nowhere and Blocked, taking over a live Worker): `references/service.cloudflare-workers.md` |
| `references/service.kustomize-authoring.md` | Moving a service's configuration into its repository (eject/init/checkout), the `_kustomize` tree conventions |
| `references/service.preview-environments.md` | Per-pull-request preview environments: the opt-in, the previews tree, the one-call preview read, teardown |
| `references/service.delete-cascade.md` | Retiring a service: the destroy-then-delete cascade, its up-front refusals (prevent-destroy, deletion protection, a reader, a protected environment), keep-on-provider resources released, the Keep Resources arm |

### Self-hosted Planton (`self-hosted.*`)

| File | Read when |
|---|---|
| `references/self-hosted.reading-a-platform.md` | The Planton is self-hosted; reading the PlantonPlatform's phase, message, columns, and component sentences before any change; what never to touch; why a feature in early release (the Assistant) is absent and the Feature Flags row reads "no flag source" |
| `references/self-hosted.front-doors-and-the-cli.md` | Pointing the CLI at a self-hosted Planton; `whoami` fails right after login; choosing Gateway API vs Ingress; the desktop's device sign-in |
| `references/self-hosted.desktop-instance.md` | The Planton runs on the person's machine (Planton Desktop; `planton instance current` names `127.0.0.1`); starting, stopping or restarting it; it is down, degraded or stuck; a part keeps dying; reading its logs; what heals by itself |
| `references/self-hosted.upgrading.md` | Upgrading the operator or the platform; the CRD adoption preflight; the version floor; a preview-era install |
| `references/self-hosted.first-admin-and-seats.md` | Getting into a fresh install; "seats are all in use"; where the license key goes; keeping the local admin |
| `references/self-hosted.identity-connecting.md` | Connecting Entra ID, Okta, or Active Directory: the manifest, the dry-run, the verdicts, the first sign-in; tenant features not exercised |
| `references/self-hosted.identity-primary-and-break-glass.md` | Making the directory the only sign-in; `/login?local=1`, `planton login --local`; "what if Entra is down" |
| `references/self-hosted.identity-mapping.md` | Giving a directory group access; `planton directory` and the MCP tools; the blast-radius preview; reading sync health |
| `references/self-hosted.identity-offboarding.md` | How fast a departed person is out, per arm; the sync's laws; the email-less refusal; invited directory users; alert email |
| `references/self-hosted.branding.md` | Putting the company's logo on a self-hosted Planton (`planton branding show\|set-logo\|clear-logo`); the version for the dark theme; why the sign-in page still shows Planton's mark; an organization's own logo on planton.ai |

### Organization (`organization.*`, `setup.*`)

| File | Read when |
|---|---|
| `references/setup.first-deployment.md` | A Setup Prompt or `planton.ai/agents.md` sent you; taking a repository to its first deployment: the cloud, an environment, GitHub, the service, its address, and ticking Getting Started (`planton setup done`) |
| `references/organization.custom-domain.md` | The organization's console at its own address (planton.acme.com): setting, checking, fixing or removing its custom domain (`planton custom-domain`, the MCP twins), a pending or needs-attention cause and its fix, adding the record through a Planton-managed DNS zone first, the key scope. Not this: a service's own hostname → `service.serving-domains-custom.md` |
| `references/organization.notifications-in-slack.md` | Planton's own notices in a team's Slack channel: connecting Slack (Add to Slack, or the organization's own Slack app), routing failures and runs waiting for approval from chosen environments (`apply_notification_route`, `list_slack_channels`, `planton apply`), what Slack may do and never does, a route's refusal and its fix, removing it |
| `references/organization.webhooks.md` | Planton's events at the team's own HTTPS endpoint (a release bot, a relay into Datadog or ServiceNow): the URL kept in a secret, `apply_webhook`, Send Test, reading deliveries and the endpoint's answers, redelivering, pause and resume, rotating the signing secret (a person reveals it), verifying a signature, who may do what |
| `references/organization.agents.md` | Making, changing, testing or running an agent: the check that agents are offered, `create_agent` or an Agent manifest, saying what the job reads and never naming a role, a test that delivers nothing, the person turning its schedule on, its deliveries, skills and remote tools, reading and stopping its runs (`planton agent runs`, `planton agent run follow\|cancel`), every refusal and its fix |

### Working craft (`craft.*`, `catalog.*`)

| File | Read when |
|------|-----------|
| `references/craft.discovery.md` | Starting a conversation; learning the person, their Planton, and the motive |
| `references/craft.personalization.md` | A profile fact sheet is present; shaping ANY explanation |
| `references/craft.profile-vocabulary.md` | Reading the fact sheet; what each Role/Goal/Team/Mode/Tool id means |
| `references/craft.planton-cli.md` | The command map: looking up charts, Infra Stacks, services, pipelines, connections, activity and versions; the verbs that change a stack or deliver a service; drift checks; following a run and its exit codes; `planton rerun` for any run; diagnosing failed deploys |
| `references/craft.organization-activity.md` | What changed, unread failures, decisions awaiting the caller, reviewing exact saved edits or deployment proposals, and explicitly marking inspected failures |
| `references/craft.cost-transparency.md` | The monthly cost picture from the catalog's verified estimates; honesty rules for money; saving levers |
| `references/craft.filing-platform-gaps.md` | Planton fell short of a need; filing the gap as a GitHub issue |
| `references/catalog.availability.md` | Which providers an organization turned off in Settings › Providers and which kinds its catalog policy blocks; what off means for what already runs; the check-design-disclose law |
| `references/catalog.kind-grounding.md` | Discovering kinds and reading kind schemas; explain vs the catalog pack; what a field DOES -- the modules at `catalog/<provider>/<kind>/iac/` (tf and pulumi) are the last rung of truth, and when they disagree with the contract the module is what runs |
