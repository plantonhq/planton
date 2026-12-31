---
title: Amazon SQS Queues Through Planton
description: An Amazon SQS queue Planton deployed (an AwsSqsQueue component), read without an AWS login. Covers whether the queue is backing up (Failing, Not Deleting, Falling Behind, Keeping Up, Idle, or a dead-letter queue Planton can't read), its counts and oldest message, its dead-letter queue's depth and age on the source's own page, who reads it (Lambda triggers and EventBridge pipes, checked against AWS's two recommendations) and which Planton components send to it, CloudWatch's backlog, age, flow and dead-letter lines, its settings beside Planton's record, its policy in words, reading what a dead-letter queue's messages say (inspect, which gives every message back), polling, returning and deleting messages (the person's acts, never an agent's), the Access Log, the MCP tools, who may do what, and what a refusal means. Read when someone asks whether a queue is backing up, why messages land in the dead-letter queue, what the failed messages say, to delete a poison message, why Lambda reports no errors while messages fail, whether a consumer is set up the way AWS advises, or what a queue's policy lets in.
---

# Amazon SQS Queues Through Planton

A person asks whether their queue is backing up, why orders keep landing in the dead-letter queue, what the failed orders say, or why their worker reports no errors while messages fail. Planton answers without an AWS login: through `planton sqs` on the CLI arm, through the platform's SQS tools on the platform-tools arm. Each read and act is judged in the queue component's environment and written to the organization's Access Log before AWS is asked. A coding agent reads a dead-letter queue's messages through `planton sqs inspect` only; polling, returning and deleting messages are the person's. Nothing here sends a message. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name the queue once

- By its URL or ARN, as SQS's own tools name it: `planton sqs get https://sqs.us-east-1.amazonaws.com/123456789012/orders`. Planton finds the AwsSqsQueue component whose last deploy recorded it.
- By the component: `-r AwsSqsQueue/<slug> --env <env>`, or the whole `-r <org>/<env>/AwsSqsQueue/<slug>`. In a script, write the whole form.
- `planton sqs ls` lists the queues Planton deployed that you may see.

On the platform-tools arm, `find_sqs_queues` lists them, and `get_sqs_queue` takes `org`, `env` and `slug`, and `part` (overview, consumers, metrics with `range`, settings, or policies). No MCP tool returns a message: messages are read through the CLI.

A component not deployed yet or torn down is said so, and AWS isn't asked. A queue deleted in AWS outside Planton, recreated without Planton's mark, or carrying another component's mark is said so too: only the queue the component deployed is shown.

## Is it backing up?

```bash
planton sqs get orders-queue-url-or-arn
```

One verdict leads, worst first:

- **Failing:** the dead-letter queue holds messages. Something the consumer received the redrive limit's number of times failed. It never reads healthy, whatever the source's own counts say.
- **Can't see the dead-letter queue / can't judge it:** the queue has a dead-letter queue Planton won't read for this person (they may not look at it, Planton didn't deploy it, or two components claim it). Whether messages fail can't be said, so it never reads healthy either.
- **Not Deleting:** far more messages were received than deleted in the last 15 minutes. Messages are received and come back. On a queue with no dead-letter queue this is the only sign of a poison message, because SQS's age of oldest message leaves out messages received three times or more.
- **Falling Behind:** the oldest message is older than the visibility timeout times the redrive limit, or older than a tenth of the retention period.
- **Keeping Up**, or **Idle:** AWS stops reporting a queue's metrics after 6 hours with nothing sent, received or deleted.

