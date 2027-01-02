# Variables and Secrets — the `$var` / `$secret` Reference Grammar

Planton manifests never carry credentials, and rarely carry org-specific
config literals. Instead, a string field can hold a REFERENCE to a value
managed in the platform's config manager: a variable (plain config) or a
secret (encrypted, resolved just-in-time inside the deployment runner, never
stored in the manifest or readable back out of it). A variable reference
works in any string field; a secret reference works in any field EXCEPT the
ones a kind marks as read by every viewer -- see "Where a secret
reference may go" below, because the field, not the reference, decides
whether a secret stays secret. This file is the grammar, when to use it, and
how to ground references against what actually exists.

This is a DIFFERENT instrument from `valueFrom` (`infra.dependencies.md`):

| Value comes from | Wire it with |
|---|---|
| Another resource's deployment output (an id, ARN, endpoint the platform creates) | `valueFrom` — see `infra.dependencies.md` |
| A credential another resource GENERATES (a client secret, an access key, an admin password: a `(sensitive)` output) | `valueFrom`, into a sensitive field only — the platform already keeps it in the secret store and resolves the reference; see "A secret output" in `infra.dependencies.md` |
| An operator-managed config value (a region-independent setting, a team-owned constant) | `$var/...` |
| A credential or any sensitive value (password, API key, token, private key; a workload's `env.secrets[].value`, every value in a `KubernetesSecret`, an Auth0 action's secret) | `$secret/...` — the ONLY thing a sensitive field accepts; a value written there is refused before anything is created, on every write path |
| A registry login a Kubernetes workload pulls with (`spec.pod.imageRegistries[].password`, a `KubernetesSecret`'s docker-registry password, a GHCR connection's `pullToken.token`) | `$secret/...` — and for the service's own registry, usually nothing: the deploy fills it from the registry connection (`references/service.pulling-private-images.md`) |

## The grammar

Both kinds share one shape. Scope is encoded in the reference itself:

```
$var/<slug>                    # organization-scoped variable
$var/@<env>/<slug>             # environment-scoped variable
$var/<group>/<entry>           # entry in a variable group (org scope)
$var/@<env>/<group>/<entry>    # entry in a variable group (env scope)

$secret/<slug>                 # organization-scoped secret
$secret/@<env>/<slug>          # environment-scoped secret
$secret/<name>/<key>           # key inside a key-value secret (org scope)
$secret/@<env>/<name>/<key>    # key inside a key-value secret (env scope)
```

A file secret (`planton secret set <slug> --file <path>`: a keystore, a
.p12) is read only by a build: name it as one of a service's build secrets
and the build gets the file byte for byte in its secrets folder. Any field
that takes text refuses a file reference, naming it; never base64 a file by
hand into a text secret to get around that, unless the field's own consumer
expects base64.

The `@` sigil as the FIRST path segment is the scope switch, and it is
strict: an org-scoped reference never resolves an environment-scoped record
and vice versa — there is no fallback. A secret that exists only in the
`staging` environment is `$secret/@staging/db-password`; writing
`$secret/db-password` for it fails validation with "secret not found",
exactly like a misspelled slug. Scope is part of the address.

A reference goes where the value goes, whatever shape rule the field
carries: a base64 pattern, a CIDR format, a length. Validation judges the
token's place, and the rule itself is applied to the value the reference
resolves to, before anything deploys. A stored value that breaks the rule
fails the deploy naming the field and the reference -- never printing the
secret -- so fix the stored value (`planton secret set`), not the manifest.

Keep a reference as the author wrote it. Never look a variable up and put
its value in the reference's place to get past a check: the resource then
stops following the variable, and the next change to it reaches nothing. A
refusal that judges a `$var/` or `$secret/` token by the field's shape (its
length, its pattern) is a Planton defect: report it
(`craft.filing-platform-gaps.md`) and leave the reference in place.

A provider connection's variable field (`domain: {variable: ...}` on an
Auth0 connection, `region: {variable: ...}` on AWS) takes the same names as
`$var/`, without the prefix: a variable's slug, or `<group>/<entry>` for an
entry in a variable group. Connections read organization variables, so an
`@<env>` segment is refused.

Example — a sensitive field on a database user, environment-scoped:

```yaml
spec:
  userName: app
  password: $secret/@staging/db-password
```

## Sensitive fields accept ONLY a secret reference

