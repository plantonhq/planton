# Planton Deploy Action

Deploy from GitHub Actions through Planton — in either of two modes, inferred from the inputs, with **zero stored Planton secrets** in both:

- **Offline** — no Planton backend anywhere. The action renders the checked-out repository's own kustomize declaration and deploys it to **your** cloud through the open-source engine, in dependency order, behind a preflight report that verifies everything verifiable before the first IaC handoff. Your runner authenticates to your cloud with the provider's own official OIDC action — keyless end to end.
- **Connected** — deploy through your Planton backend. The action signs in with the workflow's own OIDC token, optionally registers the service from its manifest, deploys your container image into one environment, and fails the job unless the deployment verifiably came online.

In connected mode this action is one of three. Your workflow run is the pipeline and Planton is a step in it: each environment a push deploys is a job. An environment with no approval uses this action. A protected environment uses two jobs, [`request-approval`](../request-approval/README.md) and [`follow`](../follow/README.md), so no runner waits while a person decides. The console writes the whole workflow for you.

Set `org` and `audience` and you are connected; leave both out and you are offline. Any half-state fails immediately with the exact line to add or remove.

## Switching modes is a few lines, both directions

The same action serves a repo through its whole journey — start offline with nothing but a cloud account, connect to a backend later (or the reverse) without changing anything else about the workflow:

| Direction | Change in the `with:` block |
|---|---|
| **Offline → connected** | Add `org`, `audience`, and `service`. Drop the `PLANTON_BACKEND_*` state env — the backend holds state. `image` stays exactly as it is. |
| **Connected → offline** | Remove `org`, `audience`, and `service`, and give the job a remote state backend (`PLANTON_BACKEND_*` env or manifest annotations). `image` stays exactly as it is. |

Everything else — the checkout, the image build, the provider OIDC auth your job already does — stays exactly as it is.

## Quick start — offline (no Planton backend)

The repository carries its own deployment declaration (a `_kustomize/` tree with one overlay per environment). The job authenticates to the cloud with the provider's official OIDC action, and state lives in your own bucket — nothing here stores a long-lived key:

```yaml
jobs:
  deploy:
    runs-on: ubuntu-latest
    permissions:
      id-token: write   # lets the provider's auth action mint an OIDC token
      contents: read
    steps:
      - uses: actions/checkout@v4

      # Your cloud, your trust rule: the provider's own official OIDC action.
      # (aws-actions/configure-aws-credentials and azure/login work the same way.)
      - uses: google-github-actions/auth@v2
        with:
          workload_identity_provider: projects/000000/locations/global/workloadIdentityPools/github/providers/github
          service_account: deployer@my-project.iam.gserviceaccount.com

      # ... build and push your image ...

      - uses: plantonhq/planton/actions/deploy@main
        env:
          # CI runners are ephemeral — state must outlive them. Point the
          # engine at your own bucket (or carry these as annotations in the
          # manifests themselves).
          PLANTON_BACKEND_TYPE: gcs
          PLANTON_BACKEND_BUCKET: my-project-tofu-state
        with:
          environment: prod
          image: ghcr.io/acme/storefront@${{ steps.build.outputs.digest }}
```

The job's log shows one preflight report — schema, references, state backend reachability, credential validity, module availability, all checked before anything is handed to an IaC engine — then the resources deploy in the order their own references require, and the job's exit code tells the truth: refused at preflight (nothing ran) and a mid-deploy failure (re-run continues as no-ops) are distinct.

## Quick start — connected (through your Planton backend)

```yaml
jobs:
  deploy:
    runs-on: ubuntu-latest
    permissions:
      id-token: write   # lets the job mint its OIDC token
      contents: read
    steps:
      - uses: actions/checkout@v4   # Planton renders a kustomize service's tree from this checkout

      # ... build and push your image ...

      - uses: plantonhq/planton/actions/deploy@main
        with:
          org: 'acme'
          service: checkout-api
          environment: staging
          image: ghcr.io/acme/checkout-api:${{ github.sha }}@${{ steps.build.outputs.digest }}
          audience: https://acme.example/planton   # must match your trust's audience
```

