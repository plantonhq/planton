---
title: Shipping a Google Cloud Function as a Cloud Run Function
description: A Google Cloud function (a Functions Framework project in Node, Python, Go, Java, Ruby, PHP or .NET) as a Service Hub service, built once with Google Cloud's own buildpacks and deployed to every environment as a Cloud Run function that Google patches without a redeploy. Covers what detection proposes, build.buildpacks.function, the GcpCloudRun manifest and what the deploy fills in, the runtimes and their stacks, the triggers (Pub/Sub push, Eventarc, Cloud Scheduler) with the grants each identity needs and the manifests the console writes for them, the instance ceiling and the monthly limit, the rollout check of a private function, and every refusal with its fix. Read when someone wants to ship a Cloud Run function or a Cloud Functions function through Planton, asks why a function image is refused, or asks how Google keeps a Planton-built function patched.
---

# Shipping a Google Cloud Function as a Cloud Run Function

On Google Cloud a function is a Cloud Run service built from source with an entry point: `gcloud run deploy reminders --source . --function sendReminder --base-image nodejs24`. Planton ships the same function from Git, with approvals and a record, and it builds it once: the image staging ran is the image production runs.

## What the person gets

- **One build per push.** Google Cloud's own buildpacks build the function with Google's builder for the runtime. The image holds the function and its dependencies, and nothing under them: no operating system and no language runtime.
- **Google's base under it, patched by Google.** Each environment's Cloud Run service runs the image on Google's base image for the runtime, and Google patches that base, the operating system and the runtime both, without a redeploy.
- **A function in Google's eyes.** The service carries the function's entry point, so Google's own tools treat it as a function.
- **Everything every Cloud Run service has.** Revisions, traffic, the rollout check, approvals on protected environments, rollback and redeploy all work as for any Cloud Run service.

## What detection proposes

`detect_service_from_repo` reads the project root. A language manifest that depends on Google's Functions Framework makes the proposal a function: `facts.function` names the manifest, the dependency and, where the source registers exactly one, the entry point and the file that registers it. The proposed service then builds with `build.buildpacks.function`, with the runtime the repository states (`engines.node`, `.python-version`, the `go` directive) or the newest Google offers for the language.

- Node, Python and Go: the entry point comes from the start script's `--target`, or the one `functions.http` / `functions.cloudEvent`, `@functions_framework.http` / `cloud_event`, or `functions.HTTP` / `functions.CloudEvent` registration.
- Java, .NET, Ruby and PHP: the framework is recognized and `target` is empty. Ask the person for the class or handler the framework calls.
- Two registrations leave `target` empty too: ask which one the service is.
- A Dockerfile at the project root wins: the proposal builds the Dockerfile, and `facts.function` still says the framework is there.

The runtimes Google offers, with their names, are on the `GcpCloudRun` row of `list_service_deployment_targets` (`function_runtimes`).

## The record

```yaml
spec:
  build:
    registry: artifact-registry-acme        # where the image is pushed
    imageRepositoryPath: functions/reminders
    buildpacks:
      function:
        target: sendReminder                # the entry point, as the source names it
        runtime: nodejs24                   # Google's runtime id
```

- `target` is the name the code registers with the Functions Framework, such as `functions.cloudEvent('sendReminder', …)` in Node or `@functions_framework.cloud_event def send_reminder` in Python.
- `runtime` is Google's runtime id, the same word `--base-image` takes.
- The runtime has to be one Google publishes for Cloud Run functions, on the google-24 stack (`nodejs24`, `nodejs26`, `python314`, `python315`, `go126`, `go127`, `java25`, `ruby40`, `dotnet10`) or the google-22 stack (`nodejs22`, `python310` to `python313`, `go124`, `go125`, `java17`, `java21`, `ruby33`, `ruby34`, `php82` to `php84`, `dotnet8`). A runtime Google does not offer, or has decommissioned, is refused at save, naming the ones it does. Prefer a runtime well inside Google's support window: Google stops patching a runtime after its decommission date.

The build runs on the `google-function` track (`references/service.managed-pipelines.md`).

- `imageRepositoryPath` is the path inside the registry the connection already names: for an Artifact Registry connection, a path within its repository (the image lands at `<region>-docker.pkg.dev/<project>/<repository>/<imageRepositoryPath>`), never the host or the repository again.
- A function in one folder of a monorepo sets `spec.gitRepo.projectRoot` to that folder: the build, the push triggers and detection all read from it.

## Registering it from the CLI

