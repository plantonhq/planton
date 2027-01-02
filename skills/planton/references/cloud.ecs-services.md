---
title: Working in an ECS Service Through Planton
description: An Amazon ECS service Planton deployed (a traditional AwsEcsService or an Express AwsEcsExpressGatewayService), read and run without an AWS login. Covers its status, tasks, events and metrics, its logs, the acts that change what runs (a new deployment, stopping a task, the task count, a rollback), shells and what ECS Exec needs, the Access Log and shell replay, the MCP tools, and who may do what (AWS ECS Viewer, AWS ECS Operator, Developer, the protected edge, the agent rule, granting a role). Read when someone asks how an ECS service is doing, why its tasks stop, what it logged, to restart, stop, scale or roll it back, for a shell, who did what to it, or who may do what on it.
---

# Working in an ECS Service Through Planton

A person asks how an ECS service is doing, why its tasks keep stopping, what it logged, to restart or scale it, for a shell, or who did what to it in production. Planton answers all of it without an AWS login: through `planton aws ecs` on the CLI arm, through the platform's ECS tools on the platform-tools arm. Each read and act is judged in the environment of the component that deploys the service, and written to the organization's Access Log before AWS is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every act here obeys.

## Name the service once

Every `planton aws ecs` command names the service one of two ways:

- By its Planton service and environment: `planton aws ecs status checkout --env staging`.
- By the infra component that deploys it, with `-r`: `-r AwsEcsService/<slug> --env <env>` for a traditional service, `-r AwsEcsExpressGatewayService/<slug>` for an Express service, or the whole `-r <org>/<env>/<Kind>/<slug>`. In a script, write the whole form.

An environment left out is found among those the service or component lives in. On the platform-tools arm, `find_aws_ecs_services` lists them and returns each one's `kind`; every other tool takes `org`, `env`, `kind` and `slug`.

## Look: status, tasks, events, describe

```bash
planton aws ecs status checkout --env staging
planton aws ecs tasks checkout --env staging --stopped
planton aws ecs tasks checkout --env staging 5f164108
planton aws ecs events checkout --env staging
planton aws ecs describe -r staging/AwsEcsExpressGatewayService/pricing-staging
```

