# DigitalOceanApp

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `digital-ocean.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

DigitalOceanAppSpec is the full App Platform application: any mix of
services, workers, jobs, static sites, functions, and in-app databases,
plus domains, ingress, alerts, and VPC placement.

The app name is spec.app_name (2-32 characters, the API's limit). Every
component name shares the API's naming rule, ^[a-z][a-z0-9-]{0,30}[a-z0-9]$,
and the API rejects the whole app spec when any one of them breaks it, so
the rule is enforced at validation on each name field below. Component
instance sizes are free-form slugs such as basic-xxs or professional-s -
the provider does not publish a closed list, so new sizes work without a
catalog change.

## Example

```yaml
# DigitalOcean App -- examples
#
# DigitalOceanApp is a full App Platform application: any mix of
# services, workers, jobs, static sites, functions, and in-app
# databases. The app name is 2-32 characters. Component instance
# sizes are free-form slugs such as basic-xxs.
#
# Usage:
#   planton apply -f manifest.yaml

apiVersion: digital-ocean.planton.dev/v1alpha1
kind: DigitalOceanApp
metadata:
  name: demo-app
spec:
  appName: demo-app
  region: nyc
  services:
    - name: web
      image:
        registryType: docker_hub
        registry: library
        repository: nginx
        tag: latest
      instanceSizeSlug: basic-xxs
      instanceCount: 1
      httpPort: 80
      envs:
        - key: NODE_ENV
          plaintext: production

---
# Git-source web service. Use the generic git clone URL when the
# DigitalOcean account has no linked GitHub connection. Runtime and
# build are auto-detected from the repo.

apiVersion: digital-ocean.planton.dev/v1alpha1
kind: DigitalOceanApp
metadata:
  name: sample-nodejs
