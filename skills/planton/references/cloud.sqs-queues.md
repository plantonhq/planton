---
title: Amazon SQS Queues Through Planton
description: An Amazon SQS queue Planton deployed (an AwsSqsQueue component), read without an AWS login. Covers whether the queue is backing up (Failing, Not Deleting, Falling Behind, Keeping Up, Idle, or a dead-letter queue Planton can't read), its counts and oldest message, its dead-letter queue's depth and age on the source's own page, who reads it (Lambda triggers and EventBridge pipes, checked against AWS's two recommendations) and which Planton components send to it, CloudWatch's backlog, age, flow and dead-letter lines, its settings beside Planton's record, its policy in words, reading what a dead-letter queue's messages say (inspect, which gives every message back), polling, returning and deleting messages, sending a test message, purging a queue, and redriving a dead-letter queue (the person's acts, never an agent's), a dead-letter queue's redrive history and whether failures still arrive, the Access Log, the MCP tools, who may do what, and what a refusal means. Read when someone asks whether a queue is backing up, why messages land in the dead-letter queue, what the failed messages say, to delete a poison message, to send a test message, to empty a queue, to move dead-lettered messages back after a fix, who started a redrive, why Lambda reports no errors while messages fail, whether a consumer is set up the way AWS advises, or what a queue's policy lets in.
---

# Amazon SQS Queues Through Planton

A person asks whether their queue is backing up, why orders keep landing in the dead-letter queue, what the failed orders say, or why their worker reports no errors while messages fail. Planton answers without an AWS login: through `planton aws sqs` on the CLI arm, through the platform's SQS tools on the platform-tools arm. Each read and act is judged in the queue component's environment and written to the organization's Access Log before AWS is asked. A coding agent reads a dead-letter queue's messages through `planton aws sqs inspect` only, and reads its redrive history; polling, returning, deleting, sending, purging and redriving are the person's. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name the queue once

- By its URL or ARN, as SQS's own tools name it: `planton aws sqs get https://sqs.us-east-1.amazonaws.com/123456789012/orders`. Planton finds the AwsSqsQueue component whose last deploy recorded it.
- By the component: `-r AwsSqsQueue/<slug> --env <env>`, or the whole `-r <org>/<env>/AwsSqsQueue/<slug>`. In a script, write the whole form.
- `planton aws sqs ls` lists the queues Planton deployed that you may see.

On the platform-tools arm, `find_aws_sqs_queues` lists them, and `get_aws_sqs_queue` takes `org`, `env` and `slug`, and `part` (overview, consumers, metrics with `range`, settings, or policies). On a dead-letter queue, the overview also carries its redrive history and whether failures still arrive. No MCP tool returns a message, and none sends or moves one: messages are read through the CLI, and the acts are the person's.

A component not deployed yet or torn down is said so, and AWS isn't asked. A queue deleted in AWS outside Planton, recreated without Planton's mark, or carrying another component's mark is said so too: only the queue the component deployed is shown.

## Is it backing up?

```bash
planton aws sqs get orders-queue-url-or-arn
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
planton aws sqs consumers orders-queue-url-or-arn
```

