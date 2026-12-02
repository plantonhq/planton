# Planton Request Approval Action

Ask Planton to deploy (or promote) into a protected environment, then end. The job deploys up to the environment's approval gate, says where it stands, and stops: no runner waits while a person decides. It pairs with [`follow`](../follow/README.md), which follows the deploy to online once the approval is given.

Your workflow run is the pipeline and Planton is a step in it. A protected environment is two jobs:

- **`<env> · approval`** runs this action. The first attempt ends green in seconds with "Waiting for approval in Planton".
- **`<env>`** runs `follow`, only when this action's `state` output is `approved`. On the first attempt it shows as skipped, so the run ends green with no failure email.

After someone approves in Planton, re-run the `<env> · approval` job. Planton finds the run this workflow run already started, the job answers `approved`, and `<env>` follows the deploy to online. The people who can approve, and the rule that the person who started a deploy cannot approve it, are Planton's, exactly as for any deploy.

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
| `commit` | no | the run's commit | The commit the image was built from, when deploying. |
| `branch` | no | the run's branch or tag | The branch or tag the commit was pushed to, when deploying. |
| `register` | no | `false` | Apply the service manifest before deploying. Its declared repository is proven against this workflow's token. |
| `service-file` | no | `service.yaml` | Manifest path inside `working-directory`, used with `register: true`. |
| `working-directory` | no | `.` | A directory inside the repository's checkout, where the commands run. |
| `cli-version` | no | `latest` | Planton CLI version to install, checksum-verified before it runs. |

## Outputs

| Output | Description |
|---|---|
| `state` | What Planton answered for the environment. The step succeeds on `awaiting_approval` (the first attempt), `approved` (a re-run after the approval) and `online` (the environment needed no approval, and the deploy finished here). It fails on `rejected`, `superseded` and `failed`. |
| `run` | The delivery run (`svcpipe_...`): what `follow` follows. |
| `reason` | Why the run stopped, in Planton's words: the approver's reason, or the newer run that superseded it. |

## Behavior worth knowing

- **A re-run joins the same run.** Planton finds the run by this workflow run, so re-running the job never starts a second deploy. A rejected run answers `rejected` with the approver's reason, and a superseded one names the newer run.
- **A newer push wins at the gate.** When a newer push reaches the approval first, the older push's run is superseded, and re-running its approval job says so.
- **Pushes take turns.** An older push never overtakes a newer one, and a push that arrives while another is deploying waits its turn. Give Planton's jobs no `concurrency` group: GitHub would cancel a run Planton is holding in line.
- **No waiting, no idle runner.** The job ends as soon as the run reaches the gate. The deploy itself runs in Planton, which keeps it moving after the approval whether or not anyone re-runs the job; the re-run is what brings the result back into your workflow.
- **Runners**: Linux and macOS, x64 and arm64, with `jq` (GitHub's hosted runners carry it).
