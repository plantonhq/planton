# Planton Request Approval Action

Ask Planton to deploy (or promote) into a protected environment, wait a short while for the decision, then end. The job deploys up to the environment's approval gate and listens for the decision for up to `wait-for-approval` (2 minutes by default). Then it says where it stands and stops, so no runner waits long while a person decides. It pairs with [`follow`](../follow/README.md), which follows the deploy to online once the approval is given.

Your workflow run is the pipeline and Planton is a step in it. A protected environment is two jobs:

- **`<env> · approval`** runs this action. If someone approves in Planton while it waits, it answers `approved`. Otherwise it ends green with "Waiting for approval in Planton".
- **`<env>`** runs `follow`, only when this action's `state` output is `approved`. When the approval job ended still waiting, `<env>` shows as skipped, so the run ends green with no failure email.

**When the decision comes later, Planton continues your run.** Planton re-runs the `<env> · approval` job in the same workflow run (GitHub's "re-run a job and its dependent jobs"). The job's new attempt hears the decision: approved, and `<env>` follows the deploy to online; rejected, superseded by a newer push, or cancelled, and the job goes red with the reason. If your run is still busy with other jobs when the decision comes, Planton waits for it to end. The job's message says up front whether Planton will continue the run. Planton can when the service's GitHub connection reaches this repository and may re-run jobs ("Actions: Read and write" for a GitHub App); when it can't, the message says why, and someone re-runs the job after the decision instead.

The people who can approve, and the rule that nobody behind a deploy approves it (the workflow's actor among them), are Planton's, exactly as for any deploy.

Signing in needs no stored key: the CLI trades the job's own OIDC token for a short-lived Planton credential, scoped to the service this repository's token names. Set up the trust once in the console (**Organization Settings → Trusted Workflows**), which writes the whole workflow for you; the [deploy action's README](../deploy/README.md#one-time-setup-for-connected-mode-keyless-trust) explains the trust.

## Usage

```yaml
jobs:
  build:
    # ... pushes the image, outputs it as image ...

  approve-production:
    name: 'Production · approval'
    needs: build
    runs-on: ubuntu-latest
    permissions:
      contents: read    # Planton renders a kustomize service's tree from this checkout
      id-token: write   # lets the CLI ask GitHub for this job's OIDC token
    env:
      PLANTON_API_ENDPOINT: api.acme.example:443
    outputs:
      state: ${{ steps.approval.outputs.state }}
      run: ${{ steps.approval.outputs.run }}
    steps:
      - uses: actions/checkout@v4
      - id: approval
        uses: plantonhq/planton/actions/request-approval@main
        with:
          org: 'acme'
          audience: 'https://api.acme.example'
          service: 'checkout-api'
          environment: 'production'
          image: ${{ needs.build.outputs.image }}
          wait-for-approval: 2m

  deploy-production:
    name: 'Production'
    needs: approve-production
    if: needs.approve-production.outputs.state == 'approved'
    runs-on: ubuntu-latest
    permissions:
      id-token: write
    env:
      PLANTON_API_ENDPOINT: api.acme.example:443
    steps:
      - uses: plantonhq/planton/actions/follow@main
        with:
          org: 'acme'
          audience: 'https://api.acme.example'
          run: ${{ needs.approve-production.outputs.run }}
```

### Promoting

With `promote-from`, the action promotes instead of deploying: the deployment the source environment runs travels into `environment`, with the configuration it shipped with. That is how a person reaches an environment that changes only by promotion from their own CI. The console writes `.github/workflows/planton-promote.yml` for it, started from the Actions tab with a choice of where to promote from and into:

```yaml
      - id: approval
        uses: plantonhq/planton/actions/request-approval@main
        with:
          org: 'acme'
          audience: 'https://api.acme.example'
          service: 'checkout-api'
          environment: ${{ inputs.to }}
          promote-from: ${{ inputs.from }}
```

## Inputs

| Input | Required | Default | Description |
|---|---|---|---|
| `org` | yes | | Planton organization slug. |
| `audience` | yes | | The OIDC token audience — exactly the value your trust declares. |
| `service` | yes | | Service slug or id. |
| `environment` | yes | | The environment to deploy or promote into. |
| `image` | to deploy | | Container image reference (`host/path:tag@digest`). A promotion takes none. |
| `promote-from` | no | | Promote from this environment instead of deploying an image. |
| `wait-for-approval` | no | `2m` | How long the job waits at the approval for the decision (`90s`, `15m`; `0` ends at once). A decision in that time lets the run go on in this attempt. The wait holds the job's runner, so it counts toward your Actions minutes and the job's `timeout-minutes`. |
| `commit` | no | the run's commit | The commit the image was built from, when deploying. |
| `branch` | no | the run's branch or tag | The branch or tag the commit was pushed to, when deploying. |
| `register` | no | `false` | Apply the service manifest before deploying. Its declared repository is proven against this workflow's token. |
| `service-file` | no | `service.yaml` | Manifest path inside `working-directory`, used with `register: true`. |
| `working-directory` | no | `.` | A directory inside the repository's checkout, where the commands run. |
| `cli-version` | no | `latest` | Planton CLI version to install, checksum-verified before it runs. |

## Outputs

| Output | Description |
|---|---|
| `state` | What Planton answered for the environment. The step succeeds on `awaiting_approval` (still undecided when the wait ran out), `approved` (approved in the wait, or in the attempt Planton re-ran after the decision) and `online` (the environment needed no approval, and the deploy finished here). It fails on `rejected`, `superseded`, `cancelled` and `failed`. |
| `run` | The delivery run (`svcpipe_...`): what `follow` follows. |
| `reason` | Why the run stopped, in Planton's words: the approver's reason, the newer run that superseded it, or who cancelled it. |

## Behavior worth knowing

- **A re-run joins the same run.** Planton finds the run by this workflow run, so re-running the job, by Planton or by hand, never starts a second deploy. A rejected run answers `rejected` with the approver's reason, a superseded one names the newer run, and a run cancelled at the gate answers `cancelled`.
- **Planton re-runs the job only when it stopped waiting before the decision.** It reads the job's own "Waiting for approval in Planton" notice on GitHub, so a job that already heard the decision is never re-run. A job your tests skipped is never re-run past them: the run in Planton says to re-run it once they pass.
- **A newer push wins at the gate.** When a newer push reaches the approval first, the older push's run is superseded, and its approval job says so.
- **Pushes take turns.** An older push never overtakes a newer one, and a push that arrives while another is deploying waits its turn. Give Planton's jobs no `concurrency` group: GitHub would cancel a run Planton is holding in line.
- **The wait is yours to set.** `2m` suits a team that watches its pushes; `0` ends at once and leaves the rest to Planton's re-run. The deploy itself runs in Planton, which keeps it moving after the approval whatever the job does; the re-run is what brings the result back into your workflow.
- **Runners**: Linux and macOS, x64 and arm64, with `jq` (GitHub's hosted runners carry it).