Every field a kind's schema marks sensitive (the explain report and the
kind reference page flag these) rejects plaintext before anything
deploys — the control plane validates that the field holds a well-formed
`$secret/...` reference to an EXISTING secret. So for a password/key/token
field there are exactly two failure modes to avoid:

- a plaintext value (rejected outright — never write one, not even a
  placeholder), and
- a reference whose slug or scope does not match a real secret (rejected as
  not found).

Never expose a chart param that asks the user to paste a credential — that
is the same failure as a plaintext literal, one step removed. The param, if
any, carries the REFERENCE (see "In chart templates" below).

## Where a secret reference may go — and why

The runner resolves every `$secret/...` to its plain value just before the
kind's module runs, and the module writes that value wherever the
manifest put it. A reference is therefore only as secret as the field it sits
in. Kinds mark the two kinds of field that matter, and the explain
report (`planton explain <Kind>`) and the kind reference page show both
marks:

- **`(sensitive)`** — secret material. Accepts only a `$secret/...`
  reference (rules above), and the module keeps the value out of anything a
  viewer reads.
- **`(no secrets: use <field>)`** — the value is written where anyone who
  can view the resource reads it: an environment variable in a Kubernetes
  pod template, a Cloud Run revision, an ECS task definition (and ECS keeps
  every revision forever). A secret reference anywhere inside such a field is
  refused before anything deploys, and the refusal names the sibling field
  to move it to — the kind's SECRET HOME, which keeps the value in a
  secret store the workload reads by reference.

On every runtime that takes environment variables, the pattern is one field
for configuration and a sibling for secrets. Read the marks on the page rather
than memorizing this table — it shows the shape, not the full list:

| Kind | Configuration (every viewer reads it) | A Planton secret goes in |
|---|---|---|
| `KubernetesDeployment` (any Kubernetes workload) | `env.variables[].value` | `env.secrets[].value` — kept in a Kubernetes Secret the workload owns |
| `GcpCloudRun`, `GcpCloudRunJob`, `GcpCloudRunWorkerPool` | `env[].value` | `env[].secretValue` — a Secret Manager secret the service owns, or, when the secret already lives in the organization's own Secret Manager, read there by name (below) |
| `GcpCloudFunction` | `serviceConfig.environmentVariables` | `serviceConfig.secretEnvironmentVariables[].value` — a Secret Manager secret the function owns, read natively |
| `GcpVertexAiAgentEngine` | `spec.agent.deploymentSpec.env[].value` | `spec.agent.deploymentSpec.secretEnv[].value` — a Secret Manager secret the engine owns, read natively (not with `identityType: AGENT_IDENTITY`, whose identity exists only after create) |
| `GcpWorkflow` | `userEnvVars` | `secretEnvVars` — a Secret Manager secret the workflow owns; the variable holds the version's resource name |
| `GcpCloudComposerEnvironment` | `softwareConfig.envVariables` | `softwareConfig.secretEnvVariables` — a Secret Manager secret the environment owns; the variable holds the version's resource name |
| `AwsEcsTaskDefinition` | `environment` | `secretEnvironment` — a Secrets Manager secret only the execution role reads |
| `AwsEcsExpressGatewayService` | `primaryContainer.environment[].value` | `primaryContainer.environment[].secretValue` — a Secrets Manager secret only the execution role reads, or, when the secret already lives in the organization's own Secrets Manager in the service's account and region, read there by ARN, the platform naming the execution role in the secret's own policy |

```yaml
# GcpCloudRun container
env:
  - name: LOG_LEVEL
    value: info
  - name: STRIPE_KEY
    secretValue: $secret/@production/stripe-key

# AwsEcsTaskDefinition container
environment:
  LOG_LEVEL: info
secretEnvironment:
  STRIPE_KEY: $secret/@production/stripe-key
```

What a developer should hear, in their terms, when you choose the home:

- **The value is copied into their cloud's own secret store** — exactly as
  a Kubernetes workload's secrets become a Kubernetes Secret. The copy
  belongs to the workload: deleting the service deletes it. Only the
  workload's runtime identity can read it (on Cloud Run, give the service a
  dedicated service account; without one the grant goes to the project's
  shared Compute Engine default account, or on Agent Engine to the
  project's Reasoning Engine service agent). On Workflows and Composer,
  which cannot inject a secret themselves, the variable holds the stored
  version's resource name and the code reads the value from Secret
  Manager.
- **Rotation is a deploy.** The workload is pinned to the exact version
  stored, so changing the secret in Planton redeploys nothing by itself;
  the next deploy of that environment — a push, a promotion, a rollback, a
  CLI deploy: every one resolves the reference again — carries the new
  value as a new revision, never as instances silently disagreeing.
