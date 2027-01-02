---
title: "Amazon SQS Queues"
description: "The SQS queues Planton deployed: whether one is backing up, its dead-letter queue, reading, sending and purging messages, redrives, and a record of every act"
icon: aws
order: 29
tags:
  - Cloud Ops
  - AWS
  - SQS
  - Access Log
---

# Amazon SQS Queues

Your team works with the SQS queues Planton deployed from Planton instead of the AWS console. Nobody needs an AWS sign-in. A queue's page answers the first question you have about a queue: is it backing up, and is anything failing? It brings the dead-letter queue's numbers onto the queue's own page, where the SQS console leaves them off. Each person and each coding agent sees and does only what their role allows in the queue's environment, and every look and every act is written down before it reaches SQS. The console, Planton Desktop and the `planton aws sqs` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> S[Your queue in SQS]
```

The [runner](/docs/runner) works inside your network, so your AWS credentials never leave it.

What it isn't: a way to change a queue. Its visibility timeout, retention, encryption, redrive policy and access policy change only through its AwsSqsQueue component and a deploy. It isn't a window onto your whole AWS account either: it covers only the queues Planton deployed.

## Open a Queue

A queue opens from its AwsSqsQueue component's page with **Open in Amazon SQS**. A dead-letter queue is a queue too, with its own page. The page leads with the queue's name, its environment, whether it is a standard or FIFO queue, its region and the connection it is read through. Its tabs are **Overview**, **Messages**, **Dead-Letter Queue** (on a queue that has one), **Redrive** (on a dead-letter queue an SQS queue names), **Consumers**, **Monitoring**, **Settings**, **Queue Policies** and **Access Log**. **AWS Console**, in the header, leaves Planton for the same queue in AWS and needs an AWS sign-in.

From the terminal, name a queue by its URL or ARN, as SQS's own tools do, by its component's name with `--env` (`orders --env prod`), or with `-r` as every Planton page opens it:

```bash
planton aws sqs ls --env prod
planton aws sqs get https://sqs.us-east-1.amazonaws.com/123456789012/orders
planton aws sqs get -r AwsSqsQueue/orders --env prod
```

`planton aws sqs ls` reads only Planton's records; it never asks AWS and never lists a queue Planton didn't deploy. A queue someone deleted or recreated outside Planton, or one carrying another component's tag, says so instead of showing something else.

## Is It Backing Up?

The **Overview** leads with one verdict, worst first, said with the queue's own numbers:

| Verdict | What it means |
|---|---|
| *Failing* | The dead-letter queue holds messages: a consumer received each one the redrive limit's number of times without deleting it. When nothing failed in the last 15 minutes, it reads like *3 Failed Messages Wait in orders-dlq* and points to the Monitoring range that shows when they failed |
| *Can't See the Dead-Letter Queue*, *Can't Judge the Dead-Letter Queue* | The queue has a dead-letter queue Planton doesn't read for you, so whether messages are failing can't be said. Never read as healthy |
| *Not Deleting* | At least 10 receives in the last 15 minutes, and at most half as many deletes: messages come back again and again |
| *Falling Behind* | The oldest message is older than the visibility timeout times the redrive limit, or older than a tenth of the retention period |
| *Keeping Up* | Messages arrive and are deleted, and nothing waits too long |
| *Idle* | The queue holds nothing, and either nothing was sent, received or deleted in the last 15 minutes or AWS reported nothing for 6 hours (AWS stops reporting an idle queue) |

A dead-letter queue's own page reads like *Holds 50 Failed Messages* and names the queues that sent them. Until CloudWatch answers, the verdict reads *Not Judged Yet*, never green.

*Not Deleting* exists because the usual signs can hide a poison message. SQS's age of oldest message leaves out a message received three times or more, so a backlog alone never shows it. A Lambda function that reports partial batch failures keeps its Errors metric at 0 while messages dead-letter; the verdict and the Consumers tab say so.

Below the verdict are **Messages Available**, **Messages in Flight**, the **Oldest Message** and the dead-letter queue's depth, then the last 15 minutes' flow. The counts are SQS's own approximate counts. CloudWatch's points are a minute apart and a minute or two behind, and the page says how old its numbers are.

**Monitoring** draws the backlog, the age of the oldest message, the flow (sent, received, deleted and empty receives), the dead-letter queue's depth and each Lambda consumer's invocations, errors and throttles, over 1 hour, 1 day, 1 week or since the queue was created. A minute CloudWatch didn't report is a gap, never zero.

```bash
planton aws sqs get orders --env prod
planton aws sqs metrics orders --env prod --range 1d
```

**Settings** leads with the component's own drift check, then shows each setting as Planton applied it beside SQS's value now: *In Sync*, *Changed*, or AWS's default where Planton leaves a setting to AWS. A change made outside Planton is put back by the next apply; **Edit in Template** keeps it. **Queue Policies** reads the queue's policy statement by statement, each as one sentence of what AWS enforces ("SNS topic orders-events may send messages"), with **View JSON**, and lists statements Planton recorded that SQS no longer holds.

```bash
planton aws sqs settings orders --env prod
planton aws sqs policies orders --env prod
```

## Who Reads It and Who Sends to It

**Consumers** lists the Lambda triggers and EventBridge pipes that read the queue. Each Lambda trigger shows its function, state, batch size and window, whether it reports partial batch failures, and the function's timeout. It is checked against AWS's two recommendations for a queue a function reads, named only when one fails:

- a visibility timeout at least six times the function's timeout, so a message doesn't come back while the function still handles it;
- a redrive limit of at least 5, so throttles alone don't dead-letter good messages.

**Edit in Template** opens the queue's component to fix it. Workers on ECS, EC2 or Kubernetes poll SQS directly and SQS doesn't say who they are, so the page says that once; their receives still show in the flow.

Below the consumers are the Planton components that send to the queue (an SNS subscription, an EventBridge rule or schedule, an S3 event notification, a pipe's target, a Lambda destination), each with whether the queue lets it send: *Admitted by the queue policy*, *The queue policy refuses it*, *The queue's key refuses it* (AWS's managed key `alias/aws/sqs` never lets a service use it), or *Not checked*. A refusal names what is missing in AWS's terms. Senders outside Planton aren't guessed.

```bash
planton aws sqs consumers orders --env prod
```

## The Dead-Letter Queue

On a queue with a dead-letter queue, the Overview carries its card: the number of receives that move a message there, the age of the oldest message there, and how long it keeps a message. A standard queue counts a message's retention from its original send, so a dead-letter queue that keeps messages no longer than its source can drop one soon after it arrives. The card warns *This Dead-Letter Queue Can Drop Messages Early* when that is so. A FIFO queue counts from the move.

The dead-letter queue is the one the queue's live redrive policy names, where AWS really moves messages. Planton reads it only when Planton deployed it too and you may look at SQS in its environment; that look is its own line in the Access Log. Otherwise the card says why its numbers aren't shown: a queue you can't see (never named), a queue Planton didn't deploy, two components that claim it, or an environment where you hold no SQS access. In each case the verdict says the dead-letter queue can't be judged.

The **Dead-Letter Queue** tab brings the dead-letter queue's redrive to the source, so you can see what failed and send it back without leaving your queue. A failing queue's verdict links to the dead-letter queue's messages.

## Read Messages: Inspect and Poll

SQS has no way to read a message and leave it alone. Every receive hides the message from consumers for a while and counts toward the queue's redrive limit, so a look can move a message into the dead-letter queue. So reading a message is an act, and the **Messages** tab offers the one that takes nothing from anyone it shouldn't. Planton decides which one to offer live, right before it reads.

**Inspect** reads up to 50 messages from a queue nothing consumes, most often a dead-letter queue, and makes every one visible again before it answers. A queue counts as consumed when a Lambda trigger or an EventBridge pipe reads it, it has a redrive policy of its own, a redrive is moving its messages out, or CloudWatch counted deletes from it in the last 24 hours that no redrive and none of your own Deletes through Planton explain. A redrive deletes each message it moves, and a Delete deletes what your poll held, so neither makes the queue look consumed: right after either, you can still inspect it. On any of those, Inspect isn't offered and the tab says what consumes the queue.

Each Inspect is still a receive. A message's receive count includes every Inspect, so a dead-letter queue's receive counts include earlier looks. A second Inspect may show some of the same messages. On a FIFO queue a look reads up to 10 messages from each message group, because SQS hides a group's next messages while one is received.

```bash
planton aws sqs inspect orders-dlq --env prod --max 50
```

**Poll** receives up to 10 messages from any queue and holds them for 60 seconds: hidden from the queue's consumers, each receive counted toward the redrive limit. It is how you return or delete a single message, a dead letter's too. Before it receives, Poll says its cost in this queue's numbers, such as "A message already received 3 times moves to orders-dlq on its next receive, even a receive that shows you nothing". Each message then shows its receive count against the limit ("Received 3 of 3"). **Return Now** and **Delete Message** act on one message, and **Return All** on every message still held. Leaving the page in Planton returns what is still held.

Return and Delete close 55 seconds into the hold. SQS answers a delete that arrives after it has made a message visible again with "success" and deletes nothing, so Planton refuses a late delete and says nothing was deleted. A deleted message is gone: SQS keeps no copy.

```bash
planton aws sqs poll orders --env staging --max 3
planton aws sqs poll orders --env prod --max 1 --delete --reason "Poison order o-1042, fixed upstream"
```

Each message opens to its ID, when it was sent and first received, its receive count, its size, its message group on a FIFO queue, the queue a dead letter was moved from, its attributes and its body. A body that isn't text shows as base64. A body is cut at 48 KiB on Inspect and 256 KiB on Poll, with its full size said. An attribute whose name says it holds a credential (Authorization, Cookie, or a name holding token, secret, key, password or auth) never shows its value: only that it is set, its length and the first 8 hex digits of its SHA-256, so you can check it is the token you expect without anyone reading it.

While a redrive moves a dead-letter queue's messages out, Inspect and Poll wait until it ends. A queue under a customer managed KMS key needs its key to let the connection decrypt; if it doesn't, the answer names the key and `kms:Decrypt`.

## Send, Purge and Redrive

None of these change what the queue declares. Each is asked once and never retried: a replayed send would deliver a second message.

**Send Message**, on the Messages tab, sends one real message that the queue's consumer receives like any other. Before it sends, Planton names what consumes the queue. You give a body, up to 10 attributes, and a delivery delay of up to 15 minutes on a standard queue. A FIFO queue takes a message group ID, which it requires, and a deduplication ID. Leave the deduplication ID out and Planton sends the send's own Access Log line ID, so the send can't repeat another, unless the queue deduplicates by content. A message larger than the queue's own maximum size is refused before anything is sent, naming both sizes. The answer is SQS's message ID (and sequence number on a FIFO queue) and its MD5 of the body: SQS took the message, which says nothing yet of its consumer. When SQS takes a FIFO send as a duplicate of one sent through Planton in the last 5 minutes, it delivers nothing new, and the answer says so.

```bash
planton aws sqs send orders --env staging --body-file ./order.json --attribute event_type=String:order.placed
planton aws sqs send ledger.fifo --env staging --body "ledger entry" --group-id account-42 --dedup-id entry-1001
```

**Purge**, in the header's More menu, deletes every message in the queue. Its dialog reads the counts as it opens (available, in flight and delayed), and you type `purge` to confirm. SQS keeps no copy. It may go on removing messages for up to 60 seconds, those sent in that minute included, and refuses a second purge until the minute ends, so Purge stays shut for that minute.

```bash
planton aws sqs purge orders-dlq --env staging --reason "50 test orders from the load run"
```

**Start Redrive**, on a dead-letter queue's Redrive tab or its source's Dead-Letter Queue tab, moves every message in the dead-letter queue to one queue Planton deployed, always named. With one source queue, that source is chosen already; with several, you choose. SQS's own default, each message back to the queue recorded on it, can reach a queue Planton never judged, so Planton never uses it. The destination must be a queue of the same type (standard or FIFO), in the same AWS account and region. A queue in an environment where you can't redrive is listed shut under its environment, with what it takes and **Request Access**. You can set a rate of 1 to 500 messages a second, or leave it to SQS.

```mermaid
flowchart TD
  A[Start Redrive on orders-dlq, to orders] --> B{May you redrive where orders-dlq is deployed?}
  B -->|No| X[Refused, nothing moves]
  B -->|Yes| C{May you change orders where it is deployed?}
  C -->|No| X
  C -->|Yes| D[Reason asked if either is protected, line written in the Access Log]
  D -->|SQS moves every message| E[orders: its consumer receives them]
  E -->|consumer still fails them| F[Back to orders-dlq]
