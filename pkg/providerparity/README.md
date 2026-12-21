# providerparity

Measures the catalog against the upstream surface each kind deploys
through, and holds every difference to a recorded decision. It does so in
one of two lanes, chosen per provider (`LaneOf`, `enrollment.go`):

- **The Terraform lane**, for every cloud provider: what the pinned
  Terraform provider can configure versus what the catalog's kinds expose
  and consume.
- **The sources lane**, for Kubernetes: each kind against the upstream
  definitions its own module installs -- the values of every Helm chart it
  installs, and, for a projection kind, the CustomResourceDefinition of the
  custom resource it mirrors. Kubernetes has no canonical provider schema,
  so what a kind must cover is what it installs.

Both lanes share one accounting, one judgment file per kind, one baseline
and one CI gate; they differ only in where the measured surface comes from.

**This is provider parity, not cross-engine parity.** Cross-engine parity
(`pkg/iac/MODULE_PARITY.md`, `PARITY-EXCEPTION:` comments, the kind
audit's parity focus) is one kind's Terraform and Pulumi modules
implementing the same contract identically. Provider parity — this package —
is the catalog covering the full configurable surface of what it deploys,
with every omission recorded as a decision.

## Design: the Terraform lane

Detection is fully mechanical; judgment is recorded once, where tooling
reads it. In the Terraform lane, three independent censuses feed the
measurement:

1. **The provider describes itself.** `schemas/` holds one committed,
   distilled `providers schema -json` artifact per provider at the exact
   release its pin resolves to (produced by `distiller/`, refreshed via
   `make generate-provider-schemas`). No provider source parsing. Parity is
   always declared against a **named version** — the pin — never against
   "latest"; that is what makes a freshness promise well-defined. Bumping a
   pin replaces the artifact, and the resulting check failures are the
   migration work list.
2. **The contract side comes from descriptors.** `spec_census.go` walks the
   kind registry via `pkg/catalogkindreflect` and enumerates every spec leaf field —
   the same walk shape as `pkg/secretcoverage` (StringValueOrRef as one
   leaf, map/list handling, recursion guard). Text/regex counting of protos
   undercounts nested specs and is banned for parity numbers.
3. **The consumption side comes from the modules.** `module_census.go` scans
   **every** `*.tf` file of each kind's `iac/tf/` module for resource
   declarations and provider pins — never `main.tf` alone, because modules
   may split resources across sibling files and a partial scan undercounts
   silently. It also HCL-parses each `provider "<name>" {}` block's body
   (real parsing, not regex — the bodies nest) so arguments a module sets on
   its own provider are census facts the provider-block accounting can hold
   to judgment.

`report.go` joins the three into the single aggregation every consumer
renders from (CLI output, CI gate, the public parity report generator), so
numbers can never disagree between surfaces.

## Total accounting

On top of the measurement sits the judgment layer: the accounting
(`accounting.go`) that makes silence impossible in both directions.

**Depth (per kind).** Every configurable, non-deprecated argument of every
consumed resource must be exact-matched to a spec field, mapped by the
kind's manifest, or excluded there with a reason; and — the reverse
direction — every spec leaf field must reach a provider argument or carry a
recorded exclusion. The reverse check is what catches reverse drift: a spec
field the pinned provider no longer serves. The matcher carries **zero name
heuristics** — an argument either matches its derived spec path exactly or
its divergence is recorded — because any clever normalization would
eventually false-match and silently overclaim, the one failure mode a
parity instrument must make impossible. Two argument classes sit outside
accounting by standing rule: Terraform's own machinery (`id`, `timeouts.*`
— the tool's surface, not the resource's) and schema-deprecated arguments.

