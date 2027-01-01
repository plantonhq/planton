---
title: Pub/Sub Topics and Subscriptions Through Planton
description: A Pub/Sub topic or subscription Planton deployed (a GcpPubSubTopic or GcpPubSubSubscription component), read without a Google Cloud login. Covers whether a subscription's subscribers keep up (Dead Lettering Isn't Working, Dead Letters Are Being Lost, Push Endpoint Refusing, Dead Lettering, No Subscriber Connected, Falling Behind, At Least One Message Stuck, Keeping Up, Idle), its unacked messages and oldest unacked message with each reading's age, Google's delivery health, the dead-letter topic with the Pub/Sub service agent's two grants checked, a push endpoint's refusals by Google's code, a topic's subscriptions and publishers, Cloud Monitoring's lines, the settings beside Planton's record, reading a dead-letter topic's messages (inspect, which gives every message back), pulling, giving back and acknowledging messages (the person's acts, never an agent's), the Access Log, the MCP tools, who may do what, and what a refusal means. Read when someone asks whether messages are piling up, why a message keeps coming back, why nothing reaches the dead-letter topic, what the dead letters say, to acknowledge a poison message, why a push subscription gets 403s, or who reads a topic.
---

# Pub/Sub Topics and Subscriptions Through Planton

A person asks whether the subscribers keep up with their subscription, why one message keeps coming back, why nothing lands in the dead-letter topic, or what the dead letters say. Planton answers without a Google Cloud login: through `planton pubsub` on the CLI arm, through the platform's Pub/Sub tools on the platform-tools arm. Each read and act is judged in the component's environment and written to the organization's Access Log before Google is asked. A coding agent reads a dead-letter topic's messages through `planton pubsub inspect` only; pulling, giving back and acknowledging messages are the person's. Nothing here publishes a message. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name it once

- By its full name, as `gcloud pubsub` prints it: `planton pubsub subscription projects/acme-prod/subscriptions/orders-worker`, `planton pubsub topic projects/acme-prod/topics/orders`. Planton finds the component whose last deploy recorded it.
- By the component: `-r GcpPubSubSubscription/<slug> --env <env>` or `-r GcpPubSubTopic/<slug> --env <env>`, or the whole `-r <org>/<env>/<Kind>/<slug>`. In a script, write the whole form.

On the platform-tools arm, `find_pubsub_resources` lists the topics and subscriptions Planton deployed that the person may see; `get_pubsub_subscription` and `get_pubsub_topic` take `org`, `env` and `slug`, and `part` (overview, metrics with `range`, or settings). No MCP tool returns a message: messages are read through the CLI.

A component not deployed yet or torn down is said so, and Google isn't asked. A topic or subscription deleted outside Planton, made again without Planton's label, or carrying another component's label is said so too: only what the component deployed is shown.

## Are the subscribers keeping up?

```bash
planton pubsub subscription projects/acme-prod/subscriptions/orders-worker
```

One verdict leads, worst first:

- **Dead Lettering Isn't Working:** the subscription has a dead-letter topic, but Pub/Sub's service agent can't move messages there. It needs Subscriber on the subscription and Publisher on the dead-letter topic. Without them Pub/Sub keeps counting delivery attempts past the limit and moves nothing. The answer names the account and the grant, and the card reads "no grant found on the subscription or its project". A grant on a folder or the organization can't be seen from here, so never say the agent lacks it.
- **Dead Letters Are Being Lost:** the dead-letter topic has no subscription, so anything moved there is dropped.
- **Push Endpoint Refusing · 403** (or the code the endpoint answered): the push endpoint refused pushes in the last 15 reported minutes. For a Cloud Run service Planton deployed that answered 403 to a subscription that sends no token, it says the service doesn't allow unauthenticated calls. The subscription itself still reads `ACTIVE`, so only this verdict shows it.
- **Dead Lettering:** Pub/Sub moved messages to the dead-letter topic in the last 5 reported minutes.
- **No Subscriber Connected:** no streaming pull or ack reported. Start the service that pulls from the subscription; Pub/Sub can't name it.
- **Falling Behind:** unacked messages and the oldest have both risen while a streaming pull is open. The subscribers ack slower than messages arrive: add instances or raise their flow-control limit.
- **At Least One Message Stuck:** the oldest unacked message keeps aging while the count holds. The subscriber's logs or traces show what it does with it; a client library can keep extending a message's lease, so it may never fail or reach the dead-letter topic.
- **Keeping Up**, **Idle**, or **Can't Judge**, which never reads healthy.

None of these sends the person to Pull: a pull can't show a held ordering key and spends delivery attempts on a stuck message.

