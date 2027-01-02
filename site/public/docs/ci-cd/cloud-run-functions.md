---
title: "Cloud Run Functions"
description: "Ship a Google Cloud function from Git as a Cloud Run function: built once with Google's buildpacks, patched by Google without a redeploy, called over HTTP, by a Pub/Sub topic or on a schedule, with the approvals and record every service gets."
icon: cloud
order: 43
tags:
  - Cloud Run functions
  - Google Cloud
  - Service Hub
---

# Cloud Run Functions

Service Hub ships a Google Cloud function from your repository the way `gcloud run deploy --function` does: a Functions Framework project becomes a Cloud Run function, the Cloud Run service Google makes every function into. Planton adds what a deploy from a laptop doesn't give you. Each push builds the function once, staging and production run the same bytes, production waits for its approver in the same run, and every deploy has its record and its rollback.

```mermaid
flowchart LR
    Push["git push"] --> Build["Google's buildpacks build<br/>the entry point once"]
    Build --> Image["Image pushed to<br/>your registry"]
    Image --> Staging["staging deploys<br/>on Google's base"]
    Staging --> Gate{"production<br/>approver"}
    Gate -->|Approve| Production["production deploys<br/>the same image"]
```

## What Planton reads from your repository

Registering from the console reads the project the way Google's tooling does. A language manifest at the project root that depends on Google's Functions Framework makes the project a function:

| Language | The manifest | The entry point Planton finds |
|----------|--------------|-------------------------------|
| Node.js | `package.json` depends on `@google-cloud/functions-framework` | the start script's `--target`, or the one `functions.http(...)` / `functions.cloudEvent(...)` registration in the file `main` names |
| Python | `requirements.txt` or `pyproject.toml` depends on `functions-framework` | the one function decorated with `@functions_framework.http` or `@functions_framework.cloud_event` in `main.py` |
| Go | `go.mod` requires `github.com/GoogleCloudPlatform/functions-framework-go` | the one `functions.HTTP(...)` / `functions.CloudEvent(...)` registration in the package at the root |
| Java, .NET, Ruby, PHP | the framework in `pom.xml` / `build.gradle`, the project file, `Gemfile` or `composer.json` | you name it: these frameworks name a class or a handler file |

The runtime follows the version your repository states (`engines.node`, `.python-version`, the `go` directive), else the newest runtime Google offers for the language. When the source registers two functions, Planton asks which one this service is.

## What the service records

```yaml
apiVersion: service-hub.planton.ai/v1alpha1
kind: Service
metadata:
  name: reminders
spec:
  gitRepo:
    gitConnection: github-acme
    ownerName: acme
    name: reminders
  build:
    buildpacks:
      function:
        target: sendReminder
        runtime: nodejs24
    registry: artifact-registry-acme
    imageRepositoryPath: acme/reminders
```

- `build.buildpacks.function.target` is the entry point: the function the framework calls on each request or event.
- `build.buildpacks.function.runtime` is Google's runtime id (`nodejs24`, `python312`, `go125`). The console lists the runtimes Google offers.
- The image carries your function and its dependencies, and no language runtime. Cloud Run lays Google's base image for the runtime under it at deploy, so Google patches the operating system and the runtime without a redeploy.

A function runs on Cloud Run only, in one region per environment. Planton refuses any other runtime for it, by name, when you save.

## What calls the function

The console's **Trigger** step asks what calls the function, and writes everything that needs in each environment.

| You choose | What Planton writes beside the function | Who may call it |
|------------|------------------------------------------|-----------------|
| HTTP requests | nothing more | you choose on Placement: anyone, or callers you grant the invoker role |
| A Pub/Sub topic | a push subscription on your topic, pointed at the function's URL with the topic in its path (so `event.source` names the topic), and a Google account it signs each push as | only that account |
| A schedule | a Cloud Scheduler job in the function's region that calls its URL on your cron, signing as its own Google account | only that account |

For a Pub/Sub topic or a schedule, the function grants `roles/run.invoker` to that one account and admits no one else. The topic stays yours: Planton creates the subscription and removes it with the service, and never touches the topic or what publishes to it. A push the function declines (it is busy at its instance ceiling, or it fails) is retried with backoff, so a message isn't lost to a spike.

Other Eventarc sources, a Cloud Storage upload among them, are written into the environment's manifests beside the function, or added on the service page with **Add Resource**: a `GcpEventarcTrigger` with `destination.cloudRunService` naming the function, and its service account holding `roles/eventarc.eventReceiver` on the project. The connection's access list must include **Eventarc Event Receiver**. A project's first Eventarc trigger deploys on its first run: the trigger waits for Google to make its Eventarc service agent. Whatever you add beside the function stays its own resource, and the service page keeps editing the function's topic or schedule as before.

## How much a function can cost

Planton states what a Cloud Run service costs now, and the most it can cost a month: every instance up to its maximum, busy the whole month. An environment's monthly limit holds a deploy whose maximum would pass the limit, for a person to decide. A function is a Cloud Run service, so the same rule holds.

Google's own default maximum is 100 instances. The console starts a function at 10, enough for a webhook or a reminders function, and Settings shows it as **Default 10**. Raise it in one field when the function needs more.

## What the checks say

- **The approval.** A production approver reads what the function is and what calls it, in the console, the mobile app, Slack and the CLI alike: "Function sendReminder on Node.js 24 · called by Pub/Sub topic reminders".
- **The rollout.** The workload check watches the new revision come up Ready and serving: "function sendReminder is online". A function that only its trigger may call answers Planton's unsigned request with HTTP 403, as it should, and the endpoint check says so and leaves the verdict to the workload check.
- **The run.** The run page names the function and its runtime, with the image and Google's base on hover.

## Related

- [Deployment Targets](/docs/ci-cd/deployment-targets)
- [Build Methods](/docs/ci-cd/build-methods)
- [Deployment Stage](/docs/ci-cd/deployment-stage)
