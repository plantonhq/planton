---
title: "Cloud Run Operations"
description: "Work with the Cloud Run services, jobs and worker pools Planton deployed: whether they serve, their logs, traffic and instances, running a job, who may do what, and a record of every act"
icon: gcp
order: 21
tags:
  - Cloud Ops
  - Cloud Run
  - Logs
  - Traffic
  - Jobs
  - Access Log
---

# Cloud Run Operations

Your team works with the Cloud Run services, jobs and worker pools Planton deployed from Planton, instead of Google Cloud's console. Nobody needs a Google login. Each person and each coding agent sees and does only what their role allows in their environments, and every act is written down before Google is asked. The console and the `planton gcp cloudrun` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> G[Cloud Run, Cloud Logging and Cloud Monitoring]
```

## Open a Service, Job or Worker Pool

Cloud Run opens from where you already are. On a service's page, each environment's tile has **Open in Cloud Run**; so does each resource of a run, and the **More** menu of the infra component that deploys it. A door you may not open stays in place, locked, with the role it takes.

Planton reads through your organization's Google Cloud connection, which needs the **Cloud Run Operations** use. A connection made before it existed reads "Update the Grant" until its grant is applied again.

<!-- SCREENSHOT: A Cloud Run service's page
  Page: /{org}/gcp/cloud-run/service/{env}/{slug}
  Action: Open a service with one revision serving and a newer one that failed
  Focus: The URL, the revisions with their traffic, the failed revision's callout
  Alt: A Cloud Run service in Planton: its URL, its revisions with the share of traffic each takes, and why the newest revision didn't start, in Cloud Run's own words
-->

## Is It Serving?

A service's page answers it at any time, not only after a deploy: its URL, where traffic goes, each revision's readiness in Cloud Run's own words, and the Planton change behind each revision (the run, the commit, the settings save). A revision that didn't come up says why, as Cloud Run says it, with **Read the Logs** one click away. A revision held at 0% because traffic is pinned says so. **Metrics** shows Google's own charts: requests, latency, errors and instances.

```bash
planton gcp cloudrun services describe -r GcpCloudRun/booking-api --env staging
planton gcp cloudrun services metrics -r GcpCloudRun/booking-api --env staging --range 6h
```

## Logs

**Logs** reads Cloud Logging live, for the service, one revision or one instance, with search, severity and time, and Logs Explorer one click away. Cloud Run starting an instance shows as a divider among the lines. A view that loses its link picks up where it left off, without losing or repeating a line.

```bash
# The newest errors, the last hour
planton gcp cloudrun services logs -r GcpCloudRun/booking-api --env staging --severity error --since 1h

