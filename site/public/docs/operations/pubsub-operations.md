---
title: "Pub/Sub Topics and Subscriptions"
description: "Work with the Pub/Sub topics and subscriptions Planton deployed: whether a subscription's subscribers keep up and whether dead lettering works, pulling and inspecting messages with their cost said first, publishing with who it reaches, purging and replaying, and a record of every act"
icon: gcp
order: 32
tags:
  - Cloud Ops
  - Google Cloud
  - Pub/Sub
  - Access Log
---

# Pub/Sub Topics and Subscriptions

Your team works with the Pub/Sub topics and subscriptions Planton deployed from Planton instead of the Google Cloud console. Nobody needs a Google Cloud sign-in. A subscription's page answers what the console leaves you to work out: is my subscriber keeping up, does dead lettering actually work, and what will this act do to my subscribers? Each person and each coding agent sees and does only what their role allows in the resource's environment, and every act is written down before it reaches Pub/Sub. The console, Planton Desktop and the `planton gcp pubsub` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> S[Your topic or subscription in Pub/Sub]
```

The [runner](/docs/runner) works inside your network, so your Google Cloud credentials never leave it.

What a topic or subscription is stays with its component: its ack deadline, retention, filter, dead-letter and retry policy, ordering and push endpoint change only through the GcpPubSubTopic or GcpPubSubSubscription component and a deploy. **Settings** shows each one as Google holds it beside what Planton applied, and the component's drift check. These pages never change a setting, detach a subscription or change an IAM policy.

## Open a Topic or a Subscription

A subscription opens from its GcpPubSubSubscription component's page with **Open in Pub/Sub**, and a topic from its GcpPubSubTopic component's page. The subscription's tabs are **Overview**, **Messages**, **Dead Lettering**, **Metrics**, **Snapshots**, **Settings** and **Access Log**, with **Replay Messages** in its header and **Purge Messages** in its More menu. The topic's **Overview** lists every subscription Pub/Sub holds on it, each with its verdict, backlog and delivery type, marks the ones Planton didn't deploy, and names the Planton components that publish to it; its **Metrics** draws the publish rate and size; its **Settings** shows the topic's retention, schema and encryption beside Planton's record. **Publish Message** is in its header.

From the terminal, name a topic or subscription by its full name, as Pub/Sub's own tools do, or with `-r` as every Planton page opens it:

```bash
planton gcp pubsub subscription projects/acme-prod/subscriptions/orders-worker
planton gcp pubsub topic -r GcpPubSubTopic/orders --env prod
```

Only topics and subscriptions Planton deployed can be opened. One deleted or recreated outside Planton, or one carrying another component's label, says so instead of showing something else.

## Is My Subscriber Keeping Up?

The Overview leads with one verdict, worst first. Each is judged over the last 5 minutes Cloud Monitoring finished reporting (the push endpoint's over 15):

| Verdict | What Planton saw |
|---|---|
| *Dead Lettering Isn't Working* | Pub/Sub counted attempts to move messages to the dead-letter topic that it couldn't make, with Google's reason (`permission_denied` when its service agent lacks a grant); the messages stay and their delivery attempts keep counting past the limit. Before Pub/Sub counts any, it is also said when no grant for the service agent was found on the subscription, the dead-letter topic or their projects, worded exactly so, since a grant on a folder or the organization can't be read from here; a message moved in the window overrides it |
| *Dead Letters Are Being Lost* | Nothing subscribes to the dead-letter topic, so a message moved there reaches no one |
| *Push Endpoint Refusing* | The push endpoint answered pushes with an error, by its code; a Planton Cloud Run service behind the endpoint is linked |
| *Dead Lettering* | Messages moved to the dead-letter topic |
| *No Subscriber Connected* | Messages wait on a pull subscription, no streaming pull is open, and no acknowledgement was reported |
| *Falling Behind* | The unacknowledged count and the oldest message's age both rose |
| *At Least One Message Stuck* | The oldest message aged while the count held |
| *Idle* | Nothing waits, and nothing was published or acknowledged |
| *Keeping Up* | Otherwise |

Beside it: the unacknowledged messages and the oldest one's age, each with how old the reading is, publish and acknowledge rates, and Google's own 10-minute delivery-health verdict (ack latency, expired ack deadlines, nacks, seeks, utilization), shown as Google reports it. Cloud Monitoring reports Pub/Sub a few minutes late, so a number is shown only once Google finished reporting its minute, and a minute not yet reported is never drawn as zero.

**Dead Lettering** shows the dead-letter topic, the attempt limit, both service-agent grants, what reads the dead-letter topic, and how many messages moved there in the last hour.

## Look at Messages, and What That Does

Pub/Sub has no read that leaves a message alone: every pull hides the message from your subscribers and, on a subscription with a dead-letter policy, spends a delivery attempt. So Planton says the cost first.

- **Pull** takes up to 10 messages and holds them for 60 seconds, with **Keep Holding** (60 seconds more a press, up to 10 minutes), **Give Back** and **Ack**. Each message shows its delivery attempt ("Delivery attempt 3 of 5"). On an ordered subscription it says your worker gets nothing more for those ordering keys until you give them back. Leaving the page gives every held message back; so does `planton gcp pubsub pull` when it ends, unless you pass `--ack`. BigQuery, Cloud Storage and Bigtable subscriptions can't be pulled, and the page says so.
- **Inspect**, on the subscription that reads a dead-letter topic, reads up to 50 messages and gives every one back before answering, with where each dead letter came from.

Inspect shows each message's data and attributes. An attribute whose name says it holds a credential shows only that it is set, its length and a fingerprint.

```bash
planton gcp pubsub inspect -r GcpPubSubSubscription/orders-dead-read --env prod
planton gcp pubsub pull -r GcpPubSubSubscription/orders-worker --env staging --max 5
```

## Publish a Message

**Publish Message** sends one real message. As you type its attributes, **Reaches** lists every subscription on the topic and what each does with it: gets it, gets it while its push endpoint keeps refusing, or skips it because its filter doesn't match. A subscription added outside Planton is listed and asks no one. If a subscription lives in an environment you can't see, the publish is refused without naming it. If a subscription is added or removed after you looked, Planton sends nothing and asks you to look again. A message must fit one publish request as Pub/Sub counts it: Pub/Sub takes at most 10 MB of request, which carries the data in base64 with the attributes, so about 7.5 MB of data. The dialog shows the size before you send.

```bash
planton gcp pubsub publish -r GcpPubSubTopic/orders --env staging --data-file ./order.json --attribute kind=order
```

## Purge and Replay

- **Purge Messages** acknowledges every message waiting when it lands. It says whether a replay can bring them back (the subscription keeps acknowledged messages, or its topic keeps what's published) and, where nothing can, offers **Take a snapshot first**. You type **purge** to confirm.
- **Replay Messages** goes back to a time, no further than the subscription or its topic keeps messages, or to a snapshot. It says who gets them again (a connected subscriber, the push endpoint) and how many messages moved to the dead-letter topic in that window, which a replay sends again. Going back to a time also acknowledges any message still waiting that Pub/Sub received before it; Planton says so every time.
- **Snapshots** lists the snapshots the subscription can replay to, when each expires, and who took each through Planton. You delete only snapshots taken for this subscription. A snapshot lives up to 7 days, less the age of the oldest message it kept; Google refuses one that would expire within the hour, and a replay to one about to expire may fail.

```mermaid
flowchart LR
  T[Replay to 10:05] --> B[Received before 10:05: acknowledged, even if still waiting]
  T --> A[Received after 10:05 and still kept: delivered again]
  A --> D[Dead-lettered in that window: delivered again, at attempt 1]
