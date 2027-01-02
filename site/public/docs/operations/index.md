---
title: "Operations"
description: "Real-time operations gateway for inspecting, debugging, and managing deployed infrastructure across Kubernetes, AWS, GCP, Azure and Cloudflare"
icon: cloud
order: 50
tags:
  - Operations
  - Operations
  - Kubernetes
  - Multi-Cloud
---

# Cloud Ops

Cloud Ops is Planton's real-time operations gateway. It lets developers and operators inspect, debug, and manage deployed infrastructure across Kubernetes, AWS, GCP, Azure and Cloudflare — from the web console and CLI — without distributing credentials or opening firewall rules.

## Why Cloud Ops Exists

Infra Hub provisions infrastructure. Service Hub deploys applications. But once everything is running, a fundamental question remains: **how do you see what's happening?**

Without a unified operations layer, teams face a fragmented reality:

- **Developers need kubectl access** to view pods, read logs, and debug failures. This means distributing kubeconfig files, managing Kubernetes RBAC, and teaching every developer CLI commands for each cluster.
- **Operators need cloud console access** to inspect EC2 instances, check storage buckets, or verify VM status. This means maintaining IAM credentials per operator per cloud account per environment.
- **Security teams worry about credential sprawl.** Every developer with direct cluster access holds credentials that could be misused or leaked. Every operator with console access adds to the blast radius.
- **Visibility is fragmented** across cloud provider consoles, terminal sessions, and monitoring tools. There is no single place to answer "what's running for this deployment?"

Cloud Ops solves this by routing all operational requests through Planton's secure tunnel infrastructure. Developers and operators interact with Cloud Ops through the web console or CLI. Cloud Ops resolves the correct credentials, routes the request to the appropriate [Planton Runner](/docs/runner) deployed in customer infrastructure, and the runner executes the operation using local credentials. With runner-delegated or keyless connections, no cloud credential is stored in Planton; a connection with inline credentials is the exception, kept encrypted ([Security: Credential Isolation](/docs/security#credential-isolation)).

## Two Ways to Access

Cloud Ops offers two access modes, designed for two different audiences. Kubernetes supports both; the GCP and Azure listings support admin mode.

### Developer Mode

Developers think in terms of their deployments: "show me the pods for my API." They specify their Infra Component — the deployment they care about — and Cloud Ops resolves everything else.

When a developer targets an Infra Component, the system:

1. Looks up the Infra Component in Infra Hub to find its cluster, namespace, and connection
2. Verifies the developer may do the act there: in a Kubernetes cluster, in the environment the component's namespace belongs to
3. Routes the operation to the correct runner, scoped to the Infra Component's namespace

The developer never needs to know which cluster their deployment runs on, what namespace it lives in, or which credential connects to it.

**In the CLI**, developer mode uses the `--resource` flag:

```bash
planton kubectl get pods -r acme/prod/KubernetesDeployment/payments-api
```

**In the web console**, an Infra Component's **More** menu has **Open in Kubernetes**, which opens its own object, live, on its cluster's page.

### Admin Mode

Infrastructure administrators think in terms of clusters and accounts: "show me everything in the production namespace" or "list every Compute Engine VM in the production project." They specify a provider connection (credential) and supply provider-specific parameters directly.

In Kubernetes, name the connection (`--connection`) and the namespace (`-n`). For the [Resource Browser](/docs/operations/resource-browser), connection resolution follows a fallback chain:

1. If a specific connection is provided, use it directly
2. If only an environment is provided, use the environment-level default connection
3. If neither is provided, use the organization-level default connection

For details on how default connections are configured, see [Connections > Default Connections](/docs/connections/default-connections).

**In the CLI**, admin mode uses the `--connection` flag:

```bash
planton kubectl get pods --connection k8s-prod-cluster -n kube-system
```

### How the Two Modes Compare

| Aspect | Developer Mode | Admin Mode |
|--------|---------------|------------|
| **Target audience** | Service developers | Infrastructure administrators |
| **Mental model** | "Show me pods for my deployment" | "Show me pods in kube-system" |
| **Namespace/region** | Found from the Infra Component | Supplied by the caller |