Below it: the unacked messages and the oldest of them, publish against ack, and Google's own 10-minute delivery health, each with how old it is. Cloud Monitoring reports Pub/Sub a few minutes late, so say "250 unacked, 2 minutes ago", and a minute not reported yet is never zero. A quiet subscription commonly reads Utilization not met in Google's delivery health; that is Google's word, not a fault. Then how it delivers, its topic, its dead-letter topic with both grants and what reads it, and a push endpoint's answers by code. A subscription detached outside Planton, one whose topic was deleted, and one that will expire after a quiet week are each said.

## A topic's subscriptions and publishers

```bash
planton pubsub topic projects/acme-prod/topics/orders
```

Every subscription Pub/Sub lists on the topic, each with its delivery type, verdict and backlog. One Planton didn't deploy (made outside Planton, or by a Google service such as Eventarc) is listed and never judged. A topic with no subscription says Pub/Sub drops what's published. It also names the subscriptions whose dead-letter topic it is, and the Planton components that publish to it. Publishers outside Planton aren't guessed.

## What the dead letters say: inspect

Pub/Sub has no read that leaves a message alone. Every pull hides the message from the subscribers while it is held and, on a subscription with a dead-letter policy, counts a delivery attempt, so a careless look can dead-letter a message no subscriber ever saw. Planton reads messages two ways, and which one a subscription takes is the server's call, judged live.

**Inspect** reads the subscription that reads a dead-letter topic, when nothing acts on it, and gives every message back before it answers:

```bash
planton pubsub inspect projects/acme-prod/subscriptions/orders-dead-read
planton pubsub inspect -r GcpPubSubSubscription/orders-dead-read --env prod --max 50 -o json
```

- **What it shows:** up to 50 messages (`--max`, 10 when left out), each with its id, publish time, size, ordering key, attributes and data, and where a dead letter came from: the subscription that moved it, the delivery attempts it reached there, and when it was first published. A dead letter has a new message ID and publish time, so quote the original's from its source. JSON is pretty-printed, bytes that aren't text are said as base64, and data over 48 KiB is cut with its full size said.
- **Nothing is held, and nothing moves.** A second look may show some of the same messages. Pub/Sub gives no count a look can trust, so never say "that's all".
- **Nothing acts on it** means: no dead-letter policy of its own, no push endpoint, no streaming pull open, and no ack in the last 24 hours. Cloud Monitoring reports these a few minutes late. On any other subscription Planton refuses the look, naming what acts on it, and points to a pull, which is the person's.
- **Who:** Pub/Sub Reader or a Developer seat in the subscription's environment; a protected environment doesn't stop it. A coding agent inspects wherever its person may, through the CLI only.
- **The data is the person's.** Read it for the question in front of you, quote only what answers it, and never copy messages into a file, an issue or a chat beyond that. An attribute whose name says it holds a credential shows only that it is set, its length and a fingerprint.

## Taking messages: pull, give back and ack are the person's

**Pull** takes up to 10 messages and holds them from the subscription's subscribers for 60 seconds, whatever the ack deadline. A coding agent never pulls, gives back or acknowledges a subscription's messages: the server refuses it, whatever role its person holds. When a pull is what the person needs (to read a subscription something reads, or to acknowledge a poison message), say what it costs and hand them the command:

```bash
planton pubsub pull -r GcpPubSubSubscription/orders-worker --env prod --max 1 --ack --reason "Poison order o-1042, fixed upstream"
```

- **It asks first, with the cost in this subscription's numbers:** "Each message you pull is a delivery attempt. After 5, Pub/Sub moves it to orders-dead. Messages you pull are hidden from its subscribers until you give them back." On an ordered subscription: "Your subscribers get nothing more for these ordering keys until you give them back." When nothing reads the dead-letter topic, it says a message moved there is lost.
- **Each message shows "Delivery attempt 3 of 5"**, and at the last attempt "Giving it back moves it to the dead-letter topic".
- **It prints, then gives every message back.** With `--ack`, a second question lists each message by id, and they are acknowledged instead: Pub/Sub never sends them again. An ack is also a card in Organization Activity.
- **Inside the hold only.** After it, Pub/Sub answers an ack "success" and acknowledges nothing, so Planton refuses with **The Pull's Hold Ended** and acknowledges nothing.
- **A subscription that writes to BigQuery, Cloud Storage or Bigtable can't be pulled**; Planton says so and pulls nothing.
- **Who:** Pub/Sub Editor or a Developer seat in the subscription's environment. In a protected environment only a grant made on that environment reaches it, and it asks why (`--reason`).
- With no terminal the command refuses and shows the command with `--yes` added; `--yes` is the person's yes ahead of time, never the agent's.

## Metrics

```bash
planton pubsub metrics projects/acme-prod/subscriptions/orders-worker --range 6h
```

`--range 1h|6h|1d|7d` (1h by default). For a subscription: the backlog, the flow (published, acked, expired ack deadlines), what moved to the dead-letter topic, a push endpoint's requests by response class, open streaming pulls, and Google's delivery health criterion by criterion. For a topic: what is published to it. Points are a minute apart and a few minutes behind. A line with nothing reported says No data, never zero.