```

Before it starts, Planton shows **Are Failures Still Arriving?** from two CloudWatch signals: when the dead-letter queue last grew (leaving out the minutes when Planton's own acts moved its count), and its sources' received against deleted over the last 15 minutes. Both run a minute or two behind, and an unknown signal never reads as "no new failures". Redriven messages get new message IDs and a fresh retention period. If the consumer still fails them, they return to the dead-letter queue. SQS runs one redrive per dead-letter queue at a time.

While a redrive runs, the tab shows where it moves messages, who started it and SQS's progress, such as "Moved 23 · about 50 to move". That second number is SQS's estimate from the start and is never revised. **Cancel Redrive** stops it within moments. Planton reads the running redrive from the dead-letter queue itself, so nobody can cancel another queue's redrive. Messages already moved stay where they were moved.

**Redrive History** lists the up to 10 redrives SQS keeps, newest first: each one's result, destination, rate, start time, who started and cancelled it through Planton, and SQS's reason when it failed. A redrive nobody started through Planton reads *Started outside Planton*. One whose start Planton asked for but whose answer never came back reads "Planton asked; AWS's answer didn't arrive".

```bash
planton aws sqs redrive history orders-dlq --env prod
planton aws sqs redrive start orders-dlq --env prod --reason "Worker fixed in v2.4.1"
planton aws sqs redrive start shared-dlq --env staging --to payments --rate 10
planton aws sqs redrive cancel orders-dlq --env prod
```

The dead-letter queue of an SNS subscription, an EventBridge target or a Lambda function can't be redriven, because SQS redrives only a dead-letter queue an SQS queue names. Its messages can still be inspected.

## Protected Environments Ask Why

In a [protected environment](/docs/security/authentication-and-authorization), Poll, Return, Delete, Send, Purge, Start Redrive and Cancel Redrive ask why first. The console asks in the act's dialog; the CLI takes `--reason`. The Access Log keeps the reason on the act's line. A redrive asks when either the dead-letter queue's or the destination's environment is protected. Looking and Inspect never ask.

A role granted on the whole organization stops at a protected environment for these acts: only a role granted on that environment itself lets you poll, send, purge or redrive there. Inspect is like reading logs: an organization-wide AWS SQS Reader grant reaches a protected environment.

## Who May Do What

| You want to | Console | CLI | Role in the queue's environment |
|---|---|---|---|
| Look at the verdict, counts, dead-letter queue, consumers, charts, settings, policy and redrive history | The queue's page | `planton aws sqs get`, `consumers`, `metrics`, `settings`, `policies`, `redrive history` | AWS SQS Viewer |
| Inspect a queue nothing consumes | Inspect Messages | `planton aws sqs inspect` | AWS SQS Reader |
| Poll, return and delete; send; purge; start or cancel a redrive | Poll for Messages, Send Message, Purge, Start Redrive, Cancel Redrive | `planton aws sqs poll`, `send`, `purge`, `redrive start`, `redrive cancel` | AWS SQS Editor |

Each role does everything the role above it does. The built-in Developer role does all of it, and so do Organization Owners. Infrastructure Admins, Auditors and Release Approvers look. Starting a redrive also needs AWS SQS Editor (or Developer) in the destination's environment. **Access**, in the queue's header, shows who can **Look**, **Read** and **Change** the queue and where each grant was made; **Grant Access** starts a grant on AWS SQS Viewer.

A coding agent works through the same `planton aws sqs` commands, or through Planton's MCP tools. Planton knows a coding agent by the key made for it, or when the CLI or MCP call comes from a coding agent's session. An agent looks, reads redrive history and inspects wherever its person may, and inspects only through the CLI. It never polls, returns, deletes, sends, purges, starts or cancels a redrive: Planton refuses each, whatever its person may do, and the agent hands the command to its person.

## Who Did What: the Access Log

Every look and every act made through Planton is a line, written before SQS is asked; an act whose line can't be written doesn't happen. Each line says who, the coding agent they acted through, the act, the queue, the AWS account and region, the connection and the environment, then how it ended.

- A look covers the same person's looks at the same queue for ten minutes, so the page's tabs and re-reads write one line. A dead-letter queue read beside its source is its own line, in its own environment.
- Every Inspect, poll, return, delete, send, purge and redrive start or cancel is its own line. It names what was asked (how many messages, the messages by ID, a send's size and attribute names, a redrive's destination and rate, your reason) and what SQS answered (each message's ID, receive count and size, a sent message's ID and MD5, the counts a purge removed, how far a cancelled redrive got).
- A line never holds a message body, an attribute's value or a receipt handle.

The queue's **Access Log** tab lists its own lines, and every runtime's lines are under **Infrastructure**, **Access Log**. Owners, Infrastructure Admins and Auditors read everyone's lines; anyone else reads their own.

Messages deleted, messages sent, purges and redrives started also appear in **Organization Activity** for Owners, Infrastructure Admins and Auditors, once SQS did them. Each links to its Access Log line.

On a keyless AWS connection, each act signs in to AWS as a session named `planton-` and its line's ID, so CloudTrail's events for it name the line, with no second log to join.

```bash
planton aws sqs access-log orders --env prod --since 168h
planton aws sqs access-log --act delete --since 720h
planton aws sqs access-log orders-dlq --env prod --act start-redrive
```

## What Planton Needs in AWS

The queue's AWS connection holds **Amazon SQS Operations**. You grant it when you connect your AWS account, or later with **Update the Grant** on the connection. It holds these actions:

| What Planton does | AWS actions | Resources |
|---|---|---|
| Read a queue, its tags (to confirm Planton deployed it) and the queues that name it as their dead-letter queue | `sqs:GetQueueAttributes`, `sqs:ListQueueTags`, `sqs:ListDeadLetterSourceQueues` | SQS queues |
| See whether a redrive is running, and its history | `sqs:ListMessageMoveTasks` | SQS queues |
| Inspect, poll, return and delete messages | `sqs:ReceiveMessage`, `sqs:ChangeMessageVisibility`, `sqs:DeleteMessage` | SQS queues |
| Send a message, and send into a redrive's destination | `sqs:SendMessage` | SQS queues |
| Purge a queue | `sqs:PurgeQueue` | SQS queues |
| Start or cancel a redrive | `sqs:StartMessageMoveTask`, `sqs:CancelMessageMoveTask` | SQS queues |
| Class the queue's KMS key and read a customer managed key's policy, to say whether a service may send (never a use of the key) | `kms:DescribeKey`, `kms:GetKeyPolicy` | all |
| Read the queue's metrics and its Lambda consumers' metrics | `cloudwatch:GetMetricData` | all |
| Find who reads the queue, and each function's timeout (never its code or environment) | `lambda:ListEventSourceMappings`, `lambda:GetFunctionConfiguration`, `pipes:ListPipes` | all |

What it doesn't hold matters as much. There is no `sqs:ListQueues`: Planton never lists the queues in your account, and finds a queue only from its own record of the component. There is no action that changes a queue's attributes or policy, or creates or deletes a queue: those change through the component's deploy.

A queue encrypted with a customer managed KMS key also needs that key's policy to let the connection use it: `kms:Decrypt` to read a message, and `kms:GenerateDataKey` and `kms:Decrypt` to send one. For a redrive, the dead-letter queue's key needs `kms:Decrypt` and the destination's key needs both. Those stay yours to grant on the key. A refusal names the key and the action, and a redrive refused by a key ends with SQS's failure reason in Redrive History.

AWS would let these actions reach every queue in the account. Planton itself acts only on queues it deployed: it checks on every call that the queue (and a redrive's destination) carries its component's tag. An act happens only when someone with the right role asks, and is written down first.

## CLI and MCP

Every command names a queue by its URL, its ARN, its component's name with `--env`, or `-r`. `-o json` or `-o yaml` gives the whole answer.

| Command | What it does |
|---|---|
| `planton aws sqs ls` | The queues Planton deploys that you can see, from Planton's records |
| `planton aws sqs get` | The Overview: the verdict, counts, the oldest message, the dead-letter queue |
| `planton aws sqs consumers` | Lambda triggers and pipes checked against AWS's recommendations, and the Planton components that send to it |
| `planton aws sqs metrics --range 1h` | CloudWatch's lines over `1h`, `3h`, `12h`, `1d`, `3d` or `1w` |
| `planton aws sqs settings` | Each setting beside Planton's record, and the drift check |
| `planton aws sqs policies` | The queue's policy in words |
| `planton aws sqs inspect --max 50` | Read up to 50 messages of a queue nothing consumes, giving every one back |
| `planton aws sqs poll --max 10` | Receive up to 10 messages, then give them back, or delete them with `--delete` |
| `planton aws sqs send` | Send one message, with `--body` or `--body-file` |
| `planton aws sqs purge` | Delete every message in the queue |
| `planton aws sqs redrive start`, `cancel`, `history` | Start, cancel and read a dead-letter queue's redrives |
| `planton aws sqs access-log` | The Access Log's SQS lines, narrowed with `--act`, `--person`, `--since` and `--until` |

Every act asks first, with its cost in this queue's numbers; `--yes` is that yes ahead of time, and `--reason` answers a protected environment.

A coding agent reads queues through three MCP tools: `find_aws_sqs_queues` lists the queues Planton deploys from its records, `get_aws_sqs_queue` reads one live (its overview, consumers, metrics, settings or policy, and on a dead-letter queue its redrives and whether failures still arrive), and `list_aws_sqs_access_entries` reads the Access Log's SQS lines. No MCP tool reads, receives or sends a message: an agent inspects through `planton aws sqs inspect`.
