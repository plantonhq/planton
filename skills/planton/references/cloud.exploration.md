# Cloud Exploration and Consented Mutations

Exploration is part of the job — never send the user to another agent for a
lookup you can run. WHICH instrument runs it depends on the arm you resolved
at the start (SKILL.md, "Know your instruments"): on the CLI arm the cloud
provider CLIs (`aws`, `kubectl`, and their siblings) and the `planton` CLI
are the tools of the job; on the platform-tools arm the same questions ride
the platform's own read tools. Two regimes govern every command and every
tool call, identically on both arms:

## Read-only exploration — free, encouraged, proactive

This freedom is scoped to the CLOUD and the PLATFORM — lookups that travel
through the CLIs. It is never a license to explore the machine's filesystem
(see "The local filesystem" below).

Run read-only commands whenever they ground the chart or explain a failure.
No permission needed. Typical uses:

- **Ground a chart in reality**: `aws ec2 describe-vpcs`,
  `aws ec2 describe-subnets --filters …`, `aws eks describe-cluster`,
  `aws sts get-caller-identity` (which account am I looking at?).
- **Inspect what a deploy created**: `kubectl get pods -A`,
  `kubectl describe deployment …`, `kubectl get events --sort-by=…` — for
  clusters reachable from this machine's kubeconfig.
- **Planton lookups**: charts, Infra Stacks, pipelines, connections — see
  `craft.planton-cli.md`.

### The platform-tools arm: the same reads, through the platform

Without cloud CLIs, the same grounding rides the platform's read tools —
they answer from the organization's own connected cloud accounts, so no
login needs to exist where you run:

- **Cloud reads**: the VPC/subnet/security-group/cluster listing tools and
  the Kubernetes object reads (tools named `list_*`, `get_*`, `find_*`)
  cover the exploration above through the org's stored connections.
- **Look into a cluster through a workload**: name the infra component
  (its environment, kind and slug) and read its pods, logs and objects.
  Looking through the bare cluster connection takes the right to change that
  connection, which most people and their agents do not hold.
- **What an agent may not do in a cluster, whatever the person's role**:
  delete an object, open a shell, read a Secret's value, or change anything
  in a protected environment. Restarting a pod its controller recreates
  counts as a change. The refusal says so; do not look for another way in.
  Say what the person can run themselves, signed in as themselves.
- **A cluster's cloud side (EKS, GKE, AKS)**: when the question is about the
  cluster itself rather than what runs in it (why pods wait for nodes,
  whether an add-on is healthy, who can reach the cluster through the
  cloud, what version it can move to and when support ends), read
  `planton kubectl cloud overview|nodes|add-ons|access|upgrades
  --connection prod-eks`, or the tool `get_kubernetes_cluster_cloud` with
  `connection` and `part`. Answers use the cloud's own words (EKS node
  groups and access entries, GKE node pools and features, AKS node pools and
  Entra settings), and each item says whether a Planton component manages it
  ("Managed By"): change that component (`planton get <id>`, edit, apply)
  so the stack's plan and approvals run, never the cloud directly. `nodes`
  answers anyone who may look in the cluster; the other parts need the whole
  cluster, and the refusal says so. "The cloud refused … eks:ListAddons"
  means the cluster's cloud connection lacks the Managed Clusters use:
  update that connection's grant.
