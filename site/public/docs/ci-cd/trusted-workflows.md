---
title: "Trusted Workflows"
description: "Let a GitHub repository's workflows register and deploy a service with no stored key: trust exactly one repository, copy the workflow the console fills in, and see every run the trust admitted or refused."
icon: shield
order: 37
tags: [CI/CD, GitHub Actions, Keyless, Security]
---

# Trusted Workflows

A trusted workflow is a GitHub repository whose Actions workflows may ship into your Planton organization without a stored key. Each run proves itself with the token GitHub signs for that run, and Planton exchanges that token for a short-lived credential that can register and deploy one service: the one the repository builds.

## Why No Stored Key

The usual way to deploy from CI is an API key saved as a repository secret. A key like that works from anywhere, never expires on its own, and leaks with the first copied workflow or compromised fork. A trusted workflow has nothing to leak:

- GitHub mints a fresh token for every run, naming the repository, branch or tag, and environment it ran for.
- Planton accepts the token only when a trust names exactly that repository and the token was requested for this Planton, its **audience**. The same workflow copied into another repository is refused.
- The credential Planton hands back expires in minutes, and can only register and deploy the service whose declared repository matches the token. It can never approve anything.
- A deploy made with it is the service's own CI, so it runs like a push: it prints what it removes from the environment, then starts. A protected environment's approver still decides those removals at its gate.

## Trust a Repository

Trusting a repository is an access decision, so it's open to the people who manage access in the organization. Everyone else sees who can.

1. Open **Organization Settings → Trusted Workflows** and choose **Trust a Repository**. The service page's **Ship from GitHub Actions** panel and the register dialog's CI door open the same flow.
2. Name the **Repository** as GitHub writes it, `owner/repository`. Only workflows in exactly that repository are trusted.
3. Optionally narrow the trust:
   - **Branch or Tag**: **One Branch** or **One Tag**, and runs from anywhere else in the repository are refused.
   - **GitHub Environment**, under **Advanced**: only jobs that declare that GitHub environment are trusted. The workflow Planton writes declares none, because approvals happen in Planton, so leave it empty for that workflow.
   - **Audience**, under **Advanced**: filled in with this Planton's own address. Change it only if you know why.
4. Pick the service the repository builds and the environment it deploys to. When no service builds from the repository yet, the workflow can register one from a `service.yaml` you write, or you register the service in the console first.
5. Copy the workflow into `.github/workflows/planton-deploy.yml` (and, when a stage changes only by promotion, `planton-promote.yml` beside it) and push. The dialog waits for the first run and says when it lands.

### The Account a Trust Acts As

Every trust acts as a service account, which is the name the audit trail shows. Name none, the usual choice, and Planton provisions one for the repository, `ci-<owner>-<repo>`. Every trust of that repository shares it, and it's removed with the last trust that uses it. A trust can also act as a service account you made yourself. That account is never removed with the trust.

The account grants the workflow nothing beyond shipping its own service. The exchanged credential carries a fixed set of rules, whatever the account itself could do.

## The Workflow

Your workflow run is the pipeline, and Planton is a step in it. The console writes the whole file from the service's Delivery Path, with every value filled in: a build job that pushes the image, then one job per environment a push deploys, in the order Planton walks them. Your own jobs (tests, scans) go between them. The repository needs no Actions secret and no variable: GitHub mints the only credentials involved, `GITHUB_TOKEN` to push the image to GHCR and the OIDC token Planton exchanges. For a service that deploys to staging, then to a protected production, it looks like this with example values (the build job is shortened):

