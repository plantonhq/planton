---
title: "Platform Tour"
description: "A walkthrough of the Planton console — sidebar navigation, context selector, Infra Catalog, and what each section contains."
icon: tour
order: 20
tags:
  - Platform Tour
  - Console
  - Navigation
---

# Platform Tour

This page walks through the Planton web console section by section, explaining what each area does and how to navigate between them. Use it as a reference during your first week on the platform.

## Console Layout

The console has three main areas:

- **Header** — context selector (top-left), search (center), and **Catalog**, **Discord**, and **Docs** (top-right)
- **Sidebar** — primary navigation to all platform sections
- **Main content** — the active page, which changes based on your sidebar selection and context

<!-- SCREENSHOT: Console layout overview
  Page: /dashboard
  Action: Show the default console view after login with sidebar expanded
  Focus: Full page showing header, left sidebar, and main content area
  Alt: Planton console layout with header navigation, left sidebar menu, and main content dashboard
-->

## Context Selector

The context selector sits in the top-left of the header, next to the Planton logo. It shows your current position in the resource hierarchy:

```
Acme Corp / production
    ↑            ↑
Organization   Environment
```

Clicking the context selector opens a dropdown that lists your organization and its environments. Selecting a different environment changes what resources, services, and connections are visible throughout the console. Organization-level pages (Connections, Settings) remain the same regardless of environment selection.

<!-- SCREENSHOT: Context selector expanded
  Page: /dashboard (header area)
  Action: Click context selector to show expanded dropdown with org and environment tree
  Focus: The expanded context selector dropdown
  Alt: Context selector dropdown showing organization name with nested environment list
-->

The CLI equivalent is `planton context set`:

```bash
# Set your working organization (name the environment on each command with --env)
planton context set --org acme-corp

# View current context
planton context get
```

## Sidebar Sections

The sidebar contains seven sections. Here is what each one does.

### Home

The landing page after login. While your organization's setup is unfinished, Home leads with the setup section: **Copy Setup Prompt**, which hands the setup to your coding agent, and the next unfinished step. **Getting Started** lists every step and ticks each one as it is done, by you or by your agent. On Planton Desktop and a console at your organization's own address, Getting Started is the list alone. For active organizations, Home shows what changed in the organization, what is waiting on you, and recent deployments.

<!-- SCREENSHOT: Home
  Page: /dashboard
  Action: Show Home for an active organization
  Focus: The main content area with summary cards
  Alt: Planton dashboard showing resource summaries and recent deployment activity
-->

### Map

The Infrastructure Map: your organization's whole estate as one picture. Each cloud account with something deployed is a room, each environment a zone inside it, and every infra component and service sits where it runs. Filter by **Kind**, **Environment**, **Account**, or **Service**; the filters live in the address, so a narrowed map is a link. Click a component or a service to open its details beside the map.

### Environments

The organization's environments, in three views:

- **All Environments** — every environment, grouped by Promotion Path; an environment on several paths has one card listing every place it sits.
- **Promotion** — **Promotion Paths & Protection** sets the order each product line's work moves through your environments, in stages, and which environments are protected. An environment may sit on several paths, once on each, and every change is previewed, naming each stack and service it changes, before it is saved. Every service push and every Promote follows it.
- **Providers** — the **Provider Connections** matrix: which connection may be used, and which is the default, in each environment ([Environment Mappings](/docs/connections/environment-mappings)).

[Learn more about Environments](/docs/ci-cd/deployment-environments)

### Infrastructure

Every infra component the organization runs, and the infra stacks that deploy them. The section has three tabs:

- **Stacks** — Infra Chart deployments. Each Infra Stack groups related Infra Components deployed as a coordinated unit.
- **Components** — every Infra Component. Click one to see its configuration, its Infra Job history, and its outputs.
- **API Versions** — which catalog kind versions your organization writes, with an upgrade nudge when the platform serves a newer version.

<!-- SCREENSHOT: Infrastructure Components
  Page: /{org}/infra/components
  Action: Show the Components tab with at least 2-3 resources listed
  Focus: The resource list with status indicators
  Alt: Infrastructure section showing the Components tab with deployed infrastructure listed
-->

[Learn more about Infrastructure](/docs/infrastructure)

### Apps & Services

Every app and service the organization builds, each following the Promotion Paths its environments are on. **Register a Service** adds one. Click a service to open its page, with its **Overview**, **Deployments**, **Runs**, **Configuration**, **Activity**, and **Map** tabs.

