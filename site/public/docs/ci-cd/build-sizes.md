---
title: "Build Sizes"
description: "Every build runs at a size it cannot exceed, grows by itself when it needs more, and says what it used — and your organization sees where its build minutes go, and what they would cost on GitHub Actions."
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
| Extra Small | 1 | 4 GiB |
| Small | 2 | 8 GiB |
| Medium | 4 | 16 GiB |
| Large | 8 | 32 GiB |
| XLarge | 16 | 64 GiB |
| Custom | the CPUs you set | the memory you set |

Every size also has 20 GiB of build disk and 5 GiB for the build's own copy of your code. A build's tools see exactly its CPUs, so a build behaves the same on every machine.

## Automatic, or a size you pick

A service's **Build Size** is Automatic unless you pick one (Build Size in the service's build settings, or `build.size` in the service's YAML).

- **Automatic** starts each build where the last one ended, from Small up. When a build runs out of memory, Planton rebuilds it one size up inside the same run: the run keeps its number and its GitHub check, and the page shows both attempts. It also starts the next build one size up when a build held 90% of its memory, and one size down after ten builds that each needed less than half of the size below. Automatic grows up to Large, never past the largest size your build cluster holds, and never below Small: Extra Small is a size you pick.
- **A size you pick** is the size every build runs at. Planton never changes it. A build that needs more ends with a sentence that names the next size.
- **Custom** is any whole number of CPUs and GiB you set, from 1 CPU up to what your build cluster's largest size holds:

  ```yaml
  build:
    size: custom
    custom_size:
      cpus: 3
      memory: 24Gi
  ```

  Every build runs at exactly that, and Planton never changes it. A build that runs out of memory at Custom says so and names the size to pick instead.
- **A task can name its own size** in your own pipeline, with the annotation `services.planton.dev/build-size: large` on the Task (`xsmall`, `small`, `medium`, `large` or `xlarge`). It runs at exactly that size and is never grown.
- **A task can set its own CPUs and memory** the way any Tekton task does, with limits on its steps (or its `stepTemplate`). It runs at a Custom size of its own: its largest step's CPU limit and its largest step's memory limit, reserved once for the task, since its steps run one after another. It is never grown, and it counts in Build Usage like every other task.

A size no machine of your build cluster can hold is refused before anything runs: "No build machine on this build cluster can hold XLarge; the largest is Large. Lower the service's Build Size." A Custom size whose CPUs or memory pass the largest size is refused the same way. Planton's hosted build machines hold Large; a build cluster of your own declares the largest size its machines hold.

## What a build used

Every run says what it used, in the same words everywhere:

- beside Build on the run page and on each step: "Medium · Automatic · peak 9.8 of 16 GiB · 3.1 of 4 CPUs", or for Custom, "Custom (3 CPUs, 24 GiB) · Pinned · peak 18.2 of 24 GiB · 2.1 of 3 CPUs";
- in the runs list: "Medium · 9.8 of 16 GiB";
- in `planton service runs` (the Peak column) and at the end of `planton service follow`.

The peak is the memory the build held that the machine could not reclaim: what decides whether a build runs out. Files a build writes do not count against it.

## Build usage: where the minutes go

Organization Settings → **Build Usage** shows where your organization's build minutes go, month by month: the month's minutes split by size, then the same minutes by service or by pipeline task. Each size says how much of the CPU it reserved its builds used, and how much of its memory they held at their peak, so a size that builds use far less than they reserve stands out. It also shows how many builds ran, how many Planton rebuilt, how many ran out of memory, and each service's highest peak with the run that held it. A build counts in the month it finished building. A deleted service's history stays.

On Planton's hosted build machines, Build Usage also shows what the same minutes would cost on GitHub Actions, at GitHub's published per-minute rates for the same machine shape (Extra Small matches GitHub's 1-core runner, Small its 2-core, Medium its 4-core, Large its 8-core and XLarge its 16-core; a Custom size matches the smallest runner that holds its CPUs and memory). Each task is rounded up to the whole minute, as GitHub rounds each job. Beside it: **$0 on Planton**. Build minutes on Planton's machines are included in every plan. Builds on a build cluster of your own run on your own machines, so they show no dollar figure.

From the terminal:

```bash
planton service usage                      # this month, by size
planton service usage --by service         # or --by task
planton service usage checkout-api --since 2026-10
```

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
