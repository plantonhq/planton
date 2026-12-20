---
title: "Deployment"
description: "Enroll runners with a runner token, and run Planton Runner in your cloud on Kubernetes, AWS ECS, GCP Cloud Run, or Azure Container Apps"
icon: server
order: 30
tags:
  - Runner
  - Deployment
  - Kubernetes
  - AWS
  - GCP
  - Azure
---

# Deployment

Getting a runner operational involves two phases: creating a runner token once, and starting runners with it — each runner enrolls itself on arrival. This page walks through the model and the target-specific deployment mechanics.

## Enrollment: the Runner Token

A runner token is a named, revocable secret that authorizes runners to join your organization. You create it once (in the console: Organization Settings → Runner Tokens, or `planton runner token create`); every runner started with it registers ITSELF with Planton on arrival and receives its own identity — a dedicated [service account](/docs/security/authentication-and-authorization#service-accounts), an API key, and mTLS certificates for the secure tunnel connection, delivered together in the runner's identity document.

Three properties define the model:

- **The token is never a runner's identity.** It cannot authenticate a single API call; its only power is admitting runners through the enrollment door. One token starting ten runners yields ten distinct identities, each revocable on its own.
- **Every arrival is attributed.** Each runner permanently records which token admitted it — who created that token and when is visible history, never an application-log archaeology exercise.
- **Re-admission is guarded by lineage.** A runner that loses its stored identity (a container that lost its disk) can re-enroll under its original name — but only through the same token that admitted it originally. A different token gets a closed door, so a leaked token can never hijack another token's runner.

The runner needs exactly two inputs at start: the token and the control-plane address. Everything else — organization, identity, endpoints, work-queue coordinates — arrives in the enrollment response, derived server-side from the token's record.

### Credential Security

The identity document contains sensitive material: the runner's private key and an API key. Both are minted server-side at enrollment and delivered only to the runner — they never pass through a person's browser, clipboard, or download folder. Planton does not store the private key or the raw API key after minting.

There is no separate credential-rotation ceremony: **re-enrolling IS rotating**. When a runner re-enrolls, it receives a fresh identity and every prior API key for that runner is revoked in the same act — a runner can never accumulate multiple live keys. If both a runner's identity and its admitting token are compromised, revoke the token, reset the runner's enrollment from its detail page (an audited action that clears its lineage), and let it re-enroll with a new token.

A runner deployed into your cloud stores only the runner TOKEN in the target's secret store — the identity document is born where the runner runs (minted at enrollment, persisted on the runner's own writable storage) and never moves between machines:

| Deployment Target | Where the token lives |
|-------------------|-------------------|
| Kubernetes | Kubernetes Secret |
| AWS ECS | AWS Secrets Manager |
| GCP Cloud Run | GCP Secret Manager |
| Azure Container Apps | Container App built-in secret |

## Installation

To run a runner locally (for development or testing), install the binary:

```bash
planton runner install
```

This downloads the runner binary. To install a specific version:

```bash
planton runner install --version 0.1.5
```

## Starting a Runner Locally

For development or testing, you can start a runner directly from your machine. On first start with a runner token, the runner enrolls itself and persists its identity document into the local store (`~/.planton/`). On later starts it resolves its identity in this order:

1. `--credentials-file` flag or `PLANTON_RUNNER_CREDENTIALS_FILE` environment variable pointing to the JSON file
2. `PLANTON_RUNNER_CREDENTIALS` environment variable containing the raw JSON inline
3. Named runner from the local store (scans `~/.planton/`)

