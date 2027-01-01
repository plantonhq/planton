---
title: Cloud Tasks Queues Through Planton
description: A Cloud Tasks queue Planton deployed (a GcpCloudTasksQueue component), read without a Google Cloud login. Covers whether the queue is moving (Running, Paused or Disabled; tasks in queue, tasks running and answered in the last minute as Google's estimates, failures included; "Slowed by the handler"), where its tasks go and who signs them, its tasks with each one's last response ("Unavailable · 503", "Permission denied · 403", "Timed out · no answer in 15s"), one task's attempts, where a task went after it finished or gave up (the queue's log, the Cloud Run handler's refused calls), reading a task's body and headers (its own recorded act, through the CLI only, credentials fingerprinted and never shown), running tasks now, deleting tasks and purging the queue (the person's acts, never a coding agent's), metrics, settings beside Planton's record, a pause made outside Planton and how an apply puts it back, who may do what, the Access Log, the MCP tools, and what to tell a wary person. Read when someone asks why tasks pile up or keep retrying, why a handler gets 403s or 404s, what a timeout means, where a task went, what a task carried, whether a queue is paused, who paused it, how to run a stuck task now, delete a poisoned one or purge a flooded queue, or who read a task's data or ran, deleted or purged tasks.
---

# Cloud Tasks Queues Through Planton

A person asks why their queue is backing up, why their tasks keep retrying, what a 403 from their Cloud Run handler means, or where a task went. Planton answers without a Google Cloud login: through `planton gcp cloudtasks` on the CLI arm, through the platform's Cloud Tasks tools on the platform-tools arm. Each look and read is judged in the environment of the component that deploys the queue, and written to the organization's Access Log before Google is asked. Looking never shows a task's data. Nothing here pauses or resumes a queue. Running, deleting and purging tasks are the person's acts, through the console or the CLI, and a coding agent never makes them. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

A task's body and headers are the person's app data. Before reading them, say what the read shows and that it is its own Access Log line, and ask; after it, say what the data means for their question and nothing more.

## Name the queue once

A queue is named by the infra component that deploys it:

- Its resource name, as `gcloud tasks` and Google's logs write it: `projects/acme-prod/locations/us-central1/queues/sms`. Planton finds the GcpCloudTasksQueue component whose last apply recorded it.
- Its slug with `--env <env>`, or `-r GcpCloudTasksQueue/<slug> --env <env>`, or the whole `-r <org>/<env>/GcpCloudTasksQueue/<slug>`, or the component's id. In a script, write the whole form.
- `planton gcp cloudtasks queues ls` lists the queues Planton deploys that you may see (`--env` narrows); it reads only Planton's records.

A task is named by its whole resource name (`projects/…/queues/sms/tasks/73128309424311`, which names its queue too), or by its id with `--queue <slug>` or `-r`.

On the platform-tools arm, `find_gcp_cloud_tasks_queues` lists the queues, and `get_gcp_cloud_tasks_queue` takes `org`, `env` and `slug`, and `part` (overview, metrics with `range`, settings, or tasks with `filter`). No MCP tool returns a task's body, a header's value or a query value.

Cloud Tasks keeps no id for a queue and takes no labels, so Planton recognizes a queue by its name only: a queue deleted and made again under the same name outside Planton reads as the one Planton deployed. A queue Google no longer has reads "deleted outside Planton". A component not deployed yet or torn down is said so, and Google isn't asked.

## Is it moving?

```bash
planton gcp cloudtasks queues describe sms --env prod
```

- **State first:** Running, Paused (every task waits) or Disabled (an App Engine queue.yaml turned it off).
- **Google's own numbers, marked as estimates:** Tasks in Queue, Tasks Running, and Answered in Last Minute. That last one counts every response, failures included, so never call it completed: it holds steady while every attempt fails. When Cloud Tasks doesn't answer its numbers, the tasks in queue come from Cloud Monitoring's depth, a few minutes behind, and the answer says so.
- **Slowed by the handler: 0.1 of 5 tasks a second.** When the handler keeps failing, Cloud Tasks backs off and dispatches far below the declared rate. Google's console doesn't show this; read it as "the handler is the bottleneck", not as a rate setting.
- **Where tasks go and who signs them:** the method and address (with the Cloud Run component that serves it when exactly one does), and the signer: OIDC or OAuth, the service account and the audience. The headers the queue sets are named, never valued.
- **Retry and logging:** attempts, backoff, and whether queue logging keeps each attempt.

## Its tasks, and why they fail

```bash
planton gcp cloudtasks tasks ls sms --env prod --filter retrying
planton gcp cloudtasks tasks describe 73128309424311 --queue sms --env prod
```

- `tasks ls` leads each row with the last response, then attempts, the next try, the task and when it was created. `--filter` takes waiting (due now, never failed), retrying (its last attempt failed) or scheduled (due later). Tasks created before the queue's last purge are hidden, because Google's list shows them again for minutes after a purge.
- **One form for every response:** "Unavailable · 503", "Not found · 404", "Permission denied · 403", "Not Tried Yet".
- **"Timed out · no answer in 15s" means Cloud Tasks stopped waiting** after the task's dispatch deadline. Google records a 504 that the handler never sent, and the handler may still be running the task. Tell the person their handler may have done the work anyway; a retry can run it twice.
- **A 403 names its likely cause as evidence, never as proof:** "This queue signs as sms-sender; if that account lacks Cloud Run Invoker on the handler, grant it there." A wrong OIDC audience gives the same 403. The fix is in the person's Google Cloud project or in the component's signer, never through this view.
- **A 404 is the handler's own answer.** A handler can answer 404 on a correct path (a record it looked up wasn't there), so check what it looks up as well as the path.
- Addresses carry no query values here (`/sms?to=…&token=…`), and headers are named only: both can hold data.

