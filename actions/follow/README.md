# Planton Follow Action

Follow a Planton delivery run to its end, and fail the job unless every environment it deployed verifiably came online. It is the second job of a protected environment's pair: [`request-approval`](../request-approval/README.md) asks Planton and ends, and this action follows the run once the approval job answers `approved`.

Signing in needs no stored key: the CLI trades the job's own OIDC token for a short-lived Planton credential, and trades again before it expires, so a long rollout never outlives its sign-in.

## Usage

```yaml
  deploy-production:
    name: 'Production'
    needs: approve-production
    if: needs.approve-production.outputs.state == 'approved'
    runs-on: ubuntu-latest
    permissions:
      id-token: write   # lets the CLI ask GitHub for this job's OIDC token
    env:
      PLANTON_API_ENDPOINT: api.acme.example:443
    steps:
      - uses: plantonhq/planton/actions/follow@main
        with:
          org: 'acme'
          audience: 'https://api.acme.example'
          run: ${{ needs.approve-production.outputs.run }}
```

The job needs no checkout: the run already holds everything it deploys.

## Inputs

| Input | Required | Default | Description |
|---|---|---|---|
| `run` | yes | | The delivery run to follow (`svcpipe_...`): `request-approval`'s `run` output. |
| `org` | yes | | Planton organization slug. |
| `audience` | yes | | The OIDC token audience — exactly the value your trust declares. |
| `cli-version` | no | `latest` | Planton CLI version to install, checksum-verified before it runs. |

## Outputs

| Output | Description |
|---|---|
| `state` | How the run ended: `online` (the step succeeded), or `rejected`, `superseded`, `cancelled` or `failed`. |
| `reason` | Why the run did not come online, in Planton's words. |

## What makes the job red

- The **run failed** (a resource failed to apply) → the job fails with the failed resources named.
- The run succeeded but **rollout verification reported `failed`** for an environment it deployed → the job fails with each failed check and the provider's own words.
- The run was **rejected**, **superseded** or **cancelled** → the job fails with the approver's reason, the newer run, or who cancelled it.

Verification that is honestly **unverifiable** (no declared endpoint, no runner to probe from) passes with a note.
