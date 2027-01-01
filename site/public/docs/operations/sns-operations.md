---
title: "Amazon SNS Topics"
description: "Work with the SNS topics Planton deployed: who subscribes and whether each will get its messages, testing a message against every filter policy, why a delivery failed, publishing a test message, and a record of every act"
icon: aws
order: 29
tags:
  - Cloud Ops
  - AWS
  - SNS
  - Access Log
---

# Amazon SNS Topics

Your team works with the SNS topics Planton deployed from Planton instead of the AWS console. Nobody needs an AWS sign-in. A topic's page answers the question the AWS console leaves open: will each subscriber actually get what you publish? Each person and each coding agent sees and does only what their role allows in the topic's environment, and every act is written down before it reaches SNS. The console, Planton Desktop and the `planton aws sns` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> S[Your topic in SNS]
```

The [runner](/docs/runner) works inside your network, so your AWS credentials never leave it.

## Open a Topic

A topic opens from its AwsSnsTopic component's page with **Open in Amazon SNS**. An AwsSnsSubscription component opens its topic too, at its own subscription. The page leads with the topic's name, its region, its account and the component that deploys it. Its tabs are **Subscriptions**, **Monitoring**, **Delivery Status**, **Access Policy**, **Settings** and **Access Log**.

From the terminal, name a topic by its ARN, as SNS's own tools do, by its component's name with `--env` (`order-events --env prod`), or with `-r` as every Planton page opens it:

```bash
planton aws sns topic arn:aws:sns:us-east-1:123456789012:order-events
planton aws sns subscriptions -r AwsSnsSubscription/order-worker --env prod
```

Only topics Planton deployed can be opened. A topic someone deleted or recreated outside Planton, or one in another AWS account, says so instead of showing something else.

## Will Each Subscriber Get Its Messages?

**Subscriptions** lists every subscription on the topic, worst first. Each leads with one answer, read from the subscriber's own policy and key before a message is lost:

| Verdict | What it means |
|---|---|
| *Ready* | SNS can deliver to it |
| *Pending Confirmation* | It gets nothing until someone confirms it, and SNS deletes it 48 hours after the request |
| *Queue Refuses This Topic*, *Function Refuses This Topic* | The queue's or function's policy doesn't let this topic deliver, said in AWS's words |
| *Queue's Key Refuses This Topic* | The queue's KMS key doesn't let SNS use it. A queue under AWS's managed key `alias/aws/sqs` never can |
| *Couldn't Check*, *Not Checked* | Planton couldn't read the policy, or the subscriber is in another account |

The AWS console shows a subscription whose queue refuses the topic as *Confirmed*. Planton shows the statement the queue's policy needs, with **Copy Statement**, so the fix goes into the queue's component.

Each row also names its endpoint, its filter policy in words, its dead-letter queue (or *No dead-letter queue*), and who it belongs to: its AwsSnsSubscription component, *Added Outside Planton*, *Deleted Outside Planton* or *Never Confirmed*. Lists show email addresses and phone numbers masked: an address keeps its first and last letter and its domain (`n•••a@acme.com`), a number its last two digits (`+•••42`). **Show**, on a subscription's row, reads one whole address live from SNS for someone with AWS SNS Reader; Planton never stores it.

## Why Didn't My Message Arrive?

```mermaid
flowchart TD
  A[A subscriber got nothing] --> B{Subscription Ready?}
  B -->|No| B1[Confirm it, or fix the queue's policy or key]
  B -->|Yes| C{Does the message pass its filter?}
  C -->|Filtered out| C1[The filter names the clause that failed]
  C -->|Reaches| D{What did the delivery log say?}
  D -->|Nothing logged| D1[Delivery Status says whether logging can work]
  D -->|Failed| D2[AWS's own reason, the status code and the attempts]
```

**Test a message without sending it.** Give a sample's attributes and body, and each confirmed subscription answers *Reaches*, *Filtered Out* (naming the clause that failed, such as "its filter wants type=refunded"), or *Planton Can't Tell* when a filter uses an operator Planton doesn't evaluate. Nothing is sent, and the sample is never stored. SNS applies a filter change up to 15 minutes late, so the answer is a preview.

```bash
planton aws sns test-filter order-events --env prod --attribute event_type=String:order.placed
```

**Monitoring** shows AWS's own counts for the topic: published, delivered, filtered out, failed and moved to a dead-letter queue (SNS's redrive). AWS counts per topic, never per subscription. A filtered-out message is never a failure, and a publish the topic's access policy refuses leaves no count at all.

**Delivery Status** opens with whether the topic's deliveries can be logged at all, protocol by protocol: *Configured and Permitted*, or the gap, such as no role for SQS deliveries or a role that can't write to its log group. Email never writes delivery logs, and SMS delivery logging is an account-wide SNS setting, not the topic's.

Below it are the deliveries, newest first: *Delivered*, *Failed* or *Moved to Dead-Letter Queue*, with AWS's own answer ("User: sns.amazonaws.com is not authorized to perform: sqs:sendmessage ..."), the status code, the attempts and the dwell time. SNS's newest lines can take a few minutes to be searchable.

**Turning delivery logging on** goes through the topic's component: each protocol names a role SNS can assume, such as an AwsIamRole with AWS's managed AmazonSNSRole policy. If your AWS connection limits the roles Planton creates, tick AmazonSNSRole under its [Access Granting](/docs/connections/cloud-providers), or name a policy of your own there by its ARN.

```bash
planton aws sns delivery-logs order-events --env prod --range 3h
```

## Who AWS Lets Publish: the Access Policy

**Access Policy** reads the topic's policy statement by statement, each as a sentence of what AWS enforces ("Amazon EventBridge may publish, from rule order-rule"), marked as declared by Planton or added outside Planton. Statements Planton declared that AWS no longer holds are listed as missing. The topic's encryption is named once above the statements. An AWS service a statement lets publish (EventBridge, CloudWatch alarms, S3 events) also needs the topic's key to let it in: under AWS's managed key `alias/aws/sns` it never can, and under a customer managed key each such statement says whether the key's policy admits that service.

**Settings** shows each setting as SNS holds it beside what Planton applied, and the component's drift check. Changes to the topic, its subscriptions and their filter policies always go through their components.

```bash
planton aws sns access-policy order-events --env prod
planton aws sns settings order-events --env prod
```

## Publish a Message and Resend a Confirmation

**Publish Message** sends one real message: SNS delivers it to every confirmed subscription whose filter policy it matches. Before you confirm, **Who It Reaches** lists each subscription it reaches, what each filter keeps out and why, the subscriptions that are still pending, and the endpoints no Planton component owns. If a subscription is confirmed after you looked, Planton sends nothing and asks you to look again. The answer is *SNS Accepted the Message* with its message ID; Delivery Status then shows what happened to it.

```bash
planton aws sns publish order-events --env staging --message-file ./order.json --attribute event_type=String:order.placed
```

**Request Confirmation**, on a pending subscription, asks SNS to send its confirmation again: a new email with the link, or a new confirmation request to an HTTP/S endpoint. It keeps the subscription's filter policy, and says whether SNS kept the subscription's ARN.

```bash
planton aws sns request-confirmation -r AwsSnsSubscription/ops-alerts --env prod --reason "Ops never got the first mail"
```

**Show Reply**, on a delivery, reads what an HTTP/S endpoint answered SNS. A password inside an HTTP/S endpoint's URL is always masked.

## Who May Do What

| You want to | Console | CLI | Role in the topic's environment |
|---|---|---|---|
| Look at subscriptions, counts, delivery logs, policy and settings; test a message | The topic's page | `planton aws sns topic`, `subscriptions`, `test-filter`, `metrics`, `delivery-logs`, `access-policy`, `settings` | AWS SNS Viewer |
| Read a whole address or an endpoint's reply | Show, Show Reply | `planton aws sns endpoint`, `planton aws sns delivery-logs --response` | AWS SNS Reader |
| Publish a message, resend a confirmation | Publish Message, Request Confirmation | `planton aws sns publish`, `planton aws sns request-confirmation` | AWS SNS Editor |

The built-in Developer role holds all three. To publish, you need AWS SNS Editor in the topic's environment and in every environment whose component owns a confirmed subscription on it, or the queue or function it delivers to, whatever the filters say: a staging topic with a production queue subscribed needs your permission in production too. A subscription added outside Planton, or an endpoint no component owns, asks no one; the preview names it. In a [protected environment](/docs/security/authentication-and-authorization), only a role granted on that environment itself lets you publish or resend, and Planton asks you for a reason first. **Access**, in the topic's header, shows who can look, read and change the topic, and where each grant was made.

A coding agent works through the same `planton aws sns` commands, or through Planton's MCP tools: `find_aws_sns_topics`, `get_aws_sns_topic`, `read_aws_sns_delivery_logs` and `list_aws_sns_access_entries`. Planton knows a coding agent by the key made for it, or when the CLI or MCP call comes from a coding agent's session. An agent looks and tests messages wherever its person may, and reads a whole address or an endpoint's reply only through the CLI. It never publishes or resends a confirmation: Planton refuses both, whatever its person may do, and the agent hands the command to its person.

## Who Did What: the Access Log

Every look, read, publish and confirmation request made through Planton is a line, written before SNS is asked: who, the coding agent they acted through, what, where and how it ended. A read names the subscription or delivery line, never the address or the reply. A publish names its subject, its attributes' names, the body's size and checksum and the subscriptions it was shown to reach, never the body, and ends with SNS's message ID. The topic's **Access Log** tab lists its own lines; Owners, Infrastructure Admins and Auditors read everyone's, anyone else their own.

Messages SNS accepted and confirmations SNS sent also appear in **Organization Activity** for Owners, Infrastructure Admins and Auditors; each links to its Access Log line.

```bash
planton aws sns access-log order-events --env prod --act publish --since 168h
```

## What Planton Needs in AWS

The topic's AWS connection holds **Amazon SNS Operations**. You grant it when you connect your AWS account, or later with **Update the Grant** on the connection. It holds these actions:

| What Planton does | AWS actions | Resources |
|---|---|---|
| Read a topic, its tags, settings and subscriptions | `sns:GetTopicAttributes`, `sns:ListTagsForResource`, `sns:ListSubscriptionsByTopic`, `sns:GetSubscriptionAttributes` | SNS topics |
| Check whether each subscriber admits the topic: a queue's policy and encryption, a function's policy, a customer managed key's policy (never a message, never a use of the key) | `sqs:GetQueueAttributes`, `lambda:GetPolicy`, `kms:DescribeKey`, `kms:GetKeyPolicy` | all |
| Read the topic's counts | `cloudwatch:GetMetricData` | all |
| Read SNS's delivery status logs | `logs:FilterLogEvents` | SNS's `sns/` log groups |
| Check a delivery-logging role can write | `iam:GetRole`, `iam:SimulatePrincipalPolicy` | IAM roles |
| Publish a message | `sns:Publish` | SNS topics |
| Send a pending subscription's confirmation again, by subscribing its recorded endpoint again | `sns:Subscribe` | SNS topics |

AWS would let these reach every topic, queue and function in the account. Planton itself acts only on topics it deployed: it checks the topic carries its component's tag on every call, and it resends a confirmation only to the endpoint the subscription's component recorded. A publish or a resend happens only when someone with the right role asks, and is written down first.
