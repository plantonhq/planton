# Planton-managed Tekton pipelines

This folder is the pipeline catalog behind Planton-managed builds: the platform's build tracks under `pipelines/` and the tasks they reference under `tasks/`, as plain Tekton YAML. It is both the source of truth a person reads and a Go package the platform compiles from.

## One folder, one pin, two consumers

The YAML here is embedded into the Go package in this same directory (`content.go`). The Planton platform imports that package through its pin of this module, so the pipeline content a platform release runs is exactly the content of the open-source release it pins. There is no second copy anywhere to drift, and no build ever fetches a pipeline definition from a live git branch.

Two things on the platform read this package and nothing else does:

- The pipeline compiler. At dispatch it compiles a service's build into one self-contained run: a platform track's pipeline with every task reference resolved inline from this catalog, the platform's parameter contract verified, and the compiled definition stamped on the run record with its source and pin. Reruns replay those exact bytes.
- The build-readiness probe. It derives the set of container images this content can run (`Images()`) and checks that the registries serving them are reachable from the build cluster. That derived set is also the mirror list an air-gapped or egress-restricted cluster needs.

## The pin

`Version` in `content.go` names exactly one content state, and a ledger in `testdata/content-digest.txt` holds the two together: it records every `Version` with the digest of the content it named, append-only. Changing any YAML here without bumping `Version` fails the tests, and so does bumping `Version` with no content change -- re-recording cannot hide either, because the ledger refuses a `Version` already bound to other content and content already bound to another `Version`. The pin stamped on run records is `platform-content/<Version>`. It is deliberately not this module's release version, because a release that touches no Tekton content must not give one content state a second pin.

When you change any file under `pipelines/`, `tasks/` or `steps/`: bump `Version`, then record the new pair with `UPDATE_CONTENT_DIGEST=1 go test ./cicd/tekton/` (it appends one line to the ledger), and add that line to `reviewedLedger` in `content_test.go` in the same change -- the test holds every recorded line to that second copy, so an old line can never be rewritten quietly. The image-set test will also show you, as a diff, every image your change adds or removes.

## Image pinning discipline

