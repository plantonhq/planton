---
title: Working in Cloud Run Through Planton
description: A Cloud Run service, job or worker pool Planton deployed (a GcpCloudRun, GcpCloudRunJob or GcpCloudRunWorkerPool), read and run without a Google login. Covers a service's revisions, traffic, metrics and logs; a job's executions, each task's attempts and exit code, its logs by execution, task and attempt, and executing it; a worker pool's instances and instance split; moving traffic and instances through the service; the Access Log; the MCP tools; and who may do what. Read when someone asks whether a Cloud Run service serves, why a job's task failed, to run a job again, how many instances a worker pool runs, to move traffic or instances, or who did what to it.
---

# Working in Cloud Run Through Planton

A person asks whether a Cloud Run service is serving, why last night's job failed, to run it again, how many instances a worker pool runs, or to send traffic back to a healthy revision. Planton answers all of it without a Google login: through `planton gcp cloudrun` on the CLI arm, through the platform's Cloud Run tools on the platform-tools arm. Each read and act is judged in the environment of the component that deploys the resource, and written to the organization's Access Log before Google is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every act here obeys.

## Name the resource once

Every `planton gcp cloudrun` command names its service, job or worker pool by the infra component that deploys it: its slug as the argument (`planton gcp cloudrun jobs describe nightly-export --env staging`), or `-r <Kind>/<slug> --env <env>` (`-r GcpCloudRunJob/nightly-export`), or the whole `-r <org>/<env>/<Kind>/<slug>`. In a script, write the whole form. A component of another kind than the command's is refused in words.

## A service: is it serving?

```bash
planton gcp cloudrun services describe -r GcpCloudRun/booking-api --env staging
planton gcp cloudrun revisions list -r GcpCloudRun/booking-api --env staging
planton gcp cloudrun services metrics -r GcpCloudRun/booking-api --env staging --range 6h
planton gcp cloudrun services logs -r GcpCloudRun/booking-api --env staging --severity error --since 1h
```

`planton gcp cloudrun services describe -r GcpCloudRun/<slug> --env <env>` answers whether it serves, where traffic goes, why the newest revision didn't come up in Cloud Run's own words, and the Planton change behind each revision. A revision reading Retired serves nothing since another took its traffic. `planton gcp cloudrun services logs` (or the bounded tool `read_gcp_cloud_run_logs`) takes `--revision`, `--instance-id`, `--severity`, `--since`, `--grep` and `-f`. Every line is masked on Planton's runner before it reaches anyone, the search included: by the names of the variables the service, job or worker pool takes from Secret Manager, and by secrets' shapes (a `pak_` key, a private key, a bearer token, a password in a URL, a `…_PASSWORD=` assignment). Each masked value reads `[redacted]`. A secret with an innocent name and no known shape, printed alone, can't be recognised; relay lines as they come and never guess what was masked.

## A job: which task failed, and running it again

```bash
planton gcp cloudrun jobs describe nightly-export --env staging
planton gcp cloudrun jobs executions list --job nightly-export --env staging
planton gcp cloudrun jobs executions describe nightly-export-8zcbd --job nightly-export --env staging
planton gcp cloudrun jobs logs nightly-export --env staging --execution nightly-export-8zcbd --task 2 --attempt 1
planton gcp cloudrun jobs execute nightly-export --env staging --tasks 1 --task-timeout 2m --wait
```

- `describe` is what each execution runs (tasks, parallelism, retries, the task timeout) and its newest executions by Cloud Run's names, each with who started it through Planton ("Started outside Planton" for Cloud Scheduler, Google's console or gcloud).
- **`describe` opens with the job's health, judged against its schedule.** When a Cloud Scheduler job Planton deployed runs the job, Planton reads the schedule from Planton's record of it: its cron, its time zone and whether it's paused. It then judges the newest executions against it. There's no heartbeat to wire. The states:
  - **Ran as Scheduled:** the last run the schedule called for began, and the newest run succeeded.
  - **Didn't Start:** a run was due and none began by the end of its window. The window is the due time plus Cloud Scheduler's attempt deadline and a quarter of an hour.
  - **Failed:** the newest run failed, with a task failing every attempt it was given.
  - **Far Too Short:** the newest run succeeded in under a quarter of the median of its recent successful runs. That often means it found nothing to do. It needs at least 3 earlier successful runs, and runs with overrides aren't counted.
  - **Running**, or **Hasn't Run Yet**.
  - A cancelled run is skipped: the judgment reads the newest run that finished or is running.
- **With no Planton schedule**, the verdict can be Ran, Failed, Far Too Short, Running or Hasn't Run Yet, and it says a missed run can't be told. A paused schedule, or one whose times Planton can't read, gives the same unscheduled line.
- **How Planton finds the job's schedule.** The scheduler is linked to the job by its target address, written out in either of Cloud Run's run-address forms. Two cases stay unlinked or unread:
  - A target given as a reference rather than a written-out address isn't linked, and neither is an address that names the project by number rather than id.
  - A schedule in App Engine's "every 5 minutes" syntax is linked, but its due time can't be read, so the job gets the unscheduled line.