## Where a task went

A task that succeeded or gave up is gone from Google's list. What's left:

```bash
planton gcp cloudtasks logs sms --env prod --range 1d
planton gcp cloudtasks logs -r GcpCloudTasksQueue/sms --env prod --task 73128309424311
planton gcp cloudtasks logs sms --env prod --range 1d --handler
```

- **The queue's log,** when queue logging is on: each task created, each attempt dispatched (by the queue, or by a run now) and answered with its status and next try, and the last failed attempt as Gave up. `tasks describe` shows the same entries for one task.
- **Logging off keeps nothing:** the answer says so, and what turning it on costs (about two Cloud Logging entries per attempt). Logging is the component's sampling ratio, changed through the component.
- **The handler's request log** (`--handler`): how many calls from Cloud Tasks its Cloud Run service refused in the window, by status, with Cloud Run's own sentence. It answers only when exactly one Cloud Run component serves the queue's address, and needs Read Logs on that service. Cloud Run's log names neither the queue nor the caller, so it is evidence, never proof.

## A task's data: its own act, through the CLI only

```bash
planton gcp cloudtasks tasks describe 73128309424311 -r GcpCloudTasksQueue/sms --env prod --read --out task-body.json
```

- `--read` reads the task's body, its header values and its query values. It is a read of the person's app data, a separate act from looking: it takes GCP Cloud Tasks Reader or a Developer seat, and each read is its own Access Log line naming the task, written before Google is asked.
- **A credential is never shown, to anyone.** A header or query parameter named Authorization, Proxy-Authorization or Cookie, or whose name holds token, secret, key, password or auth, reads "set · 43 chars · 9f86d081": that it is set, its length, and the first 8 hex characters of its SHA-256. The person can compare that fingerprint with their own token without anyone reading it. There is no way to reveal the value through Planton.
- **A coding agent reads a task's data only through the CLI,** never an MCP tool, and only for the question the person asked. Write the body to a workspace file with `--out` (readable by its owner only), quote only what answers the question, and never paste a body into a chat, an issue or a commit.

## Running, deleting and purging are the person's

A coding agent never runs, deletes or purges Cloud Tasks: Planton refuses it, whatever role its person holds, in these words: "Coding agents don't run, delete or purge Cloud Tasks; a person with access can." When one of those is what the person needs (a task stuck behind a paused queue, a poisoned task, a queue a bad deploy flooded), say what it does in their queue and hand them the command:

```bash
planton gcp cloudtasks tasks run 73128309424311 --queue sms --env prod --reason "Customer asked for a resend"
planton gcp cloudtasks tasks delete 73128309424311 73128309424312 --queue sms --env prod --reason "Poisoned by a bad payload"
planton gcp cloudtasks queues purge sms --env prod --reason "A bad deploy flooded the queue"
```

