---
title: Amazon SNS Topics Through Planton
description: An Amazon SNS topic Planton deployed (an AwsSnsTopic component, or any AwsSnsSubscription on it), read and tested without an AWS login. Covers the topic as SNS holds it, every subscription led by whether it will get its messages (Ready, Pending confirmation, Queue refuses this topic, Queue's key refuses this topic, Function refuses this topic, Couldn't check, Not checked) and who it belongs to, why a message didn't arrive, testing a sample message against every filter policy without sending it, CloudWatch's counts, the settings beside Planton's record, the access policy in sentences, whether delivery logs can be written and what each delivery said, reading a whole endpoint or an endpoint's reply (a recorded read), publishing a message and asking SNS to send a confirmation again (a person's acts, never an agent's), the Access Log, the MCP tools, who may do what (AWS SNS Viewer, AWS SNS Reader, AWS SNS Editor, Developer, the protected edge, the agent rule), and what a refusal means. Read when someone asks why a subscriber got nothing, whether a filter policy lets a message through, who a message would reach, why a queue never receives a topic's messages, why a delivery failed, whether delivery logging works, who may publish to a topic, to publish a test message, to resend a confirmation, who published, or who may publish.
---

# Amazon SNS Topics Through Planton

A person asks why their worker got nothing from a topic, whether their filter policy lets a message through, why the queue SNS calls Confirmed never receives a message, or to publish one test message and watch it land. Planton answers without an AWS login: through `planton aws sns` on the CLI arm, through the platform's SNS tools on the platform-tools arm. Each look, read and act is judged in the environment of the AwsSnsTopic component and written to the organization's Access Log before AWS is asked. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

You look, test filter policies and read. You never publish a message or ask SNS to send a confirmation again: both are a person's acts, and Planton refuses them to a coding agent. When the person wants one done, show them what it would reach and hand them the exact command.

## Name the topic once

- By its ARN, as SNS's own tools name it: `planton aws sns topic arn:aws:sns:us-east-1:123456789012:order-events`. Planton finds the AwsSnsTopic component whose last deploy recorded it.
- By a subscription's ARN, which opens its topic at that subscription.
- By the component: the slug (`planton aws sns topic order-events --env prod`), `-r AwsSnsTopic/<slug> --env <env>`, or the whole `-r <org>/<env>/AwsSnsTopic/<slug>`. `-r AwsSnsSubscription/<slug>` opens the topic that subscription is on, at its row. In a script, write the whole form.

Name it one way: an argument and `-r` together are refused. An environment left out is found among those the component lives in. `planton get AwsSnsTopic` lists the topics Planton deploys that you may see. Only a topic Planton deployed opens: a topic Planton didn't deploy isn't read, and a component not deployed yet or torn down is said so without asking AWS.

On the platform-tools arm, `find_aws_sns_topics` lists the topics (`org`, `envs`); `get_aws_sns_topic` takes `org`, `env` and `slug`, and `part` (topic, subscriptions, metrics with `range`, or settings); `read_aws_sns_delivery_logs` takes `org`, `env`, `slug`, `range` and `subscription_arn`; `list_aws_sns_access_entries` reads the Access Log. No tool tests a filter, reads the access policy, reads a whole endpoint or an endpoint's reply, publishes or asks for a confirmation: use the CLI for the first four, and hand the person the last two.

## The topic

```bash
planton aws sns topic order-events --env prod
```

Its ARN, type (Standard or FIFO, with a FIFO topic's deduplication, throughput scope and archive policy), display name, encryption, owner, SNS's own counts of its subscriptions (confirmed, pending and deleted, up to a minute behind), its delivery policy and which protocols log delivery status. Its encryption names the key once: not encrypted, AWS's managed key for SNS (`alias/aws/sns`, which no AWS service can publish through, so EventBridge, CloudWatch alarms and S3 events can't publish to it whatever its policy says), or a customer managed key, whose own key policy decides.

## Who subscribes, and will each get its messages?

```bash
planton aws sns subscriptions order-events --env prod
planton aws sns subscriptions -r AwsSnsSubscription/order-worker --env prod
```