**What an argument is.** Every leaf setting, at any depth. A provider
declares structured configuration in three shapes, and the census walks all
three the same way: nested blocks (`block_types`), the Terraform plugin
framework's nested attributes (`nested_type`, which Cloudflare and Stripe
use almost everywhere), and attributes typed as an object or a list, set or
map of objects. A child appears in the path without an index or key
(`rules.action_parameters.id`), the same way the spec census walks repeated
and map fields. A computed child is an output and is skipped; a structured
attribute whose children are all computed stays one leaf. A presence flag is
one leaf on both sides: a nested block with nothing configurable inside
(`pubsub_wrapper {}`) in the provider census, and a message with no fields
(an Access rule's `everyone: {}`) in the spec census.

Two consequences shape every manifest:

- **A mapping names the leaf it governs, never a parent standing in for its
  children.** `derive` keeps the rest of the path below a mapped prefix, so
  a parent mapped once per spec leaf derives `spec.x.hostname.hostname` and
  matches nothing. Write one subtree mapping where the proto mirrors the
  provider below it (`config` -> `spec.associations`) plus an exact mapping
  for each renamed child (`config.cert_id` ->
  `spec.associations.certificate_id`).
- **A judgment that governs nothing is stale.** A mapping whose every
  argument a longer mapping or an exclusion takes, and a `specExclusions`
  entry on a field a provider argument reaches, are findings: each would
  tell the next reader something false.

**The per-kind manifest** (`catalog/<provider>/<kind>/iac/provider-parity.yaml`,
beside `import-map.yaml`; file presence IS enrollment, no allowlist):

```yaml
resources:
  google_storage_bucket:
    mappings:                       # renames and subtree mappings; exact
      - spec: spec.bucket_name      # matching resumes below a mapped
        arg: name                   # subtree, so entries stay
      - spec: spec.lifecycle_rules  # O(divergences), never O(fields)
        arg: lifecycle_rule
    exclusions:                     # deliberately unmodeled, reason mandatory;
      - arg: lifecycle_rule.condition.send_age_if_zero
        reason: derived by the module from the optional field's presence
      - arg: legacy_inline_block    # an exclusion may name a block: one
        reason: fixed by the module # judgment covers its whole subtree
  google_storage_bucket_iam_member:
    specRoot: spec.iam_members      # secondary resource: the spec subtree
    exclusions:                     # that instantiates it
      - arg: bucket
        reason: wired by the module to the bucket it creates
  google_project_service:
    internal: API enablement plumbing -- arguments are module decisions
  azapi_resource:                   # externally specified: the kind's primary
    external: >-                    # surface lives outside every loaded schema
      raw-ARM surface at a pinned type@api-version, admitted by recorded
      decision (name the pin and the tracking issue here)
specExclusions:                     # spec fields with no provider counterpart
  - field: spec.platform_only
    reason: platform-level concept
```

Spec references use the census's `spec.`-rooted proto-name dot paths (the
same path grammar as `pkg/secretcoverage`). Mappings are many-to-many in
both directions: one spec map field may be realized by several arguments
(the name/value idiom — record one mapping per argument), and one
map-typed argument may realize several spec fields (the FAN-IN idiom —
record one mapping per spec field on the same arg; the argument counts
once, every mapped field is covered in reverse). Manifest entries
referencing surface that no longer exists (after a pin bump or spec
change) are findings, not warnings — after a pin bump those failures ARE
the migration work list. Malformed manifests fail hard at load: judgment
half-read is worse than judgment absent.

**Externally specified resources.** `external` is `internal`'s mirror: where
internal says "module plumbing below the spec", external says "the kind's
primary surface, whose contract is pinned OUTSIDE every loaded provider
schema" — a raw-API resource (e.g. azapi's `azapi_resource`) admitted per
kind by a recorded decision naming an exact `type@api-version`. No argument
walk is possible (there is no schema to walk), and a kind consuming only
external/internal resources runs no reverse spec walk either: its spec's
depth is accounted against the external contract, where the admission
records it. The judgment ratchets toward native support: the moment a
loaded schema serves the resource at the pin, the external entry becomes a
staleness finding — the exit-to-native migration's mechanical reminder. A
kind mixing schema-served and external resources keeps the reverse walk;
its external-fed spec fields carry `specExclusions` naming the external
resource.

