# DigitalOceanFunction

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `digital-ocean.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

DigitalOceanFunctionSpec deploys serverless functions as an App Platform
app with a single functions component. The provider has no standalone
Functions resource; both engines create digitalocean_app.

Runtime, memory, timeout, entrypoint, and schedules are NOT on this spec.
They live in the repo's project.yml (inside source_directory), which App
Platform reads at deploy time. Putting those knobs on the spec would
silently do nothing.

## Example

```yaml
# DigitalOcean Function -- examples
#
# DigitalOceanFunction deploys serverless functions as an App Platform
# app with a single functions component. There is no standalone
# Functions resource; both engines create digitalocean_app.
#
# Runtime, memory, timeout, entrypoint, and schedules live in the
# repo's project.yml. App Platform reads it from sourceDirectory, or
# from the repository root when sourceDirectory is unset (this sample).
# Putting those knobs on this spec would silently do nothing.
#
# appName is the App Platform app's own name: 2-32 characters, starts
# with a letter, unique across every app in the DigitalOcean account.
#
# Usage:
#   planton apply -f manifest.yaml

apiVersion: digital-ocean.planton.dev/v1alpha1
kind: DigitalOceanFunction
metadata:
  name: hello
spec:
  appName: hello-fn
  functionName: hello
  region: nyc
  git:
    repoCloneUrl: https://github.com/digitalocean/sample-functions-nodejs-helloworld.git
    branch: master
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.functionName` | `string` | yes |  |  |
| `spec.region` | `enum` | yes |  |  |
| `spec.git` | [`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) |  |  |  |
| `spec.github` | [`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) |  |  |  |
| `spec.gitlab` | [`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) |  |  |  |
| `spec.bitbucket` | [`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) |  |  |  |
| `spec.sourceDirectory` | `string` |  |  |  |
| `spec.envs` | [`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) |  |  |  |
| `spec.alerts` | [`[]DigitalOceanAppComponentAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md) |  |  |  |
| `spec.logDestinations` | [`[]DigitalOceanAppLogDestination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md) |  |  |  |
| `spec.projectId` | `string \| valueFrom` |  |  | DigitalOceanProject (`status.outputs.project_id`) |
| `spec.appName` | `string` | yes |  |  |

## Field Details

### spec.functionName

`string` · required

Functions component name inside the app. The App Platform API enforces
^[a-z][a-z0-9-]{0,30}[a-z0-9]$ on every component name (2-32 chars,
starts with a letter, ends with a letter or digit) and rejects the
whole app spec otherwise, so the same rule is enforced here.

- rule: {"required":true,"string":{"minLen":"2","maxLen":"32","pattern":"^[a-z][a-z0-9-]{0,30}[a-z0-9]$"}}

### spec.region

`enum` · required

App Platform region group, for example nyc (never a droplet slug such
as nyc3 -- the API would store nyc and the plan would never settle).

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

### spec.git

[`DigitalOceanAppGitSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md)

Its fields are described once, on the [DigitalOceanAppGitSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitSource.md) page.

### spec.github

[`DigitalOceanAppGithubSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md)

Its fields are described once, on the [DigitalOceanAppGithubSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGithubSource.md) page.

### spec.gitlab

[`DigitalOceanAppGitlabSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md)

Its fields are described once, on the [DigitalOceanAppGitlabSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppGitlabSource.md) page.

### spec.bitbucket

[`DigitalOceanAppBitbucketSource`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md)

Its fields are described once, on the [DigitalOceanAppBitbucketSource](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppBitbucketSource.md) page.

### spec.sourceDirectory

`string`

Directory inside the repo that contains project.yml (App Platform reads
runtime, memory, timeout, and schedules from it). Leave unset when
project.yml is at the repository root -- DigitalOcean's own hello-world
sample is laid out that way. Set it only when project.yml lives in a
subdirectory, for example functions/api. A wrong directory fails the
App Platform build minutes into the deploy, never at validation.

### spec.envs

[`[]DigitalOceanAppEnvVar`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md)

Its fields are described once, on the [[]DigitalOceanAppEnvVar](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppEnvVar.md) page.

- rule: set either plaintext or secret for this environment variable - App Platform needs a value

### spec.alerts

[`[]DigitalOceanAppComponentAlert`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md)

Its fields are described once, on the [[]DigitalOceanAppComponentAlert](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppComponentAlert.md) page.

### spec.logDestinations

[`[]DigitalOceanAppLogDestination`](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md)

Its fields are described once, on the [[]DigitalOceanAppLogDestination](../../../_docs/types/dev.planton.digitalocean.DigitalOceanAppLogDestination.md) page.

- rule: set exactly one sink: papertrail, datadog, logtail, or open_search

### spec.projectId

`string | valueFrom`

(Optional) The project the functions app is created in. Reference a
DigitalOceanProject resource (the default wiring resolves its
project_id output) or pass a literal project UUID. When unset, the app
lands in the account's default project. Create-only: the provider marks
project_id ForceNew, so changing it destroys and recreates the app.

- references: DigitalOceanProject (`status.outputs.project_id`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: DigitalOceanProject, name: <that resource's name>, fieldPath: status.outputs.project_id}}

### spec.appName

`string` · required

Name of the App Platform app that hosts the functions component. This is
spec.name on digitalocean_app: 2-32 chars, ^[a-z][a-z0-9-]{0,30}[a-z0-9]$,
and unique across every app in the DigitalOcean account (the API answers
"name in body should be at most 32 chars long" / "app_name_available:
false" otherwise). It is a spec field, never derived from metadata.name,
because Planton names are longer than 32 chars and unique only within an
org/env. Renaming updates the app in place; the default
<name>-<hash>.ondigitalocean.app hostname carries the name, so the URL
changes with it.

- rule: {"required":true,"string":{"minLen":"2","maxLen":"32","pattern":"^[a-z][a-z0-9-]{0,30}[a-z0-9]$"}}

## Validation Rules

- `function_one_source`: set exactly one source: git, github, gitlab, or bitbucket. Use git with a public clone URL when the DigitalOcean account has no linked GitHub/GitLab/Bitbucket connection

## Outputs

Reference an output from another manifest as `valueFrom: {kind: DigitalOceanFunction, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.function_id` | `string` | App Platform app UUID that hosts the functions component. Used to import the digitalocean_app resource. |
| `status.outputs.https_endpoint` | `string` | Public HTTPS URL of the app (the functions HTTP endpoint). |
| `status.outputs.default_hostname` | `string` | Default ondigitalocean.app hostname assigned by the platform. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.projectId` | DigitalOceanProject | `status.outputs.project_id` |

## See Also

- [Overview](../README.md)