- **Who started a run.** A run started through Planton is told apart, but one started from gcloud inside the due window counts as the scheduled run.
- **The verdict is the same for everyone**, whoever asks. It names the due time, never the scheduler's component.
- An execution's tasks are numbered from 0, as Cloud Run, its logs and its console number them. A task that recovered on a retry reads Succeeded with its retries counted; its failed attempt is in its logs, by attempt number (0 is the first try).
- `execute` runs the job as declared, or with `--tasks` and `--task-timeout` for this one execution. It asks first (`--yes` answers ahead); a protected environment asks why (`--reason`). Overriding a task's environment or arguments is not offered: it could bind a secret and print it to the logs. Without `--wait` it answers once Google started the execution; with it, it follows the execution and exits 0 if it succeeded, 1 if it failed or was cancelled. Cloud Run spends about a minute preparing an execution before any task runs. Cancelling an execution is not offered.

## A worker pool: its instances

```bash
planton gcp cloudrun worker-pools describe notifications-staging --env staging
planton gcp cloudrun worker-pools update notifications-staging --env staging --scaling 2
planton gcp cloudrun worker-pools update-instance-split notifications-staging --env staging --to-revisions notifications-staging-00004-xyz=100
planton gcp cloudrun worker-pools logs notifications-staging --env staging
```

A worker pool has no URL and takes no requests: it runs a manual count of instances, and at 0 Google calls it disabled. `update` and `update-instance-split` change what the pool's environment holds, exactly as `services update-traffic` moves a service's traffic (below).

## Moving traffic and instances goes through the service

A service's traffic and a worker pool's instance count and instance split are settings its environment holds: `planton gcp cloudrun services update-traffic`, `worker-pools update` and `worker-pools update-instance-split` start the service's Apply Settings, which applies them in about a minute with no build and no new revision, waits at a protected environment's gate for its approver, and keeps the change across every later build, promotion and rollback. `references/service.delivery-verbs.md` has Apply Settings in full. A resource no Planton service deploys changes through its component instead.

## Tools on the platform-tools arm

`get_gcp_cloud_run_service`, `list_gcp_cloud_run_revisions`, `get_gcp_cloud_run_metrics`, `read_gcp_cloud_run_logs` (bounded), `update_gcp_cloud_run_traffic`; `get_gcp_cloud_run_job`, `get_gcp_cloud_run_job_execution`, `read_gcp_cloud_run_job_logs`, `execute_gcp_cloud_run_job`; `get_gcp_cloud_run_worker_pool`, `update_gcp_cloud_run_worker_pool`; `list_gcp_cloud_run_access_entries`.

## Who did what: the Access Log

Each look and each read of logs is a line in the organization's Access Log, and so is each execution: `planton gcp cloudrun access-log` (`-r <Kind>/<slug> --env <env>` for one resource, `--act look|logs|change`, `--person`, `--since`, `--until`) or `list_gcp_cloud_run_access_entries`. Organization Owners, Infrastructure Admins and Auditors read every line, anyone else only their own. An execution started through Planton is also a card in Organization Activity.

## Who may do what

- **Look and read logs:** GCP Cloud Run Observer, GCP Cloud Run Operator and a Developer seat on the environment; Infrastructure Admins, Auditors and Release Approvers look.
- **Execute a job:** GCP Cloud Run Operator and a Developer seat, in an environment nothing protects; on a protected one only when the role is granted on that environment itself (an organization-wide grant stops at its edge), with a reason.
- **A coding agent** looks and reads logs wherever its person may, and executes a job only where nothing is protected. It asks for traffic or instance changes like any run, and never approves one. A refusal says so; do not look for another way in.
- **Granting a role.** Granting is the person's: it takes the right to manage access (an Access Admin or an Organization Owner). Give them the command, which shows the role's rules and asks before it saves:

  ```bash
  planton grant gcp-cloud-run-observer --to priya@acme.com --env staging
  planton grant gcp-cloud-run-operator --to team/data --env production
  ```

  `--to` takes an email, `team/<slug>` or a principal id. Without `--env` the grant covers the whole organization, which a protected environment stops for executing jobs. `planton can-i update cloud_run_resource --env production` says whether the person may execute jobs there; `planton role get gcp-cloud-run-operator` shows a role's rules. In the console, a person grants these roles from Grant Access on the environment's Access tab or on a member's page.
- "Google refused … logging.logEntries.list" means the connection's grant lacks Cloud Run Operations, and "Google refused … run.jobs.run" (or any other Cloud Run permission) that it lacks its newest permissions: apply its grant again; no Planton role fixes it. "Google Cloud's Cloud Monitoring API … is turned off in project …" names an API off in the connection's own project: applying the grant again turns it on.
