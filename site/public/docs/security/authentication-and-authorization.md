---
title: "Authentication and Authorization"
description: "How users and machines authenticate with Planton and how the permission system controls access to every resource through role-based, hierarchical authorization"
icon: lock
order: 20
tags:
  - Authentication
  - Authorization
  - OpenFGA
  - Roles
  - Permissions
  - API Keys
  - Service Accounts
---

# Authentication and Authorization

Access control in Planton answers two questions: **who are you** (authentication) and **what can you do** (authorization). Authentication verifies identity through an OAuth provider, API key, or service account credentials. Authorization evaluates permissions using a relationship-based model that automatically inherits access through the resource hierarchy.

## Authentication

### Interactive Login

Users authenticate through an OAuth identity provider. The web console handles this automatically when you visit the platform. The CLI signs in through the console in your browser: it opens the console's sign-in page, and the CLI receives a sign-in of its own. If the browser is already signed in as the account you asked for, no password is typed. No client secrets are stored locally.

```bash
# Sign in (opens the browser); name the account to skip the picker
planton auth login you@example.com

# Check your current identity and whether the sign-in renews automatically
planton auth whoami
```

A login is checked before it reports success.
- **If the platform does not accept the new sign-in,** the login fails, exits non-zero, and leaves your saved sign-ins as they were.
- **A sign-in renews itself** while its renewal is good.
- **When it can no longer be renewed,** every command that needs a sign-in says whose sign-in expired, on which instance and why, and gives the exact `planton auth login <email>` to run.
- **When the sign-in service cannot be reached,** the CLI says the sign-in could not be checked, not that it expired.

You can hold several accounts per instance, and several instances:

```bash
# List every saved account, each with its own status
planton auth list

# Switch the active account on the current instance (checked, and renewed if needed)
planton auth switch other@example.com

# Switch to a different instance
planton auth use <instance>
```

### Signing In at a Custom Domain

An organization on the Team plan can serve its console at its own address, such as `planton.acme.com` (see [Custom Domain](/docs/teams-and-access/custom-domain)). Signing in there is a hand-off: the address sends you to planton.ai, you sign in as usual, and planton.ai hands you back into a session confined to that organization. The session reaches only that organization, so a page on a customer's address never holds a sign-in that works anywhere else. Inviting people and creating credentials, such as API keys, open at planton.ai, where your sign-in is the full one.

### API Keys

For automation, CI/CD pipelines, and scripts that cannot use a browser-based login, Planton supports API keys.

API keys carry the permissions of the user who created them. If Alice holds Developer in the production environment and creates an API key, that key can do what Developer lets Alice do there. If Alice's permissions change, the key's effective permissions change with them.

```bash
# Create a new API key
planton api-key new --name "ci-pipeline"

# List existing API keys
planton api-key list
```

Key properties:

- **Hashed storage** — Planton stores a cryptographic hash of the key, never the plaintext. The key is displayed once at creation and cannot be retrieved afterward.
- **Fingerprint** — Each key has a short fingerprint (last 6 characters) for identification in the web console and CLI output.
- **Expiration** — Keys can be set to expire on a specific date or configured to never expire.
- **Last-used tracking** — Planton records when each key was last used, so you can identify unused keys for rotation or cleanup.

<!-- SCREENSHOT: API Keys page
  Page: /user/api-keys
  Action: Show the API keys list with at least 2 keys
  Focus: The table showing key names, fingerprints, last used dates, and expiration status
  Alt: API Keys page showing a list of keys with fingerprints, last used timestamps, and expiration dates
-->

### Service Accounts

Service accounts are machine identities for automation workloads that need to authenticate with the Planton platform. Where API keys are tied to a human user's permissions, service accounts are standalone identities with their own permission grants — purpose-built for [Runners](/docs/runner), CI/CD pipelines, and other automated systems.

Each service account is scoped to an organization and backed by a dedicated machine identity account. It uses the same API key infrastructure as user keys, so the authentication pipeline is identical: the platform sees an API key, resolves the owning identity, and evaluates permissions. The difference is that the identity belongs to a machine, not a person.