spec:
  appName: sample-nodejs
  region: nyc
  services:
    - name: web
      git:
        repoCloneUrl: https://github.com/digitalocean/sample-nodejs.git
        branch: main
      instanceSizeSlug: basic-xxs
      instanceCount: 1
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.appName` | `string` | yes |  |  |
| `spec.region` | `enum` | yes |  |  |
| `spec.services` | `[]DigitalOceanAppService` |  |  |  |
| `spec.services[].name` | `string` | yes |  |  |
| `spec.services[].sourceDir` | `string` |  |  |  |
| `spec.services[].git` | [`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) |  |  |  |
| `spec.services[].github` | [`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) |  |  |  |
| `spec.services[].gitlab` | [`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) |  |  |  |
| `spec.services[].bitbucket` | [`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) |  |  |  |
| `spec.services[].image` | [`DigitalOceanAppImageSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppImageSource.md) |  |  |  |
| `spec.services[].environmentSlug` | `string` |  |  |  |
| `spec.services[].dockerfilePath` | `string` |  |  |  |
| `spec.services[].buildCommand` | `string` |  |  |  |
| `spec.services[].runCommand` | `string` |  |  |  |
| `spec.services[].instanceSizeSlug` | `string` |  | `basic-xxs` |  |
| `spec.services[].instanceCount` | `uint32` |  | `1` |  |
| `spec.services[].httpPort` | `uint32` |  |  |  |
| `spec.services[].internalPorts` | `[]uint32` |  |  |  |
| `spec.services[].healthCheck` | [`DigitalOceanAppHealthCheck`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppHealthCheck.md) |  |  |  |
| `spec.services[].livenessHealthCheck` | [`DigitalOceanAppHealthCheck`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppHealthCheck.md) |  |  |  |
| `spec.services[].autoscaling` | [`DigitalOceanAppAutoscaling`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppAutoscaling.md) |  |  |  |
| `spec.services[].termination` | [`DigitalOceanAppTermination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppTermination.md) |  |  |  |
| `spec.services[].envs` | [`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) |  |  |  |
| `spec.services[].alerts` | [`[]DigitalOceanAppComponentAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md) |  |  |  |
| `spec.services[].logDestinations` | [`[]DigitalOceanAppLogDestination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md) |  |  |  |
| `spec.workers` | `[]DigitalOceanAppWorker` |  |  |  |
| `spec.workers[].name` | `string` | yes |  |  |
| `spec.workers[].sourceDir` | `string` |  |  |  |
| `spec.workers[].git` | [`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) |  |  |  |
| `spec.workers[].github` | [`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) |  |  |  |
| `spec.workers[].gitlab` | [`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) |  |  |  |
| `spec.workers[].bitbucket` | [`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) |  |  |  |
| `spec.workers[].image` | [`DigitalOceanAppImageSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppImageSource.md) |  |  |  |
| `spec.workers[].environmentSlug` | `string` |  |  |  |
| `spec.workers[].dockerfilePath` | `string` |  |  |  |
| `spec.workers[].buildCommand` | `string` |  |  |  |
| `spec.workers[].runCommand` | `string` |  |  |  |
| `spec.workers[].instanceSizeSlug` | `string` |  | `basic-xxs` |  |
| `spec.workers[].instanceCount` | `uint32` |  | `1` |  |
| `spec.workers[].livenessHealthCheck` | [`DigitalOceanAppHealthCheck`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppHealthCheck.md) |  |  |  |
| `spec.workers[].autoscaling` | [`DigitalOceanAppAutoscaling`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppAutoscaling.md) |  |  |  |
| `spec.workers[].termination` | [`DigitalOceanAppTermination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppTermination.md) |  |  |  |
| `spec.workers[].envs` | [`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) |  |  |  |
| `spec.workers[].alerts` | [`[]DigitalOceanAppComponentAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md) |  |  |  |
| `spec.workers[].logDestinations` | [`[]DigitalOceanAppLogDestination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md) |  |  |  |
| `spec.jobs` | `[]DigitalOceanAppJob` |  |  |  |
| `spec.jobs[].name` | `string` | yes |  |  |
| `spec.jobs[].sourceDir` | `string` |  |  |  |
| `spec.jobs[].git` | [`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) |  |  |  |
| `spec.jobs[].github` | [`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) |  |  |  |
| `spec.jobs[].gitlab` | [`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) |  |  |  |
| `spec.jobs[].bitbucket` | [`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) |  |  |  |
| `spec.jobs[].image` | [`DigitalOceanAppImageSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppImageSource.md) |  |  |  |
| `spec.jobs[].environmentSlug` | `string` |  |  |  |
| `spec.jobs[].dockerfilePath` | `string` |  |  |  |
| `spec.jobs[].buildCommand` | `string` |  |  |  |
| `spec.jobs[].runCommand` | `string` |  |  |  |
| `spec.jobs[].instanceSizeSlug` | `string` |  | `basic-xxs` |  |
| `spec.jobs[].instanceCount` | `uint32` |  | `1` |  |
| `spec.jobs[].kind` | `enum` |  |  |  |
| `spec.jobs[].termination` | [`DigitalOceanAppTermination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppTermination.md) |  |  |  |
| `spec.jobs[].envs` | [`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) |  |  |  |
| `spec.jobs[].alerts` | [`[]DigitalOceanAppComponentAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md) |  |  |  |
| `spec.jobs[].logDestinations` | [`[]DigitalOceanAppLogDestination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md) |  |  |  |
| `spec.staticSites` | `[]DigitalOceanAppStaticSite` |  |  |  |
| `spec.staticSites[].name` | `string` | yes |  |  |
| `spec.staticSites[].sourceDir` | `string` |  |  |  |
| `spec.staticSites[].git` | [`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) |  |  |  |
| `spec.staticSites[].github` | [`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) |  |  |  |
| `spec.staticSites[].gitlab` | [`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) |  |  |  |
| `spec.staticSites[].bitbucket` | [`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) |  |  |  |
| `spec.staticSites[].environmentSlug` | `string` |  |  |  |
| `spec.staticSites[].dockerfilePath` | `string` |  |  |  |
| `spec.staticSites[].buildCommand` | `string` |  |  |  |
| `spec.staticSites[].outputDir` | `string` |  |  |  |
| `spec.staticSites[].indexDocument` | `string` |  |  |  |
| `spec.staticSites[].errorDocument` | `string` |  |  |  |
| `spec.staticSites[].catchallDocument` | `string` |  |  |  |
| `spec.staticSites[].envs` | [`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) |  |  |  |
| `spec.functions` | `[]DigitalOceanAppFunctionComponent` |  |  |  |
| `spec.functions[].name` | `string` | yes |  |  |
| `spec.functions[].sourceDir` | `string` |  |  |  |
| `spec.functions[].git` | [`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) |  |  |  |
| `spec.functions[].github` | [`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) |  |  |  |
| `spec.functions[].gitlab` | [`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) |  |  |  |
| `spec.functions[].bitbucket` | [`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) |  |  |  |
| `spec.functions[].envs` | [`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) |  |  |  |
| `spec.functions[].alerts` | [`[]DigitalOceanAppComponentAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md) |  |  |  |
| `spec.functions[].logDestinations` | [`[]DigitalOceanAppLogDestination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md) |  |  |  |
| `spec.databases` | [`[]DigitalOceanAppDatabase`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppDatabase.md) |  |  |  |
| `spec.domains` | [`[]DigitalOceanAppDomain`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppDomain.md) |  |  |  |
| `spec.envs` | [`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) |  |  |  |
| `spec.alerts` | [`[]DigitalOceanAppAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppAlert.md) |  |  |  |
| `spec.ingress` | [`DigitalOceanAppIngress`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppIngress.md) |  |  |  |
| `spec.egress` | `enum` |  |  |  |
| `spec.maintenance` | [`DigitalOceanAppMaintenance`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppMaintenance.md) |  |  |  |
| `spec.vpc` | `string \| valueFrom` |  |  | DigitalOceanVpc (`status.outputs.vpc_id`) |
| `spec.features` | `[]string` |  |  |  |
| `spec.disableEdgeCache` | `bool` |  |  |  |
| `spec.disableEmailObfuscation` | `bool` |  |  |  |
| `spec.enhancedThreatControlEnabled` | `bool` |  |  |  |
| `spec.projectId` | `string \| valueFrom` |  |  | DigitalOceanProject (`status.outputs.project_id`) |