Every container image referenced here is pinned as `tag@sha256:digest`: the tag documents intent, the digest is what the cluster pulls, so a build is reproducible and immune to upstream tag mutation. The tests refuse an unpinned image. When bumping an image, change the tag, resolve the new digest for that tag (`crane digest <image:tag>` or the registry's manifest API), and update both together — never drop the digest back to a bare tag.

## Tracks

A track is one pipeline file; its stem is the track name a service's build selects. Every track declares the platform's param contract and only workspaces the platform binds; a track nobody can select does not live here. The image tracks declare no workspace at all: their build and render tasks each fetch the commit into a disk of their own, so the platform binds no volume claim, Tekton makes no affinity assistant, and the two tasks start together on whatever machines have room. The wrangler track declares `source`, because its four tasks run in sequence on one checkout, and `r2-credentials`. The android track declares `source` for the same reason, with `upload-key` and `gcs-credentials`.

- `dockerfile.yaml` — build and push the image with BuildKit from the service's Dockerfile, and beside it render the kustomize overlays for the deploy stage; each task fetches the commit itself.
- `buildpacks.yaml` — build and push the image with Cloud Native Buildpacks (language auto-detected), and beside it render the kustomize overlays; each task fetches the commit itself.
- `google-function.yaml` — a Cloud Run function built with Google Cloud's own buildpacks: the function's entry point and Google's runtime id (`nodejs24`, `python312`) select Google's universal builder for the runtime's stack and that stack's `scratch` run image, and beside it the kustomize overlays render. The image holds the function and its dependencies but no operating system or language runtime (`X_GOOGLE_SKIP_RUNTIME_LAUNCH` keeps the builder's runtime out), so it starts only on Cloud Run, on the base image its service names, which Google patches without a redeploy. Two build tasks, one per stack, are gated on `function-stack` so that exactly one always runs. The run images are pulled by the buildpacks lifecycle, not by the cluster, so they sit outside `Images()`: a build cluster that reaches the internet through an allowlist needs `*-docker.pkg.dev/serverless-runtimes` on it.
- `android.yaml` — an Android app's release bundle (`.aab`), built from the team's own project: clone, build it unsigned with Planton's version code, sign it with the team's upload key, check it, and keep it write-once in the team's Google Cloud Storage bucket. One track takes three shapes, detected unless the service names one: Flutter (a `pubspec.yaml` at the project root), React Native (a `package.json` naming `react-native`), else native Gradle. The build holds no credential: `android-sign` alone holds the upload key (the `upload-key` workspace: files `keystore`, `store-password`, optional `key-password`), and `app-upload` alone holds the storage token (the `gcs-credentials` workspace: file `access-token`, and `expires-at` in Unix seconds when it expires) and writes the export ConfigMap `android-app-binary-config-map-name` names. Android builds run on amd64 machines, because Google ships `aapt2` for Linux on x86-64 only; the runner places the track's pods, the catalog names no node. The build fetches what the project names at build time, so a build cluster that reaches the internet through an allowlist needs: `storage.googleapis.com` (Flutter, at the version the project pins, and Flutter's engine artifacts), `dl.google.com` and `maven.google.com` (the Android Gradle Plugin, and the NDK or SDK packages a project asks for that the image lacks), `services.gradle.org` and `downloads.gradle.org` (the project's Gradle wrapper), `repo.maven.apache.org` and `plugins.gradle.org` (the project's Gradle dependencies), `pub.dev` (Flutter packages), the npm registry (React Native), and `github.com` with `release-assets.githubusercontent.com` (the pinned bundletool the check reads the bundle with).
- `wrangler.yaml` — a Cloudflare Worker built from the team's own Wrangler config: clone, bundle each Planton environment with the project's own wrangler, render each environment as one `CloudflareWorker` manifest (composed through the kustomize overlays when the project has them), and upload the bundles and static assets to R2. The render is the second deploy writer beside `kustomize-build` and fills the same ConfigMap contract. An environment deploys its own `[env.<name>]` section, a section mapped to it, or the top level: the environment a mapping names, else the only one left without a section. Environments still left without a section are skipped, and two or more left over with no mapping are refused, naming them.

## The CPU pin

`steps/cpu-pin.yaml` is one step the platform's pipeline compiler puts first in every task it compiles, a team's own tasks included. A build's tools (Go, the JVM, Node, BuildKit) size their worker pools from the CPUs they may run on, never from a CPU cap, so a build capped at two CPUs on a sixteen-core machine would still start sixteen workers. The step leaves the platform's own busybox and the pin script in a volume of the task, and the compiler starts every later step through the pin. The pin reads the step's CPU cap and pins the step to that many of the machine's least busy CPUs; a watcher moves the step's processes to idle CPUs when another build lands on the same ones. With no cap, as on a laptop's build cluster, it does nothing. `PinStep()` and the `Pin*` names in `pin.go` are the contract the compiler wraps steps by, and the pin's choices are tested in `pin_test.go` against recorded machine samples.

The same step writes the step measure, which the pin starts beside every step that has a memory wall, so every run says what each of its tasks used. Each second it reads the step's own cgroup: the memory the step held that the kernel could not reclaim (anonymous and shared memory, which decides whether a build runs out of memory and which the file cache a build's layers leave never inflates), its working set, the kernel's high-water mark, its CPU time and its limits. Each step keeps its own reading in the pin volume, and every second the measure folds them all into the task's `platform-usage` result, one line of under 100 bytes; each step keeps its own file because Tekton starts the next step a moment before the last one's container ends. A step that runs its image's own entrypoint and a sidecar are not measured, and the line counts them. With no memory wall, as on a laptop, nothing is measured. `UsageResultName` and the env names in `pin.go` are the contract the compiler declares the result and starts the measure by.

## Tasks

Tasks are referenced by their Tekton `metadata.name`, which is what a pipeline's plain `taskRef` names; the file stem is only where the definition lives.

- `git-clone.yaml` — task `git-clone`: clone the repository at the built commit into the source workspace, for a pipeline whose tasks share one checkout.
- `buildkit.yaml` — task `buildkit-daemonless`: build and push an OCI image with rootless BuildKit in daemonless mode, its layers on a 20 GiB build disk.

`buildkit-daemonless`, `buildpacks` and `kustomize-build` open with the same `fetch-source` step (a test holds the three equal). With a `source` workspace bound, the task reads the checkout there and the step does nothing. With none bound, the step fetches `git-url` at `git-revision` (sparse, when `sparse-checkout-directories` names folders) into the task's own 5 GiB checkout disk, with the run's git sign-in, so the task needs no disk shared with any other task.
- `buildpacks.yaml` — task `buildpacks`: build and push an image with a Cloud Native Buildpacks builder.
- `kustomize-build.yaml` — task `kustomize-build`: render the service's kustomize overlays and store them for the deploy stage.
- `wrangler-bundle.yaml` — task `wrangler-bundle`: install a Worker project from its lockfile, run its build command, and bundle each environment with the project's own wrangler (`deploy --dry-run --outfile`), reading every module wrangler would upload from its own upload form.
- `wrangler-render.yaml` — task `wrangler-render`: render each environment's resolved Wrangler config (read through the project's own wrangler) as a `CloudflareWorker` manifest, refusing any key the kind cannot express, and store it for the deploy stage.
- `r2-upload.yaml` — task `r2-upload`: upload each environment's modules and assets to R2, write-once, and record where each one is.

- `android-build.yaml` — task `android-build`: detect the project's shape, fetch Flutter at the version it pins (`.fvmrc`, else pubspec's `environment.flutter` when it names one exact version, else the track's default, pinned here with its sha256), install a React Native app from its lockfile, and build the release bundle with Planton's version code (`--build-number` for Flutter; `PLANTON_VERSION_CODE` for every shape). A Gradle init script clears every signing config through AGP's `androidComponents.finalizeDsl`, so the bundle comes out unsigned; a properties file the project's Gradle names beside its signing config and the checkout lacks is written as a throwaway, so the build configures. It asks for the medium build size.
- `android-sign.yaml` — task `android-sign`: strip any signature from the bundle and sign it with `jarsigner` and the upload key, reporting the key certificate's SHA-256 and SHA-1.
- `android-check.yaml` — task `android-check`: read the signed bundle with bundletool (package, version code and name, min and target SDK) and refuse it by name when the package, the version code or the signer is not the service's, or a Flutter app lacks `GeneratedPluginRegistrant`.
- `app-upload.yaml` — task `app-upload`: keep the signed bundle and its R8 mapping file in the team's Google Cloud Storage bucket, write-once (`x-goog-if-generation-match: 0`, with the bytes' MD5 for Google to check), and record them in the export ConfigMap under one key, `app-binary`.

