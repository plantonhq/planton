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
- **A Cloud Run service Planton deployed**: name its GcpCloudRun component
  (environment and slug). `planton cloudrun services describe -r
  GcpCloudRun/<slug> --env <env>` answers whether it serves, where traffic goes,
  why the newest revision didn't come up in Cloud Run's own words, and the
  Planton change behind each revision; `planton cloudrun revisions list`,
  `planton cloudrun services metrics` and `planton cloudrun services logs`
  (`--revision`, `--instance-id`, `--severity`, `--since`, `--grep`, `-f`) read
  the rest. On the platform-tools arm the tools are `get_cloud_run_service`,
  `list_cloud_run_revisions`, `get_cloud_run_metrics` and the bounded
  `read_cloud_run_logs`. Each look and each read of logs is a line in the
  organization's Access Log, judged in the component's environment; an agent
  only looks and reads logs there, never changes the service (traffic, scale
  and images go through its Planton service or component). Who looked at a
  service or read its logs is `planton cloudrun access-log` (`-r
  GcpCloudRun/<slug> --env <env>` for one service, `--act look|logs`,
  `--person`, `--since`, `--until`) or the tool
  `list_cloud_run_access_entries`: Organization Owners, Infrastructure Admins
  and Auditors read every line, anyone else only their own, and the page says
  which (`own_lines_only`). Every runtime's lines are in the console under
  Infrastructure, Access Log. "Google refused
  … logging.logEntries.list" means the connection's grant lacks Cloud Run
  Operations: apply its grant again; no Planton role fixes it. "Google
  Cloud's Cloud Monitoring API … is turned off in project …" names an API
  off in the connection's own project: applying the connection's grant again
  turns it on. A revision reading Retired serves nothing since another took
  its traffic; Google's kept sentence says whether it ever came up.
