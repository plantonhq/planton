---
title: "Providers"
description: "Turn a whole provider off for your organization: nobody starts anything new on it, and what already runs there keeps working"
icon: settings
order: 40
tags:
  - Providers
  - Catalog
  - Governance
  - Teams
---

# Providers

**Settings › Providers** turns whole providers on or off for your organization. It lists every provider in Planton's catalog: the clouds, such as AWS, Google Cloud, Azure, Cloudflare and DigitalOcean, along with Kubernetes and services such as Auth0, OpenFGA, Vault and Stripe. Turning a provider off stops anyone in the organization from starting anything new on it. Everything that already runs there keeps working.

## Why It Matters

Most organizations build on a few providers, not on every one Planton supports. Leaving the rest on means anyone can connect a new account or deploy a new resource somewhere your team does not run, secure or pay for. Turning a provider off closes that door for the whole organization at once, without editing a list of kinds.

It never strands what you already run. You can turn off a cloud you are moving away from while its last services still run there. Those services keep deploying, the people on call keep their access, and nothing new lands on that cloud.

## Turn a Provider Off or On

Open **Settings › Providers** in the console and turn the provider off or on. The change applies to the whole organization.

<!-- SCREENSHOT: Settings › Providers
  Page: /{org}/settings/providers
  Action: Show the providers list with one provider turned off
  Focus: The list of providers and which are on or off
  Alt: Organization settings showing the Providers page, a list of catalog providers with one of them turned off
-->

An **Infrastructure Admin** or the **Organization Owner** can change it.

## What Off Means

```mermaid
flowchart LR
  Off["Provider turned off"]
  New["Starting something new"]
  Running["What already runs"]

  Off -- refuses --> New
  Off -- leaves working --> Running
```

| Refused on an off provider | Still works on an off provider |
|---|---|
| New connections | Editing and verifying existing connections |
| New infra components of its kinds | Updating, redeploying and tearing down what exists |
| New presets and custom modules for its kinds | Live views of what it runs |
| The catalog offering its kinds | Granting its roles |

When someone tries to start something new on an off provider, Planton refuses and says why: the provider is turned off in Settings › Providers, and an Infrastructure Admin or the Organization Owner can turn it back on.

### Roles on an Off Provider

Role pickers fold an off provider's roles into a closed **Turned Off** group, so the roles your team uses every day stay in front. Search still finds them, and they can still be granted. The person on call for a service that still runs on that provider can get the access they need.

## Providers and the Catalog Policy

Two settings govern what your organization can start. They work at different levels:

| Setting | What it decides |
|---|---|
| **Settings › Providers** | Which providers are on at all |
| **Settings › Catalog** | Which kinds of the providers that are on members may create: allow only these kinds, or block these kinds |

Turn a provider off in Providers. Use the catalog policy to narrow what is available inside the providers you keep on.

## With a Coding Agent

An agent using the [Planton skill](/docs/coding-agents) checks what your organization has turned off before it designs anything. Over MCP, `get_catalog_availability` answers `disabled_providers`, the providers turned off in Settings › Providers, beside the kinds the catalog policy rules out. The agent still designs the architecture your need calls for. Before it deploys, it tells you which parts your organization has turned off, and who can turn them back on.

## Related Documentation

- [Teams and Access](/docs/teams-and-access) — Members, teams and roles
- [Authentication and Authorization](/docs/security/authentication-and-authorization) — How roles and permissions work
- [Cloud Providers](/docs/connections/cloud-providers) — Connecting your cloud accounts
- [Coding Agents](/docs/coding-agents) — The Planton skill and MCP tools