## Field Details

### spec.appName

`string` · required

App name, unique across every app in the DigitalOcean account. 2-32
characters matching ^[a-z][a-z0-9-]{0,30}[a-z0-9]$ -- starts with a
letter, ends with a letter or digit (the API's own rule; it answers
"name in body should match ..." otherwise, and reports a taken name as
app_name_available: false on its validate-only POST /v2/apps/propose).
This is spec.name in the Terraform resource. Renaming updates the app in
place; the default <name>-<hash>.ondigitalocean.app hostname carries the
name, so the app's URL changes with it.

- rule: {"required":true,"string":{"minLen":"2","maxLen":"32","pattern":"^[a-z][a-z0-9-]{0,30}[a-z0-9]$"}}

### spec.region

`enum` · required

App Platform region group, for example nyc (never a droplet slug such
as nyc3 -- the API would store nyc and the plan would never settle).
Required: the API defaults to blr when omitted, which is rarely what a
manifest author means.

- rule: {"required":true}

Allowed values (use exactly as shown):

- `digital_ocean_app_region_unspecified`
- `ams` -- Amsterdam (ams3)
- `nyc` -- New York (nyc1, nyc3)
- `fra` -- Frankfurt (fra1)
- `sfo` -- San Francisco (sfo3)
- `sgp` -- Singapore (sgp1)
- `blr` -- Bangalore (blr1)
- `tor` -- Toronto (tor1)
- `lon` -- London (lon1)
- `syd` -- Sydney (syd1)
- `atl` -- Atlanta (atl1)
- `ric` -- Richmond (ric1)
- `mkc` -- Kansas City (mkc1)

### spec.services

`[]DigitalOceanAppService`

- rule: set exactly one source for this service: git, github, gitlab, bitbucket, or image
- rule: when autoscaling is set, leave instance_count unset - App Platform ignores a fixed count while autoscaling is on

### spec.services[].name

`string` · required

Component name: the API's rule is ^[a-z][a-z0-9-]{0,30}[a-z0-9]$ (2-32
chars, starts with a letter) and a violation rejects the whole app spec.

- rule: {"required":true,"string":{"minLen":"2","maxLen":"32","pattern":"^[a-z][a-z0-9-]{0,30}[a-z0-9]$"}}