Name the image by its digest, so every environment deploys the very bytes this run built.

### A whole path, with an approval

The console writes `.github/workflows/planton-deploy.yml` from the service's Delivery Path. A service that ships to staging, then to a protected production, reads like this (the build job, the endpoint and the sign-in inputs are left out here):

```yaml
jobs:
  build:
    # ... pushes the image, outputs it as image ...

  deploy-staging:
    name: 'Staging'
    needs: build
    steps:
      - uses: actions/checkout@v4
      - uses: plantonhq/planton/actions/deploy@main
        with:
          environment: 'staging'
          image: ${{ needs.build.outputs.image }}

  # Your own jobs (integration tests) fit here: needs: deploy-staging.

  approve-production:
    name: 'Production · approval'
    needs: [build, deploy-staging]
    outputs:
      state: ${{ steps.approval.outputs.state }}
      run: ${{ steps.approval.outputs.run }}
    steps:
      - uses: actions/checkout@v4
      - id: approval
        uses: plantonhq/planton/actions/request-approval@main
        with:
          environment: 'production'
          image: ${{ needs.build.outputs.image }}
          wait-for-approval: 2m

  deploy-production:
    name: 'Production'
    needs: approve-production
    if: needs.approve-production.outputs.state == 'approved'
    steps:
      - uses: plantonhq/planton/actions/follow@main
        with:
          run: ${{ needs.approve-production.outputs.run }}
```

The run deploys staging, then `Production · approval` asks Planton and waits up to two minutes for the decision. Approved in that time, it answers `approved`, and `Production` follows the deploy to online in the same attempt. Undecided, it ends green and `Production` shows as skipped, so no runner waits long. When the decision comes, Planton re-runs `Production · approval` in the same workflow run: approved, and `Production` follows the deploy; rejected, and the job fails with the approver's reason. The [request-approval README](../request-approval/README.md) says when Planton can continue the run and what it needs.

An environment that changes only by promotion is never in this file: a push stops before it. The console writes a second file, `.github/workflows/planton-promote.yml`, that a person starts from the Actions tab, picking where to promote from and into.

### One-time setup for connected mode (keyless trust)

The keyless exchange works because your organization **trusts the repository**: "workflows from this repository may ship into this organization". Someone who manages access in the organization sets it up once, and the console hands back the finished workflow.

**In the console** — **Organization Settings → Trusted Workflows → Trust a Repository**:

1. Name the repository (`owner/repository`). Only workflows in exactly that repository are trusted; a fork or a copy elsewhere is refused.
2. Optionally narrow it: **Branch or Tag** (one branch or one tag) and a **GitHub Environment**, so only jobs that target that environment are trusted. Approvals happen in Planton, not in GitHub.
3. Pick the service the repository builds, then copy the workflow. Every value in it — `org`, `audience`, `service`, each environment, the Planton address — is already filled in, and the repository needs no Actions secret or variable.

The trust acts as a service account. Name none and Planton provisions one for the repository, `ci-<owner>-<repo>`, shared by every trust of that repository and removed with the last trust that uses it. The trust's page shows each run it admitted and what the run shipped. **Pause Trust** and **Remove Trust** take effect at once: the credentials a trust already handed out stop working, not only the next exchange.

**From the CLI or git** — the same trust as a manifest, applied with `planton apply -f`:

```yaml
# workload-identity-binding.yaml — applied with: planton apply -f workload-identity-binding.yaml
apiVersion: iam.planton.ai/v1alpha1
kind: WorkloadIdentityBinding
metadata:
  org: 'acme'
  name: checkout-api-github
spec:
  audience: https://acme.example/planton
  githubActions:
    repository: acme/checkout-api      # matched exactly against the token's own claim
  # serviceAccount: ci-deployer        # optional: an existing service account; omit it and Planton provisions ci-acme-checkout-api
```

