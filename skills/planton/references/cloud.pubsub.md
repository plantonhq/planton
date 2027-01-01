---
title: Pub/Sub Topics and Subscriptions Through Planton
description: A Pub/Sub topic or subscription Planton deployed (a GcpPubSubTopic or GcpPubSubSubscription component), read without a Google Cloud login. Covers whether a subscription's subscribers keep up (Dead Lettering Isn't Working, Dead Letters Are Being Lost, Push Endpoint Refusing, Dead Lettering, No Subscriber Connected, Falling Behind, At Least One Message Stuck, Keeping Up, Idle), its unacked messages and oldest unacked message with each reading's age, Google's delivery health, the dead-letter topic with the Pub/Sub service agent's two grants checked, a push endpoint's refusals by Google's code, a topic's subscriptions and publishers, Cloud Monitoring's lines, the settings beside Planton's record, reading a dead-letter topic's messages (inspect, which gives every message back), the snapshots a replay can go back to, pulling, giving back and acknowledging messages, publishing a test message, purging, replaying to a time or a snapshot, and taking or deleting a snapshot (the person's acts, never an agent's), the Access Log, the MCP tools, who may do what, and what a refusal means. Read when someone asks whether messages are piling up, why a message keeps coming back, why nothing reaches the dead-letter topic, what the dead letters say, to acknowledge a poison message, why a push subscription gets 403s, who reads a topic, to send a test message, to empty a subscription after a bad deploy, or to replay since a fix.
---

# Pub/Sub Topics and Subscriptions Through Planton

A person asks whether the subscribers keep up with their subscription, why one message keeps coming back, why nothing lands in the dead-letter topic, or what the dead letters say. Planton answers without a Google Cloud login: through `planton gcp pubsub` on the CLI arm, through the platform's Pub/Sub tools on the platform-tools arm. Each read and act is judged in the component's environment and written to the organization's Access Log before Google is asked. A coding agent reads a dead-letter topic's messages through `planton gcp pubsub inspect` only, and lists a subscription's snapshots; pulling, giving back, acknowledging, publishing, purging, replaying and taking or deleting a snapshot are the person's, handed to them as the exact command. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name it once

- By its full name, as `gcloud pubsub` prints it: `planton gcp pubsub subscription projects/acme-prod/subscriptions/orders-worker`, `planton gcp pubsub topic projects/acme-prod/topics/orders`. Planton finds the component whose last deploy recorded it.
- By the component: `-r GcpPubSubSubscription/<slug> --env <env>` or `-r GcpPubSubTopic/<slug> --env <env>`, or the whole `-r <org>/<env>/<Kind>/<slug>`. In a script, write the whole form.

On the platform-tools arm, `find_gcp_pubsub_resources` lists the topics and subscriptions Planton deployed that the person may see; `get_gcp_pubsub_subscription` and `get_gcp_pubsub_topic` take `org`, `env` and `slug`, and `part` (overview, metrics with `range`, or settings; a subscription also snapshots). No MCP tool returns a message or acts: messages are read through the CLI, and every act is the person's.

A component not deployed yet or torn down is said so, and Google isn't asked. A topic or subscription deleted outside Planton, made again without Planton's label, or carrying another component's label is said so too: only what the component deployed is shown.

## Are the subscribers keeping up?

```bash
planton gcp pubsub subscription projects/acme-prod/subscriptions/orders-worker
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
planton gcp pubsub topic projects/acme-prod/topics/orders
```

Every subscription Pub/Sub lists on the topic, each with its delivery type, verdict and backlog. One Planton didn't deploy (made outside Planton, or by a Google service such as Eventarc) is listed and never judged. A topic with no subscription says Pub/Sub drops what's published. It also names the subscriptions whose dead-letter topic it is, and the Planton components that publish to it. Publishers outside Planton aren't guessed.

## What the dead letters say: inspect

Pub/Sub has no read that leaves a message alone. Every pull hides the message from the subscribers while it is held and, on a subscription with a dead-letter policy, counts a delivery attempt, so a careless look can dead-letter a message no subscriber ever saw. Planton reads messages two ways, and which one a subscription takes is the server's call, judged live.

