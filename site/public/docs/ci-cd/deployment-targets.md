---
title: "Deployment Targets"
description: "Where services run, who writes each environment's configuration, and the order environments deploy in."
icon: cloud
order: 40
tags:
  - Deployment
  - Multi-Cloud
  - Service Hub
---

# Deployment Targets

A deployment target is where a service runs in one environment. The console's guided setup runs every environment of a service on one runtime. A `service.yaml` or a `_kustomize` tree can run each environment somewhere different: a Kubernetes cluster for dev, Cloud Run for production.

## Where Services Run

| Provider | Target | What you get |
|----------|--------|--------------|
| Kubernetes | Deployment | Replicas on your cluster (EKS, GKE, AKS, self-managed), rolling updates and rollout verification |
| AWS | Amazon ECS (Express Mode) | One Fargate service; AWS runs the cluster, the HTTPS load balancer, its certificate and autoscaling, and the service answers at its own HTTPS address |
| AWS | Amazon ECS | Fargate tasks on the cluster and load balancer you already run |
| Google Cloud | Cloud Run | Serverless containers that scale with traffic and serve a URL from the first deploy |
| Google Cloud | Cloud Run function | A function built once from your Functions Framework project, on Google's patched base, called over HTTP, by a Pub/Sub topic or on a schedule ([Cloud Run Functions](/docs/ci-cd/cloud-run-functions)) |
| Google Cloud | Cloud Run Worker Pool | Always-on workers that pull work from a queue or stream, run at the instance count you set, and serve no URL |
| Azure | Container Apps | An app in a Container Apps environment you already run |
| Cloudflare | Workers | A Worker on Cloudflare's network, built and configured by your repository's Wrangler config ([Cloudflare Workers](/docs/ci-cd/cloudflare-workers)) |

Each environment deploys through its default connection to that cloud, into your own account. On Amazon ECS, Amazon ECS (Express Mode) and Azure Container Apps, the console places it on what that account already runs. A Worker deploys through the Cloudflare connection its build settings name.

```mermaid
flowchart LR
  A[Configure Here] --> E
  B[From the Repository<br/>_kustomize tree] --> E
  C[From your Wrangler config] --> E
  E[One entry per environment<br/>its full manifests] --> D[Each push deploys<br/>in your Promotion Paths' order]
```

## Who Writes the Configuration

A service keeps every environment's configuration in one place: one entry per environment, holding the full resource manifests that deploy there. What differs between services is who writes those entries. When you register a container service, the console asks:

- **Configure Here.** Pick where the service runs and size each environment with a few dials. Planton writes the configuration, and you change it later from the service's page.
- **From the Repository.** A `_kustomize` directory in the repository declares each environment's configuration, and pushes keep each environment in sync.
- **Configure Later.** Register and build now, and add the deployment configuration any time from the service's page. Until then, pushes build the image and deploy nothing.

For a Cloudflare Worker, the console offers **From your Wrangler config**, which writes each environment's Worker at every push, or **Configure Later**. A Worker registered for later builds nothing until it has a configuration.

### Configure Here

The console asks one thing per step, then shows a Review: **Runtime** (where it runs, skipped when your catalog offers one), **Environments**, **Placement** (where each environment runs in your cloud; skipped on Kubernetes, whose connection places it), **Image Access** (how each environment pulls the image, shown when the registry or the connection leaves a decision; on Amazon ECS (Express Mode) it is **Roles**) and **Settings** (instances or replicas, CPU, memory, the port where the runtime serves one (a worker pool has none), and the variables). Every value starts at a working default. Register, and the next push to the repository builds the service and deploys each environment that pushes reach (see below).

A Cloud Run service or worker pool runs as a Google account of its own, which holds no roles. A worker that pulls from a Pub/Sub subscription needs `roles/pubsub.subscriber` on that subscription, and Settings hands you the one command that grants it.

### The Configuration in YAML