- `status` answers in ECS's own words whether the latest deployment finished and still holds: running, desired and pending tasks, the rollout's status (a circuit-breaker rollback reads `ROLLBACK_SUCCESSFUL` from ECS's own deployment record, even after the service settles on the release it restored), the newest stopped task's stop code, reason and container exit codes, target health, and what Planton's deploy check recorded at deploy time. It adds the stopped task's last log line beside its exit code when you may read logs.
- An Express service leads with its Application URL and Express's status, tells a canary in flight step by step (which step it is on, the share of traffic on the new release, the alarm it watches), and says how Express scales it. `describe` adds the resources Express creates and manages for it: cluster, shared load balancer, certificate, listener and rule, target groups, security groups, log group, rollback alarm and scaling target.
- `tasks` (`--stopped`, `--all`, or one task's id) and `events` read the rest. Each release names the Planton run that made it.
- **7 days of history.** AWS keeps stopped tasks for about an hour and a service's newest 100 events. Planton watches every ECS service it deployed once a minute and keeps both for 7 days, so tasks and events include what it kept, marked Kept by Planton (`kept`: true in an answer), and say when Planton couldn't watch and why. When the live read fails (a runner down, AWS refusing), `tasks --stopped` and `events` still print what Planton kept after the failure, and still exit 1.

## Metrics

```bash
planton aws ecs metrics checkout --env production --range 1d
```

`planton aws ecs metrics` reads CloudWatch's CPU and memory utilization for the service's tasks, each against what a task reserves, and for an Express service its load balancer's requests and target response time. `--range` is `1h`, `6h`, `1d` or `7d`. The tool is `get_aws_ecs_metrics`. Planton stores no metrics: each answer is read live from CloudWatch.

## Logs

```bash
planton aws ecs logs checkout --env staging --since 30m
planton aws ecs logs checkout --env staging --task 5f164108 --container app --grep 'ERROR|panic'
planton aws ecs logs checkout --env staging -f
```

`planton aws ecs logs` (`--task` (an id or its start), `--container`, `--since`, `--since-time`, `--until`, `--tail`, `--grep`, `-f`; `-o json` for one object per line) prints what the containers wrote to CloudWatch Logs, each line with its task, and where a task stopped, its exit code and ECS's reason. Only lines the service's own tasks wrote are shown, even from a log group other services share. The tool is the bounded `read_aws_ecs_logs` (`task_id`, `container`, `since`, `until`, `grep`, `max_lines`; history only, never live). Reading logs is its own permission, separate from looking, because logs hold whatever a service prints. Every line is masked on Planton's runner before it reaches anyone, the search included: by the names of the variables the task definition takes from Secrets Manager or Parameter Store, and by secrets' shapes (a `pak_` key, a private key, a bearer token, a password in a URL, a `…_PASSWORD=` assignment). Each masked value reads `[redacted]`. A secret with an innocent name and no known shape, printed alone, can't be recognised; relay lines as they come and never guess what was masked.

## Changing what runs

Every one of these changes what runs in the person's AWS account. Before: say what the act will do and what it won't, then ask. During: say which command or tool you are running. After: say what ECS did (the deployment it started, the task it stopped, the run it followed). `cloud.exploration.md` has the consent rules.

```bash
planton aws ecs force-new-deployment checkout --env staging
planton aws ecs stop-task checkout --env staging --task 5f164108
planton aws ecs scale checkout --env staging --min 3 --max 6 --dry-run
planton service rollback checkout --env staging
```

- **A new deployment of what runs now.** `force-new-deployment` (the tool `force_aws_ecs_new_deployment`) starts new tasks of the same task definition, which replace the running ones; an Express service runs it as its canary. Use it when nothing should change but the tasks must start fresh: a secret they read at start was rotated, or a moving image tag was pushed again. ECS refuses it while an Express canary is in flight or while a rollout its circuit breaker watches is still running; let that settle and ask again.
- **Stop one task.** `stop-task` (`--task`, an id or its start, as `tasks` prints it) stops one wedged task, and ECS starts a replacement. Its logs stay, and ECS records the stop as "Stopped through Planton" with the Access Log line that says who. It is CLI-only: there is no tool. To replace every task, force a new deployment instead.
- Both ask first and take `--yes` as the yes ahead of time (with no terminal they refuse without it, exit 1, nothing done). `-o json` writes the deployment or the stopped task.
- **A protected environment asks why.** There, `force-new-deployment`, `stop-task` and `turn-on-shell` take `--reason "<why>"`, in the person's words. Without one the CLI shows "Say Why" with the command to run again, and nothing happens. The tool takes an optional `reason`, but a coding agent never changes ECS in a protected environment. Ask the person for the reason; never invent one. It's kept on the Access Log line and the activity card.
- **Neither is a rollback.** To undo a bad release, roll the service back (`planton service rollback`, the tool `rollback_service_deployment`), which deploys the earlier release through Planton so its record and the next deploy agree. The console's Deployments tab offers Roll Back on a deployment that replaced a release a Planton run made.
- **The task count is the environment's own setting.** `planton aws ecs scale <service> --env <env> --min <n> --max <n>` (the tool `scale_aws_ecs_service`, with `min_tasks` and `max_tasks`) sets the fewest and the most tasks the service keeps running (the same number twice is a fixed count). It changes through the Planton service that deploys it, applied without a build (an Apply Settings run that applies only the ECS component). No promotion carries it to the next environment, and no later deploy or rollback drops it. A traditional service keeps its declared scaling policy; one that declares none gains the preset that tracks average CPU at 70%. `--dry-run` shows the count now and after and what the run applies; otherwise it asks first (`--yes`) and follows the run, and a protected environment's run waits at its gate for an approver other than the asker (`--description` says why). In the console it is Change Task Count… on the Overview. A component no service deploys is scaled on the component, or in the stack that owns it.
- The image and the size are the service's configuration, changed through its Planton service or component, so the next deploy keeps them.

## Shells are the person's

An agent never opens a shell, and there is no shell tool. When a person wants one, give them the command:

```bash
planton aws ecs exec checkout --env staging
planton aws ecs exec checkout --env production --task 5f164108 -c app --reason "reading the mounted config"
```

- `planton aws ecs exec` (`--task <id>`, `-c <container>`, `--reason <why>`, `-- <command>`) opens a terminal in a running container through ECS Exec. It always opens a terminal: ECS Exec runs only interactively and reports no exit code, so a shell's own exit reads as exited, code unknown. With no `--task` it picks the newest running task with Exec and says which. A protected environment asks why first.
- **Shell Access.** A traditional service's shell needs Shell Access on for that environment, in the Planton service's Edit Configuration. It turns ECS Exec on and gives the tasks a task role holding the connection's ECS Exec policy (one Planton creates, or one the company made). It takes effect with the next release or a `planton service deploy`; promote, rollback and redeploy reuse what was captured, so they don't carry it.
- **Express's Turn On Shell.** An Express service holds no Exec setting, so its Shell tab offers Turn On Shell, and the CLI offers `planton aws ecs turn-on-shell <service> --env <env>`. It turns ECS Exec on and starts a new deployment (Express's canary); its new tasks can be shelled into once the canary finishes. It is a recorded change, asks first, and is refused while a deployment is in flight. Shell Access still gives the tasks the role the shell needs. There is no tool for it: an agent never needs a shell.
- **When Exec is off, the refusal names the piece:** Shell Access off for the environment (turn it on in Edit Configuration), a task started before Exec was on (pick a newer task), the Exec agent not running yet, or a cluster that encrypts Exec with a KMS key (Planton can't open a shell there). Relay the step it names.
- Every shell is an Access Log line with a recording of what the terminal showed, never keystrokes. Only Organization Owners replay one (below).

## Who may do what

Each act on an ECS service is its own permission, held in an environment: **look** (status, tasks, deployments, events, target health, metrics), **logs**, **change** (a new deployment, stopping a task, Turn On Shell) and **shell**.

| Role | Look | Logs | Change | Shell |
|---|---|---|---|---|
| AWS ECS Viewer | Yes | Yes | | |
| AWS ECS Operator | Yes | Yes | Yes | Yes |
| Developer | Yes | Yes | Yes | Yes |
| Organization Owner | Yes | Yes | Yes | Yes |
| Infrastructure Admin, Auditor, Release Approver | Yes | | | |

- **A protected environment stops organization-wide change and shell.** A role granted on the organization still looks and reads logs in a protected environment, but changes and opens shells there only when it is granted on that environment itself. Organization Owners are stopped the same way.
- **A key made for a coding agent** looks and reads logs wherever its holder may, changes only outside protected environments (even where its holder's role is granted on the protected environment), and never opens a shell. A refusal says so; do not look for another way in. An agent using the person's own sign-in or ordinary key is, to Planton, that person.
- **The task count and a rollback** ask what every deploy asks (deploy on the service's deployments there), not an ECS role.
- **Who holds what on one service.** In the web console, the service's page has Access beside Access Log: it lists who holds Look, Logs, Change and Shell there, grouped by where each grant was made (the service's environment, then the organization), what a protected environment holds back from organization-wide grants, and the agent rule. Point a person who asks "who can open a shell on tracking in production?" there; it reads the same answers Planton enforces. Planton Desktop leaves it out.
- **Granting a role.** Granting is the person's: it takes the right to manage access (an Access Admin or an Organization Owner). Give them the command, which shows the role's rules and asks before it saves:

  ```bash
  planton grant aws-ecs-viewer --to priya@acme.com --env staging
  planton grant aws-ecs-operator --to team/checkout --env production
  ```

  `--to` takes an email, `team/<slug>` or a principal id. Without `--env` the grant covers the whole organization, which a protected environment stops for change and shell. `planton role get aws-ecs-operator` shows a role's rules. In the console, a person grants these roles from Grant Access on the environment's Access tab or on a member's page.

## Who did what: the Access Log

```bash
planton aws ecs access-log --act shell --since 168h
planton aws ecs access-log checkout --env production --person kofi@acme.example
planton aws ecs access-log replay ace_01kd9x7g2mf3n4p5q6r7s8t9v0
```

`planton aws ecs access-log` lists each look, log read, change and shell on ECS services through Planton: who acted and with which agent, the act, the service, task and container, when, and how it ended. It narrows by service (named as every `planton aws ecs` verb names it, or `-r`), act (`--act look|logs|change|shell|replay`), person (`--person`), environment (`--env`) and time (`--since`, `--until`: a duration such as `24h` or a date). The tool is `list_aws_ecs_access_entries`, which narrows by the service's `infra_component_id` from `find_aws_ecs_services`. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own, and the answer says so. Only Organization Owners replay a shell: `planton aws ecs access-log replay <line>` plays its recording, and each replay is a line of its own. In the console, every runtime's lines are under Infrastructure, Access Log, and the ECS service page's header has **Access Log**, narrowed to that service.

## The platform-tools arm

| Tool | What it answers or does |
|---|---|
| `find_aws_ecs_services` | The organization's ECS services Planton deploys, each with its `kind` |
| `get_aws_ecs_service` | `kind` AwsEcsService or AwsEcsExpressGatewayService; `part`: overview, deployments, events, or resources for an Express service |
| `list_aws_ecs_tasks` | Running and stopped tasks; a failed live read answers an error that still carries the kept tasks under `kept` |
| `get_aws_ecs_task` | One task; a stopped task AWS no longer holds answers from Planton's kept copy |
| `read_aws_ecs_logs` | The bounded log read, history only |
| `get_aws_ecs_metrics` | CPU and memory, and an Express service's requests and response time |
| `list_aws_ecs_access_entries` | The Access Log's ECS lines |
| `force_aws_ecs_new_deployment` | A new deployment of what runs now (`org`, `env`, `kind`, `slug`); a change |
| `scale_aws_ecs_service` | The task count, through the Planton service (`min_tasks`, `max_tasks`); a change |

Stop Task, Turn On Shell and shells have no tool. Each look and each read of logs is a line in the Access Log, judged in the component's environment.

## When AWS refuses

- "AWS refused … ecs:DescribeServices" (or a logs action such as logs:FilterLogEvents, ecs:UpdateService or ecs:StopTask for an act, or ecs:ExecuteCommand for a shell) means the connection's grant lacks ECS Operations: update its grant. No Planton role fixes it.
- "AWS is throttling reads" means the account's own ECS read limits are spent; ask again shortly.

## When the person is wary

- **"Will your agent change things in production?"** Not on its own. A key made for an agent looks and reads logs; it starts a new deployment or stops a task only outside protected environments, and never opens a shell. And you change nothing without the person's yes.
- **"Does my team need AWS logins now?"** No. Planton reads and acts through the organization's AWS connection, from the runner that connection names; people and agents never get AWS credentials from Planton, and every act passes Planton's checks and its record.
- **"Can we see what an agent did?"** Every look, log read, change and shell, and every refusal, is a line in the Access Log naming the person and the agent, written before AWS is asked.
- **"Does a shell hand out more than it should?"** A shell needs Shell Access on for the environment, a role that allows it there, and a person, never an agent. A protected environment asks why, and every session is recorded.