**Inspect** reads the subscription that reads a dead-letter topic, when nothing acts on it, and gives every message back before it answers:

```bash
planton gcp pubsub inspect projects/acme-prod/subscriptions/orders-dead-read
planton gcp pubsub inspect -r GcpPubSubSubscription/orders-dead-read --env prod --max 50 -o json
```

- **What it shows:** up to 50 messages (`--max`, 10 when left out), each with its id, publish time, size, ordering key, attributes and data, and where a dead letter came from: the subscription that moved it, the delivery attempts it reached there, and when it was first published. A dead letter has a new message ID and publish time, so quote the original's from its source. JSON is pretty-printed, bytes that aren't text are said as base64, and data over 48 KiB is cut with its full size said.
- **Nothing is held, and nothing moves.** A second look may show some of the same messages. Pub/Sub gives no count a look can trust, so never say "that's all".
- **Nothing acts on it** means: no dead-letter policy of its own, no push endpoint, no streaming pull open, and no ack in the last 24 hours. Cloud Monitoring reports these a few minutes late. On any other subscription Planton refuses the look, naming what acts on it, and points to a pull, which is the person's.
- **Who:** GCP Pub/Sub Reader or a Developer seat in the subscription's environment; a protected environment doesn't stop it. A coding agent inspects wherever its person may, through the CLI only.
- **The data is the person's.** Read it for the question in front of you, quote only what answers it, and never copy messages into a file, an issue or a chat beyond that. An attribute whose name says it holds a credential shows only that it is set, its length and a fingerprint.

## Taking messages: pull, give back and ack are the person's

**Pull** takes up to 10 messages and holds them from the subscription's subscribers for 60 seconds, whatever the ack deadline. A coding agent never pulls, gives back or acknowledges a subscription's messages: the server refuses it, whatever role its person holds. When a pull is what the person needs (to read a subscription something reads, or to acknowledge a poison message), say what it costs and hand them the command:

```bash
planton gcp pubsub pull -r GcpPubSubSubscription/orders-worker --env prod --max 1 --ack --reason "Poison order o-1042, fixed upstream"
```

- **It asks first, with the cost in this subscription's numbers:** "Each message you pull is a delivery attempt. After 5, Pub/Sub moves it to orders-dead. Messages you pull are hidden from its subscribers until you give them back." On an ordered subscription: "Your subscribers get nothing more for these ordering keys until you give them back." When nothing reads the dead-letter topic, it says a message moved there is lost.
- **Each message shows "Delivery attempt 3 of 5"**, and at the last attempt "Giving it back moves it to the dead-letter topic".
- **It prints, then gives every message back.** With `--ack`, a second question lists each message by id, and they are acknowledged instead: Pub/Sub never sends them again. An ack is also a card in Organization Activity.
- **Inside the hold only.** After it, Pub/Sub answers an ack "success" and acknowledges nothing, so Planton refuses with **The Pull's Hold Ended** and acknowledges nothing.
- **A subscription that writes to BigQuery, Cloud Storage or Bigtable can't be pulled**; Planton says so and pulls nothing.
- **Who:** GCP Pub/Sub Editor or a Developer seat in the subscription's environment. In a protected environment only a grant made on that environment reaches it, and it asks why (`--reason`).
- With no terminal the command refuses and shows the command with `--yes` added; `--yes` is the person's yes ahead of time, never the agent's.

## What a replay can go back to: snapshots

```bash
planton gcp pubsub snapshots -r GcpPubSubSubscription/orders-worker --env prod
```

A look, which an agent may run wherever its person may look: every snapshot on the subscription's topic, newest expiry first, each with the subscription it was taken for ("This subscription", another component, or "Made outside Planton"), who took it through Planton and when, when Pub/Sub deletes it ("(within the hour)" when a replay to it may soon fail), and whether the person may delete it here. A snapshot taken for a subscription the person can't see is counted ("2 more belong to subscriptions you can't see"), never named. A snapshot lives up to 7 days, less the age of its oldest message. Any subscription on the topic can replay to one; only one taken for this subscription can be deleted here, so one team never deletes another's way back. On the platform-tools arm, `get_gcp_pubsub_subscription` with `part: snapshots` reads the same.