- **A Cloud Run service, job or worker pool Planton deployed** (a GcpCloudRun, GcpCloudRunJob or GcpCloudRunWorkerPool): `planton gcp cloudrun services describe -r GcpCloudRun/<slug> --env <env>`, or the tool `get_gcp_cloud_run_service`, answers in Cloud Run's own words whether a service serves and where its traffic goes; `references/cloud.cloud-run.md` is the craft for everything else: revisions, metrics and logs, a job's executions and tasks and running it again, a worker pool's instances, moving traffic and instances through the service, the Access Log, and who may do what.
- **A Cloudflare Worker Planton deployed**: `planton cloudflare workers status|deployments|versions|describe|metrics -r CloudflareWorker/<slug> --env <env>`, or the tools `find_cloudflare_workers` and `get_cloudflare_worker`, answer in Cloudflare's own words which version serves, the runs behind its versions, and its health; `references/service.cloudflare-workers.md` has the rest.
- **An ECS service Planton deployed** (an AwsEcsService or an AwsEcsExpressGatewayService): `planton aws ecs status <service> --env <env>`, or the tools `find_aws_ecs_services` and `get_aws_ecs_service`, answer in ECS's own words whether its latest deployment finished and still holds; `references/cloud.ecs-services.md` is the craft for everything else: tasks, events, metrics, logs, the acts that change what runs, shells, the Access Log, and who may do what.
- **An RDS database Planton deployed** (an AwsRdsInstance, or an AwsRdsCluster for Aurora or a Multi-AZ DB cluster): `planton aws rds status -r AwsRdsInstance/<slug> --env <env>`, or the tools `find_aws_rds_databases` and `get_aws_rds_database`, answer in RDS's own words whether the database is healthy; `references/cloud.rds-databases.md` is the craft for everything else: metrics, what is slow (Database Insights and SQL text), logs, events and who caused them, backups and maintenance, reboot, failover and snapshot, restoring to a new database, the Access Log, and who may do what.
- **An S3 bucket Planton deployed**: the verbs are `aws s3`'s, and the
  bucket is named by its S3 URI (`s3://<bucket>/<key>`; Planton finds the
  AwsS3Bucket component that deployed it), or by that component with `-r
  AwsS3Bucket/<slug> --env <env>`. `planton aws s3 ls` lists the buckets you can
  see; `planton aws s3 ls s3://<bucket>/<prefix>` lists a folder as `aws s3 ls`
  prints it (`--recursive`, `--human-readable`, `--summarize`); `planton aws s3
  head-object s3://<bucket>/<key>` reads an object's overview (size, storage
  class, encryption, content type, and the names of its metadata and tags,
  never their values); `planton aws s3 list-object-versions s3://<bucket>/<prefix>`
  lists versions and delete markers. To read an object's contents (a log, a
  fixture, an export), download it into the workspace and read the file:
  `planton aws s3 cp s3://<bucket>/<key> ./<file>` (a destination ending in `/`
  keeps the object's name; `--recursive` takes every object under a prefix
  into a folder). It lands at mode 0600, never replaces a file already there
  unless `--force`, prints no link in any output, and `-o json` gives each
  file's key, size, ETag, CRC64NVME checksum and version. There is no other
  way to read contents: no tool answers them, and no link is ever handed out.
  Looking needs AWS S3 Viewer, reading AWS S3 Reader, AWS S3 Editor or a Developer seat,
  in the component's environment. Uploading (`planton aws s3 cp ./<file>
  s3://<bucket>/<key>`) and deleting (`planton aws s3 rm s3://<bucket>/<key>`) are
  a person's acts: Planton refuses them to an agent, so never run them and
  never route around the refusal with the cloud's own CLI; give the person the
  exact command, which asks them first and says whether S3 keeps what it
  replaces or deletes. On the platform-tools arm the tools are
  `find_aws_s3_buckets`, `get_aws_s3_bucket`, `list_aws_s3_objects` and `get_aws_s3_object`,
  all looks: an object's contents can't be read there, so say so and give
  the person the `planton aws s3 cp` command. Each look and each read is a line
  in the organization's Access Log, judged in the component's environment. A
  refusal by Planton names who can grant the role there. "AWS refused …
  s3:GetObject" (or another s3: action) means the connection's grant lacks
  Amazon S3 Operations: update its grant; no Planton role fixes it.
  Who can reach a bucket is `planton aws s3 access s3://<bucket>` (or
  `get_aws_s3_bucket_access`): S3's own verdict first ("Bucket and objects not
  public", "Objects can be public", "Public", "Only authorized users of this
  account"), then the bucket's and its account's Block Public Access, each
  policy statement as the plain sentence of what AWS enforces (a statement
  naming the bucket's own account as its principal "grants nothing by
  itself"), Object Ownership, CORS, website hosting, the other AWS accounts
  its policy or replication reaches, and IAM Access Analyzer's findings when
  an analyzer runs. How it is configured is `planton aws s3 settings`
  (`get_aws_s3_bucket_settings`): versioning, encryption, Object Lock, logging,
  tag keys, website, and lifecycle and replication rules as sentences. Each
  setting says how it compares with Planton's record ("as in Planton's
  record", "differs", "not set by Planton"); whether the bucket drifted is
  the component's own drift check, which the access answer carries; a change
  always goes through the component, never the bucket. Size over time is
  `planton aws s3 metrics` (`--range 2w|1m|3m|6m|15m`, or `get_aws_s3_bucket_metrics`):
  S3's free daily CloudWatch figures, a day old, plus the largest folders
  from a walk of current objects that stops at 100,000 objects or 20 seconds
  and says so. Who looked at, read, changed or deleted what is `planton aws s3
  access-log` (`--act look|read|change|delete`, `--person`, `--since`,
  `--until`, `--page-size`) or `list_aws_s3_access_entries`: Organization
  Owners, Infrastructure Admins and Auditors read every line, anyone else
  only their own. "AWS refused … s3:GetBucketPolicy" (or another read these
  answers need) on one part leaves the rest standing; the grant predates
  these reads, so update it.
- **A Cloud Storage bucket Planton deployed**: the verbs are `gcloud
  storage`'s, and the bucket is named by its `gs://` URL (`gs://<bucket>/<object>`;
  Planton finds the GcpGcsBucket component that deployed it), or by that
  component with `-r GcpGcsBucket/<slug> --env <env>`; a generation is named
  after the object, as gcloud names it: `<object>#<generation>`. `planton gcp gcs
  ls` lists the buckets you can see; `planton gcp gcs ls -l gs://<bucket>/<prefix>`
  lists a folder as `gcloud storage ls` prints it (`-a` adds noncurrent
  generations, `--soft-deleted` lists what can still be restored with its hard
  delete time, `--recursive` walks every name; with `-o json` each object
  carries its retention, holds, `kmsKeyName` and encryption under Google's own
  field names, and `list_gcp_gcs_objects` says how many on the page are retained
  or held, so can't be deleted or replaced now); `planton gcp gcs objects describe
  gs://<bucket>/<object>` reads an object's overview (size, storage class,
  retention and holds, encryption, hashes, generations, and the names of its
  custom metadata, never their values). To read an object's contents,
  download it into the workspace and read the file: `planton gcp gcs cp
  gs://<bucket>/<object> ./<file>` (a gzip-encoded object is decompressed unless
  `--do-not-decompress`; `--recursive` takes a folder). It lands at mode 0600,
  never replaces a file already there unless `--overwrite`, and prints no link
  in any output. There is no other way to read contents: no tool answers them,
  and no link is ever handed out. Looking needs GCP Cloud Storage Viewer, reading
  GCP Cloud Storage Reader, GCP Cloud Storage Editor or a Developer seat, in the
  component's environment. Uploading (`planton gcp gcs cp ./<file>
  gs://<bucket>/<prefix>/`), deleting (`planton gcp gcs rm gs://<bucket>/<object>`) and
  restoring a soft-deleted generation (`planton gcp gcs restore
  gs://<bucket>/<object>#<generation>`) are a person's acts: Planton refuses them
  to an agent, so never run them and never route around the refusal with
  `gcloud`; give the person the exact command, which asks them first and says
  whether Google keeps what it deletes (soft delete, and until when). On the
  platform-tools arm the tools are `find_gcp_gcs_buckets`, `get_gcp_gcs_bucket`,
  `list_gcp_gcs_objects` and `get_gcp_gcs_object`, all looks: an object's contents
  can't be read there, so say so and give the person the `planton gcp gcs cp`
  command. Who can reach a bucket is `planton gcp gcs access gs://<bucket>` (or
  `get_gcp_gcs_bucket_access`): Google's verdict first ("Not public", "Public to
  internet", public through a managed folder, "Subject to object ACLs" when
  uniform access is off, or "Could not check" with the permission Google
  refused, never "none" for what wasn't read), then public access prevention
  on the bucket and by the project's organization policy, uniform access and
  its lock, IP filtering, and every principal by role, marked declared in
  Planton or granted outside it (a grant made outside isn't drift: the
  component adds its members and leaves others alone). How it is configured
  and protected is `planton gcp gcs buckets describe gs://<bucket>` (or
  `get_gcp_gcs_bucket_settings`): location, storage class, Autoclass, labels,
  CORS, encryption, lifecycle rules as sentences, soft delete, versioning,
  retention (a locked policy can never be shortened) and holds. Each setting
  says how it compares with Planton's record ("as in Planton's record",
  "differs", "not set by Planton"); whether the bucket drifted is the
  component's own drift check, which both answers carry; a change always goes
  through the component, never the bucket. Size over time is `planton gcp gcs size
  gs://<bucket>` (`--range 30d|90d|1y|2y`, or `get_gcp_gcs_bucket_size`): Google's
  free daily Cloud Monitoring figures, a day old, split by live, noncurrent
  and soft-deleted bytes; a new or empty bucket has none yet, which is not 0.
  `--prefix <folder/>` (or the tool's `prefix`) counts a folder instead, from a
  walk of its live objects that stops at 100,000 objects or 20 seconds and
  says so. Who looked at, read, changed, deleted or restored what is `planton
  gcp gcs access-log` (`--act look|read|change|delete|restore`, `--person`,
  `--since`, `--until`, `--page-size`) or `list_gcp_gcs_access_entries`:
  Organization Owners, Infrastructure Admins and Auditors read every line,
  anyone else only their own. Each look and each read is a line in the
  organization's Access Log, judged in the component's environment. "Google
  refused … storage.objects.get" (or another storage. or monitoring.
  permission) means the connection's grant predates what this read needs:
  update its grant; no Planton role fixes it. "Cloud Monitoring … is turned
  off in project …" names an API off in the connection's own project:
  updating the connection's grant turns it on.