**Secondary-channel admissions.** Some providers publish capability in a
second channel beside the canonical one -- Google's `google-beta` carries
pre-GA resources, whole product families for years (Firebase's core
resources). The baseline stays the yardstick: a resource the GA schema
serves is accounted against GA, always. A resource only the channel serves
is accounted against the channel's schema exactly when the admission list
admits it for the consuming kind (`admissions/<channel>.yaml`: resource,
kind, reason, and the path where its promotion to GA is watched) AND the
module attaches it through the channel's provider (`provider = google-beta`
on the resource block, which the module census records). Every other
combination is a finding: an unadmitted channel resource, an admitted
resource the module does not attach, a channel attachment on a resource GA
serves. Admissions ratchet like external judgments: the day the GA schema
serves the resource, the entry is a stale admission and the module moves
back to the baseline provider. An admitted channel's own `provider` block
is judged under the same provider-block accounting as the baseline's --
the channel never bypasses a rule the baseline is held to.

**The provider block (per provider).** The same total-accounting rule covers
the provider's OWN configuration block — credentials, the role-assumption
chain, default tags, per-service endpoint overrides, retry tuning. The
schema artifacts carry the provider block (`Schema.ProviderConfig`), the
contract side is the provider-config proto censused from descriptors
(`provider_config_census.go`, paths rooted `config.`), and the judgment
lives in a provider-level manifest —
`catalog/<provider>/provider-config-parity.yaml`, file presence IS
enrollment (`provider_config_manifest.go`):

```yaml
mappings:                     # renames; exact matching resumes below a
  - config: config.api_token  # mapped subtree; collapse folds a per-service
    arg: token                # block onto one map leaf (aws endpoints)
exclusions:                   # not expressible by decision, reason mandatory
  - arg: insecure
    reason: disabling TLS verification is never offered
exclusionPatterns:            # an argument CLASS by regex -- one judgment for
  - pattern: _custom_endpoint$  # a family the provider stamps per service
    reason: per-service endpoint overrides join with demand
moduleOwned:                  # set inside module provider blocks by judgment
  - arg: user_project_override
    reason: quota-project attribution, owned by the consuming kinds' modules
configExclusions:             # config fields with no provider-block twin
  - field: config.account_id
    reason: platform identity concept, validated control-plane-side
```

Both directions hold, and a third does too: the module census HCL-parses
every module's `provider "<name>" {}` body, and every argument found set
there must carry recorded judgment (`moduleOwned`, a mapping the wiring
carries through, or an exclusion) — a behavior flag hand-placed in a module
can never be an invisible leak. Findings ride the shared baseline under the
`provider:<cloud>` key class.

**Breadth (per GA resource).** Every GA resource carries exactly one
disposition (secondary-channel resources are outside breadth: their record
is the admission list, and a channel resource no kind admits is simply not
offered). Three classes are computed — `modeled` (the module census proves
consumption), `iam-covered` (an `*_iam_member/binding/policy` triplet one of
whose forms a module consumes: the catalog grants on that resource
additively, through a kind's `iam_members` field or a standalone grant kind,
and the authoritative binding and policy forms are deliberately not
modeled), and `iam-uncovered` (a triplet no module consumes in any form: no
kind grants on that resource per resource yet) — plus schema-flagged
deprecations. The rest is recorded judgment in the
dispositions ledger (`dispositions/<schema>.yaml`): `composed`,
`model-planned`, `deferred`, and doc-level `excluded-deprecated`, reason
mandatory. Computed classes always win: a ledger entry shadowed by one
(the resource became consumed, matches the IAM pattern, or is
schema-flagged deprecated) is a staleness finding — recorded judgment that
duplicates derived judgment is judgment nobody re-evaluates.

**The gate.** Findings group by kind/resource into the burn-down baseline
(`baseline.yaml`, the `pkg/anatomy` / `pkg/secretcoverage` shape): new
findings fail, fixed-but-still-listed entries fail, the list only ever
shrinks truthfully. The baseline holds only what has not been judged YET —
the permanent record lives in the manifests and the ledger. CI lane:
`.github/workflows/lint.provider-parity.yaml`.

## Kubernetes: the sources lane

Kubernetes has no provider schema to hold a kind to. A Kubernetes kind
deploys a Helm chart, or a custom resource another kind's chart installs,
so what it must cover is the upstream definition its own module installs.
The sources lane measures exactly that, and from the census on it is the
Terraform lane: `BuildSourcesAccounting` (`kubernetes_accounting.go`) hands
the upstream definitions to the same per-kind walk (`accountKind`), in both
directions, with every staleness rule, as if they were provider resources.

