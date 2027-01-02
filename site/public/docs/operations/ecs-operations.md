---
title: "ECS Operations"
description: "Work in the Amazon ECS services Planton deployed: tasks, logs, metrics, changes and shells, who may do what, and a record of every act"
icon: aws
order: 25
tags:
  - Cloud Ops
  - AWS
  - ECS
  - Logs
  - Shell
  - Access Log
---

# ECS Operations

Your team works in the Amazon ECS services Planton deployed from Planton instead of the AWS console. Nobody needs an AWS login to see a service's tasks, read its logs, start a new deployment or open a shell. Each person and each coding agent sees and does only what their role allows in the service's environment, and every act is written down before AWS is asked. The console and the `planton aws ecs` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> E[Amazon ECS API]
```

Planton reads ECS live, through your organization's AWS connection, in ECS's own words. It keeps no copy of your logs or metrics. It does keep each service's stopped tasks and events for 7 days ([below](#seven-days-of-history)), because AWS forgets them sooner.

## Open a Service

An ECS service opens from what deployed it. **Open in Amazon ECS** is on:

- each environment of a service on its page;
- each ECS resource of a run;
- the **More** menu of the infra component that deploys it.

ECS has no menu entry of its own: a service is always reached through Planton's own record of it.

Planton deploys two kinds of ECS service, and each has its own page:

| Kind | What it is | Its address |
|---|---|---|
| A standard ECS service (`AwsEcsService`) | A service on a cluster you can see, behind your own load balancer | `/acme/aws/ecs/standard/staging/checkout-staging` |
| An Express Mode service (`AwsEcsExpressGatewayService`) | A service Amazon ECS Express Mode runs for you, with its cluster, load balancer and certificate managed by Express | `/acme/aws/ecs/express/staging/pricing-staging` |

The header names the service, its cluster and region ("Amazon ECS service · cluster acme-staging · us-west-2"; an Express service's says "Amazon ECS Express Mode" and never names a cluster), and the Planton component or service that manages it. It holds **AWS Console ↗**, which leaves Planton for the same service in AWS, then **Access Log** and, in the web console, **Access** ([below](#grant-a-role)), then **Force New Deployment** ([below](#change-what-runs)).

The tabs are the ones the AWS console uses: **Overview**, **Tasks**, **Deployments**, **Events**, **Logs** and **Shell**, and for an Express service, **Resources**: what Express created and manages for it. The page asks ECS again every five seconds while you look at it, so a rollout moves as ECS moves it. The address follows what you open, so a link opens on the tab, task and container its sender saw.

<!-- SCREENSHOT: An ECS service's page
  Page: /{org}/aws/ecs/standard/{env}/{slug}
  Action: Show the Overview of a healthy service with three running tasks
  Focus: The header's facts and doors, the tabs, and the four facts on top
  Alt: An Amazon ECS service's page in Planton: its header with AWS Console, Access Log, Access and Force New Deployment, the tabs, and the service's status, tasks, task definition and deployment
-->

## The Overview

The Overview answers "is this service all right?" with the four facts the AWS console puts on top: **Status**, **Tasks** (running, desired and pending), **Task Definition** and **Deployment**. Below them:

- **Target Health**, for a service behind a load balancer.
- **Latest Events**, with **All Events**.
- **Utilization · Last Hour**: CPU and memory against what a task reserves, with **Open Metrics**.
- **Planton's Deploy Check**: what Planton recorded when it deployed, labeled as that, so it never passes for now.

When a release isn't holding, a callout above says so in ECS's evidence, titled with what fails, such as "Run #2's Tasks Stop: Container app Exits with Code 1". It shows the newest stopped task's stop code, ECS's reason and the container's exit code, with **Read the Logs** opened on the moment the task stopped. When ECS's circuit breaker rolled a release back, the callout leads with what needs you: "The Next Build Ships Run #2's Change Again", because Planton still declares that change. It says which run's release serves again, and that changing it in **Edit Configuration** keeps it from returning. Planton restates ECS's evidence; it never guesses a cause.

An Express service's Overview leads with its **Application URL**, then **Status**, **Tasks**, **Deployment**, **Requests · Last Hour** and **Scaling**. While a canary is in flight, its panel follows it step by step: the share of traffic on the new release and the alarm it watches.

From the command line:

```bash
# Did the latest deployment finish, and does it still hold?
planton aws ecs status checkout --env staging