- **Lambda triggers** (each with its state, batch size, batching window and whether it reports partial batch failures) and **EventBridge pipes**, each named by its Planton component when exactly one you may see deploys it. Workers on ECS, EC2 or Kubernetes poll SQS without SQS knowing them, so no tool can list them; the answer says so once.
- **AWS's two recommendations, in AWS's numbers:** a visibility timeout at least six times the function's timeout, and a redrive limit of at least 5 with a Lambda consumer (throttled invocations alone can otherwise dead-letter valid messages). Only a failing check is named.
- **"Lambda reports no errors."** With partial batch responses on, a failed message is a normal reply, so the function's Errors metric stays 0 while messages dead-letter. When the dead-letter queue fills and the function reports no errors, believe the dead-letter queue, and compare received with deleted.
- **Producers:** the Planton components that send to the queue (an SNS subscription, an EventBridge rule, a pipe's target), each with whether the queue lets it send: its policy first, then its KMS key, judged the same way the SNS view judges a subscribed queue. A queue under AWS's managed key for SQS (`alias/aws/sqs`) reads "the queue's key doesn't let it send" even when its policy admits the producer, because no service may use that key; when the queue refuses, the answer says what it is missing. Producers outside Planton aren't guessed.

## What the messages say: inspect

SQS has no read that leaves a message alone. Every receive hides the message for a while and counts toward the queue's redrive limit, so a careless look can move a message into the dead-letter queue. Planton reads messages two ways, and which one a queue takes is the server's call, judged live.

**Inspect** reads a queue nothing consumes, most often a dead-letter queue, in one look, and gives every message back before it answers:

```bash
planton aws sqs inspect orders-dlq --env prod
planton aws sqs inspect orders-dlq --env prod --max 50 -o json
```

- **What it shows:** up to 50 messages (`--max`, 10 when left out), each with its id, when it was sent, how many times it was received, its size, its group on a FIFO queue, the queue it was moved from, its attributes, and its body. A JSON body is pretty-printed, bytes that aren't text are said as base64, and a body over 48 KiB is cut with its full size said. `-o json` gives the answer whole, for reading many messages at once.
- **Nothing is held, and nothing moves.** A second look may show some of the same messages. The look prints how many it read against how many SQS counted, so say "10 of about 50", never "that's all". A FIFO queue shows up to 10 of each message group in one look.
- **Nothing consumes it** means: no Lambda trigger, no EventBridge pipe, no redrive policy of its own, no redrive moving its messages out, and nothing deleted from it in the last 24 hours that a redrive or the person's own Delete through Planton doesn't explain (a worker SQS can't see deletes what it reads). So right after a redrive, or after the person deletes a poison message from a poll, the dead-letter queue can still be inspected. On any other queue Planton refuses the look, naming what consumes it, and points to a poll, which reads any queue and is the person's.
- **Who:** AWS SQS Reader or a Developer seat in the queue's environment; a protected environment doesn't stop it. A coding agent inspects wherever its person may, through the CLI only.
- **A body is the person's data.** Read it for the question in front of you (why did these orders fail?), quote only what answers it, and never copy bodies into a file, an issue or a chat beyond that.

## Taking messages: poll, return and delete are the person's

**Poll** receives up to 10 messages in one receive and holds them from the queue's consumers for 60 seconds. A coding agent never polls, returns or deletes a queue's messages: the server refuses it in the agent rule's own words, whatever role its person holds. When a poll is what the person needs (to read a queue something consumes, or to delete a poison message), say what it costs and hand them the command:

```bash
planton aws sqs poll orders-dlq --env prod --max 1 --delete --reason "Poison order o-1042, fixed upstream"
```

- **It asks first, with the cost in this queue's numbers:** each receive counts toward the redrive limit, and a message received for the limit's time moves to the dead-letter queue on its next receive, even a receive that shows nobody anything. Each message then shows "Received 3 of 3" and "Its next receive moves it to orders-dlq".
- **It prints, then gives every message back.** With `--delete`, a second question lists each message by id, and they are deleted instead. SQS keeps no copy; a delete is also a card in Organization Activity.
- **Inside the minute only.** After the hold, SQS answers a delete "success" and deletes nothing, so Planton refuses with **The Poll's Minute Ended** and deletes nothing.
- **Who:** AWS SQS Editor or a Developer seat in the queue's environment. In a protected environment only a grant made on that environment reaches it, and it asks why (`--reason`).

## Sending, purging and redriving are the person's

A coding agent never sends, purges or redrives: the server refuses it in the agent rule's own words, whatever role its person holds. When the person needs one, say what it does in this queue's numbers and hand them the command. Each asks first, and `--yes` is their yes ahead of time.

**Send a test message** to check a consumer end to end:

```bash
planton aws sqs send orders --env staging --body-file ./order.json --attribute event_type=String:order.placed
planton aws sqs send ledger.fifo --env staging --body "ledger entry" --group-id account-42 --dedup-id entry-1001
```

- **It is a real message:** the queue's consumer receives it, and the question names what consumes the queue. The body is sent exactly as given (`--body`, `--body-file`, or `--body-file -` for standard input). `--attribute name=Type:value` takes String (the default), Number or Binary as base64, each with an optional custom label (`Number.float`), up to 10. A standard queue takes `--delay` (1s to 15m). A FIFO queue requires `--group-id`; without `--dedup-id`, Planton sends the send's own Access Log line id as the deduplication ID, so the send can't repeat another, unless the queue deduplicates by content. A message larger than the queue's own maximum is refused, naming both sizes, and nothing is sent.
- **The answer is SQS's message id,** its sequence number on a FIFO queue, and SQS's MD5 of the body. SQS took the message; that says nothing yet of the consumer. "Accepted as a duplicate of a message sent in the last 5 minutes; nothing new is delivered" appears only when Planton recorded the first send. When it can't tell, the answer says whether it is new is not known, because a send made outside Planton with the same deduplication ID would be answered the same way.
- The line keeps the body's size and the attributes' names, never the body or a value. A send is also a card in Organization Activity.

**Purge** deletes every message in a queue:

```bash
planton aws sqs purge sqs-lab-quiet --env staging
```

- **It asks with every count read just before:** available, in flight and delayed, plus anything sent in the next 60 seconds. SQS keeps no copy. A purge is also a card in Organization Activity, with those counts.
- **SQS may still be removing messages for up to 60 seconds,** and takes one purge of a queue a minute. A purge Planton recorded less than a minute ago is refused before anything is asked; one made outside Planton is refused in SQS's own words.

**Redrive** moves a dead-letter queue's messages back once the consumer is fixed. Read the history first; an agent may:

```bash
planton aws sqs redrive history orders-dlq --env prod
planton aws sqs redrive start orders-dlq --env prod --reason "Worker fixed in v2.4.1"
planton aws sqs redrive cancel orders-dlq --env prod
```

- **Whether failures still arrive** heads the history, from two CloudWatch signals: when the dead-letter queue last grew ("No new messages have reached this DLQ since 05:12"), and its sources' received against deleted over the last 15 minutes, which a redrive or a purge doesn't move. CloudWatch runs 1 to 2 minutes behind. A signal it couldn't give reads unknown, never "no new failures". When failures still arrive, say so before handing over a start: "Redriven messages get new message IDs and a fresh retention clock. If the consumer still fails, they return here."
- **Every redrive names one destination.** Left out, it is the dead-letter queue's one source; with several, `--to` names it (a slug, the whole `org/env/AwsSqsQueue/slug`, or its URL or ARN), and every message goes there, including any that came from another queue. SQS's own default, each message back to the queue recorded on it, can reach a queue Planton never judged, so Planton never asks for it. The destination is a queue Planton deploys, of the same type, in the same account and region.
- **It is judged at the dead-letter queue and at the destination.** An environment the person can't see is never named: the refusal says only that the redrive reaches somewhere they may not change. `--rate N` moves up to N a second (1 to 500); left out, SQS chooses by the backlog.
- **SQS runs one redrive from a queue at a time:** a start is refused while one runs. A cancel names only the queue; the server reads the running redrive from it, and SQS stops within moments. Messages already moved stay where they were moved.
- **The history** lists the up to 10 redrives SQS keeps, newest first, each with SQS's estimate in words, "Moved 23 · about 50 to move", never a bare percentage (SQS estimates once, at the start), its destination, its rate, who started it through Planton, "Started outside Planton", or "Planton asked; AWS's answer didn't arrive", who cancelled it, and SQS's reason when it failed (a KMS key's refusal arrives here). A started redrive is a card in Organization Activity.
- **SQS redrives only a dead-letter queue an SQS queue names.** The dead-letter queue of an SNS subscription, an EventBridge target or a Lambda function can be inspected, not redriven.

## Metrics

```bash
planton aws sqs metrics orders-queue-url-or-arn --range 3h
```

`--range 1h|3h|12h|1d|3d|1w` (1h by default). Four stories from CloudWatch: the backlog (available and in flight), the age of the oldest message against the retention period, the flow (sent, received and deleted together), and the dead-letter queue's depth, with each Lambda consumer's invocations, errors and throttles on the same clock. Points are one minute apart and approximate. A gap is a minute CloudWatch reported nothing, never zero.

## Settings and policy

```bash
planton aws sqs settings orders-queue-url-or-arn
planton aws sqs policies orders-queue-url-or-arn
```

Each setting SQS applies (visibility timeout, retention, delivery delay, receive wait, maximum size, FIFO and deduplication, encryption, the redrive and redrive allow policies) is shown beside Planton's record: as recorded, differs (with Planton's value), or AWS's default ("AWS default (4 days)"). Whether the queue drifted has one judge, the component's own drift check, carried as it found it. Every change goes through the component and a deploy, never the queue behind Planton's back. The policy reads statement by statement as what AWS enforces, with the JSON beside it.

## Who may do what

Each act's permission is held in the component's environment:

| Act | Who, by default | In a protected environment |
|---|---|---|
| Look (counts and verdict, dead-letter queue, consumers, metrics, settings, policy) | AWS SQS Viewer, AWS SQS Reader, AWS SQS Editor, Developer, Organization Owner, Infrastructure Admin, Auditor, Release Approver | As anywhere |
| Inspect a queue nothing consumes | AWS SQS Reader, AWS SQS Editor, Developer, Organization Owner | As anywhere |
| Poll, and return or delete what the poll holds | AWS SQS Editor, Developer, Organization Owner | Only a grant made on that environment, and it asks why (`--reason`) |
| Send, purge, start or cancel a redrive | AWS SQS Editor, Developer, Organization Owner | Only a grant made on that environment, and it asks why (`--reason`) |

The dead-letter queue's numbers are judged in its own component's environment, and a redrive in its destination's too. **A coding agent** looks, inspects and reads redrive history wherever its holder may, and never polls, returns, deletes, sends, purges or redrives. Tell the person before trying when you expect a refusal. Granting a role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant aws-sqs-viewer --to priya@acme.com --env prod
planton grant aws-sqs-reader --to leo@acme.com --env prod
planton grant aws-sqs-editor --to leo@acme.com --env staging
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton aws sqs access-log orders-queue-url-or-arn --since 168h
```

Every look and act is a line in the organization's Access Log before AWS is asked, with who (and whether a coding agent acted), the act, the queue, the AWS account and region, the connection, and how it ended. A look at a dead-letter queue from its source's page is the dead-letter queue's own line. An inspect, poll, return or delete names its messages by id with their receive counts and sizes, how many SQS read, gave back or deleted, and the reason. A send names the body's size, the attributes' names and SQS's message id; a purge, the counts it removed; a redrive, its destination and rate, and for a cancel how many it had moved. Never a body, an attribute's value or a receipt handle. `--act look|inspect|poll|return|delete|send|purge|start-redrive|cancel-redrive` narrows to one act (`planton aws sqs access-log --act delete` answers who deleted messages, `--act start-redrive` who started a redrive). An act whose line can't be written doesn't happen. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When AWS refuses

"AWS refused … sqs:GetQueueAttributes" (or `sqs:ListQueueTags`, `sqs:ListDeadLetterSourceQueues`, `cloudwatch:GetMetricData`, `lambda:ListEventSourceMappings`, `lambda:GetFunctionConfiguration`, `pipes:ListPipes`) means the connection's grant lacks Amazon SQS Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A grant made before SQS's message acts may lack the newer ones (`sqs:ReceiveMessage`, `sqs:ChangeMessageVisibility`, `sqs:DeleteMessage`, `sqs:ListMessageMoveTasks`, `sqs:SendMessage`, `sqs:PurgeQueue`, `sqs:StartMessageMoveTask`, `sqs:CancelMessageMoveTask`). A part AWS refuses on its own (the consumers, the metrics) is named while the rest reads. Throttling is said in AWS's words; SQS's and CloudWatch's limits are the account's, shared with the person's own console, so ask again shortly.

A queue encrypted with a customer managed key that won't let the connection decrypt refuses inspect and poll in KMS's words, naming the key and `kms:Decrypt`; a send into it needs `kms:GenerateDataKey`. A redrive into such a queue starts, then fails, and its history shows KMS's words as the reason. The key's policy is the customer's: propose the statement that grants the connection's role `kms:Decrypt` on that key, and never apply it uninvited. Planton's connection never holds it by itself.

**SQS's Answer Didn't Come Back** means SQS may or may not have done the act, and the sentence says when any message it received becomes visible again. Planton never asks again by itself. Never run the act again to find out: another receive counts against each message a second time, and another send delivers a second message. Read the queue with `planton aws sqs get`, or a redrive with `planton aws sqs redrive history`, whose "Planton asked; AWS's answer didn't arrive" names a start that happened after all.