<!-- SCREENSHOT: Apps & Services
  Page: /{org}/services
  Action: Show Apps & Services with at least one service listed
  Focus: The services list with Register a Service at the top right
  Alt: Apps & Services page listing the organization's services
-->

[Learn more about CI/CD](/docs/ci-cd)

### Connections

Where you manage credentials and integrations with external services. The Connections page lists your organization's connections in one searchable list. **New Connection** opens the catalog, grouped into Clouds & Clusters (AWS, Google Cloud, Azure, and others), Source Control (GitHub, GitLab), Builds & Registries (Tekton, container registries), and Managed Services. Each connection has its own page with **Overview**, **Environments**, and **Settings** tabs, and **Permissions** on cloud connections.

Runners live under **Settings**, in **Runners** and **Runner Tokens**, where you manage Runner deployments — the secure execution agents that run in your infrastructure. State backends are under **Settings** too, in **State Backends**.

<!-- SCREENSHOT: Connections page
  Page: /{org}/connections
  Action: Show the Connections page with several connections listed
  Focus: The connections list with its search field, category chips, and New Connection
  Alt: Connections page listing an organization's AWS, Google Cloud, GitHub, and other connections, with New Connection at the top right
-->

[Learn more about Connections](/docs/connections) | [Learn more about Runner](/docs/runner)

### Settings

Organization-wide configuration, in five groups:

- **General** — **General** (the organization's name and profile, who is in it, and how to refer to it), **Billing** on hosted Planton or **License** on a self-hosted install, **Custom Domain** on hosted Planton ([Custom Domain](/docs/teams-and-access/custom-domain)), and **Email** and **Branding** on a self-hosted install.
- **Identity & Access** — **Members**, **Teams**, **Roles**, **Service Accounts**, **Trusted Workflows**, **Directory**, and **Access History**.
- **Configuration** — **Variables** and **Secrets** ([Variables](/docs/variables), [Secrets](/docs/secrets)).
- **Infrastructure** — **Catalog**, **State Backends**, **Secret Backends**, and **Custom Modules**.
- **Runners** — **Runners** and **Runner Tokens** ([Runner](/docs/runner)).

<!-- SCREENSHOT: Settings page
  Page: /{org}/settings
  Action: Show the Settings page with General selected
  Focus: The settings navigation with its five groups
  Alt: Organization settings page showing the General, Identity & Access, Configuration, Infrastructure, and Runners groups
-->

[Learn more about Teams and Access](/docs/teams-and-access) | [Learn more about Billing](/docs/teams-and-access/billing)

## Header Actions

Beyond the context selector and search, the header offers **Catalog**, plus links to **Discord** and these **Docs**.

### Infra Catalog

Click **Catalog** in the header (right side) to open the **Infrastructure Catalog**, every kind of infrastructure you can deploy. It has two tabs:

- **Catalog Kinds** — individual Infra Component templates (e.g., AWS VPC, GCP GKE Cluster, Azure AKS). Filter by cloud provider and search by name. Click a kind to open its page, then **Deploy** to start the deployment wizard.
- **Charts** — pre-composed templates of catalog objects installed together as a coordinated unit (e.g., an AWS ECS environment with VPC, cluster, load balancer, and DNS).

<!-- SCREENSHOT: Infra Catalog
  Page: /infra/catalog
  Action: Show the kind catalog with provider filter
  Focus: The kind grid and the provider chips
  Alt: Infrastructure Catalog showing infrastructure kinds filterable by cloud provider
-->

## Navigation Patterns

### Context-Driven Content

The console adapts based on your current context:

- **No organization** — dashboard prompts you to create one
- **Organization selected, no environment** — organization-level pages (Connections, Settings) are accessible; environment-scoped pages prompt you to create or select an environment
- **Organization and environment selected** — all pages show content scoped to that environment

### Finding Resources

There are three ways to find what you need:

1. **Sidebar navigation** — click the section name to see all resources of that type
2. **Infra Catalog** — browse or search the catalog when you want to deploy something new
3. **Context selector** — switch environments to see resources in a different deployment stage

## Related Documentation

- [Getting Started](/docs/platform/getting-started) — step-by-step guide from signup to first deployment
- [Resource Hierarchy](/docs/platform/resource-hierarchy) — how organizations, environments, and resources are structured
- [Core Concepts](/docs/platform/core-concepts) — reference for key platform terminology