Both modes use the same operations, the same tunnel infrastructure, and the same security model. The access mode determines how Cloud Ops finds the target, not what you may do there. In a Kubernetes cluster, what you may do in a namespace depends on the environment that namespace belongs to, whichever way you named it; a namespace in no environment is open only to someone who may manage the whole cluster ([who may do what](/docs/operations/kubernetes-operations#who-may-do-what)).

## Supported Providers

### Kubernetes (Full Operations)

Kubernetes has the deepest Cloud Ops integration, covering the full spectrum of day-2 operations:

- **The Overview** — How a cluster is doing: what needs attention, pods and workloads by health, nodes and their use, warnings, and charts from your own Prometheus
- **Live objects** — Every kind the cluster serves, custom resources included, in live tables, with each object's overview, events and YAML
- **Logs** — Every pod of a workload merged by time, with the end of a crashed run and how it ended
- **Shells** — A real terminal in a container whose image has a shell, from the browser or the CLI, recorded and replayable
- **Changes** — Edit, scale, restart, resume and delete, each judged in the namespace's environment
- **Sharing a cluster** — Namespaces placed in environments, so the people of each environment work in its namespaces, and deploys can't reach another environment's
- **The Cluster Access Log** — Every act and every refusal, by person and agent
- **The cloud side** — An EKS, GKE or AKS cluster's node pools, add-ons, access and upgrades, in its cloud's words

Both modes work for looking, logs, shells and changes. Placing a namespace, Team Access and the cloud side name a connection; the access log covers every cluster, narrowed by `--connection` when you want one. People get into a cluster by environment, not by team: a team gets in by holding a role in an environment.

See [Kubernetes Operations](/docs/operations/kubernetes-operations) for the full reference.

### Amazon ECS

The Amazon ECS services Planton deployed open from their service, run or infra component, in ECS's own words, with no AWS login:

- **Look** — The service's status, tasks and why they stopped, deployments and rollbacks, events, target health and metrics, with 7 days of stopped tasks and events kept by Planton
- **Logs** — What its containers wrote to CloudWatch Logs, by task and container
- **Changes** — Force New Deployment and Stop Task, judged in the service's environment
- **Shells** — A terminal in a running container through ECS Exec, recorded and replayable
- **The Access Log** — Every act and every refusal, by person and agent

See [ECS Operations](/docs/operations/ecs-operations) for the full reference.

### Cloud Run

The Cloud Run services, jobs and worker pools Planton deployed open from the service or component that deploys them, with nobody needing a Google login:

- **Is it serving** — The URL, where traffic goes, each revision's readiness in Cloud Run's words, and the Planton change behind it
- **Logs** — Cloud Logging, live, for a service, a revision, an instance, or a job's execution, task and attempt
- **Traffic and instances** — Moved through the service's own environment, so every later deploy keeps the move
- **Jobs** — Each execution's tasks and attempts, and Execute, as declared or with its own task count and timeout
- **Who may do what** — GCP Cloud Run Observer and GCP Cloud Run Operator by environment, and every act in the Access Log

See [Cloud Run Operations](/docs/operations/cloud-run-operations) for the full reference.

### Compute Engine

The Compute Engine VMs and managed instance groups Planton deployed open from the component that deploys them, with nobody needing a Google login:

- **Is it healthy** — Its status, machine type, addresses and the firewall rules that reach it, in Compute Engine's words, with Cloud Monitoring's charts
- **Why it won't boot** — What it printed to its serial port, followed live, and its screenshot
- **A shell** — In the browser or the terminal through Identity-Aware Proxy, signed in with OS Login, each thing it needs checked first
- **Power** — Start, Stop, Suspend, Resume and Reset as the console's buttons; the machine type and a group's size change through the component
- **A group's VMs** — Each VM with what Compute Engine is doing to it and its health, and the errors Compute Engine kept
- **Who may do what** — GCP Compute Engine Observer and GCP Compute Engine Operator by environment, and every act in the Access Log

See [Compute Engine Operations](/docs/operations/compute-engine-operations) for the full reference.

### Amazon EC2

The EC2 instances and Auto Scaling groups Planton deployed open from the component that deploys them, with nobody needing an AWS login:

- **Is it healthy** — Its state; its three status checks, and for a failed one, whose side it's on and AWS's remedy; what AWS scheduled; and CloudWatch's alarms and charts
- **Why it won't boot** — What it printed to its serial console, and its screenshot
- **A shell** — On a Linux instance, in the browser or the terminal through Session Manager, with no SSH key or open port. Planton checks everything the shell needs before it opens
- **Power** — Stop, Start and Reboot from **Instance State**; the instance type and a group's capacity change through the component
- **A group** — Whether it is at its desired capacity, its instances with AWS's lifecycle and health, and its scaling activity with AWS's cause
- **Who may do what** — AWS EC2 Viewer and AWS EC2 Operator by environment, and every act in the Access Log

See [EC2 Operations](/docs/operations/ec2-operations) for the full reference.

### Azure Container Apps

The Azure container apps and Container Apps jobs Planton deployed open from the service or component that deploys them, with nobody needing an Azure login:

- **Is it serving** — Whether the app serves or is scaled to zero, its revisions and the traffic each takes, replicas, and Azure's cause when a revision fails
- **Logs and console** — Live or from Log Analytics for an app, a revision, a replica or a container, and a shell in a replica's container
- **Traffic** — Send all traffic to a revision or split it, through the service's own environment, so every later deploy keeps the move
- **Jobs** — Each execution with Azure's status and why it failed, Run Now and Stop Execution
- **Who may do what** — Azure Container Apps Viewer and Azure Container Apps Responder by environment, and every act in the Access Log

See [Container Apps Operations](/docs/operations/container-apps-operations) for the full reference.

### Azure App Service

The Azure App Service web apps Planton deployed open from the service or component that deploys them, with nobody needing an Azure login:

- **Is it serving** — Whether the app serves and the one reason, judged from its last container start and its health check, with that start in App Service's own steps
- **Logs** — What App Service records and what your app writes, live from each instance or a range from Log Analytics, every setting's value masked
- **Console** — A shell in the app's container on one instance, recorded, and a plain answer when the image has no shell
- **Restart, stop, start and wake** — The portal's toolbar acts, and the one request App Service waits for after failed starts
- **Who may do what** — Azure Web App Viewer and Azure Web App Operator by environment, and every act in the Access Log

See [Web Apps Operations](/docs/operations/web-apps-operations) for the full reference.

### Azure Virtual Machines

The Azure virtual machines and virtual machine scale sets Planton deployed open from the component that deploys them, with nobody needing an Azure login:

- **Is it healthy** — Its power state in the portal's words, the VM agent's last report, Resource Health, the security rules that reach it, its disks and Azure Monitor's charts
- **Why it won't boot** — What it printed to its serial console, followed live, and its screenshot
- **A shell** — On a Linux VM, in the browser or the terminal through Azure Bastion, signed in with Microsoft Entra, each thing it needs checked first
- **Power** — Start, Restart and Stop (deallocate) as the portal's buttons; the size and a scale set's instance count change through the component
- **A scale set's instances** — Each instance's health, automatic repairs and upgrades, and what Azure's Activity Log says made or removed it
- **Who may do what** — Azure VM Viewer and Azure VM Operator by environment, and every act in the Access Log

See [Azure Virtual Machines](/docs/operations/azure-vm-operations) for the full reference.

### Amazon S3

The S3 buckets Planton deployed open from the component that deploys them, with nobody needing an AWS login:

- **Objects** — Folders and objects as the S3 console lists them, versions included, with a preview of text, JSON, CSV and logs
- **Files** — Download, upload and delete, a whole folder included, on links that go straight between your machine and S3
- **Who can reach it** — S3's own answer to whether the bucket is public, its policy in plain words, and each setting beside what Planton applied
- **Size over time** — S3's daily size and object count, and the largest folders
- **Who may do what** — AWS S3 Viewer, AWS S3 Reader and AWS S3 Editor by environment, and every act in the Access Log

See [Amazon S3 Buckets](/docs/operations/s3-operations) for the full reference.

### Amazon DynamoDB

The DynamoDB tables Planton deployed open from the component that deploys them, with nobody needing an AWS login:

- **Is it healthy** — Throttling counted by its cause and where it happened, capacity as AWS holds it, indexes and CloudWatch's charts
- **Read items** — A query or a scan Planton builds, in `aws dynamodb`'s own flags, up to 50 items a page with DynamoDB's cost line
- **Change items safely** — Create, edit and delete an item, each shown as a diff first and landing only if the item is still as it was read
- **Backups and restore** — The point-in-time window, Back Up Now, and Restore to a New Table, which declares the source's keys and indexes
- **Who may do what** — AWS DynamoDB Viewer, AWS DynamoDB Reader and AWS DynamoDB Editor by environment, and every act in the Access Log

See [Amazon DynamoDB Tables](/docs/operations/dynamodb-operations) for the full reference.

### Amazon SES

The Amazon SES account Planton's identities send from opens from any SES component, with nobody needing an AWS login:

- **Standing** — Sandbox or production, account health, the last 24 hours' sends against the daily quota
- **Can it send** — Each identity's verification, DKIM and MAIL FROM, and the DNS records it still needs
- **Why didn't they get my email** — Check a Recipient: whether the account can reach the address, whether it is suppressed and why, where its events go
- **The suppression list** — Look up, browse and remove an address, asked in every environment that shares the list
- **Test emails** — A Planton-written test email to the mailbox simulator or an address identity SES verified
- **Who may do what** — AWS SES Viewer, AWS SES Reader and AWS SES Operator by environment, and every act in the Access Log

See [Amazon SES](/docs/operations/ses-operations) for the full reference.

### Amazon RDS

Each Amazon RDS DB instance, Aurora cluster and Multi-AZ DB cluster Planton deployed opens from the component that deploys it. Nobody needs an AWS login to see it or act on it:

- **Is It Healthy** — Its status and the one thing nearest a limit, a cluster's instances with the role each holds now, and CloudWatch's charts
- **What Is Slow** — Database Insights: what the load waited on and the statements behind it, their values shown only to someone with **Read SQL Text**
- **Logs and Events** — The logs it exports to CloudWatch Logs, live or over a range, and RDS's events grouped by what caused them
- **Reboot, Fail Over, Snapshot and Restore** — Reboot, fail over and snapshot each ask first; a restore always makes a new database
- **Who May Do What** — AWS RDS Viewer and AWS RDS Operator by environment, and every look, read and act in the Access Log

See [Amazon RDS Databases](/docs/operations/rds-operations) for the full reference.

### Azure Database for PostgreSQL and MySQL

The Azure PostgreSQL and MySQL flexible servers Planton deployed open from the component that deploys them, with nobody needing an Azure login:

- **Is it healthy** — A server's state, high availability and the zones serving now, connections against `max_connections`, its replicas and Azure Monitor's charts, in Azure's words
- **What Azure did** — The activity log, each operation with who caused it: through Planton, outside Planton, or Azure on its own
- **What is slow** — Query Store for PostgreSQL, the slow query log for MySQL, and reading a statement's text is a recorded read of its own
- **Logs** — PostgreSQL's log, or MySQL's slow, audit and error logs, followed from Log Analytics, or read from Azure's Server logs files
- **Restart, fail over and restore** — Restart, Fail Over, Stop, Start, Take Backup and moving maintenance Azure planned; Restore to a New Server makes a new component and leaves the server as it is
- **Who may do what** — Azure PostgreSQL Viewer, Azure PostgreSQL Operator, Azure MySQL Viewer and Azure MySQL Operator by environment, and every act in the Access Log

See [Azure Database for PostgreSQL](/docs/operations/azure-postgresql-operations) and [Azure Database for MySQL](/docs/operations/azure-mysql-operations) for the full reference.

### Azure Cosmos DB

The Azure Cosmos DB accounts Planton deployed open from the component that deploys them, with nobody needing an Azure login or the account's keys:

- **Is it healthy** — Throttled requests against Microsoft's 5%, a hot partition, latency and availability, with Azure Monitor's charts in Insights
- **Read items** — Data Explorer builds each query from the partition key, filters and a sort, and says what every page cost in request units
- **Change items safely** — Create, replace and delete one item, each replace and delete landing only if the item is still as it was read
- **Restore** — How far back a restore reaches and what changed in it; Restore to a New Account makes a new component and leaves the account as it is
- **Who may do what** — Azure Cosmos DB Viewer, Reader and Editor by environment, items reached only through a data role you declare, and every act in the Access Log

See [Azure Cosmos DB Accounts](/docs/operations/azure-cosmos-db-operations) for the full reference.

### Azure Service Bus

The Azure Service Bus namespaces Planton deployed open from the component that deploys them, with nobody needing an Azure login or the namespace's keys:

- **Where messages wait** — Dead letters waiting and where, entities near their size limit or refusing sends, and a topic shown as its subscriptions' sum, never the portal's 0
- **Why they dead-letter** — Peek at a queue's or subscription's messages and dead letters, each reason beside its body, without locking or moving anything
- **Send, resubmit and purge** — A test message with who receives it named first; dead letters put back and removed only once their copy is accepted; a purge that names what stays and says how many went
- **Who may do what** — Azure Service Bus Viewer, Reader and Editor by environment, a protected environment asking why, and every act in the Access Log

See [Azure Service Bus Namespaces](/docs/operations/azure-service-bus-operations) for the full reference.

### Amazon EventBridge

The EventBridge buses, rules and schedules Planton deployed open from the component that deploys them, with nobody needing an AWS login:

- **Why an event didn't arrive** — Each rule's pattern beside its targets, and whether each target accepts the rule's events, read from its policy and key before the first event fails
- **When a schedule runs next** — Next runs in the schedule's own time zone, and whether its role can deliver to its target
- **Test and send** — Test Pattern checks a sample event without sending it; Send Test Event names every target an event reaches before one is sent
- **Who may do what** — AWS EventBridge Viewer, AWS EventBridge Reader and AWS EventBridge Editor by environment, and every act in the Access Log

See [Amazon EventBridge](/docs/operations/eventbridge-operations) for the full reference.

### Amazon SNS

The SNS topics Planton deployed open from the topic's component, or from any of its subscription components, with nobody needing an AWS login:

- **Will each subscriber get its messages** — Every subscription led by whether it will, read from the queue's or function's own policy and key, with the statement that admits the topic when one refuses
- **Test and publish** — A sample message tested against every filter policy, then published as a real message, with a protected subscriber's environment asking why
- **Why a delivery failed** — SNS's delivery status logs in AWS's own words, and whether the topic's logging can write at all
- **Who AWS lets publish** — The topic's access policy in plain sentences beside Planton's record, and what its KMS key lets each AWS service do
- **Who may do what** — AWS SNS Viewer, AWS SNS Reader and AWS SNS Editor by environment, and every act in the Access Log

See [Amazon SNS Topics](/docs/operations/sns-operations) for the full reference.

### Cloud Tasks

The Cloud Tasks queues Planton deployed open from the component that deploys them, with nobody needing a Google Cloud login:

- **Is it moving** — Running, Paused or Disabled, Cloud Tasks' own estimates, and when a failing handler is what slows the queue
- **Why tasks fail** — Each task's last response in one form, what a 403, a 404 or a timeout means, and the handler's refused calls
- **Where a task went** — The queue's own log, a task's attempts even after it is gone, and a task's body and headers as a recorded read, a credential only as its fingerprint
- **Run, delete and purge** — Run a task now even on a paused queue, delete tasks, or purge the queue, each asking why in a protected environment
- **Who may do what** — GCP Cloud Tasks Observer, Reader and Editor by environment, and every read and act in the Access Log

See [Cloud Tasks Queues](/docs/operations/cloud-tasks-operations) for the full reference.

### Amazon SQS

The SQS queues Planton deployed open from the queue's component, a dead-letter queue on a page of its own, with nobody needing an AWS login:

- **Is it backing up** — One verdict, worst first (Failing, Not Deleting, Falling Behind, Keeping Up, Idle), in the queue's own numbers, with its dead-letter queue's depth on the queue's page
- **Who reads it and who sends to it** — Lambda triggers checked against AWS's recommendations, EventBridge pipes, and the Planton components that send to it with whether the queue's policy and key let each in
- **Read messages** — Inspect reads a queue nothing consumes and gives every message back; Poll holds up to 10 for 60 seconds to return or delete one, with each receive's cost toward the redrive limit said first
- **Send, purge and redrive** — A test message, a purge, and a redrive from a dead-letter queue always to one named queue Planton deployed, judged at both, with its history and Cancel
- **Who may do what** — AWS SQS Viewer, AWS SQS Reader and AWS SQS Editor by environment, a protected environment asking why, and every act in the Access Log

See [Amazon SQS Queues](/docs/operations/sqs-operations) for the full reference.

### Firebase Authentication

The users of an app whose sign-in Planton deployed open from the GcpIdentityPlatformConfig component, with nobody needing a Google Cloud login:

- **Find a user** — Search by a whole email, phone number or UID, or browse 50 at a time, newest first; a user's page says whether they can sign in and why not
- **Why a sign-in failed** — Identity Platform's request logs, live or over a range, with `INVALID_LOGIN_CREDENTIALS` explained
- **Act on a user** — Disable (which also signs them out everywhere), Enable, Sign Out Everywhere and Delete, each asking why in a protected environment
- **Sign-in method and usage** — The providers, domains and tenants as Google holds them, and this month's active users and SMS
- **Who may do what** — GCP Firebase Authentication Viewer, Reader and Editor by environment, and every read and act in the Access Log

See [Firebase Authentication](/docs/operations/firebase-auth-operations) for the full reference.

### Pub/Sub

The Pub/Sub topics and subscriptions Planton deployed open from their components, with nobody needing a Google Cloud login:

- **Is my subscriber keeping up** — One verdict, worst first, from the backlog, the oldest message's age and Pub/Sub's own count of dead-letter moves it couldn't make, each reading with how old it is
- **Look at messages, and what that does** — Pull holds up to 10 for a minute with each one's delivery attempt said first; Inspect reads a dead-letter topic's messages and gives every one back
- **Publish, purge and replay** — Publish says which subscriptions get a message, skip it by their filter or keep retrying it; Purge says whether a replay can bring the messages back; Replay goes back to a time or a snapshot and says what it acknowledges
- **Who may do what** — GCP Pub/Sub Observer, Reader and Editor by environment, and every look and act in the Access Log

See [Pub/Sub Topics and Subscriptions](/docs/operations/pubsub-operations) for the full reference.

### Firestore

The Firestore databases Planton deployed open from the component that deploys them, with nobody needing a Google Cloud login:

- **Is it healthy** — The last hour's verdict, with your app's own refused requests told apart from Google's failures, and usage with today's cost at list price
- **Read documents** — Collections, documents and questions built as the Firebase console builds them, 50 a page with what Firestore billed for each
- **Change documents safely** — Add, edit and delete one document, each shown before and after and landing only if it is still the version read
- **Indexes** — Composite indexes, exemptions and TTL policies in Firestore's words, each beside the component that declares it
- **Backups, restore and clone** — The recovery window, schedules and backups; a restore or a clone makes a new database recorded as its own component, which you import once Google is done
- **Who may do what** — GCP Firestore Viewer, Reader and Editor by environment, restore and clone for a Developer seat, and every act in the Access Log

See [Firestore Databases](/docs/operations/firestore-operations) for the full reference.

### Cloudflare D1

The D1 databases Planton deployed open from the component that deploys them, with nobody needing a Cloudflare login:

- **Is it healthy** — Read and write queries, rows read and written, latency and size, in D1's own words
- **What is slow** — Each statement by its shape, sorted by rows read, slowest or most run, with D1's index recommendations
- **What it holds** — Each table's columns, keys and indexes, and its rows a page at a time
- **Time Travel** — How far back D1 keeps the database, Restore to a minute, and Undo of the newest restore
- **Who may do what** — Cloudflare D1 Viewer, Cloudflare D1 Reader and Cloudflare D1 Editor by environment, and every act in the Access Log

See [Cloudflare D1 Databases](/docs/operations/d1-operations) for the full reference.

### Cloudflare Workers KV

The Workers KV namespaces Planton deployed open from the component that deploys them, or from a Worker's binding, without a Cloudflare login:

- **Keys** — Keys by prefix, each with its expiry and whether it carries metadata, never a value in the list
- **A value** — Show Value or Download, each a recorded read; text and JSON drawn on the page
- **Change** — Add, edit and delete keys; a key a component declares changes only through that component
- **Metrics** — Reads, writes, deletes and lists over time, read latency, and the account's day against Workers Free's limits
- **Who may do what** — Cloudflare KV Viewer, Cloudflare KV Reader and Cloudflare KV Editor by environment, and every act in the Access Log

See [Cloudflare Workers KV Namespaces](/docs/operations/kv-operations) for the full reference.

### Cloudflare R2

The R2 buckets Planton deployed open from the component that deploys them, or from a Worker's binding, with nobody needing a Cloudflare login to work with their objects:

- **Objects** — Folders and objects as Cloudflare's Objects tab lists them, Service Hub's build folders named by their commit and run, with a preview of text, images and video
- **Files** — Download, upload and delete, a whole folder included (a folder downloads from the terminal), on links that go straight between your machine and R2
- **Metrics** — Storage; Class A and Class B operations, each split by operation; errors by what failed; and how much of Cloudflare's free monthly operations the account has used
- **Who can reach it** — Cloudflare's answer to whether the bucket is public, its custom domains and Public Development URL, and each setting beside Planton's record, with Reconcile to put back changes made outside Planton
- **Who may do what** — Cloudflare R2 Viewer, Cloudflare R2 Reader and Cloudflare R2 Editor by environment, and every act in the Access Log

See [Cloudflare R2 Buckets](/docs/operations/r2-operations) for the full reference.

### AWS, GCP, and Azure (Resource Browsing)

Cloud Ops extends beyond Kubernetes with resource listing operations across three major cloud providers:

| Provider | Operations |
|----------|-----------|
| **AWS** | Open the EC2 instances and Auto Scaling groups Planton deployed; browse, read, upload and delete objects in an S3 bucket Planton deployed |
| **GCP** | List Compute Engine instances; open the Cloud Storage buckets Planton deployed |
| **Azure** | List Virtual Machines; open the virtual machines and scale sets Planton deployed; browse, read, upload, delete and undelete blobs in a storage account Planton deployed, and see who can reach it |

An EC2 instance or Auto Scaling group, an Azure virtual machine or scale set, an S3 bucket, a Cloud Storage bucket and an Azure storage account Planton deployed open in developer mode: each person acts by their role in the environment of the component that deploys it. The Compute Engine and Azure VM listings support admin mode only.

See [Resource Browser](/docs/operations/resource-browser) for the full reference.

## How It Works

Every Cloud Ops operation follows the same path, regardless of provider or access mode:

1. **Request arrives** — The web console or CLI sends the operation request to the Cloud Ops service
2. **Context resolution** — Cloud Ops determines the access mode and resolves the provider connection and any provider-specific parameters (namespace, region, project)
3. **Authorization** — Cloud Ops verifies the caller may do this there: in a Kubernetes cluster, in the environment the namespace belongs to; elsewhere, on the provider connection. Every act in a cluster is written to the cluster access log before it goes on
4. **Tunnel routing** — Cloud Ops routes the request through the secure tunnel to the [Planton Runner](/docs/runner) bound to the resolved connection (on a self-hosted install, live operations go to the install's own runner)
5. **Runner execution** — The runner executes the operation against the cloud provider API using local credentials
6. **Response** — Results flow back through the tunnel to the caller

<!-- SCREENSHOT: Cloud Ops architecture diagram
  Page: /docs/operations
  Action: Show the request flow from CLI/Console through CloudOps to Runner
  Focus: Full architecture diagram
  Alt: Diagram showing the Cloud Ops request flow: CLI or Web Console sends request to Cloud Ops service, which resolves credentials and routes through the secure tunnel to a Planton Runner in customer infrastructure
-->

This architecture means:

- **The runner makes the cloud calls.** The runner handles all cloud API calls in its own network. With runner-delegated or keyless connections, Cloud Ops never sees or stores a credential; a connection with inline credentials is the exception, kept encrypted ([Security: Credential Isolation](/docs/security#credential-isolation)).
- **No firewall rules needed.** The runner establishes an outbound connection to the tunnel server. No inbound ports need to be opened in customer infrastructure.
- **Low latency.** The tunnel adds approximately 1-5ms per request. For streaming operations (logs, exec), the overhead is negligible.

## Related Documentation

- [Kubernetes Operations](/docs/operations/kubernetes-operations) — The cluster dashboard, logs, shells, changes, sharing a cluster and the access log
- [ECS Operations](/docs/operations/ecs-operations) — The ECS service page: tasks, logs, metrics, changes, shells, who may do what and the Access Log
- [Amazon RDS Databases](/docs/operations/rds-operations) — The RDS database page: health, what is slow, logs, events, backups, reboot, failover, snapshots and restores, who may do what and the Access Log
- [Cloud Run Operations](/docs/operations/cloud-run-operations) — Cloud Run services, jobs and worker pools: serving, logs, traffic, executions, who may do what and the access log
- [Compute Engine Operations](/docs/operations/compute-engine-operations) — Compute Engine VMs and managed instance groups: health, the serial port, a shell, power, a group's VMs, who may do what and the access log
- [EC2 Operations](/docs/operations/ec2-operations) — Amazon EC2 instances and Auto Scaling groups: health, the system log, a Session Manager shell, power, a group's capacity and activity, who may do what and the access log
- [Container Apps Operations](/docs/operations/container-apps-operations) — Azure container apps and jobs: serving, logs, console, traffic, Run Now, who may do what and the access log
- [Web Apps Operations](/docs/operations/web-apps-operations) — Azure App Service web apps: serving, instances, metrics, logs, console, restart, stop, start and wake, who may do what and the access log
- [Azure Virtual Machines](/docs/operations/azure-vm-operations) — Azure virtual machines and scale sets: health, boot diagnostics, a shell through Azure Bastion, power, a scale set's instances, who may do what and the access log
- [Azure Database for PostgreSQL](/docs/operations/azure-postgresql-operations) — The Azure PostgreSQL flexible servers Planton deployed: health, the activity log, Query Store, logs, backups and maintenance, restart, failover, stop, start, restore, who may do what and the access log
- [Azure Database for MySQL](/docs/operations/azure-mysql-operations) — The Azure MySQL flexible servers Planton deployed: health, the activity log, slow queries, the slow, audit and error logs, backups and maintenance, restart, failover, stop, start, restore, who may do what and the access log
- [Azure Cosmos DB Accounts](/docs/operations/azure-cosmos-db-operations) — The Cosmos DB accounts Planton deployed: health and throttling, reading and changing items safely, restore to a new account, who may do what and the Access Log
- [Amazon S3 Buckets](/docs/operations/s3-operations) — The S3 buckets Planton deployed: objects, files, who can reach a bucket, its size over time, who may do what and the access log
- [Amazon DynamoDB Tables](/docs/operations/dynamodb-operations) — The DynamoDB tables Planton deployed: health and throttling, reading and changing items safely, backups and restores, who may do what and the Access Log
- [Amazon SNS Topics](/docs/operations/sns-operations) — Subscriptions with whether each will get its messages, testing and publishing a message, delivery status logs, the access policy and its key, who may do what and the Access Log
- [Cloud Tasks Queues](/docs/operations/cloud-tasks-operations) — The Cloud Tasks queues Planton deployed: whether a queue is moving, why its tasks fail, where a task went, a task's data, running, deleting and purging tasks, who may do what and the Access Log
- [Amazon SQS Queues](/docs/operations/sqs-operations) — Whether a queue is backing up, its dead-letter queue, consumers and producers, inspecting and polling messages, sending, purging and redrives, who may do what and the Access Log
- [Firestore Databases](/docs/operations/firestore-operations) — The Firestore databases Planton deployed: health and usage, reading and changing documents safely, indexes, backups, restore and clone into a new component, who may do what and the Access Log
- [Cloudflare D1 Databases](/docs/operations/d1-operations) — Health, slow queries, tables and rows, and Time Travel restores of the D1 databases Planton deployed
- [Cloudflare Workers KV Namespaces](/docs/operations/kv-operations) — The Workers KV namespaces Planton deployed: keys by prefix, values, writes and deletes, metrics, who may do what and the access log
- [Cloudflare R2 Buckets](/docs/operations/r2-operations) — The R2 buckets Planton deployed: objects, files, who can reach a bucket, its metrics, who may do what and the access log
- [Amazon EventBridge](/docs/operations/eventbridge-operations) — Why an event didn't arrive, when a schedule runs next, pattern tests and test events for the EventBridge buses, rules and schedules Planton deployed
- [Amazon SES](/docs/operations/ses-operations) — An SES account's standing, whether each identity can send, why someone didn't get an email, the suppression list, test emails, who may do what and the access log
- [Resource Browser](/docs/operations/resource-browser) — Multi-cloud listing of provider resources in AWS, GCP, and Azure
- [Runner](/docs/runner) — The secure execution agent that Cloud Ops routes operations through
- [Connections](/docs/connections) — Credential and integration management, including default connection resolution
