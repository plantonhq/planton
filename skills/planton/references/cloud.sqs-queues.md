---
title: Reading Amazon SQS Queues Through Planton
description: An Amazon SQS queue Planton deployed (an AwsSqsQueue component), read without an AWS login. Covers whether the queue is backing up (Failing, Not Deleting, Falling Behind, Keeping Up, Idle, or a dead-letter queue Planton can't read), its counts and oldest message, its dead-letter queue's depth and age on the source's own page, who reads it (Lambda triggers and EventBridge pipes, checked against AWS's two recommendations) and which Planton components send to it, CloudWatch's backlog, age, flow and dead-letter lines, its settings beside Planton's record, its policy in words, the Access Log, the MCP tools, who may look, and what a refusal means. Read when someone asks whether a queue is backing up, why messages land in the dead-letter queue, why Lambda reports no errors while messages fail, whether a consumer is set up the way AWS advises, or what a queue's policy lets in.
---

# Reading Amazon SQS Queues Through Planton

A person asks whether their queue is backing up, why orders keep landing in the dead-letter queue, or why their worker reports no errors while messages fail. Planton answers without an AWS login: through `planton sqs` on the CLI arm, through the platform's SQS tools on the platform-tools arm. Each read is judged in the queue component's environment and written to the organization's Access Log before AWS is asked. Nothing here reads, receives or sends a message. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name the queue once

- By its URL or ARN, as SQS's own tools name it: `planton sqs get https://sqs.us-east-1.amazonaws.com/123456789012/orders`. Planton finds the AwsSqsQueue component whose last deploy recorded it.
- By the component: `-r AwsSqsQueue/<slug> --env <env>`, or the whole `-r <org>/<env>/AwsSqsQueue/<slug>`. In a script, write the whole form.
- `planton sqs ls` lists the queues Planton deployed that you may see.

On the platform-tools arm, `find_sqs_queues` lists them, and `get_sqs_queue` takes `org`, `env` and `slug`, and `part` (overview, consumers, metrics with `range`, settings, or policies).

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

## Who may look

Looking at a queue (its counts and verdict, its dead-letter queue, consumers, metrics, settings and policy) is one permission, held in the component's environment, and a protected environment doesn't stop it: SQS Viewer, Developer, Organization Owner, Infrastructure Admin, Auditor and Release Approver all look. The dead-letter queue's numbers are judged in its own component's environment. A key made for a coding agent looks wherever its holder may. Granting the role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant sqs-viewer --to priya@acme.com --env prod
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton sqs access-log orders-queue-url-or-arn --since 168h
```

Every look is a line in the organization's Access Log before AWS is asked, with who (and whether a coding agent acted), the queue, the AWS account and region, the connection, and how it ended. A look at a dead-letter queue from its source's page is the dead-letter queue's own line. A read whose line can't be written doesn't happen. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When AWS refuses

"AWS refused … sqs:GetQueueAttributes" (or `sqs:ListQueueTags`, `sqs:ListDeadLetterSourceQueues`, `cloudwatch:GetMetricData`, `lambda:ListEventSourceMappings`, `lambda:GetFunctionConfiguration`, `pipes:ListPipes`) means the connection's grant lacks Amazon SQS Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part AWS refuses on its own (the consumers, the metrics) is named while the rest reads. Throttling is said in AWS's words; SQS's and CloudWatch's limits are the account's, shared with the person's own console, so ask again shortly.
