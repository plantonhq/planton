---
title: Looking at Azure Service Bus Through Planton
description: An Azure Service Bus namespace Planton deployed (an AzureServiceBusNamespace, and an AzureServiceBusQueue, AzureServiceBusTopic or AzureServiceBusSubscription when an entity has its own component), looked at without an Azure login or the namespace's keys. Covers the health line (dead letters waiting and where, near Max size, sends or receives refused, a missing forward target, a topic whose messages go nowhere, throttling), the one list of queues, topics and subscriptions with dead letters first and a topic's row as its subscriptions' sum, one entity's settings beside Planton's record and a subscription's rules, Azure Monitor's charts and why Outgoing is not work done, the Access Log, the MCP tools, who may look, and what a refusal means. Read when someone asks where their messages are piling up or dead-lettering, why a consumer gets nothing, why a topic reads 0, whether a subscription's filter takes a message, or who looked.
---

# Looking at Azure Service Bus Through Planton

A person asks where their messages are piling up, why orders keep landing in the dead-letter queue, why a subscriber gets nothing, or why the portal says a topic holds 0 messages while consumers are behind. Planton answers without an Azure login and without the namespace's keys: through `planton servicebus` on the CLI arm, through the platform's Service Bus tools on the platform-tools arm, and in the console with **Open in Service Bus** on the component's page. Planton reads with the connection's Microsoft Entra ID sign-in. Each look is judged in the environment of every component that claims what is read and written to the organization's Access Log before Azure is asked. Nothing here reads, sends or changes a message. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name the namespace once

- By its host name, as its clients connect to it: `planton servicebus show orders-prod.servicebus.windows.net`, or by its bare name, `orders-prod`. Planton finds the AzureServiceBusNamespace component whose last deploy recorded it.
- By the component: `-r AzureServiceBusNamespace/<slug> --env <env>`, or one entity's own component, `-r AzureServiceBusQueue/<slug>`, `AzureServiceBusTopic/<slug>` or `AzureServiceBusSubscription/<slug>`. In a script, write the whole form, `-r <org>/<env>/<Kind>/<slug>`.
- On a namespace, `--queue <name>`, `--topic <name>` or `--subscription <topic>/<name>` names one entity.
- `planton servicebus ls` lists the namespaces, queues, topics and subscriptions Planton deployed that you may see.

Never paste a connection string: it carries a key. `planton servicebus` refuses one before anything is asked.