# By the infra component that deploys it
planton aws ecs status -r staging/AwsEcsService/checkout-staging

# An Express service, with the resources Express manages for it
planton aws ecs describe -r staging/AwsEcsExpressGatewayService/pricing-staging
```

`status` adds the newest stopped task's last log line beside its exit code, when you may read logs. Each release names the Planton run that made it.

## Tasks, Deployments and Events

- **Tasks** lists the running and stopped tasks, each by its short id, with ECS's status, the Planton run its release came from, when it started and stopped, and ECS's stopped reason. A task opens its detail: the stop code, the full reason, each container's exit code, its private IP and size. A running task offers **Stop Task**, and each of its containers **Open Shell**.
- **Deployments** lists ECS's deployments of the service, each with its run, its status, the release it moved from and to, when it started and how long it took. A deployment opens its story as a timeline: it started, its tasks came up or failed (with how close ECS's circuit breaker came to rolling back), and it completed or ECS rolled it back, in ECS's own sentence. A deployment that replaced a release a Planton run made offers **Roll Back** ([below](#change-what-runs)).
- **Events** shows ECS's events word for word, newest first, each under the Planton run it belongs to: the release it names, the task it names, or the deployment under way then. An event none of these place stands under **Run Unknown**.

```bash
planton aws ecs tasks checkout --env staging --stopped
planton aws ecs tasks checkout --env staging 5f164108
planton aws ecs events checkout --env staging
```

### Seven Days of History

AWS keeps a stopped task for about an hour and a service's newest 100 events. Planton watches every ECS service it deployed once a minute and keeps both for 7 days. Tasks and Events show what Planton kept beside what AWS still holds, marked **Kept by Planton**. So the task that crashed at 3 a.m. is still there, with its exit code and reason, when you look at 9.

When the live read fails (the runner is down, or AWS refuses), Tasks and Events still show what Planton kept, under the failure.

## Logs

### In the Web Console

**Logs** shows what the service's containers wrote to CloudWatch Logs, across every task, in time order. Each line names its task and the Planton run behind it. Where a task stopped, a line says how and why, in ECS's words.

- **Task** and **Container** narrow the view. Stopped tasks are listed too, Planton's kept ones included.
- **Range**: **Latest**, which keeps following new lines, the last 15 minutes to 24 hours, **The Newest 5,000 Lines**, or your own **From** and **To**. Following new lines uses CloudWatch Live Tail. AWS allows only a few Live Tail sessions per account, so when yours are in use, Planton reads new lines every 5 seconds instead and says so.
- **Find** highlights matches in what is loaded. **Search** with **All of the Range** searches the whole range, and **Show Around** opens the minute around a match.
- **Copy Link** to a line, **Download**, **Open in CloudWatch** and **Logs Insights ↗**.

Only lines the service's own tasks wrote are shown, even from a log group other services share. A container whose logs go somewhere other than CloudWatch says where. Planton stores no logs.

<!-- SCREENSHOT: An ECS service's Logs tab
  Page: /{org}/aws/ecs/standard/{env}/{slug}?view=logs
  Action: Show lines from two tasks, with one task's stop line visible
  Focus: The Task, Container and Range pickers, the lines, and the stop line
  Alt: The Logs tab of an ECS service, showing lines from two tasks in time order and a line saying how one task stopped
-->

### Using the CLI

```bash
# The last 30 minutes
planton aws ecs logs checkout --env staging --since 30m