#### How Service Accounts Work

When you create a service account, Planton:

1. Creates the service account resource in the IAM domain
2. Auto-provisions a backing machine identity account
3. Grants nothing: a new service account holds no access. Every role it holds is granted to it explicitly, the same way as a person's (in the console, or `planton grant` with `--to` set to the service account's id), so each one is visible, revocable and explainable

Deleting a service account cascades completely: all API keys are revoked, all permission grants are removed, and the backing identity account is deleted.

```mermaid
flowchart LR
  Create["Create Service Account"]
  Identity["Machine Identity Account"]
  Grant["Roles granted explicitly"]
  Key["API Key"]
  Auth["Authenticate to Platform"]

  Create -- auto-provisions --> Identity
  Grant -. given to .-> Identity
  Identity -- owns --> Key
  Key -- authenticates --> Auth
```

#### Key Management

Service account keys work like user API keys — they are displayed once at creation and stored only as a cryptographic hash. You can create multiple keys for a single service account (for key rotation without downtime) and revoke individual keys when they are no longer needed.

#### When Runners Use Service Accounts

When a [Runner](/docs/runner) enrolls — started with a runner token, it registers itself on arrival — Planton auto-provisions a service account for that runner and mints an API key delivered in the runner's identity document. The runner uses this key to authenticate with the control plane at startup and to resolve secrets and variables at runtime. You do not need to create the service account manually — enrollment handles everything.

For details on how this fits into the runner's security model, see [Runner Security Model](/docs/runner/security-model).

#### Using the Web Console

Navigate to **Organization Settings > Service Accounts** to manage service accounts. The page shows all service accounts in the organization with their name, description, and creation date.

To create a service account, click **Create Service Account** and provide a name and optional description. After creation, navigate to the service account's detail page to manage its API keys.

The key creation dialog uses a two-phase flow: confirm creation, then copy the key from the one-time reveal. You must acknowledge that you have saved the key before the dialog closes — the key cannot be retrieved afterward.

<!-- SCREENSHOT: Service Accounts page
  Page: /{org}/settings/service-accounts
  Action: Show the service accounts list with at least one entry
  Focus: The table showing service account names, descriptions, and creation dates
  Alt: Service Accounts settings page showing a list of service accounts in the organization
-->

#### Using the CLI

```bash
# List service accounts in an organization
planton sa list --org acme

# Create a service account
planton sa create --org acme --name deploy-runner --description "Production runner identity"

# View service account details
planton sa get sa_01abc123

# Create an API key for a service account
planton sa key create sa_01abc123

# List API keys belonging to a service account
planton sa key list sa_01abc123

# Revoke a specific API key
planton sa key revoke sa_01abc123 --key-id ak_01xyz789

# Delete a service account (cascades: revokes all keys, removes permissions)
planton sa delete sa_01abc123
```

#### Authenticating with an API Key

Both user API keys and service account API keys can be used to authenticate the CLI without a browser. This is useful for CI/CD environments, scripts, and any context where interactive OAuth login is not possible:

```bash
# Authenticate with an API key (user or service account)
planton auth login --api-key pak_abc123...

# Verify the authenticated identity
planton auth who
```

When authenticated with a service account key, `planton auth who` displays the service account name and organization instead of a user email. `planton auth list` shows these sessions as "API Key (SA)" to distinguish them from user API key sessions.

## Authorization

### The Model