## Settings

```bash
planton pubsub settings projects/acme-prod/subscriptions/orders-worker
```

Each setting Pub/Sub applies (delivery type, push endpoint, acknowledgement deadline, retention, retained acknowledged messages, expiration, filter, ordering, exactly-once delivery, dead-letter topic and attempts, retry policy; a topic's retention, encryption key, storage policy and schema) beside Planton's record: as recorded, differs (with Planton's value), or Google's default. Whether the component drifted has one judge, its own drift check, carried as it found it. A subscription detached outside Planton reads In Sync there; its Overview says it is detached, and replacing the component makes it again. Every change goes through the component and a deploy.

## Who may do what

Three acts, each its own permission, held in the component's environment:

| Act | Who, by default | In a protected environment |
|---|---|---|
| Look (verdict, backlog, dead-letter setup, topic, metrics, settings) | Pub/Sub Observer, Pub/Sub Reader, Pub/Sub Editor, Developer, Organization Owner, Infrastructure Admin, Auditor, Release Approver | As anywhere |
| Inspect a dead-letter topic's reader | Pub/Sub Reader, Pub/Sub Editor, Developer, Organization Owner | As anywhere |
| Pull, and keep holding, give back or acknowledge what the pull holds | Pub/Sub Editor, Developer, Organization Owner | Only a grant made on that environment, and it asks why (`--reason`) |

**A coding agent** looks and inspects wherever its holder may, and never pulls, gives back or acknowledges. Tell the person before trying when you expect a refusal. Granting a role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant pubsub-observer --to priya@acme.com --env prod
planton grant pubsub-reader --to leo@acme.com --env prod
planton grant pubsub-editor --to leo@acme.com --env staging
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton pubsub access-log projects/acme-prod/subscriptions/orders-worker --since 168h
```

Every look and act is a line in the organization's Access Log before Google is asked, with who (and whether a coding agent acted), the act, the subscription or topic, the project, the connection, and how it ended. An inspect, pull, keep holding, give-back or ack names its messages by id with their delivery attempts and sizes, how many Pub/Sub read, pulled, held, gave back or acknowledged, and the reason; never a message's data, an attribute's value or an ack id. `--act look|inspect|pull|keep-holding|give-back|ack` narrows to one act (`planton pubsub access-log --act ack` answers who acknowledged messages). An act whose line can't be written doesn't happen. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## The platform-tools arm

| Tool | What it answers |
|---|---|
| `find_pubsub_resources` | The organization's topics and subscriptions Planton deploys |
| `get_pubsub_subscription` | `part`: overview, metrics or settings |
| `get_pubsub_topic` | `part`: overview, metrics or settings |
| `list_pubsub_access_entries` | The Access Log's Pub/Sub lines |

Every tool only looks, and none returns a message. Inspect is the CLI's.

## When Google refuses

"Google refused … pubsub.subscriptions.get" (or `pubsub.topics.get`, `pubsub.subscriptions.getIamPolicy`, `pubsub.topics.getIamPolicy`, `resourcemanager.projects.getIamPolicy`, `monitoring.timeSeries.list`) means the connection's grant lacks Google Cloud Pub/Sub Operations: an Owner or Infrastructure Admin uses Update the Grant on the connection. No Planton role fixes it. A grant made before the message acts may lack `pubsub.subscriptions.consume`. A part Google refuses on its own (an IAM policy, Cloud Monitoring) is named while the rest reads, and a grant Planton couldn't read says "couldn't read", never "none found". Throttling is the project's own quota, shared with the person's console; ask again shortly.

**Pub/Sub's Answer Didn't Come Back** means Pub/Sub may or may not have done the act, and the sentence says when any message it took is sent again. Planton never asks again by itself. Never pull again to find out, since another pull spends each message's delivery attempt a second time: read the subscription with `planton pubsub subscription` instead.

## When the person is wary

- **"Can an agent read our messages?"** Only a dead-letter topic's reader nothing acts on, through `planton pubsub inspect`, which gives every message back before it answers, and only where its person holds Pub/Sub Reader. No MCP tool returns a message, and an agent never pulls or acknowledges.
- **"Does looking disturb the subscribers?"** No. Looking reads the subscription's settings, its IAM policies reduced to yes or no for Pub/Sub's service agent, and Cloud Monitoring's counts; it pulls nothing. The policies themselves never leave their project.
- **"Can Planton change the subscription behind our back?"** No. Its settings change only through the component and its plan; Planton never detaches a subscription or changes who may use it.
- **"How do I cut it off?"** Remove a person's or team's role grant in Planton. Narrow or delete the connection's grant in their own Google Cloud project to stop Planton reaching Pub/Sub at all.