Start it the first time with a runner token, its name, and the address of the Planton it joins (a self-hosted Planton's own gRPC address; without `--endpoint`, the runner joins hosted Planton):

```bash
planton-runner start --token prt_... --name prod-runner --endpoint prod.planton.ai:443
```

Once enrolled, start it by name:

```bash
planton runner start prod-runner --org acme
```

The runner loads its identity, establishes the secure tunnel, authenticates with the control plane, and begins accepting operations.

## Running a Runner in Your Cloud

For production, run the runner as a long-running container in your own cloud, beside the private endpoints it needs to reach. Each target is a catalog kind, so a runner is declared and deployed like any other infrastructure, and Planton mints its runner token for you:

| Catalog Kind | Where the runner runs |
|--------------|-----------------------|
| `AwsPlantonRunner` | AWS ECS (Fargate) |
| `GcpPlantonRunner` | GCP Cloud Run |
| `AzurePlantonRunner` | Azure Container Apps |
| `KubernetesPlantonRunner` | Any Kubernetes cluster, as a release of Planton's runner chart |

Deploy one from the console (Organization Settings, then **Runners**, then **Deploy Runner**, which opens the kind's create wizard), or declare it in a manifest and apply it:

```yaml
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpPlantonRunner
metadata:
  name: vpc-runner
spec:
  region: us-central1
  token: $secret/vpc-runner-token
```

```bash
planton apply -f vpc-runner.yaml
```

The spec names the runner token as a secret reference. Before the infrastructure applies, Planton mints a token and writes it at exactly that reference, so nobody handles a secret by hand. The runner enrolls itself on first boot and appears in your Runners list the moment it joins, named after its environment and its resource (`<environment>-vpc-runner`). A runner can also be composed into an Infra Chart beside the network it serves. `planton explain GcpPlantonRunner` lists every field of a kind; each kind's catalog page has the full specification.

Deploying a runner kind needs a [connection](/docs/connections) to the target that Planton can use. A cluster whose API server no Planton runner can reach is the exception: install the runner chart there yourself (below).

### AWS ECS (Fargate)

`AwsPlantonRunner` runs the runner as one Fargate task, with no EC2 instances to manage.

- **It needs:** an AWS connection, a region, and the subnets its network interfaces go in. Private subnets with a NAT route are the usual choice, since the runner only needs outbound access; public subnets work with `assign_public_ip`. Two subnets in different availability zones let it reschedule across an availability zone.
- **Its AWS identity:** the IAM role you name in `task_role`, for connections that sign in as the runner. Left unset, the deployment creates a role with no permissions, so you can grant some later without replacing the runner.
- **Use it when** your infrastructure lives on AWS and the runner must reach private endpoints in a VPC.

### GCP Cloud Run

`GcpPlantonRunner` runs the runner as an always-on Cloud Run service.

- **It needs:** a Google Cloud connection and a region. Name `vpc_access` (a network and subnetwork) when the runner must reach private endpoints in a VPC.
- **Its Google identity:** the service account you name in `service_account`. Left unset, the deployment creates a dedicated service account with no permissions, never the project's Compute Engine default.
- **Use it when** your infrastructure lives on Google Cloud and you want a managed container runtime without a cluster.

### Azure Container Apps

`AzurePlantonRunner` runs the runner as one always-on Container App.

- **It needs:** an Azure connection, a resource group, and an existing Container Apps environment. That environment is the network decision: one placed in your virtual network reaches private endpoints there, such as a private AKS API server.
- **Its Azure identity:** the Container App carries no managed identity, so the Azure connections whose work it runs sign in keyless.
- **Use it when** your infrastructure lives on Azure.

### Kubernetes

`KubernetesPlantonRunner` installs Planton's runner chart into a cluster as a Helm release, co-located with the workloads it manages.

- **It needs:** a Kubernetes connection to the cluster and a namespace. Its `build` block turns on the runner's build worker, which runs your services' image builds on this cluster.
- **Use it when** your operations target a Kubernetes cluster that Planton can reach.

**A cluster no Planton runner can reach** (a private API server) gets the runner from the chart directly, from a machine that can reach the cluster:

```bash
helm install prod-runner oci://ghcr.io/plantonhq/charts/planton-runner \
  --namespace planton-runner \
  --create-namespace \
  --set enrollment.token=prt_...
```

For a self-hosted Planton, also pass its gRPC address with `--set enrollment.endpoint=planton.example.com:443`. The runner registers itself as the release name. The chart's README lists its values.

### When a runner restarts

A runner that is asked to stop (a new version, a replaced node or revision) takes no new work and lets the infrastructure operations it is running finish before it exits, for as long as its host allows. Work that arrives meanwhile waits for the next runner.

| Target | How long running operations get to finish |
|---|---|
| Kubernetes | Up to an hour by default (the chart's `runner.stopGraceSeconds`); the new runner starts as soon as the old one's operations are done |
| Azure Container Apps | About nine minutes |
| AWS ECS (Fargate) | 75 seconds |
| GCP Cloud Run | None: Cloud Run gives a stopping container about ten seconds, so running operations stop and are started again |

An operation still running when that time ends is stopped cleanly and reads as stopped; start it again once the new runner is up.

## Default Runner

Once a runner is deployed, you can make it your organization's default runner. The default carries deploys and live cloud operations (a connection's verify, `planton kubectl`, resource browsing) for every [connection](/docs/connections) that names no runner of its own.

```bash
planton runner set-default prod-runner
```

A runner of your own cannot reach Planton-managed state, so Planton refuses the default while any of your organization's state is still kept there, and names what is left. [Where Your Work Runs](/docs/runner/planton-hosted-runners#where-your-work-runs) lays out every order, and [Running Deploys on Your Own Runner](/docs/runner/planton-hosted-runners#running-deploys-on-your-own-runner) walks through the move.

### Managing the Default

```bash
# Show where deploys and live cloud operations run for your organization
planton runner get-default

# Clear the default
planton runner unset-default
```

## Verifying Connectivity

After deploying a runner, verify that it has connected successfully. The simplest way is to run a Cloud Ops command that routes through the runner:

```bash
planton kubectl get pods --connection my-k8s-connection -n default
```

If the runner is connected and the connection is configured correctly, you will see the pod listing from your cluster. If the runner is not connected, you will receive a connection error indicating the runner is unreachable.

## Runner Management

### Listing Runners

```bash
# List runners in your organization
planton runner list

# Include each runner's reported capabilities
planton runner list --capabilities
```

### Viewing Runner Details

```bash
planton runner get prod-runner
```

### Deleting a Runner

```bash
planton runner delete prod-runner
```

This removes the runner registration and its auto-provisioned service account (which cascades to revoke all API keys). Any deployed runner using those credentials will lose both tunnel connectivity and control-plane authentication. A runner deployed from the catalog is removed by destroying its infra component instead: that removes its infrastructure, revokes the token Planton minted for it, and deletes its record. A runner you started or installed yourself leaves its container or service for you to remove.

## Related Documentation

- [Runner Overview](/docs/runner) — What Runner is and why it exists
- [Security Model](/docs/runner/security-model) — Credential isolation, authentication modes, and trust boundaries
- [Connections](/docs/connections) — Managing connections that route through runners