# One revision, following new lines
planton gcp cloudrun services logs -r GcpCloudRun/booking-api --env staging --revision booking-api-00007-xk2 -f
```

## Move Traffic

A Cloud Run user rolls back by sending traffic to a healthy revision, in seconds. In Planton that is **Send All Traffic to This Revision** on a revision, or **Manage Traffic** for a split with tags. Both change what the service's environment holds: the move applies in about a minute with no build and no new revision, and every later deploy keeps it. In a protected environment the move is a request, with your reason, that waits for an approver.

```bash
planton gcp cloudrun services update-traffic -r GcpCloudRun/booking-api --env staging --to-revisions booking-api-00006-p2m=100
planton gcp cloudrun services update-traffic -r GcpCloudRun/booking-api --env staging --to-latest
```

## Did the Job Run on Time?

A job's page opens with its health. When a Cloud Scheduler job Planton deployed runs the job, Planton takes the schedule from its own record (the cron, the time zone, whether it's paused) and judges the newest executions against it. No heartbeat is needed. The line says one of these:

- **Ran as Scheduled:** the last run the schedule called for began, and the newest run succeeded.
- **Didn't Start:** a run was due and none began by the end of its window. The window is the due time, plus the scheduler's attempt deadline, plus a quarter of an hour.
- **Failed:** the newest run failed, with a task failing every attempt it was given.
- **Far Too Short:** the newest run succeeded in under a quarter of the usual time (the median of its recent successful runs, not counting runs with overrides; it needs at least 3 earlier ones). That often means it found nothing to do.
- **Running**, or **Hasn't Run Yet**.

A cancelled run is skipped: the line reads the newest run that finished or is running. With no Planton schedule running the job, the line can say **Ran**, **Failed**, **Far Too Short**, **Running** or **Hasn't Run Yet**, and that a missed run can't be told. A paused schedule, or one whose times Planton can't read, gives the same line.

Some cases it can't read, or reads differently:
- **Linking by address:** Planton links a scheduler to its job by the job's run address, written out. A target given as a reference rather than an address isn't linked, and neither is an address that names the project by number rather than id.
- **Unix cron for the due time:** a schedule in App Engine's "every 5 minutes" syntax is linked, but its due time can't be read, so the job gets the unscheduled line.
- **Runs started elsewhere:** a run started through Planton is told apart, but one started from `gcloud` inside the due window counts as the scheduled run.

`planton gcp cloudrun jobs describe` prints the same line.

## Run a Job Again

A job's page lists its executions: who started each (or "outside Planton", for Cloud Scheduler and Google's console), how many tasks succeeded, and how long it ran. An execution's page shows each task's attempts and exit code, numbered from 0 as Cloud Run numbers them, and opens a task's logs narrowed to its attempt. **Execute** runs the job as declared, or with a task count and a task timeout for this one execution. In a protected environment it asks why.

```bash
planton gcp cloudrun jobs describe nightly-export --env staging
planton gcp cloudrun jobs logs nightly-export --env staging --execution nightly-export-8zcbd --task 2 --attempt 1
planton gcp cloudrun jobs execute nightly-export --env staging --tasks 1 --wait
```

Overriding a task's environment or arguments isn't offered: it could bind a secret and print it to the logs. Cancelling an execution isn't offered either.

## A Worker Pool's Instances

A worker pool's page shows its instances, its instance split across revisions, its logs and its charts. **Change Instances** and **Manage Instance Splits** change what its environment holds, as a traffic move does.

```bash
planton gcp cloudrun worker-pools update notifications --env staging --scaling 2
```

## Who May Do What

| Act | Who |
|---|---|
| Look | GCP Cloud Run Observer, GCP Cloud Run Operator, Developer; Infrastructure Admins, Auditors and Release Approvers |
| Read logs | GCP Cloud Run Observer, GCP Cloud Run Operator, Developer |
| Execute a job | GCP Cloud Run Operator and Developer, in an environment nothing protects; in a protected one, only when the role is granted on that environment itself |

Grant a role by environment from the environment's **Access** tab, or from the command line:

```bash
planton grant gcp-cloud-run-observer --to sarah@acme.com --env production
```

**Access** in a Cloud Run page's header shows who can look, read logs and execute there, and where production holds back a role granted across the organization.

A key made for a coding agent looks and reads logs wherever its holder may, and executes a job only where nothing is protected. It may ask for a traffic or instance change, which waits at a protected environment's gate like anyone's, and it never approves one.

## Who Did What: the Access Log

Every look, log read and execution you or a coding agent make through Planton is written down before Google is asked. If Planton can't write it down, it doesn't do it. Refusals are written down too. Open **Access Log** in a Cloud Run page's header for that resource's lines, or **Infrastructure → Access Log** for every runtime's. A finished execution is also a card in your organization's activity.

```bash
planton gcp cloudrun access-log -r GcpCloudRunJob/nightly-export --env production --act change
```

## When Google Refuses

A refusal from Google names the permission the connection's grant lacks. Applying the connection's grant again fixes it; no Planton role does. A Google Cloud API turned off in the connection's own project is named as itself, and applying the grant again turns it on.