## Publish, purge and replay are the person's

Each of these changes what a subscriber gets, so a coding agent never makes one: the server refuses it, whatever role its person holds. When the person needs one, teach before you hand it over: say what it will do in this subscription's own numbers, what it can't undo, and what Planton records, then give them the exact command. Each command reads what the act reaches first, says it, and asks; with no terminal it refuses and shows the command with `--yes` added, and `--yes` is the person's yes, never yours. After they run it, read the result with them: a look (`planton gcp pubsub subscription`, `planton gcp pubsub snapshots`) tells them where things stand.

**Publish a test message** to check a topic end to end:

```bash
planton gcp pubsub publish -r GcpPubSubTopic/orders --env staging --data '{"order": 251}' --attribute kind=order
```

- **It prints what the message reaches before it sends**, one subscription a line: **Gets It**, **Retried** (its push endpoint refuses, with Google's code, so Pub/Sub keeps retrying it), **Skips It** (its filter doesn't match the attributes, with the filter), or **Can't Tell** (its filter uses something Planton doesn't evaluate, so Pub/Sub decides). It is a real message: every subscription whose filter it matches gets it.
- **Data** from `--data`, `--data-file` or `--data-file -` (standard input); `--attribute key=value`, repeated; `--ordering-key` for ordered subscriptions. Pub/Sub takes at most 10,485,760 bytes in one publish, counting the data as base64 with the attributes and the ordering key: about 7.5 MB of data. One that doesn't fit is refused before anything is sent.
- **It publishes to the subscriptions it showed.** If the topic gained or lost one since, **The Topic's Subscriptions Changed** refuses and nothing is sent; running it again looks again.
- **It is judged** in the topic's environment and in every environment owning one of its subscriptions, and a protected one asks why (`--reason`). The answer is Pub/Sub's message id: Pub/Sub took it, which says nothing yet of its deliveries.

**Purge** a subscription after a bad deploy:

```bash
planton gcp pubsub purge -r GcpPubSubSubscription/orders-worker --env prod --snapshot-first --reason "Bad deploy sent 200 broken orders"
```

- **It acks every message waiting when it runs**, and any published before it lands. It is a seek to now, which takes up to a minute to take full effect.
- **Say whether it can be undone before they run it.** When the subscription keeps acked messages, or its topic keeps what's published, a replay to a time before the purge brings the messages back, and with them every message acked after that time. Otherwise "without a snapshot this can't be undone". `--snapshot-first` takes a snapshot first, so they can come back to exactly this point: two acts with one reason, and a refused snapshot purges nothing. If the purge then fails, the snapshot stays, and `--snapshot-name <name>` without `--snapshot-first` runs the purge again naming it.
- **It states no count.** Cloud Monitoring's backlog figures trail by minutes and miss short backlogs, so never tell the person how many messages a purge will take.

**Replay** to a time or to a snapshot, once a fix ships:

```bash
planton gcp pubsub replay -r GcpPubSubSubscription/orders-worker --env prod --to-time 2026-12-31T16:38:00Z --snapshot-first
planton gcp pubsub replay -r GcpPubSubSubscription/orders-worker --env prod --to-snapshot orders-worker-20261231-165210
```

- **To a time:** every message published since then that the subscription or its topic still keeps comes back to its subscribers at delivery attempt 1, acked or not, dead letters included. And any message still waiting that Pub/Sub received before that time is acknowledged: say that half every time, since the Google Cloud console never does. The oldest waiting age is said only as "at least, as of", never as none waiting.
- **Only as far back as Pub/Sub keeps messages.** A time earlier than the subscription (when it keeps acked messages) or its topic reaches is refused with how far back it reaches. On a subscription that keeps nothing, only a snapshot can be replayed to: a seek into the past there "succeeds" and brings nothing back.
- **It names the messages dead-lettered in the window** that it sends again, from Cloud Monitoring. Pub/Sub can't count in advance what a replay sends, so never give a total.
- **To a snapshot:** the subscription's messages become what they were when it was taken, plus everything published since. One taken for another subscription restores that subscription's point, and the question says so.

