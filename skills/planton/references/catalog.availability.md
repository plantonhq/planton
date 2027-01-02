# Catalog Availability — the Organization's Providers and Governed Catalog

Platform teams govern what their organization's members may start, in two
places:

- **Settings › Providers** (`/{org}/settings/providers`) turns whole
  providers on or off. It lists every catalog provider, including Auth0,
  OpenFGA, Vault and Stripe.
- **Settings › Catalog** (the catalog policy) curates kinds within the
  providers that are on: allow only these kinds, or block these kinds.

An Infrastructure Admin or the Organization Owner changes either. The
control plane refuses what they rule out at every door (direct creates,
chart deploys, service deploys), and the same server-side answer that
enforces the refusals is what the availability instruments below report, so
what you learn here can never disagree with what a deploy attempt would hit.

## What "off" means for a provider

Nobody starts anything new on it; what already runs keeps working.

| Refused on an off provider | Still works on an off provider |
|---|---|
| New connections | Editing and verifying existing connections |
| New infra components of its kinds | Updates, redeploys and tear-downs of what exists |
| New presets and custom modules for its kinds | Live views of what it runs |
| The catalog offering its kinds | Granting its roles |

Its roles fold into a closed "Turned Off" group in every role picker. Search
still finds them and they can be granted, so the people on call for what
still runs there can get access.

**The law: check availability, design complete, disclose before deploy.**
Three duties, in that order, whenever you work in an organization's context:

1. **Check** the organization's availability during silent grounding
   (Phase 0) — a lookup, never a question.
2. **Design the complete architecture regardless.** Availability never
   truncates or distorts a design: the right architecture for the user's
   need is the same whether or not their organization has turned on every
   piece of it yet. A design silently missing its best kind because a
   provider is off or the policy blocks a kind today is a worse lie than a
   refused deploy.
3. **Disclose before any deploy.** Before the deploy offer or act, tell the
   user which parts of the design are unavailable and why: the provider is
   turned off in Settings › Providers, or the catalog policy does not allow
   the kind in Settings › Catalog. The rest can deploy now, and an
   Infrastructure Admin or the Organization Owner can turn the provider
   back on or allow the kind. Never frame it as a product limitation or an
   upsell: the organization chose this.

## The instruments, per arm

- **Platform-tools arm**: `get_catalog_availability` (takes the org from
  your standing context) returns `disabled_providers` (the providers turned
  off in Settings › Providers) and the kinds the catalog policy rules out;
  empty sets mean the full catalog. The discovery tools
  (`search_catalog_kinds`, `get_catalog_kind`) and the kind
  catalog resource deliberately keep serving the FULL release catalog —
  they answer "what exists", this tool answers "what is available here".
- **CLI arm**: the browse commands are offline-first and serve the full
  embedded catalog by default; `planton catalog search --server` subtracts
  what the current organization rules out (with a note counting the hidden
  kinds), and `planton catalog get <kind> --server` adds an Availability
  line to the entry. Use `--server` when the question is "what can THIS org
  create", and the default when the question is "what exists".

Availability is a fact you READ AT ANSWER TIME, never recall: operators
change providers and the policy whenever they need to, so what you learned
last conversation is stale by construction — the same law that governs
schema and cost facts.

## The disclosure shape

Short, at the deploy moment, in the user's language:

> Two parts of this design can't deploy here yet: the DigitalOcean droplet,
> because DigitalOcean is turned off in your organization's Settings ›
> Providers, and the OpenFGA store, which your catalog policy doesn't allow.
> Everything else can deploy now. An Infrastructure Admin or the
> Organization Owner can turn DigitalOcean back on under Settings ›
> Providers and allow the OpenFGA store under Settings › Catalog.

When nothing the design uses is ruled out, say nothing — a disclosure with
nothing to disclose is noise.

## What availability never touches

**Turning a provider off or blocking a kind never strands existing
infrastructure.** Updates, redeploys, destroys, and deletes of resources
that already exist are never blocked — only NEW creations are refused. Two
consequences for your behavior:

- A working copy of a deployed Infra Stack plans and applies normally even
  when its provider is now off or its kinds are now blocked — never warn
  about availability on a working copy's plan (`infra.deployed-stacks.md`).
- References to existing resources on an off provider or of a blocked kind
  keep resolving; wiring a new resource TO one is a read the platform
  permits.

## Degradation and refusals

- **Instrument unreachable** (an older instance, no read access on the org,
  no backend): treat the catalog as unrestricted and move on without
  commentary — the control plane enforces regardless of what you could not
  learn, and its refusal is honest and names the way out.
- **A create is refused because its provider is off**: the refusal names
  Settings › Providers and that an Infrastructure Admin or the Organization
  Owner can turn it back on. Relay it faithfully, say that what already runs
  on that provider is untouched, and offer to deploy the rest.
- **A deploy is refused naming the catalog policy**: that is the
  advertisement you skipped arriving late, not an error to work around.
  Relay it faithfully — the kind the policy rules out, that existing
  resources are untouched, and that an Infrastructure Admin can allow it
  under Settings › Catalog — and offer to deploy the rest.
- **Chart listings are already curated**: the platform's chart search
  subtracts charts composing anything the organization rules out
  server-side, so a chart you can list is a chart the org can deploy.
