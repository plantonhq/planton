# Cloudflare Pulumi SDK, one package per resource

Every Cloudflare Pulumi module imports this SDK instead of `github.com/pulumi/pulumi-cloudflare/sdk/v6/go/cloudflare`. It is the same SDK, packaged differently: one Go package per Cloudflare resource.

## Why it exists

The Cloudflare provider publishes all of its resources in a single Pulumi module, so the official Go SDK is one Go package of more than 600,000 lines. Go compiles a package as one unit. Compiling that one takes 12 to 15 GB of memory and most of a minute, which crashes 16 GB CI runners and stalls laptops. Its init-time type registrations also keep every type in every binary, so a module that manages one DNS record shipped the whole SDK.

Here a module compiles only the packages of the resources it uses. A Cloudflare module builds in under 2 GB, most in under 1 GB, and its binary is less than half the size.

## What stays the same

- **The resources Pulumi records.** Every resource type token (`cloudflare:index/dnsRecord:DnsRecord`), function token and module registration is the provider's own. Stacks created with the official SDK read and update unchanged.
- **The provider plugin.** The SDK asks for the same `pulumi-resource-cloudflare` version the official SDK of that release does.
- **The Go API.** Every exported name is the official SDK's, so `cloudflare.NewDnsRecord(...)` becomes `dnsrecord.NewDnsRecord(...)`, with the same arguments and outputs.

## Layout

| Package | Holds |
|---|---|
| `cloudflaresdk` | The provider resource (`NewProvider`, `ProviderArgs`) |
| `<resource>` (`dnsrecord`, `zone`, `workersscript`, ...) | The resource, its types, and the functions that read it (`getDnsRecord`, `getDnsRecords`) |
| `shared` | The few types several resources use |
| `functions` | The functions that read no single resource |
| `config` | The provider's configuration keys |

A package is the resource's name in lower case. To find the package for a name from the official SDK, search this directory for its declaration: `grep -rl "^func NewDnsRecord(" .`.

When a package name collides with a variable in your code (`zone`, `ruleset`), import it under an alias: `cfzone "github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/zone"`.

## Regenerating it

Everything here except this README, the `Makefile` and the `BUILD.bazel` files is generated. Never edit it by hand.

```bash
make build   # in this directory; needs the Pulumi CLI version the Makefile pins
```

`tools/pulumisdksplit` fetches the provider's published schema (`pulumi package get-schema`), gives each resource its own module, runs Pulumi's own Go generator (`pulumi package gen-sdk`), and restores the provider's real tokens. It also generates the SDK whole, the way the official SDK is generated, and refuses to write anything unless the split SDK has the same tokens, the same module registrations and the same exported names.

**Moving to a new provider release:** set `cloudflare_provider_version` in the `Makefile` to the pulumi-cloudflare release that bridges the Terraform provider the OpenTofu modules lock, run `make build`, then `bazel run //:gazelle` from the repository root. Build and test the Cloudflare modules (`go build ./catalog/cloudflare/...`) and run their live lanes on the Pulumi engine.

## When this goes away

Upstream knows: [pulumi/pulumi-cloudflare#1652](https://github.com/pulumi/pulumi-cloudflare/issues/1652). When the official SDK ships per-resource packages, the Cloudflare modules move to them and this directory and `tools/pulumisdksplit` are deleted.
