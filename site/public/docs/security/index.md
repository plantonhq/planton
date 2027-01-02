---
title: "Security"
description: "How Planton protects credentials, encrypts data, authorizes access, and tracks every change across your organization"
icon: shield
order: 70
tags:
  - Security
  - Encryption
  - Authorization
  - Credentials
  - Audit
---

# Security

Planton deploys every push to GitHub into your own cloud, and shows the cost and permissions of every infrastructure change before it runs. To do that, it touches some of the most sensitive parts of your infrastructure: cloud credentials, deployment secrets, production access controls, and runtime operations. The security model is designed around one premise — you should not have to trust Planton with more than you want to give it.

This page is an overview of how security works across the platform. Each section links to the detailed documentation where the full implementation is described.

## Credential Isolation

The defining security property of Planton is that your cloud credentials do not need to leave your infrastructure.

When Planton needs to interact with your cloud provider — creating a VPC, deploying a container, querying a database — it sends the instruction through a secure tunnel to a [Runner](/docs/runner) deployed in your environment. The Runner executes the operation using credentials it holds locally. With runner-delegated or keyless authentication, Planton's control plane never receives, stores or transmits your cloud credentials.

This is not encryption at rest (though that exists too). It is architectural isolation, and how far it goes depends on the connection (below). With runner-delegated authentication, the credentials stay in your infrastructure, with your runner. With keyless authentication, no lasting credential exists: the runner doing the work trades a short-lived token for short-lived credentials each time, and nothing is stored. Either way, Planton's control plane stores no cloud credential for those connections. A connection with inline credentials is the exception: you gave Planton those credentials, and it keeps them encrypted.

The authentication method of each connection sets its security posture:

- **Inline credentials** — You provide credentials to Planton (encrypted at rest). Simplest to set up, suitable for development environments.
- **Runner-delegated authentication** — The Runner uses its own cloud identity (IRSA, Workload Identity, Managed Identity). No credential material is stored anywhere. The strongest isolation.
- **Keyless (OIDC)** — Your AWS account, Google Cloud project, or Azure subscription trusts Planton's identity issuer. For each operation, Planton signs a short-lived token for one connection, and your cloud exchanges it for short-lived credentials. No credential is stored in Planton, and no Planton cloud account is part of the trust. See [What Your Cloud Trusts](/docs/security/what-your-cloud-trusts).

For full details, see [Runner Security Model](/docs/runner/security-model), [Connections: Cloud Providers](/docs/connections/cloud-providers), and [Keyless Cloud Connections](/docs/connections/keyless-cloud-connections).

## Encryption

### Data at Rest

Secrets stored through Planton's [Secrets Manager](/docs/secrets) can live in the secret backend you choose — your AWS Secrets Manager, GCP Secret Manager, Azure Key Vault, HashiCorp Vault, or OpenBAO — as native values protected by that store's own encryption, IAM, and audit. Planton's own database holds metadata, never values, so a full copy of it yields no secrets.

Because the values are native citizens of your store, your encryption controls apply directly: customer-managed keys are your provider's own setting (for example CMEK on GCP Secret Manager or a KMS key on AWS Secrets Manager), not a platform layer between you and your data.

The one deliberate exception is a single-machine local instance's built-in store, where the instance's own database is the storage medium: those values are envelope-encrypted with an AES-256 key held in the machine's OS keychain, outside the database.

For full details, see [Where Secrets Live](/docs/secrets/where-secrets-live) and [Secret Backends](/docs/secrets/backends).

### Data in Transit

All communication between the Runner and Planton's control plane is protected by mutual TLS (mTLS). Both sides present certificates and verify each other's identity. The Runner's certificate is bound to its organization, meaning the control plane cryptographically validates that a Runner belongs to the organization it claims before accepting any connection.

All web console and API traffic uses standard TLS encryption.

## Authentication

Planton supports three authentication methods for users and automation:

**Interactive login** — Users authenticate through an OAuth identity provider using the PKCE flow (no client secrets). The web console handles this automatically. The CLI initiates a browser-based login:

```bash
planton auth login
```

**API keys** — For CI/CD pipelines, scripts, and automation that cannot use a browser. API keys are scoped to the user who created them and carry that user's permissions. Keys are stored as hashes — Planton never persists the plaintext key after creation. Keys support expiration dates and track last-used timestamps.

```bash
planton api-key new --name "ci-pipeline"
```

**Service accounts** — For machine-to-machine authentication. Service accounts are dedicated machine identities with their own API keys, purpose-built for [Runners](/docs/runner) and other automated systems. When a runner enrolls with a runner token, Planton auto-provisions a service account and mints an API key — the runner uses it to authenticate with the control plane and resolve secrets at runtime.

```bash
planton sa create --org acme --name deploy-runner
```

