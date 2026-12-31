---
title: Webhooks -- Planton's Events at the Team's Own Endpoint
description: How an organization sends Planton's events (service runs, deploys, stack runs, infra jobs, approvals) to an HTTPS endpoint it runs -- a release bot, a relay into Datadog or ServiceNow, its own scripts -- signed to the Standard Webhooks specification and retried for about three days; the Webhook manifest and the secret its address is kept in, `planton apply` and `planton webhook test|deliveries|redeliver|pause|resume|rotate-secret|reveal-secret`, the MCP tools (`apply_webhook`, `send_webhook_test`, `list_webhook_deliveries` and their siblings), verifying a signature, why a delivery failed and its fix, and who may do what. Read when a person asks to send Planton's events to their own system, to mark deploys in an observability tool, why their endpoint got nothing, or how to stop a webhook.
---

# Webhooks

Read this when someone says "send our deploys to our release bot", "mark prod deploys in Datadog", "open a change record when a stack run waits for approval", "why didn't our endpoint get the event", or "stop that webhook". The person's own screen is **Organization Settings → Webhooks**; this file is the agent's version, with the reasons.

## The doctrine in one sentence

A webhook sends the organization's events to an endpoint the team runs, signed so the receiver can trust them, retried until they land, and every delivery visible in Planton; it sends only what the person who last saved it may read, and it never decides anything in Planton.

## What it is

- **A webhook** (`Webhook`, `notification.planton.ai/v1alpha1`) names an HTTPS endpoint, the events it subscribes to, and optionally the environments it covers. No environments means every environment, including ones made later.
- **The events:** `service.run.started`, `.succeeded`, `.failed`, `.cancelled`; `service.deployed` (once per environment a run deployed to, previews included); `infra_stack.run.started`, `.succeeded`, `.failed`, `.cancelled`; `infra_job.succeeded`, `.failed` (an infra job no stack run started); `approval.requested` and `approval.decided`. Send Test sends `webhook.test`, which is never subscribed to.
- **The body** is the event as JSON (snake_case): its id (`data.event_id`, the same for every webhook that receives it), organization, environment, subject, actor, a console link, and one detail object for its type.
- **The address is a secret.** An endpoint's URL often carries a token, so it lives in an organization secret and the webhook names it in `spec.url`. While a webhook names that secret, Planton refuses to change or delete it; to send somewhere else, point the webhook at another secret.
- **The signing secret** (`whsec_…`) is minted by Planton when the webhook is created, kept in a secret of its own, and never shown to an agent.

## Before you act: what to tell the person

Say what will happen, then ask for the yes; narrate as you go; say the result after.

- **What it will send:** the events they pick, from the environments they pick, to the address they give, only what the person saving it may read. A refused event is withheld with the reason, never sent.
- **Who can see it:** Owners and Infrastructure Admins manage webhooks and read their deliveries. Members don't read them.
- **How to undo it:** pause it (nothing is sent and nothing is kept until it resumes), or delete it.
- **Saving makes them the sender.** Any save (create, edit, pause, resume from pause) makes the person who saves it the one the webhook sends as, so what it may carry follows their access. When you save it with the person's sign-in, they are the sender, and its history names you beside them.

## Setting one up: the loop

Every command takes `--org <org>` when `planton context get` says no context is set; the examples below assume a context.

**What the person's words mean:** "deploys" is `service.deployed`; "failed runs" or "failures" is `service.run.failed`; "stack runs" and "infra jobs" are their own events. If a person says "deploys" and the organization runs infrastructure through stacks too, ask whether they also mean `infra_stack.run.succeeded`.

1. **Get the endpoint's URL from the person.** It must be `https://`, with one exception: on Planton Desktop a receiver on the person's own computer may be plain `http://localhost` (or `127.0.0.1`, `[::1]`). Hosted and self-hosted Planton call public addresses only; Planton Desktop also calls private and loopback addresses. Redirects are never followed.
2. **Show everything and ask for one yes:** the secret that will hold the address (name it `<webhook>-webhook-url`, as the console does), the webhook's name, its events, its environments (none = every environment), and that the person becomes the one it sends as. One yes covers the secret and the webhook.
3. **Keep the URL in a secret.** Pipe it in, so a URL holding a token never sits in a command line or its output: `printf '%s' "$URL" | planton secret set release-bot-webhook-url --string` (or `apply_secret`). Never put the URL in the webhook itself.
4. **Apply the webhook.** `apply_webhook`, or `planton apply -f webhook.yaml`. Give it a `name` and a `slug`: the CLI reads a webhook back by its name.