The wrangler tasks' scripts are tested by `node --test tasks/testdata/wrangler-render/wrangler.test.mjs`, which runs each script extracted from its task YAML against fixture Worker projects. The android tasks' scripts are tested the same way by `node --test tasks/testdata/android/android.test.mjs`, against fixture Flutter (Groovy and Kotlin DSL), native Gradle and React Native projects, with the real keytool and jarsigner.

## Referencing a catalog task from your own pipeline

A repository-resident pipeline references a catalog task by its plain name — no resolver, no repository URL, no revision:

```yaml
tasks:
  - name: render
    taskRef:
      name: kustomize-build
    params:
      - name: git-url
        value: "$(params.git-url)"
      - name: git-revision
        value: "$(params.git-revision)"
```

The compiler inlines the task's definition from this catalog when the pipeline is compiled, so the run is self-contained and the record shows exactly what executed. A `taskRef` that uses a remote resolver is refused at compile time with an error naming the task.

## Conventions the content follows

- Outputs that the deploy stage consumes are written to ConfigMaps in the run's own namespace (`$(context.pipelineRun.namespace)`), never a hardcoded one, so compiled pipelines are target-neutral.
- Owner-identifier labels are stamped on created resources from parameters the platform passes.
- A task that runs a team's build (`buildkit-daemonless`, `buildpacks`, `wrangler-bundle`, `android-build`) declares no size of its own: the platform gives it the build's size (for `android-build`, the size its `services.planton.dev/build-size` annotation names), its CPUs, memory and build disk as both request and limit, so it is placed only where it fits and can never take more. Every other task is light and sizes itself through its step template, with a CPU and memory limit, so a build's size never applies to it. Which nodes a build may use is the runner's to say, never the catalog's: see `build.scheduling` on the Planton runner and platform kinds.
- No step asks for anything Kubernetes' baseline Pod Security level forbids: no privileged step, no added capability, no `hostPath` or `hostPort`, no unmasked `/proc`, no custom SELinux type. BuildKit runs in its own rootless shape as uid 1000, and its Unconfined seccomp and AppArmor profiles are allowed only because it names that non-root user, so every process a build runs stays in its pod, where the build's size bounds it. The platform refuses a privileged step on every build cluster whose owner has not allowed them (`build.allowPrivilegedSteps` on the Planton runner and platform kinds), and the pin step names every step that runs privileged by that choice.
- Every step names a script or a command, so the platform can start it through the CPU pin.
- Secrets are runtime references (secret names, workspace mounts), never values in a definition.
- A task that runs the team's code (install scripts, a build command, a tool the team installed) holds no credential. A credential goes to a task that runs only this catalog's scripts, as `r2-upload` alone holds the wrangler track's R2 key, and `android-sign` and `app-upload` alone hold the android track's upload key and storage token.
- A task holds the run's cluster token only when it names one of the run's exports (the manifests ConfigMap, the Worker bundles record, the app binary record) through the param the platform supplies; the platform runs every other task without one. So the pod that runs a team's Dockerfile or Buildpacks build holds none. `wrangler-render` is the one task that both runs the team's code (its wrangler) and writes an export, and it keeps the token for that write.
- A script step takes its inputs through `env`, never a `$(params.…)` pasted into the script, so a value reaches the script as typed.