Below it: messages available, in flight and delayed (SQS's approximate counts), and the age of the oldest message from CloudWatch, a minute or two behind.

**The dead-letter queue is on the source's page:** how many messages it holds, the oldest, how many receives moved them ("moved after 3 receives"), and how long it keeps them. On a standard queue a message's retention counts from its original send, so a dead-letter queue that keeps messages no longer than the source can drop a message soon after it arrives; the answer warns when that is so.

## Who reads it, and who sends to it

```bash
planton sqs consumers orders-queue-url-or-arn
```

- **Lambda triggers** (each with its state, batch size, batching window and whether it reports partial batch failures) and **EventBridge pipes**, each named by its Planton component when exactly one you may see deploys it. Workers on ECS, EC2 or Kubernetes poll SQS without SQS knowing them, so no tool can list them; the answer says so once.
- **AWS's two recommendations, in AWS's numbers:** a visibility timeout at least six times the function's timeout, and a redrive limit of at least 5 with a Lambda consumer (throttled invocations alone can otherwise dead-letter valid messages). Only a failing check is named.
- **"Lambda reports no errors."** With partial batch responses on, a failed message is a normal reply, so the function's Errors metric stays 0 while messages dead-letter. When the dead-letter queue fills and the function reports no errors, believe the dead-letter queue, and compare received with deleted.
- **Producers:** the Planton components that send to the queue (an SNS subscription, an EventBridge rule, a pipe's target), each with whether the queue lets it send: its policy first, then its KMS key, judged the same way the SNS view judges a subscribed queue. A queue under AWS's managed key for SQS (`alias/aws/sqs`) reads "the queue's key doesn't let it send" even when its policy admits the producer, because no service may use that key; when the queue refuses, the answer says what it is missing. Producers outside Planton aren't guessed.

## What the messages say: inspect

SQS has no read that leaves a message alone. Every receive hides the message for a while and counts toward the queue's redrive limit, so a careless look can move a message into the dead-letter queue. Planton reads messages two ways, and which one a queue takes is the server's call, judged live.

**Inspect** reads a queue nothing consumes, most often a dead-letter queue, in one look, and gives every message back before it answers:

```bash
planton sqs inspect orders-dlq --env prod
planton sqs inspect orders-dlq --env prod --max 50 -o json
```

- **What it shows:** up to 50 messages (`--max`, 10 when left out), each with its id, when it was sent, how many times it was received, its size, its group on a FIFO queue, the queue it was moved from, its attributes, and its body. A JSON body is pretty-printed, bytes that aren't text are said as base64, and a body over 48 KiB is cut with its full size said. `-o json` gives the answer whole, for reading many messages at once.
- **Nothing is held, and nothing moves.** A second look may show some of the same messages. The look prints how many it read against how many SQS counted, so say "10 of about 50", never "that's all". A FIFO queue shows up to 10 of each message group in one look.
- **Nothing consumes it** means: no Lambda trigger, no EventBridge pipe, no redrive policy of its own, nothing deleted from it in the last 24 hours (a worker SQS can't see deletes what it reads), and no redrive moving its messages out. On any other queue Planton refuses the look, naming what consumes it, and points to a poll, which reads any queue and is the person's.
- **Who:** SQS Reader or a Developer seat in the queue's environment; a protected environment doesn't stop it. A coding agent inspects wherever its person may, through the CLI only.
- **A body is the person's data.** Read it for the question in front of you (why did these orders fail?), quote only what answers it, and never copy bodies into a file, an issue or a chat beyond that.

## Taking messages: poll, return and delete are the person's

**Poll** receives up to 10 messages in one receive and holds them from the queue's consumers for 60 seconds. A coding agent never polls, returns or deletes a queue's messages: the server refuses it in the agent rule's own words, whatever role its person holds. When a poll is what the person needs (to read a queue something consumes, or to delete a poison message), say what it costs and hand them the command:

```bash
planton sqs poll orders-dlq --env prod --max 1 --delete --reason "Poison order o-1042, fixed upstream"
```

- **It asks first, with the cost in this queue's numbers:** each receive counts toward the redrive limit, and a message received for the limit's time moves to the dead-letter queue on its next receive, even a receive that shows nobody anything. Each message then shows "Received 3 of 3" and "Its next receive moves it to orders-dlq".
- **It prints, then gives every message back.** With `--delete`, a second question lists each message by id, and they are deleted instead. SQS keeps no copy; a delete is also a card in Organization Activity.
- **Inside the minute only.** After the hold, SQS answers a delete "success" and deletes nothing, so Planton refuses with **The Poll's Minute Ended** and deletes nothing.
- **Who:** SQS Editor or a Developer seat in the queue's environment. In a protected environment only a grant made on that environment reaches it, and it asks why (`--reason`).

## Metrics

```bash
planton sqs metrics orders-queue-url-or-arn --range 3h
```

`--range 1h|3h|12h|1d|3d|1w` (1h by default). Four stories from CloudWatch: the backlog (available and in flight), the age of the oldest message against the retention period, the flow (sent, received and deleted together), and the dead-letter queue's depth, with each Lambda consumer's invocations, errors and throttles on the same clock. Points are one minute apart and approximate. A gap is a minute CloudWatch reported nothing, never zero.

## Settings and policy

```bash
planton sqs settings orders-queue-url-or-arn
planton sqs policies orders-queue-url-or-arn
```

Each setting SQS applies (visibility timeout, retention, delivery delay, receive wait, maximum size, FIFO and deduplication, encryption, the redrive and redrive allow policies) is shown beside Planton's record: as recorded, differs (with Planton's value), or AWS's default ("AWS default (4 days)"). Whether the queue drifted has one judge, the component's own drift check, carried as it found it. Every change goes through the component and a deploy, never the queue behind Planton's back. The policy reads statement by statement as what AWS enforces, with the JSON beside it.

## Who may do what

Three acts, each its own permission, held in the component's environment:

| Act | Who, by default | In a protected environment |
|---|---|---|
| Look (counts and verdict, dead-letter queue, consumers, metrics, settings, policy) | SQS Viewer, SQS Reader, SQS Editor, Developer, Organization Owner, Infrastructure Admin, Auditor, Release Approver | As anywhere |
| Inspect a queue nothing consumes | SQS Reader, SQS Editor, Developer, Organization Owner | As anywhere |
| Poll, and return or delete what the poll holds | SQS Editor, Developer, Organization Owner | Only a grant made on that environment, and it asks why (`--reason`) |

The dead-letter queue's numbers are judged in its own component's environment. **A coding agent** looks and inspects wherever its holder may, and never polls, returns or deletes. Tell the person before trying when you expect a refusal. Granting a role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant sqs-viewer --to priya@acme.com --env prod
planton grant sqs-reader --to leo@acme.com --env prod
planton grant sqs-editor --to leo@acme.com --env staging
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton sqs access-log orders-queue-url-or-arn --since 168h
```

Every look and act is a line in the organization's Access Log before AWS is asked, with who (and whether a coding agent acted), the act, the queue, the AWS account and region, the connection, and how it ended. A look at a dead-letter queue from its source's page is the dead-letter queue's own line. An inspect, poll, return or delete names its messages by id with their receive counts and sizes, how many SQS read, gave back or deleted, and the reason; never a body, an attribute's value or a receipt handle. `--act look|inspect|poll|return|delete` narrows to one act (`planton sqs access-log --act delete` answers who deleted messages). An act whose line can't be written doesn't happen. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When AWS refuses

"AWS refused … sqs:GetQueueAttributes" (or `sqs:ListQueueTags`, `sqs:ListDeadLetterSourceQueues`, `cloudwatch:GetMetricData`, `lambda:ListEventSourceMappings`, `lambda:GetFunctionConfiguration`, `pipes:ListPipes`) means the connection's grant lacks Amazon SQS Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A grant made before SQS's message acts may lack the newer ones (`sqs:ReceiveMessage`, `sqs:ChangeMessageVisibility`, `sqs:DeleteMessage`, `sqs:ListMessageMoveTasks`). A part AWS refuses on its own (the consumers, the metrics) is named while the rest reads. Throttling is said in AWS's words; SQS's and CloudWatch's limits are the account's, shared with the person's own console, so ask again shortly.

A queue encrypted with a customer managed key that won't let the connection decrypt refuses inspect and poll in KMS's words, naming the key and `kms:Decrypt`. The key's policy is the customer's: propose the statement that grants the connection's role `kms:Decrypt` on that key, and never apply it uninvited. Planton's connection never holds it by itself.

**SQS's Answer Didn't Come Back** means SQS may or may not have done the act, and the sentence says when any message it received becomes visible again. Planton never asks again by itself. Never run a poll again to find out, since another receive counts against each message a second time: read the queue with `planton sqs get` instead.