Planton uses [OpenFGA](https://openfga.dev/) for all access control decisions. OpenFGA is an open-source fine-grained authorization engine based on Google's Zanzibar paper. Rather than maintaining simple access control lists, it evaluates permissions through **relationships** between users, teams, and resources.

This means Planton does not store a flat list of "Alice can access Resource X." Instead, it stores relationships — "Alice holds Developer in Organization Acme" and "Organization Acme owns Environment Production" — and computes that Alice can access resources in Production because admin access flows through the ownership chain.

### Why This Matters

The practical benefit is that you manage access at the right level of granularity and it propagates automatically:

- Grant someone Developer on the **organization** → it holds in every environment and every resource within them (a protected environment excepted for changes, deploys, deletes and shells)
- Grant someone Kubernetes Cluster Viewer on an **environment** → they see what runs in that environment's namespaces of every cluster and read its logs, and no other environment's
- Grant a **team** Developer on an environment → every member of that team (including members of nested sub-teams) holds Developer there

You do not need to manually assign permissions to each individual resource. The authorization engine computes effective permissions by traversing the relationship graph.

### Resource Hierarchy

Permissions flow through a three-level hierarchy:

```mermaid
graph TD
    Org[Organization] --> Env1[Environment: dev]
    Org --> Env2[Environment: staging]
    Org --> Env3[Environment: production]
    Env1 --> CR1[Infra Components]
    Env1 --> S1[Services]
    Env2 --> CR2[Infra Components]
    Env2 --> S2[Services]
    Env3 --> CR3[Infra Components]
    Env3 --> S3[Services]
```

Each level inherits permissions from its parent. A role granted on the organization holds in every environment; a role granted on one environment holds only there:

| If you hold a role on... | It applies to... |
|--------------------------|------------------|
| The organization | Every environment, and everything in them |
| One environment | That environment's Infra Components and services, and the namespaces, in any cluster, that belong to it |

A **protected environment** is the exception: an organization-wide grant stops at it for changes, deploys, deletes and shells; those need the role granted in that environment. Organization Owners are no exception. A deploy into it also waits for approval.

### Roles

Each built-in role is named for a job, and says it in one sentence. The organization's roles:

| Role | What it does |
|------|--------------|
| **Organization Owner** | Everything, including billing and deleting the organization |
| **Infrastructure Admin** | Shapes the platform: environments, connections, state backends, runners, organization settings |
| **Developer** | Builds and ships: registers, runs and configures services and creates infra stacks in the environments it is granted. In clusters it looks, reads logs, changes workloads and opens shells, but never deletes. In every other runtime Planton opens live, it does everything that runtime's widest role does (GCP Cloud Run Operator, AWS ECS Operator, AWS S3 Editor and the like), and in Firestore it also restores a backup or clones a minute into a new database, which no Firestore role does. Granted on the organization, it looks and reads in every environment, and changes, deploys and opens shells in every one that isn't protected |
| **Release Approver** | Approves deployments and promotions into protected environments; cannot deploy what it approves |
| **Access Admin** | Manages people: invites, teams, role bindings and service accounts, and who holds what in the organization and its environments |
| **Billing Manager** | The money side only: plan, payment methods, invoices, usage and cost; no infrastructure access |
| **Auditor** | Reads every record and setting, the organization's access history and the Cluster Access Log; never a secret's value, a connection's credentials, a container's logs or a shell |
| **Kubernetes Cluster Viewer** | Sees what runs in the clusters and reads its logs; changes nothing, opens no shell, never sees a Secret's value |
| **Kubernetes Cluster Operator** | Runs what is in the clusters: sees it, reads its logs, changes and deletes it, and opens a shell in it |
| **GCP Cloud Run Observer** | Sees the Cloud Run services, jobs and worker pools Planton deployed: a service's revisions and where its traffic goes, a job's executions and tasks, a worker pool's instances, and their metrics and logs; changes nothing |
| **GCP Cloud Run Operator** | Everything GCP Cloud Run Observer does, and executes a job now, as declared or with a task count and a task timeout of its own; a protected environment asks why first. A job's image, tasks and schedule change through its component |
| **GCP Compute Engine Observer** | Looks at the Compute Engine VMs Planton deployed: their status, machine type, disks and network interfaces, the firewall rules that reach them and their metrics, and reads what they printed (a serial port and the screenshot); changes nothing, opens no shell |
| **GCP Compute Engine Operator** | Runs the Compute Engine VMs Planton deployed: sees them, reads what they printed, starts, stops, suspends, resumes and resets them, and opens a shell on them through Identity-Aware Proxy. A VM's machine type, image, disks and metadata change through its component |
| **GCP Cloud SQL Observer** | Looks at the Cloud SQL instances Planton deployed: their state, high availability, machine, how to connect, databases and users by name, replicas, metrics, Query insights and who started each operation, and reads their logs; changes nothing |
| **GCP Cloud SQL Operator** | Runs the Cloud SQL instances Planton deployed: sees them, reads their logs, restarts an instance, fails a highly available one over to its standby and creates an on-demand backup. An instance's machine, storage, version, backups and windows change through its component |
| **GCP Cloud Storage Viewer** | Looks at the Cloud Storage buckets Planton deployed: their settings, folders and objects, each object's size, storage class, generation and custom metadata names, their noncurrent and soft-deleted versions and their size over time; never what an object holds, and changes nothing |
| **GCP Cloud Storage Reader** | Everything GCP Cloud Storage Viewer sees, and reads what an object holds: previews it, downloads it and reads its custom metadata's values; uploads, deletes and restores nothing |
| **GCP Cloud Storage Editor** | Everything GCP Cloud Storage Reader does, and uploads objects, deletes them and restores soft-deleted ones; a grant on the whole organization stops at a protected environment. A bucket's own settings change only through its component |
| **Cloudflare Workers Viewer** | Sees the Cloudflare Workers Planton deployed: their versions, deployments, settings and metrics, and reads their logs; changes nothing |
| **Cloudflare D1 Viewer** | Sees the Cloudflare D1 databases Planton deployed: their health, their statements by shape with every value hidden, their schema and how far back Time Travel reaches; reads no data and restores nothing |
| **Cloudflare D1 Reader** | Everything Cloudflare D1 Viewer sees, and reads the data: statements with their values, and a table's rows |
| **Cloudflare D1 Editor** | Everything Cloudflare D1 Reader does, and restores a database to an earlier minute with Time Travel, or undoes the newest restore; a grant on the whole organization stops at a protected environment |
| **Cloudflare KV Viewer** | Sees the Cloudflare Workers KV namespaces Planton deployed: their settings, their keys by prefix, each key's expiry and whether it has metadata, and their metrics; never a value or what a key's metadata says, and changes nothing |
| **Cloudflare KV Reader** | Everything Cloudflare KV Viewer sees, and reads what the keys hold: shows or downloads a key's value and its metadata; writes and deletes nothing |
| **Cloudflare KV Editor** | Everything Cloudflare KV Reader does, and writes and deletes keys; a key a component declares still changes only through that component, and a grant made on the whole organization doesn't write or delete in a protected environment (only a grant made on that environment does) |
| **Cloudflare R2 Viewer** | Sees the Cloudflare R2 buckets Planton deployed: their location, jurisdiction and public access, who can reach them, their folders and objects, each object's size, type, storage class and custom metadata names, and their settings and metrics; never what an object holds, and changes nothing |
| **Cloudflare R2 Reader** | Everything Cloudflare R2 Viewer sees, and reads what the objects hold: previews and downloads them; uploads and deletes nothing |
| **Cloudflare R2 Editor** | Everything Cloudflare R2 Reader does, and uploads objects, makes folders and deletes objects, for good since R2 keeps no versions; a bucket's own settings still change only through its component, and a grant made on the whole organization doesn't upload or delete in a protected environment (only a grant made on that environment does) |
| **AWS ECS Viewer** | Looks at the ECS services Planton deployed (tasks, deployments, events and metrics) and reads their logs; changes nothing, opens no shell |
| **AWS ECS Operator** | Runs the ECS services Planton deployed: sees them, reads their logs, starts a new deployment, stops a task and opens a shell in a running container. A service's image, size and task count change through the service |
| **AWS EC2 Viewer** | Looks at the EC2 instances and Auto Scaling groups Planton deployed (state, status checks, what AWS scheduled, alarms, details and metrics, and a group's capacity, instances and activity) and reads what an instance printed, its system log and screenshot; changes nothing, opens no shell |
| **AWS EC2 Operator** | Runs the EC2 instances Planton deployed: everything AWS EC2 Viewer does, and stops, starts and reboots an instance and opens a shell on it through Session Manager; a grant on the whole organization doesn't do these in a protected environment. An instance's type, AMI and subnet, and a group's capacity, change through their component |
| **AWS RDS Viewer** | Looks at the RDS databases Planton deployed: their status, their instances and the role each holds, their events, their metrics and what their load is spent on, and reads a statement with its values and their logs; changes nothing |
| **AWS RDS Operator** | Everything AWS RDS Viewer does, and reboots a database, fails a cluster over and takes a snapshot; a protected environment asks why first. What a database declares (its class, storage, engine version, backups and windows) changes through its component |
| **AWS S3 Viewer** | Looks at the S3 buckets Planton deployed: their folders and objects, and each object's size, storage class, metadata and tag names and versions; never what an object holds, and changes nothing |
| **AWS S3 Reader** | Everything AWS S3 Viewer sees, and reads what an object holds: previews it and downloads it; uploads and deletes nothing |
| **AWS S3 Editor** | Everything AWS S3 Reader does, and uploads objects, makes folders and deletes objects or versions; a grant on the whole organization stops at a protected environment. A bucket's own settings change only through its component |
| **AWS DynamoDB Viewer** | Looks at the Amazon DynamoDB tables Planton deployed: whether each is healthy and why, its settings and capacity as AWS holds them, its indexes, charts, backups, replicas, streams and resource policy; never an item, and changes nothing |
| **AWS DynamoDB Reader** | Everything AWS DynamoDB Viewer sees, and reads the items: queries, scans, opens an item and counts items now, each page its own line in the Access Log; changes nothing and takes no backup |
| **AWS DynamoDB Editor** | Everything AWS DynamoDB Reader does, and creates, edits and deletes items, each only if the item is still as it was read, and takes an on-demand backup; a grant on the whole organization stops at a protected environment. A table's own settings change only through its component |
| **AWS EventBridge Viewer** | Sees the EventBridge buses, rules and schedules Planton deployed: each rule's pattern, state and targets and whether each target accepts its events, a schedule's next runs and whether its role can deliver, their metrics and the bus log's lines, and tests a sample event against a pattern without sending it; never sees what a target is sent, and changes nothing |
| **AWS EventBridge Reader** | Everything AWS EventBridge Viewer sees, and reads what a target or schedule is sent and a log line's payload, each a recorded read |
| **AWS EventBridge Editor** | Everything AWS EventBridge Reader does, and sends a test event to a bus, which reaches the targets its rules match; asked why in a protected environment, and never a coding agent's act |
| **Azure Container Apps Viewer** | Looks at the Azure container apps and Container Apps jobs Planton deployed: whether each app serves, its revisions and traffic, replicas, job executions, Azure's events, metrics and logs; changes nothing |
| **Azure Container Apps Responder** | Everything Azure Container Apps Viewer does, and restarts, activates or deactivates a revision, runs a job now or stops an execution, and opens a console; a protected environment asks why first |
| **AWS SNS Viewer** | Looks at the Amazon SNS topics Planton deployed: each subscription and whether it will get its messages, filter policies, counts, delivery status logs, the access policy and its key, settings beside Planton's record; a subscriber's address only masked, and never a message |
| **AWS SNS Reader** | Everything AWS SNS Viewer does, and reads a subscriber's whole address or what an HTTP/S endpoint answered SNS, each read its own line in the Access Log |
| **AWS SNS Editor** | Everything AWS SNS Reader does, and publishes a message or asks SNS to send a pending subscription's confirmation again; a protected environment asks why first. Subscriptions and the topic's settings change through their components |
| **GCP Cloud Tasks Observer** | Looks at the Cloud Tasks queues Planton deployed: whether each is moving, Cloud Tasks' estimates, where its tasks go and who signs them, each task's last response and attempts, the queue's log, metrics, and settings beside Planton's record; never a task's body, a header's value or a query value, and changes nothing |
| **GCP Cloud Tasks Reader** | Everything GCP Cloud Tasks Observer sees, and reads a task's body, header values and query values, each read its own line in the Access Log; a credential only as its length and fingerprint |
| **GCP Cloud Tasks Editor** | Everything GCP Cloud Tasks Reader does, and runs tasks now, deletes tasks and purges a queue; a grant on the whole organization stops at a protected environment, and the act asks why there. A queue's state, rate and retry change only through its component |
| **AWS SQS Viewer** | Looks at the Amazon SQS queues Planton deployed: whether each is backing up, its counts and oldest message, its dead-letter queue, the functions and pipes that read it and the components that send to it, its metrics, its settings beside Planton's record, its policy and its redrive history; never a message, and changes nothing |
| **AWS SQS Reader** | Everything AWS SQS Viewer does, and inspects the messages of a queue nothing consumes, such as a dead-letter queue, every message made visible again before the answer, each look its own line in the Access Log |
| **AWS SQS Editor** | Everything AWS SQS Reader does, and polls messages and holds them for a minute, then returns or deletes them, sends a message, purges a queue, and starts or cancels a redrive to a queue Planton deployed where it may change that queue too; a protected environment asks why first, and never a coding agent's act. A queue's settings and policy change through its component |
| **GCP Pub/Sub Observer** | Looks at the Pub/Sub topics and subscriptions Planton deployed: each subscription's verdict, backlog and dead-letter setup, a push endpoint's refusals, metrics, settings beside Planton's record, and the snapshots a replay can go back to; never a message |
| **GCP Pub/Sub Reader** | Everything GCP Pub/Sub Observer does, and inspects the messages of a dead-letter topic's reader, giving every one back before it answers, each look its own line in the Access Log |
| **GCP Pub/Sub Editor** | Everything GCP Pub/Sub Reader does, and pulls, holds, gives back and acknowledges messages, publishes to a topic, purges or replays a subscription, and takes or deletes its snapshots; a protected environment asks why first. Settings change through the components |
| **GCP Firestore Viewer** | Looks at the Firestore databases Planton deployed: whether each is healthy and why, its settings as Firestore has them, its usage with today's cost, its indexes, backup schedules and backups; never a document, and changes nothing |
| **GCP Firestore Reader** | Everything GCP Firestore Viewer sees, and reads the documents: browses collections, opens documents, runs queries and counts documents, each page its own line in the Access Log; creates, edits and deletes nothing |
| **GCP Firestore Editor** | Everything GCP Firestore Reader does, and creates, edits and deletes documents one at a time, each only if the document is still the version read; a grant on the whole organization stops at a protected environment. Restoring and cloning take a Developer seat or the Organization Owner, and a database's own settings and indexes change only through its components |
| **Azure Web App Viewer** | Looks at the Azure App Service web apps Planton deployed: whether each serves and why, its last container start in App Service's own steps, its health check, instances and App Service plan, its settings as declared, its activity log, metrics and logs; never a setting's value, and changes nothing |
| **Azure Web App Operator** | Everything Azure Web App Viewer does, and restarts, stops, starts or wakes a web app, and opens a console in its container; a protected environment asks why first. Its image, settings and plan change through its service or component |
| **Azure VM Viewer** | Looks at the Azure virtual machines and scale sets Planton deployed: power state, VM agent, Resource Health, size, network interfaces and the security rules that reach them, disks, extensions and metrics, and a scale set's instances with their health, repairs and upgrades; reads their boot diagnostics (the serial log and the screenshot); changes nothing and opens no shell |
| **Azure VM Operator** | Everything Azure VM Viewer does, and starts, restarts and stops (deallocates) a VM or a scale set's instance, and opens a shell on it through Azure Bastion; a grant on the whole organization doesn't act in a protected environment. A VM's size and a scale set's instance count change through the component |
| **Azure PostgreSQL Viewer** | Looks at the Azure PostgreSQL flexible servers Planton deployed: their state, high availability, size, storage, connections, replicas, metrics, what caused each activity log entry and what is slow, and reads a statement with its values and the servers' logs; changes nothing |
| **Azure PostgreSQL Operator** | Everything Azure PostgreSQL Viewer does, and restarts a server, fails it over to its standby, stops and starts it, takes an on-demand backup, and reschedules or applies now the maintenance Azure planned; a grant made on the whole organization doesn't act in a protected environment (only a grant made on that environment does), and the act asks why there. What a server declares changes through its component |
| **Azure MySQL Viewer** | Looks at the Azure MySQL flexible servers Planton deployed: their state, high availability, size, storage, connections, replicas, metrics, what caused each activity log entry and what is slow, and reads a statement with its values and the servers' logs; changes nothing |
| **Azure MySQL Operator** | Everything Azure MySQL Viewer does, and restarts a server, fails it over to its standby, stops and starts it, takes an on-demand backup, and reschedules the maintenance Azure planned; a grant made on the whole organization doesn't act in a protected environment (only a grant made on that environment does), and the act asks why there. What a server declares changes through its component |
| **Azure Blob Storage Viewer** | Looks at the Azure storage accounts Planton deployed: their Essentials, their containers, each container's blobs by folder with their size, access tier, type and lease, and one blob's properties, versions and snapshots with its metadata's names; never what a blob holds, and changes nothing |
| **Azure Blob Storage Reader** | Everything Azure Blob Storage Viewer sees, and reads what a blob holds: previews it and downloads it; uploads, deletes and brings back nothing |
| **Azure Blob Storage Editor** | Everything Azure Blob Storage Reader does, and uploads blobs, deletes them, undeletes them and makes a previous version current; a grant on the whole organization stops at a protected environment. An account's own settings change only through its component |
| **Azure Cosmos DB Viewer** | Looks at the Azure Cosmos DB accounts Planton deployed: each account's health and Essentials, its regions and consistency, its SQL databases and containers with their partition keys, throughput and indexing, who can reach its items, Azure Monitor's Insights and how far back a restore reaches; never an item, and changes nothing |
| **Azure Cosmos DB Reader** | Everything Azure Cosmos DB Viewer sees, and reads a container's items: queries Planton builds and items opened whole, each page its own line in the Access Log; changes nothing |
| **Azure Cosmos DB Editor** | Everything Azure Cosmos DB Reader does, and creates, replaces and deletes items one at a time, each replace and delete only if the item is still as it was read; a grant on the whole organization stops at a protected environment, and the act asks why there. What an account declares (regions, throughput, indexing, data roles) changes only through its components |
| **Azure Service Bus Viewer** | Looks at the Azure Service Bus namespaces Planton deployed: where messages wait and dead-letter, each queue's, topic's and subscription's counts, settings and rules, and Azure Monitor's charts; never a message, and changes nothing |
| **Azure Service Bus Reader** | Everything Azure Service Bus Viewer sees, and peeks at a queue's or subscription's messages and dead letters without taking them, each peek its own line in the Access Log; changes nothing |
| **Azure Service Bus Editor** | Everything Azure Service Bus Reader does, and sends a test message, resubmits dead letters (each removed only once its copy is accepted) and purges a subqueue; a grant on the whole organization stops at a protected environment, and each act asks why there. What a namespace declares (its entities and their settings) changes only through its components |

Grant a role on the organization or on one environment. Organization Owner and Billing Manager act on the organization itself (its billing, its deletion), so grant them on the organization. `planton role` lists them with what each does, and `planton role get developer` shows one role's rules.

### Teams

Teams allow you to manage permissions for groups of people instead of individuals. A team has members, and any permission granted to the team flows to all members.

Teams support nesting — a team can include other teams as members. For example:

- **Platform Engineering** team includes the **Infrastructure** team and the **SRE** team
- A permission granted to Platform Engineering automatically applies to all members of Infrastructure and SRE
- When someone joins the Infrastructure team, they inherit permissions from both Infrastructure and Platform Engineering

This models real organizational structures without requiring you to duplicate permission grants across multiple teams.

### Resource Sharing

Some resources — particularly credentials and secrets — use a **sharing** model in addition to the standard role hierarchy. A credential created at the organization level can be **shared** with specific environments, which controls where that credential can be used.

This is distinct from the roles above. Sharing controls whether a resource can be referenced during deployments, while roles control who can view or modify the resource itself. See [Connections: Environment Mappings](/docs/connections/environment-mappings) for how this applies to credentials.

### Context Switching

When a user belongs to multiple organizations, Planton tracks their active context — which organization they are currently operating in. List operations are context-aware: you only see resources in your active organization.

This prevents data leakage between organizations. A user with access to both Organization A and Organization B sees only Organization A's resources when their active context is set to A, regardless of their permissions in B.

## Managing Access

### Web Console

The web console provides a visual interface for managing access:

- **Organization Settings > Members** — Invite new members, assign initial roles, manage membership
- **Organization Settings > Teams** — Create teams, add members (individuals or other teams), view team permissions
- **Organization Settings > Service Accounts** — Create and manage machine identities with API key lifecycle
- **Resource Detail > IAM** — View and manage permissions on individual resources

<!-- SCREENSHOT: Grant permission dialog
  Page: /{org}/settings/members
  Action: Show the grant permission dialog with role selection
  Focus: The permission grant modal showing principal search and role dropdown
  Alt: Grant permission dialog showing a user search field and role selection dropdown with available roles
-->

### CLI

Access is managed with plain sentences:

```bash
# Grant a role on the whole organization (every environment)
planton grant developer --to priya@acme.com

# Grant a role on one environment, to a team
planton grant release-approver --to team/backend --env prod

# Temporary access carries a reason
planton grant auditor --to priya@acme.com --until 30d --reason "Q3 audit"

# Take a role back
planton revoke developer --from priya@acme.com

# Who has access here, or everything one person or team holds
planton access
planton access --env prod
planton access --for priya@acme.com

# Can I do this, and why (or why not)?
planton can-i deploy service billing-api --env prod
planton explain-access deploy service billing-api --env prod

# The roles you can grant
planton role
```

## CLI Reference

| Command | Description |
|---------|-------------|
| `planton auth login` | Authenticate via browser-based OAuth |
| `planton auth login --api-key <key>` | Authenticate with an API key (user or service account) |
| `planton auth who` | Show current authenticated identity |
| `planton auth list` | List authentication sessions |
| `planton auth use` | Switch authentication context |
| `planton grant <role> --to <principal>` | Grant a role on the organization, or on one environment with `--env` |
| `planton access` | See who has access here, or what one principal holds (`--for`) |
| `planton revoke <role> --from <principal>` | Take a role back |
| `planton role` | List the roles you can grant |
| `planton role get <role>` | One role's rules |
| `planton can-i <verb> <kind> [name]` | Whether you may do something, with `--env` for one environment |
| `planton explain-access <verb> <kind> [name]` | Why you may or may not, with `--for` to ask about someone else |
| `planton api-key new` | Create a new API key |
| `planton api-key list` | List existing API keys |
| `planton invite <email>` | Invite a member to the organization |
| `planton sa list` | List service accounts in an organization |
| `planton sa create` | Create a new service account |
| `planton sa get` | View service account details |
| `planton sa delete` | Delete a service account (cascading) |
| `planton sa key list` | List API keys for a service account |
| `planton sa key create` | Create a new API key for a service account |
| `planton sa key revoke` | Revoke a specific service account API key |

## Related Documentation

- [Security Overview](/docs/security) — Platform security model and architecture
- [Audit Trails](/docs/security/audit-trails) — Immutable change tracking
- [Teams and Access](/docs/teams-and-access) — Member management, team structure, and billing
- [Custom Domain](/docs/teams-and-access/custom-domain) — Your organization's console at its own address
- [Connections](/docs/connections) — Credential management and environment authorization
- [Runner Security Model](/docs/runner/security-model) — Credential isolation and mTLS
