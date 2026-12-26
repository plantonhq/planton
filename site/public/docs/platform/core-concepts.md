---
title: "Core Concepts"
description: "Key concepts that power the Planton platform — Infra Components, Infra Charts, Infra Jobs, Services, and Pipelines."
icon: concepts
order: 50
tags:
  - Core Concepts
  - Platform
  - Architecture
---

# Core Concepts

This page introduces the key concepts used across the Planton platform. Understanding these terms makes the rest of the documentation easier to navigate.

## Infrastructure Concepts

### Infra Components

An Infra Component is a deployed infrastructure instance — a VPC, a database, a Kubernetes cluster: one deployed instance of any catalog kind Planton manages. Infra Components are the fundamental unit of infrastructure in the platform.

Each Infra Component:

- Belongs to an environment (dev, staging, prod)
- Has a specific catalog kind (e.g., AWS VPC, GCP GKE Cluster)
- Is deployed and managed through Infra Jobs
- Tracks its own lifecycle, configuration, and deployment history

<!-- SCREENSHOT: Infra Component detail view
  Page: /{org}/infra/component/{env}/{kind}/{slug}
  Action: Show a deployed Infra Component with its status and configuration
  Focus: The resource detail panel showing status, kind, and environment
  Alt: Infra Component detail view showing a deployed AWS VPC with status and configuration
-->

### Catalog Kinds

A catalog kind is a type the Infra Catalog offers — a typed schema with its IaC modules, defining how to provision one kind of Infra Component. The Infra Catalog is the starting point for deploying infrastructure.

When you deploy a catalog kind, it creates an Infra Component instance with your specific configuration.

Examples of catalog kinds:

- AWS VPC (networking)
- AWS RDS (managed database)
- GCP GKE Cluster (Kubernetes)
- AWS S3 Bucket (storage)

<!-- SCREENSHOT: Infra Catalog
  Page: /infra-hub/catalog-kinds
  Action: Show the catalog with multiple kinds and provider filters
  Focus: The kind grid
  Alt: Infra Catalog showing infrastructure templates filterable by cloud provider
-->

### Infra Charts

An Infra Chart is a composed collection of catalog kinds that work together. Instead of deploying resources individually, an Infra Chart deploys an entire set of related resources in the correct dependency order.

Example: An AWS ECS Environment Infra Chart might include a VPC, ECS Cluster, ALB, Route53 Zone, Security Groups, IAM Roles, and ECR Repositories — all deployed as a coordinated unit.

Key characteristics:

- Deploy multiple resources in correct dependency order
- Handle inter-resource dependencies automatically
- Template-based with customizable values
- Show deployment progress as a DAG (directed acyclic graph)

[Learn more about Infra Charts](/docs/infrastructure/infra-charts)

### Infra Stacks

An Infra Stack is an Infra Chart declared into one environment with your values. If an Infra Chart is the template, an Infra Stack is the deployed instance.

The lifecycle:

1. Choose an Infra Chart (template) and an environment
2. Set the values that environment needs
3. Review the plan: what applying creates, updates or destroys, resource by resource
4. Apply it: the stack records a numbered revision, and its Infra Components deploy in dependency order
5. Progress is tracked in real time via DAG visualization; every later change is another plan and another revision

[Learn more about Infra Stacks](/docs/infrastructure/infra-stacks)

### Infra Jobs

An Infra Job is the atomic execution unit that provisions infrastructure using Pulumi, Terraform, or OpenTofu. Every infrastructure change — deploying an Infra Component, updating an Infra Stack, or running a refresh — triggers one or more Infra Jobs.

Each Infra Job follows this sequence:

```
Init → Refresh → Plan → Apply
```

Key characteristics:

- Created automatically when you deploy or update infrastructure
- Run multiple operations in sequence (init, refresh, plan, apply)
- Stream logs in real-time
- Handle credentials securely via the Runner
- Manage IaC state files automatically

[Learn more about Infra Jobs](/docs/infrastructure/infra-jobs)

## Application Concepts

### Services

A Service is the configuration bridge between a Git repository and a deployment target. It defines what to build, how to build it, and where to deploy it.

Each Service is connected to a Git repository (GitHub or GitLab) and includes:

- **Build configuration**: Buildpacks (auto-detect) or Dockerfile
- **Trigger paths**: Which file changes trigger rebuilds
- **Project root**: For monorepo support
- **Pipeline provider**: Platform-managed or self-managed (custom Tekton)

Example:

```yaml
Name: user-api
Repository: github.com/acme/services
Project Root: /services/user-api
Build: Buildpacks (auto-detect Node.js)
Deploy To: EKS cluster in production
```

