---
title: "Cloud Tasks Queues"
description: "Work with the Cloud Tasks queues Planton deployed: whether a queue is moving, why its tasks keep failing, where a task went, what a task carried, running, deleting and purging tasks, and a record of every act"
icon: gcp
order: 32
tags:
  - Cloud Ops
  - Google Cloud
  - Cloud Tasks
  - Access Log
---

# Cloud Tasks Queues

Your team works with the Cloud Tasks queues Planton deployed from Planton instead of the Google Cloud console. Nobody needs a Google Cloud sign-in. A queue's page answers the first question you have about a queue: is it moving, and if its tasks keep failing, why? It says what Google's console leaves out: when a failing handler is what slows the queue, what a timeout really means, and where a task went once Cloud Tasks no longer has it. Each person and each coding agent sees and does only what their role allows in the queue's environment, and every look, read and act is written down before it reaches Google. The console, Planton Desktop and the `planton gcp cloudtasks` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> S[Your queue in Cloud Tasks]
```

The [runner](/docs/runner) works inside your network, so your Google Cloud credentials never leave it.

What it never changes: what a queue declares. Its state (running or paused), rate limits, retry, routing, signer and logging change only through its GcpCloudTasksQueue component and a deploy; the acts here run, delete and purge tasks, never the queue's settings. It isn't a window onto your whole project either: it covers only the queues Planton deployed.

## Open a Queue

A queue opens from its GcpCloudTasksQueue component's page with **Open in Cloud Tasks**. The page leads with the queue's name, its environment, its project and location, and the component that deploys it. Its tabs are **Overview**, **Tasks**, **Metrics**, **Logs**, **Live Configuration** and **Access Log**. **Access**, in the header, shows who may look, read and act; **Google Cloud Console** leaves Planton for the same queue in Google Cloud and needs a Google sign-in.

From the terminal, name a queue by its resource name, as `gcloud tasks` and Google's logs write it, by its component's name with `--env` (`sms --env prod`), or with `-r` as every Planton page opens it:

```bash
planton gcp cloudtasks queues ls --env prod
planton gcp cloudtasks queues describe projects/acme-prod/locations/us-central1/queues/sms
planton gcp cloudtasks queues describe -r GcpCloudTasksQueue/sms --env prod
```

`planton gcp cloudtasks queues ls` reads only Planton's records; it never asks Google and never lists a queue Planton didn't deploy. Cloud Tasks keeps no id for a queue and takes no labels, so Planton recognizes a queue by its name alone, and the Overview says so once. A queue Google no longer has reads *Deleted Outside Planton*, with **Reconcile** on the component to make it again; Google holds a deleted queue's name for up to 7 days, so a reconcile can fail until then, and the page says *Google Holds This Name*. A component that isn't deployed yet says so, and Google isn't asked.

## Is It Moving?

**Overview** leads with the queue's state, then Cloud Tasks' own numbers, marked as Google's estimates:

| What you see | What it means |
|---|---|
| *Running*, *Paused*, *Disabled* | The queue's state. A paused queue dispatches nothing on its own; a disabled one was turned off by an App Engine `queue.yaml` |
| **Tasks in Queue**, **Tasks Running** | How many tasks wait, and how many Cloud Tasks has sent and awaits an answer for |
| **Answered in Last Minute, failures included** | Every response Cloud Tasks got in the last minute. It holds steady while every attempt fails, so it is never a count of tasks completed |
| *Slowed by the handler: 0.1 of 5 tasks a second* | When the handler keeps failing, Cloud Tasks backs off and dispatches far below the declared rate. The handler is the bottleneck, not the rate |

When Cloud Tasks doesn't answer its own numbers, the tasks in queue come from Cloud Monitoring's depth, a few minutes behind, and the page says so. Below the numbers, **Where Tasks Go** names the method and address (and the Cloud Run component that serves it, when exactly one does) and who signs each task: OIDC or OAuth, the service account and the audience. The headers the queue sets are named, never valued. Then the retry settings, and whether queue logging keeps each attempt.

A queue paused in Google Cloud reads *Paused in Google Cloud · Planton declares Running*, with the way back (below, under Live Configuration).

## Why Do Its Tasks Keep Failing?

**Tasks** lists the queue's tasks, each row led by its last response in one form: *Unavailable · 503*, *Not found · 404*, *Permission denied · 403*, *Not Tried Yet*. Then its attempts, its next try, the task, and when it was created. Filter to **Waiting** (due now, never failed), **Retrying** (its last attempt failed) or **Scheduled** (due later). Tasks created before the queue's last purge are hidden, because Google's list shows them again for minutes after a purge.

```bash
planton gcp cloudtasks tasks ls sms --env prod --filter retrying
planton gcp cloudtasks tasks describe 73128309424311 --queue sms --env prod
```

A task's page shows where it stands, its last response with what it means, and its first and last attempts as Cloud Tasks keeps them. What each response means:

- **Timed out · no answer in 15s.** Cloud Tasks stopped waiting after the task's dispatch deadline. Google records a 504 the handler never sent, and the handler may still be running the task, so a retry can run it twice.
- **Permission denied · 403.** Said as likely, never as certain: "This queue signs as sms-sender; if that account lacks Cloud Run Invoker on the handler, grant it there." A wrong OIDC audience gives the same 403.
- **Not found · 404.** The handler's own answer. A handler can answer 404 on a correct path when a record it looked up isn't there, so check what it looks up as well as the path.
- **Unavailable · 503**, and other 5xx and 429 answers: retrying may help, and Cloud Tasks tries again on the queue's backoff.

Addresses carry no query values here, and headers are named only: both can hold your data.

## Where Did a Task Go?

A task that succeeded or gave up is gone from Google's list. **Logs** shows the queue's own log when queue logging is on: each task created, each attempt dispatched (by the queue, or by a run now) and answered with its status and next try, and the last failed attempt as *Gave up*. A task's page shows the same entries for that task, even after it is gone. With logging off, Cloud Tasks keeps nothing once a task finishes or gives up; the tab says so and what turning it on costs (about two Cloud Logging entries per attempt). Logging is the component's sampling ratio.

**Its handler's request log** counts the calls from Cloud Tasks that the queue's Cloud Run service refused, by status, with Cloud Run's own sentence. It answers only when exactly one Cloud Run component serves the queue's address. Cloud Run's log names neither the queue nor the caller, so it is evidence, never proof.

```bash
planton gcp cloudtasks logs sms --env prod --range 1d
planton gcp cloudtasks logs -r GcpCloudTasksQueue/sms --env prod --task 73128309424311
planton gcp cloudtasks logs sms --env prod --range 1d --handler
```

## What Did a Task Carry?

**Read Body and Headers**, on a task's page, reads the task's body, its header values and its query values. It is a read of your app's data, a separate act from looking, and its own line in the Access Log naming the task. The body shows as text (JSON pretty-printed), or as base64 when its bytes aren't text.

A credential is never shown, to anyone. A header or query parameter named Authorization, Proxy-Authorization or Cookie, or whose name holds token, secret, key, password or auth, reads *set · 43 chars · 9f86d081*: that it is set, its length and the first 8 hex characters of its SHA-256. You can compare that fingerprint with your own token without anyone reading it. There is no way to reveal the value through Planton.

```bash
planton gcp cloudtasks tasks describe 73128309424311 -r GcpCloudTasksQueue/sms --env prod --read --out task-body.json
```

`--out` writes the body to a file, readable by you only, as the task holds it (a base64 body decoded).

## Metrics

**Metrics** reads Cloud Monitoring over 1 hour, 6 hours, 1 day, 1 week or 30 days: attempts succeeded against failed, queue depth, attempt delay (p50 and p95, how late each attempt went against its schedule), and the enqueue calls Cloud Tasks refused, by method and code. Those last are your producer's failures, which never become tasks. Cloud Monitoring counts a 403, a 404, a 503 and a timeout alike as failed, so a task's last response says why. A series with nothing reported says *No data*, never zero, and every chart runs a few minutes behind.

```bash
planton gcp cloudtasks queues metrics sms --env prod --range 1d
```

## Live Configuration, and a Pause Made Outside Planton

**Live Configuration** shows each setting Cloud Tasks applies (state, rate limits, retry, routing, signer, logging) beside Planton's record: *As recorded*, *Differs* with Planton's value, or *Google default*. Whether the queue drifted has one judge, the component's own drift check, shown as it last ran. The tab compares and changes nothing.

A pause made in Google Cloud reads *Paused in Google Cloud · Planton declares Running*. Cloud Tasks records no time for a pause, so none is said. **Reconcile**, on the component's drift check, runs the component's apply: its plan shows the queue's state row first, and the apply resumes the queue. To keep a queue paused on purpose, declare `desiredState: PAUSED` on the component and deploy it. A rate or retry changed in Google Cloud reads *Differs*, with Planton's value, and the component's next apply puts it back too.

```bash
planton gcp cloudtasks queues settings sms --env prod
```

## Run, Delete and Purge


Three acts change what a queue holds, never what it declares. Each asks first, in the queue's own facts; in a [protected environment](/docs/security/authentication-and-authorization) it asks why, and the reason is kept with the act.

**Run Task**, on a task's page, sends the task to its handler now. It "runs now, even though the queue is paused, and even if it is over its rate limit", naming only what applies to your queue. Cloud Tasks answers when it sends the task, not when the handler answers: a success removes the task, and a failure keeps it, retried on the queue's backoff once the queue is resumed. A task that finished or was deleted reads *Already Finished or Deleted*, and nothing is run.

**Delete Task** deletes a task before it runs. It can't be undone, and Cloud Tasks refuses a new task by a deleted task's name for up to a day.

**Run Selected** and **Delete Selected** act on several tasks you tick on the Tasks tab, as one act: one Access Log line names every task, and each task's outcome comes back on its own. Google allows 60 runs a minute per region, a quota for your project's queues there, so a run takes up to 60 tasks and stops at Google's first refusal for that limit; the rest read *Not tried*, ready to run once the minute is over. A delete takes up to 100.

**Purge Queue**, in the queue's **More** menu, "deletes every task created before now (12 tasks)", counted by Cloud Tasks just before. The queue and its settings stay, and so do tasks created after the purge. It can't be undone; it can take up to a minute, and a task may still run meanwhile. Cloud Tasks answers with the purge's time, and the Tasks tab hides every task created before it.

```bash
planton gcp cloudtasks tasks run 73128309424311 --queue sms --env prod --reason "Customer asked for a resend"
planton gcp cloudtasks tasks delete 73128309424311 73128309424312 --queue sms --env prod
planton gcp cloudtasks queues purge sms --env prod --reason "A bad deploy flooded the queue"
```

Each command asks first; `--yes` is your yes ahead of time, and with no terminal and no `--yes` it refuses and shows the command with `--yes` added. Planton sends each act once and never retries it. If Cloud Tasks' answer never comes back, the page says Cloud Tasks may or may not have done it, and the queue's log says whether it did: running it again could send a task to its handler twice.

## Who May Do What

| You want to | Console | CLI | Role in the queue's environment |
|---|---|---|---|
| Look at the queue, its tasks, a task's attempts, metrics, logs and settings | The queue's page | `planton gcp cloudtasks queues describe`, `metrics`, `settings`, `tasks ls`, `tasks describe`, `logs` | GCP Cloud Tasks Observer |
| Read a task's body, header values and query values | Read Body and Headers | `planton gcp cloudtasks tasks describe --read` | GCP Cloud Tasks Reader |
| Run tasks now, delete tasks, purge the queue | Run Task, Delete Task, Run Selected, Delete Selected, Purge Queue | `planton gcp cloudtasks tasks run`, `tasks delete`, `queues purge` | GCP Cloud Tasks Editor |

Each role holds the ones above it, and the built-in Developer role holds all three. Infrastructure Admins, Auditors and Release Approvers only look. Counting the handler's refused calls also needs Read Logs on its Cloud Run service. A role granted on the whole organization looks and reads in a protected environment, but runs, deletes and purges there only when granted on that environment itself. **Access**, in the queue's header, shows who can look, read and act, and where each grant was made; **Grant Access** starts there.

```bash
planton grant gcp-cloud-tasks-editor --to leo@acme.com --env staging
```

A coding agent works through the same `planton gcp cloudtasks` commands, or through Planton's MCP tools: `find_gcp_cloud_tasks_queues`, `get_gcp_cloud_tasks_queue` and `list_gcp_cloud_tasks_access_entries`. Planton knows a coding agent by the key made for it, or when the CLI or MCP call comes from a coding agent's session. An agent looks wherever its person may, and reads a task's data only through the CLI, writing the body to a file in its workspace with `--out`; no MCP tool returns a body, a header's value or a query value. It never runs, deletes or purges: Planton refuses it ("Coding agents don't run, delete or purge Cloud Tasks; a person with access can."), whatever its person may do, and the agent hands the command to its person.

## Who Did What: the Access Log

Every look, read, run, delete and purge made through Planton is a line, written before Google is asked: who, the coding agent they acted through, what, where and how it ended. If Planton can't write the line, the act doesn't happen. A read names the task whose data was read. A run or a delete names every task it asked, with each task's outcome; a purge holds the purge's time Cloud Tasks answered; each keeps the reason given. A line never holds a body, a header's value or a query value. The queue's **Access Log** tab lists its own lines; Owners, Infrastructure Admins and Auditors read everyone's, anyone else their own.

Runs, deletes and purges Cloud Tasks carried out also appear in **Organization Activity** for Owners, Infrastructure Admins and Auditors; each links to its Access Log line.

```bash
planton gcp cloudtasks access-log sms --env prod --act read --since 168h
planton gcp cloudtasks access-log --env prod --act purge --since 720h
```

## What Planton Needs in Google Cloud

The queue's Google Cloud connection holds **Cloud Tasks Operations**. You grant it when you connect your project, or later with **Update the Grant** on the connection, which also turns on the Cloud Tasks, Cloud Monitoring and Cloud Logging APIs in the connection's project.

| What Planton does | Google permissions |
|---|---|
| Read a queue, its settings and Cloud Tasks' estimates | `cloudtasks.queues.get` |
| List a queue's tasks and read one, without its data | `cloudtasks.tasks.list`, `cloudtasks.tasks.get` |
| Read a task's body, header values and query values | `cloudtasks.tasks.fullView` |
| Read the queue's metrics | `monitoring.timeSeries.list` |
| Read the queue's log and its handler's request log | `logging.logEntries.list` |
| Run a task now | `cloudtasks.tasks.run` |
| Delete a task | `cloudtasks.tasks.delete` |
| Purge a queue | `cloudtasks.queues.purge` |

A grant made before the acts may lack the last three; a refused act names the permission Google wanted, and Update the Grant adds it. Google grants these permissions for the whole project. Planton reads and acts only on the queues it deployed, by the name its record of the component holds, reads the queue before it touches a task so a queue deleted outside Planton is never mistaken for a task that finished, and acts only when someone with the right role asks. It never pauses or resumes a queue: that goes through the component.
