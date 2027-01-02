---
title: Azure Service Bus Through Planton: Looking, Peeking, and the Sends, Resubmits and Purges a Person Makes
description: An Azure Service Bus namespace Planton deployed (an AzureServiceBusNamespace, and an AzureServiceBusQueue, AzureServiceBusTopic or AzureServiceBusSubscription when an entity has its own component), looked at without an Azure login or the namespace's keys. Covers the health line (dead letters waiting and where, near Max size, sends or receives refused, a missing forward target, a topic whose messages go nowhere, throttling), the one list of queues, topics and subscriptions with dead letters first and a topic's row as its subscriptions' sum, one entity's settings beside Planton's record and a subscription's rules, Azure Monitor's charts and why Outgoing is not work done, peeking at a queue's or subscription's messages and dead letters without taking them (a dead letter's reason beside its body, through the CLI only), sending a test message, resubmitting dead letters and purging a subqueue (a person's acts, which a coding agent is refused and hands over as commands), the Access Log, the MCP tools, who may do each, and what a refusal or an answer means. Read when someone asks where their messages are piling up or dead-lettering, why a message dead-lettered or what it says, why a consumer gets nothing, why a topic reads 0, whether a subscription's filter takes a message, how to put dead letters back or clear a queue, or who looked, peeked, sent, resubmitted or purged.
---

# Azure Service Bus Through Planton: Looking, Peeking, and the Sends, Resubmits and Purges a Person Makes

A person asks where their messages are piling up, why orders keep landing in the dead-letter queue and what those orders say, why a subscriber gets nothing, or why the portal says a topic holds 0 messages while consumers are behind. Planton answers without an Azure login and without the namespace's keys: through `planton azure servicebus` on the CLI arm, through the platform's Service Bus tools on the platform-tools arm, and in the console with **Open in Service Bus** on the component's page. Planton reads with the connection's Microsoft Entra ID sign-in. Each look and each peek is judged in the environment of every component that claims what is read and written to the organization's Access Log before Azure is asked. A coding agent reads messages through `planton azure servicebus peek` only: no MCP tool returns a message. Sending, resubmitting and purging are a person's acts: Planton refuses each to a coding agent, so an agent composes the command and hands it over. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name the namespace once

- By its host name, as its clients connect to it: `planton azure servicebus show orders-prod.servicebus.windows.net`, or by its bare name, `orders-prod`. Planton finds the AzureServiceBusNamespace component whose last deploy recorded it.
- By the component: `-r AzureServiceBusNamespace/<slug> --env <env>`, or one entity's own component, `-r AzureServiceBusQueue/<slug>`, `AzureServiceBusTopic/<slug>` or `AzureServiceBusSubscription/<slug>`. In a script, write the whole form, `-r <org>/<env>/<Kind>/<slug>`.
- On a namespace, `--queue <name>`, `--topic <name>` or `--subscription <topic>/<name>` names one entity.
- `planton azure servicebus ls` lists the namespaces, queues, topics and subscriptions Planton deployed that you may see.

Never paste a connection string: it carries a key. `planton azure servicebus` refuses one before anything is asked.

On the platform-tools arm, `find_azure_service_bus_namespaces` lists the components, and `get_azure_service_bus_namespace` takes `org`, `env`, `kind` and `slug`, and `part` (overview, entities with an optional `type`, or entity with `entity_type`, `entity_name` and a subscription's `topic`). No MCP tool returns a message: messages are read through the CLI.

A component not deployed yet or torn down is said so, and Azure isn't asked. A namespace deleted and made again outside Planton, or carrying another component's tag, is refused: only the namespace the component deployed is shown. A queue, topic or subscription no component claims is listed as "Not a Planton component". A queue Planton deployed into a namespace it didn't deploy opens with its own `-r` and shows its own facts.

## Where do messages wait?

```bash
planton azure servicebus show orders-prod.servicebus.windows.net
```

The health line leads, worst first, each finding in Service Bus's numbers:

- **Dead Letters Waiting:** the count and where, "17 in orders, 5 in order-events/bulk". Dead letters wait until someone receives them from the dead-letter queue, and they count toward the entity's size.
- **Near Its Size Limit:** a queue or topic at 80% of its Max size or more. At 100% Azure refuses sends with QuotaExceeded.
- **Sends Refused, Receives Refused, Disabled:** a status that refuses something, said beside Planton's record ("as declared", or "which differs from Planton's record"). A queue that refuses receives keeps piling up what is sent.
- **Forward Target Missing:** an entity forwards its messages or its dead letters to a name the namespace doesn't have. Azure dead-letters what it can't forward in the source, and nothing shows on the target.
- **Forward Target Refuses Sends:** an entity forwards its messages or its dead letters to a queue or topic that is Send disabled or Disabled. Azure dead-letters every forwarded message in the source, with the target's refusal as its reason and a delivery count of 0, so the source's dead letters pile up while its consumer never saw them. The list's Dead-lettered When line names the refusing target first.
- **Messages Go Nowhere:** a topic with no subscriptions drops what is sent to it.
- **Throttled:** Azure throttled requests in the last 15 minutes; counts may read 0 while a namespace is throttled, which Microsoft calls by design.
- Otherwise **Receiving** or **Idle** over the last 15 minutes.

Then the namespace's Essentials in the portal's words, and one list of its queues, topics and subscriptions, dead letters first, then anything not Active, then the rest by name, in the portal's columns: Status, Active, Dead-letter, Scheduled, Transfer, Transfer dead-letter, Size of Max size, and the component behind each.

**A topic's own counts read 0.** Azure keeps a topic's messages in its subscriptions, so the portal's topic count stays 0 while consumers are behind. The list shows a topic's row as its subscriptions' sum, "across 2 subscriptions", with each subscription under it. Believe the subscriptions.

`planton azure servicebus queues`, `topics` and `subscriptions` list one kind of entity; on a topic's own component, `subscriptions` lists that topic's.

## One queue, topic or subscription

```bash
planton azure servicebus show orders-prod --queue orders
planton azure servicebus show orders-prod --subscription order-events/bulk
```

An entity's page has the portal's Message Counts, its status and size, where it forwards and whether that entity exists, and each setting it declares beside Planton's record: "As recorded", "Differs: recorded 3", or "Azure default". A setting that differs changed outside Planton; every change goes through the component and a deploy, never the entity behind Planton's back.

A subscription's page lists its rules with each filter in full: a SQL filter (`total / qty > 100`), a correlation filter's exact matches, and Azure's `$Default`, named the catch-all when it matches everything. **A subscription that gets nothing** usually has a rule whose filter matches nothing it is sent. **A filter that errors** (a division by a property that is 0) dead-letters the message by default: the dead letters pile up on that subscription alone.

Counts are Azure Resource Manager's, as of the moment it answered, and every answer says when that was.

## What the messages say: peek

When someone asks why messages dead-letter, what a poison message says, or what is waiting in a queue, peek at it. Peek is Azure's own peek, and it takes nothing: no message is locked, no delivery count goes up, and nothing moves, so the queue's consumers never notice.

```bash
planton azure servicebus peek orders-prod --queue orders --dead-letter
planton azure servicebus peek orders-prod --subscription order-events/bulk --dead-letter --max 50
planton azure servicebus peek -r AzureServiceBusQueue/orders --env prod --from-sequence 43
```

It reads up to 50 messages, 10 by default: the active messages, the dead letters with `--dead-letter`, or the transfer dead letters with `--transfer-dead-letter`. It names the entity as `show` does, and a topic isn't peeked: its messages wait in its subscriptions. It prints a table (Sequence, Message ID, Enqueued, Delivery Count, State, Subject, Dead-letter Reason, Size), then each message:

- **A dead letter's reason first:** Dead-letter Reason, Dead-letter Error Description and Dead-letter Source. `MaxDeliveryCountExceeded` means the consumer abandoned or failed it as many times as the entity's Max Delivery Count; `TTLExpiredException` means it expired before anyone received it; anything else is the reason a subscription's filter or the consumer itself gave.
- **Service Bus's other facts** in the portal's words: State (Active, Scheduled or Deferred), Content Type, Correlation ID, Session ID, Expires At.
- **Application properties** with their type. A property named like a credential (`Authorization`, `Cookie`, or any name holding `token`, `secret`, `key`, `password` or `auth`) shows as set, with its length and a fingerprint (`set · 41 bytes · sha256 3f9a1c2e`), never its value.
- **The body:** JSON and XML pretty-printed; bytes that aren't text (Avro, protobuf) as base64 with their size; an AMQP value as JSON.
- **A peek carries up to 48 KB of each message.** A cut body says its full size and the command that reads it whole, `--whole-body <sequence>`, up to 256 KB. A message received or expired since is said so, and nothing is shown in its place.
- **The next page:** a peek that fills `--max` prints the same command with `--from-sequence` where it stopped.

Read the reason against the entity's page: `MaxDeliveryCountExceeded` on a queue whose Max Delivery Count is 3 means the consumer failed each of those messages three times, and the body shows what it choked on (a `qty` of 0, a missing field). Tell the person what the messages say and what it points to. Fixing the consumer is theirs; once it ships, the dead letters go back with a resubmit they run (below).

**A session-enabled queue or subscription:** Azure peeks its active messages only through a session receiver, which would take a session from its consumer, so Planton refuses it in those words. Its dead letters are never session-bound and peek as usual.

`-o json` writes the answer whole: each message with its `body_encoding` (text, base64 or amqp_value), `body_size_bytes` and `body_cut`.

## Send, resubmit and purge: the person's acts

Each changes what a consumer receives, so each takes Azure Service Bus Editor (or a Developer seat), asks why in a protected environment, is written to the Access Log before Azure is asked, and is never retried. **A coding agent is refused all three**, whatever its person's role: "coding agents don't send, resubmit or purge Azure Service Bus messages; a person with access can". Never try one to see; never reach for `az servicebus`, Service Bus Explorer or an SDK instead. Compose the command from what the peek and `show` told you, explain what it will do, and hand it to the person to run. The console does the same from the entity's page (**Send**) and the Messages tab (**Resubmit**, **Purge**).

**Send** one test message to a queue or a topic, never a subscription (send to its topic). The body comes from `--body`, `--body-file` or `--body-file -`; `--property name=value:type` adds an application property; `--message-id`, `--subject`, `--correlation-id`, `--session-id` (required on a session-enabled entity), `--partition-key`, `--reply-to`, `--to`, `--ttl` and `--schedule-at` set the rest.

```bash
planton azure servicebus send orders-prod --queue orders --body-file ./order.json --content-type application/json
planton azure servicebus send orders-prod --topic order-events --body-file ./order.json --property tier=bulk --reason "check billing after the fix"
```

Before it sends, it names who receives the message: the queue's consumers, the queue it forwards to, or each subscription of a topic, "receives everything" or "if its rules match". Where duplicate detection is on, Azure silently drops a message whose Message ID it saw within its window, so a repeated test send with the same id never arrives. The answer is the Message ID Azure took: Azure has it, which says nothing yet of the consumer. "May have arrived" means the answer never came back; peek for that Message ID before anyone sends again.

**Resubmit** puts dead letters back once their cause is fixed, and removes each original only once Azure accepted its copy (the portal's Re-send leaves the original behind). `--sequence <n>` names the dead letters a peek showed (repeat it, up to 50), or `--oldest N` takes the oldest (up to 500); `--dead-letter` (the default) or `--transfer-dead-letter` picks the subqueue.

```bash
planton azure servicebus resubmit orders-prod --queue orders --sequence 41 --sequence 42
planton azure servicebus resubmit orders-prod --subscription order-events/billing --oldest 100 --reason "billing fixed in v2.4.1"
```

- The copy keeps the body, Message ID, content type and application properties, never the dead-letter reason, and gets a new sequence number. Dead letters not chosen stay untouched.
- A queue's copy goes back to the queue; a transfer dead letter to the entity that forwards it. A subscription's copy goes through its topic, so every other subscription whose rule matches gets it too: say so before the person runs it. A subscription whose rules filter is refused ("service_bus_filtering_subscription"): the copy might never come back, and a message its filter refused fails it again. The fix is the rule.
- The answer names each outcome: **went back**; **stayed** (Azure refused the copy, with its reason); **held for duplicate detection** (Azure would drop the copy as a repeat, with the time it can go back: run it again after then); **copied, still dead-lettered** (the copy arrived, but the original's lock ran out first, so the original is still in the dead-letter queue: it needs no second resubmit, and a second one would send the message again); **not found** (received, expired or resubmitted since the peek); **not reached** (the run's time ran out first). And how many remain, with the command that goes on.

**Purge** removes one subqueue's messages for good: `--active`, `--dead-letter` or `--transfer-dead-letter`. It reads the count first, asks with it, and stops there or at the first message enqueued after it began, so it never chases a live producer. Scheduled and deferred messages stay, locked messages come back when their lock ends, and the other subqueues are untouched. An auto-forwarding or session-enabled entity's Active isn't purged.

```bash
planton azure servicebus purge orders-prod --queue orders --dead-letter
planton azure servicebus purge orders-prod --subscription order-events/bulk --active --reason "load test leftovers"
```

The answer says how many went, how many of those arrived after it began, and what Azure counts after. A large subqueue takes more than one run; each run is its own act. Azure Monitor counts purged messages as Outgoing, so the chart's spike is the purge, not a consumer.

Each of the three is refused before Azure is asked, with its reason, when the entity can't take it: Send Disabled (`service_bus_send_disabled`), Receive Disabled (`service_bus_receive_disabled`), a message over the entity's size (`service_bus_message_too_large`). Read the entity's status on `show` and say what it is; changing it goes through the component.

## Charts

```bash
planton azure servicebus metrics orders-prod --range 24h
planton azure servicebus metrics orders-prod --queue orders --range 7d
```

`--range 1h|6h|24h|7d` (1h by default), from Azure Monitor in Azure's names: Incoming Messages and Outgoing Messages, Active and Dead-lettered messages (the maximum in each point), and for the namespace Server Errors, User Errors and Throttled Requests. A namespace's lines are the whole namespace, then each queue and topic, busiest first.

- **Outgoing counts every delivery, including messages abandoned and delivered again.** A consumer that keeps abandoning the same 12 messages reads 36 outgoing and nothing done. Never read Outgoing as work completed.
- **Azure Monitor lags the counts.** Its dead-letter line can read 11 while Azure Resource Manager already holds 17. The counts now are `show`'s; the charts are history.
- **A subscription has no series:** Azure Monitor keeps none for one. Chart its topic, and read the subscription's counts with `show`.
- A line Azure Monitor reported nothing for says "No messages in this range", never zero.

On the platform-tools arm, `get_azure_service_bus_metrics` takes the same component and `range`.

## Who may do what

Three kinds of act, each its own permission, held in the environment of every component that claims what is read: the namespace's, and for a queue or topic also its own, for a subscription also its own and its topic's.

| Act | Who, by default | In a protected environment |
|---|---|---|
| Look (health, list, one entity's page, charts) | Azure Service Bus Viewer, Azure Service Bus Reader, Developer, Organization Owner, Infrastructure Admin, Auditor, Release Approver | As anywhere |
| Peek at messages | Azure Service Bus Reader, Developer, Organization Owner | As anywhere |
| Send, resubmit, purge | Azure Service Bus Editor, Developer, Organization Owner | Only a grant on that environment itself, and each asks why (`--reason`) |

A row you can't open is still listed, by name, and the list says why. Azure Service Bus Viewer looks and never peeks: peek is withheld with "Azure Service Bus Reader reads messages". Send, Resubmit and Purge are withheld from a Reader the same way, naming Azure Service Bus Editor. A send and a resubmit are also asked everywhere the message lands (each subscription of a topic, each forward's target); a place the person can't see is never named. **A coding agent** looks and peeks wherever its holder may, peeks through the CLI only, and never sends, resubmits or purges. Granting a role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant azure-service-bus-viewer --to priya@acme.com --env prod
planton grant azure-service-bus-reader --to ravi@acme.com --env prod
planton grant azure-service-bus-editor --to ravi@acme.com --env staging
```

Without `--env` the grant covers the whole organization.

## Who did what: the Access Log

```bash
planton azure servicebus access-log orders-prod.servicebus.windows.net --since 168h
planton azure servicebus access-log orders-prod --queue orders --act peek --since 720h
```

Every look, peek, send, resubmit and purge is a line in the organization's Access Log before Azure is asked, with who (and whether a coding agent acted), the act, the namespace and the entity, the Azure subscription and resource group, the connection, and how it ended. Each peek is its own line: the subqueue, how many it asked for and from which sequence number, how many messages it read and their sequence numbers. A send's line keeps the Message ID, the body's size and SHA-256, the content type and the properties' names; a resubmit's, the sequence numbers and each one's outcome; a purge's, the count it stopped at and how many went; each keeps the reason given. Never a body or a property's value. Sends, resubmits and purges are also cards in Organization Activity. A read whose line can't be written doesn't happen. Naming the namespace reads its lines, its queues', topics' and subscriptions' included; `--queue`, `--topic` or `--subscription <topic>/<name>`, or an entity's own `-r`, narrows to that entity's, whichever component each look was opened on. `--act look|peek|send|resubmit|purge`, `--person`, `--since`, `--until` and `--env` narrow it further. On the platform-tools arm, `list_azure_service_bus_access_entries` takes the same filters, the namespace named by the place `get_azure_service_bus_namespace` returns (`azure_subscription_id`, `resource_group`, `namespace_name`) with `queue`, `topic` or `subscription`. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When Azure refuses

"Azure refused … Microsoft.ServiceBus/namespaces/read" (or `…/queues/read`, `…/topics/read`, `…/topics/subscriptions/read`, `…/topics/subscriptions/rules/read`, `Microsoft.Insights/Metrics/Read`) means the connection's grant lacks Azure Service Bus Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Azure refuses on its own (a subscription's rules, the charts) is named while the rest reads. The Azure subscription not registered for Microsoft.ServiceBus is said so. Throttling is said in Azure's words; ask again shortly.

A peek, resubmit or purge Azure refuses for `Microsoft.ServiceBus/namespaces/messages/receive/action`, or a send or resubmit refused for `Microsoft.ServiceBus/namespaces/messages/send/action`, means the connection's grant predates that act: the same update of the grant adds it. A peek the namespace's network rules refuse is the namespace's network setting (its public access or firewall), never a missing grant.

## If they ask

- **Does peeking change anything?** No. It is Azure's own peek: no lock, no delivery count, nothing moved. A consumer reading the queue at the same moment gets every message as before.
- **Why does Planton's connection need a receive permission to peek?** Azure has no peek-only permission: reading a message's body at all takes its receive data action, which would also allow a receive that takes a message. Planton offers peek alone. It receives only when a person holding Azure Service Bus Editor resubmits or purges, each recorded; Planton's roles draw the line Azure's don't. The grant stays in the person's own Azure account, where they can narrow or remove it.
- **Does Planton keep the messages?** The Access Log keeps who peeked, where, the subqueue, how many and their sequence numbers; never a body or a property's value. Credential-named properties are never shown.
- **Can my agent peek in production?** Where its person holds Azure Service Bus Reader or a Developer seat, through the CLI only, and each peek is its own Access Log line.
- **Can my agent resubmit the dead letters for me?** No. Planton refuses a coding agent every send, resubmit and purge, whatever its person may do. The agent reads the dead letters, says why they died, and gives you the command to run.
- **Will a resubmit lose a message or send it twice?** The original is removed only after Azure accepted its copy, and a copy Azure would silently drop as a duplicate of its own original isn't sent (if another message reused the Message ID inside the window, Azure drops the copy as that message's repeat, without an error, and Planton can't see it). Azure has no transaction, so a copy can arrive while its original's lock ran out; the answer names that one as "copied, still dead-lettered".
- **Does a purge keep anything?** No copy is kept. It removes only the subqueue named, up to the count it showed; scheduled and deferred messages stay.

## What this doesn't do

It never receives a message for a consumer, never reads a key or connection string, and never changes what an entity declares. It doesn't edit a message before resubmitting it, cancel a scheduled message, resubmit a filtering subscription's dead letters, or purge or resubmit a session-enabled entity's Active messages. Peek shows up to 256 KB of a body, Standard's largest message; a Premium message over that shows its size and its first 256 KB. A coding agent never does message work itself, through Planton, `az servicebus`, Service Bus Explorer or an SDK holding the namespace's key: it hands the person the command.
