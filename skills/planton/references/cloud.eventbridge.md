---
title: Amazon EventBridge Through Planton
description: Amazon EventBridge event buses, rules and schedules Planton deployed (AwsEventBridgeBus, AwsEventBridgeRule and AwsEventBridgeScheduler components), read without an AWS login. Covers a bus's rules and whether each target accepts their events (a queue, topic or function policy that lets the rule in, a queue's or topic's KMS key, AWS's managed alias/aws/sqs or alias/aws/sns key that never can), a rule whole, a rule or schedule changed outside Planton, testing a sample event against a rule's pattern or a whole bus without sending it, when a schedule runs next in its own time zone, whether a schedule's role can deliver to its target and dead-letter queue (naming a permissions boundary), the rules' and a schedule group's CloudWatch metrics, the bus log, sending a test event (a person's act, never an agent's), the Access Log, the MCP tools, who may do what (AWS EventBridge Viewer, Reader, Editor, Developer, the protected edge, the agent rule, granting a role), and what a refusal means. Read when someone asks why a rule doesn't fire, whether an event matches a pattern, why a target gets nothing, why events land in a dead-letter queue, when a schedule runs next, why a schedule didn't deliver, to send a test event, who sent one, or who may send.
---

# Amazon EventBridge Through Planton

A person asks why their rule doesn't fire, whether a sample event matches its pattern, why their queue gets nothing, when their schedule runs next in their own time, or to send one test event and watch it arrive. Planton answers without an AWS login: through `planton aws eventbridge` on the CLI arm, through the platform's EventBridge tools on the platform-tools arm. Each look and read is judged in the environment of the component it names and written to the organization's Access Log before AWS is asked. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

You look, test patterns and read. You never send a test event: a send is a person's act, and Planton refuses a coding agent's. When the person wants one sent, show them what it would reach and hand them the command.

## Name the bus, rule or schedule once

Name it by the component that deploys it, with `-r`: `-r AwsEventBridgeBus/<slug> --env <env>`, `-r AwsEventBridgeRule/<slug>`, `-r AwsEventBridgeScheduler/<slug>`, or the whole `-r <org>/<env>/<Kind>/<slug>`, or the component's id. In a script, write the whole form. An environment left out is found among those the component lives in. Only what Planton deployed opens: a bus or rule deleted in AWS outside Planton, recreated without Planton's mark, or carrying another component's mark is said so, and AWS's default bus is never one of yours.

On the platform-tools arm, `find_aws_eventbridge_resources` lists the buses, rules and schedules you may see (each with its `kind`); `get_aws_eventbridge_bus`, `get_aws_eventbridge_rule` and `get_aws_eventbridge_schedule` take `org`, `env` and `slug`, and `part` (a bus: rules, metrics or logs; a rule: rule, metrics or logs; a schedule: schedule or metrics, with `range`); `test_aws_eventbridge_pattern` takes `kind` (a rule or a bus), `slug` and `event`; `list_aws_eventbridge_access_entries` reads the Access Log.

## A bus and its rules

```bash
planton aws eventbridge buses -r AwsEventBridgeBus/orders-bus --env prod
planton aws eventbridge rules -r AwsEventBridgeRule/order-placed --env prod
```

- Every rule on the bus with its state as EventBridge prints it (ENABLED, DISABLED), its event pattern or schedule, and who owns it: its Planton component, or the AWS service that manages it (only that service changes it).
- **A rule changed outside Planton** reads "changed outside Planton" beside the state its component declares. Its next deploy puts the declared state back; changing it on purpose means changing the component.
- Each target with its component and whether it **accepts events from this rule**, read from the target's own policy before the first event fails:
  - **Accepts events from this rule:** its policy lets the rule in, and a queue's or topic's key lets EventBridge use it.
  - **Refuses events from this rule** names the grant the queue's, topic's or function's policy lacks (`sqs:SendMessage`, `sns:Publish`, `lambda:InvokeFunction` for `events.amazonaws.com` from this rule). Every event the rule sends it fails with NO_PERMISSIONS, and EventBridge never retries that.
  - **Refuses events: its queue's KMS key** (or **its topic's**) means the key won't let EventBridge use it. A queue encrypted with AWS's managed key for SQS (`alias/aws/sqs`) can never take EventBridge's events, nor can a topic on AWS's managed key for SNS (`alias/aws/sns`), because that key's policy can't be changed: it needs a customer managed key. Either fix is a change to the queue's or topic's component (its policy or its key) in the person's chart: propose it, never apply it uninvited.
  - **Not checked** is a target whose policy doesn't decide alone (a role-based target, a target in another account) or a target type other than an SQS queue, an SNS topic or a Lambda function.
  - A queue or topic Planton deployed opens its own view: `planton aws sqs` for a queue, `planton aws sns` for a topic.