There is no API key to create, rotate, or leak — in either mode. Each connected job proves itself with GitHub's own token. The CLI trades it for a Planton credential that expires in minutes and can act only on the service this repository's token names, and trades again before it expires, so a long deploy never outlives its sign-in. Offline mode never talks to Planton at all: the only credentials in play are the ones your provider's own OIDC action minted for the job.

### When a run is refused

A workflow Planton refuses gets one sentence, whatever the cause:

```
the presented token was not accepted by any workload identity binding in this organization
```

That is deliberate: the answer never tells a stranger's workflow whether the organization, a trust, or the repository exists. The real cause is recorded for the organization — one record per repository and reason (no trust names the repository, the run built another branch or tag, targeted another environment, asked for another audience, the trust is paused, or its service account is gone), with what the run presented beside what the trust expects. People who manage access read it:

- on the trust's page in the console (and on **Trusted Workflows**, for repositories no trust names), each refusal with the fix;
- with `planton iam refusal list` and `planton iam refusal get <id>`;
- by asking the Planton Assistant, which reads the same records.

## Inputs

| Input | Mode | Required | Default | Description |
|---|---|---|---|---|
| `environment` | both | yes | | Environment to deploy into. Connected: must be among the service's declared deploy environments; one that waits for an approval fails the step. Offline: names the overlay of the working tree's kustomize declaration to render. |
| `org` | connected | yes | | Planton organization slug. Setting `org` AND `audience` selects connected mode. |
| `audience` | connected | yes | | The OIDC token audience — exactly the value your trust declares. The console fills it in: this Planton's own address. |
| `service` | connected | yes | | Service slug or id to deploy. |
| `image` | both | connected: yes | | Container image reference (`host/path:tag@digest`, or `@digest`). Connected, the backend injects it per the service's declared targets. Offline, the CLI injects it into the tree's annotated image slots — blank container images receive it, authored images (sidecars) are untouched. |
| `commit` | connected | no | the run's commit | The commit the image was built from. |
| `branch` | connected | no | the run's branch or tag | The branch or tag the commit was pushed to. |
| `register` | connected | no | `false` | Apply the service manifest before deploying. The manifest's declared repository is **proven** against this workflow's token, never trusted as typed. |
| `service-file` | connected | no | `service.yaml` | Manifest path inside `working-directory`, used with `register: true`. |
| `set` | offline | no | | Node-addressed field overrides, one per line: `<kind>/<name>:<fieldPath>=<value>`. A tree holds many documents, so the override names its document — the field-exact escape hatch when `image` alone is not enough. |
| `working-directory` | both | no | `.` | A directory inside the repository's checkout, where the commands run. Offline, it holds the service's kustomize declaration. Connected, Planton renders a kustomize service's tree from the checkout it sits in. |
| `cli-version` | both | no | `latest` | Planton CLI version to install. The download is checksum-verified before it is ever executed. |

## Outputs

| Output | Description |
|---|---|
| `state` | Connected: where the run ended for the environment — `online`, or `awaiting_approval`, `rejected`, `superseded` or `failed` (the step failed). Empty in offline mode. |
| `run` | Connected: the delivery run the deploy started or joined (`svcpipe_...`). Empty in offline mode — the deploy runs inside this job and has no backend run to point at. |
| `reason` | Connected: why the run did not come online, in Planton's words. |

## What makes the job red

**Both modes fail loudly at the inputs**: a half-state (`org` without `audience`, a `service` in offline mode, a missing `image` in connected mode) fails before any network call, naming the exact line to add or remove — all problems at once, never one at a time.

**Offline**, the exit code is a contract:

- **Refused at preflight** — the report names every problem (schema, unresolvable references, unreachable state backend, invalid credentials, missing modules) and its fix. Nothing was handed to an IaC engine; nothing changed anywhere.
- **A resource failed to deploy** — the engine's own error is in the log, verbatim. Completed resources are safe in state: re-running the job re-applies them as no-ops and continues from the failure.
- **Green** means every resource in the tree is live.

**Connected**, green means the environment is online:

- The **run failed** (a resource failed to apply) → the job fails with the failed resources named.
- The run succeeded but **rollout verification reported `failed`** — Planton watched the workload on your own cloud and it demonstrably never came online (crash loops, unreachable endpoints) → the job fails with each failed check and the provider's own diagnostic words.
- Verification was honestly **unverifiable** (no declared endpoint, no runner to probe from) → the job passes with a note; honesty is not an alarm.
- The environment **waits for an approval** → the step fails at once with: `production now needs approval. Approve in Planton, then re-run this job, and update your workflow from the ship screen.` The environment became protected after the workflow was written. After the approval, re-running the job joins the same run and follows it to online. The console's ship screen writes the approval pair for it from then on.
- A newer push **superseded** the run, or it was **rejected** → the job fails with which run, or the approver's reason.

## Behavior worth knowing

- **Offline needs remote state on CI runners**: runners are ephemeral, so point the engine at your own bucket — `PLANTON_BACKEND_TYPE` + `PLANTON_BACKEND_BUCKET` (+ `PLANTON_BACKEND_REGION`/`PLANTON_BACKEND_ENDPOINT` where the backend needs them) as job env, or the equivalent annotations in the manifests themselves. The preflight report states where state lives and probes that it is reachable with the credentials in hand.
- **Offline cloud auth is the provider's business, deliberately**: use `aws-actions/configure-aws-credentials`, `google-github-actions/auth`, or `azure/login` before this action — the world already trusts them — and the preflight verifies the ambient result honestly.
- **No runner waits for a person (connected)**: a deploy never parks at an approval gate. A protected environment's deploy is `request-approval`, which asks and ends, then `follow`, which runs once the approval job answers `approved`.
- **Pushes take turns in Planton (connected)**: an older push never overtakes a newer one, and a push that arrives while another is deploying waits its turn instead of failing. Give Planton's jobs no `concurrency` group: GitHub would cancel a run Planton is holding in line.
- **A connected deploy runs like a push**: when the service's configuration no longer declares something in the target environment, the log prints what the run removes and the run starts — there is no question to answer and no `--yes` to pass. In a protected environment the approver decides every removal at the gate. Mark a resource `planton.dev/keep-on-provider: "true"` (and deploy) to keep it running when it leaves the configuration. A `planton service deploy` signed in any other way, or run by a coding agent, asks first instead, and takes `--yes` without a terminal.
- **Offline approval is `--auto-approve`**: the offline deploy passes it to approve the whole set, and destroys nothing.
- **A kustomize service deploys this commit's own tree (connected)**: the CLI renders every overlay from the job's checkout at the commit the run is for, and the environment deploys its own overlay. On a branch that drives environments, Planton also writes those environments' configuration onto the service's record, as a push to that branch would. A tag or pull request run writes nothing. Inline environments render as declared on the record.
- **Ship along the path, promote where only promotion goes (connected)**: each environment a push deploys is its own job, in push order. A deploy also prepares every other declared environment with the same image and configuration, so Promote carries this build onward. An environment that changes only by promotion is reached through `planton-promote.yml` or Promote in Planton; a deploy into it is refused, unless it sits in its path's first stage, which nothing can promote into.
- **Provenance rides along (connected)**: the action passes the workflow's commit and branch, so the run header and history read honestly for an image Planton never built.
- **Runners**: Linux and macOS runners, x64 and arm64, with `jq` (GitHub's hosted runners carry it). The CLI download is checksum-verified against the release's published checksums before it is ever executed.
