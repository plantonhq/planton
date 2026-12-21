# DigitalOceanAppAlertDestinations

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppAlertDestinations` -- described once here; every kind that holds it links to this page.

Email and Slack destinations for an alert. Both engines wire them, and the
provider applies them via a side-channel API call after the app spec is
saved -- but it never reads them back into state (provider defect at
v2.99.1, measured live 2026-09-16, unchanged through v2.101.1; tracked as
digitalocean/terraform-provider-digitalocean#1606). Consequences: a Terraform plan with
refresh proposes the destinations again on every run, and because any spec
diff is an App update, every apply triggers a new deployment; Pulumi shows
the same diff only after a refresh; an import never restores them. Until
the provider reads destinations back, set them on Pulumi stacks, or leave
them unset (DigitalOcean then notifies the team's default address) and
manage destinations in the control panel. Emails must be verified team
members or the API rejects the call.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `emails` | `[]string` |  |  |  |
| `slackWebhooks` | [`[]DigitalOceanAppSlackWebhook`](dev.planton.digitalocean.DigitalOceanAppSlackWebhook.md) |  |  |  |

## Field Details

### emails

`[]string`

### slackWebhooks

[`[]DigitalOceanAppSlackWebhook`](dev.planton.digitalocean.DigitalOceanAppSlackWebhook.md)

Its fields are described once, on the [[]DigitalOceanAppSlackWebhook](dev.planton.digitalocean.DigitalOceanAppSlackWebhook.md) page.

## Used By

- DigitalOceanApp
- DigitalOceanFunction
