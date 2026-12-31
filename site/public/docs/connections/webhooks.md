---
title: "Webhooks"
description: "Send Planton's events to an HTTPS endpoint your team runs, signed to Standard Webhooks and retried for about three days"
icon: connect
order: 66
tags:
  - Connect
  - Webhooks
  - Notifications
---

# Webhooks

A notification route tells people, in a channel they read. A webhook tells machines. Your team's systems want to know the moment a service reaches production, a stack run fails, or a change waits for approval and is decided, so they can mark a deploy in your observability tool, open and close a change record, or start your smoke tests.

A webhook sends your organization's events to an HTTPS endpoint you run. Every delivery is signed to the [Standard Webhooks](https://www.standardwebhooks.com/) specification, retried for about three days, and visible in Planton with the endpoint's answer.

```mermaid
flowchart LR
  A["A run, deploy, stack run,<br/>infra job or approval"] --> P["Planton"]
  P -- "signed delivery" --> E["Your endpoint"]
  E -- "2xx" --> P
  P -. "retry on failure" .-> E
  E --> D["Datadog, ServiceNow,<br/>your release bot"]
```

## Add a webhook

Open **Organization Settings**, then **Webhooks**, then **Add Webhook**.

1. **Name** the webhook.
2. **Endpoint URL:** the `https://` address Planton sends to. On Planton Desktop, a receiver on your own computer can use plain `http://localhost`. An address often carries a token, so Planton keeps it in a new organization secret, named after the webhook, and the webhook names that secret. **Use an Existing Secret** picks one you already keep.
3. **Events:** pick what it sends, by group: service runs, deploys, stack runs, infra jobs and approvals.
4. **Environments:** every environment (including ones created later), or the ones you pick.
5. Choose **Create Webhook**.

The webhook's page opens. Reveal its signing secret, give it to your receiver, and choose **Send Test**. The test delivery shows at once with the endpoint's status code, how long it took, and the first part of its answer.

A webhook sends only what the person who last saved it may read. Event groups you can't read are shut on the form, with what they take.

### From the CLI or a manifest

Keep the endpoint's URL in an organization secret, then apply the webhook:

```yaml
apiVersion: notification.planton.ai/v1alpha1
kind: Webhook
metadata:
  org: acme
  slug: release-bot
spec:
  url:
    secret: release-bot-webhook-url
  events:
    - service.deployed
    - approval.requested
    - approval.decided
  environments:
    - prod
  description: Deploy markers for Datadog through the release bot
```

```bash
planton apply -f webhook.yaml
planton webhook test release-bot
planton webhook reveal-secret release-bot --reveal
```

## The events

| Event | When |
|---|---|
| `service.run.started`, `.succeeded`, `.failed`, `.cancelled` | A service run's lifecycle |
| `service.deployed` | Once per environment a run deployed to, previews included |
| `infra_stack.run.started`, `.succeeded`, `.failed`, `.cancelled` | A stack run (an apply or an undeploy) |
| `infra_job.succeeded`, `.failed` | An infra job no stack run started |
| `approval.requested` | Something waits for a person: a service gate, a stack review or step, an infra job held by a protected environment or a monthly limit |
| `approval.decided` | Approved or rejected; a stack review can also lapse or be withdrawn |
| `webhook.test` | **Send Test** only |

The body is the event as JSON: its id (`data.event_id`, the same for every webhook that receives it), the organization, the environment, what it is about, who did it, a link to it in Planton, and the details for its type. An event that belongs to no environment reaches only webhooks that list no environments.

## Verify a delivery

Each delivery carries three headers:

| Header | What it holds |
|---|---|
| `webhook-id` | The delivery's id, the same on every retry and redelivery. Use it, or `data.event_id`, to drop duplicates. |
| `webhook-timestamp` | When it was signed, in Unix seconds. Refuse one older than a few minutes. |
| `webhook-signature` | `v1,` and a base64 HMAC-SHA256 of `<webhook-id>.<webhook-timestamp>.<body>`, keyed with the base64-decoded bytes after `whsec_` in your signing secret. During a rotation it carries two signatures, space-separated: accept either. |