**Take or delete a snapshot:**

```bash
planton gcp pubsub snapshots take -r GcpPubSubSubscription/orders-worker --env prod --name orders-worker-before-fix
planton gcp pubsub snapshots delete -r GcpPubSubSubscription/orders-worker --env prod orders-worker-before-fix
```

A snapshot is named `<subscription>-<yyyymmdd-hhmmss>` when `--name` is left out, and labelled with the subscription's component. Pub/Sub refuses one that would expire within the hour. Only a snapshot taken for this subscription is deleted here: one taken outside Planton is deleted where it was taken.

**Who:** GCP Pub/Sub Editor or a Developer seat in the environment; a protected environment asks why (`--reason`). Each act is a line in the organization's Access Log before Google is asked, and a card in Organization Activity.

## Metrics

```bash
planton gcp pubsub metrics projects/acme-prod/subscriptions/orders-worker --range 6h
```

`--range 1h|6h|1d|7d` (1h by default). For a subscription: the backlog, the flow (published, acked, expired ack deadlines), what moved to the dead-letter topic, a push endpoint's requests by response class, open streaming pulls, and Google's delivery health criterion by criterion. For a topic: what is published to it. Points are a minute apart and a few minutes behind. A line with nothing reported says No data, never zero.

## Settings

```bash
planton gcp pubsub settings projects/acme-prod/subscriptions/orders-worker
```