**The source census** (`kubernetes_sources.go`) reads, from each module,
what it installs. It is real HCL evaluation, never text matching:
`var.spec` is the spec as the module receives it when the author sets
nothing (the platform's proto defaults, then the module's own `optional()`
defaults), and the module's locals are evaluated in order. Four places
name a source:

- every `resource "helm_release"` block: its repository, chart and version,
  one chart pin per release;
- `local.helm_crds_args`: the chart or release bundle a module derives its
  CRDs from;
- a projection kind's registry entry (`kubernetes_manifest_projection`):
  the custom resource it mirrors, installed by its prerequisite kind;
- every typed resource that applies a built-in workload object
  (`kubernetes_deployment_v1`, `kubernetes_stateful_set_v1`,
  `kubernetes_daemon_set_v1`, `kubernetes_job_v1`, `kubernetes_cron_job_v1`):
  the object, measured against its spec (`DeploymentSpec`, `JobSpec`) in the
  API Kubernetes publishes (`kubernetes_api.go`). It is keyed
  `api:<apiVersion>/<Kind>` (`api:apps/v1/Deployment`), or `api:<label>`
  when a module applies two objects of one kind. Every one a module applies
  is measured, helpers included, as the Terraform lane accounts every
  resource a module consumes: a helper whose settings the module fixes is
  judged `internal`, with its reason.

An argument that does not evaluate to a known string is recorded with the
expression and the reason, never guessed.

**The definitions** come from one committed store,
`pkg/kubernetes/upstreamschemas/definitions` (its README has the file
format and the pin grammar). `upstream_definitions.go` reads each document
into the same `Block` model the Terraform lane walks, so a leaf means the
same thing in both lanes:

- A chart's values: its `values.schema.json` when the chart ships one,
  walked as a JSON schema; otherwise its `values.yaml`, walked by its own
  shape.
- A CustomResourceDefinition: the `spec` of its storage version, walked as
  OpenAPI. `metadata` and `status` are never configuration.
- An object with properties is walked; an array or map of such objects is a
  nested block with no index or key in the path. Everything else is one
  leaf: a scalar, a list of scalars, an int-or-string, an object with no
  declared properties, and in a `values.yaml` a `null`, `{}` or `[]`.

**Matching is exact on JSON keys.** An upstream definition names its
settings by the JSON keys the module writes (`affinity`, `podAnnotations`),
not by proto field names. So the spec census (`kubernetes_spec_census.go`)
records each spec leaf twice: in proto paths and in the JSON keys the module
writes upstream, honoring the projection markers
(`kubernetes_list_valued_map`, `kubernetes_map_valued_map`,
`kubernetes_int_or_string`). Matching uses the JSON spelling, with zero name
heuristics, the same rule as the Terraform lane. Manifests stay written in
proto paths, as everywhere else; each judgment is translated to JSON before
it is applied, and uncovered spec fields are reported in proto paths. A
projection kind's envelope (the object's name, namespace reference, labels
and annotations) and `manifest_only` fields have no upstream counterpart by
construction.

**Keys.** Each source is one entry under `resources:` in the kind's
`iac/provider-parity.yaml`, the same file and grammar as the Terraform
lane, keyed by source:

```yaml
resources:
  values:example-operator:            # a chart's values: values:<chart>, or
    mappings:                         # values:<release label> when the module
      - spec: spec.container.resources  # installs one chart twice
        arg: resources
    moduleOwned:                      # set by the module on every install
      - arg: fullnameOverride
        reason: the release name, derived by the module from the kind's name
      - arg: rbac.create
        reason: the operator cannot run without its RBAC, so it is always true
    exclusions:                       # deprecated or superseded surface only
      - arg: legacyWebhook
        reason: deprecated upstream, superseded by webhook
  crd:example.com/Widget:             # a mirrored custom resource
    moduleOwned:
      - arg: crVersion
        reason: derived by the module from the operator version it installs
  release:helm_release:               # a release whose chart is the user's
    external: >-                      # choice: no upstream can be named
      the chart is the user's choice; the spec passes its values through
specExclusions:
  - field: spec.namespace
    reason: where the module installs, not a chart setting
```

