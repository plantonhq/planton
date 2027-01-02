---
title: "Managing Secrets"
description: "Create, scope, reference, reveal, and audit sensitive values — with environment-level governance and a read trail that answers who read what, when"
icon: key
order: 20
tags:
  - Secrets
  - Configuration
  - Audit
---

# Managing Secrets

A secret in Planton is a named container for sensitive data — API keys, database passwords, service account tokens, private certificates. Secrets are scoped to an organization or a single environment, versioned through a [live provider-backed timeline](/docs/secrets/versions), stored [provider-native in your own backend](/docs/secrets/where-secrets-live), and read-audited.

## Scoping: Organization vs Environment

**Organization secrets** are available across all environments. Use these for values that do not change between environments — a third-party API key, a shared monitoring token.

**Environment secrets** belong to a single environment — the production database password, the staging service account. Environment scoping is real governance, not a naming convention: a teammate granted access to only the staging environment can manage staging's secrets and only staging's, and marking production as protected protects production's secrets exactly as it protects production's infrastructure.

## Creating a Secret

### Using the Web Console

Settings → Secrets → **Create Secret** walks a short wizard:

1. **Scope** — organization-wide, or pick the environment.
2. **Destination** — which [backend](/docs/secrets/backends) stores the value (the organization default is preselected).
3. **Data** — a single text value, key-value pairs, or a file (see [File secrets](#file-secrets)). Creating the container without a value is legitimate — seed the value later or out-of-band.
4. **Review** — shows the logical path the secret will live under before anything is created.

The success screen shows the secret's **real remote name** with a copy button, a deep link to your provider's console, and the full [integration snippet catalog](/docs/secrets/integrations).

### Using the CLI

```bash
# Create or update a text secret's value
planton secret set stripe-api-key 'sk_live_...'

# A value that contains '=' (base64, a JWT, a PEM block) is taken verbatim with --string
planton secret set jwt-signing-key --string 'eyJhbGciOi...=='

# Key-value secrets take KEY=VALUE pairs
planton secret set cloudflare r2.access-key-id=... r2.secret-access-key=...

# A key-value secret whose one key is named value, password, token or secret says so
planton secret set webhook --key-value token=abc123

# A file (an Android keystore, a .p12) is stored byte for byte with --file
planton secret set upload-keystore --file upload.jks

# Environment-scoped secrets take the environment flag
planton secret set db-password 'the-value' --env production

# List, inspect, read
planton secret list                          # every secret in the organization, with scope and backend
planton secret list --env production         # what production can read: its own and the organization's
planton secret describe db-password          # includes the remote identity
planton secret get db-password -o yaml       # the record; never the value
planton secret get db-password --reveal -o plain
```

A secret's format (a single value, or key-value pairs) is fixed when it is created, so `secret set` never guesses it for a new secret. One pair whose key reads like a single value's name (`secret set db-password password=...`) is refused and the CLI names both commands: `--string '<value>'` for a single value, or `--key-value password=<value>` for a key-value secret with that one key. `--string` and `--key-value` together are refused. The confirmation reads **Secret Created** for a new secret and **Secret Updated** for a new version of an existing one.

### File Secrets

Some credentials are files, not text: an Android upload keystore, a `.p12` certificate, a licence file. A file secret keeps the file's bytes exactly, up to 64 KiB. Choose **File** in the console's Data step and pick the file, or use `planton secret set <slug> --file <path>`. A secret's format is fixed when it is created, so `--file` on an existing text or key-value secret is refused.

Each backend keeps the bytes the way it keeps bytes, so your own tools read your file back:

| Backend | How the file is kept |
|---|---|
| Google Secret Manager | the raw bytes (`gcloud secrets versions access latest --secret=<name> --out-file=<path>` returns the file) |
| AWS Secrets Manager | the raw bytes, as `SecretBinary` |
| Azure Key Vault | base64, tagged `file-encoding: base64` (`az keyvault secret download --encoding base64` returns the file); Azure's 25 KB value limit makes 18,750 bytes the largest file it can hold |
| HashiCorp Vault, OpenBAO and Planton's vault | base64, in the version's `file_base64` field |

Only a build reads a file secret. Name it as one of a service's build secrets, and the build finds the file, byte for byte, in its secrets folder. Its base64 is masked in the build's log. Everywhere a value must be text — an infrastructure field, a service's environment, a connection's credential — a file secret is refused with a sentence naming it. To read it back yourself, use the version's **Download** in the console, or `planton secret get <slug> --reveal --out <path>`. Both are recorded in the read-audit trail like any revealed value, and both show the file's SHA-256, so you can compare it with your own copy. `--reveal` without `--out` never prints a file's bytes to a terminal.

`planton secret list` reads every page, so the list is never cut off. Without `--env` it shows the whole organization; the saved context's environment never narrows it.

`planton secret get` shows a secret's record (scope, backend, format, description) without reading its value, so asking which backend holds a secret never prints the secret. The value prints only with `--reveal`, and every revealed read is recorded in the [read-audit trail](#the-read-story); `-o plain` without `--reveal` is refused with the command to run. In a script, `planton secret get <slug> --reveal -o plain` prints the value and exits 0, or prints nothing on stdout and exits 3 when no such secret exists (the reason goes to stderr). Exit 1 means the instance could not be asked.

## Referencing Secrets

Anything on the platform that consumes configuration accepts the `$secret/` reference grammar:

```
$secret/<slug>                    # org-scoped text secret
$secret/<slug>/<key>              # one key of an org-scoped key-value secret
$secret/@<env>/<slug>             # environment-scoped text secret
$secret/@<env>/<slug>/<key>       # one key of an environment-scoped key-value secret
```

References live in service manifests, infrastructure resource definitions, and connection fields; the value never does. At deployment time the [Runner](/docs/runner) resolves references just-in-time inside your infrastructure — "latest" being the [backend's latest](/docs/secrets/versions) — uses the value, and discards it. Planton's own database never stores a secret value for provider-backed secrets.

### Where a Secret Reference Goes

The Runner hands the resolved value to the resource being deployed, and the resource writes it wherever your manifest put it. So the field decides whether the secret stays secret. Each workload keeps configuration and secrets in separate fields:

| Workload | Configuration (anyone who can view the resource reads it) | Secrets (kept in a secret store the workload reads by reference) |
|---|---|---|
| Kubernetes workloads | `env.variables` | `env.secrets` — a Kubernetes Secret the workload owns |
| Cloud Run services, jobs and worker pools | an env entry's `value` | the entry's `secretValue` — a Secret Manager secret the workload owns |
| ECS task definitions | `environment` | `secretEnvironment` — a Secrets Manager secret only the task's execution role reads |
| ECS Express services | an `environment` entry's `value` | the entry's `secretValue` — a Secrets Manager secret the service owns, which its execution role reads |
| Azure Container Apps | an env entry's `value` | the entry's `secretValue` — one of the app's own secrets, which the revision reads by reference |

```yaml
# Cloud Run container
env:
  - name: LOG_LEVEL
    value: info
  - name: STRIPE_KEY
    secretValue: $secret/@production/stripe-key
```

A `$secret/` reference in a configuration field is refused before anything deploys, and the message names the field to move it to. The secret field keeps its copy in your cloud's own store, readable only by the workload's runtime identity, and removed with the workload. The workload is pinned to the version it was deployed with, so a changed secret reaches it on the next deployment. Every kind's reference page marks these fields: `(sensitive)` for a field that holds secret material, and `(no secrets: use <field>)` for a configuration field that names where a secret belongs.

For local development the CLI mirrors the same resolution:

```bash
planton service env run     # run with resolved configuration
planton service env pull    # write .env files (git-ignore verified, 0600)
planton service env check   # per-reference resolution report
```

## The Read Story

Every read of a secret's **value** through Planton — a console reveal, a CLI read, a deploy-time resolution — writes one immutable audit entry in the same breath as serving the value. Each entry records who (the person, the API key, or the exact platform work such as a specific Infra Job), through which surface, when, and **exactly which version was served**. A read whose record cannot be written is refused.

A workload that reads a secret from your own store itself — a Cloud Run service reading a Google Cloud Secret Manager secret by name, or a Kubernetes workload through the External Secrets Operator — never has its value read by Planton. Its deploy, like a drift check of it, only names where the secret lives, and the story records that as that job's own entry, named by the service ("booking-api named where this secret lives"), so a secret delivered this way shows every job that named it and no read of its value at all. The story opens with a count across the whole history: "No one has read this value through Planton", or how many times someone did. Reads made in your store itself (its console, its CLI) are your store's to log.

The feed rides the same permission as reading the value itself:

- **Console** — the Recent Access card on the secret's detail page: each entry as a sentence naming who or what acted; a job's entry names its service, says where the job came from (its run, or who ran it), and opens the job.
- **CLI** — `planton secret access <slug>` (alias `reads`).

Entries carry coordinates and actors, never values.

## Permissions

Reading a secret's **metadata** and reading its **value** are separate permissions, so a teammate can see that a secret exists without being able to reveal it. API keys can be clamped to entries-only. Agent surfaces can write secret values but never read them back.

## Related Documentation

- [Secret Backends](/docs/secrets/backends) — Where secrets are stored
- [Where Secrets Live](/docs/secrets/where-secrets-live) — Naming, labels, and remote identity
- [Version History](/docs/secrets/versions) — The live timeline, out-of-band edits, rollback
- [Consuming Secrets Anywhere](/docs/secrets/integrations) — Ready-to-paste snippets
- [Variables](/docs/variables) — Non-sensitive configuration management