Every subscription, worst first, each led by one verdict:

- **Ready.**
- **Pending confirmation:** it gets nothing until someone confirms it, and SNS deletes it 48 hours after the confirmation was requested.
- **Queue refuses this topic**, **Queue's key refuses this topic** or **Function refuses this topic:** the subscriber's policy, or a queue's KMS key, doesn't let SNS deliver for this topic, said in AWS's words with the grant it lacks. Every message to it fails. SNS's own console calls such a queue Confirmed; believe the verdict. A queue under AWS's managed key for SQS (`alias/aws/sqs`) can never take SNS's messages: it needs a customer managed key. `-o json` carries the one statement, as JSON, that the subscriber's policy needs (`neededStatementJson`); it is empty when no statement can fix it, as with `alias/aws/sqs`.
- **Couldn't check**, with why, or **Not checked:** a subscriber in another account, a key policy Planton can't read, or a protocol with nothing to read. Never treat either as Ready.

Each row says its subscriber and dead-letter queue with the Planton components behind them, its filter policy, raw delivery, and who it belongs to: its AwsSnsSubscription component, a component you can't see ("In Planton"), Added outside Planton, Deleted outside Planton, or Never confirmed. An email address or phone number is shown only masked (`n•••@acme.com`, `+•••42`) and an HTTP/S endpoint as its scheme and host. Never guess or rebuild a masked address.

A fix to a subscriber (its policy, its key) or to a subscription (its filter policy) is a change to that component in the person's chart: propose it, never apply it uninvited.

## Why didn't my message arrive?

The question people bring most. Work it in this order, saying each step's answer before the next:

1. **Is the subscription Ready?** `planton aws sns subscriptions order-events --env prod`. Pending gets nothing; a refusing queue or function loses everything.
2. **Does the message pass its filter policy?** Test the message the person's code publishes (below). A filtered-out message isn't a failure: SNS drops it for that subscription on purpose.
3. **Did SNS count it?** `planton aws sns metrics order-events --env prod --range 1d`. Published with nothing delivered points at the subscribers; Filtered out is the filter; Failed is a delivery. A publish the topic's access policy refuses leaves no count at all: read `planton aws sns access-policy order-events --env prod`.
4. **What did the delivery say?** `planton aws sns delivery-logs order-events --env prod --range 1d`, which first says whether the topic's deliveries can be logged at all.

## Test a sample message without sending it

Before you test, say what happens: Planton tests the sample against every confirmed subscription's filter policy as SNS would apply it, nothing is sent to anyone, the sample is never stored or put on the Access Log line, and the test is a look.

```bash
planton aws sns test-filter order-events --env prod --attribute event_type=String:order.placed
planton aws sns test-filter -r AwsSnsSubscription/order-worker --env prod --message-file ./order.json
```

`--attribute name=Type:value` gives a message attribute (Type is String, the default, Number, String.Array or Binary), repeated for each. The body comes from `--message`, `--message-file`, or `--message-file -` for standard input; a filter policy on the message body reads it when it is one JSON object. Write the sample from what the person's code actually publishes, and keep it outside their source tree (a temporary file), since it is a test input, not their code.

Each confirmed subscription answers **Reaches**, **Filtered out** (naming the clause that failed: "its filter wants type=refunded"), or **Planton can't tell** (a filter operator Planton doesn't evaluate, never a guess). Pending subscriptions read "Not confirmed, so it receives nothing". SNS applies a filter change up to 15 minutes late, so the answer is a preview of where a message lands, never a promise. The answer also says what publishing this message would reach: the endpoints no Planton component owns (masked), the environments it is judged in (protected ones marked), and whether the person may publish it. After, say which subscriptions it reaches and, for one filtered out, which clause and value differ.

## Metrics

```bash
planton aws sns metrics order-events --env prod --range 1d
```

`--range 1h|3h|12h|1d|3d|1w` (1h by default). AWS's own counts for the topic, each by CloudWatch's name with its sum and trend: published, delivered, filtered out (and filtered out for carrying no attributes), failed, redriven to a dead-letter queue, and failed to redrive. AWS counts per topic, never per subscription, and a filtered message is never a failure. A range AWS counted nothing in says so, never zero.