- **Run** sends each task to its handler now, even though the queue is paused, and even if it is over its rate limit. Cloud Tasks answers when it sends the task, not when the handler answers: a success removes the task, and a failure keeps it, retried on the queue's backoff once the queue is resumed. It takes up to 60 tasks, because Google allows 60 runs a minute per region, a quota for the project's queues there. A run stops at Google's first refusal for that limit; the rest read "Not tried", and the command prints the run of the rest for once the minute is over. A task that finished or was deleted reads "Already finished or deleted".
- **Delete** deletes tasks before they run, up to 100 at once. It can't be undone, and Cloud Tasks refuses a new task by a deleted task's name for up to a day, so a producer that names its tasks can't make that one again until then. A task already gone is what a delete wants.
- **Purge** deletes every task created before now, and says how many tasks the queue counted just before (Google's estimate). It can't be undone; it can take up to a minute, and a task may still run meanwhile. Tasks created after the purge stay, and so do the queue and its settings. The task list hides purged tasks that Google's list still shows for minutes.
- **Each asks first,** in the queue's own facts, and each task's outcome comes back in a table. With no terminal the command refuses and shows the command with `--yes` added; `--yes` is the person's yes ahead of time, never the agent's.
- **Who:** GCP Cloud Tasks Editor or a Developer seat in the queue's environment. In a protected environment only a grant made on that environment reaches it, and it asks why (`--reason`).
- **Each is a line in the Access Log before Google is asked,** naming every task it asked (a purge, the purge's time), and a card in Organization Activity once Cloud Tasks did it. Planton sends each act once and never retries it. **Cloud Tasks' Answer Didn't Come Back** means Cloud Tasks may or may not have done it: read the queue's log (`planton gcp cloudtasks logs`) rather than running it again, since a second run sends a task to its handler twice.
- They change what the queue holds, never what it declares: pause, resume, rate and retry change only through the component.

## Metrics

```bash
planton gcp cloudtasks queues metrics sms --env prod --range 1d
```

`--range 1h|6h|1d|7d|30d`. Attempts succeeded against failed (Cloud Monitoring counts a 403, a 404, a 503 and a timeout alike, so a task's last response says why), queue depth, attempt delay p50 and p95, and the enqueue calls Cloud Tasks refused, by method and code: the producer's failures, which the queue never sees as tasks. A series with no points says No data, never zero. Every chart runs a few minutes behind.

## Settings, and a pause made outside Planton

```bash
planton gcp cloudtasks queues settings sms --env prod
```

Each setting Cloud Tasks applies (state, rate, retry, routing, signer, logging) beside Planton's record: as recorded, differs with Planton's value, or Google's default. Whether the queue drifted has one judge, the component's drift check, carried as it found it.

**A pause made in Google Cloud reads "Paused in Google Cloud · Planton declares Running".** Cloud Tasks records no time for it, so none is said. The drift check finds it, and the component's next apply puts the declared state back: its plan shows the queue's state row before anyone approves, and the apply resumes (or pauses) the queue to match. To hold a queue paused on purpose, declare it in the component (`desiredState: PAUSED`) and apply. Planton's view never pauses or resumes a queue, and neither should an agent through Google's own tools.

## Who may do what

| Act | Who, by default | A coding agent |
|---|---|---|
| Look (overview, metrics, settings, tasks, a task, the queue's log) | GCP Cloud Tasks Observer, GCP Cloud Tasks Reader, GCP Cloud Tasks Editor, Developer, Organization Owner, Infrastructure Admin, Auditor, Release Approver | Wherever its person may, CLI and MCP |
| Read a task's data (body, header values, query values) | GCP Cloud Tasks Reader, GCP Cloud Tasks Editor, Developer, Organization Owner | Wherever its person may, through the CLI only |
| Run tasks now, delete tasks, purge the queue | GCP Cloud Tasks Editor, Developer, Organization Owner; in a protected environment only a grant made on that environment, and it asks why (`--reason`) | Never: Planton refuses it |

Each is held in the component's environment. Counting the handler's refused calls also needs Read Logs on the Cloud Run service. A refusal by Planton names the role that is missing and who can grant it there; relay it, and tell the person before trying when you expect one. Granting is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant gcp-cloud-tasks-observer --to priya@acme.com --env prod
planton grant gcp-cloud-tasks-reader --to leo@acme.com --env staging
planton grant gcp-cloud-tasks-editor --to leo@acme.com --env staging
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton gcp cloudtasks access-log sms --env prod --since 168h
planton gcp cloudtasks access-log --act read --person grace@acme.example
planton gcp cloudtasks access-log --env prod --act purge --since 720h
```

Every look, read, run, delete and purge is a line in the organization's Access Log before Google is asked, and one whose line can't be written doesn't happen. Refusals are lines too. Each line says who (and the agent that acted with them), the act, what was asked (the part looked at, the task whose data was read, the tasks a run or a delete named, the reason), the queue, project and location, the connection, the component's environment, and how it ended (how many tasks Cloud Tasks ran or deleted, a purge's time); never a body, a header's value or a query value. `--act look|read|run|delete|purge`, `--person`, `--since` and `--until` narrow it. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## The platform-tools arm

| Tool | What it answers |
|---|---|
| `find_gcp_cloud_tasks_queues` | The organization's Cloud Tasks queues Planton deploys |
| `get_gcp_cloud_tasks_queue` | `part`: overview, metrics, settings or tasks |
| `list_gcp_cloud_tasks_access_entries` | The Access Log's Cloud Tasks lines (`act`: look, read, run, delete or purge) |

Every tool only looks. None returns a task's body, a header's value or a query value, and none runs, deletes or purges: those are the person's, through the console or the CLI.

## The connection, and when Google refuses

The Google Cloud connection's **Cloud Tasks Operations** use reads the queue (and Google's estimates), its tasks, a task's data when a person allowed to asks, Cloud Monitoring's metrics for it, and its log and its handler's request log in Cloud Logging; it runs, deletes and purges tasks when a person allowed to asks. It never pauses or resumes a queue: those go through the component. A grant made before the acts may lack `cloudtasks.tasks.run`, `cloudtasks.tasks.delete` or `cloudtasks.queues.purge`; the refusal names the one, and Update the Grant adds it. "Google refused … cloudtasks.tasks.list" (or `cloudtasks.tasks.fullView`, `monitoring.timeSeries.list`, `logging.logEntries.list`) means the grant lacks it: an Owner or Infrastructure Admin uses Update the Grant on the connection. No Planton role fixes it. A part Google refuses on its own (the metrics, the queue's log) is named while the rest reads. "The Cloud Tasks API is off" names the project to turn it on in. "Google is throttling reads" means the project's own quota is spent; ask again shortly.

## Before, during and after

- **Before** a read of a task's data, say what it shows (the body, header values, query values; credentials only as a fingerprint), that it is recorded in the person's name, and ask. Before handing over a run, a delete or a purge, say what it does in their queue (a run goes even though the queue is paused; a deleted task's name stays taken for up to a day; a purge can't be undone).
- **During,** say which command runs and where the body goes (`--out` to a workspace file).
- **After,** say what the data means for the question (a missing field, the wrong tenant id), not the data itself.

## When the person is wary

- **"Can Planton or the agent read our tokens?"** No. A header or query parameter whose name marks a credential reaches Planton's answer only as set, its length and a fingerprint, for everyone, and there is no reveal.
- **"Will the agent pause, purge or delete our tasks?"** No. A coding agent never runs, deletes or purges: Planton refuses it, whatever role its person holds. A person with GCP Cloud Tasks Editor can, and each act asks first, asks why in a protected environment, and is an Access Log line before Google is asked. Nothing here pauses or resumes a queue: its state changes only through the component and its plan.
- **"Someone paused our queue in Google. Will Planton undo it behind our back?"** Only through an apply of the component, whose plan shows the state row first. A drift check only reports.
- **"Who read what our tasks carried, or purged our queue?"** The Access Log names every read and the task it read, and every run, delete and purge with the tasks it named and the reason given.
- **"Does looking cost us?"** Looking reads the queue and Cloud Monitoring and Cloud Logging. Google prices those reads; Planton shares each answer among everyone looking for a few seconds (the queue) to a minute (metrics).
- **"How do we take the access back?"** Remove a person's or team's role grant in Planton. Update the connection's grant to leave out Cloud Tasks Operations, or narrow or remove the role in your own Google Cloud project, to stop Planton reaching the queue at all.