For full details on roles and permissions, see [Authentication and Authorization](/docs/security/authentication-and-authorization).

## Authorization

Planton uses [OpenFGA](https://openfga.dev/) — an open-source, fine-grained authorization engine — for all access control decisions. This is not a simple role list. It is a relationship-based authorization model where permissions flow through the resource hierarchy.

The key properties:

- **Hierarchical inheritance** — Grant someone a role on the organization, Developer for example, and it holds in every environment and everything in them; grant it on one environment, and it holds only there. A protected environment is the exception: organization-wide grants stop at it for changes, deploys, deletes and shells, unless the role is granted there. Organization Owners are stopped the same way.
- **Resource-scoped roles** — Roles are specific to resource types. An "admin" on an organization is different from an "admin" on a service. The built-in roles in an organization are the broad ones (Organization Owner, Access Admin, Infrastructure Admin, Developer, Release Approver, Billing Manager and Auditor) and narrow ones for one kind of work each: Kubernetes Cluster Viewer and Kubernetes Cluster Operator, GCP Cloud Run Observer and GCP Cloud Run Operator, GCP Compute Engine Observer and GCP Compute Engine Operator, GCP Cloud SQL Observer and GCP Cloud SQL Operator, AWS ECS Viewer and AWS ECS Operator, AWS EC2 Viewer and AWS EC2 Operator, AWS RDS Viewer and AWS RDS Operator, Azure Container Apps Viewer and Azure Container Apps Responder, Azure Web App Viewer and Azure Web App Operator, Azure VM Viewer and Azure VM Operator, Azure PostgreSQL Viewer and Azure PostgreSQL Operator, Azure MySQL Viewer and Azure MySQL Operator, Cloudflare Workers Viewer, and a Viewer, a Reader and an Editor for each of S3, Cloud Storage, Blob Storage, R2, D1, Workers KV, DynamoDB, EventBridge and SNS (AWS S3 Viewer, AWS S3 Reader, AWS S3 Editor and so on). `planton role` lists them, each with the job it serves.
- **Team-based access** — Permissions granted to a team flow to all team members, including nested teams. Add someone to the Platform Engineering team, and they inherit every permission that team holds.
- **Environment authorization for credentials** — Connections must be explicitly authorized for each environment before they can be used there. A production AWS credential cannot be accidentally used in development.

For the full authorization model, see [Authentication and Authorization](/docs/security/authentication-and-authorization).

### Planton's Staff

On hosted Planton, a Planton engineer enters your organization only by asking for one of its roles, for a limited time, with a reason. What that role would let them do decides who must agree:

| What the role lets them do | Who must agree |
|---|---|
| **Look**: your organization's records and settings (services, stacks, Infra Components, runs, environments) and its access history. Auditor is such a role. | Nobody; it starts at once |
| **Read what your organization keeps in Planton**: the value of a secret in Planton's [Secrets](/docs/secrets), including one kept in your own vault, which Planton reads through your secret backend; the inline credentials of a connection that holds some (a kubeconfig, a cloud key); or what a state or secret backend holds. Runner-delegated and keyless connections hold no credential to read. | A second Planton engineer |
| **Change anything** | A second Planton engineer |

**Who is told.** The people who manage access in your organization (Organization Owners and Access Admins) get an email when an engineer asks for access that needs approval, and whenever an engineer enters. The email always arrives; a push notification comes too unless they turned it off. To object, write to the address in the email (on hosted Planton, Planton's support team); the email's link opens a message whose subject quotes the request. An objection is advisory: it doesn't refuse the request by itself, but before approving, the second engineer is asked to check the support queue for an objection quoting the request. Approval can come at any moment. If the request is approved, a second email says the engineer entered; nothing is sent when a request is refused or lapses.

**How it ends.** Staff access ends on its own when its window closes, or sooner when the engineer ends it. It isn't listed among your organization's grants (the console's access screens and `planton access` leave it out), and it can't be changed or removed from your side. To ask for it to end now, write to the address in the entry email. With Access Transparency, Planton Staff Access in your Access History shows each visit as it stands, open or ended.

**Where it is recorded.** Your organization's **Access History** (Organization Settings) records who was granted what, but a staff visit's grant is not part of it. With Access Transparency, part of Planton's Enterprise plans, its Access History also keeps every staff request and entry under Planton Staff Access. Without it, the emails are your record of a staff visit: one when an engineer asks for access that needs approval, and one whenever an engineer enters, including a look-only visit. A change an engineer makes during an approved window is recorded in that resource's version history under their name, like anyone's. Approving a deploy counts as changing something, so it needs a second engineer too. Anything they change or create, a role grant included, stays after the window ends until someone in your organization undoes it.

**What staff never reach through Planton.** Whatever role they ask for, Planton's staff can't open, through Planton, what runs inside your Kubernetes clusters (its live tables, logs, shells and the values of its Kubernetes Secrets) or the live views of your Cloud Run services, Cloudflare Workers, ECS services and RDS databases, and can't read your Cluster Access Log. Planton enforces that limit, and it holds only inside Planton. An engineer approved to read a connection's inline credentials, such as a kubeconfig, holds something that reaches the cluster directly, outside Planton and its Cluster Access Log; that is why reading credentials needs a second engineer. An approved change made in Planton itself, such as a deploy, runs through your stacks and pipelines like anyone's.

## Audit Trails

Every resource change in Planton is captured as an immutable version record. The audit system records:

- **Full state snapshots** — The complete YAML representation of the resource before and after the change
- **Unified diffs** — Git-style diffs showing exactly what changed
- **Who and when** — The identity account that made the change and the timestamp
- **Event type** — Whether the resource was created, updated, deleted, or restored
- **Deployment linkage** — For infrastructure changes, the version links to the Infra Job that executed the deployment, including whether it succeeded or failed

Version records are append-only and immutable. They form a linked chain — you can walk backward through any resource's complete history.

The web console provides a versions list, full version detail view, and side-by-side diff visualization. Access to audit data is authorization-gated — you can only view versions for resources you have permission to see.

Work inside a Kubernetes cluster has a record of its own, apart from the version history and the Access History. Every look, log read, change, delete and shell done in a cluster through Planton, and every one Planton refused, is a line in the [Cluster Access Log](/docs/operations/kubernetes-operations#who-did-what-the-cluster-access-log), written before the act reaches the cluster. A shell's line keeps what its terminal showed (including what you typed that the terminal echoed back, but not a password typed at a prompt that hides it), and Organization Owners can replay it.

For full details, see [Audit Trails](/docs/security/audit-trails).

## Network Security

The Runner's network model eliminates the need for inbound firewall rules, VPN tunnels, or network peering:

- **Outbound-only connectivity** — The Runner initiates all connections. It connects outbound to Planton's control plane over HTTPS (port 443). No inbound ports need to be opened.
- **No VPN required** — The secure tunnel is established over standard HTTPS, which passes through corporate firewalls and proxies without special configuration.
- **mTLS authentication** — Both the Runner and the control plane verify each other's identity with every connection. Man-in-the-middle attacks require compromising the CA private key.
- **Organization-scoped identity** — Each Runner's cryptographic identity is bound to its organization. A Runner registered to Organization A cannot receive requests intended for Organization B.

## Platform Security Summary

| Layer | Mechanism | Details |
|-------|-----------|---------|
| **Credentials** | Architectural isolation via Runner | [Runner Security Model](/docs/runner/security-model) |
| **Keyless cloud trust** | Your cloud pins Planton's issuer, the audience, and one connection's subject; no stored credential | [What Your Cloud Trusts](/docs/security/what-your-cloud-trusts) |
| **Secrets** | Provider-native storage, in your own vault if you choose; read-audited; never stored in the platform's database | [Where Secrets Live](/docs/secrets/where-secrets-live) |
| **Authentication** | OAuth + PKCE (interactive), API keys (automation), service accounts (machines) | [Authentication and Authorization](/docs/security/authentication-and-authorization) |
| **Authorization** | OpenFGA relationship-based access control | [Authentication and Authorization](/docs/security/authentication-and-authorization) |
| **Audit** | Immutable version records with diffs; every act done in a cluster through Planton in the Cluster Access Log | [Audit Trails](/docs/security/audit-trails) |
| **Staff access** | Time-limited, with a reason; reading stored values or changing anything needs a second Planton engineer; your Owners and Access Admins are emailed | [Planton's Staff](#plantons-staff) |
| **Network** | Outbound-only mTLS tunnel | [Runner](/docs/runner) |
| **Credential scoping** | Environment authorization + defaults | [Connections](/docs/connections) |
| **Team management** | Hierarchical teams with inherited permissions | [Teams and Access](/docs/teams-and-access) |

## Related Documentation

- [Authentication and Authorization](/docs/security/authentication-and-authorization) — How users authenticate and how permissions are evaluated
- [What Your Cloud Trusts](/docs/security/what-your-cloud-trusts) — The exact values a keyless cloud connection pins, and how to revoke it
- [Audit Trails](/docs/security/audit-trails) — Immutable change tracking and version history
- [Runner Security Model](/docs/runner/security-model) — Credential isolation, mTLS, and authentication modes
- [Secrets](/docs/secrets) — Provider-native storage, live version history, and secret backends
- [Connections](/docs/connections) — Credential management and environment authorization
- [Teams and Access](/docs/teams-and-access) — Membership, teams, and role-based access
