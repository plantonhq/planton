# State Import — Bringing Resources That Already Exist Under Planton

Read this in two situations:
- **The person has resources built outside Planton** (by hand, by another tool) and wants
  Planton to manage them without creating them again: adopt them.
- **A deploy fails saying something already exists** — the signature of a resource the state
  never recorded: an earlier run created it on its provider, then died before the IaC state
  recorded it (an auth failure or crash mid-way through a long create). The cloud has the
  resource; the state file does not; every rerun tries to create it again and collides.

Both are the same repair: import, which writes the existing resources into the component's IaC
state and changes nothing in the cloud.

For a failed deploy, Planton repairs one engine's case itself; the other still needs an import:
- **OpenTofu:** when an apply changes the cloud but cannot save its state,
  Planton keeps that state and the resource's next run stores it before
  anything else runs, so the rerun does not collide. If that kept state can no
  longer be stored, the next run stops with a sentence asking for an upload of
  the state the resource should keep; that is a state upload, not an import.
- **Pulumi:** a resource whose create was in flight when the save failed is
  recorded as a pending operation, and the next run warns about it. Planton
  does not import it for you; import it as below.

Recognize the signature in the failed node's engine logs (step 3 of the
diagnosis workflow in `craft.planton-cli.md`):

```
googleapi: Error 409: Already exists: projects/.../clusters/prod-cluster   # GCP
...AlreadyExistsException / BucketAlreadyOwnedByYou / EntityAlreadyExists  # AWS
...Conflict: ... already exists                                            # Azure
Error: ... a resource with the ID "..." already exists                     # generic tofu
```

**The repair is import, not delete-and-retry.** The platform has first-class
state-import commands: they run an Infra Job that imports the existing provider
resource into the InfraComponent's IaC state — **the provider is never
touched, only the state file is updated** — and then a fresh deploy brings
the resource to its declared configuration.

## The import door (the usual path)

Planton works the IDs out itself, from the manifest, the connection and the cloud, and asks only
for a value it cannot find. It is two steps, the same in the CLI, MCP and the console's import
wizard: a plan that says how each resource imports, then the import of exactly that plan.

**0. The component must be saved.** An import fills the state of a component Planton already holds.
For resources built outside Planton, write the manifest to match the resource as it is (`planton
explain <Kind>` for each field; whatever differs, the first deploy changes), then save it without
deploying — never apply it, which would try to create a second copy. Saving creates a record:
ask first, as for any change.

```
planton apply -f <manifest> --without-deploying            # CLI
apply_infra_component  { catalog_object, without_deploying: true }   # MCP
```

**1. Plan the import.**

```
planton tofu state import <IC_ID | Kind name> --env <env> --dry-run    # plan only; `planton pulumi state import` on Pulumi
plan_infra_component { kind, org, env, slug, import: true }            # MCP (slug is the manifest's metadata.name); read the job with get_infra_job when it completes
```

Each resource the plan would create gets an answer (MCP: `snapshot.resource_row_map[*].import`):

| Answer | What to do |
|---|---|
| **Adopt** (`imports`) by an ID | Nothing; `given` names any value the person supplied |
| **Needs a Value** (`needs_values`) | Find the value where `import_value_requests` says, and plan again with it (`--set name=value` / `import_values`); a pasted ARN fills the values marked `arn_fills` (`--arn` / `import_arn`) |
| **Give Its ID** (`gives_id`) | No recipe covers it: give its ID (`--give-id address=id` / `typed_ids` on the import) |
| **Created on Deploy** (`recreated`) | Not imported; deploying it settles on the one already there, never a second |
| **Waits for Its Secret** (`secret_unreadable`) | Its ID is read from a cluster Secret that can't be read; restore the Secret, or import that resource by hand (below). A secret-built ID is never typed into a plan |
| **Can't Be Adopted** (`cannot_be_adopted`) | A deploy would make a second one; take it out of the configuration first |

Plan again until nothing needs the person. The CLI prints the exact next command.

**2. Import that plan.**

```
planton tofu state import <IC_ID | Kind name> --env <env> [--set ...]  # without --dry-run: plans, then imports what it showed
import_infra_component { plan_job_id }                       # MCP
```

The control plane refuses a plan whose component changed since it was made: plan again. In a
protected environment the import waits for an approver, who sees each resource, its ID and who
supplied it; tell the person who must approve.

**3. Then deploy, as its own yes**, after reading the import's preview: `planton tofu apply <Kind>
<name> --env <env>` (`planton pulumi up` on Pulumi), or over MCP `plan_infra_component` then
`apply_infra_component` with that plan's job id. It brings the resource to its manifest.

## Importing one resource by hand (the native path)

When the plan can't run, the runner is older than the door, or a resource's ID can only be typed:

The provisioner family matters (check `.planton/stack.yaml` or the Infra
Job record; OpenTofu and Terraform are interchangeable here):

```
# OpenTofu / Terraform — the state entry is a resource ADDRESS (type.name):
planton tofu state import <IC_ID | Kind name> \
  --address "<tf_type.tf_name>" --id "<cloud-provider-id>" \
  -m "import the resource a failed run created" [--dry-run]

# Pulumi — the state entry is a TYPE plus a logical NAME:
planton pulumi state import <IC_ID | Kind name> \
  --type "<pulumi:type:Token>" --name "<logical-name>" --id "<cloud-provider-id>" \
  -m "import the resource a failed run created" [--dry-run]
