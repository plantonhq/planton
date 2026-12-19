---
title: "Build Sizes"
description: "Every build runs at a size it cannot exceed, grows by itself when it needs more, and says what it used — and your organization sees its build usage by service and month."
icon: pipeline
order: 32
tags:
  - Pipelines
  - Builds
  - Service Hub
---

# Build Sizes

Every build runs at a size: a fixed number of CPUs and amount of memory it cannot exceed. A build can never take memory or disk from another build on the same machine, so when one fails, it fails alone and says why. You choose nothing unless you want to: by default, Planton picks the size and grows it when a build needs more.

## The sizes

| Size | CPUs | Memory |
|------|------|--------|
| Small | 2 | 8 GiB |
| Medium | 4 | 16 GiB |
| Large | 8 | 32 GiB |
| XLarge | 16 | 64 GiB |

Every size also has 20 GiB of build disk and 5 GiB for the build's own copy of your code. A build's tools see exactly its CPUs, so a build behaves the same on every machine.

## Automatic, or a size you pick

A service's **Build Size** is Automatic unless you pick one (Build Size in the service's build settings, or `build.size` in the service's YAML).

- **Automatic** starts each build where the last one ended. When a build runs out of memory, Planton rebuilds it one size up inside the same run: the run keeps its number and its GitHub check, and the page shows both attempts. It also starts the next build one size up when a build held 90% of its memory, and one size down after ten builds that each needed less than half of the size below. Automatic grows up to Large, and never past the largest size your build cluster holds.
- **A size you pick** is the size every build runs at. Planton never changes it. A build that needs more ends with a sentence that names the next size.
- **A task can name its own size** in your own pipeline, with the annotation `services.planton.dev/build-size: large` on the Task. It runs at exactly that size and is never grown.

A size no machine of your build cluster can hold is refused before anything runs: "No build machine on this build cluster can hold XLarge; the largest is Large. Lower the service's Build Size." Planton's hosted build machines hold Large; a build cluster of your own declares the largest size its machines hold.

## What a build used

Every run says what it used, in the same words everywhere:

- beside Build on the run page and on each step: "Medium · Automatic · peak 9.8 of 16 GiB · 3.1 of 4 CPUs";
- in the runs list: "Medium · 9.8 of 16 GiB";
- in `planton service runs` (the Peak column) and at the end of `planton service follow`.

The peak is the memory the build held that the machine could not reclaim: what decides whether a build runs out. Files a build writes do not count against it.

## Build usage, by service and month

Organization Settings → **Build Usage** shows what your organization's builds used, service by service and month by month: how many builds ran, how many Planton rebuilt and how many ran out of memory, how long they held each size, and the month's highest peak with the run that held it. A build counts in the month it finished building. A deleted service's history stays.

From the terminal:

```bash
planton service usage                      # this month, every service
planton service usage checkout-api --since 2026-10
```

Build Usage shows usage, never a price.

## One push at a time per branch

One push of a service builds at a time on each branch. A push that arrives while an older push of its branch is building waits for it ("Waiting for Run #644 to finish building."), and a push that a newer one overtook before it built is never built: its run reads Superseded and names the newer run. Tags, pull-request previews, reruns and builds you ask for never wait and are never skipped.

## Steps that ask for privileged access

Every build step runs unprivileged. A step that asks for privileged access (an added capability, a host path, an unconfined profile) is refused with a sentence that names the step. On Planton's shared hosted machines that is final: rewrite the step to run unprivileged, as the platform's own image builds do. On a build cluster of your own, its owner can allow privileged steps in the runner's settings; a build that runs privileged that way is outside its size's guarantee.

## When a build runs out of memory

1. Read the run: its last attempt says the size it ran out at and why it was not rebuilt.
2. Read what the failing step held and what it was doing at its peak (the end of its log). A build that fills any size because of its own parallelism or a tool's memory setting is fixed in the code.
3. Otherwise give it more: pick the next size up in the service's Build Size (or `build.size` in its YAML), within what your build cluster holds, and push or run it again.

## Related

- [Pipelines](/docs/ci-cd/pipelines) — how a commit becomes a deployment
- [Self-Managed Pipelines](/docs/ci-cd/self-managed-pipelines) — naming a task's size in your own pipeline