### spec.services[].sourceDir

`string`

Working directory inside the repo for the build.

### spec.services[].git

[`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md)

Its fields are described once, on the [DigitalOceanAppGitSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) page.

### spec.services[].github

[`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md)

Its fields are described once, on the [DigitalOceanAppGithubSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) page.

### spec.services[].gitlab

[`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md)

Its fields are described once, on the [DigitalOceanAppGitlabSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) page.

### spec.services[].bitbucket

[`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md)

Its fields are described once, on the [DigitalOceanAppBitbucketSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) page.

### spec.services[].image

[`DigitalOceanAppImageSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppImageSource.md)

Its fields are described once, on the [DigitalOceanAppImageSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppImageSource.md) page.

- rule: set tag or digest, not both - App Platform treats them as mutually exclusive image pins
- rule: leave registry empty when registry_type is docr - DigitalOcean Container Registry does not take a registry hostname here

### spec.services[].environmentSlug

`string`

Runtime identifier App Platform auto-detects when omitted, for example
node-js or go.

### spec.services[].dockerfilePath

`string`

### spec.services[].buildCommand

`string`

### spec.services[].runCommand

`string`

### spec.services[].instanceSizeSlug

`string`

Instance size slug, for example basic-xxs, basic-s, professional-xs.
Current slugs are listed in the DigitalOcean App Platform docs; the
provider does not validate the value.

- default: `basic-xxs`

### spec.services[].instanceCount

`uint32`

Fixed instance count when autoscaling is off. Default 1.

- default: `1`

### spec.services[].httpPort

`uint32` · optional (explicit presence)

- rule: {"uint32":{"lte":65535,"gte":1}}

### spec.services[].internalPorts

`[]uint32`

### spec.services[].healthCheck

[`DigitalOceanAppHealthCheck`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppHealthCheck.md)

Its fields are described once, on the [DigitalOceanAppHealthCheck](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppHealthCheck.md) page.

### spec.services[].livenessHealthCheck

[`DigitalOceanAppHealthCheck`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppHealthCheck.md)

Liveness probe: a failing check restarts the container, where the
readiness health_check only gates traffic. Both provisioners deploy it.

Its fields are described once, on the [DigitalOceanAppHealthCheck](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppHealthCheck.md) page.

### spec.services[].autoscaling

[`DigitalOceanAppAutoscaling`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppAutoscaling.md)

Its fields are described once, on the [DigitalOceanAppAutoscaling](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppAutoscaling.md) page.

- rule: min_instance_count must be less than max_instance_count

### spec.services[].termination

[`DigitalOceanAppTermination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppTermination.md)

Its fields are described once, on the [DigitalOceanAppTermination](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppTermination.md) page.

### spec.services[].envs

[`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md)

Its fields are described once, on the [[]DigitalOceanAppEnvVar](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) page.

- rule: set either plaintext or secret for this environment variable - App Platform needs a value

### spec.services[].alerts

[`[]DigitalOceanAppComponentAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md)

Its fields are described once, on the [[]DigitalOceanAppComponentAlert](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md) page.

### spec.services[].logDestinations

[`[]DigitalOceanAppLogDestination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md)

Its fields are described once, on the [[]DigitalOceanAppLogDestination](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md) page.

- rule: set exactly one sink: papertrail, datadog, logtail, or open_search

### spec.workers

`[]DigitalOceanAppWorker`

- rule: set exactly one source for this worker: git, github, gitlab, bitbucket, or image
- rule: when autoscaling is set, leave instance_count unset - App Platform ignores a fixed count while autoscaling is on
- rule: drain_seconds is a service-only HTTP drain; workers only honor grace_period_seconds

### spec.workers[].name

`string` · required

Component name: the API's rule is ^[a-z][a-z0-9-]{0,30}[a-z0-9]$ (2-32
chars, starts with a letter) and a violation rejects the whole app spec.

- rule: {"required":true,"string":{"minLen":"2","maxLen":"32","pattern":"^[a-z][a-z0-9-]{0,30}[a-z0-9]$"}}

### spec.workers[].sourceDir

`string`

### spec.workers[].git

[`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md)