**`moduleOwned`** is a disposition of its own, beside mappings and
exclusions. A module-owned setting IS configured: the module sets it itself,
on every install (a release-identity value like `fullnameOverride`, a switch
the install needs one way like `rbac.create`, a field the module derives).
The reason says what the module sets and why the user never needs to. An
exclusion says a setting is deliberately not offered, and is kept for
deprecated or superseded surface. Like an exclusion, a module-owned entry
may name a subtree.

**The store and its distiller.** `make generate-kubernetes-schemas`
(`kubernetesdistiller/`) refreshes every stored definition: it writes each
chart's values (and values schema) at the version its module installs, so
the store holds exactly the releases the catalog deploys, and moving a
module's pin replaces the older files. A projection kind's CRD is added
deliberately, once its spec mirrors it:
`make generate-kubernetes-schemas KIND=<Kind>`. Adding it is the moment the
kind is held to it, here and by `pkg/kubernetes/manifestprojection`'s
mirror tests, which read the same store and hold type for type, required
presence, spec fields the cluster would prune, and served-schema validation
of the kind's examples. Coverage -- a setting the definition serves and the
spec does not model -- belongs to this check alone, so a deliberate
omission (a deprecated or superseded field upstream still serves) is
recorded once, as an `exclusions` entry under the kind's
`crd:<group>/<Kind>` key. A served definition (one only a platform serves,
like GKE's ComputeClass) is captured from a cluster by hand, by the command
its header records; the distiller keeps it as it is.

**Findings.** Beside the accounting's own (unaccounted settings, uncovered
spec fields, stale judgments), the lane has four, each keyed `kind:<Kind>`
except the last. A projection kind measured against its own stored
definition is keyed `projection:<Kind>` instead, and the gate never accepts
that key from the baseline (`ProjectionKeyPrefix`): its spec mirrors the
definition, so a field a newer definition adds is modeled, or recorded as
an exclusion, in the change that stores it.

- **not measured:** the kind's module installs nothing the census can name.
  The reason says what would make it measurable: a kind whose module
  applies only built-in objects other than the workload objects (a Service,
  a ConfigMap) waits for those objects' Kubernetes API to be measured; a
  kind that installs the definitions other kinds mirror is measured where
  those are used.
- **missing definition:** the module installs a pin the store does not
  hold. Run `make generate-kubernetes-schemas`, or add the CRD with
  `KIND=<Kind>`.
- **stale pin:** the store holds the upstream at another version than the
  module installs. After a chart bump these are the migration work list.
- **unused definition** (`definition:<pin>`): a stored document no kind is
  measured against. Nothing is pinned ahead of the kind that uses it.

The shared baseline holds one `kind:<Kind>` line for each Kubernetes kind
not yet at total accounting (never a projection kind whose definition is
stored), and one `type:<Message>` line for each shared
type with gaps (below). A gap that needs only a judgment is recorded as
that judgment in the kind's manifest, never baselined.

### Number-or-name fields

Kubernetes takes a number or a name in an IntOrString (a port, a rollout's
`maxUnavailable`). A spec field one reaches must carry
`(dev.planton.shared.options.kubernetes_int_or_string) = true`: the manifest
loaders then take the number Kubernetes takes there, and every projection
writes the value as Kubernetes reads it. The lane reads an IntOrString from
a CRD's `x-kubernetes-int-or-string` and from Kubernetes' own API
(`format: int-or-string`), and reports a matched field without the marker as
`UnmarkedIntOrString`. A Quantity, which a CRD spells as an int-or-string
carrying the Quantity grammar in `pattern`, is not one. A chart with no
values schema declares no types, so its fields are outside the check.

### Shared types and delegation

A chart declares Kubernetes' own types as opaque values (`affinity: {}`,
`tolerations: []`) or spells out an example (`resources: {limits: {cpu:
100m}}`). Neither says what the value may hold; Kubernetes does. A kind
that models such a value with a **shared type** is not measured key by key
against the chart. The chart's setting and the spec subtree under the field
are **delegated** to the type, and the type is measured once, both
directions, through the same `accountKind` walk, against the OpenAPI
Kubernetes publishes (`shared_types.go`, `openapi_definitions.go`).