```yaml
name: planton-deploy
on:
  push:
    branches:
      - 'main'
jobs:
  build:
    # ... pushes ghcr.io/<repository>:<sha> and outputs it by digest as `image`

  deploy-staging:
    name: 'Staging'
    needs: build
    runs-on: ubuntu-latest
    permissions:
      contents: read
      id-token: write
    env:
      PLANTON_API_ENDPOINT: planton.acme.example:443
    steps:
      - uses: actions/checkout@v4
      - name: Deploy with Planton
        uses: plantonhq/planton/actions/deploy@v0.6.44
        with:
          org: 'acme'
          audience: 'https://planton.acme.example'
          service: 'checkout-api'
          environment: 'staging'
          image: ${{ needs.build.outputs.image }}

  approve-production:
    name: 'Production · approval'
    needs: [build, deploy-staging]
    runs-on: ubuntu-latest
    permissions:
      contents: read
      id-token: write
    env:
      PLANTON_API_ENDPOINT: planton.acme.example:443
    outputs:
      state: ${{ steps.approval.outputs.state }}
      run: ${{ steps.approval.outputs.run }}
    steps:
      - uses: actions/checkout@v4
      - name: Ask Planton for approval
        id: approval
        uses: plantonhq/planton/actions/request-approval@v0.6.44
        with:
          org: 'acme'
          audience: 'https://planton.acme.example'
          service: 'checkout-api'
          environment: 'production'
          image: ${{ needs.build.outputs.image }}
          wait-for-approval: '2m'

  deploy-production:
    name: 'Production'
    needs: approve-production
    if: needs.approve-production.outputs.state == 'approved'
    runs-on: ubuntu-latest
    permissions:
      id-token: write
    env:
      PLANTON_API_ENDPOINT: planton.acme.example:443
    steps:
      - name: Follow the deploy in Planton
        uses: plantonhq/planton/actions/follow@v0.6.44
        with:
          org: 'acme'
          audience: 'https://planton.acme.example'
          run: ${{ needs.approve-production.outputs.run }}
```

- **`id-token: write`** lets each Planton job ask GitHub for the token it exchanges. Only the build job gets **`packages: write`**, to push the image.
- **The image travels by digest.** Every environment deploys the exact bytes the build pushed, and a re-run never picks up a tag that moved.
- **The actions are pinned** to the release of `plantonhq/planton` they were written for, never to a branch.
- **The trigger follows the trust and the service.** The file runs only on the branches and tags whose pushes deploy something, and never where the trust would refuse it.
- **No `concurrency` group.** Planton orders a service's pushes itself: an older push never overtakes a newer one, and a push that arrives while another deploys waits its turn. A group would let GitHub cancel a run Planton is holding.
- **Registering first.** When the workflow registers the service from a manifest, the first deploy carries `register: 'true'` and `service-file`. The manifest's repository is proven against the run's token, never taken as typed.

A stage that changes only by promotion is never in this file, because a push stops before it. The console writes a second file, `planton-promote.yml`, that a person starts from the Actions tab, choosing where to promote from and into. The [Deploy from GitHub Actions](/docs/ci-cd/deploy-from-github-actions) page and the [actions' READMEs](https://github.com/plantonhq/planton/tree/main/actions) cover every input.

## Approvals Without a Waiting Runner

A protected environment is two jobs. `Production · approval` asks Planton to deploy, which stops at the environment's approval, and listens for the decision for up to `wait-for-approval` (two minutes in the console's file):

- **Someone approves within the wait** in Planton, on the web or the desktop app. The job answers `approved`, `Production` follows the deploy until it is online, and your jobs after it run. One attempt, nothing skipped.
- **Nobody decides in time.** The job ends green with "Waiting for approval in Planton", and `Production` shows as skipped, so no runner waits for a person. When the decision comes, Planton re-runs `Production · approval` in the same workflow run, and its new attempt hears the decision.

```mermaid
sequenceDiagram
    participant Run as Your GitHub run
    participant Planton
    participant Ryan as Approver
    Run->>Planton: Production · approval asks to deploy
    Planton-->>Run: waits for approval
    Note over Run: the job waits up to 2 minutes, then ends green
    Ryan->>Planton: approves
    Planton->>Run: re-runs Production · approval
    Run->>Planton: asks again in the same run
    Planton-->>Run: approved
    Run->>Planton: Production follows the deploy to online
```