```yaml
apiVersion: notification.planton.ai/v1alpha1
kind: Webhook
metadata:
  org: acme
  name: release-bot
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

5. **Read it back:** `planton get Webhook release-bot` (or `get_webhook`) shows what was saved.
6. **Hand the signing secret over through a person, before the test.** The receiver needs it to verify signatures. The person reveals it in **Organization Settings → Webhooks → release-bot → Reveal Signing Secret**, or with `planton webhook reveal-secret release-bot --reveal` in their own terminal. Every reveal is recorded in the secret's access history. Never ask for the value and never print it. Never read the secret Planton keeps it in (`<webhook>-webhook-signing-secret`) with `planton secret get --reveal` either: it is the person's to hand over.
7. **Send a test.** `send_webhook_test`, or `planton webhook test release-bot`; asking you to prove it works is the yes for it. It answers with what the endpoint did: its status code, how long it took, and the first 4 KB of its answer. A `401` or `403` means the receiver checks signatures and doesn't have the current secret yet. A `2xx` from a receiver that was never given the secret means it doesn't check signatures: tell the person.
8. **Say the result, and what the test does not prove:** the webhook, the test's outcome, and that matching events now arrive. The test proves Planton reaches the endpoint and the endpoint accepts; the first real event is proven by `planton webhook deliveries release-bot` after the next matching run. When nothing has run yet, say so.

## Verifying a delivery (for the receiver's code)

Each delivery carries three headers, per [Standard Webhooks](https://www.standardwebhooks.com/):

| Header | What it holds |
|---|---|
| `webhook-id` | The delivery's id (`whd_…`), the same on every retry and redelivery: de-duplicate on it, or on `data.event_id` |
| `webhook-timestamp` | When it was signed, in Unix seconds: refuse one older than a few minutes |
| `webhook-signature` | `v1,<base64>`: HMAC-SHA256, keyed with the base64-decoded bytes after `whsec_`, over `<webhook-id>.<webhook-timestamp>.<body>`. During a rotation it carries two signatures, space-separated, current first: accept either |

The Standard Webhooks libraries (JavaScript, Python, Go, Java, Ruby, PHP, Rust and more) verify all three in one call. Answer `2xx` quickly and do the work after.

## When a delivery fails

`list_webhook_deliveries` (or `planton webhook deliveries release-bot --state failed`) lists them; `get_webhook_delivery` (or `planton webhook deliveries release-bot <whd_…>`) shows every attempt: its status, latency, whose fault it was and the endpoint's answer.

| What happened | What it means | Fix |
|---|---|---|
| `4xx` or `5xx`, the endpoint's fault | Retried after 1m, 5m, 30m, 2h, 5h, 10h, 10h, 24h and 24h | Fix the receiver; a waiting delivery lands on its next try |
| `401` or `403` | Almost always the signature check | The receiver's signing secret is wrong or stale; the person reveals the current one |
| Timeout | No answer within 15 seconds | Answer first, work after |
| Redirect | Planton never follows one | Use the final address |
| Address refused | The address resolves to a network this Planton never calls | A public address on hosted Planton |
| Withheld | Held back without trying: the saver can no longer read the event, the webhook is paused or stopped, or it waited past four days | The withheld reason says which |
| Planton's fault | Planton couldn't read the webhook's secrets or lost track of an attempt | It tries again by itself; never stops the webhook |

**Planton stops a webhook** when its endpoint answers `410 Gone`, or when one delivery fails its tenth try (about three days). The person who last saved it and the Owners are told. Then:

1. Fix the receiver.
2. Resume: `resume_webhook`, or `planton webhook resume release-bot`. It sends a test first and starts the webhook only if the endpoint accepts.
3. Send what was missed. The webhook's health counts it (`failed_unsent` and `withheld_unsent`, the line `Never Sent` in `planton webhook deliveries release-bot`), counted exactly as redelivering chooses. Send it with `redeliver_failed_webhook_deliveries` with a time, or `planton webhook redeliver release-bot --failed-since 6h`. Each goes again with its original `webhook-id`, so the receiver drops what it already has. A delivery withheld because the saver may not read its record is withheld again.

A single delivery goes again with `redeliver_webhook_delivery`, or `planton webhook redeliver release-bot <whd_…>`.

## Changing and stopping it

- **Pause:** `pause_webhook`, or `planton webhook pause release-bot`. Nothing is delivered and nothing new is kept; resuming starts again from the next event.
- **Rotate the signing secret:** `rotate_webhook_signing_secret`, or `planton webhook rotate-secret release-bot`, on the person's yes. The previous secret keeps signing beside the new one for 24 hours, then stops, so the receiver can switch without a gap.
- **Send somewhere else:** keep the new URL in a new secret, then apply the webhook naming it.
- **Delete:** `delete_webhook`, or `planton delete Webhook release-bot`, on the person's yes. Its signing secrets go with it and deliveries still waiting are withheld; the secret holding its address is the organization's and stays.

## Who may do what

- Owners and Infrastructure Admins create, change, test, redeliver, pause, resume and delete webhooks, and reveal the signing secret.
- Saving also needs reading the address's secret, and reading every subscribed event's records in every environment the webhook names.
- Members don't read webhooks. Planton's staff never reach them.

A refusal names what it takes; tell the person, never retry around it.

## Objections, answered with facts

- **"Can someone fake an event?"** Not without the signing secret: every delivery is signed, and the receiver checks it.
- **"Will it leak runs people can't see?"** No. It sends only what the person who last saved it may read, checked again before every attempt.
- **"Can our endpoint approve things in Planton?"** No. A webhook only tells; approvals stay with people in Planton.
- **"What if our endpoint is down for a day?"** Each delivery is retried for about three days, and anything missed can be sent again.
- **"Where's our URL kept?"** In the organization's secret store, read by Planton's server when it sends.