Its fields are described once, on the [DigitalOceanAppGitSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) page.

### spec.workers[].github

[`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md)

Its fields are described once, on the [DigitalOceanAppGithubSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) page.

### spec.workers[].gitlab

[`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md)

Its fields are described once, on the [DigitalOceanAppGitlabSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) page.

### spec.workers[].bitbucket

[`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md)

Its fields are described once, on the [DigitalOceanAppBitbucketSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) page.

### spec.workers[].image

[`DigitalOceanAppImageSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppImageSource.md)

Its fields are described once, on the [DigitalOceanAppImageSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppImageSource.md) page.

- rule: set tag or digest, not both - App Platform treats them as mutually exclusive image pins
- rule: leave registry empty when registry_type is docr - DigitalOcean Container Registry does not take a registry hostname here

### spec.workers[].environmentSlug

`string`

### spec.workers[].dockerfilePath

`string`

### spec.workers[].buildCommand

`string`

### spec.workers[].runCommand

`string`

### spec.workers[].instanceSizeSlug

`string`

- default: `basic-xxs`

### spec.workers[].instanceCount

`uint32`

- default: `1`

### spec.workers[].livenessHealthCheck

[`DigitalOceanAppHealthCheck`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppHealthCheck.md)

Liveness probe: a failing check restarts the container. Both provisioners
deploy it.

Its fields are described once, on the [DigitalOceanAppHealthCheck](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppHealthCheck.md) page.

### spec.workers[].autoscaling

[`DigitalOceanAppAutoscaling`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppAutoscaling.md)

Its fields are described once, on the [DigitalOceanAppAutoscaling](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppAutoscaling.md) page.

- rule: min_instance_count must be less than max_instance_count

### spec.workers[].termination

[`DigitalOceanAppTermination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppTermination.md)

Its fields are described once, on the [DigitalOceanAppTermination](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppTermination.md) page.

### spec.workers[].envs

[`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md)

Its fields are described once, on the [[]DigitalOceanAppEnvVar](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) page.

- rule: set either plaintext or secret for this environment variable - App Platform needs a value

### spec.workers[].alerts

[`[]DigitalOceanAppComponentAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md)

Its fields are described once, on the [[]DigitalOceanAppComponentAlert](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md) page.

### spec.workers[].logDestinations

[`[]DigitalOceanAppLogDestination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md)

Its fields are described once, on the [[]DigitalOceanAppLogDestination](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md) page.

- rule: set exactly one sink: papertrail, datadog, logtail, or open_search

### spec.jobs

`[]DigitalOceanAppJob`

- rule: set exactly one source for this job: git, github, gitlab, bitbucket, or image
- rule: drain_seconds is a service-only HTTP drain; jobs only honor grace_period_seconds

### spec.jobs[].name

`string` · required

Component name: the API's rule is ^[a-z][a-z0-9-]{0,30}[a-z0-9]$ (2-32
chars, starts with a letter) and a violation rejects the whole app spec.

- rule: {"required":true,"string":{"minLen":"2","maxLen":"32","pattern":"^[a-z][a-z0-9-]{0,30}[a-z0-9]$"}}

### spec.jobs[].sourceDir

`string`

### spec.jobs[].git

[`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md)

Its fields are described once, on the [DigitalOceanAppGitSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) page.

### spec.jobs[].github

[`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md)

Its fields are described once, on the [DigitalOceanAppGithubSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) page.

### spec.jobs[].gitlab

[`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md)

Its fields are described once, on the [DigitalOceanAppGitlabSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) page.

### spec.jobs[].bitbucket

[`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md)

Its fields are described once, on the [DigitalOceanAppBitbucketSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) page.

### spec.jobs[].image