The same entries, as `service.yaml` holds them. Here dev runs on a Kubernetes cluster and production runs as a Cloud Run worker pool with a Google account of its own. The container's image is left blank: each deploy fills it with the image the pipeline built.

```yaml
spec:
  deploy:
    environments:
      - env: dev
        resources:
          - apiVersion: kubernetes.planton.dev/v1alpha1
            kind: KubernetesDeployment
            metadata:
              name: orders-worker-dev
              env: dev
            spec:
              namespace:
                value: orders-worker
              createNamespace: true
              container:
                app: {}
      - env: production
        resources:
          - apiVersion: gcp.planton.dev/v1alpha1
            kind: GcpServiceAccount
            metadata:
              name: orders-worker-runtime-production
              env: production
            spec:
              projectId:
                value: acme-production
              serviceAccountId: orders-worker-production
          - apiVersion: gcp.planton.dev/v1alpha1
            kind: GcpCloudRunWorkerPool
            metadata:
              name: orders-worker-production
              env: production
            spec:
              projectId:
                value: acme-production
              region: us-central1
              containers:
                - name: app
                  resources:
                    cpu: "1"
                    memory: 512Mi
              scaling:
                scalingMode: MANUAL
                manualInstanceCount: 2
              serviceAccount:
                valueFrom:
                  kind: GcpServiceAccount
                  name: orders-worker-runtime-production
                  fieldPath: status.outputs.email
              deletionProtection: false # deleting the service in Planton removes the pool
```

A `_kustomize` tree renders exactly these entries. Either way, an environment may declare any catalog resource your organization's catalog allows beside the workload (a Pub/Sub topic, a target group), each checked against its kind's rules when the service is saved.

## Approval Gates

A deployment target into a **protected environment** waits for approval before the pipeline deploys there. Protection is a property of the environment, set once on it, so every service that deploys there inherits the gate; a deployment target carries no approval setting of its own.

When a run reaches a protected environment:

1. The pipeline completes preceding deployments.
2. The pipeline pauses at the protected environment.
3. A team member approves or rejects via the web console or CLI.
4. On approval, deployment proceeds. On rejection, the pipeline stops.

```bash
# Approve or reject a gate from the CLI (the run by its service and number, or by its id)
planton service resolve-env-manual-gate my-service 130 prod approve
planton service resolve-env-manual-gate my-service 130 prod reject
```

## Which Environment Deploys First

Deployment targets run in the order your organization's [Promotion Paths](/docs/ci-cd/deployment-environments#promotion-paths-the-order-a-push-walks) place their environments, not in the order the targets are listed in the Service configuration. Each path is a product line's stages, first to last (e.g., dev, then staging, then production), and an environment may sit on several paths. Together the paths set one push order: a push walks it, each environment once, and stops where the rest is Promotion Only. A target whose environment sits on no path is skipped by a push, with the reason and how to place it, because Planton never guesses where an environment belongs. The paths decide the order only; protection decides who must approve.

## From the CLI

Deployment targets are configured as part of the Service spec: edit the service's `service.yaml` and register it with `planton service register -f service.yaml`, which validates the whole manifest before sending it.

For Git-based deployments, manage the `_kustomize` directory structure:

```bash
# Scaffold a _kustomize tree for a new service: one empty overlay per environment, plus the merge schema
planton service kustomize init --envs dev,prod

# Hand an existing service's configuration to the repository as a kustomize tree
planton service kustomize eject <service>
```

## Related Documentation

- [What is a Service?](/docs/ci-cd/what-is-a-service) — Service configuration overview
- [Build Methods](/docs/ci-cd/build-methods) — How artifacts are built
- [Pipelines](/docs/ci-cd/pipelines) — The pipeline execution model including deploy stage
- [Cloudflare Workers](/docs/ci-cd/cloudflare-workers) — A Worker built and configured by its own Wrangler config
- [Secrets](/docs/secrets) — Secrets management and configuration variables injected into deployments
- [Ingress](/docs/ci-cd/ingress) — Making deployed services accessible