```

- The target is the **InfraComponent the unrecorded resource belongs to**: pass its
  id (`ic_...`) or `<Kind> <name>` in the organization in context and the environment
  `--env` names (e.g.
  `GcpGkeCluster prod-cluster`). Find it with
  `planton search infra-components --org <org> -e <env>`.
- `--dry-run` prints the equivalent native `tofu import`/`pulumi import`
  command without creating anything — always show the user a dry run before
  the real one.
- The import job is **idempotent** (importing an already-tracked resource
  succeeds) and runs `init → import → refresh → preview → capture` as one
  Infra Job. Its preview shows how the imported resource differs from its
  declaration and applies nothing; the next deploy applies it.
- One `--address`/`--id` import imports ONE resource; run it once per unrecorded
  resource. Without `--address`, the door above imports every resource the plan answered.

Related state commands when the repair needs them: `planton <prov> state
list <CR…>` (what the state tracks now — run it after the import to
confirm), `state show --address/--urn`, `state rm` (the inverse: forget a
state entry without touching the cloud).

## Finding the two identifiers

**The address (or type/name)** — what the IaC module calls the resource:

- The failed run's engine logs name the address being created at the moment
  of failure (`google_container_cluster.this: Creating...`).
- `planton <prov> state list <CR…>` shows the addresses of everything
  already tracked — the resource's siblings reveal the module's naming shape.

**The cloud ID** — the provider's identifier, in the format the provider's
import documentation defines for that resource type. Look it up read-only
with the provider's own CLI (the read-only regime in
`cloud.exploration.md`; describe/list calls run freely):

```
# GKE cluster → projects/<project>/locations/<location>/clusters/<name>
gcloud container clusters list --format="value(name,location)"

# AWS: an id, a name, an ARN, or several of them joined
aws ec2 describe-vpcs --query 'Vpcs[].VpcId'      # vpc-0abc...
aws s3api list-buckets --query 'Buckets[].Name'   # bucket name IS the id
aws elbv2 describe-load-balancers --query 'LoadBalancers[].LoadBalancerArn'   # the whole ARN

# Azure: usually the full ARM resource ID
az resource list --name <name> --query '[].id'
```

**On Google Cloud, write the project's ID, never its number.** Google's own
resource names often carry the number (`projects/123456789012/...`), and so do
some `gcloud` outputs. Imported that way, the resource can read as belonging to
another project, and the next plan replaces it (measured on Secret Manager
versions and Security Command Center exports). Swap the number for the ID before
you import.

**First ask whether this kind's import is proven.** `planton catalog get
<Kind>` (or `get_catalog_kind`) carries an adoption line beside the
permission verdicts. Tell the user which one it is:

- *Verified*: a live OpenTofu run imported the kind's resources using only
  what a person can read in their cloud, and the next plan changed nothing.
- *Verified, but the module or its recipe has changed since*, or *a recipe no
  run has proven yet*: nobody can promise a clean import; read its preview
  closely. When a reason follows, repeat it. It can name a setting the
  provider never reads back, and a plan that would replace the resource.
- *No recipe yet*: you work out every ID by hand, as below.

**On AWS, two things to ask before the first apply:**

- *Who holds the database's password today?* On RDS, Aurora, DocumentDB and
  Redshift, a manifest that lets AWS manage the password hands it over on the
  first apply, and AWS replaces it: every application using the old one stops
  connecting. When a person holds the password, leave that setting off and use
  the password they have.
- *Is the resource's name its ID?* Often not. A Bedrock inference profile, a
  gateway or a file system imports by the code AWS gave it, and a name is
  refused with "Cannot import non-existent remote object".

**A secret is never adopted.** Clouds don't hand back a password, a token or a
signing secret, so the first apply sends whatever the manifest says. Ask for the
value in use today, and never leave a password field empty without reading what
the kind does then: `Auth0User` generates a new password unless the spec sets
`passwordless: true`, which leaves the person's own alone. The kind's guide says
what its first apply sends again.

Whatever the verdict, a preview that shows a **replacement** stops the work:
applying it deletes the resource the user asked to keep. Show them the field
that forces it, and do not deploy. When a `terraform_data` resource being
created is what forces it, the cause is the module and no manifest edit avoids
it: leave the resource out of Planton, and say so.

One replacement is not a deletion: a Kubernetes workload's rollout waiter, `kubectl_manifest.rollout`. It applies only the workload's name, with `apply_only` on, and waits for the rollout, so it runs again after every change to the workload and its replacement deletes nothing. When it is the only replacement, beside an in-place update of the workload itself, say what the update changes and go on. Any other replacement still stops the work.

When unsure of the exact format, check the tofu/terraform provider's import
documentation for that resource type — the `--dry-run` output is a safe way
to show the user exactly what would run before committing.

## Consent and boundaries

- An import is a **platform mutation** (it changes the stack's recorded
  state): explain what it imports and get a yes — one yes per import,
  unless the user told you to carry on without asking (for this task).
  The state verbs that change state (`state rm`, `state replace`, `state
  upload`, a targeted `state destroy`) ask at a terminal; `--yes` answers
  ahead. `--dry-run` and every lookup above run freely.
- Never repair by deleting the provider resource so the rerun "works" unless
  the user explicitly chooses that instead — deletion destroys whatever the
  resource already holds and is a cloud mutation with its own confirmation.
- After a successful import, the deploy is still pending: rerun the failed
  run (`planton infra pipeline rerun <infpipe_id>`), or plan and apply the
  stack again — each its own consent, per `infra.deployed-stacks.md` — and
  confirm the run goes green.