- **The value also sits in the deployment's IaC state**, as it does for
  every secret a module writes; that is why state lives in a backend the
  organization controls, and why that state is encrypted (OpenTofu encrypts
  the whole file, Pulumi every value marked secret) under a key the
  organization can name.
- **When the secret has another owner** (another team rotates it, several
  services share it), point at the store directly instead: Cloud Run's
  `valueFromSecret`, Cloud Functions' `secretEnvironmentVariables[].secret`,
  Agent Engine's `secretEnv[].secretRef`, ECS's `secrets` (an ARN), ECS Express's `valueFromSecretsManager` (an ARN, with an optional JSON key), a
  Kubernetes `env.secrets[].secretRef`. Then the grant and the rotation are the
  owner's.

### When the cluster runs external-secrets: the value never leaves the vault

A Kubernetes workload can take its secrets a second way. When the
organization keeps the secret in a vault of its own (an Azure Key Vault,
AWS Secrets Manager, GCP Secret Manager, Vault or OpenBao secret backend)
and the cluster runs the External Secrets Operator, set the pod's delivery
and name the store the operator reads:

```yaml
container:
  app:
    env:
      secrets:
        - name: RATING_ENGINE_API_KEY
          value: $secret/@prod/rating-engine-api-key
pod:
  secretDelivery:
    externalSecret:
      store:
        clusterSecretStore:
          name:
            value: team-vault
```

The reference is written the same way. Planton resolves it to where the
secret lives in that vault (its key, and the property within it) and never to
its value; the operator reads the value from the vault itself into the pod's
Secret. Tell the developer what that buys them: the value never passes through
Planton or its runner, never sits in the deployment's IaC state, and rotation
reaches the pod within the store's refresh interval (an hour by default),
taking effect on the pod's next start. The secret's read log shows each job (a
deploy, a drift check) that named its location.

Two limits, each refused with the fix:

- **A secret kept in Planton's own vault** (the default backend) cannot be
  delivered this way: the operator cannot read Planton's vault. Move it to a
  backend of the organization's own, or deliver the workload's secrets as a
  Kubernetes Secret.
- **One choice covers the whole workload** (app container, sidecars, init
  containers). A secret from another resource's output (`valueFrom`) would land
  in the ExternalSecret in plain text, so it is delivered only as a Kubernetes
  Secret.

### On Cloud Run, a secret in the organization's own Secret Manager is read by name

A Cloud Run service, worker pool or job needs no operator and no choice. Write
the reference in `secretValue` as always; where the secret lives decides the
delivery. When it is a text secret in a Google Secret Manager backend of the
organization's own, Planton hands Cloud Run that secret's own name (the
variable becomes `valueFromSecret` with version `latest`) and grants the
runtime identity read access to that one secret. The page marks this on the
field: `(by name: valueFromSecret)`.

Tell the developer what that buys them: the value never passes through
Planton or its runner, no copy is kept, nothing sits in the deployment's IaC
state, and a version added in Secret Manager reaches the next instance with no
deploy. The secret's read log shows each job (a deploy, a drift check) that
named its location, and no read of its value: `planton secret access <slug>` opens with "No one has
read this value through Planton", from a count over the whole history.

Two cases keep the copy described above, with no refusal: a secret in
Planton's own vault (the default backend), which Cloud Run cannot read, and
one key of a key-value secret (`$secret/<slug>/<key>`), because Secret Manager
serves a secret whole. To have Cloud Run read such a value by name, keep it as
a text secret of its own in the organization's Secret Manager backend. Deleting
a secret Cloud Run reads by name breaks the service's next cold start, so
delete the reference first.

### On ECS Express Mode, a secret in the organization's own Secrets Manager is read by ARN

An ECS Express service works the same way. Write the reference in an
`environment` entry's `secretValue`; where the secret lives decides the
delivery. When it is in an AWS Secrets Manager backend of the organization's
own, in the service's account and region, Planton hands the service the
secret's ARN (the variable becomes `valueFromSecretsManager`), and for one
key of a key-value secret (`$secret/<slug>/<key>`) that key as its
`jsonKey`. The service's execution role reads it when a task starts. Planton
adds that role to one statement of its own in the secret's policy, at the
moment a run that will apply begins, after any approval; the secret's policy
in AWS's console lists every role that reads it. The value never passes
through Planton or its runner, and no copy is kept. A role with a
permissions boundary of the company's own must allow
`secretsmanager:GetSecretValue` inside it.