- A rule's page also shows each target's retry policy and dead-letter queue, and what it is sent (the matched event, part of it, a constant or an input transformer). The values a target is sent can hold secrets, so the page never shows them; `--inputs <target-id>` reads them, a recorded read, and is the person's to run.

## Why doesn't my rule fire?

Work it in this order, saying each step's answer before the next:

1. **Is it enabled, and is it what its component declares?** `planton aws eventbridge rules -r AwsEventBridgeRule/order-placed --env prod`.
2. **Does the event match its pattern?** Test a sample (below). A rule matches nothing it isn't shown: the `source`, `detail-type` and every `detail` key the pattern names must match exactly, case included.
3. **Did EventBridge match and deliver?** `planton aws eventbridge metrics -r AwsEventBridgeRule/order-placed --env prod --range 1d`: MatchedEvents counts matches, Invocations deliveries, FailedInvocations deliveries that failed for good. Matches with no invocations, or failures, point at the target.
4. **Will the target take it?** The target's delivery on the rule's page (above), then the bus log's failures: `planton aws eventbridge logs -r AwsEventBridgeRule/order-placed --env prod --failures`.

## Test a pattern without sending anything

Before you test, say what happens: Planton asks EventBridge to test the sample against the rule's pattern (or every enabled rule on the bus), nothing is sent to any target, the sample is never stored, and the test is a look on the Access Log.

```bash
planton aws eventbridge test-pattern -r AwsEventBridgeRule/order-placed --env prod --event ./order-placed.json
planton aws eventbridge test-pattern -r AwsEventBridgeBus/orders-bus --env staging --event ./order-placed.json
```

`--event` names a file holding one JSON object in EventBridge's event shape, at least `source`, `detail-type` and `detail`; the id, account, region and time it leaves out are filled from the bus. Write the sample from the pattern's own `source` and `detail-type`, and the detail the person's code actually puts. Keep it outside the person's source tree (a temporary file), since it is a test input, not their code:

```json
{"source": "com.acme.orders", "detail-type": "OrderPlaced", "detail": {"orderId": "o-1001", "total": 42.5}}
```

 Each rule answers **Matches**, **Doesn't Match**, or AWS's error when the event or the pattern can't be read; a rule an AWS service manages is named, not tested. On a bus, the answer also says what a send of this event would reach: each matching rule's targets with their components, the environments they live in (protected ones marked), targets Planton can't tell the owner of, buses the event goes on to, and whether the person may send it. After, say which rules matched and, for one that didn't, which key differs.

## When a schedule runs next

```bash
planton aws eventbridge schedules -r AwsEventBridgeScheduler/weekday-report --env staging
```

- **Next runs, in the schedule's own time zone.** AWS reports no next run, so Planton computes the next five from the expression in the zone it is read in (the Schedule line names it), by Scheduler's daylight-saving rules: a run in the hour clocks skip is skipped, and a wall time that repeats runs once, at its second occurrence. A schedule with a flexible window shows each run as a window ("Thu Dec 31, 09:30–09:45 EST"). A `rate()` schedule with no start date is marked approximate. A disabled schedule, an ended one and a one-time schedule whose time passed say so; an expression Planton can't compute says why. When the person asks in another zone, convert the times the page gives, and name both zones. On the platform-tools arm the runs are UTC timestamps: say them in `schedule_expression_timezone`.
- **Whether Planton can prove it's yours.** A schedule takes no tags, so only a schedule group its component owns proves it. In the default group or a group someone else made, Planton shows the schedule by that name there and says it can't prove it.
- **The target, its role, and whether the role can deliver.** For the target and the dead-letter queue: **Accepts delivery**, or **Refuses delivery** with what AWS lacks ("sqs:SendMessage on … for role report-invoker"), naming the role's permissions boundary when the boundary decides. Planton weighs the role's own policies and boundary with the queue's or topic's policy and key, as AWS does. A service control policy, a target in another account, and target types other than SQS, SNS and Lambda read "Not checked".
- **Input set**, never the Input itself: it can hold secrets. `--input` reads it, a recorded read, and is the person's to run.
- **Changed outside Planton**, as for a rule.

