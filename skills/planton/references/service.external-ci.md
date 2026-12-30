---
title: Keyless CI — Workload Identity Bindings, CI-Step Registration, and the Deploy Step
description: External CI (GitHub Actions, gitlab.com) calls Planton with zero stored secrets — the org trusts one repository (a workload identity binding, "Trusted Workflows" in the console), the CLI in the CI job trades its provider's OIDC token for a Planton credential and renews it, and the credential can register and deploy exactly the service its token proves. The team's own run is the pipeline: one job per environment a push deploys, a protected environment as an approval job that waits briefly for the decision plus a follow job, Planton re-running the approval job to continue the run when the decision comes later, and planton-promote.yml for stages reached only by promotion. Read when someone asks how CI authenticates, how to deploy from a CI step, how to set up GitHub Actions with Planton (the deploy, request-approval and follow actions), how approvals work from CI, or why a run was refused (the workflow's answer is deliberately identical; the organization's refusal records say which condition missed).
---

# Keyless CI — Workload Identity Bindings, CI-Step Registration, and the Deploy Step

External CI (GitHub Actions, gitlab.com CI) can call Planton without any stored secret: the CI job presents its provider's own short-lived OIDC token, and Planton exchanges it for a short-lived scoped credential that can register and deploy the one service the token proves. Read this when someone asks how CI authenticates to Planton, how to register or deploy a service from a CI step, how to set up GitHub Actions or GitLab CI with Planton, how approvals work from CI, why a run was refused, or how to stop trusting a repository.

## The trust binding

A **workload identity binding** is the org-registered rule that makes the exchange possible: "tokens from THIS provider, matching THESE conditions, may act as THIS service account." The console calls it a **trust**: **Organization Settings → Trusted Workflows → Trust a Repository** makes one and hands back the finished GitHub workflow, with every value filled in. It is also declarative YAML (`WorkloadIdentityBinding`, applied like any resource), and reads/writes require **manage-access on the organization** — trusting an external identity is an access-management act, so ordinary org write access is deliberately not enough. Hold these facts when explaining one:

- The binding acts as a **service account** — the identity CI acts as, the name audit trails show. `serviceAccount` is optional, and leaving it out is the usual choice: Planton provisions `ci-<owner>-<repo>` (display name `CI: <owner>/<repo>`). Every trust of that repository shares it, and it is removed with the last trust that uses it. A named account must already exist, and an account a person made is never removed with a trust. An account a trust uses cannot be deleted; the refusal names the trusts.
- Conditions are **structured**, matched against the provider's own token claims: the repository (GitHub `owner/name`, GitLab `group/project`, always required, matched exactly — one binding trusts one repository), and optionally a ref or environment. There are no patterns or wildcards to author.
- The **audience is required** and should be a value your CI explicitly requests the token with (GitHub's `audience` parameter). It is what makes Planton the token's only valid consumer.
- Each provider's **issuer is pinned in Planton's code** — a binding never carries an issuer URL. GitHub Actions and gitlab.com are supported; self-hosted GitLab instances are not yet (their issuers are customer URLs, which need a hardened key-fetch design — say so plainly rather than improvising).
- A binding **never widens authority**: exchanged credentials carry the external-CI class's fixed rule set (registering the service, deploying it, and reading the runs and receipts those verbs produce — never approving anything), and binding a powerful service account grants CI nothing extra — work-credential authorization never consults the account's standing grants.
- **Pausing** (`disabled: true`, **Pause Trust** in the console, which asks why) suspends the trust without deleting the record; **deleting** the binding (**Remove Trust**) is the off-switch. Both take effect at once: every live credential the trust admitted is revoked, so a run already holding one stops at its next call. The repository, provider and service account never change; to trust another repository, make another trust.

## The exchange, in a CI step

```bash
export PLANTON_FEDERATION_ORG=acme
export PLANTON_FEDERATION_AUDIENCE=https://api.acme.example
planton service register -f service.yaml
```

With `PLANTON_FEDERATION_ORG` and `PLANTON_FEDERATION_AUDIENCE` set, the CLI signs itself in from the job: it asks for the job's OIDC token (GitHub Actions: from the job, which needs `permissions: id-token: write`; GitLab: the ID token in `$PLANTON_OIDC_TOKEN`), trades it for a short-lived Planton credential, and trades again before that credential expires. So a long deploy never outlives its sign-in. A GitLab ID token lives only as long as the job's timeout, five minutes when none is set, so a GitLab job sets `timeout:`.

`planton iam federate` is the same exchange as one command: it prints the raw credential to stdout and nothing else (the token comes from `--token`, stdin with `--token -`, or `$PLANTON_OIDC_TOKEN`), and `PLANTON_API_KEY` accepts it. That credential is not renewed, so prefer the two variables in a pipeline.

The CI token is **exchange-only**: it can never be used directly as a Planton credential. Only the exchanged `pwk_` credential calls APIs.

## Reading a refused run

The workflow's answer is **identical by design**: "the presented token was not accepted by any workload identity binding in this organization", so the endpoint never reveals whether the org, a binding, or a repository exists. The cause is not lost. For every token that verified (GitHub or gitlab.com really signed it), the organization records the refusal: one record per repository and reason, with the platform's own `explanation` sentence, what the token presented (`observed`) beside what the nearest trust expects (`expected`), that trust's id (empty when no trust names the repository), how many runs it groups, and the most recent run with its link.

Only people with **manage-access on the organization** can read refusals, the same people who manage the trusts. Read them before touching any trust:

- MCP: `list_workload_identity_refusals` (the org's records, newest first) and `get_workload_identity_refusal` (one, by its `wir_` id).
- CLI: `planton iam refusal list` (`--trust <slug-or-id>` for one trust; `-o json` for the records) and `planton iam refusal get <id>`.
- Console: **Trusted Workflows** and each trust's page show them, each with the change that fixes it.

Render `explanation` verbatim, then fix by reason:

| Reason | What happened | The fix |
|---|---|---|
| `no_trust_for_repository` | No trust in the org names the repository | If the repository is theirs, trust it (create a binding). If not, nothing to do: anyone can aim a signed token at any organization, so never trust a stranger's repository to make a refusal go away. |
| `ref_mismatch` | The trust admits only another branch or tag | Either widen the trust's ref (update the binding), or trust the run's ref as well with a second trust, or run the workflow from the ref the trust names. Say what each choice lets ship. |
| `environment_mismatch` | The trust admits only another GitHub environment | Point the job at the trusted environment, or change the trust's environment. |
| `audience_mismatch` | The token was requested for another audience | Make the workflow's `audience` exactly the trust's (the console's default is this Planton's origin, `https://<host>`). |
| `trust_paused` | The trust that would admit the run is paused | Resume it (clear `disabled`), after reading the pause reason on the trust's page. |
| `service_account_missing` | The trust acts as a service account that no longer exists | Point the trust at an existing account by recreating the trust (the account never changes on update). A trust that names no account gets a provisioned one. |

When the records show nothing for a run the person says was refused, the token itself never verified: the wrong issuer, an expired token (they expire in minutes), or a request for another organization. Walk those by hand.

## The deploy step

A CI job that built its own image deploys it with the same sign-in:

```bash
planton service deploy checkout-api --org acme --env staging \
  --image ghcr.io/acme/checkout-api:abc123@sha256:... \
  --commit "$GITHUB_SHA" --branch "$GITHUB_REF_NAME" --follow
```

The deploy rides the same engine as every deploy: protection gates, separation of duties (the CI credential approves nothing), URLs, and rollout verification. Facts to hold:

- **`--follow` tells the truth in CI**: the command exits non-zero when the run fails AND when rollout verification reports `failed` (the workload demonstrably never came online) — the failed checks print with the provider's own words. An honestly `unverifiable` rollout passes with a note. This is why a green deploy step means something.
- **Name the image by its digest** (`host/path:tag@sha256:...`), so every environment deploys the very bytes the run built.
- **A kustomize service deploys the commit's own tree.** Run the deploy inside the job's checkout: the CLI renders every overlay of the service's kustomize tree from it and sends them, and the environment deploys its own overlay. Planton accepts the tree only at the commit the run was started for. On a branch that drives environments, Planton also writes what that branch drives onto the service's record, exactly as a push to that branch would; a tag or pull request run writes nothing. A service whose environments are declared inline renders from the record, as always.
- **The environment must be declared** in the service's deploy configuration; the refusal names the declared set.
- **Pushes take turns.** An older push never overtakes a newer one: a run that arrives after a newer run of the same workflow reached the environment stops, saying so. A push that arrives while another is deploying waits its turn instead of failing. So no `concurrency` group may cover Planton's jobs, neither one on the workflow nor one on a Planton job: GitHub would cancel a run Planton is holding in line, or the run whose approval Planton continues later. A group on the team's own test jobs alone is theirs to keep.
- **A protected environment never parks a job for long.** `--stop-at-approval` follows the run to the gate, listens there for the decision for up to `--wait-for-approval` (`2m`; `0` answers as the gate opens), then answers, with `-o json` printing `{run, run_number, environment, state, reason, existing_run, continuation}` on stdout. A decision in the wait answers it: `approved`, `rejected` (with the approver's reason), `superseded` (a newer push took the environment) or `cancelled` (with who cancelled it). Undecided, it answers `awaiting_approval`, and `continuation` is the run's own sentence on whether Planton continues the CI run once it is decided. The same command run again in the same CI run joins that run and answers the decision; then `planton service follow <run> -o json` follows an approved run to online.
- **A push stops where Planton's pushes stop.** An environment in a stage reached only by promotion is reached by promoting into it (`planton service promote <service> --from <env> --to <env>`, Promote on the service's Delivery Path, or the `planton-promote.yml` workflow below); a CI deploy into it is refused, naming those. The one exception is a path whose first stage is reached only by promotion: nothing can promote into a first stage, so the deploy is its way in.
- **Everything ships promotable.** The deploy captures every other declared environment it can prepare with the same image and configuration, so Promote carries the build onward like one Planton made. If a promotion says the target was not prepared, deploy the image to the source environment again; `planton service deploy <service> --env <target> --image <ref> --dry-run` says why the target can't be prepared.

## GitHub Actions: the team's run is the pipeline

The team keeps its own workflow, and Planton is a step in it. Each environment a push deploys is a job, in the order Planton walks them, so the team's own jobs (tests, checks) sit between them with `needs:`. Three actions, `plantonhq/planton/actions/<name>`, pinned to a release tag of `plantonhq/planton` (as the console's files are), never to a branch:

| Action | What it does |
|---|---|
| `deploy` | Deploys an image into an environment with no approval and follows it to online. If the environment now waits for an approval, the step fails with "<env> now needs approval. Approve in Planton, then re-run this job, and update your workflow from the ship screen." |
| `request-approval` | Deploys (or, with `promote-from`, promotes) up to the approval gate, waits up to `wait-for-approval` (default `2m`) for the decision, and ends. Outputs `state` (`awaiting_approval`, `approved`, or `online` when no approval was needed), `run` and `reason`; fails on `rejected`, `superseded`, `cancelled` or `failed`. |
| `follow` | Follows a `run` to its end, and fails unless every environment it deployed is online (`rejected`, `superseded`, `cancelled` and `failed` fail it). |

Each installs the CLI (checksum-verified) and signs in from the job: no secret, no API key. Every job that talks to Planton needs `permissions: id-token: write`, and the `audience` input must be exactly the trust's audience. The job names the Planton it talks to in its environment: `PLANTON_API_ENDPOINT: <host>:443` (the organization's API address, the same one `audience` names). The inputs: `deploy` and `request-approval` take `org`, `audience`, `service`, `environment` and `image` (by digest), `request-approval` also `wait-for-approval`, and in the promote file `promote-from` instead of `image`; `follow` takes `org`, `audience` and `run`. A job that deploys a kustomize service checks out the repository first (`actions/checkout`), because the CLI renders the tree from the checkout. Pin the three actions to the latest release of `plantonhq/planton` (its releases page lists it; the console's file names the one it was proven with).

**A protected environment is two jobs.** `<env> · approval` runs `request-approval`. `<env>` runs `follow` with `if: needs.<approval job>.outputs.state == 'approved'`.

- **Approved within the wait:** the approval job answers `approved`, `<env>` follows the deploy to online, and the team's jobs after it run, all in one attempt.
- **Undecided when the wait runs out:** the approval job ends green with "Waiting for approval in Planton", `<env>` shows as skipped, and no runner waits for a person. When the decision comes, Planton re-runs `<env> · approval` in the same workflow run (GitHub's "re-run a job and its dependent jobs"). The new attempt hears the decision: approved, and `<env>` follows the deploy; rejected, superseded or cancelled, and the approval job goes red with the reason.
- **What the continuation needs:** the service's GitHub connection must reach the repository and may re-run jobs ("Actions: Read and write" for a GitHub App). The approval job's notice says, when it ends, whether Planton will continue the run; when it can't, it says why, and a person re-runs the job after the decision. The service's **Ship from GitHub Actions** panel checks this before the first push.
- **The wait costs runner time.** It holds the job's runner, so it counts toward Actions minutes and the job's `timeout-minutes`. `2m` suits a team that watches its pushes; `wait-for-approval: 0` ends the job as soon as it asks and leaves the rest to Planton's re-run.
- **Planton never re-runs a job that heard the answer.** It re-runs the approval job only when GitHub shows it ended still waiting (its own "Waiting for approval in Planton" notice; keep that action as it is). A job the team's tests skipped is never re-run past them: the run in Planton says to re-run it once they pass. A decision that lands while other jobs of the run are still running is acted on when the run ends, because GitHub re-runs a job only in a finished run.
- **Planton finds the job by the id GitHub signs**, never by its name: the approval job may be named anything, and Planton re-runs the very job that asked. A GitHub sign-in connection (on a self-hosted install) continues runs too, with a token that carries the `repo` scope.
- **GitHub allows a re-run for 30 days after a run and 50 times per run**; a decision later than that is recorded in Planton, and the deploy goes on there, but the GitHub run stays where it was.
- **After a rejection, push again.** The decision is final for that GitHub run: re-running its jobs answers the same rejection. A new push is a new run with a new approval request. The same holds for a cancel.
- **Who approves.** A run a CI job started is started by the trust's service account, and the person whose GitHub account pushed the commit is among the people behind it, so on a protected environment they don't approve their own push while someone else can. Only a person decides: neither the CI credential nor any service account's key ever approves, rejects or turns down a waiting change, and a service account never counts as an approver.
- **Never replace the approval pair with a GitHub environment's required reviewers or a waiting job.** The approval lives in Planton, with its two-person rule; a job that waits for a person on GitHub holds a paid runner and outlives nothing. The jobs declare no GitHub `environment:`, so a trust pinned to a GitHub environment refuses them: leave the pin empty for these files.

**Stages reached only by promotion are never in the push workflow.** A second file, `.github/workflows/planton-promote.yml`, is started by a person from the Actions tab (`workflow_dispatch`): they pick the environment to promote into and the one to promote from, and a protected target gets the same approval pair. `promote-from` belongs only there: in the push workflow every environment a push reaches deploys the build's image.

For a service that deploys to staging, then a protected production, the push file reads like this (the build job shortened; the console fills in every value and the release):

```yaml
name: planton-deploy
on:
  push:
    branches: ['main']
jobs:
  build:   # pushes ghcr.io/<repository>:<sha>, outputs it by digest as `image`
  deploy-staging:
    name: 'Staging'
    needs: build
    runs-on: ubuntu-latest
    permissions: {contents: read, id-token: write}
    env: {PLANTON_API_ENDPOINT: 'api.acme.example:443'}
    steps:
      - uses: actions/checkout@v4
      - uses: plantonhq/planton/actions/deploy@<release>
        with: {org: acme, audience: 'https://api.acme.example', service: checkout-api,
               environment: staging, image: '${{ needs.build.outputs.image }}'}
  approve-production:
    name: 'Production · approval'
    needs: [build, deploy-staging]   # the team's own tests go between, in needs:
    runs-on: ubuntu-latest
    permissions: {contents: read, id-token: write}
    env: {PLANTON_API_ENDPOINT: 'api.acme.example:443'}
    outputs: {state: '${{ steps.approval.outputs.state }}', run: '${{ steps.approval.outputs.run }}'}
    steps:
      - uses: actions/checkout@v4
      - id: approval
        uses: plantonhq/planton/actions/request-approval@<release>
        with: {org: acme, audience: 'https://api.acme.example', service: checkout-api,
               environment: production, image: '${{ needs.build.outputs.image }}',
               wait-for-approval: 2m}
  deploy-production:
    name: 'Production'
    needs: approve-production
    if: needs.approve-production.outputs.state == 'approved'
    runs-on: ubuntu-latest
    permissions: {id-token: write}
    env: {PLANTON_API_ENDPOINT: 'api.acme.example:443'}
    steps:
      - uses: plantonhq/planton/actions/follow@<release>
        with: {org: acme, audience: 'https://api.acme.example', run: '${{ needs.approve-production.outputs.run }}'}
```

**Hand over the console's files, not hand-written ones.** The console writes both files from the service's Delivery Path (**Ship from GitHub Actions** on the service, or the trust's ship step): `.github/workflows/planton-deploy.yml` builds and pushes the image to `ghcr.io/<repository>` with `GITHUB_TOKEN`, outputs it by digest, then has one job per environment a push deploys, each running only on the branch or tag that drives it, with every value filled in and only the permissions each job uses. `register: true` applies the service manifest first (its repository proven by the same token). When the path changes (an environment gains protection, a stage becomes promotion only), copy the files again. The action READMEs hold the full input tables. The `deploy` action also runs fully backendless: with `org` and `audience` absent it deploys the repository's own kustomize declaration through the open-source engine — offline mode, covered by its README.

**GitLab CI has the same shape.** The console's GitLab setup writes one job per environment a push deploys. A protected environment gets a job that asks Planton and ends, and a follow job a person starts (`when: manual`) after approving in Planton. Every job sets `timeout:`, because GitLab's ID token lives only that long.

## Proven repository identity

A service registered with a federated credential may only declare the repository the credential's own verified token names — a mismatch is refused, naming both repositories. This is the point of CI-step registration: a catalog entry whose repository was typed can drift or lie; one registered from the repository's own CI is **proven**. A service that declares no repository (a pure catalog entry) registers fine from any lane.

The same law narrows the delivery verbs, and MORE strictly: a federated credential may deploy, promote, roll back or redeploy **only the service whose declared repository matches its token's** — and here a repo-less service refuses (with no declared repository there is no proof relation at all, so the answer is to set the service's repository or deliver from a lane with standing access). The deploy rules themselves are org-wide by grammar; this per-service narrowing is what keeps one repository's workflow from deploying every service in the organization.
