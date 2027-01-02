---
title: "Azure Service Bus Namespaces"
description: "Work with the Service Bus namespaces Planton deployed: where messages wait and why they dead-letter, peeking without taking, sending a test message, resubmitting dead letters and purging, and a record of every act"
icon: azure
order: 26
tags:
  - Cloud Ops
  - Azure
  - Service Bus
  - Access Log
---

# Azure Service Bus Namespaces

Your team works with the Azure Service Bus namespaces Planton deployed from Planton instead of the Azure portal. Nobody needs an Azure login or the namespace's keys. A developer sees where messages pile up and why they dead-letter, reads what a dead letter says, sends a test message, puts dead letters back once the fix ships, and clears a queue. Each person and each coding agent sees and does only what their role allows where the namespace lives, and every look, peek, send, resubmit and purge is written down before Azure is asked. The console and the `planton azure servicebus` commands do the same things, and Planton Desktop opens the same pages.

Planton never reads the namespace's keys or connection strings. It works with the connection's Microsoft Entra ID sign-in, under the grant you gave that connection in your own Azure account.

```mermaid
flowchart LR
  P[You or your coding agent] -->|look, peek, send, resubmit, purge| PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner]
  R -->|Microsoft Entra ID, never a key| SB[Your Service Bus namespace]
```

The [runner](/docs/runner) makes each call to Azure.

What a namespace is stays with its components. Its tier, network rules, queues, topics, subscriptions, rules and every entity setting change only through its AzureServiceBusNamespace, AzureServiceBusQueue, AzureServiceBusTopic and AzureServiceBusSubscription components and a deploy.

## Open a Namespace

A namespace opens from its AzureServiceBusNamespace [infra component](/docs/infrastructure/infra-components)'s page with **Open in Service Bus**. A queue's, topic's or subscription's own component opens that entity's page. A namespace has **Overview** and **Access Log**; a queue and a subscription add **Messages**; a topic adds **Subscriptions**.

From the terminal, name the namespace by its host name or its name, as your clients connect to it, or by its component with `-r`:

```bash
planton azure servicebus ls
planton azure servicebus show orders-prod.servicebus.windows.net
planton azure servicebus show orders-prod --queue orders
planton azure servicebus show -r AzureServiceBusSubscription/order-events-bulk --env prod
```

On a namespace, `--queue <name>`, `--topic <name>` or `--subscription <topic>/<name>` names one entity. Never paste a connection string: it carries a key, and `planton azure servicebus` refuses one before anything is asked.

Planton shows a namespace only when it is the one the component deployed. A namespace deleted and made again outside Planton is refused. A queue, topic or subscription no component claims is listed as "Not a Planton component".

## Where Do Messages Wait?

**Overview** opens on a health line, worst first, in Service Bus's own numbers:

- **Dead Letters Waiting:** how many and where, "17 in orders, 5 in order-events/bulk". Dead letters wait until someone deals with them, and they count toward the entity's size.
- **Near Its Size Limit:** a queue or topic at 80% of its Max size or more. At 100%, Azure refuses sends.
- **Sends Refused, Receives Refused, Disabled:** a status that refuses something, said beside what Planton's record declares.
- **Forward Target Missing** or **Forward Target Refuses Sends:** an entity forwards to a name the namespace doesn't have, or to one that refuses sends, so Azure dead-letters what it can't forward in the source.
- **Messages Go Nowhere:** a topic with no subscriptions drops what is sent to it.
- **Throttled:** Azure throttled requests in the last 15 minutes.
- Otherwise **Receiving** or **Idle** over the last 15 minutes.

Below it, one list of the namespace's queues, topics and subscriptions, dead letters first, in the portal's columns: Status, Active, Dead-letter, Scheduled, Transfer, Transfer dead-letter, and Size of Max size.

**A topic's own counts read 0 in the portal.** Azure keeps a topic's messages in its subscriptions, so Planton shows a topic's row as its subscriptions' sum, "across 2 subscriptions". A topic's Scheduled is its own, since a scheduled message waits on the topic until it is due. When Azure refuses Planton the subscriptions' counts, the topic reads "—" and "Not read", never 0, and a partial read says "2 of 3 subscriptions read".