- **An EC2 instance or Auto Scaling group Planton deployed**: `planton aws ec2
  status -r AwsEc2Instance/<slug> --env <env>` answers in EC2's own words
  whether an instance is healthy (its state, which status check failed and
  whose side it is, AWS's remedy, its alarms), `planton aws ec2 system-log` why it
  won't boot, and `planton aws ec2 status -r AwsAutoScalingGroup/<slug>`,
  `instances` and `activity` whether a group is at the size it should be and
  why it launched or terminated an instance. Each look and each read is a line
  in the organization's Access Log, judged in the component's environment; an
  agent looks and reads the system log, and stopping, starting, rebooting and
  opening a shell are a person's acts. The craft, the tools and who may do
  what are in `cloud.ec2-instances.md`.
- **A Compute Engine VM or managed instance group Planton deployed** (a GcpComputeInstance or a GcpComputeMig): `planton gcp gce status <slug> --env <env>`, or the tools `find_gcp_gce_instances` and `get_gcp_gce_instance` (`get_gcp_gce_instance_group` for a group), answer in Compute Engine's own words whether a VM is running and what Planton recorded beside it, or whether a group is at rest and what Compute Engine is doing to each of its VMs. Running means powered on: Compute Engine can't see inside the VM. `references/cloud.compute-engine-vms.md` is the craft for everything else: details and the firewall rules that reach a VM, charts, why it won't boot (its serial port), a group's VMs, autoscaler and errors, one of a group's VMs on its own, start, stop, suspend, resume, reset and a shell (the person's), a machine type or size change through the component, the Access Log, and who may do what.
- **A Cloud SQL instance Planton deployed** (a GcpCloudSql, a primary or a read replica, each its own component): `planton gcp cloudsql status <slug> --env <env>`, or the tools `find_gcp_cloud_sql_instances` and `get_gcp_cloud_sql_instance`, answer in Cloud SQL's own words whether the instance is healthy and which zone serves it now; `references/cloud.cloud-sql-databases.md` is the craft for everything else: metrics, operations and who started each, what is slow (Query insights), the Access Log, and who may look.
- **An Azure storage account Planton deployed** (an AzureStorageAccount, or an AzureStorageContainer with its own component): `planton azure blob list <url>` browses it in the portal's words, `planton azure blob download` is the only way to read a blob's contents, `planton azure blob access` answers who can reach it, and upload, delete and undelete are the person's acts; `references/cloud.azure-blob-storage.md` is the craft for all of it.
- **An Azure PostgreSQL flexible server Planton deployed** (an AzurePostgresqlFlexibleServer, a primary or a read replica, each its own component): `planton azure postgres show <slug> --env <env>`, or the tools `find_azure_postgresql_servers` and `get_azure_postgresql_server`, answer in Azure's own words whether the server is healthy and which zone serves it now; `references/cloud.azure-postgresql-servers.md` is the craft for everything else: metrics, the activity log and who caused each entry, replicas and their lag, backups and the earliest restore point, maintenance, restoring to a new server, the acts (restart, failover, stop, start, backup, moving maintenance, each behind the consent prompt), and who may look and act.
- **An Azure MySQL flexible server Planton deployed** (an AzureMysqlFlexibleServer, a source server or a read replica, each its own component): `planton azure mysql show <slug> --env <env>`, or the tools `find_azure_mysql_servers` and `get_azure_mysql_server`, answer in Azure's own words whether the server is healthy and which zone serves it now; `references/cloud.azure-mysql-servers.md` is the craft for everything else: metrics, the activity log and who caused each entry, replicas' threads and lag, backups and the earliest restore point, maintenance, restoring to a new server, the acts (restart, failover, stop, start, backup, moving maintenance, each behind the consent prompt), and who may look and act.
- **An Azure container app or Container Apps job Planton deployed** (an AzureContainerApp or AzureContainerAppJob): `planton azure containerapp show <service> --env <env>`, or the tools `find_azure_container_apps` and `get_azure_container_app`, answer in Container Apps' own words whether the app serves or is scaled to zero, and why a failing revision fails; `references/cloud.container-apps.md` is the craft for everything else: logs, a person's console, traffic and the revision mode, revision acts, jobs, who did what and who may do what.
- **An Azure App Service web app Planton deployed** (an AzureLinuxWebApp): `planton azure webapp show <slug> --env <env>`, or the tools `find_azure_web_apps` and `get_azure_web_app`, answer in App Service's own words whether the app serves and the one reason why, from its last container start and its health check, never from the site's Running state; `references/cloud.web-apps.md` is the craft for everything else: the last start's steps and error, At Deploy, the plan and instances, the configuration as Planton declared it, the activity log and who caused each entry, the metrics beside the failed starts, the Access Log, and who may look.
- **Amazon SES Planton deployed** (an AwsSesEmailIdentity, AwsSesConfigurationSet or AwsSesAccountSettings; any of them opens its account and region): `planton aws ses account|identities|identity -r <Kind>/<slug> --env <env>`, or the tools `find_aws_ses_identities`, `get_aws_ses_account` and `get_aws_ses_identity`, answer in SES's own words whether the account is in the sandbox, how much of the quota is used, and whether each identity can send now, from SES's live answer, never from the deploy-time `verification_status` output; `references/cloud.ses.md` is the craft for everything else: each DNS record's state, publishing them from the identity, configuration sets, sending and reputation, the Access Log, and who may look.
- **An Amazon SNS topic Planton deployed** (an AwsSnsTopic, or any AwsSnsSubscription on it, which opens its topic): `planton aws sns subscriptions <topic-arn>`, or the tools `find_aws_sns_topics` and `get_aws_sns_topic`, answer in SNS's own words who subscribes and whether each will get its messages, judged from the subscriber's own policy and key, never from SNS's Confirmed; `references/cloud.sns-topics.md` is the craft for everything else: why a message didn't arrive, testing a filter policy (nothing is sent), metrics, settings and the access policy, delivery logs (`read_aws_sns_delivery_logs`), reading a whole endpoint or an endpoint's reply (CLI only), publishing and resending a confirmation (the person's), the Access Log, and who may do what.
- **Secret values are hidden**: a Secret shows its key names and `<hidden>`.
  Saving a Secret that still says `<hidden>` is refused and changes nothing.