A secret in Planton's own vault, or in another account or region, keeps the
copy described above. A deploy is refused, naming the connection, when the
secret backend's connection cannot yet write a secret's policy: re-run that
connection's update script.

The refusal, when it happens, names the field and the home: "…
`spec.containers[0].environment.STRIPE_KEY` holds a secret reference, but
its value is stored where anyone who can view the resource reads it -- move
the reference to `secretEnvironment` …". Relay it and make the one move it
names — never "fix" it by pasting the value as a literal
(`references/infra.issue-catalog.md`).

## Ground before you write — never invent a slug

References are validated against the org's real records, so look up what
exists before writing one, exactly as you ground field names with
`planton explain`:

```
planton secret list -o json               # every secret; each record's "env" field
planton variable list -o json             #   distinguishes org- from env-scoped
planton secret list --env <env> -o json   # what <env> can read: its own + the org's
```

Use `-o json`: the JSON records carry each entry's `env` (empty = org
scope), and the scope decides which reference form you write. A list is
never cut off (every record, every page), and only a typed `--env` narrows
it — the saved context's environment never does. `--env` answers "can this
environment's resources reference it?" in one call. On the platform-tools arm (no CLI), check
your roster for a config-manager search/list tool; when none exists, you
cannot verify existence — treat every secret you reference as
possibly-missing and follow the missing-secret protocol below. Never fake a
lookup or claim a secret exists unverified.

## Referencing a secret that does not exist yet

Normal, not an error: the reference is the design; the secret's value is
deployment-time material only its owner should supply. When the lookup finds
no matching secret (or no lookup instrument exists), still write the
reference — never plaintext, never a placeholder — and then say so plainly
in the explain-after:

1. name every reference you wrote whose secret does not exist yet,
2. say the secrets must be created before deploy, and
3. hand the user the exact ready-to-run commands, offering to run them
   yourself once they supply the values (a mutation — one confirmation), or
   point at the console's Secrets page as the click path:

```
planton secret set db-password --string '<the-value>' --env staging   # env-scoped
planton secret set api-key --string '<the-value>'                     # org-scoped
```

A composed chart with declared-but-uncreated secrets is honest and
deployable after one step; a chart with an invented value is a silent
failure.

## Creating variables and secrets (mutations — confirm first)

```
planton secret set <slug> --string '<value>' [--env <env>]   # single value, taken verbatim
planton secret set <slug> user=<u> pass=<p> [--env <env>]    # key-value pairs
planton secret set <slug> --key-value token=<value>          # key-value, ONE key named like a value
cat ./key.pem | planton secret set <slug> --string           # single value from stdin
planton variable set <slug> <value> [--env <env>]            # value is POSITIONAL
```

A secret's format — a single value (`$secret/<slug>`) or key-value pairs
(`$secret/<slug>/<key>`) — is fixed when it is created, so write the one the
reference needs. `--string` takes the value verbatim (required when it
contains `=`: base64, JWTs, PEM). A NEW secret given one pair whose key is
`value`, `password`, `token` or `secret` is refused rather than guessed; the
refusal offers `--string '<value>'` or `--key-value KEY=VALUE`. `--string`
with `--key-value` is refused. `--env` makes the record environment-scoped;
without it the record is org-scoped. Re-running `secret set` on an existing
secret writes a new version (rotation), never a duplicate; the card reads
"Secret Created" or "Secret Updated" accordingly.

## In chart templates

A slug is lowercase letters and digits joined by single hyphens, like my-app-2
(DNS-label safe, no dots or underscores) and can never contain `@`, so the env
sigil composes cleanly with Jinja — the canonical pattern for a chart that
deploys per-environment:

```yaml
spec:
  password: $secret/@{{ values.env }}/db-password
```

Prefer carrying the WHOLE reference through a param over hardcoding a slug,
so the chart stays portable across orgs whose secrets are named differently
(param defaults are plain values — template expressions live in templates/,
never in values.yaml):

```yaml
# values.yaml
params:
  - name: db_password_secret_ref
    description: Secret reference for the database password (e.g. $secret/@staging/db-password)
    value: $secret/db-password

# templates/database.yaml
spec:
  password: "{{ values.db_password_secret_ref }}"
```

Either way the manifest field ends up holding a `$secret/...` string — the
param is a naming convenience, never a channel for the raw value.