# One task's app container, only errors
planton aws ecs logs checkout --env staging --task 5f164108 --container app --grep 'ERROR|panic'

# Keep printing new lines
planton aws ecs logs checkout --env staging -f
```

| Flag | Default | Description |
|------|---------|-------------|
| `--task` | every task | One task, by its id or the start of it |
| `--container` | every container | One container, by its name in the task definition |
| `--since` | | Lines newer than this, such as `15m` or `2h` |
| `--since-time` | | Lines from this time, such as `2026-12-25T10:00:00Z` |
| `--until` | | Lines up to this time |
| `--tail` | 500 | The newest lines, up to 5,000 |
| `--grep` | | Only lines matching this regular expression |
| `-f, --follow` | | Keep printing new lines |
| `-o json` | | One object per line, for a script |

Reading logs is its own permission, separate from looking, because logs hold whatever a service prints. Every read is a line in the [Access Log](#who-did-what-the-access-log).

## Metrics

**Open Metrics**, on the Overview, charts **CPU Utilization** and **Memory Utilization** against what a task reserves (for example "% of 0.25 vCPU"), and for an Express service **Requests** and **Target Response Time** from its load balancer. Pick **Last Hour**, **Last 6 Hours**, **Last Day** or **Last 7 Days**; **Back to Overview** returns. The charts are read live from CloudWatch; Planton keeps no metrics.

```bash
planton aws ecs metrics checkout --env production --range 1d
```

`--range` takes `1h` (the default), `6h`, `1d` or `7d`, and the command prints each chart's newest reading and the range's peak; `-o json` gives every point. Through MCP, the tool is `get_aws_ecs_metrics`.

## Change What Runs

Two acts change what runs without changing what the service declares. Both are the AWS console's own:

- **Force New Deployment**, in the header, starts new tasks of the release that runs now, and they replace the running ones as the service's deployment settings say. On an Express service it runs as Express's canary. Use it when nothing should change but the tasks must start fresh: a secret they read at start was rotated, or a moving image tag was pushed again. It is shut, with its reason, while an Express canary is in flight or while a rollout ECS's circuit breaker watches is still running: that deployment settles by itself first.
- **Stop Task**, on a running task's detail, stops one wedged task, and ECS starts a replacement. Its logs stay. Where the service keeps only one task running, the confirm says the service runs none until the replacement is up. ECS records the stop as "Stopped through Planton", with the Access Log line that says who.

In a protected environment, each of these asks why first, in a **Reason** field (`--reason` in the CLI), and the reason is kept on its Access Log line.

Two more come from the Planton service that deploys it, so its record and the next deploy agree:

- **Roll Back**, on a deployment, deploys the release it replaced again through Planton, as a new ECS deployment. Use it to undo a bad release; neither act above is a rollback.
- **Change Task Count…**, on the Overview's Tasks (an Express service's Scaling), sets the fewest and the most tasks the service keeps running in this environment (the same number twice is a fixed count). It applies at once, with no build, and every later deploy keeps it. No promotion carries it to another environment. A standard service with no autoscaling gains a policy that tracks average CPU at 70%. In a protected environment it becomes a request: **Describe This Change**, then **Request Approval**, and an approver other than you decides.

The image and the task size are the service's configuration: change them in the service's **Edit Configuration**, so the next deploy keeps them.

```bash
# A new deployment of the release that runs now
planton aws ecs force-new-deployment checkout --env staging

# Stop one task; ECS starts a replacement
planton aws ecs stop-task checkout --env staging --task 5f164108

# Keep three to six tasks running: see the change first, then make it
planton aws ecs scale checkout --env staging --min 3 --max 6 --dry-run
planton aws ecs scale checkout --env staging --min 3 --max 6

