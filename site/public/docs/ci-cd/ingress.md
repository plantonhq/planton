---
title: "Ingress"
description: "How a service gets a public address: the environment's serving domain and the service's hostname."
icon: settings
order: 60
tags:
  - Ingress
  - DNS
  - Networking
  - Service Hub
---

# Ingress

Ingress determines the address a deployed service answers at. Two settings make it: the environment declares a serving domain, and the service carries one hostname label. In an environment that declares a serving domain, the service serves at `{hostname}.{domain}`. Planton fills that hostname into the resource that carries traffic beside your workload, lists the address on every deployment record, and probes it during rollout verification. It never writes DNS records itself and never creates resources you did not declare.

## Ingress Settings

| Setting | Where it lives | Purpose |
|---------|----------------|---------|
| Serving domain | The environment (`spec.servingDomain.domain`) | The domain hostnames are computed under, used as the suffix exactly as written. Staging declares `staging.acmecorp.com` and production declares `acmecorp.com`; Planton never inserts the environment's name. |
| Hostname | The service (`deploy.hostname`) | One lowercase DNS label, such as `api`, for every environment. Empty means the service's slug. |

An environment with no serving domain gets no composed hostname: its deployments carry only the addresses their own resources report (see [How the URL Is Found](/docs/ci-cd/deployment-stage#how-the-url-is-found)). This is right for internal services that only talk to other services, background workers, and cron jobs.

## Serving Domains

A serving domain is declared on each environment, not kept as a separate resource. It is either a literal domain name, with its DNS managed anywhere (outside Planton included), or a reference to a DNS zone managed through Planton, in which case the suffix is whatever the referenced zone says. A reference that does not resolve is refused at apply, naming the missing resource.

A hostname is unique within an environment: two services that resolve to the same hostname in a shared environment are refused at apply, naming both.

### In the Web Console

In the web console, a service's ingress lives on its **Configuration** tab, in **Deploy Settings**:

- **Serving Hostname** — the one label the service serves at in every environment; edit it from the row's menu. In an environment that declares a serving domain, the service serves at `{hostname}.{domain}`.
- **Routes** — on a Cloudflare Worker service, in place of Serving Hostname: each environment's address, as the Worker's config routes it.

<!-- SCREENSHOT: Service ingress configuration
  Page: /{org}/service/{slug}?view=configuration
  Action: Show the Deploy Settings section with the Serving Hostname row
  Focus: The Serving Hostname row and its value
  Alt: Service Configuration tab showing Deploy Settings with the serving hostname the service answers at in every environment
-->

## How Ingress Relates to Deployment Targets

The composed hostname goes into the resource that carries traffic, which you declare beside the workload:

- **Kubernetes**: an Ingress or HTTPRoute with an empty host.
- **GCP Cloud Run**: a Cloud Run domain mapping.
- **AWS (load balancer)**: an ALB listener rule.
- **Cloudflare Workers**: the Worker serves where its Wrangler config routes it, so the service page shows **Routes** instead of a serving hostname.

A workload alone, such as a Deployment, an ECS service, or a Cloud Function without a URL, is never an address. When an environment has none, the deployment says so and names the kinds that would give it one.

Two things to know when the hostname is yours rather than composed. A route or ingress you author with its own hostname is an address the platform discovers after it applies (see [How the URL Is Found](/docs/ci-cd/deployment-stage#how-the-url-is-found)) — so it appears on the service page and in `planton service urls` and is probed like any other. And `deploy.hostname` is one label for every environment on purpose: environments differ by the serving DOMAIN they declare, so `api` under `dev.example.com` and `api` under `example.com` are the dev and production addresses of one service, while two environments sharing a domain would collide and are refused at save.

## Related Documentation

- [What is a Service?](/docs/ci-cd/what-is-a-service) — Service configuration overview
- [Deployment Targets](/docs/ci-cd/deployment-targets) — Where services run
- [Pipelines](/docs/ci-cd/pipelines) — The pipeline execution model
