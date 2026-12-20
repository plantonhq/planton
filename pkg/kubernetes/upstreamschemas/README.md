# Upstream definitions store

`definitions/` holds the upstream documents Kubernetes catalog kinds are measured against: the CustomResourceDefinitions their custom resources must validate against, the values (and values schema) of the Helm charts they install, and the OpenAPI Kubernetes publishes for its own core/v1 types, which the catalog's shared types are measured against. Each document is committed once, and every check reads the same file.

## What a stored document looks like

Every file is upstream's own document, byte for byte, under a comment header. The first two lines are read by machines:

```yaml
# upstream: chart:https://percona.github.io/percona-helm-charts/psmdb-operator@1.22.0
# document: values
```

`# upstream:` is the pin: the exact release the document came from. `# document:` is its type: `crd`, `values`, `values-schema` or `openapi`. The comment lines after them are for people: where the document came from and how to replace it. The file name is for people and diffs; the store reads identity from the header and, for a CRD, from its `spec.group` and `spec.names.kind`.

## Pin forms

| Form | Example | Meaning |
|---|---|---|
| `chart:<repository>/<chart>@<version>` | `chart:oci://ghcr.io/example/charts/thing@2.0.1` | A Helm chart at an exact version: its values, values schema and CRDs. |
| `bundle:<url-template>@<version>` | `bundle:https://github.com/kubernetes-sigs/agent-sandbox/releases/download/{{version}}/sandbox.yaml@v1.0.7` | A document published at a URL that names the release: CRDs published as release manifests, or Kubernetes' own OpenAPI (`openapi`); `{{version}}` marks where the version goes. |
| `served:<platform>@<version>` | `served:gke@1.36.4-gke.2046002` | A definition a platform serves from its API server and publishes nowhere else. |

The grammar is in `pin.go`.

## Who reads it

- `pkg/providerparity`'s Kubernetes lane accounts every Kubernetes kind's spec against the definition its module installs, leaf by leaf, measures the catalog's shared types against Kubernetes' own OpenAPI, and refuses a definition no check uses.
- `pkg/kubernetes/manifestprojection` holds each projection kind to its CRD type for type, and validates the kind's rendered examples against the served schema.

Both read the files from the tree (`//pkg/kubernetes/upstreamschemas:definitions` under Bazel); nothing embeds them.

## Adding or replacing a document

- **Chart and bundle pins:** run `make generate-kubernetes-schemas`. It reads the pins the catalog's modules install, fetches each release and writes its documents with their headers: every chart's values, and every projection kind's definition the store already holds. Never edit those files by hand; move the module's pin and regenerate.
- **Kubernetes' own API** (`openapi/kubernetes-core-v1@<version>.yaml`): written by the same run, at the release `catalog/kubernetes/shared-types-parity.yaml` names (`kubernetesApi`). Move that line and regenerate; the shared types' findings are then the move's work list.
- **A projection kind's definition** is added once the kind's spec mirrors it: `make generate-kubernetes-schemas KIND=<Kind>`. From then on the mirror tests hold the kind type for type, and the parity check holds it leaf for leaf. The run lists every projection kind whose definition is not stored yet.
- **Served pins:** capture the definition from a cluster at the platform version, by the command the file's header records, keep only `apiVersion`, `kind`, `metadata.name` and `spec`, and write it as YAML under a header naming the new version.

A new projection kind commits its CRD here with its header; the parity check then measures its leaf coverage and the mirror test its types.