[`DigitalOceanAppImageSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppImageSource.md)

Its fields are described once, on the [DigitalOceanAppImageSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppImageSource.md) page.

- rule: set tag or digest, not both - App Platform treats them as mutually exclusive image pins
- rule: leave registry empty when registry_type is docr - DigitalOcean Container Registry does not take a registry hostname here

### spec.jobs[].environmentSlug

`string`

### spec.jobs[].dockerfilePath

`string`

### spec.jobs[].buildCommand

`string`

### spec.jobs[].runCommand

`string`

### spec.jobs[].instanceSizeSlug

`string`

- default: `basic-xxs`

### spec.jobs[].instanceCount

`uint32`

- default: `1`

### spec.jobs[].kind

`enum`

Allowed values (use exactly as shown):

- `digital_ocean_app_job_kind_unspecified`
- `pre_deploy`
- `post_deploy`
- `failed_deploy`

### spec.jobs[].termination

[`DigitalOceanAppTermination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppTermination.md)

Its fields are described once, on the [DigitalOceanAppTermination](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppTermination.md) page.

### spec.jobs[].envs

[`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md)

Its fields are described once, on the [[]DigitalOceanAppEnvVar](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) page.

- rule: set either plaintext or secret for this environment variable - App Platform needs a value

### spec.jobs[].alerts

[`[]DigitalOceanAppComponentAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md)

Its fields are described once, on the [[]DigitalOceanAppComponentAlert](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md) page.

### spec.jobs[].logDestinations

[`[]DigitalOceanAppLogDestination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md)

Its fields are described once, on the [[]DigitalOceanAppLogDestination](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md) page.

- rule: set exactly one sink: papertrail, datadog, logtail, or open_search

### spec.staticSites

`[]DigitalOceanAppStaticSite`

- rule: set exactly one source for this static site: git, github, gitlab, or bitbucket

### spec.staticSites[].name

`string` · required

Component name: the API's rule is ^[a-z][a-z0-9-]{0,30}[a-z0-9]$ (2-32
chars, starts with a letter) and a violation rejects the whole app spec.

- rule: {"required":true,"string":{"minLen":"2","maxLen":"32","pattern":"^[a-z][a-z0-9-]{0,30}[a-z0-9]$"}}

### spec.staticSites[].sourceDir

`string`

### spec.staticSites[].git

[`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md)

Its fields are described once, on the [DigitalOceanAppGitSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) page.

### spec.staticSites[].github

[`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md)

Its fields are described once, on the [DigitalOceanAppGithubSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) page.

### spec.staticSites[].gitlab

[`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md)

Its fields are described once, on the [DigitalOceanAppGitlabSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) page.

### spec.staticSites[].bitbucket

[`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md)

Its fields are described once, on the [DigitalOceanAppBitbucketSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) page.

### spec.staticSites[].environmentSlug

`string`

### spec.staticSites[].dockerfilePath

`string`

### spec.staticSites[].buildCommand

`string`

### spec.staticSites[].outputDir

`string`

Directory of built assets. App Platform auto-scans _static, dist, and
public when omitted.

### spec.staticSites[].indexDocument

`string`

### spec.staticSites[].errorDocument

`string`

### spec.staticSites[].catchallDocument

`string`

### spec.staticSites[].envs

[`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md)

Its fields are described once, on the [[]DigitalOceanAppEnvVar](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) page.

- rule: set either plaintext or secret for this environment variable - App Platform needs a value

### spec.functions

`[]DigitalOceanAppFunctionComponent`

- rule: set exactly one source for this functions component: git, github, gitlab, or bitbucket

### spec.functions[].name

`string` · required

Component name: the API's rule is ^[a-z][a-z0-9-]{0,30}[a-z0-9]$ (2-32
chars, starts with a letter) and a violation rejects the whole app spec.

- rule: {"required":true,"string":{"minLen":"2","maxLen":"32","pattern":"^[a-z][a-z0-9-]{0,30}[a-z0-9]$"}}

### spec.functions[].sourceDir

`string`

Directory inside the repo that contains project.yml and the packages tree.

### spec.functions[].git

[`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md)

Its fields are described once, on the [DigitalOceanAppGitSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) page.

### spec.functions[].github

[`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md)

Its fields are described once, on the [DigitalOceanAppGithubSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) page.

### spec.functions[].gitlab

[`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md)

Its fields are described once, on the [DigitalOceanAppGitlabSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) page.

### spec.functions[].bitbucket

[`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md)

Its fields are described once, on the [DigitalOceanAppBitbucketSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) page.