**Did it run?** The schedule's page opens with its health: its last run, judged by Planton from the due time and the group's CloudWatch counts in the run's window. The window is the due time, plus the flexible window, plus a quarter of an hour for the counts to land. The states:
- **Ran:** Scheduler invoked the target and nothing failed for good. When some attempts were refused before a retry reached the target, it still reads Ran, and the line says how many were refused first.
- **Retrying:** every attempt so far was refused, and Scheduler is still retrying under the schedule's retry policy (185 attempts over 24 hours by default). Nothing has failed for good yet.
- **Failed:** an invocation was dropped after its retries, or put on the dead-letter queue, since the run was due.
- **Didn't Start:** a run was due and Scheduler made no attempt by the end of the window.
- **Off:** the schedule is disabled. That's idle when its component declares it off, and failing when it was turned off outside Planton.
- **Not Run Yet:** the first run is ahead.

A few rules sit under those states:
- **A schedule that runs more often than hourly** is judged over its last hour, because one run's retries spill into the next run's window.
- **A role that can't deliver folds in** at the delivery check's own level: a target that refuses is failing, since every run fails; a dead-letter queue that refuses needs attention, since a failed run would be lost. Its sentence goes in front of the run's, and the title stays the run's.
- **The counts must be the schedule's own.** Scheduler counts per group, never per schedule. So the health is judged only when Planton can prove the schedule is its component's, in a group its component made. In the default group or a shared one the title reads Not Judged, and the line says Scheduler counts the group's schedules together, so Planton can't prove the counts are this schedule's own.
- **AWS keeps no run durations**, so there's no "far too short" for a schedule.

Scheduler keeps no history of one schedule's runs. Its metrics are its group's: `planton aws eventbridge metrics -r AwsEventBridgeScheduler/weekday-report --env staging --range 1d` gives InvocationAttemptCount, TargetErrorCount, TargetErrorThrottledCount, InvocationThrottleCount, InvocationDroppedCount and the dead-letter counts, counting every schedule in the group together; say the numbers are the group's. With one schedule in its group they are that schedule's. Otherwise read the target's side: a queue's sent count (`cloud.sqs-queues.md`) or a function's invocations at the run's time, and the dead-letter queue's depth.

## Metrics and the bus log

```bash
planton aws eventbridge metrics -r AwsEventBridgeBus/orders-bus --env prod --range 1d
planton aws eventbridge logs -r AwsEventBridgeBus/orders-bus --env prod --range 3h --failures
planton aws eventbridge logs -r AwsEventBridgeRule/order-placed --env prod --event-id <event-id>
```

`metrics --range 1h|3h|12h|1d|3d|1w` (1h by default): each rule's CloudWatch numbers in the order a delivery happens, or a schedule group's. A line with no points means nothing was counted, never zero. `logs --range 15m|1h|3h|1d` (1h by default): the bus log's lines newest first in EventBridge's words, never a payload; times are in this machine's zone. A bus whose logging is off, or set with nowhere to deliver, writes no lines, and the answer says which; a bus that logs only errors writes no line for an event delivered well.

## Sending a test event (the person's act)

A test event is a real event: every enabled rule it matches delivers it to its targets. Never send one yourself; Planton refuses a coding agent. Before handing the person the command, test it on the bus (above) and tell them what it would reach. Then give them:

```bash
planton aws eventbridge send -r AwsEventBridgeBus/orders-bus --env staging --source com.acme.orders --detail-type OrderPlaced --detail ./order.json
```

`--detail` names a file holding the detail alone, one JSON object of at most 256 KB (the `detail` of the sample, not the whole event: `{"orderId": "o-1001", "total": 42.5}`); a source starting with `aws.` is AWS's own and refused. The command tests the event first and asks, naming every rule it matches, every target those rules reach, the environments they live in, targets Planton can't tell the owner of, and buses the event goes on to. It sends exactly to the rules it showed: if the bus's rules change in between, it sends nothing and says to look again. A protected environment anywhere it reaches asks why (`--reason`). The answer is the event's id and the command that finds it in the bus log, or EventBridge's refusal of the event in its own words (such as MalformedDetail). After the person runs it, follow it with them: the bus log by `--event-id` (a bus that logs only errors writes a line only when a delivery fails), the rule's Invocations, and the target's own side, such as a queue's sent count (`cloud.sqs-queues.md`).