Detection and registration in one step are the console's Register Service and the MCP tools (`detect_service_from_repo`, `apply_service`). From a terminal, write the service's manifest (the record above, with `gitRepo` and each environment's resources below) and apply it: `planton validate -f service.yaml`, then `planton apply -f service.yaml`. The service exists at once; the next push to its default branch builds and deploys it, and `planton service follow <service> 1` follows that first run. Declare only the environments the person asked for: a push walks every environment its Promotion Path reaches, up to the first that waits for an approval.

## Each environment's manifest

```yaml
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpCloudRun
metadata:
  name: reminders
spec:
  region: europe-west1
  allowUnauthenticated: false
  containers:
    - image: ""                  # left blank: the deploy fills the built image
  iamMembers:
    - role: roles/run.invoker    # the push subscription's identity may call it
      member:
        valueFrom:
          kind: GcpServiceAccount
          name: reminders-push
          fieldPath: status.outputs.member
```

For a function build, the deploy fills three things into the container whose image it fills, and only where the manifest left them blank:
- the image, pinned to the digest the build pushed;
- `baseImageUri`, in Google's short form (`google-24/nodejs24`), which Google resolves to the service's own region;
- `buildConfig.functionTarget`.

Leave all three to the deploy. A manifest that writes `buildConfig.functionTarget` with no `sourceLocation` must also write `baseImageUri` on a container, or the kind refuses it: such an image never starts without its base.

## Triggers

Each trigger sits beside the function in the same environment's manifests and deploys with it. Each one calls as a service account, and that account holds `roles/run.invoker` on the function through the function's own `iamMembers`. A grant on the one service is part of deploying it, so it needs nothing from the connection's Access Granting.

| Trigger | The kind | What its identity needs |
|---|---|---|
| A Pub/Sub message | `GcpPubSubSubscription` with `pushConfig.pushEndpoint` referencing the `GcpCloudRun`'s `status.outputs.url`, `pushConfig.includeTopicInPath: true` (the topic reaches the function's `event.source`), and `pushConfig.oidcToken.serviceAccountEmail` | `roles/run.invoker` on the function. `audience` is left empty, so it defaults to the bare endpoint. |
| An Eventarc event (Cloud Storage, audit logs, partner events) | `GcpEventarcTrigger` with `destination.cloudRunService` and `serviceAccount` | `roles/run.invoker` on the function, and `roles/eventarc.eventReceiver` on the project: a `GcpServiceAccount`'s `projectIamRoles`, which the connection's Access Granting must list ("Eventarc Event Receiver"). The kind makes Google's Eventarc service agent and waits for it, so a project's first trigger deploys on its first apply. |
| A schedule | `GcpCloudSchedulerJob` with `httpTarget.uri` referencing the `GcpCloudRun`'s `status.outputs.url`, and `httpTarget.oidcToken.serviceAccountEmail` | `roles/run.invoker` on the function |

The deploying identity needs `iam.serviceAccounts.actAs` on each trigger's service account (each trigger kind's `iac/permissions.yaml`).

For a function that only receives events, keep `allowUnauthenticated: false` and `invokerIamDisabled: false`. Its URL then answers only callers the function's `iamMembers` allow.

### What the console writes for a trigger

The console's Trigger step writes HTTP (nothing more), a Pub/Sub topic or a schedule, in each environment, in this shape. Write the same when composing by hand:

```yaml
- kind: GcpCloudRun
  metadata: { name: reminders-prod, env: prod }
  spec:
    allowUnauthenticated: false
    invokerIamDisabled: false
    iamMembers:
      - role: roles/run.invoker
        member: { valueFrom: { kind: GcpServiceAccount, name: reminders-trigger-prod, fieldPath: status.outputs.member } }
    scaling: { maxInstanceCount: 10 }
    # region, containers, serviceAccount (reminders-runtime-prod), traffic as for any Cloud Run service
- kind: GcpServiceAccount
  metadata: { name: reminders-trigger-prod, env: prod }
  spec: { serviceAccountId: reminders-prod-trigger, projectId: { value: acme-prod } }
- kind: GcpPubSubSubscription
  metadata: { name: reminders-push-prod, env: prod }
  spec:
    subscriptionName: reminders-prod
    topic: { value: reminders }
    pushConfig:
      pushEndpoint: { valueFrom: { kind: GcpCloudRun, name: reminders-prod, fieldPath: status.outputs.url } }
      includeTopicInPath: true   # pushes to <url>/projects/<project>/topics/<topic>, where the Functions Framework reads the topic
      oidcToken:
        serviceAccountEmail: { valueFrom: { kind: GcpServiceAccount, name: reminders-trigger-prod, fieldPath: status.outputs.email } }
```