[Learn more about Services](/docs/ci-cd/what-is-a-service)

### Pipelines

A Pipeline is the automated CI/CD workflow that builds and deploys a Service. Pipelines are powered by Tekton and are triggered by Git commits.

Pipeline stages:

1. **Trigger**: Git webhook received
2. **Clone**: Fetch the source code
3. **Build**: Create a container image (Buildpacks or Dockerfile)
4. **Push**: Store the image in a container registry
5. **Deploy**: Update the running service

[Learn more about Pipelines](/docs/ci-cd/pipelines)

## Platform Concepts

### Connections

A Connection is a secure integration with an external service — cloud provider credentials, Git provider OAuth tokens, container registry access, or Kubernetes cluster credentials.

Types of Connections:

- **Cloud Providers**: AWS, GCP, Azure credentials
- **Git Providers**: GitHub, GitLab access
- **Container Registries**: Docker Hub, ECR, GCR, ACR
- **State Backends**: S3, GCS for Pulumi/Terraform/OpenTofu state
- **Kubernetes Clusters**: External cluster access

Connections are created at the organization level and authorized for specific environments. The platform automatically resolves the correct credentials for each deployment.

[Learn more about Connections](/docs/connections)

### Teams

Teams are groups of users with shared permissions. Create teams at the organization level, add members, and grant permissions to environments and resources.

[Learn more about Teams and Access](/docs/teams-and-access)

### Context

Context is the organization you are working in, and nothing else. It determines which organization's resources, credentials and actions you see. An environment is never remembered for you: each page that lists things in environments has its own Environment filter, kept in the page's address, a form names the environment it creates in, and a CLI command takes `--env`. So a link or a command means the same thing for everyone who opens it.

```
Acme Corp
    ↑
Organization
```

<!-- SCREENSHOT: Organization switcher in console header
  Page: /dashboard (header area)
  Action: Show the organization switcher with the current organization
  Focus: The organization switcher in the top-left of the header
  Alt: Console header showing the organization switcher with the current organization
-->

### Flow Control

Flow control is written on the resource it governs, as annotations or a typed field, and decides how cautiously its Infra Jobs run:

- Record a resource without ever deploying it (unmanaged)
- Make a job wait for approval before it begins
- Pause between preview and apply

A protected environment adds its own review on top: a direct change pauses for an approver, and an Infra Stack's change becomes a request an approver decides on the exact plan.

[Learn more about Flow Control](/docs/infrastructure/flow-control)

## How Concepts Connect

```mermaid
graph TD
    A[Organization] --> B[Environments]
    B --> C[Connections]

    D[Catalog Kinds] --> E[Infra Components]
    F[Infra Charts] --> G[Infra Stacks]
    G --> E
    E --> H[Infra Jobs]

    I[Git Repository] --> J[Service]
    J --> K[Pipeline]
    K --> L[Deployment]

    C --> H
    C --> K
```

### Infrastructure Side

- **Catalog Kinds** are templates; deploying one creates an **Infra Component**
- **Infra Charts** create **Infra Stacks** that orchestrate multiple **Infra Components**
- **Infra Components** are provisioned by **Infra Jobs**
- **Infra Jobs** use **Connections** for cloud provider credentials

### Application Side

- **Services** are linked to Git repositories
- **Pipelines** build and deploy **Services**
- **Services** deploy to infrastructure provisioned through **Infra Components**
- **Pipelines** use **Connections** for Git and registry access

### Platform Side

- **Organizations** contain **Environments**
- **Environments** contain deployed **Infra Components** and **Services**
- **Teams** group users for permissions
- **Context** determines your current scope

## Concept Reference

| Concept | What It Is |
|---------|------------|
| Infra Component | A deployed infrastructure instance (VPC, database, cluster) |
| Catalog Kind | A type the Infra Catalog offers, the template for provisioning it (AWS VPC, GCP GKE Cluster) |
| Infra Chart | A template of catalog objects installed together as an Infra Stack |
| Infra Stack | A deployed instance of an Infra Chart with specific configuration |
| Infra Job | The atomic IaC execution unit (Pulumi/Terraform/OpenTofu) |
| Service | Configuration bridge between a Git repo and a deployment target |
| Pipeline | Automated CI/CD workflow triggered by Git commits |
| Connection | Secure integration with an external service (cloud, Git, registry) |
| Context | Your current position in the Organization/Environment hierarchy |

## Related Documentation

- [Connections](/docs/connections) — Credential and integration management
- [Infrastructure](/docs/infrastructure) — Infrastructure provisioning and management
- [CI/CD](/docs/ci-cd) — Application deployment and CI/CD
- [Teams and Access](/docs/teams-and-access) — Collaboration and permissions
