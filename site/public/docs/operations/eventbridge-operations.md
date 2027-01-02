---
title: "Amazon EventBridge"
description: "See why an EventBridge event didn't arrive and when a schedule runs next, test a pattern and send a test event, with every act recorded"
icon: aws
order: 28
tags:
  - Cloud Ops
  - AWS
  - EventBridge
  - Access Log
---

# Amazon EventBridge

Your team works with its EventBridge event buses, rules and schedules in Planton, without opening the AWS console. This covers the buses, rules and schedules Planton deployed as [infra components](/docs/infrastructure/infra-components). Nobody needs an AWS sign-in. Each person and each coding agent does only what their role allows in the environment the bus or schedule belongs to. Every act is recorded before it reaches AWS. The console, Planton Desktop and the `planton aws eventbridge` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] -->|role checked, act recorded| PL[Planton]
  PL -->|secure connection| R[Runner in your network]
  R --> E[Your buses, rules and schedules in EventBridge]
```

## Open a Bus, a Rule or a Schedule

Open a bus, a rule or a schedule from its component's page with **Open in EventBridge**. A bus is home to its rules: its page lists them as the EventBridge console does, under the tabs **Rules**, **Monitoring** and **Logs**. A rule's page has **Overview** and **Logs**. A schedule has a page of its own, because EventBridge Scheduler has no bus.

From the terminal, name the component:

```bash
planton aws eventbridge buses -r AwsEventBridgeBus/orders-bus --env prod
planton aws eventbridge rules -r AwsEventBridgeRule/order-placed --env prod
planton aws eventbridge schedules -r AwsEventBridgeScheduler/weekday-report --env staging
```

Nothing here changes a bus, a rule or a schedule. They change through their component's deploy.

## Why an Event Didn't Arrive

A rule's page shows its pattern beside its targets, and its state. It also shows how many events the rule matched, invoked, failed to invoke and had throttled over time. EventBridge publishes these counts per rule, never per target.

Planton reads each target's policy and key ahead of time, so a target that will refuse events says so before the first one fails. Each target shows one of these:

- **Accepts events from this rule**: its policy lets the rule in, and a queue's or topic's KMS key lets EventBridge use it.
- **Refuses events from this rule**: its policy doesn't let the rule in, or its KMS key shuts EventBridge out.
  - A warning at the top of the page says which, in a sentence.
  - The target's row names the action its policy lacks, and **Copy the Grant** copies the statement to add.
  - EventBridge fails every event it sends to this target, and never retries a refused event.
  - A topic left with AWS's default policy refuses this way.
  - A queue or topic encrypted with AWS's managed key for its service (`alias/aws/sqs`, `alias/aws/sns`) can never take EventBridge's events. It needs a customer managed key.
- **Not checked**: the target is not an SQS queue, an SNS topic or a Lambda function, or it lives in another account.

A queue or topic Planton deployed opens its own view in Planton, so you can follow an event to where it landed.

When a delivery fails, the rule leads you to AWS's own reason. The bus log has a line for the failure when the bus sends its logs to CloudWatch Logs. The target's dead-letter queue holds the event when the target has one.

When someone disables a rule in the AWS console, its page opens with **Disabled Outside Planton**. The component still declares the rule enabled, so its next deploy turns the rule back on. To keep a rule off, declare it disabled on its component.

When CloudWatch answers only part of a time range, the page says so above the numbers. A flat line at the end may be a gap, not quiet.

```bash
planton aws eventbridge logs -r AwsEventBridgeBus/orders-bus --env prod --range 3h --failures
planton aws eventbridge metrics -r AwsEventBridgeRule/order-placed --env prod --range 1d
```

## When a Schedule Runs Next

AWS doesn't report a schedule's next runs, so Planton computes them from the schedule's expression. It uses the schedule's own time zone and EventBridge Scheduler's daylight-saving rules. When the flexible window is on, each run shows as a window.

The page shows the schedule's target and dead-letter queue, and whether its role can deliver to each: **Accepts Delivery** or **Refuses Delivery**.

- When the role is at fault, a warning names what the role lacks. It names the role's permissions boundary when the boundary decides. **Open the Role in IAM** takes you to the role.
- An expression that can never match, such as a sixth Monday in a month, says the schedule never runs.

## Did the Last Run Happen?

A schedule's page leads with its last run, judged by Planton from the due time and the group's CloudWatch counts in that run's window. The window is the due time, plus the flexible window, plus a quarter of an hour for CloudWatch to land its counts. The line says one of these:

- **Ran:** Scheduler invoked the target, and nothing failed for good. When some attempts were refused before a retry reached it, it still reads Ran, and the line says how many were refused first.
- **Retrying:** every attempt so far was refused, and Scheduler is still retrying under the schedule's retry policy (185 attempts over 24 hours by default). Nothing has failed for good yet.
- **Failed:** an invocation was dropped after its retries, or went to the dead-letter queue.
- **Didn't Start:** a run was due, and Scheduler made no attempt by the end of the window.
- **Off:** the schedule is disabled. That's a quiet fact when its component declares it off, and a failure when someone turned it off outside Planton.
- **Not Run Yet:** the first run is ahead.

A few rules decide what the line can say:

- **Judged over the last hour when it runs often.** A schedule that runs more often than hourly is judged over its last hour, because one run's retries spill into the next run's window.
- **A role that can't deliver folds in.** When the role can't deliver to the target, the line reads as failing, since every run would fail. When it can't deliver to the dead-letter queue, it needs attention, since a run that fails would be lost. The delivery's sentence goes first; the title stays the run's.
- **Only the schedule's own counts.** Scheduler counts per group, never per schedule. So the line is judged only when Planton can prove the schedule is its component's, in a group the component made. In the default group, or a group other schedules share, the title reads Not Judged, and the line says Scheduler counts the group's schedules together, so Planton can't prove the counts are this schedule's own.
- **No "far too short".** AWS keeps no record of how long a run took.

`planton aws eventbridge schedules` prints the same line.

## The Group's Metrics

Scheduler counts all of a group's schedules together, so the metrics are the group's. The page says when none of the counts can be this schedule's: it hasn't run yet, it never runs, it has ended, or it is disabled.

## Test a Pattern

**Test Pattern**, on a rule, opens with a sample event that Planton fills in from the rule's own pattern. Edit it as you like, then test it. The answer is **Matches** or **Doesn't Match**, with the keys the pattern checks marked.

Nothing is sent to the bus, and the sample isn't kept. Planton checks the sample first: it needs a `source`, a `detail-type` and a `detail` object before EventBridge tests it.

```bash
planton aws eventbridge test-pattern -r AwsEventBridgeRule/order-placed --env prod --event sample.json
```

## Send a Test Event

**Send Test Event**, on a bus, puts one event on it. The event reaches real targets, so Planton shows you where it goes first.

1. Write the event's source, detail type and detail.
2. Review where it goes. The confirmation lists every rule the event matches and every target it reaches. Each target shows its environment and whether it will take the event. When any of them is in a protected environment, you're asked why.
3. Send. Planton records the send in the **Access Log**, then puts the event on the bus exactly once, with no automatic retry.

The answer gives the event's ID and how many targets refuse it, or EventBridge's own error. If the answer doesn't come back, the dialog offers to find the event in the bus log before you send again.

```bash
planton aws eventbridge send -r AwsEventBridgeBus/orders-bus --env staging --source orders --detail-type order.placed --detail event.json
```

Add `--reason` when the event reaches a protected environment. Coding agents never send test events.

## Who May Do What

| You want to | Console | CLI | Role in the environment |
|---|---|---|---|
| See buses, rules, schedules, metrics and log lines, and test a pattern | The bus's, rule's or schedule's page | `planton aws eventbridge buses`, `rules`, `schedules`, `metrics`, `logs`, `test-pattern` | AWS EventBridge Viewer |
| Read what a target or a schedule is sent, and a log line's payload | **Show Inputs**, **Show Input**, **Show Payload** | `rules --inputs`, `schedules --input`, `logs --payload` | AWS EventBridge Reader |
| Send a test event | **Send Test Event** | `planton aws eventbridge send` | AWS EventBridge Editor |

- The Developer role includes all three, in each environment where someone holds it.
- The Infrastructure Admin role includes only AWS EventBridge Viewer.
- A [protected environment](/docs/security/authentication-and-authorization) needs the send granted in that environment itself. A role granted on the whole organization doesn't reach it.
- **Access**, in the page's header, shows who can look, read and send, and **Grant Access** starts a grant.
- What a target is sent can hold secrets, so it's never shown without the read.

Coding agents look and read through the CLI and Planton's MCP tools. They never send.

## Every Act Is Recorded

Every look, read and send is recorded in your organization's **Access Log** before it reaches AWS. A send's line keeps its source, its detail type, the detail's size and checksum, the rules it matched and your reason. It never keeps the detail itself.

```bash
planton aws eventbridge access-log -r AwsEventBridgeBus/orders-bus --env prod --act send --since 24h
```

## What Planton Needs in AWS

The bus's AWS connection holds **EventBridge Operations**. It lets Planton:

- read the buses, rules, schedules and schedule groups Planton deployed, with their targets and tags;
- read a target queue's, topic's or function's policy and its KMS key, and simulate a schedule's role, to say whether a delivery will work;
- read the rules' and schedule groups' metrics from CloudWatch, and the bus's log lines;
- test a sample event against a rule's pattern, and put a test event on a bus when a person with the right role asks.

Planton reads only the buses, rules and schedules in its own record of your components, and checks Planton's tag before it sends. It never reads a message from a queue or topic. A connection made before test events existed says which action it lacks, with **Update the Grant**.

<!-- SCREENSHOT: A rule and its targets
  Page: /{org}/aws/eventbridge/rule/{env}/{slug}
  Action: Open a rule with one target that refuses its events
  Focus: The warning at the top, the pattern beside the targets, and the refusing row with Copy the Grant
  Alt: An EventBridge rule in Planton, its pattern beside its targets, one target marked as refusing the rule's events
-->

<!-- SCREENSHOT: A schedule's next runs
  Page: /{org}/aws/eventbridge/schedule/{env}/{slug}
  Action: Open a schedule whose role can't deliver
  Focus: Next Run as a window in the schedule's time zone, the warning naming what the role lacks, Open the Role in IAM
  Alt: An EventBridge Scheduler schedule in Planton with its next run and a warning that its role can't deliver
-->