What the approval job answers:

| Answer | What happens next |
|---|---|
| `approved` | `Production` follows the deploy to online, then your jobs after it run |
| `rejected` | The job fails with the approver's reason |
| `superseded` | A newer push reached production first; the job fails naming that run |
| `cancelled` | Someone cancelled the run in Planton; the job fails naming who |

Worth knowing:

- **Planton continues the run when the service's GitHub connection can.** It must reach the repository and be allowed to re-run jobs: "Actions: Read and write" for a GitHub App. The service's **Ship from GitHub Actions** panel checks this before your first push, and the approval job says, when it ends, whether Planton will continue the run. When it can't, it says why, and someone re-runs the job after the decision.
- **The wait holds a runner.** It counts toward your Actions minutes and the job's `timeout-minutes`. Set `wait-for-approval: 0` if nobody watches your pushes: the job then ends as soon as it asks, and Planton's re-run does the rest.
- **A busy run is continued when it ends.** GitHub re-runs a job only in a finished run, so a decision that lands while your other jobs still run is acted on when the run ends.
- **A job is never re-run twice.** Planton re-runs the approval job only when GitHub shows it ended still waiting. If your tests skipped it, Planton says so instead of running past them.
- **The credential never approves.** Approvals, and the rule that nobody behind a deploy approves it (the workflow's actor among them, by their linked GitHub account), are Planton's, exactly as for any deploy.

## Pause and Remove

A trust's page shows the runs it started and what each shipped, when a workflow last used it, and its conditions. Two actions stop a trust, and both take effect at once:

- **Pause Trust** keeps the trust and refuses its runs until someone chooses **Resume Trust**. The pause asks why, and whoever resumes it reads the reason on the trust's page.
- **Remove Trust for** the repository (for example, **Remove Trust for acme/checkout-api**), in the page's **More** menu, deletes it. A provisioned service account goes with the last trust that uses it.

Either way, the credentials the trust already handed out stop working too, so a run in progress stops at its next call.

The repository a trust names never changes. To trust another repository, trust it separately.

## Refused Runs

A workflow Planton refuses gets one sentence, whatever the cause:

```
the presented token was not accepted by any workload identity binding in this organization
```

That's deliberate: the answer never tells a stranger's workflow whether the organization, a trust, or the repository exists. The real cause is recorded for the organization, one record per repository and reason, with how many runs it covers, the most recent run and its link, and what the run presented beside what the nearest trust expects:

| Cause | What it means |
|---|---|
| No trust names the repository | No trust in this organization names the repository, so its runs are refused. |
| Another branch or tag | A trust names the repository, but only for another branch or tag. |
| Another environment | A trust names the repository, but only for another GitHub environment. |
| Another audience | The run asked for a token meant for another address than the trust expects. |
| Trust paused | The trust that would admit the run is paused. |
| Service account missing | The trust matched, but the service account it acts as no longer exists. |

Only the people who manage access in the organization can read refusals, the same people who manage the trusts they explain. They read them:

- **in the console**: on **Trusted Workflows** and on each trust's page, each refusal with the change that fixes it. Runs refused from repositories no trust names are listed apart, with no one-click trust, because anyone can aim a signed token at any organization.
- **from the CLI**: `planton iam refusal list` (add `--trust <slug>` for one trust) and `planton iam refusal get <id>`.

## Where Trusted Workflows Work

- **GitHub's runners must reach your Planton.** The workflow exchanges its token at your Planton's public gRPC address. On hosted Planton that address is always published. A self-hosted install that publishes none says so on **Trusted Workflows**, and whoever runs the install can publish one.
- **Not on a laptop.** No CI runner can reach a Planton running on your own machine, so the local instance doesn't offer trusted workflows.
- **GitLab.** Trusts for gitlab.com projects are made and managed from the CLI.