## Settings and the access policy

```bash
planton aws sns settings order-events --env prod
planton aws sns access-policy order-events --env prod
```

Each setting SNS applies (type, content-based deduplication, display name, encryption, delivery policy, archive policy, FIFO throughput scope, delivery status logging) is shown beside what Planton recorded at the last deploy: as recorded, differs (with the recorded value), or AWS's default when Planton leaves it to AWS.

The access policy reads statement by statement, each as one sentence of what AWS enforces ("Amazon EventBridge may publish, from rule order-rule"), marked as declared by Planton or added outside Planton, then the statements Planton declared that SNS no longer holds. A statement that lets an AWS service publish also says what the topic's key answers that service: nothing when it admits it, "The topic's key refuses Amazon EventBridge: it needs …" when it refuses it, or that Planton couldn't check. Read that as the reason a service the policy admits still can't publish. `-o json` gives each statement's JSON and the whole policy. A change to either goes through the AwsSnsTopic component and a deploy, never the topic behind Planton's back.

## Delivery logs: can it log, and what happened

```bash
planton aws sns delivery-logs order-events --env prod --range 3h
planton aws sns delivery-logs -r AwsSnsSubscription/order-worker --env prod --range 1d
```

**Whether deliveries can be logged leads**, one line per protocol: **Configured and permitted**, or the gap that stops it: "No role: the topic names none, so nothing is logged", "The role's trust doesn't admit SNS", "The role can't write to" its log group, or "Couldn't check". SMS logs are set for the AWS account, not the topic, and email never writes delivery logs. An empty read under a gap says the gap is why: say that before anything else, since no lines there proves nothing. Turning logging on is the AwsSnsTopic component's to declare: propose the change, never apply it uninvited.

Then the deliveries, newest first, over `--range 15m|1h|3h|1d|3d` (1h by default): one row per message and subscription with when, SNS's message id, the protocol, where it went, how it ended (**Delivered**, **Failed**, or **Moved to dead-letter queue**, never a success), the status code, the attempts, the dwell time, and AWS's own answer for a queue, function, stream or mobile push service ("User: sns.amazonaws.com is not authorized to perform: sqs:sendmessage ..."). `--subscription <arn>`, a subscription's ARN as the argument, or `-r AwsSnsSubscription/<slug>` keeps one subscription's deliveries. More than 200 matching lines leaves the oldest out, and the answer says so. SNS's newest lines can take a few minutes to be searchable, so an empty answer is never proof nothing was sent.

## Reading what a look masks

Two reads show what every look withholds. Each is its own Access Log line naming what was read, never the value, and each runs through the CLI only: no MCP tool returns either.

```bash
planton aws sns endpoint arn:aws:sns:us-east-1:123456789012:order-events:f94a5e50-231e-445d-b1e8-c2f4cf0574e4
planton aws sns endpoint -r AwsSnsSubscription/ops-alerts --env prod
planton aws sns delivery-logs order-events --env prod --range 1h --response <line-id>
```

- **`endpoint`** reads one subscription's whole endpoint: the email address, the phone number, the HTTP/S URL (its password always shown as •••), or the queue's, function's or stream's ARN. Name the subscription by its ARN, as `subscriptions` lists it, or by its AwsSnsSubscription component.
- **`delivery-logs --response <line-id>`** reads what an HTTP/S endpoint answered SNS in one delivery. A reply can echo the message or the endpoint's own secrets, so the rows never carry it: the row shows the line's id, and the line must still be inside `--range`.

A coding agent may make both reads wherever its person may. Read one only when the question needs it whole (is this the inbox the person meant?), and never copy an address or a reply into code, a file or a commit.

## Publishing a message (the person's act)

A published message is a real message: SNS delivers it to every confirmed subscription whose filter policy it matches. Never publish one yourself. Before handing the person the command, test the message (above) and tell them what it reaches. Then give them:

```bash
planton aws sns publish order-events --env staging --message-file ./order.json --attribute event_type=String:order.placed --subject "Order check"
planton aws sns publish ledger-events --env staging --message "ledger entry" --group account-42 --dedup-id entry-1001
```

- The body comes from `--message`, `--message-file`, or `--message-file -` for standard input. No topic accepts more than 1 MiB, and most accept 256 KiB.
- `--subject` is the subject email subscribers see. `--attribute` is as the test takes it.
- A FIFO topic takes `--group`, and `--dedup-id` unless it deduplicates by content.
- The command tests the message first and asks, naming what it reaches, what each filter keeps out and why, what Planton can't tell, the pending subscriptions that receive nothing, the endpoints no Planton component owns, and the environments it is judged in. A protected environment asks why (`--reason`).
- It publishes to the confirmed subscriptions it showed. If one was confirmed since, it refuses with "The Topic's Subscriptions Changed" and sends nothing; running it again looks again.
- The answer is "SNS accepted message" with its id: SNS took the message, which says nothing yet of its deliveries. Never call it delivered. After the person runs it, follow it with them: `planton aws sns delivery-logs` for its deliveries (email writes none), then the subscriber's own side, such as a queue's counts (`cloud.sqs-queues.md`).

## Asking SNS to send a confirmation again (the person's act)

A subscription reads Pending confirmation, and its owner never got the mail. The person can ask SNS to send it again, as the SNS console's Request confirmation does: a new email with the link, or a new SubscriptionConfirmation to an HTTP/S endpoint. Planton subscribes the same endpoint again with the filter policy and other attributes it holds, so SNS treats it as the same subscription, and says whether SNS kept its ARN. Nothing is confirmed until someone follows the request. Hand them:

```bash
planton aws sns request-confirmation -r AwsSnsSubscription/ops-alerts --env prod --reason "Ops never got the first mail"
```

It names one subscription, by its ARN or by its AwsSnsSubscription component. Only a subscription a Planton component recorded can be asked for: AWS lists a pending subscription added outside Planton without its ARN, and whoever added it asks from AWS. It asks before it acts.

## Exit codes and the answer whole

Every `planton aws sns` command takes `-o json` (or yaml) for the answer whole. It exits 0 when it answered: a subscription that refuses, a message Filtered out, an empty log are answers, not failures. It exits 1 when Planton or AWS refused, and when nothing was sent because the person said no or no one could answer; 3 when the component isn't found. Run with no terminal, `publish` and `request-confirmation` never ask: they refuse with the command and `--yes` added, and nothing is sent. Never add `--yes` yourself: the yes is the person's.

## Who may do what

Three acts, each its own permission on SNS, held in an environment:

| Act | Who, by default | In a protected environment |
|---|---|---|
| Look (the topic, subscriptions, metrics, settings, access policy, delivery logs with replies withheld, testing a filter) | AWS SNS Viewer, AWS SNS Reader, AWS SNS Editor, Developer, Organization Owner, Infrastructure Admin, Auditor, Release Approver | As anywhere |
| Read (a whole endpoint, an HTTP/S endpoint's reply) | AWS SNS Reader, AWS SNS Editor, Developer, Organization Owner | An organization-wide grant still reaches it |
| Publish a message, or ask SNS to send a confirmation again | AWS SNS Editor, Developer, Organization Owner | Only a grant made on that environment, and it asks why (`--reason`) |

Looks and reads are asked in the topic component's environment. A publish is asked in the topic's environment and in every environment that owns a confirmed subscription on the topic or its endpoint, whatever their filter policies say: a staging topic with a production queue subscribed makes the publish production's to allow. An environment the person can't see refuses without being named. A confirmation request is asked where the subscription's component is declared, else in the topic's environment.

**A coding agent** looks, tests filters and reads wherever its person may, and never publishes or asks for a confirmation, whatever its person may do. The platform enforces this, not the agent's restraint: a publish stops at "You May Not Publish This Message" before anything is sent, and a confirmation request at "Not for Coding Agents". No role changes it; do not look for another way in. Say so before trying, and hand the person the command instead.

Granting a role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant aws-sns-reader --to priya@acme.com --env prod
planton grant aws-sns-editor --to leo@acme.com --env staging
```

Without `--env` the grant covers the whole organization, and stops at a protected environment for publishing.

## Who looked, read or published: the Access Log

```bash
planton aws sns access-log order-events --env prod --act publish --since 168h
planton aws sns access-log --act read
```

Every look, read and act is a line in the organization's Access Log before AWS is asked, with who (and whether a coding agent acted), the topic, the subscription the view was opened at, the AWS account and region, the connection, and how it ended. A read names the subscription or delivery line, never the endpoint or the reply. A publish names its subject, the attributes' names, the body's size and SHA-256, the subscriptions it was shown to reach and the reason, never the body, and ends with SNS's message id. A confirmation request names the subscription and ends with whether SNS kept its ARN. An act whose line can't be written doesn't happen. `--act look|read|publish|request-confirmation`, `--person`, `--since` and `--until` narrow it. Publishes and confirmation requests SNS took are also cards in Organization Activity. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When AWS refuses

"AWS refused … sns:GetTopicAttributes" (or `sns:ListSubscriptionsByTopic`, `sns:GetSubscriptionAttributes`, `sns:ListTagsForResource`, `sqs:GetQueueAttributes`, `lambda:GetPolicy`, `kms:GetKeyPolicy`, `cloudwatch:GetMetricData`, `logs:FilterLogEvents`, `iam:GetRole`, `iam:SimulatePrincipalPolicy`, `sns:Publish`, `sns:Subscribe`) means the connection's grant lacks Amazon SNS Operations, or predates what this read or act needs: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part AWS refuses on its own (a subscriber's policy, the metrics, the logging role) is named while the rest reads. Throttling is said in AWS's words; SNS's limits are the account's, shared with the person's own console, so ask again shortly. A publish AWS didn't confirm may or may not have been sent: the delivery logs or the subscriber say which.

SNS refusing a message is said in SNS's words: too large for the topic, or an attribute it can't read. A CLI that answers `unknown command "test-filter"` (or `publish`, `delivery-logs`, `endpoint`) predates them; `planton upgrade` brings them. Tell the person rather than upgrading uninvited.

## When the person is wary

Educate and reassure with facts. Before a first look, say what Planton reads and that it changes nothing. Before a test, say nothing is sent and the sample isn't kept. Before handing over a publish or a confirmation request, say what it reaches and that the command asks them first. After, say what SNS answered and where the Access Log line is.

- **"Can your agent publish to our topics?"** No. Planton refuses a coding agent's publish and confirmation request whatever its person may do. An agent looks, tests filters (which send nothing) and reads.
- **"Does Planton keep our messages?"** No. A tested sample is never stored. A publish's line keeps the subject, the attributes' names, the body's size and checksum, never the body. Planton reads no message from a topic.
- **"Who sees our subscribers' email addresses?"** Every look masks them, and the runner that reads AWS masks them before the answer travels on. A whole address reaches only people who hold Read (AWS SNS Reader, AWS SNS Editor, Developer, Organization Owner), one at a time, and each read is an Access Log line naming the subscription, never the address. A URL's password is never shown.
- **"Can a test message reach production by accident?"** A publish asks first, naming every subscription it reaches and the environments they live in. Anything owned in a protected environment needs a grant made there and a reason, and a subscription confirmed after the look stops the publish with nothing sent.
- **"What does Planton hold in our AWS account?"** Only the role your connection lets it assume, which stays in your account: tune it or delete it in IAM at any time. A keyless connection keeps no keys. With Amazon SNS Operations, the grant the SNS view uses, Planton publishes only when someone allowed asks, and only to a topic carrying the component's Planton tag; it subscribes only to resend a pending subscription's confirmation, to that subscription's own recorded endpoint. Show them the grant's documents (`planton connect aws --print-documents`) rather than asking them to take your word.
- **"How do I cut it off?"** Remove a person's or team's role grant in Planton to stop them. Remove Amazon SNS Operations from the connection's grant, or narrow or delete the role in your AWS account, to stop Planton reaching your topics at all.