A schedule replaces the subscription with a `GcpCloudSchedulerJob` (`jobName`, `location` the function's region, `schedule` in cron form, `timeZone`, and `httpTarget` with the same `uri` and `oidcToken`). The service page edits this set as one: the topic or the schedule per environment, and access stays "only its trigger". A resource added beside the set (another service account, an Eventarc trigger, a database) is its own resource: the set's editor never touches it, and the function's facts name an Eventarc trigger that delivers to it as a second caller.

## The first deliveries after a deploy

- **Google takes about half a minute to apply a new invoker grant.** Right after the first deploy, the trigger's first calls are refused, and the function's log shows "The request was not authenticated … lacks run.routes.invoke" warnings while Pub/Sub retries. Pub/Sub keeps retrying, and the message is delivered once the grant applies (a 204 on the function's request line). Nothing is broken: wait a minute before reading those warnings as a failure.
- **The rollout's own check adds two of the same warnings**: its probe is unsigned, and a private function refuses it, as it should (see below).
- **Cloud Monitoring trails the logs by a few minutes.** A subscription's delivery counts can read zero, or "Can't Judge", just after a delivery the function's log already shows.
- **The topic reaches the function through the push path.** The Functions Framework turns the push envelope into the CloudEvent a `cloudEvent` handler reads, and takes the topic for `event.source` from the URL path. With `includeTopicInPath: true` (the console writes it, and a re-save of an older trigger on the service page adds it) the source names the topic. A subscription without it still delivers every message, but the framework logs "Failed to extract the topic name from the URL path" and `event.source` names Pub/Sub alone.

## The instance ceiling and the monthly limit

Planton states what a request-billed Cloud Run service costs now and the most it can cost a month: every instance up to its maximum, busy all month. An unset maximum counts as Google's default of 100. An environment's monthly limit holds a deploy whose maximum would pass it, for a person. The console writes `scaling.maxInstanceCount: 10` for a function left at no cap; keep a deliberate ceiling when composing, or a function that costs nothing today is held in most limited environments.

## The rollout check of a private function

A function only its trigger may call answers the rollout's unsigned probe with HTTP 403, as it should. The endpoint check reads it as expected ("admits only callers granted the invoker role; the workload check decides"), stays unverifiable, and the workload check ("function sendReminder is online", with the Ready revision) decides the verdict. The approval says what the function is and what calls it: "Function sendReminder on Node.js 24 · called by Pub/Sub topic reminders".

## Refusals, and the way out of each

| Refused | When | The way out |
|---|---|---|
| A runtime Google doesn't offer | Saving the service | Pick one the sentence names |
| A function build whose environment deploys anything but `GcpCloudRun` as its workload (a Kubernetes deployment, an ECS task definition) | Saving the service's own entries, or deploying a tree the repository renders | A function image runs only on Cloud Run: deploy the environment to a `GcpCloudRun`, or build the service with Paketo's buildpacks (no `function`) for other targets |
| A `GcpCloudRun` in the `global` region (multi-region) | The same | Deploy the function to one region per environment |
| An image handed to `planton service deploy` for a service that builds a function | The deploy | Push to build, or redeploy a build (`planton service redeploy <service> --env <env>`): an image built elsewhere carries no base image |
| `buildConfig.functionTarget` with no `sourceLocation` and no `baseImageUri` | Any apply of the kind | Set `baseImageUri` on the function's container, or leave all three to Service Hub's deploy |

## How Google keeps it patched

- **The build.** The build uses Google's universal builder for the runtime's stack, on that stack's `scratch` run image. The builder keeps its own copy of the runtime out of the image, so the runtime that serves is the base's.
- **The deploy.** Cloud Run lays Google's base image under the image at deploy, and `baseImageUri` enrolls the service in Google's automatic base image updates. A security release of the operating system or of Node, Python or Java then reaches the running function without a push.
- **Only on Cloud Run.** The image can't start anywhere else, which is why every other destination is refused.
- **Locked-down build clusters.** A build cluster that reaches the internet through an allowlist needs `*-docker.pkg.dev/serverless-runtimes` on it, where the build pulls its run image.

## Not covered

- Functions on the legacy Cloud Functions API (`GcpCloudFunction`) through Service Hub.
- First-generation functions.
- Multi-region services.
- A Cloud Storage trigger written by the console. An Eventarc manifest covers it, and Google also needs its Cloud Storage service agent to hold `roles/pubsub.publisher` in the project, which no catalog kind grants.
- A Pub/Sub push identity in a project whose Pub/Sub service agent predates April 2021. Google asks for `roles/iam.serviceAccountTokenCreator` for the agent there, which nothing here sets.