# Undo a bad release
planton service rollback checkout --env staging
```

Each asks before it acts (`--yes` answers ahead of time, for a script). Coding agents get Force New Deployment and the task count through MCP (`force_aws_ecs_new_deployment`, `scale_aws_ecs_service`); Stop Task has no MCP tool, so an agent stops a task with `planton aws ecs stop-task`.

## Open a Shell

### In the Web Console

Open **Shell**, pick the **Task** and **Container**, and click **Open Shell**. Or click **Open Shell** on a container in a task's detail. You are in the container's shell (`bash` where the image has it, otherwise `sh`) through ECS Exec, in a real terminal, with no AWS login. The tab starts on the newest running task that started with ECS Exec.

- **It survives a lost connection.** If your network drops or your laptop sleeps, the shell keeps running for five minutes, and the screen catches up when you're back.
- **A container without a shell** (a distroless image, for example) says so. Its logs still show what it's doing.
- **ECS ends it, too.** ECS closes a shell after 20 minutes without input, and when the task stops.
- **ECS Exec reports no exit code.** A shell's own exit reads "The shell exited. ECS Exec reports no exit code."

When a shell can't open, the tab says why: its headline names the piece that's off, such as "Shell Access Is Off for checkout in staging", a picture and a checklist mark each piece ECS Exec needs, and one line gives the step that turns it on ([What ECS Exec Needs](#what-ecs-exec-needs)).

<!-- SCREENSHOT: An ECS service's Shell tab
  Page: /{org}/aws/ecs/standard/{env}/{slug}?view=shell
  Action: Show an open shell in a running task's app container
  Focus: The Task and Container pickers and the terminal
  Alt: The Shell tab of an ECS service in Planton, with a terminal open in one task's app container
-->

### Using the CLI

```bash
# A shell in the newest running task that started with ECS Exec
planton aws ecs exec checkout --env staging