An entity's page shows its Message Counts, where it forwards, and each setting it declares beside Planton's record ("As recorded", or "Differs: recorded 3"). A subscription's page lists its rules with each filter in full, so you can see which of the topic's messages it takes.

```bash
planton azure servicebus metrics orders-prod --range 24h
```

The charts are Azure Monitor's: Incoming and Outgoing Messages, Active and Dead-lettered messages, and for the namespace its errors and throttled requests. Outgoing counts every delivery, including a message abandoned and delivered again, so never read it as work done.

## Read Messages: Peek

**Messages**, on a queue or a subscription, peeks at its Active, Dead-letter or Transfer dead-letter messages. Peek is Azure's own peek: no message is locked, no delivery count goes up, and nothing moves, so consumers never notice. A page shows up to 50 messages, each dead letter's reason and error description first, then its body (JSON and XML pretty-printed, bytes that aren't text as base64) and its application properties. A property named like a credential shows as set, with its length and a fingerprint, never its value.

```bash
planton azure servicebus peek orders-prod --queue orders --dead-letter
planton azure servicebus peek orders-prod --subscription order-events/bulk --dead-letter --max 50
```

A session-enabled entity's active messages can't be peeked without taking a session from its consumer, so Planton refuses them; its dead letters peek as usual.

## Send, Resubmit and Purge

Each of these changes what a consumer receives. Each is asked once and never retried: a replayed send would deliver a second message, and a replayed resubmit or purge would act on messages nobody chose. Before each, Planton reads the entity again and says what will happen. An act the entity can't take right now is shut before you click, with the reason: a Send Disabled entity can't be sent to, a Receive Disabled one can't be purged.

### Send

**Send**, on a queue's or topic's page, sends one real message, as the portal's Send messages does. You give a body, a content type, the system properties a developer sets (Message ID, Subject, Correlation ID, Session ID, Partition Key, Reply To, To, Time to Live, Scheduled Enqueue Time) and application properties. A session-enabled entity requires a Session ID. A message larger than the entity takes is refused before it is sent, with both sizes named. Left without a Message ID, Planton makes one, and the answer names it.

Before it sends, the dialog names who receives the message: the queue's own consumers, the queue it forwards every message to, or each of a topic's subscriptions, marked "receives everything" or "if its rules match". Where duplicate detection is on, it says that Azure drops a message whose Message ID it saw within its window, without an error. Azure never sends to a subscription, so send to its topic.

```bash
planton azure servicebus send orders-prod --queue orders --body-file ./order.json --content-type application/json
echo '{"orderId":"A-1029"}' | planton azure servicebus send orders-prod --topic order-events --body-file - --property tier=bulk
planton azure servicebus send orders-prod --queue orders --body hello --schedule-at 10m
```

The answer is the Message ID Azure took, and a scheduled message's sequence number. Azure has the message; that says nothing yet of its consumer. When Azure's answer never comes back, the message may have arrived: the answer says so and names the Message ID to look for, and nothing is sent again by itself.

### Resubmit

**Resubmit** puts dead letters back once their cause is fixed. On the Messages tab's Dead-letter or Transfer dead-letter view, tick the dead letters a peek showed (up to 50), or take the oldest ones in order (up to 500). **Dead Letters Waiting** on the Overview offers it too.

Unlike the portal's Re-send, a resubmit removes each dead letter once its copy is back, so the dead-letter queue empties when the fix ships:

```mermaid
sequenceDiagram
  participant P as You
  participant PL as Planton
  participant SB as Service Bus
  P->>PL: Resubmit the dead letters you chose
  PL->>PL: Check your role everywhere the copy lands, ask why if protected, record the act
  PL->>SB: Take each chosen dead letter with a lock
  PL->>SB: Send a fresh copy where it came from
  alt Azure accepts the copy
    PL->>SB: Remove the dead letter
    PL-->>P: Went back
  else Azure refuses the copy
    PL->>SB: Let the dead letter go
    PL-->>P: Stayed, with Azure's reason
  end
```

- **The copy is the message its producer sent:** the same body, Message ID, content type and application properties, without the dead-letter reason. Azure gives it a new sequence number.
- **A dead letter you didn't choose stays untouched.** Its sequence number and delivery count are as they were.
- **A queue's copy goes back to the queue.** A transfer dead letter goes back to the entity that forwards it, which forwards it again.
- **A subscription's copy goes back through its topic,** since Azure never sends to a subscription. Before you confirm, Planton names every other subscription the copy also reaches. A subscription whose rules filter can't be resubmitted, because the copy might never come back to it: Resubmit is shut there, and its dead letters stay to be read. A message its filter refused would fail the same filter again, so the fix is the rule.
- **Duplicate detection is checked first.** Where an entity the copy reaches drops repeated Message IDs, Azure would accept a copy of a recent dead letter without an error and then drop it, so such a dead letter stays, named with the time it can go back. Azure keeps one message per Message ID in that window: if another message used the same Message ID meanwhile, Azure drops the copy as a repeat of that message, without an error, and Planton can't see it.
- **Azure has no transaction.** A copy can be accepted while its dead letter's lock runs out. The answer names that case, "copied, still in the dead-letter queue", so you know which to look at.

```bash
planton azure servicebus resubmit orders-prod --queue orders --sequence 41 --sequence 42
planton azure servicebus resubmit orders-prod --subscription order-events/billing --oldest 100
planton azure servicebus resubmit -r AzureServiceBusQueue/orders-intake --env staging --transfer-dead-letter --oldest 20
```

Each run is one bounded batch of about half a minute. The answer says how many went back, each one that stayed and why, and how many remain. **Continue** (or the command the CLI prints) takes the rest, reading the count again, and is its own act.

### Purge

**Purge**, on the Messages tab, removes a queue's or subscription's Active, Dead-letter or Transfer dead-letter messages for good. Azure keeps no copy. The dialog reads the subqueue's count as it opens and names what stays: scheduled and deferred messages, which this never takes; messages a consumer holds locked, which come back when their lock ends; and the other subqueues. You type `purge` to confirm.

```bash
planton azure servicebus purge orders-prod --queue orders --dead-letter
planton azure servicebus purge -r AzureServiceBusSubscription/order-events-bulk --env staging --active --reason "load test leftovers"
```

The purge stops at the count it showed, or at the first message enqueued after it began, so it never chases a live producer. The answer says how many it removed, how many of those arrived after it began, and what Azure counts after. A very large subqueue takes more than one run: **Continue** takes the rest, each its own act. Azure Monitor counts purged messages as Outgoing. An auto-forwarding or session-enabled entity's Active messages aren't purged; their dead letters are.

## Protected Environments Ask Why

In a [protected environment](/docs/security/authentication-and-authorization#resource-hierarchy), Send, Resubmit and Purge ask why first: in the act's dialog, or with `--reason` on the CLI. The Access Log keeps the reason on the act's line. A send or a resubmit asks when any environment the message lands in is protected. Looking and peeking never ask.

A role granted on the whole organization stops at a protected environment for these acts: only a role granted on that environment itself lets you send, resubmit or purge there. Peeking is like reading logs: an organization-wide grant reaches a protected environment.

## Who May Do What

| You want to | Console | CLI | Role in the namespace's environment |
|---|---|---|---|
| Look at health, the list, an entity's settings and rules, charts | Overview, Subscriptions | `planton azure servicebus show`, `ls`, `queues`, `topics`, `subscriptions`, `metrics` | Azure Service Bus Viewer |
| Peek at messages and dead letters | Messages | `planton azure servicebus peek` | Azure Service Bus Reader |
| Send, resubmit and purge | Send, Resubmit, Purge | `planton azure servicebus send`, `resubmit`, `purge` | Azure Service Bus Editor |

Each role does everything the role above it does. A Developer seat and the Organization Owner do all three; Infrastructure Admins, Auditors and Release Approvers look. Each act is asked in the environment of every component that claims what it reaches: the namespace's, the entity's own, a subscription's topic's. A send and a resubmit are also asked everywhere the message lands: each subscription of a topic, each forward's target. A place you can't see is never named: the refusal says only that the message would reach somewhere you may not change.

An act you may not do is shut where it sits, with the role that allows it and **Request Access**.

```bash
planton grant azure-service-bus-viewer --to priya@acme.example --env prod
planton grant azure-service-bus-reader --to team/orders --env prod
planton grant azure-service-bus-editor --to team/orders --env staging
```

## Coding Agents

A key made for a coding agent looks and peeks wherever its person may, protected environments included, and peeks only through the CLI: Planton's MCP tools (`find_azure_service_bus_namespaces`, `get_azure_service_bus_namespace`, `get_azure_service_bus_metrics` and `list_azure_service_bus_access_entries`) never return a message. It never sends, resubmits or purges, whatever its person's role: Planton refuses each. An agent that finds dead letters says what they say and hands the resubmit or the purge to its person.

## Who Did What: the Access Log

Every look, peek, send, resubmit and purge through Planton is a line, written before Azure is asked. An act whose line can't be written doesn't happen. A line says who, the coding agent they acted through, the act, the namespace and the entity, the Azure subscription and resource group, the connection, your reason, and how it ended.

- A look covers the same person's looks at the same place for ten minutes. Every other act is its own line.
- A peek names the subqueue, how many it read and their sequence numbers.
- A send names the Message ID, the body's size and SHA-256, the content type and the properties' names.
- A resubmit names the subqueue, the sequence numbers chosen (or how many of the oldest), and what became of each.
- A purge names the subqueue, the count it stopped at, how many it removed and how many arrived after it began.
- A line never holds a message body or a property's value.

The namespace's **Access Log** tab lists its own lines, and every runtime's lines are under **Infrastructure**, then **Access Log**. Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. Sends, resubmits and purges also appear in **Organization Activity** for them, each linked to its line.

```bash
planton azure servicebus access-log orders-prod.servicebus.windows.net --since 168h
planton azure servicebus access-log orders-prod --queue orders --act purge
planton azure servicebus access-log --person ravi@acme.example --act resubmit
```

`--act` takes `look`, `peek`, `send`, `resubmit` or `purge`.

## What Planton Needs in Azure

The connection's grant holds the **Azure Service Bus Operations** use. Azure grants it on the Azure subscription the connection names, so it reaches every namespace there; Planton reads and acts only on the namespace in its record of the component.

| What Planton does | Azure actions |
|---|---|
| Reads the namespace, its queues, topics and subscriptions with their counts and settings, and a subscription's rules | `Microsoft.ServiceBus/namespaces/read`, `namespaces/queues/read`, `namespaces/topics/read`, `namespaces/topics/subscriptions/read`, `namespaces/topics/subscriptions/rules/read` |
| Draws the charts | `Microsoft.Insights/Metrics/Read` |
| Peeks, takes a dead letter to resubmit it, and purges | `Microsoft.ServiceBus/namespaces/messages/receive/action` (a data action) |
| Sends a message, and a resubmitted copy | `Microsoft.ServiceBus/namespaces/messages/send/action` (a data action) |

Azure has no peek-only permission: the receive data action also allows a receive that takes messages. Azure's own roles don't draw the line between peeking and taking, so Planton's roles draw it: only Azure Service Bus Editor sends, resubmits or purges through Planton. Nothing in the use can list the namespace's keys or connection strings. The grant stays in your Azure account, where you can narrow it or remove it.

## When Azure Refuses

A refusal from Azure names the action the connection's grant lacks, such as `Microsoft.ServiceBus/namespaces/messages/send/action` on a connection granted before Send existed. An Organization Owner or Infrastructure Admin fixes it with **Update the Grant** on the connection. Granting a Planton role doesn't fix it. A part Azure refuses on its own (a topic's subscriptions, the charts) is named while the rest reads. A namespace whose network rules refuse Planton's runner is said to be unreachable, never missing a permission: its public access or firewall is declared on its component.