### spec.functions[].envs

[`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md)

Its fields are described once, on the [[]DigitalOceanAppEnvVar](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) page.

- rule: set either plaintext or secret for this environment variable - App Platform needs a value

### spec.functions[].alerts

[`[]DigitalOceanAppComponentAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md)

Its fields are described once, on the [[]DigitalOceanAppComponentAlert](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md) page.

### spec.functions[].logDestinations

[`[]DigitalOceanAppLogDestination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md)

Its fields are described once, on the [[]DigitalOceanAppLogDestination](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md) page.

- rule: set exactly one sink: papertrail, datadog, logtail, or open_search

### spec.databases

[`[]DigitalOceanAppDatabase`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppDatabase.md)

Its fields are described once, on the [[]DigitalOceanAppDatabase](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppDatabase.md) page.

### spec.domains

[`[]DigitalOceanAppDomain`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppDomain.md)

Its fields are described once, on the [[]DigitalOceanAppDomain](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppDomain.md) page.

### spec.envs

[`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md)

Its fields are described once, on the [[]DigitalOceanAppEnvVar](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) page.

- rule: set either plaintext or secret for this environment variable - App Platform needs a value

### spec.alerts

[`[]DigitalOceanAppAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppAlert.md)

Its fields are described once, on the [[]DigitalOceanAppAlert](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppAlert.md) page.

### spec.ingress

[`DigitalOceanAppIngress`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppIngress.md)

Its fields are described once, on the [DigitalOceanAppIngress](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppIngress.md) page.

### spec.egress

`enum`

Allowed values (use exactly as shown):

- `digital_ocean_app_egress_type_unspecified`
- `autoassign`
- `dedicated_ip`

### spec.maintenance

[`DigitalOceanAppMaintenance`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppMaintenance.md)

Its fields are described once, on the [DigitalOceanAppMaintenance](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppMaintenance.md) page.

### spec.vpc

`string | valueFrom`

VPC the app's egress is placed in. Optional; both provisioners deploy it.

- references: DigitalOceanVpc (`status.outputs.vpc_id`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: DigitalOceanVpc, name: <that resource's name>, fieldPath: status.outputs.vpc_id}}

### spec.features

`[]string`

Feature flags App Platform accepts as free-form strings.

### spec.disableEdgeCache

`bool`

### spec.disableEmailObfuscation

`bool`

### spec.enhancedThreatControlEnabled

`bool`

### spec.projectId

`string | valueFrom`

(Optional) The project the app is created in. Reference a
DigitalOceanProject resource (the default wiring resolves its
project_id output) or pass a literal project UUID. When unset, the app
lands in the account's default project. Create-only: the provider marks
project_id ForceNew, so changing it destroys and recreates the app (new
UUID, new default hostname).

- references: DigitalOceanProject (`status.outputs.project_id`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: DigitalOceanProject, name: <that resource's name>, fieldPath: status.outputs.project_id}}

## Validation Rules

- `app_has_a_component`: add at least one component: a service, worker, job, static site, or function - an empty app cannot deploy

## Outputs

Reference an output from another manifest as `valueFrom: {kind: DigitalOceanApp, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.app_id` | `string` | App UUID. Used to import the digitalocean_app resource. |
| `status.outputs.default_hostname` | `string` | Default ondigitalocean.app hostname assigned by the platform. |
| `status.outputs.live_url` | `string` | Public URL, including https://. This is a custom domain when one is configured as PRIMARY, otherwise the default hostname. |
| `status.outputs.live_domain` | `string` | Live domain hostname without scheme. |
| `status.outputs.active_deployment_id` | `string` | UUID of the currently live deployment. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.databases[].clusterName` | DigitalOceanDatabaseCluster | `spec.cluster_name` |
| `spec.domains[].zone` | DigitalOceanDnsZone | `status.outputs.zone_name` |
| `spec.vpc` | DigitalOceanVpc | `status.outputs.vpc_id` |
| `spec.projectId` | DigitalOceanProject | `status.outputs.project_id` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| DigitalOceanDatabaseFirewall | `spec.appIds` | `status.outputs.app_id` |

## See Also

- [Overview](../README.md)