# One task and container, in a protected environment, which asks why
planton aws ecs exec checkout --env production --task 5f164108 -c app --reason "reading the mounted config"
```

| Flag | Description |
|------|-------------|
| `--task` | The running task, by its id or the start of it; by default the newest that started with ECS Exec, and the CLI says which |
| `-c, --container` | The container, by its name in the task definition |
| `--reason` | Why you're opening it; a protected environment asks for it |
| `-- <command>` | Run this instead of the shell |

`planton aws ecs exec` always opens a terminal, because ECS Exec runs only interactively. From a script, a pipe or a coding agent it opens nothing, and says to read the logs instead.

### What Is Recorded

Opening a shell is its own permission ([who holds it](#who-may-do-what)). A key made for a coding agent never opens one. A protected environment asks why you're opening it. Access is checked again while the shell runs, so it closes when your access to open shells there ends.

Every session is a line in the [Access Log](#who-did-what-the-access-log): who, which task and container, when it started and ended. What the terminal showed is recorded too, never your keystrokes: what you type appears only where the terminal echoed it back. If Planton can't save the recording, it closes the shell. Organization Owners can replay a session: open its line in the Access Log and click **Replay**, or from the command line:

```bash
planton aws ecs access-log replay ace_01kd9x7g2mf3n4p5q6r7s8t9v0 --speed 2
```

`--speed` plays it faster or slower, and `-o cast` writes it as a file any asciinema player reads. Every replay is a line of its own.

## What ECS Exec Needs

A shell in an ECS task goes through ECS Exec, which needs four pieces. The Shell tab checks each one before it asks AWS. Where one is off, its checklist marks each piece (**ECS Exec** on the service, an Express service's **Task Role**, whether the task **Started with ECS Exec**, and its container's **Exec Agent**), and the headline names the one to fix.

```mermaid
flowchart LR
  A[Shell Access on for the environment] --> B[A release deployed after it]
  B --> C[A task started with ECS Exec]
  C --> D[ECS's Exec agent running in the container]
  D --> S[Open Shell]
```

1. **Shell Access, for each environment.** In the service's **Edit Configuration**, **Shell Access** turns ECS Exec on for the service and gives its tasks a task role that opens Session Manager's channel. Choose **A Role Planton Creates**, which holds only the connection's exec policy, or **A Role Your Company Made**, by its ARN; it needs the `ssmmessages` actions ECS Exec uses: `CreateControlChannel`, `CreateDataChannel`, `OpenControlChannel` and `OpenDataChannel`. A task role your app already runs as is offered first, so a shell never replaces it. On a connection that deploys through your own runner, only a role your company made. A new environment starts with Shell Access on, except in a protected environment or where Planton can't create the role.
2. **A release after it.** Shell Access takes effect with the next release, or when you deploy the running artifact again with `planton service deploy`. Promote, Roll Back and Redeploy reuse what was captured, so they don't carry it.
3. **A task that started with ECS Exec.** A task that started before ECS Exec was on can't be shelled into. The tab offers a newer task when one runs; otherwise **Force New Deployment** starts tasks that can.
4. **The Exec agent.** ECS starts its Exec agent in each container a moment after the container starts. While it starts, **Check Again**. An agent that stopped doesn't restart: use another task, or stop this one so ECS starts a replacement with its own.

An **Express Mode** service has no setting for ECS Exec. Where it's off, its Shell tab offers **Turn On Shell**: ECS turns ECS Exec on for the service Express runs and starts a new deployment as Express's canary, and its new tasks can be shelled into once the canary finishes. It is a change, recorded like the others, and it's shut while a deployment is in flight. ECS Exec needs a task role, so turn **Shell Access** on in Edit Configuration and ship a release first: until the service runs with that role, Turn On Shell is shut and says so. From the command line:

```bash
planton aws ecs turn-on-shell pricing --env staging
```

Planton turns Shell Access on only when it may create the task role. When it can't, the setting is shut and says why, with the way to fix it:

- **Your organization's catalog turns IAM roles off.** The setting links to the catalog policy.
- **The connection's grant leaves out IAM roles, or doesn't give Planton the exec policy.** The exec policy comes with **ECS Operations** and at least one role in **Access Granting**. **Update the Grant** opens the connection.

Three more things stop a shell, and Planton says each:

- **A cluster that encrypts ECS Exec sessions with its own KMS key.** Planton can't open a shell there: each task's role would also need to decrypt with that key. The service's other views work as before.
- **ECS refusing a shell though every piece reads ready.** The tab says "ECS Refused a Shell in Task 5f164108": the task's Exec agent has most likely stopped since Planton read it. It offers **Try Again** and, when one runs, another task whose agent runs, and quotes ECS's answer.
- **AWS refusing the connection's role.** "AWS Refused the Shell" names the connection and the action it lacks, `ecs:ExecuteCommand`: the connection's grant lacks ECS Operations ([When AWS Refuses](#when-aws-refuses)).

## Who May Do What

Each act on an ECS service is its own permission, held in an environment: **Look** (the service, its tasks, deployments, events, target health and metrics), **Logs**, **Change** (Force New Deployment, Stop Task, Turn On Shell) and **Shell**. The built-in roles hold these:

| Role | Look | Logs | Change | Shell |
|------|------|------|--------|-------|
| Organization Owner (a protected environment needs a grant there) | Yes | Yes | Yes | Yes |
| AWS ECS Operator | Yes | Yes | Yes | Yes |
| Developer | Yes | Yes | Yes | Yes |
| AWS ECS Viewer | Yes | Yes | | |
| Infrastructure Admin, Auditor, Release Approver | Yes | | | |

- **Where.** A role granted on one environment reaches the ECS services Planton deployed there. A role granted on the organization reaches every environment, except that Change and Shell stop at a [protected environment](/docs/ci-cd/deployment-targets#approval-gates) unless the role is granted there too. Look and Logs still hold there. Organization Owners are stopped the same way. A protected environment also asks why before a change or a shell.
- **Roll Back and Change Task Count…** go through the Planton service, so they ask what a deploy asks, not an ECS role.
- **A key made for a coding agent** is held to at most Look and Logs, and Change outside protected environments, whatever its holder's roles ([below](#give-a-coding-agent-its-own-key)).

### Grant a Role

In the web console, **Access** in the service's header opens the service's Access view. Its header names the service, its environment ("Protected" when it is) and the service or stack that deploys it. **Who Can Do What** lists each person, team and service account whose grant reaches the service, and which of **Look**, **Logs**, **Change** and **Shell** each holds there, grouped by where the grant was made: the environment first ("Granted on production"), then the organization.

- **A protected environment** says who its deployments wait on, and the organization's group says once what it holds back and that it needs a grant there: "Organization-wide grants reach every environment, but Change and Shell in production need a grant there."
- **Under the table**, one note gives the rule a coding agent's key follows, and another says who changes what the columns leave out: "Whoever may deploy checkout in production changes checkout-production's image, task definition, size and task count."
- **Grant Access**, beside **Back to Overview**, opens with AWS ECS Viewer chosen.
- **If your role can't grant access in that environment**, the view is read-only: one line says the role you hold and what granting takes, with **Request Access** for a role in that environment.
- **If your role can't read who has access in that environment**, its group says so and asks for that environment by name ("Request Access to production"), while the organization's grants still show.

<!-- SCREENSHOT: An ECS service's Access view
  Page: /{org}/aws/ecs/standard/{env}/{slug}?view=access
  Action: Show Who Can Do What for a protected production environment with three holders
  Focus: The Granted on production and Granted on Acme groups, the Look, Logs, Change and Shell columns, the organization group's line on what production holds back, and Grant Access
  Alt: The Access view of an ECS service in Planton, listing who can look, read logs, change and open a shell in production, with Grant Access
-->

From the command line:

```bash
# Look and read logs in staging
planton grant aws-ecs-viewer --to priya@acme.com --env staging

# Run the services in production, for a whole team
planton grant aws-ecs-operator --to team/checkout --env production

# What a role allows
planton role get aws-ecs-operator
```

`--to` takes an email, `team/<slug>` or a principal id. Without `--env`, the grant covers the whole organization. `grant` shows the role's rules and asks before it saves. Granting takes the right to manage access: an Access Admin or an Organization Owner.

## Give a Coding Agent Its Own Key

When you make a key for a coding agent, choose **A Coding Agent** under "Who will use this key?" (or pass `--for-agent`). In ECS services, such a key can at most look and read logs wherever its holder may, and start a new deployment or stop a task outside protected environments, even where its holder's role is granted on the protected one. It never opens a shell, and there is no shell tool. The same limits hold whenever a coding agent says it is acting, whatever key or sign-in it uses; the `planton` CLI and Planton's MCP tools say so by themselves. [Kubernetes Operations](/docs/operations/kubernetes-operations#give-a-coding-agent-its-own-key) says what the same key may do in clusters.

## Who Did What: the Access Log

Every look, log read, change and shell you or a coding agent do on an ECS service through Planton is written down before AWS is asked, and finished when it ends. If Planton can't write it down, it doesn't do it. Refusals are written down too.

Open **Infrastructure**, then **Access Log**, for every runtime's lines, or **Access Log** in a service's header for that service's. Each line says who acted (and the coding agent, when Planton knows one acted for them), what they did, on which service, task and container, when, and how it ended. A change's line names what ECS answered with (the deployment it started or the task it stopped) and the reason given. A shell's line has **Replay**.

**Your CloudTrail says the same.** On a keyless AWS connection, each change and each shell signs in to AWS as a session named for its line: `planton-` and the line's id, such as `planton-ace_01maz5b2t1gpqyn63g4qhvh1yn`. So CloudTrail's `UpdateService`, `StopTask` and `ExecuteCommand` events name the person behind them through the line their session is named for, with no second log to join. An open line shows its id under **Line**, beside **Copy Link**.

Organization Owners, Infrastructure Admins and Auditors read every line; everyone else reads their own, and the page says so. Planton's staff can't read the log ([Security: Planton's Staff](/docs/security#plantons-staff)).

From the command line:

```bash
# Every shell opened in an ECS service this week
planton aws ecs access-log --act shell --since 168h

# One person's acts on one service
planton aws ecs access-log -r production/AwsEcsService/checkout-production --person kofi@acme.example
```

`--act` takes `look`, `logs`, `change`, `shell` or `replay`; `--since` and `--until` take a duration ago, such as `2h`, or a date, such as `2026-12-22`. Through MCP, the tool is `list_aws_ecs_access_entries`.

## CLI Reference

Every `planton aws ecs` command names the service one of two ways: by its Planton service and `--env`, or by the infra component that deploys it with `-r` (`org/env/Kind/slug`, `env/Kind/slug`, `Kind/slug`, or its id, where the kind is `AwsEcsService` or `AwsEcsExpressGatewayService`). An environment left out is found among those the service lives in.

| Command | Description |
|---------|-------------|
| `aws ecs status` | Whether the latest deployment finished and still holds |
| `aws ecs tasks` | The tasks, running and stopped, or one task with why it stopped |
| `aws ecs events` | ECS's events, word for word |
| `aws ecs describe` | Everything the service holds in one view |
| `aws ecs metrics` | CPU and memory, and an Express service's requests and response time |
| `aws ecs logs` | The service's logs, by task and container |
| `aws ecs force-new-deployment` | Start a new deployment of the release that runs now |
| `aws ecs stop-task` | Stop one task so ECS starts a replacement |
| `aws ecs scale` | Change how many tasks the service runs, through the service that deploys it |
| `aws ecs turn-on-shell` | Turn ECS Exec on for an Express service, with a new deployment |
| `aws ecs exec` | Open a shell in a running task's container |
| `aws ecs access-log` | Who did what to your ECS services through Planton |
| `aws ecs access-log replay` | Play a shell session's recording |

Coding agents read the same answers through MCP: `find_aws_ecs_services`, `get_aws_ecs_service`, `list_aws_ecs_tasks`, `get_aws_ecs_task`, `read_aws_ecs_logs`, `get_aws_ecs_metrics` and `list_aws_ecs_access_entries`, and act with `force_aws_ecs_new_deployment` and `scale_aws_ecs_service`.

## When AWS Refuses

The reads and acts are a connection use of their own, **ECS Operations**, part of every "everything" grant. When AWS refuses one (`ecs:DescribeServices`, `logs:FilterLogEvents`, `ecs:UpdateService`, `ecs:StopTask` or `ecs:ExecuteCommand`), the page says so one way wherever it meets it, the Force New Deployment, Stop Task and Turn On Shell confirms included. It names the connection, with a link to it, and the action AWS refused: the connection's grant lacks ECS Operations, and updating its grant fixes it. No Planton role does, so nothing asks you for one, and asking again changes nothing until the grant does. Someone who may change the connection gets **Update the Grant**; anyone else gets **Ask an Infrastructure Admin**, which copies a note naming the connection, the action and where the grant is updated. When AWS is throttling reads in your account, the page says so and reads less often.

## Related Documentation

- [Operations Overview](/docs/operations) — What Cloud Ops is and which clouds it reads
- [Kubernetes Operations](/docs/operations/kubernetes-operations) — The same for your Kubernetes clusters
- [Connections > Cloud Providers](/docs/connections/cloud-providers) — How an AWS connection's grant is chosen and updated
- [Runner](/docs/runner) — The secure execution agent that carries every operation into your network
- [Security](/docs/security) — Roles, audit trails, and what Planton's staff can reach