## Exit codes and the answer whole

Every `planton aws eventbridge` command takes `-o json` (or yaml) for the answer whole. It exits 0 when it answered: a test that reads Doesn't Match, or a target that Refuses, is an answer, not a failure. It exits 1 when Planton or AWS refused, when nothing was sent because the person said no or no one could answer, and when EventBridge refused the event itself; 3 when the component isn't found. A send with no terminal (a script) never asks: it refuses with the command and `--yes` added, and nothing is sent.

## Who may do what

Three acts, each its own permission on EventBridge, held in the environment of the component:

| Act | Who, by default | In a protected environment |
|---|---|---|
| Look (a bus, rule or schedule, metrics, the bus log's lines, testing a pattern) | AWS EventBridge Viewer, Reader and Editor, Developer, Organization Owner, Infrastructure Admin, Auditor, Release Approver | As anywhere |
| Read (what a target is sent, a schedule's Input, a log line's payload) | AWS EventBridge Reader and Editor, Developer, Organization Owner | An organization-wide grant still reaches it |
| Send a test event | AWS EventBridge Editor, Developer, Organization Owner | Only a grant made on that environment, and it asks why (`--reason`) |

A send is judged where it reaches: the bus's environment, and every environment a matching rule or a target Planton links to a component lives in. A staging rule whose target is a production queue makes the send production's to allow. An environment the person can't see refuses without being named.

**A coding agent** looks, tests patterns and reads wherever its person may, and never sends. Say so before trying, rather than meeting the refusal.

Granting a role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant aws-eventbridge-editor --to priya@acme.com --env staging
```

Without `--env` the grant covers the whole organization, and stops at a protected environment for sending.

## Who looked, read or sent: the Access Log

```bash
planton aws eventbridge access-log -r AwsEventBridgeBus/orders-bus --env prod --act send --since 24h
```

Every look, read and send is a line in the organization's Access Log before AWS is asked, with who (and whether a coding agent acted), the bus, rule or schedule, the AWS account and region, the connection, and how it ended. A read names the target or log line, never the values. A send names its source and detail type, the detail's size and SHA-256 (to match a sent event to its line), the rules it matched and the person's reason, never the detail; it ends with the event's id or EventBridge's refusal. A test of a pattern is a look and never keeps the sample. Sends are also cards in Organization Activity. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When AWS refuses

"AWS refused … events:ListTargetsByRule" (or `events:DescribeEventBus`, `events:TestEventPattern`, `events:PutEvents`, `scheduler:GetSchedule`, `scheduler:GetScheduleGroup`, `iam:GetRole`, `iam:SimulatePrincipalPolicy`, `kms:GetKeyPolicy`, `cloudwatch:GetMetricData`, `logs:FilterLogEvents`) means the connection's grant lacks EventBridge Operations, or predates what this read or act needs: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. The bus and rule pages still read while a schedule's or a send's newer actions are missing. Throttling is said in AWS's words; EventBridge's limits are the account's and region's, shared with the person's own deploys, so ask again shortly. A send AWS throttled sent nothing; one AWS didn't confirm may or may not have been sent, and the bus log or the target says which.

A CLI that answers `unknown command "schedules"` (or `test-pattern`, `send`) predates them; `planton upgrade` brings them. Tell the person rather than upgrading uninvited.

## When the person is wary

- **Can an agent send events into our buses?** No. Planton refuses a coding agent's send whatever its person may do. An agent looks, tests patterns (which send nothing) and reads.
- **Does Planton keep our events?** No. A sample tested against a pattern is never stored. A sent event's line keeps its source, detail type, size and checksum, never the detail. Reading a target's input or a log line's payload is a recorded read, and the line names what was read, never the values.
- **Can a test event reach production by accident?** A send asks first, naming every rule and target it reaches and where they live; anything in a protected environment needs a grant made there and asks why. Planton can't judge a target in another account or what a second bus does with the event, and it names both in the question before anyone says yes.
- **What does Planton hold in our AWS account?** Only the role your connection lets it assume, which stays in your account: tune it or delete it in IAM at any time. A keyless connection keeps no keys. Removing EventBridge Operations from the connection's grant turns these reads and sends off, and the bus and rule pages say so.