- **A Cloudflare Worker Planton deployed**: `planton workers status|deployments|versions|describe|metrics -r CloudflareWorker/<slug> --env <env>`, or the tools `find_cloudflare_workers` and `get_cloudflare_worker`, answer in Cloudflare's own words which version serves, the runs behind its versions, and its health; `references/service.cloudflare-workers.md` has the rest.
- **An ECS service Planton deployed** (an AwsEcsService or an AwsEcsExpressGatewayService): `planton ecs status <service> --env <env>`, or the tools `find_ecs_services` and `get_ecs_service`, answer in ECS's own words whether its latest deployment finished and still holds; `references/cloud.ecs-services.md` is the craft for everything else: tasks, events, metrics, logs, the acts that change what runs, shells, the Access Log, and who may do what.
- **An RDS database Planton deployed**: `planton rds status -r AwsRdsInstance/<slug> --env <env>` (or `-r AwsRdsCluster/<slug>` for an Aurora or Multi-AZ DB cluster, or the whole `-r <org>/<env>/<Kind>/<slug>`) answers in RDS's own words whether the database is healthy: its status, the one thing near a limit with the figure that proves it (CPU saturated, with active sessions on its vCPUs; an Aurora Serverless v2 instance at its ACU maximum; storage nearly full), engine and version, class with its vCPUs and memory (or "limit unknown" for a class with no EC2 twin), Multi-AZ and zones, storage, the endpoint, the master username and the Secrets Manager secret's ARN (never the password), read replicas, and RDS's newest events. A cluster lists each instance with the role AWS gives it now; roles move on a failover, so never read the writer from an instance's name. `planton rds metrics` (`--range 1h|3h|12h|1d|5d`) reads CloudWatch's metrics grouped as the RDS console's Monitoring tab; database load appears only while Performance Insights is on. To answer "what is slow", `planton rds insights` (`--range 15m|1h|3h|12h`, and on a cluster `--db-instance`, the writer now by default) reads Database Insights: load against the instance's vCPUs, what it waited on (CPU, `Lock:relation`, `IO:DataFileRead`), and the statements, client hosts and database users behind it. Statements are tokenized (values replaced by `?`), each with its digest id. `planton rds sql-text -r … <digest-id> --db-instance <id>` reads the statements behind one digest with their values. Performance Insights off is said, with the component field that turns it on (`performance_insights_enabled`). To answer "what did the database say", `planton rds logs -r …` prints a log RDS exports to CloudWatch Logs, word for word, PostgreSQL's or MySQL's line prefix included: `--type` names it by RDS's export name (postgresql, error, slowquery, general, audit, upgrade; the engine's main log by default), `--db-instance` one of a cluster's instances (each line names its instance otherwise), `--since`, `--since-time`, `--until`, `--tail` and `--grep` (RE2, over the whole range) as `planton ecs logs` takes them, `-f` to keep reading live, and `-o json` for one object per line. A log the database doesn't export is said, with the logs it does export and the component field that turns the export on (`enabledCloudwatchLogsExports`), never as "no lines"; a slow statement's `duration:` line and a lock wait are in the postgresql log only when the database's parameters log them (`log_min_duration_statement`, `log_lock_waits`). To answer "who changed it", `planton rds events -r …` (`--since 1h|12h|1d|7d|14d`, 1d by default; RDS keeps 14 days) prints RDS's events newest first, in RDS's words, grouped by what Planton knows of their cause: "<who> deployed <slug>" when a Planton change to the component was applying, "During RDS's daily backup window" or "During RDS's weekly maintenance window", or "Not from a Planton change". RDS's events name no actor, so never say who made a change outside Planton. To answer "can we restore, and to when", `planton rds backups -r …` prints the span a point-in-time restore can reach, the automated backups' retention and window, and the database's own snapshots (automated and manual) newest first; `planton rds maintenance -r …` prints the maintenance window, each instance's minor version upgrades and what RDS has pending, in its words (applying it now happens in AWS). A restore makes a new database: write a new component of the same kind, named anew, with `restoreToPointInTime` (`sourceDbiResourceId`, or `sourceClusterResourceId` on a cluster, with `useLatestRestorableTime` or a time in the window) or `snapshotIdentifier`, keep the source's network, class and parameter groups, leave `dbName` out of an instance's restore (RDS refuses it beside one), and apply it; never change the source's restore fields. The acts are `planton rds reboot -r …` (`--db-instance` names a cluster's instance, `--fail-over` fails a Multi-AZ instance over to its standby), `planton rds failover -r …` (a cluster only) and `planton rds snapshot -r …` (`--name`, else the slug and the time in UTC). Each asks first; without a terminal it refuses unless `--yes` was given, so ask the person before adding `--yes`. A protected environment asks why: add `--reason "<why>"`. RDS refusing an act in the database's state now (a reboot while it backs up, a second failover) is its own sentence; wait as it says. Events name an event one of these acts caused as "Rebooted through Planton" with its Access Log line, never who. There is no positional form: a database is named only by its component. On the platform-tools arm the tools are `find_rds_databases`, `get_rds_database` (`kind` AwsRdsInstance or AwsRdsCluster; `part`: overview, metrics, insights, events, backups or maintenance, with `range`, and `instance` for insights; events' `made_by` is the Planton change, one of Planton's acts (`planton_act`), RDS's window, or unset), `read_rds_sql_text` (`instance`, `digest_id`, `range`) and `read_rds_logs` (`log_type`, `instance_identifier`, `since`, `until`, `grep`, `max_lines`; history only, never live). Reading statements with their values (Read SQL Text, read_data on rds_database) and reading a log (Read Logs, read_logs on rds_database) are each their own permission, held by RDS Viewer, a Developer seat and the Owner, because both carry the values an application sent; an agent reads them only in an environment that isn't protected. Each look, each read of SQL text and each read of a log is a line in the organization's Access Log, judged in the component's environment; Rebooting, failing over and taking a snapshot are Operate (update on rds_database), held by RDS Operator, a Developer seat outside a protected environment and the Owner; an agent operates only where the environment isn't protected, through the CLI (no MCP tool acts), and every act is its own Access Log line. An agent never changes what the database declares (class, storage, engine version, log exports and backups go through its component). A refusal by Planton names who can grant RDS Viewer there. "AWS refused … rds:DescribeDBInstances" (or a Performance Insights action such as pi:DescribeDimensionKeys, or a logs action such as logs:FilterLogEvents) means the connection's grant lacks RDS Operations: update its grant; no Planton role fixes it. "AWS is throttling reads" means the account's own RDS API limits are spent; ask again shortly. A component not deployed yet, torn down, or whose database was deleted or recreated outside Planton is said so, and nothing in AWS is read for it.
- **An S3 bucket Planton deployed**: the verbs are `aws s3`'s, and the
  bucket is named by its S3 URI (`s3://<bucket>/<key>`; Planton finds the
  AwsS3Bucket component that deployed it), or by that component with `-r
  AwsS3Bucket/<slug> --env <env>`. `planton s3 ls` lists the buckets you can
  see; `planton s3 ls s3://<bucket>/<prefix>` lists a folder as `aws s3 ls`
  prints it (`--recursive`, `--human-readable`, `--summarize`); `planton s3
  head-object s3://<bucket>/<key>` reads an object's overview (size, storage
  class, encryption, content type, and the names of its metadata and tags,
  never their values); `planton s3 list-object-versions s3://<bucket>/<prefix>`
  lists versions and delete markers. To read an object's contents (a log, a
  fixture, an export), download it into the workspace and read the file:
  `planton s3 cp s3://<bucket>/<key> ./<file>` (a destination ending in `/`
  keeps the object's name; `--recursive` takes every object under a prefix
  into a folder). It lands at mode 0600, never replaces a file already there
  unless `--force`, prints no link in any output, and `-o json` gives each
  file's key, size, ETag, CRC64NVME checksum and version. There is no other
  way to read contents: no tool answers them, and no link is ever handed out.
  Looking needs S3 Viewer, reading S3 Reader, S3 Editor or a Developer seat,
  in the component's environment. Uploading (`planton s3 cp ./<file>
  s3://<bucket>/<key>`) and deleting (`planton s3 rm s3://<bucket>/<key>`) are
  a person's acts: Planton refuses them to an agent, so never run them and
  never route around the refusal with the cloud's own CLI; give the person the
  exact command, which asks them first and says whether S3 keeps what it
  replaces or deletes. On the platform-tools arm the tools are
  `find_s3_buckets`, `get_s3_bucket`, `list_s3_objects` and `get_s3_object`,
  all looks: an object's contents can't be read there, so say so and give
  the person the `planton s3 cp` command. Each look and each read is a line
  in the organization's Access Log, judged in the component's environment. A
  refusal by Planton names who can grant the role there. "AWS refused …
  s3:GetObject" (or another s3: action) means the connection's grant lacks
  Amazon S3 Operations: update its grant; no Planton role fixes it.
  Who can reach a bucket is `planton s3 access s3://<bucket>` (or
  `get_s3_bucket_access`): S3's own verdict first ("Bucket and objects not
  public", "Objects can be public", "Public", "Only authorized users of this
  account"), then the bucket's and its account's Block Public Access, each
  policy statement as the plain sentence of what AWS enforces (a statement
  naming the bucket's own account as its principal "grants nothing by
  itself"), Object Ownership, CORS, website hosting, the other AWS accounts
  its policy or replication reaches, and IAM Access Analyzer's findings when
  an analyzer runs. How it is configured is `planton s3 settings`
  (`get_s3_bucket_settings`): versioning, encryption, Object Lock, logging,
  tag keys, website, and lifecycle and replication rules as sentences. Each
  setting says how it compares with Planton's record ("as in Planton's
  record", "differs", "not set by Planton"); whether the bucket drifted is
  the component's own drift check, which the access answer carries; a change
  always goes through the component, never the bucket. Size over time is
  `planton s3 metrics` (`--range 2w|1m|3m|6m|15m`, or `get_s3_bucket_metrics`):
  S3's free daily CloudWatch figures, a day old, plus the largest folders
  from a walk of current objects that stops at 100,000 objects or 20 seconds
  and says so. Who looked at, read, changed or deleted what is `planton s3
  access-log` (`--act look|read|change|delete`, `--person`, `--since`,
  `--until`, `--page-size`) or `list_s3_access_entries`: Organization
  Owners, Infrastructure Admins and Auditors read every line, anyone else
  only their own. "AWS refused … s3:GetBucketPolicy" (or another read these
  answers need) on one part leaves the rest standing; the grant predates
  these reads, so update it.
- **An EC2 instance Planton deployed**: `planton ec2 status <instance> --env <env>`
  (or `-r AwsEc2Instance/<slug> --env <env>`) answers in EC2's own words
  whether the instance is healthy: its state, "2/3 checks passed" and which
  check failed (the system and EBS checks are AWS's side, the instance check
  is the owner's: its operating system and network), AWS's remedy, what AWS
  scheduled for it (a retirement, a reboot), the CloudWatch alarms that watch
  it with their condition, and what Planton recorded at its last deploy
  beside the live state (a public IPv4 that isn't an Elastic IP changes on
  every stop and start). `planton ec2 describe` prints its AMI, type,
  addresses, security groups and rules, volumes and tags, and `planton ec2
  metrics --range 1h|3h|12h|1d|3d|1w` its CPU, network, EBS and, for a
  burstable type, CPU credits. When an instance won't boot (its instance
  check failed, it can't be reached), `planton ec2 system-log` prints what it
  printed to its serial console, as EC2 kept it, with when EC2 captured it:
  the log usually says why ("Network is unreachable", a kernel panic, a
  failed mount). `planton ec2 screenshot --save shot.jpg` saves the console's
  image (none on Graviton or bare metal types, or while the instance isn't
  running). What a machine prints can hold data, so reading it is its own
  permission (Read System Log, `read_logs` on `ec2_resource`) and its own
  Access Log line. On the platform-tools arm the tools are
  `find_ec2_instances`, `get_ec2_instance` (`part`: overview, details or
  events), `get_ec2_metrics` and `read_ec2_system_log`. Each look is a line
  in the organization's Access Log, judged in the component's environment;
  an agent looks and reads the system log, never stops, starts or reboots
  the instance, and its type and AMI change through its component. "AWS refused … ec2:DescribeInstances" means the
  connection's grant lacks EC2 Operations: update its grant; no Planton role
  fixes it. A part AWS refused on its own (the alarms, a security group's
  rules) is named while the rest still reads.
- **A Compute Engine VM Planton deployed**: `planton gce status <vm> --env <env>`
  (or `-r GcpComputeInstance/<slug> --env <env>`) answers in Compute Engine's
  own words: its status (the API's `TERMINATED` is the console's Stopped), its
  zone, machine type with vCPUs and memory, how long it has been up, its
  external and internal addresses (an ephemeral external address may change on
  every stop and start), and what Planton recorded at its last deploy beside
  the live state. Running means powered on: Compute Engine can't see inside
  the VM, so a VM whose network is down still reads Running. `planton gce
  describe` prints the console's Details: machine configuration, the network
  interfaces with the firewall rules that reach the VM (Compute Engine's own
  computation, VPC rules and firewall policies alike), network tags, disks
  (zonal or regional) and the boot image, the service account, whether OS Login
  is on, labels, and the keys of its custom metadata, never their values.
  `planton gce metrics --range 1h|6h|12h|1d|2d|4d|1w` prints Cloud Monitoring's
  CPU utilization (a shared-core type may read above 100%), network and disk
  charts, a few minutes behind; memory and disk space need the Ops Agent on the
  VM. When a VM reads Running but won't answer (a bad fstab line drops it into
  emergency mode, its network never came up), `planton gce serial-output`
  prints what it printed to its console, serial port 1, oldest line first on
  stdout (the port and read time go to stderr), the newest 64 KB unless
  `--start` names a byte position; `--port 2` to `4` reads another port and
  `--follow` keeps reading what it prints next. `planton gce screenshot --save
  <file>` writes its display as an image; most VMs have no display device,
  which it says. Reading either is its own permission, Read Serial Port
  (Compute Engine Observer, a Developer seat, or the owner), because what a
  machine prints can hold data. On the platform-tools arm the tools are
  `find_gce_instances`, `get_gce_instance` (`part`: overview, details or
  firewalls), `get_gce_metrics` and `read_gce_serial_output` (`port`,
  `start`: pass the answer's `next` to read only what followed). Each look and
  each port read is a line in the organization's Access Log, judged in the
  component's environment; an agent looks and reads the serial port, never
  starts, stops or resets the VM, and its machine type, image and metadata
  change through its component. "Google refused … compute.instances.get" means the
  connection's grant lacks Compute Engine Operations: update its grant; no
  Planton role fixes it. A part Google refused on its own (the firewall rules,
  a disk, the machine type, the image) is named while the rest still reads. A
  VM deleted or recreated outside Planton is said so.
- **A Cloud SQL instance Planton deployed** (a GcpCloudSql, a primary or a
  read replica, each its own component): `planton cloudsql status <slug> --env
  <env>` (or `-r GcpCloudSql/<slug> --env <env>`, or the whole `-r
  <org>/<env>/GcpCloudSql/<slug>`) answers in Cloud SQL's own words: its state
  (RUNNABLE reads Running; a stopped instance is RUNNABLE with activation
  policy NEVER), the one thing that matters now with the figure that proves it
  (CPU saturated, disk nearly full, restarting, in maintenance, the standby not
  ready, or a failover in the last hour with who started it), whether it is
  highly available and which zone serves it now (after a failover, the former
  standby's zone, whatever the component declares), the engine and version,
  edition, machine with its vCPUs and memory, the connection limit and where it
  comes from (the instance's max_connections flag, Cloud SQL's default for the
  machine, or unknown), how to connect, its databases and users by name (never
  a password), its read replicas with their replay lag, and its newest
  operations with who started each: a Planton run (the person and the run, the
  instance's or a replica's, database's or user's component that names it),
  Planton's connection with no run, Automatic (Cloud SQL on its own), or the
  account Google names, outside Planton. `planton cloudsql metrics --range
  1h|6h|12h|1d|7d|30d` prints Cloud Monitoring's charts from the moment the
  instance was created (a reused name carries an earlier instance's history),
  and `planton cloudsql operations` pages through every operation. On the
  platform-tools arm the tools are `find_cloud_sql_instances` and
  `get_cloud_sql_instance` (`part`: overview, metrics or operations). Each look
  is a line in the organization's Access Log, judged in the component's
  environment; a replica's own state shows only where you may also look in its
  environment. An agent only looks: restarts, failovers, backups, the machine,
  flags and replicas change through the component. "Google refused …
  cloudsql.instances.get" means the connection's grant lacks Cloud SQL
  Operations: update its grant; no Planton role fixes it. An instance without
  Planton's planton_dev_id label is refused until its component is deployed
  again; one deleted or recreated outside Planton is said so.
- **An Azure container app Planton deployed**: the verbs are `az
  containerapp`'s. `planton containerapp show <service> --env <env>` (or `-r
  AzureContainerApp/<slug> --env <env>`, or the whole `-r
  <org>/<env>/AzureContainerApp/<slug>`; there is no three-part form) answers
  in Container Apps' own words whether the app serves, is scaled to zero (when
  it last woke and how long its replica took to start, from Azure's own
  events), or isn't serving and why. A failing revision leads with Azure's
  cause (a Key Vault secret it can't read, naming the identity, the vault and
  the missing action; a container that keeps exiting, with its exit code) and
  what to do, then At Deploy (what Planton's deploy check recorded, never the
  live state), the Application URL, the revision mode, the active revisions
  with their traffic and the Planton run behind each, and what Azure runs
  (each variable by name and source, never a value). Scaled to zero is asleep,
  not down: Planton never sends a request to wake it, and neither should you
  unless asked. `planton containerapp revision list` (`--all` for inactive
  ones), `planton containerapp replica list` (`--revision <suffix>`: each
  replica's containers and restarts) and `planton containerapp metrics`
  (`--range 1h|12h|1d|7d`, `--revision`) read the rest. On the
  platform-tools arm the tools are `find_container_apps` (it returns each
  app's `env`, `slug` and the service that deploys it) and `get_container_app`
  (`part`: overview, revisions, events or metrics). To answer "what did it
  say", `planton containerapp logs` prints what the app's containers write
  and what Azure records, each line marked App or Azure: live from Azure's own
  log stream by default (each stream's newest lines, at most 300, `-f` to keep
  following), or a range from the environment's Log Analytics workspace with
  `--since 2h` or `--from`/`--to` (at most 5,000 lines). `--type console|system`
  picks one source, `--revision`, `--replica` and `-c` narrow it, and
  `--match` (with `--regex`, RE2, and `--match-case`) searches. A scaled-to-zero
  app has no app output and says so; Azure's lines still come. An environment
  that keeps no log has no range. The tool is `read_container_app_logs`
  (history or the newest lines only, never following). Reading logs is Read
  Logs (read_logs on container_app_resource), held by Container Apps Viewer, a
  Developer seat and the Owner. `planton containerapp exec` opens a console in
  one replica's container for a person (`--revision`, `--replica`, `-c`
  default from `replica list`; `--command` names one program with no
  arguments, bash else sh by default; `--debug-console` opens Azure's debug
  container beside a distroless image, as root, with the app's files at
  `/proc/1/cwd/`; `--reason` where a protected environment asks). Opening a
  console is Container Apps Responder's or a Developer seat's, every session is
  recorded and replayable in the Access Log, and an agent never opens one: say
  so and give the person the command. A Warning in `reasons` is
  a revision's cause only while no matching success is newer; Azure's events
  may be minutes behind. Each look is a line in the organization's Access
  Log, judged in the component's environment: an agent looks and reads logs
  wherever its person may, and never changes the app (image, scale and traffic
  go through its Planton service or component). A refusal by Planton names
  who can grant Container Apps Viewer there; say it in those words and stop,
  never look for another way in. "Azure refused … Microsoft.App/containerApps/read"
  (or a `refused` part naming Log Analytics actions or a workspace) means the
  connection's grant lacks Container Apps Operations: an Infrastructure Admin
  updates its grant; no Planton role fixes it. "Azure is throttling reads"
  means the subscription's own read limits are spent; ask again shortly. A
  component not deployed yet, torn down, or whose app was deleted or made
  again outside Planton is said so, and nothing in Azure is read for it.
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