The Standard Webhooks libraries verify all three in one call:

```javascript
import { Webhook } from "standardwebhooks";

const wh = new Webhook(process.env.PLANTON_WEBHOOK_SECRET); // whsec_…
const event = wh.verify(rawBody, {
  "webhook-id": req.headers["webhook-id"],
  "webhook-timestamp": req.headers["webhook-timestamp"],
  "webhook-signature": req.headers["webhook-signature"],
});
```

Answer with a `2xx` quickly and do the work after: Planton waits 15 seconds for an answer.

## Deliveries, retries and stops

Every delivery and every attempt is kept for 30 days on the webhook's page: its status, how long the endpoint took, whose fault a failure was, and the first 4 KB of the answer. Open one to see each attempt and the body Planton sent, and choose **Redeliver** to send it again.

- **Retries:** after a failed attempt, Planton waits 1 minute, 5 minutes, 30 minutes, 2 hours, 5 hours, 10 hours, 10 hours, 24 hours and 24 hours.
- **Redirects** are never followed.
- **Addresses:** an address is `https://`. Hosted and self-hosted Planton call public addresses only. Planton Desktop also calls private and loopback addresses, and plain `http://` when the address is your computer's own loopback (`http://localhost:3000/hooks`), so a receiver you're building needs no TLS. Link-local and cloud metadata addresses are refused everywhere. The address is checked when the webhook is saved and again before every attempt.
- **Withheld:** a delivery is held back without trying when the person who last saved the webhook can no longer read the event, when the webhook is paused or stopped, or when it waited more than four days. Its reason says which.

```mermaid
stateDiagram-v2
  [*] --> Waiting
  Waiting --> Delivered: 2xx
  Waiting --> Retrying: failed attempt
  Retrying --> Delivered: 2xx
  Retrying --> Stopped: tenth failed attempt, or 410 Gone
  Stopped --> Waiting: Resume (after a test the endpoint accepts)
```

Planton stops a webhook when its endpoint answers `410 Gone`, or when one delivery fails its tenth attempt, about three days in. The person who last saved it and the organization's owners are told. Fix the receiver, then choose **Resume**: Planton sends a test first and starts the webhook only if the endpoint accepts it. **Redeliver Since** sends every delivery that failed or was withheld since a time with the original `webhook-id`, so your receiver drops what it already has.

```bash
planton webhook deliveries release-bot --state failed --since 24h
planton webhook resume release-bot
planton webhook redeliver release-bot --failed-since 24h
```

## Rotate the signing secret

On the webhook's page, open **More**, then **Rotate Signing Secret** (or `planton webhook rotate-secret release-bot`). The previous secret keeps signing beside the new one for 24 hours, then stops, so your receiver can switch without missing a delivery. **Reveal Signing Secret** shows both while the old one still signs. Each reveal is recorded in the secret's access history.

## Pause, change and delete

- **Pause** stops deliveries and keeps no new events; **Resume** starts again from the next event.
- **Change Address** keeps the new address in a new secret and points the webhook at it. While a webhook names a secret, Planton refuses to change or delete that secret.
- **Delete** removes the webhook and its signing secrets; deliveries still waiting are withheld. Its address secret goes too when Planton's console made it and you leave **Also delete** checked.

## Who can do what

| Action | Who |
|---|---|
| Add, change, test, pause, resume, redeliver, rotate or delete a webhook | Owners and Infrastructure Admins |
| Reveal the signing secret | Owners and Infrastructure Admins |
| Read webhooks and their deliveries | Owners and Infrastructure Admins (members don't) |

Saving a webhook also needs reading the secret its address is kept in, and reading the records of every event it subscribes to in the environments it names. Planton's staff never reach webhooks.

## What webhooks don't do

- **They never decide.** A webhook tells your systems what happened; approvals stay with people in Planton.
- **They don't send history.** A webhook hears events from the moment it subscribes.

## Related Documentation

- [Messaging](/docs/connections/messaging) — Route Planton's failure and approval notices to your team's Slack channels
- [Managing Secrets](/docs/secrets/managing-secrets) — Where your endpoint's address and signing secret are kept