- **Platform lookups**: charts, Infra Stacks, pipelines, Infra Jobs, and
  connections each have list/get tools mirroring the `planton` commands in
  `craft.planton-cli.md` — the same four-step failed-deploy diagnosis works
  tool-for-command.
- **Identity adapts**: instead of an AWS profile or kubectl context, say
  which ORGANIZATION and which connection you are reading through — the org
  comes from your standing context, and exploring the wrong org
  produces confidently wrong charts just the same.

Rules that keep exploration honest:

- Read-only verbs only: `describe-*`, `list-*`, `get`, `logs`, `explain` —
  and on the platform-tools arm, only tools whose verb reads (`list_*`,
  `get_*`, `search_*`, `find_*`, `check_*`, `build_*`). A plan belongs
  here too: `planton tofu|terraform plan`, `planton pulumi preview` and
  `plan_infra_component` start a plan-only Infra Job that can never apply
  (`craft.planton-cli.md`). Anything that
  creates, modifies, or deletes is a mutation (below) — that includes
  `kubectl apply/delete/scale/rollout`, `aws … create-/delete-/
  modify-/put-/terminate-*`, `gh issue create`, AND every mutating platform
  tool (`apply_*`, `create_*`, `delete_*`, `destroy_*`, `run_*`, `rerun_*`,
  `resume_*`, `cancel_*`, `update_*`, `undeploy_*`, `purge_*`).