Each setting Pub/Sub applies (delivery type, push endpoint, acknowledgement deadline, retention, retained acknowledged messages, expiration, filter, ordering, exactly-once delivery, dead-letter topic and attempts, retry policy; a topic's retention, encryption key, storage policy and schema) beside Planton's record: as recorded, differs (with Planton's value), or Google's default. Whether the component drifted has one judge, its own drift check, carried as it found it. A subscription detached outside Planton reads In Sync there; its Overview says it is detached, and replacing the component makes it again. Every change goes through the component and a deploy.

## Who may do what

Three permissions, held in the component's environment:

| Act | Who, by default | In a protected environment |
|---|---|---|
| Look (verdict, backlog, dead-letter setup, topic, metrics, settings, snapshots) | GCP Pub/Sub Observer, GCP Pub/Sub Reader, GCP Pub/Sub Editor, Developer, Organization Owner, Infrastructure Admin, Auditor, Release Approver | As anywhere |
| Inspect a dead-letter topic's reader | GCP Pub/Sub Reader, GCP Pub/Sub Editor, Developer, Organization Owner | As anywhere |
| Pull, and keep holding, give back or acknowledge what the pull holds | GCP Pub/Sub Editor, Developer, Organization Owner | Only a grant made on that environment, and it asks why (`--reason`) |
| Publish, purge, replay, take or delete a snapshot | GCP Pub/Sub Editor, Developer, Organization Owner | Only a grant made on that environment, and it asks why (`--reason`) |

**A coding agent** looks (snapshots included) and inspects wherever its holder may, and never pulls, gives back, acknowledges, publishes, purges, replays, or takes or deletes a snapshot. Tell the person before trying when you expect a refusal. Granting a role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant gcp-pubsub-observer --to priya@acme.com --env prod
planton grant gcp-pubsub-reader --to leo@acme.com --env prod
planton grant gcp-pubsub-editor --to leo@acme.com --env staging
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton gcp pubsub access-log projects/acme-prod/subscriptions/orders-worker --since 168h
```

Every look and act is a line in the organization's Access Log before Google is asked, with who (and whether a coding agent acted), the act, the subscription or topic, the project, the connection, and how it ended. An inspect, pull, keep holding, give-back or ack names its messages by id with their delivery attempts and sizes, how many Pub/Sub read, pulled, held, gave back or acknowledged, and the reason. A publish names the data's size, the attributes' names, the subscriptions shown and Pub/Sub's message id; a purge or replay where it went back to and the snapshot taken first; a snapshot its name. Never a message's data, an attribute's value, the ordering key or an ack id. `--act look|inspect|pull|keep-holding|give-back|ack|publish|purge|replay|take-snapshot|delete-snapshot` narrows to one act (`planton gcp pubsub access-log --act purge` answers who purged). An act whose line can't be written doesn't happen. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## The platform-tools arm

| Tool | What it answers |
|---|---|
| `find_gcp_pubsub_resources` | The organization's topics and subscriptions Planton deploys |
| `get_gcp_pubsub_subscription` | `part`: overview, metrics, settings or snapshots |
| `get_gcp_pubsub_topic` | `part`: overview, metrics or settings |
| `list_gcp_pubsub_access_entries` | The Access Log's Pub/Sub lines |

Every tool only looks, and none returns a message or acts. Inspect is the CLI's, and every act is the person's.

## When Google refuses

"Google refused … pubsub.subscriptions.get" (or `pubsub.topics.get`, `pubsub.subscriptions.getIamPolicy`, `pubsub.topics.getIamPolicy`, `resourcemanager.projects.getIamPolicy`, `monitoring.timeSeries.list`) means the connection's grant lacks Google Cloud Pub/Sub Operations: an Owner or Infrastructure Admin uses Update the Grant on the connection. No Planton role fixes it. A grant made before the message acts may lack `pubsub.subscriptions.consume`; one made before publish, purge and replay may lack `pubsub.topics.publish` or the snapshot permissions (`pubsub.snapshots.create`, `pubsub.snapshots.seek`, `pubsub.snapshots.delete`). A part Google refuses on its own (an IAM policy, Cloud Monitoring) is named while the rest reads, and a grant Planton couldn't read says "couldn't read", never "none found". Throttling is the project's own quota, shared with the person's console; ask again shortly.

**Pub/Sub's Answer Didn't Come Back** means Pub/Sub may or may not have done the act, and the sentence says when any message it took is sent again. Planton never asks again by itself. Never pull again to find out, since another pull spends each message's delivery attempt a second time: read the subscription with `planton gcp pubsub subscription` instead. A publish that didn't come back may or may not have been published, and a second publish is a second message.

## When the person is wary

- **"Can an agent read our messages?"** Only a dead-letter topic's reader nothing acts on, through `planton gcp pubsub inspect`, which gives every message back before it answers, and only where its person holds GCP Pub/Sub Reader. No MCP tool returns a message, and an agent never pulls or acknowledges.
- **"Does looking disturb the subscribers?"** No. Looking reads the subscription's settings, its IAM policies reduced to yes or no for Pub/Sub's service agent, and Cloud Monitoring's counts; it pulls nothing. The policies themselves never leave their project.
- **"Can Planton change the subscription behind our back?"** No. Its settings change only through the component and its plan; Planton never detaches a subscription or changes who may use it.
- **"Can your agent purge or publish to our production subscriptions?"** No. The server refuses a coding agent every publish, purge, replay and snapshot, whatever role its person holds. A person with GCP Pub/Sub Editor in that environment runs the command the agent hands them, a protected environment asks them why, and each act is an Access Log line and an Organization Activity card.
- **"Can a purge be undone?"** Only by what is kept: a replay to a time before it brings the messages back when the subscription keeps acked messages or its topic keeps what's published, and then re-sends every message acked since too. Otherwise only a snapshot taken first brings them back, which is why the purge offers one.
- **"Will a replay flood our worker?"** It sends everything kept since the time back to the running subscribers at delivery attempt 1, dead letters included, and acknowledges anything older still waiting. Planton says both before it runs and offers only the times Pub/Sub can really replay.
- **"How do I cut it off?"** Remove a person's or team's role grant in Planton. Narrow or delete the connection's grant in their own Google Cloud project to stop Planton reaching Pub/Sub at all.
