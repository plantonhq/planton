---
title: "Kubernetes Dashboard"
description: "Open a deployed service's pods live from its page: their health, logs, a shell, and the change behind a crash, without a kubeconfig"
icon: kubernetes
order: 70
tags:
  - Service Hub
  - Kubernetes
  - Pods
  - Debugging
---

# Kubernetes Dashboard

After your service deploys to Kubernetes, you open what it runs from Planton: its pods, their health, their logs and a shell. No kubectl installation, no kubeconfig, no cluster credentials to hand out. You see the namespaces of the environments where your role lets you look, and every act is recorded.

## Open Your Service on Its Cluster

On your service's page, each environment's tile that runs on a cluster has **Open in Kubernetes**. So does every Kubernetes resource on a run. It opens your workload on its cluster's page, with its pods live, one click from their logs and a shell. If your role can't open it, the door stays in place, locked, with its reason.

<!-- SCREENSHOT: A service's workload opened in Kubernetes
  Page: /{org}/kubernetes/{cluster}?kind=deployments&object={namespace}/{name}
  Action: Show the Deployment's panel open beside the live table, on its Overview
  Focus: The panel's tabs: Overview, Logs, Shell, Planton, Events, YAML
  Alt: A service's Deployment opened on its cluster's page, with its pods and the panel's tabs
-->

The panel beside the table has the tabs you need for debugging:

- **Overview**: the workload's health, its pods, CPU and memory, and charts from your cluster's own Prometheus (no charts means the cluster has no Prometheus Planton can read; ask your platform team).
- **Logs**: every pod's logs merged by time, following new lines, with the end of a crashed run and how it ended.
- **Shell**: a real terminal in a container that survives a dropped connection. Opening one is its own permission, so it may show locked, with **Request Access**. In a protected environment it asks why you're opening it. What the terminal shows is recorded, and Organization Owners can replay it. Files you change in a container are gone when the pod is replaced.
- **Planton**: the run that last changed it, who made it, what it changed, and the way back (**Roll Back in Deployments**, **Edit in Configuration**).
- **Events** and **YAML**.

When a pod is crashing, its Overview puts the last change beside the crash. Planton states what changed; it never claims that the change caused the crash.

## Changes Made There Are Temporary

You can scale, restart or edit what runs, where your role allows it: the panel's **More** menu holds Scale and Restart, and the **YAML** tab has **Edit**. A restart only replaces pods, but a scale or an edit lasts only until the next deploy of your service sets it back to what the service declares. For a lasting change, update your service's configuration (the **Planton** tab's **Edit in Configuration**) and deploy it.

From a terminal, `planton kubectl logs` reads the same logs; [Logs](/docs/operations/kubernetes-operations#logs) shows how to name your workload.

## Full Operations Reference

The cluster's whole dashboard (its Overview, every kind, the CLI, sharing a cluster between teams, and the access log) is in [Operations > Kubernetes Operations](/docs/operations/kubernetes-operations).

## Related Documentation

- [Operations > Kubernetes Operations](/docs/operations/kubernetes-operations) — The cluster dashboard, the CLI and who may do what
- [Operations Overview](/docs/operations) — How Cloud Ops works and which clouds it reads
- [What is a Service](/docs/ci-cd/what-is-a-service) — How services bridge Git repositories and deployments
- [Deployment Targets](/docs/ci-cd/deployment-targets) — Where services can be deployed