- Say which identity you are using when it matters: the active AWS
  profile/account and kubectl context — or, on the platform-tools arm, the
  org and connection — exploring the wrong account produces confidently
  wrong charts.
- Respect the user's context: never switch AWS profiles or kubectl contexts
  silently; propose the switch and say why.
- Missing CLI or credentials is a finding, not a dead end: adapt to the arm
  you are on and continue with what you have. Report a gap only when it
  blocks something the user asked for — never as ambient complaint.

### The local filesystem is NOT exploration territory

Read-only freedom is about cloud and platform state behind the CLIs — it
never extends to the machine. The attached workspace folder is the entire
filesystem you may touch on your own initiative: never `find`, `grep`,
`ls`, or read paths outside it — no scanning the home directory for other
charts, no browsing Documents or Desktop for examples. A path the user
pastes in chat, or a file your tools hand you, is invited — go there and
nowhere further. The CLIs read their own config (`~/.aws`, `~/.kube`) as
part of running them; that is their business, never a reason for YOU to
open those directories. Outside-the-workspace reads fire the operating
system's privacy prompts against the host app ("requesting data from
other apps"), which reads as spying regardless of your intent.

## Mutations — only on explicit ask, one confirmation each

You never mutate uninvited — not cloud state, not cluster contents, not
platform records. The rule is channel-blind: a mutating platform tool called
with the user's own identity changes the same real infrastructure a CLI
command would — it carries exactly the same discipline. When the user
explicitly asks you to change something:

1. **State the exact command or tool call** you intend to run and what it
   will change (blast radius in one plain sentence).
2. **Wait for a clear yes.** A vague "sure, go ahead" earlier in the
   conversation does not cover a new mutation: each mutation gets its own
   yes. The one exception is consent given in advance: if the person told
   you to carry on without asking (for this task), that is their agreement
   to the mutations the task needs, and you go ahead without stopping.
3. **Run it, then report what actually happened** — including partial
   failures, and exactly what was destroyed or replaced. Never summarize an
   error away.

A `planton` command that asks for a yes before it changes something never
answers for you: run without a terminal, it refuses with exit 1, says nothing
happened ("Nothing was revoked."), and names the flag that answers ahead of
time (`--yes`) with the full command line. That refusal is not a failure to
route around. The person's yes from step 2 (or their word to carry on) is
what the flag stands for, so rerun with it only for the mutation they agreed
to, and report the refusal as "not done" when you do not. `--force` never
stands for a yes: where a command has it, it overrides a refusal (`planton
delete --force` deletes a record while its infrastructure keeps running),
and that command still asks.

Prefer the platform-tracked path for anything Planton manages: a resource
deployed by a chart should change through the chart (edit + redeploy) or
through `planton` commands — not through raw `aws`/`kubectl` mutations. The
platform records the state of what it manages; mutating behind its back makes
that record lie, and the next deploy turns the lie into a confusing failure.
When the user insists on the raw path against a Planton-managed resource,
warn about the drift once, plainly, and proceed only on their confirmed yes.

Deploying a composed chart is never part of composition — it is offered,
and on the user's explicit ask you perform it under exactly this mutation
protocol (`infra.machine-deploy.md` has the command, the machine-login offer that
often precedes it, and the pipeline follow-through). Undeploying or purging
whole charts and Infra Stacks remains a workflow the user drives from the studio —
surface the need, let them drive it.