- **Which messages are shared types.** The exact library,
  `catalog/kubernetes/core_v1_api.proto`, declares itself: every
  `KubernetesCoreV1Api<X>` is core/v1's `<X>`, or meta/v1's where core/v1
  has none (a test holds each name to exactly one schema). The naming
  contract lives in `pkg/iac/specprojection` (`IsKubernetesAPIMessage`),
  which renders those messages as Kubernetes writes them in every kind, so
  what is measured here is what every module receives. A curated
  message is one only once `catalog/kubernetes/shared-types-parity.yaml`
  declares it, with the type it realizes and its judgment (`mappings`,
  `specExclusions`, and `exclusions` for a key Kubernetes itself refuses
  where the message is used, written relative to the message and the
  type). A context that serves a narrower or wider shape than the library
  gets its own curated message rather than a library change: the workload
  pod's `WorkloadVolume` is the Pod API's Volume, whose ephemeral claim
  template takes labels and annotations the custom resources embedding the
  library prune.

  ```yaml
  kubernetesApi: v1.37.1          # the one place the release is written
  types:
    WorkloadToleration:
      upstream: io.k8s.api.core.v1.Toleration
  ```

- **When a setting is delegated.** The path the kind's own judgment derives
  for a chart setting (the same derive every setting goes through) is a
  field holding a shared type. Keys a chart spells out under it are checked
  against the type: an entry of a free-keyed map (`limits.cpu`) is fine, a
  key the type does not have is a finding. A key the kind's judgment governs
  (module-owned, excluded) stays with the kind.
- **Chart values and Kubernetes API objects.** A chart's values are
  delegated by the path the judgment derives (they declare no schema). An
  `api:` object's fields ARE Kubernetes' types, so a field holding a shared
  type is delegated when the schema the object's field refers to is that
  type's own (type for type). A CustomResourceDefinition inlines its own
  copy of a Kubernetes type at its own Kubernetes version, and exact
  matching against that copy is the measurement; a `crd:` source is never
  delegated.
- **Two spec subtrees onto one upstream value.** A workload's app container
  and its sidecars are both Kubernetes' one `containers` list, and a volume
  mount's source is one of the pod's `volumes`, which `pod.volumes`
  delegates whole. Both are written as ordinary mappings, and the delegation
  honors them. Fan-in: when several fields holding the same message map onto
  one position (`spec.container.app` and `spec.container.sidecars` ->
  `template.spec.containers`), the position's settings are delegated once
  and every such field is taken. Reach-in: a mapping whose arg lies inside a
  delegated position (`spec.container.app.volume_mounts.secret.name` ->
  `template.spec.volumes.secret.secretName`) derives, from the delegated
  settings, the spec leaves that reach them, and those leaves are covered;
  the settings stay the type's. A reach-in that derives no spec leaf (a key
  the type does not have) is a finding, as is a mapping naming a delegated
  position with a field that does not hold its type.
- **Once, and only when used.** Each type some measured kind delegates to is
  accounted once, keyed `type:<Message>`. Inside a type, a field holding
  another shared type is delegated too when upstream's field refers to that
  very schema (type for type), so each type answers for its own fields. A
  declared curated type no kind uses is a finding.
- **Waiting on a type.** A kind is at total accounting only when every type
  it delegates to is. Otherwise it reads "waiting on" the type in the CLI
  and on the page; the gap is recorded once, on the type, never repeated
  per kind.
- **No judgment hides a narrowing.** A curated type that models two keys of
  an open map (`ContainerResources`: cpu and memory of `limits`) gets no
  mapping folding the map onto them; its gaps stay listed, and the fix is
  the exact type.
- **The pin.** `kubernetesApi` names the release; `make
  generate-kubernetes-schemas` stores that release's OpenAPI for each group
  the catalog is measured against (core/v1, apps/v1, batch/v1;
  `KubernetesAPIGroups`, as `openapi` documents), and the store holding
  another version is a stale pin. The mirror tests hold the same exact
  library to the custom resources embedding it, so the library and those
  definitions move together.
- **Which release.** The newest Kubernetes release every stored custom
  resource embedding the library is generated from, never one ahead of
  them. A field a newer release adds would be offered by every projection
  kind built on the library and pruned by its custom resource. So a
  Kubernetes release waits for those upstreams to regenerate their
  definitions from it; the mirror tests name which ones still lag, and the
  public page says why the release trails Kubernetes' latest.