```

Pub/Sub takes a purge or a replay at once and reports nothing when its redelivery is done, so the page says when and by whom, and the backlog figures catch up a few minutes later.

```bash
planton gcp pubsub purge -r GcpPubSubSubscription/orders-worker --env staging --snapshot-first
planton gcp pubsub replay -r GcpPubSubSubscription/orders-worker --env staging --to-time 2027-01-01T10:05:00Z
planton gcp pubsub snapshots -r GcpPubSubSubscription/orders-worker --env staging
```

## Who May Do What

| You want to | Console | CLI | Role in the resource's environment |
|---|---|---|---|
| Look at verdicts, backlog, metrics, settings and snapshots | The topic's and subscription's pages | `planton gcp pubsub subscription`, `topic`, `metrics`, `settings`, `snapshots` | GCP Pub/Sub Observer |
| Inspect a dead-letter topic's messages | Inspect | `planton gcp pubsub inspect` | GCP Pub/Sub Reader |
| Pull, acknowledge, publish, purge, replay, take or delete a snapshot | Pull, Publish Message, Purge Messages, Replay Messages, Snapshots | `planton gcp pubsub pull`, `publish`, `purge`, `replay`, `snapshots take`, `snapshots delete` | GCP Pub/Sub Editor |

The built-in Developer role holds all three. To publish, you need GCP Pub/Sub Editor in the topic's environment and in every environment whose component owns one of its subscriptions, whatever the filters say. In a [protected environment](/docs/security/authentication-and-authorization), only a role granted on that environment itself lets you pull, acknowledge, publish, purge, replay or take or delete a snapshot, and Planton asks you for a reason first; Inspect gives every message back and asks none. **Access**, in the page's header, shows who can look, inspect and change, and where each grant was made.

A coding agent works through the same `planton gcp pubsub` commands, or through Planton's MCP tools. Planton knows a coding agent by the key made for it, or when the CLI or MCP call comes from a coding agent's session. Its tools: `find_gcp_pubsub_resources`, `get_gcp_pubsub_subscription`, `get_gcp_pubsub_topic` and `list_gcp_pubsub_access_entries`. An agent looks wherever its person may and inspects through the CLI. It never pulls, acknowledges, publishes, purges, replays or takes or deletes a snapshot: Planton refuses each, whatever its person may do, and the agent hands the command to its person.

## Who Did What: the Access Log

Every look and act made through Planton is a line, written before Pub/Sub is asked: who, the coding agent they acted through, what, where and how it ended. A pull names its messages by ID with their delivery attempts, never their data or an acknowledgement ID. A publish names its attributes' names, the data's size and checksum and the subscriptions it was shown to reach, never the data, and ends with Pub/Sub's message ID. A replay names the time or snapshot it went back to.

The subscription's or topic's **Access Log** tab lists its own lines; Owners, Infrastructure Admins and Auditors read everyone's, anyone else their own. Acknowledgements, publishes, purges, replays and snapshots also appear in **Organization Activity** for Owners, Infrastructure Admins and Auditors; each links to its Access Log line.

```bash
planton gcp pubsub access-log -r GcpPubSubSubscription/orders-worker --env prod --act purge
```

## What Planton Needs in Google Cloud

The connection holds **Google Cloud Pub/Sub Operations**. You grant it when you connect your project, or later with **Update the Grant** on the connection:

| What Planton does | Permissions |
|---|---|
| Read a topic, its subscriptions and its snapshots (listed from the topic), a subscription, its schema | `pubsub.topics.get`, `pubsub.subscriptions.get`, `pubsub.schemas.get`, `pubsub.snapshots.get`, `resourcemanager.projects.get` |
| Check the dead-letter grants of Pub/Sub's service agent | `pubsub.subscriptions.getIamPolicy`, `pubsub.topics.getIamPolicy`, `resourcemanager.projects.getIamPolicy` |
| Read the counts | `monitoring.timeSeries.list` |
| Pull, inspect, acknowledge, and seek | `pubsub.subscriptions.consume` |
| Publish a message | `pubsub.topics.publish` |
| Take, replay to and delete a snapshot | `pubsub.snapshots.create`, `pubsub.snapshots.seek`, `pubsub.snapshots.delete` |

Google would let these reach every topic and subscription in the project. Planton itself acts only on what it deployed: it checks the resource carries its component's label on every call, labels every snapshot it takes with its subscription's component, and acts only when someone with the right role asks, writing it down first. It never lists the project's topics, subscriptions or snapshots (it reads them from the topic Planton deployed), detaches a subscription, or changes an IAM policy.