On the platform-tools arm, `find_service_bus_namespaces` lists the components, and `get_service_bus_namespace` takes `org`, `env`, `kind` and `slug`, and `part` (overview, entities with an optional `type`, or entity with `entity_type`, `entity_name` and a subscription's `topic`).

A component not deployed yet or torn down is said so, and Azure isn't asked. A namespace deleted and made again outside Planton, or carrying another component's tag, is refused: only the namespace the component deployed is shown. A queue, topic or subscription no component claims is listed as "Not a Planton component". A queue Planton deployed into a namespace it didn't deploy opens with its own `-r` and shows its own facts.

## Where do messages wait?

```bash
planton servicebus show orders-prod.servicebus.windows.net
```

The health line leads, worst first, each finding in Service Bus's numbers:

- **Dead Letters Waiting:** the count and where, "17 in orders, 5 in order-events/bulk". Dead letters wait until someone receives them from the dead-letter queue, and they count toward the entity's size.
- **Near Its Size Limit:** a queue or topic at 80% of its Max size or more. At 100% Azure refuses sends with QuotaExceeded.
- **Sends Refused, Receives Refused, Disabled:** a status that refuses something, said beside Planton's record ("as declared", or "which differs from Planton's record"). A queue that refuses receives keeps piling up what is sent.
- **Forward Target Missing:** an entity forwards its messages or its dead letters to a name the namespace doesn't have. Azure dead-letters what it can't forward in the source, and nothing shows on the target.
- **Messages Go Nowhere:** a topic with no subscriptions drops what is sent to it.
- **Throttled:** Azure throttled requests in the last 15 minutes; counts may read 0 while a namespace is throttled, which Microsoft calls by design.
- Otherwise **Receiving** or **Idle** over the last 15 minutes.

Then the namespace's Essentials in the portal's words, and one list of its queues, topics and subscriptions, dead letters first, then anything not Active, then the rest by name, in the portal's columns: Status, Active, Dead-letter, Scheduled, Transfer, Transfer dead-letter, Size of Max size, and the component behind each.

**A topic's own counts read 0.** Azure keeps a topic's messages in its subscriptions, so the portal's topic count stays 0 while consumers are behind. The list shows a topic's row as its subscriptions' sum, "across 2 subscriptions", with each subscription under it. Believe the subscriptions.

`planton servicebus queues`, `topics` and `subscriptions` list one kind of entity; on a topic's own component, `subscriptions` lists that topic's.

## One queue, topic or subscription

```bash
planton servicebus show orders-prod --queue orders
planton servicebus show orders-prod --subscription order-events/bulk
```

An entity's page has the portal's Message Counts, its status and size, where it forwards and whether that entity exists, and each setting it declares beside Planton's record: "As recorded", "Differs: recorded 3", or "Azure default". A setting that differs changed outside Planton; every change goes through the component and a deploy, never the entity behind Planton's back.

A subscription's page lists its rules with each filter in full: a SQL filter (`total / qty > 100`), a correlation filter's exact matches, and Azure's `$Default`, named the catch-all when it matches everything. **A subscription that gets nothing** usually has a rule whose filter matches nothing it is sent. **A filter that errors** (a division by a property that is 0) dead-letters the message by default: the dead letters pile up on that subscription alone.

Counts are Azure Resource Manager's, as of the moment it answered, and every answer says when that was.

## Charts

```bash
planton servicebus metrics orders-prod --range 24h
planton servicebus metrics orders-prod --queue orders --range 7d
```

`--range 1h|6h|24h|7d` (1h by default), from Azure Monitor in Azure's names: Incoming Messages and Outgoing Messages, Active and Dead-lettered messages (the maximum in each point), and for the namespace Server Errors, User Errors and Throttled Requests. A namespace's lines are the whole namespace, then each queue and topic, busiest first.

- **Outgoing counts every delivery, including messages abandoned and delivered again.** A consumer that keeps abandoning the same 12 messages reads 36 outgoing and nothing done. Never read Outgoing as work completed.
- **Azure Monitor lags the counts.** Its dead-letter line can read 11 while Azure Resource Manager already holds 17. The counts now are `show`'s; the charts are history.
- **A subscription has no series:** Azure Monitor keeps none for one. Chart its topic, and read the subscription's counts with `show`.
- A line Azure Monitor reported nothing for says "No messages in this range", never zero.

On the platform-tools arm, `get_service_bus_metrics` takes the same component and `range`.

## Who may look

Looking at a namespace (its health, its list, one entity's page and the charts) is one permission, held in the environment of every component that claims what is read: the namespace's, and for a queue or topic also its own, for a subscription also its own and its topic's. A protected environment doesn't stop it: Service Bus Viewer, Developer, Organization Owner, Infrastructure Admin, Auditor and Release Approver all look. A row you can't open is still listed, by name, and the list says why. A key made for a coding agent looks wherever its holder may. Granting the role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant service-bus-viewer --to priya@acme.com --env prod
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton servicebus access-log orders-prod.servicebus.windows.net --since 168h
```

Every look is a line in the organization's Access Log before Azure is asked, with who (and whether a coding agent acted), the namespace and the entity looked at, the Azure subscription and resource group, the connection, and how it ended; never a message. A read whose line can't be written doesn't happen. `--person`, `--since`, `--until` and `--env` narrow it; on the platform-tools arm, `list_service_bus_access_entries`. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When Azure refuses

"Azure refused … Microsoft.ServiceBus/namespaces/read" (or `…/queues/read`, `…/topics/read`, `…/topics/subscriptions/read`, `…/topics/subscriptions/rules/read`, `Microsoft.Insights/Metrics/Read`) means the connection's grant lacks Azure Service Bus Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Azure refuses on its own (a subscription's rules, the charts) is named while the rest reads. The Azure subscription not registered for Microsoft.ServiceBus is said so. Throttling is said in Azure's words; ask again shortly.

## What this doesn't do

It never reads, peeks, sends, resubmits or purges a message, and never reads a key or connection string. A dead letter's reason needs a peek, which Planton doesn't offer here: the dead-letter count stands alone. Never route around that with `az servicebus`, Service Bus Explorer or an SDK holding the namespace's key: tell the person what the view shows and leave message work to them.