- **Undeclared.** An opaque chart value whose spec field holds a shared
  message nobody declared is a finding naming the fix. An opaque value a
  kind models with its own message (the chart's own structure) is
  accounted as any field is.

**Known gaps in the instrument.**

- Served definitions are refreshed by hand: no URL publishes them, so the
  distiller cannot see a newer platform version.

## The public parity report

The same accounting renders the published parity page — the artifact that
makes the coverage claim verifiable instead of trusted:

- **Home:** `catalog/<provider>/terraform-parity.md` in the Terraform lane,
  `catalog/kubernetes/kubernetes-parity.md` in the sources lane (the page's
  name says its lane; `LaneOf` decides it per provider), a COMMITTED
  generated file (the `reference-index.md` grain), read where the
  repository is published.
- **The Terraform lane's page** (`RenderPublicReport`) shows the
  measurement baseline (pinned schema versions, pin distribution), the
  per-kind depth accounting with live-proof status, the breadth disposition
  totals, and the full enumerated per-resource record.
- **The sources lane's page** (`RenderSourcesReport`,
  `publicreport_sources.go`) shows each Kubernetes kind against the
  upstream definitions its module installs: the pins measured, the per-kind
  depth table (module-owned settings counted in their own column), each
  kind's open gaps (capped, with the `--kind` command for the rest), and the
  kinds not measured yet with the reason. It has no breadth section:
  Kubernetes breadth is demand-driven, while depth is unconditional for
  every kind the catalog ships.
- **Deterministic markdown:** no timestamps; freshness is the named pins.
- **PROVEN** is joined mechanically from the catalog kind E2E profiles
  (`e2eproof.go`): a kind is proven when its profile is green with BOTH
  provisioners validated. Claim language stays "built for 100% Terraform
  parity" on a Terraform page and "built for 100% parity" on the Kubernetes
  page. A page never asserts achieved parity; it shows the measured state.
- **Drift gate:** each page embeds its generation parameters, and the drift
  test regenerates every committed page and requires byte-identical output —
  a hand edit or a stale page fails CI. Regenerate with
  `make generate-provider-parity-report`. A provider enrolls by generating
  its page once with `--write-report`; file presence is enrollment.

## Layout notes

- Artifact identity lives in the content (`provider` field), never the
  filename; loaders reject two artifacts for one provider so the pin stays
  unambiguous.
- Artifacts are **loaded from the repo tree, not `go:embed`-ded**: they are
  repo-audit data that grows with every provider, and embedding them would
  carry megabytes into the customer-facing binary for data only repo gates
  read (contrast `pkg/protodocs`, whose small index the CLI serves at
  runtime and therefore embeds).
- The core is provider-agnostic: `google` is configuration in the Makefile
  target, not code. Adding a provider is a new `--provider` flag and its
  catalog's registry entries.
- The upstream definitions store follows the same rule: read from the tree,
  never embedded.

## Running

```bash
go test ./pkg/providerparity/          # gates + hermetic fixtures + live measurement
make generate-provider-schemas        # refresh schemas/ after a pin change
make generate-kubernetes-schemas      # refresh the stored Kubernetes definitions
make generate-kubernetes-schemas KIND=<Kind>  # add a projection kind's CRD
make generate-provider-parity-report  # regenerate the committed parity page(s)
bash hack/guards/ensure_beta_admissions.sh  # static half of the admission gate (no Go)

# The developer CLI (from the repo root; registered in the standalone
# binary beside e2e -- never in the embedded engine set, because it reads
# repo-tree artifacts that do not exist outside a checkout):
planton provider-parity --provider gcp --ga-schema google              # summary
planton provider-parity --provider gcp --ga-schema google --kind GcpGcsBucket
planton provider-parity --provider gcp --ga-schema google --check     # the CI gate
planton provider-parity --provider gcp --ga-schema google --output json
planton provider-parity --provider gcp --ga-schema google --write-report
planton provider-parity --provider kubernetes                          # the sources lane: no --ga-schema
planton provider-parity --provider kubernetes --kind KubernetesPerconaMongoOperator
planton provider-parity --provider kubernetes --check
planton provider-parity --provider kubernetes --output json
planton provider-parity --provider kubernetes --write-report
```
